package repository

import (
	"context"
	"time"

	"dev.kaesebrot.eu/go/timesheet/internal/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Repository struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Repository {
	return new(Repository{db: db})
}

func (r *Repository) CreateUser(ctx context.Context, user *model.User) error {
	return r.db.WithContext(ctx).Create(user).Error
}

func (r *Repository) GetUserByID(ctx context.Context, id uuid.UUID) (*model.User, error) {
	var user model.User
	err := r.db.WithContext(ctx).Preload("TimesheetEntries").First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *Repository) ListUsers(ctx context.Context) ([]model.User, error) {
	var users []model.User
	err := r.db.WithContext(ctx).Find(&users).Error
	return users, err
}

func (r *Repository) UpdateUser(ctx context.Context, user *model.User) error {
	return r.db.WithContext(ctx).Model(&user).Select("*").Omit("TimesheetEntries").Updates(user).Error
}

func (r *Repository) DeleteUser(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&model.User{}, id).Error
}

func (r *Repository) CreateTimesheetEntry(ctx context.Context, entry *model.TimesheetEntry) error {
	return r.db.WithContext(ctx).Create(entry).Error
}

func (r *Repository) GetTimesheetEntryByID(ctx context.Context, id uuid.UUID) (*model.TimesheetEntry, error) {
	var entry model.TimesheetEntry
	err := r.db.WithContext(ctx).First(&entry, id).Error
	if err != nil {
		return nil, err
	}
	return &entry, nil
}

func (r *Repository) CountTimesheetEntriesByUserID(ctx context.Context, userID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.TimesheetEntry{}).Where("user_id = ?", userID).Count(&count).Error
	return count, err
}

func (r *Repository) GetTimesheetEntriesByUserID(ctx context.Context, userID uuid.UUID) ([]*model.TimesheetEntry, error) {
	var entries []*model.TimesheetEntry
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Order("start DESC").Find(&entries).Error
	return entries, err
}

func (r *Repository) GetTimesheetEntryIDsByUserID(ctx context.Context, userID uuid.UUID) []uuid.UUID {
	var ids []uuid.UUID
	r.db.Model(&model.TimesheetEntry{}).WithContext(ctx).Where("user_id = ?", userID).Pluck("ID", &ids)
	return ids
}

func (r *Repository) GetFirstTimesheetEntryByUserID(ctx context.Context, userID uuid.UUID) (model.TimesheetEntry, error) {
	var entry model.TimesheetEntry
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Order("start ASC").First(&entry).Error
	return entry, err
}

func (r *Repository) GetLastTimesheetEntryByUserID(ctx context.Context, userID uuid.UUID) (model.TimesheetEntry, error) {
	var entry model.TimesheetEntry
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Order("start DESC").First(&entry).Error
	return entry, err
}

func (r *Repository) GetTimesheetEntriesByUserIDInRange(ctx context.Context, userID uuid.UUID, startInclusive, endExclusive time.Time) ([]*model.TimesheetEntry, error) {
	return r.GetTimesheetEntriesByUserIDInRangeInOrder(ctx, userID, startInclusive, endExclusive, true)
}

func (r *Repository) GetTimesheetEntriesByUserIDInRangeInOrder(ctx context.Context, userID uuid.UUID, startInclusive, endExclusive time.Time, orderDescending bool) ([]*model.TimesheetEntry, error) {
	var entries []*model.TimesheetEntry
	endExclusive = endExclusive.AddDate(0, 0, 1)
	err := r.db.WithContext(ctx).Where("user_id = ? AND start >= ? AND start < ?", userID, startInclusive, endExclusive).Order(clause.OrderByColumn{Column: clause.Column{Name: "start"}, Desc: orderDescending}).Find(&entries).Error
	return entries, err
}

func (r *Repository) UpdateTimesheetEntry(ctx context.Context, entry *model.TimesheetEntry) error {
	return r.db.WithContext(ctx).Save(entry).Error
}

func (r *Repository) DeleteTimesheetEntries(ctx context.Context, ids []uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&model.TimesheetEntry{}, ids).Error
}
