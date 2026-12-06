//go:build windows

package evtx

import (
	"errors"
	"fmt"
	"io"
	"os"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/kitsch-9527/wcorefx/internal/winapi"
)

const (
	defaultMaxRead   = 100
	renderBufferSize = 1 << 14 // 16KB
)

// Reader reads the events of a channel or of a log file.
type Reader struct {
	query        string
	target       string
	isFile       bool
	isFirstQuery bool
	subscription EvtHandle
	maxRead      int
	lastRead     uint64
	renderBuf    []byte
	outputBuf    *ByteBuffer
}

// NewReader returns a reader for the channel or the log file that target
// names. An eventID that is not empty selects the events with that
// identifier, in the form that the XPath query of the log uses.
func NewReader(target, eventID string) (*Reader, error) {
	isFile := isFileLog(target)
	var ignoreOlder time.Duration
	if isFile {
		ignoreOlder = 0
	} else {
		ignoreOlder = 732 * 24 * time.Hour
	}

	q, err := buildQuery(target, ignoreOlder, eventID)
	if err != nil {
		return nil, fmt.Errorf("build query: %w", err)
	}

	return &Reader{
		query:        q,
		target:       target,
		isFile:       isFile,
		isFirstQuery: !isFile,
		maxRead:      defaultMaxRead,
		renderBuf:    make([]byte, renderBufferSize),
		outputBuf:    NewByteBuffer(renderBufferSize),
	}, nil
}

// Open opens the log at the record with the number recordNumber.
func (r *Reader) Open(recordNumber uint64) error {
	if r.isFile {
		handle, err := EvtQuery(0, r.target, r.query, EvtQueryFilePath)
		if err != nil {
			return fmt.Errorf("evtquery file: %w", err)
		}
		r.subscription = handle
		return nil
	}

	bookmarkXML := fmt.Sprintf(`<BookmarkList>
  <Bookmark Channel='%s' RecordId='%d' IsCurrent='true'/>
</BookmarkList>`, r.target, recordNumber)

	bookmark, err := CreateBookmarkFromXML(bookmarkXML)
	if err != nil {
		return fmt.Errorf("create bookmark: %w", err)
	}
	defer bookmark.Close()

	signalEvent, err := windows.CreateEvent(nil, 0, 0, nil)
	if err != nil {
		return fmt.Errorf("create signal event: %w", err)
	}

	handle, err := Subscribe(0, signalEvent, r.target, r.query, bookmark, EvtSubscribeStartAfterBookmark)
	if err != nil {
		return fmt.Errorf("evtsubscribe: %w", err)
	}
	r.subscription = handle
	return nil
}

// Read returns the events that follow the ones that it returned before.
func (r *Reader) Read() ([]Record, error) {
	handles, err := r.getEventHandles()
	if err != nil {
		return nil, fmt.Errorf("get handles: %w", err)
	}
	if len(handles) == 0 {
		return nil, nil
	}

	defer func() {
		for _, h := range handles {
			h.Close()
		}
	}()

	var (
		records []Record
		errs    []error
	)
	for _, h := range handles {
		r.outputBuf.Reset()
		err := RenderEventXML(h, r.renderBuf, r.outputBuf)
		var ib *winapi.ErrInsufficientBuffer
		if errors.As(err, &ib) {
			r.renderBuf = make([]byte, ib.Size)
			err = RenderEventXML(h, r.renderBuf, r.outputBuf)
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("render event: %w", err))
			continue
		}

		xmlData := r.outputBuf.Bytes()
		evt, err := UnmarshalXML(xmlData)
		if err != nil {
			errs = append(errs, fmt.Errorf("unmarshal xml: %w", err))
			continue
		}

		PopulateAccount(&evt.User)

		records = append(records, Record{
			Event: evt,
			API:   "evtx",
			XML:   string(xmlData),
		})
		r.lastRead = evt.RecordID
	}

	if r.isFirstQuery {
		r.isFirstQuery = false
		q, err := buildQuery(r.target, 60*time.Second, r.query)
		if err == nil {
			r.query = q
		}
	}
	return records, errors.Join(errs...)
}

// Close releases the subscription of the reader.
func (r *Reader) Close() error {
	if r.subscription != 0 {
		return r.subscription.Close()
	}
	return nil
}

func (r *Reader) getEventHandles() ([]EvtHandle, error) {
	var allHandles []EvtHandle
	for {
		handles, err := EventHandles(r.subscription, r.maxRead)
		switch {
		case err == nil:
			allHandles = append(allHandles, handles...)
			if len(handles) < r.maxRead {
				continue
			}
		case errors.Is(err, ErrNoMoreItems):
			return allHandles, nil
		case err == RPC_S_INVALID_BOUND:
			if closeErr := r.Close(); closeErr != nil {
				return nil, fmt.Errorf("reconnect close: %w", closeErr)
			}
			if openErr := r.Open(r.lastRead); openErr != nil {
				return nil, fmt.Errorf("reconnect open: %w", openErr)
			}
			r.maxRead /= 2
			if r.maxRead < 1 {
				r.maxRead = 1
			}
		default:
			return allHandles, fmt.Errorf("evt handles: %w", err)
		}
	}
}

// Events returns the events of the channel or the log file that target
// names, with the identifier eventID when it is not empty.
func Events(target, eventID string) ([]Record, error) {
	reader, err := NewReader(target, eventID)
	if err != nil {
		return nil, fmt.Errorf("create reader: %w", err)
	}
	defer reader.Close()

	if err := reader.Open(1); err != nil {
		return nil, fmt.Errorf("open log: %w", err)
	}
	return reader.Read()
}

// isFileLog checks if target is a .evtx file path.
func isFileLog(target string) bool {
	if target == "" {
		return false
	}
	info, err := os.Stat(target)
	return err == nil && !info.IsDir() && len(target) >= 5 && target[len(target)-5:] == ".evtx"
}

// buildQuery constructs a WEL query XML string.
func buildQuery(logName string, ignoreOlder time.Duration, eventID string) (string, error) {
	var selects []string
	if ignoreOlder > 0 {
		ms := ignoreOlder.Nanoseconds() / int64(time.Millisecond)
		selects = append(selects,
			fmt.Sprintf("TimeCreated[timediff(@SystemTime) &lt;= %d]", ms))
	}
	if eventID != "" {
		selects = append(selects, fmt.Sprintf("EventID=%s", eventID))
	}

	selectXML := ""
	if len(selects) > 0 {
		selectXML = fmt.Sprintf("[System[%s]]", joinStrings(selects, " and "))
	}

	return fmt.Sprintf(`<QueryList>
  <Query Id="0">
    <Select Path="%s">*%s</Select>
  </Query>
</QueryList>`, logName, selectXML), nil
}

func joinStrings(elems []string, sep string) string {
	if len(elems) == 0 {
		return ""
	}
	n := len(sep) * (len(elems) - 1)
	for _, e := range elems {
		n += len(e)
	}
	b := make([]byte, n)
	bp := copy(b, elems[0])
	for _, s := range elems[1:] {
		bp += copy(b[bp:], sep)
		bp += copy(b[bp:], s)
	}
	return string(b)
}

// Bookmark is the position in a log that the reader continues from.
type Bookmark EvtHandle

// Close releases the bookmark.
func (b Bookmark) Close() error {
	return evtClose(EvtHandle(b))
}

var _ io.Closer = Bookmark(0)

// NewBookmarkFromXML returns the bookmark that the XML of a bookmark
// records.
func NewBookmarkFromXML(xml string) (Bookmark, error) {
	utf16, err := windows.UTF16PtrFromString(xml)
	if err != nil {
		return 0, err
	}
	h, err := evtCreateBookmark(utf16)
	return Bookmark(h), err
}

// RenderEvent writes the event as XML with the text of its message into out.
// lang selects the language of the text, and a lang of zero the language of
// Windows. A nil out makes the function use a buffer of its own.
func RenderEvent(eventHandle EvtHandle, lang uint32, renderBuf []byte, out *ByteBuffer) error {
	if out == nil {
		out = NewByteBuffer(renderBufferSize)
	}
	return RenderEventXML(eventHandle, renderBuf, out)
}

// FormatEventString writes the text of an event into out. The messageFlag
// selects the part of the event that it formats. A publisherHandle of zero
// makes the function open the metadata of the publisher that publisher
// names, and a nil buffer makes it ask for the size that the text needs.
func FormatEventString(messageFlag EvtFormatMessageFlag, eventHandle EvtHandle,
	publisher string, publisherHandle EvtHandle, lang uint32, buffer []byte, out *ByteBuffer) error {
	ph := publisherHandle
	if ph == 0 {
		var err error
		ph, err = OpenPublisherMetadata(0, publisher, lang)
		if err != nil {
			return err
		}
		defer ph.Close()
	}

	var bufferUsed uint32
	if buffer == nil {
		err := evtFormatMessage(ph, eventHandle, 0, 0, nil, messageFlag, 0, nil, &bufferUsed)
		if err != nil && err != ERROR_INSUFFICIENT_BUFFER {
			return err
		}
		bufferUsed *= 2
		buffer = make([]byte, bufferUsed)
		bufferUsed = 0
	}

	return evtFormatMessage(ph, eventHandle, 0, 0, nil, messageFlag,
		uint32(len(buffer)/2), &buffer[0], &bufferUsed)
}

// EvtOpenLog returns a handle to the channel or the log file that path
// names. A session of zero selects the local computer, and the flags say
// whether the path names a channel or a file.
func EvtOpenLog(session EvtHandle, path string, flags EvtOpenLogFlag) (EvtHandle, error) {
	var pathPtr *uint16
	var err error
	if path != "" {
		pathPtr, err = windows.UTF16PtrFromString(path)
		if err != nil {
			return 0, err
		}
	}
	return evtOpenLog(session, pathPtr, uint32(flags))
}

// Ensure unused import suppression.
var _ = unsafe.Pointer(nil)
