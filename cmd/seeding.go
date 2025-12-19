/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"rettorio/indorea/internal/app"

	"github.com/spf13/cobra"
)

// seedingCmd represents the seeding command
var seedingCmd = &cobra.Command{
	Use:   "seeding",
	Short: "A command to seeding database with regional data",
	Long: `Command to filled up database with Indonesia regional data
		in csv format provided in csv directory into created database`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := app.RunSeeding(); err != nil {
			return err
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(seedingCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// seedingCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// seedingCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
