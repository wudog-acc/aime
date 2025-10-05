package biz

import (
	userV1 "aime/api/user/v1"
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type User struct {
	ID        string
	Username  string
	Email     string
	Phone     string
	Avatar    string
	Password  string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (u *User) ToProto() *userV1.User {
	return &userV1.User{
		Id:        u.ID,
		Username:  u.Username,
		Email:     u.Email,
		Phone:     u.Phone,
		Avatar:    u.Avatar,
		CreatedAt: timestamppb.New(u.CreatedAt),
		UpdatedAt: timestamppb.New(u.UpdatedAt),
	}
}

type RegisterParams struct {
	Username string
	Email    string
	Password string
	Phone    string
}

type UpdateUserParams struct {
	Username string
	Email    string
	Phone    string
	Avatar   string
}

type UserRepo interface {
	CreateUser(ctx context.Context, user *User) error
	GetUserByID(ctx context.Context, id string) (*User, error)
	GetUserByUsername(ctx context.Context, username string) (*User, error)
	GetUserByEmail(ctx context.Context, email string) (*User, error)
	GetUserByPhone(ctx context.Context, phone string) (*User, error)
	UpdateUser(ctx context.Context, user *User) error
}

type UserUsecase struct {
	repo UserRepo
}

func NewUserUsecase(repo UserRepo) *UserUsecase {
	return &UserUsecase{repo: repo}
}

func (uc *UserUsecase) Register(ctx context.Context, params *RegisterParams) (*User, string, error) {
	// 检查用户名是否已存在
	if _, err := uc.repo.GetUserByUsername(ctx, params.Username); err == nil {
		return nil, "", errors.New("用户名已存在")
	}

	// 检查邮箱是否已存在
	if _, err := uc.repo.GetUserByEmail(ctx, params.Email); err == nil {
		return nil, "", errors.New("邮箱已存在")
	}

	// 密码加密
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(params.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, "", err
	}

	user := &User{
		ID:        uuid.New().String(),
		Username:  params.Username,
		Email:     params.Email,
		Phone:     params.Phone,
		Password:  string(hashedPassword),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := uc.repo.CreateUser(ctx, user); err != nil {
		return nil, "", err
	}
	// 生成访问令牌（这里简化处理，实际应该使用JWT等）
	token := generateAccessToken(user.ID)
	return user, token, nil
}

func (uc *UserUsecase) Login(ctx context.Context, login, password string) (*User, string, string, error) {
	var user *User
	var err error
	// 根据登录标识查找用户
	if strings.Contains(login, "@") {
		user, err = uc.repo.GetUserByEmail(ctx, login)
	} else if isPhoneNumber(login) {
		user, err = uc.repo.GetUserByPhone(ctx, login)
	} else {
		user, err = uc.repo.GetUserByUsername(ctx, login)
	}

	if err != nil {
		return nil, "", "", errors.New("用户不存在")
	}

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, "", "", errors.New("密码错误")
	}

	// 生成令牌
	accessToken := generateAccessToken(user.ID)
	refreshToken := generateRefreshToken(user.ID)

	return user, accessToken, refreshToken, nil
}

func (uc *UserUsecase) GetUser(ctx context.Context, id string) (*User, error) {
	return uc.repo.GetUserByID(ctx, id)
}

func (uc *UserUsecase) UpdateUser(ctx context.Context, id string, params *UpdateUserParams) (*User, error) {
	user, err := uc.repo.GetUserByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// 更新字段
	if params.Username != "" {
		// 检查用户名是否已被其他用户使用
		if existingUser, err := uc.repo.GetUserByUsername(ctx, params.Username); err == nil && existingUser.ID != id {
			return nil, errors.New("用户名已存在")
		}
		user.Username = params.Username
	}

	if params.Email != "" {
		// 检查邮箱是否已被其他用户使用
		if existingUser, err := uc.repo.GetUserByEmail(ctx, params.Email); err == nil && existingUser.ID != id {
			return nil, errors.New("邮箱已存在")
		}
		user.Email = params.Email
	}

	if params.Phone != "" {
		user.Phone = params.Phone
	}

	if params.Avatar != "" {
		user.Avatar = params.Avatar
	}

	user.UpdatedAt = time.Now()

	if err := uc.repo.UpdateUser(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

// 辅助函数
func generateAccessToken(userID string) string {
	// 实际应该使用JWT生成
	return "access_token_" + userID
}

func generateRefreshToken(userID string) string {
	// 实际应该使用JWT生成
	return "refresh_token_" + userID
}

func isPhoneNumber(s string) bool {
	// 简单的手机号验证
	return len(s) == 11 && strings.HasPrefix(s, "1")
}
