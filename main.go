package main

import (
	"expanse-tracker/router"
)

func main() {
	r := router.SetupRouter()
	r.Run(":8080") // Start server di port 8080
}
