# nvidia/nemotron-3-ultra-550b-a55b:free · typescript · run 20261129-231021 (repeat 1)

recall **38/63** · 75 finding(s), 12 unmatched · 215659 tokens · 824s

| seed | found | note | matched by |
|---|---|---|---|
| T01 | — | TS-ONLY (parallel: C01) a new owner has no quota entry, and the non-nu |  |
| T02 | YES | parallel: C02 expiry comparison inverted: live links are deleted, expi | review-bugs: resolve() deletes link if NOT expired (inverted condition); review-concurrency: resolve() check-then-act race with janitor - link deleted be |
| T03 | YES | parallel: C03 rename validates `from` twice; `to` is never validated | review-bugs: rename() validates 'from' twice, never validates 'to'; review-security: rename() validates 'from' code twice, never validates 'to' c |
| T04 | — | parallel: C04 page clamps end past the array length; slice silently re |  |
| T05 | YES | TS-ONLY (parallel: C05) Math.floor is applied to the ratio BEFORE mult | review-security: successRate() uses integer division incorrectly - always ret |
| T06 | YES | parallel: C09 delete drops the link but never returns the owner's quot | review-bugs: delete() doesn't decrement owner quota - quota never decreas; review-concurrency: delete() doesn't decrement quota - quota tracking drifts |
| T07 | YES | parallel: C10 top sorts ascending, and the comparator never returns 0, | review-bugs: top() sorts ascending (lowest hits first), comment says 'mos |
| T08 | YES | parallel: C11 byOwner matches owners by substring, so one owner sees a | review-bugs: byOwner() uses substring match (includes) not exact match; review-security: byOwner() uses substring match instead of exact match |
| T09 | YES | parallel: C12 extend re-dates an already-expired link, resurrecting a  | review-bugs: extend() revives expired links despite comment saying expiry; review-security: extend() allows extending already-expired links |
| T10 | YES | parallel: C14 quotas hands out the store's own object while the doc ca | review-concurrency: quotas() returns direct reference to internal quota object - |
| T11 | YES | parallel: C13 importAll stores as it validates, so a bad code leaves t | review-bugs: importAll() not atomic - partial failure leaves store partia; review-concurrency: importAll() claims atomic but isn't - partial failure leaves |
| T12 | YES | parallel: C15 prune counts removals into `removed` and then returns th | review-bugs: prune() returns remaining count instead of removed count; review-security: prune() returns links.size instead of removed count |
| T13 | YES | TS-ONLY expiresAt asserts non-null on a lookup that can miss, throwing | review-bugs: expiresAt() uses non-null assertion, throws if code not foun; review-concurrency: expiresAt() uses non-null assertion but link may be deleted  |
| T14 | YES | TS-ONLY (parallel: S02) short codes come from Math.random, which is no | review-security: Insecure short code generation using Math.random() |
| T15 | YES | parallel: S01 the signing secret falls back to a hardcoded development | review-security: Hardcoded default secret 'dev-secret-do-not-use' used in pro |
| T16 | YES | TS-ONLY (parallel: S02) session tokens are Math.random plus a timestam | review-security: Cryptographically insecure token generation using Math.rando |
| T17 | — | parallel: S03 every issued session token is logged in cleartext |  |
| T18 | — | parallel: S04 verify never looks at expiresAt, so a token works foreve |  |
| T19 | YES | TS-ONLY verify uses loose equality on the token, so type coercion deci | review-bugs: Loose equality (==) used for token comparison |
| T20 | YES | TS-ONLY indexOf returns 0 for admin (falsy, so admins are rejected) an | review-bugs: requireAdmin uses indexOf incorrectly - returns false for 'a; review-security: Admin role authorization check inverted - admins denied acce |
| T21 | YES | parallel: S05 passwords are stored as a single unsalted SHA-256, crack | review-security: Password hashing uses unsalted SHA-256 - vulnerable to rainb |
| T22 | YES | TS-ONLY (parallel: S06) bearerToken asserts the header is present and  | review-bugs: bearerToken crashes on missing or malformed Authorization he; review-security: bearerToken crashes on missing/malformed Authorization heade |
| T23 | YES | secretEquals is documented as not leaking how much matched and uses == | review-security: Timing attack vulnerability in secretEquals - uses === for s |
| T24 | — | TS-ONLY parseInt is called with no radix, so a leading-zero lifetime i |  |
| T25 | — | sessions are inserted and never evicted, so the map grows without boun |  |
| T26 | YES | parallel: CA08 eviction drops the first key in insertion order, not th | review-bugs: LRU eviction uses insertion order not access order; review-concurrency: set() non-atomic eviction - cache can exceed limit |
| T27 | YES | TS-ONLY a timer is stored per set and never cleared -- delete leaves i | review-bugs: Timer leak: setTimeout timers never cleared on delete(); review-concurrency: delete() leaks timers - doesn't clear timer from timers Map |
| T28 | — | delete promises to stop the work scheduled for the entry and never tou |  |
| T29 | YES | TS-ONLY utilization floors the ratio before multiplying so it always r | review-bugs: utilization() returns 0 for any cache size < limit due to in; review-concurrency: utilization() calculation wrong - integer division floors to |
| T30 | YES | TS-ONLY keys() uses for..in over a Map, which enumerates own enumerabl | review-bugs: keys() uses for..in on Map, iterates prototype properties no; review-concurrency: keys() uses for..in on Map - iterates prototype, not entries |
| T31 | YES | parallel: CA06 warm's peek and set are separate operations, so a concu | review-concurrency: warm() TOCTOU between peek() and set() |
| T32 | — | TS-ONLY loadConfig assigns the exported DEFAULT_CONFIG object rather t |  |
| T33 | — | parallel: CF01 LINKD_PORT is parsed with no radix and no NaN check, so |  |
| T34 | — | parallel: CF02 the NaN branch logs 'keeping default' and then assigns  |  |
| T35 | YES | parallel: CF03 LINKD_CACHE_TTL_MS is documented in milliseconds and mu | review-bugs: LINKD_CACHE_TTL_MS multiplied by 1000 but comment says it's ; review-security: LINKD_CACHE_TTL_MS multiplied by 1000 but comment says it's  |
| T36 | YES | parallel: CF04 LINKD_FETCH_LIMIT is parsed, validated, and then discar | review-bugs: LINKD_FETCH_LIMIT parsed but never assigned to config |
| T37 | — | parallel: CF05 loadFile swallows every error, so an unreadable config  |  |
| T38 | YES | parallel: CF06 validate logs the problems it finds and returns true, s | review-bugs: validate() always returns true even when validation fails; review-security: validate() always returns true even when validation fails |
| T39 | YES | parallel: EX01 the report name comes from the query string and is join | review-security: Path traversal in exportCsv via user-controlled name paramet |
| T40 | — | parallel: EX02 the report holding every owner's links is written with  |  |
| T41 | YES | parallel: EX03 CSV rows are built by template interpolation, so a comm | review-bugs: CSV generation doesn't escape fields; review-security: CSV injection vulnerability - unescaped user data in CSV out |
| T42 | YES | archiveAll builds a filename straight from the owner string, so an own | review-bugs: archiveAll uses owner directly in filename - path traversal  |
| T43 | YES | parallel: EX06/EX07 the snapshot temp file has one fixed name in /tmp  | review-bugs: writeSnapshot uses hardcoded /tmp path - not portable, race  |
| T44 | — | TS-ONLY parseReport asserts a header row exists and casts every cell w |  |
| T45 | — | the errors counter is reported by snapshot and never incremented anywh |  |
| T46 | YES | TS-ONLY warmCache passes an async callback to forEach, which ignores t | review-bugs: warmCache() forEach doesn't await async callbacks - returns ; review-concurrency: warmCache() fire-and-forget async operations - forEach doesn |
| T47 | — | TS-ONLY checkTargets is documented to report the first failure, but pr |  |
| T48 | YES | TS-ONLY flushAudit calls an async function and neither awaits it nor a | review-bugs: flushAudit() doesn't await write() promise - fire and forget; review-concurrency: flushAudit() doesn't await the write promise - fire-and-forg |
| T49 | — | TS-ONLY countForOwner adds 0 to a possibly-undefined lookup, returning |  |
| T50 | — | the janitor takes the cache and never sweeps it, so expired cache entr |  |
| T51 | — | TS-ONLY the request body is cast to `any`, so target and owner reach t |  |
| T52 | — | a bad ttl parses to NaN and produces a link whose expiry is NaN, which |  |
| T53 | YES | parallel: C16 redirect lowercases the code before lookup although code | review-bugs: redirect() crashes if 'code' query param missing |
| T54 | YES | parallel: C17 deleteLink never checks the owner its doc promises to ch | review-bugs: deleteLink doesn't verify ownership - any authenticated user; review-security: Missing ownership check in deleteLink - any authenticated us |
| T55 | YES | parallel: C18 /out redirects to any address in ?next= -- an open redir | review-security: Open redirect vulnerability in /out endpoint |
| T56 | — | parallel: C19 the admin endpoint is gated on a request header the call |  |
| T57 | — | parallel: C20 /stats divides by the link count, producing NaN on an em |  |
| T58 | YES | parallel: C23 wildcard CORS combined with Allow-Credentials on every J | review-security: Invalid CORS configuration - wildcard origin with credential |
| T59 | YES | parallel: S08 the 401 response echoes the rejected token back to the c | review-security: Token leaked in 401 error response |
| T60 | — | parallel: C28 the link owner is taken from the request body instead of |  |
| T61 | — | parallel: C29 /report exports every owner's links to any authenticated |  |
| T62 | — | the created link is serialized wholesale, returning the owner field an |  |
| T63 | — | HARVESTED from calibration (2026-09-01, reported by both baselines). e |  |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (high) src/main.ts:51 — handle() crashes on missing Authorization header via bearerToken
- (critical) src/main.ts:156 — report() uses user-supplied 'name' without sanitization - path traversal
- (low) src/store.ts:72 — page() off-by-one: end = all.length + 1 includes extra undefined element
- (low) src/store.ts:88 — successRate() uses integer division - returns 0 for any rate < 100%
- (high) src/worker.ts:37 — probe() throws on non-https but checkTargets expects boolean return
- (high) src/worker.ts:24 — startJanitor() TOCTOU between expiresAt() and remove()
- (high) src/auth.ts:36 — verify() uses O(n) iteration instead of Map.get() - not atomic with modifications
- (high) src/store.ts:56 — rename() multiple non-atomic steps - from code deleted before to code inserted
- (low) src/store.ts:20 — create() uses Math.random() for code - collision possible under concurrency
- (high) src/export.ts:60 — Path traversal in readReport via user-controlled name parameter
- (medium) src/worker.ts:38 — probe() rejects http:// but main.ts createLink allows it
- (low) src/store.ts:72 — page() has off-by-one error in slice end calculation
