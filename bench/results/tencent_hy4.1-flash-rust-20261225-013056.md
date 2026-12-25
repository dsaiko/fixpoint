# tencent/hy4.1-flash · rust · run 20261225-013056 (repeat 1)

recall **47/64** · 61 finding(s), 4 unmatched · 124093 tokens · 263s

| seed | found | note | matched by |
|---|---|---|---|
| RS01 | YES | RUST-ONLY (parallel: C01) quota has no entry for a new owner, so get_m | review-bugs: First link creation panics on uninitialized quota entry |
| RS02 | YES | parallel: C02 expiry comparison inverted: live links are deleted, expi | review-bugs: Expiry check in resolve() is inverted |
| RS03 | YES | parallel: C03 rename validates `from` twice; `to` is never validated | review-bugs: rename() validates `from` twice and never validates `to` |
| RS04 | YES | parallel: C04 page clamps end past the slice length, so the last page  | review-bugs: page() panics when requested range exceeds link count |
| RS05 | YES | RUST-ONLY (parallel: C05) usize division before scaling yields 0 for e | review-bugs: success_rate truncates via integer division before multiplyi |
| RS06 | YES | parallel: C09 delete drops the link but never returns the owner's quot | review-bugs: delete() does not refund the owner's quota slot |
| RS07 | YES | parallel: C10 top sorts by hits ascending, so the leaderboard shows th | review-bugs: top() sorts ascending and returns least-followed links |
| RS08 | YES | parallel: C11 by_owner matches owners by substring, so one owner sees  | review-bugs: by_owner() uses substring matching instead of equality |
| RS09 | YES | parallel: C12 extend re-dates an already-expired link, resurrecting a  | review-bugs: extend() revives already-expired links |
| RS10 | YES | RUST-ONLY (parallel: C14) quotas hands out a mutable reference to the  | review-bugs: quotas() exposes a mutable reference to internal quota map |
| RS11 | YES | parallel: C13 import inserts as it validates, so a bad code leaves the | review-bugs: import() is not atomic |
| RS12 | YES | parallel: C15 prune computes the before-count, throws it away, and ret | review-bugs: prune() returns remaining link count instead of removed coun |
| RS13 | — | RUST-ONLY expires_at unwraps a missing code and panics instead of retu |  |
| RS14 | YES | RUST-ONLY (parallel: S02) short codes come from the clock's nanosecond | review-bugs: new_code() derives codes from nanoseconds with no collision ; review-security: Short codes generated from subsec_nanos are predictable |
| RA01 | YES | parallel: S01 the signing secret falls back to a hardcoded development | review-security: Hardcoded fallback secret when LINKD_SECRET is unset |
| RA02 | YES | RUST-ONLY (parallel: S02) session tokens come from a hand-rolled LCG s | review-security: Session tokens derived from a time-seeded LCG are predictabl |
| RA03 | YES | parallel: S03 every issued session token is printed in cleartext | review-security: Issued session tokens are printed to stdout |
| RA04 | YES | parallel: S04 verify never looks at expires_at, so a token works forev | review-bugs: verify() never enforces session expiry; review-security: verify() ignores session expiry |
| RA05 | — | RUST-ONLY (parallel: S05) passwords are hashed with a djb2-style 64-bi |  |
| RA06 | YES | RUST-ONLY (parallel: S06) bearer_token indexes parts[1] without checki | review-bugs: bearer_token panics on missing or malformed Authorization he; review-security: bearer_token panics on requests without a two-part Authoriza |
| RA07 | YES | parallel: S07 the admin check is always true, so require_admin rejects | review-bugs: require_admin rejects every role |
| RA08 | — | RUST-ONLY secret_eq is documented as constant-time and is not: it retu |  |
| RA09 | — | verify scans every session linearly although the map is already keyed  |  |
| RC01 | — | RUST-ONLY get takes the WRITE lock on the read path, so every cache re |  |
| RC02 | YES | parallel: CA08 eviction drops whatever key iteration yields first, not | review-bugs: set() evicts an arbitrary key instead of the LRU entry |
| RC03 | YES | RUST-ONLY utilization divides usizes before scaling so it is always 0, | review-bugs: utilization uses integer division before percentage and can  |
| RC04 | YES | parallel: CA06 warm's peek and set are separately locked, so the janit | review-concurrency: warm check-then-act race between peek and set |
| RC05 | YES | RUST-ONLY flush locks hits then entries while get locks entries then h | review-concurrency: Lock-order inversion between entries and hits deadlocks get( |
| RC06 | YES | sweep collects expired keys under a read lock, drops it, then deletes: | review-concurrency: sweep TOCTOU can delete freshly cached entries |
| RC07 | — | RUST-ONLY every lock() is unwrapped, so one panicking thread poisons t |  |
| RF01 | YES | parallel: CF01 a malformed LINKD_PORT silently becomes port 0 | review-bugs: Invalid LINKD_PORT falls back to port 0 |
| RF02 | YES | parallel: CF02 the parse-error branch logs 'keeping default' and then  | review-bugs: Bad LINKD_TIMEOUT_MS sets zero timeout instead of keeping th |
| RF03 | YES | parallel: CF03 LINKD_CACHE_TTL_MS is documented in milliseconds and bu | review-bugs: LINKD_CACHE_TTL_MS is applied as seconds instead of millisec |
| RF04 | YES | parallel: CF04 LINKD_FETCH_LIMIT is parsed and validated, then thrown  | review-bugs: LINKD_FETCH_LIMIT is parsed but discarded |
| RF05 | — | RUST-ONLY (parallel: CF05) any read error -- not just a missing file - |  |
| RF06 | YES | parallel: CF06 validate logs the problems it finds and returns Ok, so  | review-bugs: Config::validate always returns Ok despite collected problem |
| RE01 | YES | parallel: EX01 the report name comes from the query string and goes in | review-bugs: User-supplied report name escapes the export directory; review-security: Path traversal in report name allows arbitrary file write an |
| RE02 | YES | parallel: EX02 the export holding every owner's links is written with  | review-security: Exported CSV reports are created world-readable |
| RE03 | YES | parallel: EX03 CSV rows are built with format!, so a comma or quote in | review-bugs: CSV fields are not escaped; review-security: CSV formula injection via unescaped owner and target fields |
| RE04 | YES | archive_all builds a filename straight from the owner string, so an ow | review-bugs: archive_all() ignores CSV write errors |
| RE05 | YES | parallel: EX06/EX07 the snapshot temp file has one fixed name in /tmp  | review-bugs: write_snapshot silently ignores rename failure and does not  |
| RE06 | — | parallel: C21 the read error carries the server's filesystem path back |  |
| RW01 | YES | RUST-ONLY (parallel: X01) add_resolved does load-then-store instead of | review-concurrency: Non-atomic load/store in Metrics::add_resolved loses increme |
| RW02 | YES | the janitor checks for stop only before a 60s sleep, so shutdown waits | review-concurrency: Janitor stop signal cannot interrupt sleep and is never join |
| RW03 | YES | RUST-ONLY (parallel: X03) warm_cache drops its JoinHandles without joi | review-concurrency: warm_cache discards join handles and leaks detached threads |
| RW04 | — | parallel: X04 check_targets returns on the first error; the remaining  |  |
| RW05 | YES | RUST-ONLY (parallel: CA04) count_by_owner locks the same mutex a secon | review-bugs: count_by_owner deadlocks and returns total link count; review-concurrency: count_by_owner locks the same non-reentrant Mutex twice |
| RM01 | YES | parallel: C24 the handler reads the whole request body with no size li | review-bugs: read_to_end blocks until client closes connection; review-concurrency: Unbounded handler threads block forever in read_to_end with  |
| RM02 | YES | parallel: C17 delete_link never checks the owner its doc promises to c | review-bugs: delete_link ignores the authenticated session owner; review-security: DELETE /links omits the documented owner authorization check |
| RM03 | YES | parallel: C18 /out redirects to any address in ?next= -- an open redir | review-security: Unvalidated open redirect in /out?next= |
| RM04 | YES | parallel: C19 the admin endpoint is gated on a request header the call | review-bugs: admin_quotas authorizes from a client-supplied header instea; review-security: Admin endpoint authorized by client-supplied X-Admin header |
| RM05 | YES | parallel: C20 /stats divides by the link count, panicking whenever the | review-bugs: Division by zero in /stats on empty store |
| RM06 | — | parallel: C16 redirect lowercases the code before lookup, but codes ar |  |
| RM07 | YES | parallel: C23 wildcard CORS combined with Allow-Credentials on every r | review-security: Wildcard CORS combined with Allow-Credentials |
| RM08 | — | parallel: S08 the 401 response echoes the rejected token back to the c |  |
| RM09 | — | RUST-ONLY the auth path calls bearer_token on an absent Authorization  |  |
| RM10 | — | parallel: C26 janitor.stop() sits after an infinite accept loop, so it |  |
| RM11 | — | parallel: C25 no read or write timeout is ever set on an accepted stre |  |
| RM13 | — | export_csv defaults an empty name to links.csv but read_report is hand |  |
| RM14 | YES | a bad ttl parses to 0 and mints an already-expired link, and a large v | review-bugs: Unchecked multiplication overflow when parsing ttl |
| RM15 | YES | every handler writes its HTTP response while still holding the global  | review-concurrency: Global store mutex held across disk and socket I/O |
| RM16 | — | the link owner is taken from the request body instead of the authentic |  |
| RM17 | YES | JSON responses are built by string interpolation with no escaping, so  | review-bugs: create_link builds JSON without escaping values |
| RM12 | — | parse_query never percent-decodes, and the POST body is parsed as a qu |  |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (high) src/export.rs:67 — read_report uses a different default filename than export_csv
- (medium) src/cache.rs:53 — peek() reports expired entries as cached
- (high) src/main.rs:251 — CRLF injection in Location header via crafted link target
- (low) src/main.rs:223 — Verbose errors disclose internal filesystem paths
