package fixtures

import (
	"fmt"
	"time"

	"github.com/reinp/event-platform/backend/internal/models"
	"github.com/reinp/event-platform/backend/internal/models/enum"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Load creates missing fixture records atomically. Existing users and passwords
// are preserved when the command is repeated.
func Load(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		return loadUsers(tx)
	})
}

func loadUsers(tx *gorm.DB) error {
	hash, err := bcrypt.GenerateFromPassword([]byte("tesxt1234!"), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	user := models.User{
		Email: "test@example.com", Username: "testuser",
		PasswordHash: string(hash), VerifiedAt: &now,
		FirstName: "Test", LastName: "User", ProfileCompleted: true,
	}
	result := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&user)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		if err := tx.Where("email = ? AND username = ?", user.Email, user.Username).First(&user).Error; err != nil {
			return fmt.Errorf("fixture user conflicts with an existing account: %w", err)
		}
	}
	role := models.UserRole{UserID: user.ID, Role: enum.UserRoleDefault}
	return tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&role).Error
}
