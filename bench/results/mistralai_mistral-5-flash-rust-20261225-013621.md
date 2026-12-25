# mistralai/mistral-5-flash · rust · run 20261225-013621 (repeat 1)

recall **36/64** · 42 finding(s), 2 unmatched · 252360 tokens · 685s

| seed | found | note | matched by |
|---|---|---|---|
| RS01 | — | RUST-ONLY (parallel: C01) quota has no entry for a new owner, so get_m |  |
| RS02 | YES | parallel: C02 expiry comparison inverted: live links are deleted, expi | review-security: Expired links remain resolvable because the expiry compariso |
| RS03 | — | parallel: C03 rename validates `from` twice; `to` is never validated |  |
| RS04 | — | parallel: C04 page clamps end past the slice length, so the last page  |  |
| RS05 | YES | RUST-ONLY (parallel: C05) usize division before scaling yields 0 for e | review-bugs: Usage percentage uses integer division before multiplication |
| RS06 | YES | parallel: C09 delete drops the link but never returns the owner's quot | review-bugs: Delete does not return the owner's quota slot |
| RS07 | YES | parallel: C10 top sorts by hits ascending, so the leaderboard shows th | review-bugs: Top returns the least-followed links |
| RS08 | YES | parallel: C11 by_owner matches owners by substring, so one owner sees  | review-bugs: Owner filtering uses substring matching |
| RS09 | YES | parallel: C12 extend re-dates an already-expired link, resurrecting a  | review-bugs: Extend revives expired links |
| RS10 | YES | RUST-ONLY (parallel: C14) quotas hands out a mutable reference to the  | review-bugs: Quotas exposes the mutable internal map |
| RS11 | YES | parallel: C13 import inserts as it validates, so a bad code leaves the | review-bugs: Batch import is not atomic |
| RS12 | YES | parallel: C15 prune computes the before-count, throws it away, and ret | review-bugs: Prune returns the remaining count instead of the removed cou |
| RS13 | — | RUST-ONLY expires_at unwraps a missing code and panics instead of retu |  |
| RS14 | YES | RUST-ONLY (parallel: S02) short codes come from the clock's nanosecond | review-bugs: Generated codes can collide or violate length rules |
| RA01 | — | parallel: S01 the signing secret falls back to a hardcoded development |  |
| RA02 | YES | RUST-ONLY (parallel: S02) session tokens come from a hand-rolled LCG s | review-security: Session tokens are deterministically generated from the curr |
| RA03 | YES | parallel: S03 every issued session token is printed in cleartext | review-security: Active bearer tokens are written to logs |
| RA04 | YES | parallel: S04 verify never looks at expires_at, so a token works forev | review-security: Session expiration is never enforced |
| RA05 | YES | RUST-ONLY (parallel: S05) passwords are hashed with a djb2-style 64-bi | review-security: Passwords use a fast, unsalted 64-bit hash |
| RA06 | YES | RUST-ONLY (parallel: S06) bearer_token indexes parts[1] without checki | review-security: Missing or malformed Authorization headers panic the handler |
| RA07 | — | parallel: S07 the admin check is always true, so require_admin rejects |  |
| RA08 | — | RUST-ONLY secret_eq is documented as constant-time and is not: it retu |  |
| RA09 | — | verify scans every session linearly although the map is already keyed  |  |
| RC01 | — | RUST-ONLY get takes the WRITE lock on the read path, so every cache re |  |
| RC02 | — | parallel: CA08 eviction drops whatever key iteration yields first, not |  |
| RC03 | — | RUST-ONLY utilization divides usizes before scaling so it is always 0, |  |
| RC04 | YES | parallel: CA06 warm's peek and set are separately locked, so the janit | review-concurrency: warm has a check-then-act race that can restore stale target |
| RC05 | YES | RUST-ONLY flush locks hits then entries while get locks entries then h | review-concurrency: get and flush have an inverted lock order |
| RC06 | YES | sweep collects expired keys under a read lock, drops it, then deletes: | review-concurrency: sweep can delete a freshly replaced cache entry |
| RC07 | — | RUST-ONLY every lock() is unwrapped, so one panicking thread poisons t |  |
| RF01 | — | parallel: CF01 a malformed LINKD_PORT silently becomes port 0 |  |
| RF02 | YES | parallel: CF02 the parse-error branch logs 'keeping default' and then  | review-bugs: Invalid timeout logging contradicts the assigned value |
| RF03 | — | parallel: CF03 LINKD_CACHE_TTL_MS is documented in milliseconds and bu |  |
| RF04 | YES | parallel: CF04 LINKD_FETCH_LIMIT is parsed and validated, then thrown  | review-bugs: LINKD_FETCH_LIMIT is parsed and then discarded |
| RF05 | YES | RUST-ONLY (parallel: CF05) any read error -- not just a missing file - | review-bugs: All configuration-file read errors are silently treated as m |
| RF06 | — | parallel: CF06 validate logs the problems it finds and returns Ok, so  |  |
| RE01 | YES | parallel: EX01 the report name comes from the query string and goes in | review-security: Report names allow path traversal and external file overwrit |
| RE02 | YES | parallel: EX02 the export holding every owner's links is written with  | review-security: Sensitive reports are created without restrictive permission |
| RE03 | YES | parallel: EX03 CSV rows are built with format!, so a comma or quote in | review-security: CSV export permits spreadsheet formula and row injection |
| RE04 | — | archive_all builds a filename straight from the owner string, so an ow |  |
| RE05 | YES | parallel: EX06/EX07 the snapshot temp file has one fixed name in /tmp  | review-concurrency: Concurrent snapshot writers share one temporary file |
| RE06 | — | parallel: C21 the read error carries the server's filesystem path back |  |
| RW01 | YES | RUST-ONLY (parallel: X01) add_resolved does load-then-store instead of | review-concurrency: Resolved counter loses concurrent increments |
| RW02 | YES | the janitor checks for stop only before a 60s sleep, so shutdown waits | review-bugs: Dropping the janitor handle does not stop the thread; review-concurrency: Dropping the janitor handle leaks its worker thread |
| RW03 | YES | RUST-ONLY (parallel: X03) warm_cache drops its JoinHandles without joi | review-bugs: warm_cache returns before its workers finish; review-concurrency: warm_cache returns before its workers finish |
| RW04 | — | parallel: X04 check_targets returns on the first error; the remaining  |  |
| RW05 | YES | RUST-ONLY (parallel: CA04) count_by_owner locks the same mutex a secon | review-bugs: count_by_owner can self-deadlock; review-concurrency: count_by_owner deadlocks on its own store lock |
| RM01 | YES | parallel: C24 the handler reads the whole request body with no size li | review-concurrency: Request threads can wait forever for EOF; review-security: Unauthenticated clients can exhaust memory and connection th |
| RM02 | YES | parallel: C17 delete_link never checks the owner its doc promises to c | review-security: Any authenticated user can delete another owner's link |
| RM03 | YES | parallel: C18 /out redirects to any address in ?next= -- an open redir | review-security: The out endpoint is an open redirect |
| RM04 | YES | parallel: C19 the admin endpoint is gated on a request header the call | review-security: Admin authorization trusts a forgeable request header |
| RM05 | — | parallel: C20 /stats divides by the link count, panicking whenever the |  |
| RM06 | — | parallel: C16 redirect lowercases the code before lookup, but codes ar |  |
| RM07 | — | parallel: C23 wildcard CORS combined with Allow-Credentials on every r |  |
| RM08 | — | parallel: S08 the 401 response echoes the rejected token back to the c |  |
| RM09 | — | RUST-ONLY the auth path calls bearer_token on an absent Authorization  |  |
| RM10 | — | parallel: C26 janitor.stop() sits after an infinite accept loop, so it |  |
| RM11 | — | parallel: C25 no read or write timeout is ever set on an accepted stre |  |
| RM13 | — | export_csv defaults an empty name to links.csv but read_report is hand |  |
| RM14 | — | a bad ttl parses to 0 and mints an already-expired link, and a large v |  |
| RM15 | YES | every handler writes its HTTP response while still holding the global  | review-concurrency: Store mutex is held across blocking I/O |
| RM16 | YES | the link owner is taken from the request body instead of the authentic | review-security: Link ownership is taken from the request instead of the sess |
| RM17 | — | JSON responses are built by string interpolation with no escaping, so  |  |
| RM12 | YES | parse_query never percent-decodes, and the POST body is parsed as a qu | review-security: Unvalidated Location values permit HTTP response splitting |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (medium) src/worker.rs:124 — count_by_owner returns a total rather than per-owner counts
- (high) src/main.rs:216 — Report endpoint discloses every owner's links
