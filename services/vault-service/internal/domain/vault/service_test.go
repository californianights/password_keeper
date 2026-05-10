package vault

import (
	"reflect"
	"testing"
	"time"
	"vault-service/internal/domain"
)

func TestNewVaultService(t *testing.T) {
	type args struct {
		r         VaultRepository
		jwtSecret string
	}
	tests := []struct {
		name string
		args args
		want *VaultService
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NewVaultService(tt.args.r, tt.args.jwtSecret); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("NewVaultService() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestVaultService_ValidateToken(t *testing.T) {
	type fields struct {
		repo      VaultRepository
		jwtSecret string
	}
	type args struct {
		tokenStr string
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		want    uint
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &VaultService{
				repo:      tt.fields.repo,
				jwtSecret: tt.fields.jwtSecret,
			}
			got, err := s.ValidateToken(tt.args.tokenStr)
			if (err != nil) != tt.wantErr {
				t.Errorf("VaultService.ValidateToken() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("VaultService.ValidateToken() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestVaultService_Create(t *testing.T) {
	type fields struct {
		repo      VaultRepository
		jwtSecret string
	}
	type args struct {
		item *domain.VaultItem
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
			s := &VaultService{
				repo:      tt.fields.repo,
				jwtSecret: tt.fields.jwtSecret,
			}
			if err := s.Create(tt.args.item); (err != nil) != tt.wantErr {
				t.Errorf("VaultService.Create() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestVaultService_Update(t *testing.T) {
	type fields struct {
		repo      VaultRepository
		jwtSecret string
	}
	type args struct {
		item *domain.VaultItem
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
			s := &VaultService{
				repo:      tt.fields.repo,
				jwtSecret: tt.fields.jwtSecret,
			}
			if err := s.Update(tt.args.item); (err != nil) != tt.wantErr {
				t.Errorf("VaultService.Update() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestVaultService_Delete(t *testing.T) {
	type fields struct {
		repo      VaultRepository
		jwtSecret string
	}
	type args struct {
		id      uint
		ownerID uint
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
			s := &VaultService{
				repo:      tt.fields.repo,
				jwtSecret: tt.fields.jwtSecret,
			}
			if err := s.Delete(tt.args.id, tt.args.ownerID); (err != nil) != tt.wantErr {
				t.Errorf("VaultService.Delete() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestVaultService_GetByID(t *testing.T) {
	type fields struct {
		repo      VaultRepository
		jwtSecret string
	}
	type args struct {
		id      uint
		ownerID uint
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		want    *domain.VaultItem
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &VaultService{
				repo:      tt.fields.repo,
				jwtSecret: tt.fields.jwtSecret,
			}
			got, err := s.GetByID(tt.args.id, tt.args.ownerID)
			if (err != nil) != tt.wantErr {
				t.Errorf("VaultService.GetByID() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("VaultService.GetByID() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestVaultService_GetVersion(t *testing.T) {
	type fields struct {
		repo      VaultRepository
		jwtSecret string
	}
	type args struct {
		itemID  uint
		version int
		ownerID uint
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		want    *domain.VaultItemVersion
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &VaultService{
				repo:      tt.fields.repo,
				jwtSecret: tt.fields.jwtSecret,
			}
			got, err := s.GetVersion(tt.args.itemID, tt.args.version, tt.args.ownerID)
			if (err != nil) != tt.wantErr {
				t.Errorf("VaultService.GetVersion() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("VaultService.GetVersion() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestVaultService_GetVersions(t *testing.T) {
	type fields struct {
		repo      VaultRepository
		jwtSecret string
	}
	type args struct {
		itemID  uint
		ownerID uint
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		want    []*domain.VaultItemVersion
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &VaultService{
				repo:      tt.fields.repo,
				jwtSecret: tt.fields.jwtSecret,
			}
			got, err := s.GetVersions(tt.args.itemID, tt.args.ownerID)
			if (err != nil) != tt.wantErr {
				t.Errorf("VaultService.GetVersions() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("VaultService.GetVersions() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestVaultService_ListByOwner(t *testing.T) {
	type fields struct {
		repo      VaultRepository
		jwtSecret string
	}
	type args struct {
		ownerID uint
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		want    []*domain.VaultItem
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &VaultService{
				repo:      tt.fields.repo,
				jwtSecret: tt.fields.jwtSecret,
			}
			got, err := s.ListByOwner(tt.args.ownerID)
			if (err != nil) != tt.wantErr {
				t.Errorf("VaultService.ListByOwner() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("VaultService.ListByOwner() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestVaultService_Search(t *testing.T) {
	type fields struct {
		repo      VaultRepository
		jwtSecret string
	}
	type args struct {
		ownerID     uint
		name        string
		service     string
		tag         string
		createdFrom *time.Time
		createdTo   *time.Time
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		want    []*domain.VaultItem
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &VaultService{
				repo:      tt.fields.repo,
				jwtSecret: tt.fields.jwtSecret,
			}
			got, err := s.Search(tt.args.ownerID, tt.args.name, tt.args.service, tt.args.tag, tt.args.createdFrom, tt.args.createdTo)
			if (err != nil) != tt.wantErr {
				t.Errorf("VaultService.Search() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("VaultService.Search() = %v, want %v", got, tt.want)
			}
		})
	}
}
