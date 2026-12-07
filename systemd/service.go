package systemd

import (
    "context"
    "fmt"
    "runtime/debug"
    "sync"

    "github.com/kardianos/service"
)

//Service 系统服务
type Service struct {
    //启动(必需)
    OnRun func(ctx context.Context) error
    //停止(可选)
    OnStop func(ctx context.Context) error
    //错误信息, 日志接口(可选, 最好有)
    OnError func(err error)

    mu     sync.Mutex
    ready  bool
    ctx    context.Context
    cancel context.CancelFunc
}

//Start 启动
func (s *Service) Start(_ service.Service) error {
    s.mu.Lock()
    defer s.mu.Unlock()
    if s.ready {
        return nil
    }

    runCtx, runCancel := context.WithCancel(context.Background())
    s.ctx = runCtx
    s.cancel = runCancel
    go func() {
        defer func() {
            if err := recover(); err != nil {
                finalErr := fmt.Errorf("%v\n stack: %s", err, string(debug.Stack()))
                if s.OnError != nil {
                    s.OnError(finalErr)
                }
            }
        }()
        err := s.OnRun(runCtx)
        if err != nil && s.OnError != nil {
            s.OnError(err)
        }
    }()
    s.ready = true
    return nil
}

//Stop 停止
func (s *Service) Stop(_ service.Service) error {
    s.mu.Lock()
    defer s.mu.Unlock()
    if !s.ready {
        return nil
    }
    s.ready = false

    if s.cancel != nil {
        s.cancel()
    }

    if s.OnStop != nil {
        return s.OnStop(context.Background())
    }
    return nil
}
