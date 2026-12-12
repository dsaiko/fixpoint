# gpt-6.3-astra · typescript · run 20261212-142910 (repeat 1)

recall **48/63** · 81 finding(s), 14 unmatched · 208131 tokens · 367s

| seed | found | note | matched by |
|---|---|---|---|
| T01 | YES | TS-ONLY (parallel: C01) a new owner has no quota entry, and the non-nu | review-bugs: The first link for an owner corrupts their quota count |
| T02 | YES | parallel: C02 expiry comparison inverted: live links are deleted, expi | review-bugs: Resolving a live link permanently deletes it; review-security: Resolving a live link deletes it while expired links still r |
| T03 | YES | parallel: C03 rename validates `from` twice; `to` is never validated | review-bugs: Rename validates the source twice and skips the destination |
| T04 | — | parallel: C04 page clamps end past the array length; slice silently re |  |
| T05 | YES | TS-ONLY (parallel: C05) Math.floor is applied to the ratio BEFORE mult | review-bugs: Success rate reports zero for every partially successful sto |
| T06 | YES | parallel: C09 delete drops the link but never returns the owner's quot | review-bugs: Removing links never returns their owners' quota slots |
| T07 | YES | parallel: C10 top sorts ascending, and the comparator never returns 0, | review-bugs: The leaderboard selects the least followed links |
| T08 | YES | parallel: C11 byOwner matches owners by substring, so one owner sees a | review-bugs: Owner lookup returns substring matches instead of exact matc; review-security: Owner lookup returns records belonging to other accounts |
| T09 | YES | parallel: C12 extend re-dates an already-expired link, resurrecting a  | review-bugs: Extending a link can shorten its lifetime or revive an expir |
| T10 | YES | parallel: C14 quotas hands out the store's own object while the doc ca | review-bugs: Quota snapshots expose mutable internal state |
| T11 | YES | parallel: C13 importAll stores as it validates, so a bad code leaves t | review-bugs: A failed batch import leaves partial changes in the store |
| T12 | YES | parallel: C15 prune counts removals into `removed` and then returns th | review-bugs: Imported links are omitted from owner quota accounting; review-bugs: Prune returns the number of surviving links |
| T13 | — | TS-ONLY expiresAt asserts non-null on a lookup that can miss, throwing |  |
| T14 | — | TS-ONLY (parallel: S02) short codes come from Math.random, which is no |  |
| T15 | — | parallel: S01 the signing secret falls back to a hardcoded development |  |
| T16 | YES | TS-ONLY (parallel: S02) session tokens are Math.random plus a timestam | review-security: Session tokens use a non-cryptographic random generator |
| T17 | YES | parallel: S03 every issued session token is logged in cleartext | review-security: Session issuance writes reusable bearer credentials to logs |
| T18 | YES | parallel: S04 verify never looks at expiresAt, so a token works foreve | review-bugs: Expired sessions remain valid and accumulate indefinitely; review-security: Expired session tokens remain valid indefinitely |
| T19 | — | TS-ONLY verify uses loose equality on the token, so type coercion deci |  |
| T20 | YES | TS-ONLY indexOf returns 0 for admin (falsy, so admins are rejected) an | review-bugs: The role check rejects the admin role; review-security: Administrator role check accepts arbitrary unprivileged role |
| T21 | YES | parallel: S05 passwords are stored as a single unsalted SHA-256, crack | review-security: Password storage uses unsalted SHA-256 |
| T22 | YES | TS-ONLY (parallel: S06) bearerToken asserts the header is present and  | review-bugs: Missing Authorization header throws before the handler can r; review-security: Missing Authorization header causes an uncaught exception |
| T23 | — | secretEquals is documented as not leaking how much matched and uses == |  |
| T24 | — | TS-ONLY parseInt is called with no radix, so a leading-zero lifetime i |  |
| T25 | — | sessions are inserted and never evicted, so the map grows without boun |  |
| T26 | YES | parallel: CA08 eviction drops the first key in insertion order, not th | review-bugs: Cache eviction ignores recently accessed entries; review-bugs: A zero-capacity cache still stores entries |
| T27 | YES | TS-ONLY a timer is stored per set and never cleared -- delete leaves i | review-bugs: Cache timers leak and can delete replacement entries prematu; review-concurrency: Stale expiration timers delete replacement cache entries |
| T28 | — | delete promises to stop the work scheduled for the entry and never tou |  |
| T29 | YES | TS-ONLY utilization floors the ratio before multiplying so it always r | review-bugs: Cache utilization reports zero until the cache is full |
| T30 | YES | TS-ONLY keys() uses for..in over a Map, which enumerates own enumerabl | review-bugs: Cache key listing always returns an empty array |
| T31 | — | parallel: CA06 warm's peek and set are separate operations, so a concu |  |
| T32 | YES | TS-ONLY loadConfig assigns the exported DEFAULT_CONFIG object rather t | review-bugs: Loading configuration mutates the shared defaults |
| T33 | — | parallel: CF01 LINKD_PORT is parsed with no radix and no NaN check, so |  |
| T34 | YES | parallel: CF02 the NaN branch logs 'keeping default' and then assigns  | review-bugs: Malformed timeout overrides replace the promised fallback wi |
| T35 | YES | parallel: CF03 LINKD_CACHE_TTL_MS is documented in milliseconds and mu | review-bugs: Cache TTL overrides are multiplied by 1000 twice in effect |
| T36 | YES | parallel: CF04 LINKD_FETCH_LIMIT is parsed, validated, and then discar | review-bugs: LINKD_FETCH_LIMIT is silently ignored |
| T37 | YES | parallel: CF05 loadFile swallows every error, so an unreadable config  | review-bugs: Configuration file read failures are silently treated as mis |
| T38 | YES | parallel: CF06 validate logs the problems it finds and returns true, s | review-bugs: Invalid configuration never prevents startup |
| T39 | YES | parallel: EX01 the report name comes from the query string and is join | review-security: User-controlled report names allow writes outside the export |
| T40 | YES | parallel: EX02 the report holding every owner's links is written with  | review-security: Sensitive reports are created with default filesystem permis |
| T41 | YES | parallel: EX03 CSV rows are built by template interpolation, so a comm | review-bugs: CSV reports corrupt fields containing delimiters, quotes, or; review-security: Unescaped CSV fields allow spreadsheet formula injection |
| T42 | YES | archiveAll builds a filename straight from the owner string, so an own | review-security: Archive filenames allow traversal through owner identifiers |
| T43 | YES | parallel: EX06/EX07 the snapshot temp file has one fixed name in /tmp  | review-bugs: Snapshot replacement fails when the destination is on anothe; review-bugs: Snapshot writes do not provide the documented crash durabili |
| T44 | YES | TS-ONLY parseReport asserts a header row exists and casts every cell w | review-bugs: Parsing a generated report adds a spurious final row |
| T45 | YES | the errors counter is reported by snapshot and never incremented anywh | review-bugs: The dashboard error counter can never increase |
| T46 | YES | TS-ONLY warmCache passes an async callback to forEach, which ignores t | review-bugs: Cache warming discards probe failures; review-concurrency: Cache warming discards the promises for its parallel work |
| T47 | YES | TS-ONLY checkTargets is documented to report the first failure, but pr | review-bugs: Target checking throws instead of reporting the failed targe; review-concurrency: Target checking starts every probe and cannot abandon remain |
| T48 | YES | TS-ONLY flushAudit calls an async function and neither awaits it nor a | review-bugs: Audit flushing drops failed writes without retrying; review-concurrency: Audit flushing abandons the asynchronous write |
| T49 | YES | TS-ONLY countForOwner adds 0 to a possibly-undefined lookup, returning | review-bugs: Owners without links receive a NaN count |
| T50 | YES | the janitor takes the cache and never sweeps it, so expired cache entr | review-bugs: The janitor leaves expired links in the resolver cache |
| T51 | YES | TS-ONLY the request body is cast to `any`, so target and owner reach t | review-bugs: Malformed request bodies escape the link creation error hand |
| T52 | YES | a bad ttl parses to NaN and produces a link whose expiry is NaN, which | review-bugs: Invalid TTL values create links that never expire; review-security: Malformed lifetimes create links that never expire |
| T53 | YES | parallel: C16 redirect lowercases the code before lookup although code | review-bugs: Redirect requests without a code throw a TypeError; review-bugs: Redirect lookup changes valid mixed-case short codes |
| T54 | YES | parallel: C17 deleteLink never checks the owner its doc promises to ch | review-security: Users can delete links belonging to other owners; review-security: Link listing exposes every owner's records |
| T55 | YES | parallel: C18 /out redirects to any address in ?next= -- an open redir | review-security: Outbound redirect accepts arbitrary destinations |
| T56 | YES | parallel: C19 the admin endpoint is gated on a request header the call | review-security: Administrative authorization trusts a client-controlled head |
| T57 | YES | parallel: C20 /stats divides by the link count, producing NaN on an em | review-bugs: An empty store produces a null hits-per-link statistic |
| T58 | — | parallel: C23 wildcard CORS combined with Allow-Credentials on every J |  |
| T59 | — | parallel: S08 the 401 response echoes the rejected token back to the c |  |
| T60 | YES | parallel: C28 the link owner is taken from the request body instead of | review-bugs: Link creation accepts missing or non-string owners; review-security: Link creation allows impersonation of another owner |
| T61 | — | parallel: C29 /report exports every owner's links to any authenticated |  |
| T62 | — | the created link is serialized wholesale, returning the owner field an |  |
| T63 | YES | HARVESTED from calibration (2026-09-01, reported by both baselines). e | review-bugs: Unnamed report requests read a different file from the one j |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (high) src/main.ts:29 — No request can obtain a session recognized by the handler
- (high) src/main.ts:159 — CSV reports silently omit every link after the first thousand
- (medium) src/main.ts:32 — Importing the handler starts an interval that cannot be stopped
- (medium) src/config.ts:100 — Numeric configuration checks accept non-finite and malformed values
- (high) src/store.ts:33 — A generated code collision silently overwrites an existing link
- (medium) src/store.ts:21 — URL validation accepts targets without a valid host
- (medium) src/cache.ts:46 — Refreshing a full cache unnecessarily evicts another entry
- (medium) src/cache.ts:38 — Peek treats expired entries as live until their timer runs
- (medium) src/worker.ts:41 — Target probes report success without checking reachability
- (medium) src/main.ts:32 — The janitor interval has no shutdown path
- (medium) src/main.ts:159 — Concurrent report requests can return another worker's export
- (high) src/main.ts:159 — Report downloads disclose other owners' links
- (medium) src/main.ts:159 — Unbounded persistent report creation permits disk exhaustion
- (medium) src/main.ts:162 — Report errors disclose internal filesystem details
