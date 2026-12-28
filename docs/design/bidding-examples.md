# Bidding examples

Worked by hand before the code, to be used as test cases. Amounts are in DT for readability; the code uses millimes (ADR-002). The increment is 5 DT in all examples (A-1).

How the price is calculated after an accepted bid or a cancellation:
1. **Leader:** the highest active maximum. In a tie, the lowest bid number (FR-2).
2. **Price:** the best active maximum from any other bidder plus the increment, capped at the leader's maximum (A-12). With a single bidder, the start price.
3. **Reserve:** if the leader's maximum is at or above the reserve and the price is below it, the price rises to the reserve (A-14).

## Example 1: outbidding, raising and ties

Start price 100, no reserve.

| # | Bid | Accepted? | Leader | Price | Why |
|---|---|---|---|---|---|
| 1 | Ali, max 100 | yes | Ali | 100 | single bidder: the start price |
| 2 | Sara, max 150 | yes | Sara | 105 | 100 + 5 |
| 3 | Omar, max 200 | yes | Omar | 155 | 150 + 5 |
| 4 | Sara, max 180 | yes | Omar | 185 | accepted but not leading: 180 + 5 |
| 5 | Omar, max 250 | yes | Omar | 185 | raising your own maximum doesn't change the price (A-13) |
| 6 | Mona, max 250 | yes | Omar | 250 | tie: Omar was first; 250 + 5 is capped at 250 |
| 7 | Karim, max 252 | no, `below_minimum` | Omar | 250 | the minimum is 255 |

## Example 2: reserve

Start price 100, reserve 200.

| # | Bid | Accepted? | Leader | Price | Reserve met? | Why |
|---|---|---|---|---|---|---|
| 1 | Ali, max 150 | yes | Ali | 100 | no | single bidder: the start price |
| 2 | Sara, max 250 | yes | Sara | 200 | yes | 150 + 5 = 155, raised to the reserve |
| 3 | Omar, max 190 | no, `below_minimum` | Sara | 200 | yes | the minimum is 205 |
| 4 | Omar, max 230 | yes | Sara | 235 | yes | 230 + 5 |

## Example 3: late bids (soft close)

The auction ends at 20:00:00. A bid extends it only if it is processed in the last 2 minutes and changes the price or the leader. The new end time is the time of that bid plus 2 minutes (FR-8).

| # | Processed at | What happens | Accepted? | End time after | Why |
|---|---|---|---|---|---|
| 1 | 19:57:30 | Sara takes the lead | yes | 20:00:00 | not in the last 2 minutes |
| 2 | 19:59:00 | Omar takes the lead | yes | 20:01:00 | 19:59:00 + 2 minutes |
| 3 | 20:00:30 | Omar raises his own maximum | yes | 20:01:00 | the price and the leader don't change |
| 4 | 20:01:01 | Mona bids, high enough to lead | no, `auction_not_running` | 20:01:00 | processed after the end time (FR-10) |

## Example 4: blocked bidders

Continues from example 1, after row 7. All of a blocked bidder's bids are cancelled (FR-3). The active bids are Ali 100, Sara 150, Omar 200, Sara 180, Omar 250 and Mona 250.

| # | What happens | Leader | Price | Why |
|---|---|---|---|---|
| 1 | Omar is blocked | Mona | 185 | the best other maximum is Sara's 180: 180 + 5 |
| 2 | Mona is blocked | Sara | 105 | Sara doesn't bid against herself; the best other maximum is Ali's 100: 100 + 5 |

The price goes down here. This is the only exception INV-2 allows.
