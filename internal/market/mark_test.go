package market

import (
	"math"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/akshualy/api.merframe.net/internal/wfm"
)

func order(s side, platinum, quantity int, status string) wfm.Order {
	o := wfm.Order{Type: string(s), Platinum: platinum, Quantity: quantity, Visible: true}
	o.User.Status = status
	return o
}

func TestMark(t *testing.T) {
	tests := []struct {
		name   string
		orders []wfm.Order
		traded *float64
		want   *float64
	}{
		{"off-market seller dropped", []wfm.Order{
			order(sell, 30, 1, "ingame"), order(sell, 31, 1, "ingame"), order(sell, 999, 1, "ingame"),
		}, nil, new(30.5)},
		{"honest undercut kept", []wfm.Order{
			order(sell, 19, 1, "ingame"), order(sell, 20, 1, "ingame"), order(sell, 20, 1, "ingame"),
			order(sell, 20, 1, "ingame"), order(sell, 20, 1, "ingame"),
		}, nil, new(59.0 / 3)},
		{"lure dropped", []wfm.Order{
			order(sell, 1, 1, "ingame"), order(sell, 30, 1, "ingame"), order(sell, 30, 1, "ingame"),
			order(sell, 30, 1, "ingame"),
		}, nil, new(30.0)},
		{"lowball bid dropped", []wfm.Order{
			order(buy, 20, 1, "online"), order(buy, 20, 1, "online"), order(buy, 2, 1, "online"),
		}, nil, new(20.0)},
		{"quantity sets the centre", []wfm.Order{
			order(sell, 30, 5, "ingame"), order(sell, 60, 1, "ingame"), order(sell, 61, 1, "ingame"),
			order(sell, 62, 1, "ingame"),
		}, nil, new(30.0)},
		{"quantity fills the impact units", []wfm.Order{
			order(sell, 10, 2, "ingame"), order(sell, 19, 5, "ingame"),
		}, nil, new(13.0)},
		{"impact over fewer units", []wfm.Order{
			order(sell, 10, 1, "ingame"), order(sell, 16, 1, "ingame"),
		}, nil, new(13.0)},
		{"ask caps trades", []wfm.Order{
			order(sell, 40, 3, "ingame"), order(buy, 20, 3, "online"),
		}, new(50.0), new(40.0)},
		{"bid floors trades", []wfm.Order{
			order(sell, 40, 3, "ingame"), order(buy, 20, 3, "online"),
		}, new(10.0), new(20.0)},
		{"quantity weight capped", []wfm.Order{
			order(sell, 30, 1, "ingame"), order(sell, 30, 1, "ingame"), order(sell, 30, 1, "ingame"),
			order(sell, 999, 100, "ingame"),
		}, nil, new(30.0)},
		{"small undercut kept", []wfm.Order{
			order(sell, 290, 1, "ingame"), order(sell, 300, 3, "ingame"), order(sell, 300, 2, "ingame"),
		}, nil, new(890.0 / 3)},
		{"crossed bid floors stale trades at the ask", []wfm.Order{
			order(sell, 40, 3, "ingame"), order(buy, 50, 3, "online"),
		}, new(10.0), new(40.0)},
		{"no trades takes the mid", []wfm.Order{
			order(sell, 40, 3, "ingame"), order(buy, 20, 3, "ingame"),
		}, nil, new(30.0)},
		{"nothing to go on", nil, nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := marksOf(bookOf(tt.orders, wfm.Item{}), Statistics{TradeReference: tt.traded}).Mark
			if !samePrice(got, tt.want) {
				t.Errorf("mark = %v, want %v", deref(got), deref(tt.want))
			}
		})
	}
}

func TestMarkMaxRank(t *testing.T) {
	rank := func(o wfm.Order, r int) wfm.Order {
		o.Rank = new(r)
		return o
	}

	orders := []wfm.Order{
		rank(order(sell, 20, 3, "ingame"), 0),
		rank(order(buy, 16, 3, "ingame"), 0),
		rank(order(sell, 300, 3, "ingame"), 10),
		rank(order(buy, 240, 3, "ingame"), 10),
	}
	got := marksOf(bookOf(orders, wfm.Item{MaxRank: new(10)}), Statistics{TradeReferenceMax: new(260.0)})
	want := Marks{Mark: new(18.0), MarkMax: new(260.0), Bid: new(16.0), BidMax: new(240.0)}
	if !samePrice(got.Mark, want.Mark) || !samePrice(got.MarkMax, want.MarkMax) || !samePrice(got.Bid, want.Bid) || !samePrice(got.BidMax, want.BidMax) {
		t.Errorf("marks = %v %v, bids = %v %v, want 18 260, 16 240", deref(got.Mark), deref(got.MarkMax), deref(got.Bid), deref(got.BidMax))
	}
}

func TestCrossedBidClipped(t *testing.T) {
	orders := []wfm.Order{order(sell, 20, 3, "ingame"), order(buy, 30, 3, "online")}
	got := marksOf(bookOf(orders, wfm.Item{}), Statistics{})
	if !samePrice(got.Bid, new(20.0)) || !samePrice(got.Mark, new(20.0)) {
		t.Errorf("bid %v and mark %v, want both at the ask of 20", deref(got.Bid), deref(got.Mark))
	}
}

func TestMarksSmoothed(t *testing.T) {
	tests := []struct {
		name              string
		previous, current Marks
		want              Marks
	}{
		{"each field smoothed",
			Marks{Mark: new(10.0), MarkMax: new(100.0), Bid: new(8.0), BidMax: new(80.0)},
			Marks{Mark: new(20.0), MarkMax: new(200.0), Bid: new(16.0), BidMax: new(160.0)},
			Marks{Mark: new(15.0), MarkMax: new(150.0), Bid: new(12.0), BidMax: new(120.0)}},
		{"vanished bid decays",
			Marks{Mark: new(10.0), Bid: new(8.0)},
			Marks{Mark: new(20.0)},
			Marks{Mark: new(15.0), Bid: new(4.0)}},
		{"no mark drops the bid",
			Marks{Mark: new(10.0), Bid: new(8.0)},
			Marks{},
			Marks{}},
		{"bid decayed below a tick drops",
			Marks{Mark: new(10.0), Bid: new(1.5)},
			Marks{Mark: new(10.0)},
			Marks{Mark: new(10.0)}},
		{"bid capped at the mark",
			Marks{Mark: new(10.0), MarkMax: new(100.0)},
			Marks{Mark: new(30.0), MarkMax: new(300.0), Bid: new(30.0), BidMax: new(300.0)},
			Marks{Mark: new(20.0), MarkMax: new(200.0), Bid: new(20.0), BidMax: new(200.0)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if diff := cmp.Diff(tt.want, tt.current.smoothed(tt.previous, markHalfLife)); diff != "" {
				t.Errorf("smoothed marks (-want +got):\n%s", diff)
			}
		})
	}
}

func TestEWMA(t *testing.T) {
	tests := []struct {
		name              string
		previous, current *float64
		elapsed           time.Duration
		want              *float64
	}{
		{"a half-life moves halfway", new(10.0), new(20.0), 24 * time.Hour, new(15.0)},
		{"half a half-life moves less", new(10.0), new(20.0), 12 * time.Hour, new(20 - 10/math.Sqrt2)},
		{"nothing to price drops the mark", new(10.0), nil, time.Hour, nil},
		{"no previous takes the current", nil, new(20.0), time.Hour, new(20.0)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ewma(tt.previous, tt.current, tt.elapsed); !samePrice(got, tt.want) {
				t.Errorf("ewma = %v, want %v", deref(got), deref(tt.want))
			}
		})
	}
}

func samePrice(a, b *float64) bool {
	if a == nil || b == nil {
		return a == b
	}
	return math.Abs(*a-*b) < 1e-9
}

func deref(p *float64) any {
	if p == nil {
		return nil
	}
	return *p
}
