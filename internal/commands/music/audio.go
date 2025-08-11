package music

import (
	"boilerbud/internal/discord"
	"io"
	"log/slog"
	"sync"

	"github.com/bwmarrin/discordgo"
	"github.com/jung-m/dca"
)

type VoiceInstance struct {
	voice      *discordgo.VoiceConnection
	session    *discordgo.Session
	encoder    *dca.EncodeSession
	stream     *dca.StreamingSession
	queueMutex sync.Mutex
	nowPlaying Song
	queue      []Song
	GuildID    string
	speaking   bool
	pause      bool
	stop       bool
	skip       bool
}

type Song struct {
	ChannelID string
	UserName  string
	ID        string
	VideoID   string
	Title     string
	VideoURL  string
}

type PkgSong struct {
	data Song
	v    *VoiceInstance
}

var (
	VoiceInstances = map[string]*VoiceInstance{}
	mutex          sync.Mutex
	SongSignal     chan PkgSong
)

func globalPlay(songSig chan PkgSong) {
	for {
		select {
		case song := <-songSig:
			go song.v.PlayQueue(song.data)
		}
	}
}

func (v *VoiceInstance) Skip() bool {
	if v.speaking {
		if v.pause {
			return true
		} else {
			if v.encoder != nil {
				v.encoder.Cleanup()
			}
		}
	}
	return false
}

func (v *VoiceInstance) Stop() {
	v.stop = true
	if v.encoder != nil {
		v.encoder.Cleanup()
	}
}

func (v *VoiceInstance) QueueAdd(song Song) {
	v.queueMutex.Lock()
	defer v.queueMutex.Unlock()
	slog.Info("Adding song to queue", "song", song, "guildID", v.GuildID)
	v.queue = append(v.queue, song)
}

func (v *VoiceInstance) QueueGetSong() (song Song) {
	v.queueMutex.Lock()
	defer v.queueMutex.Unlock()
	if len(v.queue) != 0 {
		slog.Info("Getting first song from queue")
		song = v.queue[0]
		return song
	}
	return
}

func (v *VoiceInstance) QueueRemoveFirst() {
	v.queueMutex.Lock()
	defer v.queueMutex.Unlock()
	if len(v.queue) != 0 {
		v.queue = v.queue[1:]
	}
}

func (v *VoiceInstance) QueueClear() {
	v.queueMutex.Lock()
	defer v.queueMutex.Unlock()
	slog.Info("Clearing queue", "guildID", v.GuildID)
	v.queue = []Song{}
}

// DCA streams the song to the Discord voice channel.
func (v *VoiceInstance) DCA(url string) {
	opts := dca.StdEncodeOptions
	opts.RawOutput = true
	opts.Bitrate = 64
	opts.Application = "lowdelay"

	encodeSession, err := dca.EncodeFile(url, opts)
	if err != nil {
		slog.Error("Error encoding file", "error", err, "url", url)
	}

	v.encoder = encodeSession
	done := make(chan error)
	v.stream = dca.NewStream(encodeSession, v.voice, done)
	for {
		select {
		case err := <-done:
			if err != nil && err != io.EOF {
				slog.Error("Error in DCA stream", "error", err, "guildID", v.GuildID)
			}

			encodeSession.Cleanup()
			return
		}
	}
}

func (v *VoiceInstance) PlayQueue(song Song) {
	v.QueueAdd(song)

	if v.speaking {
		return
	}

	go func() {
		for {
			if len(v.queue) == 0 {
				slog.Info("Queue is empty, stopping playback", "guildID", v.GuildID)
				discord.SendChannelMessage(v.nowPlaying.ChannelID, "**[Music]** End of queue")
				return
			}

			v.nowPlaying = v.QueueGetSong()
			go discord.SendChannelMessage(v.nowPlaying.ChannelID, "**[Music]** Now playing: **"+v.nowPlaying.Title+"**")

			v.stop = false
			v.skip = false
			v.speaking = true
			v.pause = false
			err := v.voice.Speaking(true)
			if err != nil {
				slog.Error("Error setting speaking state", "error", err, "guildID", v.GuildID)
				return
			}

			v.DCA(v.nowPlaying.VideoURL)

			v.QueueRemoveFirst()
			if v.stop {
				v.QueueClear()
			}

			v.stop = false
			v.skip = false
			v.speaking = false

			err = v.voice.Speaking(false)
			if err != nil {
				slog.Error("Error setting speaking state to false", "error", err, "guildID", v.GuildID)
				return
			}
		}
	}()
}
