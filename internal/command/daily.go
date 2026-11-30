package command

import (
	"fmt"
	"time"

	"github.com/Brajanowski/theheister/internal/config"
	"github.com/Brajanowski/theheister/internal/minigame"
	"github.com/Brajanowski/theheister/internal/question"
	"github.com/Brajanowski/theheister/internal/user"
)

func NewDailyHandler(
	users *user.Service,
	mgs *minigame.Service,
	questions question.Service,
	cfg config.Config,
) Handler {
	return func (ctx *Context) error {
		q, err := questions.Random()
		if err != nil {
			ctx.Session.ChannelMessageSend(
				ctx.Message.ChannelID,
				"Failed to get a question",
			)
			return err
		}

		user := ctx.Message.Author
		channelID := ctx.Message.ChannelID

		secondsLeft := users.SecondsToNextDailyTrivia(user.ID)
		if secondsLeft > 0 {
			duration := time.Duration(secondsLeft) * time.Second
			_, err = ctx.Session.ChannelMessageSend(
				ctx.Message.ChannelID,
				fmt.Sprintf("Next daily trivia will be available in **%s**", duration.String()),
			)
			return err
		}

		return mgs.StartMinigame(
			user,
			channelID,
			minigame.NewTrivia(q),
			minigame.Reward{
				Money: uint64(cfg.DailyTriviaRewardMoney),
			},
			func(gs *minigame.GameSession) {
				gs.Service.Users.ReportDailyTriviaSucceed(user.ID)
			},
			func(gs *minigame.GameSession) {
				gs.Service.Users.ReportDailyTriviaFailed(user.ID)
			},
		)
	}
}

