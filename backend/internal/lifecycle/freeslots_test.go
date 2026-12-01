package lifecycle

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/stodulski/vibe-server/internal/courts"
	"github.com/stodulski/vibe-server/internal/mailer"
)

type fakeGrid struct {
	resp *courts.AvailabilityResponse
	err  error
	date string
	dur  int
}

func (f *fakeGrid) Availability(_ context.Context, _ string, dateStr string, _ time.Time, duration int) (*courts.AvailabilityResponse, error) {
	f.date, f.dur = dateStr, duration
	return f.resp, f.err
}

func TestFreeSlotsKeepsOnlyAvailableStartsInTradingOrder(t *testing.T) {
	grid := &fakeGrid{resp: &courts.AvailabilityResponse{IsOpen: true, Courts: []courts.CourtAvailability{
		{CourtName: "Cancha 1", Slots: []courts.AvailabilitySlot{
			// A venue open past midnight: 00:30 is the last slot of the window, not the first.
			{StartTime: "00:30", StartMin: 1470, Available: true},
			{StartTime: "20:00", StartMin: 1200, Available: false},
			{StartTime: "22:30", StartMin: 1350, Available: true},
			{StartTime: "21:00", StartMin: 1260, Available: true},
		}},
		{CourtName: "Cancha 2 (llena)", Slots: []courts.AvailabilitySlot{{StartTime: "18:00", StartMin: 1080, Available: false}}},
	}}}

	got, err := CourtsFreeSlots{Grid: grid}.FreeSlots(context.Background(), "padel-norte", art(2026, 12, 7, 0, 0))
	if err != nil {
		t.Fatalf("FreeSlots: %v", err)
	}
	want := []mailer.CourtFreeSlots{{Court: "Cancha 1", Starts: []string{"21:00", "22:30", "00:30"}, Open: "20:00", Close: "02:00"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v (a full court is left out, and the overnight slot sorts last)", got, want)
	}
	if grid.date != "2026-12-07" || grid.dur != 90 {
		t.Errorf("asked for %s at %d minutes, want 2026-12-07 at the default 90", grid.date, grid.dur)
	}
}

func TestFreeSlotsPassesAGridErrorOn(t *testing.T) {
	_, err := CourtsFreeSlots{Grid: &fakeGrid{err: errors.New("no such complex")}}.FreeSlots(context.Background(), "x", art(2026, 12, 7, 0, 0))
	if err == nil {
		t.Fatal("want the grid's error")
	}
}
