package config

import (
	"flag"
	"fmt"
	"os"

	"github.com/BoonMonkey/gauntlet/internal/bootstrap"
)

func ParseSubcommands() error {
	if len(os.Args) < 2 {
		help()
		os.Exit(1)
	}
	doctorCmd := flag.NewFlagSet("doctor", flag.ExitOnError)

	switch os.Args[1] {
	case "doctor":
		doctorCmd.Parse(os.Args[2:])
		err := bootstrap.RunDoctor()
		if err != nil {
			return err
		}
	default:
		help()
		os.Exit(1)
	}

	return nil
}

func help() {
	fmt.Printf("Please specify: %s\n", "Somecommands")
}
