package notifications

import (
	"context"
	"sync"

	"pasat/apps/api/internal/outbox"
)

// Run sends notifications until ctx is cancelled and returns when the messages
// in progress are finished. It is safe to run in every replica of the API.
func (d *Dispatcher) Run(ctx context.Context) {
	var group sync.WaitGroup
	group.Go(func() { outbox.NewQueue(d.pool, d.logger, d.lanes()...).Run(ctx) })
	group.Go(func() { d.runSchedule(ctx) })
	if d.options.Telegram != nil {
		group.Go(func() { d.pollTelegram(ctx) })
	}
	group.Wait()
}
