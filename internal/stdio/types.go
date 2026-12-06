package stdio

// Enc identifies a supported output encoding.
type Enc string

const (
	// utf8 is UTF-8 without a BOM.
	utf8 Enc = "utf8"
	// utf8b is UTF-8 with a BOM.
	utf8b Enc = "utf8b"
	// gbk is the Simplified Chinese GBK code page.
	gbk Enc = "gbk"
	// utf16 is little-endian UTF-16.
	utf16 Enc = "utf16"
	// cp437, cp850, cp852, cp866 and cp1252 are legacy Windows code pages.
	cp437  Enc = "cp437"
	cp850  Enc = "cp850"
	cp852  Enc = "cp852"
	cp866  Enc = "cp866"
	cp1252 Enc = "cp1252"
)
