package riven

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

const weeklyRivens = `[
  {
    itemType: 'Rifle Riven Mod',
    compatibility: null,
    rerolled: false,
    avg: 61.25,
    median: 20
  },
  {
    itemType: 'Rifle Riven Mod',
    compatibility: 'TORID',
    rerolled: false,
    avg: 302.96,
    median: 320.5
  },
  {
    itemType: 'Rifle Riven Mod',
    compatibility: 'TORID',
    rerolled: true,
    avg: 499.81,
    median: 390
  },
  {
    itemType: 'Pistol Riven Mod',
    compatibility: 'STUG',
    rerolled: false,
    avg: 144.7,
    median: 64.5
  },
  {
    itemType: 'Pistol Riven Mod',
    compatibility: 'STUG',
    rerolled: true,
    avg: 38.76,
    median: 20
  },
  {
    itemType: 'Melee Riven Mod',
    compatibility: 'NOT ON THE MARKET',
    rerolled: false,
    avg: 9,
    median: 9
  }
]`

func TestTrashPrices(t *testing.T) {
	weapons := []Weapon{{Slug: "torid", Name: "Torid"}, {Slug: "stug", Name: "Stug"}}
	got, err := trashPrices(weeklyRivens, weapons)
	if err != nil {
		t.Fatal(err)
	}

	if want := map[string]int{"torid": 321, "stug": 20}; !cmp.Equal(got, want) {
		t.Errorf("trash prices = %v, want %v as the lower median of each listed weapon", got, want)
	}

	if _, err := trashPrices(`[{"compatibility": "TORID", "rerolled": false, "median": 12}]`, weapons); err != nil {
		t.Errorf("plain JSON: %v", err)
	}
}
