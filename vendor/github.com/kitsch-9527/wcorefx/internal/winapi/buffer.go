//go:build windows

package winapi

import (
	"errors"
	"syscall"
)

const (
	defaultBufSize = 4096
	maxRetries     = 5
)

// ErrInsufficientBuffer signals BufferQuery to grow and retry. Size is the
// suggested buffer size, and zero means that the call doubles the buffer.
type ErrInsufficientBuffer struct {
	// Size is the suggested buffer size, or zero to double the buffer.
	Size int
	// Cause is the error that reported the condition, if there is one.
	Cause error
}

func (e *ErrInsufficientBuffer) Error() string {
	if e.Cause != nil {
		return e.Cause.Error()
	}
	if e.Size > 0 {
		return "insufficient buffer: the call needs " + itoa(e.Size) + " bytes"
	}
	return "insufficient buffer"
}

// Unwrap returns the error that reported the condition.
func (e *ErrInsufficientBuffer) Unwrap() error {
	return e.Cause
}

// itoa formats a non-negative int without importing strconv for one use.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var digits [20]byte
	i := len(digits)
	for n > 0 {
		i--
		digits[i] = byte('0' + n%10)
		n /= 10
	}
	return string(digits[i:])
}

// BufferStrategy is the interface for a single buffer-fill attempt. Fill
// returns the number of bytes written and an error. When the error is an
// ErrInsufficientBuffer, BufferQuery grows the buffer and retries.
type BufferStrategy interface {
	Fill([]byte) (int, error)
}

// FuncStrategy adapts a function to BufferStrategy.
type FuncStrategy func([]byte) (int, error)

// Fill calls the function.
func (f FuncStrategy) Fill(buf []byte) (int, error) { return f(buf) }

// BufferQuery runs the two-call buffer-size negotiation loop. It calls
// s.Fill with a growing buffer until Fill returns nil or an error that is
// not an ErrInsufficientBuffer, and it tries at most maxRetries times.
func BufferQuery(s BufferStrategy) ([]byte, error) {
	buf := make([]byte, defaultBufSize)
	for i := 0; i < maxRetries; i++ {
		used, err := s.Fill(buf)
		if err == nil {
			return buf[:used], nil
		}
		var ib *ErrInsufficientBuffer
		if errors.As(err, &ib) {
			if ib.Size > len(buf) {
				buf = make([]byte, ib.Size)
			} else {
				buf = make([]byte, len(buf)*2)
			}
			continue
		}
		return nil, err
	}
	return nil, errors.New("query with a growing buffer: the call did not accept a buffer of any size")
}

// RequiredSize returns the size that an ErrInsufficientBuffer reports, or
// zero when err is not one.
func RequiredSize(err error) int {
	var ib *ErrInsufficientBuffer
	if errors.As(err, &ib) {
		return ib.Size
	}
	return 0
}

// IsErrInsufficientBuffer reports whether err is or wraps an
// ErrInsufficientBuffer or the system error ERROR_INSUFFICIENT_BUFFER.
func IsErrInsufficientBuffer(err error) bool {
	if err == nil {
		return false
	}
	var ib *ErrInsufficientBuffer
	if errors.As(err, &ib) {
		return true
	}
	return errors.Is(err, syscall.Errno(122))
}
