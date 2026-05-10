package service

import (
	"auth-service/internal/domain/models"
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/gojuno/minimock"
	"github.com/google/uuid"
)

type ProfileServiceFake struct{}

func (f *ProfileServiceFake) ValidateUser(ctx context.Context, email, password string) (*models.Claims, error) {
	if strings.Contains(email, "test") && strings.Contains(password, "test") {
		return &models.Claims{UserID: uuid.NewString(), Email: email}, nil
	}
	return nil, errors.New("User not valid")
}

func TestNewAuthService(t *testing.T) {
	type args struct {
		repo AuthRepository
		p    ProfileService
		jwt  TokenManager
	}
	tests := []struct {
		name string
		args args
		want *AuthService
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NewAuthService(tt.args.repo, tt.args.p, tt.args.jwt); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("NewAuthService() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAuthService_Login(t *testing.T) {
	t.Parallel()

	mc := minimock.NewController(t)
	ctx := context.Background()

	type fields struct {
		repo AuthRepository
		p    ProfileService
		jwt  TokenManager
	}
	type args struct {
		ctx   context.Context
		creds models.Credentials
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		want    *models.AccessToken
		want1   *models.RefreshToken
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &AuthService{
				repo: tt.fields.repo,
				p:    tt.fields.p,
				jwt:  tt.fields.jwt,
			}
			got, got1, err := s.Login(tt.args.ctx, tt.args.creds)
			if (err != nil) != tt.wantErr {
				t.Errorf("AuthService.Login() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("AuthService.Login() got = %v, want %v", got, tt.want)
			}
			if !reflect.DeepEqual(got1, tt.want1) {
				t.Errorf("AuthService.Login() got1 = %v, want %v", got1, tt.want1)
			}
		})
	}
}

func TestAuthService_Logout(t *testing.T) {
	type fields struct {
		repo AuthRepository
		p    ProfileService
		jwt  TokenManager
	}
	type args struct {
		ctx          context.Context
		refreshToken string
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &AuthService{
				repo: tt.fields.repo,
				p:    tt.fields.p,
				jwt:  tt.fields.jwt,
			}
			if err := s.Logout(tt.args.ctx, tt.args.refreshToken); (err != nil) != tt.wantErr {
				t.Errorf("AuthService.Logout() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestAuthService_Refresh(t *testing.T) {
	type fields struct {
		repo AuthRepository
		p    ProfileService
		jwt  TokenManager
	}
	type args struct {
		ctx          context.Context
		refreshToken string
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		want    *models.AccessToken
		want1   *models.RefreshToken
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &AuthService{
				repo: tt.fields.repo,
				p:    tt.fields.p,
				jwt:  tt.fields.jwt,
			}
			got, got1, err := s.Refresh(tt.args.ctx, tt.args.refreshToken)
			if (err != nil) != tt.wantErr {
				t.Errorf("AuthService.Refresh() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("AuthService.Refresh() got = %v, want %v", got, tt.want)
			}
			if !reflect.DeepEqual(got1, tt.want1) {
				t.Errorf("AuthService.Refresh() got1 = %v, want %v", got1, tt.want1)
			}
		})
	}
}

func TestAuthService_Validate(t *testing.T) {
	type fields struct {
		repo AuthRepository
		p    ProfileService
		jwt  TokenManager
	}
	type args struct {
		ctx         context.Context
		accessToken string
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		want    *models.Claims
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &AuthService{
				repo: tt.fields.repo,
				p:    tt.fields.p,
				jwt:  tt.fields.jwt,
			}
			got, err := s.Validate(tt.args.ctx, tt.args.accessToken)
			if (err != nil) != tt.wantErr {
				t.Errorf("AuthService.Validate() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("AuthService.Validate() = %v, want %v", got, tt.want)
			}
		})
	}
}
