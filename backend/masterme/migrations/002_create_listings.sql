-- +goose Up
CREATE TABLE IF NOT EXISTS listings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title VARCHAR(150) NOT NULL,
    description TEXT NOT NULL,
    category VARCHAR(50) NOT NULL CHECK (
        category IN (
            'мебель',
            'техника',
            'одежда',
            'детское',
            'стройматериалы',
            'другое'
        )
    ),
    city VARCHAR(100) NOT NULL,
    district VARCHAR(100) NOT NULL,
    photos TEXT [] NOT NULL DEFAULT '{}',
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_listings_user_id ON listings(user_id);
CREATE INDEX idx_listings_city ON listings(city);
CREATE INDEX idx_listings_category ON listings(category);
CREATE TRIGGER listings_set_updated_at BEFORE
UPDATE ON listings FOR EACH ROW EXECUTE FUNCTION set_updated_at();
-- +goose Down
DROP TRIGGER IF EXISTS listings_set_updated_at ON listings;
DROP TABLE IF EXISTS listings;