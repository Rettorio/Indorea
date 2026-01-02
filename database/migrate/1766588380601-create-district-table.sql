CREATE TABLE districts (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
	    code CHAR(7) NOT NULL UNIQUE,
	    city_code CHAR(4) NOT NULL,
		name TEXT NOT NULL,
		meta TEXT,
		FOREIGN KEY (city_code) REFERENCES cities(code) ON DELETE RESTRICT ON UPDATE CASCADE
);
CREATE INDEX idx_districts_city_code ON districts (city_code);
CREATE INDEX idx_districts_name ON districts (name);
