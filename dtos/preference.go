package dtos

type UserPreference struct {
	ServiceEnabled   bool   `json:"service_enabled"`
	TelegramBotToken string `json:"telegram_bot_token"`
	TelegramChatID   string `json:"telegram_chat_id"`
	FilterCriteria   string `json:"filter_criteria"`
}

type TestTelegramIntegration struct {
	TelegramBotToken string `json:"telegram_bot_token"`
	TelegramChatID   string `json:"telegram_chat_id"`
}
