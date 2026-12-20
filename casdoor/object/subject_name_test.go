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
	"reflect"
	"testing"
)

func TestPrefixExportRoles(t *testing.T) {
	policies := [][]string{
		{"zamloan/credit_auditor", "credit", "/api/credit/*", "GET", "allow", "zamloan/p1"},
		{"zamloan/alice", "credit", "/api/credit/x", "GET", "allow", "zamloan/p2"},
		{"group:zamloan/ops", "credit", "/api/ops", "GET", "allow", "zamloan/p3"},
	}
	grouping := [][]string{
		{"zamloan/alice", "zamloan/credit_auditor", "credit"},
		{"zamloan/credit_leader", "zamloan/credit_auditor", "credit"},
		{"zamloan/bob", "group:zamloan/ops", "credit"},
	}
	roleIds := map[string]bool{"zamloan/credit_auditor": true, "zamloan/credit_leader": true}

	prefixExportRoles(policies, grouping, roleIds)

	wantPolicies := [][]string{
		{"role:zamloan/credit_auditor", "credit", "/api/credit/*", "GET", "allow", "zamloan/p1"},
		{"zamloan/alice", "credit", "/api/credit/x", "GET", "allow", "zamloan/p2"},
		{"group:zamloan/ops", "credit", "/api/ops", "GET", "allow", "zamloan/p3"},
	}
	wantGrouping := [][]string{
		{"zamloan/alice", "role:zamloan/credit_auditor", "credit"},
		{"role:zamloan/credit_leader", "role:zamloan/credit_auditor", "credit"},
		{"zamloan/bob", "group:zamloan/ops", "credit"},
	}
	if !reflect.DeepEqual(policies, wantPolicies) {
		t.Errorf("policies = %v", policies)
	}
	if !reflect.DeepEqual(grouping, wantGrouping) {
		t.Errorf("grouping = %v", grouping)
	}
}
