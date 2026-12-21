package enforcer

import (
	"errors"
	"fmt"
	"strings"

	"github.com/magic-lib/go-plat-auth/sdk/client"
)

// ErrInvalidSubject 表示判定主体不合法：组织或名称为空、含 "/" 或首尾空白，或类型未知。
var ErrInvalidSubject = errors.New("enforcer: invalid subject")

// ErrOrganizationMismatch 表示主体的组织（含环境）与已加载策略的组织不同，通常是 Env 传错了。
var ErrOrganizationMismatch = errors.New("enforcer: subject organization does not match the loaded policies")

// Kind 是主体类型。
type Kind int

const (
	// KindUser 表示用户，是默认值。
	KindUser Kind = iota
	// KindRole 表示角色。
	KindRole
)

// RolePrefix 是 Casdoor 策略导出中角色 ID 的前缀，与用户 ID 区分，同名的用户和角色不会混在一起。
const RolePrefix = "role:"

// String 返回主体类型的名称。
func (k Kind) String() string {
	switch k {
	case KindUser:
		return "user"
	case KindRole:
		return "role"
	default:
		return fmt.Sprintf("kind(%d)", int(k))
	}
}

// Subject 是判定主体。组织、环境与名称分开传入，由 SDK 拼成策略中的 ID；Kind 不填时按用户处理。
type Subject struct {
	Organization string // 组织名，例如 zamloan
	Env          string // 环境，例如 test、pro；非空时实际组织为「Organization-Env」，为空时就是 Organization
	Name         string // 用户名或角色名，不含组织，例如 alice、credit_auditor
	Kind         Kind   // KindUser（默认）或 KindRole
}

// Owner 校验并返回实际组织名（含环境），例如 zamloan-test。
func (s Subject) Owner() (string, error) {
	if err := validatePart("organization", s.Organization); err != nil {
		return "", err
	}
	if s.Env != "" {
		if err := validatePart("env", s.Env); err != nil {
			return "", err
		}
	}
	return client.OrganizationName(s.Organization, s.Env), nil
}

// ID 校验并返回策略中的 ID：用户形如 zamloan-test/alice，角色形如 role:zamloan-test/credit_auditor。
// 账号共享时用户在登录组织里，判定时由 Enforcer 按已加载的登录组织依次查找，见 EnforceSubject。
func (s Subject) ID() (string, error) {
	owner, err := s.Owner()
	if err != nil {
		return "", err
	}
	if err := validatePart("name", s.Name); err != nil {
		return "", err
	}
	switch s.Kind {
	case KindUser:
		return owner + "/" + s.Name, nil
	case KindRole:
		return RolePrefix + owner + "/" + s.Name, nil
	default:
		return "", fmt.Errorf("%w: unknown kind %d", ErrInvalidSubject, int(s.Kind))
	}
}

// subjectID 返回主体在已加载规则中的 ID，并核对其组织（含环境）与已加载策略的组织一致；策略未声明组织时不核对。
// 用户按 Casdoor 导出的 userOrganizations 依次查找，取第一个在规则中出现的，都没有时取第一个（判定结果为不允许）：
// 混用模式（默认）本组织在前，再按申请顺序排登录组织；独占模式有共享时只查登录组织；没有共享时只查本组织。
// 同名用户在不同组织是不同的人，不会合并权限；要精确区分来源，用 Enforce 直接传完整的用户 ID（中间件即如此）。
func (e *Enforcer) subjectID(s Subject) (string, error) {
	id, err := s.ID()
	if err != nil {
		return "", err
	}
	owner, _ := s.Owner()

	e.mu.RLock()
	defer e.mu.RUnlock()
	if e.owner != "" && e.owner != owner {
		return "", fmt.Errorf("%w: subject %q, loaded %q", ErrOrganizationMismatch, owner, e.owner)
	}
	if s.Kind != KindUser {
		return id, nil
	}
	orgs := e.userOrgs
	if len(orgs) == 0 && len(e.logins) > 0 {
		// 旧版 Casdoor 不导出 userOrganizations：有共享时只用登录组织
		orgs = e.logins
	}
	if len(orgs) == 0 {
		return id, nil
	}
	for _, org := range orgs {
		if candidate := org + "/" + s.Name; e.subjects[candidate] {
			return candidate, nil
		}
	}
	return orgs[0] + "/" + s.Name, nil
}

func validatePart(field string, v string) error {
	switch {
	case v == "":
		return fmt.Errorf("%w: %s is empty", ErrInvalidSubject, field)
	case strings.Contains(v, "/"):
		return fmt.Errorf("%w: %s %q contains '/'", ErrInvalidSubject, field, v)
	case strings.TrimSpace(v) != v:
		return fmt.Errorf("%w: %s %q has leading or trailing spaces", ErrInvalidSubject, field, v)
	}
	return nil
}

// EnforceSubject 判定主体（用户或角色）能否对 obj 执行 act。主体不合法时返回 false 和 ErrInvalidSubject。
func (e *Enforcer) EnforceSubject(s Subject, obj string, act string) (bool, error) {
	id, err := e.subjectID(s)
	if err != nil {
		return false, err
	}
	return e.Enforce(id, obj, act)
}

// EnforceAny 依次判定多个主体，任一允许即返回 true。用于服务自己管理用户角色、按角色判定的场景。
// 任一主体不合法或判定出错时返回 false 和错误；subjects 为空时返回 false。
func (e *Enforcer) EnforceAny(subjects []Subject, obj string, act string) (bool, error) {
	for _, s := range subjects {
		ok, err := e.EnforceSubject(s, obj, act)
		if err != nil {
			return false, err
		}
		if ok {
			return true, nil
		}
	}
	return false, nil
}
