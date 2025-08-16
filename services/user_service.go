package services

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"go-preference/constants"
	"go-preference/dtos"
	"go-preference/models"
	"go-preference/repositories"
	"go-preference/utils"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/oauth2"
	"gorm.io/gorm"
)

type AuthService interface {
	GetUserInfo(accessToken string) (*dtos.GoogleUserInfo, error)
	ProcessGoogleUser(userInfo *dtos.GoogleUserInfo, token *oauth2.Token) (*models.User, error)
	GenerateJWT(user *models.User) (string, time.Time, error)
}

type authService struct {
	userRepo repositories.UserRepository
}

func NewAuthService(userRepo repositories.UserRepository) AuthService {
	return &authService{
		userRepo: userRepo,
	}
}

func (s *authService) GetUserInfo(accessToken string) (*dtos.GoogleUserInfo, error) {
	userInfoEndpoint := "https://www.googleapis.com/oauth2/v2/userinfo"

	req, err := http.NewRequest("GET", userInfoEndpoint, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+accessToken)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get user info: status %d", resp.StatusCode)
	}

	var userInfo dtos.GoogleUserInfo
	if err := json.NewDecoder(resp.Body).Decode(&userInfo); err != nil {
		return nil, err
	}

	return &userInfo, nil
}

func (s *authService) ProcessGoogleUser(userInfo *dtos.GoogleUserInfo, token *oauth2.Token) (*models.User, error) {
	encryptKey64 := os.Getenv("ENCRYPTION_SECRET_KEY")
	if encryptKey64 == "" {
		return nil, errors.New("ENCRYPTION_SECRET_KEY is not set")
	}

	key, err := base64.StdEncoding.DecodeString(encryptKey64)
	if err != nil {
		return nil, fmt.Errorf("failed to decode encryption key: %w", err)
	}

	accessTokenEncrypt, err := utils.EncryptAccessToken(token.AccessToken, key)
	if err != nil {
		return nil, err
	}

	existingUser, err := s.userRepo.GetByGoogleID(userInfo.ID)
	if err == nil {
		existingUser.Name = userInfo.Name
		existingUser.Email = userInfo.Email
		existingUser.RefreshToken = token.RefreshToken
		existingUser.AccessToken = accessTokenEncrypt
		existingUser.Expiry = token.Expiry
		if err := s.userRepo.Update(existingUser); err != nil {
			return nil, err
		}
		return existingUser, nil
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	newUser := &models.User{
		GoogleID:     userInfo.ID,
		Email:        userInfo.Email,
		Name:         userInfo.Name,
		RefreshToken: token.RefreshToken,
		AccessToken:  accessTokenEncrypt,
		Expiry:       token.Expiry,
	}

	if err := s.userRepo.Create(newUser); err != nil {
		return nil, err
	}

	return newUser, nil
}

func (s *authService) GenerateJWT(user *models.User) (string, time.Time, error) {
	expTime := time.Now().Add(time.Hour * 24)

	claims := dtos.Claims{
		GoogleID: user.GoogleID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expTime),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	JWTSecretKey := []byte(os.Getenv(constants.JWT_SECRET_KEY))
	tokenString, err := token.SignedString(JWTSecretKey)
	if err != nil {
		return "", time.Now(), err
	}

	return tokenString, expTime, nil
}
