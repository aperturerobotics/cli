package main

import (
	"bytes"
	"errors"
	"testing"

	"github.com/aperturerobotics/cli"
)

//docs:start output
func TestDouble(t *testing.T) {
	var out bytes.Buffer
	app := newApp()
	app.Writer = &out

	if err := app.Run([]string{"double", "--n", "21"}); err != nil {
		t.Fatal(err)
	}
	if out.String() != "42\n" {
		t.Fatalf("got %q", out.String())
	}
}

//docs:end output

//docs:start exit
func TestNegative(t *testing.T) {
	app := newApp()
	// Keep the test process alive.
	app.ExitErrHandler = func(*cli.Context, error) {}

	err := app.Run([]string{"double", "--n", "-1"})
	var exit cli.ExitCoder
	if !errors.As(err, &exit) || exit.ExitCode() != 2 {
		t.Fatalf("got %v", err)
	}
}

//docs:end exit
