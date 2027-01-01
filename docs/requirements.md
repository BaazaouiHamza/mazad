# Mazad: requirements

<!--
How to write this doc:
- WHAT must be true, never HOW. If a sentence names a tool or pattern, it belongs in an ADR.
- Give every requirement an ID: FR-n (functional), INV-n (invariant), NFR-n (non-functional).
- Make each one testable. Use MUST / SHOULD / MAY (RFC 2119).
- Tag each one v1 or later.
- Keep it to 3–5 pages. All numbers are lab results.
-->

## 1. Purpose and context

<!-- What is Mazad, who is it for (used goods, Tunisia, DT), and what is it not? The learning-project framing. -->
- **What:** auctions of single used items between individuals, with prices in DT.
- **Who:** buyers and sellers in Tunisia.
- **What it is not:** no businesses, no fixed-price sales, no multi-quantity listings.
- **Framing:** a learning project and production-grade design exercise. Payments and SMS are simulated, and every number is a lab result.

## 2. Actors

<!-- Actors are outside the system boundary: people, external systems, and time. Internal components (services, jobs) are design choices and belong in ADRs. -->

**Humans**
- **Buyer:** browses listings, bids (manually or automatically), pays, rates the seller. (v1)
- **Seller:** creates listings, receives payment, rates the buyer. (v1)
- **Moderator/admin:** reviews reported listings and accounts. (later)

**External systems**
- **SMS provider:** delivers verification codes (and later notifications) by SMS. Simulated in the lab.
- **Payment provider:** takes the buyer's payment and reports the result to Mazad. The result may arrive late, more than once, or not at all. Simulated in the lab.
- **AI price estimator:** estimates a listing's price from past sales. It sits outside the boundary so that auctions never depend on it: Mazad must keep working when it is slow, wrong or down.

**Time**
- **Time:** triggers behaviour that no person starts: auction close, the payment deadline, strikes.

## 3. Assumptions (eBay rules)

<!-- Pure product rules, one line each, no debate: increment table, payment window, strikes, durations, conditions, reserve visibility, ratings timing... -->
**A-1: Minimum bid increment.** A new bid must be at least the current price
plus the increment for the current price's band (the price *before* the new bid):

| Current price      | Minimum increment |
|--------------------|-------------------|
| 0 – under 50 DT    | 1 DT              |
| 50 – under 500 DT  | 5 DT              |
| 500 – under 1,000 DT | 10 DT           |
| 1,000 – under 5,000 DT | 25 DT         |
| 5,000 DT and above | 50 DT             |

The first bid may equal the start price. Source: original decisions, eBay-style bands adapted to DT.

**A-2: Listing durations.** The seller chooses a duration of 1 to 7 whole days.

**A-3: Item conditions.** New, like new, used, for parts.

**A-4: What a listing has.**
- a title (up to 80 characters);
- 1 to 12 photos;
- a category (**open:** fixed list or free text, see section 9);
- a condition (A-3);
- a description;
- a start price (at least 1 DT);
- an optional reserve price (at least the start price, A-11);
- a duration (A-2).

**A-5: Who sells.** Individuals selling used goods; businesses are out of scope.

**A-6: Payment window.** The winner has 48 hours from the auction's end time to pay. The window starts at the end time, not when the close is processed, so a late close never shortens it.

**A-7: Strikes.** Not paying within the window gives the buyer a strike. 3 active strikes block the account from bidding. A strike expires after 12 months. (Effect on the account's active automatic bids: see 4.4.)

**A-8: Bids.** Bids are binding and can't be withdrawn. Sellers can't bid on their own items.

**A-9: Verification.** A verified phone number is required to bid or sell.

**A-10: Ratings.** After each completed sale, buyer and seller can rate each other, within 60 days of the sale.

**A-11: Reserve price.** Optional. Buyers see whether a listing has a reserve and whether it has been met, never its amount. (What happens when an auction closes below the reserve: see 4.6.)

**A-12: Automatic bidding price.** Each bidder sets a maximum. The visible price is the second-highest maximum plus the increment for that amount's band (A-1), capped at the leader's own maximum. With a single bidder, the price is the start price. (Equal maximums: see 4.4.)

**A-13: Raising your own maximum.** The leader's new maximum must be higher than their current one; an equal or lower one is rejected, because bids are binding (A-8). When the leader raises their maximum, the visible price doesn't change, except as A-14 requires.

**A-14: Reserve and automatic bidding.** When the leader's maximum is at or above the reserve and the price is below it, the price rises to the reserve.

**A-15: Bid visibility.** Bidders' maximums are never shown to others. Bid history shows amounts and times, with each bidder shown under a pseudonym.


## 4. Functional requirements

<!-- Group by capability. State design-shaping decisions as rules (tie-breaking, anti-sniping formula, seller cancellation, blocked accounts' active bids...). -->

### 4.1 Accounts

### 4.2 Listings

### 4.3 Auction lifecycle

**FR-11: Auction states (v1).** An auction is in exactly one of these states at any time:

| State | Entered by | Bids accepted? |
|---|---|---|
| Draft | the seller saves a listing | no |
| Running | the seller publishes it; it starts at publication (no scheduled start) | yes |
| Closed: sold | time, at the current end time, with the reserve met or no reserve (FR-9) | no |
| Closed: unsold | time, with no bids or the reserve not met (FR-9) | no |
| Cancelled | the seller, within FR-13's limits | no |

Closed and cancelled are final (INV-6). What follows a sale (awaiting payment, paid, unpaid) belongs to 4.7.

**FR-12: Editing a running listing (v1).** Before the first bid, the seller may edit a running listing. After the first bid, its details are locked; the seller may only add to the description. Bidders always bid on what they saw. (eBay default.)

**FR-13: Seller cancellation (v1).** eBay's rule:
- no bids: the seller may cancel at any time while it is running;
- bids, and more than 12 hours before the current end time: the seller may cancel; all bids are cancelled, there is no winner, and no bidder is obliged to buy;
- bids, and 12 hours or less before the current end time: the seller may not cancel.

A cancellation is an entry in the auction's processing order (FR-1): a cancellation and a bid arriving together have exactly one result. A cancellation processed after the current end time MUST be rejected, like a bid (FR-10).

### 4.4 Bidding (manual and automatic)

**FR-1: Single processing order (v1).** Mazad MUST process the bids, bid cancellations (FR-3), seller cancellations (FR-13) and close (FR-9) of one auction in a single order: no two of them on the same auction are processed at the same time. Bids on different auctions need no order between them.

**FR-2: Ties (v1).** When two maximums are equal, the one Mazad processed first (FR-1) MUST lead. "Earlier" means Mazad's processing order, never the client's clock or the arrival time. Known trade-off: bidders with lower network latency get a small advantage.

**FR-3: Blocked accounts' bids (v1).** When an account is blocked (A-7), Mazad MUST cancel its automatic bids on every running auction. Each cancellation is an entry in that auction's processing order (FR-1). After a cancellation, Mazad MUST recalculate the leader and the price by applying A-12 and A-14 to the remaining maximums:
- if no bids remain, the price returns to the start price and there is no leader;
- the reserve status may go back from "met" to "not met" (A-11).

Trade-off: the visible price may go down (INV-2). Chosen so that nobody pays more than their own maximum (INV-3) and a blocked account can't win.

**FR-4: One kind of bid (v1).** Every bid is a maximum (as on eBay). There are no exact bids: an amount the user types, including the minimum next bid, is their maximum, and Mazad bids for them only as much as needed (A-12). One incoming bid MUST produce at most one price change, computed directly with A-12, never as a chain of single-increment bids.

**FR-5: Bid outcomes (v1).** Every bid MUST get exactly one of two outcomes:
- **Accepted:** the bid has its place in the processing order (FR-1) and is binding (A-8). The response says whether the bidder now leads, and the visible price after this bid. A bid that is outbid at once by an existing maximum is still accepted, not leading.
- **Rejected,** with a reason: below the minimum (A-1), not higher than your current maximum (A-13), auction not running, account blocked (A-7), seller's own item (A-8), phone not verified (A-9). A rejected bid has no effect on the auction.

Mazad MUST answer "accepted" only once the bid can no longer be lost (INV-4).

**FR-6: Retries (v1).** If a client resends the same bid (for example after a timeout), Mazad MUST recognise it as the same bid: it MUST NOT create a second bid, and it MUST return the original outcome.

**FR-7: Amounts (v1).** Every amount (prices, maximums, reserves, increments, payments) is in DT with millime precision (1 DT = 1,000 millimes), the currency's smallest unit, as eBay uses cents. All amounts MUST be exact: no rounding anywhere, in storage, calculation or display. Increments stay whole DT (A-1), so a price such as 124.456 DT is valid.

### 4.5 Anti-sniping

**FR-8: Soft close (v1).** If an accepted bid changes the visible price or the leader, and Mazad processes it in the last 2 minutes before the auction's current end time, Mazad MUST move the end time so that 2 minutes remain after that bid.
- **Trigger:** only a bid that changes the price or the leader. A rejected bid never extends the auction. A leader raising their own maximum (A-13) doesn't either, unless the raise reaches the reserve and moves the visible price (A-14). So every extension follows a change other bidders can see.
- **"In the last 2 minutes"** is decided by processing order (FR-1, FR-2), never by the client's clock. The extension is part of that bid's entry in the order.
- **No cap** on extensions. Each extension needs a real price increase of at least one increment (A-1), which is binding (A-8), so bidding wars end on their own. Consequence: the final end time can't be known in advance.

Product defaults: 2-minute window, 2-minute extension. eBay has no soft close (hard close, sniping allowed); this is a deliberate Mazad choice.

### 4.6 Auction close

**FR-9: Close outcome (v1).** When an auction closes, the winner is the leader after the last bid processed before the current end time (FR-1, FR-8), and the sale price is the visible price at that point. The outcome is one of:
- **Sold:** at least one bid, and the reserve was met or there was none.
- **Unsold:** no bids, or the reserve was not met. No winner, and no bidder is obliged to buy (as on eBay). The seller may relist, or make a second-chance offer (4.7).

**FR-10: Bids after the end (v1).** A bid that Mazad processes at or after the auction's current end time MUST be rejected ("auction not running", FR-5), even if the client sent it earlier. Closes OD-3.

The winner is fixed at the end time, whenever the close itself runs (INV-5). How quickly the close happens only affects the announcement: see NFR in 6.1.

### 4.7 After the auction (payment, escrow, strikes, second-chance offer)

<!-- Stub: detailed in Phase 5 (events and distributed correctness). Open points to settle then. -->
- **Payment (later):** the winner pays within the window (A-6) through the payment provider, whose results may arrive late, twice or never (section 2).
- **Escrow (later):** simulated. Still needs a timeout and a dispute path.
- **Strikes (later):** issued automatically when the window expires (A-7); blocking triggers FR-3.
- **Second-chance offer (later):** after an unsold or unpaid auction (FR-9). Still open: at what price, and is it binding on the bidder?
- **Blocked winner (later):** see OD-4.

### 4.8 Notifications

<!-- Note from FR-3 (later): a bidder who becomes the leader again after a cancellation should be told. -->

### 4.9 Real-time updates

<!-- Note from FR-3: watchers must be able to see the price go down, not only up. -->
<!-- Note from FR-8: watchers' countdowns must follow the current end time, which can move. -->

### 4.10 Ratings

### 4.11 Search

### 4.12 AI v1: price estimation

## 5. Invariants

<!-- What must ALWAYS be true, whatever the concurrency, crashes or retries? Think: winners, prices, timing after close, money, acknowledged bids. Each becomes a Phase 1 test and a Phase 8 drill. -->

**INV-1: One order, one story (v1).** For every auction, the leader, the visible price, the bid history and the winner MUST all agree with the single processing order of FR-1. No view of the auction may show a different order or a different leader for the same sequence of bids.

**INV-2: The price only goes up (v1).** The visible price of an auction MUST never decrease, with one exception: a recalculation after bids are cancelled because an account was blocked (FR-3). Any other decrease is a bug.

**INV-3: Nobody pays more than their maximum (v1).** The visible price MUST never exceed the current leader's maximum (A-12).

**INV-4: An acknowledged bid is never lost (v1).** Once Mazad has answered "accepted" (FR-5), the bid MUST survive any crash or restart, keep its place in the processing order, and appear in the bid history.

**INV-5: Close on the current end time (v1).** An auction MUST never close before its current end time (FR-8), and once it has closed, no bid MUST be accepted for it.

**INV-6: Final states are final (v1).** An auction is in exactly one state at any time (FR-11). Once closed (sold or unsold) or cancelled, no bid, cancellation or close MUST ever move it to another state.

## 6. Non-functional requirements

### 6.1 Latency

<!-- Bid acknowledgement, watcher update freshness, notification delay. -->

**NFR-1: Close delay (v1).** An auction SHOULD be closed (outcome recorded, winner and seller informable) within 5 seconds of its current end time. Correctness MUST NOT depend on this delay: the outcome is fixed at the end time (FR-9, INV-5). Lab target.

**NFR-4: Bid acknowledgement (v1).** 99% of bids SHOULD get their outcome (FR-5) within 300 ms (p99 ≤ 300 ms). Lab target.

Other latency targets are set elsewhere: watcher updates ≤ 1 s and notifications ≤ 1 minute (NFR-2), close ≤ 5 s (NFR-1).

### 6.2 Scale (design target vs lab-verified)

**NFR-5: Scale (v1).** The design targets are those of section 7 (1M users, 100k running auctions, a 10,000-watcher hot auction). The lab verifies only:
- the bidding invariants (INV-1 to INV-5) under hundreds of concurrent bids (Phase 1);
- one hot auction with 10,000 simulated watchers and hundreds of bids in its last minute (Phase 6).

1M users is a design target only, never claimed as measured.

### 6.3 Consistency

<!-- Where must it be strongly consistent? Where is eventual OK, and how stale is acceptable? -->

**NFR-2: Consistency per item (v1).** Strong consistency only where money and the outcome depend on it; everything else may lag (the "BASE" principle described by eBay engineers). Lags are lab targets.

| Item | Model | Acceptable lag |
|---|---|---|
| Leader and price when a bid is processed | Strong | none (FR-1, INV-1) |
| Close outcome | Strong | none (FR-9, INV-5) |
| Price watchers see | Eventual | SHOULD be ≤ 1 s |
| Bid history | Eventual, never contradicting the processing order (INV-1) | a few seconds |
| Search results | Eventual | ≤ 1 minute |
| AI price estimate | Eventual, or missing | minutes |
| Notifications | Eventual, never lost | ≤ 1 minute |

### 6.4 Availability

<!-- What must keep working when AI, notifications or payments are down? -->

**NFR-3: Degraded modes (v1).** The bid path MUST depend only on what it strictly needs. When a dependency is down:

| Down | Must keep working | May stop |
|---|---|---|
| AI price estimator | everything | estimates are not shown |
| Search | auction pages, bidding, close | finding auctions through search |
| Notifications | bidding, close | messages are delayed, then delivered; never lost |
| SMS provider | bidding by already verified users | new verifications |
| Payment provider | bidding, close | payments wait (see OD-5) |

### 6.5 Durability (RPO / RTO)

**NFR-6: Durability (v1).**
- **RPO = 0 for acknowledged bids and close outcomes:** none may be lost (INV-4).
- **RTO ≤ 1 hour** to recover from a lost database, measured in the Phase 8 restore drill. Lab target.

### 6.6 Security

<!-- Later: detailed in Phase 9 (security baseline). Already required: verified phone to bid or sell (A-9). -->

### 6.7 Observability

<!-- Bidding SLI (from FR-5; answers open question 6): a "good" event is any correct answer within the latency target (6.1): accepted and leading, accepted and outbid, or correctly rejected. Only server errors and timeouts are bad. Targets are set in Phase 7. -->

### 6.8 Cost (LLM budget)

<!-- Later: set in Phase 4 (AI v1), with a token and cost budget per task. -->

### 6.9 Constraints

<!-- 16 GB laptop (WSL2), emulated cloud, lab traffic only. -->

- One Windows 11 laptop with about 16 GB of RAM (Docker on WSL2): the stack runs in profiles, not all at once.
- Emulated cloud only (see the floci-gcp test); a few hours against a real cloud at most.
- Simulated traffic, payments and SMS. Every measured number is a lab result.

## 7. Capacity estimates

<!-- Rough math from the scale targets: bids/s (average and hot-auction last minute), fan-out messages/s, storage per year. Show your working. -->

Design targets, not lab-verified numbers. Orders of magnitude only.

**Assumptions**
- 1M registered users, 10% active per day (100k daily active users).
- 100k auctions running at once, average duration 5 days (A-2 allows 1–7).
- 10 bids per auction over its life.
- Peak traffic is 5× the daily average (one time zone: evenings concentrate traffic and auction ends).
- Hot auction: 10,000 watchers, 300 bids in its last minute.
- About 200 bytes per stored bid; about 6 photos of about 500 KB per listing.

**Estimates**

| # | Quantity | Working | Result |
|---|---|---|---|
| 1 | New listings per day | 100,000 ÷ 5 days | 20,000/day |
| 2 | Auctions closing per day | same as row 1 at steady state | 20,000/day |
| 3 | Bids per day | 20,000 × 10 | 200,000/day |
| 4 | Average bids per second | 200,000 ÷ 86,400 | about 2/s |
| 5 | Peak bids per second | row 4 × 5 | about 10/s |
| 6 | Peak closes per second | 20,000 ÷ 86,400 × 5 | about 1/s |
| 7 | Hot auction: bids per second in the last minute | 300 ÷ 60 s | 5/s |
| 8 | Hot auction: messages to watchers per second | row 7 × 10,000 | 50,000/s |
| 9 | Bid storage per year | 200,000 × 365 × 200 B ≈ 7.3×10⁷ × 200 B | about 15 GB/year |
| 10 | Photo storage per year | 20,000 × 365 × 6 × 500 KB | about 22 TB/year |

**Conclusions**
1. **Real-time fan-out sizes the system, not bidding.** About 10 bids/s at peak is easy for one ordinary database server. 50,000 messages/s to 10,000 open connections on one hot auction is the load that forces design decisions (several real-time gateway instances, fan-out between them, possibly coalescing updates). See Phase 6.
2. **The bid path's challenge is correctness under contention, not volume.** All bids on a hot auction are processed one at a time (FR-1), so the design problem is that single ordering point per auction.
3. **No sharding.** At about 15 GB a year and about 10 writes per second, bid data fits on one database server for years. Revisit only if the numbers grow by orders of magnitude. → ADR.
4. **Throughput is not a reason for Kafka.** About 10 bid events per second could be carried by a database table. If an event log is used, its ADR must cite other reasons (decoupling consumers from the bid path, a replayable history, ordering per auction). → ADR (Kafka vs Redpanda).
5. **Photos dominate storage** (about 22 TB vs about 15 GB a year). Photos go in object storage; the database stores only each photo's object key, not a full URL.

## 8. Out of scope for v1

- Businesses as sellers, multi-quantity listings, fixed-price sales (section 1).
- Real payments and real SMS: both simulated (section 2).
- Legal and compliance work (e-commerce law, data protection, identity checks).
- Moderation tools (moderator/admin is "later", section 2).
- Detailed payment, escrow, strike and second-chance flows (4.7, Phase 5).
- Multiple regions.

## 9. Open decisions

<!-- Decisions still open. Once decided: a product or design-shaping rule becomes an assumption (A-n) or FR in this doc, and the entry is marked "Decided: see FR-n". A technical decision (the HOW) gets an ADR, and the entry is marked "→ ADR-00X". -->

- **OD-1: Categories.** Fixed list or free text (A-4)? AI v1 filters similar sales by category.
- **OD-2: Bid times in history.** A-15 shows bid times. Must the shown times never contradict the processing order (FR-1), or is history sorted by order with approximate times?
- **OD-3: Bids at the close.** ~~A bid sent before the scheduled close but processed after it: rejected or accepted?~~ Decided: rejected (FR-10).
- **OD-4: Blocked account that already won.** An account is blocked while it has won another auction and that payment window (A-6) is still open. Does the sale stand? (4.7)
- **OD-5: Payment provider outage during the window.** The provider is down for part of a winner's 48-hour window (A-6). Does the winner still get a strike (A-7) when it expires, or does the window pause or extend? (4.7, Phase 5)

## 10. Glossary

<!-- Automatic bid, reserve price, anti-sniping, shill bidding, escrow, strike... Add terms as they come up. -->

- **Maximum (automatic bid):** the most a bidder is willing to pay. Every bid is a maximum (FR-4); Mazad bids for them only as much as needed (A-12).
- **Visible price:** the current price everyone sees (A-12), not any bidder's maximum.
- **Leader:** the bidder who would win if the auction ended now.
- **Processing order:** the single order in which Mazad processes an auction's bids and cancellations (FR-1). It defines "earlier".
- **Reserve price:** the seller's hidden minimum for a sale (A-11, A-14).
- **Sniping:** bidding in the last seconds so others can't respond.
- **Soft close (anti-sniping):** moving the end time after a late bid that changes the price or leader (FR-8).
- **Strike:** a penalty for not paying in time; 3 active strikes block bidding (A-7).
- **Second-chance offer:** an offer to a non-winning bidder after an unsold or unpaid auction (4.7).
- **Shill bidding:** bidding by or for the seller to push the price up (AI v2).
- **Millime:** 1/1,000 of a Tunisian dinar (DT), the smallest unit of every amount (FR-7).
