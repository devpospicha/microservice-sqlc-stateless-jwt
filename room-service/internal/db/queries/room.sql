-- name: GetRoomByID :one
SELECT 
    r.id, r.name, r.status, r.room_type_id,
    rt.type_name, rt.base_price
FROM rooms r
JOIN room_types rt ON r.room_type_id = rt.id
WHERE r.id = $1 LIMIT 1;

-- name: ListRoomsWithPagination :many
-- Using @name syntax fixes the "unknown field LOWER" error
SELECT 
    r.id, r.name, r.status, rt.type_name, r.room_type_id,
    rt.base_price
FROM rooms r
JOIN room_types rt ON r.room_type_id = rt.id
WHERE 
    (LOWER(r.name) LIKE LOWER(@search_query) 
     OR LOWER(rt.type_name) LIKE LOWER(@search_query) 
     OR @search_query = '')
ORDER BY r.id ASC
LIMIT $1 OFFSET $2;

-- name: CountRoomsWithSearch :one
SELECT COUNT(*) 
FROM rooms r
JOIN room_types rt ON r.room_type_id = rt.id
WHERE 
    (LOWER(r.name) LIKE LOWER($1) 
     OR LOWER(rt.type_name) LIKE LOWER($2) 
     OR $3 = '');

-- name: CountRooms :one
SELECT COUNT(*) FROM rooms;

-- name: CreateRoom :exec
INSERT INTO rooms (
    name, 
    room_type_id, 
    status
) VALUES (
    $1, $2, $3
);

-- name: UpdateRoom :exec
UPDATE rooms
SET name = $1, room_type_id = $2, status = $3
WHERE id = $4;

-- name: UpdateRoomStatus :exec
UPDATE rooms 
SET status = $1 
WHERE id = $2; 

-- name: DeleteRoom :exec
DELETE FROM rooms WHERE id = $1;