# BREXITRADE — Storefront & ERP / CRM Web Application

Full-stack B2B/B2C IT equipment & appliances storefront and hidden ERP/CRM admin system for **ТОВ «БРЕКЗІТ ТРЕЙД» (BREXITRADE)**.

## Tech Stack
- **Frontend**: SvelteKit (Svelte 5 + `@sveltejs/adapter-node`), Tailwind CSS, Lucide Icons, SheetJS (`xlsx`)
- **Backend**: Go (`net/http` standard library router, `jmoiron/sqlx`, `golang-migrate/migrate/v4`, `lib/pq`)
- **Database**: PostgreSQL 16 (with automatic SQL schema & demo seed migrations on startup)
- **Containerization**: Docker & Docker Compose

## Preserved Features
1. **Storefront & Dynamic Design**:
   - Dynamic Hero banner, typography (`Inter`, `Montserrat`, `Roboto`, `Manrope`, `Rubik`), font size (`14px`–`19px`), accent themes, background themes, and contacts managed from the Admin Cabinet.
   - Category & subcategory filtering (top pills + sidebar tree), condition filter (`Усі`, `Вживані`, `Нові`), discount-only filter (`🔥 Акційні зі знижкою`), live search, and 5 sort modes.
   - Product detail modal with image gallery, **Device Testing Passport** (`Паспорт тестування пристрою`), **B2B Quantity Pricing** (`1–2 шт.`, `3–4 шт. -5%`, `5+ шт. ОПТ B2B`), and **Pre-purchase Upgrade Configurator**.
   - Slide-over Cart Drawer & Checkout form with automatic stock deduction, cost/profit snapshot, and CRM customer synchronization.
2. **Hidden Admin Cabinet (PIN-protected, zero public admin buttons)**:
   - **Secret Entry #1**: Type `/admin` or `admin` into the main storefront search bar.
   - **Secret Entry #2**: Click 3 times within 1.5 seconds on `© 2026 BREXITRADE` in the footer.
   - **Default Admin PIN**: `24302697` (configurable via `ADMIN_PIN` environment variable). Backend verifies the PIN and issues an HMAC-SHA256 signed bearer token; public endpoints never expose internal purchase/shipping/repair cost or profit fields.
3. **6 ERP / CRM Admin Modules**:
   - `📦 База товарів та Склад`: Full inventory CRUD, live duplicate SKU detection, Canvas image compression (`720px` JPEG) + URL photos, internal cost breakdown (`Закупка + Доставка + Ремонт`) & live margin calculator, bulk discount %, full PostgreSQL **Database Backup & Restore (`.json`)**, and real **Excel (`.xlsx` / `.csv`)** full/partial export, template download, and import with SKU conflict resolution (`skip` vs `overwrite`).
   - `🗂️ Категорії та підкатегорії`: Category & subcategory CRUD with safe product reassignment on category deletion and automatic product updates on subcategory rename.
   - `🛒 Замовлення`: Order management, status updates, TTN/manager notes, jump-to-CRM card, Excel export, and **instant buyer purchase history** matched automatically by last 9 phone digits, full name, or surname.
   - `👥 Покупці (CRM)`: Customer profiles with LTV, average check, net profit, loyalty/VIP badges, inline manager notes, full purchase history table, SKU/item purchase search, and Excel export.
   - `🎨 Дизайн та Головна`: Visual editor with live interactive Hero preview, texts, contacts, Google Fonts, font size slider, color palettes, and Hero background uploader/presets.
   - `📊 Статистика та Прибуток`: Period analytics (`Сьогодні`, `7 днів`, `30 днів`, `90 днів`, `Весь час`, custom `Від — До`), order status scopes, daily Revenue vs Net Profit bar chart, Top-selling vs Least-selling/frozen-capital rankings, per-SKU expense editor with retroactive order profit sync, and 2-sheet Excel financial report export.

## Quick Start with Docker Compose

```bash
cp .env.example .env
docker compose up --build -d
```

- **Storefront & Admin UI**: http://localhost:3000
- **Go REST API**: http://localhost:8080/api/health

## Local Development (Without Docker for App Services)

1. Start PostgreSQL (e.g. `docker compose up -d postgres`).
2. Run the Go API (applies migrations automatically on startup):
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
