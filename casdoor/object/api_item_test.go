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

import "testing"

func TestCheckApiItemRegistration(t *testing.T) {
	reg := &ApiItemRegistration{Owner: "zamloan", Domain: "credit", Module: " 信审 ", Items: []*ApiItem{
		{Method: "get", Path: "/api/credit/list", Name: "列表"},
		{Method: "POST", Path: " /api/credit/:id "},
	}}
	if err := checkApiItemRegistration(reg); err != nil {
		t.Fatal(err)
	}
	for i, item := range reg.Items {
		if item.Owner != "zamloan" || item.Domain != "credit" || item.Module != "信审" || item.Sort != i || item.Source != MenuItemSourceSdk || item.CreatedTime == "" {
			t.Errorf("item %d not filled in: %+v", i, item)
		}
	}
	if reg.Items[0].Method != "GET" || reg.Items[1].Path != "/api/credit/:id" {
		t.Errorf("not normalized: %+v %+v", reg.Items[0], reg.Items[1])
	}

	bad := []*ApiItemRegistration{
		{Owner: "zamloan", Domain: "credit", Module: "", Items: nil},
		{Owner: "zamloan", Domain: "credit", Module: "m", Items: []*ApiItem{{Method: "FETCH", Path: "/a"}}},
		{Owner: "zamloan", Domain: "credit", Module: "m", Items: []*ApiItem{{Method: "GET", Path: "a"}}},
		{Owner: "zamloan", Domain: "credit", Module: "m", Items: []*ApiItem{{Method: "GET", Path: "/a"}, {Method: "get", Path: "/a"}}},
		{Owner: "zamloan", Domain: "credit", Module: "m", Items: []*ApiItem{nil}},
	}
	for i, reg := range bad {
		if err := checkApiItemRegistration(reg); err == nil {
			t.Errorf("registration %d should fail", i)
		}
	}
	same := &ApiItemRegistration{Owner: "zamloan", Domain: "credit", Module: "m", Items: []*ApiItem{{Method: "GET", Path: "/a"}, {Method: "POST", Path: "/a"}}}
	if err := checkApiItemRegistration(same); err != nil {
		t.Errorf("the same path with two methods should pass: %v", err)
	}
}
