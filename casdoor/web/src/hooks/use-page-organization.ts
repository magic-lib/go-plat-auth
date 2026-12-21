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

import * as React from "react";
import {useAccount} from "@/hooks/use-account";
import {useOrganizationFilter} from "@/hooks/use-organization";
import * as Setting from "@/lib/setting";

/**
 * The organization a page works on, following the organization chosen in the header: once the header picks an
 * organization the page uses it and has no picker of its own; with "All" in the header the page lets a global admin
 * pick one, starting from the admin's own organization. onChange runs whenever the organization changes, to reset
 * what belongs to the previous one.
 */
export function usePageOrganization(onChange?: () => void) {
  const {account} = useAccount();
  const headerOrganization = useOrganizationFilter();
  const [organizationName, setOrganizationName] = React.useState("");
  const onChangeRef = React.useRef(onChange);
  onChangeRef.current = onChange;

  React.useEffect(() => {
    if (!account) {
      return;
    }
    setOrganizationName(headerOrganization || Setting.getRequestOrganization(account));
  }, [account, headerOrganization]);

  React.useEffect(() => {
    onChangeRef.current?.();
  }, [organizationName]);

  return {
    organizationName,
    setOrganizationName,
    /** the header picked an organization, so the page shows it instead of a picker */
    followsHeader: headerOrganization !== "",
  };
}
