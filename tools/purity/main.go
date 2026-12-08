package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/whiskcloud/cli/tools/purity/purity"
	"golang.org/x/tools/go/analysis/unitchecker"
)

func main() {
	if vetTool(os.Args[1:]) {
		unitchecker.Main(purity.Analyzer)
	}
	os.Exit(throughVet(os.Args[1:]))
}

func vetTool(args []string) bool {
	for _, a := range args {
		if a == "-flags" || strings.HasPrefix(a, "-V=") || strings.HasSuffix(a, ".cfg") {
			return true
		}
	}
	return false
}

func throughVet(args []string) int {
	self, err := os.Executable()
	if err != nil {
		os.Stderr.WriteString("purity: " + err.Error() + "\n")
		return 2
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", append([]string{"vet", "-vettool=" + self}, withCommits(args)...)...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	err = cmd.Run()
	var exit *exec.ExitError
	switch {
	case err == nil:
		return 0
	case errors.As(err, &exit):
		return exit.ExitCode()
	}
	os.Stderr.WriteString("purity: " + err.Error() + "\n")
	return 2
}

func withCommits(args []string) []string {
	out := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case (a == "-since" || a == "--since") && i+1 < len(args):
			out = append(out, "-purity.since="+commit(args[i+1]))
			i++
		case strings.HasPrefix(a, "-since=") || strings.HasPrefix(a, "--since="):
			_, rev, _ := strings.Cut(a, "=")
			out = append(out, "-purity.since="+commit(rev))
		default:
			out = append(out, a)
		}
	}
	return out
}

func commit(rev string) string {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	out, err := exec.CommandContext(ctx, "git", "rev-parse", "--verify", "--quiet", rev+"^{commit}").Output()
	if err != nil {
		return rev
	}
	return strings.TrimSpace(string(out))
}
