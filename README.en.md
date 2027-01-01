English | [简体中文](README.md)

# Homekeeper

<p align="center">
  <img src="frontend/resources/icon/png/icon-512.png" width="120" alt="Homekeeper app icon" />
</p>

<p align="center">
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-AGPL--3.0-blue.svg" alt="License: AGPL-3.0"></a>
  <img src="https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go&logoColor=white" alt="Go 1.26+">
  <img src="https://img.shields.io/badge/Flutter-3.47-02569B?logo=flutter&logoColor=white" alt="Flutter 3.47">
</p>

Homekeeper is a self-hosted family life manager: expense tracking at its core, plus home inventory, expiring food, notes, and everyday chores. The backend is written in Go with ConnectRPC, the frontend in Flutter. Data lives on your own server, and Android, iOS, HarmonyOS NEXT, Windows, macOS, Linux, and Web (PWA) share the same account.

_Self-hosted · Multi-device · Family sharing · Built-in AI assistant_

## Features

### Finance

- **Transactions**: expenses, income, and transfers, with accounts, categories, tags, dates, notes, and location descriptions.
- **Ledger**: filter by type (expense / income / transfer), category, account, tag, or date.
- **Reports**: monthly / yearly / custom-range totals, category breakdown, account distribution, and tag distribution.
- **Accounts**: custom icon, color, and current balance; both regular and "deal (pay later)" accounts; the assets page shows assets, liabilities, and net worth.
- **Categories and tags**: categories are shared across income and expense; new accounts get 16 common categories that can all be edited or deleted; tags are many-to-many with transactions.
- **Recurring entries**: automatically record fixed income / expenses by cron expression.
- **Deals (credit / receivables)**: loans, reimbursements, credit cards / buy-now-pay-later, and more. One entry can be settled multiple times, and one settlement can cover multiple entries (many-to-many allocation); supports interest and write-offs. Deal-type accounts and transactions mirror each other automatically, and settlements are allocated FIFO by occurrence date. Principal and settlements are excluded from income / expense statistics; interest and fees are included.

### Inventory

- **Items and lots**: name, category, location, quantity, and expiry date; an item can have multiple lots, and its quantity is the sum of its lots.
- **Traceable actions**: consume (FIFO), stock adjustment, lend / return, discard / give away / retire, and move; every change appends to an inventory ledger.
- **Expiry and duplicate checks**: expiring-soon list, check-before-buy, and out-of-stock filter.
- **Photos**: attach multiple images and set a cover; receipt images can be attached to items automatically when stocking from a purchase.
- **Category inference**: infer the category from the item name when creating an item or stocking via AI; leave it empty if uncertain.

### Schedule (Notes)

- **Notebooks and entries**: text, to-do, table, image, voice, and arbitrary files; a notebook can be private or shared with a group.
- **Built-in to-do notebook**: messages become to-dos automatically; a to-do whose title starts with `mm.dd` enters the schedule and can be set to repeat yearly (birthdays and other long-lived to-dos).
- **Built-in notes notebook**: every account comes with a "随手记" notebook that accepts text, to-dos, tables, images, voice, and files.
- **Organization**: keyword search, trash, calendar view, and the ability to change the display time of old entries.
- **Location tracking (foreground)**: records the current location when the app opens and appends track points while moving in the foreground; queued locally in encrypted storage, retried on weak networks, and idempotent per client point id. Location is independent data; notes are not required.

### Family sharing

- Group owners can share accounts or inventory items with members, with per-member read-only (READ) or write (WRITE) access.
- Private and group data are separated in lists and reports; only the person who recorded a transaction can edit or delete it.
- Attachment visibility follows the data it is attached to: images of shared items / accounts are visible to group members.

### AI assistant

- The in-app AI chat (the floating button at the bottom right, or Settings → AI Assistant) can record expenses, transfer money, create accounts, query transactions, manage categories / tags / recurring tasks, query inventory, and handle deals in one sentence.
- Text, voice, and image input; item photos are stored as attachments only, and receipt recognition requires `ocr:n` in the message to select which image.
- Conversations and images are stored server-side, so you can continue on another device; a turn is a server-side task that finishes and is saved even if the client disconnects, goes to the background, or loses the network.
- Model configuration is server-side and shared by all accounts; external clients can call the same tools through the MCP endpoint.

### Platforms and appearance

- Android, iOS, HarmonyOS NEXT (5.x and above / API 17+), Windows, macOS, Linux, Web (PWA).
- Light / dark / system theme and multiple accent colors; Chinese / English.
- Web is installable and works offline; rendering engine and fonts are localized, with no gstatic dependency.

## Tech stack

| Layer | Technology |
|-------|------------|
| Backend language | Go 1.26 |
| Communication | ConnectRPC (gRPC / HTTP / REST compatible; REST via Vanguard Transcoder) |
| ORM | GORM |
| Database | SQLite (default) / PostgreSQL |
| Interface definition | Protobuf (`protoc-gen-go` / `protoc-gen-connect-go` / `protoc-gen-sgorm`); ORM entities are generated from proto |
| Frontend framework | Flutter 3.47 / Dart 3.13 (regular platforms); OHOS Flutter 3.47.9 (HarmonyOS) |
| State management | flutter_bloc / Cubit |
| Routing | go_router (generated, hash mode) |
| Networking | Dio |
| Local storage | Hive CE + Flutter Secure Storage |
| Authentication | Local user table + bcrypt password hashing + self-signed JWT (HS256); optional Authentik / OIDC |
| Web / PWA | Flutter Web + Service Worker (offline-first) + Web App Manifest |

## Project structure

```text
homekeeper/
├── api/                 # ConnectRPC adapter layer
├── bootstrap/           # Config, logging, database, and router wiring
├── cmd/                 # CLI entry points (server / user / mcp / pfm / version)
├── config.example.yaml  # Example configuration
├── dev.sh               # Backend dev and build entry point
├── internal/
│   ├── agent/           # Model clients and tool loop
│   ├── ai/              # AI orchestration
│   ├── auth/            # Local auth and OIDC
│   ├── db/              # GORM data access layer
│   ├── mcp/             # MCP tools
│   ├── pfm/             # PFM attachment backend
│   ├── providers/       # Model provider presets
│   └── services/        # Business logic
├── proto/wsp/native/    # Protobuf definitions (single source of truth)
├── server/              # Routing, middleware, and response wrapping
├── frontend/            # Flutter client
│   ├── lib/             # api / blocs / pages / router / services / widgets, etc.
│   ├── resources/       # Icon and splash source files
│   ├── web/             # PWA config, icons, and font fallback chunks
│   └── dev.sh           # Frontend dev and build entry point
└── main.go              # Backend entry point
```

Generated files such as `proto/gen/` and `frontend/lib/proto/` are not committed; run `bash dev.sh proto` once after cloning.

## Getting started

### Requirements

- **Go 1.26+**
- **buf** and the Protobuf plugins (to generate Go / Dart code)
- **Flutter 3.47.x / Dart 3.13.x**, managed with [puro](https://pub.dev/packages/puro); `frontend/dev.sh` invokes `puro flutter`
- Optional: HarmonyOS NEXT toolchain (to build the HAP)

Code generation plugins (make sure they are on your `PATH`):

```bash
# buf: https://buf.build/docs/installation
go install github.com/bufbuild/buf/cmd/buf@latest

# Go code generation plugins (versions match go.mod)
go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.11
go install connectrpc.com/connect/cmd/protoc-gen-connect-go@v1.19.1
go install github.com/jenken827/protoc-gen-sgorm/cmd/protoc-gen-sgorm@v0.1.1

# Dart code generation plugin (paired with the protobuf runtime)
dart pub global activate protoc_plugin 25.1.0
```

### 1. Clone and generate protocol code

```bash
# Pick one
git clone https://github.com/jenken827/homekeeper.git
git clone https://gitcode.com/jenken827/homekeeper.git
cd homekeeper
bash dev.sh proto
```

### 2. Start the backend

```bash
cp config.example.yaml data/config.yaml
# Edit data/config.yaml and at least replace auth.jwt_secret with a long random string

bash dev.sh build
./homekeeper -d ./data user add alice   # interactively enter a password to create an account
./homekeeper -d ./data                  # start the server (default: 127.0.0.1:10998)
```

Registration is disabled by default; accounts are created through the CLI or by the first OIDC login. Common commands:

```bash
./homekeeper -d ./data user reset-password alice
./homekeeper -d ./data user delete alice   # hard-deletes all data of that user; irreversible
./homekeeper version
```

For non-interactive use (scripts / CI), pipe the password:

```bash
printf 'pass123\npass123\n' | ./homekeeper -d ./data user add bob
```

### 3. Run the frontend

```bash
cd frontend
bash dev.sh get                                                      # install dependencies
puro flutter pub run flutter_iconpicker:generate_packs -p material   # generate icon packs
bash dev.sh build_runner                                             # generate routes, Hive adapters, etc.
bash dev.sh run                                                      # run on the default device
bash dev.sh run chrome                                               # run the Web version
```

> Only generate the `material` icon pack; other icon packs do not compile on the current Flutter version.
> Always build through `frontend/dev.sh` instead of calling `flutter build` directly; the script handles build numbers and artifact naming.

### 4. Build release packages

```bash
bash dev.sh build android   # Android APK (arm64-v8a)
bash dev.sh build ios       # iOS
bash dev.sh build windows   # Windows
bash dev.sh build macos     # macOS
bash dev.sh build linux     # Linux
bash dev.sh build web       # Web / PWA; output in frontend/build/web
```

`HOMEKEEPER_VERSION=1.0.58 bash dev.sh build` overrides the version injected into the server binary; without it, the default `date-commit` version is used. CI passes the tag version when publishing.

Pushing a `v<version>` tag (for example `v1.0.58`, which must match the version in `frontend/pubspec.yaml`) triggers GitHub Actions. It compares the tag with the previous tag, builds only the side(s) that changed (the first tag builds both sides; docs/CI-only changes build and publish nothing), and publishes the result to GitHub Releases: an arm64-v8a Android APK, a Windows x64 zip, and a Linux amd64 server package (binary, example config, and LICENSE). Changes under `proto/` or the root `dev.sh` build both sides. Manual runs from the Actions tab without a tag build without publishing.

Release asset names include `_client_` or `_server_`, so Linux client and server packages on the same platform can be told apart automatically.

### Web / PWA

```bash
cd frontend
WEB_API_BASE_URL=https://api.example.com bash dev.sh build web
WEB_BASE_HREF=/homekeeper/ bash dev.sh build web     # when deploying under a subpath
WEB_WASM=1 bash dev.sh build web                     # WebAssembly build
```

| Variable | Purpose |
|----------|---------|
| `WEB_BASE_HREF` | Base href when deployed under a subpath |
| `WEB_API_BASE_URL` | Default API URL injected at build time; can still be overridden in the app |
| `WEB_WASM` | Set to `1` to build with WebAssembly (keeps the JS fallback) |

Deployment requirements:

- **HTTPS**: PWA installation and `flutter_secure_storage` (WebCrypto) require a secure context; `localhost` is exempt.
- **Static hosting**: `build/web` is a static site; routing uses hash mode, so no SPA fallback is needed.
- **Compression**: enable gzip / brotli on the static server.
- **CORS**: when frontend and backend are on different origins, add the Web origin to `cors.allow_origins` (defaults to `*`).

### HarmonyOS NEXT

HAPs only run on HarmonyOS NEXT (5.x and above / API 17+); HarmonyOS 4.x and earlier use the Android APK.

- Prepare a separate OHOS Flutter (3.47.9+ohos or a compatible version); do not overwrite the regular Flutter managed by puro.
- Prepare the HarmonyOS Command Line Tools (or the toolchain bundled with DevEco Studio) and JDK 17+, and make sure `ohpm`, `hvigorw`, `hdc`, and `node` are on your `PATH`.
- Installing on a device requires a signed HAP; signing materials go in `frontend/ohos/.sign/` (ignored and not committed).

```bash
export OHOS_FLUTTER=/path/to/flutter_flutter/bin/flutter
export HOS_SDK_HOME=/path/to/command-line-tools/sdk   # or DEVECO_SDK_HOME
cd frontend
bash dev.sh build ohos                               # default: Release + DevEco auto signing
bash dev.sh run-ohos                                 # install and run on a connected device
OHOS_CODESIGN=0 bash dev.sh build ohos               # compile-only check (unsigned, not installable)
```

See [frontend/README.md](frontend/README.md) for more details (manual signing, debug certificate / profile needed for `hdc` installs, dependency patches, etc.).

## Configuration

The config file defaults to `<data dir>/config.yaml`; see [config.example.yaml](config.example.yaml).

| Setting | Description |
|---------|-------------|
| `scheme.addr` | Listen address, default `127.0.0.1` |
| `scheme.port` | Listen port, default `10998` |
| `db.type` | `sqlite3` (default) or `postgres` |
| `db.name` | SQLite file name or PostgreSQL database name |
| `db.addr` / `db.port` / `db.user` / `db.password` | PostgreSQL connection settings (not needed for SQLite) |
| `log.logger.filename` / `log.level` | Log file and level |
| `cors.allow_origins` / `allow_methods` / `allow_headers` | CORS settings |
| `auth.jwt_secret` | JWT signing secret; set a long random string. If left empty, a random value is generated on each start, invalidating old tokens after a restart |
| `auth.jwt_expire_hours` | Token lifetime in hours, default 720 (30 days) |
| `auth.local_login_enabled` | Local password login switch; defaults to off when OIDC is enabled and this is not set explicitly |
| `auth.oidc.*` | Optional OIDC login settings |
| `mcp.*` | MCP endpoint switch, write permission, timeout, and rate limit |
| `agent.*` | AI assistant model settings (configured server-side) |
| `amap.*` | Optional Amap Web Service key for reverse geocoding of track points |

- The example config uses SQLite by default (zero setup); switch to PostgreSQL when needed.
- Tables are migrated automatically on startup; no manual SQL is required.
- Accounts are not created from the config file, so passwords are never written to `config.yaml`.

## Authentication and accounts

- Accounts live in the `users` table: bcrypt password hashes and self-signed HS256 JWTs.
- Registration is disabled; accounts are created with `./homekeeper -d ./data user add` or by the first OIDC login.
- Changing / resetting a password invalidates all tokens issued for that user (the current device receives a new token).
- `user delete` hard-deletes all business data of that user in one transaction; **this cannot be undone**.

### Authentik / OIDC

Set `auth.oidc.enabled: true` to log in with any standard OIDC provider. Example for Authentik:

```yaml
auth:
  local_login_enabled: false
  oidc:
    enabled: true
    issuer: "https://auth.example.com/application/o/homekeeper/"
    client_id: "homekeeper"
    client_secret: "replace-with-oidc-client-secret"
    redirect_url: "https://homekeeper.example.com/auth/oidc/callback"
    scopes: ["openid", "profile", "email"]
    allowed_groups: ["homekeeper-users"]
    auto_create_users: true
    link_existing_by_username: true
```

- Create a dedicated Provider / Application for Homekeeper in Authentik and use `redirect_url` as the callback URL; to restrict access, bind the Application to a group or configure `allowed_groups` (the ID token must include the group claim).
- The first OIDC login links to a local user by `(issuer, subject)`; an existing local user with the same name and no link is linked automatically by default, otherwise a new account is created.
- Clients use the JWT issued by Homekeeper itself and never hold the OIDC provider token.
- When OIDC is enabled and `local_login_enabled` is not set explicitly, local password login is off by default; the CLI can still manage accounts. Set it to `true` explicitly to temporarily restore local password login.

## AI assistant and MCP

### Model configuration

Model settings live only in the `agent:` section of the server's `config.yaml` and are shared by all accounts; the app and `/web` are read-only. Restart the server after changing them.

```yaml
agent:
  provider: "deepseek"       # openai / deepseek / dashscope / moonshot / ... / anthropic / gemini / custom
  base_url: ""               # empty uses the provider default; for custom OpenAI-compatible endpoints use .../v1
  api_key: "sk-..."
  model: "deepseek-chat"     # must support function calling
  asr_model: ""              # optional: speech-to-text model
  vision: true               # allow image input
  auto_model: false
  max_rounds: 6
  timeout_seconds: 60
```

| Item | Description |
|------|-------------|
| Providers | Built-in OpenAI, DeepSeek, Qwen (DashScope), Moonshot, Zhipu, SiliconFlow, Volcano Ark, Baidu Qianfan, Tencent Hunyuan, OpenRouter, Groq, OpenCode Go, Ollama, Anthropic, Gemini, and custom |
| Base URL | Each `provider` has a default address; `base_url` overrides it. Use `/v1` for OpenAI-compatible and Anthropic endpoints, `/v1beta` for Gemini |
| Main model | Must support function calling / tool use |
| API key | Stored only in the config file; the API only reports whether it is set |
| Speech-to-text model | `whisper-1` / `gpt-4o-*-transcribe` for OpenAI-compatible services; native audio for Gemini; not supported for Anthropic |
| Vision | Allows receipt / payment screenshots when enabled; requires a vision-capable model |
| Auto model selection | See below |

The protocol depends on the provider: OpenAI-compatible uses `/chat/completions`, Anthropic uses `/v1/messages`, and Gemini uses `generateContent`. The server translates tool schemas into each provider's format; the model only selects tools and fills in arguments, while amount conversion, account / category matching, and inventory deduction are handled server-side.

Voice: the client records 16 kHz mono WAV and the server transcribes it; microphone access on the Web requires HTTPS (`localhost` excepted). Up to 4 images are allowed; the client uploads originals (10 MB per image, 12 MB total); list thumbnails are generated server-side.

Only receipts are recognized: images are stored as attachments by default; to recognize one, write `ocr:n` in the message to pick the image, e.g. "record this receipt ocr:1". Use `ocr:1,3` for multiple images.

Images uploaded in an AI turn are attached automatically to transactions and items created in that turn (the first image of an item becomes its cover); you can also attach images manually from the transaction / item detail page.

### Auto model selection

With `agent.auto_model: true`, the server reads the provider's model list with the main model and assigns models by task layer (re-run with "Analyze models again" in the UI):

| Layer | Task | Preference |
|-------|------|------------|
| L1 | Intent routing | Cheap, fast small model |
| L2 | Entity alignment (account / category / tag / item) | Model good at classification and semantic matching, or an embedding model |
| L3 | Slot extraction / regular execution | General model with tool calling |
| L4 | Long sentences, images, complex conversations, and receipts | More capable main model |

Results are cached per account on the server (no re-computation when switching devices), and the UI shows which model each layer uses. If the division returned by the main model is unavailable, it falls back by model-name rules. When unchecked, only the configured main model is used, with no extra layered calls.

### Built-in `/web`

The server ships a lightweight Web UI at `http://<host>:<port>/web`. Log in with an app account (HttpOnly cookie) to view inventory, chat with the AI, and inspect the current model configuration (read-only; configured server-side).

### MCP endpoint

The same tools are exposed as an MCP endpoint for external clients such as Claude Desktop or a custom voice assistant; the in-app AI chat does not use this endpoint and needs no address or token setup.

```yaml
mcp:
  path: /mcp
  allow_write: false        # external clients are read-only by default
  call_timeout_seconds: 30
  token_rate_per_minute: 120
  # allow_origins: ["http://localhost:3000"]   # only needed for browser clients
```

Write operations from external clients require **two switches**: `mcp.allow_write` and `--write` on the token itself. The in-app AI uses the login session and is not affected by these switches.

```bash
./homekeeper -d ./data mcp token add --user 1 --name voice --write
./homekeeper -d ./data mcp token list
./homekeeper -d ./data mcp token revoke 3
```

The plaintext token is shown only once at creation; only its SHA-256 is stored. Tokens can be revoked individually, effective immediately.

```json
{
  "mcpServers": {
    "homekeeper": {
      "type": "http",
      "url": "http://<host>:<port>/mcp",
      "headers": { "Authorization": "Bearer mt_xxx" }
    }
  }
}
```

Both modern (stateless, `2026-07-28`) and legacy (`initialize` handshake, `2025-11-25` / `2025-06-18`) protocols are supported.

### Built-in tools

<details>
<summary>Show the AI / MCP tool list</summary>

| Tool | Read / Write | Description |
|------|--------------|-------------|
| `list_accounts` | Read | Accounts, balances, and usage in the last 30 days |
| `query_spending` | Read | Income / expense totals for a range |
| `list_transactions` | Read | Individual transactions (filter by account / category / type / date) |
| `list_categories` / `list_tags` | Read | Categories and tags |
| `list_recurring_tasks` | Read | Recurring tasks |
| `deal_summary` / `list_deals` | Read | Deal summary and list |
| `inventory_search` / `inventory_detail` | Read | Inventory list; lots and ledger of one item |
| `check_before_buy` / `expiring_soon` | Read | Duplicate check before buying; expiring items |
| `list_receipts` | Read | Receipts awaiting confirmation |
| `log_expense` | Write | Record an expense / income; supports `account_hint`, tags, and automatic account selection |
| `transfer_money` | Write | Transfer between accounts |
| `create_account` / `update_account` | Write | Create / update an account |
| `create_category` / `create_tag` | Write | Create a category / tag |
| `update_category` | Write | Rename a category or change its color / icon |
| `delete_category` / `delete_tag` | Write | Delete a category / tag (transactions are cleared / associations removed) |
| `update_transaction` / `delete_transaction` | Write | Update / delete a transaction |
| `create_recurring_task` / `delete_recurring_task` | Write | Recurring entries |
| `create_deal` / `settle_deal` | Write | Create and settle deals |
| `log_purchase` | Write | Purchase / receipt with multiple lines; saved as a draft by default |
| `confirm_receipt` | Write | Confirm a draft into transactions (idempotent) |
| `delete_receipt` | Write | Delete an unposted draft receipt |
| `log_consume` / `log_adjust` | Write | Consume inventory (FIFO); stock adjustment |
| `set_lot_state` | Write | Lot states such as lent / returned / discarded / given away / retired |
| `set_expiry` / `move_item` | Write | Expiry date and storage location |
| `note_search` | Read | Search notes by keyword (optionally within a notebook) |
| `note_create` | Write | Create a note (text / to-do); to-dos prefer the built-in to-do notebook when no notebook is specified |

</details>

`log_purchase` treats a purchase as a document: the total and line items are stored separately, and the totals are validated when both are present. A draft creates no transactions until confirmed. With `stock=true`, line items become inventory lots, so the transaction and inventory share the same document.

Inventory follows the same rules as accounting: tools only validate arguments and call services; FIFO deduction, stock differences, and expiry checks all happen server-side. In `log_consume`, `all=true` means "none left / finished", so the model should not estimate quantities itself; `log_adjust` takes the **actual quantity**, not a delta; when `set_lot_state` enters discarded / given away / expired / lost / retired, the lot quantity is zeroed and a negative ledger entry is written; lending only changes the state without touching quantity, and the lot can be consumed again after it is returned.

Design choices: amounts are in **yuan** (not cents); categories and accounts are matched **by name**, and when nothing or multiple entries match, candidates are returned so the model can ask the user instead of guessing. If the user gives no account, `log_expense` tries clues from the message first, then the most-used account in the last 30 days, and finally asks the user.

### Safe defaults

- Read-only MCP tokens cannot see or call write tools.
- The in-app AI uses the login JWT, and conversations are isolated per account; model keys exist only in the server config file, and the API only reports whether they are set.
- Audit logs record only tool names, timestamps, and locating information such as category / account names — **never amounts or notes**.
- Expose the MCP endpoint only inside your network or behind a protected gateway, not directly to the public internet.

## Optional integrations

### Storing attachments in PFM

Attachments are stored in the local data directory by default. Each user can fill in their [PFM](https://github.com/jenken827/pfm) (Personal File Manager; [GitCode mirror](https://gitcode.com/jenken827/pfm)) address and directory prefix under Settings → PFM Storage in the client and complete authorization in the browser:

- Homekeeper stores the user's own app credentials only after receiving the authorization result; credentials are encrypted with an instance-level AES-GCM key and stored in the database.
- Users who have not connected PFM keep using the local attachment directory; once connected, new attachments go to PFM first, and upload failures fall back to local storage with a pending-sync flag, retried on the next read.
- Authorization on the PFM side uses the currently logged-in PFM user and creates an app credential under the specified prefix directory, scoped to that subtree.
- Disconnecting only deletes the locally saved credential; to revoke access completely, remove the `homekeeper` credential under Settings → App Credentials in PFM. Old attachments already stored in PFM cannot be read after disconnecting until you reconnect.
- Migrating existing attachments (batched and re-runnable; connect first):

```bash
./homekeeper -d ./data pfm migrate --user alice --dry-run      # see how much would be moved
./homekeeper -d ./data pfm migrate --user alice                # move and backfill pointers (local copies kept)
./homekeeper -d ./data pfm migrate --user alice --purge-local  # remove local copies after migrating
./homekeeper -d ./data pfm prune-local --user alice            # clean up migrated local copies (--dry-run only counts)
```

### Location tracking and Amap reverse geocoding

Location tracking only runs in the foreground: it takes the current location when the app opens and appends track points as you move in the foreground; pausing on background / lock screen and catching up on return to the foreground. On the Web it only records while the page is open.

- The client uploads WGS-84 only; the server stores both WGS-84 and derived GCJ-02. The OSM map uses WGS-84 and Amap reverse geocoding uses GCJ-02.
- Track points are written to an encrypted local queue, kept on weak networks, and uploaded in batches when online; the server is idempotent by `(user_id, client_point_id)`.
- The map uses OpenStreetMap by default, and its attribution must be kept. The Amap Web Service key is only used for reverse geocoding when a user opens a point, and the result is cached for that point.
- Android / iOS only request "while in use" location permission; macOS uses the system location authorization; Web location requires HTTPS (`localhost` excepted).
- Without an Amap key, location capture, both coordinates, and the OSM map keep working; only address lookup is disabled.

Configure the **Web Service** key from the Amap open platform in the `amap:` section of `config.yaml` (server-side, not exposed to the frontend, no digital signature needed):

```yaml
amap:
  web_service_key: ""
  base_url: "https://restapi.amap.com"
```

> The Amap Web Service key is not interchangeable with JS API / Android / iOS keys; OSM is currently the only interactive basemap, and Amap is used only for reverse geocoding.

## Deployment

The server is a single binary plus a data directory; the frontend is a static site.

### Backend

1. Run `bash dev.sh build` to produce `./homekeeper` (with the Git version injected).
2. Deploy the binary, `config.yaml`, and the data directory to the target host; pass the data directory with `-d`.
3. Run it under systemd / supervisor / a container or similar. The data directory holds the database, attachments, and logs, so persist and back it up regularly.
4. It listens on `127.0.0.1:10998` by default; change `scheme.addr` if it must listen publicly, or better, keep it behind a reverse proxy.

### Frontend (Web)

1. Inject the API URL at build time: `WEB_API_BASE_URL=https://api.example.com bash dev.sh build web`.
2. Publish `frontend/build/web` as a static site with HTTPS and compression (gzip / brotli) enabled.
3. Routing uses hash mode, so no SPA fallback is needed.
4. When frontend and backend are on different origins, add the frontend origin to the backend's `cors.allow_origins`.
5. The reverse proxy must forward the original `Host` and `X-Forwarded-Proto`.

### Database and security

- SQLite (`db.type: sqlite3`) is the default with zero setup; switch to PostgreSQL (`db.type: postgres`) if needed.
- Tables are migrated automatically on startup.
- Set `auth.jwt_secret` to a long random string.
- Do not expose the MCP endpoint directly to the public internet; keep it inside your network or behind a protected gateway.
- Back up the data directory and database regularly.

## Known limitations

- The Web app uses the mobile layout (bottom navigation); there is no responsive `NavigationRail` for wide screens yet.
- No budgets, multi-currency support, or data import / export / backup UI.
- Notes do not support offline writes (they require a server connection to open and save).
- Schedule reminders are an in-app list; there are no system push or local notifications.
- Note voice is 16 kHz mono WAV; files are "download and save" rather than handed directly to a system app.
- Inventory categories are path values such as `food/noodle`, and locations are free text.
- No expiry push or shopping list; expiring / out-of-stock items are viewed through filters and lists in Inventory.
- HarmonyOS only supports HarmonyOS NEXT (5.x and above / API 17+).

## Contributing

Issues and suggestions are welcome. Please open an issue before a pull request; keep changes focused and update the relevant documentation.

## License

This project is released under the [GNU Affero General Public License v3.0](LICENSE) (AGPL-3.0).

If you modify this project and make it available to users over a network, AGPL-3.0 requires you to offer those users the corresponding source code.
