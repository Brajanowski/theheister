package command

import (
	"fmt"
	"strings"

	"github.com/Brajanowski/theheister/internal/config"
	"github.com/bwmarrin/discordgo"
)

func NewHelpHandler(r *Registry, cfg config.Config) Handler {
	return func (ctx *Context) error {
		if len(ctx.Args) == 0 {
			return displayGeneralHelp(ctx, r, cfg)
		}

		if len(ctx.Args) != 1 {
			_, err := ctx.Session.ChannelMessageSend(
				ctx.Message.ChannelID,
				fmt.Sprintf("%shelp <command>", cfg.CmdPrefix),
			)
			return err
		}

		cmd := r.Get(ctx.Args[0])
		if cmd == nil {
			_, err := ctx.Session.ChannelMessageSend(
				ctx.Message.ChannelID,
				fmt.Sprintf("Command %q not found", ctx.Args[0]),
			)

			return err
		}

		return displayCommandHelp(ctx, cmd, cfg)
	}
}

func displayGeneralHelp(ctx *Context, r *Registry, cfg config.Config) error {
	commands := r.All()
	var msg strings.Builder

	fmt.Fprintf(&msg, "Available commands:\n")
	for _, cmd := range commands {
		fmt.Fprintf(&msg, "- `%s%s` - %s\n", cfg.CmdPrefix, cmd.Name, cmd.Description)
	}

	_, err := ctx.Session.ChannelMessageSend(
		ctx.Message.ChannelID,
		msg.String(),
	)

	return err
}

func displayCommandHelp(ctx *Context, command *Command, cfg config.Config) error {
	embedMsg := discordgo.MessageEmbed {
		Title: command.Name,
		Description: fmt.Sprintf(
			"Usage:\n`%s%s`\n\nDescription:\n*%s*",
			cfg.CmdPrefix,
			command.Usage,
			command.Description,
		),
		Color: 0xffffff,
	}

	_, err := ctx.Session.ChannelMessageSendEmbed(ctx.Message.ChannelID, &embedMsg)
	return err
}

