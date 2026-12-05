package whisk

import (
	"sort"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

type RefGroup struct {
	Name     string       `json:"name"`
	Short    string       `json:"short"`
	Commands []RefCommand `json:"commands"`
}

type RefCommand struct {
	Usage string    `json:"usage"`
	Short string    `json:"short"`
	Flags []RefFlag `json:"flags,omitempty"`
}

type RefFlag struct {
	Name  string `json:"name"`
	Usage string `json:"usage"`
}

var refLeftOut = map[string]bool{"operator": true, "completion": true, "help": true}

func Reference(root *cobra.Command) []RefGroup {
	var groups []RefGroup
	for _, top := range root.Commands() {
		if top.Hidden || refLeftOut[top.Name()] {
			continue
		}
		groups = append(groups, RefGroup{Name: top.Name(), Short: top.Short, Commands: refCommands(top)})
	}
	sort.Slice(groups, func(i, j int) bool { return groups[i].Name < groups[j].Name })
	return groups
}

func refCommands(cmd *cobra.Command) []RefCommand {
	var out []RefCommand
	if cmd.Runnable() {
		out = append(out, RefCommand{Usage: strings.TrimSuffix(cmd.UseLine(), " [flags]"), Short: cmd.Short, Flags: refFlags(cmd)})
	}
	subs := cmd.Commands()
	sort.Slice(subs, func(i, j int) bool { return subs[i].Name() < subs[j].Name() })
	for _, sub := range subs {
		if !sub.Hidden && sub.Name() != "help" {
			out = append(out, refCommands(sub)...)
		}
	}
	return out
}

func refFlags(cmd *cobra.Command) []RefFlag {
	var out []RefFlag
	cmd.LocalNonPersistentFlags().VisitAll(func(f *pflag.Flag) {
		if f.Hidden || f.Name == "help" {
			return
		}
		name := "--" + f.Name
		if t := f.Value.Type(); t != "bool" {
			name += " " + t
		}
		out = append(out, RefFlag{Name: name, Usage: f.Usage})
	})
	return out
}
