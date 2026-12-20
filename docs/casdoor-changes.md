# 对 Casdoor 的改动记录

`casdoor/` 目录通过 git subtree 从 https://github.com/casdoor/casdoor 导入（Apache-2.0）。
每次修改 `casdoor/` 下的文件，在此登记，便于合并上游更新时处理冲突。

| 日期 | 文件 | 改动 | 原因 |
|---|---|---|---|

## 授权协议注意事项（导入时核对）

`casdoor/` 并非全部是 Apache-2.0：
- `casdoor/ee/` 与 `casdoor/web/src/ee/` 适用 **Casdoor Enterprise License**（见 `casdoor/ee/LICENSE`），其余文件为 Apache-2.0。
- 没有 Casdoor 的 License Key 时，可以在生产环境运行完整构建，但**只能使用无需 License Key 的功能**；企业版功能只能用于开发、测试、评估。
- **禁止**删除、禁用、修改或绕过 License Key 检查；禁止删除或修改 ee/LICENSE 与版权声明。
- 本仓库保留 Casdoor 原样（含 ee/ 与其 LICENSE），属于协议允许的「未修改的整体再分发」。如需修改 `ee/` 下的代码，先评估协议再动手。
