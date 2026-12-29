package bidding

import (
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
	if bestMaximum == 0 {
		return leadingBid, visiblePrice, true
	}

	nextPrice := NextPrice(bestMaximum)
	// cap at the leader's maximum
	visiblePrice = min(nextPrice, leadingBid.Maximum)

	return leadingBid, visiblePrice, true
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
