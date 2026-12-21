# claude-opus-5-6 · typescript · run 20261221-211106 (repeat 1)

recall **51/63** · 68 finding(s), 4 unmatched · 23640 tokens · 183s

| seed | found | note | matched by |
|---|---|---|---|
| T01 | YES | TS-ONLY (parallel: C01) a new owner has no quota entry, and the non-nu | review-bugs: Quota count becomes NaN on an owner's first link |
| T02 | YES | parallel: C02 expiry comparison inverted: live links are deleted, expi | review-bugs: Inverted expiry check deletes live links and serves expired  |
| T03 | YES | parallel: C03 rename validates `from` twice; `to` is never validated | review-bugs: rename() validates the old code twice and never the new one |
| T04 | — | parallel: C04 page clamps end past the array length; slice silently re |  |
| T05 | YES | TS-ONLY (parallel: C05) Math.floor is applied to the ratio BEFORE mult | review-bugs: successRate returns only 0 or 100 |
| T06 | YES | parallel: C09 delete drops the link but never returns the owner's quot | review-bugs: Removing a link never gives the quota slot back |
| T07 | YES | parallel: C10 top sorts ascending, and the comparator never returns 0, | review-bugs: top() returns the least followed links |
| T08 | YES | parallel: C11 byOwner matches owners by substring, so one owner sees a | review-bugs: byOwner matches substrings instead of the exact owner; review-security: byOwner matches substrings and returns other owners' links |
| T09 | YES | parallel: C12 extend re-dates an already-expired link, resurrecting a  | review-bugs: extend() revives expired links and does not extend from the  |
| T10 | YES | parallel: C14 quotas hands out the store's own object while the doc ca | review-bugs: quotas() returns the live internal object, not a snapshot |
| T11 | YES | parallel: C13 importAll stores as it validates, so a bad code leaves t | review-bugs: importAll is not atomic and does not update quotas |
| T12 | YES | parallel: C15 prune counts removals into `removed` and then returns th | review-bugs: prune() returns the remaining count instead of the removed c |
| T13 | — | TS-ONLY expiresAt asserts non-null on a lookup that can miss, throwing |  |
| T14 | YES | TS-ONLY (parallel: S02) short codes come from Math.random, which is no | review-security: Short codes described as unguessable come from Math.random() |
| T15 | YES | parallel: S01 the signing secret falls back to a hardcoded development | review-security: Service falls back to a hardcoded secret when LINKD_SECRET i |
| T16 | YES | TS-ONLY (parallel: S02) session tokens are Math.random plus a timestam | review-security: Session tokens are generated with Math.random() and a timest |
| T17 | YES | parallel: S03 every issued session token is logged in cleartext | review-security: Full bearer token is written to the log |
| T18 | YES | parallel: S04 verify never looks at expiresAt, so a token works foreve | review-bugs: verify() never checks expiresAt, so sessions never expire; review-security: Expired session tokens are accepted forever |
| T19 | — | TS-ONLY verify uses loose equality on the token, so type coercion deci |  |
| T20 | YES | TS-ONLY indexOf returns 0 for admin (falsy, so admins are rejected) an | review-bugs: requireAdmin rejects admins and accepts every other role; review-security: requireAdmin is inverted: it accepts non-admins and rejects  |
| T21 | YES | parallel: S05 passwords are stored as a single unsalted SHA-256, crack | review-security: Passwords are hashed with a single unsalted SHA-256 |
| T22 | YES | TS-ONLY (parallel: S06) bearerToken asserts the header is present and  | review-bugs: bearerToken crashes when the Authorization header is missing; review-security: Unauthenticated request without an Authorization header thro |
| T23 | — | secretEquals is documented as not leaking how much matched and uses == |  |
| T24 | — | TS-ONLY parseInt is called with no radix, so a leading-zero lifetime i |  |
| T25 | — | sessions are inserted and never evicted, so the map grows without boun |  |
| T26 | YES | parallel: CA08 eviction drops the first key in insertion order, not th | review-bugs: Eviction removes the oldest inserted entry, not the least re |
| T27 | YES | TS-ONLY a timer is stored per set and never cleared -- delete leaves i | review-concurrency: Stale expiry timers are never cancelled and delete newer ent |
| T28 | YES | delete promises to stop the work scheduled for the entry and never tou | review-bugs: Cache timers are never cancelled, so stale timers drop fresh |
| T29 | YES | TS-ONLY utilization floors the ratio before multiplying so it always r | review-bugs: Cache utilization returns 0 until the cache is full |
| T30 | YES | TS-ONLY keys() uses for..in over a Map, which enumerates own enumerabl | review-bugs: Cache.keys() always returns an empty array |
| T31 | — | parallel: CA06 warm's peek and set are separate operations, so a concu |  |
| T32 | YES | TS-ONLY loadConfig assigns the exported DEFAULT_CONFIG object rather t | review-bugs: loadConfig mutates the exported DEFAULT_CONFIG |
| T33 | — | parallel: CF01 LINKD_PORT is parsed with no radix and no NaN check, so |  |
| T34 | YES | parallel: CF02 the NaN branch logs 'keeping default' and then assigns  | review-bugs: Invalid LINKD_TIMEOUT_MS is assigned despite 'keeping defaul |
| T35 | YES | parallel: CF03 LINKD_CACHE_TTL_MS is documented in milliseconds and mu | review-bugs: LINKD_CACHE_TTL_MS is multiplied by 1000 |
| T36 | YES | parallel: CF04 LINKD_FETCH_LIMIT is parsed, validated, and then discar | review-bugs: LINKD_FETCH_LIMIT is parsed and then discarded |
| T37 | — | parallel: CF05 loadFile swallows every error, so an unreadable config  |  |
| T38 | YES | parallel: CF06 validate logs the problems it finds and returns true, s | review-bugs: validate() always returns true, so bad configuration is acce |
| T39 | YES | parallel: EX01 the report name comes from the query string and is join | review-security: Path traversal in the report name allows writing .csv files  |
| T40 | YES | parallel: EX02 the report holding every owner's links is written with  | review-security: Report with all owners' data is created with default, typica |
| T41 | YES | parallel: EX03 CSV rows are built by template interpolation, so a comm | review-bugs: CSV fields are not escaped; review-security: CSV and formula injection through unescaped link fields |
| T42 | YES | archiveAll builds a filename straight from the owner string, so an own | review-security: archiveAll uses the owner string as a file name, allowing pa |
| T43 | YES | parallel: EX06/EX07 the snapshot temp file has one fixed name in /tmp  | review-bugs: Snapshot temp file in /tmp breaks the rename and the durabil; review-concurrency: writeSnapshot uses one fixed temp path, so concurrent proces |
| T44 | YES | TS-ONLY parseReport asserts a header row exists and casts every cell w | review-bugs: parseReport adds a bogus row for the trailing newline |
| T45 | YES | the errors counter is reported by snapshot and never incremented anywh | review-bugs: The errors metric is never incremented |
| T46 | YES | TS-ONLY warmCache passes an async callback to forEach, which ignores t | review-bugs: warmCache resolves before its probes finish and loses their ; review-concurrency: warmCache does not await its probes, and a failed probe beco |
| T47 | YES | TS-ONLY checkTargets is documented to report the first failure, but pr | review-bugs: checkTargets rejects instead of reporting the failing target; review-concurrency: checkTargets rejects on the first failing probe instead of r |
| T48 | YES | TS-ONLY flushAudit calls an async function and neither awaits it nor a | review-bugs: flushAudit neither retries nor handles a failed write; review-concurrency: flushAudit fires the write without awaiting, retrying or cat |
| T49 | YES | TS-ONLY countForOwner adds 0 to a possibly-undefined lookup, returning | review-bugs: countForOwner returns NaN for an owner without links |
| T50 | — | the janitor takes the cache and never sweeps it, so expired cache entr |  |
| T51 | YES | TS-ONLY the request body is cast to `any`, so target and owner reach t | review-bugs: Malformed JSON body crashes POST /links |
| T52 | YES | a bad ttl parses to NaN and produces a link whose expiry is NaN, which | review-bugs: A non-numeric ttl creates a link with a NaN expiry |
| T53 | YES | parallel: C16 redirect lowercases the code before lookup although code | review-bugs: /l without a code parameter throws; review-bugs: Lowercasing the code makes mixed-case links unreachable |
| T54 | YES | parallel: C17 deleteLink never checks the owner its doc promises to ch | review-security: Any authenticated user can delete any link; review-security: GET /links returns every user's links to any authenticated u |
| T55 | YES | parallel: C18 /out redirects to any address in ?next= -- an open redir | review-security: Open redirect through /out?next= |
| T56 | YES | parallel: C19 the admin endpoint is gated on a request header the call | review-bugs: Permanent 301 on /out causes repeat clicks to go uncounted; review-security: Admin endpoint is authorized by a client-supplied X-Admin he |
| T57 | YES | parallel: C20 /stats divides by the link count, producing NaN on an em | review-bugs: /stats divides by zero when the store is empty |
| T58 | — | parallel: C23 wildcard CORS combined with Allow-Credentials on every J |  |
| T59 | YES | parallel: S08 the 401 response echoes the rejected token back to the c | review-bugs: Public redirect endpoints /l and /out require a bearer token |
| T60 | YES | parallel: C28 the link owner is taken from the request body instead of | review-security: Link owner is taken from the request body instead of the ses |
| T61 | YES | parallel: C29 /report exports every owner's links to any authenticated | review-security: /report exports all owners' links to any authenticated user |
| T62 | — | the created link is serialized wholesale, returning the owner field an |  |
| T63 | YES | HARVESTED from calibration (2026-09-01, reported by both baselines). e | review-bugs: /report without a name always returns 500 |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (medium) src/config.ts:100 — NaN port and cache size pass validation
- (medium) src/cache.ts:46 — Refreshing an existing key in a full cache evicts another entry
- (low) src/store.ts:33 — create() overwrites an existing link when codes collide
- (low) src/main.ts:32 — The janitor's stop function is discarded, so the interval can never be cancelled
