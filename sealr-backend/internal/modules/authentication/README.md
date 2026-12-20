# Authentication

Signed request checks, nonce consumption, and browser password exchange.

[Public API](api/api.go). Verify requests, consume proofs through a nonce ledger, and run the OPAQUE exchange.

The module does not publish or subscribe to asynchronous events.
