# TheHeister v0.1.0
Discord Bot written in golang with main focus for co-op heists.
I wouldn't use this for a huge discord servers because code quality is poor.
I've created this bot mainly for me and my friends to use in our small discord server.

I don't know if I will if I will make some improvements - probably not but we will see.

## Features

### Collect
Collecting a fixed amount of cash.
Amount and delay between collects is configurable.

### Daily trivia
Same as collect but in order to get the money you have to succeed in trivia minigame.

### Profile
Shows current balance and some stats related to minigames and heists.

### Heist
A co-op game where players enters the heist game with some money with a chance to multiply it.
Each player have to win a trivia minigame to get a heist item. Items alters winning chance and money multiplier.
Be aware because you can get item that will lower your chances.

Items are configurable.

For now they are set in the code:
`./internal/heist/item.go`

## Config

### .env file template
```
THEHEISTER_DC_TOKEN=<DISCORD_BOT_TOKEN>
FIREBASE_DB_URL=<URL>
FIREBASE_CREDENTIALS_FILE=firebaseServiceAccount.json
```

### Firebase
For now it uses Firebase RealtimeDB.
You have to provide json credentials file. Copy file to somethere into folder structure and specify path in .env file.

### Bot config
Main json config file is located in `.configs/config.json`

Might be a good idea to read a config file location from .env file but it's not done yet.
