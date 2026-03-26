package main

import (
	"fmt"
	"log"
	"math/rand"
	"os"
	"path/filepath"
	"time"

	"github.com/bwmarrin/discordgo"
)

const (
	imageDir  = "./images"         // folder with your funny pictures
	channelID = "YOUR_CHANNEL_ID"  // hardcoded channel ID
)

var weekdays = map[time.Weekday]string{
	time.Monday:    "monday",
	time.Tuesday:   "tuesday",
	time.Wednesday: "wednesday",
	time.Thursday:  "thursday",
	time.Friday:    "friday",
	time.Saturday:  "saturday",
	time.Sunday:    "sunday",
}

func startScheduler(s *discordgo.Session) {
	go func() {
		for {
			now := time.Now().In(warsawTZ())
			// Calculate time until next midnight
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

	// Rename the channel to current weekday
	_, err := s.ChannelEdit(channelID, &discordgo.ChannelEdit{
		Name: weekday,
	})
	if err != nil {
		return fmt.Errorf("failed to rename channel: %w", err)
	}
	log.Printf("Channel renamed to: %s\n", weekday)

	// Pick a random image from the images folder
	image, err := randomImage()
	if err != nil {
		return fmt.Errorf("failed to pick image: %w", err)
	}

	// Open and send it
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

func randomImage() (string, error) {
	entries, err := os.ReadDir(imageDir)
	if err != nil {
		return "", fmt.Errorf("could not read images dir: %w", err)
	}

	// Filter to only files (no subdirs)
	var files []string
	for _, e := range entries {
		if !e.IsDir() {
			files = append(files, filepath.Join(imageDir, e.Name()))
		}
	}

	if len(files) == 0 {
		return "", fmt.Errorf("no images found in %s", imageDir)
	}

	return files[rand.Intn(len(files))], nil
}
