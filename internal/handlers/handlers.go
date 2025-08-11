package handlers

import (
	"boilerbud/internal/commands/music"
	"boilerbud/internal/config"
	"boilerbud/internal/discord"
	"log/slog"
	"strings"

	"github.com/bwmarrin/discordgo"
)

const musicHelp string = "\n\nMusic commands:\n\tplay <youtube url/query>\n\tleave\n\tskip\n\tstop"

// ReadyHandler will be called when the bot receives the "ready" event from Discord.
func ReadyHandler(s *discordgo.Session, event *discordgo.Ready) {
	err := s.UpdateGameStatus(0, config.GetBotStatus())
	if err != nil {
		slog.Warn("failed to update game status", "error", err)
	}
}

// GuildCreateHandler will be called every time a new guild is joined.
func GuildCreateHandler(s *discordgo.Session, event *discordgo.GuildCreate) {
	if event.Guild.Unavailable {
		return
	}

	for _, channel := range event.Guild.Channels {
		if channel.ID == event.Guild.ID {
			_, err := s.ChannelMessageSend(channel.ID, config.GetBotGuildJoinMessage())
			if err != nil {
				slog.Warn("failed to send guild create handler message", "error", err)
			}

			return
		}
	}
}

// MessageCreateHandler will be called everytime a new message is sent in a channel the bot has access to.
func MessageCreateHandler(s *discordgo.Session, m *discordgo.MessageCreate) {
	if m.Author.ID == s.State.User.ID {
		return
	}

	slog.Info("processing command", "command", m.Content)

	prefix := config.GetBotPrefix()
	guildID := discord.SearchGuildByChannelID(m.ChannelID)
	v := music.VoiceInstances[guildID]
	cmd := strings.Split(m.Content, " ")

	switch cmd[0] {
	case prefix + "help":
		discord.SendChannelMessage(m.ChannelID, musicHelp)
	case prefix + "ping":
		discord.SendChannelMessage(m.ChannelID, "Pong!")
	case prefix + "play":
		music.PlayMusic(cmd[1:], v, s, m)
	case prefix + "leave":
		music.LeaveVoice(v, m)
	case prefix + "skip":
		music.SkipMusic(v, m)
	case prefix + "stop":
		music.StopMusic(v, m)
	default:
		return
	}
}
