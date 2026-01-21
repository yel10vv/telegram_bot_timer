package main

import (
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (app *application) HeandlerButton(cq *tgbotapi.CallbackQuery) {
	callbackCfg := tgbotapi.NewCallback(cq.ID, "")
	switch cq.Data {
	case "pause":
		app.Pause(cq.From.ID)
	case "start":
		app.Rebegin(cq.From.ID)
	case "stop":
		app.Stop(cq.From.ID)
	case "get":
		callbackCfg.Text = app.Get(cq.From.ID)
	}

	app.Bot.Send(callbackCfg)

}
