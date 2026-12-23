package main

import (
	"fmt"
	"log"
	"os"

	"github.com/aperturerobotics/cli"
)

//docs:start command
var addCommand = &cli.Command{
	Name:      "add",
	Usage:     "write a note",
	ArgsUsage: "TEXT",
	Flags: []cli.Flag{
		&cli.StringFlag{
			Name:  "tag",
			Usage: "label for the note",
		},
	},
	Action: add,
}

//docs:end command

//docs:start tree
var booksCommand = &cli.Command{
	Name:  "books",
	Usage: "manage books",
	Subcommands: []*cli.Command{
		{
			Name:    "list",
			Aliases: []string{"ls"},
			Usage:   "list the books",
			Action:  listBooks,
		},
		{
			Name:    "remove",
			Aliases: []string{"rm"},
			Usage:   "delete a book",
			Action:  removeBook,
		},
	},
}

//docs:end tree

//docs:start category
var importCommand = &cli.Command{
	Name:     "import",
	Usage:    "read notes from a file",
	Category: "transfer",
	Action:   transfer,
}

//docs:end category

var exportCommand = &cli.Command{
	Name:     "export",
	Usage:    "write notes to a file",
	Category: "transfer",
	Action:   transfer,
}

func main() {
	//docs:start app
	app := &cli.App{
		Name:  "notes",
		Usage: "keep notes in books",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:  "book",
				Usage: "book to use",
				Value: "inbox",
			},
		},
		Commands: []*cli.Command{
			addCommand, booksCommand,
			importCommand, exportCommand,
		},
		Suggest: true,
	}
	//docs:end app

	if err := app.Run(os.Args); err != nil {
		log.Fatal(err)
	}
}

//docs:start add
func add(c *cli.Context) error {
	text := c.Args().First()
	book, tag := c.String("book"), c.String("tag")
	fmt.Printf("%s: %q tagged %q\n", book, text, tag)
	return nil
}

//docs:end add

func listBooks(c *cli.Context) error {
	fmt.Println("inbox")
	fmt.Println("work")
	return nil
}

func removeBook(c *cli.Context) error {
	fmt.Println("removed", c.Args().First())
	return nil
}

func transfer(c *cli.Context) error {
	fmt.Println(c.Command.Name, c.Args().First())
	return nil
}
