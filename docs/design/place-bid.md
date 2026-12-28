# Contract: place a bid

`POST /auctions/{id}/bids`

**Headers:** `Idempotency-Key` (required): new for each bid, reused only on a retry.

**Request**
```json
{ "amount_millimes": 10000 }
```

The amount is the bidder's maximum (FR-4). The bidder isn't in the request: the server takes it from the login.

**Answers**
| Status | When | Body |
|---|---|---|
| 201 | bid accepted, leading or not (FR-5) | `leading`, `visible_price_millimes` |
| 400 | badly formed request: missing key, or an amount that isn't a positive whole number | `message` |
| 401 | not logged in | `message` |
| 404 | the auction doesn't exist | `message` |
| 422 | refused | `reason`, plus the extra fields below |
| 503 | not processed, safe to retry with the same key | `message` |

A retry with the same key gets the original answer, whether it was a 201 or a refused bid (FR-6).

**Reasons for 422**
| Reason | Meaning | Extra fields |
|---|---|---|
| `below_minimum` | the amount is below the minimum bid (A-1) | `visible_price_millimes`, `minimum_bid_millimes` |
| `not_above_own_maximum` | the bidder already leads, and the amount isn't higher than their current maximum (A-13) | `current_maximum_millimes` |
| `auction_not_running` | the auction isn't running, or its end time has passed (FR-10) | none |
| `account_blocked` | the bidder's account is blocked (A-7) | none |
| `phone_not_verified` | the bidder's phone isn't verified (A-9) | none |
| `own_item` | the bidder is the seller (A-8) | none |
| `idempotency_key_reused` | the key was already used for a different bid | none |

`current_maximum_millimes` is only ever sent to the bidder it belongs to (A-15).
