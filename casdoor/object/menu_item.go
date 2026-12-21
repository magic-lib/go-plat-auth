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
	"github.com/xorm-io/core"
)

// The sources of a menu item: added by hand on the menu resource page, or registered by a business system through
// /api/register-menu-items. A registration replaces only the registered items and skips the codes added by hand.
const (
	MenuItemSourceManual = "Manual"
	MenuItemSourceSdk    = "Sdk"
)

// MenuItem is a menu (or button) code that a business system registers for one domain, or an admin adds by hand,
// so that the permission page can offer the codes as a drop-down instead of free text.
type MenuItem struct {
	Owner       string `xorm:"varchar(100) notnull pk" json:"owner"`
	Domain      string `xorm:"varchar(100) notnull pk" json:"domain"`
	Code        string `xorm:"varchar(255) notnull pk" json:"code"`
	Name        string `xorm:"varchar(255)" json:"name"`
	ParentCode  string `xorm:"varchar(255)" json:"parentCode"`
	Sort        int    `json:"sort"`
	Source      string `xorm:"varchar(20)" json:"source"`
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
		item.Source = MenuItemSourceSdk
		item.CreatedTime = now
	}
	return nil
}

// RegisterMenuItems replaces the menu items a business system registered for one domain with the given list in a
// transaction, and returns how many items are registered. The codes added by hand are kept as they are: a registered
// item with the same code is skipped.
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

	manualItems := []*MenuItem{}
	err = session.Where("owner = ? and domain = ? and source = ?", reg.Owner, reg.Domain, MenuItemSourceManual).Find(&manualItems)
	if err != nil {
		_ = session.Rollback()
		return 0, err
	}
	manualCodes := map[string]bool{}
	for _, item := range manualItems {
		manualCodes[item.Code] = true
	}

	// the items registered before this column existed have no source, they were registered by business systems
	_, err = session.Where("owner = ? and domain = ? and (source is null or source <> ?)", reg.Owner, reg.Domain, MenuItemSourceManual).Delete(&MenuItem{})
	if err != nil {
		_ = session.Rollback()
		return 0, err
	}
	items := make([]*MenuItem, 0, len(reg.Items))
	for _, item := range reg.Items {
		if !manualCodes[item.Code] {
			items = append(items, item)
		}
	}
	if len(items) > 0 {
		_, err = session.Insert(items)
		if err != nil {
			_ = session.Rollback()
			return 0, err
		}
	}

	err = session.Commit()
	if err != nil {
		return 0, err
	}
	return len(items), nil
}

func getMenuItem(owner string, domain string, code string) (*MenuItem, error) {
	item := MenuItem{Owner: owner, Domain: domain, Code: code}
	existed, err := ormer.Engine.Get(&item)
	if err != nil || !existed {
		return nil, err
	}
	return &item, nil
}

// checkMenuItemParent rejects a parent that is not in the same domain, or that would make the item its own ancestor.
func checkMenuItemParent(item *MenuItem) error {
	if item.ParentCode == "" {
		return nil
	}
	items, err := GetMenuItems(item.Owner, item.Domain)
	if err != nil {
		return err
	}
	return validateMenuItemParent(items, item)
}

func validateMenuItemParent(items []*MenuItem, item *MenuItem) error {
	if item.ParentCode == "" {
		return nil
	}
	if item.ParentCode == item.Code {
		return fmt.Errorf("the menu code: %s is its own parent", item.Code)
	}
	parents := map[string]string{}
	for _, other := range items {
		parents[other.Code] = other.ParentCode
	}
	if _, ok := parents[item.ParentCode]; !ok {
		return fmt.Errorf("the parent: %s of menu code: %s does not exist in the domain: %s", item.ParentCode, item.Code, item.Domain)
	}
	for code, depth := item.ParentCode, 0; code != "" && depth <= len(parents); code, depth = parents[code], depth+1 {
		if code == item.Code {
			return fmt.Errorf("the parent: %s is under the menu code: %s", item.ParentCode, item.Code)
		}
	}
	return nil
}

// AddMenuItem adds a menu item by hand. A business system registering the same code later keeps this one.
func AddMenuItem(item *MenuItem) (bool, error) {
	if item.Owner == "" || item.Domain == "" || item.Code == "" {
		return false, fmt.Errorf("the owner, domain and code should not be empty")
	}
	if item.Code == "*" {
		return false, fmt.Errorf("the code \"*\" is reserved for all menus")
	}
	organization, err := getOrganization("admin", item.Owner)
	if err != nil {
		return false, err
	}
	if organization == nil {
		return false, fmt.Errorf("the organization: %s is not found", item.Owner)
	}
	existing, err := getMenuItem(item.Owner, item.Domain, item.Code)
	if err != nil {
		return false, err
	}
	if existing != nil {
		return false, fmt.Errorf("the menu code: %s already exists in the domain: %s", item.Code, item.Domain)
	}
	err = checkMenuItemParent(item)
	if err != nil {
		return false, err
	}

	item.Source = MenuItemSourceManual
	item.CreatedTime = util.GetCurrentTime()
	affected, err := ormer.Engine.Insert(item)
	return affected != 0, err
}

// UpdateMenuItem updates the name, parent and order of a menu item added by hand. Of an item a business system
// registered only the name can change, and the next registration sets it back to the name in the code.
func UpdateMenuItem(item *MenuItem) (bool, error) {
	existing, err := getMenuItem(item.Owner, item.Domain, item.Code)
	if err != nil {
		return false, err
	}
	if existing == nil {
		return false, fmt.Errorf("the menu code: %s does not exist in the domain: %s", item.Code, item.Domain)
	}

	columns := []string{"name"}
	if existing.Source == MenuItemSourceManual {
		err = checkMenuItemParent(item)
		if err != nil {
			return false, err
		}
		columns = append(columns, "parent_code", "sort")
	} else if item.ParentCode != existing.ParentCode || item.Sort != existing.Sort {
		return false, fmt.Errorf("the menu code: %s is registered by a business system, only its name can be changed", item.Code)
	}

	affected, err := ormer.Engine.ID(core.PK{item.Owner, item.Domain, item.Code}).Cols(columns...).Update(item)
	return affected != 0, err
}

// DeleteMenuItem deletes a menu item added by hand that has no children. The items a business system registered
// are deleted when it no longer registers them.
func DeleteMenuItem(item *MenuItem) (bool, error) {
	existing, err := getMenuItem(item.Owner, item.Domain, item.Code)
	if err != nil {
		return false, err
	}
	if existing == nil {
		return false, nil
	}
	if existing.Source != MenuItemSourceManual {
		return false, fmt.Errorf("the menu code: %s is registered by a business system, it is deleted when the system no longer registers it", item.Code)
	}
	children, err := ormer.Engine.Where("owner = ? and domain = ? and parent_code = ?", item.Owner, item.Domain, item.Code).Count(&MenuItem{})
	if err != nil {
		return false, err
	}
	if children > 0 {
		return false, fmt.Errorf("the menu code: %s has %d children, delete them first", item.Code, children)
	}

	affected, err := ormer.Engine.ID(core.PK{item.Owner, item.Domain, item.Code}).Delete(&MenuItem{})
	return affected != 0, err
}
