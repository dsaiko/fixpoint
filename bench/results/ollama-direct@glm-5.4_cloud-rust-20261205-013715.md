# ollama-direct@glm-5.4:cloud · rust · run 20261205-013715 (repeat 1)

recall **48/64** · 69 finding(s), 1 unmatched · 423884 tokens · 1130s

| seed | found | note | matched by |
|---|---|---|---|
| RS01 | YES | RUST-ONLY (parallel: C01) quota has no entry for a new owner, so get_m | review-bugs: create() panics on the quota map, so every POST /links crash; review-security: create() panics on any new owner and poisons the store mutex |
| RS02 | YES | parallel: C02 expiry comparison inverted: live links are deleted, expi | review-bugs: resolve() expiry test is inverted: live links are deleted, e |
| RS03 | YES | parallel: C03 rename validates `from` twice; `to` is never validated | review-bugs: rename() validates the source code twice and never validates; review-security: rename() validates the source code twice and never validates |
| RS04 | YES | parallel: C04 page clamps end past the slice length, so the last page  | review-bugs: page() sets the slice end to len()+1 and panics whenever siz; review-security: page() slices one past the end and panics on ordinary listin |
| RS05 | YES | RUST-ONLY (parallel: C05) usize division before scaling yields 0 for e | review-bugs: success_rate() always reports 0% unless every link was follo |
| RS06 | YES | parallel: C09 delete drops the link but never returns the owner's quot | review-bugs: delete() does not give the owner's quota slot back |
| RS07 | YES | parallel: C10 top sorts by hits ascending, so the leaderboard shows th | review-bugs: top() sorts ascending, returning the least-followed links fi |
| RS08 | YES | parallel: C11 by_owner matches owners by substring, so one owner sees  | review-bugs: by_owner() uses substring matching and returns other owners'; review-security: by_owner() matches owners by substring and leaks other owner |
| RS09 | YES | parallel: C12 extend re-dates an already-expired link, resurrecting a  | review-bugs: extend() revives expired links despite the documented 'expir; review-security: extend() revives expired links, contradicting the expiry pol |
| RS10 | — | RUST-ONLY (parallel: C14) quotas hands out a mutable reference to the  |  |
| RS11 | YES | parallel: C13 import inserts as it validates, so a bad code leaves the | review-bugs: import() is not atomic: a bad code leaves earlier links alre; review-security: import() is not atomic and skips target validation |
| RS12 | YES | parallel: C15 prune computes the before-count, throws it away, and ret | review-bugs: prune() returns the number of surviving links instead of the |
| RS13 | YES | RUST-ONLY expires_at unwraps a missing code and panics instead of retu | review-bugs: expires_at() panics when the code is unknown |
| RS14 | YES | RUST-ONLY (parallel: S02) short codes come from the clock's nanosecond | review-bugs: new_code() is derived only from subsecond nanos, producing c; review-security: Short codes are predictable and not unique |
| RA01 | YES | parallel: S01 the signing secret falls back to a hardcoded development | review-security: Hardcoded fallback secret |
| RA02 | YES | RUST-ONLY (parallel: S02) session tokens come from a hand-rolled LCG s | review-security: Session tokens are a deterministic function of the clock, so |
| RA03 | YES | parallel: S03 every issued session token is printed in cleartext | review-security: Session tokens are written to stdout |
| RA04 | YES | parallel: S04 verify never looks at expires_at, so a token works forev | review-bugs: verify() never checks expires_at, so expired sessions stay v; review-security: verify() ignores expires_at, so sessions never expire and ca |
| RA05 | YES | RUST-ONLY (parallel: S05) passwords are hashed with a djb2-style 64-bi | review-security: Passwords are hashed with unsalted DJB2 |
| RA06 | YES | RUST-ONLY (parallel: S06) bearer_token indexes parts[1] without checki | review-bugs: bearer_token() panics on any Authorization header without a  |
| RA07 | YES | parallel: S07 the admin check is always true, so require_admin rejects | review-bugs: require_admin() rejects every role because the condition use; review-security: require_admin() can never grant access because of an always- |
| RA08 | YES | RUST-ONLY secret_eq is documented as constant-time and is not: it retu | review-security: secret_eq() is not constant time despite its documentation |
| RA09 | — | verify scans every session linearly although the map is already keyed  |  |
| RC01 | — | RUST-ONLY get takes the WRITE lock on the read path, so every cache re |  |
| RC02 | YES | parallel: CA08 eviction drops whatever key iteration yields first, not | review-bugs: set() evicts an arbitrary entry, not the least recently used |
| RC03 | YES | RUST-ONLY utilization divides usizes before scaling so it is always 0, | review-bugs: utilization() truncates to 0% and divides by zero when limit; review-security: Cache utilization divides by the configured limit |
| RC04 | — | parallel: CA06 warm's peek and set are separately locked, so the janit |  |
| RC05 | YES | RUST-ONLY flush locks hits then entries while get locks entries then h | review-concurrency: Cache::flush and Cache::get acquire the entries and hits loc |
| RC06 | YES | sweep collects expired keys under a read lock, drops it, then deletes: | review-concurrency: Cache::sweep deletes entries that were refreshed between sca |
| RC07 | — | RUST-ONLY every lock() is unwrapped, so one panicking thread poisons t |  |
| RF01 | YES | parallel: CF01 a malformed LINKD_PORT silently becomes port 0 | review-bugs: Unparseable LINKD_PORT becomes 0 instead of keeping the defa |
| RF02 | YES | parallel: CF02 the parse-error branch logs 'keeping default' and then  | review-bugs: Invalid LINKD_TIMEOUT_MS sets the timeout to zero instead of |
| RF03 | YES | parallel: CF03 LINKD_CACHE_TTL_MS is documented in milliseconds and bu | review-bugs: LINKD_CACHE_TTL_MS is parsed as milliseconds but applied as  |
| RF04 | YES | parallel: CF04 LINKD_FETCH_LIMIT is parsed and validated, then thrown  | review-bugs: LINKD_FETCH_LIMIT is parsed and then discarded |
| RF05 | — | RUST-ONLY (parallel: CF05) any read error -- not just a missing file - |  |
| RF06 | YES | parallel: CF06 validate logs the problems it finds and returns Ok, so  | review-bugs: validate() always returns Ok, so an unusable config never fa; review-security: Config::validate() reports problems but always returns Ok |
| RE01 | YES | parallel: EX01 the report name comes from the query string and goes in | review-security: CSV export name is joined into the filesystem path without v |
| RE02 | YES | parallel: EX02 the export holding every owner's links is written with  | review-security: Report file is created world-readable despite the comment cl |
| RE03 | YES | parallel: EX03 CSV rows are built with format!, so a comma or quote in | review-bugs: CSV export does not escape fields, producing corrupt reports |
| RE04 | YES | archive_all builds a filename straight from the owner string, so an ow | review-bugs: archive_all() ignores write errors and reports success for t; review-security: archive_all() builds filenames from the raw owner string (pa |
| RE05 | YES | parallel: EX06/EX07 the snapshot temp file has one fixed name in /tmp  | review-bugs: write_snapshot() swallows the rename failure and can report ; review-concurrency: write_snapshot shares one /tmp path, so concurrent snapshots |
| RE06 | — | parallel: C21 the read error carries the server's filesystem path back |  |
| RW01 | YES | RUST-ONLY (parallel: X01) add_resolved does load-then-store instead of | review-concurrency: Metrics::add_resolved loses increments under concurrent requ |
| RW02 | YES | the janitor checks for stop only before a 60s sleep, so shutdown waits | review-concurrency: JanitorStop neither stops on drop nor treats sender disconne |
| RW03 | YES | RUST-ONLY (parallel: X03) warm_cache drops its JoinHandles without joi | review-bugs: warm_cache() returns before the warm threads finish, contrar; review-concurrency: warm_cache returns before its worker threads finish |
| RW04 | — | parallel: X04 check_targets returns on the first error; the remaining  |  |
| RW05 | YES | RUST-ONLY (parallel: CA04) count_by_owner locks the same mutex a secon | review-bugs: count_by_owner() locks the same mutex twice and deadlocks; review-concurrency: count_by_owner locks the store mutex twice and deadlocks |
| RM01 | YES | parallel: C24 the handler reads the whole request body with no size li | review-bugs: Handler reads the socket to EOF before responding, deadlocki; review-concurrency: Unbounded handler threads block forever in read_to_end; cfg. |
| RM02 | YES | parallel: C17 delete_link never checks the owner its doc promises to c | review-security: DELETE /links removes any link without checking ownership |
| RM03 | YES | parallel: C18 /out redirects to any address in ?next= -- an open redir | review-security: GET /out is an open redirect |
| RM04 | YES | parallel: C19 the admin endpoint is gated on a request header the call | review-security: Admin access is granted by a client-supplied x-admin header |
| RM05 | YES | parallel: C20 /stats divides by the link count, panicking whenever the | review-bugs: stats divides by zero when the store is empty; review-concurrency: Store mutex poisoning is never handled: one handler panic pe |
| RM06 | YES | parallel: C16 redirect lowercases the code before lookup, but codes ar | review-bugs: redirect lowercases the code, so mixed-case codes stored via |
| RM07 | YES | parallel: C23 wildcard CORS combined with Allow-Credentials on every r | review-security: Permissive CORS with credentials on every response |
| RM08 | — | parallel: S08 the 401 response echoes the rejected token back to the c |  |
| RM09 | — | RUST-ONLY the auth path calls bearer_token on an absent Authorization  |  |
| RM10 | — | parallel: C26 janitor.stop() sits after an infinite accept loop, so it |  |
| RM11 | — | parallel: C25 no read or write timeout is ever set on an accepted stre |  |
| RM13 | — | export_csv defaults an empty name to links.csv but read_report is hand |  |
| RM14 | — | a bad ttl parses to 0 and mints an already-expired link, and a large v |  |
| RM15 | — | every handler writes its HTTP response while still holding the global  |  |
| RM16 | YES | the link owner is taken from the request body instead of the authentic | review-security: Link owner is taken from the request body instead of the aut |
| RM17 | YES | JSON responses are built by string interpolation with no escaping, so  | review-security: Created-link JSON is built by string formatting with an unes |
| RM12 | — | parse_query never percent-decodes, and the POST body is parsed as a qu |  |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (high) src/main.rs:251 — Unvalidated link target is interpolated into the Location response header (stored header i
