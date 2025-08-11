package discord

import (
	"log/slog"
	"os"

	"github.com/bwmarrin/discordgo"
)

func SearchGuildByChannelID(textChannelID string) (guildID string) {
	channel, _ := Session.Channel(textChannelID)
	guildID = channel.GuildID
	return guildID
}

func SearchVoiceChannelByUserID(userID string) (voiceChannelID string) {
	guilds := Session.State.Guilds
	for _, guild := range guilds {
		for _, vs := range guild.VoiceStates {
			if vs.UserID == userID {
				voiceChannelID = vs.ChannelID
				return voiceChannelID
			}
		}
	}
	return ""
}

func SendChannelMessage(channelID string, message string) {
	_, err := Session.ChannelMessageSend(channelID, message)
	if err != nil {
		slog.Warn("Error sending message to channel", "error", err, "channelID", channelID, "message", message)
		return
	}
}

func SendChannelFile(channelID string, filepath string, filename string) {
	reader, err := os.Open(filepath)
	if err != nil {
		slog.Error("Error opening file", "error", err, "filepath", filepath)
		return
	}

	_, err = Session.ChannelFileSend(channelID, filename, reader)
	if err != nil {
		slog.Error("Error sending file to channel", "error", err, "channelID", channelID, "filename", filename)
		return
	}
}

func JoinVoiceChannel(guildID string, voiceChannelID string, mute bool, deafen bool) (*discordgo.VoiceConnection, error) {
	voiceConnection, err := Session.ChannelVoiceJoin(guildID, voiceChannelID, mute, deafen)
	if err != nil {
		slog.Warn("Warn joining voice channel", "error", err, "guildID", guildID, "voiceChannelID", voiceChannelID)
		return nil, err
	}
	return voiceConnection, nil
}
