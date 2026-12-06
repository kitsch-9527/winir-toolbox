package engine

import (
	"fmt"
	"strings"

	"github.com/kitsch-9527/winir-toolbox/internal/common"
	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
)

// guardEngageRoleUnderRun 是「入口前」能力角色守卫（candidate-capability）：
// 在 SetRun（toolbox-run run，纯执行器）下运行 role=engage 的 .tbp 时，于惰性
// missing-builtin 路径之前给出可操作错误（"请用 toolbox-engage"）。
//
// 只拦截 SetRun + 非 run 角色：SetEngage（auto-mode/collect/engage）恒放行；run 角色
// 两 set 都放行；.star/.starc（非 TBP 入口，dev 模式）不受 gate。Role==""（遗留/未知）
// 被 IsEngageRole 保守当作 engage 拦截。
//
// 返回 (blocked, err)：false 时不拦（继续执行）；true 时 err 为可操作错误。
func guardEngageRoleUnderRun(env *StarlarkEnv, plan RunPlan) (bool, error) {
	if plan.EntryKind != RunEntryKindTBP {
		return false, nil // 仅 .tbp 容器带存储的角色；dev 源码不受 gate
	}
	if env.set != SetRun {
		return false, nil // 编排侧/auto-mode（SetEngage）恒可跑任意剧本
	}
	if starlarkrt.IsEngageRole(plan.Role) {
		return true, errEngageOnlyBundleUnderRun(env, plan)
	}
	return false, nil
}

// errEngageOnlyBundleUnderRun 构造 role=engage 的 .tbp 在纯执行器下运行的可操作双语错误。
func errEngageOnlyBundleUnderRun(env *StarlarkEnv, plan RunPlan) error {
	needs := ""
	if len(plan.Needs) > 0 {
		needs = "（依赖编排 builtin: " + strings.Join(plan.Needs, ", ") + "）"
	}
	return fmt.Errorf("%s",
		(common.LocalizedText{
			"zh": fmt.Sprintf("该 .tbp 剧本的能力角色是 engage%s，不可用 toolbox-run run 执行（run 仅支持 run 角色）。请改用 toolbox-engage collect %s 或在双击 auto-mode 下运行。",
				needs, plan.CanonicalEntry),
			"en": fmt.Sprintf("this .tbp bundle is role=engage%s and cannot run under the pure runner (toolbox-run run). Use toolbox-engage collect %s or run via double-click auto-mode.",
				needs, plan.CanonicalEntry),
		}).PickLang(env.lang))
}
