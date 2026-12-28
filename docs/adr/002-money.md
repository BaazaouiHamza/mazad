# ADR-002: Money

**Status:** Accepted  
**Date:** 2026-12-26

## Context

FR-7 requires every amount to be exact, down to the millime (1 DT = 1,000 millimes). Floating-point numbers can't represent most decimal amounts exactly: `0.1 + 0.2` gives `0.30000000000000004`. If two buyers both bid 124.456 DT but one amount is off by a tiny fraction, Mazad sees two different maximums instead of a tie. The later bid could then lead, although FR-2 says the first one processed must lead.

## Options considered

- **A. Float:** easy, but inaccurate, especially during tied bidding.
- **B. Decimal:** exact and readable, but needs a library to work with in Go.
- **C. Whole millimes:** exact, fast and simple to compare, but less readable.

## Decision

We choose whole millimes because they are exact like decimal, but need no library: Go and Postgres both handle whole numbers natively. Mazad only adds and compares amounts, so nothing ever needs rounding. Float is ruled out by FR-7.

Rules that follow from this:
- Store amounts as `BIGINT` in Postgres.
- Use a `Millimes` type based on `int64` in Go.
- Name the field `amount_millimes` in the API.
- Convert dinars to millimes as text, never with floats, and only in the web app.
- The API refuses any amount that isn't a positive whole number.

## Consequences

**Better:**
- Exact and simple to compare.

**Worse:**
- Less readable: 124.456 DT is stored as `124456`.
- Confusing dinars with millimes gives a 1,000× mistake. The `Millimes` type and the field name reduce this risk.

## Revisit if

- A percentage fee is added: it would need a rounding rule.
