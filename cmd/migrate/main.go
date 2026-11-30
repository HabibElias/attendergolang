package main

import (
	"log"

	"github.com/HabibElias/attendergolang/internal/config"
	"github.com/HabibElias/attendergolang/internal/database"
)

func main() {
	config.InitConfig()
	database.Connect(config.CFG)
	database.Migrate()
	log.Println("Migrations complete.")
}
