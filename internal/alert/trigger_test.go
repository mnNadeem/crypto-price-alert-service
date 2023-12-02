package alert_test

import (
	"testing"

	alertlogic "github.com/dev/price-tracker/internal/alert"
	"github.com/dev/price-tracker/internal/model"
	"github.com/stretchr/testify/assert"
)

func TestShouldTrigger_Above(t *testing.T) {
	alert := model.Alert{
		Coin:        "bitcoin",
		TargetPrice: 120000,
		Condition:   model.ConditionAbove,
	}

	assert.True(t, alertlogic.ShouldTrigger(alert, 121000))
	assert.False(t, alertlogic.ShouldTrigger(alert, 120000))
	assert.False(t, alertlogic.ShouldTrigger(alert, 119000))
}

func TestShouldTrigger_Below(t *testing.T) {
	alert := model.Alert{
		Coin:        "ethereum",
		TargetPrice: 3000,
		Condition:   model.ConditionBelow,
	}

	assert.True(t, alertlogic.ShouldTrigger(alert, 2900))
	assert.False(t, alertlogic.ShouldTrigger(alert, 3000))
	assert.False(t, alertlogic.ShouldTrigger(alert, 3100))
}

func TestShouldTrigger_InvalidCondition(t *testing.T) {
	alert := model.Alert{
		TargetPrice: 100,
		Condition:   model.Condition("invalid"),
	}

	assert.False(t, alertlogic.ShouldTrigger(alert, 200))
}
