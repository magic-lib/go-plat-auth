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
	"strings"
	"testing"
)

func TestCheckMenuItemRegistration(t *testing.T) {
	valid := func() *MenuItemRegistration {
		return &MenuItemRegistration{Owner: "zamloan", Domain: "credit-menu", Items: []*MenuItem{
			{Code: "menu:credit", Name: "信审"},
			{Code: "menu:credit:list", Name: "信审列表", ParentCode: "menu:credit"},
			{Code: "btn:credit:approve", Name: "审批", ParentCode: "menu:credit"},
		}}
	}

	reg := valid()
	if err := checkMenuItemRegistration(reg); err != nil {
		t.Fatalf("valid registration: %v", err)
	}
	for i, item := range reg.Items {
		if item.Owner != "zamloan" || item.Domain != "credit-menu" || item.Sort != i || item.Source != MenuItemSourceSdk || item.CreatedTime == "" {
			t.Errorf("item %d not filled in: %+v", i, item)
		}
	}
	if err := checkMenuItemRegistration(&MenuItemRegistration{Owner: "zamloan", Domain: "credit-menu"}); err != nil {
		t.Errorf("an empty list clears the domain and should be valid: %v", err)
	}

	cases := []struct {
		name   string
		mutate func(r *MenuItemRegistration)
		want   string
	}{
		{"empty owner", func(r *MenuItemRegistration) { r.Owner = "" }, "should not be empty"},
		{"empty domain", func(r *MenuItemRegistration) { r.Domain = "" }, "should not be empty"},
		{"empty code", func(r *MenuItemRegistration) { r.Items[1].Code = "" }, "code of menu item 1"},
		{"nil item", func(r *MenuItemRegistration) { r.Items[2] = nil }, "code of menu item 2"},
		{"reserved code", func(r *MenuItemRegistration) { r.Items[2].Code = "*" }, "reserved"},
		{"duplicated code", func(r *MenuItemRegistration) { r.Items[2].Code = "menu:credit:list" }, "duplicated"},
		{"unknown parent", func(r *MenuItemRegistration) { r.Items[1].ParentCode = "menu:order" }, "not registered"},
		{"own parent", func(r *MenuItemRegistration) { r.Items[0].ParentCode = "menu:credit" }, "own parent"},
	}
	for _, c := range cases {
		r := valid()
		c.mutate(r)
		err := checkMenuItemRegistration(r)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want an error containing %q", c.name, err, c.want)
		}
	}
}

func TestValidateMenuItemParent(t *testing.T) {
	items := []*MenuItem{
		{Code: "menu:credit"},
		{Code: "menu:credit:list", ParentCode: "menu:credit"},
		{Code: "menu:credit:list:export", ParentCode: "menu:credit:list"},
	}
	ok := []*MenuItem{
		{Code: "menu:new"},
		{Code: "menu:new", ParentCode: "menu:credit"},
		{Code: "menu:credit:list", ParentCode: "menu:credit"},
	}
	for _, item := range ok {
		if err := validateMenuItemParent(items, item); err != nil {
			t.Errorf("%s under %q: %v", item.Code, item.ParentCode, err)
		}
	}
	bad := []*MenuItem{
		{Code: "menu:new", ParentCode: "menu:missing"},
		{Code: "menu:credit", ParentCode: "menu:credit"},
		{Code: "menu:credit", ParentCode: "menu:credit:list:export"},
		{Code: "menu:credit:list", ParentCode: "menu:credit:list:export"},
	}
	for _, item := range bad {
		if err := validateMenuItemParent(items, item); err == nil {
			t.Errorf("%s under %q should fail", item.Code, item.ParentCode)
		}
	}
}
