package engine

import (
	"errors"
	"fmt"
	"path/filepath"

	"github.com/kitsch-9527/winir-toolbox/internal/kernel/fs"
	"go.starlark.net/starlark"
)

// ── copy/vss/walk/disk 七原语 builtin（Go 只留无状态原语）──────────────
//
// 全部无状态、无策略、无会话（快照 id 由 star 经 @lib:cache 持有）。普通包级
// BuiltinFunc（不依赖 env），actionBuiltinTable 直连。copy_fileex 三态不抛（{status,
// reason, warnings}）；vss_create 失败抛结构化 VSS_UNAVAILABLE；walk_filtered
// include=[] 抛 FILTER_EMPTY。均 EngageOnly=false（run 与 engage 都可用）。

// ── copy_fileex ─────────────────────────────────────────────────────────────

// starlarkCopyFileEx 原生复制（CopyFileExW + on_conflict/atomic/独占 rename）。
//
//	copy_fileex(source, dest, on_conflict="overwrite", atomic=False)
//
// -> {status:"copied"|"skipped"|"error", reason:str?, warnings:[str]}
//
// 不抛（三态；sharing_violation → {error, sharing_violation}，星据此触发环 2）。
func starlarkCopyFileEx(
	thread *starlark.Thread, fn *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var source, dest starlark.String
	onConflict := starlark.String("overwrite")
	atomic := false
	if err := starlark.UnpackArgs("copy_fileex", args, kwargs,
		"source", &source, "dest", &dest, "on_conflict?", &onConflict, "atomic?", &atomic); err != nil {
		return starlark.None, err
	}
	var oc fs.OnConflict
	switch string(onConflict) {
	case "overwrite":
		oc = fs.OnConflictOverwrite
	case "skip":
		oc = fs.OnConflictSkip
	case "error":
		oc = fs.OnConflictError
	default:
		return starlark.None, fmt.Errorf("copy_fileex: invalid on_conflict %q (want overwrite|skip|error)", string(onConflict))
	}

	res, err := fs.CopyFileEx(string(source), string(dest), oc, atomic)
	if err != nil {
		return starlark.None, fmt.Errorf("copy_fileex: %w", err)
	}

	d := starlark.NewDict(3)
	_ = d.SetKey(starlark.String("status"), starlark.String(res.Status))
	if res.Reason != "" {
		_ = d.SetKey(starlark.String("reason"), starlark.String(res.Reason))
	} else {
		_ = d.SetKey(starlark.String("reason"), starlark.None)
	}
	warnings := starlark.NewList(nil)
	for _, w := range res.Warnings {
		warnings.Append(starlark.String(w))
	}
	_ = d.SetKey(starlark.String("warnings"), warnings)
	return d, nil
}

// ── walk_filtered ────────────────────────────────────────────────────────────

// starlarkWalkFiltered external tool basename glob 过滤遍历。
//
//	walk_filtered(root, filter={include:["*"], exclude:[], max_size_mb:0, max_age:0, recursive:False})
//
// -> [{path, size, mtime}]
//
// include=[] → 结构化错误 FILTER_EMPTY（usage）。
func starlarkWalkFiltered(
	thread *starlark.Thread, fn *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var root starlark.String
	var filter *starlark.Dict
	if err := starlark.UnpackArgs("walk_filtered", args, kwargs,
		"root", &root, "filter?", &filter); err != nil {
		return starlark.None, err
	}
	spec, err := parseFilterSpec(filter)
	if err != nil {
		return starlark.None, err
	}
	entries, err := fs.WalkFiltered(string(root), spec)
	if err != nil {
		if errors.Is(err, fs.ErrFilterEmpty) {
			return starlark.None, NewStructuredError("FILTER_EMPTY", "usage",
				map[string]string{"include": "empty"})
		}
		return starlark.None, fmt.Errorf("walk_filtered: %w", err)
	}

	list := starlark.NewList(nil)
	for _, e := range entries {
		d := starlark.NewDict(3)
		_ = d.SetKey(starlark.String("path"), starlark.String(e.Path))
		_ = d.SetKey(starlark.String("size"), starlark.MakeInt64(e.Size))
		_ = d.SetKey(starlark.String("mtime"), starlark.String(e.ModTime.Format("2006-01-02 15:04:05")))
		list.Append(d)
	}
	return list, nil
}

// parseFilterSpec 把 star filter dict 解析为 fs.FilterSpec（键缺省走 FilterSpec 零值
// 语义：Include nil → ["*"]；显式 include=[] → 传空 slice → WalkFiltered 报 FILTER_EMPTY）。
func parseFilterSpec(d *starlark.Dict) (fs.FilterSpec, error) {
	var spec fs.FilterSpec
	if d == nil {
		return spec, nil
	}
	if v, ok, _ := d.Get(starlark.String("include")); ok {
		list, err := stringListValue(v)
		if err != nil {
			return spec, fmt.Errorf("walk_filtered: include: %w", err)
		}
		spec.Include = list
	}
	if v, ok, _ := d.Get(starlark.String("exclude")); ok {
		list, err := stringListValue(v)
		if err != nil {
			return spec, fmt.Errorf("walk_filtered: exclude: %w", err)
		}
		spec.Exclude = list
	}
	if v, ok, _ := d.Get(starlark.String("max_size_mb")); ok {
		n, err := int64Value(v)
		if err != nil {
			return spec, fmt.Errorf("walk_filtered: max_size_mb: %w", err)
		}
		spec.MaxSizeMB = n
	}
	if v, ok, _ := d.Get(starlark.String("max_age")); ok {
		n, err := int64Value(v)
		if err != nil {
			return spec, fmt.Errorf("walk_filtered: max_age: %w", err)
		}
		spec.MaxAgeDays = n
	}
	if v, ok, _ := d.Get(starlark.String("recursive")); ok {
		b, ok := v.(starlark.Bool)
		if !ok {
			return spec, fmt.Errorf("walk_filtered: recursive: got %s, want bool", v.Type())
		}
		spec.Recursive = bool(b)
	}
	return spec, nil
}

// ── vss_create / vss_delete / vss_map ────────────────────────────────────────

// starlarkVSSCreate 创建 VSS 快照，返回 id 字符串给 star 持有。
//
//	vss_create(vol) -> str id
//
// 失败 → 结构化错误 VSS_UNAVAILABLE（runtime）。Go 侧不保留快照对象——star 持 id，
// vss_map 按 id 重建 provider，vss_delete 按 id 删除。
func starlarkVSSCreate(
	thread *starlark.Thread, fn *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var vol starlark.String
	if err := starlark.UnpackArgs("vss_create", args, kwargs, "vol", &vol); err != nil {
		return starlark.None, err
	}
	snap, err := fs.NewVSSSnapshot()
	if err != nil {
		return starlark.None, vssUnavailableError(string(vol), err)
	}
	snap.SetDrive(string(vol))
	if err := snap.Create(); err != nil {
		return starlark.None, vssUnavailableError(string(vol), err)
	}
	id := snap.SnapshotID()
	if id == "" {
		// 快照已建但 id 解析失败 → 删除避免泄漏（star 无 id 可删）。
		_ = snap.Close()
		return starlark.None, vssUnavailableError(string(vol), fmt.Errorf("snapshot id empty after create"))
	}
	return starlark.String(id), nil
}

func vssUnavailableError(vol string, err error) error {
	return NewStructuredError("VSS_UNAVAILABLE", "runtime",
		map[string]string{"vol": vol, "msg": err.Error()})
}

// starlarkVSSDelete 按 id 删除快照（vssadmin delete shadows /shadow=<id> /quiet）。
//
//	vss_delete(id) -> None
func starlarkVSSDelete(
	thread *starlark.Thread, fn *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var id starlark.String
	if err := starlark.UnpackArgs("vss_delete", args, kwargs, "id", &id); err != nil {
		return starlark.None, err
	}
	if err := fs.VSSDeleteByID(string(id)); err != nil {
		return starlark.None, fmt.Errorf("vss_delete: %w", err)
	}
	return starlark.None, nil
}

// starlarkVSSMap 按 id 恢复快照 provider，把原始路径映射到快照路径。
//
//	vss_map(id, path) -> str snapshot_path // \\?\GLOBALROOT\Device\...
func starlarkVSSMap(
	thread *starlark.Thread, fn *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var id, path starlark.String
	if err := starlark.UnpackArgs("vss_map", args, kwargs, "id", &id, "path", &path); err != nil {
		return starlark.None, err
	}
	snap, err := fs.NewVSSSnapshotByID(string(id), filepath.VolumeName(string(path)), nil)
	if err != nil {
		return starlark.None, fmt.Errorf("vss_map: %w", err)
	}
	sp, err := snap.GetPath(string(path))
	if err != nil {
		return starlark.None, fmt.Errorf("vss_map: %w", err)
	}
	return starlark.String(sp), nil
}

// ── vss_list ────────────────────────────────────────────────────────────────

// starlarkVSSList 枚举卷上全部 VSS 快照（只读诊断；无人监督崩溃残留审计入口）。
//
//	vss_list() -> [{id, device_path, volume}]
//
// 失败 → 结构化错误（VSS_UNAVAILABLE / 命令错误）。不自动删除——无法可靠区分
// "本会话创建"与"系统原有/还原点"，自动清理有误删风险（宁多勿漏）。
func starlarkVSSList(
	thread *starlark.Thread, fn *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	if err := starlark.UnpackArgs("vss_list", args, kwargs); err != nil {
		return starlark.None, err
	}
	shadows, err := fs.VSSListShadows()
	if err != nil {
		return starlark.None, fmt.Errorf("vss_list: %w", err)
	}
	list := starlark.NewList(nil)
	for _, s := range shadows {
		d := starlark.NewDict(3)
		_ = d.SetKey(starlark.String("id"), starlark.String(s.ID))
		_ = d.SetKey(starlark.String("device_path"), starlark.String(s.DevicePath))
		_ = d.SetKey(starlark.String("volume"), starlark.String(s.Volume))
		list.Append(d)
	}
	return list, nil
}

// ── disk_free ────────────────────────────────────────────────────────────────

// starlarkDiskFree 返回卷上可用字节数（GetDiskFreeSpaceEx）。
//
//	disk_free(vol) -> int bytes
func starlarkDiskFree(
	thread *starlark.Thread, fn *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var vol starlark.String
	if err := starlark.UnpackArgs("disk_free", args, kwargs, "vol", &vol); err != nil {
		return starlark.None, err
	}
	free, err := fs.DiskFree(string(vol))
	if err != nil {
		return starlark.None, fmt.Errorf("disk_free: %w", err)
	}
	return starlark.MakeUint64(free), nil
}

// ── 值转换辅助 ───────────────────────────────────────────────────────────────

// stringListValue 把 starlark list of string 转 []string。
func stringListValue(v starlark.Value) ([]string, error) {
	l, ok := v.(*starlark.List)
	if !ok {
		return nil, fmt.Errorf("got %s, want list", v.Type())
	}
	out := make([]string, 0, l.Len())
	for i := 0; i < l.Len(); i++ {
		s, ok := starlark.AsString(l.Index(i))
		if !ok {
			return nil, fmt.Errorf("element %d: got %s, want string", i, l.Index(i).Type())
		}
		out = append(out, s)
	}
	return out, nil
}

// int64Value 把 starlark int 转 int64。
func int64Value(v starlark.Value) (int64, error) {
	i, ok := v.(starlark.Int)
	if !ok {
		return 0, fmt.Errorf("got %s, want int", v.Type())
	}
	n, ok := i.Int64()
	if !ok {
		return 0, fmt.Errorf("int overflow: %s", i.String())
	}
	return n, nil
}
