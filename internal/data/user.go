package data

import (
	"aime/internal/biz"
	"context"

	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	ID       string `gorm:"primaryKey;size:36"`
	Username string `gorm:"uniqueIndex;size:50;not null"`
	Email    string `gorm:"uniqueIndex;size:100;not null"`
	Phone    string `gorm:"size:20"`
	Avatar   string `gorm:"size:255"`
	Password string `gorm:"size:255;not null"`
}

func (User) TableName() string {
	return "users"
}

type userRepo struct {
	data *Data
}

func NewUserRepo(data *Data) biz.UserRepo {
	return &userRepo{data: data}
}

func (r *userRepo) CreateUser(ctx context.Context, user *biz.User) error {
	dbUser := toDBUser(user)
	return r.data.db.WithContext(ctx).Create(dbUser).Error
}

func (r *userRepo) GetUserByID(ctx context.Context, id string) (*biz.User, error) {
	var dbUser User
	if err := r.data.db.WithContext(ctx).Where("id = ?", id).First(&dbUser).Error; err != nil {
		return nil, err
	}
	return toBizUser(&dbUser), nil
}

func (r *userRepo) GetUserByUsername(ctx context.Context, username string) (*biz.User, error) {
	var dbUser User
	if err := r.data.db.WithContext(ctx).Where("username = ?", username).First(&dbUser).Error; err != nil {
		return nil, err
	}
	return toBizUser(&dbUser), nil
}

func (r *userRepo) GetUserByEmail(ctx context.Context, email string) (*biz.User, error) {
	var dbUser User
	if err := r.data.db.WithContext(ctx).Where("email = ?", email).First(&dbUser).Error; err != nil {
		return nil, err
	}
	return toBizUser(&dbUser), nil
}

func (r *userRepo) GetUserByPhone(ctx context.Context, phone string) (*biz.User, error) {
	var dbUser User
	if err := r.data.db.WithContext(ctx).Where("phone = ?", phone).First(&dbUser).Error; err != nil {
		return nil, err
	}
	return toBizUser(&dbUser), nil
}

func (r *userRepo) UpdateUser(ctx context.Context, user *biz.User) error {
	dbUser := toDBUser(user)
	return r.data.db.WithContext(ctx).Model(&User{}).Where("id = ?", user.ID).Updates(dbUser).Error
}

// 数据转换函数
func toDBUser(bizUser *biz.User) *User {
	return &User{
		ID:       bizUser.ID,
		Username: bizUser.Username,
		Email:    bizUser.Email,
		Phone:    bizUser.Phone,
		Avatar:   bizUser.Avatar,
		Password: bizUser.Password,
	}
}

func toBizUser(dbUser *User) *biz.User {
	return &biz.User{
		ID:        dbUser.ID,
		Username:  dbUser.Username,
		Email:     dbUser.Email,
		Phone:     dbUser.Phone,
		Avatar:    dbUser.Avatar,
		Password:  dbUser.Password,
		CreatedAt: dbUser.CreatedAt,
		UpdatedAt: dbUser.UpdatedAt,
	}
}
