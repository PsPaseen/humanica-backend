# humanica-back

Go API for humanica-front. Uses Postgres (Supabase) and Supabase Storage for photos.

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
