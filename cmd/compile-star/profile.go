package main

import (
	"path"
	"sort"
	"strings"

	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
)

// engageModuleKeys 是触及 EngageOnly builtin 的模块 canonical key 集合
// （capability profile 判定）。
//
// 判据是**模块级**而非 builtin 裸引用级：@std:out（tools/out.star）结构上引用了
// out_csv/out_json/out_text（wrapper 体内），但其 run 安全方法（table/csv_stdout/
// json_stdout）占主导——把 out.star 判为 engage 会误伤任何只加载 @std:out 的 action
// （含 cli）。只有下面这些模块在正常路径上真正切入 EngageOnly builtin。集合诚实性由
// TestEngageModuleSync_OnRepoTree 门禁（读真实仓库树）与 profile 集成测试锁定。
var engageModuleKeys = map[string]bool{
	starlarkrt.CanonicalKey(starlarkrt.StdlibRepo, "tools/report.star"):       true, // @std:report → out.json + finalize_manifest
	starlarkrt.CanonicalKey(starlarkrt.OfficialRepo, "official/run.star"):     true, // @lib:run → @std:report + out.json
	starlarkrt.CanonicalKey(starlarkrt.OfficialRepo, "official/collect.star"): true, // @lib:collect → @std:report
	starlarkrt.CanonicalKey(starlarkrt.OfficialRepo, "official/enrich.star"):  true, // @lib:enrich → out.json
}

// CapabilityProfile 是 action 的能力 profile 派生结果。
type CapabilityProfile struct {
	Role       starlarkrt.ActionRole
	Needs      []string // 触及的 EngageOnly builtin 名（诊断；进 Bundle.Needs）
	EngageMods []string // 触及的 engage-bearing 模块 canonical key（诊断）
}

// engageSinks 把 EngageOnly builtin 名映射到其在 star 侧的触达质点：
// - out_json/out_csv/out_text 经 @std:out 的委托方法 out.json/out.csv/out.text 触达
// （engage 模块不直接写裸 builtin，而经 out.* 走）
// - finalize_manifest 由 @std:report.finalize 直接调裸 builtin（tools/report.star:170）
//
// 用于 init 期/测试判断「EngageOnly builtin 是否真的被 engage 集合覆盖」——处理
// out.json→out_json 的委托间接层，避免把裸字符串匹配误判为完备。
var engageSinks = map[string]string{
	"out_json":          "out.json",
	"out_csv":           "out.csv",
	"out_text":          "out.text",
	"finalize_manifest": "finalize_manifest",
}

// capabilityProfile 判定 action 的能力角色（candidate-capability）。
//
// ⚠️ 门控规则 = 「入口直载门」（用户确认）：role=engage 仅当**入口模块（main.star）
// 的直接 load 集合**命中编排接缝（engageModuleKeys）。这是刻意的、非全传递——
// 实测发现全传递闭包会把 cli 误判为 engage：cli 的 svc/startup 子命令经共享产品模块
// （//action/*/product.star → //lib/registry/reg_export.star → @lib:run）结构上 load 到
// 编排模块，但 cli 运行时从不调用编排 builtin（打包后的 cli.tbp 在 SetRun 下实测可跑）。
// 复合 action 在 main.star 直载并调用 run()/collect() 等 → engage；cli 只 cli.execute → run。
//
// Needs（诊断）在 engage 命中时，从直载到的编排模块做少量传递，收集触达的
// EngageOnly builtin（含 out.* 委托间接层）。
//
// 标签解析与候选展开复用 loader 同一套规则（extractLoadLabels / ParseLabel /
// FlatCandidates），保证 profile 与实际执行器的导航一致。project 源码来自 walkProject
// （已在 pack 内跑过），@std/@lib 来自 collectStdlib/collectOfficial —— 三者均已收进
// pack，profile 不重新读盘。
func capabilityProfile(sourceByKey map[string]string, entryKey string) CapabilityProfile {
	entrySrc, ok := sourceByKey[entryKey]
	if !ok {
		return CapabilityProfile{Role: starlarkrt.RoleRun}
	}

	// 1. 解析入口的直接 load → 编排模块（命中即 engage）。
	var directEngage []string
	for _, ck := range directLoadKeys(sourceByKey, entryKey, entrySrc) {
		if engageModuleKeys[ck] {
			directEngage = append(directEngage, ck)
		}
	}

	role := starlarkrt.RoleRun
	if len(directEngage) == 0 {
		return CapabilityProfile{Role: role}
	}
	role = starlarkrt.RoleEngage

	// 2. Needs：从直载到的编排模块出发传递，收集触达的 EngageOnly 质点（诊断）。
	needs := make(map[string]bool)
	reached := map[string]bool{}
	queue := append([]string{}, directEngage...)
	reached[entryKey] = true
	for _, e := range directEngage {
		reached[e] = true
	}
	for len(queue) > 0 {
		key := queue[0]
		queue = queue[1:]
		src := sourceByKey[key]
		if engageModuleKeys[key] {
			for _, name := range starlarkrt.EngageOnlyNames() {
				if strings.Contains(src, name) || strings.Contains(src, engageSinks[name]) {
					needs[name] = true
				}
			}
		}
		for _, ck := range directLoadKeys(sourceByKey, key, src) {
			if !reached[ck] {
				reached[ck] = true
				queue = append(queue, ck)
			}
		}
	}

	return CapabilityProfile{
		Role:       role,
		Needs:      sortedKeys(needs),
		EngageMods: directEngage,
	}
}

// directLoadKeys 解析 src（模块）的全部 load 标签 → 解析出的 canonical key 集合
// （在 sourceByKey 中存在的才返回）。与 loader 的候选展开规则一致。
func directLoadKeys(sourceByKey map[string]string, key, src string) []string {
	var keys []string
	repo, rel := unkey(key)
	importerDir := repoRelDir(repo, rel)
	labels, err := extractLoadLabels(src)
	if err != nil {
		return nil // 解析失败由 walkProject/pack 已拦；profile 保守返回空
	}
	for _, label := range labels {
		l, err := starlarkrt.ParseLabel(label, importerDir)
		if err != nil {
			continue
		}
		cands := []string{l.Path}
		if l.Flat != "" {
			cands, err = l.FlatCandidates()
			if err != nil {
				continue
			}
		}
		for _, cand := range cands {
			ck := starlarkrt.CanonicalKey(l.Repo, cand)
			if _, ok := sourceByKey[ck]; ok {
				keys = append(keys, ck)
			}
		}
	}
	return keys
}

// buildSourceMap 汇总 project/@std/@lib 三路源码为 canonical key → 源码映射。
// pack 已分别收集，这里只重键（不进内容）。
func buildSourceMap(project map[string]string, stdlib, official map[string]string) map[string]string {
	srcs := make(map[string]string, len(project)+len(stdlib)+len(official))
	for rel, s := range project {
		srcs[starlarkrt.CanonicalKey("", rel)] = s
	}
	for rel, s := range stdlib {
		srcs[starlarkrt.CanonicalKey(starlarkrt.StdlibRepo, rel)] = s
	}
	for rel, s := range official {
		srcs[starlarkrt.CanonicalKey(starlarkrt.OfficialRepo, rel)] = s
	}
	return srcs
}

// unkey 把 canonical key（"repo//path"）拆回 repo 与仓库内相对路径。
func unkey(key string) (repo, rel string) {
	if i := strings.Index(key, "//"); i >= 0 {
		return key[:i], key[i+2:]
	}
	return "", key
}

// repoRelDir 返回仓库内模块的相对目录（importerDir，供相对标签解析），
// 与 loader 的 path.Dir(currentPath) 一致。
func repoRelDir(repo, rel string) string {
	dir := path.Dir(rel)
	if dir == "." || dir == "/" {
		return ""
	}
	return dir
}

// sortedKeys 返回 map 键的字典序切片（Needs/EngageMods 确定性输出）。
func sortedKeys(m map[string]bool) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
