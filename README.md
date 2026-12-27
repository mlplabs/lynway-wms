# Lynway WMS (v1.0-alpha)

[Русская версия](README_ru.md) | [Website](https://lynway.org) | [Documentation](https://docs.lynway.org)

**A lightweight, open-source Warehouse Management System built for teams that have outgrown basic inventory tracking—without the cost and complexity of Enterprise WMS.**

This repository contains the **Community Edition (CE)** — the open-source backend of Lynway WMS, distributed under the **AGPLv3** license (see [LICENSE](LICENSE)).

> **Status:** Active development towards `v1.0-alpha`. Star this repository or watch releases to follow progress.

---

## Why Lynway WMS?

**Lynway WMS is built around Progressive Complexity (Zero-Config Start):**
* **Operational from minute one.** Deploy the service, add a basic item list, and start receiving and shipping immediately.
* **No rigid blockers.** Don't have bin locations mapped out yet? Track stock at the warehouse level. Add racks and bin rules later when your operation actually needs them.
* **Missing product dimensions/weights?** No problem—run without volume constraints until you're ready for capacity planning.
* **Built from first principles.** Designed by an engineer with real enterprise WMS deployment background, stripped of legacy bloat and unused features.

---

## Tech Stack & Architecture

* **Backend:** Go (`database/sql`, `lib/pq`, `golang-migrate` with `embed.FS`)
* **Database:** PostgreSQL 16 (`pg_trgm`, `JSONB`)
* **Clients (in progress):**
    * **Android App:** QR/Barcode scanning, container inspection, stock lookup, and internal moves.
    * **Vue 3 SPA:** Web UI for receiving, smart search, and topology management.
    * **CUPS Print Agent:** Local daemon syncing CUPS printers and processing label print jobs.

---

## Quick Start (Development)

**Prerequisites:** Go 1.22+, Docker, Node.js 18+ (for building the embedded Web UI).

1. Clone the repository and start the database in Docker:
   ```bash
   docker compose up -d
   ```
   *(If Docker requires root privileges, use `sudo docker compose up -d`.)*

2. Create a `.env` file in the repository root:
   ```env
   DB_HOST=localhost
   DB_PORT=5001
   DB_USERNAME=wms_user
   DB_PASSWORD=wms_pass
   DB_NAME=wms_db
   ```

3. Build the Web UI and run the service (tables and initial seed data are created automatically on first startup):
   ```bash
   make run
   ```
   *(This automatically runs `npm ci && npm run build` for the frontend and starts the Go backend.)*

   Default administrator credentials: `admin` / `admin`.

**Endpoints after startup:**
* **Web UI:** http://localhost:8128/
* **Swagger UI:** http://localhost:8128/api/v1/docs/index.html
* **Health check:** http://localhost:8128/health

---

## Product Editions (Open Core)

| Edition | Code | License | Location |
| :--- | :--- | :--- | :--- |
| **Community Edition** | Open Source | AGPLv3 | This repository |
| **Business** | Closed Source | Commercial | Private repository |
| **Cloud** | Closed Source | SaaS / Commercial | Private repository |

The paid editions (**Business** and **Cloud**) are developed in a private repository to fund long-term maintenance and core development, while keeping the self-hosted **Community Edition** free and fully functional for small businesses.

### How we develop without edition conflicts

1. **Shared core.** The CE repository is the source of truth for base logic. Business/Cloud are built on top of it as an overlay, not as a fork with separate branches.
2. **Private repo + synchronization.** The enterprise repository consumes CE code (submodule or allowlist-based sync script). Paid modules live only there and never end up on GitHub.
3. **Build tags.** Commercial code is isolated with `//go:build enterprise`; such files are simply ignored by the compiler in CE builds. Extension points are interfaces and a registry: in CE the registry is empty.
4. **CI guarantee of CE purity.** CI in this repository builds and tests the binary **without** the `enterprise` tag — this prevents proprietary code from leaking into the open build.
5. **CLA.** CE contributors sign a Contributor License Agreement so we retain dual-licensing rights (ability to include their code in Business/Cloud).

---

## Roadmap Status (v1.0-alpha)

* [x] Core database schema
* [x] Database auto-creation, embedded migrations (`golang-migrate`), and initial seeding
* [x] Append-only ledger engine (`storage`) and zone/cell restriction checks
* [x] Nested container math (`containers`: nest, unnest, deep inspection)
* [x] Item resolution service ("Find, Clone or Create" + `pg_trgm`)
* [ ] Stabilize REST API and complete Android / Web UI / CUPS Print Agent flows

---

## Community & Follow Progress

* **GitHub Discussions / Issues:** Feel free to open an issue to suggest features, report bugs, or share your warehouse workflow pains.
* **Devlog (in Russian):** Follow the behind-the-scenes build log on Telegram *(insert your Telegram channel link here)*.

---

## Support the Project

I am currently the sole developer maintaining and improving this project in my free time. If you find it useful, any contribution would greatly help and motivate me to keep building new features, fixing bugs, and maintaining the codebase.

**Crypto Donation:**
* **Coin:** USDT
* **Network:** TRC-20 (TRON)
* **Address:** `TDHGge24JKkHESdwgmTa6YtQ8ehR5oB3Yh`

> **Important:** Please make sure to send funds via the **TRC-20** network only, otherwise they will be permanently lost. Thank you for your support!
