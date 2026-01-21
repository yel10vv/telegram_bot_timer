package main

import (
	"Telegram_bot_timer/cmd/my_timer"
	"log"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type application struct {	
	Bot      *tgbotapi.BotAPI
	errorLog *log.Logger
	infoLog  *log.Logger
	users    map[int64]*user_data
}

type user_data struct {
	Timer      *my_timer.My_timer
	Message_id int
	Text       string
}

func hours(sec int) string {
	h := sec / 3600
	if h%10 == 1 && h/10 != 1 {
		return "час"
	} else if h%10 >= 2 && h%10 <= 4 && h/10 != 1 {
		return "часа"
	}
	return "часов"
}

func minutes(sec int) string {
	h := sec / 60
	if h%10 == 1 && h/10 != 1 {
		return "минута"
	} else if h%10 >= 2 && h%10 <= 4 && h/10 != 1 {
		return "минуты"
	}
	return "минут"
}

func seconds(sec int) string {
	h := sec
	if h%10 == 1 && h/10 != 1 {
		return "секунда"
	} else if h%10 >= 2 && h%10 <= 4 && h/10 != 1 {
		return "секунды"
	}
	return "секунд"
}

func (app *application) timer_stop_message(id int64) {
	go func() {
		select {
		case <-app.users[id].Timer.Stoped_chan_timer:
			app.SendMessage(id, "Время закончилось!!")
			app.users[id].Timer = nil
			return
		case <-app.users[id].Timer.End_chan_timer:
			return
		}
	}()

}
