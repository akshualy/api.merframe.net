package market

import (
	"math"
	"slices"
	"time"

	"github.com/akshualy/api.merframe.net/internal/wfm"
)

const (
	impactUnits      = 3
	modifiedZCutoff  = 3.5
	madToSigma       = 1.4826
	priceTick        = 1.0
	minRelativeScale = 0.05
	markHalfLife     = 24 * time.Hour
)

type Marks struct {
	Mark    *float64
	MarkMax *float64
	Bid     *float64
	BidMax  *float64
}

func marksOf(b book, s Statistics) Marks {
	var m Marks

	m.Mark, m.Bid = markPrice(b, b.variant.order, s.TradeReference)
	if b.variant.ranked() {
		m.MarkMax, m.BidMax = markPrice(b, b.variant.topRank, s.TradeReferenceMax)
	}
	return m
}

// smoothed adds a max to the bid at the mark after smoothing, otherwise a new bid would be prioritized over marks that are catching up.
func (m Marks) smoothed(previous Marks, elapsed time.Duration) Marks {
	s := Marks{
		Mark:    ewma(previous.Mark, m.Mark, elapsed),
		MarkMax: ewma(previous.MarkMax, m.MarkMax, elapsed),
		Bid:     ewma(previous.Bid, observedBid(previous.Bid, m.Bid), elapsed),
		BidMax:  ewma(previous.BidMax, observedBid(previous.BidMax, m.BidMax), elapsed),
	}
	s.Bid = bidUnder(s.Bid, s.Mark)
	s.BidMax = bidUnder(s.BidMax, s.MarkMax)
	return s
}

// observedBid counts a bid that vanished as 0, so it decays with the half-life instead of flipping with who is online at scan time.
func observedBid(previous, current *float64) *float64 {
	if current == nil && previous != nil {
		return new(0.0)
	}
	return current
}

// bidUnder keeps a bid only below a known mark and above the 1p tick, so a decayed or orphaned bid turns null.
func bidUnder(bid, mark *float64) *float64 {
	if bid == nil || mark == nil || *bid < priceTick {
		return nil
	}
	return new(min(*bid, *mark))
}

// markPrice is the median when all impact prices are known. A bid above the ask is clipped to it.
func markPrice(b book, keep func(wfm.Order) bool, traded *float64) (mark, bid *float64) {
	ask := impactPrice(bookSide(b.ingame, sell, keep))
	bid = impactPrice(bookSide(b.active, buy, keep))
	if ask != nil && bid != nil && *bid > *ask {
		bid = ask
	}

	low, high := math.Inf(-1), math.Inf(1)
	if bid != nil {
		low = *bid
	}

	if ask != nil {
		high = *ask
	}

	switch {
	case traded != nil:
		return new(min(max(*traded, low), high)), bid
	case ask != nil && bid != nil:
		return new((low + high) / 2), bid
	case ask != nil:
		return ask, bid
	default:
		return bid, bid
	}
}

// bookSide is one side of the book for a variant, best price first, without off-market orders.
func bookSide(orders []wfm.Order, s side, keep func(wfm.Order) bool) []wfm.Order {
	var kept []wfm.Order
	for _, order := range orders {
		if side(order.Type) == s && keep(order) {
			kept = append(kept, order)
		}
	}

	slices.SortFunc(kept, s.bestFirst)
	return withoutOffMarket(kept)
}

// withoutOffMarket drops orders on either side whose modified z-score (Iglewicz and Hoaglin) against the median is above modifiedZCutoff, each order weighing at most impactUnits because quantity costs nothing to post. The scale is floored at the 1p price tick and at minRelativeScale of the median, so a small undercut stays when most units share one price.
func withoutOffMarket(orders []wfm.Order) []wfm.Order {
	if len(orders) < 3 {
		return orders
	}

	prices := make([]float64, len(orders))
	quantities := make([]int, len(orders))
	for i, order := range orders {
		prices[i] = float64(order.Platinum)
		quantities[i] = min(order.Quantity, impactUnits)
	}

	center := weightedMedian(prices, quantities)
	deviations := make([]float64, len(prices))
	for i, price := range prices {
		deviations[i] = math.Abs(price - center)
	}

	scale := max(madToSigma*weightedMedian(deviations, quantities), priceTick, minRelativeScale*center)
	return slices.DeleteFunc(orders, func(o wfm.Order) bool {
		return math.Abs(float64(o.Platinum)-center)/scale > modifiedZCutoff
	})
}

// impactPrice is the average price paid for the first impactUnits units, so a single order weighs its quantity, not its position.
func impactPrice(orders []wfm.Order) *float64 {
	units, paid := 0, 0
	for _, order := range orders {
		take := min(order.Quantity, impactUnits-units)
		units += take
		paid += take * order.Platinum

		if units == impactUnits {
			break
		}
	}

	if units == 0 {
		return nil
	}
	return new(float64(paid) / float64(units))
}

// ewma moves the previous price halfway to the current one per markHalfLife elapsed, which cuts a daily swing in the order book to ~11%.
func ewma(previous, current *float64, elapsed time.Duration) *float64 {
	if previous == nil || current == nil {
		return current
	}

	weight := 1 - math.Exp2(-elapsed.Hours()/markHalfLife.Hours())
	return new(*previous + weight*(*current-*previous))
}
