# Ant Browser

> 面向多账号隔离、代理绑定与本地环境管理的桌面浏览器工具（Windows / Linux / macOS unsigned）。

[![Release](https://img.shields.io/github/v/release/black-ant/Ant-Browser?sort=semver)](https://github.com/black-ant/Ant-Browser/releases)
[![Platform](https://img.shields.io/badge/Platform-Windows%20%7C%20Linux%20%7C%20macOS-blue)](https://github.com/black-ant/Ant-Browser/releases)
[![Version](https://img.shields.io/badge/version-1.9.13-1e293b)](CHANGELOG.md)
[![License](https://img.shields.io/badge/License-PolyForm%20Noncommercial-lightgrey)](LICENSE)

## 合作赞助

<div style="padding: 12px 16px; border: 1px solid #e2e8f0; border-radius: 10px; color: #1e293b; margin-bottom: 10px;">
  <a href="https://linux.do/"><strong>社区支持 · LinuxDo</strong></a><br>
  感谢 <a href="https://linux.do/">LinuxDo</a> 社区的支持与反馈。
</div>
<div style="padding: 12px 16px; border: 1px solid #c7d2fe; background-color: #f5f3ff; border-radius: 10px; color: #1e293b;">
  <a href="https://proxylane.dev/go/ant-gh"><strong>住宅代理 · ProxyLane</strong></a><br>
  一个浏览器实例，一个干净的家庭 IP。98.7% 低风险 · 195 国覆盖 · 72h 稳定 · HTTP / SOCKS5。优惠码 <code>ANTBROWSER30</code> 享 <strong>7 折</strong>（每账号一次）：<a href="https://proxylane.dev/go/ant-gh">获取 →</a>
</div>

Ant Browser 在一台桌面设备上为每个账号维护彼此隔离的浏览器实例，配合代理池、内核管理与快捷启动，适合跨境电商、社媒运营、本地代理测试以及需要统一管理浏览器环境的团队。配置与实例数据全部保存在本地，自主可控。

## 功能一览

| 模块 | 功能 | 核心能力 |
| --- | --- | --- |
| **实例管理** | 隔离环境 | 独立数据目录、指纹、代理出口；增删改查、克隆、启停 |
| | 快捷启动 | 打开码 + `Ctrl + K` 按 Code / 名称 / 标签检索启动 |
| | 窗口标识 | 独立图标与 1-10 / A-Z 角标，标题显示运行码 |
| | 会话与迁移 | 会话恢复；ZIP 导出 / 导入完整实例与用户数据 |
| | 后台静默启动 | `background: true`，最小化无闪现，保持 CDP / Playwright |
| **代理池** | 节点管理 | 手动 / 批量 / Clash 导入；HTTP / SOCKS5 链式代理 |
| | 虚拟分组 | `sticky` / `round_robin`；失败自动降级切换、复查恢复 |
| | 测速与 IP 健康 | 延迟、出口 IP、地区、ASN、风险值；预热与连通性探测 |
| | 故障切换审计 | 代理变更落库，页面「变更记录」可查 |
| **内核与插件** | 内核管理 | 多版本 Chrome、默认内核、应用内下载、能力提示 |
| | 插件管理 | 安装 / 导入 / 启停 / 删除、实例限制、启动自动恢复 |
| **自动化与接口** | 自动化脚本 | 导入 / 运行 / 参数覆盖 / 超时 / 执行记录 |
| | Launch API | 实例 CRUD、按 Code / selector 启动、CDP 入口、[API Skill](skills/ant-browser-api/SKILL.md) |
| **检索与通知** | 标签筛选 | 按标签 / 关键字 / 状态 / 代理 / 内核 / 分组筛选 |
| | 默认书签 | 常用书签启动自动打开，可同步到未运行实例 |
| | 通知中心 | 分类筛选、批量已读、更新公告 |
| **备份与维护** | 多位置备份 | 本地 / OpenList / S3；全量或按实例；远程历史与定时备份 |
| | 恢复安全 | 清单与路径校验、合并恢复、凭据仅存 `backup.local.yaml` |
| | 更新与维护 | 正式 / 预览通道、断点续传、静默安装、设置重置、日志 |

## 界面预览

**实例列表** — 统一查看与筛选实例，分配快捷打开码。

<img src="images/readme/002-实例列表.png" alt="实例列表" width="100%" style="border: 1px solid #e2e8f0; border-radius: 8px;" />

**代理池配置** — 维护节点、查看延迟与 IP 健康、切换连接栈。

<img src="images/readme/003-设置代理池.png" alt="代理池配置" width="100%" style="border: 1px solid #e2e8f0; border-radius: 8px;" />

**代理生效验证** — 启动实例后访问 IP 检测网站核对出口。

<img src="images/readme/004-自定义代理.png" alt="代理生效验证" width="100%" style="border: 1px solid #e2e8f0; border-radius: 8px;" />

## 快速开始

1. 前往 [Releases](https://github.com/black-ant/Ant-Browser/releases) 下载对应平台安装包（Windows / Linux / macOS unsigned）。
2. 安装或解压后启动，进入 `指纹浏览器 > 内核管理`，优先使用应用内下载准备 Chrome 内核（手动准备时目录下需有 `chrome.exe`）。
3. 在 `代理池配置` 导入或新增代理节点，在 `实例列表 > 新建配置` 绑定内核与代理并启动。
4. 启动后访问 IP 检测网站，核对出口 IP、地区、ASN 与风险值。

> 代理运行时（`xray` / `sing-box`）已随仓库与安装包提供，无需单独下载。

## 更多文档

- [更新日志](CHANGELOG.md) · [历史版本说明](docs/changelogs/)
- 开发与打包：[Windows](bat/README.md) · [Linux](publish/linux/README.md) · [macOS](publish/mac/README.md)
- [公共发布快照](tools/public-release/README.md) · [代理协议与连接栈审计](docs/audits/vpn-protocol-audit-report.md)

## 贡献

欢迎通过 [Issues](https://github.com/black-ant/Ant-Browser/issues) 和 Pull Request 反馈与贡献。

## Star History

<p align="center">
  <a href="https://www.star-history.com/?repos=black-ant%2Fant-browser&type=date&legend=top-left">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="https://api.star-history.com/chart?repos=black-ant/ant-browser&type=date&theme=dark&legend=top-left" />
      <source media="(prefers-color-scheme: light)" srcset="https://api.star-history.com/chart?repos=black-ant/ant-browser&type=date&legend=top-left" />
      <img alt="Star History Chart" src="https://api.star-history.com/chart?repos=black-ant/ant-browser&type=date&legend=top-left" />
    </picture>
  </a>
</p>

## License

本项目源代码使用 [PolyForm Noncommercial License 1.0.0](LICENSE)，仅授予非商业用途；第三方依赖与运行时文件按各自许可证执行。
