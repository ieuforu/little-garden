# Little Garden architecture

## One process, one active garden

The frontend is a React shell around an independent Canvas renderer. Pointer movement and animation never update React state per frame. Flowers are `{ id, gardenId, x, y, seed, palette, styleVersion, createdAt }`; the server generates the ID, seed and time. World coordinates are 2400 × 1600. Every viewer renders the same seed using version 1 of the flower recipe.

Go owns the state. A single garden coordinator serializes commits, snapshots and broadcasts. SQLite uses WAL, FULL synchronous mode, one connection per serving process, a 5-second busy timeout and a 64 MiB page-count ceiling. A process file lock prevents accidentally running two garden servers against one database. The supported deployment is one replica on local disk.

```mermaid
flowchart TD
  Browser[Browser] --> Edge[Cloudflare]
  Edge --> Tunnel[Named Tunnel]
  Tunnel --> Caddy[Private Caddy listener]
  Caddy --> Go[Go application]
  Go --> DB[SQLite volume]
  Go --> Verify[Turnstile verification]
```

The Docker image embeds the built Vite assets with `go:embed`. Caddy and Go share the same public origin through the tunnel. Static hashed assets may be cached; session, garden and WebSocket routes must not be cached by a CDN rule.

## Planting protocol

1. The browser picks a location and a UUID request ID. Its local pending flower is only visual feedback.
2. Go validates Origin, the signed anonymous cookie, rate budgets, body size, coordinates, palette, garden ID, spacing and capacity.
3. Under the coordinator lock, Go checks `(visitor_id, request_id)`. An identical retry returns the existing flower. Changing the garden, coordinates or palette for a committed request returns a conflict.
4. One SQLite transaction inserts the flower and increments the revision. A failed commit produces no cache change or event.
5. After commit, Go updates the flower cache, recalculates the residents' reaction and enqueues one `flower` event containing both the flower and `life`. The HTTP response carries the same data. An identical retry returns `duplicate: true` without `life` or another event.
6. HTTP acknowledgement and WebSocket event can arrive in either order. The client deduplicates by flower ID; only ordered WebSocket events advance the revision. A revision gap reconnects for a full snapshot.

The idempotency guarantee is scoped to the same anonymous session. Network retries reuse the request ID. After a session expires, it cannot authorize more writes. Banning a session also prevents replaying its old requests.

For a gift, the client can include a `recipient` ID (`momo`, `tuan` or `lu`). Go checks the nearest resident at the exact creation timestamp used for the flower. If the target has moved out of reach, the server returns `409 resident_moved` without planting. An unknown ID returns `400 invalid_flower`. This precondition only applies to a new planting. It is never persisted or rechecked on a committed retry.

## Resident simulation

Go derives `life` from the active garden's ID, persisted creation time, visible flowers and server clock. The local rules in [life.go](../server/internal/garden/life.go) and [stories.go](../server/internal/garden/stories.go) use repeatable choices and authored dialogue. There is no model service, new database table or resident write to the planting API. The simulation never receives visitor IDs or request IDs.

- A step lasts 30 seconds. A day has 24 steps split between morning, day, dusk and night. The phase affects positions, thoughts and story details.
- Each visitor planting gets a reaction from the resident closest to its coordinates at planting time. The newest flower takes priority for an invitation, reply and ending over the next three steps. In quieter periods residents pick an inspiration by distance, color preference and a seeded draw. Starter flowers can inspire a scene without triggering a new planting announcement.
- Residents keep up to four recent memories each. Mutual bonds range from 1 to 5 based on invitations and shared endings over the last 12 steps. Familiar pairs can get a different ending. The shared journal holds up to eight entries, newest first. A browser can mark recent stories seen using a local garden ID and story ID.

The server caches the projection for the current step. A single timer refreshes it while subscribers are present. Reads and subscriptions also catch up on demand. Each reconstruction sorts at most 800 flowers by creation time and ID and replays at most 36 previous steps plus the current one. Downtime adds no extra iterations. The journal is a rolling view of the visible garden, so changing the underlying flowers can change earlier stories.

## HTTP API

| Route | Behavior |
| --- | --- |
| `GET /api/v1/garden` | Current snapshot including `life`, plus public Turnstile site key and development flag |
| `GET /api/v1/session` | Whether the existing cookie still authorizes planting; expiry only, no visitor ID |
| `POST /api/v1/session` | Validate `{token}` and issue a 24-hour HttpOnly cookie |
| `POST /api/v1/flowers` | `{gardenId,requestId,x,y,palette,recipient?}` → authoritative flower, revision and `life` on first commit |
| `GET /api/v1/ws` | Exact-Origin WebSocket with `snapshot` and `flower` messages |
| `GET /api/v1/ws?life=1` | Same stream with additional timed `life` messages |
| `GET /healthz` | Process liveness |
| `GET /readyz` | Database availability |

Errors use `{ "error": "rate_limited", "retryAfter": 3 }`, with an HTTP `Retry-After` header when appropriate. Common codes: `too_close`, `garden_changed`, `garden_full`, `garden_paused`, `session_required`, `verification_failed`, `server_busy`.

## WebSocket ordering and limits

Subscribing and enqueuing the initial snapshot happen under the same lock as plant commits. An observer therefore receives a committed flower either in its snapshot or after it, with no gap between those operations.

The `life` field contains `tick`, `phase`, `nextAt` (UTC), `residents` and `stories`. A story identifies its resident actors and can reference a public `flowerId`. Older clients can ignore this field. Only clients opting in with `?life=1` receive the additional `{type: "life", gardenId, revision, life}` messages. The current frontend can still show a flower-only garden when connected to an older server.

A timed update carries the current garden revision without incrementing it. The client accepts a newer tick at the same revision, ignores stale ticks and reconnects for a snapshot on a future revision or a different garden ID. A committed flower can change `life` within the same tick. Its ordered `flower` event advances the revision as usual. A delayed HTTP response cannot replace a newer journal.

Each subscriber has a 32-message queue. A full queue closes the subscription rather than blocking the garden. Writes have 5-second deadlines. Heartbeats run every 25 seconds; an individual connection rotates after 30 minutes. Inbound application messages are rejected: all planting happens through bounded HTTP POSTs. Reconnects use exponential backoff and jitter and receive a new full snapshot, which is bounded by the garden capacity.

Observation is anonymous. A resident's plant button uses the same signed session, Turnstile verification and [request budgets](security.md) as planting on open ground. Timed events use the existing WebSocket connection and queue. Budget outbound bandwidth for the journal included on every committed planting as well as periodic updates.

Moderation and garden rotation broadcast a complete replacement snapshot. Hiding flowers or banning a session removes the affected flowers from the server's reconstructed stories and memories. Hidden flowers still consume capacity. Pausing blocks planting while the resident clock continues. A new garden starts a separate timeline. Up to 30 gardens are retained, and rotation stops at that ceiling.

## Verification

Go integration tests exercise real SQLite files and real HTTP/WebSocket connections: simultaneous retries, atomic snapshot subscription, commit failure, restart recovery, backups including WAL writes, forged cookies, Origin checks, forwarded-IP trust, Turnstile replay/hostname/action validation, write limits, connection caps and rejected inbound WebSocket messages. Frontend state tests cover delivery order, gaps and moderation races.

Resident tests cover the three-step story, bond changes, long time jumps, restart from schema v1, moderation, garden rotation and opt-in timed delivery. Frontend tests check same-tick reactions, out-of-order messages, return bookmarks and nearby planting.

Turnstile tests use a deterministic mock of Siteverify. Real Cloudflare account setup and live browser verification must be checked against the final domain before launch.
