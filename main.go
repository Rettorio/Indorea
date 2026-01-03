package main

import (
	"log"
	"rettorio/indorea/cmd"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Failed to load .env file make sure to configure it first!")
	}
	cmd.Execute()
}
