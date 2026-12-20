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

	"github.com/casdoor/casdoor/util"
)

// MenuItem is a menu (or button) code that a business system registers for one domain, so that
// the permission page can offer the codes as a drop-down instead of free text.
type MenuItem struct {
	Owner       string `xorm:"varchar(100) notnull pk" json:"owner"`
	Domain      string `xorm:"varchar(100) notnull pk" json:"domain"`
	Code        string `xorm:"varchar(255) notnull pk" json:"code"`
	Name        string `xorm:"varchar(255)" json:"name"`
	ParentCode  string `xorm:"varchar(255)" json:"parentCode"`
	Sort        int    `json:"sort"`
	CreatedTime string `xorm:"varchar(100)" json:"createdTime"`
}

// MenuItemRegistration is the body of /api/register-menu-items: the whole menu list of one domain.
type MenuItemRegistration struct {
	Owner  string      `json:"owner"`
	Domain string      `json:"domain"`
	Items  []*MenuItem `json:"items"`
}

// GetMenuItems returns the registered menu items of an organization, of one domain when domain is given,
// ordered by domain and then by the order the business system registered them in.
func GetMenuItems(owner string, domain string) ([]*MenuItem, error) {
	items := []*MenuItem{}
	if owner == "" {
		return items, fmt.Errorf("the owner should not be empty")
	}
	session := ormer.Engine.Where("owner = ?", owner)
	if domain != "" {
		session = session.And("domain = ?", domain)
	}
	err := session.Asc("domain").Asc("sort").Find(&items)
	if err != nil {
		return items, err
	}
	return items, nil
}

// checkMenuItemRegistration validates a registration and fills in the owner, domain and order of its items.
func checkMenuItemRegistration(reg *MenuItemRegistration) error {
	if reg.Owner == "" || reg.Domain == "" {
		return fmt.Errorf("the owner and domain should not be empty")
	}
	codes := map[string]bool{}
	for i, item := range reg.Items {
		if item == nil || item.Code == "" {
			return fmt.Errorf("the code of menu item %d should not be empty", i)
		}
		if item.Code == "*" {
			return fmt.Errorf("the code \"*\" is reserved for all menus")
		}
		if codes[item.Code] {
			return fmt.Errorf("the menu code: %s is duplicated", item.Code)
		}
		codes[item.Code] = true
	}
	for _, item := range reg.Items {
		if item.ParentCode != "" && !codes[item.ParentCode] {
			return fmt.Errorf("the parent: %s of menu code: %s is not registered", item.ParentCode, item.Code)
		}
		if item.ParentCode == item.Code {
			return fmt.Errorf("the menu code: %s is its own parent", item.Code)
		}
	}

	now := util.GetCurrentTime()
	for i, item := range reg.Items {
		item.Owner = reg.Owner
		item.Domain = reg.Domain
		item.Sort = i
		item.CreatedTime = now
	}
	return nil
}

// RegisterMenuItems replaces the menu items of one domain with the given list in a transaction,
// and returns how many items are registered.
func RegisterMenuItems(reg *MenuItemRegistration) (int, error) {
	err := checkMenuItemRegistration(reg)
	if err != nil {
		return 0, err
	}

	organization, err := getOrganization("admin", reg.Owner)
	if err != nil {
		return 0, err
	}
	if organization == nil {
		return 0, fmt.Errorf("the organization: %s is not found", reg.Owner)
	}

	session := ormer.Engine.NewSession()
	defer session.Close()
	err = session.Begin()
	if err != nil {
		return 0, err
	}

	_, err = session.Where("owner = ? and domain = ?", reg.Owner, reg.Domain).Delete(&MenuItem{})
	if err != nil {
		_ = session.Rollback()
		return 0, err
	}
	if len(reg.Items) > 0 {
		_, err = session.Insert(reg.Items)
		if err != nil {
			_ = session.Rollback()
			return 0, err
		}
	}

	err = session.Commit()
	if err != nil {
		return 0, err
	}
	return len(reg.Items), nil
}
