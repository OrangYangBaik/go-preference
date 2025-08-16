package adapters

import (
	"fmt"
	"io"
	"net/http"
)

type TelegramAdapter interface {
	IsValidChatBot(chatID string, botToken string) (bool, error)
}

type telegramAdapter struct{}

func NewTelegramAdapter() TelegramAdapter {
	return &telegramAdapter{}
}

func (t *telegramAdapter) IsValidChatBot(chatID string, botToken string) (bool, error) {
	url := fmt.Sprintf("https://api.telegram.org/bot%s/getChat?chat_id=%s", botToken, chatID)
	resp, err := http.Get(url)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode == 200 {
		return true, nil
	}
	return false, fmt.Errorf("invalid chatID or botToken: %s", string(body))
}
