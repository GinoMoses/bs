package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/bwmarrin/discordgo"
)

const (
	imageDir  = "./images"
	channelID = "991707404209229865"
)

var weekdays = map[time.Weekday]string{
	time.Monday:    "poniedzialek",
	time.Tuesday:   "wtorek",
	time.Wednesday: "sroda",
	time.Thursday:  "czwartek",
	time.Friday:    "piatek",
	time.Saturday:  "sobota",
	time.Sunday:    "niedziela",
}

func startScheduler(s *discordgo.Session) {
	go func() {
		for {
			now := time.Now().In(warsawTZ())
			next := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, warsawTZ())
			duration := next.Sub(now)

			log.Printf("Scheduler: next trigger in %v\n", duration)
			time.Sleep(duration)

			if err := runMidnightTask(s); err != nil {
				log.Printf("Midnight task error: %v\n", err)
			}
		}
	}()
}

func warsawTZ() *time.Location {
	loc, err := time.LoadLocation("Europe/Warsaw")
	if err != nil {
		log.Printf("Could not load Warsaw timezone, falling back to UTC: %v\n", err)
		return time.UTC
	}
	return loc
}

func runMidnightTask(s *discordgo.Session) error {
	now := time.Now().In(warsawTZ())
	weekday := weekdays[now.Weekday()]

	_, err := s.ChannelEdit(channelID, &discordgo.ChannelEdit{
		Name: weekday,
	})
	if err != nil {
		return fmt.Errorf("failed to rename channel: %w", err)
	}
	log.Printf("Channel renamed to: %s\n", weekday)

	messages, err := s.ChannelMessages(channelID, 100, "", "", "")
	if err != nil {
		return fmt.Errorf("failed to fetch messages: %v/n", err)
	} else {
		ids := make([]string, len(messages))
		for i, m := range messages {
			ids[i] = m.ID
		}
		if len(ids) > 0 {
			s.ChannelMessagesBulkDelete(channelID, ids)
		}
	}

	image := filepath.Join(imageDir, weekday + ".png")

	f, err := os.Open(image)
	if err != nil {
		return fmt.Errorf("failed to open image: %w", err)
	}
	defer f.Close()

	_, err = s.ChannelFileSend(channelID, filepath.Base(image), f)
	if err != nil {
		return fmt.Errorf("failed to send image: %w", err)
	}
	log.Printf("Sent image: %s\n", image)

	return nil
}
