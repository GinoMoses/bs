package events

import "github.com/bwmarrin/discordgo"

func Register(s *discordgo.Session) {
	s.AddHandler(onReady)
}
