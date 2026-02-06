package repository

import (
	"context"
	"database/sql"
	db "room-service/internal/db/core"
	"room-service/internal/domain"
	"strconv"
)

// List maps domain parameters to sqlc generated queries
func (s *Store) List(ctx context.Context, limit, offset int32, search string) ([]domain.Room, error) {

	rows, err := s.Queries.ListRoomsWithPagination(ctx, db.ListRoomsWithPaginationParams{
		SearchQuery: "%" + search + "%",
		Limit:       limit,
		Offset:      offset,
	})
	if err != nil {
		return nil, err
	}

	var rooms []domain.Room
	for _, row := range rows {
		price, _ := strconv.ParseFloat(row.BasePrice, 64)
		rooms = append(rooms, domain.Room{
			ID:         int32(row.ID),
			Name:       row.Name,
			Status:     row.Status.String,
			RoomTypeID: row.RoomTypeID,
			TypeName:   row.TypeName,
			BasePrice:  price,
		})
	}
	return rooms, nil
}

// Count satisfies the interface and provides the total for pagination
func (s *Store) Count(ctx context.Context, search string) (int64, error) {

	return s.Queries.CountRooms(ctx)
}

// CreateRoom handles the sql.NullString conversion
func (s *Store) CreateRoom(ctx context.Context, room domain.Room) error {
	return s.Queries.CreateRoom(ctx, db.CreateRoomParams{
		Name:       room.Name,
		RoomTypeID: room.RoomTypeID,
		Status:     sql.NullString{String: room.Status, Valid: room.Status != ""},
	})
}

// UpdateRoom handles the ID type conversion (e.g., int32 to uint64)
func (s *Store) UpdateRoom(ctx context.Context, id int32, room domain.Room) error {
	return s.Queries.UpdateRoom(ctx, db.UpdateRoomParams{
		ID:         id,
		Name:       room.Name,
		RoomTypeID: room.RoomTypeID,
		Status:     sql.NullString{String: room.Status, Valid: room.Status != ""},
	})
}

// UpdateRoomStatus provides a specific update path
func (s *Store) UpdateRoomStatus(ctx context.Context, id int32, status string) error {
	return s.Queries.UpdateRoomStatus(ctx, db.UpdateRoomStatusParams{
		ID:     id,
		Status: sql.NullString{String: status, Valid: true},
	})
}
