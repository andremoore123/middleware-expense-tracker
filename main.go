package main

import (
	"expanse-tracker/internal/config"
	"expanse-tracker/internal/database"
	"expanse-tracker/router"
	"expanse-tracker/utils"
	"fmt"
)

func main() {
    cfg := config.ConfigFromEnv()
    database.Connect(cfg)
    utils.InitValidator()
    r := router.SetupRouter()
    fmt.Println("Server running on port 8080")
    r.Run(":8080")
}
