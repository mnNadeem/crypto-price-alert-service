package model

import "time"

type Condition string

const (
	ConditionAbove Condition = "above"
	ConditionBelow Condition = "below"
)

type Alert struct {
	ID          uint       `gorm:"primaryKey" json:"id"`
	Email       string     `gorm:"not null" json:"email"`
	Coin        string     `gorm:"not null" json:"coin"`
	TargetPrice float64    `gorm:"not null" json:"target_price"`
	Condition   Condition  `gorm:"not null" json:"condition"`
	IsTriggered bool       `gorm:"not null;default:false" json:"is_triggered"`
	CreatedAt   time.Time  `json:"created_at"`
	TriggeredAt *time.Time `json:"triggered_at,omitempty"`
}

type Coin struct {
	ID     string `json:"id"`
	Symbol string `json:"symbol"`
}

type AlertStats struct {
	TotalAlerts     int64 `json:"total_alerts"`
	TriggeredAlerts int64 `json:"triggered_alerts"`
	ActiveAlerts    int64 `json:"active_alerts"`
}
