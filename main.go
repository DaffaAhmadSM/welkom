package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/DaffaAhmadSM/welkom/bot"
	"github.com/bwmarrin/discordgo"
)

var (
	Token            string
	botConfig        *bot.Config
	welcomeChannelID string
)

func init() {
	var err error
	botConfig, err = bot.LoadConfig()
	if err != nil {
		log.Fatal("Error loading config:", err)
	}
	Token = os.Getenv("DISCORD_TOKEN")
	if Token == "" {
		log.Fatal("DISCORD_TOKEN environment variable is required")
	}
}

func main() {
	dg, err := discordgo.New("Bot " + Token)
	if err != nil {
		log.Fatal("Error creating Discord session:", err)
	}
	dg.AddHandler(ready)
	dg.AddHandler(createInteractionHandler())
	dg.AddHandler(memberJoin)
	dg.AddHandler(memberLeft)

	// Set intents
	dg.Identify.Intents = discordgo.IntentsGuilds | discordgo.IntentGuildMembers

	err = dg.Open()
	if err != nil {
		log.Fatal("Error opening connection:", err)
	}
	defer dg.Close()

	// Register slash commands from bot package
	commands := bot.GetAllCommands()
	log.Printf("Registering %d commands...", len(commands))

	registeredCommands := make([]*discordgo.ApplicationCommand, len(commands))
	for i, cmd := range commands {
		rcmd, err := dg.ApplicationCommandCreate(dg.State.User.ID, "", cmd.Definition)
		if err != nil {
			log.Printf("Cannot create '%v' command: %v", cmd.Definition.Name, err)
			continue
		}
		registeredCommands[i] = rcmd
		log.Printf("✓ Registered command: /%s", cmd.Definition.Name)
	}

	fmt.Println("Bot is now running. Press CTRL+C to exit.")
	sc := make(chan os.Signal, 1)
	signal.Notify(sc, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	<-sc

	log.Println("Removing commands...")
	for _, cmd := range registeredCommands {
		if cmd != nil {
			err := dg.ApplicationCommandDelete(dg.State.User.ID, "", cmd.ID)
			if err != nil {
				log.Printf("Cannot delete '%v' command: %v", cmd.Name, err)
			}
		}
	}

	log.Println("Gracefully shutting down.")
}

func ready(s *discordgo.Session, event *discordgo.Ready) {
	log.Printf("Logged in as: %v#%v", s.State.User.Username, s.State.User.Discriminator)
	log.Printf("Bot ID: %v", s.State.User.ID)
	log.Printf("Serving %d guilds", len(event.Guilds))

	// Initialize welcome channel on startup
	log.Println("Initializing welcome channel...")
	configuredChannelID := botConfig.GetWelcomeChannelID()
	if configuredChannelID != "" {
		welcomeChannelID = configuredChannelID
		log.Printf("✓ Using configured welcome channel: %s", welcomeChannelID)
		return
	} else {
		log.Println("⚠ No suitable welcome channel found")
	}

	// Set the bot's status
	err := s.UpdateGameStatus(0, "Online")
	if err != nil {
		log.Println("Error setting status:", err)
	}
}

func createInteractionHandler() func(s *discordgo.Session, i *discordgo.InteractionCreate) {
	commands := bot.GetAllCommands()
	handlers := make(map[string]func(s *discordgo.Session, i *discordgo.InteractionCreate))

	for _, cmd := range commands {
		handlers[cmd.Definition.Name] = cmd.Handler
	}
	return func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		commandName := i.ApplicationCommandData().Name

		if handler, exists := handlers[commandName]; exists {
			handler(s, i)
		} else {
			log.Printf("Unknown command: %s", commandName)
			bot.RespondEphemeral(s, i, "Unknown command!")
		}
	}
}

func memberJoin(s *discordgo.Session, m *discordgo.GuildMemberAdd) {
	if welcomeChannelID == "" {
		log.Println("No welcome channel configured")
		return
	}
	guild, err := s.State.Guild(m.GuildID)
	if err != nil {
		guild, err = s.Guild(m.GuildID)
		if err != nil {
			log.Printf("Error getting guild: %v", err)
			return
		}
	}

	embed := &discordgo.MessageEmbed{
		Title:       "Welcome to " + guild.Name + "! 👋",
		Description: fmt.Sprintf("Welcome <@%s>! We're glad to have you here!", m.User.ID),
		Color:       botConfig.GetEmbedColor(),
		Thumbnail: &discordgo.MessageEmbedThumbnail{
			URL: m.User.AvatarURL("256"),
		},
		Fields: []*discordgo.MessageEmbedField{
			{
				Name:  "Member Count",
				Value: fmt.Sprintf("You are member #%d", guild.MemberCount),
			},
		},
	}

	_, err = s.ChannelMessageSendEmbed(welcomeChannelID, embed)
	if err != nil {
		log.Printf("Error sending welcome message: %v", err)
	}
}

func memberLeft(s *discordgo.Session, m *discordgo.GuildMemberRemove) {
	if welcomeChannelID == "" {
		log.Println("No welcome channel configured")
		return
	}
	guild, err := s.State.Guild(m.GuildID)
	if err != nil {
		guild, err = s.Guild(m.GuildID)
		if err != nil {
			log.Printf("Error getting guild: %v", err)
			return
		}
	}

	embed := &discordgo.MessageEmbed{
		Title:       "Goodbye from " + guild.Name + "! 👋",
		Description: fmt.Sprintf("Goodbye <@%s>! We're sad to see you go!", m.User.ID),
		Color:       botConfig.GetEmbedColor(),
		Thumbnail: &discordgo.MessageEmbedThumbnail{
			URL: m.User.AvatarURL("256"),
		},
		Fields: []*discordgo.MessageEmbedField{
			{
				Name:  "Member Count",
				Value: fmt.Sprintf("We now have %d members", guild.MemberCount),
			},
		},
	}

	_, err = s.ChannelMessageSendEmbed(welcomeChannelID, embed)
	if err != nil {
		log.Printf("Error sending welcome message: %v", err)
	}
}
