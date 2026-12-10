package pokeapi

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

const sampleBody = `{
	"count": 1054,
	"next": "https://pokeapi.co/api/v2/location-area/?offset=20&limit=20",
	"previous": null,
	"results": [
		{"name": "canalave-city-area", "url": "https://pokeapi.co/api/v2/location-area/1/"},
		{"name": "eterna-city-area", "url": "https://pokeapi.co/api/v2/location-area/2/"}
	]
}`

// newTestServer risponde sempre con lo status e il body indicati
// e conta quante richieste riceve.
func newTestServer(t *testing.T, status int, body string) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv, &hits
}

func TestListLocationsSuccess(t *testing.T) {
	srv, hits := newTestServer(t, http.StatusOK, sampleBody)
	client := NewClient(time.Minute)

	data, err := client.ListLocations(srv.URL)
	if err != nil {
		t.Fatalf("errore inatteso: %v", err)
	}

	if data.Count != 1054 {
		t.Errorf("Count atteso 1054, ottenuto %d", data.Count)
	}
	if data.Previous != nil {
		t.Errorf("Previous atteso nil, ottenuto %q", *data.Previous)
	}
	wantNext := "https://pokeapi.co/api/v2/location-area/?offset=20&limit=20"
	if data.Next == nil || *data.Next != wantNext {
		t.Errorf("Next atteso %q, ottenuto %v", wantNext, data.Next)
	}
	if len(data.Results) != 2 {
		t.Fatalf("attesi 2 risultati, ottenuti %d", len(data.Results))
	}
	if data.Results[0].Name != "canalave-city-area" {
		t.Errorf("primo nome inatteso: %q", data.Results[0].Name)
	}
	if data.Results[1].URL != "https://pokeapi.co/api/v2/location-area/2/" {
		t.Errorf("URL del secondo risultato inatteso: %q", data.Results[1].URL)
	}
	if hits.Load() != 1 {
		t.Errorf("attesa 1 richiesta di rete, ottenute %d", hits.Load())
	}
}

func TestListLocationsUsesCache(t *testing.T) {
	srv, hits := newTestServer(t, http.StatusOK, sampleBody)
	client := NewClient(time.Minute)

	first, err := client.ListLocations(srv.URL)
	if err != nil {
		t.Fatalf("prima chiamata: %v", err)
	}
	second, err := client.ListLocations(srv.URL)
	if err != nil {
		t.Fatalf("seconda chiamata: %v", err)
	}

	if hits.Load() != 1 {
		t.Errorf("la seconda chiamata doveva usare la cache: richieste di rete = %d", hits.Load())
	}
	if len(first.Results) != len(second.Results) || second.Results[0].Name != first.Results[0].Name {
		t.Error("i dati dalla cache devono coincidere con quelli ottenuti dalla rete")
	}
}

func TestListLocationsDifferentURLsAreSeparate(t *testing.T) {
	srv, hits := newTestServer(t, http.StatusOK, sampleBody)
	client := NewClient(time.Minute)

	if _, err := client.ListLocations(srv.URL + "/?offset=0"); err != nil {
		t.Fatal(err)
	}
	if _, err := client.ListLocations(srv.URL + "/?offset=20"); err != nil {
		t.Fatal(err)
	}
	// Tornando alla prima pagina si usa la cache.
	if _, err := client.ListLocations(srv.URL + "/?offset=0"); err != nil {
		t.Fatal(err)
	}

	if hits.Load() != 2 {
		t.Errorf("attese 2 richieste di rete (una per URL), ottenute %d", hits.Load())
	}
}

func TestListLocationsBadStatus(t *testing.T) {
	for _, status := range []int{
		http.StatusNotFound,
		http.StatusInternalServerError,
	} {
		srv, hits := newTestServer(t, status, `{"error":"boom"}`)
		client := NewClient(time.Minute)

		if _, err := client.ListLocations(srv.URL); err == nil {
			t.Errorf("status %d: atteso un errore", status)
		}
		if _, ok := client.cache.Get(srv.URL); ok {
			t.Errorf("status %d: una risposta non riuscita non deve finire in cache", status)
		}

		// Una seconda chiamata deve rifare la richiesta, non usare la cache.
		_, _ = client.ListLocations(srv.URL)
		if hits.Load() != 2 {
			t.Errorf("status %d: attese 2 richieste di rete, ottenute %d", status, hits.Load())
		}
	}
}

func TestListLocationsInvalidJSON(t *testing.T) {
	srv, _ := newTestServer(t, http.StatusOK, `{"count": "non un numero", `)
	client := NewClient(time.Minute)

	if _, err := client.ListLocations(srv.URL); err == nil {
		t.Error("atteso un errore per JSON non valido")
	}
	if _, ok := client.cache.Get(srv.URL); ok {
		t.Error("un JSON non valido non deve finire in cache")
	}
}

func TestListLocationsNetworkError(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close() // da qui in poi la connessione viene rifiutata

	client := NewClient(time.Minute)
	if _, err := client.ListLocations(url); err == nil {
		t.Error("atteso un errore di rete")
	}
}

func TestListLocationsRefetchAfterExpiry(t *testing.T) {
	srv, hits := newTestServer(t, http.StatusOK, sampleBody)
	const interval = 20 * time.Millisecond
	client := NewClient(interval)

	if _, err := client.ListLocations(srv.URL); err != nil {
		t.Fatal(err)
	}

	// Il reaper gira a ogni tick, quindi si aspetta con una scadenza
	// larga invece di controllare in un istante preciso.
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if _, ok := client.cache.Get(srv.URL); !ok {
			break
		}
		time.Sleep(interval)
	}
	if _, ok := client.cache.Get(srv.URL); ok {
		t.Fatal("la voce doveva essere rimossa dal reaper")
	}

	if _, err := client.ListLocations(srv.URL); err != nil {
		t.Fatal(err)
	}
	if hits.Load() != 2 {
		t.Errorf("dopo la scadenza serviva una nuova richiesta: richieste di rete = %d", hits.Load())
	}
}

const areaBody = `{
	"name": "pastoria-city-area",
	"pokemon_encounters": [
		{"pokemon": {"name": "tentacool", "url": "https://pokeapi.co/api/v2/pokemon/72/"}},
		{"pokemon": {"name": "tentacruel", "url": "https://pokeapi.co/api/v2/pokemon/73/"}}
	]
}`

func TestGetJSONLocationAreaAndCache(t *testing.T) {
	srv, hits := newTestServer(t, http.StatusOK, areaBody)
	client := NewClient(time.Minute)

	for i := range 2 {
		var area LocationArea
		if err := client.getJSON(srv.URL, &area); err != nil {
			t.Fatalf("call %d: %v", i, err)
		}
		if len(area.PokemonEncounters) != 2 {
			t.Fatalf("call %d: expected 2 encounters, got %d", i, len(area.PokemonEncounters))
		}
		if area.PokemonEncounters[0].Pokemon.Name != "tentacool" {
			t.Errorf("call %d: unexpected first pokemon %q", i, area.PokemonEncounters[0].Pokemon.Name)
		}
	}

	if hits.Load() != 1 {
		t.Errorf("expected 1 network request, got %d", hits.Load())
	}
}
