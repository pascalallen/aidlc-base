CREATE TABLE entries (
    id          CHAR(26)    PRIMARY KEY,
    waitlist_id CHAR(26)    NOT NULL REFERENCES waitlists (id),
    email       TEXT        NOT NULL,
    status      TEXT        NOT NULL CHECK (status IN ('waiting', 'promoted')),
    joined_at   TIMESTAMPTZ NOT NULL,
    promoted_at TIMESTAMPTZ NULL,
    created_at  TIMESTAMPTZ NOT NULL,
    modified_at TIMESTAMPTZ NULL
);

CREATE UNIQUE INDEX entries_waitlist_email_key ON entries (waitlist_id, email);

CREATE UNIQUE INDEX entries_waitlist_joined_at_key ON entries (waitlist_id, joined_at);
