CREATE TABLE cities (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    code CHAR(4) NOT NULL UNIQUE,
	province_code CHAR(2) NOT NULL,
	name TEXT NOT NULL,
	meta TEXT,
	FOREIGN KEY (province_code) REFERENCES provinces(code) ON DELETE RESTRICT ON UPDATE CASCADE
);
CREATE INDEX idx_cities_province_code ON cities (province_code);
CREATE INDEX idx_cities_name ON cities (name);
