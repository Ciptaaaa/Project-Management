package services

import (
	"testing"

	"github.com/Ciptaaaa/Project-Management.git/models"
	"github.com/google/uuid"
)

func TestLabelService_Create_FillsEmptyPublicID(t *testing.T) {
	var saved *models.Label
	repo := &labelFake{CreateFn: func(l *models.Label) error { saved = l; return nil }}

	label := &models.Label{Name: "Bug", Color: "#ef4444"}
	if err := NewLabelService(repo).Create(label); err != nil {
		t.Fatalf("Create() error: %v", err)
	}
	if saved == nil {
		t.Fatal("Create() did not call repo.Create")
	}
	if saved.PublicID == uuid.Nil {
		t.Error("PublicID left empty, a nil UUID would leak into URLs")
	}
	if saved.Name != "Bug" || saved.Color != "#ef4444" {
		t.Errorf("label data changed: %+v", saved)
	}
}

func TestLabelService_Create_KeepsClientPublicID(t *testing.T) {
	// Label and card accept a client-supplied PublicID; board and user always
	// overwrite it. Without a unique constraint a client can force a collision here.
	clientChosenID := uuid.New()

	var saved *models.Label
	repo := &labelFake{CreateFn: func(l *models.Label) error { saved = l; return nil }}

	label := &models.Label{Name: "Bug", PublicID: clientChosenID}
	if err := NewLabelService(repo).Create(label); err != nil {
		t.Fatalf("Create() error: %v", err)
	}
	if saved.PublicID != clientChosenID {
		t.Errorf("PublicID = %v, want %v — the service now overwrites it, update this test",
			saved.PublicID, clientChosenID)
	}
}

func TestLabelService_Create_GeneratesDistinctPublicIDs(t *testing.T) {
	seen := make(map[uuid.UUID]bool)
	repo := &labelFake{CreateFn: func(l *models.Label) error {
		if seen[l.PublicID] {
			t.Errorf("PublicID %v reused", l.PublicID)
		}
		seen[l.PublicID] = true
		return nil
	}}
	svc := NewLabelService(repo)

	for i := 0; i < 50; i++ {
		if err := svc.Create(&models.Label{Name: "Label"}); err != nil {
			t.Fatalf("Create() error: %v", err)
		}
	}
}

func TestLabelService_DelegatesToRepository(t *testing.T) {
	t.Run("GetByPublicID forwards the id and the result", func(t *testing.T) {
		repo := &labelFake{FindByPublicIDFn: func(publicID string) (*models.Label, error) {
			if publicID != "label-abc" {
				t.Errorf("publicID = %q, want label-abc", publicID)
			}
			return &models.Label{InternalID: 3, Name: "Bug"}, nil
		}}

		label, err := NewLabelService(repo).GetByPublicID("label-abc")
		if err != nil {
			t.Fatalf("GetByPublicID() error: %v", err)
		}
		if label.InternalID != 3 {
			t.Errorf("InternalID = %d, want 3", label.InternalID)
		}
	})

	t.Run("GetAllLabel forwards the result", func(t *testing.T) {
		repo := &labelFake{GetAllLabelFn: func() ([]models.Label, error) {
			return []models.Label{{InternalID: 1}, {InternalID: 2}}, nil
		}}

		labels, err := NewLabelService(repo).GetAllLabel()
		if err != nil {
			t.Fatalf("GetAllLabel() error: %v", err)
		}
		if len(labels) != 2 {
			t.Errorf("got %d labels, want 2", len(labels))
		}
	})

	t.Run("Delete forwards the id", func(t *testing.T) {
		var deletedID uint
		repo := &labelFake{DeleteFn: func(id uint) error { deletedID = id; return nil }}

		if err := NewLabelService(repo).Delete(9); err != nil {
			t.Fatalf("Delete() error: %v", err)
		}
		if deletedID != 9 {
			t.Errorf("id = %d, want 9", deletedID)
		}
	})

	t.Run("repository errors are not swallowed", func(t *testing.T) {
		repo := &labelFake{
			CreateFn:         func(*models.Label) error { return errRepo },
			UpdateFn:         func(*models.Label) error { return errRepo },
			DeleteFn:         func(uint) error { return errRepo },
			FindByPublicIDFn: func(string) (*models.Label, error) { return nil, errRepo },
			GetAllLabelFn:    func() ([]models.Label, error) { return nil, errRepo },
		}
		svc := NewLabelService(repo)

		if err := svc.Create(&models.Label{}); err != errRepo {
			t.Errorf("Create error = %v, want errRepo", err)
		}
		if err := svc.Update(&models.Label{}); err != errRepo {
			t.Errorf("Update error = %v, want errRepo", err)
		}
		if err := svc.Delete(1); err != errRepo {
			t.Errorf("Delete error = %v, want errRepo", err)
		}
		if _, err := svc.GetByPublicID("label"); err != errRepo {
			t.Errorf("GetByPublicID error = %v, want errRepo", err)
		}
		if _, err := svc.GetAllLabel(); err != errRepo {
			t.Errorf("GetAllLabel error = %v, want errRepo", err)
		}
	})
}
