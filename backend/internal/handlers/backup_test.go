package handlers

import (
	"testing"

	"brexitrade/backend/internal/models"
)

func TestValidateBackupPayload(t *testing.T) {
	// Reject wrong format
	bad := &DatabaseBackupPayload{Format: "unknown"}
	if err := validateBackupPayload(bad); err == nil {
		t.Fatal("expected invalid format error")
	}

	// Reject empty categories
	emptyCats := &DatabaseBackupPayload{Format: BackupFormatIdentifier}
	if err := validateBackupPayload(emptyCats); err == nil {
		t.Fatal("expected empty categories error")
	}

	// Valid backup with orphan product categoryId falls back to first category
	valid := &DatabaseBackupPayload{
		Format:  BackupFormatIdentifier,
		Version: 1,
		Data: BackupData{
			Categories: []models.Category{
				{ID: "cat-laptops", Name: "Ноутбуки", Icon: "laptop"},
			},
			Products: []models.Product{
				{ID: "p1", SKU: "BT-001", Name: "Dell Latitude", CategoryID: "missing-cat", Price: 15000},
			},
		},
	}
	if err := validateBackupPayload(valid); err != nil {
		t.Fatalf("expected valid payload, got %v", err)
	}
	if valid.Data.Products[0].CategoryID != "cat-laptops" {
		t.Fatalf("expected orphan category fallback to cat-laptops, got %s", valid.Data.Products[0].CategoryID)
	}

	// Duplicate SKU should be rejected
	dup := &DatabaseBackupPayload{
		Format: BackupFormatIdentifier,
		Data: BackupData{
			Categories: []models.Category{
				{ID: "cat-laptops", Name: "Ноутбуки"},
			},
			Products: []models.Product{
				{SKU: "BT-001", Name: "Item 1", CategoryID: "cat-laptops"},
				{SKU: "bt-001", Name: "Item 2", CategoryID: "cat-laptops"},
			},
		},
	}
	if err := validateBackupPayload(dup); err == nil {
		t.Fatal("expected duplicate SKU error")
	}
}
