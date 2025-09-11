package main

import (
	"deNetTest/internal/server"
	"log"
)

func main() {
	srv := server.New()
	if err := srv.Run(); err != nil {
		log.Fatal(err)
	}
}
