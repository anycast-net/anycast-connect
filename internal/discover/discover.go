package discover

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type DiscoverResponse struct {
	Rendezvous struct {
		URL      string `json:"url"`
		Pop      string `json:"pop"`
		Fallback string `json:"fallback"`
	} `json:"rendezvous"`
	Version string `json:"version"`
	Message string `json:"message,omitempty"`
}

// FetchRendezvousURL calls the discover endpoint and returns the WebSocket URL.
func FetchRendezvousURL(discoverURL string) (string, error) {
	client := &http.Client{Timeout: 10 * time.Second}

	resp, err := client.Get(discoverURL)
	if err != nil {
		return "", fmt.Errorf("discover request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return "", fmt.Errorf("discover returned %d", resp.StatusCode)
	}

	var dr DiscoverResponse
	if err := json.NewDecoder(resp.Body).Decode(&dr); err != nil {
		return "", fmt.Errorf("failed to decode discover response: %w", err)
	}

	if dr.Rendezvous.URL == "" {
		msg := "no rendezvous servers available"
		if dr.Message != "" {
			msg = dr.Message
		}
		return "", fmt.Errorf("%s", msg)
	}

	return dr.Rendezvous.URL, nil
}
