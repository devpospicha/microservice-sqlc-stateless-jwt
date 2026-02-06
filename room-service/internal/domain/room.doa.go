package domain

import (
	"context"
)

type Room struct {
	ID         int32   `json:"id"`
	Name       string  `json:"name"`
	Status     string  `json:"status"`
	RoomTypeID int32   `json:"room_type_id"`
	TypeName   string  `json:"type_name"`  // Fetched via JOIN
	BasePrice  float64 `json:"base_price"` // Fetched via JOIN
}

type RoomPage struct {
	Data       []Room `json:"data"`
	TotalItems int64  `json:"total"`
	TotalPages int32  `json:"pages"`
}

type RoomService interface {
	List(ctx context.Context, page, pageSize int32, search string) (*RoomPage, error)
	CreateRoom(ctx context.Context, room Room) (Room, error)
	UpdateRoom(ctx context.Context, id int32, room Room) (Room, error)
	UpdateRoomStatus(ctx context.Context, id int32, status string) error
}

type RoomRepository interface {
	// List matches the sqlc :many output
	List(ctx context.Context, limit, offset int32, search string) ([]Room, error)
	Count(ctx context.Context, search string) (int64, error)
	CreateRoom(ctx context.Context, room Room) error
	UpdateRoom(ctx context.Context, id int32, room Room) error
	UpdateRoomStatus(ctx context.Context, id int32, status string) error
}
