-- +goose Up
CREATE TABLE USERS (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    email TEXT UNIQUE,
    phone_number TEXT UNIQUE,
    phone_verified BOOLEAN NOT NULL DEFAULT false,
    blocked BOOLEAN NOT NULL DEFAULT false
);

CREATE TYPE auction_state AS ENUM ('draft','running','sold','unsold','cancelled');

CREATE TABLE AUCTIONS(
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    start_price BIGINT NOT NULL CHECK(start_price > 0),
    visible_price BIGINT NOT NULL CHECK(visible_price > 0),
    reserve_price BIGINT CHECK(reserve_price > 0),
    seller BIGINT NOT NULL REFERENCES  users(id),
    leading_bid BIGINT,
    start_time TIMESTAMPTZ NOT NULL DEFAULT now(),
    end_time TIMESTAMPTZ NOT NULL,
    description TEXT,
    state auction_state NOT NULL DEFAULT 'draft',
    last_bid_number INT NOT NULL DEFAULT 0,
    CHECK (reserve_price >= start_price)
);

CREATE TABLE BIDS(
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    amount BIGINT NOT NULL CHECK(amount > 0),
    bidder BIGINT NOT NULL REFERENCES  users(id),
    auction BIGINT NOT NULL REFERENCES auctions(id),
    bid_time TIMESTAMPTZ NOT NULL,
    canceled_at TIMESTAMPTZ,
    bid_number INT NOT NULL,
    UNIQUE(auction, bid_number)

);

CREATE TABLE BID_REQUESTS(
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    idempotency_key TEXT NOT NULL,
    bidder BIGINT NOT NULL REFERENCES users (id),
    auction BIGINT NOT NULL REFERENCES auctions(id),
    amount BIGINT NOT NULL CHECK (amount > 0),
    result JSONB NOT NULL,
    UNIQUE(bidder, idempotency_key)
);

ALTER TABLE auctions
    ADD CONSTRAINT fk_leading_bid
    FOREIGN KEY (leading_bid) REFERENCES bids (id);

-- +goose Down
ALTER TABLE auctions
    DROP CONSTRAINT fk_leading_bid;

DROP TABLE BID_REQUESTS;

DROP TABLE BIDS;

DROP TABLE AUCTIONS;

DROP TABLE USERS;

DROP TYPE auction_state;
