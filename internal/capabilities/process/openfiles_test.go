package process

import (
	"os"
	"strings"
	"testing"

	"go.starlark.net/starlark"
)

func TestProcessOpenFiles_MissingPID(t *testing.T) {
	_, err := ProcessOpenFiles(thread(), nil, starlark.Tuple{}, nil)
	if err == nil || !strings.Contains(err.Error(), "process_openfiles") {
		t.Errorf("error %q missing 'process_openfiles' prefix", err)
	}
}

// TestProcessOpenFiles_CurrentProcess：活体验证——返回 dict 形状即可
// （非提权下 OpenFiles 可能为空表/错误，不ASSERT 非空）。
func TestProcessOpenFiles_CurrentProcess(t *testing.T) {
	pid := uint32(os.Getpid())
	v, err := ProcessOpenFiles(thread(), nil, starlark.Tuple{starlark.MakeInt(int(pid))}, nil)
	if err != nil {
		t.Fatalf("ProcessOpenFiles(%d): %v", pid, err)
	}
	d := v.(*starlark.Dict)
	if _, found, _ := d.Get(starlark.String("files")); !found {
		t.Fatal("dict missing 'files' key")
	}
}
