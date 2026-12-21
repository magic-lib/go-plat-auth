// Package enforcer 在业务服务内存中做权限判定：从 Casdoor 拉取本系统（域）的策略，
// 按版本号定期核对，收到变更通知时立即重新加载。
package enforcer

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/casbin/casbin/v2"
	"github.com/casbin/casbin/v2/model"
	"github.com/magic-lib/go-plat-auth/sdk/client"
)

const defaultRefreshInterval = 60 * time.Second

// ErrNotLoaded 表示策略从未加载成功，此时一律拒绝。
var ErrNotLoaded = errors.New("enforcer: policies not loaded")

// PolicySource 提供策略，*client.Client 实现了它。
type PolicySource interface {
	GetPermissionPolicies(ctx context.Context, domain string, version string) (*client.PermissionPolicies, error)
}

// Config 是本地判定的配置。
type Config struct {
	Domain          string        // 本系统的域，例如 credit
	RefreshInterval time.Duration // 定期核对版本的间隔，默认 60 秒
	LoadTimeout     time.Duration // 单次拉取超时，默认 10 秒
	OnError         func(error)   // 后台加载失败时回调，用于记录日志；为空则忽略
}

// Enforcer 是本地判定器，可并发使用。加载失败时沿用上一次成功加载的策略。
type Enforcer struct {
	src    PolicySource
	cfg    Config
	notify chan struct{}

	mu       sync.RWMutex
	casbin   *casbin.SyncedEnforcer
	version  string
	owner    string          // 已加载策略所属的组织，例如 zamloan-test
	logins   []string        // 已获准使用其账号的组织（账号共享），按申请顺序
	userOrgs []string        // 用户可以来自的组织，按查找顺序；为空表示只有本组织
	subjects map[string]bool // 规则中出现过的主体（p、g 规则第一列），用于在多个组织里查找用户
	loadedAt time.Time

	loadMu sync.Mutex
}

// New 创建本地判定器，需要再调用 Load 或 Start 才会加载策略。
func New(src PolicySource, cfg Config) (*Enforcer, error) {
	if src == nil {
		return nil, errors.New("enforcer: policy source is required")
	}
	if cfg.Domain == "" {
		return nil, errors.New("enforcer: domain is required")
	}
	if cfg.RefreshInterval <= 0 {
		cfg.RefreshInterval = defaultRefreshInterval
	}
	if cfg.LoadTimeout <= 0 {
		cfg.LoadTimeout = 10 * time.Second
	}
	return &Enforcer{src: src, cfg: cfg, notify: make(chan struct{}, 1)}, nil
}

// Load 拉取一次策略。版本未变化时不重建；失败时保留旧策略并返回错误。
func (e *Enforcer) Load(ctx context.Context) error {
	e.loadMu.Lock()
	defer e.loadMu.Unlock()

	e.mu.RLock()
	version := e.version
	e.mu.RUnlock()

	ctx, cancel := context.WithTimeout(ctx, e.cfg.LoadTimeout)
	defer cancel()

	p, err := e.src.GetPermissionPolicies(ctx, e.cfg.Domain, version)
	if err != nil {
		return fmt.Errorf("enforcer: load policies of domain %s: %w", e.cfg.Domain, err)
	}
	if p.NotModified && version != "" {
		e.mu.Lock()
		e.loadedAt = time.Now()
		e.mu.Unlock()
		return nil
	}

	ce, err := buildCasbin(p)
	if err != nil {
		return fmt.Errorf("enforcer: build policies of domain %s: %w", e.cfg.Domain, err)
	}

	e.mu.Lock()
	e.casbin = ce
	e.version = p.Version
	e.owner = p.Owner
	e.logins = append([]string(nil), p.LoginOrganizations...)
	e.userOrgs = append([]string(nil), p.UserOrganizations...)
	e.subjects = ruleSubjects(p)
	e.loadedAt = time.Now()
	e.mu.Unlock()
	return nil
}

func buildCasbin(p *client.PermissionPolicies) (*casbin.SyncedEnforcer, error) {
	if p.ModelText == "" {
		return nil, errors.New("empty model text")
	}
	m, err := model.NewModelFromString(p.ModelText)
	if err != nil {
		return nil, fmt.Errorf("parse model: %w", err)
	}
	ce, err := casbin.NewSyncedEnforcer(m)
	if err != nil {
		return nil, fmt.Errorf("new casbin enforcer: %w", err)
	}
	if len(p.Policies) > 0 {
		if _, err := ce.AddPolicies(p.Policies); err != nil {
			return nil, fmt.Errorf("add policies: %w", err)
		}
	}
	if len(p.GroupingPolicies) > 0 {
		if _, err := ce.AddGroupingPolicies(p.GroupingPolicies); err != nil {
			return nil, fmt.Errorf("add grouping policies: %w", err)
		}
	}
	return ce, nil
}

// Start 在后台按间隔核对版本，并响应 Notify；ctx 取消后退出。调用前建议先同步调用一次 Load。
func (e *Enforcer) Start(ctx context.Context) {
	go func() {
		ticker := time.NewTicker(e.cfg.RefreshInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			case <-e.notify:
			}
			if err := e.Load(ctx); err != nil && e.cfg.OnError != nil && ctx.Err() == nil {
				e.cfg.OnError(err)
			}
		}
	}()
}

// Notify 通知后台尽快重新加载（例如收到权限变更消息时调用），不会阻塞。
func (e *Enforcer) Notify() {
	select {
	case e.notify <- struct{}{}:
	default:
	}
}

// Enforce 判定 sub（Casdoor 用户 ID，形如 组织/用户名）能否对 obj 执行 act。
// 策略从未加载成功时返回 false 和 ErrNotLoaded。
func (e *Enforcer) Enforce(sub string, obj string, act string) (bool, error) {
	e.mu.RLock()
	ce := e.casbin
	e.mu.RUnlock()
	if ce == nil {
		return false, ErrNotLoaded
	}
	ok, err := ce.Enforce(sub, e.cfg.Domain, obj, act)
	if err != nil {
		return false, fmt.Errorf("enforcer: enforce: %w", err)
	}
	return ok, nil
}

// Version 返回当前策略版本号，未加载时为空。
func (e *Enforcer) Version() string {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.version
}

// Organization 返回已加载策略所属的组织（含环境），未加载时为空。
func (e *Enforcer) Organization() string {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.owner
}

// LoginOrganizations 返回已获准使用其账号的组织（账号共享），按申请顺序；未加载或没有时为空。
func (e *Enforcer) LoginOrganizations() []string {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return append([]string(nil), e.logins...)
}

// UserOrganizations 返回规则里用户可以来自的组织，按查找顺序；未加载或 Casdoor 未导出时为空。
func (e *Enforcer) UserOrganizations() []string {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return append([]string(nil), e.userOrgs...)
}

func ruleSubjects(p *client.PermissionPolicies) map[string]bool {
	res := make(map[string]bool, len(p.Policies)+len(p.GroupingPolicies))
	for _, rules := range [][][]string{p.Policies, p.GroupingPolicies} {
		for _, rule := range rules {
			if len(rule) > 0 {
				res[rule[0]] = true
			}
		}
	}
	return res
}

// LoadedAt 返回最近一次成功拉取（含版本未变化）的时间。
func (e *Enforcer) LoadedAt() time.Time {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.loadedAt
}
