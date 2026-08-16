CREATE TABLE IF NOT EXISTS medicines (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    purpose TEXT NOT NULL DEFAULT '',
    expiry_date TEXT NOT NULL,
    storage_location TEXT NOT NULL DEFAULT '',
    quantity INTEGER NOT NULL DEFAULT 0 CHECK (quantity >= 0),
    notes TEXT NOT NULL DEFAULT '',
    is_near_expiry INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_medicines_expiry_date ON medicines (expiry_date);

CREATE INDEX IF NOT EXISTS idx_medicines_storage_location ON medicines (storage_location);
