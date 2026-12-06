package system

import (
	"fmt"
	"runtime"
	"strings"
	"time"
	"unsafe"

	ole "github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// CpuInfo 包含处理器信息。
type CpuInfo struct {
	Name         string  `json:"name"`
	Manufacturer string  `json:"manufacturer"`
	Cores        int     `json:"cores"`
	LogicalCores int     `json:"logical_cores"`
	SpeedMHz     float64 `json:"speed_mhz"`
}

// BiosInfo 包含 BIOS 信息。
type BiosInfo struct {
	Vendor  string `json:"vendor"`
	Version string `json:"version"`
	Date    string `json:"date"`
}

// MotherboardInfo 包含主板信息。
type MotherboardInfo struct {
	Vendor string `json:"vendor"`
	Model  string `json:"model"`
}

// MemoryModuleInfo 包含内存模块信息。
type MemoryModuleInfo struct {
	Slot         string `json:"slot"`
	SizeMB       uint64 `json:"size_mb"`
	SpeedMHz     uint32 `json:"speed_mhz"`
	Manufacturer string `json:"manufacturer"`
}

// GpuInfo 包含显卡信息。
type GpuInfo struct {
	Name   string `json:"name"`
	Driver string `json:"driver"`
	VRAMMB uint64 `json:"vram_mb"`
}

// DiskInfo 包含磁盘信息。
type DiskInfo struct {
	Model  string `json:"model"`
	SizeGB uint64 `json:"size_gb"`
	Type   string `json:"type"`
	Bus    string `json:"bus"`
}

// HardwareInfo 包含聚合的硬件信息。
type HardwareInfo struct {
	CPU         *CpuInfo           `json:"cpu"`
	BIOS        *BiosInfo          `json:"bios"`
	Motherboard *MotherboardInfo   `json:"motherboard"`
	Memory      []MemoryModuleInfo `json:"memory"`
	GPU         []GpuInfo          `json:"gpu"`
	Disk        []DiskInfo         `json:"disk"`
}

// GetHardware 收集系统的详细硬件信息。
func GetHardware() (*HardwareInfo, error) {
	hw := &HardwareInfo{
		CPU:         &CpuInfo{},
		BIOS:        &BiosInfo{},
		Motherboard: &MotherboardInfo{},
	}
	getCPUInfo(hw.CPU)
	getBIOSInfo(hw.BIOS)
	getMotherboardInfo(hw.Motherboard)
	getMemoryModules(hw)
	getGPUInfo(hw)
	getDiskInfo(hw)
	return hw, nil
}

// ---------- CPU ----------

func getCPUInfo(cpu *CpuInfo) {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE,
		`HARDWARE\DESCRIPTION\System\CentralProcessor\0`,
		registry.QUERY_VALUE)
	if err != nil {
		return
	}
	defer k.Close()

	if name, _, err := k.GetStringValue("ProcessorNameString"); err == nil {
		cpu.Name = strings.TrimSpace(name)
	}
	if vendor, _, err := k.GetStringValue("VendorIdentifier"); err == nil {
		cpu.Manufacturer = strings.TrimSpace(vendor)
	}
	if mhz, _, err := k.GetIntegerValue("~MHz"); err == nil {
		cpu.SpeedMHz = float64(mhz)
	}
	cpu.LogicalCores = getLogicalCPUCount()
	cpu.Cores = getPhysicalCPUCount()
}

// getLogicalCPUCount 通过 GetNativeSystemInfo 获取逻辑处理器数。
func getLogicalCPUCount() int {
	info := getNativeSystemInfo()
	return int(info.dwNumberOfProcessors)
}

// getPhysicalCPUCount 通过 GetLogicalProcessorInformationEx 获取物理核心数。
// XP 无该 API（Windows 7 引入）→ Find() 预检，缺失直接回退逻辑核数（避免 mustFind panic）。
func getPhysicalCPUCount() int {
	if err := procGetLogicalProcessorInformationEx.Find(); err != nil {
		// XP：无 GetLogicalProcessorInformationEx，物理核数退而求其次用逻辑核数
		return getLogicalCPUCount()
	}
	const relationProcessorCore = 0

	// First call to get buffer size (expected to fail with ERROR_INSUFFICIENT_BUFFER)
	var bufSize uint32
	ret, _, _ := procGetLogicalProcessorInformationEx.Call(
		uintptr(relationProcessorCore),
		0,
		uintptr(unsafe.Pointer(&bufSize)),
	)
	if ret != 0 || bufSize == 0 {
		// Fallback: use logical count
		return getLogicalCPUCount()
	}

	buf := make([]byte, bufSize)
	ret, _, _ = procGetLogicalProcessorInformationEx.Call(
		uintptr(relationProcessorCore),
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(unsafe.Pointer(&bufSize)),
	)
	if ret == 0 {
		return getLogicalCPUCount()
	}

	var count int
	offset := 0
	for offset+8 <= len(buf) {
		rel := *(*uint32)(unsafe.Pointer(&buf[offset]))
		size := *(*uint32)(unsafe.Pointer(&buf[offset+4]))
		if size == 0 {
			break
		}
		if rel == relationProcessorCore {
			count++
		}
		offset += int(size)
	}
	if count == 0 {
		return getLogicalCPUCount()
	}
	return count
}

// ---------- BIOS ----------

func getBIOSInfo(bios *BiosInfo) {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE,
		`HARDWARE\DESCRIPTION\System\BIOS`,
		registry.QUERY_VALUE)
	if err != nil {
		return
	}
	defer k.Close()

	if vendor, _, err := k.GetStringValue("BIOSVendor"); err == nil {
		bios.Vendor = vendor
	}
	if version, _, err := k.GetStringValue("BIOSVersion"); err == nil {
		bios.Version = version
	}
	if date, _, err := k.GetStringValue("BIOSReleaseDate"); err == nil {
		bios.Date = date
	}
}

// ---------- Motherboard ----------

func getMotherboardInfo(mb *MotherboardInfo) {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE,
		`HARDWARE\DESCRIPTION\System\BIOS`,
		registry.QUERY_VALUE)
	if err != nil {
		return
	}
	defer k.Close()

	if vendor, _, err := k.GetStringValue("SystemManufacturer"); err == nil {
		mb.Vendor = vendor
	}
	if model, _, err := k.GetStringValue("SystemProductName"); err == nil {
		mb.Model = model
	}
}

// ---------- WMI-based collectors (memory, GPU, disk) ----------

func getMemoryModules(hw *HardwareInfo) {
	rows, err := wmiQuery("SELECT * FROM Win32_PhysicalMemory")
	if err != nil {
		return
	}
	for _, row := range rows {
		hw.Memory = append(hw.Memory, MemoryModuleInfo{
			Slot:         getStr(row, "BankLabel"),
			SizeMB:       getUint64(row, "Capacity") / (1024 * 1024),
			SpeedMHz:     getUint32(row, "Speed"),
			Manufacturer: getStr(row, "Manufacturer"),
		})
	}
}

func getGPUInfo(hw *HardwareInfo) {
	rows, err := wmiQuery("SELECT * FROM Win32_VideoController")
	if err != nil {
		return
	}
	for _, row := range rows {
		hw.GPU = append(hw.GPU, GpuInfo{
			Name:   getStr(row, "Name"),
			Driver: getStr(row, "DriverVersion"),
			VRAMMB: getUint64(row, "AdapterRAM") / (1024 * 1024),
		})
	}
}

func getDiskInfo(hw *HardwareInfo) {
	rows, err := wmiQuery("SELECT * FROM Win32_DiskDrive")
	if err != nil {
		return
	}
	for _, d := range rows {
		driveType := getStr(d, "MediaType")
		if driveType == "" {
			driveType = "Fixed"
		}
		hw.Disk = append(hw.Disk, DiskInfo{
			Model:  getStr(d, "Model"),
			SizeGB: getUint64(d, "Size") / (1024 * 1024 * 1024),
			Type:   driveType,
			Bus:    getStr(d, "InterfaceType"),
		})
	}
}

// ---------- inline WMI helper ----------

// wmiTimeout 是单次 WMI 查询的超时上限。无人监督现场：WMI 服务僵死
// （ConnectServer/ExecQuery 挂起）是真实风险——超时后快速失败（该硬件字段留空）
// 而非无限阻塞卡死整场采集。COM 调用无法从外部中断，超时后 goroutine 泄漏
// 可接受（单次采集 3 个查询，量小；进程退出即终止）。
const wmiTimeout = 10 * time.Second

// wmiQuery 是 WMI 查询的对外入口：wmiQueryInner 的超时包装。
func wmiQuery(wql string) ([]map[string]interface{}, error) {
	return wmiQueryWithTimeout(wql, wmiTimeout, wmiQueryInner)
}

// wmiQueryWithTimeout 跑 inner（真实 COM 查询）并施加超时；超时返回带 wql 的错误。
// 拆分使超时逻辑可注入测试（fake inner 模拟挂起/快成功/快失败）。
func wmiQueryWithTimeout(wql string, timeout time.Duration, inner func(string) ([]map[string]interface{}, error)) ([]map[string]interface{}, error) {
	type result struct {
		rows []map[string]interface{}
		err  error
	}
	ch := make(chan result, 1)
	go func() {
		rows, err := inner(wql)
		ch <- result{rows, err}
	}()
	select {
	case r := <-ch:
		return r.rows, r.err
	case <-time.After(timeout):
		return nil, fmt.Errorf("wmi query timed out after %v: %s", timeout, wql)
	}
}

// wmiQueryInner 是实际的 WMI 查询实现（COM SWbemLocator → ConnectServer → ExecQuery）。
func wmiQueryInner(wql string) ([]map[string]interface{}, error) {
	// COM 的 CoInitializeEx/CoUninitialize 必须落在同一 OS 线程；本函数由
	// wmiQueryWithTimeout 放进 goroutine，不锁定会被 runtime 迁移线程，导致
	// CO_E_NOTINITIALIZED / RPC_E_CHANGED_MODE 间歇失败。
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if err := ole.CoInitializeEx(0, ole.COINIT_MULTITHREADED); err != nil {
		return nil, fmt.Errorf("CoInitializeEx failed: %w", err)
	}
	defer ole.CoUninitialize()

	unknown, err := oleutil.CreateObject("WbemScripting.SWbemLocator")
	if err != nil {
		return nil, fmt.Errorf("CreateObject SWbemLocator failed: %w", err)
	}
	defer unknown.Release()

	locator, err := unknown.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		return nil, fmt.Errorf("QueryInterface failed: %w", err)
	}
	defer locator.Release()

	serviceVar, err := oleutil.CallMethod(locator, "ConnectServer", "", "root\\cimv2")
	if err != nil {
		return nil, fmt.Errorf("ConnectServer failed: %w", err)
	}
	service := serviceVar.ToIDispatch()
	if service == nil {
		serviceVar.Clear()
		return nil, fmt.Errorf("ConnectServer returned nil service")
	}
	service.AddRef()
	serviceVar.Clear()
	defer service.Release()

	resultVar, err := oleutil.CallMethod(service, "ExecQuery", wql)
	if err != nil {
		return nil, fmt.Errorf("ExecQuery failed: %w", err)
	}
	defer resultVar.Clear()

	objectSet := resultVar.ToIDispatch()
	if objectSet == nil {
		return nil, fmt.Errorf("ExecQuery returned nil result set")
	}

	newEnum, err := objectSet.GetProperty("_NewEnum")
	if err != nil {
		return nil, fmt.Errorf("GetProperty _NewEnum failed: %w", err)
	}
	defer newEnum.Clear()

	enum, err := newEnum.ToIUnknown().IEnumVARIANT(ole.IID_IEnumVariant)
	if err != nil {
		return nil, fmt.Errorf("IEnumVARIANT failed: %w", err)
	}
	defer enum.Release()

	var columns []string
	var rows []map[string]interface{}

	for {
		item, length, err := enum.Next(1)
		if length == 0 {
			break
		}
		if err != nil {
			break
		}

		obj := item.ToIDispatch()
		if obj == nil {
			item.Clear()
			continue
		}

		if columns == nil {
			cols, colErr := discoverWmiColumns(obj)
			if colErr != nil {
				item.Clear()
				break
			}
			columns = cols
		}

		row := make(map[string]interface{}, len(columns))
		for _, col := range columns {
			valVar, propErr := oleutil.GetProperty(obj, col)
			if propErr == nil {
				row[col] = variantToValue(valVar)
				valVar.Clear()
			}
		}
		rows = append(rows, row)
		item.Clear()
	}

	return rows, nil
}

func discoverWmiColumns(obj *ole.IDispatch) ([]string, error) {
	propsVar, err := oleutil.GetProperty(obj, "Properties_")
	if err != nil {
		return nil, err
	}
	defer propsVar.Clear()

	props := propsVar.ToIDispatch()
	if props == nil {
		return nil, fmt.Errorf("nil WMI Properties_ collection")
	}

	newEnum, err := props.GetProperty("_NewEnum")
	if err != nil {
		return nil, err
	}
	defer newEnum.Clear()

	enum, err := newEnum.ToIUnknown().IEnumVARIANT(ole.IID_IEnumVariant)
	if err != nil {
		return nil, err
	}
	defer enum.Release()

	var columns []string
	for {
		pItem, pLen, pErr := enum.Next(1)
		if pLen == 0 {
			break
		}
		if pErr != nil {
			break
		}

		pObj := pItem.ToIDispatch()
		if pObj == nil {
			pItem.Clear()
			continue
		}

		nameVar, nameErr := oleutil.GetProperty(pObj, "Name")
		if nameErr == nil {
			columns = append(columns, nameVar.ToString())
			nameVar.Clear()
		}
		pItem.Clear()
	}
	return columns, nil
}

func variantToValue(v *ole.VARIANT) interface{} {
	if v == nil {
		return nil
	}
	switch v.VT {
	case ole.VT_I4:
		return int32(v.Val)
	case ole.VT_UI4:
		return uint32(v.Val)
	case ole.VT_I8:
		return int64(v.Val)
	case ole.VT_UI8:
		return uint64(v.Val)
	case ole.VT_R4:
		return float32(v.Val)
	case ole.VT_R8:
		return float64(v.Val)
	case ole.VT_BSTR:
		return v.ToString()
	case ole.VT_BOOL:
		return (v.Val & 0xffff) != 0
	case ole.VT_NULL, ole.VT_EMPTY:
		return nil
	default:
		return nil
	}
}

func getStr(row map[string]interface{}, key string) string {
	v, ok := row[key]
	if !ok || v == nil {
		return ""
	}
	s, ok := v.(string)
	if !ok {
		return ""
	}
	return s
}

func getUint64(row map[string]interface{}, key string) uint64 {
	v, ok := row[key]
	if !ok || v == nil {
		return 0
	}
	switch x := v.(type) {
	case uint64:
		return x
	case uint32:
		return uint64(x)
	case int32:
		return uint64(x)
	case int64:
		return uint64(x)
	case string:
		// WMI returns large numbers as strings
		var val uint64
		for _, c := range x {
			if c >= '0' && c <= '9' {
				val = val*10 + uint64(c-'0')
			}
		}
		return val
	default:
		return 0
	}
}

func getUint32(row map[string]interface{}, key string) uint32 {
	v, ok := row[key]
	if !ok || v == nil {
		return 0
	}
	switch x := v.(type) {
	case uint32:
		return x
	case uint64:
		return uint32(x)
	case int32:
		return uint32(x)
	case int64:
		return uint32(x)
	case string:
		var val uint64
		for _, c := range x {
			if c >= '0' && c <= '9' {
				val = val*10 + uint64(c-'0')
			}
		}
		return uint32(val)
	default:
		return 0
	}
}

// ---------- Native API wrappers ----------

// SYSTEM_INFO from Windows API
type systemInfo struct {
	wProcessorArchitecture      uint16
	wReserved                   uint16
	dwPageSize                  uint32
	lpMinimumApplicationAddress uintptr
	lpMaximumApplicationAddress uintptr
	dwActiveProcessorMask       uintptr
	dwNumberOfProcessors        uint32
	dwProcessorType             uint32
	dwAllocationGranularity     uint32
	wProcessorLevel             uint16
	wProcessorRevision          uint16
}

// getNativeSystemInfo wraps GetNativeSystemInfo via syscall.
func getNativeSystemInfo() *systemInfo {
	info := &systemInfo{}
	procGetNativeSystemInfo.Call(uintptr(unsafe.Pointer(info)))
	return info
}

var (
	procGetNativeSystemInfo              = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetNativeSystemInfo")
	procGetLogicalProcessorInformationEx = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetLogicalProcessorInformationEx")
)
