CREATE TABLE rooms (
    id           SERIAL PRIMARY KEY,
    name         VARCHAR(10) NOT NULL UNIQUE,
    room_type_id INTEGER NOT NULL REFERENCES room_types(id),
    status       VARCHAR(20) DEFAULT 'Available'
);