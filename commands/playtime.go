package commands

import (
	"fmt"
	"strings"

	"github.com/bwmarrin/discordgo"
	"github.com/GinoMoses/bs/db"
)

var playtimeCommand = &discordgo.ApplicationCommand{
	Name:        "playtime",
	Description: "playtime leaderboard",
}

func playtimeHandler(s *discordgo.Session, i *discordgo.InteractionCreate) {
	stats, err := db.GetLeaderboard()
	if err != nil || len(stats) == 0 {
		s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "No playtime data available.",
			},
		})
		return
	}
	
	var sb strings.Builder
	sb.WriteString("**Playtime Leaderboard**\n\n")

	medals := []string{"🥇", "🥈", "🥉"}

	for idx, stat := range stats {
		medal := "▪️"
		if idx < len(medals) {
			medal = medals[idx]
		}

		hours := stat.TotalSeconds / 3600
		minutes := (stat.TotalSeconds % 3600) / 60

		sb.WriteString(fmt.Sprintf("%s **%s** = %dh %dm (%d sessions)\n",
			medal, stat.Player, hours, minutes, stat.Sessions,
		))
	}

	s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: sb.String(),
		},
	})
}
