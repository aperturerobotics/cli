package main

import (
	"fmt"
	"log"
	"os"

	"github.com/aperturerobotics/cli"
)

// revision is set with -ldflags in a release build.
var revision = "fafafaf"

func main() {
	//docs:start version
	cli.VersionFlag = &cli.BoolFlag{
		Name:    "version",
		Aliases: []string{"V"},
		Usage:   "print the version and revision",
	}
	cli.VersionPrinter = func(c *cli.Context) {
		fmt.Fprintf(c.App.Writer, "%s (%s)\n", c.App.Version, revision)
	}
	//docs:end version

	//docs:start template
	cli.AppHelpTemplate += "\nSUPPORT:\n   https://example.com/search\n"
	//docs:end template

	app := &cli.App{
		Name:        "search",
		Usage:       "find lines that match a pattern",
		Version:     "v1.4.0",
		ArgsUsage:   "PATTERN FILE...",
		Description: "Search prints each line that matches PATTERN.\nIt reads standard input when no FILE is given.",
		//docs:start categories
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:     "ignore-case",
				Aliases:  []string{"i"},
				Usage:    "match either case",
				Category: "Matching",
			},
			&cli.BoolFlag{
				Name:     "word",
				Aliases:  []string{"w"},
				Usage:    "match whole words",
				Category: "Matching",
			},
			&cli.BoolFlag{
				Name:     "count",
				Aliases:  []string{"c"},
				Usage:    "print only a count",
				Category: "Output",
			},
		},
		//docs:end categories
		HideHelpCommand: true,
	}

	if err := app.Run(os.Args); err != nil {
		log.Fatal(err)
	}
}
