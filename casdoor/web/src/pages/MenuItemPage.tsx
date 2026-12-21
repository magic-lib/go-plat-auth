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
import {Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle} from "@/components/ui/dialog";
import {Input} from "@/components/ui/input";
import {Label} from "@/components/ui/label";
import {Table, TableBody, TableCell, TableHead, TableHeader, TableRow} from "@/components/ui/table";
import {ConfirmButton} from "@/components/common/ConfirmButton";
import {SearchableSelect} from "@/components/common/SearchableSelect";
import {useAccount} from "@/hooks/use-account";
import {useOrganizationOptions} from "@/hooks/use-options";
import * as MenuItemBackend from "@/backend/MenuItemBackend";
import * as Setting from "@/lib/setting";

interface MenuItem {
  owner: string;
  domain: string;
  code: string;
  name: string;
  parentCode: string;
  sort: number;
  source: string;
}

const emptyItem = (owner: string, domain: string): MenuItem => ({owner, domain, code: "", name: "", parentCode: "", sort: 0, source: "Manual"});

/** orders the items of one domain as a tree: each parent followed by its children, with their depth */
function treeRows(items: MenuItem[]): {item: MenuItem; depth: number}[] {
  const codes = new Set(items.map((i) => i.code));
  const children = new Map<string, MenuItem[]>();
  for (const item of items) {
    const parent = item.parentCode && codes.has(item.parentCode) ? item.parentCode : "";
    children.set(parent, [...(children.get(parent) ?? []), item]);
  }
  const rows: {item: MenuItem; depth: number}[] = [];
  const visit = (parent: string, depth: number) => {
    for (const item of children.get(parent) ?? []) {
      rows.push({item, depth});
      if (depth < 20) {
        visit(item.code, depth + 1);
      }
    }
  };
  visit("", 0);
  return rows;
}

/** Menu resources: the menu and button codes the permission page offers, added by hand or registered by business systems. */
export default function MenuItemPage() {
  const {account} = useAccount();
  const isGlobalAdmin = Setting.isAdminUser(account);
  const organizations = useOrganizationOptions();
  const [organizationName, setOrganizationName] = React.useState("");
  const [domain, setDomain] = React.useState("");
  const [items, setItems] = React.useState<MenuItem[]>([]);
  const [tick, setTick] = React.useState(0);
  const [editing, setEditing] = React.useState<{item: MenuItem; isNew: boolean} | null>(null);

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
    MenuItemBackend.getMenuItems(organizationName).then((res: any) => {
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

  const domains = Array.from(new Set(items.map((i) => i.domain)));
  const shownDomains = domain ? [domain] : domains;
  const reload = () => setTick((t) => t + 1);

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
    const item = {...editing.item, code: editing.item.code.trim(), domain: editing.item.domain.trim()};
    const promise = editing.isNew ? MenuItemBackend.addMenuItem(item) : MenuItemBackend.updateMenuItem(item);
    act(promise, () => setEditing(null));
  };

  const editingItem = editing?.item;
  const isRegistered = !!editing && !editing.isNew && editing.item.source !== "Manual";
  const setField = (field: keyof MenuItem, value: string | number) => setEditing((e) => (e ? {...e, item: {...e.item, [field]: value}} : e));
  const parentOptions = [
    {value: "", label: i18next.t("menuItem:None (top level)")},
    ...items
      .filter((i) => editingItem && i.domain === editingItem.domain.trim() && i.code !== editingItem.code)
      .map((i) => ({value: i.code, label: i.name ? `${i.name} (${i.code})` : i.code, keywords: `${i.name} ${i.code}`})),
  ];

  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-wrap items-center gap-3">
        <h1 className="text-xl font-semibold">{i18next.t("menuItem:Menu resources")}</h1>
        {isGlobalAdmin ? (
          <SearchableSelect
            className="w-64"
            value={organizationName}
            onChange={(value) => {
              setOrganizationName(value);
              setDomain("");
            }}
            options={organizations}
            placeholder={i18next.t("loginTrust:Choose an organization")}
          />
        ) : (
          <span className="text-sm text-muted-foreground">{organizationName}</span>
        )}
        <SearchableSelect
          className="w-56"
          value={domain}
          onChange={setDomain}
          options={[{value: "", label: i18next.t("menuItem:All domains")}, ...domains.map((d) => ({value: d, label: d}))]}
          placeholder={i18next.t("menuItem:All domains")}
          allowUnknownValue={false}
        />
        <Button className="ml-auto" disabled={!organizationName} onClick={() => setEditing({item: emptyItem(organizationName, domain), isNew: true})}>
          {i18next.t("menuItem:Add menu code")}
        </Button>
      </div>
      <p className="text-sm text-muted-foreground">
        {i18next.t("menuItem:The codes here are offered when a permission's resource type is menu. A business system that registers its menus replaces only what it registered before, and skips a code that was added by hand. Of a registered code only the name can change here, and the next registration sets it back")}
      </p>

      {shownDomains.length === 0 ? (
        <Card>
          <CardContent className="py-10 text-center text-sm text-muted-foreground">
            {i18next.t("menuItem:No menu codes yet. Add one, or let a business system register its menus")}
          </CardContent>
        </Card>
      ) : shownDomains.map((d) => (
        <Card key={d}>
          <CardHeader>
            <CardTitle className="text-base">{d}</CardTitle>
            <CardDescription>{i18next.t("menuItem:Domain")}</CardDescription>
          </CardHeader>
          <CardContent>
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>{i18next.t("menuItem:Code")}</TableHead>
                  <TableHead>{i18next.t("general:Name")}</TableHead>
                  <TableHead>{i18next.t("menuItem:Source")}</TableHead>
                  <TableHead className="text-right">{i18next.t("general:Action")}</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {treeRows(items.filter((i) => i.domain === d)).map(({item, depth}) => (
                  <TableRow key={item.code}>
                    <TableCell className="font-mono" style={{paddingLeft: `${0.5 + depth * 1.5}rem`}}>{item.code}</TableCell>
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
                            title={i18next.t("menuItem:Delete the menu code {code}?").replace("{code}", item.code)}
                            description={i18next.t("menuItem:Permissions that use this code keep it, but it is no longer offered on the permission page")}
                            confirmText={i18next.t("general:Delete")}
                            onConfirm={() => act(MenuItemBackend.deleteMenuItem(item))}
                          >
                            {i18next.t("general:Delete")}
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
      ))}

      <Dialog open={!!editing} onOpenChange={(open) => !open && setEditing(null)}>
        <DialogContent className="sm:max-w-lg">
          <DialogHeader>
            <DialogTitle>{editing?.isNew ? i18next.t("menuItem:Add menu code") : i18next.t("menuItem:Edit menu code")}</DialogTitle>
            {isRegistered ? <DialogDescription>{i18next.t("menuItem:Registered by a business system, only the name can change, and the next registration sets it back")}</DialogDescription> : null}
          </DialogHeader>
          {editingItem ? (
            <div className="flex flex-col gap-4">
              <div className="flex flex-col gap-2">
                <Label htmlFor="menu-domain">{i18next.t("menuItem:Domain")}</Label>
                <Input id="menu-domain" value={editingItem.domain} disabled={!editing?.isNew} placeholder="credit-menu" onChange={(e) => setField("domain", e.target.value)} />
              </div>
              <div className="flex flex-col gap-2">
                <Label htmlFor="menu-code">{i18next.t("menuItem:Code")}</Label>
                <Input id="menu-code" value={editingItem.code} disabled={!editing?.isNew} placeholder="/credit/list" onChange={(e) => setField("code", e.target.value)} />
              </div>
              <div className="flex flex-col gap-2">
                <Label htmlFor="menu-name">{i18next.t("general:Name")}</Label>
                <Input id="menu-name" value={editingItem.name} onChange={(e) => setField("name", e.target.value)} />
              </div>
              <div className="flex flex-col gap-2">
                <Label>{i18next.t("menuItem:Parent")}</Label>
                <SearchableSelect value={editingItem.parentCode} onChange={(value) => setField("parentCode", value)} options={parentOptions} disabled={isRegistered} />
              </div>
              <div className="flex flex-col gap-2">
                <Label htmlFor="menu-sort">{i18next.t("menuItem:Order")}</Label>
                <Input id="menu-sort" type="number" value={editingItem.sort} disabled={isRegistered} onChange={(e) => setField("sort", Number(e.target.value) || 0)} />
              </div>
            </div>
          ) : null}
          <DialogFooter>
            <Button variant="outline" onClick={() => setEditing(null)}>{i18next.t("general:Cancel")}</Button>
            <Button disabled={!editingItem?.code.trim() || !editingItem?.domain.trim() || !editingItem?.name.trim()} onClick={save}>
              {editing?.isNew ? i18next.t("menuItem:Add menu code") : i18next.t("menuItem:Save changes")}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  );
}
