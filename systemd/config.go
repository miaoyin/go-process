package systemd

import (
    "github.com/kardianos/service"
)

type Option func(cfg *service.Config)

func NewConfig(name string, opts ...Option) *service.Config {
    cfg := &service.Config{
        Name: name,
    }
    for _, opt := range opts {
        opt(cfg)
    }
    return cfg
}

func NewInstallConfig(name, displayName, description string, opts ...Option) *service.Config {
    opts = append([]Option{WithDisplayName(displayName), WithDescription(description)}, opts...)
    return NewConfig(name, opts...)
}

//WithDisplayName 展示名称
// Name和DisplayName理解
//   1. windows服务有名称和展示名称的区别
//   2. Linux 没有DisplayName
func WithDisplayName(displayName string) Option {
    return func(cfg *service.Config) {
        cfg.DisplayName = displayName
    }
}

func WithDescription(description string) Option {
    return func(cfg *service.Config) {
        cfg.Description = description
    }
}

//WithArguments 启动参数, 在exe后面
func WithArguments(arguments []string) Option {
    return func(cfg *service.Config) {
        cfg.Arguments = arguments
    }
}

//WithUserName 用户名
func WithUserName(userName string) Option {
    return func(cfg *service.Config) {
        cfg.UserName = userName
    }
}

//WithWorkingDirectory 工作目录
func WithWorkingDirectory(workingDirectory string) Option {
    return func(cfg *service.Config) {
        cfg.WorkingDirectory = workingDirectory
    }
}

//WithEnvVars 环境变量
func WithEnvVars(vars map[string]string) Option {
    return func(cfg *service.Config) {
        cfg.EnvVars = vars
    }
}

//WithDependencies 依赖
func WithDependencies(depends []string) Option {
    return func(cfg *service.Config) {
        cfg.Dependencies = depends
    }
}
