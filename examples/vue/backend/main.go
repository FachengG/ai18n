// Command main starts the Gin API for the Vue 3 + Go Mini Vending example.
package main

import (
	"os"

	"github.com/FachengG/ai18n/examples/vue/backend/server"
	"github.com/FachengG/ai18n/examples/vue/backend/vending"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	host := os.Getenv("HOST")
	if host == "" {
		host = "127.0.0.1"
	}
	if err := server.NewRouter(vending.NewStore()).Run(host + ":" + port); err != nil {
		panic(err)
	}
}
