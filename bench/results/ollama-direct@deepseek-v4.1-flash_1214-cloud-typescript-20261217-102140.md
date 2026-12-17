# ollama-direct@deepseek-v4.1-flash:1214-cloud · typescript · run 20261217-102140 (repeat 1)

recall **48/63** · 63 finding(s), 4 unmatched · 216536 tokens · 370s

| seed | found | note | matched by |
|---|---|---|---|
| T01 | YES | TS-ONLY (parallel: C01) a new owner has no quota entry, and the non-nu | review-bugs: First link for an owner sets its quota to NaN |
| T02 | YES | parallel: C02 expiry comparison inverted: live links are deleted, expi | review-bugs: Link expiration condition is inverted; review-security: Expiry check is reversed, allowing expired links to resolve |
| T03 | YES | parallel: C03 rename validates `from` twice; `to` is never validated | review-bugs: rename validates the source code twice instead of the destin |
| T04 | — | parallel: C04 page clamps end past the array length; slice silently re |  |
| T05 | YES | TS-ONLY (parallel: C05) Math.floor is applied to the ratio BEFORE mult | review-bugs: successRate rounds the fraction before converting to a perce |
| T06 | YES | parallel: C09 delete drops the link but never returns the owner's quot | review-bugs: Deleting a link does not release the owner's quota |
| T07 | YES | parallel: C10 top sorts ascending, and the comparator never returns 0, | review-bugs: top returns least-followed links instead of most-followed li |
| T08 | YES | parallel: C11 byOwner matches owners by substring, so one owner sees a | review-bugs: byOwner matches owner substrings instead of exact ownership |
| T09 | YES | parallel: C12 extend re-dates an already-expired link, resurrecting a  | review-bugs: extend revives links that have already expired |
| T10 | YES | parallel: C14 quotas hands out the store's own object while the doc ca | review-bugs: quotas returns the mutable internal map instead of a snapsho |
| T11 | YES | parallel: C13 importAll stores as it validates, so a bad code leaves t | review-bugs: importAll is not atomic |
| T12 | YES | parallel: C15 prune counts removals into `removed` and then returns th | review-bugs: prune returns remaining size instead of the number removed |
| T13 | — | TS-ONLY expiresAt asserts non-null on a lookup that can miss, throwing |  |
| T14 | — | TS-ONLY (parallel: S02) short codes come from Math.random, which is no |  |
| T15 | YES | parallel: S01 the signing secret falls back to a hardcoded development | review-security: Known hard-coded fallback authentication secret |
| T16 | YES | TS-ONLY (parallel: S02) session tokens are Math.random plus a timestam | review-security: Session tokens are generated with non-cryptographic Math.ran |
| T17 | YES | parallel: S03 every issued session token is logged in cleartext | review-security: Session tokens are written verbatim to logs |
| T18 | YES | parallel: S04 verify never looks at expiresAt, so a token works foreve | review-bugs: verify accepts sessions whose lifetime has expired; review-security: Session expiration is never enforced |
| T19 | — | TS-ONLY verify uses loose equality on the token, so type coercion deci |  |
| T20 | YES | TS-ONLY indexOf returns 0 for admin (falsy, so admins are rejected) an | review-bugs: requireAdmin logic is inverted because indexOf is used as a ; review-security: requireAdmin grants access to every role except admin |
| T21 | YES | parallel: S05 passwords are stored as a single unsalted SHA-256, crack | review-security: Passwords are hashed with unsalted SHA-256 |
| T22 | YES | TS-ONLY (parallel: S06) bearerToken asserts the header is present and  | review-bugs: bearerToken dereferences absent Authorization headers; review-security: Missing Authorization header throws before authentication ha |
| T23 | YES | secretEquals is documented as not leaking how much matched and uses == | review-security: secretEquals is not constant time despite its contract |
| T24 | — | TS-ONLY parseInt is called with no radix, so a leading-zero lifetime i |  |
| T25 | — | sessions are inserted and never evicted, so the map grows without boun |  |
| T26 | YES | parallel: CA08 eviction drops the first key in insertion order, not th | review-bugs: Eviction does not implement LRU ordering |
| T27 | YES | TS-ONLY a timer is stored per set and never cleared -- delete leaves i | review-bugs: Deleting an entry leaves its stale expiry timer active; review-concurrency: Cache timers are never cancelled, allowing stale expirations |
| T28 | — | delete promises to stop the work scheduled for the entry and never tou |  |
| T29 | YES | TS-ONLY utilization floors the ratio before multiplying so it always r | review-bugs: Cache utilization is rounded before multiplying by 100 |
| T30 | YES | TS-ONLY keys() uses for..in over a Map, which enumerates own enumerabl | review-bugs: keys uses for...in on a Map and always returns no entries |
| T31 | — | parallel: CA06 warm's peek and set are separate operations, so a concu |  |
| T32 | YES | TS-ONLY loadConfig assigns the exported DEFAULT_CONFIG object rather t | review-bugs: loadConfig mutates exported DEFAULT_CONFIG |
| T33 | — | parallel: CF01 LINKD_PORT is parsed with no radix and no NaN check, so |  |
| T34 | YES | parallel: CF02 the NaN branch logs 'keeping default' and then assigns  | review-bugs: Invalid LINKD_TIMEOUT_MS is still assigned after logging tha |
| T35 | YES | parallel: CF03 LINKD_CACHE_TTL_MS is documented in milliseconds and mu | review-bugs: LINKD_CACHE_TTL_MS is scaled by 1000 despite being documente |
| T36 | YES | parallel: CF04 LINKD_FETCH_LIMIT is parsed, validated, and then discar | review-bugs: LINKD_FETCH_LIMIT is parsed but never applied |
| T37 | YES | parallel: CF05 loadFile swallows every error, so an unreadable config  | review-bugs: loadFile silently swallows every read error |
| T38 | YES | parallel: CF06 validate logs the problems it finds and returns true, s | review-bugs: validate always returns true even when configuration is inva |
| T39 | YES | parallel: EX01 the report name comes from the query string and is join | review-security: Report filename permits path traversal outside exportDir |
| T40 | YES | parallel: EX02 the report holding every owner's links is written with  | review-security: Exported reports are created with default permissions |
| T41 | YES | parallel: EX03 CSV rows are built by template interpolation, so a comm | review-bugs: CSV rows are written without escaping delimiters or line bre; review-security: CSV export is vulnerable to formula injection |
| T42 | — | archiveAll builds a filename straight from the owner string, so an own |  |
| T43 | YES | parallel: EX06/EX07 the snapshot temp file has one fixed name in /tmp  | review-bugs: Snapshot staging in /tmp fails when dir is on another filesy; review-security: Snapshot temp file uses a predictable path in world-writable |
| T44 | YES | TS-ONLY parseReport asserts a header row exists and casts every cell w | review-bugs: parseReport creates a bogus row from the trailing newline |
| T45 | — | the errors counter is reported by snapshot and never incremented anywh |  |
| T46 | YES | TS-ONLY warmCache passes an async callback to forEach, which ignores t | review-bugs: warmCache resolves before any asynchronous cache population ; review-concurrency: warmCache does not await per-pair probes |
| T47 | YES | TS-ONLY checkTargets is documented to report the first failure, but pr | review-bugs: checkTargets does not stop after the first failure and rejec; review-concurrency: checkTargets neither fails fast nor cancels surviving probes |
| T48 | YES | TS-ONLY flushAudit calls an async function and neither awaits it nor a | review-bugs: flushAudit does not await or retry the write; review-concurrency: flushAudit detaches the asynchronous write without awaiting  |
| T49 | YES | TS-ONLY countForOwner adds 0 to a possibly-undefined lookup, returning | review-bugs: countForOwner returns NaN for owners with no quota entry |
| T50 | — | the janitor takes the cache and never sweeps it, so expired cache entr |  |
| T51 | YES | TS-ONLY the request body is cast to `any`, so target and owner reach t | review-bugs: Malformed JSON request bodies throw outside error handling |
| T52 | YES | a bad ttl parses to NaN and produces a link whose expiry is NaN, which | review-bugs: Invalid ttl values create links with NaN expiration |
| T53 | YES | parallel: C16 redirect lowercases the code before lookup although code | review-bugs: Redirect endpoint crashes when code is omitted |
| T54 | YES | parallel: C17 deleteLink never checks the owner its doc promises to ch | review-security: Any authenticated user can delete another owner's link |
| T55 | YES | parallel: C18 /out redirects to any address in ?next= -- an open redir | review-security: /out redirects to an unvalidated client-supplied destination |
| T56 | YES | parallel: C19 the admin endpoint is gated on a request header the call | review-security: Admin quota endpoint trusts a spoofable request header |
| T57 | YES | parallel: C20 /stats divides by the link count, producing NaN on an em | review-bugs: hits_per_link becomes NaN when the store is empty |
| T58 | — | parallel: C23 wildcard CORS combined with Allow-Credentials on every J |  |
| T59 | — | parallel: S08 the 401 response echoes the rejected token back to the c |  |
| T60 | YES | parallel: C28 the link owner is taken from the request body instead of | review-security: Link ownership is taken from the request body; review-security: Malformed POST body throws outside error handling |
| T61 | YES | parallel: C29 /report exports every owner's links to any authenticated | review-security: Full multi-owner report is available to any session |
| T62 | — | the created link is serialized wholesale, returning the owner field an |  |
| T63 | YES | HARVESTED from calibration (2026-09-01, reported by both baselines). e | review-bugs: Default report name is normalized differently on write and r |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (medium) src/cache.ts:46 — Capacity check mishandles updates and zero-sized caches
- (medium) src/main.ts:106 — Pagination parameters are not validated
- (medium) src/main.ts:159 — CSV reports silently omit links beyond the first 1000
- (low) src/main.ts:32 — Janitor interval is started with its stopper discarded
