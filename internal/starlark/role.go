// Package starlark — capability role of an action.
//
// Role 是 action 交付期的能力角色（capability profile 判定）：
// 判定「纯执行器可跑」（toolbox-run run 的 SetRun builtin 子集）还是「需要编排侧」
// （SetEngage，toolbox-engage collect / 双击 auto-mode）。
//
// 常量与判定放 internal/starlark（而非 internal/engine）——compile-star（打包派生 profile）与
// internal/engine（运行时守卫）都 import internal/starlark，但 compile-star 不许 import internal/engine
// （避免依赖环）。与 ActionBuiltinCatalog 同包，共享同一名册事实来源。
package starlark

// ActionRole 是 action 的交付期能力角色。
//
//	"" = 未知（遗留 bundle / 不可判定）→ 运行时保守按 engage
//	"run" = 纯执行器安全（SetRun builtin 子集足够）
//	"engage" = 需要编排侧 / SetEngage
type ActionRole string

const (
	// RoleUnknown 表示角色未知（旧工具打包、无 Role 字段）——运行时保守当作 engage。
	RoleUnknown ActionRole = ""
	// RoleRun 表示 SetRun（纯执行器）可跑。
	RoleRun ActionRole = "run"
	// RoleEngage 表示需要 SetEngage（编排侧）。
	RoleEngage ActionRole = "engage"
)

// IsEngageRole 报告存储的角色是否要求编排侧。未知（""）保守当作 engage：
// 交付者宁可因角色未知而走 toolbox-engage，也不该在 run 下因缺编排 builtin 深度失败。
// 唯一允许 run 的是显式 RoleRun。
func IsEngageRole(role string) bool {
	return role != string(RoleRun)
}
