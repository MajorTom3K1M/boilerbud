package bot

import (
	"boilerbud/internal/commands/music"
	"boilerbud/internal/config"
	"boilerbud/internal/discord"
	"boilerbud/internal/handlers"
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

func Start() {
	config.Load()
	if config.IsAppEnvironment(config.APP_ENVIRONMENT_TEST) {
		fmt.Println("App environment is test, aborting startup")
		return
	}

	discord.InitSession()
	addHandlers()
	discord.InitConnection()

	music.StartRoutine()

	defer discord.Session.Close()

	fmt.Println("Bot is now running. Press CTRL+C to exit.")
	sc := make(chan os.Signal, 1)
	signal.Notify(sc, syscall.SIGINT, syscall.SIGTERM, os.Interrupt, os.Kill)
	<-sc
}

func addHandlers() {
	discord.Session.AddHandler(handlers.ReadyHandler)
	discord.Session.AddHandler(handlers.MessageCreateHandler)
}
