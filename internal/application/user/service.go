package user

import (
	"context"

	"go-start-layout-ddd/internal/domain/user/service"
)

type AppService struct {
	userService *service.UserService
}

func NewAppService(svc *service.UserService) *AppService {
	return &AppService{userService: svc}
}

func (s *AppService) CreateUser(ctx context.Context, req *CreateUserRequest) (*CreateUserResponse, error) {
	result, err := s.userService.Create(ctx, req.ToEntity(), req.Password)
	if err != nil {
		return nil, err
	}
	return newUserResponse(result), nil
}
