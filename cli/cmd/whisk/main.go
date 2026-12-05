package main

import (
	"context"
	"os"

	"golang.org/x/term"

	"github.com/whisk-run/cli/whisk"
)

func main() {
	whisk.TrustSystemStoreToo()
	dir, _ := os.Getwd()
	env := whisk.Env{
		Stdin:        os.Stdin,
		Stdout:       os.Stdout,
		Stderr:       os.Stderr,
		Getenv:       os.Getenv,
		Dir:          dir,
		IsTerminal:   term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd())),
		ReadHidden:   readHidden(),
		ReportMisses: true,
		SetupGit:     whisk.Version != "dev",
	}
	os.Exit(whisk.Run(context.Background(), os.Args[1:], env))
}

func readHidden() func() ([]byte, error) {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		return nil
	}
	return func() ([]byte, error) { return term.ReadPassword(fd) }
}
