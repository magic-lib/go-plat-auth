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

/** the menu codes the business systems registered, of one domain or, with no domain, of all domains */
export function getMenuItems(owner: string, domain = "") {
  return fetch(`${Setting.ServerUrl}/api/get-menu-items?owner=${encodeURIComponent(owner)}&domain=${encodeURIComponent(domain)}`, {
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

/** add a menu code by hand; a business system registering the same code later keeps this one */
export function addMenuItem(item: object) {
  return post("/api/add-menu-item", item);
}

/** update the name, parent and order of a code added by hand, or only the name of a registered one */
export function updateMenuItem(item: object) {
  return post("/api/update-menu-item", item);
}

/** delete a code added by hand that has no children */
export function deleteMenuItem(item: object) {
  return post("/api/delete-menu-item", item);
}
