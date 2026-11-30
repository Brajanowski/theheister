package main

import (
	"fmt"
	"math"
	"math/rand/v2"
	"strconv"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
)

type HeistState struct {
	players 			[]HeistPlayer
	canJoin 			bool
	player_turn_index 	int
	answer_ch 			chan int
}

var heists map[string]*HeistState = make(map[string]*HeistState)

func cmdHeist(ctx *BotCommandContext) {
	if len(ctx.args) != 1 {
		usageMsg := fmt.Sprintf("Usage: `%s heist <%s>`", GlobalConfig.cmdPrefix, GlobalConfig.currencySymbol)
		ctx.session.ChannelMessageSend(ctx.channelID, usageMsg)
		return
	}

	in_money_entry, in_money_err := strconv.Atoi(ctx.args[0])
	if in_money_err != nil || in_money_entry <= 0 {
		usageMsg := fmt.Sprintf("Usage: `%s heist <%s>`", GlobalConfig.cmdPrefix, GlobalConfig.currencySymbol)
		ctx.session.ChannelMessageSend(ctx.channelID, usageMsg)
		return
	}

	if isUserAlreadyInHeist(ctx.user.ID) {
		ctx.session.ChannelMessageSend(ctx.channelID, fmt.Sprintf("%s - you are already in heist!", ctx.user.DisplayName()))
		return
	}

	heist, found := heists[ctx.channelID] 

	if !found {
		starting_player := HeistPlayer{
			user: ctx.user,
			entry_money: in_money_entry,
		}
		go runHeist(starting_player, ctx)
		return
	}

	if !heist.canJoin {
		ctx.session.ChannelMessageSend(ctx.channelID, "Heist is already in progress in this channel!")
		return
	}

	new_player := HeistPlayer{
		user: ctx.user,
		entry_money: in_money_entry,
	}

	heist.players = append(heist.players, new_player)
	ctx.session.ChannelMessageSend(ctx.channelID, fmt.Sprintf("%s joined the heist with %d %s", new_player.user.DisplayName(), new_player.entry_money, GlobalConfig.currencySymbol))
}

func heistParseChannelMessage(channelID string, user *discordgo.User, message string) {
	heist, found := heists[channelID]
	if !found {
		return
	}

	if heist.player_turn_index < 0 {
		return
	}

	if user.ID != heist.players[heist.player_turn_index].user.ID {
		return
	}

	if heist.answer_ch == nil {
		fmt.Printf("Heist answer channel is not open!")
		return
	}

	if len(message) != 1 {
		return
	}

	var answer_index int = int(message[0] - 'a')
	heist.answer_ch <- answer_index
}

func isUserAlreadyInHeist(userID string) bool {
	for _, v := range(heists) {
		for _, p := range(v.players) {
			if p.user.ID == userID {
				return true
			}
		}
	}

	return false
}

// @TODO: probably race condition on global state, investigate
func runHeist(starting_player HeistPlayer, ctx *BotCommandContext) {
	heist := HeistState{
		players: []HeistPlayer{
			starting_player,
		},
		player_turn_index: -1,
		canJoin: true,
	}
	heists[ctx.channelID] = &heist
	defer func() {
		close(heists[ctx.channelID].answer_ch)
		delete(heists, ctx.channelID)
	}()

	newHeistStartingMsg := fmt.Sprintf("**%s** is starting a heist. Type `%s heist <%s>` to join!\n\nIt will start in ***%.f seconds***!",
	    							   ctx.user.DisplayName(),
									   GlobalConfig.cmdPrefix,
									   GlobalConfig.currencySymbol,
								       GlobalConfig.startHeistDelaySeconds)
	ctx.session.ChannelMessageSend(ctx.channelID, newHeistStartingMsg)

	time.Sleep(time.Duration(GlobalConfig.startHeistDelaySeconds) * time.Second)

	// Start the heist
	heist.canJoin = false

	var heistStartSB strings.Builder
	fmt.Fprintf(&heistStartSB, "**Heisters %d**\n", len(heist.players))
	for _, p := range(heist.players) {
		fmt.Fprintf(&heistStartSB, "- %s - %d %s\n", p.user.DisplayName(), p.entry_money, GlobalConfig.currencySymbol)
	}

	embedMsg := discordgo.MessageEmbed {
		Title: "Lets begin heisting!",
		Description: heistStartSB.String(),
		Color: 0xff1122,
	}
	ctx.session.ChannelMessageSendEmbed(ctx.channelID, &embedMsg)

	// Preparation phase
	ctx.session.ChannelMessageSend(ctx.channelID, "Before we start you have to gather some equipment to increase your chances!")

	for player_index := range(heist.players) {
		player := &heist.players[player_index]

		question := GenerateQuestion()
		var questionMsgSB strings.Builder

		fmt.Fprintf(&questionMsgSB, "**%s** - your turn\n", player.user.DisplayName())

		fmt.Fprintf(&questionMsgSB, "*%s*\n", question.Question)
		for i, answerContent := range(question.Answers) {
			choiceLetter := 'a' + i
			fmt.Fprintf(&questionMsgSB, "	**%c**) %s\n", choiceLetter, answerContent)
		}

		questionMsgSB.WriteString("*Type ")
		for i := range(question.Answers) {
			choiceLetter := 'a' + i
			fmt.Fprintf(&questionMsgSB, "**%c**", choiceLetter)

			if i < len(question.Answers) - 1 {
				questionMsgSB.WriteString(", ")
			} else if i == len(question.Answers) {
				questionMsgSB.WriteString(" or ")
			}
		}

		questionMsgSB.WriteString(" to choose your answer*")

		heist.player_turn_index = player_index
		heist.answer_ch = make(chan int)

		ctx.session.ChannelMessageSend(ctx.channelID, questionMsgSB.String())

		for {
			answer_index, answer_ok := <-heist.answer_ch
			if !answer_ok {
				ctx.session.ChannelMessageSend(ctx.channelID, "pathetic")
				break
			}

			if answer_index < 0 || answer_index >= len(question.Answers) {
				continue
			}

			if question.CorrectAnswerIndex == answer_index {
				player.item = getRandomItem()

				var item_reward_sb strings.Builder
				fmt.Fprintf(&item_reward_sb, "Good job! You got **%s**\n", player.item.name)

				if player.item.win_chance > 0.0 {
					fmt.Fprintf(&item_reward_sb, "- *+%d%%* win chance!\n", player.item.win_chance)
				} else {
					fmt.Fprintf(&item_reward_sb, "- *%d%%* win chance...\n", player.item.win_chance)
				}

				if player.item.money_mult > 0.0 {
					fmt.Fprintf(&item_reward_sb, "- +*%.2f* money mult!\n", player.item.money_mult)
				} else if player.item.money_mult < 0.0 {
					fmt.Fprintf(&item_reward_sb, "- *%.2f* money mult...\n", player.item.money_mult)
				}

				ctx.session.ChannelMessageSend(ctx.channelID, item_reward_sb.String())
			} else {
				fail_msg := fmt.Sprintf("Nice try, correct answer is **%c**", 'a' + question.CorrectAnswerIndex)
				ctx.session.ChannelMessageSend(ctx.channelID, fail_msg)
			}

			break
		}
	}

	ctx.session.ChannelMessageSend(ctx.channelID, "Heist time!")
	time.Sleep(2 * time.Second)

	heist_chance := min(len(heist.players) * 10, 40)
	var multiplier float32 = 2.0

	for _, player := range(heist.players) {
		if player.item == nil {
			continue
		}

		heist_chance += player.item.win_chance
		multiplier += player.item.money_mult
	}

	chance_msg := fmt.Sprintf("You had **%d%%** chance for **x%.2f** %s and you...", heist_chance, multiplier, GlobalConfig.currencySymbol)
	ctx.session.ChannelMessageSend(ctx.channelID, chance_msg)

	time.Sleep(3 * time.Second)

	heist_rng_value := int(math.Ceil(rand.Float64() * 100))
	fmt.Printf("chance %d%%, value: %d\n", heist_chance, heist_rng_value)

	if heist_chance > 0 && heist_rng_value < heist_chance {
		var win_msg_sb strings.Builder
		win_msg_sb.WriteString("...you ***won***!!!\nSplitting money among team:\n")

		for _, player := range(heist.players) {
			prize := (int)(float32(player.entry_money) * multiplier)
			fmt.Fprintf(&win_msg_sb, "- **%s**: %d %s\n", player.user.Username, prize, GlobalConfig.currencySymbol)
		}

		ctx.session.ChannelMessageSend(ctx.channelID, win_msg_sb.String())
	} else {
		lose_msg := fmt.Sprintf("...lost...\n*%s*", getRandomLoseReason())

		ctx.session.ChannelMessageSend(ctx.channelID, lose_msg)
	}
}


