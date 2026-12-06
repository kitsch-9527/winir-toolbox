package stdio

// Encoding is the process-wide default encoding used by the Print helpers.
var Encoding string

// SetEncoding sets the process-wide default encoding.
func SetEncoding(e string) {
	Encoding = e
}

// Print writes to stdout using the default encoding.
func Print(a ...any) {
	Out(Enc(Encoding), a...)
}

// Println writes to stdout with a trailing newline using the default encoding.
func Println(a ...any) {
	Outln(Enc(Encoding), a...)
}

// Printf writes formatted output to stdout using the default encoding.
func Printf(format string, a ...any) {
	OutF(Enc(Encoding), format, a...)
}

// PrintfLn writes formatted output plus a newline to stdout using the default
// encoding.
func PrintfLn(format string, a ...any) {
	OutFln(Enc(Encoding), format, a...)
}

// PrintErr writes to stderr using the default encoding.
func PrintErr(a ...any) {
	Err(Enc(Encoding), a...)
}

// PrintErrLn writes to stderr with a trailing newline using the default
// encoding.
func PrintErrLn(a ...any) {
	Errln(Enc(Encoding), a...)
}

// PrintErrF writes formatted output to stderr using the default encoding.
func PrintErrF(format string, a ...any) {
	ErrF(Enc(Encoding), format, a...)
}

// PrintfErrLn writes formatted output plus a newline to stderr using the
// default encoding.
func PrintfErrLn(format string, a ...any) {
	ErrFln(Enc(Encoding), format, a...)
}
