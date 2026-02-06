-- name: GetRoomTypeByID :one
SELECT * FROM room_types
WHERE id = $1 LIMIT 1;

-- name: ListRoomTypes :many
SELECT * FROM room_types 
ORDER BY id ASC
LIMIT $1 OFFSET $2;

-- name: CountRoomTypes :one
SELECT COUNT(*) FROM room_types;

-- name: CreateRoomType :one
-- Using :one with 'RETURNING id' is the Postgres-standard way to get the last ID.
-- GORM/MySQL will handle the ID retrieval during execution if using GORM's .Create().
INSERT INTO room_types (
    type_name, base_price
) VALUES (
    $1, $2
)
RETURNING id;

-- name: UpdateRoomType :exec
UPDATE room_types
SET type_name = $1, base_price = $2
WHERE id = $3;

-- name: DeleteRoomType :exec
DELETE FROM room_types WHERE id = $1;