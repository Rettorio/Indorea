/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"errors"
	"fmt"
	"os"
	"rettorio/indorea/internal/log"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

// createMigrationCmd represents the createMigration command
var createMigrationCmd = &cobra.Command{
	Use:   "createMigration",
	Short: "Command to create migration file that migrate command run into",
	Long:  `createMigration command takes --name flag to name you're migration file for example : Indorea.exe createMigration --name CreateProvinceTableIndex`,
	RunE: func(cmd *cobra.Command, args []string) error {
		err := log.InitLogger()
		if err != nil {
			return nil
		}
		migrationName, err := cmd.Flags().GetString("name")
		if err != nil {
			return err
		}
		if migrationName == "no_name" || migrationName == "" {
			return errors.New("try run with -n or --name for naming migration file")
		}
		fileName := camelCaseToFilename(migrationName, "database/migrate")
		_, err = os.Create(fileName)
		if err != nil {
			return fmt.Errorf("Failed to create migration file because %w", err)
		}
		log.ConsoleLog.Infof("Successfully create %s file ✔", fileName)
		return nil
	},
}

func init() {
	createMigrationCmd.Flags().StringP("name", "n", "no_name", "migration file name")
	rootCmd.AddCommand(createMigrationCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// createMigrationCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// createMigrationCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}

func camelCaseToFilename(nameArg string, filepath string) string {
	var fileName strings.Builder
	fileName.WriteString(strconv.FormatInt(time.Now().UnixMilli(), 10))
	var wordPointer int
	for i := range len(nameArg) {
		if byte(nameArg[i]) >= 'A' && byte(nameArg[i]) <= 'Z' && i > 0 {
			fileName.WriteString("-" + nameArg[wordPointer:i])
			wordPointer = i
		}
		if i == len(nameArg)-1 {
			fileName.WriteString("-" + nameArg[wordPointer:])
		}
	}
	return filepath + "/" + strings.ToLower(fileName.String()) + ".sql"
}
