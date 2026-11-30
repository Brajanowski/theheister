package command

func Ping(ctx *Context) error {
    _, err := ctx.Session.ChannelMessageSend(
        ctx.Message.ChannelID,
        "Pong! 🏓",
    )

    return err
}

