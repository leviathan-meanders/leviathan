// Command leviathan-gate verifies lock and geometry.
package main

import (
	"fmt"
	"os"

	"github.com/thulaen/leviathan/cmd/leviathan-gate/gate"
)

func run(repo string, vault string) error {
	if err := gate.CheckRepo(repo, vault, 19); err != nil {
		return err
	}
	fmt.Println("gate ok 19/19 lock geometry clean")
	return nil
}

func main() {
	if err := run(".", "../leviathan-vault"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
