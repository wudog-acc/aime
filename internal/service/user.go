package service

import (
	userV1 "aime/api/user/v1"
	"aime/internal/biz"
	"context"
	"errors"
)

type UserService struct {
	userV1.UnimplementedUserServiceServer
	uc *biz.UserUsecase
}

func NewUserService(uc *biz.UserUsecase) *UserService {
	return &UserService{uc: uc}
}

// Register 用户注册
func (s *UserService) Register(ctx context.Context, req *userV1.RegisterRequest) (*userV1.RegisterResponse, error) {
	user, token, err := s.uc.Register(ctx, &biz.RegisterParams{
		Username: req.Username,
		Email:    req.Email,
		Password: req.Password,
		Phone:    req.Phone,
	})
	if err != nil {
		return nil, err
	}
	println(111)
	return &userV1.RegisterResponse{
		User:        user.ToProto(),
		AccessToken: token,
	}, nil
}

// Login 用户登录
func (s *UserService) Login(ctx context.Context, req *userV1.LoginRequest) (*userV1.LoginResponse, error) {
	user, accessToken, refreshToken, err := s.uc.Login(ctx, req.Login, req.Password)
	if err != nil {
		return nil, err
	}

	return &userV1.LoginResponse{
		User:         user.ToProto(),
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

// GetUser 查询用户信息
func (s *UserService) GetUser(ctx context.Context, req *userV1.GetUserRequest) (*userV1.GetUserResponse, error) {
	user, err := s.uc.GetUser(ctx, req.UserId)
	if err != nil {
		return nil, err
	}

	return &userV1.GetUserResponse{
		User: user.ToProto(),
	}, nil
}

// GetCurrentUser 获取当前用户信息
func (s *UserService) GetCurrentUser(ctx context.Context, req *userV1.GetCurrentUserRequest) (*userV1.GetCurrentUserResponse, error) {
	// 从context中获取用户ID（需要中间件设置）
	userID, ok := ctx.Value("user_id").(string)
	if !ok || userID == "" {
		return nil, errors.New("未授权访问")
	}

	user, err := s.uc.GetUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	return &userV1.GetCurrentUserResponse{
		User: user.ToProto(),
	}, nil
}

// UpdateUser 更新用户信息
func (s *UserService) UpdateUser(ctx context.Context, req *userV1.UpdateUserRequest) (*userV1.UpdateUserResponse, error) {
	// 从context中获取用户ID
	userID, ok := ctx.Value("user_id").(string)
	if !ok || userID == "" {
		return nil, errors.New("未授权访问")
	}

	user, err := s.uc.UpdateUser(ctx, userID, &biz.UpdateUserParams{
		Username: req.Username,
		Email:    req.Email,
		Phone:    req.Phone,
		Avatar:   req.Avatar,
	})
	if err != nil {
		return nil, err
	}

	return &userV1.UpdateUserResponse{
		User: user.ToProto(),
	}, nil
}
