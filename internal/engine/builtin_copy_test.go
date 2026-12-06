package engine

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"go.starlark.net/starlark"
	"golang.org/x/sys/windows"
)

// ── 辅助 ────────────────────────────────────────────────────────────────────

// dictStr 从 dict 取 string key（测试断言辅助）。
func dictStr(t *testing.T, d *starlark.Dict, key string) string {
	t.Helper()
	v, ok, _ := d.Get(starlark.String(key))
	if !ok {
		t.Fatalf("dict missing key %q", key)
	}
	s, ok := v.(starlark.String)
	if !ok {
		t.Fatalf("key %q = %s, want string", key, v.Type())
	}
	return string(s)
}

// unusedDriveLetter 返回一个当前未挂载的盘符（用于 vss_create 失败测试）。
func unusedDriveLetter(t *testing.T) string {
	t.Helper()
	const alphabet = "CDEFGHIJKLMNOPQRSTUVWXYZ"
	for _, c := range alphabet {
		drive := string(c) + ":"
		if _, err := os.Stat(drive + `\`); os.IsNotExist(err) {
			return drive
		}
	}
	t.Skip("no unused drive letter available")
	return ""
}

// structuredCode 提取错误的 StructuredError.Code（无则返回空串）。
func structuredCode(err error) string {
	var se *StructuredError
	if errors.As(err, &se) {
		return se.Code
	}
	return ""
}

// callBuiltinKw 调用带 kwargs 的 builtin 并忽略错误（失败即 Fatal）。
func callBuiltinKw(t *testing.T, env *StarlarkEnv, name string, args []starlark.Value, kwargs []starlark.Tuple) starlark.Value {
	t.Helper()
	v, err := callBuiltinKwargs(t, env, name, args, kwargs)
	if err != nil {
		t.Fatalf("call %q: %v", name, err)
	}
	return v
}

// ── copy_fileex ──────────────────────────────────────────────────────────────

// TestCopyFileEx_Overwrite 契约：overwrite 直拷，status=copied，内容一致。
func TestCopyFileEx_Overwrite(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv: %v", err)
	}
	src := filepath.Join(t.TempDir(), "src.txt")
	dst := filepath.Join(t.TempDir(), "dst.txt")
	if err := os.WriteFile(src, []byte("hello"), 0644); err != nil {
		t.Fatalf("write src: %v", err)
	}

	v := callBuiltin(t, env, "copy_fileex", starlark.String(src), starlark.String(dst))
	d, ok := v.(*starlark.Dict)
	if !ok {
		t.Fatalf("copy_fileex 应返回 dict, got %s", v.Type())
	}
	if dictStr(t, d, "status") != "copied" {
		t.Fatalf("status = %q, want copied", dictStr(t, d, "status"))
	}
	data, err := os.ReadFile(dst)
	if err != nil {
		t.Fatalf("read dst: %v", err)
	}
	if string(data) != "hello" {
		t.Fatalf("dst content = %q, want hello", string(data))
	}
}

// TestCopyFileEx_Skip_Existing 契约：dst 已存在 + skip → {skipped, dest_exists}，dst 不变。
func TestCopyFileEx_Skip_Existing(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv: %v", err)
	}
	src := filepath.Join(t.TempDir(), "src.txt")
	dst := filepath.Join(t.TempDir(), "dst.txt")
	if err := os.WriteFile(src, []byte("new"), 0644); err != nil {
		t.Fatalf("write src: %v", err)
	}
	if err := os.WriteFile(dst, []byte("old"), 0644); err != nil {
		t.Fatalf("write dst: %v", err)
	}

	v := callBuiltinKw(t, env, "copy_fileex",
		[]starlark.Value{starlark.String(src), starlark.String(dst)},
		[]starlark.Tuple{{starlark.String("on_conflict"), starlark.String("skip")}})
	d := v.(*starlark.Dict)
	if dictStr(t, d, "status") != "skipped" {
		t.Fatalf("status = %q, want skipped", dictStr(t, d, "status"))
	}
	if dictStr(t, d, "reason") != "dest_exists" {
		t.Fatalf("reason = %q, want dest_exists", dictStr(t, d, "reason"))
	}
	data, _ := os.ReadFile(dst)
	if string(data) != "old" {
		t.Fatalf("dst 内容应保持 old, got %q", string(data))
	}
}

// TestCopyFileEx_Error_Existing 契约：dst 已存在 + error → {error, dest_exists}。
func TestCopyFileEx_Error_Existing(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv: %v", err)
	}
	src := filepath.Join(t.TempDir(), "src.txt")
	dst := filepath.Join(t.TempDir(), "dst.txt")
	if err := os.WriteFile(src, []byte("new"), 0644); err != nil {
		t.Fatalf("write src: %v", err)
	}
	if err := os.WriteFile(dst, []byte("old"), 0644); err != nil {
		t.Fatalf("write dst: %v", err)
	}

	v := callBuiltinKw(t, env, "copy_fileex",
		[]starlark.Value{starlark.String(src), starlark.String(dst)},
		[]starlark.Tuple{{starlark.String("on_conflict"), starlark.String("error")}})
	d := v.(*starlark.Dict)
	if dictStr(t, d, "status") != "error" {
		t.Fatalf("status = %q, want error", dictStr(t, d, "status"))
	}
	if dictStr(t, d, "reason") != "dest_exists" {
		t.Fatalf("reason = %q, want dest_exists", dictStr(t, d, "reason"))
	}
}

// TestCopyFileEx_SharingViolation 契约：源被独占锁 → {error, sharing_violation}（不抛，
// 星据此触发环 2）。
func TestCopyFileEx_SharingViolation(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv: %v", err)
	}
	src := filepath.Join(t.TempDir(), "locked.txt")
	dst := filepath.Join(t.TempDir(), "dst.txt")
	if err := os.WriteFile(src, []byte("data"), 0644); err != nil {
		t.Fatalf("write src: %v", err)
	}
	// 独占打开源（share mode=0）——后续任何 open 都会共享冲突。
	srcPtr, err := windows.UTF16PtrFromString(src)
	if err != nil {
		t.Fatalf("UTF16PtrFromString: %v", err)
	}
	h, err := windows.CreateFile(srcPtr, windows.GENERIC_READ, 0, nil,
		windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		t.Fatalf("CreateFile exclusive lock: %v", err)
	}
	defer windows.CloseHandle(h)

	v := callBuiltin(t, env, "copy_fileex", starlark.String(src), starlark.String(dst))
	d := v.(*starlark.Dict)
	if dictStr(t, d, "status") != "error" {
		t.Fatalf("status = %q, want error", dictStr(t, d, "status"))
	}
	if dictStr(t, d, "reason") != "sharing_violation" {
		t.Fatalf("reason = %q, want sharing_violation", dictStr(t, d, "reason"))
	}
}

// TestCopyFileEx_SrcMissing 契约：源不存在 → {error, src_not_found}（不抛）。
func TestCopyFileEx_SrcMissing(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv: %v", err)
	}
	src := filepath.Join(t.TempDir(), "nope.txt")
	dst := filepath.Join(t.TempDir(), "dst.txt")
	v := callBuiltin(t, env, "copy_fileex", starlark.String(src), starlark.String(dst))
	d := v.(*starlark.Dict)
	if dictStr(t, d, "status") != "error" {
		t.Fatalf("status = %q, want error", dictStr(t, d, "status"))
	}
	if dictStr(t, d, "reason") != "src_not_found" {
		t.Fatalf("reason = %q, want src_not_found", dictStr(t, d, "reason"))
	}
}

// ── walk_filtered ────────────────────────────────────────────────────────────

// TestWalkFiltered_Basic 契约：默认 filter 列出直接子文件，条目含 path/size/mtime。
func TestWalkFiltered_Basic(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv: %v", err)
	}
	base := t.TempDir()
	if err := os.WriteFile(filepath.Join(base, "a.log"), []byte("111"), 0644); err != nil {
		t.Fatalf("write a.log: %v", err)
	}
	if err := os.WriteFile(filepath.Join(base, "b.log"), []byte("22222"), 0644); err != nil {
		t.Fatalf("write b.log: %v", err)
	}

	v := callBuiltin(t, env, "walk_filtered", starlark.String(base))
	l, ok := v.(*starlark.List)
	if !ok {
		t.Fatalf("walk_filtered 应返回 list, got %s", v.Type())
	}
	if l.Len() != 2 {
		t.Fatalf("entries = %d, want 2", l.Len())
	}
	for i := 0; i < l.Len(); i++ {
		d, ok := l.Index(i).(*starlark.Dict)
		if !ok {
			t.Fatalf("entry %d = %s, want dict", i, l.Index(i).Type())
		}
		for _, k := range []string{"path", "size", "mtime"} {
			if _, found, _ := d.Get(starlark.String(k)); !found {
				t.Errorf("entry %d 缺 key %q", i, k)
			}
		}
	}
}

// TestWalkFiltered_EmptyInclude 契约：include=[] → 结构化错误 FILTER_EMPTY（usage）。
func TestWalkFiltered_EmptyInclude(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv: %v", err)
	}
	filter := starlark.NewDict(1)
	_ = filter.SetKey(starlark.String("include"), starlark.NewList(nil))
	_, err = callBuiltinKwargs(t, env, "walk_filtered",
		[]starlark.Value{starlark.String(t.TempDir())},
		[]starlark.Tuple{{starlark.String("filter"), filter}})
	if err == nil {
		t.Fatal("include=[] 应报错")
	}
	if code := structuredCode(err); code != "FILTER_EMPTY" {
		t.Fatalf("error code = %q, want FILTER_EMPTY (err=%v)", code, err)
	}
}

// TestWalkFiltered_NonRecursive 契约：缺省 recursive=False → 不列子目录文件。
func TestWalkFiltered_NonRecursive(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv: %v", err)
	}
	base := t.TempDir()
	if err := os.WriteFile(filepath.Join(base, "top.txt"), []byte("x"), 0644); err != nil {
		t.Fatalf("write top: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(base, "sub"), 0755); err != nil {
		t.Fatalf("mkdir sub: %v", err)
	}
	if err := os.WriteFile(filepath.Join(base, "sub", "deep.txt"), []byte("y"), 0644); err != nil {
		t.Fatalf("write deep: %v", err)
	}

	v := callBuiltin(t, env, "walk_filtered", starlark.String(base))
	l := v.(*starlark.List)
	if l.Len() != 1 {
		t.Fatalf("非递归 entries = %d, want 1", l.Len())
	}
}

// ── vss_create / vss_delete / vss_map ────────────────────────────────────────

// TestVSSCreate_Failure 契约：不存在的卷 → 结构化错误 VSS_UNAVAILABLE（抛）。
// 2026-08-16：真实 vssadmin create shadow 会触发杀软 AV/EDR 拦截（创建操作系统数据库镜像规则）
// + 本机挂起——RUN_VSS_LIVE=1 才跑（go test ./... 缺省零 AV；未设则跳过）。
func TestVSSCreate_Failure(t *testing.T) {
	if os.Getenv("RUN_VSS_LIVE") == "" {
		t.Skip("RUN_VSS_LIVE=1 才跑真实 vssadmin create（触发杀软 AV/EDR，缺省跳过）")
	}
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv: %v", err)
	}
	vol := unusedDriveLetter(t)
	_, err = callBuiltinResult(t, env, "vss_create", starlark.String(vol))
	if err == nil {
		t.Fatalf("vss_create(%s) 应失败", vol)
	}
	if code := structuredCode(err); code != "VSS_UNAVAILABLE" {
		t.Fatalf("error code = %q, want VSS_UNAVAILABLE (err=%v)", code, err)
	}
}

// TestVSSMap_EmptyID 契约：空 id → 报错。
func TestVSSMap_EmptyID(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv: %v", err)
	}
	if _, err := callBuiltinResult(t, env, "vss_map",
		starlark.String(""), starlark.String(`C:\file.txt`)); err == nil {
		t.Fatal("vss_map(空 id) 应报错")
	}
}

// TestVSSDelete_EmptyID 契约：空 id → 报错。
func TestVSSDelete_EmptyID(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv: %v", err)
	}
	if _, err := callBuiltinResult(t, env, "vss_delete", starlark.String("")); err == nil {
		t.Fatal("vss_delete(空 id) 应报错")
	}
}

// ── disk_free ────────────────────────────────────────────────────────────────

// TestDiskFree_Positive 契约：当前卷 disk_free 返回正字节数。
func TestDiskFree_Positive(t *testing.T) {
	env, err := NewStarlarkEnv("en")
	if err != nil {
		t.Fatalf("NewStarlarkEnv: %v", err)
	}
	vol := filepath.VolumeName(t.TempDir())
	if vol == "" {
		t.Fatal("test temp dir has no volume")
	}
	v := callBuiltin(t, env, "disk_free", starlark.String(vol))
	i, ok := v.(starlark.Int)
	if !ok {
		t.Fatalf("disk_free 应返回 int, got %s", v.Type())
	}
	n, ok := i.Int64()
	if !ok || n <= 0 {
		t.Fatalf("disk_free(%s) = %d, want > 0", vol, n)
	}
}

// ── 注册 ─────────────────────────────────────────────────────────────────────

// TestCopyBuiltins_RegisteredInBothSets 契约：六原语在 SetRun 与 SetEngage 都注册
// （copy/io 在 run 与 engage 都可用，EngageOnly=false）。
func TestCopyBuiltins_RegisteredInBothSets(t *testing.T) {
	names := []string{"copy_fileex", "walk_filtered", "vss_create", "vss_delete", "vss_map", "disk_free"}
	for _, n := range names {
		env, err := NewRunEnv("en")
		if err != nil {
			t.Fatalf("NewRunEnv: %v", err)
		}
		if _, ok := env.predeclared[n]; !ok {
			t.Errorf("SetRun 未注册 %q", n)
		}
		env2, err := NewStarlarkEnv("en")
		if err != nil {
			t.Fatalf("NewStarlarkEnv: %v", err)
		}
		if _, ok := env2.predeclared[n]; !ok {
			t.Errorf("SetEngage 未注册 %q", n)
		}
	}
}
