//go:build windows

package evtx

import (
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/kitsch-9527/wcorefx/internal/winapi"
	"golang.org/x/sys/windows"
)

// Event is a record of the event log of Windows.
type Event struct {
	// Provider is the component that reported the event.
	Provider Provider `xml:"System>Provider"`
	// EventIdentifier identifies the kind of event.
	EventIdentifier EventIdentifier `xml:"System>EventID"`
	// Version is the version of the event.
	Version Version `xml:"System>Version"`
	// LevelRaw is the level of the event as Windows records it.
	LevelRaw uint8 `xml:"System>Level"`
	// TaskRaw is the task of the event as Windows records it.
	TaskRaw uint16 `xml:"System>Task"`
	// OpcodeRaw is the opcode of the event as Windows records it.
	OpcodeRaw *uint8 `xml:"System>Opcode,omitempty"`
	// KeywordsRaw is the mask of the keywords of the event.
	KeywordsRaw HexInt64 `xml:"System>Keywords"`
	// TimeCreated is the time at which Windows created the event.
	TimeCreated TimeCreated `xml:"System>TimeCreated"`
	// RecordID is the number that the log gives the event.
	RecordID uint64 `xml:"System>EventRecordID"`
	// Correlation holds the identifiers of related activities.
	Correlation Correlation `xml:"System>Correlation"`
	// Execution identifies the process and the thread that reported the event.
	Execution Execution `xml:"System>Execution"`
	// Channel is the log that holds the event.
	Channel string `xml:"System>Channel"`
	// Computer names the computer that reported the event.
	Computer string `xml:"System>Computer"`
	// User is the security identifier that the event records.
	User SID `xml:"System>Security"`
	// EventData holds the data of the event.
	EventData EventData `xml:"EventData"`
	// UserData holds the data that the provider defines itself.
	UserData UserData `xml:"UserData"`
	// Message is the text of the event, as the provider formats it.
	Message string `xml:"RenderingInfo>Message"`
	// Level is the name of the level of the event.
	Level string `xml:"RenderingInfo>Level"`
	// Task is the name of the task of the event.
	Task string `xml:"RenderingInfo>Task"`
	// Opcode is the name of the opcode of the event.
	Opcode string `xml:"RenderingInfo>Opcode"`
	// Keywords holds the names of the keywords of the event.
	Keywords []string `xml:"RenderingInfo>Keywords>Keyword"`
	// RenderErrorCode is the error that rendering the message reported.
	RenderErrorCode uint32 `xml:"ProcessingErrorData>ErrorCode"`
	// RenderErr holds the errors of rendering the event.
	RenderErr []string
}

// Record is an event together with how the package read it.
type Record struct {
	Event
	// API names the API that the package read the event with.
	API string
	// XML is the event as the log reports it.
	XML string
}

// Provider is the component that reported an event.
type Provider struct {
	// Name is the name of the provider.
	Name string `xml:"Name,attr"`
	// GUID is the identifier of the provider.
	GUID string `xml:"Guid,attr"`
	// EventSourceName is the name of the source of the provider.
	EventSourceName string `xml:"EventSourceName,attr"`
}

// Correlation holds the identifiers of related activities.
type Correlation struct {
	// ActivityID identifies the activity of the event.
	ActivityID string `xml:"ActivityID,attr"`
	// RelatedActivityID identifies the activity that the event belongs to.
	RelatedActivityID string `xml:"RelatedActivityID,attr"`
}

// Execution identifies the process and the thread that reported an event.
type Execution struct {
	// ProcessID is the ID of the process that reported the event.
	ProcessID uint32 `xml:"ProcessID,attr"`
	// ThreadID is the ID of the thread that reported the event.
	ThreadID uint32 `xml:"ThreadID,attr"`
	// ProcessorID is the ID of the processor that reported the event.
	ProcessorID uint32 `xml:"ProcessorID,attr"`
	// SessionID is the ID of the session of the process.
	SessionID uint32 `xml:"SessionID,attr"`
	// KernelTime is the time that the event spent in kernel mode, in 100 ns units.
	KernelTime uint32 `xml:"KernelTime,attr"`
	// UserTime is the time that the event spent in user mode, in 100 ns units.
	UserTime uint32 `xml:"UserTime,attr"`
	// ProcessorTime is the processor time that the event used, in 100 ns units.
	ProcessorTime uint32 `xml:"ProcessorTime,attr"`
}

// EventIdentifier identifies the kind of an event.
type EventIdentifier struct {
	// Qualifiers are the qualifiers of the identifier.
	Qualifiers uint16 `xml:"Qualifiers,attr"`
	// ID is the number of the event.
	ID uint32 `xml:",chardata"`
}

// TimeCreated is the time at which Windows created an event.
type TimeCreated struct {
	// SystemTime is the time of the event.
	SystemTime time.Time
}

// UnmarshalXML reads the time of an event from its XML attributes.
func (t *TimeCreated) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	attrs := struct {
		SystemTime string `xml:"SystemTime,attr"`
		RawTime    uint64 `xml:"RawTime,attr"`
	}{}
	err := d.DecodeElement(&attrs, &start)
	if err != nil {
		return err
	}
	if attrs.SystemTime != "" {
		t.SystemTime, err = time.Parse(time.RFC3339Nano, attrs.SystemTime)
	} else if attrs.RawTime != 0 {
		err = fmt.Errorf("RawTime=%d not supported", attrs.RawTime)
	}
	return err
}

// EventData holds the data of an event.
type EventData struct {
	// Pairs holds the data as key and value.
	Pairs []KeyValue `xml:",any"`
}

// UserData holds the data that a provider defines itself.
type UserData struct {
	// Name is the name of the element of the data.
	Name xmlName
	// Pairs holds the data as key and value.
	Pairs []KeyValue
}

type xmlName struct {
	Local string
}

// KeyValue is one entry of the data of an event.
type KeyValue struct {
	// Key is the name of the entry.
	Key string
	// Value is the value of the entry.
	Value string
}

// Version is the version of an event, which the XML writes as a number.
type Version uint8

// HexInt64 is a 64-bit number that the XML writes in hexadecimal.
type HexInt64 uint64

// SID is a security identifier of Windows, together with the account that it names.
type SID struct {
	// Identifier is the string form of the identifier, such as "S-1-5-18".
	Identifier string `xml:"UserID,attr"`
	// Name is the name of the account, which is empty until PopulateAccount fills it.
	Name string
	// Domain is the domain of the account.
	Domain string
	// Type is the kind of account that the identifier names.
	Type SIDType
}

// String returns the identifier, the account, the domain and the type.
func (a SID) String() string {
	return fmt.Sprintf("SID Identifier[%s] Name[%s] Domain[%s] Type[%s]",
		a.Identifier, a.Name, a.Domain, a.Type)
}

// SIDType is the kind of account that a security identifier names.
type SIDType uint32

const (
	// SidTypeUser is the identifier of a user.
	SidTypeUser SIDType = 1 + iota
	// SidTypeGroup is the identifier of a group.
	SidTypeGroup
	// SidTypeDomain is the identifier of a domain.
	SidTypeDomain
	// SidTypeAlias is the identifier of an alias.
	SidTypeAlias
	// SidTypeWellKnownGroup is the identifier of a well-known group.
	SidTypeWellKnownGroup
	// SidTypeDeletedAccount is the identifier of an account that no longer exists.
	SidTypeDeletedAccount
	// SidTypeInvalid is an identifier of no kind.
	SidTypeInvalid
	// SidTypeUnknown is an identifier of a kind that Windows does not name.
	SidTypeUnknown
	// SidTypeComputer is the identifier of a computer.
	SidTypeComputer
	// SidTypeLabel is the identifier of a mandatory label.
	SidTypeLabel
	// SidTypeLogonSession is the identifier of a logon session.
	SidTypeLogonSession
)

var sidTypeToString = map[SIDType]string{
	SidTypeUser:           "User",
	SidTypeGroup:          "Group",
	SidTypeDomain:         "Domain",
	SidTypeAlias:          "Alias",
	SidTypeWellKnownGroup: "Well Known Group",
	SidTypeDeletedAccount: "Deleted Account",
	SidTypeInvalid:        "Invalid",
	SidTypeUnknown:        "Unknown",
	SidTypeComputer:       "Computer",
	SidTypeLabel:          "Label",
	SidTypeLogonSession:   "Logon Session",
}

// String returns the name of the kind, or its number for a kind that the
// package does not know.
func (st SIDType) String() string {
	if typ, found := sidTypeToString[st]; found {
		return typ
	} else if st > 0 {
		return strconv.FormatUint(uint64(st), 10)
	}
	return ""
}

// WinMeta maps the numbers of an event to the names that its publisher gives them.
type WinMeta struct {
	// Keywords maps a mask of keywords to its name.
	Keywords map[int64]string
	// Opcodes maps an opcode to its name.
	Opcodes map[uint8]string
	// Levels maps a level to its name.
	Levels map[uint8]string
	// Tasks maps a task to its name.
	Tasks map[uint16]string
}

// defaultWinMeta contains common Windows event metadata values.
var defaultWinMeta = &WinMeta{
	Keywords: map[int64]string{
		0:                "AnyKeyword",
		0x1000000000000:  "Response Time",
		0x4000000000000:  "WDI Diag",
		0x8000000000000:  "SQM",
		0x10000000000000: "Audit Failure",
		0x20000000000000: "Audit Success",
		0x40000000000000: "Correlation Hint",
		0x80000000000000: "Classic",
	},
	Opcodes: map[uint8]string{
		0: "Info",
		1: "Start",
		2: "Stop",
		3: "DCStart",
		4: "DCStop",
		5: "Extension",
		6: "Reply",
		7: "Resume",
		8: "Suspend",
		9: "Send",
	},
	Levels: map[uint8]string{
		0: "Information",
		1: "Critical",
		2: "Error",
		3: "Warning",
		4: "Information",
		5: "Verbose",
	},
	Tasks: map[uint16]string{
		0: "None",
	},
}

// PopulateAccount fills the name, the domain and the type of the account
// that the identifier of sid names. It reports no error for an empty SID.
func PopulateAccount(sid *SID) error {
	if sid == nil || sid.Identifier == "" {
		return nil
	}
	s, err := windows.StringToSid(sid.Identifier)
	if err != nil {
		return err
	}
	account, domain, accType, err := winapi.LookupSIDAccountEx(s)
	if err != nil {
		return err
	}
	sid.Name = account
	sid.Domain = domain
	sid.Type = SIDType(accType)
	return nil
}

// RemoveWindowsLineEndings replaces the CRLF line ends with LF and removes the
// line ends at the end of s.
func RemoveWindowsLineEndings(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.TrimRight(s, "\n")
}
