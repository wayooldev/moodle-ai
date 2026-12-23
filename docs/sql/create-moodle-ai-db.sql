-- Alta de DB/rol moodle_ai en shared-postgres.
-- Sustituir CHANGE_ME_PASSWORD por el secreto del entorno. No commitear el valor real.
-- En la VPS el secreto vive en /root/postgres/app-passwords.env como moodle_ai_PASSWORD.
-- DATABASE_URL de runtime: postgres://moodle_ai:...@shared-postgres:5432/moodle_ai?sslmode=require

CREATE ROLE moodle_ai LOGIN PASSWORD 'CHANGE_ME_PASSWORD';
CREATE DATABASE moodle_ai OWNER moodle_ai;
GRANT ALL PRIVILEGES ON DATABASE moodle_ai TO moodle_ai;

\connect moodle_ai
CREATE EXTENSION IF NOT EXISTS pgcrypto;
