package main

import (
	"log"

	initiater "ST/initiater"
)

func main() {
	if err := initiater.Run(); err != nil {
		log.Fatal(err)
	}
} 
