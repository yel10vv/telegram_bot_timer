package main

import (
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (app *application) send(msg tgbotapi.MessageConfig) (int, string) {
	m, err := app.Bot.Send(msg)
	if err != nil {
		app.errorLog.Fatal(err)
		return 1, ""
	}
	return m.MessageID, m.Text
}

func (app *application) edit_send(msg tgbotapi.EditMessageTextConfig) error {
	_, err := app.Bot.Send(msg)
	if err != nil {
		return err
	}
	return nil
}

func (app *application) NoTimer(id int64) {
	msg := tgbotapi.NewMessage(id, "")
	msg.Text = "Не задано время таймеру"
	app.send(msg)
}

func (app *application) NoCommand(id int64) {
	msg := tgbotapi.NewMessage(id, "")
	msg.Text = "Нет такой команды или введены некорретные данные"
	app.send(msg)
}

func (app *application) SendMessage(id int64, text string) {
	if app.users[id].Message_id == -1 {
		msg := tgbotapi.NewMessage(id, text)
		app.users[id].Message_id, app.users[id].Text = app.send(msg)
		return
	} /*else if app.user.Text != text {

		if err == nil {
			app.user.Text = text
		} else if t := err.Error(); t == "Bad Request: message to edit not found" {
			msg := tgbotapi.NewMessage(id, text)
			app.user.Message_id, app.user.Text = app.send(msg)
		} else {
			app.errorLog.Fatal(err)
		}
	}*/
	msg := tgbotapi.NewEditMessageText(id, app.users[id].Message_id, text)
	app.edit_send(msg)
}

func (app *application) SetUser(id int64) {
	if _, ok := app.users[id]; !ok {
		app.users[id] = &user_data{Timer: nil, Message_id: -1}
	}
}
