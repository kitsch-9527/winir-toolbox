//go:build windows

package pefile

import (
	"bytes"
	"encoding/binary"
	"os"
	"syscall"
	"unsafe"

	"github.com/kitsch-9527/wcorefx/internal/winapi"
)

// The structures of the icon API of Windows.

// ICONINFO corresponds to the Win32 ICONINFO structure.
type ICONINFO struct {
	fIcon    uint32
	xHotspot uint32
	yHotspot uint32
	hbmMask  uintptr // HBITMAP
	hbmColor uintptr // HBITMAP
}

// BITMAP corresponds to the Win32 BITMAP structure.
type BITMAP struct {
	bmType       int32
	bmWidth      int32
	bmHeight     int32
	bmWidthBytes int32
	bmPlanes     uint16
	bmBitsPixel  uint16
	bmBits       uintptr
}

// BITMAPINFOHEADER corresponds to the Win32 BITMAPINFOHEADER structure.
type BITMAPINFOHEADER struct {
	biSize          uint32
	biWidth         int32
	biHeight        int32
	biPlanes        uint16
	biBitCount      uint16
	biCompression   uint32
	biSizeImage     uint32
	biXPelsPerMeter int32
	biYPelsPerMeter int32
	biClrUsed       uint32
	biClrImportant  uint32
}

// ExtractIconBytes returns the first icon of the file at path as the bytes
// of an .ico file, which a caller writes to a file of that name.
//
// A file without an icon gives nil and no error. The function asks Windows
// for the icon of the file and converts it to the format that the .ico files
// of Windows use.
func ExtractIconBytes(path string) ([]byte, error) {
	// The file must exist for Windows to read its icon.
	if _, err := os.Stat(path); err != nil {
		return nil, err
	}

	// Ask Windows for the first icon of the file.
	hIcon, err := extractHICON(path)
	if err != nil || hIcon == 0 {
		// A file without an icon is not an error.
		return nil, nil
	}
	defer winapi.DestroyIcon(winapi.Handle(hIcon))

	// The icon holds a bitmap of its colors and a mask.
	var iconInfo ICONINFO
	if !getIconInfo(hIcon, &iconInfo) {
		return nil, nil
	}
	// DestroyIcon releases the bitmaps of the icon as well, so the
	// function does not delete them itself.

	// The size of the color bitmap.
	var colorBmp BITMAP
	if !getBitmapObject(iconInfo.hbmColor, &colorBmp) {
		return nil, nil
	}
	w := int(colorBmp.bmWidth)
	h := int(colorBmp.bmHeight)
	if w <= 0 || h <= 0 {
		return nil, nil
	}

	// GetDIBits needs a device context to read a bitmap.
	hdc := createCompatibleDC()
	if hdc == 0 {
		return nil, nil
	}
	defer winapi.DeleteDC(winapi.Handle(hdc))

	// The colors of the icon: 32 bits per pixel, blue, green, red, alpha.
	xorData := getDIBits32(hdc, iconInfo.hbmColor, w, h)
	if xorData == nil {
		return nil, nil
	}

	// The mask of the icon: one bit per pixel.
	andData := getDIBits1bpp(hdc, iconInfo.hbmMask, w, h)
	if andData == nil {
		// A 32-bit icon can leave the mask out, because its alpha channel
		// carries the transparency.
		andRowBytes := ((w + 31) / 32) * 4
		andData = make([]byte, andRowBytes*h)
	}

	// Write the icon as the .ico format.
	return buildICO(w, h, xorData, andData), nil
}

// extractHICON returns the handle of the first icon of the file, or zero
// when the file has none.
func extractHICON(path string) (uintptr, error) {
	pathPtr, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return 0, err
	}

	var hIcon uintptr
	var iconID uint32

	nIcons, err := winapi.PrivateExtractIcons(
		pathPtr, // the file
		0,       // the first icon
		32, 32,  // the size of the icon
		(*winapi.Handle)(unsafe.Pointer(&hIcon)),
		&iconID,
		1, // one icon
		0,
	)
	// A file without an icon makes the call return no icon, and Windows
	// reports no error for it.
	if nIcons == 0 || hIcon == 0 {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return hIcon, nil
}

// getIconInfo fills info with the bitmaps of the icon.
func getIconInfo(hIcon uintptr, info *ICONINFO) bool {
	return winapi.GetIconInfo(winapi.Handle(hIcon), unsafe.Pointer(info)) == nil
}

// getBitmapObject fills bmp with the size of the bitmap.
func getBitmapObject(hBitmap uintptr, bmp *BITMAP) bool {
	n, err := winapi.GetObject(winapi.Handle(hBitmap), int32(unsafe.Sizeof(BITMAP{})), unsafe.Pointer(bmp))
	return err == nil && n > 0
}

// createCompatibleDC returns a device context that fits the screen.
func createCompatibleDC() uintptr {
	hdc, err := winapi.CreateCompatibleDC(0)
	if err != nil {
		return 0
	}
	return uintptr(hdc)
}

// getDIBits32 returns the pixels of the bitmap with 32 bits each, in blue,
// green, red and alpha, with the last row first.
func getDIBits32(hdc, hBitmap uintptr, w, h int) []byte {
	bmi := make([]byte, 40) // BITMAPINFOHEADER only (no palette for 32bpp)
	header := (*BITMAPINFOHEADER)(unsafe.Pointer(&bmi[0]))
	header.biSize = 40
	header.biWidth = int32(w)
	header.biHeight = int32(h) // a positive height puts the last row first
	header.biPlanes = 1
	header.biBitCount = 32
	header.biCompression = 0 // BI_RGB

	bufSize := w * h * 4
	buf := make([]byte, bufSize)

	if _, err := winapi.GetDIBits(
		winapi.Handle(hdc),
		winapi.Handle(hBitmap),
		0, // the first line
		uint32(h),
		unsafe.Pointer(&buf[0]),
		unsafe.Pointer(&bmi[0]),
		0, // DIB_RGB_COLORS
	); err != nil {
		return nil
	}
	return buf
}

// getDIBits1bpp returns the mask of the bitmap with one bit per pixel, the
// last row first, each row padded to four bytes.
func getDIBits1bpp(hdc, hBitmap uintptr, w, h int) []byte {
	// The header of the bitmap (40 bytes) and the two colors of the mask
	// (8 bytes).
	bmi := make([]byte, 48)
	header := (*BITMAPINFOHEADER)(unsafe.Pointer(&bmi[0]))
	header.biSize = 40
	header.biWidth = int32(w)
	header.biHeight = int32(h)
	header.biPlanes = 1
	header.biBitCount = 1
	header.biCompression = 0 // BI_RGB

	// A zero bit is black and opaque, and a one bit is white and transparent.
	palette := bmi[40:48]
	palette[0] = 0   // Blue
	palette[1] = 0   // Green
	palette[2] = 0   // Red
	palette[3] = 0   // Reserved
	palette[4] = 255 // Blue
	palette[5] = 255 // Green
	palette[6] = 255 // Red
	palette[7] = 0   // Reserved

	rowBytes := ((w + 31) / 32) * 4
	bufSize := rowBytes * h
	buf := make([]byte, bufSize)

	if _, err := winapi.GetDIBits(
		winapi.Handle(hdc),
		winapi.Handle(hBitmap),
		0,
		uint32(h),
		unsafe.Pointer(&buf[0]),
		unsafe.Pointer(&bmi[0]),
		0, // DIB_RGB_COLORS
	); err != nil {
		return nil
	}
	return buf
}

// An .ico file holds a header of six bytes, one entry of sixteen bytes for
// each image, and the images: a bitmap header, the colors and the mask.

func buildICO(w, h int, xorData, andData []byte) []byte {
	// The image starts behind the header and the entry.
	const dataOffset = 22

	// The image takes a header, the colors and the mask.
	dataSize := uint32(40 + len(xorData) + len(andData))

	buf := new(bytes.Buffer)

	// The header of the file.
	binary.Write(buf, binary.LittleEndian, uint16(0)) // idReserved
	binary.Write(buf, binary.LittleEndian, uint16(1)) // idType (1 = ICO)
	binary.Write(buf, binary.LittleEndian, uint16(1)) // idCount

	// The entry of the image.
	if w >= 256 {
		buf.WriteByte(0)
	} else {
		buf.WriteByte(byte(w))
	}
	if h >= 256 {
		buf.WriteByte(0)
	} else {
		buf.WriteByte(byte(h))
	}
	buf.WriteByte(0)                                           // colorCount (0 = >= 256)
	buf.WriteByte(0)                                           // reserved
	binary.Write(buf, binary.LittleEndian, uint16(1))          // planes
	binary.Write(buf, binary.LittleEndian, uint16(32))         // bitCount
	binary.Write(buf, binary.LittleEndian, dataSize)           // sizeInBytes
	binary.Write(buf, binary.LittleEndian, uint32(dataOffset)) // imageOffset

	// The header of the bitmap that the image holds.
	binary.Write(buf, binary.LittleEndian, uint32(40))                        // biSize
	binary.Write(buf, binary.LittleEndian, int32(w))                          // biWidth
	binary.Write(buf, binary.LittleEndian, int32(h*2))                        // biHeight (ICO: height*2)
	binary.Write(buf, binary.LittleEndian, uint16(1))                         // biPlanes
	binary.Write(buf, binary.LittleEndian, uint16(32))                        // biBitCount
	binary.Write(buf, binary.LittleEndian, uint32(0))                         // biCompression (BI_RGB)
	binary.Write(buf, binary.LittleEndian, uint32(len(xorData)+len(andData))) // biSizeImage
	binary.Write(buf, binary.LittleEndian, int32(0))                          // biXPelsPerMeter
	binary.Write(buf, binary.LittleEndian, int32(0))                          // biYPelsPerMeter
	binary.Write(buf, binary.LittleEndian, uint32(0))                         // biClrUsed
	binary.Write(buf, binary.LittleEndian, uint32(0))                         // biClrImportant

	// The colors and the mask.
	buf.Write(xorData) // the colors
	buf.Write(andData) // the mask

	return buf.Bytes()
}
