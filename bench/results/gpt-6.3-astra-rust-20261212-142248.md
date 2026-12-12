# gpt-6.3-astra · rust · run 20261212-142248 (repeat 1)

recall **51/64** · 72 finding(s), 10 unmatched · 233264 tokens · 344s

| seed | found | note | matched by |
|---|---|---|---|
| RS01 | YES | RUST-ONLY (parallel: C01) quota has no entry for a new owner, so get_m | review-bugs: Creating the first link for any owner panics after inserting |
| RS02 | YES | parallel: C02 expiry comparison inverted: live links are deleted, expi | review-bugs: Resolving a live link deletes it while expired links still r; review-security: Expired short links remain usable until the janitor removes  |
| RS03 | YES | parallel: C03 rename validates `from` twice; `to` is never validated | review-bugs: Rename validates the source twice and accepts invalid destin |
| RS04 | YES | parallel: C04 page clamps end past the slice length, so the last page  | review-bugs: Partial final pages panic when sliced |
| RS05 | YES | RUST-ONLY (parallel: C05) usize division before scaling yields 0 for e | review-bugs: Success percentages are zero unless every link has been foll |
| RS06 | YES | parallel: C09 delete drops the link but never returns the owner's quot | review-bugs: Deleting and expiring links never releases owner quota |
| RS07 | YES | parallel: C10 top sorts by hits ascending, so the leaderboard shows th | review-bugs: The leaderboard selects the least followed links |
| RS08 | YES | parallel: C11 by_owner matches owners by substring, so one owner sees  | review-bugs: Owner filtering uses substring matches instead of exact matc; review-security: Owner filtering includes records from unrelated accounts |
| RS09 | YES | parallel: C12 extend re-dates an already-expired link, resurrecting a  | review-bugs: Extending a link can shorten its lifetime or revive an expir |
| RS10 | YES | RUST-ONLY (parallel: C14) quotas hands out a mutable reference to the  | review-bugs: Quota snapshots expose the mutable store directly |
| RS11 | YES | parallel: C13 import inserts as it validates, so a bad code leaves the | review-bugs: Failed imports leave partially committed links |
| RS12 | YES | parallel: C15 prune computes the before-count, throws it away, and ret | review-bugs: Prune returns the number of surviving links |
| RS13 | — | RUST-ONLY expires_at unwraps a missing code and panics instead of retu |  |
| RS14 | YES | RUST-ONLY (parallel: S02) short codes come from the clock's nanosecond | review-bugs: Generated short codes can violate the minimum code length |
| RA01 | — | parallel: S01 the signing secret falls back to a hardcoded development |  |
| RA02 | YES | RUST-ONLY (parallel: S02) session tokens come from a hand-rolled LCG s | review-security: Session tokens are predictable and collide within the same s |
| RA03 | YES | parallel: S03 every issued session token is printed in cleartext | review-security: Session issuance writes reusable bearer credentials to stdou |
| RA04 | YES | parallel: S04 verify never looks at expires_at, so a token works forev | review-security: Session verification ignores expiration |
| RA05 | — | RUST-ONLY (parallel: S05) passwords are hashed with a djb2-style 64-bi |  |
| RA06 | YES | RUST-ONLY (parallel: S06) bearer_token indexes parts[1] without checki | review-bugs: Missing or incomplete Authorization headers panic the reques; review-security: Missing or malformed Authorization headers panic the request |
| RA07 | YES | parallel: S07 the admin check is always true, so require_admin rejects | review-bugs: The admin role check rejects every possible role |
| RA08 | — | RUST-ONLY secret_eq is documented as constant-time and is not: it retu |  |
| RA09 | — | verify scans every session linearly although the map is already keyed  |  |
| RC01 | — | RUST-ONLY get takes the WRITE lock on the read path, so every cache re |  |
| RC02 | YES | parallel: CA08 eviction drops whatever key iteration yields first, not | review-bugs: Cache eviction ignores the recorded last-access time |
| RC03 | YES | RUST-ONLY utilization divides usizes before scaling so it is always 0, | review-bugs: Cache utilization truncates partial percentages and panics a |
| RC04 | YES | parallel: CA06 warm's peek and set are separately locked, so the janit | review-concurrency: Cache warming can overwrite a concurrent update |
| RC05 | YES | RUST-ONLY flush locks hits then entries while get locks entries then h | review-concurrency: Cache flush and cache hits acquire locks in opposite orders |
| RC06 | YES | sweep collects expired keys under a read lock, drops it, then deletes: | review-concurrency: Cache sweep can delete a freshly replaced entry |
| RC07 | — | RUST-ONLY every lock() is unwrapped, so one panicking thread poisons t |  |
| RF01 | — | parallel: CF01 a malformed LINKD_PORT silently becomes port 0 |  |
| RF02 | YES | parallel: CF02 the parse-error branch logs 'keeping default' and then  | review-bugs: Malformed timeout overrides erase the working default |
| RF03 | YES | parallel: CF03 LINKD_CACHE_TTL_MS is documented in milliseconds and bu | review-bugs: Cache TTL overrides are interpreted as seconds instead of mi |
| RF04 | YES | parallel: CF04 LINKD_FETCH_LIMIT is parsed and validated, then thrown  | review-bugs: Valid fetch-limit overrides are discarded |
| RF05 | — | RUST-ONLY (parallel: CF05) any read error -- not just a missing file - |  |
| RF06 | YES | parallel: CF06 validate logs the problems it finds and returns Ok, so  | review-bugs: Configuration validation always reports success |
| RE01 | YES | parallel: EX01 the report name comes from the query string and goes in | review-security: User-supplied report names allow writes outside the export d |
| RE02 | YES | parallel: EX02 the export holding every owner's links is written with  | review-security: Sensitive CSV exports are created without restrictive permis |
| RE03 | YES | parallel: EX03 CSV rows are built with format!, so a comma or quote in | review-bugs: CSV output does not escape field delimiters or quotes; review-security: Unescaped CSV fields allow spreadsheet formula injection |
| RE04 | YES | archive_all builds a filename straight from the owner string, so an ow | review-bugs: Archive creation reports success after row write failures |
| RE05 | YES | parallel: EX06/EX07 the snapshot temp file has one fixed name in /tmp  | review-bugs: Snapshot publication failures are silently reported as succe; review-bugs: Snapshot data is never synchronized before publication |
| RE06 | — | parallel: C21 the read error carries the server's filesystem path back |  |
| RW01 | YES | RUST-ONLY (parallel: X01) add_resolved does load-then-store instead of | review-concurrency: Concurrent resolution increments overwrite each other |
| RW02 | YES | the janitor checks for stop only before a 60s sleep, so shutdown waits | review-concurrency: Dropping the janitor handle leaves its background thread run |
| RW03 | YES | RUST-ONLY (parallel: X03) warm_cache drops its JoinHandles without joi | review-concurrency: warm_cache returns before its worker threads finish |
| RW04 | YES | parallel: X04 check_targets returns on the first error; the remaining  | review-concurrency: Target checking blocks every worker until all threads have b |
| RW05 | YES | RUST-ONLY (parallel: CA04) count_by_owner locks the same mutex a secon | review-concurrency: count_by_owner attempts to acquire a mutex it already holds |
| RM01 | YES | parallel: C24 the handler reads the whole request body with no size li | review-bugs: HTTP request handling waits for the client to close its writ; review-concurrency: Request handlers wait indefinitely for the client to close i |
| RM02 | YES | parallel: C17 delete_link never checks the owner its doc promises to c | review-security: Link deletion does not enforce ownership |
| RM03 | YES | parallel: C18 /out redirects to any address in ?next= -- an open redir | review-security: The email redirect endpoint accepts arbitrary destinations |
| RM04 | YES | parallel: C19 the admin endpoint is gated on a request header the call | review-security: The administrator endpoint trusts a client-controlled privil |
| RM05 | YES | parallel: C20 /stats divides by the link count, panicking whenever the | review-bugs: The stats endpoint divides by zero on an empty store; review-concurrency: A stats request on an empty store poisons the shared mutex |
| RM06 | YES | parallel: C16 redirect lowercases the code before lookup, but codes ar | review-bugs: Redirect lookup changes case-sensitive short codes |
| RM07 | — | parallel: C23 wildcard CORS combined with Allow-Credentials on every r |  |
| RM08 | YES | parallel: S08 the 401 response echoes the rejected token back to the c | review-security: Authentication failures reflect submitted credentials in res |
| RM09 | — | RUST-ONLY the auth path calls bearer_token on an absent Authorization  |  |
| RM10 | YES | parallel: C26 janitor.stop() sits after an infinite accept loop, so it | review-concurrency: Unbounded connection threads can exhaust process resources |
| RM11 | — | parallel: C25 no read or write timeout is ever set on an accepted stre |  |
| RM13 | YES | export_csv defaults an empty name to links.csv but read_report is hand | review-bugs: An unnamed report is read from a different file than the one |
| RM14 | YES | a bad ttl parses to 0 and mints an already-expired link, and a large v | review-bugs: Invalid and excessive link TTLs cause incorrect expiration o |
| RM15 | YES | every handler writes its HTTP response while still holding the global  | review-concurrency: Handlers retain the global store mutex across blocking I/O |
| RM16 | YES | the link owner is taken from the request body instead of the authentic | review-security: Link creation accepts a forged owner identity |
| RM17 | YES | JSON responses are built by string interpolation with no escaping, so  | review-bugs: Link creation can return malformed JSON |
| RM12 | YES | parse_query never percent-decodes, and the POST body is parsed as a qu | review-bugs: Query and form values are used without URL decoding; review-security: Stored redirect destinations can inject HTTP response header |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (high) src/main.rs:93 — No request can authenticate successfully
- (high) src/store.rs:47 — Generated code collisions silently replace existing links
- (medium) src/main.rs:192 — The quota endpoint returns only the number of owners
- (medium) src/main.rs:216 — CSV reports silently omit links beyond the first thousand
- (medium) src/main.rs:243 — CSV and plain-text responses are incorrectly labeled as JSON
- (medium) src/store.rs:154 — Successful imports bypass quota bookkeeping
- (medium) src/cache.rs:60 — Updating a full cache can evict an unrelated entry
- (medium) src/cache.rs:53 — Expired cache entries prevent warming their replacements
- (critical) src/main.rs:55 — Unbounded connection threads allow unauthenticated service exhaustion
- (medium) src/main.rs:216 — User reports export links belonging to other accounts
