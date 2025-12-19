package db

import (
	"database/sql"
	"encoding/csv"
	"fmt"
	"os"
	"rettorio/indorea/internal/log"
	"strings"
)

type SeedingTable int

const (
	ProvinceTable SeedingTable = iota
	CityTable
	DistrictTable
	VillageTable
)

func bulkInsert(db *sql.DB, args []any, placeholders []string, tableAttrQuery string) error {
	query := fmt.Sprintf("INSERT INTO %s VALUES %s", tableAttrQuery, strings.Join(placeholders, ","))
	_, err := db.Exec(query, args...)
	return err
}

type SeedingFromCsvArg struct {
	DB             *sql.DB
	FileName       string
	BaseQuery      string
	ColumnSize     int
	GetPrependArgs func(line []string) []any
}

func NewSeedingFromCsvArg(db *sql.DB, fileName, baseQuery string, columnSize int, getPrependArgs func(line []string) []any) SeedingFromCsvArg {
	return SeedingFromCsvArg{db, fileName, baseQuery, columnSize, getPrependArgs}
}

func SeedingFromCsv(argument SeedingFromCsvArg) error {
	placeholder := make([]string, argument.ColumnSize)
	for i := range placeholder {
		placeholder[i] = "?"
	}
	file, err := os.Open(argument.FileName)
	if err != nil {
		return fmt.Errorf("failed to open %s : %w", argument.FileName, err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return fmt.Errorf("failed to read %s : %w", argument.FileName, err)
	}
	var placeholders []string
	var args []any
	// start chunkning when there are more than thousand rows
	if len(records) > 1000 {
		for i := 0; i < len(records); i += 1000 {
			end := min(i+1000, len(records))
			for j := range len(records[i:end]) {
				placeholders = append(placeholders, "("+strings.Join(placeholder, ",")+")")
				args = append(args, argument.GetPrependArgs(records[i:end][j])...)
			}
			log.FileLog.Info(fmt.Sprintf("[seeding]> Start bulk chunk inserting from row %d to %d ", i, end))
			error := bulkInsert(argument.DB, args, placeholders, argument.BaseQuery)
			if error != nil {
				return fmt.Errorf("failed to bulk insert fetched rows : %w", error)
			}
			args = args[:0]
			placeholders = placeholders[:0]
		}
	} else {
		for i := range len(records) {
			placeholders = append(placeholders, "("+strings.Join(placeholder, ",")+")")
			args = append(args, argument.GetPrependArgs(records[i])...)
		}
		log.FileLog.Info("[seeding]> Start bulk inserting")
		error := bulkInsert(argument.DB, args, placeholders, argument.BaseQuery)
		if error != nil {
			return fmt.Errorf("failed to bulk insert fetched rows : %w", error)
		}
	}
	return nil
}
