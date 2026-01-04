#!/bin/bash

# Load environment variables from .env file if it exists
if [ -f .env ]; then
    export $(cat .env | grep -v '^#' | xargs)
fi

# Check if DISCORD_TOKEN is set
if [ -z "$DISCORD_TOKEN" ]; then
    echo "Error: DISCORD_TOKEN is not set"
    echo "Please create a .env file with your Discord token:"
    echo "  cp .env.example .env"
    echo "  # Edit .env and add your token"
    exit 1
fi

# Run the bot
echo "Starting Discord bot..."
go run main.go
