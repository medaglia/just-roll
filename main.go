package main

import (
	"log"
	"math/rand"
	"os"
	"os/signal"

	"github.com/bwmarrin/discordgo"
	"github.com/justinian/dice"
)

// Bot parameters
var (
	GuildID                 = os.Getenv("GUILD_ID")        // Test guild ID. If not passed - bot registers commands globally"
	BotToken                = os.Getenv("BOT_TOKEN")       // Bot access token
	RemoveCommands          = os.Getenv("REMOVE_COMMANDS") // Whether or not to remove all commands after shut down
	RemoveCommandsFlag bool = true
)

var s *discordgo.Session

func init() {
	if RemoveCommands == "false" {
		RemoveCommandsFlag = false
	}
}

func init() {
	var err error
	s, err = discordgo.New("Bot " + BotToken)
	if err != nil {
		log.Fatalf("Invalid bot parameters: %v", err)
	}
}

var (
	commands = []*discordgo.ApplicationCommand{
		// All commands and options must have a description
		{
			Name:        "roll",
			Description: "Roll a die",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionString,
					Name:        "expression",
					Description: "Dice expression to roll (e.g. 2d6+3). Default is 1d100",
					Required:    false,
				},
			},
		},
	}

	commandHandlers = map[string]func(s *discordgo.Session, i *discordgo.InteractionCreate){
		"roll": rollHandler,
	}
)

// Formats the content with a random format
func formatContent(content string) string {
	formats := []string{
		"(╯°□°）╯ .✧∘˳°",
		"(੭˃ᴗ˂)⊃━ .✧.*･",
		"(੭⁰ᴗ⁰)⊃━ ✧.*･",
		"(ಠ ༻࿓ ಠ)⊃━ ✧.*･",
		"(∩^o^)⊃━ ✧.*･",
		"༼ ಠДಠ ༽╭o͡͡͡━ ✧.*･∘˳°",
		"(⊃ ° ͜ʖ͡° )⊃━ .*･｡∘˳°",
		"(づ￣ ³￣)づ ☆ﾟ.*･｡ﾟ",
		"(ﾉ◕ヮ◕)ﾉ*:･ﾟ✧",
		"(づ｡◕‿‿◕｡)づ ✧",
		"(っ˘ω˘)っ✧☆ﾟ.*･｡ﾟ",
		"(っ•̀ω•́)っ .✧☆*･",
		"(づ◡﹏◡)づ ⊃━ .✧･☆ﾟ",
		"(っ◕‿◕)っ ✧.*･｡∘",
		"(っ＾▿＾)っ ✧☆ﾟ.*･｡ﾟ",
		"(づ✦ω✦)づ━ ✧･ﾟ",
		"(っ⌒‿⌒)っ━ ･｡∘˳°",
	}
	return formats[rand.Intn(len(formats))] + "    `" + content + "`"
}

// Handles the roll command
func rollHandler(s *discordgo.Session, i *discordgo.InteractionCreate) {
	expr := "1d100"
	for _, opt := range i.ApplicationCommandData().Options {
		if opt.Name == "expression" {
			expr = opt.StringValue()
			break
		}
	}

	roll, trailing, err := dice.Roll(expr)
	if err != nil {
		s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "Error rolling dice: " + err.Error(),
			},
		})
		return
	}

	content := roll.String()
	if trailing != "" {
		content += "\n\n(Unparsed trailing text: '" + trailing + "')"
	}

	s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: formatContent(content),
		},
	})
}

// Adds the command handlers to the session
func init() {
	s.AddHandler(func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		if h, ok := commandHandlers[i.ApplicationCommandData().Name]; ok {
			h(s, i)
		}
	})
}

func main() {
	s.AddHandler(func(s *discordgo.Session, r *discordgo.Ready) {
		log.Printf("Logged in as: %v#%v", s.State.User.Username, s.State.User.Discriminator)
	})
	err := s.Open()
	if err != nil {
		log.Fatalf("Cannot open the session: %v", err)
	}

	log.Println("Adding commands...")
	registeredCommands := make([]*discordgo.ApplicationCommand, len(commands))
	for i, v := range commands {
		cmd, err := s.ApplicationCommandCreate(s.State.User.ID, GuildID, v)
		if err != nil {
			log.Panicf("Cannot create '%v' command: %v", v.Name, err)
		}
		registeredCommands[i] = cmd
	}

	defer s.Close()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	log.Println("Press Ctrl+C to exit")
	<-stop

	if RemoveCommandsFlag {
		log.Println("Removing commands...")
		// // We need to fetch the commands, since deleting requires the command ID.
		// // We are doing this from the returned commands on line 375, because using
		// // this will delete all the commands, which might not be desirable, so we
		// // are deleting only the commands that we added.
		// registeredCommands, err := s.ApplicationCommands(s.State.User.ID, *GuildID)
		// if err != nil {
		// 	log.Fatalf("Could not fetch registered commands: %v", err)
		// }

		for _, v := range registeredCommands {
			err := s.ApplicationCommandDelete(s.State.User.ID, GuildID, v.ID)
			if err != nil {
				log.Panicf("Cannot delete '%v' command: %v", v.Name, err)
			}
		}
	}

	log.Println("Gracefully shutting down.")
}
