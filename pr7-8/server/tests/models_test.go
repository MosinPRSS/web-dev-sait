package test

import (
	"sync"
	"testing"
	"web_dev/models"

	"gorm.io/gorm/schema"
)

func TestModelsGormSchema(t *testing.T) {
	namer := schema.NamingStrategy{}
	cache := &sync.Map{}

	modelsToTest := []struct {
		name  string
		model any
	}{
		{"User", &models.User{}},
		{"Category", &models.Category{}},
		{"Product", &models.Product{}},
		{"Attr", &models.Attr{}},
		{"Cart", &models.Cart{}},
		{"CartItem", &models.CartItem{}},
		{"Image", &models.Image{}},
		{"UserImage", &models.UserImage{}},
		{"ProductImage", &models.ProductImage{}},
		{"Favorite", &models.Favorite{}},
	}

	for _, m := range modelsToTest {
		t.Run(m.name, func(t *testing.T) {
			s, err := schema.Parse(m.model, cache, namer)
			if err != nil {
				t.Fatalf("Failed to parse schema for %s: %v", m.name, err)
			}
			if s.Table == "" {
				t.Errorf("Table name is empty for %s", m.name)
			}
		})
	}
}

func TestProductRelationships(t *testing.T) {
	namer := schema.NamingStrategy{}
	cache := &sync.Map{}

	s, err := schema.Parse(&models.Product{}, cache, namer)
	if err != nil {
		t.Fatalf("Failed to parse Product schema: %v", err)
	}

	if rel, ok := s.Relationships.Relations["Category"]; !ok || rel.Type != schema.BelongsTo {
		t.Errorf("Product Category relation is expected to be BelongsTo, got: %v", rel)
	}
	if rel, ok := s.Relationships.Relations["Attrs"]; !ok || rel.Type != schema.HasMany {
		t.Errorf("Product Attrs relation is expected to be HasMany, got: %v", rel)
	}
	if rel, ok := s.Relationships.Relations["Images"]; !ok || rel.Type != schema.HasMany {
		t.Errorf("Product Images relation is expected to be HasMany, got: %v", rel)
	}
}

func TestCategoryRelationships(t *testing.T) {
	namer := schema.NamingStrategy{}
	cache := &sync.Map{}

	s, err := schema.Parse(&models.Category{}, cache, namer)
	if err != nil {
		t.Fatalf("Failed to parse Category schema: %v", err)
	}

	if rel, ok := s.Relationships.Relations["Products"]; !ok || rel.Type != schema.HasMany {
		t.Errorf("Category Products relation is expected to be HasMany, got: %v", rel)
	}
}

func TestUserRelationships(t *testing.T) {
	namer := schema.NamingStrategy{}
	cache := &sync.Map{}

	s, err := schema.Parse(&models.User{}, cache, namer)
	if err != nil {
		t.Fatalf("Failed to parse User schema: %v", err)
	}

	if rel, ok := s.Relationships.Relations["Cart"]; !ok || rel.Type != schema.HasOne {
		t.Errorf("User Cart relation is expected to be HasOne, got: %v", rel)
	}

	if rel, ok := s.Relationships.Relations["Avatar"]; !ok || rel.Type != schema.HasOne {
		t.Errorf("User Avatar relation is expected to be HasOne, got: %v", rel)
	}
}

func TestAttrRelationships(t *testing.T) {
	namer := schema.NamingStrategy{}
	cache := &sync.Map{}

	s, err := schema.Parse(&models.Attr{}, cache, namer)
	if err != nil {
		t.Fatalf("Failed to parse Attr schema: %v", err)
	}

	if rel, ok := s.Relationships.Relations["Product"]; !ok || rel.Type != schema.BelongsTo {
		t.Errorf("Attr Product relation is expected to be BelongsTo, got: %v", rel)
	}
}

func TestCartRelationships(t *testing.T) {
	namer := schema.NamingStrategy{}
	cache := &sync.Map{}

	s, err := schema.Parse(&models.Cart{}, cache, namer)
	if err != nil {
		t.Fatalf("Failed to parse Cart schema: %v", err)
	}

	if rel, ok := s.Relationships.Relations["User"]; !ok || rel.Type != schema.BelongsTo {
		t.Errorf("Cart User relation is expected to be BelongsTo, got: %v", rel)
	}

	if rel, ok := s.Relationships.Relations["Products"]; !ok || rel.Type != schema.Many2Many {
		t.Errorf("Cart Products relation is expected to be Many2Many, got: %v", rel)
	}

	if rel, ok := s.Relationships.Relations["Items"]; !ok || rel.Type != schema.HasMany {
		t.Errorf("Cart Items relation is expected to be HasMany, got: %v", rel)
	}
}

func TestCartItemRelationships(t *testing.T) {
	namer := schema.NamingStrategy{}
	cache := &sync.Map{}

	s, err := schema.Parse(&models.CartItem{}, cache, namer)
	if err != nil {
		t.Fatalf("Failed to parse CartItem schema: %v", err)
	}

	if rel, ok := s.Relationships.Relations["Cart"]; !ok || rel.Type != schema.BelongsTo {
		t.Errorf("CartItem Cart relation is expected to be BelongsTo, got: %v", rel)
	}

	if rel, ok := s.Relationships.Relations["Product"]; !ok || rel.Type != schema.BelongsTo {
		t.Errorf("CartItem Product relation is expected to be BelongsTo, got: %v", rel)
	}
}

// TestFavoriteRelationships - проверка связей избранного
func TestFavoriteRelationships(t *testing.T) {
	namer := schema.NamingStrategy{}
	cache := &sync.Map{}

	s, err := schema.Parse(&models.Favorite{}, cache, namer)
	if err != nil {
		t.Fatalf("Failed to parse Favorite schema: %v", err)
	}
	if rel, ok := s.Relationships.Relations["Product"]; !ok || rel.Type != schema.BelongsTo {
		t.Errorf("Favorite Product relation is expected to be BelongsTo, got: %v", rel)
	}
}

func TestFileRelationships(t *testing.T) {
	namer := schema.NamingStrategy{}
	cache := &sync.Map{}

	userImgSchema, err := schema.Parse(&models.UserImage{}, cache, namer)
	if err != nil {
		t.Fatalf("Failed to parse UserImage schema: %v", err)
	}
	if rel, ok := userImgSchema.Relationships.Relations["User"]; !ok || rel.Type != schema.BelongsTo {
		t.Errorf("UserImage User relation is expected to be BelongsTo, got: %v", rel)
	}

	prodImgSchema, err := schema.Parse(&models.ProductImage{}, cache, namer)
	if err != nil {
		t.Fatalf("Failed to parse ProductImage schema: %v", err)
	}
	if rel, ok := prodImgSchema.Relationships.Relations["Product"]; !ok || rel.Type != schema.BelongsTo {
		t.Errorf("ProductImage Product relation is expected to be BelongsTo, got: %v", rel)
	}
}
