package repositories

import (
	"fmt"
	"ecommerce-be/product_management/entity"
	"gorm.io/gorm"
)

// ProductAttributeRepository defines the interface for product attribute data operations
type ProductAttributeRepository interface {
	Create(attribute *entity.ProductAttribute) error
	CreateBatch(attributes []*entity.ProductAttribute) error
	FindByProductID(productID uint) ([]entity.ProductAttribute, error)
	Update(attribute *entity.ProductAttribute) error
	DeleteByProductID(productID uint) error
}

// ProductAttributeRepositoryImpl implements the ProductAttributeRepository interface
type ProductAttributeRepositoryImpl struct {
	db *gorm.DB
}

// NewProductAttributeRepository creates a new instance of ProductAttributeRepository
func NewProductAttributeRepository(db *gorm.DB) ProductAttributeRepository {
	return &ProductAttributeRepositoryImpl{
		db: db,
	}
}

// Create creates a new product attribute
func (r *ProductAttributeRepositoryImpl) Create(attribute *entity.ProductAttribute) error {
	return r.db.Create(attribute).Error
}

// CreateBatch creates multiple product attributes in a single transaction
func (r *ProductAttributeRepositoryImpl) CreateBatch(attributes []*entity.ProductAttribute) error {
	if len(attributes) == 0 {
		fmt.Println("[WARN] No attributes to save in CreateBatch")
		return nil
	}

	// Log the first few attributes for debugging
	logCount := 3
	if len(attributes) < logCount {
		logCount = len(attributes)
	}

	fmt.Printf("[DEBUG] Saving %d product attributes in batch. First %d attributes:\n", len(attributes), logCount)
	for i := 0; i < logCount; i++ {
		attr := attributes[i]
		fmt.Printf("  [%d] ProductID: %d, AttrDefID: %d, Key: %s, Value: %s\n", 
			i+1, attr.ProductID, attr.AttributeDefinitionID, attr.Key, attr.Value)
	}

	err := r.db.CreateInBatches(attributes, 100).Error
	if err != nil {
		fmt.Printf("[ERROR] Failed to save product attributes batch: %v\n", err)
	} else {
		fmt.Printf("[DEBUG] Successfully saved %d product attributes\n", len(attributes))
	}

	// Verify the attributes were saved
	if err == nil && len(attributes) > 0 {
		var count int64
		if countErr := r.db.Model(&entity.ProductAttribute{}).Where("product_id = ?", attributes[0].ProductID).Count(&count).Error; countErr == nil {
			fmt.Printf("[DEBUG] Total attributes in database for product %d: %d\n", attributes[0].ProductID, count)
		} else {
			fmt.Printf("[ERROR] Failed to count saved attributes: %v\n", countErr)
		}
	}

	return err
}

// FindByProductID finds all attributes for a product
func (r *ProductAttributeRepositoryImpl) FindByProductID(productID uint) ([]entity.ProductAttribute, error) {
	var attributes []entity.ProductAttribute
	err := r.db.Where("product_id = ? AND is_active = true", productID).Find(&attributes).Error
	return attributes, err
}

// Update updates an existing product attribute
func (r *ProductAttributeRepositoryImpl) Update(attribute *entity.ProductAttribute) error {
	return r.db.Save(attribute).Error
}

// DeleteByProductID deletes all attributes for a product
func (r *ProductAttributeRepositoryImpl) DeleteByProductID(productID uint) error {
	return r.db.Where("product_id = ?", productID).Delete(&entity.ProductAttribute{}).Error
}
