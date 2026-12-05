-- Run once in the Supabase SQL editor (or psql).

CREATE TABLE IF NOT EXISTS employees (
  id            SERIAL PRIMARY KEY,
  first_name    TEXT NOT NULL,
  last_name     TEXT NOT NULL,
  email         TEXT NOT NULL,
  password_hash TEXT NOT NULL,
  phone         TEXT NOT NULL DEFAULT '',
  address       TEXT NOT NULL DEFAULT '',
  photo_path    TEXT,
  created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS employees_email_key ON employees (lower(email));

-- Configuration: the skills an employee can pick from.
CREATE TABLE IF NOT EXISTS skill_options (
  id   SERIAL PRIMARY KEY,
  name TEXT NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS employee_skills (
  employee_id INT NOT NULL REFERENCES employees (id) ON DELETE CASCADE,
  skill_id    INT NOT NULL REFERENCES skill_options (id),
  PRIMARY KEY (employee_id, skill_id)
);

-- One row per changed field.
CREATE TABLE IF NOT EXISTS profile_changes (
  id          SERIAL PRIMARY KEY,
  employee_id INT NOT NULL REFERENCES employees (id) ON DELETE CASCADE,
  field       TEXT NOT NULL CHECK (field IN ('phone', 'email', 'address', 'skills', 'photo')),
  old_value   TEXT,
  new_value   TEXT,
  changed_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS profile_changes_employee_time ON profile_changes (employee_id, changed_at DESC);

-- The API talks to the DB directly, not through Supabase's REST API: keep these tables off it.
ALTER TABLE employees       ENABLE ROW LEVEL SECURITY;
ALTER TABLE skill_options   ENABLE ROW LEVEL SECURITY;
ALTER TABLE employee_skills ENABLE ROW LEVEL SECURITY;
ALTER TABLE profile_changes ENABLE ROW LEVEL SECURITY;

-- Seed ------------------------------------------------------------------------

INSERT INTO skill_options (name) VALUES
  ('Go'), ('React'), ('Flutter'), ('CI/CD'), ('TypeScript'), ('Docker'), ('PostgreSQL')
ON CONFLICT (name) DO NOTHING;

-- login: somchai@example.com / password
INSERT INTO employees (first_name, last_name, email, password_hash, phone, address)
SELECT 'สมชาย', 'ใจดี', 'somchai@example.com',
       '$2a$10$21exV2aNqqUUNI9PY.C76eCye9cfHFY5ZxYuel8OU0UDrFV7pl3Ee',
       '0812345678', '99 ถ.พระราม 4 แขวงรองเมือง เขตปทุมวัน กรุงเทพฯ 10330'
WHERE NOT EXISTS (SELECT 1 FROM employees WHERE email = 'somchai@example.com');

INSERT INTO employee_skills (employee_id, skill_id)
SELECT e.id, s.id FROM employees e, skill_options s
WHERE e.email = 'somchai@example.com' AND s.name IN ('Go', 'React')
ON CONFLICT DO NOTHING;
