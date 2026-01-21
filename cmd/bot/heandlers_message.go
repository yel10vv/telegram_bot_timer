package main

import (
	"Telegram_bot_timer/cmd/my_timer"
	"strconv"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (app *application) HeandlerMessage(msg *tgbotapi.Message) {
	if msg.IsCommand() {
		switch msg.Command() {
		case "help":
			app.Help(msg.Chat.ID)
		case "start":
			app.Help(msg.Chat.ID)
		/*case "begin":
			app.Rebegin(msg.Chat.ID)
		case "end":
			app.Stop(msg.Chat.ID)
		case "pause":
			app.Pause(msg.Chat.ID)
		case "time":
			app.Get(msg.Chat.ID)
		case "test":
			app.test(msg.Chat.ID)*/
		default:
			app.Valid(msg)
		}
	}
}

func (app *application) Get(id int64) string {
	app.SetUser(id)
	if app.users[id].Timer == nil {
		return "Таймер выключен"
	}

	tmp := app.users[id].Timer.Seconds
	result := "Осталось:"

	if tmp >= 3600 {
		h := strconv.Itoa(tmp / 3600)
		result += " " + h + " " + hours(tmp)
		tmp = tmp % 3600
	}
	if tmp >= 60 {
		h := strconv.Itoa(tmp / 60)
		result += " " + h + " " + minutes(tmp)
		tmp = tmp % 60
	}
	h := strconv.Itoa(tmp)
	result += " " + h + " " + seconds(tmp)
	return result
}

func (app *application) Pause(id int64) {
	app.SetUser(id)
	if app.users[id].Timer == nil || !app.users[id].Timer.Active {
		return
	}
	app.users[id].Timer.Pause()
	app.SendMessage(id, "Таймер на паузе")

}

func (app *application) Stop(id int64) {
	app.SetUser(id)
	if app.users[id].Timer == nil {
		return
	}
	app.users[id].Timer.Stop()
	app.users[id].Timer = nil
	app.SendMessage(id, "Таймер выключен")
}

func (app *application) Begin(id int64, number int) {
	app.SetUser(id)
	if app.users[id].Timer != nil {
		app.users[id].Timer.Drop()
	}
	app.users[id].Timer = &my_timer.My_timer{}
	app.users[id].Message_id = -1
	app.users[id].Timer.Start(number)
	app.start_inline_keyboard(id)
	app.timer_stop_message(id)
}

func (app *application) Help(id int64) {
	msg := tgbotapi.NewMessage(id, "")
	msg.Text = `Бот выполняет роль онлайн таймера внутри telegram.
Бот распознаёт следующий набор команд:
/help - помощник, рассказывает, что может бот
/hh mm ss - запустить таймер с указанным временем.`
	app.send(msg)
}

func (app *application) start_inline_keyboard(id int64) {
	tmp := strings.Replace(app.Get(id), "Осталось:", " ", -1)
	msg := tgbotapi.NewMessage(id, "Таймер запущен на"+tmp)
	msg.ReplyMarkup = numericKeyboard
	app.send(msg)
}

func (app *application) Rebegin(id int64) {
	app.SetUser(id)
	if app.users[id].Timer == nil || app.users[id].Timer.Active {
		return
	}
	app.users[id].Timer.Contin()
	app.SendMessage(id, "Таймер возобновлен")
}

func (app *application) Valid(message *tgbotapi.Message) {
	text := message.Text[1:]
	text = strings.Trim(text, " ")
	values := strings.Split(text, " ")
	result := 0
	for i, elem := range values {
		number, err := strconv.Atoi(elem)
		if err != nil || i > 2 || number < 0 {
			app.NoCommand(message.Chat.ID)
			return
		}
		result = result*60 + number
	}
	if result > 24*3600 {
		msg := tgbotapi.NewMessage(message.Chat.ID, "")
		msg.Text = "Более 24 часов нельзя"
		app.send(msg)
		return
	}
	app.Begin(message.Chat.ID, result)
}
