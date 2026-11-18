package market

import (
	"cmp"
	"fmt"
	"slices"
	"time"

	"github.com/akshualy/api.merframe.net/internal/wfm"
)

type Statistics struct {
	Volume48h         int
	Median48h         *float64
	Volume7d          int
	Volume30d         int
	Volume90d         int
	Median7d          *float64
	Median30d         *float64
	Median90d         *float64
	Min90d            *float64
	Max90d            *float64
	DaysTraded90d     int
	VolumePrev48h     int
	MedianPrev48h     *float64
	VolumePrev7d      int
	MedianPrev7d      *float64
	VolumePrev30d     int
	MedianPrev30d     *float64
	TradeReference    *float64
	TradeReferenceMax *float64
	Volume30dMax      *int
}

type Day struct {
	Day    time.Time
	Volume int
	Median float64
	Min    float64
	Max    float64
	WA     float64
}

func dailySeries(entries []wfm.ClosedEntry, keep func(wfm.ClosedEntry) bool) ([]Day, error) {
	days := []Day{}
	for _, entry := range entries {
		if !keep(entry) {
			continue
		}

		at, err := time.Parse(time.RFC3339, entry.Datetime)
		if err != nil {
			return nil, fmt.Errorf("closed entry date: %w", err)
		}

		days = append(days, Day{
			Day: dayOf(at), Volume: entry.Volume,
			Median: entry.Median, Min: entry.MinPrice, Max: entry.MaxPrice, WA: entry.WAPrice,
		})
	}

	slices.SortFunc(days, func(a, b Day) int { return a.Day.Compare(b.Day) })
	return days, nil
}

func statisticsOf(closed wfm.ClosedStatistics, item wfm.Item, now time.Time) (Statistics, []Day, error) {
	v := closedVariant(item, closed)
	days, err := dailySeries(closed.Last90Days, v.entry)
	if err != nil {
		return Statistics{}, nil, err
	}

	var topDays []Day
	if v.ranked() {
		topDays, err = dailySeries(closed.Last90Days, v.topEntry)
		if err != nil {
			return Statistics{}, nil, err
		}
	}
	return computeStatistics(closed.Last48Hours, days, topDays, v, now), days, nil
}

func computeStatistics(last48h []wfm.ClosedEntry, days, topDays []Day, v variant, now time.Time) Statistics {
	week := window(days, 7, now)
	month := window(days, 30, now)
	quarter := window(days, 90, now)
	before48h := previousWindow(days, 2, now)
	beforeWeek := previousWindow(days, 7, now)
	beforeMonth := previousWindow(days, 30, now)
	s := Statistics{
		Median48h:         closedMedian(last48h, v),
		Volume7d:          volume(week),
		Volume30d:         volume(month),
		Volume90d:         volume(quarter),
		Median7d:          median(week),
		Median30d:         median(month),
		Median90d:         median(quarter),
		DaysTraded90d:     len(quarter),
		VolumePrev48h:     volume(before48h),
		MedianPrev48h:     median(before48h),
		VolumePrev7d:      volume(beforeWeek),
		MedianPrev7d:      median(beforeWeek),
		VolumePrev30d:     volume(beforeMonth),
		MedianPrev30d:     median(beforeMonth),
		TradeReference:    tradeReference(days, now),
		TradeReferenceMax: tradeReference(topDays, now),
	}
	if v.ranked() {
		s.Volume30dMax = new(volume(window(topDays, 30, now)))
	}

	for _, entry := range last48h {
		if v.entry(entry) {
			s.Volume48h += entry.Volume
		}
	}

	for i, day := range quarter {
		if i == 0 || day.Min < *s.Min90d {
			s.Min90d = new(day.Min)
		}

		if i == 0 || day.Max > *s.Max90d {
			s.Max90d = new(day.Max)
		}
	}
	return s
}

func closedMedian(entries []wfm.ClosedEntry, v variant) *float64 {
	var newest *wfm.ClosedEntry
	for i := range entries {
		entry := &entries[i]
		if v.entry(*entry) && (newest == nil || entry.Datetime > newest.Datetime) {
			newest = entry
		}
	}

	if newest == nil {
		return nil
	}
	return new(newest.Median)
}

func window(days []Day, length int, now time.Time) []Day {
	since := dayOf(now.UTC().AddDate(0, 0, -length))
	var out []Day
	for _, day := range days {
		if !day.Day.Before(since) && day.Volume > 0 {
			out = append(out, day)
		}
	}
	return out
}

func previousWindow(days []Day, length int, now time.Time) []Day {
	until := dayOf(now.UTC().AddDate(0, 0, -length))
	var out []Day
	for _, day := range window(days, 2*length, now) {
		if day.Day.Before(until) {
			out = append(out, day)
		}
	}
	return out
}

func dayOf(t time.Time) time.Time {
	y, m, d := t.UTC().Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func volume(days []Day) int {
	total := 0
	for _, day := range days {
		total += day.Volume
	}
	return total
}

func median(days []Day) *float64 {
	if len(days) == 0 {
		return nil
	}

	values := make([]float64, len(days))
	for i, day := range days {
		values[i] = day.Median
	}
	return new(medianOf(values))
}

func medianOf(values []float64) float64 {
	sorted := slices.Sorted(slices.Values(values))
	mid := len(sorted) / 2
	if len(sorted)%2 == 1 {
		return sorted[mid]
	}
	return (sorted[mid-1] + sorted[mid]) / 2
}

// tradeReference weighs the daily medians by volume and falls back to 30 days because if the week doesn't have trades.
func tradeReference(days []Day, now time.Time) *float64 {
	week := window(days, 7, now)
	if len(week) == 0 {
		week = window(days, 30, now)
	}

	if len(week) == 0 {
		return nil
	}

	medians := make([]float64, len(week))
	volumes := make([]int, len(week))
	for i, day := range week {
		medians[i] = day.Median
		volumes[i] = day.Volume
	}
	return new(weightedMedian(medians, volumes))
}

// weightedMedian is half the weight on either side, or the midpoint of the two values around an exact split. The weights must sum above zero.
func weightedMedian(values []float64, weights []int) float64 {
	order := make([]int, len(values))
	for i := range order {
		order[i] = i
	}

	slices.SortFunc(order, func(a, b int) int { return cmp.Compare(values[a], values[b]) })
	cumulative := make([]int, len(order))
	total := 0
	for i, j := range order {
		total += weights[j]
		cumulative[i] = total
	}

	mid := slices.IndexFunc(cumulative, func(below int) bool { return 2*below >= total })
	if 2*cumulative[mid] == total {
		return (values[order[mid]] + values[order[mid+1]]) / 2
	}
	return values[order[mid]]
}
