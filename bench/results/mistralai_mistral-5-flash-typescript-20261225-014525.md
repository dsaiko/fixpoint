# mistralai/mistral-5-flash · typescript · run 20261225-014525 (repeat 1)

recall **45/63** · 60 finding(s), 4 unmatched · 125419 tokens · 394s

| seed | found | note | matched by |
|---|---|---|---|
| T01 | YES | TS-ONLY (parallel: C01) a new owner has no quota entry, and the non-nu | review-bugs: First link for an owner initializes quota to NaN |
| T02 | YES | parallel: C02 expiry comparison inverted: live links are deleted, expi | review-bugs: Expiry check is inverted, deleting live links and serving ex; review-security: Inverted expiration check allows expired links to resolve |
| T03 | YES | parallel: C03 rename validates `from` twice; `to` is never validated | review-bugs: rename validates the source twice and never validates the de |
| T04 | — | parallel: C04 page clamps end past the array length; slice silently re |  |
| T05 | YES | TS-ONLY (parallel: C05) Math.floor is applied to the ratio BEFORE mult | review-bugs: successRate rounds the ratio before calculating a percentage |
| T06 | YES | parallel: C09 delete drops the link but never returns the owner's quot | review-bugs: Mutations other than create do not maintain quota counts |
| T07 | YES | parallel: C10 top sorts ascending, and the comparator never returns 0, | review-bugs: top() sorts least-followed links first |
| T08 | YES | parallel: C11 byOwner matches owners by substring, so one owner sees a | review-bugs: byOwner performs substring matching instead of exact owner m; review-security: Owner lookup uses substring matching and can leak cross-tena |
| T09 | YES | parallel: C12 extend re-dates an already-expired link, resurrecting a  | review-bugs: extend() revives already-expired links |
| T10 | YES | parallel: C14 quotas hands out the store's own object while the doc ca | review-bugs: quotas exposes the mutable internal accounting object |
| T11 | YES | parallel: C13 importAll stores as it validates, so a bad code leaves t | review-bugs: importAll is not atomic when a later entry is invalid |
| T12 | YES | parallel: C15 prune counts removals into `removed` and then returns th | review-bugs: prune returns the remaining link count instead of the remova |
| T13 | — | TS-ONLY expiresAt asserts non-null on a lookup that can miss, throwing |  |
| T14 | YES | TS-ONLY (parallel: S02) short codes come from Math.random, which is no | review-security: Short-link codes use predictable Math.random output |
| T15 | — | parallel: S01 the signing secret falls back to a hardcoded development |  |
| T16 | YES | TS-ONLY (parallel: S02) session tokens are Math.random plus a timestam | review-security: Session tokens are generated with predictable non-cryptograp |
| T17 | YES | parallel: S03 every issued session token is logged in cleartext | review-security: Active session tokens are written to application logs |
| T18 | YES | parallel: S04 verify never looks at expiresAt, so a token works foreve | review-bugs: Session expiration is never enforced; review-security: Expired sessions remain valid indefinitely |
| T19 | — | TS-ONLY verify uses loose equality on the token, so type coercion deci |  |
| T20 | YES | TS-ONLY indexOf returns 0 for admin (falsy, so admins are rejected) an | review-bugs: requireAdmin misinterprets indexOf results; review-security: requireAdmin authorizes ordinary and unknown roles while rej |
| T21 | YES | parallel: S05 passwords are stored as a single unsalted SHA-256, crack | review-security: Passwords are stored as fast unsalted SHA-256 hashes |
| T22 | YES | TS-ONLY (parallel: S06) bearerToken asserts the header is present and  | review-bugs: Missing Authorization header throws instead of producing a 4 |
| T23 | — | secretEquals is documented as not leaking how much matched and uses == |  |
| T24 | — | TS-ONLY parseInt is called with no radix, so a leading-zero lifetime i |  |
| T25 | — | sessions are inserted and never evicted, so the map grows without boun |  |
| T26 | YES | parallel: CA08 eviction drops the first key in insertion order, not th | review-bugs: Eviction does not implement LRU and also runs for replacemen |
| T27 | YES | TS-ONLY a timer is stored per set and never cleared -- delete leaves i | review-concurrency: Old expiry timers can delete replacement cache entries |
| T28 | YES | delete promises to stop the work scheduled for the entry and never tou | review-bugs: Timer cleanup is missing, causing stale deletions and unboun |
| T29 | YES | TS-ONLY utilization floors the ratio before multiplying so it always r | review-bugs: Cache utilization rounds before converting to a percentage |
| T30 | YES | TS-ONLY keys() uses for..in over a Map, which enumerates own enumerabl | review-bugs: keys() always returns an empty array for Map entries |
| T31 | — | parallel: CA06 warm's peek and set are separate operations, so a concu |  |
| T32 | YES | TS-ONLY loadConfig assigns the exported DEFAULT_CONFIG object rather t | review-bugs: loadConfig mutates the shared defaults object |
| T33 | — | parallel: CF01 LINKD_PORT is parsed with no radix and no NaN check, so |  |
| T34 | YES | parallel: CF02 the NaN branch logs 'keeping default' and then assigns  | review-bugs: Invalid timeout is assigned despite logging that the default |
| T35 | YES | parallel: CF03 LINKD_CACHE_TTL_MS is documented in milliseconds and mu | review-bugs: Cache TTL environment value is converted from milliseconds t |
| T36 | YES | parallel: CF04 LINKD_FETCH_LIMIT is parsed, validated, and then discar | review-bugs: LINKD_FETCH_LIMIT is parsed and then discarded |
| T37 | — | parallel: CF05 loadFile swallows every error, so an unreadable config  |  |
| T38 | YES | parallel: CF06 validate logs the problems it finds and returns true, s | review-bugs: Configuration validation always succeeds and its result is i |
| T39 | YES | parallel: EX01 the report name comes from the query string and is join | review-security: User-controlled export filenames permit path traversal and a |
| T40 | YES | parallel: EX02 the report holding every owner's links is written with  | review-security: Sensitive CSV reports are not actually restricted to the ser |
| T41 | YES | parallel: EX03 CSV rows are built by template interpolation, so a comm | review-bugs: CSV fields are interpolated without escaping; review-security: Unescaped CSV cells permit spreadsheet formula injection |
| T42 | — | archiveAll builds a filename straight from the owner string, so an own |  |
| T43 | YES | parallel: EX06/EX07 the snapshot temp file has one fixed name in /tmp  | review-bugs: Snapshot writing is neither portable across filesystems nor ; review-concurrency: Concurrent snapshot writers share one temporary file |
| T44 | YES | TS-ONLY parseReport asserts a header row exists and casts every cell w | review-bugs: parseReport creates bogus rows and crashes on empty input |
| T45 | — | the errors counter is reported by snapshot and never incremented anywh |  |
| T46 | YES | TS-ONLY warmCache passes an async callback to forEach, which ignores t | review-bugs: warmCache does not await its asynchronous work; review-concurrency: warmCache detaches probe promises from its returned promise |
| T47 | YES | TS-ONLY checkTargets is documented to report the first failure, but pr | review-bugs: checkTargets rejects instead of returning the failed target |
| T48 | YES | TS-ONLY flushAudit calls an async function and neither awaits it nor a | review-bugs: flushAudit neither awaits nor retries the audit write; review-concurrency: Audit writes are fire-and-forget with unhandled failures |
| T49 | YES | TS-ONLY countForOwner adds 0 to a possibly-undefined lookup, returning | review-bugs: countForOwner returns NaN for an unknown owner |
| T50 | — | the janitor takes the cache and never sweeps it, so expired cache entr |  |
| T51 | — | TS-ONLY the request body is cast to `any`, so target and owner reach t |  |
| T52 | — | a bad ttl parses to NaN and produces a link whose expiry is NaN, which |  |
| T53 | YES | parallel: C16 redirect lowercases the code before lookup although code | review-bugs: Redirect without a code dereferences undefined |
| T54 | YES | parallel: C17 deleteLink never checks the owner its doc promises to ch | review-security: Any authenticated user can delete any other user's link; review-security: Listing and reporting expose every owner's links to any auth |
| T55 | YES | parallel: C18 /out redirects to any address in ?next= -- an open redir | review-security: The /out endpoint is an open redirect |
| T56 | YES | parallel: C19 the admin endpoint is gated on a request header the call | review-security: Admin authorization trusts a spoofable request header |
| T57 | YES | parallel: C20 /stats divides by the link count, producing NaN on an em | review-bugs: Empty-store statistics divide by zero |
| T58 | — | parallel: C23 wildcard CORS combined with Allow-Credentials on every J |  |
| T59 | YES | parallel: S08 the 401 response echoes the rejected token back to the c | review-security: Malformed requests escape as exceptions instead of controlle |
| T60 | YES | parallel: C28 the link owner is taken from the request body instead of | review-bugs: Malformed JSON escapes createLink instead of returning 400; review-security: Clients can impersonate arbitrary link owners |
| T61 | — | parallel: C29 /report exports every owner's links to any authenticated |  |
| T62 | — | the created link is serialized wholesale, returning the owner field an |  |
| T63 | YES | HARVESTED from calibration (2026-09-01, reported by both baselines). e | review-bugs: Default report name writes one file and tries to read anothe |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (medium) src/cache.ts:46 — A zero-sized cache still stores entries
- (medium) src/main.ts:106 — Pagination parameters are used without validation
- (medium) src/worker.ts:41 — probe reports every HTTPS target as reachable without probing it
- (low) src/main.ts:162 — Export failures disclose filesystem paths and raw internal errors
