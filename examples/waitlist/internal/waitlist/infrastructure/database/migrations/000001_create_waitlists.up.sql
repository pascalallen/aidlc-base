CREATE TABLE waitlists (
    id          CHAR(26)    PRIMARY KEY,
    name        TEXT        NOT NULL,
    capacity    INTEGER     NOT NULL CHECK (capacity >= 1),
    created_at  TIMESTAMPTZ NOT NULL,
    modified_at TIMESTAMPTZ NULL
);
