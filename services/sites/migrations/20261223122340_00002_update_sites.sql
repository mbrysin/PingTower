-- +goose Up
-- +goose StatementBegin

ALTER TABLE sites
    ADD COLUMN owner_id INTEGER;

CREATE UNIQUE INDEX sites_owner_name_key
    ON sites (owner_id, name)
    WHERE owner_id IS NOT NULL;

CREATE UNIQUE INDEX sites_owner_url_key
    ON sites (owner_id, url)
    WHERE owner_id IS NOT NULL;

CREATE INDEX sites_owner_id_idx
    ON sites (owner_id)
    WHERE owner_id IS NOT NULL;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP INDEX IF EXISTS sites_owner_id_idx;
DROP INDEX IF EXISTS sites_owner_url_key;
DROP INDEX IF EXISTS sites_owner_name_key;

ALTER TABLE sites
    DROP COLUMN IF EXISTS owner_id;

-- +goose StatementEnd
