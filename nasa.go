package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/bwmarrin/discordgo"
)

func startTelemetry(s *discordgo.Session) {
	go func() {
		for {
			value, err := fetchUrineLevel()
			if err != nil {
				log.Printf("Error fetching urine level: %v", err)
			} else {
				status := fmt.Sprintf("🚽 ISS urine tank: %s%% full", value)
				log.Printf("Updating status: %s", status)
				s.UpdateWatchStatus(0, status)
			}
			time.Sleep(30 * time.Second)
		}
	}()
}

func fetchUrineLevel() (string, error) {
	resp, err := http.Get("http://localhost:5000/data")
	if err != nil {
		return "", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var data map[string]string
	if err := json.Unmarshal(body, &data); err != nil {
		return "", fmt.Errorf("failed to parse JSON: %w", err)
	}

	value, ok := data["NODE3000005"]
	if !ok || value == "" {
		return "", fmt.Errorf("urine level (NODE3000005) not found in response")
	}

	return value, nil
}
