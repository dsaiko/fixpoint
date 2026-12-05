# qwen/qwen4-35b-a3b · typescript · run 20261205-142733 (repeat 1)

recall **44/63** · 62 finding(s), 2 unmatched · 66508 tokens · 78s

| seed | found | note | matched by |
|---|---|---|---|
| T01 | YES | TS-ONLY (parallel: C01) a new owner has no quota entry, and the non-nu | review-bugs: create() corrupts quota: `this.quota[owner]! + 1` is NaN on  |
| T02 | YES | parallel: C02 expiry comparison inverted: live links are deleted, expi | review-bugs: resolve() expiry check is inverted — live links 404, expired |
| T03 | YES | parallel: C03 rename validates `from` twice; `to` is never validated | review-bugs: rename() validates `from` twice and never validates `to` |
| T04 | YES | parallel: C04 page clamps end past the array length; slice silently re | review-bugs: page() off-by-one: `end = all.length + 1` over-slices |
| T05 | — | TS-ONLY (parallel: C05) Math.floor is applied to the ratio BEFORE mult |  |
| T06 | — | parallel: C09 delete drops the link but never returns the owner's quot |  |
| T07 | YES | parallel: C10 top sorts ascending, and the comparator never returns 0, | review-bugs: top() sorts ascending — 'most hits first' returns the least- |
| T08 | YES | parallel: C11 byOwner matches owners by substring, so one owner sees a | review-bugs: byOwner uses substring matching (`l.owner.includes(owner)`) |
| T09 | — | parallel: C12 extend re-dates an already-expired link, resurrecting a  |  |
| T10 | YES | parallel: C14 quotas hands out the store's own object while the doc ca | review-bugs: quotas() returns the internal quota object, not a snapshot |
| T11 | YES | parallel: C13 importAll stores as it validates, so a bad code leaves t | review-bugs: importAll is not atomic and never updates quota |
| T12 | YES | parallel: C15 prune counts removals into `removed` and then returns th | review-bugs: prune() returns the remaining count, not the number removed |
| T13 | — | TS-ONLY expiresAt asserts non-null on a lookup that can miss, throwing |  |
| T14 | YES | TS-ONLY (parallel: S02) short codes come from Math.random, which is no | review-security: Short-link codes generated with Math.random() are predictabl |
| T15 | YES | parallel: S01 the signing secret falls back to a hardcoded development | review-security: Hardcoded fallback secret 'dev-secret-do-not-use' |
| T16 | YES | TS-ONLY (parallel: S02) session tokens are Math.random plus a timestam | review-bugs: Session tokens are generated with Math.random() — guessable; review-security: Session tokens generated with Math.random() are predictable |
| T17 | YES | parallel: S03 every issued session token is logged in cleartext | review-bugs: issue() logs every session token in plaintext; review-security: Session tokens written to the log |
| T18 | YES | parallel: S04 verify never looks at expiresAt, so a token works foreve | review-bugs: verify() never checks expiry — expired sessions keep working; review-security: verify() never enforces session expiry; tokens are valid for |
| T19 | — | TS-ONLY verify uses loose equality on the token, so type coercion deci |  |
| T20 | YES | TS-ONLY indexOf returns 0 for admin (falsy, so admins are rejected) an | review-bugs: requireAdmin uses `allowed.indexOf(session.role)` as a truth; review-security: requireAdmin logic is inverted: only the 'admin' role is den |
| T21 | YES | parallel: S05 passwords are stored as a single unsalted SHA-256, crack | review-security: Passwords hashed with unsalted SHA-256 |
| T22 | YES | TS-ONLY (parallel: S06) bearerToken asserts the header is present and  | review-security: bearerToken throws on every request without an Authorization |
| T23 | YES | secretEquals is documented as not leaking how much matched and uses == | review-bugs: secretEquals is a plain `===` comparison, not constant-time; review-security: secretEquals uses === despite claiming not to leak match pro |
| T24 | — | TS-ONLY parseInt is called with no radix, so a leading-zero lifetime i |  |
| T25 | — | sessions are inserted and never evicted, so the map grows without boun |  |
| T26 | — | parallel: CA08 eviction drops the first key in insertion order, not th |  |
| T27 | YES | TS-ONLY a timer is stored per set and never cleared -- delete leaves i | review-bugs: Cache.set overwrites the old timer without clearing it — tim; review-concurrency: Cache never clears scheduled timers — stale timers delete fr |
| T28 | — | delete promises to stop the work scheduled for the entry and never tou |  |
| T29 | YES | TS-ONLY utilization floors the ratio before multiplying so it always r | review-bugs: utilization() truncates to whole percentages — almost always |
| T30 | YES | TS-ONLY keys() uses for..in over a Map, which enumerates own enumerabl | review-bugs: keys() iterates a Map with `for...in` — always returns an em |
| T31 | — | parallel: CA06 warm's peek and set are separate operations, so a concu |  |
| T32 | YES | TS-ONLY loadConfig assigns the exported DEFAULT_CONFIG object rather t | review-bugs: loadConfig mutates the shared DEFAULT_CONFIG object |
| T33 | — | parallel: CF01 LINKD_PORT is parsed with no radix and no NaN check, so |  |
| T34 | YES | parallel: CF02 the NaN branch logs 'keeping default' and then assigns  | review-bugs: Bad LINKD_TIMEOUT_MS is logged then still applied as NaN |
| T35 | YES | parallel: CF03 LINKD_CACHE_TTL_MS is documented in milliseconds and mu | review-bugs: LINKD_CACHE_TTL_MS is multiplied by 1000 despite being docum |
| T36 | YES | parallel: CF04 LINKD_FETCH_LIMIT is parsed, validated, and then discar | review-bugs: LINKD_FETCH_LIMIT is parsed and validated but never stored i |
| T37 | — | parallel: CF05 loadFile swallows every error, so an unreadable config  |  |
| T38 | YES | parallel: CF06 validate logs the problems it finds and returns true, s | review-bugs: validate() logs problems but always returns true — bad confi |
| T39 | YES | parallel: EX01 the report name comes from the query string and is join | review-bugs: exportCsv ignores its own 'confined to dir' claim — no path ; review-security: Path traversal in report name allows arbitrary *.csv read/wr |
| T40 | — | parallel: EX02 the report holding every owner's links is written with  |  |
| T41 | YES | parallel: EX03 CSV rows are built by template interpolation, so a comm | review-bugs: CSV export does not escape commas/quotes/newlines in fields; review-security: CSV fields written unquoted — owner/target values can break  |
| T42 | — | archiveAll builds a filename straight from the owner string, so an own |  |
| T43 | YES | parallel: EX06/EX07 the snapshot temp file has one fixed name in /tmp  | review-bugs: writeSnapshot writes to a fixed /tmp path — symlink/collisio; review-concurrency: writeSnapshot uses a fixed /tmp temp path — concurrent calls |
| T44 | — | TS-ONLY parseReport asserts a header row exists and casts every cell w |  |
| T45 | — | the errors counter is reported by snapshot and never incremented anywh |  |
| T46 | YES | TS-ONLY warmCache passes an async callback to forEach, which ignores t | review-bugs: warmCache resolves immediately — probes and cache.set run de; review-concurrency: warmCache fires probes with forEach(async ...) and never awa |
| T47 | YES | TS-ONLY checkTargets is documented to report the first failure, but pr | review-bugs: checkTargets never reports failures — Promise.all throws on  |
| T48 | YES | TS-ONLY flushAudit calls an async function and neither awaits it nor a | review-bugs: flushAudit does not retry — a failed write() rejects unhandl; review-concurrency: flushAudit discards the write promise — no await, no catch,  |
| T49 | YES | TS-ONLY countForOwner adds 0 to a possibly-undefined lookup, returning | review-bugs: countForOwner returns NaN instead of 0 for unknown owners |
| T50 | YES | the janitor takes the cache and never sweeps it, so expired cache entr | review-bugs: Janitor reads expiresAt(code) after a possible concurrent re |
| T51 | — | TS-ONLY the request body is cast to `any`, so target and owner reach t |  |
| T52 | YES | a bad ttl parses to NaN and produces a link whose expiry is NaN, which | review-bugs: createLink parses JSON and ttl outside the try/catch — malfo |
| T53 | YES | parallel: C16 redirect lowercases the code before lookup although code | review-bugs: redirect() lowercases the code but create() mints mixed-case |
| T54 | YES | parallel: C17 deleteLink never checks the owner its doc promises to ch | review-bugs: deleteLink ignores the authenticated session — any user can ; review-security: deleteLink has no ownership check — any authenticated user c |
| T55 | YES | parallel: C18 /out redirects to any address in ?next= -- an open redir | review-bugs: out() redirects to any caller-supplied URL — open redirect; review-security: Open redirect on /out via unvalidated ?next= |
| T56 | YES | parallel: C19 the admin endpoint is gated on a request header the call | review-security: Admin endpoint authorized by client-controlled x-admin heade |
| T57 | YES | parallel: C20 /stats divides by the link count, producing NaN on an em | review-bugs: stats() divides by store.size() without a zero guard — NaN h |
| T58 | YES | parallel: C23 wildcard CORS combined with Allow-Credentials on every J | review-bugs: Wildcard CORS origin combined with Access-Control-Allow-Cred; review-security: Wildcard CORS with credentials enabled on all JSON responses |
| T59 | YES | parallel: S08 the 401 response echoes the rejected token back to the c | review-bugs: handle() crashes on any request without an Authorization hea |
| T60 | YES | parallel: C28 the link owner is taken from the request body instead of | review-security: JSON.parse(req.body) outside try/catch — malformed body cras; review-security: Link owner taken from the request body, not the session — ow |
| T61 | YES | parallel: C29 /report exports every owner's links to any authenticated | review-bugs: report() is unauthenticated-by-role and the user-supplied na |
| T62 | — | the created link is serialized wholesale, returning the owner field an |  |
| T63 | — | HARVESTED from calibration (2026-09-01, reported by both baselines). e |  |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (medium) src/main.ts:106 — listLinks/report feed unvalidated parseInt results into page()
- (medium) src/main.ts:159 — report() writes then reads a user-named file — concurrent same-name requests race (TOCTOU)
