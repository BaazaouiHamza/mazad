# ADR-001: Processing order

**Status:** Accepted  
**Date:** 2026-12-26

## Context

Two buyers can bid on the same auction at the same time. Both bids read "price 100, leader Ali" and decide from that. The second save overwrites the first, so Sara's bid is lost (a lost update). The price is saved as 105 DT instead of 155 DT, so the seller loses 50 DT. FR-1 requires that the bids, cancellations and close of one auction are processed one at a time. We expect about 5 bids per second on a hot auction in its last minute.

## Options considered

**A. Lock.** The first bid locks the auction, and the others wait and go in turn. Each bid is processed once. Drawback: the last one waits the longest. At 5 ms per bid (an estimate), the 20th finishes after about 100 ms.

**B. Version check.** Each bid reads the auction's version and saves only if it hasn't changed. If it has, the bid must read again and retry. This works well when conflicts are rare. Drawback: on a hot auction, 20 bids can need up to 210 attempts, and an unlucky bid can keep losing.

**C. Single writer.** Each auction's bids go to one goroutine, which handles them in turn. This is fast, with no waiting on database locks. Drawback: with two copies of the core, each has its own goroutine and doesn't know about the other's bids, so lost updates come back. Fixing that means routing every bid for an auction to the same copy, and moving ownership safely after a crash.

## Decision

We choose the lock because bids on a hot auction conflict often. With the lock, each bid waits its turn and does its work once, while the version check can need up to 210 attempts for 20 bids, and an unlucky bid can keep losing. Unlike the single writer, the lock works with two copies of the core without routing bids to a particular copy.

Rules that follow from this:
- Lock the auction before reading it.
- Make no external calls while holding the lock.
- Read the database's real clock (`clock_timestamp()`), after getting the lock.
- Answer "accepted" only after the commit.
- The close takes the same lock, then checks the state and the end time again.
- A bid waits at most 2 seconds for the lock.
- Each accepted bid takes the auction's next number while holding the lock. This number, not the time, defines the order.

## Consequences

**Better:**

- No lost updates: the price, leader and history always agree (INV-1).
- It works with several copies of the core, with no extra system to run.

**Worse:**
- Bids on the same auction wait in line. At an estimated 5 ms each, more than about 60 at once would miss the 300 ms target (NFR-4). This is unlikely at 5 bids per second, so we accept it for v1.
- A bid that waits more than 2 seconds for the lock gets a server error and is not saved. Near the end of an auction, the buyer may not have time to retry.

## Revisit if

- p99 bid acknowledgement above 300 ms
