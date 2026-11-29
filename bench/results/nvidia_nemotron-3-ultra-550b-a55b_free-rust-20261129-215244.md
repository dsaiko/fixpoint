# nvidia/nemotron-3-ultra-550b-a55b:free · rust · run 20261129-215244 (repeat 1)

recall **39/64** · 56 finding(s), 7 unmatched · 183953 tokens · 770s

| seed | found | note | matched by |
|---|---|---|---|
| RS01 | YES | RUST-ONLY (parallel: C01) quota has no entry for a new owner, so get_m | review-bugs: create() panics on first link for a new owner; review-security: Panic in create when owner not in quota map |
| RS02 | YES | parallel: C02 expiry comparison inverted: live links are deleted, expi | review-bugs: Inverted expiration logic in resolve() removes valid links |
| RS03 | YES | parallel: C03 rename validates `from` twice; `to` is never validated | review-bugs: rename() validates 'from' twice, doesn't validate 'to' |
| RS04 | YES | parallel: C04 page clamps end past the slice length, so the last page  | review-bugs: page() off-by-one can panic on slice |
| RS05 | — | RUST-ONLY (parallel: C05) usize division before scaling yields 0 for e |  |
| RS06 | YES | parallel: C09 delete drops the link but never returns the owner's quot | review-bugs: delete() doesn't decrement owner's quota |
| RS07 | YES | parallel: C10 top sorts by hits ascending, so the leaderboard shows th | review-bugs: top() returns least-followed links due to ascending sort |
| RS08 | YES | parallel: C11 by_owner matches owners by substring, so one owner sees  | review-bugs: by_owner() uses substring match instead of exact match; review-security: Substring match in by_owner leaks links across similar owner |
| RS09 | YES | parallel: C12 extend re-dates an already-expired link, resurrecting a  | review-bugs: extend() revives expired links contrary to comment |
| RS10 | YES | RUST-ONLY (parallel: C14) quotas hands out a mutable reference to the  | review-concurrency: Mutable reference escape in Store::quotas() |
| RS11 | — | parallel: C13 import inserts as it validates, so a bad code leaves the |  |
| RS12 | YES | parallel: C15 prune computes the before-count, throws it away, and ret | review-bugs: prune() returns remaining count not removed count |
| RS13 | YES | RUST-ONLY expires_at unwraps a missing code and panics instead of retu | review-bugs: expires_at() panics if code not found |
| RS14 | — | RUST-ONLY (parallel: S02) short codes come from the clock's nanosecond |  |
| RA01 | YES | parallel: S01 the signing secret falls back to a hardcoded development | review-security: Hardcoded default secret used when LINKD_SECRET not set |
| RA02 | YES | RUST-ONLY (parallel: S02) session tokens come from a hand-rolled LCG s | review-security: Predictable session token generation using weak LCG |
| RA03 | — | parallel: S03 every issued session token is printed in cleartext |  |
| RA04 | YES | parallel: S04 verify never looks at expires_at, so a token works forev | review-bugs: verify() doesn't check session expiration |
| RA05 | YES | RUST-ONLY (parallel: S05) passwords are hashed with a djb2-style 64-bi | review-security: Weak password hashing using custom non-cryptographic hash |
| RA06 | YES | RUST-ONLY (parallel: S06) bearer_token indexes parts[1] without checki | review-bugs: bearer_token() panics on malformed Authorization header; review-security: Panic in bearer_token on malformed Authorization header |
| RA07 | YES | parallel: S07 the admin check is always true, so require_admin rejects | review-bugs: require_admin() condition always rejects everyone; review-security: Logic error in require_admin breaks admin access control |
| RA08 | — | RUST-ONLY secret_eq is documented as constant-time and is not: it retu |  |
| RA09 | YES | verify scans every session linearly although the map is already keyed  | review-security: Non-constant-time token comparison in verify enables timing  |
| RC01 | YES | RUST-ONLY get takes the WRITE lock on the read path, so every cache re | review-concurrency: Lock held during cross-mutex call in Cache::get() |
| RC02 | YES | parallel: CA08 eviction drops whatever key iteration yields first, not | review-bugs: set() evicts arbitrary entry not LRU |
| RC03 | YES | RUST-ONLY utilization divides usizes before scaling so it is always 0, | review-bugs: utilization() integer division yields 0 for most cache sizes |
| RC04 | YES | parallel: CA06 warm's peek and set are separately locked, so the janit | review-concurrency: TOCTOU race in Cache::warm() |
| RC05 | YES | RUST-ONLY flush locks hits then entries while get locks entries then h | review-concurrency: Lock ordering inversion between flush() and get() causes dea |
| RC06 | YES | sweep collects expired keys under a read lock, drops it, then deletes: | review-concurrency: TOCTOU race in Cache::sweep() |
| RC07 | — | RUST-ONLY every lock() is unwrapped, so one panicking thread poisons t |  |
| RF01 | — | parallel: CF01 a malformed LINKD_PORT silently becomes port 0 |  |
| RF02 | — | parallel: CF02 the parse-error branch logs 'keeping default' and then  |  |
| RF03 | YES | parallel: CF03 LINKD_CACHE_TTL_MS is documented in milliseconds and bu | review-bugs: LINKD_CACHE_TTL_MS parsed as seconds not milliseconds |
| RF04 | YES | parallel: CF04 LINKD_FETCH_LIMIT is parsed and validated, then thrown  | review-bugs: LINKD_FETCH_LIMIT parsed but value discarded |
| RF05 | — | RUST-ONLY (parallel: CF05) any read error -- not just a missing file - |  |
| RF06 | YES | parallel: CF06 validate logs the problems it finds and returns Ok, so  | review-security: Config validation returns Ok even when validation fails |
| RE01 | YES | parallel: EX01 the report name comes from the query string and goes in | review-bugs: export_csv() vulnerable to path traversal via name parameter; review-security: Path traversal in export_csv allows arbitrary file write |
| RE02 | — | parallel: EX02 the export holding every owner's links is written with  |  |
| RE03 | — | parallel: EX03 CSV rows are built with format!, so a comma or quote in |  |
| RE04 | — | archive_all builds a filename straight from the owner string, so an ow |  |
| RE05 | YES | parallel: EX06/EX07 the snapshot temp file has one fixed name in /tmp  | review-concurrency: Fixed temp file path race in write_snapshot() |
| RE06 | YES | parallel: C21 the read error carries the server's filesystem path back | review-bugs: read_report() vulnerable to path traversal via name paramete; review-security: Path traversal in read_report allows arbitrary file read |
| RW01 | YES | RUST-ONLY (parallel: X01) add_resolved does load-then-store instead of | review-bugs: add_resolved() has race condition - lost increments; review-concurrency: Non-atomic increment in Metrics::add_resolved() |
| RW02 | YES | the janitor checks for stop only before a 60s sleep, so shutdown waits | review-concurrency: Delayed janitor shutdown |
| RW03 | YES | RUST-ONLY (parallel: X03) warm_cache drops its JoinHandles without joi | review-bugs: warm_cache() doesn't join spawned threads - work may not com; review-concurrency: Thread leak in warm_cache() |
| RW04 | YES | parallel: X04 check_targets returns on the first error; the remaining  | review-concurrency: Thread leak in check_targets() on early return; review-concurrency: Rendezvous channel deadlock risk in check_targets() |
| RW05 | YES | RUST-ONLY (parallel: CA04) count_by_owner locks the same mutex a secon | review-bugs: count_by_owner() returns total link count not owner count; review-concurrency: Double lock in count_by_owner() |
| RM01 | — | parallel: C24 the handler reads the whole request body with no size li |  |
| RM02 | — | parallel: C17 delete_link never checks the owner its doc promises to c |  |
| RM03 | YES | parallel: C18 /out redirects to any address in ?next= -- an open redir | review-security: Open redirect in /out endpoint enables phishing |
| RM04 | — | parallel: C19 the admin endpoint is gated on a request header the call |  |
| RM05 | YES | parallel: C20 /stats divides by the link count, panicking whenever the | review-bugs: stats() divides by zero when store is empty |
| RM06 | — | parallel: C16 redirect lowercases the code before lookup, but codes ar |  |
| RM07 | YES | parallel: C23 wildcard CORS combined with Allow-Credentials on every r | review-security: Invalid CORS configuration allows credential theft |
| RM08 | YES | parallel: S08 the 401 response echoes the rejected token back to the c | review-security: Token leaked in 401 error response |
| RM09 | — | RUST-ONLY the auth path calls bearer_token on an absent Authorization  |  |
| RM10 | — | parallel: C26 janitor.stop() sits after an infinite accept loop, so it |  |
| RM11 | — | parallel: C25 no read or write timeout is ever set on an accepted stre |  |
| RM13 | — | export_csv defaults an empty name to links.csv but read_report is hand |  |
| RM14 | — | a bad ttl parses to 0 and mints an already-expired link, and a large v |  |
| RM15 | — | every handler writes its HTTP response while still holding the global  |  |
| RM16 | — | the link owner is taken from the request body instead of the authentic |  |
| RM17 | — | JSON responses are built by string interpolation with no escaping, so  |  |
| RM12 | — | parse_query never percent-decodes, and the POST body is parsed as a qu |  |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (high) src/worker.rs:60 — janitor panics if code removed between codes() and expires_at()
- (high) src/main.rs:92 — handle() panics if Authorization header missing or malformed
- (medium) src/main.rs:84 — HTTP request body parsing incorrect for chunked/multipart
- (low) src/main.rs:245 — respond() sends application/json for all responses including plain text errors
- (high) src/main.rs:49 — Unjoined handler threads + unreachable janitor shutdown
- (medium) src/main.rs:248 — Header injection possible in redirect_to via Location header
- (low) src/worker.rs:100 — Fake target validation in check_targets provides false security
