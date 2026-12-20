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
	"fmt"
	"strings"

	"github.com/casdoor/casdoor/util"
)

// ExportRolePrefix 是策略导出时角色 ID 的前缀：Casdoor 内部用户和角色的 ID 都是「组织/名称」，
// 导出时把角色改写成「role:组织/名称」，外部判定时用户和角色不会因为同名而混在一起。
const ExportRolePrefix = "role:"

// checkUserNameNotRole 用户名不能与同组织的角色名相同（go-plat-auth）。
func checkUserNameNotRole(owner string, name string) error {
	role, err := getRole(owner, name)
	if err != nil {
		return err
	}
	if role != nil {
		return fmt.Errorf("the name: %s is already used by a role of the organization: %s, please use another name", name, owner)
	}
	return nil
}

// checkRoleNameNotUser 角色名不能与同组织的用户名相同（go-plat-auth）。
func checkRoleNameNotUser(owner string, name string) error {
	user, err := getUser(owner, name)
	if err != nil {
		return err
	}
	if user != nil {
		return fmt.Errorf("the name: %s is already used by a user of the organization: %s, please use another name", name, owner)
	}
	return nil
}

// getExportRoleIds 返回导出规则中所有角色的 ID：本组织的角色，以及 g 规则第二列出现的角色（第二列只会是角色或分组）。
// 有同名用户时无法区分用户和角色，返回错误而不是导出可能越权的规则。
func getExportRoleIds(owner string, groupingPolicies [][]string) (map[string]bool, error) {
	roles, err := GetRoles(owner)
	if err != nil {
		return nil, err
	}
	ids := map[string]bool{}
	for _, role := range roles {
		ids[role.GetId()] = true
	}
	for _, rule := range groupingPolicies {
		if len(rule) >= 2 && !strings.HasPrefix(rule[1], "group:") {
			ids[rule[1]] = true
		}
	}

	for id := range ids {
		roleOwner, roleName, err := util.GetOwnerAndNameFromIdWithError(id)
		if err != nil {
			return nil, err
		}
		user, err := getUser(roleOwner, roleName)
		if err != nil {
			return nil, err
		}
		if user != nil {
			return nil, fmt.Errorf("the user and the role: %s have the same name, please rename one of them before exporting the policies", id)
		}
	}
	return ids, nil
}

// prefixExportRoles 把规则中属于角色的主体改写为带 ExportRolePrefix 的 ID：p 规则第一列，g 规则前两列。
func prefixExportRoles(policies [][]string, groupingPolicies [][]string, roleIds map[string]bool) {
	prefix := func(rule []string, i int) {
		if len(rule) > i && roleIds[rule[i]] {
			rule[i] = ExportRolePrefix + rule[i]
		}
	}
	for _, rule := range policies {
		prefix(rule, 0)
	}
	for _, rule := range groupingPolicies {
		prefix(rule, 0)
		prefix(rule, 1)
	}
}
