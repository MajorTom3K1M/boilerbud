package config

import (
	"log/slog"
	"os"

	"github.com/joho/godotenv"
)

type Configuration struct {
	AppEnvironment      string `json:"app_environment"`
	BotPrefix           string `json:"bot_prefix"`
	BotStatus           string `json:"bot_status"`
	BotGuildJoinMessage string `json:"bot_guild_join_message"`
	DiscordToken        string `json:"discord_token"`
	DatabaseDatabase    string `json:"database_database"`
	DatabasePort        string `json:"database_port"`
	DatabaseUsername    string `json:"database_username"`
	DatabasePassword    string `json:"database_password"`
	OpenAIApiKey        string `json:"openai_api_key"`
	YoutubeApiKey       string `json:"youtube_api_key"`
}

const APP_ENVIRONMENT_LOCAL string = "LOCAL"
const APP_ENVIRONMENT_TEST string = "TEST"
const APP_ENVIRONMENT_PRODUCTION string = "PRODUCTION"

var config *Configuration

func Load() {
	err := godotenv.Load()
	if err != nil {
		slog.Error("Error loading .env file", "error", err)
	}

	config = &Configuration{
		AppEnvironment:      os.Getenv("APP_ENVIRONMENT"),
		BotPrefix:           os.Getenv("BOT_PREFIX"),
		BotStatus:           os.Getenv("BOT_STATUS"),
		BotGuildJoinMessage: os.Getenv("BOT_GUILD_JOIN_MESSAGE"),
		DiscordToken:        os.Getenv("DISCORD_TOKEN"),
		DatabaseDatabase:    os.Getenv("DATABASE_DATABASE"),
		DatabasePort:        os.Getenv("DATABASE_PORT"),
		DatabaseUsername:    os.Getenv("DATABASE_USERNAME"),
		DatabasePassword:    os.Getenv("DATABASE_PASSWORD"),
		OpenAIApiKey:        os.Getenv("OPENAI_API_KEY"),
		YoutubeApiKey:       os.Getenv("YOUTUBE_API_KEY"),
	}
}

func GetAppEnvironment() string {
	if config == nil {
		Load()
	}
	return config.AppEnvironment
}

func IsAppEnvironment(environments ...string) bool {
	if len(environments) == 0 {
		return config.AppEnvironment == environments[0]
	}

	for _, env := range environments {
		if config.AppEnvironment == env {
			return true
		}
	}

	return false
}

func GetBotPrefix() string {
	return config.BotPrefix
}

func GetBotStatus() string {
	return config.BotStatus
}

func GetBotGuildJoinMessage() string {
	return config.BotGuildJoinMessage
}

func GetDiscordToken() string {
	return config.DiscordToken
}

func GetOpenAIApiKey() string {
	return config.OpenAIApiKey
}

func GetYoutubeApiKey() string {
	return config.YoutubeApiKey
}

func GetDatabaseDatabase() string {
	return config.DatabaseDatabase
}

func GetDatabasePort() string {
	return config.DatabasePort
}

func GetDatabaseUsername() string {
	return config.DatabaseUsername
}

func GetDatabasePassword() string {
	return config.DatabasePassword
}
