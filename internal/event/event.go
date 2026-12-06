package event

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	wcorefx "github.com/kitsch-9527/wcorefx/evtx"
	"github.com/kitsch-9527/wcorefx/sysinfo"
)

// BuildTimeFilter builds a time-filtered XPath selector for Event Log queries.
// days <= 0 means no time filter (select all).
func BuildTimeFilter(days int, now time.Time) string {
	if days <= 0 {
		return "*"
	}
	startTime := now.UTC().AddDate(0, 0, -days)
	startTimeStr := startTime.Format("2006-01-02T15:04:05.000Z")
	return fmt.Sprintf("*[System[TimeCreated[@SystemTime >= '%s']]]", startTimeStr)
}

// BuildQueryXML builds the Event Log query XML with the given channel and XPath selector.
func BuildQueryXML(channel string, selectClause string) string {
	return fmt.Sprintf(`<QueryList>
    <Query Id="0" Path="%[1]s">
        <Select Path="%[1]s">%[2]s</Select>
    </Query>
</QueryList>`, channel, selectClause)
}

// ExportLogsToEvents 导出指定事件日志到 .evtx 文件（兼容入口，忽略 filtered）。
//
// evType - 日志类型（System/Application/Security/Setup/ForwardedEvents）
// days - 导出最近几天的日志（Vista+ 生效；XP 因经典 API 无过滤能力导出全部）
// outFileStr - 输出 .evtx 文件路径
func ExportLogsToEvents(evType EvtType, days int, outFileStr string) error {
	_, err := ExportLogsToEventsFiltered(evType, days, outFileStr)
	return err
}

// ExportLogsToEventsFiltered 导出事件日志，并报告 days 时间过滤是否真正生效。
// Vista+ 用 wevtapi EvtExportLog + XPath 时间过滤（BuildTimeFilter）；
// XP/2003 或过滤失败时退回 BackupEventLogW 全量导出（filtered=false）。
func ExportLogsToEventsFiltered(evType EvtType, days int, outFileStr string) (filtered bool, err error) {
	if dir := filepath.Dir(outFileStr); dir != "" {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return false, fmt.Errorf("create output dir: %w", err)
		}
	}
	if days > 0 {
		if v, verr := sysinfo.OSVersion(); verr == nil && v.AtLeast(6, 0, 0) {
			query := BuildTimeFilter(days, time.Now())
			exportErr := wcorefx.ExportLog(0, string(evType), outFileStr, query,
				wcorefx.EvtExportLogChannelPath|wcorefx.EvtExportLogOverwrite|wcorefx.EvtExportLogTolerateQueryErrors)
			if exportErr == nil {
				return true, nil
			}
			// 过滤导出失败 → 退回经典全量导出；filtered=false 让调用方如实报告。
			// EvtExportLog 可能已建出半截目标文件，BackupEventLogW 对已存在文件会失败。
			_ = os.Remove(outFileStr)
			if cerr := wcorefx.ClassicExportLog(string(evType), outFileStr); cerr != nil {
				return false, fmt.Errorf("EvtExportLog: %v; backup fallback: %w", exportErr, cerr)
			}
			return false, nil
		}
	}
	return false, wcorefx.ClassicExportLog(string(evType), outFileStr)
}
