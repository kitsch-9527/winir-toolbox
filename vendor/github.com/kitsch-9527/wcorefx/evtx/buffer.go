//go:build windows

package evtx

// ByteBuffer is a buffer that grows as it takes bytes.
type ByteBuffer struct {
	buf    []byte
	offset int
}

// NewByteBuffer returns a buffer with room for initialSize bytes.
func NewByteBuffer(initialSize int) *ByteBuffer {
	return &ByteBuffer{buf: make([]byte, initialSize)}
}

// Write appends p to the buffer, which grows where it must. It writes every
// byte and reports no error, as io.Writer requires.
func (b *ByteBuffer) Write(p []byte) (int, error) {
	if len(b.buf) < b.offset+len(p) {
		spaceNeeded := len(b.buf) - b.offset + len(p)
		largerBuf := make([]byte, 2*len(b.buf)+spaceNeeded)
		copy(largerBuf, b.buf[:b.offset])
		b.buf = largerBuf
	}
	n := copy(b.buf[b.offset:], p)
	b.offset += n
	return n, nil
}

// Reset empties the buffer and keeps its storage.
func (b *ByteBuffer) Reset() {
	b.offset = 0
	b.buf = b.buf[:cap(b.buf)]
}

// Bytes returns the bytes of the buffer.
func (b *ByteBuffer) Bytes() []byte {
	return b.buf[:b.offset]
}

// Len returns the number of bytes in the buffer.
func (b *ByteBuffer) Len() int {
	return b.offset
}

// PtrAt returns a pointer to the byte at offset, or nil when offset lies
// outside the buffer.
func (b *ByteBuffer) PtrAt(offset int) *byte {
	if offset > b.offset-1 {
		return nil
	}
	return &b.buf[offset]
}

// Reserve makes room for n more bytes.
func (b *ByteBuffer) Reserve(n int) {
	b.offset = n
	if n > cap(b.buf) {
		b.buf = make([]byte, n)
	} else {
		b.buf = b.buf[:n]
	}
}
