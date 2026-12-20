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

func TestFilterExportPermissions(t *testing.T) {
	permissions := []*Permission{
		{Owner: "org", Name: "b", Model: "org/m", Domains: []string{"credit"}, IsEnabled: true},
		{Owner: "org", Name: "a", Model: "org/m", Domains: []string{"credit", "manager"}, IsEnabled: true},
		{Owner: "org", Name: "c", Model: "org/m", Domains: []string{"credit"}, IsEnabled: false},
		{Owner: "org", Name: "d", Model: "org/other", Domains: []string{"credit"}, IsEnabled: true},
		{Owner: "org", Name: "e", Model: "org/m", Domains: []string{"manager"}, IsEnabled: true},
	}

	ids := func(ps []*Permission) []string {
		res := []string{}
		for _, p := range ps {
			res = append(res, p.GetId())
		}
		return res
	}

	tests := []struct {
		name   string
		domain string
		model  string
		want   []string
	}{
		{"按域过滤并按 ID 排序，跳过停用", "credit", "org/m", []string{"org/a", "org/b"}},
		{"不限模型", "credit", "", []string{"org/a", "org/b", "org/d"}},
		{"不限域", "", "org/m", []string{"org/a", "org/b", "org/e"}},
		{"没有匹配", "collection", "", []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ids(filterExportPermissions(permissions, tt.domain, tt.model))
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("filterExportPermissions() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTrimTrailingEmpty(t *testing.T) {
	tests := []struct {
		in   []string
		want []string
	}{
		{[]string{"org/alice", "org/r", "credit", "", "", ""}, []string{"org/alice", "org/r", "credit"}},
		{[]string{"org/alice", "org/r", "", "", "", ""}, []string{"org/alice", "org/r"}},
		{[]string{"", ""}, []string{}},
	}
	for _, tt := range tests {
		if got := trimTrailingEmpty(tt.in); !reflect.DeepEqual(got, tt.want) {
			t.Fatalf("trimTrailingEmpty(%v) = %v, want %v", tt.in, got, tt.want)
		}
	}
}

func TestPermissionPoliciesVersion(t *testing.T) {
	base := func() *PermissionPolicies {
		return &PermissionPolicies{
			Owner:            "org",
			Domain:           "credit",
			Model:            "org/m",
			ModelText:        "model",
			Policies:         [][]string{{"org/r", "credit", "/api/*", "GET", "allow"}},
			GroupingPolicies: [][]string{{"org/alice", "org/r", "credit"}},
		}
	}

	v1 := getPermissionPoliciesVersion(base())
	if v1 != getPermissionPoliciesVersion(base()) {
		t.Fatal("same content should produce the same version")
	}

	changed := base()
	changed.GroupingPolicies = append(changed.GroupingPolicies, []string{"org/dave", "org/r", "credit"})
	if v1 == getPermissionPoliciesVersion(changed) {
		t.Fatal("adding a role member should change the version")
	}

	// NotModified 与 PermissionIds 不参与版本计算
	flagged := base()
	flagged.NotModified = true
	flagged.PermissionIds = []string{"org/p"}
	if v1 != getPermissionPoliciesVersion(flagged) {
		t.Fatal("version should only depend on the model and the rules")
	}
}

func TestSortRules(t *testing.T) {
	rules := [][]string{{"b", "x"}, {"a", "y"}, {"a", "x"}}
	sortRules(rules)
	want := [][]string{{"a", "x"}, {"a", "y"}, {"b", "x"}}
	if !reflect.DeepEqual(rules, want) {
		t.Fatalf("sortRules() = %v, want %v", rules, want)
	}
}
