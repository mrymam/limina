package main

import (
	"log"

	"github.com/mrymam/limina"
)

func main() {
	gw, err := limina.New("config.yaml")
	if err != nil {
		log.Fatal(err)
	}

	log.Println("starting aggregate gateway on :8080")
	if err := gw.Run(); err != nil {
		log.Fatal(err)
	}
}
