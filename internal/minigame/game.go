package minigame

import (
	"fmt"
	"math/rand/v2"
	"strings"

	"github.com/bwmarrin/discordgo"
)

type Game interface {
	Start(s *GameSession) error 
	HandleInteraction(s *GameSession, i *discordgo.InteractionCreate)
}

type Reward struct {
	Money 	uint64
}

type GameCallback func(gs *GameSession)

type GameSession struct {
	Service 	*Service
	OwnerID 	string
	MessageID 	string
	ChannelID 	string
	Game 		Game
	Reward		Reward
	Discord 	*discordgo.Session
	Finished	bool
	OnSuccess 	GameCallback
	OnFail 		GameCallback
}

func (gs *GameSession) Finish(success bool) error {
	if gs.Finished {
		return fmt.Errorf("GameSession is already finished")
	}

	gs.Finished = true

	if !success {
		if gs.OnFail != nil {
			gs.OnFail(gs)
		}

		gs.Service.discord.ChannelMessageSend(gs.ChannelID, randomLoseMessage())
		return nil
	}

	discordUser, err := gs.Service.discord.User(gs.OwnerID)
	if err != nil {
		return err
	}

	if gs.OnSuccess != nil {
		gs.OnSuccess(gs)
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "Congratulations **%s**!\n", discordUser.DisplayName())

	if gs.Reward.Money > 0 {
		gs.Service.Users.AddMoney(gs.OwnerID, gs.Reward.Money)
		fmt.Fprintf(
			&sb,
			"You have won **%d** %s",
			gs.Reward.Money,
			gs.Service.config.CurrencySymbol,
		)
	}

	gs.Service.discord.ChannelMessageSend(gs.ChannelID, sb.String())
	return nil
}

var loseMessages []string = []string {
	"Sadly, you have failed...",
	"Damn, that is rough",
	"Maybe next time kiddo",
	"What a shame",
	"Don't worry, can happen to anyone just not me",
}

func randomLoseMessage() string {
	return loseMessages[rand.IntN(len(loseMessages))]
}

