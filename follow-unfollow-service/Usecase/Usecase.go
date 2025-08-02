package Usecase

import (
	database "assigment_3/Database"
	"assigment_3/Entities"
	"time"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)



func CreateUser( user *Entities.User) error {
    // Generate UUID untuk ID user
    user.ID = uuid.New().String()

    // Hash password
    hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
    if err != nil {
        return err
    }
    user.Password = string(hashedPassword)
    user.CreatedAt = time.Now()
    user.UpdatedAt = time.Now()

    // Simpan ke database
	return database.Db.Create(&user).Error
}

func GetUserByEmail(email string) (*Entities.User, error) {
	var user Entities.User
	err := database.Db.Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func UpdateUser(user *Entities.User) error {
    updates := map[string]interface{}{
        "username":   user.Username,
        "fullname":  user.FullName,
        "bio":        user.Bio,
        "avatar":     user.Avatar,
        "updated_at": user.UpdatedAt,
    }

    if err := database.Db.Model(&Entities.User{}).Where("id = ?", user.ID).Updates(updates).Error; err != nil {
        return err
    }
    return nil
}




