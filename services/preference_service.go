package services

import (
	"fmt"
	"go-preference/adapters"
	"go-preference/dtos"
	"go-preference/models"
	"go-preference/repositories"
	"regexp"
	"strings"
)

type PreferenceService interface {
	GetUserPreferences(googleId string) (dtos.UserPreference, error)
	UpdateUserPreferences(googleId string, preferences models.UserPreference) error
	UpdateUserPreferencesStatus(googleId string, status bool) error
	TestTelegramIntegration(req dtos.TestTelegramIntegration) error
}

type preferenceService struct {
	repository repositories.PreferenceRepository
	adapters   adapters.TelegramAdapter
}

func NewPreferenceService(
	repository repositories.PreferenceRepository,
	adapter adapters.TelegramAdapter,
) PreferenceService {
	return &preferenceService{repository: repository, adapters: adapter}
}

func (s *preferenceService) GetUserPreferences(googleId string) (dtos.UserPreference, error) {
	preferences, err := s.repository.GetUserPreferences(googleId)
	if err != nil {
		return dtos.UserPreference{}, err
	}

	return dtos.UserPreference{
		ServiceEnabled:   preferences.ServiceEnabled,
		TelegramBotToken: preferences.TelegramBotToken,
		TelegramChatID:   preferences.TelegramChatID,
		FilterCriteria:   preferences.FilterCriteria,
	}, nil
}

func (s *preferenceService) UpdateUserPreferences(googleId string, preferences models.UserPreference) error {
	preferences.GoogleID = googleId

	criteria := preferences.FilterCriteria
	cleaned := strings.ReplaceAll(criteria, "\r\n", "\n")

	reDash := regexp.MustCompile(`(?m)^\s*-\s*`)
	cleaned = reDash.ReplaceAllString(cleaned, "")

	cleaned = strings.ReplaceAll(cleaned, "\n", ". ")

	reSpaces := regexp.MustCompile(`\s+`)
	cleaned = reSpaces.ReplaceAllString(cleaned, " ")

	cleaned = strings.TrimSpace(cleaned)

	preferences.FilterCriteria = strings.TrimSpace(cleaned)
	return s.repository.UpdateUserPreferences(preferences)
}

func (s *preferenceService) UpdateUserPreferencesStatus(googleId string, status bool) error {
	preferences, err := s.repository.GetUserPreferences(googleId)
	if err != nil {
		return err
	}
	preferences.ServiceEnabled = status
	return s.repository.UpdateUserPreferences(preferences)
}

func (s *preferenceService) TestTelegramIntegration(req dtos.TestTelegramIntegration) error {
	isValid, err := s.adapters.IsValidChatBot(req.TelegramChatID, req.TelegramBotToken)
	if err != nil {
		return fmt.Errorf("failed to validate telegram bot: %w", err)
	}
	if !isValid {
		return fmt.Errorf("invalid telegram bot token or chat ID")
	}

	return nil
}
