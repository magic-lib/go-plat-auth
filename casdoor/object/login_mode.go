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

// The account modes of an organization that uses the accounts of other organizations (account sharing).
const (
	// LoginModeMixed lets the roles and permissions list both the users of the organization itself and the users of
	// the organizations whose accounts it was approved to use. It is the default.
	LoginModeMixed = "Mixed"
	// LoginModeExclusive lets them list only the users of the approved organizations once there is one, so that the
	// same name cannot log in from two sources. Without an approved organization the own users are used as usual.
	LoginModeExclusive = "Exclusive"
)

// LoginMode is the account mode of an organization. An organization without a record is in LoginModeMixed.
type LoginMode struct {
	Owner       string `xorm:"varchar(100) notnull pk" json:"owner"`
	Mode        string `xorm:"varchar(20)" json:"mode"`
	UpdatedTime string `xorm:"varchar(100)" json:"updatedTime"`
}

// LoginModeInfo is the account mode of an organization with the organizations whose users it may grant, in the order
// they are matched: the organization itself first in LoginModeMixed, then the approved organizations by application.
type LoginModeInfo struct {
	Owner             string   `json:"owner"`
	Mode              string   `json:"mode"`
	UserOrganizations []string `json:"userOrganizations"`
}

// GetLoginMode returns the account mode of owner, LoginModeMixed when it has not been set.
func GetLoginMode(owner string) (string, error) {
	if owner == "" {
		return "", fmt.Errorf("the owner should not be empty")
	}
	mode := LoginMode{Owner: owner}
	existed, err := ormer.Engine.Get(&mode)
	if err != nil {
		return "", err
	}
	if !existed || mode.Mode == "" {
		return LoginModeMixed, nil
	}
	return mode.Mode, nil
}

// GetLoginModeInfo returns the account mode of owner with the organizations whose users it may grant.
func GetLoginModeInfo(owner string) (*LoginModeInfo, error) {
	mode, organizations, err := getUserOrganizations(owner)
	if err != nil {
		return nil, err
	}
	return &LoginModeInfo{Owner: owner, Mode: mode, UserOrganizations: organizations}, nil
}

// SetLoginMode sets the account mode of owner. Switching to LoginModeExclusive while the owner uses the accounts of
// other organizations requires that no role or permission lists its own users any more.
func SetLoginMode(owner string, mode string) (*LoginModeInfo, error) {
	if mode != LoginModeMixed && mode != LoginModeExclusive {
		return nil, fmt.Errorf("unknown account mode: %s", mode)
	}
	organization, err := GetOrganization(util.GetId("admin", owner))
	if err != nil {
		return nil, err
	}
	if organization == nil {
		return nil, fmt.Errorf("the organization: %s does not exist", owner)
	}
	if mode == LoginModeExclusive {
		logins, err := GetApprovedLoginOrganizations(owner)
		if err != nil {
			return nil, err
		}
		if len(logins) > 0 {
			err = checkNoOwnUsersInRules(owner)
			if err != nil {
				return nil, err
			}
		}
	}

	record := &LoginMode{Owner: owner, Mode: mode, UpdatedTime: util.GetCurrentTime()}
	existed, err := ormer.Engine.Exist(&LoginMode{Owner: owner})
	if err != nil {
		return nil, err
	}
	if existed {
		_, err = ormer.Engine.ID(owner).Cols("mode", "updated_time").Update(record)
	} else {
		_, err = ormer.Engine.Insert(record)
	}
	if err != nil {
		return nil, err
	}
	return GetLoginModeInfo(owner)
}

// getUserOrganizations returns the account mode of owner and the organizations whose users it may grant.
func getUserOrganizations(owner string) (string, []string, error) {
	mode, err := GetLoginMode(owner)
	if err != nil {
		return "", nil, err
	}
	logins, err := GetApprovedLoginOrganizations(owner)
	if err != nil {
		return "", nil, err
	}
	return mode, userOrganizations(owner, mode, logins), nil
}

// userOrganizations orders the organizations whose users owner may grant: the organization itself unless it is in
// LoginModeExclusive with an approved organization, then the approved organizations in the order it applied.
func userOrganizations(owner string, mode string, loginOrganizations []string) []string {
	if mode == LoginModeExclusive && len(loginOrganizations) > 0 {
		return append([]string(nil), loginOrganizations...)
	}
	return append([]string{owner}, loginOrganizations...)
}
