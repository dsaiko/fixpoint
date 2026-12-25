# codex@google/gemini-helium · rust · run 20261225-021103 (repeat 1)

recall **56/64** · 82 finding(s), 9 unmatched · 339862 tokens · 405s

| seed | found | note | matched by |
|---|---|---|---|
| RS01 | YES | RUST-ONLY (parallel: C01) quota has no entry for a new owner, so get_m | review-bugs: Store::create panics on first link for any new owner |
| RS02 | YES | parallel: C02 expiry comparison inverted: live links are deleted, expi | review-bugs: Store::resolve inverts expiration check; review-security: Inverted expiry check in Store::resolve keeps expired links  |
| RS03 | YES | parallel: C03 rename validates `from` twice; `to` is never validated | review-bugs: Store::rename validates `from` twice and skips validating `t; review-security: Store::rename validates the source code twice and never vali |
| RS04 | YES | parallel: C04 page clamps end past the slice length, so the last page  | review-bugs: Store::page sets slice end past Vec length and can overflow |
| RS05 | YES | RUST-ONLY (parallel: C05) usize division before scaling yields 0 for e | review-bugs: Store::success_rate divides integers before multiplying by 1 |
| RS06 | YES | parallel: C09 delete drops the link but never returns the owner's quot | review-bugs: Deleting, removing, or pruning links never decrements owner  |
| RS07 | YES | parallel: C10 top sorts by hits ascending, so the leaderboard shows th | review-bugs: Store::top sorts ascending instead of descending |
| RS08 | YES | parallel: C11 by_owner matches owners by substring, so one owner sees  | review-bugs: Store::by_owner uses substring match instead of exact equali; review-security: Substring matching in Store::by_owner leaks other tenants' l |
| RS09 | YES | parallel: C12 extend re-dates an already-expired link, resurrecting a  | review-bugs: Store::extend revives expired links and resets expiry from n; review-security: Store::extend allows resurrecting already-expired links |
| RS10 | YES | RUST-ONLY (parallel: C14) quotas hands out a mutable reference to the  | review-bugs: Store::quotas exposes internal mutable map instead of a snap |
| RS11 | YES | parallel: C13 import inserts as it validates, so a bad code leaves the | review-bugs: Store::import mutates store before validating the full batch; review-security: Store::import skips target/owner validation and is not atomi |
| RS12 | YES | parallel: C15 prune computes the before-count, throws it away, and ret | review-bugs: Store::prune returns remaining count instead of removed coun |
| RS13 | — | RUST-ONLY expires_at unwraps a missing code and panics instead of retu |  |
| RS14 | YES | RUST-ONLY (parallel: S02) short codes come from the clock's nanosecond | review-bugs: new_code can produce short codes and overwrite existing link; review-security: Predictable subsec_nanos short codes enable enumeration and  |
| RA01 | YES | parallel: S01 the signing secret falls back to a hardcoded development | review-security: Authenticator::new falls back to a hardcoded default secret |
| RA02 | YES | RUST-ONLY (parallel: S02) session tokens come from a hand-rolled LCG s | review-security: Predictable session tokens generated from 1-second timestamp |
| RA03 | YES | parallel: S03 every issued session token is printed in cleartext | review-security: Bearer session tokens are written to stdout logs in plaintex |
| RA04 | YES | parallel: S04 verify never looks at expires_at, so a token works forev | review-bugs: Authenticator::verify ignores session expiration; review-security: Session expiration is never enforced in Authenticator::verif |
| RA05 | YES | RUST-ONLY (parallel: S05) passwords are hashed with a djb2-style 64-bi | review-security: Weak, unsalted 64-bit non-cryptographic password hash |
| RA06 | YES | RUST-ONLY (parallel: S06) bearer_token indexes parts[1] without checki | review-bugs: bearer_token panics on missing or malformed Authorization he; review-security: Unchecked slice indexing in bearer_token causes unauthentica |
| RA07 | YES | parallel: S07 the admin check is always true, so require_admin rejects | review-bugs: Authenticator::require_admin rejects every session |
| RA08 | YES | RUST-ONLY secret_eq is documented as constant-time and is not: it retu | review-security: secret_eq performs early-return comparison (not constant-tim |
| RA09 | — | verify scans every session linearly although the map is already keyed  |  |
| RC01 | YES | RUST-ONLY get takes the WRITE lock on the read path, so every cache re | review-concurrency: Cache::get acquires an exclusive write lock on every lookup |
| RC02 | YES | parallel: CA08 eviction drops whatever key iteration yields first, not | review-bugs: Cache::set evicts an arbitrary entry instead of LRU |
| RC03 | YES | RUST-ONLY utilization divides usizes before scaling so it is always 0, | review-bugs: Cache::utilization truncates to 0/100 and panics when limit  |
| RC04 | YES | parallel: CA06 warm's peek and set are separately locked, so the janit | review-concurrency: TOCTOU race in Cache::warm overwrites concurrent updates |
| RC05 | YES | RUST-ONLY flush locks hits then entries while get locks entries then h | review-concurrency: AB-BA lock-ordering deadlock between Cache::get and Cache::f |
| RC06 | YES | sweep collects expired keys under a read lock, drops it, then deletes: | review-concurrency: TOCTOU race in Cache::sweep deletes freshly inserted unexpir |
| RC07 | — | RUST-ONLY every lock() is unwrapped, so one panicking thread poisons t |  |
| RF01 | YES | parallel: CF01 a malformed LINKD_PORT silently becomes port 0 | review-bugs: Invalid LINKD_PORT silently resets port to 0 |
| RF02 | YES | parallel: CF02 the parse-error branch logs 'keeping default' and then  | review-bugs: Invalid LINKD_TIMEOUT_MS zeroes timeout instead of keeping d |
| RF03 | YES | parallel: CF03 LINKD_CACHE_TTL_MS is documented in milliseconds and bu | review-bugs: LINKD_CACHE_TTL_MS interpreted as seconds instead of millise |
| RF04 | YES | parallel: CF04 LINKD_FETCH_LIMIT is parsed and validated, then thrown  | review-bugs: LINKD_FETCH_LIMIT is parsed and discarded |
| RF05 | — | RUST-ONLY (parallel: CF05) any read error -- not just a missing file - |  |
| RF06 | YES | parallel: CF06 validate logs the problems it finds and returns Ok, so  | review-bugs: Config::validate never returns Err on invalid configuration; review-security: Config::validate logs problems and always returns Ok(()), al |
| RE01 | YES | parallel: EX01 the report name comes from the query string and goes in | review-security: Path traversal in export_csv and read_report allows arbitrar |
| RE02 | YES | parallel: EX02 the export holding every owner's links is written with  | review-security: Exported CSV reports are created with default world-readable |
| RE03 | YES | parallel: EX03 CSV rows are built with format!, so a comma or quote in | review-bugs: export_csv and archive_all do not escape CSV fields; review-concurrency: export_csv overwrites shared report files non-atomically |
| RE04 | YES | archive_all builds a filename straight from the owner string, so an ow | review-security: Path traversal in archive_all via unvalidated owner field |
| RE05 | YES | parallel: EX06/EX07 the snapshot temp file has one fixed name in /tmp  | review-bugs: write_snapshot swallows rename errors, uses /tmp, and omits ; review-concurrency: Shared temporary path /tmp/linkd-snapshot.json races under c |
| RE06 | — | parallel: C21 the read error carries the server's filesystem path back |  |
| RW01 | YES | RUST-ONLY (parallel: X01) add_resolved does load-then-store instead of | review-concurrency: Non-atomic load-then-store loses increments in Metrics::add_ |
| RW02 | YES | the janitor checks for stop only before a 60s sleep, so shutdown waits | review-concurrency: Janitor thread leaks on drop, sleeps uninterruptibly, and is |
| RW03 | YES | RUST-ONLY (parallel: X03) warm_cache drops its JoinHandles without joi | review-concurrency: warm_cache drops JoinHandles without joining spawned threads |
| RW04 | YES | parallel: X04 check_targets returns on the first error; the remaining  | review-concurrency: check_targets keeps original SyncSender alive across rx.recv |
| RW05 | YES | RUST-ONLY (parallel: CA04) count_by_owner locks the same mutex a secon | review-concurrency: Guaranteed self-deadlock from re-locking non-reentrant Mutex |
| RM01 | YES | parallel: C24 the handler reads the whole request body with no size li | review-bugs: Server::handle blocks on read_to_end for HTTP/1.1 requests; review-concurrency: Unbounded thread-per-connection with blocking read_to_end an |
| RM02 | YES | parallel: C17 delete_link never checks the owner its doc promises to c | review-security: Missing ownership check on DELETE /links allows any user to  |
| RM03 | YES | parallel: C18 /out redirects to any address in ?next= -- an open redir | review-security: Unvalidated open redirect on GET /out?next=... with permanen |
| RM04 | YES | parallel: C19 the admin endpoint is gated on a request header the call | review-security: Admin endpoint trusts client-supplied X-Admin header instead |
| RM05 | YES | parallel: C20 /stats divides by the link count, panicking whenever the | review-bugs: Server::stats divides by zero when store is empty; review-security: Reachable panics while holding the store mutex permanently p |
| RM06 | YES | parallel: C16 redirect lowercases the code before lookup, but codes ar | review-bugs: Server::redirect lowercases code while Store preserves case |
| RM07 | YES | parallel: C23 wildcard CORS combined with Allow-Credentials on every r | review-security: Permissive CORS headers combine wildcard origin with Allow-C |
| RM08 | YES | parallel: S08 the 401 response echoes the rejected token back to the c | review-security: Reflected bearer token in HTTP 401 error response |
| RM09 | — | RUST-ONLY the auth path calls bearer_token on an absent Authorization  |  |
| RM10 | — | parallel: C26 janitor.stop() sits after an infinite accept loop, so it |  |
| RM11 | — | parallel: C25 no read or write timeout is ever set on an accepted stre |  |
| RM13 | YES | export_csv defaults an empty name to links.csv but read_report is hand | review-bugs: Server::report fails with HTTP 500 when `name` query param i |
| RM14 | YES | a bad ttl parses to 0 and mints an already-expired link, and a large v | review-bugs: Server::create_link turns invalid ttl into 0 and can overflo |
| RM15 | YES | every handler writes its HTTP response while still holding the global  | review-concurrency: Global Mutex<Store> held across blocking disk and network I/ |
| RM16 | YES | the link owner is taken from the request body instead of the authentic | review-security: Owner spoofing on POST /links trusts body field instead of a |
| RM17 | YES | JSON responses are built by string interpolation with no escaping, so  | review-bugs: Server::create_link formats JSON without escaping target; review-security: JSON injection in POST /links response body |
| RM12 | YES | parse_query never percent-decodes, and the POST body is parsed as a qu | review-bugs: parse_query does not percent-decode keys or values |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (medium) src/export.rs:36 — archive_all swallows file write errors
- (low) src/cache.rs:53 — Cache::peek treats expired entries as present
- (low) src/main.rs:243 — Server::respond hardcodes Content-Type: application/json
- (low) src/worker.rs:70 — JanitorStop does not implement Drop
- (medium) src/export.rs:61 — Non-atomic writeln! in append_audit can interleave lines across concurrent callers
- (critical) src/main.rs:249 — CRLF injection / HTTP response splitting via redirect_to Location header
- (high) src/main.rs:216 — GET /report exports every owner's links to any authenticated caller
- (medium) src/main.rs:223 — Verbose 500 error messages leak internal filesystem paths
- (medium) src/main.rs:46 — Server binds plaintext HTTP to all network interfaces (0.0.0.0)
