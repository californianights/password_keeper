-- +goose Up

CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    email VARCHAR(255) NOT NULL,
    password VARCHAR(255) NOT NULL,
    created_at BIGINT NOT NULL
);

CREATE UNIQUE INDEX idx_users_email ON users(email);

-- +goose Down

DROP TABLE IF EXISTS users;