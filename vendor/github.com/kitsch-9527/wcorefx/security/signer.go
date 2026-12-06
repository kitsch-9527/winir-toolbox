//go:build windows

package security

import (
	"bytes"
	"fmt"
	"os"
	"time"
	"unsafe"

	"github.com/kitsch-9527/wcorefx/file"
	"golang.org/x/sys/windows"
)

// Types.

// SignerInfo describes one of the certificates that sign a file.
type SignerInfo struct {
	// SubjectCommonName, SubjectOrganization and
	// SubjectOrganizationalUnit name the signer. The organizational unit
	// is empty when the certificate does not carry one.
	SubjectCommonName         string
	SubjectOrganization       string
	SubjectOrganizationalUnit string
	// IssuerCommonName and IssuerOrganization name the certification
	// authority that issued the certificate.
	IssuerCommonName   string
	IssuerOrganization string
	// SerialNumber is the serial number of the certificate in hexadecimal.
	SerialNumber string
	// HashAlgorithmOID identifies the digest algorithm by object identifier
	// and HashAlgorithm names it, such as "sha256". HashAlgorithm is empty
	// for algorithms this package does not know.
	HashAlgorithmOID string
	HashAlgorithm    string
	// SigningTime is the time of the countersignature. It is the zero time
	// when the signature is not time-stamped.
	SigningTime time.Time
	// Valid reports whether the signer's certificate was found and the
	// signature accepted. Status describes the problem when it is not.
	Valid  bool
	Status string
}

// FileSignature is the result of verifying the signature of a file.
type FileSignature struct {
	// Trusted reports whether Windows trusts the signature of the file,
	// including a signature from a catalog file that covers it.
	Trusted bool
	// Signers lists the certificates embedded in the file, in the order of
	// the signature. It is empty when the file is unsigned or signed
	// through a catalog.
	Signers []SignerInfo
	// SigningTime is the earliest countersignature time of Signers. It is
	// the zero time when none of them is time-stamped.
	SigningTime time.Time
}

// oidToHashAlgo maps digest algorithm object identifiers to their names.
var oidToHashAlgo = map[string]string{
	"1.3.14.3.2.26":          "sha1",
	"1.3.14.3.2.29":          "sha1",
	"2.16.840.1.101.3.4.2.1": "sha256",
	"2.16.840.1.101.3.4.2.2": "sha384",
	"2.16.840.1.101.3.4.2.3": "sha512",
	"2.16.840.1.101.3.4.2.4": "sha224",
	"1.2.840.113549.2.5":     "md5",
	"1.2.840.113549.2.7":     "md5",
	"1.2.840.10040.4.3":      "sha1",
	"1.2.840.10045.4.3.2":    "sha256",
	"1.2.840.10045.4.3.3":    "sha384",
	"1.2.840.10045.4.3.4":    "sha512",
}

// Public API.

// VerifySignature verifies the authenticode signature of the file at path
// and enumerates its signers.
//
// An unsigned file or a file whose signature Windows does not trust is not an
// error: Trusted reports the outcome and Signers is empty. Signers is also
// empty for a file that is signed through a catalog, because its signature
// is not embedded. The error reports only failures to examine the file, such
// as a path that does not exist.
func VerifySignature(path string) (FileSignature, error) {
	path = file.NormalizePath(path)
	if _, err := os.Stat(path); err != nil {
		return FileSignature{}, fmt.Errorf("stat %q: %w", path, err)
	}

	trusted, err := verifyWithWinTrust(path)
	if err != nil {
		return FileSignature{}, err
	}
	if !trusted {
		// A file without a signed signature has no signer, which is not
		// an error.
		return FileSignature{}, nil
	}

	// The signature is valid, so its signers are worth reading.
	return enumerateSigners(path)
}

// Internal: signer enumeration.

// The structures of the signer information that CryptMsgGetParam returns.
// Their layout follows the width of a pointer, which Go lays out as the C
// compiler of Windows does, so one definition serves both architectures.

// cryptDataBlob mirrors the Win32 CRYPT_DATA_BLOB structure.
type cryptDataBlob struct {
	Size uint32
	Data *byte
}

// cryptAlgorithmIdentifier mirrors the Win32 CRYPT_ALGORITHM_IDENTIFIER
// structure.
type cryptAlgorithmIdentifier struct {
	ObjID      *byte
	Parameters cryptDataBlob
}

// cryptAttributes mirrors the Win32 CRYPT_ATTRIBUTES structure.
type cryptAttributes struct {
	Count      uint32
	Attributes *cryptAttribute
}

// cryptAttribute mirrors the Win32 CRYPT_ATTRIBUTE structure.
type cryptAttribute struct {
	ObjID  *byte
	Count  uint32
	Values *cryptDataBlob
}

// cmsgSignerInfo mirrors the Win32 CMSG_SIGNER_INFO structure.
type cmsgSignerInfo struct {
	Version                 uint32
	Issuer                  cryptDataBlob
	SerialNumber            cryptDataBlob
	HashAlgorithm           cryptAlgorithmIdentifier
	HashEncryptionAlgorithm cryptAlgorithmIdentifier
	EncryptedHash           cryptDataBlob
	AuthAttrs               cryptAttributes
	UnauthAttrs             cryptAttributes
}

// enumerateSigners extracts all signer information from a signed file.
func enumerateSigners(path string) (FileSignature, error) {
	filePtr, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return FileSignature{Trusted: true}, fmt.Errorf("encode path: %w", err)
	}

	var hStore, hMsg windows.Handle
	err = windows.CryptQueryObject(
		windows.CERT_QUERY_OBJECT_FILE,
		unsafe.Pointer(filePtr),
		windows.CERT_QUERY_CONTENT_FLAG_ALL,
		windows.CERT_QUERY_FORMAT_FLAG_ALL,
		0,
		nil, nil, nil,
		&hStore, &hMsg, nil,
	)
	if err != nil {
		// Not an embedded-signed file (e.g. catalog-signed); valid but no details.
		return FileSignature{Trusted: true}, nil
	}
	if hStore != 0 {
		defer windows.CertCloseStore(hStore, 0)
	}
	if hMsg != 0 {
		defer closeCryptMsg(uintptr(hMsg))
	}

	structSize := int(unsafe.Sizeof(cmsgSignerInfo{}))

	var signers []SignerInfo
	var earliest time.Time

	for i := 0; ; i++ {
		siData, err := cryptMsgGetParam(uintptr(hMsg), _CMSG_SIGNER_INFO_PARAM, uint32(i))
		if err != nil {
			break
		}
		if len(siData) < structSize {
			break
		}

		signer := parseSignerInfo((*cmsgSignerInfo)(unsafe.Pointer(&siData[0])), hStore, hMsg, i)
		signers = append(signers, signer)

		if !signer.SigningTime.IsZero() && (earliest.IsZero() || signer.SigningTime.Before(earliest)) {
			earliest = signer.SigningTime
		}
	}

	return FileSignature{
		Trusted:     true,
		Signers:     signers,
		SigningTime: earliest,
	}, nil
}

// parseSignerInfo parses a single CMSG_SIGNER_INFO entry into a SignerInfo.
func parseSignerInfo(raw *cmsgSignerInfo, hStore windows.Handle, hMsg windows.Handle, index int) SignerInfo {
	info := SignerInfo{Valid: true}

	// Extract the OID of the hash algorithm.
	if raw.HashAlgorithm.ObjID != nil {
		info.HashAlgorithmOID = readAnsiString(unsafe.Pointer(raw.HashAlgorithm.ObjID), 64)
		if name, ok := oidToHashAlgo[info.HashAlgorithmOID]; ok {
			info.HashAlgorithm = name
		}
	}

	// Build the issuer and serial byte slices that identify the
	// certificate of the signer.
	var issuerBytes, serialBytes []byte
	if raw.Issuer.Data != nil && raw.Issuer.Size > 0 {
		issuerBytes = unsafe.Slice(raw.Issuer.Data, int(raw.Issuer.Size))
	}
	if raw.SerialNumber.Data != nil && raw.SerialNumber.Size > 0 {
		serialBytes = unsafe.Slice(raw.SerialNumber.Data, int(raw.SerialNumber.Size))
	}

	// Find matching cert in store
	cert := findCertInStoreByIssuerAndSerial(hStore, issuerBytes, serialBytes)
	if cert != nil {
		defer windows.CertFreeCertificateContext(cert)

		info.SubjectCommonName = getCertName(cert, _CERT_NAME_SIMPLE_DISPLAY_TYPE, 0, nil)
		info.SubjectOrganization = getCertName(cert, _CERT_NAME_ATTR_TYPE, 0, oidPtr(_szOID_ORGANIZATION_NAME))
		info.SubjectOrganizationalUnit = getCertName(cert, _CERT_NAME_ATTR_TYPE, 0, oidPtr(_szOID_ORGANIZATIONAL_UNIT_NAME))
		info.IssuerCommonName = getCertName(cert, _CERT_NAME_SIMPLE_DISPLAY_TYPE, _CERT_NAME_ISSUER_FLAG, nil)
		info.IssuerOrganization = getCertName(cert, _CERT_NAME_ATTR_TYPE, _CERT_NAME_ISSUER_FLAG, oidPtr(_szOID_ORGANIZATION_NAME))

		if cert.CertInfo != nil {
			info.SerialNumber = formatSerial(&cert.CertInfo.SerialNumber)
		}
	} else {
		info.Valid = false
		info.Status = "signer certificate not found in store"
	}

	// Extract per-signer timestamp from unauth attrs
	info.SigningTime = extractTimestampForSigner(hMsg, uint32(index))

	return info
}

// findCertInStoreByIssuerAndSerial searches the certificate store for a cert
// matching the given issuer and serial number.
func findCertInStoreByIssuerAndSerial(hStore windows.Handle, issuerBytes, serialBytes []byte) *windows.CertContext {
	if hStore == 0 {
		return nil
	}

	var prev *windows.CertContext
	for {
		cert, err := windows.CertEnumCertificatesInStore(hStore, prev)
		if err != nil {
			break
		}
		prev = cert

		if cert.CertInfo == nil {
			continue
		}

		// Compare serial number
		if serialBytes != nil && cert.CertInfo.SerialNumber.Size == uint32(len(serialBytes)) {
			certSerial := unsafe.Slice(cert.CertInfo.SerialNumber.Data, int(cert.CertInfo.SerialNumber.Size))
			if !bytes.Equal(certSerial, serialBytes) {
				continue
			}
		} else {
			continue
		}

		// Compare issuer (when issuer data is available)
		if issuerBytes != nil && cert.CertInfo.Issuer.Size == uint32(len(issuerBytes)) {
			certIssuer := unsafe.Slice(cert.CertInfo.Issuer.Data, int(cert.CertInfo.Issuer.Size))
			if !bytes.Equal(certIssuer, issuerBytes) {
				continue
			}
		}

		// The issuer and the serial number identify the certificate.
		return windows.CertDuplicateCertificateContext(cert)
	}

	return nil
}

// extractTimestampForSigner returns the countersignature time of the signer
// index from its unauthenticated attributes, or the zero time when the signer
// is not time-stamped.
func extractTimestampForSigner(hMsg windows.Handle, index uint32) time.Time {
	if hMsg == 0 {
		return time.Time{}
	}

	data, err := cryptMsgGetParam(uintptr(hMsg), _CMSG_SIGNER_UNAUTH_ATTR_PARAM, index)
	if err != nil || len(data) == 0 {
		return time.Time{}
	}

	return decodeTimestampFromAttrs(data)
}
