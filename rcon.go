package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/dreamscached/minequery/v2"
	"github.com/gorcon/rcon"
	
	"github.com/GinoMoses/bs/db"
)

const (
	mcHost = "localhost"
	mcPort = 25565
	mcChannelID = "1529513553789452511"
	mcLogPath = "/home/ubuntu/mc2-main/logs/latest.log"
)

func startMinecraft(s *discordgo.Session) {
	go trackPlayerCount(s)
	go tailLogs(s)
	startRCON(s)
}

func trackPlayerCount(s *discordgo.Session) {
	for {
		status, err := minequery.Ping17(mcHost, int(mcPort))
		if err != nil {
			log.Printf("Minecraft ping error: %v\n", err)
			s.ChannelEdit(mcChannelID, &discordgo.ChannelEdit{
				Name: "Server Offline 0of20",
			})
		} else {
			name := fmt.Sprintf("Server Online %dof%d", status.OnlinePlayers, status.MaxPlayers)
			s.ChannelEdit(mcChannelID, &discordgo.ChannelEdit{
				Name: name,
			})
		}
		time.Sleep(11 * time.Minute)
	}
}

func tailLogs(s *discordgo.Session) {
	for {
		if _, err := os.Stat(mcLogPath); err == nil {
			break
		}
		log.Println("Waiting for Minecraft log file...")
		time.Sleep(5 * time.Second)
	}
	
	err := readLog(s)
	if err != nil {
		log.Printf("Log tail error: %v\n", err)
	}
}

func readLog(s *discordgo.Session) error {
	f, err := os.Open(mcLogPath)
	if err != nil {
		return fmt.Errorf("could not open log: %w", err)
	}

	defer f.Close()

	pos, err := f.Seek(0, io.SeekEnd)
	if err != nil {
		return err
	}
	
	reader := bufio.NewReader(f)
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			// Check if file was rotated (current size smaller than our position)
			info, statErr := os.Stat(mcLogPath)
			if statErr == nil && info.Size() < pos {
				log.Println("Minecraft log rotated, reopening...")
				f.Close()
				return readLog(s) // reopen from scratch
			}
			time.Sleep(500 * time.Millisecond)
			continue
		}

		pos += int64(len(line))
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		if strings.Contains(line, "joined the game") {
			parts := strings.Split(line, ": ")
			if len(parts) >= 2 {
				player := strings.Replace(parts[1], " joined the game", "", 1)
				if err = db.PlayerJoined(strings.TrimSpace(player)); err != nil {
					log.Printf("Failed to record join for %s: %v\n", player, err)
				}
			}
		}

		if strings.Contains(line, "left the game") {
			parts := strings.Split(line, ": ")
			if len(parts) >= 2 {
				player := strings.Replace(parts[1], " left the game", "", 1)
				if err = db.PlayerLeft(strings.TrimSpace(player)); err != nil {
					log.Printf("Failed to record leave for %s: %v\n", player, err)
				}
			}
		}

		if strings.Contains(line, "issued server command") {
			_, err = s.ChannelMessageSend(mcChannelID, fmt.Sprintf("⚡ **%s**", line))
		} else if strings.Contains(line, "keepalive") ||
			strings.Contains(line, "PING") {
			continue
		} else {
			_, err = s.ChannelMessageSend(mcChannelID, fmt.Sprintf("```%s```", line))
		}

		if err != nil {
			log.Printf("Failed to send log line: %v\n", err)
		}
	}
}

func startRCON(s *discordgo.Session) {
	s.AddHandler(func(s *discordgo.Session, m *discordgo.MessageCreate) {
		if m.Author.Bot || m.ChannelID != mcChannelID {
			return
		}

		response, err := sendRCON(m.Content)
		if err != nil {
			s.ChannelMessageSend(mcChannelID, fmt.Sprintf("RCON error: %v", err))
			return
		}

		if response == "" {
			s.ChannelMessageSend(mcChannelID, "✅ Command executed.")
			return
		}

		s.ChannelMessageSend(mcChannelID, fmt.Sprintf("```%s```", response))
	})
}

func sendRCON(command string) (string, error) {
	addr := fmt.Sprintf("localhost:%s", os.Getenv("RCON_PORT"))
	password := os.Getenv("RCON_PASSWORD")

	conn, err := rcon.Dial(addr, password)
	if err != nil {
		return "", fmt.Errorf("failed to connect to RCON: %w", err)
	}
	defer conn.Close()

	response, err := conn.Execute(command)
	if err != nil {
		return "", fmt.Errorf("failed to execute command: %w", err)
	}

	return response, nil
}
