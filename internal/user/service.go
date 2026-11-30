package user

import "time"

// @NOTE: time is in Unix seconds
type User struct {
	Money 						uint64 `json:"money"`
	CollectCount				uint32 `json:"collect_count"`
	LastCollectTime 			int64 `json:"last_collect_time"`
	LastDailyTriviaTime 		int64 `json:"last_daily_trivia_time"`
	DailyTriviasWonCount 		uint32 `json:"daily_trivias_won_count"`
	DailyTriviasLostCount		uint32 `json:"daily_trivias_lost_count"`
	HeistsWonCount				uint32 `json:"heists_win_count"`
	HeistsLostCount				uint32 `json:"heists_lost_count"`
}

type UserRepository interface {
	Save(id string, user User)
	GetByID(id string) User
}

type Service struct {
	repo UserRepository
}

func NewService(repository UserRepository) *Service {
	return &Service{
		repo: repository,
	}
}

func (s *Service) GetUser(id string) User {
	user := s.repo.GetByID(id)
	return user
}

func (s *Service) AddMoney(id string, amount uint64) {
	u := s.GetUser(id)
	u.Money += amount
	s.repo.Save(id, u)
}

func (s *Service) TakeMoney(id string, amount uint64) bool{
	u := s.GetUser(id)
	if u.Money < amount {
		return false
	}

	u.Money -= amount
	s.repo.Save(id, u)
	return true
}

func (s *Service) ReportMoneyCollected(id string) {
	u := s.GetUser(id)
	u.CollectCount += 1
	u.LastCollectTime = time.Now().Unix()
	s.repo.Save(id, u)
}

func (s *Service) SecondsToNextDailyTrivia(id string) int64 {
	u := s.GetUser(id)
	return u.LastDailyTriviaTime + (60 * 60 * 24) - time.Now().Unix()
}

func (s *Service) IsDailyTriviaAvailable(id string) bool {
	return s.SecondsToNextDailyTrivia(id) <= 0
}

func (s *Service) ReportDailyTriviaSucceed(id string) {
	u := s.GetUser(id)
	u.LastDailyTriviaTime = time.Now().Unix()
	u.DailyTriviasWonCount += 1
	s.repo.Save(id, u)
}

func (s *Service) ReportDailyTriviaFailed(id string) {
	u := s.GetUser(id)
	u.LastDailyTriviaTime = time.Now().Unix()
	u.DailyTriviasLostCount += 1
	s.repo.Save(id, u)
}

func (s *Service) ReportHeistWin(id string) {
	u := s.GetUser(id)
	u.HeistsWonCount += 1
	s.repo.Save(id, u)
}

func (s *Service) ReportHeistLose(id string) {
	u := s.GetUser(id)
	u.HeistsLostCount += 1
	s.repo.Save(id, u)
}

