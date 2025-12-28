package main

import (
    "log"
    "os"

    tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func main() {
    token := os.Getenv("TG_BOT_TOKEN")
    if token == "" {
        log.Fatal("TG_BOT_TOKEN environment variable is not set")
    }

    bot, err := tgbotapi.NewBotAPI(token)
    if err != nil {
        log.Fatalf("failed to create bot: %v", err)
    }
    bot.Debug = false
    log.Printf("Authorized on account %s", bot.Self.UserName)

    u := tgbotapi.NewUpdate(0)
    u.Timeout = 60

    updates := bot.GetUpdatesChan(u)

    for update := range updates {
        go handleUpdate(bot, update)
    }
}
