package bidding

import (
	"errors"
	"time"

	"github.com/BaazaouiHamza/mazad/internal/money"
)

type Bid struct {
	ID      int64
	Bidder  int64
	Maximum money.Millimes
	Number  int64
}

func Evaluate(startPrice, reservePrice money.Millimes,
	bids []Bid) (leadingBid Bid, visiblePrice money.Millimes, ok bool) {
	visiblePrice = startPrice
	if len(bids) == 0 {
		return
	}
	leadingBid = bids[0]
	ok = true
	for i := 1; i < len(bids); i++ {
		if bids[i].Maximum > leadingBid.Maximum {
			leadingBid = bids[i]
		} else if bids[i].Maximum == leadingBid.Maximum && bids[i].Number < leadingBid.Number {
			leadingBid = bids[i]
		}

	}
	var bestMaximum money.Millimes
	for _, bid := range bids {
		if bid.Bidder != leadingBid.Bidder && bid.Maximum > bestMaximum {
			bestMaximum = bid.Maximum
		}
	}

	// one step above the best other bidder, capped at the leader's maximum.
	if bestMaximum > 0 {
		visiblePrice = min(NextPrice(bestMaximum), leadingBid.Maximum)
	}

	// once the leader's maximum reaches the reserve, the price is at least the reserve.
	if leadingBid.Maximum >= reservePrice && visiblePrice < reservePrice {
		visiblePrice = reservePrice
	}

	return
}

func NextPrice(price money.Millimes) money.Millimes {
	switch {
	case price >= 0 && price < 50_000:
		return price + 1_000
	case price >= 50_000 && price < 500_000:
		return price + 5_000
	case price >= 500_000 && price < 1_000_000:
		return price + 10_000
	case price >= 1_000_000 && price < 5_000_000:
		return price + 25_000
	default:
		return price + 50_000
	}

}

var (
	ErrBelowMinimum       = errors.New("amount is below the minimum bid")
	ErrNotAboveOwnMaximum = errors.New("amount isn't higher than your current maximum")
)

func CheckAmount(bidder int64, amount, visiblePrice money.Millimes, leadingBid Bid, hasLeader bool) error {
	switch {
	case !hasLeader:
		if amount < visiblePrice {
			return ErrBelowMinimum
		}
	case leadingBid.Bidder == bidder:
		if amount <= leadingBid.Maximum {
			return ErrNotAboveOwnMaximum
		}
	default: // someone else leads
		if amount < NextPrice(visiblePrice) {
			return ErrBelowMinimum
		}
	}
	return nil
}

// softCloseWindow is how long before the end a bid extends the auction,
// and how much time remains after that bid.
const softCloseWindow = 2 * time.Minute

// EndTimeAfterBid returns the auction's end time after a bid.
// The bid must already be accepted: for a bid processed after endTime,
// this would reopen the auction.
func EndTimeAfterBid(endTime, bidProcessedAt time.Time, priceOrLeaderChanged bool) time.Time {
	if priceOrLeaderChanged && endTime.Sub(bidProcessedAt) <= softCloseWindow {
		return bidProcessedAt.Add(softCloseWindow)
	}

	return endTime
}
