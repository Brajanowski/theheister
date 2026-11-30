package heist

import "github.com/bwmarrin/discordgo"

type HeistPlayer struct {
	user 		*discordgo.User
	entryMoney 	int
	hasItem 	bool
	item 		HeistItem
}

