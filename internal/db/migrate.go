package db

type MigrationTable struct {
	Table string
	Query string
}

func NewMigrationTable(table, query string) *MigrationTable {
	return &MigrationTable{table, query}
}

func GetProvinceTableSchema() string {
	return `CREATE TABLE provinces (
			  id INTEGER PRIMARY KEY AUTOINCREMENT,
			  code CHAR(2) NOT NULL UNIQUE,
			  name TEXT NOT NULL,
			  meta TEXT)`
}

func GetCityTableSchema() string {
	return `CREATE TABLE cities (
			  id INTEGER PRIMARY KEY AUTOINCREMENT,
			  code CHAR(4) NOT NULL UNIQUE,
			  province_code CHAR(2) NOT NULL,
			  name TEXT NOT NULL,
			  meta TEXT,
			  FOREIGN KEY (province_code)
			    REFERENCES provinces(code)
			    ON DELETE RESTRICT
			    ON UPDATE CASCADE)`
}

func GetDistrictTableSchema() string {
	return `CREATE TABLE districts (
			  id INTEGER PRIMARY KEY AUTOINCREMENT,
			  code CHAR(7) NOT NULL UNIQUE,
			  city_code CHAR(4) NOT NULL,
			  name TEXT NOT NULL,
			  meta TEXT,
			  FOREIGN KEY (city_code)
			    REFERENCES cities(code)
			    ON DELETE RESTRICT
			    ON UPDATE CASCADE)`
}

func GetVillageTableSchema() string {
	return `CREATE TABLE villages (
			  id INTEGER PRIMARY KEY AUTOINCREMENT,
			  code CHAR(10) NOT NULL UNIQUE,
			  district_code CHAR(7) NOT NULL,
			  name TEXT NOT NULL,
			  meta TEXT,
			  FOREIGN KEY (district_code)
			    REFERENCES districts(code)
			    ON DELETE RESTRICT
				ON UPDATE CASCADE)`
}

func GetVillageTableIndexQuery() string {
	return `
		CREATE INDEX idx_villages_district_code ON villages (district_code);
		CREATE INDEX idx_villages_name ON villages (name);
		`
}

func GetDistrictTableIndexQuery() string {
	return `
	CREATE INDEX idx_districts_city_code ON districts (city_code);
	CREATE INDEX idx_districts_name ON districts (name);
	`
}

func GetCityTableIndexQuery() string {
	return `
	CREATE INDEX idx_cities_province_code ON cities (province_code);
	CREATE INDEX idx_cities_name ON cities (name);`
}

func GetProvinceTableIndexQuery() string {
	return `CREATE INDEX idx_province_name ON provinces (name)`
}
