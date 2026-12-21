import * as React from "react";
import i18next from "i18next";
import dayjs from "dayjs";
import {useParams} from "react-router-dom";
import {EditionNotice, useFeatureMissing} from "@/components/common/EditionNotice";
import {SearchableSelect} from "@/components/common/SearchableSelect";
import {EditableTable} from "@/components/crud/EditableTable";
import {Input} from "@/components/ui/input";
import {Button} from "@/components/ui/button";
import {SimpleEditPage, type EditField} from "@/components/crud/SimpleEditPage";
import {useAccount} from "@/hooks/use-account";
import {
  useApplicationOptions,
  useGroupOptions,
  useOrganizationOptions,
  useRoleOptions,
  useSharedUserOptions,
} from "@/hooks/use-options";
import * as AdapterBackend from "@/backend/AdapterBackend";
import * as AgentBackend from "@/backend/AgentBackend";
import * as MenuItemBackend from "@/backend/MenuItemBackend";
import * as ApiItemBackend from "@/backend/ApiItemBackend";
import * as ModelBackend from "@/backend/ModelBackend";
import * as PermissionBackend from "@/backend/PermissionBackend";
import * as ServerBackend from "@/backend/ServerBackend";
import {
  enumOptions,
  PERMISSION_ACTIONS,
  PERMISSION_API_ACTIONS,
  PERMISSION_CONDITION_OPERATORS,
  PERMISSION_EFFECTS,
  PERMISSION_MCP_ACTIONS,
  PERMISSION_RESOURCE_TYPES,
  PERMISSION_STATES,
} from "@/lib/enum-labels";
import * as Setting from "@/lib/setting";


/** a permission can be granted for a while: it is disabled and its policies removed when it expires */
const EXPIRE_PRESETS = [
  {hours: 1, labelKey: "permission:1 hour"},
  {hours: 24, labelKey: "invitation:1 day"},
  {hours: 24 * 7, labelKey: "invitation:7 days"},
  {hours: 24 * 30, labelKey: "invitation:30 days"},
];

export default function PermissionEditPage() {
  const {organizationName = "", permissionName = ""} = useParams();
  const {account} = useAccount();
  const abacMissing = useFeatureMissing("abac");
  const organizations = useOrganizationOptions();
  const users = useSharedUserOptions(organizationName);
  const groups = useGroupOptions(organizationName);
  const roles = useRoleOptions(organizationName);
  const applications = useApplicationOptions(organizationName);
  // the backend resolves both through GetModel()/GetAdapter(), which take "owner/name"
  const [models, setModels] = React.useState<any[]>([]);
  const [adapters, setAdapters] = React.useState<any[]>([]);
  const [servers, setServers] = React.useState<any[]>([]);
  const [agents, setAgents] = React.useState<any[]>([]);
  const [menuItems, setMenuItems] = React.useState<any[]>([]);
  const [apiItems, setApiItems] = React.useState<any[]>([]);

  React.useEffect(() => {
    if (!organizationName) {
      return;
    }
    ModelBackend.getModels(organizationName, 1, 1000).then((res: any) => {
      if (res.status === "ok") {
        setModels(res.data ?? []);
      }
    });
    AdapterBackend.getAdapters(organizationName, 1, 1000).then((res: any) => {
      if (res.status === "ok") {
        setAdapters(res.data ?? []);
      }
    });
    ServerBackend.getServers(organizationName, 1, 1000).then((res: any) => {
      if (res.status === "ok") {
        setServers(res.data ?? []);
      }
    });
    AgentBackend.getAgents(organizationName, 1, 1000).then((res: any) => {
      if (res.status === "ok") {
        setAgents(res.data ?? []);
      }
    });
    MenuItemBackend.getMenuItems(organizationName).then((res: any) => {
      if (res.status === "ok") {
        setMenuItems(res.data ?? []);
      }
    });
    ApiItemBackend.getApiItems(organizationName).then((res: any) => {
      if (res.status === "ok") {
        setApiItems(res.data ?? []);
      }
    });
  }, [organizationName]);

  /** "<server>/<tool>" of the MCP servers of the organization, with "*" for all tools of a server */
  const mcpToolOptions = () => {
    const options = [{value: "*", label: i18next.t("general:All")}];
    for (const server of servers) {
      options.push({value: `${server.name}/*`, label: `${server.name}/*`});
      for (const tool of server.tools ?? []) {
        options.push({value: `${server.name}/${tool.name}`, label: `${server.name}/${tool.name}`});
      }
    }
    return options;
  };
  const isMcpTool = (ctx: any) => ctx.record.resourceType === "MCP tool";
  const isMenu = (ctx: any) => ctx.record.resourceType === "Menu";
  const isEndpoint = (ctx: any) => ctx.record.resourceType === "Endpoint";

  /** go-plat-auth: the APIs of the domains of the permission; the path is the resource and the method the action */
  const endpointItems = (ctx: any) => {
    const domains: string[] = ctx.record.domains ?? [];
    return apiItems.filter((item) => domains.length === 0 || domains.includes(item.domain));
  };
  const endpointOptions = (ctx: any) => {
    const byPath = new Map<string, any[]>();
    for (const item of endpointItems(ctx)) {
      byPath.set(item.path, [...(byPath.get(item.path) ?? []), item]);
    }
    const options: {value: string; label: string; keywords?: string}[] = [{value: "*", label: i18next.t("general:All")}];
    for (const [path, items] of byPath) {
      const modules = Array.from(new Set(items.map((item) => item.module))).join("、");
      const names = Array.from(new Set(items.map((item) => item.name).filter(Boolean))).join("、");
      const methods = items.map((item) => item.method).join(",");
      const label = names ? `${modules} / ${names} (${methods} ${path})` : `${modules} / ${methods} ${path}`;
      options.push({value: path, label, keywords: label});
    }
    // paths the permission already has but no system registers any more stay visible, so that they can be removed
    for (const path of ctx.record.resources ?? []) {
      if (!byPath.has(path) && path !== "*") {
        byPath.set(path, []);
        options.push({value: path, label: `${path} (${i18next.t("permission:Not registered")})`});
      }
    }
    return options;
  };
  /** the methods of the chosen APIs, or of all the APIs of the domains when none or "*" is chosen */
  const endpointActionOptions = (ctx: any) => {
    const resources: string[] = ctx.record.resources ?? [];
    const items = endpointItems(ctx).filter((item) => resources.length === 0 || resources.includes("*") || resources.includes(item.path));
    const methods = new Set<string>(items.map((item) => item.method));
    for (const action of ctx.record.actions ?? []) {
      if (action !== "*") {
        methods.add(action);
      }
    }
    return [{value: "*", label: i18next.t("general:All")}, ...Array.from(methods).sort().map((method) => ({value: method, label: method}))];
  };

  /** go-plat-auth: the menu codes registered for the domains of the permission, labelled with their path in the menu tree */
  const menuOptions = (ctx: any) => {
    const domains: string[] = ctx.record.domains ?? [];
    const items = menuItems.filter((item) => domains.length === 0 || domains.includes(item.domain));
    const byCode = new Map<string, any>();
    for (const item of items) {
      byCode.set(`${item.domain}/${item.code}`, item);
    }
    const pathOf = (item: any) => {
      const names = [item.name || item.code];
      let parent = byCode.get(`${item.domain}/${item.parentCode}`);
      for (let depth = 0; parent && depth < 20; depth++) {
        names.unshift(parent.name || parent.code);
        parent = byCode.get(`${parent.domain}/${parent.parentCode}`);
      }
      return names.join(" / ");
    };
    const showDomain = new Set(items.map((item) => item.domain)).size > 1;
    // keywords: the menu names are searchable, not only the codes
    const options: {value: string; label: string; keywords?: string}[] = [{value: "*", label: i18next.t("general:All")}];
    const seen = new Set<string>(["*"]);
    for (const item of items) {
      if (seen.has(item.code)) {
        continue;
      }
      seen.add(item.code);
      const label = `${showDomain ? `[${item.domain}] ` : ""}${pathOf(item)} (${item.code})`;
      options.push({value: item.code, label, keywords: label});
    }
    // codes the permission already has but no business system registers any more stay visible, so that they can be removed
    for (const code of ctx.record.resources ?? []) {
      if (!seen.has(code)) {
        seen.add(code);
        options.push({value: code, label: `${code} (${i18next.t("permission:Not registered")})`});
      }
    }
    return options;
  };

  const toIdOptions = (items: any[]) =>
    items.map((item) => ({value: `${item.owner}/${item.name}`, label: `${item.owner}/${item.name}`}));

  /** the Casbin model decides whether roles and domains mean anything for this permission */
  const modelTextOf = (modelId: string) =>
    models.find((item) => `${item.owner}/${item.name}` === modelId)?.modelText ?? "";
  const hasRoleDefinition = (modelId: string) => modelTextOf(modelId).includes("role_definition");
  const hasDomainDefinition = (modelId: string) => {
    const match = modelTextOf(modelId).match(/request_definition\s*\]\s*r\s*=\s*([^\r\n]+)/);
    return match ? match[1].split(",").map((token: string) => token.trim()).includes("dom") : false;
  };

  // go-plat-auth：只用「角色 + 域 + 自定义资源/动作」授权，隐藏用不到的字段（隐藏后已有值保存时原样保留）
  const hiddenFields = new Set(["groups", "adapter", "submitter", "approver", "approveTime", "state"]);

  const allFields: EditField[] = [
    {
      type: "select",
      name: "owner",
      labelKey: "general:Organization",
      options: () => organizations,
      disabled: () => !Setting.isAdminUser(account),
    },
    {type: "text", name: "name", labelKey: "general:Name", required: true},
    {type: "text", name: "displayName", labelKey: "general:Display name"},
    {type: "text", name: "description", labelKey: "general:Description"},
    {type: "multiselect", name: "users", labelKey: "role:Sub users", options: () => users},
    {type: "multiselect", name: "groups", labelKey: "role:Sub groups", options: () => groups},
    {
      type: "multiselect",
      name: "roles",
      labelKey: "role:Sub roles",
      options: () => roles,
      disabled: (ctx) => !hasRoleDefinition(ctx.record.model),
    },
    {
      type: "multiselect",
      name: "agents",
      labelKey: "general:Agents",
      when: isMcpTool,
      options: () => [
        {value: "*", label: i18next.t("general:All")},
        ...agents.map((agent) => ({value: `${agent.owner}/${agent.name}`, label: agent.displayName ? `${agent.displayName} (${agent.owner}/${agent.name})` : `${agent.owner}/${agent.name}`})),
      ],
    },
    {
      type: "tags",
      name: "domains",
      labelKey: "role:Sub domains",
      disabled: (ctx) => !hasDomainDefinition(ctx.record.model),
    },
    {type: "select", name: "model", labelKey: "general:Model", options: () => toIdOptions(models)},
    {type: "select", name: "adapter", labelKey: "general:Adapter", options: () => toIdOptions(adapters)},
    {
      type: "select",
      name: "resourceType",
      labelKey: "permission:Resource type",
      options: () => enumOptions(PERMISSION_RESOURCE_TYPES),
    },
    {
      type: "multiselect",
      name: "resources",
      labelKey: "general:Resources",
      // antd only lets a "Custom" permission invent its own resource names
      creatable: (ctx) => ctx.record.resourceType === "Custom" || isMcpTool(ctx),
      // an API permission is scoped to backend paths, an MCP tool one to the tools of the MCP servers; everything else to applications
      options: (ctx) =>
        ctx.record.resourceType === "API"
          ? Setting.getApiPaths().map((path: string) => ({value: path, label: path}))
          : isMcpTool(ctx) ? mcpToolOptions() : isMenu(ctx) ? menuOptions(ctx) : isEndpoint(ctx) ? endpointOptions(ctx) : [{value: "*", label: i18next.t("general:All")}, ...applications],
    },
    {
      type: "multiselect",
      name: "actions",
      labelKey: "permission:Actions",
      creatable: (ctx) => ctx.record.resourceType === "Custom",
      options: (ctx) =>
        isMenu(ctx)
          ? [{value: "view", label: i18next.t("permission:View")}, {value: "*", label: i18next.t("general:All")}]
          : isEndpoint(ctx)
            ? endpointActionOptions(ctx)
            : enumOptions(ctx.record.resourceType === "API" ? PERMISSION_API_ACTIONS : isMcpTool(ctx) ? PERMISSION_MCP_ACTIONS : PERMISSION_ACTIONS),
    },
    {
      type: "custom",
      name: "conditions",
      labelKey: "permission:Argument conditions",
      block: true,
      when: isMcpTool,
      render: (ctx, update) => (
        <div className="space-y-2">
          <EditableTable
            rows={ctx.record.conditions ?? []}
            onChange={(rows) => update("conditions", rows)}
            newRow={() => ({argument: "", operator: "Equals", value: ""})}
            reorderable={false}
            columns={[
              {
                key: "argument",
                title: i18next.t("permission:Argument"),
                width: 220,
                render: (row: any, _index, patch) => <Input placeholder="factory" value={row.argument ?? ""} onChange={(e) => patch({argument: e.target.value})} />,
              },
              {
                key: "operator",
                title: i18next.t("rule:Operator"),
                width: 170,
                render: (row: any, _index, patch) => (
                  <SearchableSelect value={row.operator ?? "Equals"} onChange={(value) => patch({operator: value})} options={enumOptions(PERMISSION_CONDITION_OPERATORS)} />
                ),
              },
              {
                key: "value",
                title: i18next.t("webhook:Value"),
                render: (row: any, _index, patch) => <Input placeholder="${user.groupNames}" value={row.value ?? ""} onChange={(e) => patch({value: e.target.value})} />,
              },
            ]}
          />
          <p className="text-xs text-muted-foreground">
            {i18next.t("permission:The permission applies only to the calls whose arguments pass every condition. The argument is a dotted path in the tool arguments, and the value a comma-separated list that may use ${user.name}, ${user.owner}, ${user.groups}, ${user.groupNames}, ${user.affiliation} or ${user.properties.<key>} of the calling user")}
          </p>
          {abacMissing && (ctx.record.conditions ?? []).length > 0 ? (
            <EditionNotice message={i18next.t("permission:Argument conditions need a commercial or enterprise edition license")} />
          ) : null}
        </div>
      ),
    },
    {
      type: "select",
      name: "effect",
      labelKey: "permission:Effect",
      options: () => enumOptions(PERMISSION_EFFECTS),
    },
    {type: "switch", name: "isEnabled", labelKey: "general:Is enabled"},
    {type: "text", name: "submitter", labelKey: "permission:Submitter", disabled: () => true},
    {type: "text", name: "approver", labelKey: "permission:Approver", disabled: () => true},
    {type: "text", name: "approveTime", labelKey: "permission:Approve time", disabled: () => true},
    {
      type: "custom",
      name: "expireTime",
      labelKey: "general:Expire time",
      render: (ctx, update) => (
        <div className="flex flex-wrap items-center gap-2">
          <Input
            type="datetime-local"
            className="w-auto"
            value={ctx.record.expireTime ? dayjs(ctx.record.expireTime).format("YYYY-MM-DDTHH:mm") : ""}
            onChange={(e) => update("expireTime", e.target.value ? dayjs(e.target.value).format() : "")}
          />
          {EXPIRE_PRESETS.map(({hours, labelKey}) => (
            <Button key={hours} type="button" variant="outline" onClick={() => update("expireTime", dayjs().add(hours, "hour").format())}>
              {i18next.t(labelKey)}
            </Button>
          ))}
          <Button type="button" variant="outline" onClick={() => update("expireTime", "")}>
            {i18next.t("invitation:Never")}
          </Button>
        </div>
      ),
    },
    {
      type: "select",
      name: "state",
      labelKey: "general:State",
      options: () => enumOptions(PERMISSION_STATES),
      disabled: () => !Setting.isLocalAdminUser(account),
    },
  ];
  const fields = allFields.filter((field) => !hiddenFields.has(field.name));

  return (
    <SimpleEditPage
      beforeSave={(permission) => {
        // the same checks the antd page runs before it POSTs
        if (permission.resourceType === "MCP tool") {
          if (["users", "groups", "roles", "agents"].every((key) => (permission[key]?.length ?? 0) === 0)) {
            Setting.showMessage("error", i18next.t("permission:Choose the users, groups, roles or agents that the permission is for"));
            return null;
          }
        } else if ((permission.users?.length ?? 0) === 0 && (permission.roles?.length ?? 0) === 0) {
          Setting.showMessage("error", i18next.t("general:The users and roles cannot be empty at the same time"));
          return null;
        }
        if ((permission.resources?.length ?? 0) === 0) {
          Setting.showMessage("error", i18next.t("general:The resources cannot be empty"));
          return null;
        }
        if ((permission.actions?.length ?? 0) === 0) {
          Setting.showMessage("error", i18next.t("general:The actions cannot be empty"));
          return null;
        }
        if (!Setting.isLocalAdminUser(account) && permission.submitter !== account?.name) {
          Setting.showMessage("error", i18next.t("general:A normal user can only modify the permission submitted by itself"));
          return null;
        }
        return permission;
      }}
      titleKey="permission:Edit Permission"
      backTo="/permissions"
      deps={[organizationName, permissionName]}
      fields={fields}
      fetch={() => PermissionBackend.getPermission(organizationName, permissionName)}
      add={(record) => PermissionBackend.addPermission(record)}
      update={(record) => PermissionBackend.updatePermission(organizationName, permissionName, record)}
      editUrl={(record) => `/permissions/${record.owner}/${record.name}`}
    />
  );
}
