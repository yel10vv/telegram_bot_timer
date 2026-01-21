package main

import (
	"log"
	"os"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/joho/godotenv"
)

func init() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("No .env file found")
	}
}

func main() {
	/*telegram_token := os.Getenv("TELEGRAM_APITOKEN")
	if telegram_token == "" {
		log.Fatal("No token")
	}*/
	telegram_token, exist := os.LookupEnv("TELEGRAM_APITOKEN")
	if !exist {
		log.Fatal("No token")
	}
	bot, err := tgbotapi.NewBotAPI(telegram_token)
	if err != nil {
		log.Fatal(err)
	}

	infoLog := log.New(os.Stdout, "INFO\t", log.Ldate|log.Ltime)
	errorLog := log.New(os.Stderr, "ERROR\t", log.Ldate|log.Ltime|log.Lshortfile)
	app := &application{
		users:    make(map[int64]*user_data),
		Bot:      bot,
		infoLog:  infoLog,
		errorLog: errorLog,
	}

	//bot.Debug = true
	updateConfig := tgbotapi.NewUpdate(0)
	updateConfig.Timeout = 30
	updates := bot.GetUpdatesChan(updateConfig)
	for update := range updates {
		if update.Message != nil {
			app.infoLog.Printf("[%d] [%s] %s", update.Message.From.ID, update.Message.From.UserName, update.Message.Text)
			app.HeandlerMessage(update.Message)

		} else if update.CallbackQuery != nil {
			app.infoLog.Printf("[%s] [%s] %s", update.CallbackQuery.ID, update.CallbackQuery.From.UserName, update.CallbackQuery.Data)
			app.HeandlerButton(update.CallbackQuery)
		}
	}
}
