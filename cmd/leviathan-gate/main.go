// Command leviathan-gate verifies 19/19 skills.lock integrity.
package main

import (
	"fmt"
	"os"

	"github.com/thulaen/leviathan/cmd/leviathan-gate/gate"
)

func run(repo string, vault string) error {
	if err := gate.VerifySkillsLock(repo, vault, 19); err != nil {
		return err
	}
	fmt.Println("skills.lock 19/19 ok")
	return nil
}

func main() {
	if err := run(".", "../leviathan-vault"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
