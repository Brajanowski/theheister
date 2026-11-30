package command

import (
	"fmt"
	"time"

	"github.com/Brajanowski/theheister/internal/config"
	"github.com/Brajanowski/theheister/internal/user"
)

func NewCollectHandler(users *user.Service, cfg config.Config) Handler {
	return func (ctx *Context) error {
		userID := ctx.Message.Author.ID
		u := users.GetUser(userID)

		collectIn := u.LastCollectTime + int64(cfg.CollectDelaySeconds) - time.Now().Unix()
		if collectIn > 0 {
			duration := time.Duration(collectIn) * time.Second
			_, err := ctx.Session.ChannelMessageSend(
				ctx.Message.ChannelID,
				fmt.Sprintf("Next collection will be available in **%s**", duration.String()),
			)

			return err
		}

		users.AddMoney(userID, cfg.CollectAmount)
		users.ReportMoneyCollected(userID)

		_, err := ctx.Session.ChannelMessageSend(
			ctx.Message.ChannelID,
			fmt.Sprintf(
				"You have collected **%d** %s",
				cfg.CollectAmount,
				cfg.CurrencySymbol,
			),
		)

		return err
	}
}

