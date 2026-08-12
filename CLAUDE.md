#  CLAUDE.md

Guidance for working in this repository: architecture, conventions, and the reasoning behind non-obvious decisions.

## What this is

A trading service for a game backend: players exchange items, pets, roosters, and (as of the in-progress change) in-game store money. Three entry protocols share one core: HTTP (token issuance), WebSockets (live negotiated trades), and gRPC ("trusty trades" — all-or-nothing, no negotiation window).

## Architecture: hexagonal (ports & adapters)

- `internal/core/domain` — pure business types (`Item`, `Rooster`, `Pet`, `User`, and the `trade` sub-package for in-flight trade state). No I/O.
- `internal/core/service` — orchestration: `TradeService`, `UserService`, `UserTokenService`. Talks to the outside world only through `internal/core/port` interfaces.
- `internal/core/port` — interfaces the services depend on (`ItemRepository`, `StoreRepository`, `TradeCache`, `TradeTxProvider`, ...). Each has a `//go:generate mockgen` directive; generated mocks live in `internal/core/port/mock`.
- `internal/adapters/*` — concrete implementations: `postgres/repository` (Postgres via pgx), `cache` (in-memory local cache for live trade state), `http`/`websocket`/`grpc` (transport), `token` (JWT).

**Why:** the service layer is unit-testable in complete isolation via gomock, without a real database or network. When you add a new dependency a service needs, add the interface to `port`, implement it in the right adapter package, wire it in `cmd/asura-trades/main.go`.

**Rule:** if you add a method to a `port` interface, regenerate its mock (`go generate ./internal/core/port/...`) before writing tests against it — services are tested exclusively via mocked ports, never real Postgres.

## Trade lifecycle

1. Two users connect over a WebSocket to a `tradeRoom` (`internal/adapters/http/websocket`), authenticated via a token minted by `UserTokenService` from their two IDs.
2. Each incoming `roomMessage` gets its `User` field **overwritten server-side** with the authenticated connection's `AuthorID` (`websocket.go`, `initializeUser`) — never trust the `user` field a client sends in the JSON payload itself. This is why `TradeService` methods can treat `dto.User` as an authenticated identity.
3. Users add/remove items, pets, roosters, and money to their side of the trade (`TradeService.UpdateItem` / `UpdateMoney`), and confirm (`UpdateUserStatus`).
4. Once both confirm, `FinishTrade` runs, gated by a 5-second cancellable countdown window (`COUNTDOWN_SECONDS`) — this exists so either side can back out of an already-confirmed trade before it commits.
5. `FinishTrade` swaps all items in **one Postgres transaction**, taking a `pg_advisory_xact_lock` per involved user ID before touching their rows. **Why advisory locks, not row locks:** a user's inventory spans multiple tables (`item`, `rooster`, `pet`, `store`), so there's no single row to `SELECT ... FOR UPDATE`; the advisory lock keyed on user ID serializes all trade-finish operations for that user across concurrent trades instead.
6. Everything inside that transaction is all-or-nothing: if any transfer fails (e.g., insufficient item quantity, insufficient store money), the whole trade rolls back via `Transact`'s error path — no partial trades.

The gRPC path (`internal/adapters/grpc`) skips steps 1–4: it validates ownership and sends everything atomically in one call, for trusted/automated trading flows that don't need a negotiation UI.

## Ownership validation: always check at read-time, not just existence

When resolving a client-referenced item/pet/rooster ID into something a trade can use (`TradeService.getUserItem`), always verify the fetched entity's `UserID` matches the authenticated trade participant, not just that the ID exists in the DB. An ID existing only proves *some* user owns it — it says nothing about which one. This check was recently added after noticing trade participants could otherwise reference IDs belonging to other players entirely.

## Deferred validation for quantities/balances

Item quantity and store money are **not** validated against the owner's real balance when added to a trade — only when `FinishTrade` actually executes the transfer (`transferItem`'s `Quantity` check, `StoreRepository.DeductMoney`'s SQL `WHERE money >= $2` guard). This is intentional: a trade's proposed contents can be negotiated live and are only binding at commit time, so re-checking at every intermediate edit would be wasted work. If you add a new tradeable resource type, follow this same pattern — validate existence at add-time, validate quantity/balance at finish-time inside the transaction.

## `Item.Extra` field

`Item` has an `Extra int` used to distinguish stackable variants of the same `(userid, itemid, type)` combination — items with different `Extra` values must never merge into the same DB row. Any query that stacks/merges items (`Add`'s upsert `WHERE` clause) must include `Extra` in the match condition, and reads must use `COALESCE(extra, 0)` since it's a nullable column added after the original schema (older rows have no value).

## Tradeable item types

`tradeableItemTypes` in `internal/core/domain/item.go` is an explicit allowlist (`map[ItemType]struct{}`, not a bool map — chosen to save memory, not for any behavioral reason). Adding a new `ItemType` does **not** make it tradeable by default — it must be added to this map deliberately. Treat this as a security-relevant allowlist: forgetting to add a type is safe (item just can't be traded); accidentally marking a non-tradeable type as tradeable is the mistake to avoid.

## Testing conventions

- Services are tested with gomock against `port` interfaces (see `internal/core/service/trade_test.go` for the table-driven pattern: mock expectations set up per case, then assert on the returned trade state and error).
- There is no migrations folder in this repo — schema changes (e.g. new tables like `store`) are managed outside this codebase. When adding a repository against a new table, flag that a corresponding schema change is needed elsewhere; don't assume it will be inferred from the Go struct.
- `internal/core/service.TestGetTradeTokenResponse/Invalid_Token` currently panics on a nil pointer dereference on `main` — this is a known pre-existing failure, not caused by any specific feature branch. Don't spend time trying to fix it as a side effect of unrelated work; call it out separately if you want it addressed.

## Do / Don't

- **Do** overwrite/derive the acting user's identity from the authenticated connection/token server-side; never trust an identity field from client-supplied message bodies.
- **Do** check ownership (`UserID` match) whenever resolving a client-supplied entity ID into something the trade will act on.
- **Do** keep all of a trade's finish-time transfers inside the single `Transact` call so failures roll back atomically.
- **Don't** validate balances/quantities when an item/money amount is merely added to a trade's proposed state — that belongs at finish-time only.
- **Don't** add a new `ItemType` to `tradeableItemTypes` unless it's actually meant to be tradeable.
