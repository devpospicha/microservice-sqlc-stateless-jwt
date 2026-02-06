package domain

import "context"

// RoomType represents the business entity
type RoomType struct {
	ID        int32
	TypeName  string
	BasePrice float64
}

// RoomTypeRepository defines how the domain interacts with data storage
type RoomTypeRepository interface {
	GetByID(ctx context.Context, id int32) (*RoomType, error)
	List(ctx context.Context, limit, offset int32) ([]RoomType, error)
	Create(ctx context.Context, rt *RoomType) error
	Update(ctx context.Context, rt *RoomType) error
	Delete(ctx context.Context, id int32) error
	Count(ctx context.Context) (int64, error)
}
