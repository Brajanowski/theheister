package bot

import (
	"context"
	"fmt"
	"log"
	"strings"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/db"
	"google.golang.org/api/option"

	"github.com/bwmarrin/discordgo"

	"github.com/Brajanowski/theheister/internal/command"
	"github.com/Brajanowski/theheister/internal/config"
	"github.com/Brajanowski/theheister/internal/heist"
	"github.com/Brajanowski/theheister/internal/minigame"
	"github.com/Brajanowski/theheister/internal/question"
	"github.com/Brajanowski/theheister/internal/user"
)

type Bot struct {
	config 		config.Config
	session 	*discordgo.Session
	commands 	*command.Registry
	users		*user.Service
	minigames 	*minigame.Service
	heist 		*heist.Service
}

func New(cfg config.Config, fireDB *db.Client, session *discordgo.Session) (*Bot, error) {
	questions := question.NewService([]question.Provider{
		&question.OpentdbProvider{},
	})

	users := user.NewService(user.NewFirebaseUserRepository(fireDB))
	minigames := minigame.NewService(users, session, cfg)
	heist := heist.NewService(session, users, minigames, questions, cfg)

	registry := command.NewRegistry()
	commands := []*command.Command{
		{
			Name: 			"help",
			Description: 	"Display available commands or specific command info",
			Usage:			"help | help <cmd>",
			Handler: 		command.NewHelpHandler(registry, cfg),
		},
		{
			Name: 			"ping",
			Description: 	"Check if bot is online",
			Usage:			"ping",
			Handler: 		command.Ping,
		},
		{
			Name: 			"collect",
			Description: 	"Daily money collect",
			Usage:			"collect",
			Handler: 		command.NewCollectHandler(users, cfg),
		},
		{
			Name: 			"profile",
			Description: 	"Prints your profile",
			Usage:			"profile",
			Handler: 		command.NewProfileHandler(users, cfg),
		},
		{
			Name: 			"daily",
			Description: 	"Daily triva for additional income.",
			Usage:			"daily",
			Handler: 		command.NewDailyHandler(users, minigames, *questions, cfg),
		},
		{
			Name: "heist",
			Description: "Starts or join the heist in current channel",
			Usage: "heist <money>",
			Handler: command.NewHeistHandler(users, heist, cfg),
		},
	}

	for _, cmd := range commands {
		log.Printf("Registering command: %q", cmd.Name)
	
		if err := registry.Register(cmd.Name, cmd); err != nil {
			return nil, fmt.Errorf("Cannot register %q, error: %s", cmd.Name, err)
		}
	}

	b := &Bot{
		config: 	cfg,
		session: 	session,
		commands: 	registry,
		heist: 		heist,
		users: 		users,
		minigames:  minigames,
	}

	session.AddHandler(b.onReady)
	session.AddHandler(b.onMessageCreate)
	session.AddHandler(b.onInteractionCreate)
	return b, nil
}

func (b *Bot) onReady(s *discordgo.Session, _ *discordgo.Ready) {
	statusStr := fmt.Sprintf("Heisting, `%shelp`", b.config.CmdPrefix)
    err := s.UpdateCustomStatus(statusStr)

    if err != nil {
		log.Printf("Error while setting status: %q", err)
        return
    }

	log.Println("Bot activity set successfully!")
}

func (b *Bot) onMessageCreate(s *discordgo.Session, m *discordgo.MessageCreate) {
    if m.Author.ID == s.State.User.ID {
        return
    }

	if m.Content == "" {
		return
	}

	if strings.HasPrefix(m.Content, b.config.CmdPrefix) {
		b.parseCommand(s, m)
	}
}

func (b* Bot) parseCommand(s *discordgo.Session, m *discordgo.MessageCreate) {
	msg, found := strings.CutPrefix(m.Content, b.config.CmdPrefix)
	if !found {
		return
	}
	
	if len(msg) == 0 {
		return
	}

	parts := strings.Fields(msg)
	if len(parts) == 0 {
		return
	}

	cmdName := parts[0]
	if !b.commands.Exists(cmdName) {
		s.ChannelMessageSend(m.ChannelID, fmt.Sprintf("Command `%s` not found", cmdName))
		return
	}

	ctx := command.Context{
		Session: s,
		Message: m,
		Args: parts[1:],
	}

	err := b.commands.Execute(cmdName, &ctx)
	if err != nil {
		log.Printf("command %q failed: %v", cmdName, err)
	}
}

func (b *Bot) onInteractionCreate(s *discordgo.Session, i *discordgo.InteractionCreate) {
    if i.Type != discordgo.InteractionMessageComponent {
        return
    }

	b.minigames.HandleInteraction(s, i)
}

