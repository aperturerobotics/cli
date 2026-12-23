package main

import (
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/aperturerobotics/cli"
)

func main() {
	//docs:start app
	app := &cli.App{
		Name: "deploy",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "env", Value: "staging"},
		},
		Before: func(c *cli.Context) error {
			fmt.Println("open", c.String("env"))
			return nil
		},
		After: func(c *cli.Context) error {
			fmt.Println("close", c.String("env"))
			return nil
		},
		Commands: []*cli.Command{
			{
				Name: "push",
				Before: func(c *cli.Context) error {
					if !c.Args().Present() {
						return errors.New("push needs a version")
					}
					fmt.Println("check", c.Args().First())
					return nil
				},
				Action: func(c *cli.Context) error {
					fmt.Println("push", c.Args().First())
					return nil
				},
				After: func(c *cli.Context) error {
					fmt.Println("clean up")
					return nil
				},
			},
		},
	}
	//docs:end app

	if err := app.Run(os.Args); err != nil {
		log.SetFlags(0)
		log.Fatal(err)
	}
}
