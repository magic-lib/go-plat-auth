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
	"github.com/casdoor/casdoor/object"
)

// GetPermissionPolicies
// @Title GetPermissionPolicies
// @Tag Permission API
// @Description export the expanded p and g rules of the enabled permissions of an organization, for local enforcement
// @Param   owner     query    string  true     "The owner (organization) of the permissions"
// @Param   domain    query    string  false    "Only export the rules of this domain"
// @Param   model     query    string  false    "Only export the permissions of this model, e.g. org/model"
// @Param   version   query    string  false    "The version the caller already has; the rules are omitted when unchanged"
// @Success 200 {object} object.PermissionPolicies The Response object
// @router /get-permission-policies [get]
func (c *ApiController) GetPermissionPolicies() {
	owner := c.Ctx.Input.Query("owner")
	domain := c.Ctx.Input.Query("domain")
	model := c.Ctx.Input.Query("model")
	version := c.Ctx.Input.Query("version")

	policies, err := object.GetPermissionPolicies(owner, domain, model)
	if err != nil {
		c.ResponseError(err.Error())
		return
	}

	if version != "" && version == policies.Version {
		policies.NotModified = true
		policies.Policies = nil
		policies.GroupingPolicies = nil
		policies.LoginOrganizations = nil
		policies.UserOrganizations = nil
	}

	c.ResponseOk(policies)
}
