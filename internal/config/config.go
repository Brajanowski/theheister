package config

type Config struct {
	CmdPrefix      			string  `json:"cmd_prefix"`
	CurrencySymbol 			string  `json:"currency_symbol"`
	StartHeistDelaySeconds  float32 `json:"start_heist_delay_seconds"`
	CollectAmount			uint64	`json:"collect_amount"`
	CollectDelaySeconds		int 	`json:"collect_delay_seconds"`
	DailyTriviaRewardMoney  int 	`json:"daily_trivia_reward_money"`
}

func Default() Config {
	return Config{
		CmdPrefix: 					"!",
		CurrencySymbol: 			"💰",
		StartHeistDelaySeconds: 	10,
		CollectAmount: 100,
		CollectDelaySeconds: 86400,
		DailyTriviaRewardMoney: 1000,
	}
}

