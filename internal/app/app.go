// app package contains all application internal functions
package app

import (
	"fmt"
	"net/http"
	"os"
	"rettorio/indorea/internal/db"
	"rettorio/indorea/internal/log"

	"github.com/go-chi/chi/v5"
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
	appDb, err := db.Connect()
	if err != nil {
		return fmt.Errorf("cannot initiate database: %w", err)
	}
	filedir, err := os.ReadDir("database/migrate")
	if err != nil {
		return err
	}
	files := make([]*db.MigrationFile, 0)
	for _, file := range filedir {
		if !file.IsDir() {
			mfile, err := db.NewMigrationFile("database/migrate/" + file.Name())
			if err != nil {
				log.ConsoleLog.Warnf("Failed to read %s : %s", "database/migrate/"+file.Name(), err.Error())
				continue
			}
			files = append(files, mfile)
		}
	}
	// ensure migration table is exist before execute migration statements
	// the only error its produces is database connection errors
	err = db.EnsureMigrationTableExist(appDb)
	if err != nil {
		return err
	}
	executedMigration, err := db.RunMigrationsFullyBlind(appDb, files)
	if err != nil {
		return err
	}
	// write result log
	for _, emg := range executedMigration {
		log.ConsoleLog.Infof("%s executed ✅", emg)
	}
	if len(executedMigration) == 0 {
		log.ConsoleLog.Info("No migration files left to migrate try to create migration file using createMigrate command")
		return nil
	}
	return nil
}

func RunService() error {
	// log.ConsoleLog.Info("TODO : Implement Api Service")
	httpPort := os.Getenv("DEFAULT_PORT")
	if httpPort == "" {
		// fallback to default port
		httpPort = "3000"
	}

	appDb, err := db.Connect()
	if err != nil {
		return fmt.Errorf("cannot initiate database: %w", err)
	}
	handler := NewHttpHandler(appDb)
	r := chi.NewRouter()
	r.Get("/api/province", handler.ProvinceHandler)
	r.Get("/api/city", handler.CityHanlder)
	r.Get("/api/district", handler.DistrictHanlder)
	r.Get("/api/village", handler.VillageHanlder)
	err = http.ListenAndServe(":"+httpPort, r)
	if err != nil {
		return err
	}
	return nil
}
