// Package svc 提供服务能力层的纯 builtin 实现（v3：签名即契约）。
// 由 internal/capabilities 显式注册为 predeclared（svc_list），
// 不再走 Collector/CommandSpec 声明机制。错误统一前缀 svc_list:。
// 减薄：svc_list 只返回纯 SCM 字段（wsvc.List() 直通映射）——fileInfo/@sha1/description
// 富化已砍（Unix 组合：消费方需要时在 star 侧用 file.info 单查，不做强制 eager）。
package svc

import (
	wsvc "github.com/kitsch-9527/wcorefx/service"
)

// ServiceEntry 减薄后的纯 SCM 字段契约（对应 svc_list 输出）。
// imagePath 保持原始 BinaryPathName（带引号参数）——证据值，清洗是消费方过滤器的职责。
type ServiceEntry struct {
	ServiceName string `json:"serviceName" desc:"服务名"       semantic:"ServiceName"`
	DisplayName string `json:"displayName" desc:"显示名"       semantic:""`
	ImagePath   string `json:"imagePath"   desc:"可执行路径"    semantic:"ImagePath"`
	ServiceType string `json:"serviceType" desc:"服务类型"      semantic:""`
	StartType   string `json:"startType"   desc:"启动类型"      semantic:"StartType"`
	State       string `json:"state"       desc:"运行状态"      semantic:"State"`
	Pid         uint32 `json:"pid"         desc:"进程 ID"      semantic:"PID"`
	UserName    string `json:"userName"    desc:"运行用户"      semantic:"UserName"`
}

// GetServices 获取所有服务列表（纯 SCM 字段直通映射，无文件富化）。
func GetServices() ([]ServiceEntry, error) {
	services, err := wsvc.List()
	if err != nil {
		return nil, err
	}
	result := make([]ServiceEntry, 0, len(services))
	for _, s := range services {
		result = append(result, ServiceEntry{
			ServiceName: s.Name,
			DisplayName: s.DisplayName,
			State:       s.Status,
			Pid:         s.PID,
			StartType:   s.StartType,
			ServiceType: s.ServiceType,
			ImagePath:   s.ImagePath,
			UserName:    s.Account,
		})
	}
	return result, nil
}
