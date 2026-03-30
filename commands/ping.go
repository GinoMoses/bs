package commands

import (
	"fmt"
	"time"

	 "github.com/bwmarrin/discordgo"
)


var pingCommand = &discordgo.ApplicationCommand{
	Name:        "ping",
	Description: "Pong! Also shows bot latency.",
}

func pingHandler(s *discordgo.Session, i *discordgo.InteractionCreate) {
	start := time.Now()

	s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: "🏓 Pinging...",
		},
	})

	roundtrip := time.Since(start).Milliseconds()
	heartbeat := s.HeartbeatLatency().Milliseconds()

	s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
		Content: new(fmt.Sprintf("🏓 Pong!\n📡 Heartbeat: `%dms`\n⏱️ Roundtrip: `%dms`", heartbeat, roundtrip)),
	})
}
