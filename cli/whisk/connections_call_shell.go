//purity:shell

package whisk

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/whisk-run/cli/internal/api"
	"github.com/whisk-run/cli/internal/output"
	"github.com/whisk-run/contract/endpoints"
)

// connectionsWithCall is whisk connections with its call command.
func connectionsWithCall(s *session) *cobra.Command {
	connections := connectionsCmd(s)
	connections.AddCommand(connectionsCallCmd(s))
	return connections
}

// connectionsCallCmd is whisk connections call with its flags.
func connectionsCallCmd(s *session) *cobra.Command {
	var query, data string
	var headers []string
	c := connectionsCallCommand(func(_ *cobra.Command, args []string) error {
		return s.connectionsCall(args, query, headers, data)
	})
	c.Flags().StringVar(&query, "query", "", "the query, without its ?")
	c.Flags().StringArrayVarP(&headers, "header", "H", nil, `a header the outside system asks for, "Name: value"; repeat for more`)
	c.Flags().StringVar(&data, "data", "", "the body, @file for a file or - for stdin")
	return c
}

func (s *session) connectionsCall(args []string, query string, headers []string, data string) error {
	body, err := callBodyOf(data).read(s)
	if err != nil {
		return err
	}
	name, in, err := connectionCallOf(args, query, headers, data, body)
	if err != nil {
		return err
	}
	client, org, app, err := s.appClient()
	if err != nil {
		return err
	}
	out, err := api.Send(s.ctx, client, endpoints.CallConnection, in, org, app, name)
	if err != nil {
		return wrap(err)
	}
	text := connectionCallText(name, out)
	s.printer.Result(connectionCallJSON(org, app, name, out), func(w io.Writer) { _, _ = fmt.Fprint(w, text) })
	return nil
}

func (noBody) read(*session) ([]byte, error) { return nil, nil }

func (b literalBody) read(*session) ([]byte, error) { return []byte(b.text), nil }

func (b inputBody) read(s *session) ([]byte, error) {
	raw, err := s.readInput(b.from)
	if err != nil {
		return nil, output.New("INVALID_REQUEST", "The body could not be read: "+err.Error(), "Check the path after @, relative to the working directory.", map[string]any{"data": b.data})
	}
	return decodeText(raw), nil
}
