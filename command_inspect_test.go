package main

import (
	"strings"
	"testing"

	"github.com/aarathyr-itteloc/pokedexcli/internal/pokeapi"
)

func TestPrintPokemon(t *testing.T) {
	var p pokeapi.Pokemon
	p.Name = "pidgey"
	p.Height = 3
	p.Weight = 18

	p.Stats = append(p.Stats, struct {
		BaseStat int `json:"base_stat"`
		Stat     struct {
			Name string `json:"name"`
		} `json:"stat"`
	}{BaseStat: 40})
	p.Stats[0].Stat.Name = "hp"

	p.Types = append(p.Types, struct {
		Type struct {
			Name string `json:"name"`
		} `json:"type"`
	}{})
	p.Types[0].Type.Name = "normal"

	var sb strings.Builder
	printPokemon(&sb, p)

	want := "Name: pidgey\nHeight: 3\nWeight: 18\nStats:\n  -hp: 40\nTypes:\n  - normal\n"
	if sb.String() != want {
		t.Errorf("unexpected output:\n%q\nwant:\n%q", sb.String(), want)
	}
}
