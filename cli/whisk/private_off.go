package whisk

import (
	"github.com/spf13/cobra"

	"github.com/whisk-run/cli/internal/api"
)

// sourceBuild is false in the public CLI, which whisk update replaces (CLI.md §2).
var sourceBuild = false

// privateFeedbackCmds adds nothing to whisk feedback in the public CLI (CLI.md §5.14).
func privateFeedbackCmds(*session, *cobra.Command, *api.FeedbackQuery) []*cobra.Command {
	return nil
}
