package messaging

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// DeliveryError explains a refused message without the recipient, the text or
// any secret, so it is safe to log and to store.
type DeliveryError struct {
	Reason string
	// Permanent means that the same message will never be accepted.
	Permanent bool
	// RecipientGone means that this address does not accept messages any more.
	RecipientGone bool
	// RetryAfter is the pause the channel asked for.
	RetryAfter time.Duration
}

func (e *DeliveryError) Error() string { return e.Reason }

// transportError drops the URL, which may contain a token.
func transportError(channel string, err error) error {
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		if urlErr.Timeout() {
			return &DeliveryError{Reason: channel + " did not answer in time"}
		}
		err = urlErr.Err
	}
	return &DeliveryError{Reason: fmt.Sprintf("%s is unreachable: %v", channel, err)}
}

func statusError(channel string, response *http.Response) *DeliveryError {
	result := &DeliveryError{
		Reason:    fmt.Sprintf("%s answered with status %d", channel, response.StatusCode),
		Permanent: response.StatusCode == http.StatusBadRequest || response.StatusCode == http.StatusUnprocessableEntity,
	}
	if seconds, err := strconv.Atoi(response.Header.Get("Retry-After")); err == nil && seconds > 0 {
		result.RetryAfter = time.Duration(seconds) * time.Second
	}
	return result
}

// noRedirects keeps credentials and phone numbers from following a redirect.
func noRedirects(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
