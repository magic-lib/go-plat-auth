package enforcer

import (
	"errors"
	"fmt"
	"strings"
)

// ErrInvalidSubject 表示判定主体不合法：组织或名称为空、含 "/" 或首尾空白。
var ErrInvalidSubject = errors.New("enforcer: invalid subject")

// Subject 是判定主体，可以是用户，也可以是角色。组织与名称分开传入，由 SDK 拼成 Casdoor 的 ID（组织/名称）。
type Subject struct {
	Organization string // 组织名，例如 zamloan
	Name         string // 用户名或角色名，不含组织，例如 alice、credit_auditor
}

// ID 校验并返回 Casdoor ID，形如 zamloan/alice。
func (s Subject) ID() (string, error) {
	if err := validatePart("organization", s.Organization); err != nil {
		return "", err
	}
	if err := validatePart("name", s.Name); err != nil {
		return "", err
	}
	return s.Organization + "/" + s.Name, nil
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
