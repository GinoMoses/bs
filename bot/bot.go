package bot

import (
	"github.com/bwmarrin/discordgo"
)

func New(token string) (*discordgo.Session, error) {
	session, err := discordgo.New("Bot " + token)
	if err != nil {
		return nil, err
	}

	session.Identify.Intents = discordgo.IntentsGuilds | 
	discordgo.IntentsGuildMessages |
	discordgo.IntentsMessageContent

	return session, nil
}
