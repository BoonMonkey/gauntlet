package main

import (
	"os"

	"github.com/BoonMonkey/gauntlet/internal/config"
)

func main() {
	err := config.ParseSubcommands()
	if err != nil {
		os.Stderr.WriteString(err.Error())
	}
}
