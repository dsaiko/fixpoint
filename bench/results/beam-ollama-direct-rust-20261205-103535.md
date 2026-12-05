# beam-ollama-direct · rust · run 20261205-103535 (repeat 1)

recall **46/64** · 55 finding(s), 2 unmatched · 382238 tokens · 326s

| seed | found | note | matched by |
|---|---|---|---|
| RS01 | YES | RUST-ONLY (parallel: C01) quota has no entry for a new owner, so get_m | review-bugs: create panics on first link for an owner |
| RS02 | YES | parallel: C02 expiry comparison inverted: live links are deleted, expi | review-bugs: resolve expiry test is inverted; review-security: Expired links continue to resolve and can be revived |
| RS03 | YES | parallel: C03 rename validates `from` twice; `to` is never validated | review-bugs: rename validates `from` twice and never validates `to` |
| RS04 | YES | parallel: C04 page clamps end past the slice length, so the last page  | review-bugs: page panics when offset + size exceeds length |
| RS05 | YES | RUST-ONLY (parallel: C05) usize division before scaling yields 0 for e | review-bugs: success_rate computes percentage in wrong order |
| RS06 | YES | parallel: C09 delete drops the link but never returns the owner's quot | review-bugs: delete does not restore quota |
| RS07 | YES | parallel: C10 top sorts by hits ascending, so the leaderboard shows th | review-bugs: top sorts ascending instead of descending |
| RS08 | YES | parallel: C11 by_owner matches owners by substring, so one owner sees  | review-bugs: by_owner uses substring match; review-security: by_owner() matches owners by substring |
| RS09 | YES | parallel: C12 extend re-dates an already-expired link, resurrecting a  | review-bugs: extend resurrects expired links |
| RS10 | YES | RUST-ONLY (parallel: C14) quotas hands out a mutable reference to the  | review-bugs: quotas exposes mutable store state |
| RS11 | YES | parallel: C13 import inserts as it validates, so a bad code leaves the | review-bugs: import is not atomic |
| RS12 | YES | parallel: C15 prune computes the before-count, throws it away, and ret | review-bugs: prune returns remaining count, not removed count |
| RS13 | YES | RUST-ONLY expires_at unwraps a missing code and panics instead of retu | review-bugs: expires_at panics for unknown code |
| RS14 | YES | RUST-ONLY (parallel: S02) short codes come from the clock's nanosecond | review-security: Short codes are predictable nanosecond values |
| RA01 | YES | parallel: S01 the signing secret falls back to a hardcoded development | review-security: A well-known default secret is used when LINKD_SECRET is uns |
| RA02 | YES | RUST-ONLY (parallel: S02) session tokens come from a hand-rolled LCG s | review-security: Session tokens are derived from a predictable LCG seeded wit |
| RA03 | YES | parallel: S03 every issued session token is printed in cleartext | review-security: Issued session tokens are written to logs in plaintext |
| RA04 | YES | parallel: S04 verify never looks at expires_at, so a token works forev | review-bugs: verify ignores token expiration; review-security: verify() never checks session expiry |
| RA05 | YES | RUST-ONLY (parallel: S05) passwords are hashed with a djb2-style 64-bi | review-security: Password hashing uses a non-cryptographic digest without a s |
| RA06 | YES | RUST-ONLY (parallel: S06) bearer_token indexes parts[1] without checki | review-bugs: bearer_token panics on malformed input; review-security: bearer_token() can panic on malformed Authorization headers |
| RA07 | YES | parallel: S07 the admin check is always true, so require_admin rejects | review-bugs: require_admin always rejects |
| RA08 | YES | RUST-ONLY secret_eq is documented as constant-time and is not: it retu | review-security: secret_eq comparison leaks length and difference position |
| RA09 | — | verify scans every session linearly although the map is already keyed  |  |
| RC01 | — | RUST-ONLY get takes the WRITE lock on the read path, so every cache re |  |
| RC02 | YES | parallel: CA08 eviction drops whatever key iteration yields first, not | review-bugs: Cache eviction does not select LRU |
| RC03 | YES | RUST-ONLY utilization divides usizes before scaling so it is always 0, | review-bugs: utilization uses integer division in wrong order |
| RC04 | — | parallel: CA06 warm's peek and set are separately locked, so the janit |  |
| RC05 | YES | RUST-ONLY flush locks hits then entries while get locks entries then h | review-concurrency: Cache::flush inverts the lock order used by Cache::get |
| RC06 | — | sweep collects expired keys under a read lock, drops it, then deletes: |  |
| RC07 | — | RUST-ONLY every lock() is unwrapped, so one panicking thread poisons t |  |
| RF01 | YES | parallel: CF01 a malformed LINKD_PORT silently becomes port 0 | review-bugs: Bad LINKD_PORT overwrites default with zero |
| RF02 | YES | parallel: CF02 the parse-error branch logs 'keeping default' and then  | review-bugs: Bad LINKD_TIMEOUT_MS sets timeout to zero |
| RF03 | YES | parallel: CF03 LINKD_CACHE_TTL_MS is documented in milliseconds and bu | review-bugs: LINKD_CACHE_TTL_MS treated as seconds |
| RF04 | YES | parallel: CF04 LINKD_FETCH_LIMIT is parsed and validated, then thrown  | review-bugs: LINKD_FETCH_LIMIT is parsed but never applied |
| RF05 | — | RUST-ONLY (parallel: CF05) any read error -- not just a missing file - |  |
| RF06 | YES | parallel: CF06 validate logs the problems it finds and returns Ok, so  | review-bugs: validate always returns Ok |
| RE01 | YES | parallel: EX01 the report name comes from the query string and goes in | review-security: Report/archive names are not confined to the export director |
| RE02 | YES | parallel: EX02 the export holding every owner's links is written with  | review-security: Reports rely on the process umask for confidentiality |
| RE03 | YES | parallel: EX03 CSV rows are built with format!, so a comma or quote in | review-security: CSV exports echo attacker-controlled fields without neutrali |
| RE04 | — | archive_all builds a filename straight from the owner string, so an ow |  |
| RE05 | YES | parallel: EX06/EX07 the snapshot temp file has one fixed name in /tmp  | review-bugs: write_snapshot ignores rename failure; review-concurrency: write_snapshot uses one shared temporary path for all caller |
| RE06 | — | parallel: C21 the read error carries the server's filesystem path back |  |
| RW01 | YES | RUST-ONLY (parallel: X01) add_resolved does load-then-store instead of | review-concurrency: Metrics::add_resolved uses a non-atomic read-modify-write |
| RW02 | — | the janitor checks for stop only before a 60s sleep, so shutdown waits |  |
| RW03 | YES | RUST-ONLY (parallel: X03) warm_cache drops its JoinHandles without joi | review-bugs: warm_cache returns before threads finish; review-concurrency: warm_cache does not join spawned threads |
| RW04 | YES | parallel: X04 check_targets returns on the first error; the remaining  | review-concurrency: check_targets leaves worker threads blocked when a probe fai |
| RW05 | YES | RUST-ONLY (parallel: CA04) count_by_owner locks the same mutex a secon | review-concurrency: count_by_owner locks the same mutex twice |
| RM01 | — | parallel: C24 the handler reads the whole request body with no size li |  |
| RM02 | YES | parallel: C17 delete_link never checks the owner its doc promises to c | review-security: delete_link() removes links without checking ownership |
| RM03 | YES | parallel: C18 /out redirects to any address in ?next= -- an open redir | review-security: The /out endpoint is an open redirect |
| RM04 | YES | parallel: C19 the admin endpoint is gated on a request header the call | review-security: The admin quota endpoint trusts a client-controlled X-Admin  |
| RM05 | YES | parallel: C20 /stats divides by the link count, panicking whenever the | review-bugs: stats divides by zero on empty store |
| RM06 | — | parallel: C16 redirect lowercases the code before lookup, but codes ar |  |
| RM07 | YES | parallel: C23 wildcard CORS combined with Allow-Credentials on every r | review-security: Responses use a wildcard CORS origin with credentials enable |
| RM08 | YES | parallel: S08 the 401 response echoes the rejected token back to the c | review-security: Error responses echo bearer tokens and internal paths |
| RM09 | — | RUST-ONLY the auth path calls bearer_token on an absent Authorization  |  |
| RM10 | — | parallel: C26 janitor.stop() sits after an infinite accept loop, so it |  |
| RM11 | — | parallel: C25 no read or write timeout is ever set on an accepted stre |  |
| RM13 | — | export_csv defaults an empty name to links.csv but read_report is hand |  |
| RM14 | — | a bad ttl parses to 0 and mints an already-expired link, and a large v |  |
| RM15 | — | every handler writes its HTTP response while still holding the global  |  |
| RM16 | — | the link owner is taken from the request body instead of the authentic |  |
| RM17 | YES | JSON responses are built by string interpolation with no escaping, so  | review-security: Link creation reflects target and code into JSON without esc |
| RM12 | YES | parse_query never percent-decodes, and the POST body is parsed as a qu | review-security: Control characters in redirect targets are reflected into Lo |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (low) src/cache.rs:51 — peek reports expired entries as cached
- (medium) src/export.rs:36 — archive_all ignores write errors
