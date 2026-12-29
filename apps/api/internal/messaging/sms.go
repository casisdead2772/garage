package messaging

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const (
	// PurposeLoginCode is a one-time code for signing in.
	PurposeLoginCode Purpose = "login_code"
	// PurposeVisit is a message about a visit: a change or a reminder.
	PurposeVisit Purpose = "visit"
	// PurposeNotice is about access to a service: an ownership dispute or an invitation.
	PurposeNotice Purpose = "notice"
)

const smsTimeout = 8 * time.Second

// SMSConfig describes an HTTP gateway. Token is a secret from the environment.
type SMSConfig struct {
	URL   string
	Token string
	From  string
}

// NewSMS returns the sender of text messages, or nil when none may be used.
// Without a gateway development only logs a masked line, and production sends
// nothing: config.Load refuses to start it that way.
func NewSMS(environment string, config SMSConfig, logger *slog.Logger) Sender {
	if config.URL != "" {
		gateway := smsGateway{config: config, client: &http.Client{Timeout: smsTimeout, CheckRedirect: noRedirects}}
		if environment == "production" {
			return gateway
		}
		return developmentGateway{gateway: gateway, logger: logger}
	}
	if environment == "production" {
		return nil
	}
	return maskedLogSender{logger: logger}
}

// smsGateway posts the common form fields from, to and message with a bearer
// token. Buggregator reads the same fields at /sms.
type smsGateway struct {
	config SMSConfig
	client *http.Client
}

func (g smsGateway) Send(ctx context.Context, message Message) error {
	form := url.Values{"to": {message.To}, "message": {message.Text}, "format": {"json"}, "encoding": {"utf-8"}}
	if g.config.From != "" {
		form.Set("from", g.config.From)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, g.config.URL, strings.NewReader(form.Encode()))
	if err != nil {
		return &DeliveryError{Reason: "the address of the sms gateway is invalid"}
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if g.config.Token != "" {
		request.Header.Set("Authorization", "Bearer "+g.config.Token)
	}
	response, err := g.client.Do(request)
	if err != nil {
		return transportError("sms gateway", err)
	}
	defer response.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(response.Body, 64<<10))
	if response.StatusCode < 200 || response.StatusCode > 299 {
		return statusError("sms gateway", response)
	}
	// Some gateways report a refusal in the body of a successful answer.
	var answer struct {
		Error any `json:"error"`
	}
	if json.Unmarshal(body, &answer) == nil && answer.Error != nil && answer.Error != false && answer.Error != "" {
		return &DeliveryError{Reason: "sms gateway refused the message"}
	}
	return nil
}

// developmentGateway lets sign-in and claims work while the local trap is off:
// the test code is known without the message.
type developmentGateway struct {
	gateway Sender
	logger  *slog.Logger
}

func (g developmentGateway) Send(ctx context.Context, message Message) error {
	err := g.gateway.Send(ctx, message)
	if err != nil && (message.Purpose == PurposeLoginCode || message.Purpose == PurposeClaimCode) {
		g.logger.WarnContext(ctx, "development sms gateway failed, use the test code",
			slog.String("purpose", string(message.Purpose)), slog.String("to", MaskPhone(message.To)), slog.String("error", err.Error()))
		return nil
	}
	return err
}

type maskedLogSender struct{ logger *slog.Logger }

func (s maskedLogSender) Send(ctx context.Context, message Message) error {
	text := message.Text
	if message.Purpose == PurposeLoginCode || message.Purpose == PurposeClaimCode {
		text = MaskCodes(text)
	}
	s.logger.InfoContext(ctx, "development sms, not sent",
		slog.String("purpose", string(message.Purpose)), slog.String("to", MaskPhone(message.To)), slog.String("text", text))
	return nil
}

// MaskPhone keeps the country prefix and the last two digits.
func MaskPhone(phone string) string {
	if len(phone) < 8 {
		return "***"
	}
	return phone[:3] + "***" + phone[len(phone)-2:]
}

var codePattern = regexp.MustCompile(`\d{4,}`)

// MaskCodes hides every number long enough to be a one-time code.
func MaskCodes(text string) string { return codePattern.ReplaceAllString(text, "******") }
