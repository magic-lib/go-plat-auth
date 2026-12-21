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
	"github.com/xorm-io/core"
)

// apiItemMethods are the HTTP methods an API item can have.
var apiItemMethods = map[string]bool{
	"GET": true, "POST": true, "PUT": true, "PATCH": true, "DELETE": true, "HEAD": true, "OPTIONS": true,
}

// ApiItem is an API (method and path) of a business system, registered by the system or added by hand, grouped by
// module, so that the permission page offers the APIs as a drop-down: the path is the resource of an "Endpoint"
// permission and the method its action. It has a table of its own, apart from the menu items, because a menu code is
// often a route path too.
type ApiItem struct {
	Owner       string `xorm:"varchar(100) notnull pk" json:"owner"`
	Domain      string `xorm:"varchar(100) notnull pk" json:"domain"`
	Method      string `xorm:"varchar(20) notnull pk" json:"method"`
	Path        string `xorm:"varchar(255) notnull pk" json:"path"`
	Module      string `xorm:"varchar(100) index" json:"module"`
	Name        string `xorm:"varchar(255)" json:"name"`
	Sort        int    `json:"sort"`
	Source      string `xorm:"varchar(20)" json:"source"`
	CreatedTime string `xorm:"varchar(100)" json:"createdTime"`
}

// ApiItemRegistration is the body of /api/register-api-items: all the APIs of one module of one domain.
type ApiItemRegistration struct {
	Owner  string     `json:"owner"`
	Domain string     `json:"domain"`
	Module string     `json:"module"`
	Items  []*ApiItem `json:"items"`
}

// GetApiItems returns the API items of an organization, of one domain and one module when they are given, ordered
// by domain, module and then the order they were registered in.
func GetApiItems(owner string, domain string, module string) ([]*ApiItem, error) {
	items := []*ApiItem{}
	if owner == "" {
		return items, fmt.Errorf("the owner should not be empty")
	}
	session := ormer.Engine.Where("owner = ?", owner)
	if domain != "" {
		session = session.And("domain = ?", domain)
	}
	if module != "" {
		session = session.And("module = ?", module)
	}
	err := session.Asc("domain").Asc("module").Asc("sort").Asc("path").Find(&items)
	return items, err
}

// normalizeApiItem upper-cases the method and checks the method, path and module of an API item.
func normalizeApiItem(item *ApiItem) error {
	item.Method = strings.ToUpper(strings.TrimSpace(item.Method))
	item.Path = strings.TrimSpace(item.Path)
	item.Module = strings.TrimSpace(item.Module)
	if !apiItemMethods[item.Method] {
		return fmt.Errorf("the method: %q of the API: %s is not supported", item.Method, item.Path)
	}
	if !strings.HasPrefix(item.Path, "/") {
		return fmt.Errorf("the path: %q of the API should start with /", item.Path)
	}
	if item.Module == "" {
		return fmt.Errorf("the module of the API: %s %s should not be empty", item.Method, item.Path)
	}
	return nil
}

// checkApiItemRegistration validates a registration and fills in the owner, domain, module and order of its items.
func checkApiItemRegistration(reg *ApiItemRegistration) error {
	reg.Module = strings.TrimSpace(reg.Module)
	if reg.Owner == "" || reg.Domain == "" || reg.Module == "" {
		return fmt.Errorf("the owner, domain and module should not be empty")
	}
	seen := map[string]bool{}
	now := util.GetCurrentTime()
	for i, item := range reg.Items {
		if item == nil {
			return fmt.Errorf("the API item %d should not be empty", i)
		}
		item.Owner, item.Domain, item.Module = reg.Owner, reg.Domain, reg.Module
		err := normalizeApiItem(item)
		if err != nil {
			return err
		}
		key := item.Method + " " + item.Path
		if seen[key] {
			return fmt.Errorf("the API: %s is duplicated", key)
		}
		seen[key] = true
		item.Sort, item.Source, item.CreatedTime = i, MenuItemSourceSdk, now
	}
	return nil
}

// RegisterApiItems replaces the APIs a business system registered for one module of one domain with the given list
// in a transaction, and returns how many are registered. The other modules are left as they are, so that several
// systems (e.g. the customer and the admin service) can register into the same domain. The APIs added by hand are
// kept: a registered API with the same method and path is skipped.
func RegisterApiItems(reg *ApiItemRegistration) (int, error) {
	err := checkApiItemRegistration(reg)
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

	existing := []*ApiItem{}
	err = session.Where("owner = ? and domain = ?", reg.Owner, reg.Domain).Find(&existing)
	if err != nil {
		_ = session.Rollback()
		return 0, err
	}
	taken := map[string]bool{}
	for _, item := range existing {
		// the APIs added by hand, and the ones another module registered, are not replaced
		if item.Source == MenuItemSourceManual || item.Module != reg.Module {
			taken[item.Method+" "+item.Path] = true
		}
	}

	_, err = session.Where("owner = ? and domain = ? and module = ? and source <> ?", reg.Owner, reg.Domain, reg.Module, MenuItemSourceManual).Delete(&ApiItem{})
	if err != nil {
		_ = session.Rollback()
		return 0, err
	}
	items := make([]*ApiItem, 0, len(reg.Items))
	for _, item := range reg.Items {
		if !taken[item.Method+" "+item.Path] {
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

func getApiItem(owner string, domain string, method string, path string) (*ApiItem, error) {
	item := ApiItem{Owner: owner, Domain: domain, Method: method, Path: path}
	existed, err := ormer.Engine.Get(&item)
	if err != nil || !existed {
		return nil, err
	}
	return &item, nil
}

// AddApiItem adds an API by hand. A business system registering the same method and path later keeps this one.
func AddApiItem(item *ApiItem) (bool, error) {
	if item.Owner == "" || item.Domain == "" {
		return false, fmt.Errorf("the owner and domain should not be empty")
	}
	err := normalizeApiItem(item)
	if err != nil {
		return false, err
	}
	organization, err := getOrganization("admin", item.Owner)
	if err != nil {
		return false, err
	}
	if organization == nil {
		return false, fmt.Errorf("the organization: %s is not found", item.Owner)
	}
	existing, err := getApiItem(item.Owner, item.Domain, item.Method, item.Path)
	if err != nil {
		return false, err
	}
	if existing != nil {
		return false, fmt.Errorf("the API: %s %s already exists in the domain: %s", item.Method, item.Path, item.Domain)
	}

	item.Source = MenuItemSourceManual
	item.CreatedTime = util.GetCurrentTime()
	affected, err := ormer.Engine.Insert(item)
	return affected != 0, err
}

// UpdateApiItem updates the module, name and order of an API added by hand. Of an API a business system registered
// only the name can change, and the next registration sets it back to the name in the code.
func UpdateApiItem(item *ApiItem) (bool, error) {
	item.Method = strings.ToUpper(strings.TrimSpace(item.Method))
	existing, err := getApiItem(item.Owner, item.Domain, item.Method, item.Path)
	if err != nil {
		return false, err
	}
	if existing == nil {
		return false, fmt.Errorf("the API: %s %s does not exist in the domain: %s", item.Method, item.Path, item.Domain)
	}

	columns := []string{"name"}
	if existing.Source == MenuItemSourceManual {
		item.Module = strings.TrimSpace(item.Module)
		if item.Module == "" {
			return false, fmt.Errorf("the module of the API: %s %s should not be empty", item.Method, item.Path)
		}
		columns = append(columns, "module", "sort")
	} else if item.Module != existing.Module || item.Sort != existing.Sort {
		return false, fmt.Errorf("the API: %s %s is registered by a business system, only its name can be changed", item.Method, item.Path)
	}

	affected, err := ormer.Engine.ID(core.PK{item.Owner, item.Domain, item.Method, item.Path}).Cols(columns...).Update(item)
	return affected != 0, err
}

// DeleteApiItem deletes an API added by hand. The APIs a business system registered are deleted when it no longer
// registers them.
func DeleteApiItem(item *ApiItem) (bool, error) {
	item.Method = strings.ToUpper(strings.TrimSpace(item.Method))
	existing, err := getApiItem(item.Owner, item.Domain, item.Method, item.Path)
	if err != nil {
		return false, err
	}
	if existing == nil {
		return false, nil
	}
	if existing.Source != MenuItemSourceManual {
		return false, fmt.Errorf("the API: %s %s is registered by a business system, it is deleted when the system no longer registers it", item.Method, item.Path)
	}
	affected, err := ormer.Engine.ID(core.PK{item.Owner, item.Domain, item.Method, item.Path}).Delete(&ApiItem{})
	return affected != 0, err
}
