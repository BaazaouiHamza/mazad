# Containers: Mazad

Mazad opened up: what runs and what stores data inside it. The three databases are separate databases on one Postgres server.

```mermaid
---
title: "Containers: Mazad"
---
flowchart TB

  seller["<b>Seller</b><br/>[Person]<br/>Someone selling used items they own"]
  buyer["<b>Buyer</b><br/>[Person]<br/>Someone buying used items"]

  subgraph mazad["Mazad"]
    web["<b>Web app</b><br/>[Container: browser app]<br/>Lets people buy and sell items"]
    core["<b>Auction core</b><br/>[Container: Go service]<br/>Listings, bidding, close, accounts"]
    gateway["<b>Real-time gateway</b><br/>[Container: Go service]<br/>Pushes live price and end-time<br/>updates to watchers"]
    notifier["<b>Notifications worker</b><br/>[Container: Go service]<br/>Sends outbid, won and<br/>payment notifications"]
    payments["<b>Payments service (Phase 5)</b><br/>[Container: Go service]<br/>Runs the payment and escrow flow<br/>with the payment provider"]
    coreDb[("<b>Core database</b><br/>[Container: Postgres database]<br/>Listings, bids, accounts<br/>and the event outbox")]
    paymentsDb[("<b>Payments database</b><br/>[Container: Postgres database]<br/>Payments and escrow")]
    notificationsDb[("<b>Notifications database</b><br/>[Container: Postgres database]<br/>Notifications already sent")]
    eventLog[("<b>Event log</b><br/>[Container: event log, Kafka-compatible]<br/>Bids, closes, sales,<br/>estimate requests and estimates")]
    photos[("<b>Photo storage</b><br/>[Container: object storage]<br/>Listing photos")]
  end

  sms["<b>SMS provider</b><br/>[External system]<br/>Delivers verification codes<br/>and notifications by SMS"]
  paymentProvider["<b>Payment provider</b><br/>[External system]<br/>Takes the buyer's payment,<br/>holds it and pays the seller"]
  estimator["<b>AI price estimator</b><br/>[External system]<br/>Estimates a listing's price<br/>from similar past sales"]

  %% People
  buyer -- "Browses, watches live, bids,<br/>pays, rates sellers<br/>[HTTPS]" --> web
  seller -- "Creates and manages listings,<br/>rates buyers<br/>[HTTPS]" --> web

  %% Web app
  web -- "Browses, bids, manages listings,<br/>pays, requests upload URLs<br/>[HTTPS, JSON]" --> core
  web -- "Receives live price and<br/>end-time updates<br/>[WebSocket]" --> gateway
  web -- "Uploads photos (signed URL)<br/>and displays them<br/>[HTTPS]" --> photos

  %% Auction core
  core -- "Reads and writes listings,<br/>bids, accounts, outbox<br/>[SQL]" --> coreDb
  core -- "Publishes events from the outbox,<br/>reads estimates<br/>[Kafka protocol]" --> eventLog
  core -- "Sends verification codes<br/>[HTTPS]" --> sms

  %% Consumers of the event log
  gateway -- "Reads bid, extension<br/>and close events<br/>[Kafka protocol]" --> eventLog
  notifier -- "Reads events to notify about<br/>[Kafka protocol]" --> eventLog
  notifier -- "Records notifications sent<br/>[SQL]" --> notificationsDb
  notifier -- "Sends notifications<br/>[HTTPS]" --> sms
  estimator -- "Reads completed sales and<br/>estimate requests, publishes estimates<br/>[Kafka protocol]" --> eventLog

  %% SMS delivery
  sms -- "Delivers codes and notifications" --> buyer
  sms -- "Delivers codes and notifications" --> seller

  %% Payments (Phase 5)
  core -. "Asks for the winner's payment<br/>(Phase 5)" .-> payments
  payments -. "Reports payment outcomes<br/>(Phase 5)" .-> core
  payments -. "Reads and writes payments<br/>and escrow [SQL]" .-> paymentsDb
  payments -. "Starts payments,<br/>releases held money [HTTPS]" .-> paymentProvider
  paymentProvider -. "Reports payment results<br/>(may be late, repeated or missing)" .-> payments
  buyer -. "Enters card details" .-> paymentProvider
  paymentProvider -. "Pays out" .-> seller

  classDef person fill:#08427b,stroke:#052e56,color:#ffffff
  classDef container fill:#438dd5,stroke:#2e6295,color:#ffffff
  classDef external fill:#8a8a8a,stroke:#5e5e5e,color:#ffffff
  class seller,buyer person
  class web,core,gateway,notifier,payments,coreDb,paymentsDb,notificationsDb,eventLog,photos container
  class sms,paymentProvider,estimator external
```

How to read it:
- Each arrow starts at whoever starts the interaction. Services pull from the event log, so consumer arrows point at the log.
- Dashed arrows are Phase 5. Whether the core and payments talk directly or through the event log is decided in the payment saga ADR (orchestration vs choreography).
- The close runs inside the auction core. How two instances avoid closing the same auction is an ADR (open question 7).
