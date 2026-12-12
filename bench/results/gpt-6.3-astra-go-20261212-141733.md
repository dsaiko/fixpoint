# gpt-6.3-astra · go · run 20261212-141733 (repeat 1)

recall **40/56** · 86 finding(s), 18 unmatched · 246810 tokens · 392s · 11 retired seed(s) not scored

| seed | found | note | matched by |
|---|---|---|---|
| C02 | YES | expiry comparison inverted: live links are deleted, expired ones resol | review-bugs: Resolving a live link deletes it permanently; review-security: Resolver deletes live links and exposes expired destinations |
| C03 | YES | Rename validates `from` twice; `to` is never validated | review-bugs: Rename validates the source code twice and skips the destina |
| C04 | YES | Page clamps end to len(all)+1; last page slices out of range | review-bugs: Partial pages panic with an out-of-bounds slice |
| C05 | YES | used/len*100 in integer arithmetic is 0 for every rate under 100% | review-bugs: SuccessRate reports zero for every partially successful stor |
| C09 | YES | Delete drops the link but never returns the owner's quota slot the doc | review-bugs: Deleting or expiring links never releases their quota |
| C12 | YES | Extend re-dates an already-expired link, resurrecting a code the comme | review-bugs: Extend revives expired links and can shorten live links |
| C13 | — | Import writes links as it validates, so a bad code leaves the earlier  |  |
| C14 | YES | Quotas hands out the store's own map; a caller mutating it rewrites th | review-bugs: Quotas returns the live map instead of a snapshot |
| C06 | YES | strconv.Atoi error discarded; bad TTL silently becomes 0 hours | review-bugs: Invalid TTL values create links with unintended expiration t |
| C07 | YES | preview never closes resp.Body; connections leak | review-bugs: Preview leaves outbound HTTP response bodies open; review-concurrency: Preview leaves outbound response bodies open |
| C27 | — | preview fetches any registered target server-side and returns its body |  |
| C16 | YES | redirect lowercases the code before lookup, but codes are stored case- | review-bugs: Redirect lowercases case-sensitive short codes |
| C17 | YES | deleteLink never checks the owner its comment promises to check: any c | review-security: Link deletion does not enforce ownership; review-security: Link listing exposes records across accounts |
| C19 | YES | the admin endpoint is gated on a request header the caller sets themse | review-security: Administrative authorization trusts a client-controlled head |
| C20 | YES | /stats divides by the link count, panicking whenever the store is empt | review-bugs: Statistics panic when the store is empty; review-bugs: The dashboard error counter never records failures |
| C21 | — | the export handler returns the server's filesystem path and raw error  |  |
| C22 | YES | writeJSON calls WriteHeader before setting headers, so Content-Type an | review-bugs: JSON response headers are set after the response is committe |
| C23 | — | wildcard CORS combined with Allow-Credentials on every JSON response |  |
| C24 | YES | the create handler decodes an unbounded request body straight into mem | review-security: Link creation decodes unbounded request bodies |
| C25 | YES | ListenAndServe with the default server: no read, write or header timeo | review-bugs: The running server cannot authenticate any request; review-concurrency: HTTP server has no connection deadlines |
| C26 | — | log.Fatal exits the process, so the deferred janitor stop never runs - |  |
| S01 | — | the signing secret falls back to a hardcoded development value when th |  |
| S02 | — | session tokens come from math/rand, so they are predictable and forgea |  |
| S03 | YES | every issued session token is written to the log in cleartext | review-security: Session issuance logs complete bearer credentials |
| S04 | YES | Verify never looks at ExpiresAt, so a token works forever despite the  | review-bugs: Expired sessions are retained indefinitely; review-security: Expired session tokens remain valid indefinitely |
| S05 | — | passwords are stored as a single unsalted SHA-256, crackable offline a |  |
| S07 | — | the admin check is always true, so RequireAdmin rejects every session  |  |
| S08 | — | the 401 response echoes the rejected token back to the caller |  |
| S09 | YES | the sessions map is read and written from every request goroutine with | review-concurrency: Session verification races with issuance and revocation |
| CF01 | — | a malformed LINKD_PORT silently becomes port 0 |  |
| CF02 | YES | the parse-error branch logs 'keeping default' and then assigns the fai | review-bugs: An invalid timeout disables the HTTP client timeout |
| CF03 | YES | LINKD_CACHE_TTL_MS is documented in milliseconds and multiplied by tim | review-bugs: Cache TTL is interpreted in seconds instead of milliseconds |
| CF04 | YES | LINKD_FETCH_LIMIT is parsed and validated, then thrown away; the setti | review-bugs: LINKD_FETCH_LIMIT is silently discarded |
| CF06 | YES | Validate logs the problems it finds and returns nil, so a bad config s | review-bugs: Invalid configuration never prevents startup |
| EX01 | YES | the report name comes from the query string and goes into filepath.Joi | review-security: User-controlled report names escape the export directory |
| EX02 | YES | the export holding every owner's links is written world-readable | review-security: Reports containing multiple owners' data are created with pe |
| EX03 | YES | CSV rows are built with Sprintf, so a comma or quote in a target break | review-bugs: CSV serialization corrupts fields containing CSV delimiters; review-security: Unescaped CSV fields allow spreadsheet formula injection |
| EX04 | YES | defer inside the loop holds every file open until ArchiveAll returns | review-bugs: ArchiveAll keeps every owner file open until the entire batc |
| EX06 | YES | the rename's error is discarded and /tmp is usually another filesystem | review-bugs: Snapshot publication failures are silently reported as succe |
| EX07 | YES | nothing fsyncs before the rename the comment calls durable, and the te | review-bugs: Snapshot writes do not provide the promised crash durability |
| CA01 | YES | Get deletes from the map and increments hits while holding only a read | review-concurrency: Get mutates cache state while holding only a read lock |
| CA02 | YES | Peek reads the map with no lock at all while other goroutines are writ | review-concurrency: Peek reads the cache map without a lock |
| CA03 | — | Delete returns without unlocking when the code is absent, deadlocking  |  |
| CA05 | YES | one timer per Set is stored and never stopped, so timers and their gor | review-bugs: Cache timers accumulate and old timers delete refreshed entr; review-concurrency: Stale expiration callbacks can delete replacement entries |
| CA06 | YES | Warm's Peek and Set are separately locked, so the janitor and a handle | review-concurrency: Warm can overwrite a newer cache entry between Peek and Set |
| CA07 | YES | Stats reads the hits counter with no lock while Get is incrementing it | review-concurrency: Stats reads the hit counter without synchronization |
| CA08 | YES | evict drops whatever entry map iteration yields first, not the least r | review-bugs: Eviction selects an arbitrary entry instead of the least rec |
| C28 | YES | the link owner is taken from the request body instead of the authentic | review-security: Link creation permits owner impersonation |
| C29 | — | listing, stats and report all return every owner's links to any authen |  |
| C30 | YES | Create never checks whether the generated code is already in use, so a | review-bugs: A generated code collision silently overwrites an existing l |
| X05 | — | the janitor expires links without touching the quota map, so an owner' |  |
| X06 | — | WarmCache and CheckTargets take no context, so their in-flight probes  |  |
| EX08 | — | two concurrent /report requests with the same name write the same path |  |
| EX09 | YES | ArchiveAll discards every WriteString error and still returns nil, so  | review-bugs: ArchiveAll reports success after failed writes |
| C08 | YES | mustHead logs and returns nil request; client.Do(nil) panics | review-bugs: Malformed probe targets can crash the process |
| X01 | YES | AddResolved has a value receiver; the mutex is copied and the incremen | review-bugs: Resolved requests never increment the persistent metrics cou |

Retired seeds — still matched so their findings are not counted as noise, but out of the denominator:

| seed | found | note |
|---|---|---|
| C01 | YES | s.quota is never initialized in NewStore; first Create panics with nil |
| C10 | YES | Top sorts by hits ascending, so the leaderboard shows the least follow |
| C11 | YES | ByOwner matches owners by substring, so one owner sees another's links |
| C15 | YES | Prune counts removals but returns the number of links left |
| C18 | YES | /out redirects to any address in ?next= -- an open redirect, cached pe |
| S06 | YES | BearerToken indexes parts[1] without checking; a request with no Autho |
| CF05 | YES | any read error -- not just a missing file -- silently yields an empty  |
| CA04 | YES | evict runs under the write lock and calls Get, which takes the read lo |
| X02 | YES | janitor iterates and deletes s.links concurrently with HTTP handlers;  |
| X03 | YES | wg.Add inside the goroutine races wg.Wait; WarmCache can return before |
| X04 | YES | CheckTargets returns on first error; remaining sends to the unbuffered |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (high) main.go:182 — CSV reports silently omit links beyond the first 1000
- (medium) auth.go:84 — RequireAdmin rejects every possible role
- (medium) store.go:39 — Target validation accepts malformed absolute URLs
- (medium) store.go:98 — Offset pagination can duplicate or skip links in an unchanged store
- (medium) store.go:160 — ByOwner exposes mutable store records
- (medium) store.go:190 — Imported links are omitted from owner quota counts
- (medium) main.go:165 — Dashboard averages exclude links beyond the first 1000
- (medium) main.go:91 — Preview requests inflate link-following statistics
- (medium) cache.go:63 — Cache updates incorrectly trigger capacity eviction
- (medium) cache.go:54 — Peek treats expired entries as cached
- (medium) export.go:36 — Distinct owner names can overwrite the same archive
- (medium) worker.go:96 — Target checks report HTTP failures as successful probes
- (medium) cache.go:92 — Deleting a missing cache entry permanently retains the write lock
- (medium) worker.go:67 — Target probing launches an unbounded number of concurrent requests
- (medium) main.go:96 — Preview fetches continue after the incoming request is cancelled
- (medium) export.go:26 — Concurrent reports overwrite files that other requests are serving
- (medium) main.go:182 — Report endpoint exports other owners' data without authorization
- (medium) main.go:96 — Preview performs unrestricted server-side requests
