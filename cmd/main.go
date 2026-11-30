package main

import (
	"fmt"
	"log"
	"context"
	"os"
	"os/signal"
	"syscall"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/db"
	"google.golang.org/api/option"

	"github.com/bwmarrin/discordgo"
	"github.com/joho/godotenv"

	"github.com/Brajanowski/theheister/internal/bot"
	"github.com/Brajanowski/theheister/internal/config"
)

const DiscordTokenEnvEntry = "THEHEISTER_DC_TOKEN"
const FirebaseDBURLEnvEntry = "FIREBASE_DB_URL"
const FirebaseCredentialsFileEnvEntry = "FIREBASE_CREDENTIALS_FILE"

func connectToDB(url string, credentialFile string) *db.Client {
	ctx := context.Background()
	config := &firebase.Config{
		DatabaseURL: "https://theheister-default-rtdb.europe-west1.firebasedatabase.app/",
	}

	opt := option.WithAuthCredentialsFile(option.ServiceAccount, "firebaseServiceAccount.json")

	app, err := firebase.NewApp(ctx, config, opt)
	if err != nil {
		log.Fatal(err)
	}

	client, err := app.Database(ctx)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Connected to Firebase!")
	return client
}

func main() {
	// TODO: get config path from command args
	cfg, cfgErr := config.Load("configs/config.json")
	if cfgErr != nil {
		log.Fatal(cfgErr)
	}

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	dcBotToken := os.Getenv(DiscordTokenEnvEntry)

	dbClient := connectToDB(os.Getenv(FirebaseDBURLEnvEntry, ))

	session, err := discordgo.New("Bot " + dcBotToken)
	if err != nil {
		log.Panicf("Error creating Discord session: %q", err)
		return
	}

	session.Identify.Intents = discordgo.IntentsGuildMessages | discordgo.IntentsMessageContent

	if _, botErr := bot.New(cfg, session); botErr != nil {
		log.Fatal(err)
	}

	err = session.Open()
	if err != nil {
		log.Panicf("Error opening connection: %q", err)
		return
	}

	log.Println("Bot is now running.  Press CTRL-C to exit.")
	sc := make(chan os.Signal, 1)
	signal.Notify(sc, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	<-sc

	session.Close()
}

