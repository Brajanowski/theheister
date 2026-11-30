package question

type Provider interface {
	Random() (Question, error)
}

