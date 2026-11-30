package heist

import (
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"strings"
	"sync"
	"time"

	"github.com/Brajanowski/theheister/internal/config"
	"github.com/Brajanowski/theheister/internal/minigame"
	"github.com/Brajanowski/theheister/internal/question"
	"github.com/Brajanowski/theheister/internal/user"
	"github.com/bwmarrin/discordgo"
)

type HeistState struct {
	players 			[]HeistPlayer
	channelID 			string
	canJoin 			bool
	playerTurnIndex 	int
	minigameResultChan 	chan bool
}

type Service struct {
	discord 			*discordgo.Session
	users 				*user.Service
	minigame 			*minigame.Service
	question			*question.Service
	heists 				map[string]*HeistState
	mu					sync.Mutex
	cfg					config.Config
}

func NewService(
	discord *discordgo.Session,
	users *user.Service,
	minigame *minigame.Service,
	question *question.Service,
	cfg	config.Config,
) *Service {
	return &Service{
		discord: discord,
		users: users,
		minigame: minigame,
		question: question,
		heists: make(map[string]*HeistState),
		cfg: cfg,
	}
}

func (hs *Service) IsUserAlreadyInHeist(id string) bool {
	for _, v := range(hs.heists) {
		for _, p := range(v.players) {
			if p.user.ID == id {
				return true
			}
		}
	}

	return false
}

func (hs *Service) StartOrJoinHeist(
	user *discordgo.User,
	channelID string,
	entryMoney int,
) error {
	hs.mu.Lock()
	heist, found := hs.heists[channelID] 
	defer hs.mu.Unlock()

	player := HeistPlayer{
		user: user,
		entryMoney: entryMoney,
	}

	if !found {
		heist = &HeistState{
			players: []HeistPlayer{
				player,
			},
			channelID: channelID,
			playerTurnIndex: -1,
			canJoin: true,
		}
		hs.heists[channelID] = heist
		go hs.runHeist(heist)
		return nil
	}

	if !heist.canJoin {
		hs.discord.ChannelMessageSend(
			channelID,
			"Heist is already in progress in this channel!",
		)
		return nil
	}

	heist.players = append(heist.players, player)

	hs.discord.ChannelMessageSend(
		channelID,
		fmt.Sprintf(
			"**%s** joined heist with %d%s",
			user.DisplayName(),
			entryMoney,
			hs.cfg.CurrencySymbol,
		),
	)
	return nil
}

func (hs *Service) runHeist(heist *HeistState) {
	if heist == nil {
		log.Fatal("Heist cannot be nil")
		return
	}

	if len(heist.players) <= 0 {
		log.Fatal("There must be atleast one player before running heist!")
		return
	}

	owner := heist.players[0]

	hs.discord.ChannelMessageSend(
		heist.channelID,
		fmt.Sprintf(
			"**%s** is starting a heist. Type `%sheist <%s>` to join!\n\nIt will start in ***%.f seconds***!",
			owner.user.DisplayName(),
			hs.cfg.CmdPrefix,
			hs.cfg.CurrencySymbol,
			hs.cfg.StartHeistDelaySeconds,
		),
	)

	time.Sleep(time.Duration(hs.cfg.StartHeistDelaySeconds) * time.Second)
	heist.canJoin = false

	var heistStartSB strings.Builder
	fmt.Fprintf(&heistStartSB, "**Heisters %d**\n", len(heist.players))
	for _, p := range(heist.players) {
		fmt.Fprintf(
			&heistStartSB,
			"- %s - %d %s\n",
			p.user.DisplayName(),
			p.entryMoney,
			hs.cfg.CurrencySymbol,
		)
	}

	embedMsg := discordgo.MessageEmbed {
		Title: "Lets begin heisting!",
		Description: heistStartSB.String(),
		Color: 0xff1122,
	}
	hs.discord.ChannelMessageSendEmbed(heist.channelID, &embedMsg)

	// Preparation phase
	hs.discord.ChannelMessageSend(
		heist.channelID,
		"Before we start you have to gather some equipment to increase your chances!",
	)

	// Minigames
	for playerIndex := range(heist.players) {
		player := &heist.players[playerIndex]
		heist.playerTurnIndex = playerIndex
		heist.minigameResultChan = make(chan bool)

		hs.discord.ChannelMessageSend(
			heist.channelID,
			fmt.Sprintf("**%s** - your turn\n", player.user.DisplayName()),
		)

		hs.playRandomMinigameForCurrentPlayer(heist)

		minigameResult, minigameResultOk := <-heist.minigameResultChan
		if !minigameResultOk {
			log.Printf("Something went wrong with minigame, channel failed or closed")
			continue
		}

		if !minigameResult {
			continue
		}

		player.hasItem = true
		player.item = getRandomItem()

		var itemRewardSB strings.Builder
		fmt.Fprintf(&itemRewardSB, "Good job! You got **%s**\n", player.item.name)

		if player.item.winChance > 0.0 {
			fmt.Fprintf(&itemRewardSB, "- *+%d%%* win chance!\n", player.item.winChance)
		} else {
			fmt.Fprintf(&itemRewardSB, "- *%d%%* win chance...\n", player.item.winChance)
		}

		if player.item.moneyMult > 0.0 {
			fmt.Fprintf(&itemRewardSB, "- +*%.2f* money mult!\n", player.item.moneyMult)
		} else if player.item.moneyMult < 0.0 {
			fmt.Fprintf(&itemRewardSB, "- *%.2f* money mult...\n", player.item.moneyMult)
		}

		hs.discord.ChannelMessageSend(heist.channelID, itemRewardSB.String())
	}

	hs.discord.ChannelMessageSend(heist.channelID, "Heist time!")
	time.Sleep(2 * time.Second)

	heistChance := min(len(heist.players) * 10, 40)
	var multiplier float32 = 2.0

	for _, player := range(heist.players) {
		if !player.hasItem {
			continue
		}

		heistChance += player.item.winChance
		multiplier += player.item.moneyMult
	}

	chanceMSG := fmt.Sprintf(
		"You had **%d%%** chance for **x%.2f** %s and you...",
		heistChance,
		multiplier,
		hs.cfg.CurrencySymbol,
	)
	hs.discord.ChannelMessageSend(heist.channelID, chanceMSG)

	time.Sleep(3 * time.Second)

	heistRNGValue := int(math.Ceil(rand.Float64() * 100))
	fmt.Printf("chance %d%%, value: %d\n", heistChance, heistRNGValue)

	if heistChance > 0 && heistRNGValue < heistChance {
		var winMsgSB strings.Builder
		winMsgSB.WriteString("...you ***won***!!!\nSplitting money among team:\n")

		for _, player := range(heist.players) {
			prize := (int)(float32(player.entryMoney) * multiplier)
			fmt.Fprintf(
				&winMsgSB,
				"- **%s**: %d %s\n",
				player.user.Username,
				prize,
				hs.cfg.CurrencySymbol,
			)

			hs.users.AddMoney(player.user.ID, uint64(prize))
			hs.users.ReportHeistWin(player.user.ID)
		}

		hs.discord.ChannelMessageSend(heist.channelID, winMsgSB.String())
	} else {
		lose_msg := fmt.Sprintf("...lost...\n*%s*", getRandomLoseReason())
		hs.discord.ChannelMessageSend(heist.channelID, lose_msg)

		for _, player := range(heist.players) {
			hs.users.ReportHeistLose(player.user.ID)
		}
	}
}

func (hs *Service) playRandomMinigameForCurrentPlayer(heist *HeistState) {
	q, err := hs.question.Random()
	if err != nil {
		heist.minigameResultChan <- false
		return
	}

	hs.minigame.StartMinigame(
		heist.players[heist.playerTurnIndex].user,
		heist.channelID,
		minigame.NewTrivia(q),
		minigame.Reward{},
		func(gs *minigame.GameSession) {
			heist.minigameResultChan <- true
		},
		func(gs *minigame.GameSession) {
			heist.minigameResultChan <- false
		},
	)
}

