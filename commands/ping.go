package commands

import "github.com/bwmarrin/discordgo"

var pingCommand = &discordgo.ApplicationCommand{
	Name:        "ping",
	Description: "Ping, Pong!",
}

func pingHandler(s *discordgo.Session, i *discordgo.InteractionCreate) {
	s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData {
			Content: "Pong!",
		},
	})
}
