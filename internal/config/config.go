package config

import (
	"flag"
	"fmt"
	"os"

	"github.com/BoonMonkey/gauntlet/internal/bootstrap"
	"github.com/BoonMonkey/gauntlet/internal/cluster"
)

func ParseSubcommands() error {
	if len(os.Args) < 2 {
		help()
		os.Exit(1)
	}
	doctorCmd := flag.NewFlagSet("doctor", flag.ExitOnError)
	initCmd := flag.NewFlagSet("init", flag.ExitOnError)

	switch os.Args[1] {
	case "doctor":
		doctorCmd.Parse(os.Args[2:])
		err := bootstrap.RunDoctor()
		if err != nil {
			return err
		}
	case "init":
		initCmd.Parse(os.Args[2:])
		err := cluster.InitCluster()
		if err != nil {
			return err
		}
	case "destroy":
	default:
		help()
		os.Exit(1)
	}

	return nil
}

func help() {
	fmt.Printf("Please specify: %s\n", "Somecommands")
}
