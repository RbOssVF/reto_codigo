package main

import (
	"fmt"
	"log"

	"api-go/src/core"
)

func main() {
	cfg := core.LoadConfig()
	app := core.NewApp()

	log.Printf("Servidor corriendo en puerto %d", cfg.Port)
	log.Fatal(app.Listen(fmt.Sprintf(":%d", cfg.Port)))
}
