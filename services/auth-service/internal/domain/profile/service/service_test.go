package service

import (
	"auth-service/internal/domain/models"
	"context"
	"fmt"
	"reflect"
	"testing"

	"github.com/gojuno/minimock/v3"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	mmock "auth-service/internal/domain/profile/service/mock"
)

func TestNewProfileService(t *testing.T) {
	mc := minimock.NewController(t)
	m := mmock.NewProfileRepositoryMock(mc)
	want := &ProfileService{repo: m}
	if got := NewProfileService(m); !reflect.DeepEqual(got, want) {
		t.Errorf("NewProfileService() = %v, want %v", got, want)
	}
}

func TestProfileService_Register(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	type fields struct {
		repo ProfileRepository
	}
	type args struct {
		ctx      context.Context
		email    string
		password string
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		wantErr bool
	}{
		{
			name: "user already exists",
			fields: fields{repo: func() ProfileRepository {
				mc := minimock.NewController(t)
				m := mmock.NewProfileRepositoryMock(mc)
				m.FindByEmailMock.Return(&models.User{Email: "a@b.com"}, nil)
				return m
			}()},
			args:    args{ctx: ctx, email: "a@b.com", password: "pass"},
			wantErr: true,
		},
		{
			name: "success register",
			fields: fields{repo: func() ProfileRepository {
				mc := minimock.NewController(t)
				m := mmock.NewProfileRepositoryMock(mc)
				m.FindByEmailMock.Return(nil, nil)
				m.CreateMock.Inspect(func(ctx context.Context, u *models.User) {
					if u.Email != "new@user.com" {
						t.Fatalf("unexpected email: %s", u.Email)
					}
					if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte("s3cr3t")); err != nil {
						t.Fatalf("password wasn't hashed properly: %v", err)
					}
				}).Return(nil)
				return m
			}()},
			args:    args{ctx: ctx, email: "new@user.com", password: "s3cr3t"},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &ProfileService{
				repo: tt.fields.repo,
			}
			if err := s.Register(tt.args.ctx, tt.args.email, tt.args.password); (err != nil) != tt.wantErr {
				t.Errorf("ProfileService.Register() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestProfileService_ValidateUser(t *testing.T) {
	type fields struct {
		repo ProfileRepository
	}
	type args struct {
		ctx      context.Context
		email    string
		password string
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		wantErr bool
	}{
		{
			name: "repo error",
			fields: fields{repo: func() ProfileRepository {
				mc := minimock.NewController(t)
				m := mmock.NewProfileRepositoryMock(mc)
				m.FindByEmailMock.Return(nil, fmt.Errorf("boom"))
				return m
			}()},
			args:    args{ctx: context.Background(), email: "x@x.com", password: "p"},
			wantErr: true,
		},
		{
			name: "user not found",
			fields: fields{repo: func() ProfileRepository {
				mc := minimock.NewController(t)
				m := mmock.NewProfileRepositoryMock(mc)
				m.FindByEmailMock.Return(nil, nil)
				return m
			}()},
			args:    args{ctx: context.Background(), email: "no@one.com", password: "p"},
			wantErr: true,
		},
		{
			name: "success",
			fields: fields{repo: func() ProfileRepository {
				mc := minimock.NewController(t)
				m := mmock.NewProfileRepositoryMock(mc)
				id := uuid.New()
				m.FindByEmailMock.Return(&models.User{ID: id, Email: "ok@ok.com"}, nil)
				return m
			}()},
			args:    args{ctx: context.Background(), email: "ok@ok.com", password: "p"},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &ProfileService{
				repo: tt.fields.repo,
			}
			got, err := s.ValidateUser(tt.args.ctx, tt.args.email, tt.args.password)
			if (err != nil) != tt.wantErr {
				t.Errorf("ProfileService.ValidateUser() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr {
				return
			}
			if got.Email != tt.args.email {
				t.Errorf("ProfileService.ValidateUser() email = %v, want %v", got.Email, tt.args.email)
			}
			if got.UserID == "" {
				t.Errorf("ProfileService.ValidateUser() user id is empty")
			}
		})
	}
}

func TestProfileService_UpdateUser(t *testing.T) {
	type fields struct {
		repo ProfileRepository
	}
	type args struct {
		ctx      context.Context
		id       uuid.UUID
		password string
		email    string
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		wantErr bool
	}{
		{
			name: "update success",
			fields: fields{repo: func() ProfileRepository {
				mc := minimock.NewController(t)
				m := mmock.NewProfileRepositoryMock(mc)
				m.UpdateMock.Return(nil)
				return m
			}()},
			args:    args{ctx: context.Background(), id: uuid.New(), password: "p", email: "e"},
			wantErr: false,
		},
		{
			name: "update error",
			fields: fields{repo: func() ProfileRepository {
				mc := minimock.NewController(t)
				m := mmock.NewProfileRepositoryMock(mc)
				m.UpdateMock.Return(fmt.Errorf("nope"))
				return m
			}()},
			args:    args{ctx: context.Background(), id: uuid.New(), password: "p", email: "e"},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &ProfileService{
				repo: tt.fields.repo,
			}
			if err := s.UpdateUser(tt.args.ctx, tt.args.id, tt.args.password, tt.args.email); (err != nil) != tt.wantErr {
				t.Errorf("ProfileService.UpdateUser() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestProfileService_DeleteUser(t *testing.T) {
	type fields struct {
		repo ProfileRepository
	}
	type args struct {
		ctx context.Context
		id  uuid.UUID
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		wantErr bool
	}{
		{
			name: "delete success",
			fields: fields{repo: func() ProfileRepository {
				mc := minimock.NewController(t)
				m := mmock.NewProfileRepositoryMock(mc)
				m.DeleteMock.Return(nil)
				return m
			}()},
			args:    args{ctx: context.Background(), id: uuid.New()},
			wantErr: false,
		},
		{
			name: "delete error",
			fields: fields{repo: func() ProfileRepository {
				mc := minimock.NewController(t)
				m := mmock.NewProfileRepositoryMock(mc)
				m.DeleteMock.Return(fmt.Errorf("nope"))
				return m
			}()},
			args:    args{ctx: context.Background(), id: uuid.New()},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &ProfileService{
				repo: tt.fields.repo,
			}
			if err := s.DeleteUser(tt.args.ctx, tt.args.id); (err != nil) != tt.wantErr {
				t.Errorf("ProfileService.DeleteUser() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
