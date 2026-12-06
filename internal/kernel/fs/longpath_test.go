package fs

import (
	"strings"
	"testing"
)

// TestLongPath_Relative 契约：相对路径必须绝对化后才加 \\?\ 前缀——直接拼
// `\\?\build\a` 是无效路径（相对路径加 \\?\ 前缀会坏路径，CopyFileEx 报
// src_not_found，误导调试）。测试文件/相对 workdir 传入 copy 引擎是现实场景。
func TestLongPath_Relative(t *testing.T) {
	got := LongPath(`build\a`)
	if !strings.HasPrefix(got, `\\?\`) {
		t.Fatalf("LongPath(relative) = %q, want \\?\\ prefix", got)
	}
	if strings.HasPrefix(got, `\\?\build\`) {
		t.Fatalf("LongPath(relative) = %q: must not produce invalid \\?\\build (relative path under prefix)", got)
	}
	if !strings.HasSuffix(got, `\build\a`) {
		t.Fatalf("LongPath(relative) = %q, want absolute path ending in \\build\\a", got)
	}
}

func TestLongPath_Idempotent(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{`C:\a`, `\\?\C:\a`},
		{`C:\dir\file.txt`, `\\?\C:\dir\file.txt`},
		{`\\?\C:\a`, `\\?\C:\a`},
		{`\\server\share\f`, `\\?\UNC\server\share\f`},
		{`\\?\UNC\server\share\f`, `\\?\UNC\server\share\f`},
		// 分隔符规整：/ → \（\\?\ 前缀下 / 不是合法分隔符，不规整会坏路径）。
		{`C:/dir/file.txt`, `\\?\C:\dir\file.txt`},
		{`//server/share/f`, `\\?\UNC\server\share\f`},
		{`\\?\C:/dir/file.txt`, `\\?\C:\dir\file.txt`},
		// VSS snapshot paths must never get a second prefix.
		{`\\?\GLOBALROOT\Device\HarddiskVolumeShadowCopy1\f`, `\\?\GLOBALROOT\Device\HarddiskVolumeShadowCopy1\f`},
	}
	for _, c := range cases {
		if got := LongPath(c.in); got != c.want {
			t.Errorf("LongPath(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
