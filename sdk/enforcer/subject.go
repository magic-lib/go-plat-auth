package enforcer

import (
	"errors"
	"fmt"
	"strings"
)

// ErrInvalidSubject 表示判定主体不合法：组织或名称为空、含 "/" 或首尾空白，或类型未知。
var ErrInvalidSubject = errors.New("enforcer: invalid subject")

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

// Subject 是判定主体。组织与名称分开传入，由 SDK 拼成策略中的 ID；Kind 不填时按用户处理。
type Subject struct {
	Organization string // 组织名，例如 zamloan
	Name         string // 用户名或角色名，不含组织，例如 alice、credit_auditor
	Kind         Kind   // KindUser（默认）或 KindRole
}

// ID 校验并返回策略中的 ID：用户形如 zamloan/alice，角色形如 role:zamloan/credit_auditor。
func (s Subject) ID() (string, error) {
	if err := validatePart("organization", s.Organization); err != nil {
		return "", err
	}
	if err := validatePart("name", s.Name); err != nil {
		return "", err
	}
	switch s.Kind {
	case KindUser:
		return s.Organization + "/" + s.Name, nil
	case KindRole:
		return RolePrefix + s.Organization + "/" + s.Name, nil
	default:
		return "", fmt.Errorf("%w: unknown kind %d", ErrInvalidSubject, int(s.Kind))
	}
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
	id, err := s.ID()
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
