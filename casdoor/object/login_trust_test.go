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

func TestFilterExportUsers(t *testing.T) {
	rules := func() [][]string {
		return [][]string{
			{"role:zamloan-test/credit_auditor", "credit", "/api/credit/*", "GET", "allow", "zamloan-test/perm"},
			{"zamloan/bob", "credit", "/api/credit/*", "GET", "allow", "zamloan-test/perm"},
			{"hr/eve", "credit", "/api/credit/*", "GET", "allow", "zamloan-test/perm"},
			{"group:other/dev", "credit", "/api/credit/*", "GET", "allow", "zamloan-test/perm"},
			{"*", "credit", "/api/credit/*", "GET", "allow", "zamloan-test/perm"},
		}
	}

	// 独占模式使用 zamloan 的账号：保留 zamloan 的用户，去掉未获准的 hr
	r := rules()
	want := [][]string{r[0], r[1], r[3], r[4]}
	got, err := filterExportUsers("zamloan-test", []string{"zamloan"}, r)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("shared = %v, %v; want %v", got, err, want)
	}

	// 两个登录组织都保留
	r = rules()
	want = [][]string{r[0], r[1], r[2], r[3], r[4]}
	got, err = filterExportUsers("zamloan-test", []string{"zamloan", "hr"}, r)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("two logins = %v, %v; want %v", got, err, want)
	}

	// 用自己的账号（没有共享或撤销后）：其他组织的用户都去掉，本组织的保留
	r = append(rules(), []string{"zamloan-test/alice", "credit", "/api/credit/*", "GET", "allow", "zamloan-test/perm"})
	want = [][]string{r[0], r[3], r[4], r[5]}
	got, err = filterExportUsers("zamloan-test", []string{"zamloan-test"}, r)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("own = %v, %v; want %v", got, err, want)
	}

	// 混用模式：本组织和 zamloan 的用户都保留，去掉未获准的 hr，不报错
	r = append(rules(), []string{"zamloan-test/alice", "credit", "/api/credit/*", "GET", "allow", "zamloan-test/perm"})
	want = [][]string{r[0], r[1], r[3], r[4], r[5]}
	got, err = filterExportUsers("zamloan-test", []string{"zamloan-test", "zamloan"}, r)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("mixed = %v, %v; want %v", got, err, want)
	}

	// 独占模式使用别人的账号时出现本组织的用户：配置错误，报错
	r = append(rules(), []string{"zamloan-test/alice", "credit", "/api/credit/*", "GET", "allow", "zamloan-test/perm"})
	if _, err = filterExportUsers("zamloan-test", []string{"zamloan"}, r); err == nil {
		t.Fatal("own user while using the accounts of zamloan should fail")
	}

	grouping := [][]string{{"zamloan-test/alice", "role:zamloan-test/credit_auditor", "credit"}}
	if _, err = filterExportUsers("zamloan-test", []string{"zamloan"}, grouping); err == nil {
		t.Fatal("own user in a grouping rule while using the accounts of zamloan should fail")
	}
}

func TestUserOrganizations(t *testing.T) {
	cases := []struct {
		mode   string
		logins []string
		want   []string
	}{
		{LoginModeMixed, nil, []string{"zamloan-test"}},
		{LoginModeExclusive, nil, []string{"zamloan-test"}},
		{LoginModeMixed, []string{"zamloan", "hr"}, []string{"zamloan-test", "zamloan", "hr"}},
		{LoginModeExclusive, []string{"zamloan", "hr"}, []string{"zamloan", "hr"}},
	}
	for _, c := range cases {
		if got := userOrganizations("zamloan-test", c.mode, c.logins); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s %v = %v; want %v", c.mode, c.logins, got, c.want)
		}
	}
	if got := firstUserOf("zamloan-test", []string{"zamloan/bob", "zamloan-test/alice"}); got != "zamloan-test/alice" {
		t.Errorf("firstUserOf = %q", got)
	}
	if got := firstUserOf("zamloan", []string{"zamloan-test/alice"}); got != "" {
		t.Errorf("firstUserOf prefix = %q", got)
	}
}
