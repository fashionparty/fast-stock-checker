package main

import (
	"fast-stock-checker/internal/cli"
	"log"
)

func main() {
	err := cli.Execute()
	if err != nil {
		log.Fatal(err)
	}
}
