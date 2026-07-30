package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"

	"github.com/GinoMoses/bs/bot"
	"github.com/GinoMoses/bs/events"
	"github.com/GinoMoses/bs/commands"
	"github.com/GinoMoses/bs/db"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	db.Init()

	token := os.Getenv("DISCORD_TOKEN")
	if token == "" {
		log.Fatal("DISCORD_TOKEN not found in environment variables")
	}

	session, err := bot.New(token)
	if err != nil {
		log.Fatalf("Error creating Discord session: %v", err)
	}

	events.Register(session)

	err = session.Open()
	if err != nil {
		log.Fatalf("Error opening Discord session: %v", err)
	}
	defer session.Close()

	startTelemetry(session)
	startScheduler(session)
	startMinecraft(session)

	commands.Register(session)

	log.Println("BULLSHIT, GO!")

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	
	log.Println("Shutting down gracefully...")
	commands.Unregister(session)
}
