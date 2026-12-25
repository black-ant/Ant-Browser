# 内核

一种内核对应一份描述文件 `kernel.json`，写明程序在哪、版本怎么识别、指纹参数怎么转换。主程序按描述文件和检测结果工作，不判断具体是哪种内核。

## 内置内核

| id | 说明 |
| --- | --- |
| `fingerprint_chromium` | 默认内核，指纹参数按内置的能力表处理 |
| `cloak` | [CloakBrowser](https://github.com/CloakHQ/CloakBrowser)。需要 license 时，在内核的「环境变量」里填 `CLOAKBROWSER_LICENSE_KEY=...` |
| `clearcote` | [Clearcote](https://github.com/clearcotelabs/clearcote-browser) |
| `chromium` | 未改版的 Chromium、Chrome、Edge、Brave。不能改指纹，网站看到的是本机真实指纹 |

描述文件在 [backend/internal/kernel/builtin](../backend/internal/kernel/builtin)。

## 能力检测

新增、导入或下载内核后，程序会用临时用户目录在后台无窗口启动它，检测能不能接管、读写 Cookie、加载插件，指纹种子是否生效等。结果按版本保存在 `data/kernels/capabilities.json`，内核升级后会重新检测，也可以在「内核管理」里手动检测。

已确认不支持的功能会提前回退。例如 Cloak 146 不能在运行中加载插件，而静默启动依赖这个能力，所以会直接改用普通启动。

## 添加内核

新建 `data/kernels/<目录名>/kernel.json`，重启程序后就能在「内核管理」里选到：

```json
{
  "id": "thorium",
  "name": "Thorium",
  "description": "显示在内核类型下面的说明",
  "executable": { "linux": ["thorium"], "windows": ["thorium.exe"] },
  "detect": { "dirName": "^thorium" },
  "version": { "command": true },
  "fingerprint": { "mode": "none" }
}
```

| 字段 | 说明 |
| --- | --- |
| `id`、`name` | 必填。`id` 会存进数据库，定下来就不要改 |
| `aliases` | `id` 的其他写法 |
| `description`、`homepage` | 说明和项目主页 |
| `executable` | 必填，按 `windows`、`linux`、`darwin` 列出程序名，可以带子路径 |
| `detect.dirName` | 目录名或子目录名符合这个正则时，自动识别为该内核。不填时使用 `version.dirName` |
| `version.dirName` | 从目录名取版本号的正则，第一个分组是版本号。有多个符合的子目录时使用版本最高的 |
| `version.manifest` | 为 `true` 时读取 `manifest.json` 或 `<版本>.manifest` |
| `version.command` | 为 `true` 时运行 `--version`，Windows 上不使用 |
| `env`、`envExample` | 允许设置的环境变量前缀（以下划线结尾）和界面上的示例 |
| `fingerprint.mode` | `rules`：按 `args` 处理；`none`：不能改指纹 |
| `fingerprint.seed` | 自动生成种子的范围，例如 `{"min": 10000, "max": 99999}` |
| `fingerprint.args` | 参数规则，见下 |
| `fingerprint.expect` | 指纹检测页的期望值取自哪些参数 |
| `notes` | 显示在「内核能力表」里的提示 |
| `protocol`、`adapter` | 用于非 Chromium 内核，见下 |

字段写错时该内核不会加载，原因记录在日志里。

### 参数规则

实例里保存的是与 fingerprint-chromium 相同的写法，启动时按规则转换。没有写规则的参数原样传递，并在能力表里标为未验证。

```json
{ "name": "--fingerprint-touch-points", "label": "触控点", "action": "rename", "to": "--fingerprint-max-touch-points" }
```

| `action` | 含义 |
| --- | --- |
| `keep`（默认） | 支持，原样传递 |
| `rename` | 支持，但名字不同。`to` 带 `=` 时连取值一起替换 |
| `drop` | 不支持，不传 |
| `ignored` | 不支持，但仍原样传递，适合内核会忽略、以后的版本可能支持的参数 |

## 非 Chromium 内核

主程序通过调试端口用 CDP 控制浏览器。Firefox 这类不提供 CDP 的内核需要一个适配器程序，由它启动真正的浏览器并翻译指令：

```json
{
  "id": "myfox",
  "name": "MyFox",
  "protocol": "juggler",
  "executable": { "linux": ["firefox"] },
  "adapter": { "linux": "adapter" },
  "fingerprint": { "mode": "none" }
}
```

适配器放在描述文件旁边，收到的命令行和 Chromium 一样，需要做到：

1. 从环境变量 `ANT_KERNEL_EXECUTABLE` 取得浏览器路径，自己处理 `--user-data-dir`、`--proxy-server` 等参数。
2. 在 `--remote-debugging-port` 指定的端口上应答 `/json/version`、`/json`、`/json/list` 和用到的 CDP 方法。不支持的方法返回 `'方法名' wasn't found`。
3. 收到 `Browser.close` 后关闭浏览器并退出。

这样就能启动、停止、读写 Cookie 和找回运行中的实例，最小实现见 [fake.go](../backend/internal/kernel/kerneltest/fake.go)。自动化脚本通过 Playwright 连接，需要的 CDP 方法多得多，适配器不一定能支持。
