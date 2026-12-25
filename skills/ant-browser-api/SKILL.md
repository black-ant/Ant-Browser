---
name: ant-browser-api
description: Use this skill whenever you need to control a local Ant Browser (ant-chrome) instance via its LaunchServer HTTP API — launching or silently launching a browser profile, passing a proxy (proxyId / proxyConfig) for a launch or persisting it on a profile, checking runtime status, attaching over CDP, stopping an instance, running saved automation scripts, or calling public automation webhooks. Applies to any AI agent that can make loopback HTTP requests (curl, PowerShell, Python, etc.). This skill is self-contained: it includes the full API contract, authentication, proxy passing rules, end-to-end automation flows, request/response examples, and the background silent-launch option.
---

# Ant Browser LaunchServer API

Ant Browser (`ant-chrome`) exposes a local HTTP API (LaunchServer) on loopback (`127.0.0.1` only) for controlling browser profiles and automation scripts. This skill is the complete, self-contained reference for any AI agent calling that API, including how to pass proxies and how to drive an entire automation flow through the API.

## 0. Getting started from a project / install path

This skill ships inside the installation directory at `skills/ant-browser-api/SKILL.md` (and in the source repo at `skills/ant-browser-api/SKILL.md`). An AI agent given that path should be able to drive the whole product via HTTP without reading any other file.

**Layout of an installation directory:**
```
ant-chrome.exe            # the desktop app; starting it also starts LaunchServer
config.yaml               # launch_server.port, launch_server.auth, update, proxy_check, ...
bin/                      # xray.exe, sing-box.exe (proxy kernels)
chrome/                   # bundled browser runtime payload
data/                     # app.db (profiles, proxies, virtual groups, scripts), logs, artifacts
skills/ant-browser-api/SKILL.md   # THIS FILE
```

**Bootstrap (do this once before any API call):**
1. Ensure the app is running. Launch `ant-chrome.exe` from the install directory (or check if it is already up — the LaunchServer starts with the app on `127.0.0.1`, default port `19876`). If port `19876` is busy, the app picks another free port.
2. Read `config.yaml` → `launch_server`:
   - `port` — configured port (`19876` default)
   - `auth.enabled` and `auth.api_key` — if `enabled: true` and `api_key` is non-empty, every `/api/*` request must send that key in `auth.header` (default `X-Ant-Api-Key`). **Auth is active only when both are set.**
   - You can also call the Wails binding `GetLaunchServerInfo()` from inside the app's JS context to get `baseUrl`, `port`, `ready`, `apiAuth.enabled`, `apiAuth.header` (it does NOT expose the key).
3. Set `BASE_URL` (default `http://127.0.0.1:19876`), `ANT_CHROME_API_KEY` (if auth enabled), and `ANT_CHROME_API_HEADER` (default `X-Ant-Api-Key`), then run `GET /api/health` → `{"ok":true}`.
4. Discover existing instances with `GET /api/profiles`. Each profile has `profileId`, `profileName`, and a `launchCode` (short code used by `code` selectors). Prefer the `launchCode` for stable targeting.

**Decision guide — which endpoint should I use?**

| Goal | Endpoint | Notes |
|---|---|---|
| I want to drive the browser myself (CDP / Playwright) | `POST /api/runtime/session` | Starts if needed, waits for `debugReady`, returns `cdpUrl`; pass `proxyId`/`proxyConfig`/`background` here |
| Run a saved automation script with parameters | `POST /api/automation/scripts/run` | Script does the browser work internally; returns `run` + `result` |
| Trigger a script via a stable public webhook (template variables) | `POST` (or configured method) `/api/automation/hooks/{id}` | Method/path defined by the script's `publicAPI` config |
| Launch one or many instances, don't wait for ready / batch | `POST /api/launch` | Only endpoint supporting `matchMode:"all"` |
| Check whether an instance is running / ready | `POST /api/runtime/status` | |
| Stop an instance | `POST /api/runtime/stop` or `POST /api/profiles/{id}/stop` | Only reliable way to stop the process |
| Create or edit a profile (including persistent proxy) | `POST /api/profiles`, `PUT /api/profiles/{id}` | `autoLaunch` + `start` to launch once after save |
| Diagnose a failed launch / script run | `GET /api/launch/logs`, `GET /api/automation/scripts/runs` | |
| Query the proxy pool / virtual groups | **Not available over HTTP** | Use the app UI or Wails bindings (`BrowserProxies`, `BrowserProxyVirtualGroups`) |

## 1. Quick start

1. **Discover the base URL and auth.** LaunchServer listens on `127.0.0.1` only. Default port is `19876`. Inside the running app, the Wails binding `GetLaunchServerInfo()` returns the live config:
   - `baseUrl`, `cdpUrl` — `http://127.0.0.1:<actualPort>` (empty if not ready)
   - `port`, `preferredPort`, `ready`
   - `apiAuth`: `{ requested, configured, enabled, header }` — `enabled` is true only when both `launch_server.auth.enabled: true` AND `api_key` is non-empty. **The API key is NOT returned**; read it from `config.yaml` (`launch_server.auth.api_key`) or the environment. Default header is `X-Ant-Api-Key`.
2. **Verify health:** `GET /api/health` → `{"ok":true}`. When auth is enabled, `/api/health` ALSO requires the API key header (there is no auth exemption).
3. **Choose a flow:**
   - To take over a browser and operate it over CDP/Playwright → `POST /api/runtime/session` (starts if needed, waits for `debugReady`).
   - To run a saved automation script → `POST /api/automation/scripts/run`.
   - To launch one or many instances without waiting → `POST /api/launch`.
4. **Before attaching over CDP**, require `ok=true`, `debugReady=true`, and a non-empty `cdpUrl`.
5. If `runtimeWarning` is non-empty or `debugReady=false`, stop and report it instead of continuing.

### Shell helpers

Unix:
```bash
BASE_URL="${ANT_CHROME_BASE_URL:-http://127.0.0.1:19876}"
API_HEADER="${ANT_CHROME_API_HEADER:-X-Ant-Api-Key}"
curl_ant() {
  if [ -n "${ANT_CHROME_API_KEY:-}" ]; then
    curl -sS -H "${API_HEADER}: ${ANT_CHROME_API_KEY}" "$@"
  else
    curl -sS "$@"
  fi
}
```

Windows PowerShell:
```powershell
$baseUrl = if ($env:ANT_CHROME_BASE_URL) { $env:ANT_CHROME_BASE_URL } else { "http://127.0.0.1:19876" }
$apiHeader = if ($env:ANT_CHROME_API_HEADER) { $env:ANT_CHROME_API_HEADER } else { "X-Ant-Api-Key" }
$headers = @{ "Content-Type" = "application/json" }
if ($env:ANT_CHROME_API_KEY) { $headers[$apiHeader] = $env:ANT_CHROME_API_KEY }
```

### Hard constraints (read before sending any request)

- **Loopback only.** Requests from a non-`127.0.0.1` source are rejected with `403 {"ok":false,"error":"forbidden: only localhost is allowed"}`.
- **Auth covers all `/api/*`.** When enabled, a missing/wrong key returns `401 {"ok":false,"error":"unauthorized: invalid api key","authHeader":"X-Ant-Api-Key"}`.
- **`DisallowUnknownFields` on EVERY JSON body** (1 MB limit). Any unknown key, wrong type, or malformed JSON returns `400 {"ok":false,"error":"invalid request body"}` (automation endpoints wrap it as `error:{code:"invalid_request",message:"invalid request body"}`). The response does NOT name the offending field — check your field names against the schemas below. Nested objects (`selector`, `profile`, `start`, `instance`) are also strict. Only `params` (automation run / webhook) accepts arbitrary keys.
- **Do not invent routes.** Only the endpoints in §9 exist; everything else under `/` is a CDP reverse proxy to the active instance.

## 2. selector (identifying a profile)

Most launch/runtime endpoints accept a `selector` (or equivalent top-level fields). Nested `selector` takes precedence over top-level fields; `keywords`/`tags` are merged.

```json
{
  "selector": {
    "code": "BUYER_001",
    "key": "optional-keyword-or-code",
    "profileId": "optional-stable-id",
    "profileName": "optional-name",
    "keyword": "optional-keyword",
    "keywords": ["optional-keyword"],
    "tag": "optional-tag",
    "tags": ["optional-tag"],
    "groupId": "optional-group",
    "matchMode": "unique"
  }
}
```

- **Identifier priority:** `code` (launch code) → `profileId` → `profileName` → `keywords`/`tags`/`groupId`. Prefer exact identifiers.
- **`matchMode`:** `unique` (default for runtime control), `first`, `all`.
  - `all` is ONLY valid for `POST /api/launch` (batch launch). Runtime endpoints reject it with `400 matchMode must be unique or first for runtime control`.
  - For `/api/launch`, the default is `first` when `code`/`key`/`keywords` is set, otherwise `unique`.
  - >1 match with `matchMode != first` returns `409` (ambiguous selector).
- Runtime control endpoints (`runtime/session`, `runtime/status`, `runtime/stop`) always default to `unique`.

## 3. Passing a proxy (the key to automated proxy binding)

There are **two ways** to supply a proxy: temporarily for a single launch, or persistently on a profile.

### 3.1 Temporary proxy for one launch (`/api/launch`, `/api/runtime/session`)

Both endpoints embed `LaunchRequestParams`, whose **only** proxy fields are:

| Field | Type | Description |
|---|---|---|
| `proxyId` | string | One-time proxy binding for this launch only: a proxy-pool node ID, a virtual-group ID, or `__direct__`. |
| `proxyConfig` | string | One-time raw proxy config for this launch only (see formats below). |

- **These do NOT persist** to the profile. They affect only this launch.
- **No other proxy fields exist.** `proxyMode`, `proxyGroupName`, `forceDirect`, `proxyGroup` etc. are NOT valid here and will cause `400 invalid request body`.
- **Precedence:** if `proxyId` is non-empty it wins. The backend looks up `proxyId` in the proxy pool (and supports virtual-group IDs), and uses that node's `ProxyConfig`, ignoring any `proxyConfig` you also sent. `proxyId: "__direct__"` forces direct connection (`direct://`). If `proxyId` is empty, `proxyConfig` is passed through directly.
- **Invalid `proxyId` is a hard error, NOT a fallback.** If `proxyId` is not found in the pool, the launch fails with `500` (`代理ID不存在（proxy id not found: ...）`). It will NOT silently fall back to `proxyConfig` or direct. (Older UI docs claiming "auto-fallback to proxyConfig" are inaccurate — the code errors out.)
- **Neither empty proxy ID nor profile proxy:** if the target profile has no proxy configured AND you pass neither `proxyId` nor `proxyConfig`, startup is refused (`实例未配置代理。请编辑实例并显式选择代理（直连也需要显式选择）`). Direct connection must be explicit.
- **Proxy config formats** (validated against the active connection stack):
  - `""` / `direct://` — direct (explicit)
  - `http://host:port`, `https://host:port`, `socks5://host:port` — no-auth goes native; **with username/password auth requires a local bridge** (Chromium `--proxy-server` cannot carry credentials)
  - `chain+socks5://...` — chained proxy
  - `vmess://`, `vless://`, `trojan://`, `ss://`, `ssr://` — parsed proxy nodes
  - `hysteria2://`, `tuic://`, `anytls://` — sing-box protocol family
  - Mihomo-only protocols
  - **Connection-stack rule:** the protocol must belong to the current stack. `browser.default_connector_type=xray` = Xray + sing-box combined stack (Xray handles vmess/vless/trojan/shadowsocks/chain; sing-box handles hysteria2/tuic/anytls); `mihomo` = independent Mihomo stack. A protocol on the wrong stack fails with `协议 %s 不属于当前 %s 连接栈，请切换连接栈` — never mistake a sing-box protocol for "unsupported by Xray".

Example — launch with a proxy-pool node for this launch only:
```bash
curl_ant -H "Content-Type: application/json" -X POST "$BASE_URL/api/runtime/session" \
  --data-raw '{
    "selector": {"code": "BUYER_001", "matchMode": "unique"},
    "proxyId": "proxy-node-id-here",
    "startUrls": ["https://example.com"],
    "skipDefaultStartUrls": true,
    "background": true,
    "timeoutMs": 45000
  }'
```

Example — launch with a raw proxy config (no proxyId):
```bash
curl_ant -H "Content-Type: application/json" -X POST "$BASE_URL/api/launch" \
  --data-raw '{
    "selector": {"code": "BUYER_001"},
    "proxyConfig": "socks5://127.0.0.1:1080",
    "background": true
  }'
```

### 3.2 Persist a proxy on a profile (`POST /api/profiles`, `PUT /api/profiles/{id}`)

`ProfileWriteRequest` = `{ "profile": <ProfileInput>, "launchCode": "...", "autoLaunch": bool, "start": <LaunchRequestParams> }`.

`profile` (`ProfileInput`) proxy fields:

| Field | Type | Description |
|---|---|---|
| `proxyMode` | string | `fixed` / `dynamic` / `local`. Empty → `local` if `proxyId=="" && proxyConfig!=""`, else `fixed`. |
| `proxyId` | string | Proxy-pool node ID or virtual-group ID/name (`fixed` mode). |
| `proxyConfig` | string | Raw proxy config (`local`, or `fixed` with bare config). |
| `proxyGroupName` | string | Dynamic proxy group name (`dynamic` mode). |

Resolution rules:
- `dynamic`: only `proxyMode` + `proxyGroupName` are kept.
- `local`: `proxyConfig` is required (`本地代理地址不能为空`).
- `fixed` + `proxyId`: must exist in proxy pool or as a virtual group; otherwise `400` (`代理ID不存在（proxy id not found: ...）`) — no silent fallback.
- `fixed` + `proxyConfig` (no `proxyId`): stores the bare config.
- Both empty → `FallbackToDirect: true` (persisted empty proxy).
- `autoLaunch: true` + `start`: `start.proxyId`/`start.proxyConfig`/`start.background` apply to that one auto-launch only and do NOT overwrite the persisted proxy.

Example — create a profile with a persistent proxy and launch it immediately:
```bash
curl_ant -H "Content-Type: application/json" -X POST "$BASE_URL/api/profiles" \
  --data-raw '{
    "profile": {
      "profileName": "buyer-001",
      "userDataDir": "buyers/buyer-001",
      "proxyMode": "fixed",
      "proxyId": "proxy-node-id-here",
      "keywords": ["buyer-001"],
      "tags": ["sales"]
    },
    "launchCode": "BUYER_001",
    "autoLaunch": true,
    "start": {"background": true}
  }'
```

> **No `/api/proxies` endpoint exists.** The proxy pool is queried through the app's Wails bindings (UI), not LaunchServer HTTP. To find a `proxyId` from an AI agent, either read it from the app/UI or pass a known `proxyConfig` directly.

## 4. Background silent launch (`background: true`)

Pass `"background": true` to `POST /api/launch` or `POST /api/runtime/session` when the browser window must not appear, must not flash, must not steal focus, or must not change the mouse cursor — while CDP/Playwright automation still works against a real (minimized) window.

- **Default is `false`** (visible window). Manual UI start/restart is always visible.
- The window is created already minimized (`state:"minimized", focused:false`) atomically via an internal helper extension; no startup URL is passed on the command line and `--no-startup-window` is used. On failure the launch process is stopped and an explicit error is returned.
- `/api/launch` echoes top-level `"background": true/false`; `/api/runtime/session` and `/api/runtime/status` include it as `profile.background` (present when `true`). When connecting over CDP, only suppress `bringToFront()` and use background tab creation for instances whose `background` is `true`.
- Not headless: it is a real minimized window, so fingerprint / anti-bot behavior still works.

## 5. End-to-end automation flows

### Flow A — Take over a browser via CDP (recommended when you drive the page yourself)

1. `POST /api/runtime/session` with `selector`, optional `proxyId`/`proxyConfig`/`background`, `timeoutMs` (default 45000, min 1000, max 120000).
2. Handle the response:
   - `200` with `ready:true`, `debugReady:true`, non-empty `cdpUrl` → attach Playwright/CDP to `cdpUrl` (or the unified `http://127.0.0.1:<port>`), do your work.
   - `202` with `ready:false` (`waitTimedOut:true`, `retryable:true`) → retry `/api/runtime/session` or poll `/api/runtime/status` until ready.
   - Any `runtimeWarning` / `debugReady:false` → stop, report the warning.
3. When done, stop the runtime: `POST /api/runtime/stop` with the same selector (or `POST /api/profiles/{id}/stop`).
   - **Never** claim a CDP detach (or a remote `browser stop`) stopped the Ant Browser process — only `/api/runtime/stop` or `/api/profiles/{id}/stop` does.

Example:
```bash
SESSION=$(curl_ant -H "Content-Type: application/json" -X POST "$BASE_URL/api/runtime/session" \
  --data-raw '{"selector": {"code": "BUYER_001"}, "proxyId": "proxy-node-id", "background": true, "timeoutMs": 45000}')
# inspect ready, debugReady, cdpUrl, runtimeWarning before attaching
```

### Flow B — Run a saved automation script (recommended for repeatable tasks)

1. `GET /api/automation/scripts` to list scripts; `GET /api/automation/scripts/{id}` for detail.
2. `POST /api/automation/scripts/run`:

| Field | Type | Description |
|---|---|---|
| `scriptId` | string | **Required.** Script ID. |
| `selector` | object | Override target selector (JSON object). Omitting it == `useScriptSelector:true`. |
| `targetInput` | object | Target input object (advanced). |
| `params` | object | Override script params (arbitrary keys allowed). |
| `useScriptSelector` | bool | `true` uses the script's saved selector; conflicts with passing `selector`. |
| `useScriptParams` | bool | `true` uses the script's saved params; conflicts with passing `params`. |
| `timeoutMs` | int | `0` = no override; otherwise `1000..1800000`. |

   - If you pass `selector` or `params`, do NOT also set `useScriptSelector:true` / `useScriptParams:true` (returns `invalid_request` conflict). Omit the `useScript*` flags entirely when overriding.
   - Response wraps `ok`, `status`, `message`, `error:{code,message,field}`, `data:{run,summary,result}`.
3. `GET /api/automation/scripts/runs?limit=20` to inspect run history/status.

Example:
```bash
curl_ant -H "Content-Type: application/json" -X POST "$BASE_URL/api/automation/scripts/run" \
  --data-raw '{
    "scriptId": "news-query-txt",
    "selector": {"code": "BUYER_001"},
    "params": {"keyword": "OpenAI"}
  }'
```

### Flow C — Public automation webhook

`POST /api/automation/hooks/{id}` (method is defined per script by `PublicAPI.Method`, NOT always POST; wrong method → `405`, disabled → `404`).
- Body (strict JSON, empty/`null` allowed): `{ "code": "BUYER_001", "params": {...}, "timeoutMs": 0 }` or `{ "instance": {"type": "existing"|"rotate"|"create"|"script-default", "selector": {...}, "templateSelector": {...}, "createNameTemplate": "...", "profileName": "..."}, "params": {...} }`.
- `params` can be referenced by webhook templates (`{{name}}` / `${name}`); missing required variable → error.
- **Always returns HTTP 200** even when the script fails — check `ok` and `error` in the body.

## 6. Common operations

### Launch by exact code
```bash
curl_ant "$BASE_URL/api/launch/YOUR_CODE"
```
Capture: `ok`, `profileId`, `profileName`, `launchCode`, `debugReady`, `background`, `runtimeWarning`, `cdpUrl`, `debugPort`. Note: `GET /api/launch/{code}` cannot pass proxy or `background`.

### Launch by selector (visible) or batch
```bash
curl_ant -H "Content-Type: application/json" -X POST "$BASE_URL/api/launch" \
  --data-raw '{
    "selector": {"keywords": ["buyer-001"], "matchMode": "unique"},
    "startUrls": ["https://example.com"],
    "skipDefaultStartUrls": true
  }'

# Batch launch (matchMode:"all" — only /api/launch)
curl_ant -H "Content-Type: application/json" -X POST "$BASE_URL/api/launch" \
  --data-raw '{"selector": {"tags": ["sales"], "matchMode": "all"}, "background": true}'
```
`/api/launch` returns immediately (does NOT wait for `debugReady`). For batch, response has `ok`, `matchMode:"all"`, `count`, `items[]`, `cdpPort`, `cdpUrl`, `activeProfileId`, `activeProfileName`.

### Check runtime status / active target / stop
```bash
curl_ant -H "Content-Type: application/json" -X POST "$BASE_URL/api/runtime/status" \
  --data-raw '{"selector": {"code": "BUYER_001"}}'

curl_ant "$BASE_URL/api/runtime/active"

curl_ant -H "Content-Type: application/json" -X POST "$BASE_URL/api/runtime/stop" \
  --data-raw '{"selector": {"code": "BUYER_001"}}'
```

### Profiles
```bash
curl_ant "$BASE_URL/api/profiles"
curl_ant "$BASE_URL/api/profiles/YOUR_PROFILE_ID/status"
curl_ant -X POST "$BASE_URL/api/profiles/YOUR_PROFILE_ID/stop"
```

## 7. Launch parameters reference (`/api/launch` & `/api/runtime/session`)

| Field | Type | Description |
|---|---|---|
| `selector` | object | Profile selector (see §2). Top-level `code`/`profileId`/... also accepted. |
| `startUrls` | string[] | URLs to open on this launch. Real URLs only; no empty strings or `about:blank`. |
| `skipDefaultStartUrls` | bool | Skip the profile's default startup URLs. |
| `launchArgs` | string[] | Extra Chrome args for this launch only (not persisted). |
| `proxyId` | string | One-time proxy binding: pool node ID / virtual-group ID / `__direct__`. |
| `proxyConfig` | string | One-time raw proxy config. Ignored when `proxyId` is set. |
| `background` | bool | Silent launch. Default `false` (see §4). |
| `timeoutMs` | int | `/api/runtime/session` only: 1000..120000, default 45000. |

## 8. Endpoint summary

| Method | Path | Purpose |
|---|---|---|
| GET | `/api/health` | Health check → `{"ok":true}` (requires API key if auth enabled) |
| POST | `/api/launch` | Launch by selector (`matchMode:"all"` supported, no ready wait) |
| GET | `/api/launch/{code}` | Launch by exact launch code (no proxy/background params) |
| GET | `/api/launch/logs?limit=20` | Recent launch call logs (for diagnosing failures) |
| GET | `/api/launch/tasks` | Recent launch tasks |
| POST | `/api/runtime/session` | Launch/select + wait for `debugReady` (200 ready / 202 not ready) |
| POST | `/api/runtime/status` | Query runtime status by code/selector |
| POST | `/api/runtime/stop` | Stop runtime by code/selector |
| GET | `/api/runtime/active` | Current unified CDP active target |
| GET | `/api/profiles` | List profiles |
| POST | `/api/profiles` | Create profile (can set proxy + `autoLaunch`/`start`) |
| GET/PUT/DELETE | `/api/profiles/{id}` | Get / update (can set proxy) / delete profile |
| GET | `/api/profiles/{id}/status` | Profile runtime status |
| POST | `/api/profiles/{id}/stop` | Stop a profile by id |
| GET | `/api/automation/scripts` | List saved automation scripts |
| GET | `/api/automation/scripts/{id}` | Script detail |
| POST | `/api/automation/scripts/run` | Run a saved script |
| GET | `/api/automation/scripts/runs?limit=20` | Recent script runs |
| `<PublicAPI.Method>` | `/api/automation/hooks/{id}` | Public automation webhook (method per script) |
| `*` | `/` (everything else) | CDP proxy (`handleCDPProxy`) to the active instance |

## 9. Diagnosing failures

- If a launch fails, or returns `debugReady=false` / `runtimeWarning`, or `ready:false` (202), inspect `GET /api/launch/logs?limit=20` and `GET /api/automation/scripts/runs?limit=20` before retrying.
- `400 invalid request body` → an unknown/disallowed field or wrong type in the JSON body (e.g. `proxyMode`, `proxyGroupName`, `forceDirect`, or an invalid `matchMode`). Recheck the exact field tables above.
- `401` → missing/wrong API key header. `403` → non-loopback caller. `409` → ambiguous selector (use `matchMode:"first"` or a more precise identifier).
- Proxy startup errors (`代理ID不存在`, `协议不属于当前连接栈`, `实例未配置代理`) → fix the proxy reference/protocol/stack explicitly; the API never silently degrades to direct or another proxy.
- A single LaunchServer holds one active CDP target at a time (`SetActiveProfile`); launching/attaching switches the active target.

## 10. Scenario recipes (copy-paste)

These are realistic end-to-end tasks. All use the `curl_ant` helper from §1 (auth header auto-included when `ANT_CHROME_API_KEY` is set). Replace `BUYER_001`, `proxy-node-id`, `script-id` with real values from `GET /api/profiles` and `GET /api/automation/scripts`.

### Scenario 1 — Open a specific site through a given proxy, silently, then attach over CDP
Goal: run `BUYER_001` with proxy node `proxy-node-id`, no visible window, open `https://example.com`, then let Playwright drive the page.
```bash
# 1) Prepare a ready CDP session (starts the instance if stopped, waits for debugReady)
curl_ant -H "Content-Type: application/json" -X POST "$BASE_URL/api/runtime/session" \
  --data-raw '{
    "selector": {"code": "BUYER_001", "matchMode": "unique"},
    "proxyId": "proxy-node-id",
    "startUrls": ["https://example.com"],
    "skipDefaultStartUrls": true,
    "background": true,
    "timeoutMs": 45000
  }'
```
Check `ready=true`, `debugReady=true`, `cdpUrl` non-empty, `runtimeWarning` empty, and `profile.background=true`. Then connect Playwright to `cdpUrl` (e.g. `chromium.connectOverCDP(cdpUrl)`), suppress `bringToFront()` because `background=true`. When finished:
```bash
curl_ant -H "Content-Type: application/json" -X POST "$BASE_URL/api/runtime/stop" \
  --data-raw '{"selector": {"code": "BUYER_001"}}'
```

### Scenario 2 — Use a raw proxy URL when you don't have a proxyId
Goal: launch with a socks5 proxy passed directly (no proxy-pool entry needed).
```bash
curl_ant -H "Content-Type: application/json" -X POST "$BASE_URL/api/runtime/session" \
  --data-raw '{
    "selector": {"code": "BUYER_001"},
    "proxyConfig": "socks5://user:pass@1.2.3.4:1080",
    "background": true
  }'
```
Note: a credentialed socks5/http proxy goes through a local kernel bridge (Chromium can't carry credentials), so the active connection stack must support the protocol. `__direct__` as `proxyId` forces direct. Never pass `proxyConfig` together with an invalid `proxyId` — the invalid ID fails hard.

### Scenario 3 — Run an existing automation script with custom parameters
Goal: run a saved script (e.g. `news-query-txt`) against a specific instance, overriding the keyword.
```bash
# Discover script ids first
curl_ant "$BASE_URL/api/automation/scripts"

curl_ant -H "Content-Type: application/json" -X POST "$BASE_URL/api/automation/scripts/run" \
  --data-raw '{
    "scriptId": "news-query-txt",
    "selector": {"code": "BUYER_001"},
    "params": {"keyword": "OpenAI", "limit": 5}
  }'
```
Do NOT also send `useScriptSelector:true` / `useScriptParams:true` when overriding `selector` / `params`. Inspect `data.run.status`, `data.run.error`, and `data.result` (e.g. `outputPath` for file-producing scripts). History: `GET /api/automation/scripts/runs?limit=20`.

### Scenario 4 — Create a new profile with a persistent proxy and launch it in one call
Goal: create `buyer-002` bound to proxy node `proxy-node-id`, with launch code `BUYER_002`, and start it silently.
```bash
curl_ant -H "Content-Type: application/json" -X POST "$BASE_URL/api/profiles" \
  --data-raw '{
    "profile": {
      "profileName": "buyer-002",
      "userDataDir": "buyers/buyer-002",
      "proxyMode": "fixed",
      "proxyId": "proxy-node-id",
      "keywords": ["buyer-002"],
      "tags": ["sales"]
    },
    "launchCode": "BUYER_002",
    "autoLaunch": true,
    "start": {"background": true}
  }'
```
For a dynamic/rotating proxy group instead, set `"proxyMode": "dynamic", "proxyGroupName": "<virtual-group-name>"`. To change an existing profile's proxy later, use `PUT /api/profiles/{id}` with the same `profile` fields.

### Scenario 5 — Batch launch several instances with tag `sales`
Goal: start every instance tagged `sales` silently, without waiting for each debug port.
```bash
curl_ant -H "Content-Type: application/json" -X POST "$BASE_URL/api/launch" \
  --data-raw '{"selector": {"tags": ["sales"], "matchMode": "all"}, "background": true}'
```
`matchMode:"all"` is only accepted by `/api/launch`. Response contains `count` and `items[]`. Each item's actual proxy is the profile's persisted proxy (temporary `proxyId`/`proxyConfig` applies uniformly to the whole batch if provided).

### Scenario 6 — Trigger a script through its public webhook
Goal: call a script's public HTTP hook with template variables (e.g. `image/chatgpt-generate-download`).
```bash
# Method and path are defined by the script's publicAPI config, not hardcoded
curl_ant -H "Content-Type: application/json" -X POST "$BASE_URL/api/automation/hooks/image/chatgpt-generate-download" \
  --data-raw '{
    "instance": {"type": "existing", "selector": {"code": "BUYER_001"}},
    "params": {"prompt": "a red ant on a chrome laptop"},
    "timeoutMs": 300000
  }'
```
Webhooks always respond HTTP 200 — check `ok` and `error` in the body. Required template variables missing → error in body. `instance.type` can be `script-default`, `existing`, `rotate`, or `create`.

### Scenario 7 — Something failed: diagnose before retrying
```bash
curl_ant "$BASE_URL/api/launch/logs?limit=20"
curl_ant "$BASE_URL/api/automation/scripts/runs?limit=20"
curl_ant -H "Content-Type: application/json" -X POST "$BASE_URL/api/runtime/status" \
  --data-raw '{"selector": {"code": "BUYER_001"}}'
```
Look at `lastError`, `runtimeWarning`, `debugReady`. Common causes: unknown proxy ID, protocol not on the active connection stack, profile has no proxy configured, ambiguous selector (409), wrong API key (401).

## 11. Minimal Python client (copy-paste, stdlib only)

```python
import os, json, urllib.request, urllib.error

BASE = os.environ.get("ANT_CHROME_BASE_URL", "http://127.0.0.1:19876")
KEY = os.environ.get("ANT_CHROME_API_KEY", "")
HEADER = os.environ.get("ANT_CHROME_API_HEADER", "X-Ant-Api-Key")

def api(method, path, body=None):
    data = json.dumps(body).encode() if body is not None else None
    headers = {"Content-Type": "application/json"}
    if KEY:
        headers[HEADER] = KEY
    req = urllib.request.Request(BASE + path, data=data, headers=headers, method=method)
    try:
        with urllib.request.urlopen(req, timeout=180) as resp:
            return resp.status, json.loads(resp.read().decode("utf-8"))
    except urllib.error.HTTPError as e:
        return e.code, json.loads(e.read().decode("utf-8"))

# 0) health
status, out = api("GET", "/api/health")
assert status == 200 and out.get("ok"), out

# 1) discover profiles
status, profiles = api("GET", "/api/profiles")
print("profiles:", json.dumps(profiles, ensure_ascii=False)[:800])

# 2) start a ready CDP session with a temporary proxy (silently)
status, session = api("POST", "/api/runtime/session", {
    "selector": {"code": "BUYER_001", "matchMode": "unique"},
    "proxyId": "proxy-node-id",        # or "proxyConfig": "socks5://127.0.0.1:1080"
    "background": True,
    "timeoutMs": 45000,
})
assert status == 200 and session.get("ready") and session.get("debugReady"), session
cdp_url = session["cdpUrl"]            # pass to Playwright connectOverCDP(cdp_url)
print("cdpUrl:", cdp_url)

# 3) (optional) run a saved script against the same instance
# api("POST", "/api/automation/scripts/run", {
#     "scriptId": "news-query-txt",
#     "selector": {"code": "BUYER_001"},
#     "params": {"keyword": "OpenAI"},
# })

# 4) stop when done
api("POST", "/api/runtime/stop", {"selector": {"code": "BUYER_001"}})
```
