// Package examples checks the programs and terminal sessions shown in the
// documentation.
package examples

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite each session.txt with the current output")

// TestSessions replays each example's session.txt. A line that starts with
// "$ " is a shell command, the lines below it are its combined output, "[exit
// N]" records a nonzero status, and "== name" starts a part a page can show.
func TestSessions(t *testing.T) {
	sessions, err := filepath.Glob("*/session.txt")
	if err != nil {
		t.Fatal(err)
	}
	if len(sessions) == 0 {
		t.Fatal("no sessions")
	}

	// Build every example into one directory on PATH.
	bin := t.TempDir()
	for _, session := range sessions {
		dir := filepath.Dir(session)
		out, err := exec.Command("go", "build", "-o", filepath.Join(bin, dir), "./"+dir).CombinedOutput()
		if err != nil {
			t.Fatalf("build %s: %v\n%s", dir, err, out)
		}
	}

	for _, session := range sessions {
		t.Run(filepath.Dir(session), func(t *testing.T) {
			want, err := os.ReadFile(session)
			if err != nil {
				t.Fatal(err)
			}
			got := replay(t, filepath.Dir(session), bin, string(want))
			if *update {
				if err := os.WriteFile(session, []byte(got), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			if got != string(want) {
				t.Errorf("%s is out of date; run go test ./examples -update\ngot:\n%s\nwant:\n%s", session, got, want)
			}
		})
	}
}

// replay runs the commands of a session in dir and returns the session with
// the output they print now.
func replay(t *testing.T, dir, bin, session string) string {
	var out strings.Builder
	for line := range strings.Lines(session) {
		if strings.HasPrefix(line, "== ") {
			out.WriteString(line)
			continue
		}
		command, ok := strings.CutPrefix(line, "$ ")
		if !ok {
			continue
		}

		// Run with a fixed environment so the reader's own cannot leak in.
		cmd := exec.Command("sh", "-c", command)
		cmd.Dir = dir
		cmd.Env = []string{"PATH=" + bin + ":/usr/bin:/bin"}
		text, err := cmd.CombinedOutput()
		var exit *exec.ExitError
		if err != nil && !errors.As(err, &exit) {
			t.Fatalf("%s: %v", command, err)
		}

		// Help pads some lines with trailing spaces, which a page cannot show.
		out.WriteString(line)
		for l := range bytes.Lines(text) {
			fmt.Fprintf(&out, "%s\n", bytes.TrimRight(l, " \n"))
		}
		if exit != nil {
			fmt.Fprintf(&out, "[exit %d]\n", exit.ExitCode())
		}
	}
	return out.String()
}
