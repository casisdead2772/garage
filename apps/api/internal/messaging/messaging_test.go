package messaging

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
)

func TestNewHasNoSenderInProduction(t *testing.T) {
	if sender := New("production", slog.Default()); sender != nil {
		t.Fatalf("production sender must be nil until a real channel exists, got %T", sender)
	}
}

func TestDevelopmentSenderLogsTheText(t *testing.T) {
	var output bytes.Buffer
	sender := New("development", slog.New(slog.NewTextHandler(&output, nil)))
	if err := sender.Send(context.Background(), Message{To: "+48501002003", Text: "code 654321", Purpose: PurposeClaimCode}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "654321") {
		t.Fatalf("the development log must contain the text: %s", output.String())
	}
}
