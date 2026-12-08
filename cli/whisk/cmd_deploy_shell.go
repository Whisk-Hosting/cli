//purity:shell

package whisk

import (
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

func deployCmd(s *session) *cobra.Command {
	c := deployCommand(func(cmd *cobra.Command, _ []string) error {
		opts := deployOptionsOf(cmd.Flags())
		return deployRunner(opts)(s, opts)
	})
	c.Flags().String("env", "", "production or preview (default: production from main or master, preview from any other branch)")
	c.Flags().String("branch", "", "the local branch to push (default: the current one)")
	c.Flags().Bool("no-wait", false, "print the deploy id and exit once the push is accepted")
	c.Flags().Bool("force", false, "skip doctor")
	c.Flags().Bool("commit", false, "commit everything not ignored as \"whisk deploy\" before pushing (default true when the directory is not a repository yet)")
	c.Flags().StringP("message", "m", "", "what changed, shown with the deploy: a title, a blank line, then one line for each thing people will see; commits uncommitted changes with it (implies --commit)")
	c.Flags().String("build", "", "deploy this build as it is, with no push (a security fix Whisk built)")
	return c
}

func deployOptionsOf(flags *pflag.FlagSet) deployOptions {
	text := func(name string) string { v, _ := flags.GetString(name); return v }
	on := func(name string) bool { v, _ := flags.GetBool(name); return v }
	return deployOptions{Env: text("env"), Branch: text("branch"), NoWait: on("no-wait"), Force: on("force"), Commit: on("commit"), CommitSet: flags.Changed("commit"), Message: text("message"), Build: text("build")}
}
