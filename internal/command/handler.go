package command

import (
	"github.com/bwmarrin/discordgo"
)

type Context struct {
	Session *discordgo.Session
	Message *discordgo.MessageCreate
	Args 	[]string
}

type Handler func(*Context) error

type Command struct {
	Name 		string
	Description string
	Usage 		string
	Handler 	Handler
}

