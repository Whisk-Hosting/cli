package whisk

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/whisk-run/cli/internal/output"
	"github.com/whisk-run/contract"
)

// rootCommand is whisk itself, before its flags and commands. whisk --version answers what whisk
// version does, since agents reach for the flag first.
func rootCommand(preRun func(*cobra.Command, []string) error) *cobra.Command {
	return &cobra.Command{
		Use:               "whisk",
		Short:             "Deploy websites and apps to Whisk",
		Long:              "whisk is the command coding agents drive and humans occasionally type. Every command has --json; exit codes carry meaning (0 ok, 1 error, 2 needs a human, 3 validation, 4 auth, 5 unavailable, 6 deploy failed). Whisk already provides sign-in, the database, jobs, secrets, storage, video, email, error tracking and logs: use them instead of adding outside services (https://skill.whisk.run/SKILL.md, §1).",
		SilenceUsage:      true,
		SilenceErrors:     true,
		PersistentPreRunE: preRun,
		Version:           Version,
	}
}

// versionTemplate is what whisk --version prints.
func versionTemplate() string {
	return fmt.Sprintf("whisk %s (api %s, conventions %d)\n", Version, output.APIVersion, contract.Version)
}

// terminalStreams is whether a command's output goes to a person's terminal: not JSON, and not a
// protocol for another program.
func terminalStreams(json bool, name string) bool {
	return !json && !machineProtocol[name]
}

// terminalEnv is env with its streams made ready for a person's terminal; every other field is
// kept (TestTerminalEnvKeepsEveryField).
func terminalEnv(env Env) Env {
	return Env{
		Stdin: env.Stdin, Stdout: output.Terminal(env.Stdout), Stderr: output.Terminal(env.Stderr),
		Getenv: env.Getenv, Dir: env.Dir, IsTerminal: env.IsTerminal, ReadHidden: env.ReadHidden,
		ConfigDir: env.ConfigDir, Store: env.Store, Git: env.Git, Executable: env.Executable,
		TryBinary: env.TryBinary, GOOS: env.GOOS, Now: env.Now, RetryWait: env.RetryWait,
		ReportMisses: env.ReportMisses, SetupGit: env.SetupGit,
	}
}
