CREATE TABLE IF NOT EXISTS tb_calendar (
    id          UUID PRIMARY KEY,
    name        VARCHAR(100) NOT NULL,
    description VARCHAR(500) NOT NULL DEFAULT '',
    color       CHAR(7) NOT NULL DEFAULT '#4f46e5',
    visibility_restricted BOOLEAN NOT NULL DEFAULT FALSE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (color ~ '^#[0-9a-fA-F]{6}$')
);

CREATE TABLE IF NOT EXISTS tb_calendar_role_access (
    calendar_id UUID NOT NULL REFERENCES tb_calendar(id) ON DELETE CASCADE,
    role_id UUID NOT NULL REFERENCES tb_identity_role(id) ON DELETE CASCADE,
    PRIMARY KEY (calendar_id, role_id)
);

CREATE TABLE IF NOT EXISTS tb_calendar_event (
    id          UUID PRIMARY KEY,
    calendar_id UUID NOT NULL REFERENCES tb_calendar(id) ON DELETE CASCADE,
    title       VARCHAR(200) NOT NULL,
    description VARCHAR(4000) NOT NULL DEFAULT '',
    location    VARCHAR(300) NOT NULL DEFAULT '',
    starts_at   TIMESTAMPTZ NOT NULL,
    ends_at     TIMESTAMPTZ NOT NULL,
    all_day     BOOLEAN NOT NULL DEFAULT FALSE,
    timezone    VARCHAR(64) NOT NULL DEFAULT 'UTC',
    recurrence  JSONB NOT NULL DEFAULT '{"frequency":"none"}'::jsonb,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (ends_at > starts_at)
);

CREATE INDEX IF NOT EXISTS idx_calendar_event_calendar_start
    ON tb_calendar_event (calendar_id, starts_at);
