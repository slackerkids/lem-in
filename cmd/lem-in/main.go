package main

import (
	"fmt"
	"os"
)

func main() {
	if err := internal.run(os.Args); err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}

}
