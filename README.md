# little garden.

**小小一朵，也是一个好开始。**

A shared garden for small, good things. Pick a color, find an empty spot, and leave a flower for the next person.

React + TypeScript / Canvas 2D / Go / SQLite. Frontend assets are embedded into a single Go executable. Production runs in Docker behind your existing Caddy. Use either direct HTTPS with application abuse controls, or a named Cloudflare Tunnel with additional edge protection.

**Live demo:** [https://garden.selena.ink](https://garden.selena.ink)

![little garden preview](docs/screenshot.png)

## What works

- A responsive, light paper-and-pastel garden: four palettes, deterministic flowers, gentle growth, optional sound, pan and zoom, keyboard planting, reduced motion.
- One shared active garden. Flowers survive refreshes and process restarts. Other visitors see committed plantings over WebSocket.
- Anonymous viewing; a 24-hour, signed, HttpOnly planting session after server-validated Turnstile verification.
- Per-session, per-IP and global request limits; bounded connections, queues, limiter storage, database size and container resources.
- Idempotent planting, consistent snapshot/subscription ordering, reconnect snapshots, slow-client disconnection.
- Admin commands through a private Unix socket; consistent SQLite backups; versioned image deployment and schema-checked image rollback.

The first garden starts with **16 actual, persisted flowers planted by the program**. The three fictional residents never count as visitors or plant flowers. Earlier gardens remain in SQLite when the gardener starts a new one. There is no archive browsing UI yet.

## 花园里的小居民

选好颜色，点开画师**桃桃**、点心师**团子**或送信员**小露**，就能在他们身边种花。也可以直接点空地。种下的那一刻，离花最近的居民会先发现它。试试给团子种一朵晴蓝花，再翻开**花园手记**，看看谁会收到他烤的小饼。点故事旁的「找花」，就能回到那朵花身边。

- 花园每 30 秒走一步，12 分钟过完清晨、白昼、黄昏和夜晚。花的位置和颜色会影响居民的灵感和邀约。接下来三步里能看到邀请、回应和结局。中途又有花开，最新的一朵会优先续写故事。
- 手记展示最近 8 条故事，每位居民记住最近 4 条经历。爱心表示两人最近 6 分钟的来往，最多 5 颗。再来时，浏览器用本地保存的花园和故事编号标出「你不在时」的片段，最多回看 8 条。
- 居民由 Go 服务按本地规则驱动，无需模型密钥。服务根据花园创建时间和当前可见的花重算最近的故事，离线或重启后也能接上。隐藏花朵会改变相关回忆，换新花园会重新开始。无需迁移 SQLite，服务器也不保存访客的阅读进度。

### 居民接口

匿名即可看故事。给居民种花沿用原有的种花接口和验证规则。

| 接口 | 数据 |
| --- | --- |
| `GET /api/v1/garden` | 快照中的 `life` 包含步数 `tick`、时段 `phase`、下次更新时间 `nextAt`、居民 `residents` 和故事 `stories`。 |
| `GET /api/v1/ws?life=1` | WebSocket 首帧为完整快照，随后接收 `flower` 和定时的 `life` 事件。后者携带 `gardenId`、`revision` 和 `life`，不递增版本号。省略参数即可沿用原来的事件类型。 |
| `POST /api/v1/flowers` | 给居民种花可传 `recipient`（`momo`、`tuan` 或 `lu`）。若另一位居民离花更近，返回 `409 resident_moved`，不会种下。首次成功响应和 `flower` 事件带有 `life`。重复请求返回 `duplicate: true`，不会再次触发故事。 |

## Run locally

Requires Node.js 24, pnpm 11.25.0 and Go 1.26.10. Install Go from [go.dev](https://go.dev/dl/). The first build downloads Go modules.

```bash
git clone https://github.com/ieuforu/little-garden.git
cd little-garden
pnpm install --frozen-lockfile
pnpm dev
```

Open the Vite URL printed in the terminal. The development script builds and runs Go on `127.0.0.1:8081`, with Vite proxying `/api` and WebSocket traffic. Local data is stored in `.local/garden.db`. Restart `pnpm dev` after changing Go code. Vite updates frontend code automatically.

Development explicitly disables Turnstile and only permits Go to bind to a loopback IP. It is for a trusted local machine. Production is the default and refuses to start without the domain, signing secret, and real Turnstile keys.

## Check and build

```bash
pnpm test:web
pnpm test:deploy
pnpm build:web
cd server
go test -race ./...
go vet ./...
cd ..
pnpm build
```

`bin/garden` contains the frontend and backend. Run it with production configuration, or use the explicit loopback-only development environment from `scripts/dev.mjs`. In production there is no Node process.

## Deploy

[Deployment guide](docs/deployment.md) covers both direct host Caddy and Cloudflare Tunnel, offline image transfer, backups and recovery.

For a small Linux amd64 VPS with Caddy already managed by systemd, `scripts/install_host.py` downloads a tested preview image from this repository's GitHub Releases. It avoids building Node/Go on the VPS and does not need a GitHub or registry login. `--prepare-only` downloads and verifies the packages first; activation prompts for real Turnstile keys directly in the terminal. Turnstile does not require moving your DNS to Cloudflare.

If GitHub is unreachable from the VPS, use the [single-file offline installer](docs/deployment.md#github-is-unreachable-during-first-installation). Upload its ZIP through Workbench, then run it directly with Python; it includes the built image and retains offline support on retries. The VPS does not need a proxy to download the app.

The installer defaults to `/srv/little-garden`, detects the active Caddyfile instead of assuming its path, checks for existing domain/network/port conflicts, and appends only a managed site block. It backs up and validates the configuration before reloading, restoring the prior file if that reload fails. It refuses an unrelated existing install directory or a mismatch between Caddy's live and on-disk configuration. It does not restart Caddy or existing containers. Direct mode has no Cloudflare edge WAF or network DDoS protection; the app's production Turnstile, session, rate and connection limits remain enabled.

After that setup and after publishing a matching release tag:

```bash
./scripts/deploy.sh v0.1.0
./scripts/backup.sh
./scripts/deploy.sh --rollback
```

These examples do not imply that `v0.1.0` has already been released. To build and deploy directly from this checkout:

```bash
docker build -f deploy/Dockerfile -t ghcr.io/ieuforu/little-garden:v0.1.0 .
./scripts/deploy.sh --local v0.1.0
```

The first-install helper above can add its managed Caddy site. The regular deploy/backup scripts do not change Caddy. No script installs system software, changes DNS/firewall rules, deletes data volumes, or automatically restores an older database.

## Project map

```text
web/src/
  garden/          world coordinates, deterministic renderer, ordered state
  realtime/        HTTP client, anonymous session and WebSocket lifecycle
  components/      dialog and Turnstile widget
server/
  cmd/garden/      serve, backup, healthcheck and Unix-socket admin CLI
  internal/garden/ SQLite schema, transactions, garden coordinator, resident stories
  internal/httpapi/ origin checks, cookies, verification, limits and HTTP/WS
  internal/assets/ embedded frontend output
deploy/           Dockerfile, Compose, Caddy and Tunnel examples
scripts/          local development, embedding, backup and deployment
docs/             architecture, security assumptions and operations
```

Read [architecture](docs/architecture.md) for the protocol and [security](docs/security.md) for the limits and remaining deployment checks.
