package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/aperturerobotics/cli"
)

//docs:start generic

// Level is a flag value that accepts only the names it knows.
type Level struct{ name string }

// Set parses the text typed after the flag.
func (l *Level) Set(value string) error {
	switch value {
	case "debug", "info", "error":
		l.name = value
		return nil
	}
	return errors.New("not a known level")
}

// String returns the current value, which help shows as the default.
func (l *Level) String() string { return l.name }

//docs:end generic

func main() {
	var verbosity int
	app := &cli.App{
		Name:                   "report",
		Usage:                  "summarize a log",
		UseShortOptionHandling: true,
		Flags: []cli.Flag{
			//docs:start slice
			&cli.StringSliceFlag{Name: "host", Usage: "include `HOST`"},
			//docs:end slice
			//docs:start timestamp
			&cli.TimestampFlag{
				Name:     "since",
				Usage:    "skip entries before `DATE`",
				Layout:   time.DateOnly,
				Timezone: time.UTC,
			},
			//docs:end timestamp
			//docs:start duration
			&cli.DurationFlag{
				Name:  "every",
				Usage: "group by interval",
				Value: time.Hour,
			},
			//docs:end duration
			//docs:start count
			&cli.BoolFlag{
				Name:    "verbose",
				Aliases: []string{"v"},
				Usage:   "say more",
				Count:   &verbosity,
			},
			//docs:end count
			//docs:start level
			&cli.GenericFlag{
				Name:  "level",
				Usage: "lowest level to keep",
				Value: &Level{name: "info"},
			},
			//docs:end level
		},
		Action: func(c *cli.Context) error {
			//docs:start read
			hosts := c.StringSlice("host")
			every := c.Duration("every")
			since := c.Timestamp("since") // nil when the flag is absent
			level := c.Generic("level").(*Level)
			//docs:end read
			fmt.Println("hosts:", strings.Join(hosts, " "))
			if since != nil {
				fmt.Println("since:", since.Format(time.RFC3339))
			}
			fmt.Println("every:", every)
			fmt.Println("level:", level)
			fmt.Println("verbosity:", verbosity)
			return nil
		},
	}

	if err := app.Run(os.Args); err != nil {
		log.SetFlags(0)
		log.Fatal(err)
	}
}
