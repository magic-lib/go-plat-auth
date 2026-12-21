// Copyright 2026 The go-plat-auth Authors. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package object

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/casdoor/casdoor/util"
)

// PermissionPolicies 是一个组织（可选限定到一个域）下全部已启用权限展开后的完整策略，
// 供外部服务加载到自己的 Casbin enforcer 中做本地判定。
// g 规则（用户/分组属于哪个角色、子角色）不落库，这里与 Enforce 一样在运行时由角色数据重建。
type PermissionPolicies struct {
	Owner            string     `json:"owner"`
	Domain           string     `json:"domain"`
	Model            string     `json:"model"`
	ModelText        string     `json:"modelText"`
	PermissionIds    []string   `json:"permissionIds"`
	Policies         [][]string `json:"policies"`
	GroupingPolicies [][]string `json:"groupingPolicies"`
	// LoginOrganizations 是本组织已获准使用其账号的组织（账号共享），按申请顺序
	LoginOrganizations []string `json:"loginOrganizations"`
	// LoginMode 是本组织的账号模式：Mixed（默认，本组织账号和共享账号都可用）或 Exclusive（有共享时只用共享账号）
	LoginMode string `json:"loginMode"`
	// UserOrganizations 是规则里用户可以来自的组织，按判定时的查找顺序：Mixed 时本组织在前，再按申请顺序排登录组织
	UserOrganizations []string `json:"userOrganizations"`
	Version           string   `json:"version"`
	NotModified       bool     `json:"notModified"`
}

// GetPermissionPolicies 导出 owner 下已启用权限的 p、g 规则。
// domain 非空时只保留该域的规则；modelId 非空时只导出使用该模型的权限，
// 为空时要求这些权限使用同一个模型。
func GetPermissionPolicies(owner string, domain string, modelId string) (*PermissionPolicies, error) {
	if owner == "" {
		return nil, fmt.Errorf("the owner should not be empty")
	}

	permissions, err := GetPermissions(owner)
	if err != nil {
		return nil, err
	}

	targets := filterExportPermissions(permissions, domain, modelId)

	loginOrganizations, err := GetApprovedLoginOrganizations(owner)
	if err != nil {
		return nil, err
	}
	loginMode, err := GetLoginMode(owner)
	if err != nil {
		return nil, err
	}
	userOrgs := userOrganizations(owner, loginMode, loginOrganizations)

	res := &PermissionPolicies{
		Owner:              owner,
		Domain:             domain,
		Model:              modelId,
		PermissionIds:      []string{},
		Policies:           [][]string{},
		GroupingPolicies:   [][]string{},
		LoginOrganizations: loginOrganizations,
		LoginMode:          loginMode,
		UserOrganizations:  userOrgs,
	}

	if len(targets) == 0 {
		res.Version = getPermissionPoliciesVersion(res)
		return res, nil
	}

	res.Model = targets[0].Model
	for _, permission := range targets {
		if permission.Model != res.Model {
			return nil, fmt.Errorf("the permissions of owner: %s use different models (%s, %s), please specify the model", owner, res.Model, permission.Model)
		}
		res.PermissionIds = append(res.PermissionIds, permission.GetId())
	}

	enforcer, err := getEnforcingPermissionEnforcer(targets[0], res.PermissionIds...)
	if err != nil {
		return nil, err
	}

	// 导出 enforcer 实际使用的模型：Casdoor 会把 policy_definition 补齐到 6 列（末列 permissionId），
	// 与导出的 p 规则列数一致，外部直接加载即可。
	res.ModelText = enforcer.GetModel().ToText()

	for _, rule := range enforcer.GetPolicy() {
		if domain != "" && (len(rule) < 2 || rule[1] != domain) {
			continue
		}
		res.Policies = append(res.Policies, append([]string{}, rule...))
	}

	for _, rule := range enforcer.GetGroupingPolicy() {
		rule = trimTrailingEmpty(rule)
		if domain != "" && (len(rule) < 3 || rule[2] != domain) {
			continue
		}
		res.GroupingPolicies = append(res.GroupingPolicies, append([]string{}, rule...))
	}

	// 角色 ID 加 role: 前缀，与用户区分；有同名用户时报错
	roleIds, err := getExportRoleIds(owner, res.GroupingPolicies)
	if err != nil {
		return nil, err
	}
	prefixExportRoles(res.Policies, res.GroupingPolicies, roleIds)

	// 用户只能来自 userOrgs：撤销共享后登录组织的用户不再导出；独占模式下仍给本组织用户授权时报错
	res.Policies, err = filterExportUsers(owner, userOrgs, res.Policies)
	if err != nil {
		return nil, err
	}
	res.GroupingPolicies, err = filterExportUsers(owner, userOrgs, res.GroupingPolicies)
	if err != nil {
		return nil, err
	}

	sortRules(res.Policies)
	sortRules(res.GroupingPolicies)
	res.Version = getPermissionPoliciesVersion(res)
	return res, nil
}

func filterExportPermissions(permissions []*Permission, domain string, modelId string) []*Permission {
	res := []*Permission{}
	for _, permission := range permissions {
		if !permission.IsEnabled {
			continue
		}
		if modelId != "" && permission.Model != modelId {
			continue
		}
		if domain != "" && !util.InSlice(permission.Domains, domain) {
			continue
		}
		res = append(res, permission)
	}

	sort.Slice(res, func(i, j int) bool {
		return res[i].GetId() < res[j].GetId()
	})
	return res
}

func trimTrailingEmpty(rule []string) []string {
	end := len(rule)
	for end > 0 && rule[end-1] == "" {
		end--
	}
	return rule[:end]
}

func sortRules(rules [][]string) {
	sort.Slice(rules, func(i, j int) bool {
		return strings.Join(rules[i], "\x00") < strings.Join(rules[j], "\x00")
	})
}

// getPermissionPoliciesVersion 对模型和排序后的规则取摘要，内容不变则版本不变，调用方据此判断是否需要重新加载。
func getPermissionPoliciesVersion(p *PermissionPolicies) string {
	payload, _ := json.Marshal([]interface{}{p.Owner, p.Domain, p.Model, p.ModelText, p.Policies, p.GroupingPolicies, p.LoginOrganizations, p.LoginMode, p.UserOrganizations})
	sum := sha256.Sum256(payload)
	return hex.EncodeToString(sum[:])
}
