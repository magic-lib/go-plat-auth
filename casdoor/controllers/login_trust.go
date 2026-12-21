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

// loginTrustForm is the body of the login trust APIs. The owner is the organization the API acts for, so that the
// authorization checks the right admin: the applying organization to apply and withdraw, the login organization to
// review. The name is the other organization.
type loginTrustForm struct {
	Owner string `json:"owner"`
	Name  string `json:"name"`
	State string `json:"state"`
}

func (c *ApiController) parseLoginTrustForm() (*loginTrustForm, bool) {
	var form loginTrustForm
	err := json.Unmarshal(c.Ctx.Input.RequestBody, &form)
	if err != nil {
		c.ResponseError(err.Error())
		return nil, false
	}
	return &form, true
}

// GetLoginTrusts
// @Title GetLoginTrusts
// @Tag Organization API
// @Description get the applications an organization made to use the accounts of other organizations
// @Param   owner     query    string  true     "The applying organization"
// @Success 200 {array} object.LoginTrust The Response object
// @router /get-login-trusts [get]
func (c *ApiController) GetLoginTrusts() {
	trusts, err := object.GetLoginTrusts(c.Ctx.Input.Query("owner"))
	if err != nil {
		c.ResponseError(err.Error())
		return
	}
	c.ResponseOk(trusts)
}

// GetLoginTrustRequests
// @Title GetLoginTrustRequests
// @Tag Organization API
// @Description get the applications other organizations made to use the accounts of an organization
// @Param   owner     query    string  true     "The login organization"
// @Success 200 {array} object.LoginTrust The Response object
// @router /get-login-trust-requests [get]
func (c *ApiController) GetLoginTrustRequests() {
	trusts, err := object.GetLoginTrustRequests(c.Ctx.Input.Query("owner"))
	if err != nil {
		c.ResponseError(err.Error())
		return
	}
	c.ResponseOk(trusts)
}

// ApplyLoginTrust
// @Title ApplyLoginTrust
// @Tag Organization API
// @Description apply to use the accounts of another organization
// @Param   body    body   controllers.loginTrustForm  true        "owner: the applying organization, name: the login organization"
// @Success 200 {object} object.LoginTrust The Response object
// @router /apply-login-trust [post]
func (c *ApiController) ApplyLoginTrust() {
	form, ok := c.parseLoginTrustForm()
	if !ok {
		return
	}
	trust, err := object.ApplyLoginTrust(form.Owner, form.Name, c.GetSessionUsername())
	if err != nil {
		c.ResponseError(err.Error())
		return
	}
	c.ResponseOk(trust)
}

// ReviewLoginTrust
// @Title ReviewLoginTrust
// @Tag Organization API
// @Description approve, reject or revoke an application to use the accounts of the login organization
// @Param   body    body   controllers.loginTrustForm  true        "owner: the login organization, name: the applying organization, state: Approved, Rejected or Revoked"
// @Success 200 {object} object.LoginTrust The Response object
// @router /review-login-trust [post]
func (c *ApiController) ReviewLoginTrust() {
	form, ok := c.parseLoginTrustForm()
	if !ok {
		return
	}
	trust, err := object.ReviewLoginTrust(form.Name, form.Owner, form.State, c.GetSessionUsername())
	if err != nil {
		c.ResponseError(err.Error())
		return
	}
	c.ResponseOk(trust)
}

// DeleteLoginTrust
// @Title DeleteLoginTrust
// @Tag Organization API
// @Description withdraw an application to use the accounts of another organization
// @Param   body    body   controllers.loginTrustForm  true        "owner: the applying organization, name: the login organization"
// @Success 200 {object} controllers.Response The Response object
// @router /delete-login-trust [post]
func (c *ApiController) DeleteLoginTrust() {
	form, ok := c.parseLoginTrustForm()
	if !ok {
		return
	}
	c.Data["json"] = WrapActionResponse(object.DeleteLoginTrust(form.Owner, form.Name))
	c.ServeJSON()
}

// GetLoginMode
// @Title GetLoginMode
// @Tag Organization API
// @Description get the account mode of an organization and the organizations whose users it may grant
// @Param   owner     query    string  true     "The organization"
// @Success 200 {object} object.LoginModeInfo The Response object
// @router /get-login-mode [get]
func (c *ApiController) GetLoginMode() {
	info, err := object.GetLoginModeInfo(c.Ctx.Input.Query("owner"))
	if err != nil {
		c.ResponseError(err.Error())
		return
	}
	c.ResponseOk(info)
}

// SetLoginMode
// @Title SetLoginMode
// @Tag Organization API
// @Description set the account mode of an organization: Mixed (its own and the shared accounts) or Exclusive (only the shared accounts once there are any)
// @Param   body    body   object.LoginMode  true        "owner: the organization, mode: Mixed or Exclusive"
// @Success 200 {object} object.LoginModeInfo The Response object
// @router /set-login-mode [post]
func (c *ApiController) SetLoginMode() {
	var form object.LoginMode
	err := json.Unmarshal(c.Ctx.Input.RequestBody, &form)
	if err != nil {
		c.ResponseError(err.Error())
		return
	}
	info, err := object.SetLoginMode(form.Owner, form.Mode)
	if err != nil {
		c.ResponseError(err.Error())
		return
	}
	c.ResponseOk(info)
}
