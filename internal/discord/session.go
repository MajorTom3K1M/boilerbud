package discord

import (
	"boilerbud/internal/config"
	"log/slog"

	"github.com/bwmarrin/discordgo"
)

var Session *discordgo.Session

func InitSession() {
	var err error
	Session, err = discordgo.New("Bot " + config.GetDiscordToken())
	if err != nil {
		slog.Error("Error creating Discord session", "error", err)
	}

	Session.Identify.Intents = discordgo.IntentsGuildMessages | discordgo.IntentGuildMessageTyping | discordgo.IntentGuildVoiceStates | discordgo.IntentGuilds
}

func InitConnection() {
	if err := Session.Open(); err != nil {
		slog.Error("Error creating websocket connection to discord", "error", err)
		return
	}
}
