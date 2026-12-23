package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/aperturerobotics/cli"
)

//docs:start record

// FetchArgs holds the flags of the fetch command.
type FetchArgs struct {
	Output  string
	Timeout time.Duration
}

// BuildFlags returns flags bound to the fields of a.
func (a *FetchArgs) BuildFlags() []cli.Flag {
	return []cli.Flag{
		&cli.StringFlag{
			Name:        "output",
			Aliases:     []string{"o"},
			Usage:       "write the result to `FILE`",
			Value:       "-",
			Destination: &a.Output,
		},
		&cli.DurationFlag{
			Name:        "timeout",
			Usage:       "give up after this long",
			Value:       30 * time.Second,
			Destination: &a.Timeout,
		},
	}
}

// Run fetches the URL given as the first argument.
func (a *FetchArgs) Run(c *cli.Context) error {
	url := c.Args().First()
	fmt.Printf("fetch %s to %s within %s\n", url, a.Output, a.Timeout)
	return nil
}

//docs:end record

//docs:start command
func newFetchCommand() *cli.Command {
	args := &FetchArgs{}
	return &cli.Command{
		Name:      "fetch",
		Usage:     "download a URL",
		ArgsUsage: "URL",
		Flags:     args.BuildFlags(),
		Action:    args.Run,
	}
}

//docs:end command

func main() {
	app := &cli.App{
		Name:     "web",
		Usage:    "work with web pages",
		Commands: []*cli.Command{newFetchCommand()},
	}

	if err := app.Run(os.Args); err != nil {
		log.Fatal(err)
	}
}
