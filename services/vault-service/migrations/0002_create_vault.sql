-- +goose Up
CREATE TABLE vaults (
    id BIGSERIAL PRIMARY KEY,
    owner_id BIGINT NOT NULL,
    name VARCHAR(255) NOT NULL,
    username VARCHAR(255),
    service VARCHAR(255),
    tags JSONB,
    expires_at BIGINT,
    created_at BIGINT NOT NULL
);

CREATE INDEX idx_vaults_owner_id ON vaults(owner_id);

CREATE TABLE vault_versions (
    id BIGSERIAL PRIMARY KEY,
    item_id BIGINT NOT NULL,
    version INT NOT NULL,
    secret TEXT NOT NULL,
    created_at BIGINT NOT NULL
);

CREATE INDEX idx_vault_versions_item_id ON vault_versions(item_id);

CREATE UNIQUE INDEX ux_vault_versions_item_version
    ON vault_versions(item_id, version);

-- +goose Down

DROP TABLE IF EXISTS vault_versions;
DROP TABLE IF EXISTS vaults;