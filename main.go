package main

import (
	"log"

	"ST/initiater"
)

func main() {
	if err := initiater.Run(); err != nil {
		log.Fatal(err)
	}
}
