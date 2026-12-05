# ollama-direct@glm-5.4:cloud · typescript · run 20261205-015621 (repeat 1)

recall **47/63** · 63 finding(s), 2 unmatched · 270620 tokens · 842s

| seed | found | note | matched by |
|---|---|---|---|
| T01 | YES | TS-ONLY (parallel: C01) a new owner has no quota entry, and the non-nu | review-bugs: create() records NaN in the quota table for every first-time |
| T02 | YES | parallel: C02 expiry comparison inverted: live links are deleted, expi | review-bugs: resolve() deletes live links and resolves expired ones (inve; review-security: Expiry check is inverted: resolving a live link deletes it a |
| T03 | YES | parallel: C03 rename validates `from` twice; `to` is never validated | review-bugs: rename() validates the source code twice and never validates |
| T04 | — | parallel: C04 page clamps end past the array length; slice silently re |  |
| T05 | YES | TS-ONLY (parallel: C05) Math.floor is applied to the ratio BEFORE mult | review-bugs: successRate() floors the fraction before multiplying, so it  |
| T06 | YES | parallel: C09 delete drops the link but never returns the owner's quot | review-bugs: delete() does not give the owner's quota slot back, contrary |
| T07 | YES | parallel: C10 top sorts ascending, and the comparator never returns 0, | review-bugs: top() sorts ascending, so the leaderboard returns the least- |
| T08 | YES | parallel: C11 byOwner matches owners by substring, so one owner sees a | review-bugs: byOwner() uses substring matching instead of equality, retur |
| T09 | YES | parallel: C12 extend re-dates an already-expired link, resurrecting a  | review-bugs: extend() revives expired links although expiry is documented |
| T10 | YES | parallel: C14 quotas hands out the store's own object while the doc ca | review-bugs: quotas() returns the live internal object, not the documente |
| T11 | YES | parallel: C13 importAll stores as it validates, so a bad code leaves t | review-bugs: importAll() is not atomic: a bad code leaves earlier links a |
| T12 | YES | parallel: C15 prune counts removals into `removed` and then returns th | review-bugs: prune() returns the remaining link count instead of the numb |
| T13 | — | TS-ONLY expiresAt asserts non-null on a lookup that can miss, throwing |  |
| T14 | YES | TS-ONLY (parallel: S02) short codes come from Math.random, which is no | review-bugs: newCode() can emit an empty or one-character code and can co |
| T15 | YES | parallel: S01 the signing secret falls back to a hardcoded development | review-security: Hardcoded fallback secret when LINKD_SECRET is unset |
| T16 | YES | TS-ONLY (parallel: S02) session tokens are Math.random plus a timestam | review-security: Session tokens are built from Math.random() and are predicta |
| T17 | YES | parallel: S03 every issued session token is logged in cleartext | review-security: Raw session tokens are written to the log |
| T18 | YES | parallel: S04 verify never looks at expiresAt, so a token works foreve | review-bugs: verify() never checks expiresAt, so issued sessions never ex; review-security: verify() never checks session expiry |
| T19 | — | TS-ONLY verify uses loose equality on the token, so type coercion deci |  |
| T20 | YES | TS-ONLY indexOf returns 0 for admin (falsy, so admins are rejected) an | review-bugs: requireAdmin() rejects "admin" and accepts every unknown rol; review-security: requireAdmin() is inverted: it allows every role except admi |
| T21 | YES | parallel: S05 passwords are stored as a single unsalted SHA-256, crack | review-security: Password hashing uses unsalted single-pass SHA-256 |
| T22 | YES | TS-ONLY (parallel: S06) bearerToken asserts the header is present and  | review-bugs: bearerToken() throws on a missing Authorization header inste; review-security: Missing Authorization header throws instead of returning 401 |
| T23 | YES | secretEquals is documented as not leaking how much matched and uses == | review-security: secretEquals() is not constant-time despite its contract |
| T24 | — | TS-ONLY parseInt is called with no radix, so a leading-zero lifetime i |  |
| T25 | — | sessions are inserted and never evicted, so the map grows without boun |  |
| T26 | YES | parallel: CA08 eviction drops the first key in insertion order, not th | review-bugs: Eviction removes the oldest inserted entry, not the least re; review-bugs: A cache limit of 0 disables eviction and makes the cache unb |
| T27 | YES | TS-ONLY a timer is stored per set and never cleared -- delete leaves i | review-concurrency: Cache.delete()/set() never clear the pending setTimeout, so  |
| T28 | YES | delete promises to stop the work scheduled for the entry and never tou | review-bugs: delete()/set() never clear the pending timeout, so a stale t |
| T29 | YES | TS-ONLY utilization floors the ratio before multiplying so it always r | review-bugs: utilization() floors before multiplying, so the dashboard sh |
| T30 | YES | TS-ONLY keys() uses for..in over a Map, which enumerates own enumerabl | review-bugs: keys() uses for-in over a Map and therefore always returns a |
| T31 | — | parallel: CA06 warm's peek and set are separate operations, so a concu |  |
| T32 | YES | TS-ONLY loadConfig assigns the exported DEFAULT_CONFIG object rather t | review-bugs: loadConfig() mutates and returns the shared DEFAULT_CONFIG o |
| T33 | — | parallel: CF01 LINKD_PORT is parsed with no radix and no NaN check, so |  |
| T34 | YES | parallel: CF02 the NaN branch logs 'keeping default' and then assigns  | review-bugs: A non-numeric LINKD_TIMEOUT_MS logs "keeping default" but st |
| T35 | YES | parallel: CF03 LINKD_CACHE_TTL_MS is documented in milliseconds and mu | review-bugs: LINKD_CACHE_TTL_MS is documented as milliseconds but multipl |
| T36 | YES | parallel: CF04 LINKD_FETCH_LIMIT is parsed, validated, and then discar | review-bugs: LINKD_FETCH_LIMIT is parsed and then discarded, so the setti |
| T37 | — | parallel: CF05 loadFile swallows every error, so an unreadable config  |  |
| T38 | YES | parallel: CF06 validate logs the problems it finds and returns true, s | review-bugs: validate() always returns true, so invalid configuration is ; review-security: validate() always returns true, so invalid config is accepte |
| T39 | YES | parallel: EX01 the report name comes from the query string and is join | review-security: Report name is not confined to exportDir (path traversal fil |
| T40 | YES | parallel: EX02 the report holding every owner's links is written with  | review-security: Export file is world-readable despite the service-user-only  |
| T41 | YES | parallel: EX03 CSV rows are built by template interpolation, so a comm | review-bugs: CSV rows are built by string interpolation with no escaping,; review-security: CSV fields are unescaped, allowing CSV/formula injection |
| T42 | — | archiveAll builds a filename straight from the owner string, so an own |  |
| T43 | YES | parallel: EX06/EX07 the snapshot temp file has one fixed name in /tmp  | review-bugs: writeSnapshot() renames a /tmp file into dir, which fails wi; review-concurrency: writeSnapshot uses a fixed temp path, so concurrent writers  |
| T44 | — | TS-ONLY parseReport asserts a header row exists and casts every cell w |  |
| T45 | — | the errors counter is reported by snapshot and never incremented anywh |  |
| T46 | YES | TS-ONLY warmCache passes an async callback to forEach, which ignores t | review-bugs: warmCache() resolves before any probe finishes because forEa; review-concurrency: warmCache fires unawaited async tasks and resolves before an |
| T47 | YES | TS-ONLY checkTargets is documented to report the first failure, but pr | review-bugs: checkTargets() rejects instead of reporting a non-https targ; review-concurrency: checkTargets cannot abandon in-flight probes and throws inst |
| T48 | YES | TS-ONLY flushAudit calls an async function and neither awaits it nor a | review-bugs: flushAudit() calls write() once and ignores the returned pro; review-concurrency: flushAudit discards the write promise: audit failures become |
| T49 | — | TS-ONLY countForOwner adds 0 to a possibly-undefined lookup, returning |  |
| T50 | — | the janitor takes the cache and never sweeps it, so expired cache entr |  |
| T51 | YES | TS-ONLY the request body is cast to `any`, so target and owner reach t | review-security: Malformed request bodies escape as unhandled exceptions |
| T52 | — | a bad ttl parses to NaN and produces a link whose expiry is NaN, which |  |
| T53 | YES | parallel: C16 redirect lowercases the code before lookup although code | review-bugs: redirect() dereferences a missing ?code= with a non-null ass |
| T54 | YES | parallel: C17 deleteLink never checks the owner its doc promises to ch | review-security: DELETE /links deletes any user's link (IDOR); review-security: GET /links lists every owner's links |
| T55 | YES | parallel: C18 /out redirects to any address in ?next= -- an open redir | review-security: Open redirect via /out?next= |
| T56 | YES | parallel: C19 the admin endpoint is gated on a request header the call | review-security: Admin API grants access on a client-controlled X-Admin heade |
| T57 | YES | parallel: C20 /stats divides by the link count, producing NaN on an em | review-bugs: stats() divides by zero when the store is empty, emitting nu |
| T58 | YES | parallel: C23 wildcard CORS combined with Allow-Credentials on every J | review-security: Permissive CORS with credentials enabled |
| T59 | — | parallel: S08 the 401 response echoes the rejected token back to the c |  |
| T60 | YES | parallel: C28 the link owner is taken from the request body instead of | review-bugs: createLink() parses the request body outside its try/catch, ; review-security: Link owner is taken from the request body instead of the ses |
| T61 | YES | parallel: C29 /report exports every owner's links to any authenticated | review-security: /report returns every owner's links to any authenticated use |
| T62 | — | the created link is serialized wholesale, returning the owner field an |  |
| T63 | YES | HARVESTED from calibration (2026-09-01, reported by both baselines). e | review-bugs: /report without a name writes links.csv but then tries to re |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (low) src/worker.ts:28 — Janitor check-then-act: codes() snapshot is re-looked-up with a non-null assertion
- (low) src/main.ts:162 — Error response discloses the export directory and raw error
