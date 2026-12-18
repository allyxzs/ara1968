package main

import (
	"fmt"
	"math"
)

// Middle Eastern mezze planner: spreads, breads and salads for the table.
type mezzeStyle struct {
	dipOne string
	dipTwo string
	salad  string
	cheese string
}

var styles = map[string]mezzeStyle{
	"classic":   {"hummus", "baba_ghanoush", "tabbouleh", "feta"},
	"levantine": {"hummus", "muhammara", "fattoush", "halloumi"},
	"greek":     {"tzatziki", "melitzanosalata", "greek_salad", "feta"},
	"turkish":   {"haydari", "acili_ezme", "coban_salad", "beyaz_peynir"},
}

// Grams per guest at standard appetite; pita is counted in pieces.
const (
	dipOnePerGuest = 60.0
	dipTwoPerGuest = 50.0
	saladPerGuest  = 70.0
	olivesPerGuest = 30.0
	cheesePerGuest = 40.0
	pitaGrams      = 60.0
)

var appetiteFactor = map[string]float64{"light": 0.75, "standard": 1.0, "feast": 1.35}
var pitaPerGuest = map[string]float64{"light": 1.0, "standard": 1.5, "feast": 2.0}

type MezzeInput struct {
	Guests   int    `json:"guests"`
	Style    string `json:"style"`
	Appetite string `json:"appetite"`
}

type MezzeResult struct {
	Style     string   `json:"style"`
	Guests    int      `json:"guests"`
	DipOne    string   `json:"dip_one"`
	DipOneG   float64  `json:"dip_one_g"`
	DipTwo    string   `json:"dip_two"`
	DipTwoG   float64  `json:"dip_two_g"`
	Salad     string   `json:"salad"`
	SaladG    float64  `json:"salad_g"`
	OlivesG   float64  `json:"olives_g"`
	Cheese    string   `json:"cheese"`
	CheeseG   float64  `json:"cheese_g"`
	PitaCount int      `json:"pita_count"`
	TotalG    float64  `json:"total_g"`
	Warnings  []string `json:"warnings"`
}

func demoInput() MezzeInput {
	return MezzeInput{Guests: 6, Style: "classic", Appetite: "standard"}
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }

func planMezze(in MezzeInput) (MezzeResult, error) {
	style, ok := styles[in.Style]
	if !ok {
		return MezzeResult{}, fmt.Errorf("unknown style: %s", in.Style)
	}
	factor, ok := appetiteFactor[in.Appetite]
	if !ok {
		return MezzeResult{}, fmt.Errorf("unknown appetite: %s", in.Appetite)
	}
	if in.Guests < 1 || in.Guests > 200 {
		return MezzeResult{}, fmt.Errorf("guests must be in [1, 200]")
	}
	g := float64(in.Guests) * factor
	dipOne := round1(dipOnePerGuest * g)
	dipTwo := round1(dipTwoPerGuest * g)
	salad := round1(saladPerGuest * g)
	olives := round1(olivesPerGuest * g)
	cheese := round1(cheesePerGuest * g)
	pita := int(math.Ceil(float64(in.Guests) * pitaPerGuest[in.Appetite]))
	warnings := []string{"warm_pita", "room_temp_dips"}
	if in.Appetite == "feast" {
		warnings = append(warnings, "leftovers")
	}
	if in.Guests >= 12 {
		warnings = append(warnings, "big_table")
	}
	return MezzeResult{
		Style: in.Style, Guests: in.Guests,
		DipOne: style.dipOne, DipOneG: dipOne,
		DipTwo: style.dipTwo, DipTwoG: dipTwo,
		Salad: style.salad, SaladG: salad,
		OlivesG: olives, Cheese: style.cheese, CheeseG: cheese,
		PitaCount: pita,
		TotalG:    round1(dipOne + dipTwo + salad + olives + cheese + float64(pita)*pitaGrams),
		Warnings:  warnings,
	}, nil
}
