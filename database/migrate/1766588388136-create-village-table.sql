CREATE TABLE villages (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	code CHAR(10) NOT NULL UNIQUE,
    district_code CHAR(7) NOT NULL,
	name TEXT NOT NULL,
	meta TEXT,
	FOREIGN KEY (district_code) REFERENCES districts(code) ON DELETE RESTRICT ON UPDATE CASCADE
);
CREATE INDEX idx_villages_district_code ON villages (district_code);
CREATE INDEX idx_villages_name ON villages (name);
