package main

import (
	"fmt"
	"log"
	"os"

	"github.com/aperturerobotics/cli"
)

func main() {
	app := &cli.App{
		Name:  "serve",
		Usage: "serve a directory over HTTP",
		//docs:start flags
		Flags: []cli.Flag{
			//docs:start placeholder
			&cli.StringFlag{
				Name:     "root",
				Aliases:  []string{"r"},
				Usage:    "serve files from `DIR`",
				Required: true,
			},
			//docs:end placeholder
			//docs:start sources
			&cli.StringFlag{
				Name:     "token",
				Usage:    "access token",
				EnvVars:  []string{"SERVE_TOKEN", "TOKEN"},
				FilePath: "token.txt",
				Value:    "none",
			},
			//docs:end sources
			//docs:start action
			&cli.IntFlag{
				Name:        "port",
				Usage:       "port to listen on",
				DefaultText: "random",
				Action: func(c *cli.Context, port int) error {
					if port < 1 || port > 65535 {
						return fmt.Errorf("port %d is outside 1 to 65535", port)
					}
					return nil
				},
			},
			//docs:end action
		},
		//docs:end flags
		Action: func(c *cli.Context) error {
			fmt.Printf("root=%s token=%s\n", c.String("root"), c.String("token"))
			return nil
		},
	}

	if err := app.Run(os.Args); err != nil {
		log.SetFlags(0)
		log.Fatal(err)
	}
}
