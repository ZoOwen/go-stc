package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/zoowen/go-stc/internal/model"
	"github.com/zoowen/go-stc/internal/repository"
	"github.com/zoowen/go-stc/pkg/token"
)

type mockUserRepository struct {
	byEmail map[string]*model.User
	err     error
}

func (m *mockUserRepository) Create(_ context.Context, u *model.User) error {
	if m.err != nil {
		return m.err
	}
	if _, ok := m.byEmail[u.Email]; ok {
		return repository.ErrDuplicate
	}
	u.ID = int64(len(m.byEmail) + 1)
	m.byEmail[u.Email] = u
	return nil
}

func (m *mockUserRepository) FindByID(_ context.Context, id int64) (*model.User, error) {
	for _, u := range m.byEmail {
		if u.ID == id {
			return u, nil
		}
	}
	return nil, repository.ErrNotFound
}

func (m *mockUserRepository) FindByEmail(_ context.Context, email string) (*model.User, error) {
	if m.err != nil {
		return nil, m.err
	}
	if u, ok := m.byEmail[email]; ok {
		return u, nil
	}
	return nil, repository.ErrNotFound
}

func newTestAuth() (AuthService, *mockUserRepository, *token.Manager) {
	repo := &mockUserRepository{byEmail: map[string]*model.User{}}
	tokens := token.NewManager("test-secret", time.Hour)
	return NewAuthService(repo, tokens), repo, tokens
}

func validRegister() model.RegisterRequest {
	return model.RegisterRequest{Name: " Budi ", Email: " Budi@Example.COM ", Password: "rahasia123"}
}

func TestRegister(t *testing.T) {
	svc, repo, tokens := newTestAuth()

	res, err := svc.Register(context.Background(), validRegister())
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if res.User.Name != "Budi" || res.User.Email != "budi@example.com" {
		t.Errorf("input not normalized: %+v", res.User)
	}
	stored := repo.byEmail["budi@example.com"]
	if bcrypt.CompareHashAndPassword([]byte(stored.Password), []byte("rahasia123")) != nil {
		t.Error("stored password is not a matching bcrypt hash")
	}
	if uid, err := tokens.Parse(res.Token); err != nil || uid != res.User.ID {
		t.Errorf("Parse token = %d, %v; want %d", uid, err, res.User.ID)
	}
}

func TestRegisterErrors(t *testing.T) {
	dbErr := errors.New("db down")
	tests := []struct {
		name  string
		setup func(AuthService, *mockUserRepository, *model.RegisterRequest)
		want  error
	}{
		{"duplicate email", func(s AuthService, _ *mockUserRepository, _ *model.RegisterRequest) {
			_, _ = s.Register(context.Background(), validRegister())
		}, ErrEmailTaken},
		{"blank name", func(_ AuthService, _ *mockUserRepository, r *model.RegisterRequest) { r.Name = "  " }, ErrNameRequired},
		{"password over 72 bytes", func(_ AuthService, _ *mockUserRepository, r *model.RegisterRequest) {
			r.Password = strings.Repeat("é", 40)
		}, ErrPasswordTooLong},
		{"repository failure", func(_ AuthService, m *mockUserRepository, _ *model.RegisterRequest) { m.err = dbErr }, dbErr},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, repo, _ := newTestAuth()
			req := validRegister()
			tt.setup(svc, repo, &req)
			if _, err := svc.Register(context.Background(), req); !errors.Is(err, tt.want) {
				t.Errorf("err = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestLogin(t *testing.T) {
	dbErr := errors.New("db down")
	tests := []struct {
		name, email, password string
		repoErr, want         error
	}{
		{"success", " BUDI@example.com ", "rahasia123", nil, nil},
		{"wrong password", "budi@example.com", "salah", nil, ErrInvalidCredentials},
		{"unknown email", "siapa@example.com", "rahasia123", nil, ErrInvalidCredentials},
		{"repository failure", "budi@example.com", "rahasia123", dbErr, dbErr},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, repo, tokens := newTestAuth()
			reg, err := svc.Register(context.Background(), validRegister())
			if err != nil {
				t.Fatalf("Register: %v", err)
			}
			repo.err = tt.repoErr

			res, err := svc.Login(context.Background(), model.LoginRequest{Email: tt.email, Password: tt.password})
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if tt.want != nil {
				return
			}
			if uid, err := tokens.Parse(res.Token); err != nil || uid != reg.User.ID {
				t.Errorf("Parse token = %d, %v; want %d", uid, err, reg.User.ID)
			}
		})
	}
}
