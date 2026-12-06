package common

import (
	"fmt"
	"runtime"
	"strings"

	"github.com/kitsch-9527/winir-toolbox/internal/common/log"
)

func CallerActionName() string {
	pc := make([]uintptr, 1)
	if n := runtime.Callers(3, pc); n > 0 {
		if f := runtime.FuncForPC(pc[0]); f != nil {
			if idx := strings.LastIndex(f.Name(), "/"); idx != -1 {
				return f.Name()[idx+1:]
			}
			return f.Name()
		}
	}
	return "unknown"
}

func Log(a ...any) {
	log.Info("%s", fmt.Sprint(a...))
}

func LogF(format string, a ...any) {
	log.Info(format, a...)
}

func ErrLog(a ...any) {
	log.Error("%s", fmt.Sprint(a...))
}

func ErrLogF(format string, a ...any) {
	log.Error(format, a...)
}
