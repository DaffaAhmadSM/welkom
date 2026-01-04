package bot

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config holds the bot configuration
type Config struct {
	// Discord token from environment
	Token string

	// Bot prefix for message commands
	Prefix string

	// Bot status/activity
	Status string

	// Debug mode enables additional logging
	Debug bool

	// Remove commands on shutdown
	RemoveCommandsOnExit bool

	// Command registration timeout
	CommandTimeout time.Duration

	// Bot owner ID (for admin commands)
	OwnerID string

	// Custom embed color (hex)
	EmbedColor int

	// Welcome Channel ID
	WelcomeChannelID string
}

// LoadConfig loads configuration from environment variables
func LoadConfig() (*Config, error) {
	token := os.Getenv("DISCORD_TOKEN")
	if token == "" {
		return nil, fmt.Errorf("DISCORD_TOKEN environment variable is required")
	}

	config := &Config{
		Token:                token,
		Prefix:               getEnvOrDefault("BOT_PREFIX", "!"),
		Status:               getEnvOrDefault("BOT_STATUS", "with discordgo"),
		Debug:                getEnvBool("DEBUG", false),
		RemoveCommandsOnExit: getEnvBool("REMOVE_COMMANDS_ON_EXIT", true),
		CommandTimeout:       time.Duration(getEnvInt("COMMAND_TIMEOUT", 30)) * time.Second,
		OwnerID:              getEnvOrDefault("BOT_OWNER_ID", ""),
		EmbedColor:           getEnvHex("EMBED_COLOR", 0x00ff00),
		WelcomeChannelID:     getEnvOrDefault("WELCOME_CHANNEL_ID", ""),
	}

	return config, nil
}

// getEnvOrDefault returns environment variable value or default
func getEnvOrDefault(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

// getEnvBool returns environment variable as boolean or default
func getEnvBool(key string, defaultValue bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}

	boolValue, err := strconv.ParseBool(value)
	if err != nil {
		return defaultValue
	}
	return boolValue
}

// getEnvInt returns environment variable as integer or default
func getEnvInt(key string, defaultValue int) int {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}

	intValue, err := strconv.Atoi(value)
	if err != nil {
		return defaultValue
	}
	return intValue
}

// getEnvHex returns environment variable as hex integer or default
func getEnvHex(key string, defaultValue int) int {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}

	// Remove # if present
	if len(value) > 0 && value[0] == '#' {
		value = value[1:]
	}

	intValue, err := strconv.ParseInt(value, 16, 32)
	if err != nil {
		return defaultValue
	}
	return int(intValue)
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	if c.Token == "" {
		return fmt.Errorf("token cannot be empty")
	}

	if c.Prefix == "" {
		return fmt.Errorf("prefix cannot be empty")
	}

	if c.CommandTimeout < 0 {
		return fmt.Errorf("command timeout cannot be negative")
	}

	return nil
}

// GetBotToken returns the full bot token with "Bot " prefix
func (c *Config) GetBotToken() string {
	return "Bot " + c.Token
}

// Get Welcome Channel ID
func (c *Config) GetWelcomeChannelID() string {
	return c.WelcomeChannelID
}

// GetEmbedColor returns the configured embed color
func (c *Config) GetEmbedColor() int {
	return c.EmbedColor
}
