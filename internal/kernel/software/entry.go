package software

// SoftwareEntry 表示一个已安装的软件条目。
type SoftwareEntry struct {
	Name              string `json:"name"             desc:"软件名称"`
	Version           string `json:"version"          desc:"版本号"`
	Publisher         string `json:"publisher"        desc:"发布者"`
	Installed         string `json:"installed"        desc:"安装日期(YYYY-MM-DD)"`
	SizeKB            uint32 `json:"sizeKB"           desc:"大小(KB)"`
	InstallSource     string `json:"installSource"    desc:"安装来源"`
	UninstallString   string `json:"uninstallString"  desc:"卸载字符串"`
	Arch              string `json:"arch"             desc:"32-bit/64-bit"`
	SubKey            string `json:"subKey"           desc:"注册表子键名"`
	SystemComponent   bool   `json:"-"                desc:"系统组件标记(内部)"`
	ReleaseType       string `json:"-"                desc:"发布类型(内部)"`
	IsMinorUpdate     bool   `json:"-"                desc:"次要更新标记(内部)"`
	ParentKeyName     string `json:"-"                desc:"父组件键名(内部)"`
	ParentDisplayName string `json:"-"               desc:"父组件显示名(内部)"`
}

// FilterEntry 判断是否保留该条目。返回 true=保留，false=过滤。
// all=true 时跳过所有过滤。
func FilterEntry(e *SoftwareEntry, all bool) bool {
	if all {
		return true
	}

	// 系统组件
	if e.SystemComponent {
		return false
	}

	// 空名称
	if e.Name == "" {
		return false
	}

	// 补丁/更新
	if e.IsMinorUpdate {
		return false
	}
	switch e.ReleaseType {
	case "Security Update", "Update Rollup", "Hotfix", "Update":
		return false
	}

	// 子组件（父组件引用）
	if e.ParentKeyName != "" || e.ParentDisplayName != "" {
		return false
	}

	return true
}

// FormatInstallDate 将 YYYYMMDD 格式转为 YYYY-MM-DD。
// 输入不是 8 位纯数字时返回原始字符串。
func FormatInstallDate(raw string) string {
	if len(raw) != 8 {
		return raw
	}
	bs := []byte(raw)
	for _, b := range bs {
		if b < '0' || b > '9' {
			return raw
		}
	}
	return string(bs[:4]) + "-" + string(bs[4:6]) + "-" + string(bs[6:8])
}
