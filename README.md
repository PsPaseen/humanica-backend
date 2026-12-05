# humanica-back

Go API for humanica-front. Uses Postgres (Supabase) and Supabase Storage for photos.

## Setup

1. In Supabase, run `db/schema.sql` in the SQL editor (it creates the tables and the login `somchai@example.com` / `password`).
2. In Supabase Storage, create a **public** bucket named `profile-photos`.
3. `cp .env.example .env` and fill in the values.
4. `go run .` → http://localhost:8080
5. In the frontend's `.env.local`, set `VITE_USE_MOCK=false`.

## Endpoints

| Method | Path | |
|---|---|---|
| POST | `/api/auth/login` | `{ email, password }` → `{ token, employee }` |
| GET | `/api/profile/{id}` | profile |
| GET | `/api/profile/{id}/history?days=7` | changes, newest first |
| GET | `/api/skills/options` | skill list |
| POST | `/api/upload/photo` | multipart `id`, `file` (JPG/PNG ≤ 2 MB) |
| POST | `/api/profile/update` | saves only changed fields, logs each one |

Every endpoint except login needs `Authorization: Bearer <token>`, and an employee can only read or edit their own profile.

## Layout

- `entities/` – types
- `repositories/` – SQL (pgx) and Supabase Storage
- `handlers/` – HTTP, validation, auth
