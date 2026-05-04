package main

import (
	"os"

	"blood-bank-queue/cmd"
)

func main() {
	os.Exit(cmd.Execute())
}
