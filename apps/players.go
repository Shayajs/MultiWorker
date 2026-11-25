package main

import (
	"encoding/json"
	"net/http"
	"strings"
)

func (a *App) fetchPlayers() {
	request, err := http.NewRequest(http.MethodGet, apiURL+"/v1/players", nil)
	if err != nil {
		return
	}
	request.Header.Set("X-Worker-Token", relayToken)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return
	}
	var doc struct {
		Players []string `json:"players"`
	}
	if err := json.NewDecoder(response.Body).Decode(&doc); err != nil {
		return
	}
	text := strings.Join(doc.Players, ", ")
	if text == "" {
		text = "Personne"
	}
	a.mu.Lock()
	changed := a.playersText != text
	a.playersText = text
	a.mu.Unlock()
	if changed {
		a.logf("en jeu: %s", text)
	}
}
