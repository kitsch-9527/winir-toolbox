package event

// EvtType 定义日志类型枚举
type EvtType string

// 日志类型枚举值
const (
	EvtTypeSystem      EvtType = "System"          // 系统日志
	EvtTypeApplication EvtType = "Application"     // 应用程序日志
	EvtTypeSecurity    EvtType = "Security"        // 安全日志
	EvtTypeSetup       EvtType = "Setup"           // 安装日志
	EvtTypeForwarded   EvtType = "ForwardedEvents" // 转发事件日志
)

// 事件类型映射表
var EvtTypeMap = map[int]EvtType{
	1: EvtTypeSystem,
	2: EvtTypeApplication,
	3: EvtTypeSecurity,
	4: EvtTypeSetup,
	5: EvtTypeForwarded,
}
