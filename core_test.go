package main

import "testing"

func TestDemo(t *testing.T) {
	res, err := planMezze(demoInput())
	if err != nil {
		t.Fatal(err)
	}
	if res.DipOne != "hummus" || res.DipOneG != 360 || res.DipTwoG != 300 {
		t.Errorf("demo dips: %+v", res)
	}
	if res.SaladG != 420 || res.OlivesG != 180 || res.CheeseG != 240 {
		t.Errorf("demo sides: %+v", res)
	}
	if res.PitaCount != 9 || res.TotalG != 2040 {
		t.Errorf("demo pita/total: %+v", res)
	}
	if len(res.Warnings) != 2 {
		t.Errorf("demo warnings: %v", res.Warnings)
	}
}

func TestStyles(t *testing.T) {
	greek, _ := planMezze(MezzeInput{Guests: 4, Style: "greek", Appetite: "standard"})
	if greek.DipOne != "tzatziki" || greek.Salad != "greek_salad" || greek.PitaCount != 6 {
		t.Errorf("greek: %+v", greek)
	}
	turkish, _ := planMezze(MezzeInput{Guests: 2, Style: "turkish", Appetite: "light"})
	if turkish.DipTwo != "acili_ezme" || turkish.Cheese != "beyaz_peynir" {
		t.Errorf("turkish: %+v", turkish)
	}
	if turkish.DipOneG != 90 { // 60 * 2 * 0.75
		t.Errorf("light scaling: %v", turkish.DipOneG)
	}
}

func TestFeastAndBigTable(t *testing.T) {
	res, _ := planMezze(MezzeInput{Guests: 12, Style: "levantine", Appetite: "feast"})
	if res.PitaCount != 24 {
		t.Errorf("pita = %d, want 24", res.PitaCount)
	}
	found := map[string]bool{}
	for _, w := range res.Warnings {
		found[w] = true
	}
	if !found["leftovers"] || !found["big_table"] {
		t.Errorf("warnings: %v", res.Warnings)
	}
	if res.DipTwo != "muhammara" || res.Cheese != "halloumi" {
		t.Errorf("levantine: %+v", res)
	}
}

func TestValidation(t *testing.T) {
	for _, in := range []MezzeInput{
		{Guests: 6, Style: "moroccan", Appetite: "standard"},
		{Guests: 0, Style: "classic", Appetite: "standard"},
		{Guests: 6, Style: "classic", Appetite: "huge"},
		{Guests: 500, Style: "classic", Appetite: "standard"},
	} {
		if _, err := planMezze(in); err == nil {
			t.Errorf("expected error for %+v", in)
		}
	}
}

func TestGraficoDeterministic(t *testing.T) {
	if graficoSVG() != graficoSVG() {
		t.Fatal("grafico not deterministic")
	}
}
