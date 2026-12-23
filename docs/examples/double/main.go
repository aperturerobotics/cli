package main

import (
	"fmt"
	"log"
	"os"

	"github.com/aperturerobotics/cli"
)

//docs:start app
func newApp() *cli.App {
	return &cli.App{
		Name: "double",
		Flags: []cli.Flag{
			&cli.IntFlag{Name: "n", Required: true},
		},
		Action: func(c *cli.Context) error {
			if c.Int("n") < 0 {
				return cli.Exit("n must not be negative", 2)
			}
			_, err := fmt.Fprintln(c.App.Writer, c.Int("n")*2)
			return err
		},
	}
}

//docs:end app

func main() {
	if err := newApp().Run(os.Args); err != nil {
		log.Fatal(err)
	}
}
