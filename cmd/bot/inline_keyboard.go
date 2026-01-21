package main

import tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

var numericKeyboard = tgbotapi.NewInlineKeyboardMarkup(
	tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("⏳", "get"),
	),
	tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("▶", "start"),
		tgbotapi.NewInlineKeyboardButtonData("⏸", "pause"),
		tgbotapi.NewInlineKeyboardButtonData("⏹", "stop"),
	),
)
