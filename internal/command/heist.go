package command

import (
	"fmt"
	"strconv"

	"github.com/Brajanowski/theheister/internal/config"
	"github.com/Brajanowski/theheister/internal/heist"
	"github.com/Brajanowski/theheister/internal/user"
)

func NewHeistHandler(users *user.Service, hs *heist.Service, cfg config.Config) Handler {
	return func (ctx *Context) error {
		if len(ctx.Args) != 1 {
			usageMsg := fmt.Sprintf(
				"Usage: `%sheist <%s>`",
				cfg.CmdPrefix,
				cfg.CurrencySymbol,
			)
			_, err := ctx.Session.ChannelMessageSend(ctx.Message.ChannelID, usageMsg)
			return err
		}

		inMoneyEntry, inMoneyErr := strconv.Atoi(ctx.Args[0])
		if inMoneyErr != nil || inMoneyEntry <= 0 {
			usageMsg := fmt.Sprintf(
				"Usage: `%sheist <%s>`",
				cfg.CmdPrefix,
				cfg.CurrencySymbol,
			)
			_, err := ctx.Session.ChannelMessageSend(ctx.Message.ChannelID, usageMsg)
			return err
		}

		if hs.IsUserAlreadyInHeist(ctx.Message.Author.ID) {
			ctx.Session.ChannelMessageSend(
				ctx.Message.ChannelID,
				fmt.Sprintf("**%s** - you are already in heist!", ctx.Message.Author.DisplayName()),
			)
			return nil
		}

		if !users.TakeMoney(ctx.Message.Author.ID, uint64(inMoneyEntry)) {
			ctx.Session.ChannelMessageSend(
				ctx.Message.ChannelID,
				fmt.Sprintf("**%s** - you don't have that kind of money!", ctx.Message.Author.DisplayName()),
			)
			return fmt.Errorf("Not enough money")
		}

		return hs.StartOrJoinHeist(
			ctx.Message.Author,
			ctx.Message.ChannelID,
			inMoneyEntry,
		)
	}
}
