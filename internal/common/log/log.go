package log

type Logger interface {
	Debug(format string, args ...any)
	Info(format string, args ...any)
	Error(format string, args ...any)
}

type noopLogger struct{}

func (noopLogger) Debug(string, ...any) {}
func (noopLogger) Info(string, ...any)  {}
func (noopLogger) Error(string, ...any) {}

var logger Logger = noopLogger{}

func SetLogger(l Logger) {
	if l == nil {
		logger = noopLogger{}
		return
	}
	logger = l
}

func Debug(format string, args ...any) { logger.Debug(format, args...) }
func Info(format string, args ...any)  { logger.Info(format, args...) }
func Error(format string, args ...any) { logger.Error(format, args...) }
