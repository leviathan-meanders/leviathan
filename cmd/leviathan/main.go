// Command leviathan boots the Tier-1 runtime and prints health.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/thulaen/leviathan/modules/mod_shell/app"
	"github.com/thulaen/leviathan/modules/mod_shell/ports"
)

func run(ctx context.Context) error {
	cfg := ports.DefaultPortableConfig()
	a, err := app.New(cfg)
	if err != nil {
		return err
	}
	line, err := a.Health(ctx)
	if err != nil {
		return err
	}
	fmt.Println("leviathan " + a.LoopbackAddr() + " " + line)
	return nil
}

func main() {
	if err := run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
