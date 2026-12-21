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

package authz

import "github.com/casdoor/casdoor/object"

// loginTrustApis are the APIs a service calls with its application credential to enforce locally: export the rules
// and register the menu codes and APIs. When an organization (e.g. zamloan-test) was approved to use the accounts of another
// organization (e.g. zamloan), the services log in with the application of zamloan and call these APIs on zamloan-test.
var loginTrustApis = map[string]bool{
	"/api/get-permission-policies": true,
	"/api/get-menu-items":          true,
	"/api/register-menu-items":     true,
	"/api/get-api-items":           true,
	"/api/register-api-items":      true,
}

// isLoginTrustApi tells whether an application of another organization may call urlPath, provided the object
// organization was approved to use the accounts of the application's organization
func isLoginTrustApi(urlPath string) bool {
	return loginTrustApis[urlPath]
}

// isAllowedByLoginTrust tells whether an application of appOwner may call urlPath on objOwner because objOwner was
// approved to use the accounts of appOwner
func isAllowedByLoginTrust(appOwner string, urlPath string, objOwner string) (bool, error) {
	if !isLoginTrustApi(urlPath) {
		return false, nil
	}
	return object.IsLoginTrustApproved(objOwner, appOwner)
}
