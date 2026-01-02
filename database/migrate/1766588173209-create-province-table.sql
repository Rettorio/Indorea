CREATE TABLE provinces (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    code CHAR(2) NOT NULL UNIQUE,
    name TEXT NOT NULL,
    meta TEXT
);
CREATE INDEX idx_province_name ON provinces (name);
