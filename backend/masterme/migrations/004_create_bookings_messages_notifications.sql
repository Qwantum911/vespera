-- +goose Up
CREATE TABLE bookings (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    listing_id UUID        NOT NULL REFERENCES listings(id) ON DELETE CASCADE,
    buyer_id   UUID        NOT NULL REFERENCES users(id)    ON DELETE CASCADE,
    seller_id  UUID        NOT NULL REFERENCES users(id)    ON DELETE CASCADE,
    message    TEXT        NOT NULL DEFAULT '',
    status     VARCHAR(20) NOT NULL DEFAULT 'pending'
                           CHECK (status IN ('pending', 'approved', 'declined')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE inbox_messages (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    listing_id UUID        NOT NULL REFERENCES listings(id) ON DELETE CASCADE,
    seller_id  UUID        NOT NULL REFERENCES users(id)    ON DELETE CASCADE,
    buyer_id   UUID        NOT NULL REFERENCES users(id)    ON DELETE CASCADE,
    message    TEXT        NOT NULL,
    sent_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE notifications (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    type       VARCHAR(50) NOT NULL,
    title      TEXT        NOT NULL,
    body       TEXT        NOT NULL,
    listing_id UUID        REFERENCES listings(id) ON DELETE SET NULL,
    read       BOOLEAN     NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_bookings_buyer   ON bookings(buyer_id);
CREATE INDEX idx_bookings_seller  ON bookings(seller_id);
CREATE INDEX idx_bookings_listing ON bookings(listing_id);
CREATE INDEX idx_inbox_seller     ON inbox_messages(seller_id);
CREATE INDEX idx_inbox_buyer      ON inbox_messages(buyer_id);
CREATE INDEX idx_notif_user       ON notifications(user_id, created_at DESC);

-- +goose Down
DROP TABLE IF EXISTS notifications;
DROP TABLE IF EXISTS inbox_messages;
DROP TABLE IF EXISTS bookings;
