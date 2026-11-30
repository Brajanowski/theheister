package heist

import "math/rand/v2"

type HeistItem struct {
	name 		string
	winChance  	int
	moneyMult  	float32
}

var heistItems []HeistItem = []HeistItem{
	{
		name: "Ak-47",
		winChance: 10,
		moneyMult: 0,
	},
	{
		name: "Plastic bags",
		winChance: 0,
		moneyMult: 1,
	},
	{
		name: "Van - big car",
		winChance: 10,
		moneyMult: 3,
	},
	{
		name: "Masks",
		winChance: 15,
		moneyMult: 0,
	},
	{
		name: "Water Guns",
		winChance: -10,
		moneyMult: 0,
	},
	{
		name: "Lambo",
		winChance: 20,
		moneyMult: -1,
	},
	{
		name: "Cocaine",
		winChance: -10,
		moneyMult: 0,
	},
	{
		name: "Tools",
		winChance: 30,
		moneyMult: 1,
	},
	{
		name: "Broken tools",
		winChance: -30,
		moneyMult: -1,
	},
	{
		name: "Driving license",
		winChance: 40,
		moneyMult: 0,
	},
	{
		name: "Motorbikes",
		winChance: 5,
		moneyMult: 0,
	},
	{
		name: "Communicators",
		winChance: 25,
		moneyMult: 0,
	},
	{
		name: "Broken Communicators",
		winChance: -20,
		moneyMult: 0,
	},
	{
		name: "The plan",
		winChance: 30,
		moneyMult: 0,
	},
	{
		name: "Bus",
		winChance: -20,
		moneyMult: 3,
	},
	{
		name: "Silencers",
		winChance: 20,
		moneyMult: 0,
	},
	{
		name: "Gym bags",
		winChance: 0,
		moneyMult: 1,
	},
	{
		name: "Thermal drills",
		winChance: 20,
		moneyMult: 2,
	},
	{
		name: "Security Intel",
		winChance: 25,
		moneyMult: 0,
	},
	{
		name: "Daewoo Tico",
		winChance: -20,
		moneyMult: -1,
	},
	{
		name: "Uber's Backpacks",
		winChance: 10,
		moneyMult: 2,
	},
	{
		name: "Spoiled food",
		winChance: -25,
		moneyMult: 0,
	},
	{
		name: "Bad weather",
		winChance: -15,
		moneyMult: 0,
	},
	{
		name: "Unloaded guns",
		winChance: -25,
		moneyMult: 0,
	},
	{
		name: "Monster Energy",
		winChance: 20,
		moneyMult: 2,
	},
}

var loseReasons []string = []string{
	"You couldn't escape the police! Your driver was really bad!",
	"You couldn't escape the police! You ran out of gas!",
	"You can't go heisting without ammo!",
	"There was a hero among victims",
	"No one took the money with him",
	"Your asses were too fat",
}

func getRandomLoseReason() string {
	return loseReasons[rand.IntN(len(loseReasons))]
}

func getRandomItem() HeistItem {
	return heistItems[rand.IntN(len(heistItems))]
}

