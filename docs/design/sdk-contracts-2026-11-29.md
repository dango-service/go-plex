# Library response contract

JSON-returning requests reject an empty/whitespace body. MediaContainer decoding
requires a non-null MediaContainer envelope. A valid empty container can omit
Metadata/Directory arrays and is still accepted. Requests with no response value,
including DELETE returning 204, remain supported.

The tests distinguish invalid responses from a valid empty library. Existing
watchlist readers and endpoint paths are unchanged.
