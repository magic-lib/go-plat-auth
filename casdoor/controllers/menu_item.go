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
