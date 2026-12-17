# ollama-direct@deepseek-v4.1-flash:1214-cloud · rust · run 20261217-101616 (repeat 1)

recall **46/64** · 59 finding(s), 5 unmatched · 307951 tokens · 351s

| seed | found | note | matched by |
|---|---|---|---|
| RS01 | YES | RUST-ONLY (parallel: C01) quota has no entry for a new owner, so get_m | review-bugs: Creating the first link panics on an uninitialized quota ent |
| RS02 | YES | parallel: C02 expiry comparison inverted: live links are deleted, expi | review-bugs: Expiration condition in resolve is inverted |
| RS03 | YES | parallel: C03 rename validates `from` twice; `to` is never validated | review-bugs: Rename validates the source code twice and never validates t |
| RS04 | YES | parallel: C04 page clamps end past the slice length, so the last page  | review-bugs: Pagination computes an out-of-bounds slice end |
| RS05 | YES | RUST-ONLY (parallel: C05) usize division before scaling yields 0 for e | review-bugs: Success rate performs integer division before multiplying by |
| RS06 | YES | parallel: C09 delete drops the link but never returns the owner's quot | review-bugs: Deleting a link does not release the owner's quota |
| RS07 | YES | parallel: C10 top sorts by hits ascending, so the leaderboard shows th | review-bugs: Leaderboard sorts links in ascending order |
| RS08 | YES | parallel: C11 by_owner matches owners by substring, so one owner sees  | review-bugs: Owner lookup uses substring matching instead of exact equali |
| RS09 | YES | parallel: C12 extend re-dates an already-expired link, resurrecting a  | review-bugs: Extending a link revives already-expired links |
| RS10 | YES | RUST-ONLY (parallel: C14) quotas hands out a mutable reference to the  | review-bugs: Quotas accessor returns mutable internal state instead of a  |
| RS11 | YES | parallel: C13 import inserts as it validates, so a bad code leaves the | review-bugs: Batch import is not atomic |
| RS12 | YES | parallel: C15 prune computes the before-count, throws it away, and ret | review-bugs: Prune reports the remaining link count rather than the remov |
| RS13 | — | RUST-ONLY expires_at unwraps a missing code and panics instead of retu |  |
| RS14 | — | RUST-ONLY (parallel: S02) short codes come from the clock's nanosecond |  |
| RA01 | — | parallel: S01 the signing secret falls back to a hardcoded development |  |
| RA02 | YES | RUST-ONLY (parallel: S02) session tokens come from a hand-rolled LCG s | review-security: Session tokens are predictable and ignore the configured sec |
| RA03 | YES | parallel: S03 every issued session token is printed in cleartext | review-security: Bearer session tokens are written to stdout logs |
| RA04 | YES | parallel: S04 verify never looks at expires_at, so a token works forev | review-bugs: Session verification ignores expiration; review-security: Expired sessions remain valid indefinitely |
| RA05 | — | RUST-ONLY (parallel: S05) passwords are hashed with a djb2-style 64-bi |  |
| RA06 | YES | RUST-ONLY (parallel: S06) bearer_token indexes parts[1] without checki | review-bugs: Bearer token extraction panics on an empty or malformed head |
| RA07 | YES | parallel: S07 the admin check is always true, so require_admin rejects | review-bugs: Admin role check can never succeed |
| RA08 | — | RUST-ONLY secret_eq is documented as constant-time and is not: it retu |  |
| RA09 | — | verify scans every session linearly although the map is already keyed  |  |
| RC01 | — | RUST-ONLY get takes the WRITE lock on the read path, so every cache re |  |
| RC02 | YES | parallel: CA08 eviction drops whatever key iteration yields first, not | review-bugs: Cache eviction does not select the least recently used entry |
| RC03 | YES | RUST-ONLY utilization divides usizes before scaling so it is always 0, | review-bugs: Cache utilization truncates to 0 or 100 and divides by zero  |
| RC04 | YES | parallel: CA06 warm's peek and set are separately locked, so the janit | review-concurrency: warm has a check-then-act race with other cache operations |
| RC05 | YES | RUST-ONLY flush locks hits then entries while get locks entries then h | review-concurrency: Lock-order inversion can deadlock cache get and flush |
| RC06 | YES | sweep collects expired keys under a read lock, drops it, then deletes: | review-concurrency: Sweep can delete an entry refreshed after its expiration sca |
| RC07 | — | RUST-ONLY every lock() is unwrapped, so one panicking thread poisons t |  |
| RF01 | — | parallel: CF01 a malformed LINKD_PORT silently becomes port 0 |  |
| RF02 | YES | parallel: CF02 the parse-error branch logs 'keeping default' and then  | review-bugs: Malformed timeout is replaced with zero instead of the defau |
| RF03 | YES | parallel: CF03 LINKD_CACHE_TTL_MS is documented in milliseconds and bu | review-bugs: Cache TTL is parsed as seconds despite being documented in m |
| RF04 | YES | parallel: CF04 LINKD_FETCH_LIMIT is parsed and validated, then thrown  | review-bugs: LINKD_FETCH_LIMIT is parsed but never applied |
| RF05 | — | RUST-ONLY (parallel: CF05) any read error -- not just a missing file - |  |
| RF06 | — | parallel: CF06 validate logs the problems it finds and returns Ok, so  |  |
| RE01 | YES | parallel: EX01 the report name comes from the query string and goes in | review-security: Path traversal in report names allows arbitrary CSV file ove |
| RE02 | YES | parallel: EX02 the export holding every owner's links is written with  | review-security: Exported reports are created with default permissive file pe |
| RE03 | YES | parallel: EX03 CSV rows are built with format!, so a comma or quote in | review-bugs: CSV fields are written without escaping; review-security: CSV formula injection and row injection in exported reports |
| RE04 | YES | archive_all builds a filename straight from the owner string, so an ow | review-bugs: Owner archive silently ignores write failures |
| RE05 | YES | parallel: EX06/EX07 the snapshot temp file has one fixed name in /tmp  | review-bugs: Snapshot reports success when the final rename fails and doe; review-concurrency: Concurrent snapshots share one fixed temporary file |
| RE06 | — | parallel: C21 the read error carries the server's filesystem path back |  |
| RW01 | YES | RUST-ONLY (parallel: X01) add_resolved does load-then-store instead of | review-concurrency: Resolved counter loses updates under concurrent requests |
| RW02 | YES | the janitor checks for stop only before a 60s sleep, so shutdown waits | review-bugs: Janitor is never stopped when its handle is dropped; review-concurrency: Janitor thread does not stop when its handle is dropped |
| RW03 | YES | RUST-ONLY (parallel: X03) warm_cache drops its JoinHandles without joi | review-bugs: Cache warming returns before its worker threads finish; review-concurrency: warm_cache returns before its worker threads finish |
| RW04 | — | parallel: X04 check_targets returns on the first error; the remaining  |  |
| RW05 | YES | RUST-ONLY (parallel: CA04) count_by_owner locks the same mutex a secon | review-concurrency: count_by_owner deadlocks by locking the same mutex twice |
| RM01 | YES | parallel: C24 the handler reads the whole request body with no size li | review-bugs: Request handler waits for client EOF before parsing the requ; review-concurrency: Unbounded connection threads can block forever on reads |
| RM02 | YES | parallel: C17 delete_link never checks the owner its doc promises to c | review-security: Any authenticated user can delete another owner's link |
| RM03 | YES | parallel: C18 /out redirects to any address in ?next= -- an open redir | review-security: Open redirect through the next parameter |
| RM04 | YES | parallel: C19 the admin endpoint is gated on a request header the call | review-security: Administrator authorization relies on a client-controlled he |
| RM05 | YES | parallel: C20 /stats divides by the link count, panicking whenever the | review-bugs: Stats endpoint divides by zero when the store is empty |
| RM06 | — | parallel: C16 redirect lowercases the code before lookup, but codes ar |  |
| RM07 | — | parallel: C23 wildcard CORS combined with Allow-Credentials on every r |  |
| RM08 | YES | parallel: S08 the 401 response echoes the rejected token back to the c | review-bugs: Authentication is enforced before routing, blocking public r |
| RM09 | — | RUST-ONLY the auth path calls bearer_token on an absent Authorization  |  |
| RM10 | — | parallel: C26 janitor.stop() sits after an infinite accept loop, so it |  |
| RM11 | — | parallel: C25 no read or write timeout is ever set on an accepted stre |  |
| RM13 | YES | export_csv defaults an empty name to links.csv but read_report is hand | review-bugs: Default report request writes links.csv but reads .csv |
| RM14 | YES | a bad ttl parses to 0 and mints an already-expired link, and a large v | review-bugs: TTL parsing silently creates zero-duration links and can ove |
| RM15 | YES | every handler writes its HTTP response while still holding the global  | review-concurrency: Global store mutex is held across disk and socket I/O |
| RM16 | YES | the link owner is taken from the request body instead of the authentic | review-security: Link ownership is accepted from the request body instead of  |
| RM17 | YES | JSON responses are built by string interpolation with no escaping, so  | review-bugs: JSON response interpolates target without escaping |
| RM12 | YES | parse_query never percent-decodes, and the POST body is parsed as a qu | review-bugs: Query and form values are never URL-decoded; review-security: CRLF injection in stored targets enables HTTP response split |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (high) src/auth.rs:38 — Tokens issued within the same second collide and overwrite sessions
- (medium) src/config.rs:113 — Configuration validation reports problems but always succeeds
- (medium) src/cache.rs:60 — Zero-capacity cache still stores an entry
- (medium) src/export.rs:61 — Concurrent audit appends can interleave record fragments
- (high) src/main.rs:216 — Report endpoint exposes every owner's links to any authenticated user
