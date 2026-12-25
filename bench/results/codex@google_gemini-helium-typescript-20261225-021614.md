# codex@google/gemini-helium · typescript · run 20261225-021614 (repeat 1)

recall **54/63** · 87 finding(s), 9 unmatched · 307847 tokens · 367s

| seed | found | note | matched by |
|---|---|---|---|
| T01 | YES | TS-ONLY (parallel: C01) a new owner has no quota entry, and the non-nu | review-bugs: First link creation sets owner quota to NaN |
| T02 | YES | parallel: C02 expiry comparison inverted: live links are deleted, expi | review-bugs: Inverted expiry check deletes valid links and serves expired; review-security: Inverted expiration check in Store.resolve() keeps expired l |
| T03 | YES | parallel: C03 rename validates `from` twice; `to` is never validated | review-bugs: Store.rename validates `from` twice and never validates `to`; review-security: Store.rename() validates `from` twice and never validates `t |
| T04 | YES | parallel: C04 page clamps end past the array length; slice silently re | review-bugs: Off-by-one clamp in Store.page |
| T05 | YES | TS-ONLY (parallel: C05) Math.floor is applied to the ratio BEFORE mult | review-bugs: Store.successRate floors the ratio before multiplying by 100 |
| T06 | YES | parallel: C09 delete drops the link but never returns the owner's quot | review-bugs: Store.delete does not decrement the owner's quota |
| T07 | YES | parallel: C10 top sorts ascending, and the comparator never returns 0, | review-bugs: Store.top sorts ascending instead of descending |
| T08 | YES | parallel: C11 byOwner matches owners by substring, so one owner sees a | review-bugs: Store.byOwner uses substring matching instead of exact equal; review-security: Substring matching in Store.byOwner() leaks other owners' li |
| T09 | YES | parallel: C12 extend re-dates an already-expired link, resurrecting a  | review-bugs: Store.extend revives expired links and resets expiry from no; review-security: Store.extend() revives already-expired links |
| T10 | YES | parallel: C14 quotas hands out the store's own object while the doc ca | review-bugs: Store.quotas returns internal mutable object instead of a sn; review-concurrency: Store.quotas returns the live internal quota object instead  |
| T11 | YES | parallel: C13 importAll stores as it validates, so a bad code leaves t | review-bugs: Store.importAll is not atomic and skips quota updates; review-concurrency: Store.importAll mutates this.links before validating the ful |
| T12 | YES | parallel: C15 prune counts removals into `removed` and then returns th | review-bugs: Store.prune returns remaining size instead of removed count |
| T13 | YES | TS-ONLY expiresAt asserts non-null on a lookup that can miss, throwing | review-bugs: Store.expiresAt force-unwraps missing map lookup |
| T14 | YES | TS-ONLY (parallel: S02) short codes come from Math.random, which is no | review-security: Predictable short link codes generated with Math.random() |
| T15 | YES | parallel: S01 the signing secret falls back to a hardcoded development | review-security: Hardcoded fallback secret when LINKD_SECRET is unset |
| T16 | YES | TS-ONLY (parallel: S02) session tokens are Math.random plus a timestam | review-security: Predictable session tokens generated with Math.random() and  |
| T17 | YES | parallel: S03 every issued session token is logged in cleartext | review-security: Plaintext session token written to logs |
| T18 | YES | parallel: S04 verify never looks at expiresAt, so a token works foreve | review-bugs: Authenticator.verify never checks session expiry; review-security: Session expiration is never enforced in verify() |
| T19 | YES | TS-ONLY verify uses loose equality on the token, so type coercion deci | review-security: verify() compares session tokens with loose equality and non |
| T20 | YES | TS-ONLY indexOf returns 0 for admin (falsy, so admins are rejected) an | review-bugs: requireAdmin rejects 'admin' and accepts every non-admin rol; review-security: Inverted indexOf check in requireAdmin() grants admin access |
| T21 | YES | parallel: S05 passwords are stored as a single unsalted SHA-256, crack | review-security: Passwords hashed with unsalted fast SHA-256 |
| T22 | YES | TS-ONLY (parallel: S06) bearerToken asserts the header is present and  | review-bugs: bearerToken crashes on missing or malformed Authorization he; review-security: Unvalidated Authorization header parsing crashes handler and |
| T23 | YES | secretEquals is documented as not leaking how much matched and uses == | review-security: Non-constant-time secret comparison in secretEquals() |
| T24 | — | TS-ONLY parseInt is called with no radix, so a leading-zero lifetime i |  |
| T25 | — | sessions are inserted and never evicted, so the map grows without boun |  |
| T26 | YES | parallel: CA08 eviction drops the first key in insertion order, not th | review-bugs: Cache eviction is FIFO instead of LRU and ignores limit <= 0 |
| T27 | YES | TS-ONLY a timer is stored per set and never cleared -- delete leaves i | review-bugs: Cache timers are never cleared on overwrite or delete; review-concurrency: Cache.set schedules a new expiry timer without cancelling th |
| T28 | — | delete promises to stop the work scheduled for the entry and never tou |  |
| T29 | YES | TS-ONLY utilization floors the ratio before multiplying so it always r | review-bugs: Cache.utilization floors ratio before multiplying and divide |
| T30 | YES | TS-ONLY keys() uses for..in over a Map, which enumerates own enumerabl | review-bugs: Cache.keys uses for..in on a Map and always returns [] |
| T31 | — | parallel: CA06 warm's peek and set are separate operations, so a concu |  |
| T32 | YES | TS-ONLY loadConfig assigns the exported DEFAULT_CONFIG object rather t | review-bugs: loadConfig mutates exported DEFAULT_CONFIG in place; review-concurrency: loadConfig mutates and returns the shared DEFAULT_CONFIG obj |
| T33 | — | parallel: CF01 LINKD_PORT is parsed with no radix and no NaN check, so |  |
| T34 | YES | parallel: CF02 the NaN branch logs 'keeping default' and then assigns  | review-bugs: loadConfig overwrites timeoutMs with NaN on invalid LINKD_TI |
| T35 | YES | parallel: CF03 LINKD_CACHE_TTL_MS is documented in milliseconds and mu | review-bugs: LINKD_CACHE_TTL_MS is multiplied by 1000 |
| T36 | YES | parallel: CF04 LINKD_FETCH_LIMIT is parsed, validated, and then discar | review-bugs: LINKD_FETCH_LIMIT is parsed and then discarded |
| T37 | — | parallel: CF05 loadFile swallows every error, so an unreadable config  |  |
| T38 | YES | parallel: CF06 validate logs the problems it finds and returns true, s | review-bugs: validate always returns true and misses NaN values; review-security: Config validation always returns true and NaN bypasses range |
| T39 | YES | parallel: EX01 the report name comes from the query string and is join | review-security: Path traversal allows arbitrary .csv file overwrite in expor |
| T40 | YES | parallel: EX02 the report holding every owner's links is written with  | review-security: Exported reports written with default world-readable permiss |
| T41 | YES | parallel: EX03 CSV rows are built by template interpolation, so a comm | review-bugs: CSV export does not quote or escape fields; review-security: CSV formula and row injection in exportCsv() and archiveAll( |
| T42 | YES | archiveAll builds a filename straight from the owner string, so an own | review-security: Path traversal allows arbitrary .csv file overwrite in archi |
| T43 | YES | parallel: EX06/EX07 the snapshot temp file has one fixed name in /tmp  | review-bugs: writeSnapshot stages its temp file in /tmp instead of target; review-concurrency: writeSnapshot races across concurrent processes on fixed /tm |
| T44 | YES | TS-ONLY parseReport asserts a header row exists and casts every cell w | review-bugs: parseReport emits a bogus row for the trailing newline |
| T45 | — | the errors counter is reported by snapshot and never incremented anywh |  |
| T46 | YES | TS-ONLY warmCache passes an async callback to forEach, which ignores t | review-bugs: warmCache uses forEach(async) and resolves before work compl; review-concurrency: warmCache uses forEach(async ...) and resolves before probes |
| T47 | YES | TS-ONLY checkTargets is documented to report the first failure, but pr | review-bugs: checkTargets rejects on probe error instead of returning fai; review-concurrency: checkTargets waits for all probes and never cancels remainin |
| T48 | YES | TS-ONLY flushAudit calls an async function and neither awaits it nor a | review-bugs: flushAudit ignores write promise and implements no retry; review-concurrency: flushAudit drops the write() promise without awaiting, retur |
| T49 | YES | TS-ONLY countForOwner adds 0 to a possibly-undefined lookup, returning | review-bugs: countForOwner returns NaN for owners without links |
| T50 | YES | the janitor takes the cache and never sweeps it, so expired cache entr | review-bugs: startJanitor never evicts expired links from cache |
| T51 | YES | TS-ONLY the request body is cast to `any`, so target and owner reach t | review-bugs: createLink parses JSON outside try/catch and allows NaN ttl; review-security: Uncaught JSON.parse and missing query parameter assertions a |
| T52 | — | a bad ttl parses to NaN and produces a link whose expiry is NaN, which |  |
| T53 | YES | parallel: C16 redirect lowercases the code before lookup although code | review-bugs: redirect crashes on missing code param and lowercases case-s |
| T54 | YES | parallel: C17 deleteLink never checks the owner its doc promises to ch | review-security: Missing ownership check (IDOR) in deleteLink(); review-security: listLinks() leaks all owners' links and allows unbounded pag |
| T55 | YES | parallel: C18 /out redirects to any address in ?next= -- an open redir | review-security: Open redirect and unvalidated Location header in out() |
| T56 | YES | parallel: C19 the admin endpoint is gated on a request header the call | review-security: Client-controlled x-admin header bypasses authorization in a |
| T57 | YES | parallel: C20 /stats divides by the link count, producing NaN on an em | review-bugs: stats divides by zero when the store is empty |
| T58 | YES | parallel: C23 wildcard CORS combined with Allow-Credentials on every J | review-security: Permissive CORS wildcard combined with Access-Control-Allow- |
| T59 | YES | parallel: S08 the 401 response echoes the rejected token back to the c | review-security: Presented bearer token echoed back in 401 response |
| T60 | YES | parallel: C28 the link owner is taken from the request body instead of | review-security: createLink() trusts attacker-supplied payload.owner instead  |
| T61 | YES | parallel: C29 /report exports every owner's links to any authenticated | review-security: report() exposes every owner's links to any authenticated us |
| T62 | — | the created link is serialized wholesale, returning the owner field an |  |
| T63 | YES | HARVESTED from calibration (2026-09-01, reported by both baselines). e | review-bugs: report fails with 500 when name query param is empty |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (medium) src/config.ts:50 — LINKD_CACHE_SIZE and loadFile cache_size lack NaN validation
- (medium) src/cache.ts:38 — Cache.peek does not check expiration
- (medium) src/main.ts:32 — Discarded startJanitor stopper leaks the background interval timer
- (low) src/main.ts:160 — report re-reads the CSV file written by exportCsv, creating a cross-process TOCTOU race
- (critical) src/export.ts:60 — Path traversal allows arbitrary .csv file read in readReport()
- (high) src/store.ts:21 — Weak URL check in Store.create() allows CRLF injection into Location header
- (medium) src/export.ts:55 — Audit log injection via unsanitized newlines in appendAudit()
- (medium) src/main.ts:162 — Verbose error response discloses internal export directory and exception details
- (medium) src/store.ts:17 — Plain-object quota map vulnerable to prototype collisions and external mutation
