// Command leviathan-gate enforces pre-commit, pre-push, release.
package main

import (
	"fmt"
	"os"

	"github.com/thulaen/leviathan/cmd/leviathan-gate/gate"
)

func run(args []string, repo string, vault string) error {
	mode := "check"
	if len(args) > 0 {
		mode = args[0]
	}
	switch mode {
	case "pre-commit", "pre-push", "release", "check":
		if err := gate.CheckRepo(repo, vault, 19); err != nil {
			return err
		}
		fmt.Println("gate ok 19/19 " + mode)
		return nil
	default:
		return fmt.Errorf("unknown mode %q", mode)
	}
}

func main() {
	if err := run(os.Args[1:], ".", "../leviathan-vault"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
