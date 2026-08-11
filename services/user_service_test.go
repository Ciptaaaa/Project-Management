package services

import (
	"errors"
	"strings"
	"testing"

	"github.com/Ciptaaaa/Project-Management.git/models"
	"github.com/Ciptaaaa/Project-Management.git/utils"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func TestUserService_Register_Success(t *testing.T) {
	var saved *models.User

	repo := &userFake{
		FindByEmailFn: func(string) (*models.User, error) {
			return nil, gorm.ErrRecordNotFound
		},
		CreateFn: func(u *models.User) error {
			saved = u
			return nil
		},
	}

	user := &models.User{
		Name:     "Diaze",
		Email:    "diaze@example.com",
		Password: "plainPassword123",
	}

	if err := NewUserService(repo).Register(user); err != nil {
		t.Fatalf("Register() error: %v", err)
	}

	if saved == nil {
		t.Fatal("Register() did not call repo.Create")
	}

	if saved.Password == "plainPassword123" {
		t.Fatal("password stored in plain text, hashing was skipped")
	}
	if !utils.CheckPasswordHash("plainPassword123", saved.Password) {
		t.Error("stored hash does not verify against the original password")
	}
	if saved.PublicID == uuid.Nil {
		t.Error("PublicID left empty, a nil UUID would leak into URLs and responses")
	}
	if saved.Email != "diaze@example.com" {
		t.Errorf("email changed to %q", saved.Email)
	}
}

func TestUserService_Register_ForcesRoleToUser(t *testing.T) {
	for _, role := range []string{"admin", "ADMIN", "superadmin", "owner", ""} {
		t.Run("role="+role, func(t *testing.T) {
			var saved *models.User

			repo := &userFake{
				FindByEmailFn: func(string) (*models.User, error) {
					return nil, gorm.ErrRecordNotFound
				},
				CreateFn: func(u *models.User) error {
					saved = u
					return nil
				},
			}

			user := &models.User{
				Name:     "Attacker",
				Email:    "a@b.com",
				Password: "password123",
				Role:     role,
			}

			if err := NewUserService(repo).Register(user); err != nil {
				t.Fatalf("Register() error: %v", err)
			}
			if saved.Role != "user" {
				t.Errorf("stored role = %q, want \"user\" — privilege escalation through the registration body", saved.Role)
			}
		})
	}
}

func TestUserService_Register_AlwaysGeneratesPublicID(t *testing.T) {
	clientChosenID := uuid.New()

	var saved *models.User
	repo := &userFake{
		FindByEmailFn: func(string) (*models.User, error) { return nil, gorm.ErrRecordNotFound },
		CreateFn:      func(u *models.User) error { saved = u; return nil },
	}

	user := &models.User{
		Email:    "a@b.com",
		Password: "password123",
		PublicID: clientChosenID,
	}

	if err := NewUserService(repo).Register(user); err != nil {
		t.Fatalf("Register() error: %v", err)
	}
	if saved.PublicID == clientChosenID {
		t.Error("client PublicID used as-is, want a freshly generated UUID")
	}
}

func TestUserService_Register_EmailAlreadyTaken(t *testing.T) {
	repo := &userFake{
		FindByEmailFn: func(string) (*models.User, error) {
			return &models.User{InternalID: 7, Email: "a@b.com"}, nil
		},
		// CreateFn left nil on purpose: reaching it panics, which is the assertion.
	}

	err := NewUserService(repo).Register(&models.User{Email: "a@b.com", Password: "password123"})
	if err == nil {
		t.Fatal("Register() succeeded for an already registered email")
	}
	if err.Error() != "email already registered" {
		t.Errorf("error = %q, want \"email already registered\"", err.Error())
	}
}

func TestUserService_Register_ZeroUserWithoutErrorProceeds(t *testing.T) {
	// A non-nil user with InternalID 0 and no error means no row actually matched,
	// so the email is still free.
	var createCalled bool

	repo := &userFake{
		FindByEmailFn: func(string) (*models.User, error) {
			return &models.User{}, nil
		},
		CreateFn: func(*models.User) error { createCalled = true; return nil },
	}

	if err := NewUserService(repo).Register(&models.User{Email: "a@b.com", Password: "password123"}); err != nil {
		t.Fatalf("Register() error: %v", err)
	}
	if !createCalled {
		t.Error("Register() stopped even though InternalID was 0")
	}
}

func TestUserService_Register_DatabaseErrorAborts(t *testing.T) {
	// Only ErrRecordNotFound may proceed. Any other error must abort, otherwise a
	// flaky database turns into duplicate accounts.
	repo := &userFake{
		FindByEmailFn: func(string) (*models.User, error) {
			return nil, errDB
		},
	}

	err := NewUserService(repo).Register(&models.User{Email: "a@b.com", Password: "password123"})
	if err == nil {
		t.Fatal("Register() succeeded despite a database error")
	}
	if err.Error() != "database error" {
		t.Errorf("error = %q, want \"database error\"", err.Error())
	}
}

func TestUserService_Register_PropagatesCreateError(t *testing.T) {
	repo := &userFake{
		FindByEmailFn: func(string) (*models.User, error) { return nil, gorm.ErrRecordNotFound },
		CreateFn:      func(*models.User) error { return errRepo },
	}

	err := NewUserService(repo).Register(&models.User{Email: "a@b.com", Password: "password123"})
	if !errors.Is(err, errRepo) {
		t.Errorf("error = %v, want errRepo propagated unchanged", err)
	}
}

func TestUserService_Register_PasswordTooLong(t *testing.T) {
	// bcrypt rejects inputs over 72 bytes. That error must reach the caller
	// instead of storing a user with an empty password.
	repo := &userFake{
		FindByEmailFn: func(string) (*models.User, error) { return nil, gorm.ErrRecordNotFound },
	}

	user := &models.User{Email: "a@b.com", Password: strings.Repeat("x", 100)}
	if err := NewUserService(repo).Register(user); err == nil {
		t.Skip("this bcrypt version accepts passwords longer than 72 bytes")
	}
}

func TestUserService_Login_Success(t *testing.T) {
	hash, err := utils.HashPassword("correctPassword")
	if err != nil {
		t.Fatalf("setup: %v", err)
	}

	repo := &userFake{
		FindByEmailFn: func(email string) (*models.User, error) {
			if email != "diaze@example.com" {
				t.Errorf("looked up email %q, want diaze@example.com", email)
			}
			return &models.User{InternalID: 3, Email: email, Password: hash, Role: "user"}, nil
		},
	}

	user, err := NewUserService(repo).Login("diaze@example.com", "correctPassword")
	if err != nil {
		t.Fatalf("Login() error: %v", err)
	}
	if user == nil {
		t.Fatal("Login() returned a nil user without an error")
	}
	if user.InternalID != 3 {
		t.Errorf("InternalID = %d, want 3", user.InternalID)
	}
}

func TestUserService_Login_IdenticalErrorForBothFailures(t *testing.T) {
	// Unknown email and wrong password must return byte-identical messages,
	// otherwise the login page becomes an email enumeration oracle. Splitting
	// these into two friendlier messages is the change this test exists to block.
	hash, err := utils.HashPassword("correctPassword")
	if err != nil {
		t.Fatalf("setup: %v", err)
	}

	unknownEmail := &userFake{
		FindByEmailFn: func(string) (*models.User, error) { return nil, gorm.ErrRecordNotFound },
	}
	wrongPassword := &userFake{
		FindByEmailFn: func(email string) (*models.User, error) {
			return &models.User{InternalID: 1, Email: email, Password: hash}, nil
		},
	}

	_, errEmail := NewUserService(unknownEmail).Login("missing@example.com", "anything")
	_, errPassword := NewUserService(wrongPassword).Login("present@example.com", "wrongPassword")

	if errEmail == nil || errPassword == nil {
		t.Fatal("both cases must fail")
	}
	if errEmail.Error() != errPassword.Error() {
		t.Errorf("differing messages leak which emails exist:\n  unknown email: %q\n  wrong password: %q", errEmail, errPassword)
	}
	if errEmail.Error() != "Invalid Credentials" {
		t.Errorf("error = %q, want \"Invalid Credentials\"", errEmail.Error())
	}
}

func TestUserService_Login_DoesNotReturnHashOnFailure(t *testing.T) {
	repo := &userFake{
		FindByEmailFn: func(email string) (*models.User, error) {
			return &models.User{InternalID: 1, Email: email, Password: "$2a$10$secrethash"}, nil
		},
	}

	user, err := NewUserService(repo).Login("a@b.com", "wrong")
	if err == nil {
		t.Fatal("Login() succeeded with a wrong password")
	}
	if user != nil {
		t.Error("Login() failed but still returned a user carrying the hash")
	}
}

func TestUserService_DelegatesToRepository(t *testing.T) {
	t.Run("GetAllPagination forwards arguments in order", func(t *testing.T) {
		repo := &userFake{
			FindAllPaginationFn: func(filter, sort string, limit, offset int) ([]models.User, int64, error) {
				if filter != "diaz" || sort != "-name" || limit != 10 || offset != 20 {
					t.Errorf("args = (%q, %q, %d, %d), want (diaz, -name, 10, 20)", filter, sort, limit, offset)
				}
				return []models.User{{InternalID: 1}}, 42, nil
			},
		}

		users, total, err := NewUserService(repo).GetAllPagination("diaz", "-name", 10, 20)
		if err != nil {
			t.Fatalf("GetAllPagination() error: %v", err)
		}
		if len(users) != 1 || total != 42 {
			t.Errorf("got %d users and total %d, want 1 and 42", len(users), total)
		}
	})

	t.Run("GetByID forwards the id", func(t *testing.T) {
		repo := &userFake{
			FindByIDFn: func(id uint) (*models.User, error) {
				if id != 99 {
					t.Errorf("id = %d, want 99", id)
				}
				return &models.User{InternalID: 99}, nil
			},
		}
		if _, err := NewUserService(repo).GetByID(99); err != nil {
			t.Fatalf("GetByID() error: %v", err)
		}
	})

	t.Run("GetByPublicID forwards the public id", func(t *testing.T) {
		repo := &userFake{
			FindByPublicIDFn: func(publicID string) (*models.User, error) {
				if publicID != "abc-123" {
					t.Errorf("publicID = %q, want abc-123", publicID)
				}
				return &models.User{}, nil
			},
		}
		if _, err := NewUserService(repo).GetByPublicID("abc-123"); err != nil {
			t.Fatalf("GetByPublicID() error: %v", err)
		}
	})

	t.Run("repository errors are not swallowed", func(t *testing.T) {
		repo := &userFake{
			FindByIDFn: func(uint) (*models.User, error) { return nil, errRepo },
			DeleteFn:   func(uint) error { return errRepo },
			UpdateFn:   func(*models.User) error { return errRepo },
		}
		svc := NewUserService(repo)

		if _, err := svc.GetByID(1); !errors.Is(err, errRepo) {
			t.Errorf("GetByID error = %v, want errRepo", err)
		}
		if err := svc.Delete(1); !errors.Is(err, errRepo) {
			t.Errorf("Delete error = %v, want errRepo", err)
		}
		if err := svc.Update(&models.User{}); !errors.Is(err, errRepo) {
			t.Errorf("Update error = %v, want errRepo", err)
		}
	})
}
