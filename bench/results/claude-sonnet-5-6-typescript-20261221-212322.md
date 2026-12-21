# claude-sonnet-5-6 · typescript · run 20261221-212322 (repeat 1)

recall **53/63** · 73 finding(s), 4 unmatched · 29093 tokens · 182s

| seed | found | note | matched by |
|---|---|---|---|
| T01 | YES | TS-ONLY (parallel: C01) a new owner has no quota entry, and the non-nu | review-bugs: Quota counter is NaN from an owner's first link |
| T02 | YES | parallel: C02 expiry comparison inverted: live links are deleted, expi | review-bugs: Inverted expiry check deletes every live link on first resol |
| T03 | YES | parallel: C03 rename validates `from` twice; `to` is never validated | review-bugs: rename validates `from` twice and never validates `to` |
| T04 | — | parallel: C04 page clamps end past the array length; slice silently re |  |
| T05 | YES | TS-ONLY (parallel: C05) Math.floor is applied to the ratio BEFORE mult | review-bugs: successRate floors before scaling, so it reports only 0 or 1 |
| T06 | YES | parallel: C09 delete drops the link but never returns the owner's quot | review-bugs: Deleting or expiring a link never returns the owner's quota  |
| T07 | YES | parallel: C10 top sorts ascending, and the comparator never returns 0, | review-bugs: top() returns the least followed links |
| T08 | YES | parallel: C11 byOwner matches owners by substring, so one owner sees a | review-bugs: byOwner matches owner substrings instead of the exact owner; review-security: byOwner matches by substring and returns other users' links |
| T09 | YES | parallel: C12 extend re-dates an already-expired link, resurrecting a  | review-bugs: extend revives already-expired links |
| T10 | YES | parallel: C14 quotas hands out the store's own object while the doc ca | review-bugs: quotas() returns the live internal object instead of a snaps |
| T11 | YES | parallel: C13 importAll stores as it validates, so a bad code leaves t | review-bugs: importAll is not atomic: an invalid entry leaves a partial i |
| T12 | YES | parallel: C15 prune counts removals into `removed` and then returns th | review-bugs: prune returns the remaining count instead of the removed cou |
| T13 | — | TS-ONLY expiresAt asserts non-null on a lookup that can miss, throwing |  |
| T14 | YES | TS-ONLY (parallel: S02) short codes come from Math.random, which is no | review-security: Short codes are predictable despite being documented as ungu |
| T15 | YES | parallel: S01 the signing secret falls back to a hardcoded development | review-security: Hardcoded fallback secret when LINKD_SECRET is unset |
| T16 | YES | TS-ONLY (parallel: S02) session tokens are Math.random plus a timestam | review-security: Session tokens are generated with Math.random and the clock |
| T17 | YES | parallel: S03 every issued session token is logged in cleartext | review-security: Full session token is written to the log |
| T18 | YES | parallel: S04 verify never looks at expiresAt, so a token works foreve | review-bugs: verify accepts expired sessions; review-security: verify() accepts expired session tokens |
| T19 | — | TS-ONLY verify uses loose equality on the token, so type coercion deci |  |
| T20 | YES | TS-ONLY indexOf returns 0 for admin (falsy, so admins are rejected) an | review-bugs: requireAdmin rejects admins and admits every other role; review-security: requireAdmin is inverted: non-admins pass and 'admin' is rej |
| T21 | YES | parallel: S05 passwords are stored as a single unsalted SHA-256, crack | review-security: Passwords are hashed with a single unsalted SHA-256 |
| T22 | YES | TS-ONLY (parallel: S06) bearerToken asserts the header is present and  | review-bugs: Missing Authorization header throws instead of returning 401; review-security: A request with no Authorization header throws before authent |
| T23 | YES | secretEquals is documented as not leaking how much matched and uses == | review-security: secretEquals is not constant-time despite its documentation |
| T24 | YES | TS-ONLY parseInt is called with no radix, so a leading-zero lifetime i | review-bugs: parseLifetimeHours returns NaN or partial values for bad inp |
| T25 | — | sessions are inserted and never evicted, so the map grows without boun |  |
| T26 | YES | parallel: CA08 eviction drops the first key in insertion order, not th | review-bugs: Eviction is FIFO, not least recently used |
| T27 | YES | TS-ONLY a timer is stored per set and never cleared -- delete leaves i | review-bugs: Old expiry timers are never cancelled or released; review-concurrency: Expiry timers are never cancelled, so a stale timer deletes  |
| T28 | — | delete promises to stop the work scheduled for the entry and never tou |  |
| T29 | YES | TS-ONLY utilization floors the ratio before multiplying so it always r | review-bugs: utilization floors before scaling |
| T30 | YES | TS-ONLY keys() uses for..in over a Map, which enumerates own enumerabl | review-bugs: keys() always returns an empty array |
| T31 | — | parallel: CA06 warm's peek and set are separate operations, so a concu |  |
| T32 | YES | TS-ONLY loadConfig assigns the exported DEFAULT_CONFIG object rather t | review-bugs: loadConfig mutates DEFAULT_CONFIG |
| T33 | — | parallel: CF01 LINKD_PORT is parsed with no radix and no NaN check, so |  |
| T34 | YES | parallel: CF02 the NaN branch logs 'keeping default' and then assigns  | review-bugs: Invalid numeric settings are applied as NaN |
| T35 | YES | parallel: CF03 LINKD_CACHE_TTL_MS is documented in milliseconds and mu | review-bugs: LINKD_CACHE_TTL_MS is multiplied by 1000 |
| T36 | YES | parallel: CF04 LINKD_FETCH_LIMIT is parsed, validated, and then discar | review-bugs: LINKD_FETCH_LIMIT is parsed and then discarded; review-concurrency: LINKD_FETCH_LIMIT is parsed and then thrown away |
| T37 | YES | parallel: CF05 loadFile swallows every error, so an unreadable config  | review-bugs: loadFile swallows all read errors and accepts a NaN cache_si |
| T38 | YES | parallel: CF06 validate logs the problems it finds and returns true, s | review-bugs: validate always succeeds, so a bad config still starts |
| T39 | YES | parallel: EX01 the report name comes from the query string and is join | review-security: Path traversal through the report name writes and reads .csv |
| T40 | YES | parallel: EX02 the report holding every owner's links is written with  | review-security: Reports holding all owners' data are written without restric |
| T41 | YES | parallel: EX03 CSV rows are built by template interpolation, so a comm | review-bugs: CSV fields are written unescaped, corrupting reports; review-security: CSV/formula injection through unescaped owner and target |
| T42 | YES | archiveAll builds a filename straight from the owner string, so an own | review-security: archiveAll uses the unvalidated owner as a filename |
| T43 | YES | parallel: EX06/EX07 the snapshot temp file has one fixed name in /tmp  | review-bugs: writeSnapshot renames from /tmp and never syncs to disk; review-concurrency: writeSnapshot uses one fixed temp file shared by every write |
| T44 | YES | TS-ONLY parseReport asserts a header row exists and casts every cell w | review-bugs: parseReport yields a bogus row for the trailing newline |
| T45 | — | the errors counter is reported by snapshot and never incremented anywh |  |
| T46 | YES | TS-ONLY warmCache passes an async callback to forEach, which ignores t | review-bugs: warmCache resolves before probes finish and drops their erro; review-concurrency: warmCache does not await its probes: it resolves early and l |
| T47 | YES | TS-ONLY checkTargets is documented to report the first failure, but pr | review-bugs: checkTargets rejects on an http target instead of reporting ; review-concurrency: checkTargets rejects on the first failing probe instead of r |
| T48 | YES | TS-ONLY flushAudit calls an async function and neither awaits it nor a | review-bugs: flushAudit neither retries nor handles a failed write; review-concurrency: flushAudit discards the write promise: no retry, no completi |
| T49 | YES | TS-ONLY countForOwner adds 0 to a possibly-undefined lookup, returning | review-bugs: countForOwner returns NaN for an owner with no links |
| T50 | YES | the janitor takes the cache and never sweeps it, so expired cache entr | review-bugs: Janitor removes expired links but leaves them in the cache |
| T51 | YES | TS-ONLY the request body is cast to `any`, so target and owner reach t | review-bugs: Malformed or null JSON body crashes createLink |
| T52 | YES | a bad ttl parses to NaN and produces a link whose expiry is NaN, which | review-bugs: Invalid ttl or missing owner is stored without validation |
| T53 | YES | parallel: C16 redirect lowercases the code before lookup although code | review-bugs: /l throws without a code and lowercases case-sensitive codes |
| T54 | YES | parallel: C17 deleteLink never checks the owner its doc promises to ch | review-security: Any authenticated user can delete any link (no ownership che; review-security: GET /links lists all owners' links to any authenticated user |
| T55 | YES | parallel: C18 /out redirects to any address in ?next= -- an open redir | review-bugs: 301 on /out is cached, so repeat clicks are not counted; review-security: Open redirect on /out |
| T56 | YES | parallel: C19 the admin endpoint is gated on a request header the call | review-security: Admin endpoint authorizes on a client-supplied x-admin heade |
| T57 | YES | parallel: C20 /stats divides by the link count, producing NaN on an em | review-bugs: hits_per_link divides by zero on an empty store |
| T58 | — | parallel: C23 wildcard CORS combined with Allow-Credentials on every J |  |
| T59 | YES | parallel: S08 the 401 response echoes the rejected token back to the c | review-bugs: Redirect endpoints require a bearer token that link clicks c; review-security: 401 response echoes the presented bearer token |
| T60 | YES | parallel: C28 the link owner is taken from the request body instead of | review-security: Link owner is taken from the request body, not the session |
| T61 | YES | parallel: C29 /report exports every owner's links to any authenticated | review-bugs: Report silently drops links beyond the first 1000; review-security: /report gives every owner's links to any authenticated user |
| T62 | — | the created link is serialized wholesale, returning the owner field an |  |
| T63 | YES | HARVESTED from calibration (2026-09-01, reported by both baselines). e | review-bugs: /report without a name always fails with 500 |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (low) src/store.ts:24 — New codes are not checked for collision or minimum length
- (medium) src/main.ts:106 — Listing offset and size are not validated
- (medium) src/cache.ts:46 — Updating an existing key in a full cache evicts another entry
- (low) src/main.ts:162 — Export errors expose the server directory and raw exception
