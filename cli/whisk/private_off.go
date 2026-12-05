package whisk

import (
	"github.com/spf13/cobra"

	"github.com/whisk-run/cli/internal/api"
)

var sourceBuild = false

func privateFeedbackCmds(*session, *cobra.Command, *api.FeedbackQuery) []*cobra.Command {
	return nil
}
