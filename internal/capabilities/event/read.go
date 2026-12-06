package event

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"strings"
	"time"

	"github.com/kitsch-9527/wcorefx/evtx"
	coreevent "github.com/kitsch-9527/winir-toolbox/internal/event"
	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
	"golang.org/x/text/encoding/unicode"
	"golang.org/x/text/transform"
)

// EventLogRead 是 eventlog_read builtin：log 必填，days 缺省 7（0=全部），
// 返回原始事件条目 list[dict]（json-tag 键，见 eventReadRow）。错误统一前缀
// eventlog_read:。开头保留 wevtapi.dll (Vista+) 守卫（旧 read.go 现逻辑——
// XP 运行期 IsAvailable 返回明确错误）。
func EventLogRead(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var logName string
	var daysV starlark.Value
	if err := starlark.UnpackArgs("eventlog_read", args, kwargs,
		"log", &logName,
		"days?", &daysV); err != nil {
		return nil, err
	}
	days := 7
	if daysV != nil {
		if err := starlark.AsInt(daysV, &days); err != nil {
			return nil, fmt.Errorf("eventlog_read: %w", err)
		}
	}

	rows, err := readEvents(logName, days)
	return starlarkrt.MarshalResult("eventlog_read", rows, err)
}

// eventReadRow 是 eventlog_read 的一行输出（list[dict] 的元素）。
// 键名经 json tag 定义，与 internal/starlark MarshalValue 的 structToDict 对齐。
type eventReadRow struct {
	EventID     uint32 `json:"event_id" desc:"事件 ID"`
	TimeCreated string `json:"time_created" desc:"事件时间"`
	Provider    string `json:"provider" desc:"提供程序名称"`
	Level       string `json:"level" desc:"级别"`
	Message     string `json:"message" desc:"事件消息"`
	RecordID    uint64 `json:"record_id,omitempty" desc:"记录编号"`
	Computer    string `json:"computer,omitempty" desc:"计算机名"`
	ProcessID   uint32 `json:"process_id,omitempty" desc:"进程 ID"`
	ThreadID    uint32 `json:"thread_id,omitempty" desc:"线程 ID"`
}

// readEvents 用 wcorefx/evtx（Wevtapi）读指定日志最近 days 天的原始事件条目。
//
// 实现选择：复用 vendor 的 wcorefx/evtx（EvtQuery + EventHandles），原生 typed
// API、无子进程。查询 XML 由 internal/event.BuildTimeFilter 生成，days 过滤落在事件
// 日志服务侧（大日志（Security）不整读）。XP 运行时 wevtapi.dll 缺失——构建兼容
// （Go 1.20 nt51 386，动态装载），运行期经 IsAvailable 返回明确错误；证据拷贝仍走
// event.export（经典 advapi32 BackupEventLogW，XP 可用）。
//
// 不复用 wcorefx/evtx.Reader/UnmarshalXML：vendored 的 Reader 对 live 日志有缺陷
// （渲染输出为 UTF-16LE 未转 UTF-8；HexInt64 对 "0x…" Keywords 解析失败）。本包
// 自持渲染后的 UTF-16→UTF-8 转换与最小 XML 解析（只取本原语所需字段）。
func readEvents(logName string, days int) ([]eventReadRow, error) {
	if ok, err := evtx.IsAvailable(); err != nil || !ok {
		return nil, fmt.Errorf("requires wevtapi.dll (Windows Vista+): %w", err)
	}

	query := coreevent.BuildQueryXML(logName, coreevent.BuildTimeFilter(days, time.Now()))
	resultSet, err := evtx.EvtQuery(0, logName, query, evtx.EvtQueryChannelPath)
	if err != nil {
		return nil, fmt.Errorf("evt query %q: %w", logName, err)
	}
	defer resultSet.Close()

	var rows []eventReadRow
	renderBuf := make([]byte, 1<<16) // 64KB
	out := evtx.NewByteBuffer(len(renderBuf))

	for {
		handles, err := evtx.EventHandles(resultSet, 64)
		if err == evtx.ERROR_NO_MORE_ITEMS {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("evt next %q: %w", logName, err)
		}
		if len(handles) == 0 {
			break
		}
		for _, h := range handles {
			evt, rerr := renderEvent(h, &renderBuf, out)
			h.Close()
			if rerr != nil {
				// 单条渲染/解析失败跳过，不中断整次读取（与 evtx.Reader.Read 语义一致）。
				continue
			}
			rows = append(rows, rowFromEvent(evt))
		}
	}
	return rows, nil
}

// renderEvent 渲染单个事件句柄为 XML（UTF-16LE → UTF-8）并解析为 eventXML。
// 缓冲区不足时翻倍重试。wcorefx 把 ERROR_INSUFFICIENT_BUFFER 包装为
// internal/winapi.ErrInsufficientBuffer（internal 包不可导入），按稳定错误
// 前缀识别——vendored 依赖，消息串在仓库内固定。
func renderEvent(h evtx.EvtHandle, renderBuf *[]byte, out *evtx.ByteBuffer) (eventXML, error) {
	for attempt := 0; attempt < 8; attempt++ {
		out.Reset()
		err := evtx.RenderEventXML(h, *renderBuf, out)
		if err == nil {
			xmlData, derr := utf16ToUTF8(out.Bytes())
			if derr != nil {
				return eventXML{}, fmt.Errorf("utf16 decode: %w", derr)
			}
			xmlData = bytes.TrimRight(xmlData, "\x00")
			var evt eventXML
			if xerr := xml.Unmarshal(xmlData, &evt); xerr != nil {
				return eventXML{}, fmt.Errorf("parse event xml: %w", xerr)
			}
			return evt, nil
		}
		if !strings.HasPrefix(err.Error(), "insufficient buffer") {
			return eventXML{}, err
		}
		*renderBuf = make([]byte, len(*renderBuf)*2)
	}
	return eventXML{}, fmt.Errorf("event XML exceeds %d bytes", len(*renderBuf))
}

// utf16ToUTF8 将 EvtRender 输出的 UTF-16LE 字节转 UTF-8（无 BOM）。
func utf16ToUTF8(data []byte) ([]byte, error) {
	dec := unicode.UTF16(unicode.LittleEndian, unicode.IgnoreBOM).NewDecoder()
	out, _, err := transform.Bytes(dec, data)
	return out, err
}

// eventXML 是 eventlog_read 需要的原生事件 XML 子集。
// 不复用 wcorefx/evtx.UnmarshalXML：vendored 的 HexInt64 对 "0x…" Keywords 解析
// 失败（encoding/xml 按 base-10 ParseUint），故只解析本原语所需字段。
type eventXML struct {
	Provider    providerXML    `xml:"System>Provider"`
	EventID     eventIDXML     `xml:"System>EventID"`
	LevelRaw    uint8          `xml:"System>Level"`
	TimeCreated timeCreatedXML `xml:"System>TimeCreated"`
	RecordID    uint64         `xml:"System>EventRecordID"`
	Execution   executionXML   `xml:"System>Execution"`
	Channel     string         `xml:"System>Channel"`
	Computer    string         `xml:"System>Computer"`
	Level       string         `xml:"RenderingInfo>Level"`
	Message     string         `xml:"RenderingInfo>Message"`
}

type providerXML struct {
	Name string `xml:"Name,attr"`
}

type eventIDXML struct {
	ID uint32 `xml:",chardata"`
}

type executionXML struct {
	ProcessID uint32 `xml:"ProcessID,attr"`
	ThreadID  uint32 `xml:"ThreadID,attr"`
}

type timeCreatedXML struct {
	SystemTime time.Time
}

func (t *timeCreatedXML) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	attrs := struct {
		SystemTime string `xml:"SystemTime,attr"`
	}{}
	if err := d.DecodeElement(&attrs, &start); err != nil {
		return err
	}
	if attrs.SystemTime == "" {
		return nil
	}
	ts, err := time.Parse(time.RFC3339Nano, attrs.SystemTime)
	if err != nil {
		return err
	}
	t.SystemTime = ts
	return nil
}

// rowFromEvent 将 eventXML 映射为 eventReadRow。
// Level 优先用 RenderingInfo 显示名（evt.Level），缺失时回退 LevelRaw 的
// 标准级别名（与 wcorefx defaultWinMeta 映射一致）。
func rowFromEvent(evt eventXML) eventReadRow {
	row := eventReadRow{
		EventID:     evt.EventID.ID,
		TimeCreated: evt.TimeCreated.SystemTime.Local().Format("2006-01-02 15:04:05"),
		Provider:    evt.Provider.Name,
		Level:       evt.Level,
		Message:     evtx.RemoveWindowsLineEndings(evt.Message),
		RecordID:    evt.RecordID,
		Computer:    evt.Computer,
		ProcessID:   evt.Execution.ProcessID,
		ThreadID:    evt.Execution.ThreadID,
	}
	if row.Level == "" {
		row.Level = evtx.EventLevel(evt.LevelRaw).String()
	}
	return row
}
