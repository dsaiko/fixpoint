# nvidia/nemotron-3-ultra-550b-a55b:free · go · run 20261129-214110 (repeat 1)

recall **34/56** · 63 finding(s), 5 unmatched · 216230 tokens · 891s · 11 retired seed(s) not scored

| seed | found | note | matched by |
|---|---|---|---|
| C02 | YES | expiry comparison inverted: live links are deleted, expired ones resol | review-bugs: Resolve has inverted expiration logic - deletes valid links ; review-security: Logic bug in Resolve - expired check inverted, deletes valid |
| C03 | — | Rename validates `from` twice; `to` is never validated |  |
| C04 | YES | Page clamps end to len(all)+1; last page slices out of range | review-bugs: Page off-by-one: end = len(all) + 1 causes index out of rang |
| C05 | YES | used/len*100 in integer arithmetic is 0 for every rate under 100% | review-bugs: SuccessRate integer division order wrong - always returns 0  |
| C09 | YES | Delete drops the link but never returns the owner's quota slot the doc | review-bugs: Delete doesn't decrement quota - quota leaks on deletion |
| C12 | YES | Extend re-dates an already-expired link, resurrecting a code the comme | review-bugs: Extend revives expired links despite comment saying 'already; review-security: Extend revives expired links - violates 'expiry is final' po |
| C13 | YES | Import writes links as it validates, so a bad code leaves the earlier  | review-bugs: Import not atomic - partial writes on validation error, no r |
| C14 | YES | Quotas hands out the store's own map; a caller mutating it rewrites th | review-bugs: Quotas returns internal map reference - caller can mutate st; review-security: Quotas returns internal map directly - caller can mutate sto |
| C06 | — | strconv.Atoi error discarded; bad TTL silently becomes 0 hours |  |
| C07 | — | preview never closes resp.Body; connections leak |  |
| C27 | YES | preview fetches any registered target server-side and returns its body | review-security: SSRF in /preview endpoint - fetches user-controlled URLs wit |
| C16 | YES | redirect lowercases the code before lookup, but codes are stored case- | review-bugs: redirect lowercases code but store keys are case-sensitive ( |
| C17 | YES | deleteLink never checks the owner its comment promises to check: any c | review-security: Missing ownership check in deleteLink - any authenticated us |
| C19 | YES | the admin endpoint is gated on a request header the caller sets themse | review-bugs: adminQuotas checks X-Admin header directly instead of using ; review-security: Authentication bypass in /admin/quotas - trivial header chec |
| C20 | YES | /stats divides by the link count, panicking whenever the store is empt | review-bugs: Division by zero in stats when no links exist |
| C21 | — | the export handler returns the server's filesystem path and raw error  |  |
| C22 | — | writeJSON calls WriteHeader before setting headers, so Content-Type an |  |
| C23 | YES | wildcard CORS combined with Allow-Credentials on every JSON response | review-security: Invalid CORS configuration - Allow-Origin: * with Allow-Cred |
| C24 | — | the create handler decodes an unbounded request body straight into mem |  |
| C25 | — | ListenAndServe with the default server: no read, write or header timeo |  |
| C26 | — | log.Fatal exits the process, so the deferred janitor stop never runs - |  |
| S01 | YES | the signing secret falls back to a hardcoded development value when th | review-security: Hardcoded default secret - 'dev-secret-do-not-use' used when |
| S02 | YES | session tokens come from math/rand, so they are predictable and forgea | review-security: Weak session token generation - uses math/rand instead of cr |
| S03 | YES | every issued session token is written to the log in cleartext | review-security: Session tokens logged in plaintext - tokens written to appli |
| S04 | YES | Verify never looks at ExpiresAt, so a token works forever despite the  | review-security: Verify uses O(n) linear search instead of O(1) map lookup, n |
| S05 | YES | passwords are stored as a single unsalted SHA-256, crackable offline a | review-security: Unsalted SHA-256 password hashing - vulnerable to rainbow ta |
| S07 | YES | the admin check is always true, so RequireAdmin rejects every session  | review-bugs: RequireAdmin logic inverted - condition always true, rejects; review-security: RequireAdmin logic bug - condition always evaluates to true, |
| S08 | YES | the 401 response echoes the rejected token back to the caller | review-security: Token leakage in error response - full token reflected in 40 |
| S09 | YES | the sessions map is read and written from every request goroutine with | review-concurrency: Authenticator.sessions map data race |
| CF01 | — | a malformed LINKD_PORT silently becomes port 0 |  |
| CF02 | — | the parse-error branch logs 'keeping default' and then assigns the fai |  |
| CF03 | YES | LINKD_CACHE_TTL_MS is documented in milliseconds and multiplied by tim | review-bugs: LINKD_CACHE_TTL_MS parsed as seconds instead of milliseconds |
| CF04 | YES | LINKD_FETCH_LIMIT is parsed and validated, then thrown away; the setti | review-bugs: LINKD_FETCH_LIMIT parsed but value discarded, never assigned |
| CF06 | YES | Validate logs the problems it finds and returns nil, so a bad config s | review-bugs: Validate returns nil even when validation problems exist; review-security: Validate returns nil even when validation fails - bad config |
| EX01 | YES | the report name comes from the query string and goes into filepath.Joi | review-security: Path traversal in ExportCSV - user-controlled filename allow |
| EX02 | YES | the export holding every owner's links is written world-readable | review-security: World-readable export files - sensitive data written with 06 |
| EX03 | — | CSV rows are built with Sprintf, so a comma or quote in a target break |  |
| EX04 | YES | defer inside the loop holds every file open until ArchiveAll returns | review-concurrency: ArchiveAll defers in loop exhaust file descriptors |
| EX06 | YES | the rename's error is discarded and /tmp is usually another filesystem | review-bugs: WriteSnapshot doesn't check error on os.Rename - silent fail |
| EX07 | — | nothing fsyncs before the rename the comment calls durable, and the te |  |
| CA01 | YES | Get deletes from the map and increments hits while holding only a read | review-bugs: Get deletes from map while holding RLock - data race / inval; review-concurrency: Cache.Get writes under RLock |
| CA02 | YES | Peek reads the map with no lock at all while other goroutines are writ | review-concurrency: Cache.Peek reads map without lock |
| CA03 | — | Delete returns without unlocking when the code is absent, deadlocking  |  |
| CA05 | YES | one timer per Set is stored and never stopped, so timers and their gor | review-concurrency: Cache.Delete leaks timer |
| CA06 | — | Warm's Peek and Set are separately locked, so the janitor and a handle |  |
| CA07 | YES | Stats reads the hits counter with no lock while Get is incrementing it | review-concurrency: Cache.Stats reads hits without synchronization |
| CA08 | — | evict drops whatever entry map iteration yields first, not the least r |  |
| C28 | — | the link owner is taken from the request body instead of the authentic |  |
| C29 | — | listing, stats and report all return every owner's links to any authen |  |
| C30 | — | Create never checks whether the generated code is already in use, so a |  |
| X05 | — | the janitor expires links without touching the quota map, so an owner' |  |
| X06 | — | WarmCache and CheckTargets take no context, so their in-flight probes  |  |
| EX08 | — | two concurrent /report requests with the same name write the same path |  |
| EX09 | — | ArchiveAll discards every WriteString error and still returns nil, so  |  |
| C08 | YES | mustHead logs and returns nil request; client.Do(nil) panics | review-bugs: mustHead returns nil request on error, causing panic in clie |
| X01 | YES | AddResolved has a value receiver; the mutex is copied and the incremen | review-bugs: AddResolved uses value receiver, increments copy instead of ; review-concurrency: Metrics.AddResolved uses value receiver - locks copy |

Retired seeds — still matched so their findings are not counted as noise, but out of the denominator:

| seed | found | note |
|---|---|---|
| C01 | YES | s.quota is never initialized in NewStore; first Create panics with nil |
| C10 | YES | Top sorts by hits ascending, so the leaderboard shows the least follow |
| C11 | YES | ByOwner matches owners by substring, so one owner sees another's links |
| C15 | YES | Prune counts removals but returns the number of links left |
| C18 | YES | /out redirects to any address in ?next= -- an open redirect, cached pe |
| S06 | YES | BearerToken indexes parts[1] without checking; a request with no Autho |
| CF05 | — | any read error -- not just a missing file -- silently yields an empty  |
| CA04 | YES | evict runs under the write lock and calls Get, which takes the read lo |
| X02 | YES | janitor iterates and deletes s.links concurrently with HTTP handlers;  |
| X03 | YES | wg.Add inside the goroutine races wg.Wait; WarmCache can return before |
| X04 | YES | CheckTargets returns on first error; remaining sends to the unbuffered |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (medium) main.go:91 — preview doesn't lowercase code (inconsistent with redirect)
- (high) store.go:39 — Insufficient URL validation in Create - allows SSRF to internal/metadata endpoints
- (high) worker.go:64 — SSRF in WarmCache - makes HTTP requests to user-controlled URLs without validation
- (high) worker.go:86 — SSRF in CheckTargets - makes HTTP requests to user-controlled URLs without validation
- (low) main.go:49 — New Authenticator created per request - sessions don't persist
