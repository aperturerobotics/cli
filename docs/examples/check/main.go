package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/aperturerobotics/cli"
)

var errOffline = errors.New("the server is offline")

func main() {
	app := &cli.App{
		Name: "check",
		Commands: []*cli.Command{
			//docs:start exit
			{
				Name: "disk",
				Action: func(c *cli.Context) error {
					return cli.Exit("the disk is full", 3)
				},
			},
			//docs:end exit
			//docs:start plain
			{
				Name: "server",
				Action: func(c *cli.Context) error {
					return fmt.Errorf("check server: %w", errOffline)
				},
			},
			//docs:end plain
		},
	}

	//docs:start main
	if err := app.Run(os.Args); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	//docs:end main
}
