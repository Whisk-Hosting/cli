//purity:shell

package whisk

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/whisk-run/cli/internal/api"
	"github.com/whisk-run/contract/apitypes"
	"github.com/whisk-run/contract/endpoints"
)

func inboxWithAddresses(s *session) *cobra.Command {
	inbox := inboxCmd(s)
	inbox.AddCommand(inboxAddressesCmd(s))
	return inbox
}

func inboxAddressesCmd(s *session) *cobra.Command {
	var label string
	addresses := inboxAddressesCommand(func(*cobra.Command, []string) error { return s.listInboxAddresses() })
	add := inboxAddressAddCommand(func(_ *cobra.Command, args []string) error { return s.addInboxAddress(args[0], label) })
	add.Flags().StringVar(&label, "label", "", `what the address is for, sent with each delivery, such as "Northside agency"`)
	remove := inboxAddressRemoveCommand(func(_ *cobra.Command, args []string) error { return s.removeInboxAddress(args[0]) })
	addresses.AddCommand(add, remove)
	return addresses
}

func (s *session) listInboxAddresses() error {
	client, org, app, err := s.appClient()
	if err != nil {
		return err
	}
	got, err := api.Call(s.ctx, client, endpoints.ListInboxAddresses, org, app)
	if err != nil {
		return wrap(err)
	}
	text := inboxAddressesText(got.Addresses)
	s.printer.Result(map[string]any{"org": org, "app": app, "addresses": got.Addresses}, func(w io.Writer) { _, _ = fmt.Fprint(w, text) })
	return nil
}

func (s *session) addInboxAddress(name, label string) error {
	client, org, app, err := s.appClient()
	if err != nil {
		return err
	}
	a, err := api.Send(s.ctx, client, endpoints.AddInboxAddress, apitypes.InboxAddressRequest{Name: name, Label: label}, org, app)
	if err != nil {
		return wrap(err)
	}
	text := inboxAddressesText([]apitypes.InboxAddress{a})
	s.printer.Result(map[string]any{"org": org, "app": app, "address": a}, func(w io.Writer) { _, _ = fmt.Fprint(w, text) })
	return nil
}

func (s *session) removeInboxAddress(id string) error {
	client, org, app, err := s.appClient()
	if err != nil {
		return err
	}
	if err := api.Exec(s.ctx, client, endpoints.RemoveInboxAddress, org, app, id); err != nil {
		return wrap(err)
	}
	s.printer.Result(map[string]any{"org": org, "app": app, "removed": id}, func(w io.Writer) {
		_, _ = fmt.Fprintf(w, "Removed %s. Mail to it no longer reaches the app.\n", id)
	})
	return nil
}
