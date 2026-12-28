# Mazad

Mazad is an online auction platform for used goods in Tunisia. People list items they no longer need, and buyers bid on them until the auction ends.

> **Status:** the design is done and the bidding core is in progress. This is a learning project: payments and SMS are simulated, and any measured numbers are lab results.

## Architecture

```mermaid
flowchart LR
  web[Web app] --> core[Auction core]
  web --> gateway[Real-time gateway]
  core --> db[(Postgres)]
  core --> log[(Event log)]
  gateway --> log
  notifier[Notifications worker] --> log
  estimator[AI price estimator] --> log
```

- **Auction core (Go):** listings, bidding and closing auctions.
- **Real-time gateway (Go):** sends live prices to people watching an auction.
- **Notifications worker (Go):** tells people they were outbid or have won.
- **AI price estimator:** estimates a price from similar past sales. Bidding never depends on it.

A payments service is planned for later. See the [full container diagram](docs/architecture/containers.md).

## Key design decisions

- **One bid at a time per auction.** Each bid locks its auction's row, so two simultaneous bids can't overwrite each other. ([ADR-001](docs/adr/001-processing-order.md))
- **Exact money.** Amounts are whole millimes, never floats. ([ADR-002](docs/adr/002-money.md))
- **Safe retries.** Sending the same bid twice never creates a second bid. ([Contract](docs/design/place-bid.md))
- **Automatic bidding and soft close.** Mazad bids for you up to your maximum, and a late bid extends the auction. ([Worked examples](docs/design/bidding-examples.md))

## Documentation

- [Requirements](docs/requirements.md)
- [System context](docs/architecture/context.md)
- [Data model](docs/design/data-model.md)
