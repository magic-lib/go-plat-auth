package enforcer

import "fmt"

// Decision 是三态判定结果，用于需要区分「明确拒绝」和「没有配置」的场景（例如菜单权限继承）。
type Decision int

const (
	// DecisionNone 表示没有任何规则命中。
	DecisionNone Decision = iota
	// DecisionAllow 表示有允许规则命中，且没有拒绝规则命中。
	DecisionAllow
	// DecisionDeny 表示有拒绝规则命中（拒绝优先）。
	DecisionDeny
)

// String 返回判定结果的名称。
func (d Decision) String() string {
	switch d {
	case DecisionAllow:
		return "allow"
	case DecisionDeny:
		return "deny"
	default:
		return "none"
	}
}

// Decide 判定 sub（形如 组织/用户名）对 obj 执行 act 的三态结果。
// 策略从未加载成功时返回 DecisionNone 和 ErrNotLoaded。
func (e *Enforcer) Decide(sub string, obj string, act string) (Decision, error) {
	e.mu.RLock()
	ce := e.casbin
	e.mu.RUnlock()
	if ce == nil {
		return DecisionNone, ErrNotLoaded
	}
	ok, explain, err := ce.EnforceEx(sub, e.cfg.Domain, obj, act)
	if err != nil {
		return DecisionNone, fmt.Errorf("enforcer: enforce: %w", err)
	}
	switch {
	case ok:
		return DecisionAllow, nil
	case len(explain) > 0:
		// 未通过但有命中的规则，说明是拒绝规则生效
		return DecisionDeny, nil
	default:
		return DecisionNone, nil
	}
}

// DecideSubject 与 Decide 相同，主体用 Subject 传入。
func (e *Enforcer) DecideSubject(s Subject, obj string, act string) (Decision, error) {
	id, err := e.subjectID(s)
	if err != nil {
		return DecisionNone, err
	}
	return e.Decide(id, obj, act)
}
