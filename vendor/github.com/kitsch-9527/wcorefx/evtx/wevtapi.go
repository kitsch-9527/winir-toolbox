//go:build windows

//lint:file-ignore ST1003 the names of the Windows API keep their spelling

// Package evtx reads the event logs of Windows: the channels of the running
// system, the .evtx files that a copy holds, and the records in them.
package evtx

import (
	"errors"
	"fmt"
	"io"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/kitsch-9527/wcorefx/internal/winapi"
)

// ErrNoMoreItems reports that an enumeration of events reached its end.
// Callers compare it with errors.Is.
var ErrNoMoreItems = error(ERROR_NO_MORE_ITEMS)

// ErrUnsupported reports that the version of Windows does not have the
// event log API.
var ErrUnsupported = errors.New("not supported on this version of Windows")

// EvtHandle is a handle of the event log API.
type EvtHandle uintptr

// NilHandle is the empty handle of the event log API.
const NilHandle EvtHandle = 0

// Close releases the handle.
func (h EvtHandle) Close() error {
	return evtClose(h)
}

var _ io.Closer = EvtHandle(0)

// Error codes.
const (
	ERROR_INVALID_HANDLE        syscall.Errno = 6
	ERROR_INSUFFICIENT_BUFFER   syscall.Errno = 122
	ERROR_NO_MORE_ITEMS         syscall.Errno = 259
	RPC_S_SERVER_UNAVAILABLE    syscall.Errno = 1722
	RPC_S_INVALID_BOUND         syscall.Errno = 1734
	ERROR_INVALID_OPERATION     syscall.Errno = 4317
	ERROR_EVT_CHANNEL_NOT_FOUND syscall.Errno = 15007
)

// EvtSubscribeFlag selects where a subscription starts.
type EvtSubscribeFlag uint32

const (
	EvtSubscribeToFutureEvents      EvtSubscribeFlag = 1
	EvtSubscribeStartAtOldestRecord EvtSubscribeFlag = 2
	EvtSubscribeStartAfterBookmark  EvtSubscribeFlag = 3
	EvtSubscribeOriginMask          EvtSubscribeFlag = 0x3
	EvtSubscribeTolerateQueryErrors EvtSubscribeFlag = 0x1000
	EvtSubscribeStrict              EvtSubscribeFlag = 0x10000
)

// EvtRenderFlag selects what EvtRender renders.
type EvtRenderFlag uint32

const (
	EvtRenderEventValues EvtRenderFlag = iota
	EvtRenderEventXML
	EvtRenderBookmark
)

// EvtRenderContextFlag selects what a render context allows.
type EvtRenderContextFlag uint32

const (
	EvtRenderContextValues EvtRenderContextFlag = iota
	EvtRenderContextSystem
	EvtRenderContextUser
)

// EvtFormatMessageFlag selects the part of an event that EvtFormatMessage formats.
type EvtFormatMessageFlag uint32

const (
	EvtFormatMessageEvent EvtFormatMessageFlag = iota + 1
	EvtFormatMessageLevel
	EvtFormatMessageTask
	EvtFormatMessageOpcode
	EvtFormatMessageKeyword
	EvtFormatMessageChannel
	EvtFormatMessageProvider
	EvtFormatMessageID
	EvtFormatMessageXML
)

// EvtQueryFlag selects how EvtQuery reads the log.
type EvtQueryFlag uint32

const (
	EvtQueryChannelPath         EvtQueryFlag = 0x1
	EvtQueryFilePath            EvtQueryFlag = 0x2
	EvtQueryForwardDirection    EvtQueryFlag = 0x100
	EvtQueryReverseDirection    EvtQueryFlag = 0x200
	EvtQueryTolerateQueryErrors EvtQueryFlag = 0x1000
)

// EvtOpenLogFlag says whether the path of EvtOpenLog names a channel or a file.
type EvtOpenLogFlag uint32

const (
	EvtOpenChannelPath EvtOpenLogFlag = 0x1
	EvtOpenFilePath    EvtOpenLogFlag = 0x2
)

// EvtSeekFlag selects the direction in which EvtSeek searches.
type EvtSeekFlag uint32

const (
	EvtSeekRelativeToFirst    EvtSeekFlag = 1
	EvtSeekRelativeToLast     EvtSeekFlag = 2
	EvtSeekRelativeToCurrent  EvtSeekFlag = 3
	EvtSeekRelativeToBookmark EvtSeekFlag = 4
	EvtSeekOriginMask         EvtSeekFlag = 7
	EvtSeekStrict             EvtSeekFlag = 0x10000
)

// EvtSystemPropertyID identifies a property of the system of an event.
type EvtSystemPropertyID uint32

const (
	EvtSystemProviderName EvtSystemPropertyID = iota
	EvtSystemProviderGUID
	EvtSystemEventID
	EvtSystemQualifiers
	EvtSystemLevel
	EvtSystemTask
	EvtSystemOpcode
	EvtSystemKeywords
	EvtSystemTimeCreated
	EvtSystemEventRecordID
	EvtSystemActivityID
	EvtSystemRelatedActivityID
	EvtSystemProcessID
	EvtSystemThreadID
	EvtSystemChannel
	EvtSystemComputer
	EvtSystemUserID
	EvtSystemVersion
	EvtSystemPropertyIDEND
)

// EvtVariantType is the type of the value of an EVT_VARIANT.
type EvtVariantType uint32

const (
	EvtVarTypeNull      EvtVariantType = 0
	EvtVarTypeString    EvtVariantType = 1
	EvtVarTypeSByte     EvtVariantType = 2
	EvtVarTypeByte      EvtVariantType = 3
	EvtVarTypeInt16     EvtVariantType = 4
	EvtVarTypeUInt16    EvtVariantType = 5
	EvtVarTypeInt32     EvtVariantType = 6
	EvtVarTypeUInt32    EvtVariantType = 7
	EvtVarTypeInt64     EvtVariantType = 8
	EvtVarTypeUInt64    EvtVariantType = 9
	EvtVarTypeSingle    EvtVariantType = 10
	EvtVarTypeDouble    EvtVariantType = 11
	EvtVarTypeBoolean   EvtVariantType = 12
	EvtVarTypeBinary    EvtVariantType = 13
	EvtVarTypeGUID      EvtVariantType = 14
	EvtVarTypeSizeT     EvtVariantType = 15
	EvtVarTypeFileTime  EvtVariantType = 16
	EvtVarTypeSysTime   EvtVariantType = 17
	EvtVarTypeSid       EvtVariantType = 18
	EvtVarTypeHexInt32  EvtVariantType = 19
	EvtVarTypeHexInt64  EvtVariantType = 20
	EvtVarTypeEvtHandle EvtVariantType = 32
	EvtVarTypeEvtXML    EvtVariantType = 35
	EvtVariantTypeMask  EvtVariantType = 0x7f
	EvtVariantTypeArray EvtVariantType = 128
)

// EvtVariant mirrors the Win32 EVT_VARIANT structure.
type EvtVariant struct {
	Value [8]byte
	Count uint32
	Type  EvtVariantType
}

func (v EvtVariant) ValueAsUint64() uint64   { return *(*uint64)(unsafe.Pointer(&v.Value)) }
func (v EvtVariant) ValueAsUint32() uint32   { return *(*uint32)(unsafe.Pointer(&v.Value)) }
func (v EvtVariant) ValueAsUint16() uint16   { return *(*uint16)(unsafe.Pointer(&v.Value)) }
func (v EvtVariant) ValueAsUint8() uint8     { return *(*uint8)(unsafe.Pointer(&v.Value)) }
func (v EvtVariant) ValueAsUintPtr() uintptr { return *(*uintptr)(unsafe.Pointer(&v.Value)) }
func (v EvtVariant) ValueAsFloat32() float32 { return *(*float32)(unsafe.Pointer(&v.Value)) }
func (v EvtVariant) ValueAsFloat64() float64 { return *(*float64)(unsafe.Pointer(&v.Value)) }

// EvtPublisherMetadataPropertyID identifies a property of the metadata of a publisher.
type EvtPublisherMetadataPropertyID uint32

const (
	EvtPublisherMetadataPublisherGUID EvtPublisherMetadataPropertyID = iota
	EvtPublisherMetadataResourceFilePath
	EvtPublisherMetadataParameterFilePath
	EvtPublisherMetadataMessageFilePath
	EvtPublisherMetadataHelpLink
	EvtPublisherMetadataPublisherMessageID
	EvtPublisherMetadataChannelReferences
	EvtPublisherMetadataChannelReferencePath
	EvtPublisherMetadataChannelReferenceIndex
	EvtPublisherMetadataChannelReferenceID
	EvtPublisherMetadataChannelReferenceFlags
	EvtPublisherMetadataChannelReferenceMessageID
	EvtPublisherMetadataLevels
	EvtPublisherMetadataLevelName
	EvtPublisherMetadataLevelValue
	EvtPublisherMetadataLevelMessageID
	EvtPublisherMetadataTasks
	EvtPublisherMetadataTaskName
	EvtPublisherMetadataTaskEventGUID
	EvtPublisherMetadataTaskValue
	EvtPublisherMetadataTaskMessageID
	EvtPublisherMetadataOpcodes
	EvtPublisherMetadataOpcodeName
	EvtPublisherMetadataOpcodeValue
	EvtPublisherMetadataOpcodeMessageID
	EvtPublisherMetadataKeywords
	EvtPublisherMetadataKeywordName
	EvtPublisherMetadataKeywordValue
	EvtPublisherMetadataKeywordMessageID
)

// EvtEventMetadataPropertyID identifies a property of the metadata of an event.
type EvtEventMetadataPropertyID uint32

const (
	EventMetadataEventID EvtEventMetadataPropertyID = iota
	EventMetadataEventVersion
	EventMetadataEventChannel
	EventMetadataEventLevel
	EventMetadataEventOpcode
	EventMetadataEventTask
	EventMetadataEventKeyword
	EventMetadataEventMessageID
	EventMetadataEventTemplate
)

// EvtObjectArrayPropertyHandle is the handle of an array property of the event log API.
type EvtObjectArrayPropertyHandle uint32

func (h EvtObjectArrayPropertyHandle) Close() error {
	return evtClose(EvtHandle(h))
}

var _ io.Closer = EvtObjectArrayPropertyHandle(0)

// EventLevel is the level of an event, from critical to verbose.
type EventLevel uint16

const (
	EVENTLOG_LOGALWAYS_LEVEL EventLevel = iota
	EVENTLOG_CRITICAL_LEVEL
	EVENTLOG_ERROR_LEVEL
	EVENTLOG_WARNING_LEVEL
	EVENTLOG_INFORMATION_LEVEL
	EVENTLOG_VERBOSE_LEVEL
)

var eventLevelToString = map[EventLevel]string{
	EVENTLOG_LOGALWAYS_LEVEL:   "Information",
	EVENTLOG_INFORMATION_LEVEL: "Information",
	EVENTLOG_CRITICAL_LEVEL:    "Critical",
	EVENTLOG_ERROR_LEVEL:       "Error",
	EVENTLOG_WARNING_LEVEL:     "Warning",
	EVENTLOG_VERBOSE_LEVEL:     "Verbose",
}

func (et EventLevel) String() string {
	s, ok := eventLevelToString[et]
	if ok {
		return s
	}
	return fmt.Sprintf("Level(%d)", et)
}

// EVT_EXPORTLOG_FLAGS holds the flags of EvtExportLog.
type EVT_EXPORTLOG_FLAGS uint32

const (
	EvtExportLogChannelPath         EVT_EXPORTLOG_FLAGS = 0x1
	EvtExportLogFilePath            EVT_EXPORTLOG_FLAGS = 0x2
	EvtExportLogTolerateQueryErrors EVT_EXPORTLOG_FLAGS = 0x1000
	EvtExportLogOverwrite           EVT_EXPORTLOG_FLAGS = 0x2000
)

func evtClose(object EvtHandle) error {
	return winapi.EvtClose(winapi.Handle(object))
}

func evtCreateBookmark(bookmarkXML *uint16) (EvtHandle, error) {
	h, err := winapi.EvtCreateBookmark(bookmarkXML)
	return EvtHandle(h), err
}

func evtCreateRenderContext(valuePathsCount uint32, valuePaths **uint16, flags EvtRenderContextFlag) (EvtHandle, error) {
	h, err := winapi.EvtCreateRenderContext(valuePathsCount, valuePaths, uint32(flags))
	return EvtHandle(h), err
}

// ExportLog writes events of a log to the file targetFilePath.
//
// The session selects the computer, and zero the local one. The path names a
// channel, such as "System", or a file, and flags says which. The query
// selects the events, and an empty query exports every event.
func ExportLog(session EvtHandle, path, targetFilePath, query string, flags EVT_EXPORTLOG_FLAGS) error {
	pathPtr, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	targetPtr, err := windows.UTF16PtrFromString(targetFilePath)
	if err != nil {
		return err
	}
	queryPtr, err := windows.UTF16PtrFromString(query)
	if err != nil {
		return err
	}
	return evtExportLog(session, pathPtr, targetPtr, queryPtr, flags)
}

func evtExportLog(session EvtHandle, path, targetFilePath, query *uint16, flags EVT_EXPORTLOG_FLAGS) error {
	return winapi.EvtExportLog(winapi.Handle(session), path, targetFilePath, query, uint32(flags))
}

func evtFormatMessage(publisherMetadata, event EvtHandle, messageID uint32, valueCount uint32, values *EvtVariant, flags EvtFormatMessageFlag, bufferSize uint32, buffer *byte, bufferUsed *uint32) error {
	var valuePtr unsafe.Pointer
	if values != nil {
		valuePtr = unsafe.Pointer(values)
	}
	return winapi.EvtFormatMessage(winapi.Handle(publisherMetadata), winapi.Handle(event), messageID, valueCount, valuePtr, uint32(flags), bufferSize, buffer, bufferUsed)
}

func evtNext(resultSet EvtHandle, eventArraySize uint32, eventArray *EvtHandle, timeout uint32, flags uint32, numReturned *uint32) error {
	return winapi.EvtNext(winapi.Handle(resultSet), eventArraySize, (*winapi.Handle)(unsafe.Pointer(eventArray)), timeout, flags, numReturned)
}

func evtNextChannelPath(channelEnum EvtHandle, bufferSize uint32, buffer *uint16, bufferUsed *uint32) error {
	return winapi.EvtNextChannelPath(winapi.Handle(channelEnum), bufferSize, buffer, bufferUsed)
}

func evtNextPublisherID(enumerator EvtHandle, bufferSize uint32, buffer *uint16, bufferUsed *uint32) error {
	return winapi.EvtNextPublisherID(winapi.Handle(enumerator), bufferSize, buffer, bufferUsed)
}

func evtOpenChannelEnum(session EvtHandle, flags uint32) (EvtHandle, error) {
	h, err := winapi.EvtOpenChannelEnum(winapi.Handle(session), flags)
	return EvtHandle(h), err
}

func evtOpenLog(session EvtHandle, path *uint16, flags uint32) (EvtHandle, error) {
	h, err := winapi.EvtOpenLog(winapi.Handle(session), path, flags)
	return EvtHandle(h), err
}

func evtOpenPublisherEnum(session EvtHandle, flags uint32) (EvtHandle, error) {
	h, err := winapi.EvtOpenPublisherEnum(winapi.Handle(session), flags)
	return EvtHandle(h), err
}

func evtOpenPublisherMetadata(session EvtHandle, publisherIdentity, logFilePath *uint16, locale uint32, flags uint32) (EvtHandle, error) {
	h, err := winapi.EvtOpenPublisherMetadata(winapi.Handle(session), publisherIdentity, logFilePath, locale, flags)
	return EvtHandle(h), err
}

func evtQuery(session EvtHandle, path, query *uint16, flags uint32) (EvtHandle, error) {
	h, err := winapi.EvtQuery(winapi.Handle(session), path, query, flags)
	return EvtHandle(h), err
}

func evtRender(context, fragment EvtHandle, flags EvtRenderFlag, bufferSize uint32, buffer *byte, bufferUsed, propertyCount *uint32) error {
	return winapi.EvtRender(winapi.Handle(context), winapi.Handle(fragment), uint32(flags), bufferSize, buffer, bufferUsed, propertyCount)
}

func evtSubscribe(session EvtHandle, signalEvent uintptr, channelPath, query *uint16, bookmark EvtHandle, context uintptr, callback syscall.Handle, flags EvtSubscribeFlag) (EvtHandle, error) {
	h, err := winapi.EvtSubscribe(winapi.Handle(session), signalEvent, channelPath, query, winapi.Handle(bookmark), context, winapi.Handle(callback), uint32(flags))
	return EvtHandle(h), err
}

// IsAvailable reports whether Windows has the event log API, which Windows
// Vista and later have.
func IsAvailable() (bool, error) {
	h, err := syscall.LoadLibrary("wevtapi.dll")
	if err != nil {
		if errors.Is(err, syscall.Errno(2)) || errors.Is(err, syscall.Errno(126)) {
			// Windows XP and Windows Server 2003 do not have the library.
			return false, fmt.Errorf("load wevtapi.dll: %w", ErrUnsupported)
		}
		return false, err
	}
	syscall.FreeLibrary(h)
	return true, nil
}

// EvtQuery runs a query on a channel or a log file and returns a result set.
func EvtQuery(session EvtHandle, path, query string, flags EvtQueryFlag) (EvtHandle, error) {
	var pathPtr, queryPtr *uint16
	var err error
	if path != "" {
		pathPtr, err = syscall.UTF16PtrFromString(path)
		if err != nil {
			return 0, err
		}
	}
	if query != "" {
		queryPtr, err = syscall.UTF16PtrFromString(query)
		if err != nil {
			return 0, err
		}
	}
	return evtQuery(session, pathPtr, queryPtr, uint32(flags))
}

// Subscribe subscribes to the events that a query selects.
func Subscribe(session EvtHandle, signalEvent windows.Handle, channelPath, query string, bookmark EvtHandle, flags EvtSubscribeFlag) (EvtHandle, error) {
	var cp, q *uint16
	var err error
	if channelPath != "" {
		cp, err = syscall.UTF16PtrFromString(channelPath)
		if err != nil {
			return 0, err
		}
	}
	if query != "" {
		q, err = syscall.UTF16PtrFromString(query)
		if err != nil {
			return 0, err
		}
	}
	return evtSubscribe(session, uintptr(signalEvent), cp, q, bookmark, 0, 0, flags)
}

// EventHandles reads the next events of a subscription.
func EventHandles(subscription EvtHandle, maxHandles int) ([]EvtHandle, error) {
	if maxHandles < 1 {
		return nil, fmt.Errorf("maxHandles must be > 0")
	}
	handles := make([]EvtHandle, maxHandles)
	var numRead uint32
	err := evtNext(subscription, uint32(len(handles)), &handles[0], 0, 0, &numRead)
	if err != nil {
		if err == ERROR_INVALID_OPERATION && numRead == 0 {
			return nil, ERROR_NO_MORE_ITEMS
		}
		return nil, err
	}
	return handles[:numRead], nil
}

// RenderEventXML writes the event as XML into out.
func RenderEventXML(eventHandle EvtHandle, renderBuf []byte, out *ByteBuffer) error {
	var bufferUsed, propertyCount uint32
	err := evtRender(0, eventHandle, EvtRenderEventXML,
		uint32(len(renderBuf)), &renderBuf[0], &bufferUsed, &propertyCount)
	if err == ERROR_INSUFFICIENT_BUFFER {
		return &winapi.ErrInsufficientBuffer{Size: int(bufferUsed)}
	}
	if err != nil {
		return err
	}
	if int(bufferUsed) > len(renderBuf) {
		return fmt.Errorf("EvtRender wrote %d bytes but buffer has %d", bufferUsed, len(renderBuf))
	}
	if bufferUsed > 0 {
		_, err = out.Write(renderBuf[:bufferUsed])
	}
	return err
}

// CreateBookmarkFromXML returns the bookmark that the XML of a bookmark records.
func CreateBookmarkFromXML(bookmarkXML string) (EvtHandle, error) {
	utf16, err := syscall.UTF16PtrFromString(bookmarkXML)
	if err != nil {
		return 0, err
	}
	return evtCreateBookmark(utf16)
}

// CreateRenderContext returns the context that selects the properties that
// EvtRender renders.
func CreateRenderContext(valuePaths []string, flag EvtRenderContextFlag) (EvtHandle, error) {
	paths := make([]*uint16, len(valuePaths))
	for i, p := range valuePaths {
		var err error
		paths[i], err = syscall.UTF16PtrFromString(p)
		if err != nil {
			return 0, err
		}
	}
	var pathsAddr **uint16
	if len(paths) > 0 {
		pathsAddr = &paths[0]
	}
	return evtCreateRenderContext(uint32(len(paths)), pathsAddr, flag)
}

// OpenPublisherMetadata opens the metadata of a publisher.
func OpenPublisherMetadata(session EvtHandle, publisherName string, lang uint32) (EvtHandle, error) {
	p, err := syscall.UTF16PtrFromString(publisherName)
	if err != nil {
		return 0, err
	}
	return evtOpenPublisherMetadata(session, p, nil, lang, 0)
}

// FormatMessageByID returns the template of the message of an event, with
// its placeholders such as %1 and %2. It needs no event handle: the name of
// the publisher and the identifier of the event lead to the message in the
// metadata of the publisher. lang is the LCID of the language, such as 1033
// for en-US.
func FormatMessageByID(publisherName string, eventID uint32, lang uint32) (string, error) {
	ph, err := OpenPublisherMetadata(0, publisherName, lang)
	if err != nil {
		return "", fmt.Errorf("OpenPublisherMetadata(%s, %d): %w", publisherName, lang, err)
	}
	defer ph.Close()

	// First call: get required buffer size
	var bufferUsed uint32
	err = evtFormatMessage(ph, 0, eventID, 0, nil, EvtFormatMessageID, 0, nil, &bufferUsed)
	if err != nil && err != ERROR_INSUFFICIENT_BUFFER {
		return "", fmt.Errorf("EvtFormatMessage(%s, %d) size: %w", publisherName, eventID, err)
	}

	// A length of zero means that the event has no message.
	if bufferUsed == 0 {
		return "", nil
	}

	// Second call: get the actual message
	bufferUsed *= 2 // UTF-16 bytes
	buffer := make([]byte, bufferUsed)
	bufferUsed = 0
	err = evtFormatMessage(ph, 0, eventID, 0, nil, EvtFormatMessageID,
		uint32(len(buffer)/2), &buffer[0], &bufferUsed)
	if err != nil {
		return "", fmt.Errorf("EvtFormatMessage(%s, %d): %w", publisherName, eventID, err)
	}

	// Convert UTF-16 bytes to Go string
	if bufferUsed == 0 {
		return "", nil
	}
	u16 := unsafe.Slice((*uint16)(unsafe.Pointer(&buffer[0])), bufferUsed)
	return windows.UTF16ToString(u16), nil
}
func Channels() ([]string, error) {
	handle, err := evtOpenChannelEnum(0, 0)
	if err != nil {
		return nil, err
	}
	defer handle.Close()

	var channels []string
	buf := make([]uint16, 512)
	for {
		var used uint32
		err := evtNextChannelPath(handle, uint32(len(buf)), &buf[0], &used)
		if err != nil {
			if err == ERROR_INSUFFICIENT_BUFFER {
				buf = make([]uint16, 2*len(buf))
				continue
			}
			if err == ERROR_NO_MORE_ITEMS {
				break
			}
			return nil, err
		}
		channels = append(channels, syscall.UTF16ToString(buf[:used]))
	}
	return channels, nil
}

// EvtVariantData returns the value of an EVT_VARIANT as a value of Go. The
// buffer holds the data that a pointer variant refers to.
func EvtVariantData(v EvtVariant, buf []byte) (any, error) {
	typ := v.Type & EvtVariantTypeMask
	switch typ {
	case EvtVarTypeNull:
		return nil, nil
	case EvtVarTypeString:
		return readVariantString(v, buf)
	case EvtVarTypeSByte:
		return int8(v.ValueAsUint8()), nil
	case EvtVarTypeByte:
		return v.ValueAsUint8(), nil
	case EvtVarTypeInt16:
		return int16(v.ValueAsUint16()), nil
	case EvtVarTypeInt32, EvtVarTypeHexInt32:
		return int32(v.ValueAsUint32()), nil
	case EvtVarTypeInt64, EvtVarTypeHexInt64:
		return int64(v.ValueAsUint64()), nil
	case EvtVarTypeUInt16:
		return v.ValueAsUint16(), nil
	case EvtVarTypeUInt32:
		return v.ValueAsUint32(), nil
	case EvtVarTypeUInt64:
		return v.ValueAsUint64(), nil
	case EvtVarTypeSingle:
		return v.ValueAsFloat32(), nil
	case EvtVarTypeDouble:
		return v.ValueAsFloat64(), nil
	case EvtVarTypeBoolean:
		return v.ValueAsUint8() != 0, nil
	case EvtVarTypeGUID:
		return readVariantGUID(v, buf)
	case EvtVarTypeFileTime:
		ft := (*windows.Filetime)(unsafe.Pointer(&v.Value))
		return time.Unix(0, ft.Nanoseconds()).UTC(), nil
	case EvtVarTypeSid:
		return readVariantSID(v, buf)
	case EvtVarTypeEvtHandle:
		return EvtHandle(v.ValueAsUintPtr()), nil
	default:
		return nil, fmt.Errorf("unhandled EvtVariant type: %d", typ)
	}
}

func readVariantString(v EvtVariant, buf []byte) (string, error) {
	addr := unsafe.Pointer(&buf[0])
	offset := v.ValueAsUintPtr() - uintptr(addr)
	if int(offset) >= len(buf) {
		return "", fmt.Errorf("string offset out of bounds")
	}
	aligned := offset & ^uintptr(1)
	u16 := unsafe.Slice((*uint16)(unsafe.Pointer(&buf[aligned])), (len(buf)-int(aligned))/2)
	return windows.UTF16ToString(u16), nil
}

func readVariantGUID(v EvtVariant, buf []byte) (windows.GUID, error) {
	addr := unsafe.Pointer(&buf[0])
	offset := v.ValueAsUintPtr() - uintptr(addr)
	if int(offset+unsafe.Sizeof(windows.GUID{})) > len(buf) {
		return windows.GUID{}, fmt.Errorf("guid offset out of bounds")
	}
	return *(*windows.GUID)(unsafe.Pointer(&buf[offset])), nil
}

func readVariantSID(v EvtVariant, buf []byte) (*windows.SID, error) {
	addr := unsafe.Pointer(&buf[0])
	offset := v.ValueAsUintPtr() - uintptr(addr)
	if int(offset) >= len(buf) {
		return nil, fmt.Errorf("sid offset out of bounds")
	}
	sidPtr := (*windows.SID)(unsafe.Pointer(&buf[offset]))
	return sidPtr.Copy()
}

// Publishers returns the names of the publishers of the event log, sorted.
func Publishers() ([]string, error) {
	enumerator, err := evtOpenPublisherEnum(0, 0)
	if err != nil {
		return nil, fmt.Errorf("EvtOpenPublisherEnum: %w", err)
	}
	defer enumerator.Close()

	var publishers []string
	buf := make([]uint16, 1024)
	for {
		var used uint32
		err := evtNextPublisherID(enumerator, uint32(len(buf)), &buf[0], &used)
		if err != nil {
			if err == ERROR_NO_MORE_ITEMS {
				break
			}
			if err == ERROR_INSUFFICIENT_BUFFER {
				buf = make([]uint16, used)
				continue
			}
			return nil, fmt.Errorf("EvtNextPublisherID: %w", err)
		}
		publishers = append(publishers, windows.UTF16ToString(buf))
	}
	return publishers, nil
}
