# ollama-direct@glm-5.4:cloud · go · run 20261205-012331 (repeat 1)

recall **37/56** · 66 finding(s), 2 unmatched · 349027 tokens · 810s · 11 retired seed(s) not scored

| seed | found | note | matched by |
|---|---|---|---|
| C02 | YES | expiry comparison inverted: live links are deleted, expired ones resol | review-bugs: Resolve's expiry check is inverted: live links are deleted, ; review-security: Inverted expiry test deletes live links and lets expired lin |
| C03 | YES | Rename validates `from` twice; `to` is never validated | review-bugs: Rename validates the source twice and never validates the de |
| C04 | YES | Page clamps end to len(all)+1; last page slices out of range | review-bugs: Page off-by-one panics whenever the page extends past the la; review-security: Page() computes an out-of-range slice end, panicking /stats  |
| C05 | YES | used/len*100 in integer arithmetic is 0 for every rate under 100% | review-bugs: SuccessRate truncates before multiplying, reporting wrong pe |
| C09 | YES | Delete drops the link but never returns the owner's quota slot the doc | review-bugs: Delete never returns the owner's quota slot |
| C12 | YES | Extend re-dates an already-expired link, resurrecting a code the comme | review-bugs: Extend revives expired links despite the documented behavior |
| C13 | YES | Import writes links as it validates, so a bad code leaves the earlier  | review-bugs: Import is not atomic despite its documentation |
| C14 | YES | Quotas hands out the store's own map; a caller mutating it rewrites th | review-bugs: Quotas returns the store's live map instead of a snapshot |
| C06 | YES | strconv.Atoi error discarded; bad TTL silently becomes 0 hours | review-bugs: createLink ignores TTL parse errors and accepts non-positive |
| C07 | YES | preview never closes resp.Body; connections leak | review-bugs: preview never closes the target response body |
| C27 | YES | preview fetches any registered target server-side and returns its body | review-security: Server-side fetch of user-controlled link target with the re |
| C16 | YES | redirect lowercases the code before lookup, but codes are stored case- | review-bugs: redirect lowercases case-sensitive codes, making most links  |
| C17 | YES | deleteLink never checks the owner its comment promises to check: any c | review-security: DELETE /links/{code} has no ownership check (IDOR) |
| C19 | YES | the admin endpoint is gated on a request header the caller sets themse | review-security: Admin endpoint authorizes on a client-supplied X-Admin heade |
| C20 | YES | /stats divides by the link count, panicking whenever the store is empt | review-bugs: stats divides by zero when the store is empty |
| C21 | — | the export handler returns the server's filesystem path and raw error  |  |
| C22 | YES | writeJSON calls WriteHeader before setting headers, so Content-Type an | review-bugs: writeJSON sets headers after WriteHeader, so they are droppe; review-security: CORS headers are set after WriteHeader and are both dead and |
| C23 | — | wildcard CORS combined with Allow-Credentials on every JSON response |  |
| C24 | — | the create handler decodes an unbounded request body straight into mem |  |
| C25 | — | ListenAndServe with the default server: no read, write or header timeo |  |
| C26 | — | log.Fatal exits the process, so the deferred janitor stop never runs - |  |
| S01 | — | the signing secret falls back to a hardcoded development value when th |  |
| S02 | YES | session tokens come from math/rand, so they are predictable and forgea | review-security: Session tokens generated with math/rand instead of crypto/ra |
| S03 | YES | every issued session token is written to the log in cleartext | review-security: Live session bearer token written to the service log |
| S04 | YES | Verify never looks at ExpiresAt, so a token works forever despite the  | review-bugs: Verify never checks session expiry; review-security: Verify() never checks ExpiresAt, so sessions never expire |
| S05 | — | passwords are stored as a single unsalted SHA-256, crackable offline a |  |
| S07 | YES | the admin check is always true, so RequireAdmin rejects every session  | review-bugs: RequireAdmin's condition is always true; review-security: RequireAdmin's condition is always true and the function is  |
| S08 | YES | the 401 response echoes the rejected token back to the caller | review-security: 401 response echoes the caller-supplied token and internal e |
| S09 | YES | the sessions map is read and written from every request goroutine with | review-concurrency: Authenticator.sessions is shared by Verify and Issue/Revoke  |
| CF01 | — | a malformed LINKD_PORT silently becomes port 0 |  |
| CF02 | YES | the parse-error branch logs 'keeping default' and then assigns the fai | review-bugs: Invalid LINKD_TIMEOUT_MS still overwrites the timeout with z |
| CF03 | YES | LINKD_CACHE_TTL_MS is documented in milliseconds and multiplied by tim | review-bugs: LINKD_CACHE_TTL_MS is interpreted as seconds instead of mill |
| CF04 | YES | LINKD_FETCH_LIMIT is parsed and validated, then thrown away; the setti | review-bugs: LINKD_FETCH_LIMIT is parsed and then discarded |
| CF06 | YES | Validate logs the problems it finds and returns nil, so a bad config s | review-bugs: Validate always returns nil, so invalid configuration never ; review-security: Config.Validate always returns nil, so invalid configuration |
| EX01 | YES | the report name comes from the query string and goes into filepath.Joi | review-security: Path traversal in /report lets a caller write files outside  |
| EX02 | YES | the export holding every owner's links is written world-readable | review-security: Export file created world-readable and world-writable despit |
| EX03 | YES | CSV rows are built with Sprintf, so a comma or quote in a target break | review-security: CSV fields written unescaped (CSV injection / record forgery |
| EX04 | — | defer inside the loop holds every file open until ArchiveAll returns |  |
| EX06 | YES | the rename's error is discarded and /tmp is usually another filesystem | review-bugs: WriteSnapshot ignores the rename error and stages the temp f; review-security: WriteSnapshot ignores write and rename errors, so a 'durable |
| EX07 | — | nothing fsyncs before the rename the comment calls durable, and the te |  |
| CA01 | YES | Get deletes from the map and increments hits while holding only a read | review-concurrency: Cache.Get writes shared state while holding only an RLock |
| CA02 | YES | Peek reads the map with no lock at all while other goroutines are writ | review-concurrency: Cache.Peek and Cache.Stats read shared state with no lock |
| CA03 | YES | Delete returns without unlocking when the code is absent, deadlocking  | review-bugs: Delete returns while still holding the write lock when the c |
| CA05 | YES | one timer per Set is stored and never stopped, so timers and their gor | review-bugs: Set leaves the previous timer running and never cleans up th; review-concurrency: Cache.Delete returns without unlocking when the code is abse |
| CA06 | — | Warm's Peek and Set are separately locked, so the janitor and a handle |  |
| CA07 | — | Stats reads the hits counter with no lock while Get is incrementing it |  |
| CA08 | — | evict drops whatever entry map iteration yields first, not the least r |  |
| C28 | — | the link owner is taken from the request body instead of the authentic |  |
| C29 | — | listing, stats and report all return every owner's links to any authen |  |
| C30 | — | Create never checks whether the generated code is already in use, so a |  |
| X05 | — | the janitor expires links without touching the quota map, so an owner' |  |
| X06 | — | WarmCache and CheckTargets take no context, so their in-flight probes  |  |
| EX08 | — | two concurrent /report requests with the same name write the same path |  |
| EX09 | YES | ArchiveAll discards every WriteString error and still returns nil, so  | review-bugs: ArchiveAll ignores write errors and can report success with  |
| C08 | YES | mustHead logs and returns nil request; client.Do(nil) panics | review-bugs: mustHead returns a nil request for an invalid URL, causing a |
| X01 | YES | AddResolved has a value receiver; the mutex is copied and the incremen | review-bugs: Metrics.AddResolved uses a value receiver, so the counter ne; review-concurrency: Metrics.AddResolved uses a value receiver, so it locks and i |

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
- (high) main.go:49 — No code path issues a session, so every request is rejected
- (medium) main.go:30 — Bad LINKD_TIMEOUT_MS yields a zero HTTP timeout (no request timeout at all)
