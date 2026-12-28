# System context

Mazad as one box: the people who use it and the external systems it depends on.

```mermaid
---
title: "System context: Mazad"
---
flowchart TB
  seller["<b>Seller</b><br/>[Person]<br/>Someone selling used items they own"]
  buyer["<b>Buyer</b><br/>[Person]<br/>Someone buying used items"]

  mazad["<b>Mazad</b><br/>[Software system]<br/>Online auctions of used goods<br/>between individuals in Tunisia"]

  sms["<b>SMS provider</b><br/>[External system]<br/>Delivers verification codes<br/>(later also notifications) by SMS"]
  payment["<b>Payment provider</b><br/>[External system]<br/>Takes the buyer's payment,<br/>holds it and pays the seller"]
  estimator["<b>AI price estimator</b><br/>[External system]<br/>Estimates a listing's price<br/>from similar past sales"]

  buyer -- "Browses listings, watches auctions live,<br/>bids, pays, rates sellers" --> mazad
  seller -- "Creates and manages listings,<br/>rates buyers" --> mazad

  mazad -- "Sends verification codes" --> sms
  sms -- "Delivers verification codes" --> buyer
  sms -- "Delivers verification codes" --> seller

  mazad -- "Sends completed sales<br/>and estimate requests" --> estimator
  estimator -- "Returns estimates with<br/>the sales they cite" --> mazad

  mazad -- "Starts the winner's payment,<br/>later releases the held money" --> payment
  buyer -- "Enters card details" --> payment
  payment -- "Reports payment results<br/>(may be late, repeated or missing)" --> mazad
  payment -- "Pays out to the seller" --> seller

  classDef person fill:#08427b,stroke:#052e56,color:#ffffff
  classDef system fill:#1168bd,stroke:#0b4884,color:#ffffff
  classDef external fill:#8a8a8a,stroke:#5e5e5e,color:#ffffff
  class seller,buyer person
  class mazad system
  class sms,payment,estimator external
```

Time is not drawn: the auction close, the payment deadline and strikes are triggered by time inside Mazad.
