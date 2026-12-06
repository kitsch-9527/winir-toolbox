//go:build windows

//lint:file-ignore ST1003 the names of the Windows API keep their spelling

package security

import (
	"encoding/asn1"
	"fmt"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	_CERT_NAME_SIMPLE_DISPLAY_TYPE = 4
	_CERT_NAME_ATTR_TYPE           = 3
	_CERT_NAME_ISSUER_FLAG         = 1
)

// ANSI OID strings for use with CERT_NAME_ATTR_TYPE.
// Despite CertGetNameString being the W variant, it requires ANSI OID
// strings in the typePara parameter.
var (
	_szOID_ORGANIZATION_NAME        = ansiBytes("2.5.4.10")
	_szOID_ORGANIZATIONAL_UNIT_NAME = ansiBytes("2.5.4.11")
)

func ansiBytes(s string) []byte {
	return append([]byte(s), 0)
}

func oidPtr(b []byte) unsafe.Pointer {
	return unsafe.Pointer(&b[0])
}

// getCertName returns the field of the name of a certificate that nameType
// selects, in the format that flags selects.
func getCertName(cert *windows.CertContext, nameType uint32, flags uint32, typePara unsafe.Pointer) string {
	// Query size
	size := windows.CertGetNameString(cert, nameType, flags, typePara, nil, 0)
	if size == 0 {
		return ""
	}
	buf := make([]uint16, size)
	windows.CertGetNameString(cert, nameType, flags, typePara, &buf[0], size)
	return windows.UTF16ToString(buf)
}

// formatSerial returns the serial number of a certificate in hexadecimal.
func formatSerial(blob *windows.CryptIntegerBlob) string {
	if blob == nil || blob.Size == 0 || blob.Data == nil {
		return ""
	}
	bytes := unsafe.Slice(blob.Data, int(blob.Size))
	return fmt.Sprintf("%x", bytes)
}

// verifyWithWinTrust reports whether WinVerifyTrust accepts the signature of
// the file at path.
func verifyWithWinTrust(path string) (bool, error) {
	filePtr, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return false, fmt.Errorf("encode path: %w", err)
	}

	fileInfo := windows.WinTrustFileInfo{
		Size:     uint32(unsafe.Sizeof(windows.WinTrustFileInfo{})),
		FilePath: filePtr,
	}
	winT := windows.WinTrustData{
		Size:                            uint32(unsafe.Sizeof(windows.WinTrustData{})),
		UIChoice:                        windows.WTD_UI_NONE,
		RevocationChecks:                windows.WTD_REVOKE_NONE,
		UnionChoice:                     windows.WTD_CHOICE_FILE,
		StateAction:                     windows.WTD_STATEACTION_VERIFY,
		FileOrCatalogOrBlobOrSgnrOrCert: unsafe.Pointer(&fileInfo),
	}
	defer func() {
		// Releasing the state data is cleanup; a failure of the close
		// call says nothing about the verification.
		winT.StateAction = windows.WTD_STATEACTION_CLOSE
		_ = windows.WinVerifyTrustEx(0, &windows.WINTRUST_ACTION_GENERIC_VERIFY_V2, &winT)
	}()

	// WinVerifyTrust reports every result other than success as an error,
	// including an absent or untrusted signature. That is the answer to the
	// question and not a failure of the call.
	return windows.WinVerifyTrustEx(0, &windows.WINTRUST_ACTION_GENERIC_VERIFY_V2, &winT) == nil, nil
}

// readDER reads a single DER element and returns (tag, content, rest).
func readDER(data []byte) (tag byte, content []byte, rest []byte, err error) {
	if len(data) < 2 {
		return 0, nil, data, fmt.Errorf("truncated element")
	}
	tag = data[0]
	length, n := derLength(data[1:])
	if n < 0 {
		return 0, nil, data, fmt.Errorf("bad DER length")
	}
	off := 1 + n
	if off+length > len(data) {
		return 0, nil, data, fmt.Errorf("truncated content")
	}
	return tag, data[off : off+length], data[off+length:], nil
}

// derLength reads a DER length field and returns (length, bytesConsumed).
func derLength(data []byte) (int, int) {
	if len(data) == 0 {
		return 0, -1
	}
	b := data[0]
	if b&0x80 == 0 {
		return int(b), 1
	}
	n := int(b & 0x7f)
	if n == 0 || n > 4 || len(data) < 1+n {
		return 0, -1
	}
	v := 0
	for i := 0; i < n; i++ {
		v = (v << 8) | int(data[1+i])
	}
	return v, 1 + n
}

// skipDER skips one DER element and returns the remaining data.
func skipDER(data []byte) (rest []byte, err error) {
	_, _, rest, err = readDER(data)
	return
}

// decodeTimestampFromAttrs parses the decoded CRYPT_ATTRIBUTES and returns
// the time of the countersignature, or the zero time when there is none.
func decodeTimestampFromAttrs(data []byte) time.Time {
	if len(data) < int(unsafe.Sizeof(cryptAttributes{})) {
		return time.Time{}
	}
	attrs := (*cryptAttributes)(unsafe.Pointer(&data[0]))
	if attrs.Count == 0 || attrs.Attributes == nil {
		return time.Time{}
	}

	// The pointers of the structure point into the buffer that holds it,
	// so a pointer outside the buffer is a corrupt structure.
	start := uintptr(unsafe.Pointer(&data[0]))
	end := start + uintptr(len(data))

	attributeSize := unsafe.Sizeof(cryptAttribute{})
	valueSize := unsafe.Sizeof(cryptDataBlob{})
	if address := uintptr(unsafe.Pointer(attrs.Attributes)); address < start || address+attributeSize > end {
		return time.Time{}
	}
	for i := uint32(0); i < attrs.Count; i++ {
		at := unsafe.Add(unsafe.Pointer(attrs.Attributes), uintptr(i)*attributeSize)
		if uintptr(at)+attributeSize > end {
			return time.Time{}
		}
		attribute := (*cryptAttribute)(at)
		if attribute.ObjID == nil || uintptr(unsafe.Pointer(attribute.ObjID)) >= end {
			continue
		}
		// The string lies in the buffer, so it ends where the buffer
		// ends, whatever the structure says.
		length := end - uintptr(unsafe.Pointer(attribute.ObjID))
		if length > 128 {
			length = 128
		}
		if oid := readAnsiString(unsafe.Pointer(attribute.ObjID), length); oid != "1.3.6.1.4.1.311.3.3.1" {
			continue
		}
		if attribute.Count == 0 || attribute.Values == nil {
			continue
		}
		if address := uintptr(unsafe.Pointer(attribute.Values)); address < start || address+valueSize > end {
			continue
		}
		for j := uint32(0); j < attribute.Count; j++ {
			at := unsafe.Add(unsafe.Pointer(attribute.Values), uintptr(j)*valueSize)
			if uintptr(at)+valueSize > end {
				break
			}
			blob := (*cryptDataBlob)(at)
			if blob.Size == 0 || blob.Data == nil {
				continue
			}
			if address := uintptr(unsafe.Pointer(blob.Data)); address < start || address+uintptr(blob.Size) > end {
				continue
			}
			return decodeGenTimeFromContentInfo(unsafe.Slice(blob.Data, int(blob.Size)))
		}
	}
	return time.Time{}
}

// readAnsiString reads the null-terminated ANSI string at ptr, up to maxLen bytes.
func readAnsiString(ptr unsafe.Pointer, maxLen uintptr) string {
	if ptr == nil {
		return ""
	}
	var b []byte
	for i := uintptr(0); i < maxLen; i++ {
		c := *(*byte)(unsafe.Add(ptr, i))
		if c == 0 {
			break
		}
		b = append(b, c)
	}
	return string(b)
}

// decodeGenTimeFromContentInfo follows the PKCS #7 ContentInfo of a
// timestamp: its SignedData, the encapsulated content that holds the
// TSTInfo, and the time in it. It returns the zero time when data holds no
// time.
func decodeGenTimeFromContentInfo(data []byte) time.Time {
	// ContentInfo SEQUENCE: { contentType OID, [0] EXPLICIT content }
	_, ciContent, _, err := readDER(data)
	if err != nil {
		return time.Time{}
	}

	// Skip contentType OID
	ciContent, err = skipDER(ciContent)
	if err != nil {
		return time.Time{}
	}

	// The explicit tag 0 that wraps the SignedData.
	_, sdWrapped, _, err := readDER(ciContent)
	if err != nil {
		return time.Time{}
	}

	// Unwrap SignedData SEQUENCE to get its content
	_, sdContent, _, err := readDER(sdWrapped)
	if err != nil {
		return time.Time{}
	}

	// Inside SignedData: { version, digestAlgorithms, encapContentInfo, ... }
	// Skip version and digestAlgorithms (fields at index 0 and 1)
	sdContent, err = skipDER(sdContent)
	if err != nil {
		return time.Time{}
	}
	sdContent, err = skipDER(sdContent)
	if err != nil {
		return time.Time{}
	}

	// Parse encapContentInfo SEQUENCE (field at index 2)
	_, eciContent, _, err := readDER(sdContent)
	if err != nil {
		return time.Time{}
	}

	// Skip eContentType OID
	eciContent, err = skipDER(eciContent)
	if err != nil {
		return time.Time{}
	}

	// The explicit tag 0 that wraps the content.
	_, eContentRaw, _, err := readDER(eciContent)
	if err != nil {
		return time.Time{}
	}

	// eContentRaw is OCTET STRING containing TSTInfo DER
	_, tstInfoBytes, _, err := readDER(eContentRaw)
	if err != nil {
		return time.Time{}
	}

	return decodeGenTime(tstInfoBytes)
}

// decodeGenTime decodes TSTInfo DER and returns its genTime field.
func decodeGenTime(data []byte) time.Time {
	var tsi struct {
		Version        int
		Policy         asn1.ObjectIdentifier
		MessageImprint asn1.RawValue
		SerialNumber   asn1.RawValue
		GenTime        time.Time `asn1:"generalized"`
	}
	// The trailing TSTInfo fields are not modelled, so unmarshalling can
	// report an error after GenTime has been filled in.
	if _, err := asn1.Unmarshal(data, &tsi); err != nil && tsi.GenTime.IsZero() {
		return time.Time{}
	}
	return tsi.GenTime
}
