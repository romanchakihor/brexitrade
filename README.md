# BREXITRADE — Storefront & ERP / CRM Web Application

Full-stack B2B/B2C IT equipment & appliances storefront and hidden ERP/CRM admin system for **ТОВ «БРЕКЗІТ ТРЕЙД» (BREXITRADE)**.

## Tech Stack
- **Frontend**: SvelteKit (Svelte 5 + `@sveltejs/adapter-node`), Tailwind CSS, Lucide Icons, SheetJS (`xlsx`), `html5-qrcode`
- **Backend**: Go (`net/http` standard library router, `jmoiron/sqlx`, `golang-migrate/migrate/v4`, `lib/pq`, `golang.org/x/crypto/bcrypt`)
- **Database**: PostgreSQL 16 (with automatic SQL schema & demo seed migrations on startup)
- **Containerization**: Docker & Docker Compose

## Key Features
1. **Storefront & Dynamic Design**:
   - Dynamic Hero banner, typography (`Inter`, `Montserrat`, `Roboto`, `Manrope`, `Rubik`), font size (`14px`–`19px`), accent themes, background themes, and contacts managed from the Admin Cabinet.
   - Category & subcategory filtering (top pills + sidebar tree), condition filter (`Усі`, `Вживані`, `Нові`), discount-only filter (`🔥 Акційні зі знижкою`), live search (by name, SKU, specs, barcode, or QR code), and 5 sort modes.
   - Product detail modal with image gallery, **Device Testing Passport** (`Паспорт тестування пристрою`), **B2B Quantity Pricing** (`1–2 шт.`, `3–4 шт. -5%`, `5+ шт. ОПТ B2B`), and **Pre-purchase Upgrade Configurator**.
   - Slide-over Cart Drawer & Checkout form with automatic stock deduction, cost/profit snapshot, and CRM customer synchronization.
2. **Hardened Hidden Admin Cabinet & Multi-User RBAC**:
   - **Secret Entry #1**: Type `/admin` or `admin` into the main storefront search bar.
   - **Secret Entry #2**: Click 3 times within 1.5 seconds on `© 2026 BREXITRADE` in the footer.
   - **Security**: Zero hardcoded PINs or token secrets in source code. Credentials live only in local `.env` (`ADMIN_INITIAL_USERNAME`, `ADMIN_INITIAL_PASSWORD`, `TOKEN_SECRET`). Passwords are stored exclusively as **`bcrypt`** hashes in PostgreSQL (`admin_users`), sessions use HMAC-SHA256 tokens (`HttpOnly` cookie + Bearer), and failed logins trigger **Brute-Force IP Lockout** (15-minute block after 5 failed attempts).
   - **Multi-Admin & Granular Staff Permissions**: Add multiple admins, sales managers, content editors, or warehouse staff with individual permissions (`products_manage`, `costs_view`, `categories_manage`, `orders_manage`, `crm_manage`, `design_manage`, `analytics_view`, `users_manage`). Users without `costs_view` cannot see purchase/shipping/repair costs or net profit in either API responses or UI.
3. **7 ERP / CRM Admin Modules**:
   - `📦 База товарів та Склад`: Full inventory CRUD, **QR Code & Barcode Scanner** (live camera via `html5-qrcode`, photo/image scan, and USB/Bluetooth laser scanner input; optional `barcode` and `qr_code` storage in PostgreSQL + quick stock `±1`), live duplicate SKU detection, Canvas image compression (`720px` JPEG) + URL photos, internal cost breakdown & live margin calculator, bulk discount %, full PostgreSQL **Database Backup & Restore (`.json`)**, and real **Excel (`.xlsx` / `.csv`)** full/partial export, template download, and import with SKU conflict resolution (`skip` vs `overwrite`).
   - `🗂️ Категорії та підкатегорії`: Category & subcategory CRUD with safe product reassignment on category deletion and automatic product updates on subcategory rename.
   - `🛒 Замовлення`: Order management, status updates, TTN/manager notes, jump-to-CRM card, Excel export, and **instant buyer purchase history** matched automatically by last 9 phone digits, full name, or surname.
   - `👥 Покупці (CRM)`: Customer profiles with LTV, average check, net profit, loyalty/VIP badges, inline manager notes, full purchase history table, SKU/item purchase search, and Excel export.
   - `🎨 Дизайн та Головна`: Visual editor with live interactive Hero preview, texts, contacts, Google Fonts, font size slider, color palettes, and Hero background uploader/presets.
   - `📊 Статистика та Прибуток`: Period analytics (`Сьогодні`, `7 днів`, `30 днів`, `90 днів`, `Весь час`, custom `Від — До`), order status scopes, daily Revenue vs Net Profit bar chart, Top-selling vs Least-selling/frozen-capital rankings, per-SKU expense editor with retroactive order profit sync, and 2-sheet Excel financial report export.
   - `🛡️ Користувачі та Доступи`: Multi-admin & employee account management, 1-click role presets, granular permission checkboxes, strong password generator, and self-service password change.

## Quick Start with Docker Compose

1. Copy `.env.example` to `.env` and set your own strong `ADMIN_INITIAL_PASSWORD` and random `TOKEN_SECRET`:
   ```bash
   cp .env.example .env
   docker compose up --build -d
   ```
2. Open:
   - **Storefront & Admin UI**: http://localhost:3000
   - **Go REST API**: http://localhost:8080/api/health

## Local Development (Without Docker for App Services)

1. Configure `.env` in the repository root and start PostgreSQL.
2. Run the Go API (applies SQL migrations and seeds the initial admin user automatically on startup):
   ```bash
   cd backend
   go mod tidy
   go run ./cmd/server
   ```
3. Run the SvelteKit dev server:
   ```bash
   cd frontend
   npm install
   npm run dev
   ```
   Open http://localhost:5173.

## GitHub Actions CI/CD (`.github/workflows/ci-cd.yml`)

Every push or pull request to `main` automatically runs:
1. **`backend-ci`**: `go vet`, `go test -race`, Linux binary build, and live PostgreSQL 16 migration + `/api/health` & `/api/storefront` smoke test.
2. **`frontend-ci`**: `npm ci` and production SvelteKit (`@sveltejs/adapter-node`) bundle verification.
3. **`docker-publish`**: Validates `docker-compose.yml` and pushes `ghcr.io/<owner>/brexitrade-backend:latest` and `ghcr.io/<owner>/brexitrade-frontend:latest` to GitHub Container Registry.
4. **Automatic Server Deployment (2 supported modes for Fedora / Linux)**:
   - **Option A — Self-Hosted Runner on Home Server (no router port forwarding required)**:
     1. In GitHub → *Settings → Actions → Runners → New self-hosted runner* (Linux), install & start the service on Fedora.
     2. In *Settings → Secrets and variables → Actions → Variables*, add:
        - `USE_SELF_HOSTED_RUNNER` = `true`
        - `DEPLOY_PATH` = `/path/to/brexitrade` (folder containing `docker-compose.yml` and `.env`).
   - **Option B — Remote SSH Deploy**:
     In *Settings → Secrets and variables → Actions → Secrets*, add:
     - `SSH_HOST` (server IP or hostname)
     - `SSH_PORT` (optional, defaults to `22`)
     - `SSH_USER` (Linux username on Fedora)
     - `SSH_PRIVATE_KEY` (private Ed25519/RSA key authorized in `~/.ssh/authorized_keys`)
     - `DEPLOY_PATH` (folder on server, e.g. `/home/user/brexitrade`).
