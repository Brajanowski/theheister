package minigame

import (
	"fmt"
	"sync"

	"github.com/Brajanowski/theheister/internal/config"
	"github.com/Brajanowski/theheister/internal/user"
	"github.com/bwmarrin/discordgo"
)

type Service struct {
	config 			config.Config
	Users 			*user.Service
	discord 		*discordgo.Session
	activeSessions 	map[string]*GameSession
	mu 				sync.Mutex
}

func NewService(
	users *user.Service,
	discord *discordgo.Session,
	config config.Config,
) *Service {
	return &Service{
		config: config,
		Users: users,
		discord: discord,
		activeSessions: make(map[string]*GameSession),
	}
}

func (s *Service) StartMinigame(
	user *discordgo.User,
	channelID string,
	game Game,
	reward Reward,
	onSuccess GameCallback,
	onFail GameCallback,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, found := s.activeSessions[user.ID]; found {
		s.discord.ChannelMessageSend(
			channelID,
			fmt.Sprintf("`%s` - you are already in game, finish before starting new", user.DisplayName()),
		)
		return fmt.Errorf("User is already in game!")
	}

	session := &GameSession{
		Service: 	s,
		OwnerID: 	user.ID,
		ChannelID: 	channelID,
		Game: 		game,
		Reward: 	reward,
		Discord:    s.discord,
		OnSuccess:  onSuccess,
		OnFail:  	onFail,
	}

	if err := session.Game.Start(session); err != nil {
		return err
	}

	s.activeSessions[session.OwnerID] = session
	return nil
}

func (s *Service) HandleInteraction(
	dc *discordgo.Session,
	i *discordgo.InteractionCreate,
) {
	s.mu.Lock()
	defer s.mu.Unlock()

	gs, found := s.activeSessions[i.Member.User.ID]
	if !found {
		return
	}

	if gs.OwnerID != i.Member.User.ID {
		return
	}

	gs.Game.HandleInteraction(gs, i)

	if gs.Finished {
		delete(s.activeSessions, i.Member.User.ID)
	}
}

