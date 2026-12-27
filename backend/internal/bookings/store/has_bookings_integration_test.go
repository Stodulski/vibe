//go:build integration

package store_test

import (
	"context"
	"testing"
	"time"

	bookingstore "github.com/stodulski/vibe-server/internal/bookings/store"
	datatest "github.com/stodulski/vibe-server/internal/data/datatest"
)

// The dashboard asks a new owner to load their first bookings until the
// complex has one. "Has one" is any booking the owner has, on any date: a
// cancelled booking or a visitor's unpaid checkout is not one.
func TestDashboardStatsSaysWhetherTheComplexHasAnyBooking(t *testing.T) {
	unpaid := bookingstore.CollectionStatus(bookingstore.CollectionStatusUnpaid)
	none := bookingstore.RefundStatus(bookingstore.RefundStatusNone)
	cases := []struct {
		name string
		opts *datatest.BookingOptions
		want bool
	}{
		{name: "no bookings at all", opts: nil, want: false},
		{name: "an owner booking last week", opts: &datatest.BookingOptions{
			StartTime: "20:00", EndTime: "21:30", Status: "confirmed", CollectionStatus: unpaid, RefundStatus: none,
		}, want: true},
		{name: "only a cancelled booking", opts: &datatest.BookingOptions{
			StartTime: "20:00", EndTime: "21:30", Status: "cancelled", CollectionStatus: unpaid, RefundStatus: none,
		}, want: false},
		{name: "only a visitor's unpaid checkout", opts: &datatest.BookingOptions{
			StartTime: "20:00", EndTime: "21:30", Status: "pending", CollectionStatus: unpaid, RefundStatus: none, Public: true,
		}, want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := datatest.Isolated(t)
			ctx := f.Scoped(context.Background())
			today := time.Now()
			if tc.opts != nil {
				b := f.NewBooking(*tc.opts)
				b.Date = today.AddDate(0, 0, -7)
				if err := f.Stores.Bookings.Insert(ctx, b); err != nil {
					t.Fatalf("inserting the booking: %v", err)
				}
			}

			stats, err := f.Stores.Bookings.GetDashboardStats(ctx, f.ComplexID, today)
			if err != nil {
				t.Fatalf("GetDashboardStats: %v", err)
			}
			if stats.HasBookings != tc.want {
				t.Errorf("HasBookings = %v, want %v", stats.HasBookings, tc.want)
			}
		})
	}
}
