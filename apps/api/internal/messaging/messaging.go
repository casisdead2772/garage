// Package messaging sends short texts to people: sign-in and claim codes now,
// booking notifications later.
//
// Domain packages depend only on Sender. To add a real channel (SMS, Telegram),
// implement Sender and return it from New for the production environment.
// A nil Sender means "nothing can be sent": callers must refuse the action
// instead of pretending that a message went out.
package messaging

import (
	"context"
	"log/slog"
)

// Purpose tells a channel why the message is sent, for routing, templates and
// limits. It carries no personal data and is safe to log.
type Purpose string

// PurposeClaimCode is a one-time code that proves access to a number of a service card.
const PurposeClaimCode Purpose = "claim_code"

type Message struct {
	// To is a phone number in E.164 format.
	To string
	// Text is the complete text for the recipient. It may contain a secret code,
	// so an implementation must not log it in production.
	Text    string
	Purpose Purpose
}

type Sender interface {
	// Send returns nil when the channel accepted the message, not when it was read.
	Send(ctx context.Context, message Message) error
}

// New returns the sender for the environment, or nil when there is none.
func New(environment string, logger *slog.Logger) Sender {
	if environment == "production" {
		// No real channel exists yet.
		return nil
	}
	return developmentSender{logger: logger}
}

// developmentSender writes messages to the log, so that a code can be read
// without a phone. New never returns it for production.
type developmentSender struct {
	logger *slog.Logger
}

func (s developmentSender) Send(ctx context.Context, message Message) error {
	s.logger.InfoContext(ctx, "development message, not sent",
		slog.String("purpose", string(message.Purpose)),
		slog.String("to", message.To),
		slog.String("text", message.Text),
	)
	return nil
}
