package service

import (
	"context"
	"errors"
	"math"
	"room-service/config"
	"room-service/internal/domain"

	"github.com/redis/go-redis/v9"
)

type roomService struct {
	repo domain.RoomRepository
	rdb  *redis.Client
	cfg  *config.Config
}

func NewRoomService(repo domain.RoomRepository, rdb *redis.Client, cfg *config.Config) domain.RoomService {
	return &roomService{
		repo: repo,
		rdb:  rdb,
		cfg:  cfg,
	}
}

func (s *roomService) List(ctx context.Context, page, pageSize int32, search string) (*domain.RoomPage, error) {
	if page < 1 {
		page = 1
	}
	offset := (page - 1) * pageSize

	// 1. Get filtered list from repo
	rooms, err := s.repo.List(ctx, pageSize, offset, search)
	if err != nil {
		return nil, err
	}

	// 2. Get filtered count (passing search is vital for correct pagination!)
	totalItems, err := s.repo.Count(ctx, search)
	if err != nil {
		return nil, err
	}

	return &domain.RoomPage{
		Data:       rooms,
		TotalItems: totalItems,
		TotalPages: int32(math.Ceil(float64(totalItems) / float64(pageSize))),
	}, nil
}

func (s *roomService) CreateRoom(ctx context.Context, arg domain.Room) (domain.Room, error) {
	if arg.Name == "" {
		return domain.Room{}, errors.New("room name is required")
	}

	err := s.repo.CreateRoom(ctx, arg)
	if err != nil {
		return domain.Room{}, err
	}

	s.rdb.Del(ctx, "rooms_list_*") // Invalidate cache on new entry
	return arg, nil
}

func (s *roomService) UpdateRoom(ctx context.Context, id int32, req domain.Room) (domain.Room, error) {
	if id <= 0 {
		return domain.Room{}, errors.New("invalid room id")
	}

	err := s.repo.UpdateRoom(ctx, id, req)
	if err != nil {
		return domain.Room{}, err
	}

	s.rdb.Del(ctx, "rooms_list_*")
	req.ID = id
	return req, nil
}

func (s *roomService) UpdateRoomStatus(ctx context.Context, id int32, status string) error {
	if status == "" {
		return errors.New("status cannot be empty")
	}

	err := s.repo.UpdateRoomStatus(ctx, id, status)
	if err != nil {
		return err
	}

	s.rdb.Del(ctx, "rooms_list_*")
	return nil
}
