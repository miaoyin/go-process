package systemd

import (
    "fmt"

    "github.com/kardianos/service"
)

func NewSystemdService(name string, s service.Interface) (service.Service, error) {
    return service.New(s, NewConfig(name))
}

//ControlSystemdService 控制服务
// 不包括install, install复杂单独处理
func ControlSystemdService(serviceName string, action string) error {
    switch action {
    case "start", "stop", "restart", "uninstall":
        systemService, err := NewSystemdService(serviceName, nil)
        if err != nil {
            return err
        }
        return service.Control(systemService, action)
    default:
        return fmt.Errorf("unknown control systemd action: %s", action)
    }
}

// RebootSystemdService 重启服务
func RebootSystemdService(serviceName string) error {
    //忽略错误
    //linux返回错误 "signal: terminated"
    // arm "EOF:"
    return ControlSystemdService(serviceName, "restart")
}

// StopSystemdService 停止服务
func StopSystemdService(serviceName string) error {
    //忽略错误
    //Linux返回错误 "signal: terminated"
    // arm "EOF:"
    return ControlSystemdService(serviceName, "stop")
}
