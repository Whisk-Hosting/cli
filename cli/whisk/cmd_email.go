package whisk

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/whisk-run/cli/internal/api"

	"github.com/spf13/cobra"

	"github.com/whisk-run/cli/internal/output"
	"github.com/whisk-run/contract/apitypes"
	"github.com/whisk-run/contract/endpoints"
)

// emailCmd is the app's sent mail (CLI.md §5.8, CONTROL-PLANE.md §6.12 "Delivery"): what became
// of a message, by the id its send answered, and the business's sending domains.
func emailCmd(s *session) *cobra.Command {
	email := &cobra.Command{Use: "email", Short: "The mail the app sends"}
	status := &cobra.Command{
		Use:   "status <id>",
		Short: "What became of a message the app sent: sent, delayed, delivered, failed, bounced or complained",
		Long: `Reads what became of a message by the id POST .../email/send answered, for the bound app:
its status, the provider's words for it (a bounce's reason, a delay's kind) and each step with its
time. delivered means the receiving server accepted the message; whether it went to the inbox or
the spam folder cannot be known, and only a complaint (the recipient marked it as spam) is
reported. A message's delivery is kept 30 days.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, org, app, err := s.appClient()
			if err != nil {
				return err
			}
			send, err := api.Call(s.ctx, client, endpoints.GetEmailSend, org, app, args[0])
			if err != nil {
				return wrap(err)
			}
			s.printer.Result(map[string]any{"org": org, "app": app, "send": send}, func(w io.Writer) { printEmailSend(s.printer, w, send) })
			return nil
		},
	}
	email.AddCommand(status, emailHeldCmd(s), emailDomainsCmd(s))
	return email
}

// emailHeldCmd is a preview's held mail (CONTROL-PLANE.md §6.12 "Previews send to the team"):
// what the bound app's previews did not send to anyone outside the team, listed, or one opened.
func emailHeldCmd(s *session) *cobra.Command {
	var env string
	var html bool
	cmd := &cobra.Command{
		Use:   "held [id]",
		Short: "The mail the app's previews held from everyone outside the team, or one message opened",
		Long: `A preview sends email only to the business's members. A message to anyone else is held: not
sent, and kept here for the team for 7 days, or until the preview is gone, so a sign-in code or an
order email can be read without mailing a customer. With no id it lists them, newest first
(--env narrows to one preview); with an id it shows the message, its text, or its HTML with
--html.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, org, app, err := s.appClient()
			if err != nil {
				return err
			}
			if len(args) == 1 {
				m, err := api.Call(s.ctx, client, endpoints.GetHeldEmail, org, app, args[0])
				if err != nil {
					return wrap(err)
				}
				s.printer.Result(map[string]any{"org": org, "app": app, "email": m}, func(w io.Writer) { printHeldEmail(w, m, html) })
				return nil
			}
			list, err := api.Send(s.ctx, client, endpoints.ListHeldEmails, endpoints.HeldEmailsQuery{Env: env}, org, app)
			if err != nil {
				return wrap(err)
			}
			s.printer.Result(map[string]any{"org": org, "app": app, "emails": list.Items}, func(w io.Writer) { printHeldEmails(s.printer, w, list.Items) })
			return nil
		},
	}
	cmd.Flags().StringVar(&env, "env", "", "one preview's held mail, by its environment name (preview:<branch>)")
	cmd.Flags().BoolVar(&html, "html", false, "show the message's HTML instead of its text")
	return cmd
}

func printHeldEmails(p output.Printer, w io.Writer, items []apitypes.HeldEmail) {
	if len(items) == 0 {
		fmt.Fprintln(w, "No preview has held any mail in the last 7 days.")
		return
	}
	rows := make([][]string, len(items))
	for i, m := range items {
		rows[i] = []string{m.ID, m.KeptAt.Local().Format(time.DateTime), m.Environment, strings.Join(m.Held, ", "), m.Subject}
	}
	p.Table(w, []string{"ID", "HELD", "PREVIEW", "TO", "SUBJECT"}, rows)
	fmt.Fprintln(w, "\nOpen one with whisk email held <id>.")
}

func printHeldEmail(w io.Writer, m apitypes.HeldEmail, html bool) {
	fmt.Fprintf(w, "From:    %s\nTo:      %s (held, not sent)\nSubject: %s\nPreview: %s, %s\n", m.From, strings.Join(m.Held, ", "),
		m.Subject, m.Environment, m.KeptAt.Local().Format(time.DateTime))
	if m.Attachments > 0 {
		fmt.Fprintf(w, "Attachments: %d, not kept\n", m.Attachments)
	}
	body := m.Text
	if html || body == "" {
		body = m.HTML
	}
	fmt.Fprintf(w, "\n%s\n", body)
}

// emailSendSays is the sentence a person reads for each status. Pure.
var emailSendSays = map[apitypes.EmailSendStatus]string{
	apitypes.EmailSendSent:       "sent: the provider took it and has said nothing since",
	apitypes.EmailSendDelayed:    "delayed: the receiving server has not accepted it yet; the provider keeps trying",
	apitypes.EmailSendDelivered:  "delivered: the receiving server accepted it (inbox or spam folder cannot be known)",
	apitypes.EmailSendFailed:     "failed: the provider could not send it",
	apitypes.EmailSendBounced:    "bounced: the receiving server refused it; stop mailing this address",
	apitypes.EmailSendComplained: "complained: the recipient marked it as spam; stop mailing this address",
}

func printEmailSend(p output.Printer, w io.Writer, send apitypes.EmailSend) {
	says, ok := emailSendSays[send.Status]
	if !ok {
		says = string(send.Status)
	}
	fmt.Fprintf(w, "%s %s\n", send.ID, says)
	if send.Detail != "" {
		fmt.Fprintf(w, "Detail: %s\n", send.Detail)
	}
	rows := make([][]string, len(send.Events))
	for i, e := range send.Events {
		rows[i] = []string{e.At.Local().Format(time.DateTime), string(e.Status)}
	}
	if len(rows) > 0 {
		fmt.Fprintln(w)
		p.Table(w, []string{"AT", "STATUS"}, rows)
	}
}
