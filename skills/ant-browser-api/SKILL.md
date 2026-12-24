---
name: ant-browser-api
description: Use this skill whenever you need to control a local Ant Browser (ant-chrome) instance via its LaunchServer HTTP API — launching or silently launching a browser profile, checking runtime status, attaching over CDP, stopping an instance, managing profiles, or running saved automation scripts. Applies to any AI agent that can make loopback HTTP requests (curl, PowerShell, Python, etc.). This skill is self-contained: it includes the full API contract, authentication, request/response examples, and the background silent-launch option.
---

# Ant Browser LaunchServer API

Ant Browser (`ant-chrome`) exposes a local HTTP API (LaunchServer) on loopback for controlling browser profiles and automation scripts. This skill is the complete, self-contained reference for any AI agent calling that API.

## Quick start

1. Find the base URL and API auth. LaunchServer listens on `127.0.0.1` only. Default port is `19876`; the running app reports the actual port and auth config via `GetLaunchServerInfo()` (baseUrl, port, apiAuth.enabled, apiAuth.header). If auth is enabled, send the API key in the configured header (default `X-Ant-Api-Key`).
2. Verify health: `GET /api/health` → `{"ok":true}`.
3. Launch by selector or code: `POST /api/launch` (see below).
4. After launching, require `ok=true`, `debugReady=true`, and a non-empty `cdpUrl` before attaching via CDP.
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

All `/api/*` bodies are JSON and use `DisallowUnknownFields` — unknown fields are rejected with HTTP 400.

## Conventions

### selector

Most runtime/launch endpoints accept a `selector`:

```json
{
  "selector": {
    "code": "BUYER_001",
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

Prefer exact identifiers in this order: `launchCode`/`code` → `profileId` → `profileName` → keyword/tag/group selectors. Use `matchMode:"unique"` unless you explicitly want `first` or `all`. `matchMode:"all"` is only valid for `POST /api/launch`; runtime-control endpoints (`runtime/session`, `runtime/status`, `runtime/stop`) reject `all`.

### Launch request parameters (shared by /api/launch and /api/runtime/session)

| Field | Type | Description |
|---|---|---|
| `startUrls` | string[] | URLs to open on this launch. Must be real URLs; do not send empty strings or `about:blank` to avoid blank startup tabs. |
| `skipDefaultStartUrls` | bool | Skip the profile's default startup URLs. |
| `launchArgs` | string[] | Extra Chrome args for this launch only (not persisted). |
| `proxyId` | string | Temporary proxy binding for this launch only. |
| `proxyConfig` | string | Temporary proxy config for this launch only. |
| `background` | bool | **Silent launch.** Default `false` (visible window, unchanged behavior). See "Background silent launch" below. |

### Endpoint summary

| Method | Path | Purpose |
|---|---|---|
| GET | `/api/health` | Health check → `{"ok":true}` |
| POST | `/api/launch` | Launch by selector (supports `matchMode:"all"`) |
| GET | `/api/launch/{code}` | Launch by exact launch code |
| GET | `/api/launch/logs?limit=20` | Recent launch call logs (for diagnosing failures) |
| GET | `/api/launch/tasks` | Recent launch tasks |
| POST | `/api/runtime/session` | Launch/prepare a ready-to-attach CDP session (waits for `debugReady`) |
| POST | `/api/runtime/status` | Query runtime status by code/selector |
| POST | `/api/runtime/stop` | Stop runtime by code/selector |
| GET | `/api/runtime/active` | Current unified CDP active target |
| GET | `/api/profiles` | List profiles |
| POST | `/api/profiles` | Create profile |
| GET/PUT/DELETE | `/api/profiles/{id}` | Get / update / delete profile |
| GET | `/api/profiles/{id}/status` | Profile runtime status |
| POST | `/api/profiles/{id}/stop` | Stop a profile by id |
| GET | `/api/automation/scripts` | List saved automation scripts |
| GET | `/api/automation/scripts/{id}` | Script detail |
| POST | `/api/automation/scripts/run` | Run a saved script |
| GET | `/api/automation/scripts/runs?limit=20` | Recent script runs |
| POST | `/api/automation/hooks/{id}` | Public automation webhook |
| `*` | `/` (everything else) | CDP proxy (`handleCDPProxy`) |

## Background silent launch (`background: true`)

Pass `"background": true` to `POST /api/launch` or `POST /api/runtime/session` when the browser window must not appear, must not flash, must not steal focus, or must not change the mouse cursor — while CDP / Playwright automation still works against a real (minimized) window.

- **Default is `false`**: omitting `background` keeps the normal visible-window behavior. Manual UI start/restart is always visible.
- The window is created already minimized (`state:"minimized", focused:false`), atomically, via an internal helper extension; no startup URL is passed on the command line and `--no-startup-window` is used. On failure the launch process is stopped and an explicit error is returned.
- The `/api/launch` response echoes top-level `"background": true/false` reflecting the actual running instance; `/api/runtime/session` and `/api/runtime/status` include it as `profile.background` (present when `true`). When an AI/runtime connects over CDP, it should only suppress `bringToFront()` and use background tab creation for instances whose `background` is `true`.
- Not headless: it is a real minimized window, so fingerprint / anti-bot behavior and window visibility still work.

Example — silent launch by selector:
```bash
curl_ant -H "Content-Type: application/json" -X POST "$BASE_URL/api/launch" \
  --data-raw '{
    "selector": {"code": "BUYER_001", "matchMode": "unique"},
    "startUrls": ["https://example.com"],
    "skipDefaultStartUrls": true,
    "background": true
  }'
```

## Common operations

### Launch by exact code
```bash
curl_ant "$BASE_URL/api/launch/YOUR_CODE"
```
Capture: `ok`, `profileId`, `profileName`, `launchCode`, `debugReady`, `background`, `runtimeWarning`, `cdpUrl`, `debugPort`.

### Launch by selector (visible)
```bash
curl_ant -H "Content-Type: application/json" -X POST "$BASE_URL/api/launch" \
  --data-raw '{
    "selector": {"keywords": ["buyer-001"], "matchMode": "unique"},
    "startUrls": ["https://example.com"],
    "skipDefaultStartUrls": true
  }'
```

### Prepare a ready CDP session (waits for debugReady)
```bash
curl_ant -H "Content-Type: application/json" -X POST "$BASE_URL/api/runtime/session" \
  --data-raw '{
    "selector": {"code": "BUYER_001"},
    "timeoutMs": 45000,
    "background": true
  }'
```
`timeoutMs` default 45000, min 1000, max 120000. Capture `ready`, `debugReady`, `cdpUrl`, `directDebugUrl`, `runtimeWarning`.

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

Create profile:
```bash
curl_ant -H "Content-Type: application/json" -X POST "$BASE_URL/api/profiles" \
  --data-raw '{
    "profile": {
      "profileName": "buyer-001",
      "userDataDir": "buyers/buyer-001",
      "keywords": ["buyer-001"],
      "tags": ["sales"]
    },
    "launchCode": "BUYER_001"
  }'
```

### Automation scripts
```bash
curl_ant "$BASE_URL/api/automation/scripts"
curl_ant "$BASE_URL/api/automation/scripts/YOUR_SCRIPT_ID"

# Minimal run (uses saved target + params)
curl_ant -H "Content-Type: application/json" -X POST "$BASE_URL/api/automation/scripts/run" \
  --data-raw '{"scriptId": "news-query-txt"}'

# With selector / params override (omit useScriptSelector/useScriptParams when overriding)
curl_ant -H "Content-Type: application/json" -X POST "$BASE_URL/api/automation/scripts/run" \
  --data-raw '{
    "scriptId": "news-query-txt",
    "selector": {"code": "BUYER_001"},
    "params": {"keyword": "OpenAI"}
  }'

curl_ant "$BASE_URL/api/automation/scripts/runs?limit=20"
```

## Diagnosing failures

- If a launch fails or returns `debugReady=false` / `runtimeWarning`, inspect `GET /api/launch/logs?limit=20` and `GET /api/automation/scripts/runs?limit=20` before retrying.
- Do not invent routes. The stable public surface is exactly the endpoint table above.
- Never claim a CDP detach (or `browser stop` on a remote CDP profile) stopped the Ant Browser process — use `/api/runtime/stop` or `/api/profiles/{id}/stop` for that.
