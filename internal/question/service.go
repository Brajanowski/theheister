package question

import "math/rand/v2"

type Service struct {
	providers []Provider
}

func NewService(providers []Provider) *Service {
	return &Service{
		providers: providers,
	}
}

func (s *Service) Random() (Question, error) {
	provider := s.providers[rand.IntN(len(s.providers))]

	question, err := provider.Random()
	if err != nil {
		return Question{
			Question: "ta?",
			Answers: []string{
				"no ta",
				"ale kto",
				"oho",
				"o lol",
			},
			CorrectAnswerIndex: 3,
		}, err
	}

	return question, nil
}

