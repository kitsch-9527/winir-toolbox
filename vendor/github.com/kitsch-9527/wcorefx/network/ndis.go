//go:build windows

package network

import (
	"fmt"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows/registry"

	"github.com/kitsch-9527/wcorefx/kernel"
)

// NDISType classifies an NDIS driver.
type NDISType int

const (
	NDISTypeUnknown  NDISType = iota // Unclassified driver
	NDISTypeMiniport                 // Physical NIC miniport driver
	NDISTypeProtocol                 // Protocol driver (TCP/IP, etc.)
	NDISTypeFilter                   // Filter driver (WFP, etc.)
)

// NDISDriver describes an NDIS-related driver.
type NDISDriver struct {
	Name        string   // Driver service name
	DisplayName string   // Friendly name
	Type        NDISType // Classification
	ServiceName string   // Registry service key name
	Bindings    []string // Protocol bindings (for protocol drivers)
}

const netClassGUID = `{4d36e972-e325-11ce-bfc1-08002be10318}`
const netClassKey = `SYSTEM\CurrentControlSet\Control\Class\` + netClassGUID

// Miniports returns NDIS miniport (NIC) drivers via registry enumeration.
// Reads HKLM\SYSTEM\CurrentControlSet\Control\Class\{4d36e972-e325-11ce-bfc1-08002be10318}.
func Miniports() ([]NDISDriver, error) {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, netClassKey, registry.ENUMERATE_SUB_KEYS)
	if err != nil {
		return nil, fmt.Errorf("Miniports: open net class key: %w", err)
	}
	defer k.Close()

	subKeys, err := k.ReadSubKeyNames(0)
	if err != nil {
		return nil, fmt.Errorf("Miniports: enumerate subkeys: %w", err)
	}

	var drivers []NDISDriver
	for _, sk := range subKeys {
		skPath := netClassKey + `\` + sk
		skKey, err := registry.OpenKey(registry.LOCAL_MACHINE, skPath, registry.QUERY_VALUE)
		if err != nil {
			continue
		}

		driverDesc, _, err := skKey.GetStringValue("DriverDesc")
		if err != nil {
			skKey.Close()
			continue
		}

		serviceName, _, _ := skKey.GetStringValue("Driver")
		skKey.Close()

		drivers = append(drivers, NDISDriver{
			Name:        sk,
			DisplayName: driverDesc,
			Type:        NDISTypeMiniport,
			ServiceName: serviceName,
		})
	}

	if len(drivers) == 0 {
		return nil, fmt.Errorf("Miniports: no miniport drivers found")
	}

	return drivers, nil
}

// Protocols returns NDIS protocol drivers via registry.
// Reads HKLM\SYSTEM\CurrentControlSet\Services\*\Linkage for protocol bindings.
func Protocols() ([]NDISDriver, error) {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, `SYSTEM\CurrentControlSet\Services`, registry.ENUMERATE_SUB_KEYS)
	if err != nil {
		return nil, fmt.Errorf("Protocols: open services key: %w", err)
	}
	defer k.Close()

	serviceNames, err := k.ReadSubKeyNames(0)
	if err != nil {
		return nil, fmt.Errorf("Protocols: enumerate services: %w", err)
	}

	var protocols []NDISDriver
	for _, name := range serviceNames {
		svcPath := `SYSTEM\CurrentControlSet\Services\` + name
		svcKey, err := registry.OpenKey(registry.LOCAL_MACHINE, svcPath, registry.QUERY_VALUE)
		if err != nil {
			continue
		}

		// Check group -- NDIS protocol drivers are in NDIS or PNP_TDI group.
		group, _, err := svcKey.GetStringValue("Group")
		if err != nil {
			svcKey.Close()
			continue
		}
		if !strings.HasPrefix(group, "NDIS") && !strings.EqualFold(group, "PNP_TDI") {
			svcKey.Close()
			continue
		}

		// Check type: SERVICE_KERNEL_DRIVER (1) or SERVICE_FILE_SYSTEM_DRIVER (2).
		svcType, _, err := svcKey.GetIntegerValue("Type")
		if err != nil || (svcType != 1 && svcType != 2) {
			svcKey.Close()
			continue
		}

		displayName, _, _ := svcKey.GetStringValue("DisplayName")
		if displayName == "" {
			displayName = name
		}

		svcKey.Close()

		// Read protocol bindings from Linkage subkey.
		var bindings []string
		linkPath := svcPath + `\Linkage`
		linkKey, err := registry.OpenKey(registry.LOCAL_MACHINE, linkPath, registry.QUERY_VALUE)
		if err == nil {
			bind, _, err := linkKey.GetStringsValue("Bind")
			if err == nil {
				bindings = bind
			}
			linkKey.Close()
		}

		protocols = append(protocols, NDISDriver{
			Name:        name,
			DisplayName: displayName,
			Type:        NDISTypeProtocol,
			ServiceName: name,
			Bindings:    bindings,
		})
	}

	if len(protocols) == 0 {
		return nil, fmt.Errorf("Protocols: no NDIS protocol drivers found")
	}

	return protocols, nil
}

// NDISDrivers classifies all loaded drivers by checking which are NDIS-related.
// Combines obj.DriverList() with registry classification.
func NDISDrivers() ([]NDISDriver, error) {
	// Get loaded kernel drivers.
	driverBases, err := kernel.DriverList()
	if err != nil {
		return nil, fmt.Errorf("NDISDrivers: DriverList: %w", err)
	}

	// Build miniport service name -> NDISDriver map (non-fatal if fails).
	miniportMap := make(map[string]NDISDriver)
	if miniports, err := Miniports(); err == nil {
		for _, m := range miniports {
			if m.ServiceName != "" {
				miniportMap[strings.ToLower(m.ServiceName)] = m
			}
		}
	}

	// Build protocol service name -> NDISDriver map (non-fatal if fails).
	protocolMap := make(map[string]NDISDriver)
	if protocols, err := Protocols(); err == nil {
		for _, p := range protocols {
			protocolMap[strings.ToLower(p.ServiceName)] = p
		}
	}

	var drivers []NDISDriver
	for _, db := range driverBases {
		rawName, err := kernel.DriverName(db)
		if err != nil {
			continue
		}

		// Strip file extension to get the service name.
		svcName := strings.ToLower(rawName)
		if ext := filepath.Ext(svcName); ext != "" {
			svcName = strings.TrimSuffix(svcName, ext)
		}

		if mp, ok := miniportMap[svcName]; ok {
			drivers = append(drivers, NDISDriver{
				Name:        mp.Name,
				DisplayName: mp.DisplayName,
				Type:        NDISTypeMiniport,
				ServiceName: mp.ServiceName,
			})
		} else if pp, ok := protocolMap[svcName]; ok {
			drivers = append(drivers, NDISDriver{
				Name:        pp.Name,
				DisplayName: pp.DisplayName,
				Type:        NDISTypeProtocol,
				ServiceName: pp.ServiceName,
				Bindings:    pp.Bindings,
			})
		} else if strings.Contains(svcName, "ndis") ||
			strings.Contains(svcName, "wfp") ||
			strings.Contains(svcName, "net") {
			drivers = append(drivers, NDISDriver{
				Name:        rawName,
				DisplayName: rawName,
				Type:        NDISTypeUnknown,
				ServiceName: svcName,
			})
		}
	}

	if len(drivers) == 0 {
		return nil, fmt.Errorf("NDISDrivers: no NDIS drivers found")
	}

	return drivers, nil
}
