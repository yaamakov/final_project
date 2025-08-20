package main

import (
	"log"

	"github.com/yapracticum/final_project/pkg/server"
)

func main() {
	if err := server.Run(); err != nil {
		log.Fatal(err)
	}
}
