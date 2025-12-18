package main

import (
	"database/sql"
	"fmt"
	"os"

	"github.com/sirupsen/logrus"

	_ "modernc.org/sqlite"
)

var (
	ConsoleLog = logrus.New()
	FileLog    = logrus.New()
)

type MigrationTable struct {
	Table string
	Query string
}

func NewMigrationTable(table, query string) *MigrationTable {
	return &MigrationTable{table, query}
}

func runMigrating(db *sql.DB) error {
	ConsoleLog.Info("Starting to migrate table schema into database : ")
	err := Migrating(db)
	if err != nil {
		return fmt.Errorf("error when migrating : %w", err)
	}
	return nil
}

func runSeeding(db *sql.DB) []error {
	ConsoleLog.Info("Starting to seeding area table with provided csv file : ")
	var errors []error
	err := Seeding(ProvinceTable, db)
	if err != nil {
		errors = append(errors, err)
	}
	err = Seeding(CityTable, db)
	if err != nil {
		errors = append(errors, err)
	}
	err = Seeding(DistrictTable, db)
	if err != nil {
		errors = append(errors, err)
	}
	err = Seeding(VillageTable, db)
	if err != nil {
		errors = append(errors, err)
	}
	return errors
}

func main() {
	fmt.Println("Hello Indorea!")
	initLogger()
	db, err := initDb()
	if err != nil {
		ConsoleLog.Error("Cannot initiate database : ", err)
		os.Exit(1)
	}
	err = runMigrating(db)
	if err != nil {
		ConsoleLog.Error(err)
		os.Exit(1)
	} else {
		ConsoleLog.Info("Table Schema Builded ✔")
	}
	errors := runSeeding(db)
	if len(errors) >= 1 {
		for i := range errors {
			ConsoleLog.Error(errors[i])
		}
	} else {
		ConsoleLog.Info("Indonesia Area table seeded ✔")
	}
	defer func() {
		if closeError := db.Close(); closeError != nil {
			fmt.Println("Error closing database", closeError)
			if err == nil {
				err = closeError
			}
		}
	}()
	ConsoleLog.Info("App ready to serve ✔")
}

func initLogger() {
	// Console logger
	ConsoleLog.SetOutput(os.Stdout)
	ConsoleLog.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: false,
		ForceColors:   true,
	})

	// File logger
	file, err := os.OpenFile("app.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		panic(err)
	}

	FileLog.SetOutput(file)
	FileLog.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: false,
		ForceColors:   false,
		PadLevelText:  true,
	})
}

func initDb() (*sql.DB, error) {
	file, err := os.OpenFile("database/app.db", os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		if os.IsExist(err) {
			FileLog.Info("[init_db]> database/app.db is created trying to connect..")
		} else {
			return nil, err
		}
	}
	file.Close()
	db, err := sql.Open("sqlite", "file:"+"database/app.db")
	if err != nil {
		FileLog.Error("[init_db]> failed to connect to database ", err)
		return nil, err
	}
	return db, err
}
