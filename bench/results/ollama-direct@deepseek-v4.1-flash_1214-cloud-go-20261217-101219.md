# ollama-direct@deepseek-v4.1-flash:1214-cloud · go · run 20261217-101219 (repeat 1)

recall **44/56** · 70 finding(s), 2 unmatched · 188033 tokens · 336s · 11 retired seed(s) not scored

| seed | found | note | matched by |
|---|---|---|---|
| C02 | YES | expiry comparison inverted: live links are deleted, expired ones resol | review-bugs: Link expiration condition is inverted; review-security: Expiration check is inverted, allowing expired links to reso |
| C03 | — | Rename validates `from` twice; `to` is never validated |  |
| C04 | YES | Page clamps end to len(all)+1; last page slices out of range | review-bugs: Pagination sets an out-of-range slice endpoint |
| C05 | YES | used/len*100 in integer arithmetic is 0 for every rate under 100% | review-bugs: Success rate uses integer division before percentage scaling |
| C09 | YES | Delete drops the link but never returns the owner's quota slot the doc | review-bugs: Deleting a link does not release its quota |
| C12 | YES | Extend re-dates an already-expired link, resurrecting a code the comme | review-bugs: Extend resurrects already-expired links |
| C13 | YES | Import writes links as it validates, so a bad code leaves the earlier  | review-bugs: Batch import is not atomic |
| C14 | YES | Quotas hands out the store's own map; a caller mutating it rewrites th | review-bugs: Quotas returns the store's mutable internal map |
| C06 | YES | strconv.Atoi error discarded; bad TTL silently becomes 0 hours | review-bugs: Invalid TTL input creates an immediately expired link |
| C07 | YES | preview never closes resp.Body; connections leak | review-bugs: Preview responses leak the target body; review-concurrency: Preview request ignores the caller context |
| C27 | YES | preview fetches any registered target server-side and returns its body | review-security: Preview endpoint allows server-side request forgery to inter |
| C16 | YES | redirect lowercases the code before lookup, but codes are stored case- | review-bugs: Redirect lowercases case-sensitive link codes |
| C17 | — | deleteLink never checks the owner its comment promises to check: any c |  |
| C19 | YES | the admin endpoint is gated on a request header the caller sets themse | review-security: Admin quota endpoint trusts a client-controlled X-Admin head |
| C20 | YES | /stats divides by the link count, panicking whenever the store is empt | review-bugs: Stats endpoint panics when there are no links |
| C21 | — | the export handler returns the server's filesystem path and raw error  |  |
| C22 | YES | writeJSON calls WriteHeader before setting headers, so Content-Type an | review-bugs: JSON headers are set after the status is committed |
| C23 | — | wildcard CORS combined with Allow-Credentials on every JSON response |  |
| C24 | — | the create handler decodes an unbounded request body straight into mem |  |
| C25 | — | ListenAndServe with the default server: no read, write or header timeo |  |
| C26 | — | log.Fatal exits the process, so the deferred janitor stop never runs - |  |
| S01 | — | the signing secret falls back to a hardcoded development value when th |  |
| S02 | YES | session tokens come from math/rand, so they are predictable and forgea | review-security: Session tokens are generated with non-cryptographic math/ran |
| S03 | YES | every issued session token is written to the log in cleartext | review-security: Bearer session tokens are written to application logs |
| S04 | YES | Verify never looks at ExpiresAt, so a token works forever despite the  | review-bugs: Token verification never enforces expiration; review-security: Session expiration is never enforced during verification |
| S05 | YES | passwords are stored as a single unsalted SHA-256, crackable offline a | review-security: Passwords are stored using an unsalted fast SHA-256 hash |
| S07 | YES | the admin check is always true, so RequireAdmin rejects every session  | review-bugs: Admin role check always rejects every role |
| S08 | — | the 401 response echoes the rejected token back to the caller |  |
| S09 | YES | the sessions map is read and written from every request goroutine with | review-concurrency: Authenticator session map lacks synchronization |
| CF01 | YES | a malformed LINKD_PORT silently becomes port 0 | review-bugs: Invalid port silently becomes port zero |
| CF02 | YES | the parse-error branch logs 'keeping default' and then assigns the fai | review-bugs: Invalid timeout disables the timeout instead of keeping the  |
| CF03 | YES | LINKD_CACHE_TTL_MS is documented in milliseconds and multiplied by tim | review-bugs: Cache TTL milliseconds are interpreted as seconds |
| CF04 | YES | LINKD_FETCH_LIMIT is parsed and validated, then thrown away; the setti | review-bugs: LINKD_FETCH_LIMIT is parsed but never applied |
| CF06 | YES | Validate logs the problems it finds and returns nil, so a bad config s | review-bugs: Configuration validation always reports success |
| EX01 | YES | the report name comes from the query string and goes into filepath.Joi | review-security: Report name permits path traversal outside the export direct |
| EX02 | YES | the export holding every owner's links is written world-readable | review-security: Exported all-owner reports are created world-readable |
| EX03 | YES | CSV rows are built with Sprintf, so a comma or quote in a target break | review-bugs: CSV fields are written without escaping; review-security: CSV export permits spreadsheet formula and row injection |
| EX04 | YES | defer inside the loop holds every file open until ArchiveAll returns | review-bugs: Archive files are not closed inside the loop |
| EX06 | YES | the rename's error is discarded and /tmp is usually another filesystem | review-bugs: Snapshot durability is not ensured before rename; review-bugs: Snapshot rename failure is ignored |
| EX07 | YES | nothing fsyncs before the rename the comment calls durable, and the te | review-bugs: Snapshot temp file leaks on write failure |
| CA01 | YES | Get deletes from the map and increments hits while holding only a read | review-concurrency: Cache.Get mutates the map and counters while holding only a  |
| CA02 | YES | Peek reads the map with no lock at all while other goroutines are writ | review-concurrency: Cache.Peek reads the map without holding a lock |
| CA03 | YES | Delete returns without unlocking when the code is absent, deadlocking  | review-concurrency: Cache.Delete leaves the mutex locked when the key is absent |
| CA05 | YES | one timer per Set is stored and never stopped, so timers and their gor | review-bugs: Cache timers leak and stale timers can delete refreshed entr; review-concurrency: Cache.Set deadlocks when eviction calls Get under the write  |
| CA06 | YES | Warm's Peek and Set are separately locked, so the janitor and a handle | review-concurrency: Cache.Warm performs a non-atomic check-then-set |
| CA07 | YES | Stats reads the hits counter with no lock while Get is incrementing it | review-concurrency: Cache.Stats reads the hit counter without synchronization |
| CA08 | YES | evict drops whatever entry map iteration yields first, not the least r | review-bugs: Eviction does not select the least recently used entry |
| C28 | YES | the link owner is taken from the request body instead of the authentic | review-security: Link ownership is taken from the request body instead of the |
| C29 | YES | listing, stats and report all return every owner's links to any authen | review-security: Any authenticated user can delete another owner's links; review-security: Link listing exposes every owner's links to any authenticate |
| C30 | — | Create never checks whether the generated code is already in use, so a |  |
| X05 | — | the janitor expires links without touching the quota map, so an owner' |  |
| X06 | — | WarmCache and CheckTargets take no context, so their in-flight probes  |  |
| EX08 | YES | two concurrent /report requests with the same name write the same path | review-concurrency: Concurrent reports with the same name overwrite one shared f |
| EX09 | YES | ArchiveAll discards every WriteString error and still returns nil, so  | review-bugs: Archive write failures are silently ignored |
| C08 | YES | mustHead logs and returns nil request; client.Do(nil) panics | review-bugs: Invalid target causes a nil request to be passed to HTTP cli |
| X01 | YES | AddResolved has a value receiver; the mutex is copied and the incremen | review-bugs: AddResolved increments a copy of Metrics; review-concurrency: Metrics.AddResolved copies a mutex and discards the incremen |

Retired seeds — still matched so their findings are not counted as noise, but out of the denominator:

| seed | found | note |
|---|---|---|
| C01 | YES | s.quota is never initialized in NewStore; first Create panics with nil |
| C10 | YES | Top sorts by hits ascending, so the leaderboard shows the least follow |
| C11 | YES | ByOwner matches owners by substring, so one owner sees another's links |
| C15 | YES | Prune counts removals but returns the number of links left |
| C18 | — | /out redirects to any address in ?next= -- an open redirect, cached pe |
| S06 | YES | BearerToken indexes parts[1] without checking; a request with no Autho |
| CF05 | — | any read error -- not just a missing file -- silently yields an empty  |
| CA04 | — | evict runs under the write lock and calls Get, which takes the read lo |
| X02 | YES | janitor iterates and deletes s.links concurrently with HTTP handlers;  |
| X03 | YES | wg.Add inside the goroutine races wg.Wait; WarmCache can return before |
| X04 | YES | CheckTargets returns on first error; remaining sends to the unbuffered |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (medium) cache.go:63 — Updating an existing cached code evicts another entry
- (medium) main.go:25 — Loaded configuration is never validated at startup
