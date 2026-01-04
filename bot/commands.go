package bot

import (
	"fmt"

	"github.com/bwmarrin/discordgo"
)

// Command represents a bot command with its handler
type Command struct {
	Definition *discordgo.ApplicationCommand
	Handler    func(s *discordgo.Session, i *discordgo.InteractionCreate)
}

// GetAllCommands returns all registered commands
func GetAllCommands() []*Command {
	return []*Command{
		PingCommand(),
		ServerInfoCommand(),
	}
}

// PingCommand returns the ping command
func PingCommand() *Command {
	return &Command{
		Definition: &discordgo.ApplicationCommand{
			Name:        "ping",
			Description: "Replies with Pong and bot latency",
		},
		Handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) {
			RespondToInteraction(s, i, "Pong! 🏓")
		},
	}
}

// ServerInfoCommand returns server information
func ServerInfoCommand() *Command {
	return &Command{
		Definition: &discordgo.ApplicationCommand{
			Name:        "serverinfo",
			Description: "Displays information about the server",
		},
		Handler: func(s *discordgo.Session, i *discordgo.InteractionCreate) {
			if i.GuildID == "" {
				RespondToInteraction(s, i, "This command can only be used in a server!")
				return
			}

			guild, err := s.Guild(i.GuildID)
			if err != nil {
				RespondToInteraction(s, i, "Error fetching server information")
				return
			}

			embed := &discordgo.MessageEmbed{
				Title: guild.Name,
				Color: 0x00ff00,
				Fields: []*discordgo.MessageEmbedField{
					{
						Name:   "Server ID",
						Value:  guild.ID,
						Inline: true,
					},
					{
						Name:   "Owner",
						Value:  "<@" + guild.OwnerID + ">",
						Inline: true,
					},
					{
						Name:   "Member Count",
						Value:  fmt.Sprintf("%d", guild.MemberCount),
						Inline: true,
					},
					{
						Name:   "Created At",
						Value:  guild.JoinedAt.Format("2006-01-02 15:04:05"),
						Inline: true,
					},
				},
			}

			if guild.Icon != "" {
				embed.Thumbnail = &discordgo.MessageEmbedThumbnail{
					URL: guild.IconURL("256"),
				}
			}

			RespondWithEmbed(s, i, embed)
		},
	}
}
