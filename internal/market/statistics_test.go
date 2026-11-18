package market

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/akshualy/api.merframe.net/internal/wfm"
)

type expectedStatistics struct {
	Now        string `json:"now"`
	Statistics struct {
		Volume48h         int      `json:"volume_48h"`
		Median48h         *float64 `json:"median_48h"`
		Volume7d          int      `json:"volume_7d"`
		Volume30d         int      `json:"volume_30d"`
		Volume90d         int      `json:"volume_90d"`
		Median7d          *float64 `json:"median_7d"`
		Median30d         *float64 `json:"median_30d"`
		Median90d         *float64 `json:"median_90d"`
		Min90d            *float64 `json:"min_90d"`
		Max90d            *float64 `json:"max_90d"`
		DaysTraded90d     int      `json:"days_traded_90d"`
		VolumePrev48h     int      `json:"volume_prev_48h"`
		MedianPrev48h     *float64 `json:"median_prev_48h"`
		VolumePrev7d      int      `json:"volume_prev_7d"`
		MedianPrev7d      *float64 `json:"median_prev_7d"`
		VolumePrev30d     int      `json:"volume_prev_30d"`
		MedianPrev30d     *float64 `json:"median_prev_30d"`
		TradeReference    *float64 `json:"trade_reference"`
		TradeReferenceMax *float64 `json:"trade_reference_max"`
		Volume30dMax      *int     `json:"volume_30d_max"`
	} `json:"statistics"`
	Days []struct {
		Day    string  `json:"day"`
		Volume int     `json:"volume"`
		Median float64 `json:"median"`
		Min    float64 `json:"min"`
		Max    float64 `json:"max"`
		WA     float64 `json:"wa"`
	} `json:"days"`
}

func TestStatistics(t *testing.T) {
	var expected expectedStatistics
	readJSON(t, "expected", "statistics.json", &expected)
	var envelope struct {
		Payload struct {
			Closed wfm.ClosedStatistics `json:"statistics_closed"`
		} `json:"payload"`
	}
	readJSON(t, "wfm", "statistics.json", &envelope)

	now, err := time.Parse(time.RFC3339, expected.Now)
	if err != nil {
		t.Fatal(err)
	}

	days, err := dailySeries(envelope.Payload.Closed.Last90Days, variant{}.entry)
	if err != nil {
		t.Fatal(err)
	}

	if len(days) != len(expected.Days) {
		t.Fatalf("kept %d days, want %d", len(days), len(expected.Days))
	}

	for i, want := range expected.Days {
		got := days[i]
		if got.Day.Format("2006-01-02") != want.Day || got.Volume != want.Volume || got.Median != want.Median || got.Min != want.Min || got.Max != want.Max || got.WA != want.WA {
			t.Errorf("day %d = %+v, want %+v", i, got, want)
		}
	}

	got := computeStatistics(envelope.Payload.Closed.Last48Hours, days, nil, variant{}, now)
	if diff := cmp.Diff(Statistics(expected.Statistics), got); diff != "" {
		t.Errorf("statistics (-want +got):\n%s", diff)
	}
}

func TestStatisticsEmpty(t *testing.T) {
	got := computeStatistics(nil, nil, nil, variant{}, time.Now())
	if diff := cmp.Diff(Statistics{}, got); diff != "" {
		t.Errorf("statistics of nothing (-want +got):\n%s", diff)
	}
}

func TestDailySeriesBadDate(t *testing.T) {
	if _, err := dailySeries([]wfm.ClosedEntry{{Datetime: "yesterday"}}, variant{}.entry); err == nil {
		t.Error("dailySeries accepted an unparsable date, want an error")
	}
}

func TestDailySeriesRelicRefinements(t *testing.T) {
	radiant := "radiant"
	intact := "intact"
	entries := []wfm.ClosedEntry{
		{Datetime: "2026-10-09T00:00:00.000+00:00", Volume: 3, Median: 20, Subtype: &radiant},
		{Datetime: "2026-10-09T00:00:00.000+00:00", Volume: 24, Median: 4, Subtype: &intact},
		{Datetime: "2026-10-10T00:00:00.000+00:00", Volume: 25, Median: 4.5, Subtype: &intact},
	}
	v := closedVariant(relic, wfm.ClosedStatistics{Last90Days: entries})
	days, err := dailySeries(entries, v.entry)
	if err != nil {
		t.Fatal(err)
	}

	if len(days) != 2 || days[0].Volume != 24 || days[0].Median != 4 {
		t.Errorf("days = %+v, want the two intact days only", days)
	}

	now, _ := time.Parse(time.RFC3339, "2026-10-10T12:00:00Z")
	got := computeStatistics(entries, days, nil, v, now)
	if got.Volume48h != 49 || got.Median48h == nil || *got.Median48h != 4.5 {
		t.Errorf("48h volume %d median %v, want 49 and 4.5 from intact trades", got.Volume48h, got.Median48h)
	}
}

func TestDailySeriesSculptureSockets(t *testing.T) {
	entries := []wfm.ClosedEntry{
		{Datetime: "2026-10-09T00:00:00.000+00:00", Volume: 572, Median: 8, CyanStars: 2, AmberStars: 2},
		{Datetime: "2026-10-09T00:00:00.000+00:00", Volume: 1, Median: 3},
		{Datetime: "2026-10-10T00:00:00.000+00:00", Volume: 16, Median: 5},
	}
	v := closedVariant(wfm.Item{}, wfm.ClosedStatistics{Last90Days: entries})
	days, err := dailySeries(entries, v.entry)
	if err != nil {
		t.Fatal(err)
	}

	if len(days) != 1 || days[0].Volume != 572 {
		t.Errorf("days = %+v, want the fully socketed day only", days)
	}
}

func TestTradeReference(t *testing.T) {
	now := time.Date(2026, 10, 20, 12, 0, 0, 0, time.UTC)
	daysAgo := func(n, volume int, median float64) Day {
		return Day{Day: dayOf(now.AddDate(0, 0, -n)), Volume: volume, Median: median}
	}

	tests := []struct {
		name string
		days []Day
		want *float64
	}{
		{"one-trade days weigh one trade", []Day{daysAgo(1, 1, 999), daysAgo(2, 1, 990), daysAgo(3, 20, 30)}, new(30.0)},
		{"a quiet week falls back to the month", []Day{daysAgo(20, 4, 12), daysAgo(25, 1, 50)}, new(12.0)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tradeReference(tt.days, now); !samePrice(got, tt.want) {
				t.Errorf("trade reference = %v, want %v", deref(got), deref(tt.want))
			}
		})
	}
}

func TestWeightedMedianTie(t *testing.T) {
	if got := weightedMedian([]float64{30, 10, 20, 40}, []int{1, 2, 1, 2}); got != 25 {
		t.Errorf("weighted median = %v, want 25", got)
	}
}

func TestStatisticsOfRanked(t *testing.T) {
	entries := []wfm.ClosedEntry{
		{Datetime: "2026-10-19T00:00:00.000+00:00", Volume: 5, Median: 20, ModRank: new(0)},
		{Datetime: "2026-10-19T00:00:00.000+00:00", Volume: 2, Median: 300, ModRank: new(10)},
		{Datetime: "2026-10-19T00:00:00.000+00:00", Volume: 9, Median: 90, ModRank: new(5)},
	}
	now := time.Date(2026, 10, 20, 12, 0, 0, 0, time.UTC)
	got, _, err := statisticsOf(wfm.ClosedStatistics{Last90Days: entries}, wfm.Item{MaxRank: new(10)}, now)
	if err != nil {
		t.Fatal(err)
	}

	if !samePrice(got.TradeReferenceMax, new(300.0)) || got.Volume30dMax == nil || *got.Volume30dMax != 2 {
		t.Errorf("max rank median %v and volume %v, want 300 and 2", deref(got.TradeReferenceMax), got.Volume30dMax)
	}
}
