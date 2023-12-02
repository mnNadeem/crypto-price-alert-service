package validator

import (
	"errors"
	"net/mail"
	"strings"

	"github.com/dev/price-tracker/internal/coins"
	"github.com/dev/price-tracker/internal/model"
)

var (
	ErrInvalidEmail     = errors.New("invalid email")
	ErrInvalidCoin      = errors.New("invalid coin")
	ErrInvalidPrice     = errors.New("target price must be greater than 0")
	ErrInvalidCondition = errors.New("condition must be above or below")
)

type CreateAlertInput struct {
	Email       string  `json:"email"`
	Coin        string  `json:"coin"`
	TargetPrice float64 `json:"target_price"`
	Condition   string  `json:"condition"`
}

func ValidateCreateAlert(input CreateAlertInput) error {
	email := strings.TrimSpace(input.Email)
	if email == "" {
		return ErrInvalidEmail
	}
	if _, err := mail.ParseAddress(email); err != nil {
		return ErrInvalidEmail
	}

	coin := strings.TrimSpace(strings.ToLower(input.Coin))
	if !coins.IsSupported(coin) {
		return ErrInvalidCoin
	}

	if input.TargetPrice <= 0 {
		return ErrInvalidPrice
	}

	condition := model.Condition(strings.TrimSpace(strings.ToLower(input.Condition)))
	if condition != model.ConditionAbove && condition != model.ConditionBelow {
		return ErrInvalidCondition
	}

	return nil
}

func NormalizeCreateAlert(input CreateAlertInput) model.Alert {
	return model.Alert{
		Email:       strings.TrimSpace(input.Email),
		Coin:        strings.TrimSpace(strings.ToLower(input.Coin)),
		TargetPrice: input.TargetPrice,
		Condition:   model.Condition(strings.TrimSpace(strings.ToLower(input.Condition))),
	}
}
