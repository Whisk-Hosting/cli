//purity:shell

package manifest

import "github.com/whisk-run/contract/connect"

func CheckProposal(live Manifest, name string, c connect.Connection) Problems {
	return proposalProblems(live, name, checkConnections(Manifest{Secrets: live.Secrets, Build: live.Build, Connections: map[string]connect.Connection{name: c}}))
}
