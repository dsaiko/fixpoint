# tencent/hy4.1-flash · go · run 20261225-012722 (repeat 1)

recall **44/56** · 78 finding(s), 0 unmatched · 136483 tokens · 256s · 11 retired seed(s) not scored

| seed | found | note | matched by |
|---|---|---|---|
| C02 | YES | expiry comparison inverted: live links are deleted, expired ones resol | review-bugs: Inverted expiry check in Resolve; review-security: Inverted expiry check keeps expired links alive and deletes  |
| C03 | YES | Rename validates `from` twice; `to` is never validated | review-bugs: Rename validates from twice and never validates to |
| C04 | YES | Page clamps end to len(all)+1; last page slices out of range | review-bugs: Page slices past the end of the snapshot |
| C05 | YES | used/len*100 in integer arithmetic is 0 for every rate under 100% | review-bugs: SuccessRate truncates to zero for all partial rates |
| C09 | YES | Delete drops the link but never returns the owner's quota slot the doc | review-bugs: Delete does not release the owner's quota slot |
| C12 | YES | Extend re-dates an already-expired link, resurrecting a code the comme | review-bugs: Extend revives already-expired links |
| C13 | — | Import writes links as it validates, so a bad code leaves the earlier  |  |
| C14 | YES | Quotas hands out the store's own map; a caller mutating it rewrites th | review-bugs: Quotas returns the store's internal map; review-concurrency: Quotas returns the store's internal quota map by reference |
| C06 | YES | strconv.Atoi error discarded; bad TTL silently becomes 0 hours | review-bugs: createLink ignores TTL parse errors and accepts non-positive |
| C07 | YES | preview never closes resp.Body; connections leak | review-bugs: preview never closes the upstream response body |
| C27 | YES | preview fetches any registered target server-side and returns its body | review-security: SSRF in /preview fetches arbitrary internal targets and retu |
| C16 | YES | redirect lowercases the code before lookup, but codes are stored case- | review-bugs: redirect lowercases case-sensitive link codes |
| C17 | YES | deleteLink never checks the owner its comment promises to check: any c | review-bugs: deleteLink ignores the authenticated owner |
| C19 | YES | the admin endpoint is gated on a request header the caller sets themse | review-bugs: adminQuotas authorizes via a client-supplied header; review-security: adminQuotas trusts a client-supplied X-Admin header without  |
| C20 | YES | /stats divides by the link count, panicking whenever the store is empt | review-bugs: stats divides by zero on an empty store; review-security: Division by zero panic in /stats when the store is empty |
| C21 | — | the export handler returns the server's filesystem path and raw error  |  |
| C22 | YES | writeJSON calls WriteHeader before setting headers, so Content-Type an | review-bugs: writeJSON sets headers after WriteHeader |
| C23 | YES | wildcard CORS combined with Allow-Credentials on every JSON response | review-security: Wildcard CORS combined with allow-credentials in writeJSON |
| C24 | — | the create handler decodes an unbounded request body straight into mem |  |
| C25 | — | ListenAndServe with the default server: no read, write or header timeo |  |
| C26 | — | log.Fatal exits the process, so the deferred janitor stop never runs - |  |
| S01 | YES | the signing secret falls back to a hardcoded development value when th | review-security: Hardcoded fallback secret when LINKD_SECRET is unset |
| S02 | YES | session tokens come from math/rand, so they are predictable and forgea | review-security: Session tokens are generated with math/rand instead of crypt |
| S03 | YES | every issued session token is written to the log in cleartext | review-security: Issued session tokens are written to the application log |
| S04 | YES | Verify never looks at ExpiresAt, so a token works forever despite the  | review-bugs: Verify never checks session expiry; review-security: Verify never enforces session expiry |
| S05 | YES | passwords are stored as a single unsalted SHA-256, crackable offline a | review-security: Passwords hashed with unsalted single-round SHA-256 |
| S07 | YES | the admin check is always true, so RequireAdmin rejects every session  | review-bugs: RequireAdmin condition is always true; review-security: RequireAdmin condition is always true and rejects every sess |
| S08 | — | the 401 response echoes the rejected token back to the caller |  |
| S09 | YES | the sessions map is read and written from every request goroutine with | review-concurrency: Authenticator.sessions map is accessed without synchronizati |
| CF01 | YES | a malformed LINKD_PORT silently becomes port 0 | review-bugs: Invalid LINKD_PORT silently becomes port 0 |
| CF02 | YES | the parse-error branch logs 'keeping default' and then assigns the fai | review-bugs: Bad LINKD_TIMEOUT_MS sets timeout to zero instead of keeping; review-security: Invalid LINKD_TIMEOUT_MS disables the HTTP client timeout |
| CF03 | YES | LINKD_CACHE_TTL_MS is documented in milliseconds and multiplied by tim | review-bugs: LINKD_CACHE_TTL_MS is interpreted as seconds |
| CF04 | YES | LINKD_FETCH_LIMIT is parsed and validated, then thrown away; the setti | review-bugs: LINKD_FETCH_LIMIT is parsed but discarded |
| CF06 | YES | Validate logs the problems it finds and returns nil, so a bad config s | review-bugs: Validate never returns an error; review-security: Config.Validate always returns nil and is never called at st |
| EX01 | YES | the report name comes from the query string and goes into filepath.Joi | review-bugs: ExportCSV allows the report name to escape dir; review-security: Path traversal in /report name allows writing and serving fi |
| EX02 | YES | the export holding every owner's links is written world-readable | review-security: CSV exports are written with mode 0666, exposing all owners' |
| EX03 | YES | CSV rows are built with Sprintf, so a comma or quote in a target break | review-security: CSV formula injection via unescaped target and owner fields |
| EX04 | YES | defer inside the loop holds every file open until ArchiveAll returns | review-bugs: ArchiveAll leaks file descriptors and ignores write errors |
| EX06 | YES | the rename's error is discarded and /tmp is usually another filesystem | review-bugs: WriteSnapshot ignores rename errors and loses snapshots |
| EX07 | — | nothing fsyncs before the rename the comment calls durable, and the te |  |
| CA01 | YES | Get deletes from the map and increments hits while holding only a read | review-bugs: Cache mutates shared state under a read lock; review-concurrency: Cache.Get mutates the map, entry and hit counter under RLock |
| CA02 | YES | Peek reads the map with no lock at all while other goroutines are writ | review-concurrency: Cache.Peek reads the cache map without holding the mutex |
| CA03 | YES | Delete returns without unlocking when the code is absent, deadlocking  | review-bugs: Delete returns without releasing the mutex |
| CA05 | YES | one timer per Set is stored and never stopped, so timers and their gor | review-bugs: Timer map grows without bound and stale timers can delete fr; review-concurrency: Cache.Delete returns without unlocking when the code is abse |
| CA06 | — | Warm's Peek and Set are separately locked, so the janitor and a handle |  |
| CA07 | YES | Stats reads the hits counter with no lock while Get is incrementing it | review-concurrency: Cache.Stats reads c.hits without synchronization |
| CA08 | YES | evict drops whatever entry map iteration yields first, not the least r | review-bugs: evict does not select the least recently used entry |
| C28 | YES | the link owner is taken from the request body instead of the authentic | review-security: createLink takes owner from the request body instead of the  |
| C29 | YES | listing, stats and report all return every owner's links to any authen | review-security: deleteLink performs no ownership check; review-security: /report and /listLinks expose every owner's links to any aut |
| C30 | — | Create never checks whether the generated code is already in use, so a |  |
| X05 | — | the janitor expires links without touching the quota map, so an owner' |  |
| X06 | — | WarmCache and CheckTargets take no context, so their in-flight probes  |  |
| EX08 | YES | two concurrent /report requests with the same name write the same path | review-concurrency: Concurrent reports with the same name overwrite and read the |
| EX09 | — | ArchiveAll discards every WriteString error and still returns nil, so  |  |
| C08 | YES | mustHead logs and returns nil request; client.Do(nil) panics | review-bugs: mustHead discards NewRequest error and returns nil request |
| X01 | YES | AddResolved has a value receiver; the mutex is copied and the incremen | review-bugs: AddResolved uses a value receiver so increments are lost |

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
