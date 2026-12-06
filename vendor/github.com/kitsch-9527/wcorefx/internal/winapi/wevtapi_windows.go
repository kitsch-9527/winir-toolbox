//go:build windows

package winapi

import "unsafe"

// The event log API of wevtapi.dll, which Windows Vista introduced. These
// calls go through the lazy loading of Proc, because a version of Windows
// without the library must report the absence as an error. A generated
// wrapper would panic there, because it cannot find the export.

var (
	procEvtClose                 = NewProc("wevtapi.dll", "EvtClose")
	procEvtCreateBookmark        = NewProc("wevtapi.dll", "EvtCreateBookmark")
	procEvtCreateRenderContext   = NewProc("wevtapi.dll", "EvtCreateRenderContext")
	procEvtExportLog             = NewProc("wevtapi.dll", "EvtExportLog")
	procEvtFormatMessage         = NewProc("wevtapi.dll", "EvtFormatMessage")
	procEvtNext                  = NewProc("wevtapi.dll", "EvtNext")
	procEvtNextChannelPath       = NewProc("wevtapi.dll", "EvtNextChannelPath")
	procEvtNextPublisherID       = NewProc("wevtapi.dll", "EvtNextPublisherID")
	procEvtOpenChannelEnum       = NewProc("wevtapi.dll", "EvtOpenChannelEnum")
	procEvtOpenLog               = NewProc("wevtapi.dll", "EvtOpenLog")
	procEvtOpenPublisherEnum     = NewProc("wevtapi.dll", "EvtOpenPublisherEnum")
	procEvtOpenPublisherMetadata = NewProc("wevtapi.dll", "EvtOpenPublisherMetadata")
	procEvtQuery                 = NewProc("wevtapi.dll", "EvtQuery")
	procEvtRender                = NewProc("wevtapi.dll", "EvtRender")
	procEvtSubscribe             = NewProc("wevtapi.dll", "EvtSubscribe")
)

// EvtClose closes a handle that the event log API returned.
func EvtClose(object Handle) error {
	if err := procEvtClose.Call(uintptr(object)); err != nil {
		return unsupported(err)
	}
	return nil
}

// EvtCreateBookmark returns a bookmark for the state that bookmarkXML
// records, or an empty bookmark for nil.
func EvtCreateBookmark(bookmarkXML *uint16) (Handle, error) {
	h, err := procEvtCreateBookmark.CallRet(uintptr(unsafe.Pointer(bookmarkXML)))
	if err != nil {
		return 0, unsupported(err)
	}
	return Handle(h), nil
}

// EvtCreateRenderContext returns the context that selects what EvtRender
// renders.
func EvtCreateRenderContext(valuePathsCount uint32, valuePaths **uint16, flags uint32) (Handle, error) {
	h, err := procEvtCreateRenderContext.CallRet(
		uintptr(valuePathsCount),
		uintptr(unsafe.Pointer(valuePaths)),
		uintptr(flags),
	)
	if err != nil {
		return 0, unsupported(err)
	}
	return Handle(h), nil
}

// EvtExportLog writes the events that query selects from path to
// targetFilePath.
func EvtExportLog(session Handle, path, targetFilePath, query *uint16, flags uint32) error {
	if err := procEvtExportLog.Call(
		uintptr(session),
		uintptr(unsafe.Pointer(path)),
		uintptr(unsafe.Pointer(targetFilePath)),
		uintptr(unsafe.Pointer(query)),
		uintptr(flags),
	); err != nil {
		return unsupported(err)
	}
	return nil
}

// EvtFormatMessage formats the message of an event or of a publisher into
// buffer.
func EvtFormatMessage(publisherMetadata, event Handle, messageID uint32, valueCount uint32, values unsafe.Pointer, flags uint32, bufferSize uint32, buffer *byte, bufferUsed *uint32) error {
	if err := procEvtFormatMessage.Call(
		uintptr(publisherMetadata),
		uintptr(event),
		uintptr(messageID),
		uintptr(valueCount),
		uintptr(values),
		uintptr(flags),
		uintptr(bufferSize),
		uintptr(unsafe.Pointer(buffer)),
		uintptr(unsafe.Pointer(bufferUsed)),
	); err != nil {
		return unsupported(err)
	}
	return nil
}

// EvtNext reads events from a result set into events.
func EvtNext(resultSet Handle, eventArraySize uint32, events *Handle, timeout uint32, flags uint32, numReturned *uint32) error {
	return procEvtNext.Call(
		uintptr(resultSet),
		uintptr(eventArraySize),
		uintptr(unsafe.Pointer(events)),
		uintptr(timeout),
		uintptr(flags),
		uintptr(unsafe.Pointer(numReturned)),
	)
}

// EvtNextChannelPath reads the name of the next channel from an enumeration.
func EvtNextChannelPath(channelEnum Handle, bufferSize uint32, buffer *uint16, bufferUsed *uint32) error {
	return procEvtNextChannelPath.Call(
		uintptr(channelEnum),
		uintptr(bufferSize),
		uintptr(unsafe.Pointer(buffer)),
		uintptr(unsafe.Pointer(bufferUsed)),
	)
}

// EvtNextPublisherID reads the identifier of the next publisher from an
// enumeration.
func EvtNextPublisherID(enumerator Handle, bufferSize uint32, buffer *uint16, bufferUsed *uint32) error {
	return procEvtNextPublisherID.Call(
		uintptr(enumerator),
		uintptr(bufferSize),
		uintptr(unsafe.Pointer(buffer)),
		uintptr(unsafe.Pointer(bufferUsed)),
	)
}

// EvtOpenChannelEnum returns an enumeration of the channels.
func EvtOpenChannelEnum(session Handle, flags uint32) (Handle, error) {
	h, err := procEvtOpenChannelEnum.CallRet(uintptr(session), uintptr(flags))
	if err != nil {
		return 0, unsupported(err)
	}
	return Handle(h), nil
}

// EvtOpenLog returns a handle to the log that path names.
func EvtOpenLog(session Handle, path *uint16, flags uint32) (Handle, error) {
	h, err := procEvtOpenLog.CallRet(
		uintptr(session),
		uintptr(unsafe.Pointer(path)),
		uintptr(flags),
	)
	if err != nil {
		return 0, unsupported(err)
	}
	return Handle(h), nil
}

// EvtOpenPublisherEnum returns an enumeration of the publishers.
func EvtOpenPublisherEnum(session Handle, flags uint32) (Handle, error) {
	h, err := procEvtOpenPublisherEnum.CallRet(uintptr(session), uintptr(flags))
	if err != nil {
		return 0, unsupported(err)
	}
	return Handle(h), nil
}

// EvtOpenPublisherMetadata returns the metadata of a publisher.
func EvtOpenPublisherMetadata(session Handle, publisherIdentity, logFilePath *uint16, locale uint32, flags uint32) (Handle, error) {
	h, err := procEvtOpenPublisherMetadata.CallRet(
		uintptr(session),
		uintptr(unsafe.Pointer(publisherIdentity)),
		uintptr(unsafe.Pointer(logFilePath)),
		uintptr(locale),
		uintptr(flags),
	)
	if err != nil {
		return 0, unsupported(err)
	}
	return Handle(h), nil
}

// EvtQuery runs query on path and returns a result set.
func EvtQuery(session Handle, path, query *uint16, flags uint32) (Handle, error) {
	h, err := procEvtQuery.CallRet(
		uintptr(session),
		uintptr(unsafe.Pointer(path)),
		uintptr(unsafe.Pointer(query)),
		uintptr(flags),
	)
	if err != nil {
		return 0, unsupported(err)
	}
	return Handle(h), nil
}

// EvtRender renders the context or the event into buffer.
func EvtRender(context, fragment Handle, flags uint32, bufferSize uint32, buffer *byte, bufferUsed, propertyCount *uint32) error {
	return procEvtRender.Call(
		uintptr(context),
		uintptr(fragment),
		uintptr(flags),
		uintptr(bufferSize),
		uintptr(unsafe.Pointer(buffer)),
		uintptr(unsafe.Pointer(bufferUsed)),
		uintptr(unsafe.Pointer(propertyCount)),
	)
}

// EvtSubscribe subscribes to the events that query selects from
// channelPath.
func EvtSubscribe(session Handle, signalEvent uintptr, channelPath, query *uint16, bookmark Handle, context uintptr, callback Handle, flags uint32) (Handle, error) {
	h, err := procEvtSubscribe.CallRet(
		uintptr(session),
		signalEvent,
		uintptr(unsafe.Pointer(channelPath)),
		uintptr(unsafe.Pointer(query)),
		uintptr(bookmark),
		context,
		uintptr(callback),
		uintptr(flags),
	)
	if err != nil {
		return 0, unsupported(err)
	}
	return Handle(h), nil
}
