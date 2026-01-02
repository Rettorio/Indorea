/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"os"
	"rettorio/indorea/internal/app"
	"rettorio/indorea/internal/log"

	"github.com/spf13/cobra"
)

var freshRun bool

// migrateCmd represents the migrate command
var migrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "Migrate database schema for app",
	Long: `This command is needed and part of innit command its function is to
	build base structure to save region data from csv into database engine,
	Creating table,constraints and indexes`,
	RunE: func(cmd *cobra.Command, args []string) error {
		err := log.InitLogger()
		if err != nil {
			return err
		}
		if freshRun {
			err = os.Remove("database/app.db")
			if err != nil {
				return err
			}
			log.ConsoleLog.Info("Run Fresh Migration...")
		}
		if err = app.RunMigrating(); err != nil {
			return err
		}
		return nil
	},
}

func init() {
	migrateCmd.Flags().BoolVarP(&freshRun, "fresh", "f", false, "Purge all tables and execute all migrations")
	rootCmd.AddCommand(migrateCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// migrateCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// migrateCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
