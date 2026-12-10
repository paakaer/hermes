-- Things the house needs. status: 'low' (running low), 'out', 'bought'.
CREATE TABLE items (
    id                     INTEGER PRIMARY KEY AUTOINCREMENT,
    name                   TEXT    NOT NULL,
    status                 TEXT    NOT NULL CHECK (status IN ('low', 'out', 'bought')),
    added_by_email         TEXT    NOT NULL,
    added_by_name          TEXT    NOT NULL,
    created_at             INTEGER NOT NULL, -- unix milliseconds
    status_changed_by_name TEXT    NOT NULL,
    status_changed_at      INTEGER NOT NULL
);
CREATE UNIQUE INDEX items_name_idx ON items (lower(name));
CREATE INDEX items_status_idx ON items (status, status_changed_at);

-- One row per purchase, written whenever an item is marked bought.
-- Nothing reads it yet: the "memory" step of the roadmap needs the history.
CREATE TABLE purchases (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    item_id         INTEGER REFERENCES items (id) ON DELETE SET NULL,
    item_name       TEXT    NOT NULL,
    bought_by_email TEXT    NOT NULL,
    bought_by_name  TEXT    NOT NULL,
    bought_at       INTEGER NOT NULL
);
CREATE INDEX purchases_item_idx ON purchases (item_id);
