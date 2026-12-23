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
		Name:      "copy",
		Usage:     "copy files into a directory",
		ArgsUsage: "FILE... DIR",
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:    "force",
				Aliases: []string{"f"},
				Usage:   "overwrite files",
			},
		},
		Action: func(c *cli.Context) error {
			if c.NArg() < 2 {
				return cli.Exit("copy needs a file and a directory", 2)
			}
			args := c.Args().Slice()
			files, dir := args[:len(args)-1], args[len(args)-1]
			fmt.Printf("%q to %s, force=%t\n", files, dir, c.Bool("force"))
			return nil
		},
	}
	//docs:end app

	if err := app.Run(os.Args); err != nil {
		log.Fatal(err)
	}
}
