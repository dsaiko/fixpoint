# ollama-direct@ergo:cloud · rust · run 20261205-011039 (repeat 1)

recall **37/64** · 54 finding(s), 9 unmatched · 475268 tokens · 306s

| seed | found | note | matched by |
|---|---|---|---|
| RS01 | YES | RUST-ONLY (parallel: C01) quota has no entry for a new owner, so get_m | review-bugs: create panics on every new link because the owner's quota en; review-security: create() unwraps a quota entry that is never created, panick |
| RS02 | YES | parallel: C02 expiry comparison inverted: live links are deleted, expi | review-bugs: resolve deletes live links and serves expired ones; review-security: Expiry check is inverted: live links are deleted and expired |
| RS03 | YES | parallel: C03 rename validates `from` twice; `to` is never validated | review-bugs: rename validates the source twice and never validates the de |
| RS04 | YES | parallel: C04 page clamps end past the slice length, so the last page  | review-bugs: page sets the slice end to len + 1 and panics; review-security: page() slices past the end for ordinary page sizes, panickin |
| RS05 | YES | RUST-ONLY (parallel: C05) usize division before scaling yields 0 for e | review-bugs: success_rate is almost always zero |
| RS06 | YES | parallel: C09 delete drops the link but never returns the owner's quot | review-bugs: delete does not return the owner's quota slot |
| RS07 | YES | parallel: C10 top sorts by hits ascending, so the leaderboard shows th | review-bugs: top returns the least-followed links |
| RS08 | YES | parallel: C11 by_owner matches owners by substring, so one owner sees  | review-bugs: by_owner matches owner substrings instead of exact owners |
| RS09 | YES | parallel: C12 extend re-dates an already-expired link, resurrecting a  | review-bugs: extend revives already-expired links |
| RS10 | YES | RUST-ONLY (parallel: C14) quotas hands out a mutable reference to the  | review-bugs: quotas exposes the internal map despite promising a snapshot |
| RS11 | YES | parallel: C13 import inserts as it validates, so a bad code leaves the | review-bugs: import leaves a partial batch behind on validation failure |
| RS12 | YES | parallel: C15 prune computes the before-count, throws it away, and ret | review-bugs: prune returns the number of remaining links instead of the n |
| RS13 | — | RUST-ONLY expires_at unwraps a missing code and panics instead of retu |  |
| RS14 | YES | RUST-ONLY (parallel: S02) short codes come from the clock's nanosecond | review-bugs: generated codes can collide and can violate the minimum code; review-security: Short codes have low entropy and no collision handling |
| RA01 | — | parallel: S01 the signing secret falls back to a hardcoded development |  |
| RA02 | YES | RUST-ONLY (parallel: S02) session tokens come from a hand-rolled LCG s | review-security: Session tokens are predictable and repeat within the same se |
| RA03 | YES | parallel: S03 every issued session token is printed in cleartext | review-security: Issued bearer tokens are written to stdout |
| RA04 | YES | parallel: S04 verify never looks at expires_at, so a token works forev | review-bugs: verify accepts expired sessions; review-security: verify() never checks session expiry |
| RA05 | — | RUST-ONLY (parallel: S05) passwords are hashed with a djb2-style 64-bi |  |
| RA06 | YES | RUST-ONLY (parallel: S06) bearer_token indexes parts[1] without checki | review-bugs: bearer_token panics on a missing or malformed Authorization ; review-security: bearer_token() panics on missing or malformed Authorization  |
| RA07 | YES | parallel: S07 the admin check is always true, so require_admin rejects | review-bugs: require_admin rejects every session |
| RA08 | — | RUST-ONLY secret_eq is documented as constant-time and is not: it retu |  |
| RA09 | — | verify scans every session linearly although the map is already keyed  |  |
| RC01 | — | RUST-ONLY get takes the WRITE lock on the read path, so every cache re |  |
| RC02 | — | parallel: CA08 eviction drops whatever key iteration yields first, not |  |
| RC03 | — | RUST-ONLY utilization divides usizes before scaling so it is always 0, |  |
| RC04 | — | parallel: CA06 warm's peek and set are separately locked, so the janit |  |
| RC05 | — | RUST-ONLY flush locks hits then entries while get locks entries then h |  |
| RC06 | — | sweep collects expired keys under a read lock, drops it, then deletes: |  |
| RC07 | YES | RUST-ONLY every lock() is unwrapped, so one panicking thread poisons t | review-bugs: utilization divides before multiplying and panics when the l; review-concurrency: get/flush lock-order inversion deadlocks cache users |
| RF01 | — | parallel: CF01 a malformed LINKD_PORT silently becomes port 0 |  |
| RF02 | YES | parallel: CF02 the parse-error branch logs 'keeping default' and then  | review-bugs: invalid LINKD_TIMEOUT_MS sets the timeout to zero instead of |
| RF03 | YES | parallel: CF03 LINKD_CACHE_TTL_MS is documented in milliseconds and bu | review-bugs: LINKD_CACHE_TTL_MS is interpreted as seconds |
| RF04 | YES | parallel: CF04 LINKD_FETCH_LIMIT is parsed and validated, then thrown  | review-bugs: LINKD_FETCH_LIMIT is parsed but never applied |
| RF05 | — | RUST-ONLY (parallel: CF05) any read error -- not just a missing file - |  |
| RF06 | YES | parallel: CF06 validate logs the problems it finds and returns Ok, so  | review-bugs: validate never returns an error |
| RE01 | YES | parallel: EX01 the report name comes from the query string and goes in | review-security: User-controlled report name allows path traversal for file r |
| RE02 | YES | parallel: EX02 the export holding every owner's links is written with  | review-security: Reports containing all owners' data are created world-readab |
| RE03 | YES | parallel: EX03 CSV rows are built with format!, so a comma or quote in | review-security: CSV fields are not escaped, enabling spreadsheet formula inj |
| RE04 | — | archive_all builds a filename straight from the owner string, so an ow |  |
| RE05 | — | parallel: EX06/EX07 the snapshot temp file has one fixed name in /tmp  |  |
| RE06 | — | parallel: C21 the read error carries the server's filesystem path back |  |
| RW01 | YES | RUST-ONLY (parallel: X01) add_resolved does load-then-store instead of | review-concurrency: add_resolved loses increments under concurrent requests |
| RW02 | — | the janitor checks for stop only before a 60s sleep, so shutdown waits |  |
| RW03 | YES | RUST-ONLY (parallel: X03) warm_cache drops its JoinHandles without joi | review-concurrency: warm_cache returns before its spawned warmers finish |
| RW04 | — | parallel: X04 check_targets returns on the first error; the remaining  |  |
| RW05 | YES | RUST-ONLY (parallel: CA04) count_by_owner locks the same mutex a secon | review-concurrency: count_by_owner deadlocks by locking the same Mutex twice |
| RM01 | YES | parallel: C24 the handler reads the whole request body with no size li | review-bugs: request handling blocks until the client closes its write si |
| RM02 | YES | parallel: C17 delete_link never checks the owner its doc promises to c | review-security: DELETE /links has no ownership check (IDOR) |
| RM03 | YES | parallel: C18 /out redirects to any address in ?next= -- an open redir | review-security: Open redirect via /out?next= |
| RM04 | YES | parallel: C19 the admin endpoint is gated on a request header the call | review-security: Admin endpoint is gated by a client-supplied X-Admin header |
| RM05 | YES | parallel: C20 /stats divides by the link count, panicking whenever the | review-bugs: stats divides by zero on an empty store; review-security: GET /stats panics on an empty store and permanently poisons  |
| RM06 | — | parallel: C16 redirect lowercases the code before lookup, but codes ar |  |
| RM07 | — | parallel: C23 wildcard CORS combined with Allow-Credentials on every r |  |
| RM08 | — | parallel: S08 the 401 response echoes the rejected token back to the c |  |
| RM09 | — | RUST-ONLY the auth path calls bearer_token on an absent Authorization  |  |
| RM10 | — | parallel: C26 janitor.stop() sits after an infinite accept loop, so it |  |
| RM11 | — | parallel: C25 no read or write timeout is ever set on an accepted stre |  |
| RM13 | YES | export_csv defaults an empty name to links.csv but read_report is hand | review-bugs: default report reads a different filename than export_csv wr |
| RM14 | — | a bad ttl parses to 0 and mints an already-expired link, and a large v |  |
| RM15 | YES | every handler writes its HTTP response while still holding the global  | review-concurrency: Handlers hold the global store mutex across blocking file an |
| RM16 | YES | the link owner is taken from the request body instead of the authentic | review-security: create_link trusts the owner supplied in the request body |
| RM17 | — | JSON responses are built by string interpolation with no escaping, so  |  |
| RM12 | — | parse_query never percent-decodes, and the POST body is parsed as a qu |  |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (low) src/cache.rs:172 — cache eviction ignores the recorded LRU order
- (medium) src/export.rs:164 — write_snapshot reports success even when the snapshot is never moved into place
- (medium) src/export.rs:151 — archive_all ignores write failures
- (low) src/export.rs:132 — CSV fields are written without escaping
- (medium) src/worker.rs:304 — warm_cache returns before any warming is guaranteed to finish
- (medium) src/worker.rs:268 — dropping JanitorStop does not stop the janitor thread
- (high) src/main.rs:55 — Unbounded detached connection threads can block forever in read_to_end
- (low) src/worker.rs:70 — Dropping JanitorStop leaks the janitor thread instead of stopping it
- (high) src/main.rs:216 — Report exports every owner's links to any authenticated user
