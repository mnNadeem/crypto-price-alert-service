package validator_test

import (
	"testing"

	"github.com/dev/price-tracker/internal/model"
	"github.com/dev/price-tracker/internal/validator"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateCreateAlert_Success(t *testing.T) {
	err := validator.ValidateCreateAlert(validator.CreateAlertInput{
		Email:       "user@example.com",
		Coin:        "bitcoin",
		TargetPrice: 120000,
		Condition:   "above",
	})
	assert.NoError(t, err)
}

func TestValidateCreateAlert_InvalidEmail(t *testing.T) {
	err := validator.ValidateCreateAlert(validator.CreateAlertInput{
		Email:       "not-an-email",
		Coin:        "bitcoin",
		TargetPrice: 1,
		Condition:   "above",
	})
	assert.ErrorIs(t, err, validator.ErrInvalidEmail)
}

func TestValidateCreateAlert_InvalidCoin(t *testing.T) {
	err := validator.ValidateCreateAlert(validator.CreateAlertInput{
		Email:       "user@example.com",
		Coin:        "dogecoin",
		TargetPrice: 1,
		Condition:   "above",
	})
	assert.ErrorIs(t, err, validator.ErrInvalidCoin)
}

func TestValidateCreateAlert_InvalidPrice(t *testing.T) {
	err := validator.ValidateCreateAlert(validator.CreateAlertInput{
		Email:       "user@example.com",
		Coin:        "bitcoin",
		TargetPrice: 0,
		Condition:   "above",
	})
	assert.ErrorIs(t, err, validator.ErrInvalidPrice)
}

func TestValidateCreateAlert_InvalidCondition(t *testing.T) {
	err := validator.ValidateCreateAlert(validator.CreateAlertInput{
		Email:       "user@example.com",
		Coin:        "bitcoin",
		TargetPrice: 1,
		Condition:   "equal",
	})
	assert.ErrorIs(t, err, validator.ErrInvalidCondition)
}

func TestNormalizeCreateAlert(t *testing.T) {
	alert := validator.NormalizeCreateAlert(validator.CreateAlertInput{
		Email:       "  User@Example.COM ",
		Coin:        " BITCOIN ",
		TargetPrice: 50000,
		Condition:   " BELOW ",
	})

	require.Equal(t, "User@Example.COM", alert.Email)
	require.Equal(t, "bitcoin", alert.Coin)
	require.Equal(t, 50000.0, alert.TargetPrice)
	require.Equal(t, model.ConditionBelow, alert.Condition)
}
