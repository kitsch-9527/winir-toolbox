//go:build windows

// Package wmi queries Windows Management Instrumentation, the interface
// through which Windows reports the hardware, the operating system and the
// software of a computer.
//
// A session is the connection to a namespace of WMI, root\cimv2 by default:
//
//	s, err := wmi.Connect()
//	if err != nil {
//		return err
//	}
//	defer s.Close()
//	bios, err := s.QueryBIOS()
//
// The query functions of the package fill the types of the package. Query
// returns a table of untyped values, and QueryStruct fills a slice of the
// caller's structures.
package wmi

import (
	"errors"
	"fmt"
	"io"
	"math"
	"reflect"
	"strings"
	"sync"
	"syscall"
	"time"

	ole "github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
	"golang.org/x/sys/windows"
)

// Session is a connection to a namespace of WMI. The caller closes it.
type Session struct {
	mu      sync.Mutex
	service *ole.IDispatch
	closed  bool
}

// Connect opens a session with a namespace of WMI, root\cimv2 unless the
// caller names another one. The caller closes the session.
func Connect(namespace ...string) (s *Session, err error) {
	ns := `root\cimv2`
	if len(namespace) > 0 && namespace[0] != "" {
		ns = namespace[0]
	}

	if err := windows.CoInitializeEx(0, windows.COINIT_MULTITHREADED); err != nil && !comInitialized(err) {
		return nil, fmt.Errorf("initialize COM: %w", err)
	}
	defer func() {
		if err != nil {
			ole.CoUninitialize()
		}
	}()

	unknown, err := oleutil.CreateObject("WbemScripting.SWbemLocator")
	if err != nil {
		return nil, fmt.Errorf("create the WMI locator: %w", err)
	}
	defer unknown.Release()

	locator, err := unknown.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		return nil, fmt.Errorf("query the dispatch interface of the locator: %w", err)
	}
	defer locator.Release()

	// ConnectServer takes the server, the namespace, the user, the
	// password, the locale, the authority and the security flags. The empty
	// server selects the local computer, and the empty user the account of
	// the calling process.
	serviceVar, err := oleutil.CallMethod(locator, "ConnectServer", "", ns)
	if err != nil {
		return nil, fmt.Errorf("connect to the namespace %s: %w", ns, err)
	}

	service := serviceVar.ToIDispatch()
	if service == nil {
		serviceVar.Clear()
		return nil, errors.New("the namespace returned no service object")
	}
	// ToIDispatch returns the pointer without adding a reference, so the
	// session takes its own before the variant goes.
	service.AddRef()
	serviceVar.Clear()

	return &Session{service: service}, nil
}

// Close releases the connection and the COM library of the thread.
func (s *Session) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	s.closed = true
	if s.service != nil {
		s.service.Release()
	}
	ole.CoUninitialize()
	return nil
}

var _ io.Closer = (*Session)(nil)

// QueryResult is the table that a query returns.
type QueryResult struct {
	// Columns holds the names of the columns.
	Columns []string
	// Rows holds one map for each row, from the column name to the value.
	Rows []map[string]interface{}
}

// Query runs a WQL statement and returns its result as a table.
func (s *Session) Query(wql string) (*QueryResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil, errors.New("the session is closed")
	}
	// A goroutine can run on another thread than the one that Connect
	// initialized, and COM belongs to the thread. The apartment of the
	// session is the multithreaded one, in which a thread that joins it can
	// call the objects of the others.
	if err := windows.CoInitializeEx(0, windows.COINIT_MULTITHREADED); err != nil && !comInitialized(err) {
		return nil, fmt.Errorf("initialize COM on the thread of the query: %w", err)
	}

	resultVar, err := oleutil.CallMethod(s.service, "ExecQuery", wql)
	if err != nil {
		return nil, fmt.Errorf("run the query %q: %w", wql, err)
	}
	defer resultVar.Clear()

	objectSet := resultVar.ToIDispatch()
	if objectSet == nil {
		return nil, errors.New("the query returned no result set")
	}

	newEnum, err := objectSet.GetProperty("_NewEnum")
	if err != nil {
		return nil, fmt.Errorf("query the enumeration of the result set: %w", err)
	}
	defer newEnum.Clear()

	enum, err := newEnum.ToIUnknown().IEnumVARIANT(ole.IID_IEnumVariant)
	if err != nil {
		return nil, fmt.Errorf("query the enumerator of the result set: %w", err)
	}
	defer enum.Release()

	var columns []string
	var rows []map[string]interface{}

	for {
		item, length, err := enum.Next(1)
		if length == 0 {
			break
		}
		if err != nil {
			break
		}

		obj := item.ToIDispatch()
		if obj == nil {
			item.Clear()
			continue
		}

		if columns == nil {
			if err := discoverColumns(obj, &columns); err != nil {
				item.Clear()
				return nil, fmt.Errorf("read the columns of the result: %w", err)
			}
		}

		row := make(map[string]interface{}, len(columns))
		for _, col := range columns {
			valVar, err := oleutil.GetProperty(obj, col)
			if err != nil {
				continue
			}
			row[col] = variantToValue(valVar)
			valVar.Clear()
		}
		rows = append(rows, row)

		item.Clear()
	}

	return &QueryResult{Columns: columns, Rows: rows}, nil
}

// discoverColumns appends the names of the properties of a WMI object to
// columns.
func discoverColumns(obj *ole.IDispatch, columns *[]string) error {
	propsVar, err := oleutil.GetProperty(obj, "Properties_")
	if err != nil {
		return fmt.Errorf("query the properties of the object: %w", err)
	}
	defer propsVar.Clear()

	props := propsVar.ToIDispatch()
	if props == nil {
		return errors.New("the object has no Properties_ collection")
	}

	newEnum, err := props.GetProperty("_NewEnum")
	if err != nil {
		return fmt.Errorf("query the enumeration of the properties: %w", err)
	}
	defer newEnum.Clear()

	enum, err := newEnum.ToIUnknown().IEnumVARIANT(ole.IID_IEnumVariant)
	if err != nil {
		return fmt.Errorf("query the enumerator of the properties: %w", err)
	}
	defer enum.Release()

	for {
		pItem, pLen, pErr := enum.Next(1)
		if pLen == 0 {
			break
		}
		if pErr != nil {
			break
		}

		pObj := pItem.ToIDispatch()
		if pObj == nil {
			pItem.Clear()
			continue
		}

		nameVar, err := oleutil.GetProperty(pObj, "Name")
		if err != nil {
			pItem.Clear()
			continue
		}
		*columns = append(*columns, nameVar.ToString())
		nameVar.Clear()

		pItem.Clear()
	}

	return nil
}

// variantToValue converts the value of a VARIANT to a value of Go. It
// returns nil for a type that it does not know.
func variantToValue(v *ole.VARIANT) interface{} {
	if v == nil {
		return nil
	}
	switch v.VT {
	case ole.VT_I4:
		return int32(v.Val)
	case ole.VT_UI4:
		return uint32(v.Val)
	case ole.VT_I8:
		return v.Val
	case ole.VT_UI8:
		return uint64(v.Val)
	case ole.VT_BSTR:
		return v.ToString()
	case ole.VT_BOOL:
		return (v.Val & 0xffff) != 0
	case ole.VT_R4:
		return math.Float32frombits(uint32(v.Val))
	case ole.VT_R8:
		return math.Float64frombits(uint64(v.Val))
	case ole.VT_DATE:
		d := uint64(v.Val)
		date, err := ole.GetVariantDate(d)
		if err != nil {
			return time.Time{}
		}
		return date
	case ole.VT_NULL, ole.VT_EMPTY:
		return nil
	default:
		return nil
	}
}

// QueryStruct runs a WQL statement and fills dest, which points at a slice
// of structures. A field takes the column of its wmi tag, or the column whose
// name is its own without regard to the case. A column that no field takes
// is left out, and a value that does not fit its field is dropped.
func (s *Session) QueryStruct(wql string, dest interface{}) error {
	destVal := reflect.ValueOf(dest)
	if destVal.Kind() != reflect.Ptr || destVal.IsNil() {
		return errors.New("the destination is not a non-nil pointer")
	}

	sliceVal := destVal.Elem()
	if sliceVal.Kind() != reflect.Slice {
		return errors.New("the destination does not point at a slice")
	}

	elemType := sliceVal.Type().Elem()
	if elemType.Kind() != reflect.Struct {
		return errors.New("the elements of the destination are not structures")
	}

	result, err := s.Query(wql)
	if err != nil {
		return err
	}

	if len(result.Columns) == 0 || len(result.Rows) == 0 {
		sliceVal.Set(reflect.MakeSlice(sliceVal.Type(), 0, 0))
		return nil
	}

	// Map each column name to the field of the structure that takes it.
	fieldMap := make(map[string]int)
	for i := 0; i < elemType.NumField(); i++ {
		f := elemType.Field(i)
		tag := f.Tag.Get("wmi")
		if tag != "" {
			fieldMap[tag] = i
		} else {
			fieldMap[strings.ToUpper(f.Name)] = i
		}
	}

	slice := reflect.MakeSlice(sliceVal.Type(), len(result.Rows), len(result.Rows))
	for i, row := range result.Rows {
		elem := slice.Index(i)
		for colName, colVal := range row {
			idx, ok := fieldMap[colName]
			if !ok {
				idx, ok = fieldMap[strings.ToUpper(colName)]
				if !ok {
					continue
				}
			}
			field := elem.Field(idx)
			if field.CanSet() {
				setFieldValue(field, colVal)
			}
		}
	}

	sliceVal.Set(slice)
	return nil
}

// setFieldValue stores val in field, converting a number to the kind of the
// field. A value that does not fit the field leaves it as it was.
func setFieldValue(field reflect.Value, val interface{}) {
	if val == nil {
		return
	}
	if v := reflect.ValueOf(val); v.Type().AssignableTo(field.Type()) {
		field.Set(v)
		return
	}
	switch field.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		setInt(field, val)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		setUint(field, val)
	case reflect.Float32, reflect.Float64:
		setFloat(field, val)
	case reflect.String:
		if s, ok := val.(string); ok {
			field.SetString(s)
		}
	case reflect.Bool:
		if b, ok := val.(bool); ok {
			field.SetBool(b)
		}
	}
}

// setInt stores a number in an integer field of a signed kind.
func setInt(field reflect.Value, val interface{}) {
	switch x := val.(type) {
	case int32:
		field.SetInt(int64(x))
	case int64:
		field.SetInt(x)
	case uint32:
		field.SetInt(int64(x))
	case uint64:
		field.SetInt(int64(x))
	case float32:
		field.SetInt(int64(x))
	case float64:
		field.SetInt(int64(x))
	}
}

// setUint stores a number in a field of an unsigned kind.
func setUint(field reflect.Value, val interface{}) {
	switch x := val.(type) {
	case int32:
		field.SetUint(uint64(x))
	case int64:
		field.SetUint(uint64(x))
	case uint32:
		field.SetUint(uint64(x))
	case uint64:
		field.SetUint(x)
	case float32:
		field.SetUint(uint64(x))
	case float64:
		field.SetUint(uint64(x))
	}
}

// setFloat stores a number in a field of a floating-point kind.
func setFloat(field reflect.Value, val interface{}) {
	switch x := val.(type) {
	case int32:
		field.SetFloat(float64(x))
	case int64:
		field.SetFloat(float64(x))
	case uint32:
		field.SetFloat(float64(x))
	case uint64:
		field.SetFloat(float64(x))
	case float32:
		field.SetFloat(float64(x))
	case float64:
		field.SetFloat(x)
	}
}

// comInitialized reports whether err says that the thread has initialized
// COM already: Windows reports S_FALSE, and the mode that the caller chose
// stays.
func comInitialized(err error) bool {
	const (
		sFalse      = syscall.Errno(1)          // S_FALSE
		changedMode = syscall.Errno(0x80010106) // RPC_E_CHANGED_MODE
	)
	return errors.Is(err, sFalse) || errors.Is(err, changedMode)
}
