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

package controllers

import (
	"encoding/json"

	"github.com/casdoor/casdoor/object"
)

// GetMenuItems
// @Title GetMenuItems
// @Tag Permission API
// @Description get the menu codes registered by the business systems, for the menu permission drop-down
// @Param   owner     query    string  true     "The owner (organization) of the menu items"
// @Param   domain    query    string  false    "Only return the menu items of this domain"
// @Success 200 {array} object.MenuItem The Response object
// @router /get-menu-items [get]
func (c *ApiController) GetMenuItems() {
	owner := c.Ctx.Input.Query("owner")
	domain := c.Ctx.Input.Query("domain")

	items, err := object.GetMenuItems(owner, domain)
	if err != nil {
		c.ResponseError(err.Error())
		return
	}

	c.ResponseOk(items)
}

// RegisterMenuItems
// @Title RegisterMenuItems
// @Tag Permission API
// @Description replace the menu codes of one domain with the list a business system registers
// @Param   body    body   object.MenuItemRegistration  true        "The owner, domain and menu items"
// @Success 200 {object} controllers.Response The Response object
// @router /register-menu-items [post]
func (c *ApiController) RegisterMenuItems() {
	var reg object.MenuItemRegistration
	err := json.Unmarshal(c.Ctx.Input.RequestBody, &reg)
	if err != nil {
		c.ResponseError(err.Error())
		return
	}

	count, err := object.RegisterMenuItems(&reg)
	if err != nil {
		c.ResponseError(err.Error())
		return
	}

	c.ResponseOk(count)
}

func (c *ApiController) parseMenuItem() (*object.MenuItem, bool) {
	var item object.MenuItem
	err := json.Unmarshal(c.Ctx.Input.RequestBody, &item)
	if err != nil {
		c.ResponseError(err.Error())
		return nil, false
	}
	return &item, true
}

// AddMenuItem
// @Title AddMenuItem
// @Tag Permission API
// @Description add a menu code by hand; a business system registering the same code later keeps this one
// @Param   body    body   object.MenuItem  true        "The owner, domain, code, name, parent code and order"
// @Success 200 {object} controllers.Response The Response object
// @router /add-menu-item [post]
func (c *ApiController) AddMenuItem() {
	item, ok := c.parseMenuItem()
	if !ok {
		return
	}
	c.Data["json"] = WrapActionResponse(object.AddMenuItem(item))
	c.ServeJSON()
}

// UpdateMenuItem
// @Title UpdateMenuItem
// @Tag Permission API
// @Description update the name, parent and order of a menu code added by hand, or the name of a registered one
// @Param   body    body   object.MenuItem  true        "The owner, domain and code identify the item"
// @Success 200 {object} controllers.Response The Response object
// @router /update-menu-item [post]
func (c *ApiController) UpdateMenuItem() {
	item, ok := c.parseMenuItem()
	if !ok {
		return
	}
	c.Data["json"] = WrapActionResponse(object.UpdateMenuItem(item))
	c.ServeJSON()
}

// DeleteMenuItem
// @Title DeleteMenuItem
// @Tag Permission API
// @Description delete a menu code added by hand that has no children
// @Param   body    body   object.MenuItem  true        "The owner, domain and code identify the item"
// @Success 200 {object} controllers.Response The Response object
// @router /delete-menu-item [post]
func (c *ApiController) DeleteMenuItem() {
	item, ok := c.parseMenuItem()
	if !ok {
		return
	}
	c.Data["json"] = WrapActionResponse(object.DeleteMenuItem(item))
	c.ServeJSON()
}
