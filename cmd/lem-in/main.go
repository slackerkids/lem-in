package main

import (
	"log"
	"os"

	"01.tomorrow-school.ai/git/bsagidan/lem-in.git/internal/app"
)

func main() {
	if err := app.Run(os.Args); err != nil {
		log.Fatal(err)
	}
}
