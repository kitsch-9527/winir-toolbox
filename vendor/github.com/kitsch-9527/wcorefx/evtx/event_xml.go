//go:build windows

package evtx

import (
	"bytes"
	"encoding/xml"
	"fmt"
)

// UnmarshalXML reads an event from the XML that the log reports.
func UnmarshalXML(rawXML []byte) (Event, error) {
	var event Event
	decoder := xml.NewDecoder(bytes.NewReader(rawXML))
	err := decoder.Decode(&event)
	return event, err
}

// EnrichRawValuesWithNames fills the names of the level, the task, the
// opcode and the keywords of an event. meta holds the names that the
// publisher of the event defines, and can be nil.
func EnrichRawValuesWithNames(publisherMeta *WinMeta, event *Event) {
	rawKeyword := int64(event.KeywordsRaw)

	if len(event.Keywords) == 0 {
		for mask, keyword := range defaultWinMeta.Keywords {
			if rawKeyword&mask != 0 {
				event.Keywords = append(event.Keywords, keyword)
				rawKeyword &^= mask
			}
		}
		if publisherMeta != nil {
			for mask, keyword := range publisherMeta.Keywords {
				if rawKeyword&mask != 0 {
					event.Keywords = append(event.Keywords, keyword)
					rawKeyword &^= mask
				}
			}
		}
	}

	if event.Opcode == "" && event.OpcodeRaw != nil {
		var found bool
		event.Opcode, found = defaultWinMeta.Opcodes[*event.OpcodeRaw]
		if !found && publisherMeta != nil {
			event.Opcode = publisherMeta.Opcodes[*event.OpcodeRaw]
		}
	}

	if event.Level == "" {
		var found bool
		event.Level, found = defaultWinMeta.Levels[event.LevelRaw]
		if !found && publisherMeta != nil {
			event.Level = publisherMeta.Levels[event.LevelRaw]
		}
	}

	if event.Task == "" {
		var found bool
		if publisherMeta != nil {
			event.Task, found = publisherMeta.Tasks[event.TaskRaw]
			if !found {
				event.Task = defaultWinMeta.Tasks[event.TaskRaw]
			}
		} else {
			event.Task = defaultWinMeta.Tasks[event.TaskRaw]
		}
	}
}

// Format returns one line for each record, with the time, the identifier,
// the provider, the level and the message. A record that fn accepts is left
// out.
//
// Deprecated: iterate over the records instead.
func Format(records []Record, fn func(r Record) bool) []struct {
	Msg              string
	Time             string
	EventID          uint32
	ProviderName     string
	LevelDisplayName string
} {
	var results []struct {
		Msg              string
		Time             string
		EventID          uint32
		ProviderName     string
		LevelDisplayName string
	}
	for _, rec := range records {
		if fn != nil && fn(rec) {
			continue
		}
		results = append(results, struct {
			Msg              string
			Time             string
			EventID          uint32
			ProviderName     string
			LevelDisplayName string
		}{
			Msg:              rec.Message,
			Time:             rec.TimeCreated.SystemTime.Local().Format("2006-01-02 15:04:05"),
			EventID:          rec.EventIdentifier.ID,
			ProviderName:     rec.Provider.Name,
			LevelDisplayName: rec.Level,
		})
	}
	return results
}

// String returns the identifier, the provider, the level and the time of
// the event.
func (e Event) String() string {
	return fmt.Sprintf("Event ID=%d Provider=%s Level=%s Time=%s",
		e.EventIdentifier.ID, e.Provider.Name, e.Level, e.TimeCreated.SystemTime)
}
