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
import i18next from "i18next";
import {Badge} from "@/components/ui/badge";
import {Button} from "@/components/ui/button";
import {Card, CardContent, CardDescription, CardHeader, CardTitle} from "@/components/ui/card";
import {Label} from "@/components/ui/label";
import {RadioGroup, RadioGroupItem} from "@/components/ui/radio-group";
import {Table, TableBody, TableCell, TableHead, TableHeader, TableRow} from "@/components/ui/table";
import {ConfirmButton} from "@/components/common/ConfirmButton";
import {SearchableSelect} from "@/components/common/SearchableSelect";
import {useAccount} from "@/hooks/use-account";
import {useOrganizationOptions} from "@/hooks/use-options";
import * as LoginTrustBackend from "@/backend/LoginTrustBackend";
import * as Setting from "@/lib/setting";

const stateVariants: Record<string, "info" | "success" | "destructive" | "secondary"> = {
  Pending: "info",
  Approved: "success",
  Rejected: "destructive",
  Revoked: "secondary",
};

function StateBadge({state}: {state: string}) {
  return <Badge variant={stateVariants[state] ?? "secondary"}>{i18next.t(`loginTrust:${state}`)}</Badge>;
}

function useTrusts(load: () => Promise<any> | null, deps: React.DependencyList): [any[], () => void] {
  const [items, setItems] = React.useState<any[]>([]);
  const [tick, setTick] = React.useState(0);
  React.useEffect(() => {
    let cancelled = false;
    const promise = load();
    if (!promise) {
      setItems([]);
      return;
    }
    promise.then((res: any) => {
      if (cancelled) {
        return;
      }
      if (res?.status === "ok") {
        setItems(res.data ?? []);
      } else {
        Setting.showMessage("error", res?.msg ?? "");
      }
    });
    return () => {
      cancelled = true;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [...deps, tick]);
  return [items, () => setTick((t) => t + 1)];
}

/** Account sharing: an organization applies to use the accounts of another organization, whose admin approves it. */
export default function LoginTrustPage() {
  const {account} = useAccount();
  const isGlobalAdmin = Setting.isAdminUser(account);
  const organizations = useOrganizationOptions();
  const [organizationName, setOrganizationName] = React.useState("");
  const [loginOrganization, setLoginOrganization] = React.useState("");

  React.useEffect(() => {
    if (account && !organizationName) {
      setOrganizationName(Setting.getRequestOrganization(account));
    }
  }, [account, organizationName]);

  const [trusts, reloadTrusts] = useTrusts(() => (organizationName ? LoginTrustBackend.getLoginTrusts(organizationName) : null), [organizationName]);
  const [requests, reloadRequests] = useTrusts(() => (organizationName ? LoginTrustBackend.getLoginTrustRequests(organizationName) : null), [organizationName]);

  const act = async(promise: Promise<any>, reload: () => void) => {
    const res = await promise;
    if (res?.status === "ok") {
      Setting.showMessage("success", i18next.t("general:Successfully saved"));
      reload();
    } else {
      Setting.showMessage("error", res?.msg ?? "");
    }
  };

  const [mode, setMode] = React.useState("");
  const [modeTick, setModeTick] = React.useState(0);
  React.useEffect(() => {
    if (!organizationName) {
      setMode("");
      return;
    }
    let cancelled = false;
    LoginTrustBackend.getLoginMode(organizationName).then((res: any) => {
      if (!cancelled && res?.status === "ok") {
        setMode(res.data?.mode ?? "Mixed");
      }
    });
    return () => {
      cancelled = true;
    };
  }, [organizationName, modeTick]);

  const changeMode = async(value: string) => {
    setMode(value);
    const res = await LoginTrustBackend.setLoginMode(organizationName, value);
    if (res?.status === "ok") {
      Setting.showMessage("success", i18next.t("general:Successfully saved"));
    } else {
      Setting.showMessage("error", res?.msg ?? "");
    }
    setModeTick((t) => t + 1);
  };

  const modes = [
    {value: "Mixed", title: i18next.t("loginTrust:Mixed"), description: i18next.t("loginTrust:Both the users of this organization and the users of the approved organizations can be granted. Recommended")},
    {value: "Exclusive", title: i18next.t("loginTrust:Exclusive"), description: i18next.t("loginTrust:Once an organization is approved, only its users can be granted, and the own users must be removed from the roles and permissions first. Use it when the same name must not log in from two sources")},
  ];

  const otherOrganizations = organizations.filter((o) => o.value !== organizationName && !trusts.some((t) => t.loginOrganization === o.value));

  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-wrap items-center gap-3">
        <h1 className="text-xl font-semibold">{i18next.t("loginTrust:Account sharing")}</h1>
        {isGlobalAdmin ? (
          <SearchableSelect
            className="w-64"
            value={organizationName}
            onChange={(value) => {
              setOrganizationName(value);
              setLoginOrganization("");
            }}
            options={organizations}
            placeholder={i18next.t("loginTrust:Choose an organization")}
          />
        ) : (
          <span className="text-sm text-muted-foreground">{organizationName}</span>
        )}
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="text-base">{i18next.t("loginTrust:Account mode")}</CardTitle>
          <CardDescription>{i18next.t("loginTrust:Whose users the roles and permissions of this organization can list")}</CardDescription>
        </CardHeader>
        <CardContent>
          <RadioGroup value={mode} onValueChange={changeMode} disabled={!organizationName || !mode} className="gap-3">
            {modes.map((m) => (
              <div key={m.value} className="flex items-start gap-3">
                <RadioGroupItem id={`login-mode-${m.value}`} value={m.value} className="mt-0.5" />
                <Label htmlFor={`login-mode-${m.value}`} className="flex flex-col gap-1 font-normal">
                  <span className="font-medium">{m.title}</span>
                  <span className="text-muted-foreground">{m.description}</span>
                </Label>
              </div>
            ))}
          </RadioGroup>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle className="text-base">{i18next.t("loginTrust:Use the accounts of other organizations")}</CardTitle>
          <CardDescription>{i18next.t("loginTrust:After approval, the users of the login organization can be added to the roles and permissions of this organization, and the business systems that log in with its applications can read the permissions and register the menus of this organization")}</CardDescription>
        </CardHeader>
        <CardContent className="flex flex-col gap-4">
          <div className="flex flex-wrap items-center gap-3">
            <SearchableSelect
              className="w-64"
              value={loginOrganization}
              onChange={setLoginOrganization}
              options={otherOrganizations}
              placeholder={i18next.t("loginTrust:Login organization")}
              allowUnknownValue={false}
            />
            <Button
              disabled={!organizationName || !loginOrganization}
              onClick={() => act(LoginTrustBackend.applyLoginTrust(organizationName, loginOrganization), () => {
                setLoginOrganization("");
                reloadTrusts();
              })}
            >
              {i18next.t("loginTrust:Apply to use")}
            </Button>
          </div>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>{i18next.t("loginTrust:Login organization")}</TableHead>
                <TableHead>{i18next.t("loginTrust:State")}</TableHead>
                <TableHead>{i18next.t("loginTrust:Applicant")} / {i18next.t("loginTrust:Approver")}</TableHead>
                <TableHead>{i18next.t("loginTrust:Updated time")}</TableHead>
                <TableHead className="text-right">{i18next.t("general:Action")}</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {trusts.length === 0 ? (
                <TableRow>
                  <TableCell colSpan={5} className="text-center text-muted-foreground">{i18next.t("loginTrust:No applications yet. Choose a login organization above and apply")}</TableCell>
                </TableRow>
              ) : trusts.map((trust) => (
                <TableRow key={trust.loginOrganization}>
                  <TableCell>{trust.loginOrganization}</TableCell>
                  <TableCell><StateBadge state={trust.state} /></TableCell>
                  <TableCell>
                    <div>{trust.applicant}</div>
                    {trust.approver ? <div className="text-muted-foreground">{trust.approver}</div> : null}
                  </TableCell>
                  <TableCell className="whitespace-nowrap">{Setting.getFormattedDate(trust.updatedTime)}</TableCell>
                  <TableCell className="whitespace-nowrap text-right">
                    <div className="flex justify-end gap-2">
                      {trust.state === "Rejected" || trust.state === "Revoked" ? (
                        <Button size="sm" variant="outline" onClick={() => act(LoginTrustBackend.applyLoginTrust(organizationName, trust.loginOrganization), reloadTrusts)}>
                          {i18next.t("loginTrust:Apply again")}
                        </Button>
                      ) : null}
                      <ConfirmButton
                        size="sm"
                        variant="outline"
                        title={i18next.t("loginTrust:Withdraw the application to use the accounts of {org}?").replace("{org}", trust.loginOrganization)}
                        description={trust.state === "Approved" ? i18next.t("loginTrust:Its users lose the permissions they have in this organization at once") : undefined}
                        confirmText={i18next.t("loginTrust:Withdraw")}
                        onConfirm={() => act(LoginTrustBackend.deleteLoginTrust(organizationName, trust.loginOrganization), reloadTrusts)}
                      >
                        {i18next.t("loginTrust:Withdraw")}
                      </ConfirmButton>
                    </div>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle className="text-base">{i18next.t("loginTrust:Organizations applying to use our accounts")}</CardTitle>
          <CardDescription>{i18next.t("loginTrust:Approve to let the organization use the accounts of this organization. Revoking takes effect at once, the users of this organization lose the permissions they have there")}</CardDescription>
        </CardHeader>
        <CardContent>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>{i18next.t("loginTrust:Applying organization")}</TableHead>
                <TableHead>{i18next.t("loginTrust:State")}</TableHead>
                <TableHead>{i18next.t("loginTrust:Applicant")} / {i18next.t("loginTrust:Approver")}</TableHead>
                <TableHead>{i18next.t("loginTrust:Updated time")}</TableHead>
                <TableHead className="text-right">{i18next.t("general:Action")}</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {requests.length === 0 ? (
                <TableRow>
                  <TableCell colSpan={5} className="text-center text-muted-foreground">{i18next.t("loginTrust:No organization has applied to use the accounts of this organization")}</TableCell>
                </TableRow>
              ) : requests.map((trust) => (
                <TableRow key={trust.owner}>
                  <TableCell>{trust.owner}</TableCell>
                  <TableCell><StateBadge state={trust.state} /></TableCell>
                  <TableCell>
                    <div>{trust.applicant}</div>
                    {trust.approver ? <div className="text-muted-foreground">{trust.approver}</div> : null}
                  </TableCell>
                  <TableCell className="whitespace-nowrap">{Setting.getFormattedDate(trust.updatedTime)}</TableCell>
                  <TableCell className="whitespace-nowrap text-right">
                    <div className="flex justify-end gap-2">
                      {trust.state !== "Approved" ? (
                        <Button size="sm" onClick={() => act(LoginTrustBackend.reviewLoginTrust(organizationName, trust.owner, "Approved"), reloadRequests)}>
                          {i18next.t("loginTrust:Approve")}
                        </Button>
                      ) : null}
                      {trust.state === "Pending" ? (
                        <Button size="sm" variant="outline" onClick={() => act(LoginTrustBackend.reviewLoginTrust(organizationName, trust.owner, "Rejected"), reloadRequests)}>
                          {i18next.t("loginTrust:Reject")}
                        </Button>
                      ) : null}
                      {trust.state === "Approved" ? (
                        <ConfirmButton
                          size="sm"
                          variant="outline"
                          title={i18next.t("loginTrust:Revoke the sharing with {org}?").replace("{org}", trust.owner)}
                          description={i18next.t("loginTrust:The users of this organization lose the permissions they have in {org} at once. It can be approved again later").replace("{org}", trust.owner)}
                          confirmText={i18next.t("loginTrust:Revoke")}
                          onConfirm={() => act(LoginTrustBackend.reviewLoginTrust(organizationName, trust.owner, "Revoked"), reloadRequests)}
                        >
                          {i18next.t("loginTrust:Revoke")}
                        </ConfirmButton>
                      ) : null}
                    </div>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </CardContent>
      </Card>
    </div>
  );
}
