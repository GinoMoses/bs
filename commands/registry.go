package commands

import (
	"log"

	"github.com/bwmarrin/discordgo"
)

type command struct {
	def 	*discordgo.ApplicationCommand
	handler func(*discordgo.Session, *discordgo.InteractionCreate)
}

var allCommands = []command {
	{pingCommand, pingHandler},
	{playtimeCommand, playtimeHandler},
}

var registeredCommands []*discordgo.ApplicationCommand

func Register(s *discordgo.Session) {
	s.AddHandler(func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		for _, cmd := range allCommands {
			if i.ApplicationCommandData().Name == cmd.def.Name {
				cmd.handler(s, i)
				return
			}
		}
	})

	for _, cmd := range allCommands {
		created, err := s.ApplicationCommandCreate(s.State.User.ID, "", cmd.def)
		if err != nil {
			log.Printf("Error registering command %s: %v\n", cmd.def.Name, err)
			continue
		}
		registeredCommands = append(registeredCommands, created)
		log.Printf("Registered command: %s\n", cmd.def.Name)
	}
}

func Unregister (s *discordgo.Session) {
	for _, cmd := range registeredCommands {
		err := s.ApplicationCommandDelete(s.State.User.ID, "", cmd.ID)
		if err != nil {
			log.Printf("Error unregistering command %s: %v\n", cmd.Name, err)
		}
	}
}
