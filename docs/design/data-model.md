# Data model: Mazad

All amounts are in millimes (ADR-002).

## Tables

**users**:
| Column | Type | Notes |
|---|---|---|
| id | BIGINT | primary key |
| email | text | user email |
| password_hash | text | hashed password of the user |
| phone_number | text | user phone number |
| blocked | bool | is the user blocked from bidding (Phase 5: calculated from a strikes table) |
| phone_verified | bool | is the user's phone verified |

**auctions**:
| Column | Type | Notes |
|---|---|---|
| id | BIGINT | primary key |
| visible_price | BIGINT | the price everyone sees (A-12); equals start_price when there are no bids |
| start_price | BIGINT | start_price of the auction |
| reserve_price | BIGINT | the seller's minimum price to sell, empty if there is no reserve (A-11) |
| seller | BIGINT | ref(users) the user who put up the auction |
| leading_bid | BIGINT | ref(bids) the bid winning right now, empty if there are no bids; its bidder is the leader |
| start_time | TIMESTAMPTZ | the start time of the auction |
| end_time | TIMESTAMPTZ | the current end time of the auction, a late bid can move it (FR-8) |
| description | text | description on the item |
| state | ENUM | state of the auction: draft, running, sold, unsold, cancelled (FR-11) |
| last_bid_number | INT | the last number given to a bid, starts at 0, never goes down |

**bids**:
| Column | Type | Notes |
|---|---|---|
| id | BIGINT | primary key |
| amount | BIGINT | the bidder's maximum (FR-4) |
| bidder | BIGINT | the bidding user ref(users) |
| auction | BIGINT | what item is being bid on ref(auctions) |
| bid_time | TIMESTAMPTZ | the moment the bid is processed |
| canceled_at | TIMESTAMPTZ | the moment the bid is canceled, empty if active |
| bid_number | INT | place in the processing order, the lowest wins a tie (FR-2) |

**bid_requests**:
| Column | Type | Notes |
|---|---|---|
| id | BIGINT | primary key |
| idempotency_key | text | idempotency key |
| bidder | BIGINT | ref(users) |
| auction | BIGINT | ref(auctions) the auction in the request |
| amount | BIGINT | the maximum in the request, even if the bid was rejected |
| result | JSONB | result of the bid in json |

## Rules the database enforces

- One outcome per bid request (FR-6): `UNIQUE(bidder, idempotency_key)` on bid_requests.
- No two bids share a place in the order (FR-1): `UNIQUE(auction, bid_number)` on bids.
- Amounts are positive: `CHECK` that amount, visible_price, start_price and reserve_price are > 0.
- The reserve is at least the start price (A-4): `CHECK (reserve_price >= start_price)`.

## Rules the code enforces, under the lock

If the bidder and key already exist in bid_requests:
- same auction and amount: return the saved result (FR-6);
- different auction or amount: refuse, the key was reused for another bid.

A bid is accepted only if:
- The auction is running and its end time hasn't passed (FR-10, FR-11).
- The bidder's account isn't blocked (A-7).
- The bidder's phone is verified (A-9).
- The bidder isn't the seller (A-8).
- The bid is high enough:
  - no bids yet: at least the start price (A-1);
  - someone else leads: at least the visible price plus the increment (A-1);
  - the bidder already leads: higher than their current maximum (A-13).
