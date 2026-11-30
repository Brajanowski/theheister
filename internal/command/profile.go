package command

import (
	"fmt"
	"strings"

	"github.com/Brajanowski/theheister/internal/config"
	"github.com/Brajanowski/theheister/internal/user"
	"github.com/bwmarrin/discordgo"
)

func NewProfileHandler(users *user.Service, cfg config.Config) Handler {
	return func (ctx *Context) error {
		u := users.GetUser(ctx.Message.Author.ID)

		var sb strings.Builder

		fmt.Fprintf(&sb, "**Money**: %d %s\n", u.Money, cfg.CurrencySymbol)
		fmt.Fprintf(&sb, "**Money Collected**: %d times\n", u.CollectCount)
		fmt.Fprintf(&sb, "**Heists played**: %d\n", (u.HeistsWonCount + u.HeistsLostCount))

		if u.HeistsWonCount > 0 || u.HeistsLostCount > 0 {
			ratio := float64(u.HeistsWonCount)
			if u.HeistsLostCount > 0 {
				ratio /= float64(u.HeistsLostCount)
			}

			fmt.Fprintf(&sb, "**Heists W/L**: %.2f\n", ratio) 
		} else {
			fmt.Fprint(&sb, "**Heists W/L**: N/A\n") 
		}

		if u.DailyTriviasWonCount > 0 || u.DailyTriviasLostCount > 0 {
			ratio := float64(u.DailyTriviasWonCount)
			if u.DailyTriviasLostCount > 0 {
				ratio /= float64(u.DailyTriviasLostCount)
			}

			fmt.Fprintf(&sb, "**Daily W/L**: %.2f\n", ratio) 
		} else {
			fmt.Fprint(&sb, "**Daily W/L**: N/A\n") 
		}

		embedMsg := discordgo.MessageEmbed {
			Description: sb.String(),
			Color: 0xf133aa,
			Author: &discordgo.MessageEmbedAuthor{
				Name: ctx.Message.Author.DisplayName(),
				IconURL: ctx.Message.Author.AvatarURL(""),
			},
		}

		ctx.Session.ChannelMessageSendEmbed(ctx.Message.ChannelID, &embedMsg)

		return nil
	}
}


