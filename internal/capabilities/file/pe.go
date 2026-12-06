package file

import (
	gopebug "debug/pe"
	"fmt"
	"strings"
	"time"

	wpefile "github.com/kitsch-9527/wcorefx/pefile"
	starlarkrt "github.com/kitsch-9527/winir-toolbox/internal/starlark"
	"go.starlark.net/starlark"
)

// peInfo 是 file_pe 的输出模型：PE 全景（头/节/导入/导出）。
type peInfo struct {
	Path       string     `json:"path"`
	Exists     bool       `json:"exists"`
	Machine    string     `json:"machine,omitempty"     desc:"目标架构 (x86/x64/arm/arm64)"`
	Is64       bool       `json:"is_64"                 desc:"是否 PE32+"`
	TimeStamp  string     `json:"timestamp,omitempty"   desc:"编译时间戳 (UTC)"`
	Subsystem  string     `json:"subsystem,omitempty"   desc:"子系统 (gui/console/...)"`
	EntryPoint string     `json:"entry_point,omitempty" desc:"入口 RVA (hex)"`
	ImageBase  string     `json:"image_base,omitempty"  desc:"首选基址 (hex)"`
	Sections   []peSect   `json:"sections,omitempty"`
	Imports    []peImport `json:"imports,omitempty"`
	Exports    *peExport  `json:"exports,omitempty"`
	Err        string     `json:"err,omitempty"`
}

type peSect struct {
	Name            string `json:"name"            desc:"节名"`
	VirtualSize     string `json:"virtual_size"    desc:"虚拟大小"`
	VirtualAddress  string `json:"virtual_address" desc:"虚拟地址 (hex)"`
	SizeOfRawData   string `json:"size_of_raw_data" desc:"文件内原始大小"`
	Characteristics string `json:"characteristics" desc:"节属性 (hex)"`
}

type peImport struct {
	Dll       string   `json:"dll"       desc:"导入 DLL 名"`
	Functions []string `json:"functions" desc:"导入函数（序号导入为 #N）"`
}

type peExport struct {
	DllName   string   `json:"dll_name"  desc:"导出 DLL 名"`
	Functions []string `json:"functions" desc:"导出函数（序号导出为 #N）"`
}

var machineNames = map[uint16]string{
	0x014c: "x86", 0x8664: "x64", 0x01c0: "arm", 0xAA64: "arm64", 0x01c4: "armnt",
}

var subsystemNames = map[uint16]string{
	1: "native", 2: "gui", 3: "console", 5: "os2", 7: "posix", 9: "wince", 10: "efi", 12: "boot",
}

// FilePe 是 file_pe builtin：path 必填，返回 PE 全景 dict。
// 非 PE/打开失败记入 err 字段（旧语义：不硬错误——star 批量扫文件不中断）。
func FilePe(
	thread *starlark.Thread, b *starlark.Builtin,
	args starlark.Tuple, kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var path string
	if err := starlark.UnpackArgs("file_pe", args, kwargs, "path", &path); err != nil {
		return nil, err
	}
	info := collectPe(path)
	return starlarkrt.MarshalValue(info), nil
}

// collectPe opens the file twice: debug/pe supplies the headers and section
// characteristics that pefile does not expose, and pefile supplies the
// import/export tables.
func collectPe(path string) *peInfo {
	stdFile, err := gopebug.Open(path)
	if err != nil {
		return &peInfo{Path: path, Err: err.Error()}
	}
	defer stdFile.Close()

	pf, err := wpefile.Open(path)
	if err != nil {
		return &peInfo{Path: path, Err: err.Error()}
	}
	defer pf.Close()

	info := &peInfo{Path: path, Exists: true, Is64: pf.Is64()}
	if name, ok := machineNames[stdFile.FileHeader.Machine]; ok {
		info.Machine = name
	} else {
		info.Machine = fmt.Sprintf("0x%04X", stdFile.FileHeader.Machine)
	}
	if stdFile.FileHeader.TimeDateStamp > 0 {
		info.TimeStamp = time.Unix(int64(stdFile.FileHeader.TimeDateStamp), 0).UTC().Format("2006-01-02 15:04:05")
	}
	var subsystem uint16
	switch header := stdFile.OptionalHeader.(type) {
	case *gopebug.OptionalHeader64:
		subsystem = header.Subsystem
		info.EntryPoint = fmt.Sprintf("0x%X", header.AddressOfEntryPoint)
		info.ImageBase = fmt.Sprintf("0x%X", header.ImageBase)
	case *gopebug.OptionalHeader32:
		subsystem = header.Subsystem
		info.EntryPoint = fmt.Sprintf("0x%X", header.AddressOfEntryPoint)
		info.ImageBase = fmt.Sprintf("0x%X", header.ImageBase)
	}
	if name, ok := subsystemNames[subsystem]; ok {
		info.Subsystem = name
	} else {
		info.Subsystem = fmt.Sprintf("%d", subsystem)
	}
	info.Sections = collectPeSections(stdFile)
	info.Imports = collectPeImports(pf)
	info.Exports = collectPeExports(pf)
	return info
}

func collectPeSections(pf *gopebug.File) []peSect {
	sects := make([]peSect, 0, len(pf.Sections))
	for _, s := range pf.Sections {
		sects = append(sects, peSect{
			Name:            strings.TrimRight(s.Name, "\x00"),
			VirtualSize:     fmt.Sprintf("%d", s.VirtualSize),
			VirtualAddress:  fmt.Sprintf("0x%X", s.VirtualAddress),
			SizeOfRawData:   fmt.Sprintf("%d", s.Size),
			Characteristics: fmt.Sprintf("0x%08X", s.Characteristics),
		})
	}
	return sects
}

func collectPeImports(pf *wpefile.File) []peImport {
	descs, err := pf.Imports()
	if err != nil {
		return nil
	}
	imports := make([]peImport, 0, len(descs))
	for _, d := range descs {
		funcs := make([]string, 0, len(d.Functions))
		for _, f := range d.Functions {
			funcs = append(funcs, peSymbolName(f.Name, uint32(f.Ordinal)))
		}
		imports = append(imports, peImport{Dll: d.DllName, Functions: funcs})
	}
	return imports
}

func collectPeExports(pf *wpefile.File) *peExport {
	exp, err := pf.Exports()
	if err != nil || exp == nil {
		return nil
	}
	funcs := make([]string, 0, len(exp.Functions))
	for _, f := range exp.Functions {
		funcs = append(funcs, peSymbolName(f.Name, f.Ordinal))
	}
	return &peExport{DllName: exp.DllName, Functions: funcs}
}

// peSymbolName 序号导入/导出统一为 "#N"（PE 惯例记法），具名原样。
func peSymbolName(name string, ordinal uint32) string {
	if name == "" {
		return fmt.Sprintf("#%d", ordinal)
	}
	return name
}
