package main

import (
	"fmt"
	"log"
	"os"

	"github.com/aperturerobotics/cli"
)

func main() {
	app := &cli.App{
		Name:  "greet",
		Usage: "say hello to someone",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "name",
				Aliases: []string{"n"},
				Usage:   "who to greet",
				Value:   "world",
				EnvVars: []string{"GREET_NAME"},
			},
		},
		Action: func(c *cli.Context) error {
			fmt.Printf("Hello, %s!\n", c.String("name"))
			return nil
		},
	}

	if err := app.Run(os.Args); err != nil {
		log.Fatal(err)
	}
}
