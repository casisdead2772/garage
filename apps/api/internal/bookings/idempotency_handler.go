package bookings

import "github.com/labstack/echo/v4"

func writeIdempotentResponse(c echo.Context, stored *storedIdempotentResponse) error {
	if stored == nil {
		return nil
	}
	return c.JSONBlob(stored.status, stored.body)
}
