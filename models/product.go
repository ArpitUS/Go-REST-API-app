package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Product represents a product document in MongoDB
type Product struct {
	ID          primitive.ObjectID `bson:"_id,omitempty"   json:"id,omitempty"`
	Name        string             `bson:"name"            json:"name"                  validate:"required,min=2,max=100"`
	Description string             `bson:"description"     json:"description"           validate:"required"`
	Price       float64            `bson:"price"           json:"price"                 validate:"required,gt=0"`
	Category    string             `bson:"category"        json:"category"              validate:"required"`
	Stock       int                `bson:"stock"           json:"stock"                 validate:"gte=0"`
	CreatedAt   time.Time          `bson:"created_at"      json:"created_at"`
	UpdatedAt   time.Time          `bson:"updated_at"      json:"updated_at"`
}

// CreateProductRequest is the payload for creating a product
type CreateProductRequest struct {
	Name        string  `json:"name"        validate:"required,min=2,max=100"`
	Description string  `json:"description" validate:"required"`
	Price       float64 `json:"price"       validate:"required,gt=0"`
	Category    string  `json:"category"    validate:"required"`
	Stock       int     `json:"stock"       validate:"gte=0"`
}

// UpdateProductRequest is the payload for updating a product
type UpdateProductRequest struct {
	Name        string  `json:"name"        validate:"omitempty,min=2,max=100"`
	Description string  `json:"description" validate:"omitempty"`
	Price       float64 `json:"price"       validate:"omitempty,gt=0"`
	Category    string  `json:"category"    validate:"omitempty"`
	Stock       int     `json:"stock"       validate:"omitempty,gte=0"`
}
