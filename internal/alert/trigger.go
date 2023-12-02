package alert

import (
	"github.com/dev/price-tracker/internal/model"
)

// ShouldTrigger reports whether an alert's condition is met at the given price.
func ShouldTrigger(alert model.Alert, currentPrice float64) bool {
	switch alert.Condition {
	case model.ConditionAbove:
		return currentPrice > alert.TargetPrice
	case model.ConditionBelow:
		return currentPrice < alert.TargetPrice
	default:
		return false
	}
}
