package minigame

import (
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/Brajanowski/theheister/internal/question"
	"github.com/bwmarrin/discordgo"
)

type TriviaMinigame struct {
	question question.Question
}

const AnswerButtonIDPrefix = "daily_trivia:"

func NewTrivia(q question.Question) *TriviaMinigame {
	return &TriviaMinigame{
		question: q,
	}
}

func (mg *TriviaMinigame) Start(s *GameSession) error {
	user, err := s.Discord.User(s.OwnerID)
	if err != nil {
		return err
	}

	var questionMsgSB strings.Builder

	fmt.Fprintf(&questionMsgSB, "Trivia for **%s**\n", user.DisplayName())

	fmt.Fprintf(&questionMsgSB, "*%s*\n", mg.question.Question)
	for i, answerContent := range(mg.question.Answers) {
		choiceLetter := 'a' + i
		fmt.Fprintf(&questionMsgSB, "	**%c**) %s\n", choiceLetter, answerContent)
	}

	components := make([]discordgo.MessageComponent, 0, len(mg.question.Answers))

	for i, answer := range mg.question.Answers {
		components = append(components, discordgo.Button{
			Label:    answer,
			Style:    discordgo.SecondaryButton,
			CustomID: fmt.Sprintf("%s%d", AnswerButtonIDPrefix, i),
		})
	}

	embed := &discordgo.MessageEmbed{
		Title:       "Trivia",
		Description: mg.question.Question,
		Color:       0x5865F2,
		Author: 	 &discordgo.MessageEmbedAuthor{
			Name: 		user.DisplayName(),
			IconURL: 	user.AvatarURL(""),
		},
	}

	_, err = s.Discord.ChannelMessageSendComplex(
		s.ChannelID,
		&discordgo.MessageSend{
			Embeds: 	[]*discordgo.MessageEmbed{embed},
			Components: []discordgo.MessageComponent{
				discordgo.ActionsRow{
					Components: components,
				},
			},
		},
	)

	return err
}

func (mg *TriviaMinigame) HandleInteraction(
	s *GameSession,
	i *discordgo.InteractionCreate,
) {
	data := i.MessageComponentData()

	userAnswer, prefixFound := strings.CutPrefix(data.CustomID, AnswerButtonIDPrefix)
	if !prefixFound {
		return
	}

	userAnswerIndex, err := strconv.Atoi(userAnswer)
	if err != nil {
		return
	}

	success := mg.question.CorrectAnswerIndex == userAnswerIndex

	components := make([]discordgo.MessageComponent, 0, len(mg.question.Answers))

	for i, answer := range mg.question.Answers {
		style := discordgo.SecondaryButton

		switch i {
		case userAnswerIndex:
			if success {
				style = discordgo.SuccessButton
			} else {
				style = discordgo.DangerButton
			}
		case mg.question.CorrectAnswerIndex:
			style = discordgo.PrimaryButton
		}

		components = append(
			components,
			discordgo.Button{
				Label:    answer,
				Style:    style,
				CustomID: fmt.Sprintf("%s%d", AnswerButtonIDPrefix, i),
				Disabled: true,
			},
		)
	}

	err = s.Discord.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
        Type: discordgo.InteractionResponseUpdateMessage,
        Data: &discordgo.InteractionResponseData{
			Embeds: i.Message.Embeds,
            Components: []discordgo.MessageComponent{
                discordgo.ActionsRow{
                    Components: components,
				},
            },
        },
    })

	if err != nil {
		log.Printf("edit err: %q", err)
	}

	s.Finish(success)
}

