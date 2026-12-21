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

import * as Setting from "@/lib/setting";

function get(path: string) {
  return fetch(`${Setting.ServerUrl}${path}`, {
    method: "GET",
    credentials: "include",
    headers: {
      "Accept-Language": Setting.getAcceptLanguage(),
    },
  }).then(res => res.json());
}

function post(path: string, body: object) {
  return fetch(`${Setting.ServerUrl}${path}`, {
    method: "POST",
    credentials: "include",
    body: JSON.stringify(body),
    headers: {
      "Accept-Language": Setting.getAcceptLanguage(),
    },
  }).then(res => res.json());
}

/** the applications the organization made to use the accounts of other organizations */
export function getLoginTrusts(owner: string) {
  return get(`/api/get-login-trusts?owner=${encodeURIComponent(owner)}`);
}

/** the applications other organizations made to use the accounts of the login organization */
export function getLoginTrustRequests(loginOrganization: string) {
  return get(`/api/get-login-trust-requests?owner=${encodeURIComponent(loginOrganization)}`);
}

export function applyLoginTrust(owner: string, loginOrganization: string) {
  return post("/api/apply-login-trust", {owner, name: loginOrganization});
}

export function deleteLoginTrust(owner: string, loginOrganization: string) {
  return post("/api/delete-login-trust", {owner, name: loginOrganization});
}

/** state: Approved, Rejected or Revoked */
export function reviewLoginTrust(loginOrganization: string, owner: string, state: string) {
  return post("/api/review-login-trust", {owner: loginOrganization, name: owner, state});
}

/** the account mode of the organization (Mixed or Exclusive) and the organizations whose users it may grant, in order */
export function getLoginMode(owner: string) {
  return get(`/api/get-login-mode?owner=${encodeURIComponent(owner)}`);
}

/** set the account mode: Mixed uses the own and the shared accounts, Exclusive only the shared ones once there are any */
export function setLoginMode(owner: string, mode: string) {
  return post("/api/set-login-mode", {owner, mode});
}
