-- +goose Up
ALTER TABLE sites
    ADD CONSTRAINT sites_owner_id_fkey
    FOREIGN KEY (owner_id)
    REFERENCES users(id)
    ON DELETE CASCADE;

-- +goose Down
ALTER TABLE sites
    DROP CONSTRAINT IF EXISTS sites_owner_id_fkey;
