# Ant Browser

> 面向多账号隔离、代理绑定与本地环境管理的桌面浏览器工具（Windows / Linux / macOS unsigned）。

[![Release](https://img.shields.io/github/v/release/black-ant/Ant-Browser?sort=semver)](https://github.com/black-ant/Ant-Browser/releases)
[![Platform](https://img.shields.io/badge/Platform-Windows%20%7C%20Linux%20%7C%20macOS-blue)](https://github.com/black-ant/Ant-Browser/releases)
[![Version](https://img.shields.io/badge/version-1.9.13-1e293b)](CHANGELOG.md)
[![License](https://img.shields.io/badge/License-PolyForm%20Noncommercial-lightgrey)](LICENSE)

## 合作赞助

| 合作商 | 特点描述 |
| --- | --- |
| [LinuxDo](https://linux.do/) | 社区支持：多账号环境与代理实践交流，感谢社区的支持与反馈 |
| [ProxyLane 住宅代理](https://proxylane.dev/go/ant-gh) | 一个浏览器实例，一个干净的家庭 IP；98.7% 低风险 · 195 国覆盖 · 72h 稳定 · HTTP / SOCKS5；优惠码 `ANTBROWSER30` 享 7 折（每账号一次），[获取 →](https://proxylane.dev/go/ant-gh) |

Ant Browser 在一台桌面设备上为每个账号维护彼此隔离的浏览器实例，配合代理池、内核管理与快捷启动，适合跨境电商、社媒运营、本地代理测试以及需要统一管理浏览器环境的团队。配置与实例数据全部保存在本地，自主可控。

## 核心功能

<div style="display:flex; flex-wrap:wrap; gap:12px;">
  <div style="flex:1 1 320px; padding:14px 16px; border:1px solid rgba(128,128,128,0.35); border-radius:10px;">
    <div style="font-weight:600; font-size:15px; margin-bottom:4px;">🖥️ 实例管理</div>
    <div style="opacity:0.75; font-size:13px; margin-bottom:10px;">一账号一环境，隔离不串号</div>
    <ul style="margin:0; padding-left:18px; font-size:13px;">
      <li>独立数据目录、浏览器指纹与代理出口</li>
      <li>创建 / 编辑 / 克隆 / 启停，<code>Ctrl + K</code> 快捷启动</li>
      <li>窗口角标、会话恢复、ZIP 迁移、后台静默启动</li>
    </ul>
  </div>
  <div style="flex:1 1 320px; padding:14px 16px; border:1px solid rgba(128,128,128,0.35); border-radius:10px;">
    <div style="font-weight:600; font-size:15px; margin-bottom:4px;">🌐 代理池</div>
    <div style="opacity:0.75; font-size:13px; margin-bottom:10px;">统一维护节点，出口健康可控</div>
    <ul style="margin:0; padding-left:18px; font-size:13px;">
      <li>手动 / 批量 / Clash 导入，HTTP / SOCKS5 链式代理</li>
      <li>虚拟分组、<code>sticky</code> / <code>round_robin</code>，自动故障切换与恢复</li>
      <li>测速、IP 健康、预热与「变更记录」审计</li>
    </ul>
  </div>
  <div style="flex:1 1 320px; padding:14px 16px; border:1px solid rgba(128,128,128,0.35); border-radius:10px;">
    <div style="font-weight:600; font-size:15px; margin-bottom:4px;">🧩 内核与插件</div>
    <div style="opacity:0.75; font-size:13px; margin-bottom:10px;">内核版本与扩展统一管理</div>
    <ul style="margin:0; padding-left:18px; font-size:13px;">
      <li>多版本 Chrome 内核、默认内核、应用内下载</li>
      <li>插件安装 / 导入 / 启停 / 删除、实例限制</li>
      <li>启动自动恢复，备份导入后自动修复插件路径</li>
    </ul>
  </div>
  <div style="flex:1 1 320px; padding:14px 16px; border:1px solid rgba(128,128,128,0.35); border-radius:10px;">
    <div style="font-weight:600; font-size:15px; margin-bottom:4px;">⚙️ 自动化与接口</div>
    <div style="opacity:0.75; font-size:13px; margin-bottom:10px;">脚本编排与外部系统集成</div>
    <ul style="margin:0; padding-left:18px; font-size:13px;">
      <li>脚本导入 / 运行 / 参数覆盖 / 超时 / 执行记录</li>
      <li>Launch API：实例 CRUD、Code / selector 启动、CDP 入口</li>
      <li>随包附带 <a href="skills/ant-browser-api/SKILL.md">API Skill</a></li>
    </ul>
  </div>
  <div style="flex:1 1 320px; padding:14px 16px; border:1px solid rgba(128,128,128,0.35); border-radius:10px;">
    <div style="font-weight:600; font-size:15px; margin-bottom:4px;">🔍 检索与通知</div>
    <div style="opacity:0.75; font-size:13px; margin-bottom:10px;">多实例快速定位与状态感知</div>
    <ul style="margin:0; padding-left:18px; font-size:13px;">
      <li>标签 / 关键字 / 状态 / 代理 / 内核 / 分组多维筛选</li>
      <li>默认书签启动自动打开，可同步到未运行实例</li>
      <li>通知中心分类筛选、批量已读、更新公告</li>
    </ul>
  </div>
  <div style="flex:1 1 320px; padding:14px 16px; border:1px solid rgba(128,128,128,0.35); border-radius:10px;">
    <div style="font-weight:600; font-size:15px; margin-bottom:4px;">💾 备份与维护</div>
    <div style="opacity:0.75; font-size:13px; margin-bottom:10px;">数据安全与自动更新</div>
    <ul style="margin:0; padding-left:18px; font-size:13px;">
      <li>本地 / OpenList / S3，全量或按实例、每日定时备份</li>
      <li>清单与路径校验、合并恢复、凭据仅存 <code>backup.local.yaml</code></li>
      <li>正式 / 预览更新通道、断点续传、静默安装、设置重置</li>
    </ul>
  </div>
</div>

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
