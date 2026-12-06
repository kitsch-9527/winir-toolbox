//go:build windows

// Package task provides Windows Scheduled Task enumeration.
package task

import (
	"bytes"
	"encoding/csv"
	"encoding/xml"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unicode/utf16"

	"github.com/kitsch-9527/wcorefx/file"
	"golang.org/x/sys/windows"
)

// TaskInfo describes a scheduled task.
type TaskInfo struct {
	// Name is the name of the task with its folder, such as
	// `\Microsoft\Windows\ExampleTask`.
	Name string
	// Path is the path of the file that defines the task.
	Path string
	// Enabled reports whether the task can run.
	Enabled bool
	// Command is the program that the task runs.
	Command string
	// Arguments are the arguments that the task passes to the program.
	Arguments string
	// Author is the account that created the task.
	Author string
	// UserID is the account under which the task runs.
	UserID string
	// ComHandler reports whether a COM object runs the task.
	ComHandler bool
	// Clsid is the identifier of the COM object, where the task uses one.
	Clsid string
	// Description is the description that the task records.
	Description string
	// Status is the state of the task, such as Ready, Disabled or Running.
	Status string
	// LastRunTime is the time at which the task ran last, as schtasks
	// reports it. It is the zero time when Windows does not report it.
	LastRunTime string
	// NextRunTime is the time at which the task runs next, as schtasks
	// reports it. It is the zero time when Windows does not report it.
	NextRunTime string
}

// taskXML is the XML of a task, which has no namespace.
type taskXML struct {
	RegistrationInfo *struct {
		Author      string `xml:"Author"`
		Description string `xml:"Description"`
	} `xml:"RegistrationInfo"`
	Settings *struct {
		Enabled string `xml:"Enabled"`
	} `xml:"Settings"`
	Actions *struct {
		Exec *struct {
			Command   string `xml:"Command"`
			Arguments string `xml:"Arguments"`
		} `xml:"Exec"`
		ComHandler *struct {
			Clsid string `xml:"Clsid"`
		} `xml:"ComHandler"`
	} `xml:"Actions"`
	Principals *struct {
		Principal []struct {
			UserID string `xml:"UserID"`
		} `xml:"Principal"`
	} `xml:"Principals"`
}

// taskDir returns the directory in which Windows keeps the tasks.
//
// A 32-bit process on 64-bit Windows sees SysWOW64 when it opens
// C:\Windows\System32, and the tasks are not there. NormalizePath replaces
// System32 with Sysnative, which the process reads without redirection.
func taskDir() (string, error) {
	winDir, err := windows.GetWindowsDirectory()
	if err != nil {
		return "", fmt.Errorf("GetWindowsDirectory failed: %w", err)
	}
	return file.NormalizePath(winDir + "\\System32\\Tasks"), nil
}

// List returns the scheduled tasks of the system.
func List() ([]TaskInfo, error) {
	dir, err := taskDir()
	if err != nil {
		return nil, err
	}
	return ListFrom(dir)
}

// ListFrom returns the scheduled tasks that the directory dir holds.
func ListFrom(dir string) ([]TaskInfo, error) {
	fi, err := os.Stat(dir)
	if err != nil {
		return nil, fmt.Errorf("stat task dir failed: %w", err)
	}
	if !fi.IsDir() {
		return nil, fmt.Errorf("not a directory: %s", dir)
	}

	var tasks []TaskInfo
	err = filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // skip inaccessible entries
		}
		if info.IsDir() {
			return nil
		}
		task, err := parseTaskXML(path)
		if err != nil {
			return nil // skip unparseable files
		}
		task.Path = path
		task.Name = normalizeName(dir, path)
		tasks = append(tasks, *task)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("walk task dir failed: %w", err)
	}
	return tasks, nil
}

// ListWithTimes returns the scheduled tasks with the times at which they ran
// last and run next. It reads the tasks like List and asks schtasks for the
// times, which costs one process for the whole list.
func ListWithTimes() ([]TaskInfo, error) {
	tasks, err := List()
	if err != nil {
		return nil, err
	}
	if len(tasks) == 0 {
		return tasks, nil
	}

	// Build a lookup by task name
	taskMap := make(map[string]*TaskInfo, len(tasks))
	for i := range tasks {
		taskMap[strings.ToLower(tasks[i].Name)] = &tasks[i]
	}

	// Run schtasks /query /v /fo CSV to get run times
	cmd := exec.Command("schtasks.exe", "/query", "/v", "/fo", "CSV")
	out, err := cmd.Output()
	if err != nil {
		return tasks, nil // best-effort: return without times
	}

	// Decode UTF-16 if needed
	out = decodeUTF16(out)

	r := csv.NewReader(bytes.NewReader(out))
	r.LazyQuotes = true
	r.FieldsPerRecord = -1 // variable columns
	records, err := r.ReadAll()
	if err != nil {
		return tasks, nil
	}
	if len(records) < 2 {
		return tasks, nil
	}

	// Column positions are fixed in schtasks CSV regardless of locale:
	//   0=HostName  1=TaskName  2=NextRun  3=Status  4=LogonMode
	//   5=LastRun  6=LastResult  7+=varies by Windows version
	taskNameIdx, lastRunIdx, nextRunIdx, statusIdx := 1, 5, 2, 3
	if len(records[0]) <= nextRunIdx {
		return tasks, nil
	}

	// Parse data rows
	for _, row := range records[1:] {
		if taskNameIdx >= len(row) {
			continue
		}
		taskName := strings.Trim(row[taskNameIdx], `"`)
		taskName = strings.ToLower(taskName)

		t, ok := taskMap[taskName]
		if !ok {
			continue
		}
		if lastRunIdx >= 0 && lastRunIdx < len(row) {
			t.LastRunTime = strings.Trim(row[lastRunIdx], `"`)
		}
		if nextRunIdx >= 0 && nextRunIdx < len(row) {
			t.NextRunTime = strings.Trim(row[nextRunIdx], `"`)
		}
		if statusIdx >= 0 && statusIdx < len(row) {
			t.Status = strings.Trim(row[statusIdx], `"`)
		}
	}

	return tasks, nil
}

// normalizeName turns the path of a task file into the name of the task.
func normalizeName(root, path string) string {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return path
	}
	return "\\" + rel
}

// ParseXML reads the XML of a task, which can be UTF-8 or UTF-16.
func ParseXML(data []byte) (*TaskInfo, error) {
	return parseTaskXMLBytes(data)
}

// parseTaskXML reads the file that defines a task.
func parseTaskXML(path string) (*TaskInfo, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return parseTaskXMLBytes(data)
}

// parseTaskXMLBytes reads the XML of a task.
func parseTaskXMLBytes(data []byte) (*TaskInfo, error) {
	// Convert UTF-16 to UTF-8 if needed
	data = decodeUTF16(data)

	// Strip namespace and encoding declarations to simplify parsing
	data = bytes.ReplaceAll(data, []byte(`xmlns="http://schemas.microsoft.com/windows/2004/02/mit/task"`), nil)
	data = bytes.ReplaceAll(data, []byte(` encoding="UTF-16"`), nil)
	data = bytes.ReplaceAll(data, []byte(` encoding="UTF-8"`), nil)

	var raw taskXML
	if err := xml.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("xml unmarshal failed: %w", err)
	}

	t := &TaskInfo{}

	if raw.RegistrationInfo != nil {
		t.Author = raw.RegistrationInfo.Author
		t.Description = raw.RegistrationInfo.Description
	}

	// Enabled: default true, override if <Enabled> exists
	t.Enabled = true
	if raw.Settings != nil {
		// Trim whitespace since some task XMLs have spaces around the value
		enabled := strings.TrimSpace(raw.Settings.Enabled)
		if enabled != "" {
			t.Enabled = strings.EqualFold(enabled, "true")
		}
	}

	if raw.Actions != nil {
		if raw.Actions.Exec != nil {
			t.Command = raw.Actions.Exec.Command
			t.Arguments = raw.Actions.Exec.Arguments
		}
		if raw.Actions.ComHandler != nil {
			t.ComHandler = true
			t.Clsid = raw.Actions.ComHandler.Clsid
		}
	}

	if raw.Principals != nil && len(raw.Principals.Principal) > 0 {
		t.UserID = raw.Principals.Principal[0].UserID
	}

	return t, nil
}

// decodeUTF16 converts the UTF-16 data with a byte order mark to a string.
func decodeUTF16(data []byte) []byte {
	if len(data) < 2 {
		return data
	}
	var u16 []uint16
	if data[0] == 0xFF && data[1] == 0xFE {
		// UTF-16LE BOM
		u16 = make([]uint16, (len(data)-2)/2)
		for i := range u16 {
			u16[i] = uint16(data[2*i+2]) | uint16(data[2*i+3])<<8
		}
	} else if data[0] == 0xFE && data[1] == 0xFF {
		// UTF-16BE BOM
		u16 = make([]uint16, (len(data)-2)/2)
		for i := range u16 {
			u16[i] = uint16(data[2*i+3]) | uint16(data[2*i+2])<<8
		}
	} else {
		return data // already UTF-8 or no BOM
	}
	runes := utf16.Decode(u16)
	return []byte(string(runes))
}
