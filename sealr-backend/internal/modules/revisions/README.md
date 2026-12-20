# Revisions

Storage for the append-only project history.

[Public API](api/api.go). Load and lock a stream, and append an ordered revision inside the caller’s transaction.

The module does not publish or subscribe to asynchronous events.
