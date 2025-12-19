// app package contains all application internal functions
package app

import (
	"fmt"
	"rettorio/indorea/internal/db"
	"rettorio/indorea/internal/log"
)

func RunSeeding() error {
	log.InitLogger()
	appDb, err := db.Connect()
	if err != nil {
		return fmt.Errorf("cannot initiate database: %w", err)
	}
	log.ConsoleLog.Info("Database seeding start with provided csv file : ")
	var errors []error
	err = db.Seeding(db.ProvinceTable, appDb)
	if err != nil {
		errors = append(errors, err)
	}
	err = db.Seeding(db.CityTable, appDb)
	if err != nil {
		errors = append(errors, err)
	}
	err = db.Seeding(db.DistrictTable, appDb)
	if err != nil {
		errors = append(errors, err)
	}
	err = db.Seeding(db.VillageTable, appDb)
	if err != nil {
		errors = append(errors, err)
	}
	if len(errors) >= 1 {
		log.ConsoleLog.Info("Database Seeding completed with errors ❌")
		for i := range errors {
			log.ConsoleLog.Error(errors[i])
		}
		return fmt.Errorf("seeding completed with %d errors", len(errors))
	}
	log.ConsoleLog.Info("Database Seeding completed ✔")
	return nil
}

func RunMigrating() error {
	err := log.InitLogger()
	if err != nil {
		return err
	}
	appDb, err := db.Connect()
	if err != nil {
		return fmt.Errorf("cannot initiate database: %w", err)
	}
	log.ConsoleLog.Info("Database Migration start...")
	err = db.Migrate(appDb)
	if err != nil {
		return fmt.Errorf("Database Migration Failed due to %w", err)
	}
	log.ConsoleLog.Info("Database Migration Completed ✔")
	return nil
}

func RunService() {
	log.ConsoleLog.Info("TODO : Implement Api Service")
}
