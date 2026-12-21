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

/** the APIs of the business systems, of one domain and module when given, otherwise of all of them */
export function getApiItems(owner: string, domain = "", module = "") {
  const query = `owner=${encodeURIComponent(owner)}&domain=${encodeURIComponent(domain)}&module=${encodeURIComponent(module)}`;
  return fetch(`${Setting.ServerUrl}/api/get-api-items?${query}`, {
    method: "GET",
    credentials: "include",
    headers: {
      "Accept-Language": Setting.getAcceptLanguage(),
    },
  }).then(res => res.json());
}

/** add an API by hand; a business system registering the same method and path later keeps this one */
export function addApiItem(item: object) {
  return post("/api/add-api-item", item);
}

/** update the module, name and order of an API added by hand, or only the name of a registered one */
export function updateApiItem(item: object) {
  return post("/api/update-api-item", item);
}

/** delete an API added by hand */
export function deleteApiItem(item: object) {
  return post("/api/delete-api-item", item);
}
