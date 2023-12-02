package repository

import (
	"context"
	"errors"
	"time"

	"github.com/dev/price-tracker/internal/model"
	"gorm.io/gorm"
)

var ErrAlertNotFound = errors.New("alert not found")

type AlertRepository struct {
	db *gorm.DB
}

func NewAlertRepository(db *gorm.DB) *AlertRepository {
	return &AlertRepository{db: db}
}

func (r *AlertRepository) Create(ctx context.Context, alert *model.Alert) error {
	return r.db.WithContext(ctx).Create(alert).Error
}

func (r *AlertRepository) List(ctx context.Context) ([]model.Alert, error) {
	var alerts []model.Alert
	err := r.db.WithContext(ctx).Order("id ASC").Find(&alerts).Error
	return alerts, err
}

func (r *AlertRepository) Delete(ctx context.Context, id uint) error {
	result := r.db.WithContext(ctx).Delete(&model.Alert{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrAlertNotFound
	}
	return nil
}

func (r *AlertRepository) ListActive(ctx context.Context) ([]model.Alert, error) {
	var alerts []model.Alert
	err := r.db.WithContext(ctx).Where("is_triggered = ?", false).Find(&alerts).Error
	return alerts, err
}

func (r *AlertRepository) MarkTriggered(ctx context.Context, id uint, triggeredAt time.Time) error {
	result := r.db.WithContext(ctx).Model(&model.Alert{}).
		Where("id = ? AND is_triggered = ?", id, false).
		Updates(map[string]interface{}{
			"is_triggered": true,
			"triggered_at": triggeredAt,
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrAlertNotFound
	}
	return nil
}

func (r *AlertRepository) Stats(ctx context.Context) (model.AlertStats, error) {
	var stats model.AlertStats

	if err := r.db.WithContext(ctx).Model(&model.Alert{}).Count(&stats.TotalAlerts).Error; err != nil {
		return stats, err
	}
	if err := r.db.WithContext(ctx).Model(&model.Alert{}).Where("is_triggered = ?", true).Count(&stats.TriggeredAlerts).Error; err != nil {
		return stats, err
	}
	stats.ActiveAlerts = stats.TotalAlerts - stats.TriggeredAlerts
	return stats, nil
}
