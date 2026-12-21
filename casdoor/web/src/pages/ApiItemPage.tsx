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
import {Card, CardContent, CardHeader, CardTitle} from "@/components/ui/card";
import {Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle} from "@/components/ui/dialog";
import {Input} from "@/components/ui/input";
import {Label} from "@/components/ui/label";
import {Table, TableBody, TableCell, TableHead, TableHeader, TableRow} from "@/components/ui/table";
import {ConfirmButton} from "@/components/common/ConfirmButton";
import {SearchableSelect} from "@/components/common/SearchableSelect";
import {useAccount} from "@/hooks/use-account";
import {useOrganizationOptions} from "@/hooks/use-options";
import * as ApiItemBackend from "@/backend/ApiItemBackend";
import * as Setting from "@/lib/setting";

interface ApiItem {
  owner: string;
  domain: string;
  method: string;
  path: string;
  module: string;
  name: string;
  sort: number;
  source: string;
}

const METHODS = ["GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"];

const emptyItem = (owner: string, domain: string, module: string): ApiItem => ({owner, domain, method: "GET", path: "", module, name: "", sort: 0, source: "Manual"});

const keyOf = (item: ApiItem) => `${item.domain} ${item.method} ${item.path}`;

/** groups the items by domain and then by module, keeping the order they come in */
function groupItems(items: ApiItem[]): [string, [string, ApiItem[]][]][] {
  const domains = new Map<string, Map<string, ApiItem[]>>();
  for (const item of items) {
    const modules = domains.get(item.domain) ?? new Map<string, ApiItem[]>();
    modules.set(item.module, [...(modules.get(item.module) ?? []), item]);
    domains.set(item.domain, modules);
  }
  return Array.from(domains, ([domain, modules]) => [domain, Array.from(modules)]);
}

/** API resources: the APIs the permission page offers for an "Endpoint" permission, grouped by module, added by hand or registered by business systems. */
export default function ApiItemPage() {
  const {account} = useAccount();
  const isGlobalAdmin = Setting.isAdminUser(account);
  const organizations = useOrganizationOptions();
  const [organizationName, setOrganizationName] = React.useState("");
  const [domain, setDomain] = React.useState("");
  const [module, setModule] = React.useState("");
  const [keyword, setKeyword] = React.useState("");
  const [items, setItems] = React.useState<ApiItem[]>([]);
  const [tick, setTick] = React.useState(0);
  const [editing, setEditing] = React.useState<{item: ApiItem; isNew: boolean} | null>(null);

  React.useEffect(() => {
    if (account && !organizationName) {
      setOrganizationName(Setting.getRequestOrganization(account));
    }
  }, [account, organizationName]);

  React.useEffect(() => {
    if (!organizationName) {
      setItems([]);
      return;
    }
    let cancelled = false;
    ApiItemBackend.getApiItems(organizationName).then((res: any) => {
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
  }, [organizationName, tick]);

  const reload = () => setTick((t) => t + 1);
  const domains = Array.from(new Set(items.map((i) => i.domain)));
  const modules = Array.from(new Set(items.filter((i) => !domain || i.domain === domain).map((i) => i.module)));
  const search = keyword.trim().toLowerCase();
  const shown = items.filter((i) =>
    (!domain || i.domain === domain) &&
    (!module || i.module === module) &&
    (!search || `${i.method} ${i.path} ${i.name}`.toLowerCase().includes(search)),
  );

  const act = async(promise: Promise<any>, after?: () => void) => {
    const res = await promise;
    if (res?.status === "ok") {
      Setting.showMessage("success", i18next.t("general:Successfully saved"));
      after?.();
      reload();
    } else {
      Setting.showMessage("error", res?.msg ?? "");
    }
  };

  const save = () => {
    if (!editing) {
      return;
    }
    const item = {...editing.item, domain: editing.item.domain.trim(), path: editing.item.path.trim(), module: editing.item.module.trim()};
    act(editing.isNew ? ApiItemBackend.addApiItem(item) : ApiItemBackend.updateApiItem(item), () => setEditing(null));
  };

  const editingItem = editing?.item;
  const isRegistered = !!editing && !editing.isNew && editing.item.source !== "Manual";
  const setField = (field: keyof ApiItem, value: string | number) => setEditing((e) => (e ? {...e, item: {...e.item, [field]: value}} : e));
  const canSave = !!editingItem && !!editingItem.domain.trim() && editingItem.path.trim().startsWith("/") && !!editingItem.module.trim() && !!editingItem.name.trim();

  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-wrap items-center gap-3">
        <h1 className="text-xl font-semibold">{i18next.t("apiItem:API resources")}</h1>
        {isGlobalAdmin ? (
          <SearchableSelect
            className="w-64"
            value={organizationName}
            onChange={(value) => {
              setOrganizationName(value);
              setDomain("");
              setModule("");
            }}
            options={organizations}
            placeholder={i18next.t("loginTrust:Choose an organization")}
          />
        ) : (
          <span className="text-sm text-muted-foreground">{organizationName}</span>
        )}
        <SearchableSelect
          className="w-48"
          value={domain}
          onChange={(value) => {
            setDomain(value);
            setModule("");
          }}
          options={[{value: "", label: i18next.t("menuItem:All domains")}, ...domains.map((d) => ({value: d, label: d}))]}
          placeholder={i18next.t("menuItem:All domains")}
          allowUnknownValue={false}
        />
        <SearchableSelect
          className="w-48"
          value={module}
          onChange={setModule}
          options={[{value: "", label: i18next.t("apiItem:All modules")}, ...modules.map((m) => ({value: m, label: m}))]}
          placeholder={i18next.t("apiItem:All modules")}
          allowUnknownValue={false}
        />
        <Input
          className="w-56"
          value={keyword}
          onChange={(e) => setKeyword(e.target.value)}
          placeholder={i18next.t("apiItem:Search path or name")}
          aria-label={i18next.t("apiItem:Search path or name")}
        />
        <Button className="ml-auto" disabled={!organizationName} onClick={() => setEditing({item: emptyItem(organizationName, domain, module), isNew: true})}>
          {i18next.t("apiItem:Add API")}
        </Button>
      </div>
      <p className="text-sm text-muted-foreground">
        {i18next.t("apiItem:The APIs here are offered when a permission's resource type is API. A business system registers the APIs of one module at a time, replacing only what it registered for that module before, and skips an API that was added by hand. Of a registered API only the name can change here, and the next registration sets it back")}
      </p>

      {shown.length === 0 ? (
        <Card>
          <CardContent className="py-10 text-center text-sm text-muted-foreground">
            {items.length === 0 ? i18next.t("apiItem:No APIs yet. Add one, or let a business system register its APIs") : i18next.t("apiItem:No API matches the filter")}
          </CardContent>
        </Card>
      ) : groupItems(shown).map(([d, groups]) => (
        <Card key={d}>
          <CardHeader>
            <CardTitle className="text-base">{i18next.t("menuItem:Domain")}：{d}</CardTitle>
          </CardHeader>
          <CardContent>
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead className="w-24">{i18next.t("apiItem:Method")}</TableHead>
                  <TableHead>{i18next.t("apiItem:Path")}</TableHead>
                  <TableHead>{i18next.t("general:Name")}</TableHead>
                  <TableHead>{i18next.t("menuItem:Source")}</TableHead>
                  <TableHead className="text-right">{i18next.t("general:Action")}</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {groups.map(([m, rows]) => (
                  <React.Fragment key={m}>
                    <TableRow className="bg-muted/50 hover:bg-muted/50">
                      <TableCell colSpan={5} className="font-medium">
                        {i18next.t("apiItem:Module")}：{m}
                        <span className="ml-2 text-muted-foreground">{rows.length}</span>
                      </TableCell>
                    </TableRow>
                    {rows.map((item) => (
                      <TableRow key={keyOf(item)}>
                        <TableCell><Badge variant="outline" className="font-mono">{item.method}</Badge></TableCell>
                        <TableCell className="font-mono">{item.path}</TableCell>
                        <TableCell>{item.name}</TableCell>
                        <TableCell>
                          <Badge variant={item.source === "Manual" ? "info" : "secondary"}>
                            {item.source === "Manual" ? i18next.t("menuItem:Added by hand") : i18next.t("menuItem:Registered by system")}
                          </Badge>
                        </TableCell>
                        <TableCell className="whitespace-nowrap text-right">
                          <div className="flex justify-end gap-2">
                            <Button size="sm" variant="outline" onClick={() => setEditing({item: {...item}, isNew: false})}>
                              {i18next.t("general:Edit")}
                            </Button>
                            {item.source === "Manual" ? (
                              <ConfirmButton
                                size="sm"
                                variant="outline"
                                title={i18next.t("apiItem:Delete the API {api}?").replace("{api}", `${item.method} ${item.path}`)}
                                description={i18next.t("apiItem:Permissions that use this API keep it, but it is no longer offered on the permission page")}
                                confirmText={i18next.t("general:Delete")}
                                onConfirm={() => act(ApiItemBackend.deleteApiItem(item))}
                              >
                                {i18next.t("general:Delete")}
                              </ConfirmButton>
                            ) : null}
                          </div>
                        </TableCell>
                      </TableRow>
                    ))}
                  </React.Fragment>
                ))}
              </TableBody>
            </Table>
          </CardContent>
        </Card>
      ))}

      <Dialog open={!!editing} onOpenChange={(open) => !open && setEditing(null)}>
        <DialogContent className="sm:max-w-lg">
          <DialogHeader>
            <DialogTitle>{editing?.isNew ? i18next.t("apiItem:Add API") : i18next.t("apiItem:Edit API")}</DialogTitle>
            {isRegistered ? <DialogDescription>{i18next.t("apiItem:Registered by a business system, only the name can change, and the next registration sets it back")}</DialogDescription> : null}
          </DialogHeader>
          {editingItem ? (
            <div className="flex flex-col gap-4">
              <div className="flex flex-col gap-2">
                <Label htmlFor="api-domain">{i18next.t("menuItem:Domain")}</Label>
                <Input id="api-domain" value={editingItem.domain} disabled={!editing?.isNew} placeholder="credit" onChange={(e) => setField("domain", e.target.value)} />
              </div>
              <div className="flex flex-col gap-2">
                <Label htmlFor="api-module">{i18next.t("apiItem:Module")}</Label>
                <Input id="api-module" value={editingItem.module} disabled={isRegistered} placeholder={i18next.t("apiItem:e.g. credit review")} onChange={(e) => setField("module", e.target.value)} />
              </div>
              <div className="grid grid-cols-[8rem_1fr] gap-3">
                <div className="flex flex-col gap-2">
                  <Label>{i18next.t("apiItem:Method")}</Label>
                  <SearchableSelect value={editingItem.method} onChange={(value) => setField("method", value)} options={METHODS.map((m) => ({value: m, label: m}))} disabled={!editing?.isNew} allowUnknownValue={false} />
                </div>
                <div className="flex flex-col gap-2">
                  <Label htmlFor="api-path">{i18next.t("apiItem:Path")}</Label>
                  <Input id="api-path" value={editingItem.path} disabled={!editing?.isNew} placeholder="/api/credit/:id" onChange={(e) => setField("path", e.target.value)} />
                </div>
              </div>
              <div className="flex flex-col gap-2">
                <Label htmlFor="api-name">{i18next.t("general:Name")}</Label>
                <Input id="api-name" value={editingItem.name} onChange={(e) => setField("name", e.target.value)} />
              </div>
              <div className="flex flex-col gap-2">
                <Label htmlFor="api-sort">{i18next.t("menuItem:Order")}</Label>
                <Input id="api-sort" type="number" value={editingItem.sort} disabled={isRegistered} onChange={(e) => setField("sort", Number(e.target.value) || 0)} />
              </div>
            </div>
          ) : null}
          <DialogFooter>
            <Button variant="outline" onClick={() => setEditing(null)}>{i18next.t("general:Cancel")}</Button>
            <Button disabled={!canSave} onClick={save}>
              {editing?.isNew ? i18next.t("apiItem:Add API") : i18next.t("menuItem:Save changes")}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  );
}
