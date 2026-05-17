CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE IF NOT EXISTS exams (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    code            VARCHAR(32) NOT NULL,
    language        VARCHAR(8) NOT NULL,
    level           VARCHAR(32),
    name_vi         TEXT,
    name_en         TEXT,
    name_ja         TEXT,
    name_zh         TEXT,
    duration_min    INT DEFAULT 0,
    question_count  INT DEFAULT 0,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_exam_code ON exams(code);
CREATE INDEX IF NOT EXISTS idx_exam_language ON exams(language);
CREATE INDEX IF NOT EXISTS idx_exam_level ON exams(level);

CREATE TABLE IF NOT EXISTS exam_attempts (
    id          UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    exam_id     UUID NOT NULL REFERENCES exams(id) ON DELETE CASCADE,
    user_id     UUID NOT NULL,
    score       NUMERIC(5,2),
    started_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    finished_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_attempt_user ON exam_attempts(user_id);
CREATE INDEX IF NOT EXISTS idx_attempt_exam ON exam_attempts(exam_id);
