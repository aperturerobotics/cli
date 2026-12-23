package main

import (
	"fmt"
	"log"
	"os"

	"github.com/aperturerobotics/cli"
)

func main() {
	//docs:start app
	app := &cli.App{
		Name:                 "tasks",
		EnableBashCompletion: true,
		Commands: []*cli.Command{
			{Name: "add", Usage: "add a task"},
			{
				Name:  "done",
				Usage: "finish a task",
				BashComplete: func(c *cli.Context) {
					if c.NArg() > 0 {
						return
					}
					for _, name := range []string{"cook", "clean", "code"} {
						fmt.Fprintln(c.App.Writer, name)
					}
				},
			},
			//docs:start fish
			{
				Name:  "fish",
				Usage: "print the fish completion script",
				Action: func(c *cli.Context) error {
					script, err := c.App.ToFishCompletion()
					if err != nil {
						return err
					}
					_, err = fmt.Fprint(c.App.Writer, script)
					return err
				},
			},
			//docs:end fish
		},
	}
	//docs:end app

	if err := app.Run(os.Args); err != nil {
		log.Fatal(err)
	}
}
