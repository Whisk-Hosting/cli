package whisk

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/whisk-run/cli/internal/output"
	"github.com/whisk-run/contract/supply"
)

// packagesCmd is whisk packages: the wait on new package versions that every deploy runs
// (CONTROL-PLANE.md §6.28), run locally before a commit or in a repository's own checks.
func packagesCmd(s *session) *cobra.Command {
	c := &cobra.Command{
		Use:   "packages",
		Short: "Check the package versions a change adds before deploying them",
	}
	var base, head string
	check := &cobra.Command{
		Use:   "check",
		Short: "Refuse package versions under a week old, from outside their registry, or without a hash",
		Long: `Compares the lockfiles (package-lock.json, go.sum, uv.lock) at --base with the working tree, or
--head, and asks each registry when every added version was published. A deploy runs the same
check against what production runs. A line NAME@VERSION and why, in a file under
.whisk/new-packages/, lets that version past the week.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			r, err := supply.Check(s.ctx, supply.Options{Dir: s.env.Dir, Base: base, Head: head})
			if err != nil {
				return output.New("PACKAGE_AGE_UNKNOWN", "The lockfiles could not be read: "+err.Error(),
					"Run it inside the repository, with --base naming a commit it has.", nil)
			}
			if len(r.Problems) > 0 {
				top := supply.Worst(r.Problems)
				message := fmt.Sprintf("%s %s in %s: %s.", top.Package.Ecosystem, top.Package.Key(), top.Package.Lockfile, top.Reason)
				if n := len(r.Problems) - 1; n > 0 {
					message += fmt.Sprintf(" %d more in details.packages.", n)
				}
				return output.New(top.Code, message, "", map[string]any{"count": len(r.Problems), "packages": r.Problems})
			}
			s.printer.Result(map[string]any{"added": len(r.Added), "days": r.Days}, func(w io.Writer) {
				fmt.Fprintf(w, "%d package versions added, each published %d days ago or more, from its registry.\n", len(r.Added), r.Days)
			})
			return nil
		},
	}
	check.Flags().StringVar(&base, "base", "", "the commit to measure from (default HEAD)")
	check.Flags().StringVar(&head, "head", "", "the commit holding the change (default the working tree)")
	c.AddCommand(check)
	return c
}
