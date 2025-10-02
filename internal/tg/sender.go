package tg

import (
	"fmt"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Sender struct {
	bot       *tgbotapi.BotAPI
	channelID string
}

func NewSender(token, channelID string) (*Sender, error) {
	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return nil, fmt.Errorf("tg bot init: %w", err)
	}
	return &Sender{
		bot:       bot,
		channelID: channelID,
	}, nil
}

func (s *Sender) SendPost(title, url, logo string) error {
	caption := fmt.Sprintf("Новая статья:\n%s\n\n%s", title, url)
	if logo != "" {
		msg := tgbotapi.NewPhotoToChannel(s.channelID, tgbotapi.FileURL(logo))
		msg.Caption = caption
		_, err := s.bot.Send(msg)
		return err
	}

	m := tgbotapi.NewMessageToChannel(s.channelID, caption)
	_, err := s.bot.Send(m)
	return err
}
