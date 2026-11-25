package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/waynesouto/time-entry-api/internal/application/permission"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type UserPermissionRepository struct {
	db *gorm.DB
}

func NewUserPermissionRepository(db *gorm.DB) *UserPermissionRepository {
	return &UserPermissionRepository{db: db}
}

func (r *UserPermissionRepository) Has(ctx context.Context, userID uuid.UUID, p permission.Permission, projectID *uuid.UUID) (bool, error) {
	q := gorm.G[permission.UserPermission](r.db).Where("user_id = ? AND permission = ?", userID, p)

	if projectID != nil {
		q = q.Where("(project_id IS NULL OR project_id = ?)", *projectID)
	} else {
		q = q.Where("project_id IS NULL")
	}

	count, err := q.Count(ctx, "*")
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (r *UserPermissionRepository) Replace(ctx context.Context, userID uuid.UUID, desired []permission.Grant) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var current []permission.UserPermission
		if err := tx.Where("user_id = ?", userID).Find(&current).Error; err != nil {
			return err
		}

		wantMap := make(map[string]permission.Grant, len(desired))
		for _, d := range desired {
			wantMap[d.Key()] = d
		}

		var removeIDs []uuid.UUID
		existingKeys := make(map[string]struct{}, len(current))
		for _, c := range current {
			k := c.Key()
			if _, keep := wantMap[k]; keep {
				existingKeys[k] = struct{}{}
			} else {
				removeIDs = append(removeIDs, c.ID)
			}
		}

		if len(removeIDs) > 0 {
			if err := tx.Where("id IN ?", removeIDs).Delete(&permission.UserPermission{}).Error; err != nil {
				return err
			}
		}

		toAdd := make([]permission.UserPermission, 0, len(wantMap))
		for k, d := range wantMap {
			if _, exists := existingKeys[k]; !exists {
				toAdd = append(toAdd, permission.UserPermission{
					UserID:     userID,
					Permission: d.Permission,
					ProjectID:  d.ProjectID,
				})
			}
		}
		if len(toAdd) == 0 {
			return nil
		}

		return tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&toAdd).Error
	})
}

func (r *UserPermissionRepository) FindByUserID(ctx context.Context, userID uuid.UUID) ([]permission.UserPermission, error) {
	perms, err := gorm.G[permission.UserPermission](r.db).Where("user_id = ?", userID).Find(ctx)
	if err != nil {
		return nil, err
	}

	return perms, err
}
