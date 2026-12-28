# Ant Browser

> 面向多账号隔离、代理绑定与本地环境管理的桌面浏览器工具（Windows / Linux / macOS unsigned）。

[![Release](https://img.shields.io/github/v/release/black-ant/Ant-Browser?sort=semver)](https://github.com/black-ant/Ant-Browser/releases)
[![Platform](https://img.shields.io/badge/Platform-Windows%20%7C%20Linux%20%7C%20macOS-blue)](https://github.com/black-ant/Ant-Browser/releases)
[![License](https://img.shields.io/badge/License-PolyForm%20Noncommercial-lightgrey)](LICENSE)

当前版本：`1.9.13` · 2026-12-26

## 合作赞助

<table>
  <tr>
    <td width="50%" valign="top" style="padding: 14px 16px; border: 1px solid #e2e8f0; border-radius: 10px;">
      <a href="https://linux.do/"><strong>社区支持 · LinuxDo</strong></a><br>
      感谢 <a href="https://linux.do/">LinuxDo</a> 社区的支持与反馈，欢迎交流多账号环境与代理实践。
    </td>
    <td width="50%" valign="top" style="padding: 14px 16px; border: 1px solid #c7d2fe; background-color: #f5f3ff; border-radius: 10px;">
      <a href="https://proxylane.dev/go/ant-gh"><strong>住宅代理 · ProxyLane</strong></a><br>
      一个浏览器实例，一个干净的家庭 IP。98.7% 低风险 · 195 国覆盖 · 72h 稳定 · HTTP / SOCKS5。优惠码 <code>ANTBROWSER30</code> 享 <strong>7 折</strong>（每账号一次）：<a href="https://proxylane.dev/go/ant-gh">获取 →</a>
    </td>
  </tr>
</table>

Ant Browser 在一台桌面设备上为每个账号维护彼此隔离的浏览器实例，配合代理池、内核管理与快捷启动，适合跨境电商、社媒运营、本地代理测试以及需要统一管理浏览器环境的团队。配置与实例数据全部保存在本地，自主可控。

## 功能详解

### 实例管理（指纹浏览器）

- **隔离环境**：每个实例拥有独立的用户数据目录、浏览器指纹与代理出口；支持创建、编辑、克隆、启停、重启与删除。
- **快捷启动**：为每个实例分配打开码，`Ctrl + K` 按 Code、实例名、标签或关键字快速检索并启动。
- **窗口标识**：Windows 运行实例使用独立窗口图标与 1-10 / A-Z 角标，窗口标题同步显示运行码，多窗口不易混淆。
- **会话与迁移**：支持最近会话恢复配置；可将实例配置与完整用户数据目录打包为 ZIP 导出，并在新环境导入为新实例（导入时按代理名称匹配本地同名代理）。
- **后台静默启动**：Launch API 支持 `background: true`，窗口从创建起最小化、不闪现、不抢焦点，同时保持 CDP / Playwright 自动化可用。

### 代理池与连接栈

- **节点管理**：手动维护代理节点，支持批量导入与 Clash 配置导入；支持 HTTP / SOCKS5 两层链式代理的导入、编辑与预览。
- **虚拟分组**：把多个节点编为逻辑分组，支持 `sticky` / `round_robin` 选点策略；成员连续探测失败自动降级并切换到组内其他可用节点，定时复查恢复，运行中实例自动切到可用出口，并优先避开已被其他实例占用的成员。
- **测速与 IP 健康**：可配置测速目标与 IP 健康检测目标，查看延迟、出口 IP、地区、ASN、运营商与风险值；支持连接栈预热、真实连通性探测与异常节点处理。
- **故障切换与审计**：实例代理变更（故障切换成功 / 失败 / 拦截、重启失败、绑定自愈清理）落库持久化，可在代理池页「变更记录」查看。

### 内核与插件

- **内核管理**：维护多个 Chrome 内核版本并设置默认内核，支持应用内下载；指纹面板按当前内核能力提示支持情况。
- **插件管理**：保存插件安装包、安装记录与实例插件配置，实例启动时自动恢复已配置插件；支持安装、导入、启停、删除、实例限制与单实例插件配置，备份导入后自动修复插件路径。

### 自动化与接口

- **自动化脚本**：支持脚本导入、运行、目标实例选择、参数覆盖、超时控制与执行记录管理；demo 脚本库与本地运行时脚本分离。
- **Launch API**：提供实例增删改查、按 Code / selector 启动、runtime session / status / stop 与统一 CDP 入口，方便外部系统直接调用；随安装包附带 [API Skill](skills/ant-browser-api/SKILL.md)，并提供接口文档页面。

### 检索、书签与通知

- **标签与筛选**：按标签、关键字、状态、代理、内核、分组多维度筛选实例。
- **默认书签**：可维护 IP 检测等常用默认书签，支持设置启动时自动打开并同步到未运行实例。
- **通知中心**：按全部 / 未读 / 错误 / 警告筛选，支持批量已读、清空与跳转相关页面；检测到新版本时弹出更新公告。

### 备份、恢复与系统维护

- **多位置备份**：支持本地、OpenList、S3（含兼容服务）三种备份位置，可做全量备份或按实例选择性备份；支持远程历史扫描、下载与恢复，以及 OpenList 每日定时备份。
- **恢复安全**：备份包带清单校验、路径校验与解压限制；恢复采用合并方式，不清空现有数据，并按当前机器重新映射实例与外部内核路径。
- **凭据保护**：OpenList Token 与 S3 访问凭据仅保存在本地敏感配置 `backup.local.yaml`，界面默认脱敏。
- **更新与维护**：支持正式版 / 预览版更新通道、指定版本下载、断点续传与静默安装；支持系统设置重置、日志查看与设置代理的检查更新。

## 界面预览

**实例列表** — 统一查看与筛选实例，分配快捷打开码。

<img src="images/readme/002-实例列表.png" alt="实例列表" width="100%" />

**代理池配置** — 维护节点、查看延迟与 IP 健康、切换连接栈。

<img src="images/readme/003-设置代理池.png" alt="代理池配置" width="100%" />

**代理生效验证** — 启动实例后访问 IP 检测网站核对出口。

<img src="images/readme/004-自定义代理.png" alt="代理生效验证" width="100%" />

## 代理连接栈规则

`browser.default_connector_type` 只有两套连接栈，实例启动、代理测速、真实连通性、IP 健康、预热和代理下载都必须按当前连接栈执行，不得混用：

| 连接栈 | 负责协议 |
| --- | --- |
| `xray` | Xray + sing-box 组合栈：Xray 负责 vmess / vless / trojan / shadowsocks / 链式代理等，sing-box 负责 hysteria2 / tuic / anytls 等 |
| `mihomo` | 独立 Mihomo 栈：需要桥接的代理统一走 mihomo |

切换连接栈后需重新测速；不要把 sing-box 协议误判为「xray 不支持」。详细约束见 [proxy-connector-stacks.md](docs/proxy-connector-stacks.md)。

## 快速开始

1. 前往 [Releases](https://github.com/black-ant/Ant-Browser/releases) 下载对应平台安装包（Windows / Linux / macOS unsigned）。
2. 安装或解压后启动，进入 `指纹浏览器 > 内核管理`，优先使用应用内下载准备 Chrome 内核（手动准备时目录下需有 `chrome.exe`）。
3. 在 `代理池配置` 导入或新增代理节点，在 `实例列表 > 新建配置` 绑定内核与代理并启动。
4. 启动后访问 IP 检测网站，核对出口 IP、地区、ASN 与风险值。

> 代理运行时（`xray` / `sing-box`）已随仓库与安装包提供，无需单独下载。

## 常用操作

| 目标 | 入口 |
| --- | --- |
| 新建 / 启动实例 | `实例列表 > 新建配置` |
| 快速打开实例 | `Ctrl + K`（按 Code、名称、标签检索） |
| 维护代理、测速与 IP 健康 | `代理池配置` |
| 管理内核 / 插件 | `内核管理` / `插件包管理` |
| 自动化脚本与接口文档 | `自动化脚本` / `文档中心` |
| 备份与恢复 / 设置重置 | `系统维护` |

## 常见问题

- **实例启动了但代理没生效？** 先确认节点本身可用、实例已正确绑定代理，且 `default_connector_type` 与本地客户端一致（两套栈不自动混用，切换后需重新测速）。
- **「只展示可用」数量比本地客户端少？** 通常是连接栈不一致导致，切换后重新测速即可。
- **找不到目标实例？** 用 `实例列表` 筛选，或 `Ctrl + K` 按 Code / 名称快速启动。
- **备份凭据会写进 `config.yaml` 吗？** 不会，OpenList Token 与 S3 凭据只保存在本地 `backup.local.yaml`。

## 更多文档

- [更新日志](CHANGELOG.md) · [历史版本说明](docs/changelogs/)
- 开发与打包：[Windows](bat/README.md) · [Linux](publish/linux/README.md) · [macOS](publish/mac/README.md)
- [公共发布快照](tools/public-release/README.md) · [代理协议与连接栈审计](docs/audits/vpn-protocol-audit-report.md)

欢迎通过 [Issues](https://github.com/black-ant/Ant-Browser/issues) 和 Pull Request 反馈与贡献。

## Star History

<a href="https://www.star-history.com/?repos=black-ant%2Fant-browser&type=date&legend=top-left">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/chart?repos=black-ant/ant-browser&type=date&theme=dark&legend=top-left" />
    <source media="(prefers-color-scheme: light)" srcset="https://api.star-history.com/chart?repos=black-ant/ant-browser&type=date&legend=top-left" />
    <img alt="Star History Chart" src="https://api.star-history.com/chart?repos=black-ant/ant-browser&type=date&legend=top-left" />
  </picture>
</a>

## License

本项目源代码使用 [PolyForm Noncommercial License 1.0.0](LICENSE)，仅授予非商业用途；第三方依赖与运行时文件按各自许可证执行。
