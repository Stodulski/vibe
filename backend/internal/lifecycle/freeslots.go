package lifecycle

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/stodulski/vibe-server/internal/courts"
	"github.com/stodulski/vibe-server/internal/mailer"
	"github.com/stodulski/vibe-server/internal/slots"
)

// availabilityGrid is the storefront's availability computation, the one that
// decides what a visitor can book. courts.Service satisfies it.
type availabilityGrid interface {
	Availability(ctx context.Context, slug, dateStr string, date time.Time, duration int) (*courts.AvailabilityResponse, error)
}

// CourtsFreeSlots reads a complex's free hours from the same grid the public
// booking page shows, so the email can never offer an hour a visitor could not
// book: unpriced, booked, blocked and already-started slots are not in it.
type CourtsFreeSlots struct {
	Grid availabilityGrid
}

// FreeSlots returns, per court, the start times still bookable on day for the
// default booking length, earliest first. A closed day or a full one is empty.
func (c CourtsFreeSlots) FreeSlots(ctx context.Context, slug string, day time.Time) ([]mailer.CourtFreeSlots, error) {
	grid, err := c.Grid.Availability(ctx, slug, day.Format("2006-01-02"), day, slots.DefaultDuration)
	if err != nil {
		return nil, err
	}
	var out []mailer.CourtFreeSlots
	for _, court := range grid.Courts {
		free := mailer.CourtFreeSlots{Court: court.CourtName}
		// StartMin, not the clock string: a venue open past midnight lists 00:30
		// after 23:00 and the string sorts it first.
		open := slices.SortedFunc(slices.Values(court.Slots), func(a, b courts.AvailabilitySlot) int {
			return cmp.Compare(a.StartMin, b.StartMin)
		})
		if len(open) > 0 {
			// The court's day, booked or not, so the email's bar spans its hours.
			last := open[len(open)-1]
			free.Open = open[0].StartTime
			free.Close = fmt.Sprintf("%02d:%02d", (last.StartMin+slots.DefaultDuration)/60%24, (last.StartMin+slots.DefaultDuration)%60)
		}
		for _, s := range open {
			if s.Available {
				free.Starts = append(free.Starts, s.StartTime)
			}
		}
		if len(free.Starts) > 0 {
			out = append(out, free)
		}
	}
	return out, nil
}
