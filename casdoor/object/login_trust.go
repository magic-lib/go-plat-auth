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

// The states of a login trust.
const (
	LoginTrustPending  = "Pending"
	LoginTrustApproved = "Approved"
	LoginTrustRejected = "Rejected"
	LoginTrustRevoked  = "Revoked"
)

// LoginTrust is an application of an organization (Owner, e.g. zamloan-test) to use the accounts of another
// organization (LoginOrganization, e.g. zamloan). Once the admin of the login organization approves it, the roles
// and permissions of the owner may list the users of the login organization, the exported rules keep them, and the
// applications of the login organization may export the rules and register the menu codes of the owner.
//
// By default (LoginModeMixed) an organization uses both its own accounts and the approved ones. In LoginModeExclusive
// it uses either its own accounts or the approved ones, never both, so that the same name cannot log in from two
// sources.
type LoginTrust struct {
	Owner             string `xorm:"varchar(100) notnull pk" json:"owner"`
	LoginOrganization string `xorm:"varchar(100) notnull pk" json:"loginOrganization"`
	State             string `xorm:"varchar(20)" json:"state"`
	Applicant         string `xorm:"varchar(200)" json:"applicant"`
	Approver          string `xorm:"varchar(200)" json:"approver"`
	CreatedTime       string `xorm:"varchar(100)" json:"createdTime"`
	UpdatedTime       string `xorm:"varchar(100)" json:"updatedTime"`
}

// GetLoginTrusts returns the applications that an organization made to use the accounts of other organizations.
func GetLoginTrusts(owner string) ([]*LoginTrust, error) {
	trusts := []*LoginTrust{}
	if owner == "" {
		return trusts, fmt.Errorf("the owner should not be empty")
	}
	err := ormer.Engine.Where("owner = ?", owner).Asc("login_organization").Find(&trusts)
	return trusts, err
}

// GetLoginTrustRequests returns the applications made by other organizations to use the accounts of loginOrganization.
func GetLoginTrustRequests(loginOrganization string) ([]*LoginTrust, error) {
	trusts := []*LoginTrust{}
	if loginOrganization == "" {
		return trusts, fmt.Errorf("the login organization should not be empty")
	}
	err := ormer.Engine.Where("login_organization = ?", loginOrganization).Asc("owner").Find(&trusts)
	return trusts, err
}

// GetApprovedLoginOrganizations returns the organizations whose accounts the owner may use, in the order it applied.
func GetApprovedLoginOrganizations(owner string) ([]string, error) {
	trusts := []*LoginTrust{}
	err := ormer.Engine.Where("owner = ? and state = ?", owner, LoginTrustApproved).Asc("created_time").Asc("login_organization").Find(&trusts)
	if err != nil {
		return nil, err
	}
	res := make([]string, 0, len(trusts))
	for _, trust := range trusts {
		res = append(res, trust.LoginOrganization)
	}
	return res, nil
}

// IsLoginTrustApproved tells whether the owner may use the accounts of loginOrganization.
func IsLoginTrustApproved(owner string, loginOrganization string) (bool, error) {
	if owner == "" || loginOrganization == "" || owner == loginOrganization {
		return false, nil
	}
	return ormer.Engine.Where("owner = ? and login_organization = ? and state = ?", owner, loginOrganization, LoginTrustApproved).Exist(&LoginTrust{})
}

func getLoginTrust(owner string, loginOrganization string) (*LoginTrust, error) {
	trust := LoginTrust{Owner: owner, LoginOrganization: loginOrganization}
	existed, err := ormer.Engine.Get(&trust)
	if err != nil || !existed {
		return nil, err
	}
	return &trust, nil
}

func checkLoginTrustOrganizations(owner string, loginOrganization string) error {
	if owner == "" || loginOrganization == "" {
		return fmt.Errorf("the organization and the login organization should not be empty")
	}
	if owner == loginOrganization {
		return fmt.Errorf("an organization uses its own accounts already")
	}
	for _, name := range []string{owner, loginOrganization} {
		organization, err := GetOrganization(util.GetId("admin", name))
		if err != nil {
			return err
		}
		if organization == nil {
			return fmt.Errorf("the organization: %s does not exist", name)
		}
	}
	return nil
}

// ApplyLoginTrust records that the owner applies to use the accounts of loginOrganization. An application that was
// rejected or revoked can be made again; one that is pending or approved is left as it is.
func ApplyLoginTrust(owner string, loginOrganization string, applicant string) (*LoginTrust, error) {
	err := checkLoginTrustOrganizations(owner, loginOrganization)
	if err != nil {
		return nil, err
	}

	err = checkExclusiveOwnUsers(owner)
	if err != nil {
		return nil, err
	}

	trust, err := getLoginTrust(owner, loginOrganization)
	if err != nil {
		return nil, err
	}
	now := util.GetCurrentTime()
	if trust == nil {
		trust = &LoginTrust{Owner: owner, LoginOrganization: loginOrganization, State: LoginTrustPending,
			Applicant: applicant, CreatedTime: now, UpdatedTime: now}
		_, err = ormer.Engine.Insert(trust)
		return trust, err
	}
	if trust.State == LoginTrustPending || trust.State == LoginTrustApproved {
		return nil, fmt.Errorf("the application to use the accounts of %s is %s already", loginOrganization, strings.ToLower(trust.State))
	}

	trust.State, trust.Applicant, trust.Approver, trust.UpdatedTime = LoginTrustPending, applicant, "", now
	_, err = ormer.Engine.ID(core.PK{owner, loginOrganization}).Cols("state", "applicant", "approver", "updated_time").Update(trust)
	return trust, err
}

// ReviewLoginTrust approves, rejects or revokes the application of the owner to use the accounts of loginOrganization.
// Pending, rejected and revoked applications can be approved, pending ones rejected and approved ones revoked.
func ReviewLoginTrust(owner string, loginOrganization string, state string, approver string) (*LoginTrust, error) {
	trust, err := getLoginTrust(owner, loginOrganization)
	if err != nil {
		return nil, err
	}
	if trust == nil {
		return nil, fmt.Errorf("%s has not applied to use the accounts of %s", owner, loginOrganization)
	}

	allowed := map[string][]string{
		LoginTrustApproved: {LoginTrustPending, LoginTrustRejected, LoginTrustRevoked},
		LoginTrustRejected: {LoginTrustPending},
		LoginTrustRevoked:  {LoginTrustApproved},
	}
	from, ok := allowed[state]
	if !ok {
		return nil, fmt.Errorf("unknown state: %s", state)
	}
	if !util.InSlice(from, trust.State) {
		return nil, fmt.Errorf("an application that is %s cannot be %s", strings.ToLower(trust.State), strings.ToLower(state))
	}
	if state == LoginTrustApproved {
		err = checkExclusiveOwnUsers(owner)
		if err != nil {
			return nil, err
		}
	}

	trust.State, trust.Approver, trust.UpdatedTime = state, approver, util.GetCurrentTime()
	_, err = ormer.Engine.ID(core.PK{owner, loginOrganization}).Cols("state", "approver", "updated_time").Update(trust)
	return trust, err
}

// DeleteLoginTrust withdraws the application of the owner, whatever its state.
func DeleteLoginTrust(owner string, loginOrganization string) (bool, error) {
	affected, err := ormer.Engine.ID(core.PK{owner, loginOrganization}).Delete(&LoginTrust{})
	return affected != 0, err
}

// checkExclusiveOwnUsers rejects an organization in LoginModeExclusive that grants roles or permissions to its own
// users, before it starts to use the accounts of other organizations.
func checkExclusiveOwnUsers(owner string) error {
	mode, err := GetLoginMode(owner)
	if err != nil {
		return err
	}
	if mode != LoginModeExclusive {
		return nil
	}
	return checkNoOwnUsersInRules(owner)
}

// checkSubjectUsers rejects the users of a role or permission of owner that belong to an organization whose accounts
// owner may not use: an organization it was not approved to use, or itself in LoginModeExclusive once it uses the
// accounts of others.
func checkSubjectUsers(owner string, users []string) error {
	var organizations []string
	for _, user := range users {
		userOwner, _, ok := strings.Cut(user, "/")
		if !ok || user == "*" {
			continue
		}
		if organizations == nil {
			var err error
			_, organizations, err = getUserOrganizations(owner)
			if err != nil {
				return err
			}
		}
		if util.InSlice(organizations, userOwner) {
			continue
		}
		if userOwner == owner {
			return fmt.Errorf("the organization: %s uses only the accounts of %s (exclusive mode), its own user: %s cannot be granted", owner, strings.Join(organizations, ", "), user)
		}
		return fmt.Errorf("the user: %s belongs to the organization: %s, whose accounts %s has not been approved to use", user, userOwner, owner)
	}
	return nil
}

// checkNoOwnUsersInRules rejects an organization that grants roles or permissions to its own users, before it starts
// to use the accounts of other organizations.
func checkNoOwnUsersInRules(owner string) error {
	roles, err := GetRoles(owner)
	if err != nil {
		return err
	}
	for _, role := range roles {
		if user := firstUserOf(owner, role.Users); user != "" {
			return fmt.Errorf("the role: %s has the user: %s of the organization itself, remove the own users from the roles and permissions before using only the accounts of other organizations", role.GetId(), user)
		}
	}
	permissions, err := GetPermissions(owner)
	if err != nil {
		return err
	}
	for _, permission := range permissions {
		if user := firstUserOf(owner, permission.Users); user != "" {
			return fmt.Errorf("the permission: %s has the user: %s of the organization itself, remove the own users from the roles and permissions before using only the accounts of other organizations", permission.GetId(), user)
		}
	}
	return nil
}

func firstUserOf(owner string, users []string) string {
	for _, user := range users {
		if strings.HasPrefix(user, owner+"/") {
			return user
		}
	}
	return ""
}

// filterExportUsers keeps the rules whose subject (the first column) is a role, a group or a user of one of the
// organizations whose users owner may grant: the users of a login organization are dropped once the sharing is
// revoked. A user of the organization itself while it uses only the accounts of others is a misconfiguration and
// fails the export instead.
func filterExportUsers(owner string, organizations []string, rules [][]string) ([][]string, error) {
	res := rules[:0]
	for _, rule := range rules {
		if len(rule) > 0 && !strings.HasPrefix(rule[0], ExportRolePrefix) && !strings.HasPrefix(rule[0], "group:") {
			if userOwner, _, ok := strings.Cut(rule[0], "/"); ok && !util.InSlice(organizations, userOwner) {
				if userOwner == owner {
					return nil, fmt.Errorf("the organization: %s uses only the accounts of %s (exclusive mode), but its own user: %s is granted", owner, strings.Join(organizations, ", "), rule[0])
				}
				continue
			}
		}
		res = append(res, rule)
	}
	return res, nil
}
