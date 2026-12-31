package bidding

import (
	"errors"
	"testing"
	"time"

	"github.com/BaazaouiHamza/mazad/internal/money"
)

func TestEvaluate(t *testing.T) {
	tests := []struct {
		name             string
		bids             []Bid
		wantPrice        money.Millimes
		wantOk           bool
		wantLeadingBidID int64
		reservePrice     money.Millimes
	}{
		{
			name: "single bidder pays the start price",
			bids: []Bid{
				{ID: 1, Bidder: 10, Maximum: 120_000, Number: 1},
			},
			wantPrice:        100_000,
			wantOk:           true,
			wantLeadingBidID: 1,
		},
		{
			name:             "no bids",
			wantPrice:        100_000,
			wantOk:           false,
			wantLeadingBidID: 0,
		},
		{
			name: "second bidder leads",
			bids: []Bid{
				{ID: 1, Bidder: 10, Maximum: 100_000, Number: 1},
				{ID: 2, Bidder: 20, Maximum: 150_000, Number: 2},
			},
			wantPrice:        105_000,
			wantOk:           true,
			wantLeadingBidID: 2,
		},
		{
			name: "leader doesn't bid against themselves",
			bids: []Bid{
				{ID: 1, Bidder: 10, Maximum: 100_000, Number: 1},
				{ID: 2, Bidder: 20, Maximum: 150_000, Number: 2},
				{ID: 3, Bidder: 20, Maximum: 180_000, Number: 3},
			},
			wantPrice:        105_000,
			wantOk:           true,
			wantLeadingBidID: 3,
		},
		{
			name: "third bidder leads",
			bids: []Bid{
				{ID: 1, Bidder: 10, Maximum: 100_000, Number: 1},
				{ID: 2, Bidder: 20, Maximum: 150_000, Number: 2},
				{ID: 3, Bidder: 30, Maximum: 200_000, Number: 3},
			},
			wantPrice:        155_000,
			wantOk:           true,
			wantLeadingBidID: 3,
		},
		{
			name: "only bidder raises their maximum",
			bids: []Bid{
				{ID: 1, Bidder: 20, Maximum: 150_000, Number: 1},
				{ID: 2, Bidder: 20, Maximum: 180_000, Number: 2},
			},
			wantPrice:        100_000,
			wantOk:           true,
			wantLeadingBidID: 2,
		},
		{
			name: "price is capped at the leader's maximum",
			bids: []Bid{
				{ID: 1, Bidder: 10, Maximum: 250_000, Number: 1},
				{ID: 2, Bidder: 20, Maximum: 252_000, Number: 2},
			},
			wantPrice:        252_000,
			wantOk:           true,
			wantLeadingBidID: 2,
		},
		{
			name: "tie, earlier bid last in the list",
			bids: []Bid{
				{ID: 2, Bidder: 20, Maximum: 250_000, Number: 2},
				{ID: 1, Bidder: 10, Maximum: 250_000, Number: 1},
			},
			wantPrice:        250_000,
			wantOk:           true,
			wantLeadingBidID: 1,
		},
		{
			name: "tie, earlier bid first in the list",
			bids: []Bid{
				{ID: 1, Bidder: 10, Maximum: 250_000, Number: 1},
				{ID: 2, Bidder: 20, Maximum: 250_000, Number: 2},
			},
			wantPrice:        250_000,
			wantOk:           true,
			wantLeadingBidID: 1,
		},
		{
			name: "reserve not reached",
			bids: []Bid{
				{ID: 1, Bidder: 10, Maximum: 150_000, Number: 1},
			},
			wantPrice:        100_000,
			wantOk:           true,
			wantLeadingBidID: 1,
			reservePrice:     200_000,
		},
		{
			name: "reserve reached",
			bids: []Bid{
				{ID: 1, Bidder: 10, Maximum: 150_000, Number: 1},
				{ID: 2, Bidder: 20, Maximum: 250_000, Number: 2},
			},
			wantPrice:        200_000,
			wantOk:           true,
			wantLeadingBidID: 2,
			reservePrice:     200_000,
		},
		{
			name: "price already above the reserve",
			bids: []Bid{
				{ID: 1, Bidder: 10, Maximum: 150_000, Number: 1},
				{ID: 2, Bidder: 20, Maximum: 250_000, Number: 2},
				{ID: 3, Bidder: 30, Maximum: 230_000, Number: 3},
			},
			wantPrice:        235_000,
			wantOk:           true,
			wantLeadingBidID: 2,
			reservePrice:     200_000,
		},
		{
			name: "single bidder reaches the reserve",
			bids: []Bid{
				{ID: 1, Bidder: 10, Maximum: 250_000, Number: 1},
			},
			wantPrice:        200_000,
			wantOk:           true,
			wantLeadingBidID: 1,
			reservePrice:     200_000,
		},
		{
			name: "maximum equals the reserve",
			bids: []Bid{
				{ID: 1, Bidder: 10, Maximum: 200_000, Number: 1},
			},
			wantPrice:        200_000,
			wantOk:           true,
			wantLeadingBidID: 1,
			reservePrice:     200_000,
		},
		{
			name: "two bidders, reserve not reached",
			bids: []Bid{
				{ID: 1, Bidder: 10, Maximum: 150_000, Number: 1},
				{ID: 2, Bidder: 20, Maximum: 180_000, Number: 2},
			},
			wantPrice:        155_000,
			wantOk:           true,
			wantLeadingBidID: 2,
			reservePrice:     200_000,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			winningBid, visiblePrice, ok := Evaluate(100_000, tt.reservePrice, tt.bids)
			if visiblePrice != tt.wantPrice {
				t.Errorf("visible price should be %d but got %d", tt.wantPrice, visiblePrice)
			}
			if winningBid.ID != tt.wantLeadingBidID {
				t.Errorf("leading bid should be %d but got %d", tt.wantLeadingBidID, winningBid.ID)
			}
			if tt.wantOk != ok {
				t.Errorf("ok should be %t but got %t", tt.wantOk, ok)
			}
		})
	}

}

func TestNextPrice(t *testing.T) {
	tests := []struct {
		name      string
		price     money.Millimes
		wantPrice money.Millimes
	}{
		{
			name:      "0 - under 50 DT lower",
			price:     0,
			wantPrice: 1_000,
		},
		{
			name:      "0 - under 50 DT upper",
			price:     49_999,
			wantPrice: 50_999,
		},
		{
			name:      "50 - under 500 DT lower",
			price:     50_000,
			wantPrice: 55_000,
		},
		{
			name:      "50 - under 500 DT upper",
			price:     499_999,
			wantPrice: 504_999,
		},
		{
			name:      "500 - under 1,000 DT lower",
			price:     500_000,
			wantPrice: 510_000,
		},
		{
			name:      "500 - under 1,000 DT upper",
			price:     999_999,
			wantPrice: 1_009_999,
		},
		{
			name:      "1,000 - under 5,000 DT lower",
			price:     1_000_000,
			wantPrice: 1_025_000,
		},
		{
			name:      "1,000 - under 5,000 DT upper",
			price:     4_999_999,
			wantPrice: 5_024_999,
		},
		{
			name:      "5,000 DT and above",
			price:     5_000_000,
			wantPrice: 5_050_000,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotPrice := NextPrice(tt.price)
			if gotPrice != tt.wantPrice {
				t.Errorf("prices are wrong expected %d got %d", tt.wantPrice, gotPrice)
			}
		})
	}
}

func TestCheckAmount(t *testing.T) {
	tests := []struct {
		name         string
		visiblePrice money.Millimes
		amount       money.Millimes
		leadingBid   Bid
		hasLeader    bool
		bidder       int64
		wantErr      error
	}{
		{
			name:         "nobody leads but amount below minimum",
			visiblePrice: 100_000,
			amount:       99_999,
			leadingBid:   Bid{},
			hasLeader:    false,
			bidder:       1,
			wantErr:      ErrBelowMinimum,
		},
		{
			name:         "nobody leads but amount is at least the price",
			visiblePrice: 100_000,
			amount:       100_000,
			leadingBid:   Bid{},
			hasLeader:    false,
			bidder:       1,
			wantErr:      nil,
		},
		{
			name:         "amount is below the next step price",
			visiblePrice: 155_000,
			amount:       158_000,
			leadingBid:   Bid{ID: 1, Bidder: 2, Maximum: 200_000, Number: 1},
			hasLeader:    true,
			bidder:       1,
			wantErr:      ErrBelowMinimum,
		},
		{
			name:         "amount is at least the next step price",
			visiblePrice: 155_000,
			amount:       160_000,
			leadingBid:   Bid{ID: 1, Bidder: 2, Maximum: 200_000, Number: 1},
			hasLeader:    true,
			bidder:       1,
			wantErr:      nil,
		},
		{
			name:         "leader bids but amount is not above own maximum",
			visiblePrice: 155_000,
			amount:       200_000,
			leadingBid:   Bid{ID: 1, Bidder: 1, Maximum: 200_000, Number: 1},
			hasLeader:    true,
			bidder:       1,
			wantErr:      ErrNotAboveOwnMaximum,
		},
		{
			name:         "leader bids but amount is above own maximum",
			visiblePrice: 155_000,
			amount:       201_000,
			leadingBid:   Bid{ID: 1, Bidder: 1, Maximum: 200_000, Number: 1},
			hasLeader:    true,
			bidder:       1,
			wantErr:      nil,
		},
		{
			name:         "leader offers less than the visible price",
			visiblePrice: 155_000,
			amount:       150_000,
			leadingBid:   Bid{ID: 1, Bidder: 1, Maximum: 200_000, Number: 1},
			hasLeader:    true,
			bidder:       1,
			wantErr:      ErrNotAboveOwnMaximum,
		},
		{
			name:         "leader raises by less than one step",
			visiblePrice: 250_000,
			amount:       252_000,
			leadingBid:   Bid{ID: 1, Bidder: 1, Maximum: 250_000, Number: 1},
			hasLeader:    true,
			bidder:       1,
			wantErr:      nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := CheckAmount(tt.bidder, tt.amount, tt.visiblePrice, tt.leadingBid, tt.hasLeader)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("expected %v got %v", tt.wantErr, err)
			}
		})
	}
}

func TestEndTimeAfterBid(t *testing.T) {
	tests := []struct {
		name                 string
		endTime              time.Time
		bidProcessedAt       time.Time
		priceOrLeaderChanged bool
		wantTime             time.Time
	}{
		{
			name:                 "change before the last 2 minutes doesn't extend",
			endTime:              time.Date(2026, time.January, 1, 20, 0, 0, 0, time.UTC),
			bidProcessedAt:       time.Date(2026, time.January, 1, 19, 57, 30, 0, time.UTC),
			priceOrLeaderChanged: true,
			wantTime:             time.Date(2026, time.January, 1, 20, 0, 0, 0, time.UTC),
		},
		{
			name:                 "change in the last 2 minutes extends",
			endTime:              time.Date(2026, time.January, 1, 20, 0, 0, 0, time.UTC),
			bidProcessedAt:       time.Date(2026, time.January, 1, 19, 59, 00, 0, time.UTC),
			priceOrLeaderChanged: true,
			wantTime:             time.Date(2026, time.January, 1, 20, 1, 0, 0, time.UTC),
		},
		{
			name:                 "no change in the last 2 minutes doesn't extend",
			endTime:              time.Date(2026, time.January, 1, 20, 1, 0, 0, time.UTC),
			bidProcessedAt:       time.Date(2026, time.January, 1, 20, 00, 30, 0, time.UTC),
			priceOrLeaderChanged: false,
			wantTime:             time.Date(2026, time.January, 1, 20, 1, 0, 0, time.UTC),
		},
		{
			name:                 "2 minutes count from the bid, not from the old end",
			endTime:              time.Date(2026, time.January, 1, 20, 1, 0, 0, time.UTC),
			bidProcessedAt:       time.Date(2026, time.January, 1, 20, 0, 50, 0, time.UTC),
			priceOrLeaderChanged: true,
			wantTime:             time.Date(2026, time.January, 1, 20, 2, 50, 0, time.UTC),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotEndTime := EndTimeAfterBid(tt.endTime, tt.bidProcessedAt, tt.priceOrLeaderChanged)
			if !gotEndTime.Equal(tt.wantTime) {
				t.Errorf("got end time is %v want %v", gotEndTime, tt.wantTime)
			}
		})
	}
}
