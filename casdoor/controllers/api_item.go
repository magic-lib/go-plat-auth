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

// GetApiItems
// @Title GetApiItems
// @Tag Permission API
// @Description get the APIs of the business systems, for the API permission drop-down
// @Param   owner     query    string  true     "The owner (organization) of the APIs"
// @Param   domain    query    string  false    "Only return the APIs of this domain"
// @Param   module    query    string  false    "Only return the APIs of this module"
// @Success 200 {array} object.ApiItem The Response object
// @router /get-api-items [get]
func (c *ApiController) GetApiItems() {
	items, err := object.GetApiItems(c.Ctx.Input.Query("owner"), c.Ctx.Input.Query("domain"), c.Ctx.Input.Query("module"))
	if err != nil {
		c.ResponseError(err.Error())
		return
	}
	c.ResponseOk(items)
}

// RegisterApiItems
// @Title RegisterApiItems
// @Tag Permission API
// @Description replace the APIs of one module of one domain with the list a business system registers
// @Param   body    body   object.ApiItemRegistration  true        "The owner, domain, module and APIs"
// @Success 200 {object} controllers.Response The Response object
// @router /register-api-items [post]
func (c *ApiController) RegisterApiItems() {
	var reg object.ApiItemRegistration
	err := json.Unmarshal(c.Ctx.Input.RequestBody, &reg)
	if err != nil {
		c.ResponseError(err.Error())
		return
	}
	count, err := object.RegisterApiItems(&reg)
	if err != nil {
		c.ResponseError(err.Error())
		return
	}
	c.ResponseOk(count)
}

func (c *ApiController) parseApiItem() (*object.ApiItem, bool) {
	var item object.ApiItem
	err := json.Unmarshal(c.Ctx.Input.RequestBody, &item)
	if err != nil {
		c.ResponseError(err.Error())
		return nil, false
	}
	return &item, true
}

// AddApiItem
// @Title AddApiItem
// @Tag Permission API
// @Description add an API by hand; a business system registering the same method and path later keeps this one
// @Param   body    body   object.ApiItem  true        "The owner, domain, method, path, module, name and order"
// @Success 200 {object} controllers.Response The Response object
// @router /add-api-item [post]
func (c *ApiController) AddApiItem() {
	item, ok := c.parseApiItem()
	if !ok {
		return
	}
	c.Data["json"] = WrapActionResponse(object.AddApiItem(item))
	c.ServeJSON()
}

// UpdateApiItem
// @Title UpdateApiItem
// @Tag Permission API
// @Description update the module, name and order of an API added by hand, or the name of a registered one
// @Param   body    body   object.ApiItem  true        "The owner, domain, method and path identify the API"
// @Success 200 {object} controllers.Response The Response object
// @router /update-api-item [post]
func (c *ApiController) UpdateApiItem() {
	item, ok := c.parseApiItem()
	if !ok {
		return
	}
	c.Data["json"] = WrapActionResponse(object.UpdateApiItem(item))
	c.ServeJSON()
}

// DeleteApiItem
// @Title DeleteApiItem
// @Tag Permission API
// @Description delete an API added by hand
// @Param   body    body   object.ApiItem  true        "The owner, domain, method and path identify the API"
// @Success 200 {object} controllers.Response The Response object
// @router /delete-api-item [post]
func (c *ApiController) DeleteApiItem() {
	item, ok := c.parseApiItem()
	if !ok {
		return
	}
	c.Data["json"] = WrapActionResponse(object.DeleteApiItem(item))
	c.ServeJSON()
}
