package market

import (
	"cmp"
	"slices"

	"github.com/akshualy/api.merframe.net/internal/wfm"
)

type Quote struct {
	SellR0        *int
	SellMax       *int
	SellR0Online  *int
	SellMaxOnline *int
	BuyR0         *int
	BuyMax        *int
	SellCount     int
	BuyCount      int
}

type side string

const (
	sell side = "sell"
	buy  side = "buy"
)

func (s side) bestFirst(a, b wfm.Order) int {
	if s == buy {
		return cmp.Compare(b.Platinum, a.Platinum)
	}
	return cmp.Compare(a.Platinum, b.Platinum)
}

type book struct {
	ingame  []wfm.Order
	active  []wfm.Order
	variant variant
}

func bookOf(orders []wfm.Order, item wfm.Item) book {
	return book{
		ingame:  tradeable(orders, "ingame"),
		active:  tradeable(orders, "ingame", "online"),
		variant: orderVariant(item, orders),
	}
}

func quoteOf(b book) Quote {
	q := Quote{
		SellR0:       lowestSell(b.ingame, b.variant.order),
		SellR0Online: lowestSell(b.active, b.variant.order),
		BuyR0:        highestBuy(b.active, b.variant.order),
	}
	if b.variant.ranked() {
		q.SellMax = lowestSell(b.ingame, b.variant.topRank)
		q.SellMaxOnline = lowestSell(b.active, b.variant.topRank)
		q.BuyMax = highestBuy(b.active, b.variant.topRank)
	}

	for _, order := range b.active {
		switch side(order.Type) {
		case sell:
			q.SellCount++
		case buy:
			q.BuyCount++
		}
	}
	return q
}

func (q Quote) active() bool {
	return q.SellCount > 0 || q.BuyCount > 0
}

func tradeable(orders []wfm.Order, statuses ...string) []wfm.Order {
	var out []wfm.Order
	for _, order := range orders {
		if order.Visible && slices.Contains(statuses, order.User.Status) {
			out = append(out, order)
		}
	}
	return out
}

func lowestSell(orders []wfm.Order, variant func(wfm.Order) bool) *int {
	var best *int
	for _, order := range orders {
		if side(order.Type) == sell && variant(order) && (best == nil || order.Platinum < *best) {
			best = new(order.Platinum)
		}
	}
	return best
}

func highestBuy(orders []wfm.Order, variant func(wfm.Order) bool) *int {
	var best *int
	for _, order := range orders {
		if side(order.Type) == buy && variant(order) && (best == nil || order.Platinum > *best) {
			best = new(order.Platinum)
		}
	}
	return best
}
