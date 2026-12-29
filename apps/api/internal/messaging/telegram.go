package messaging

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	DefaultTelegramURL = "https://api.telegram.org"

	telegramTimeout = 8 * time.Second
	// TelegramPollTimeout is how long Telegram may hold an empty answer to Updates.
	TelegramPollTimeout = 25 * time.Second
)

// Telegram is a client of the Bot API. As a Sender it takes a chat id in To.
type Telegram struct {
	baseURL string
	token   string
	client  *http.Client

	mu       sync.Mutex
	username string
}

// NewTelegram returns nil without a token: Telegram is not configured.
func NewTelegram(baseURL, token string) *Telegram {
	if token == "" {
		return nil
	}
	if baseURL == "" {
		baseURL = DefaultTelegramURL
	}
	return &Telegram{baseURL: strings.TrimRight(baseURL, "/"), token: token, client: &http.Client{CheckRedirect: noRedirects}}
}

// Button has either Data, returned in a callback, or URL.
type Button struct {
	Text string `json:"text"`
	Data string `json:"callback_data,omitempty"`
	URL  string `json:"url,omitempty"`
}

type telegramKeyboard struct {
	Rows [][]Button `json:"inline_keyboard"`
}

func (t *Telegram) Send(ctx context.Context, message Message) error {
	return t.SendButtons(ctx, message, nil)
}

// SendButtons sends plain text: no markup is parsed, so names need no escaping.
func (t *Telegram) SendButtons(ctx context.Context, message Message, rows [][]Button) error {
	chatID, err := strconv.ParseInt(message.To, 10, 64)
	if err != nil {
		return &DeliveryError{Reason: "invalid telegram chat id", Permanent: true}
	}
	body := map[string]any{
		"chat_id": chatID, "text": message.Text,
		"link_preview_options": map[string]bool{"is_disabled": true},
	}
	if len(rows) > 0 {
		body["reply_markup"] = telegramKeyboard{Rows: rows}
	}
	return t.call(ctx, telegramTimeout, "sendMessage", body, nil)
}

// ReplaceText changes a sent message and removes its buttons.
func (t *Telegram) ReplaceText(ctx context.Context, chatID, messageID int64, text string) error {
	return t.call(ctx, telegramTimeout, "editMessageText", map[string]any{
		"chat_id": chatID, "message_id": messageID, "text": text,
		"link_preview_options": map[string]bool{"is_disabled": true},
	}, nil)
}

// AnswerCallback stops the progress of a pressed button and shows the text.
func (t *Telegram) AnswerCallback(ctx context.Context, callbackID, text string) error {
	return t.call(ctx, telegramTimeout, "answerCallbackQuery", map[string]any{"callback_query_id": callbackID, "text": text}, nil)
}

type TelegramUser struct {
	ID int64 `json:"id"`
}

type TelegramChat struct {
	ID   int64  `json:"id"`
	Type string `json:"type"`
}

type TelegramMessage struct {
	ID   int64         `json:"message_id"`
	From *TelegramUser `json:"from"`
	Chat TelegramChat  `json:"chat"`
	Text string        `json:"text"`
}

type TelegramCallback struct {
	ID      string           `json:"id"`
	From    TelegramUser     `json:"from"`
	Message *TelegramMessage `json:"message"`
	Data    string           `json:"data"`
}

type TelegramUpdate struct {
	ID       int64             `json:"update_id"`
	Message  *TelegramMessage  `json:"message"`
	Callback *TelegramCallback `json:"callback_query"`
}

// Updates waits for new updates. An offset confirms everything before it.
func (t *Telegram) Updates(ctx context.Context, offset int64) ([]TelegramUpdate, error) {
	var updates []TelegramUpdate
	err := t.call(ctx, TelegramPollTimeout+10*time.Second, "getUpdates", map[string]any{
		"offset": offset, "timeout": int(TelegramPollTimeout.Seconds()),
		"allowed_updates": []string{"message", "callback_query"},
	}, &updates)
	return updates, err
}

// Username is asked once and remembered: links to the bot need it.
func (t *Telegram) Username(ctx context.Context) (string, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.username != "" {
		return t.username, nil
	}
	var bot struct {
		Username string `json:"username"`
	}
	if err := t.call(ctx, telegramTimeout, "getMe", map[string]any{}, &bot); err != nil {
		return "", err
	}
	if bot.Username == "" {
		return "", &DeliveryError{Reason: "telegram returned no bot username"}
	}
	t.username = bot.Username
	return t.username, nil
}

func (t *Telegram) call(ctx context.Context, timeout time.Duration, method string, body, result any) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	encoded, err := json.Marshal(body)
	if err != nil {
		return &DeliveryError{Reason: "telegram request cannot be encoded", Permanent: true}
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, t.baseURL+"/bot"+t.token+"/"+method, bytes.NewReader(encoded))
	if err != nil {
		return &DeliveryError{Reason: "the telegram address is invalid"}
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := t.client.Do(request)
	if err != nil {
		return transportError("telegram", err)
	}
	defer response.Body.Close()
	var answer struct {
		OK          bool            `json:"ok"`
		Result      json.RawMessage `json:"result"`
		Description string          `json:"description"`
		Parameters  struct {
			RetryAfter int `json:"retry_after"`
		} `json:"parameters"`
	}
	decodeErr := json.NewDecoder(response.Body).Decode(&answer)
	if response.StatusCode != http.StatusOK || !answer.OK {
		failure := statusError("telegram "+method, response)
		if answer.Parameters.RetryAfter > 0 {
			failure.RetryAfter = time.Duration(answer.Parameters.RetryAfter) * time.Second
		}
		// 403: the person blocked the bot or never started it.
		if response.StatusCode == http.StatusForbidden || strings.Contains(answer.Description, "chat not found") {
			failure.Permanent, failure.RecipientGone = true, true
		}
		return failure
	}
	if decodeErr != nil {
		return &DeliveryError{Reason: "telegram returned an unreadable answer"}
	}
	if result == nil {
		return nil
	}
	if err := json.Unmarshal(answer.Result, result); err != nil {
		return &DeliveryError{Reason: "telegram returned an unexpected answer"}
	}
	return nil
}
