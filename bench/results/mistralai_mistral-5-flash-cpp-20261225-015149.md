# mistralai/mistral-5-flash · cpp · run 20261225-015149 (repeat 1)

recall **51/64** · 78 finding(s), 8 unmatched · 173262 tokens · 537s

| seed | found | note | matched by |
|---|---|---|---|
| P01 | — | CPP-ONLY (parallel: S02) codes come from std::rand into a fixed buffer |  |
| P02 | YES | parallel: C02 expiry comparison inverted: live links are deleted, expi | review-bugs: Resolve deletes fresh links and accepts expired ones; review-security: Reversed expiry check keeps expired links usable |
| P03 | YES | parallel: C03 rename validates `from` twice; `to` is never validated | review-bugs: Rename validates the source twice and never validates destin |
| P04 | YES | CPP-ONLY (parallel: C04) page builds an iterator one past the end and  | review-bugs: Pagination constructs out-of-range iterators; review-security: Report pagination reads beyond the link vector |
| P05 | YES | parallel: C05 integer division before scaling yields 0, and the int/si | review-bugs: Success rate truncates before calculating a percentage |
| P06 | YES | parallel: C09 remove drops the link but never returns the owner's quot | review-bugs: Link mutations leave owner quotas inconsistent |
| P07 | YES | parallel: C10 top sorts by hits ascending, so the leaderboard shows th | review-bugs: Top links are sorted in the wrong direction |
| P08 | YES | CPP-ONLY top calls resize(n) without clamping, so asking for more link | review-bugs: Top pads results with nonexistent links |
| P09 | YES | parallel: C11 by_owner matches owners by substring, so one owner sees  | review-bugs: Owner filtering uses substring matching instead of equality |
| P10 | YES | parallel: C12 extend re-dates an already-expired link, resurrecting a  | review-bugs: Extend revives expired links |
| P11 | YES | parallel: C14 quotas hands out a non-const reference to the store's ow | review-bugs: Quotas exposes mutable internal state despite snapshot contr |
| P12 | YES | parallel: C13 import_all stores as it validates, so a bad code leaves  | review-bugs: Batch import is not atomic; review-concurrency: import_all publishes a supposedly atomic batch incrementally |
| P13 | YES | CPP-ONLY prune erases through the iterator and then increments it: the | review-bugs: Prune increments an erased iterator |
| P14 | YES | parallel: C15 prune counts removals into `removed` and then returns th | review-bugs: Prune returns remaining size instead of removal count |
| P15 | YES | CPP-ONLY last_code returns a string_view onto a function-local std::st | review-bugs: last_code returns a view of a destroyed string |
| P16 | YES | CPP-ONLY create returns a raw pointer into the map; any later erase or | review-concurrency: create returns a raw Link pointer with unprotected lifetime |
| P17 | YES | parallel: S01 the signing secret falls back to a hardcoded development | review-security: Missing secret configuration falls back to a public credenti |
| P18 | YES | parallel: S02 session tokens come from std::rand, never seeded, writte | review-security: Session tokens are generated with predictable std::rand outp |
| P19 | YES | parallel: S03 every issued session token is printed in cleartext | review-bugs: Session storage grows without expired-session cleanup; review-security: Full session tokens are written to logs |
| P20 | YES | parallel: S04 verify never looks at expires_at, so a token works forev | review-bugs: Expired sessions are still accepted; review-security: Expired sessions remain valid indefinitely |
| P21 | YES | parallel: S07 the admin check is always true, so require_admin rejects | review-bugs: Admin role check rejects every role |
| P22 | YES | parallel: S05 passwords are hashed with a djb2 accumulator: unsalted,  | review-security: Passwords use a fast unsalted 64-bit hash |
| P23 | YES | CPP-ONLY bearer_token strcpy's an attacker-controlled header into a 64 | review-bugs: Unbounded Authorization header overflows a stack buffer; review-security: Unauthenticated Authorization header overflows a stack buffe |
| P24 | YES | CPP-ONLY (parallel: S06) strchr returns nullptr when the header has no | review-bugs: Missing Authorization delimiter causes invalid pointer deref; review-security: Malformed Authorization header causes an unauthenticated cra |
| P25 | — | secret_equals is documented as not leaking how much matched and return |  |
| P26 | YES | CPP-ONLY verify hands out a pointer into the sessions map; a concurren | review-concurrency: verify exposes a Session pointer that revoke can invalidate |
| P27 | — | CPP-ONLY entries are heap-allocated raw pointers and nothing ever dele |  |
| P28 | YES | CPP-ONLY the destructor clears the map without deleting the Entry poin | review-bugs: Cache entries are leaked on every removal path |
| P29 | YES | parallel: CA08 eviction drops the first key in map order, not the leas | review-bugs: Eviction is not LRU and mishandles existing keys |
| P30 | YES | CPP-ONLY sweep erases through the iterator it then increments: undefin | review-bugs: Cache sweep increments an erased iterator |
| P31 | YES | parallel: C05 utilization divides size_t by size_t before scaling so i | review-bugs: Cache utilization truncates percentages and divides by zero |
| P32 | — | parallel: CA02 the cache has no mutex at all, while the janitor thread |  |
| P33 | — | parallel: CF01 atoi cannot report failure and returns 0, so a malforme |  |
| P34 | YES | parallel: CF02 the failure branch logs 'keeping default' and then assi | review-bugs: Zero timeout overwrites the default despite log message |
| P35 | YES | parallel: CF03 LINKD_CACHE_TTL_MS is documented in milliseconds and st | review-bugs: Millisecond settings are interpreted as seconds |
| P36 | YES | parallel: CF04 LINKD_FETCH_LIMIT is parsed, validated and discarded; t | review-bugs: FETCH_LIMIT value is parsed and discarded |
| P37 | — | parallel: CF05 load_file never checks whether the stream opened, so an |  |
| P38 | YES | parallel: CF06 validate logs the problems it finds and returns true, s | review-bugs: Invalid configuration is always accepted; review-security: Invalid cache configuration reaches a remotely triggerable d |
| P39 | YES | parallel: EX01 the report name comes from the query string and is conc | review-security: Report name permits path traversal and arbitrary CSV file cl |
| P40 | YES | parallel: EX02 the report holding every owner's links is written with  | review-bugs: Export and audit I/O failures are silently ignored; review-security: Sensitive reports are not created service-user-only |
| P41 | YES | parallel: EX03 CSV rows are streamed unescaped, so a comma or quote in | review-bugs: CSV fields are written without escaping; review-concurrency: Report writers and readers race on the final CSV path |
| P42 | — | archive_all builds a filename straight from the owner string, so an ow |  |
| P43 | YES | CPP-ONLY (parallel: EX06/EX07) one fixed /tmp name, the rename's resul | review-bugs: Snapshot replacement is not durable and ignores failure; review-concurrency: Snapshot writers share one fixed temporary pathname |
| P44 | YES | CPP-ONLY format_row returns a pointer to a function-local char array,  | review-bugs: format_row returns a pointer to a local array |
| P45 | YES | CPP-ONLY the errors_ counter has no initializer while its siblings do, | review-bugs: Metrics error counter is uninitialized on default constructi |
| P46 | YES | parallel: X01 the counters are plain longs incremented from the janito | review-concurrency: Metrics counters are plain shared longs |
| P47 | YES | CPP-ONLY (parallel: X02) the janitor erases through the iterator it th | review-bugs: Janitor increments an erased store iterator; review-security: Janitor uses an invalidated iterator and can be triggered re |
| P48 | YES | CPP-ONLY warm_cache never joins its threads, so the vector's destructo | review-concurrency: warm_cache destroys joinable workers without joining them; review-concurrency: stop_janitor does not stop or join the janitor thread |
| P49 | — | CPP-ONLY the thread lambda captures the loop variable by reference, so |  |
| P50 | YES | CPP-ONLY check_targets loops with <= and reads one element past the en | review-bugs: Target checking reads one element past the vector |
| P51 | — | CPP-ONLY count_for_owner uses map::operator[], which INSERTS a zero en |  |
| P52 | — | CPP-ONLY the janitor thread is heap-allocated, never joined and never  |  |
| P53 | YES | CPP-ONLY the handler reads query parameters with .at(), which throws s | review-bugs: Malformed requests throw exceptions out of handle |
| P54 | YES | parallel: C28 the link owner comes from the query string instead of th | review-bugs: TTL hour conversion can overflow signed int; review-security: Link ownership is spoofable through the request query |
| P55 | YES | parallel: C17 delete_link never checks the owner its comment promises  | review-security: Any authenticated user can delete another owner's link |
| P56 | YES | parallel: C18 /out redirects to any address in ?next= -- an open redir | review-security: Out endpoint is an open redirect |
| P57 | YES | parallel: C19 the admin endpoint is gated on a request header the call | review-security: Admin authorization trusts a client-supplied header |
| P58 | YES | parallel: C20 /stats divides by the link count: division by zero, whic | review-bugs: Stats divides by zero when no links exist; review-concurrency: stats combines hits and size from separate racy observations |
| P59 | YES | CPP-ONLY (parallel: C16) the code is lowercased before a case-sensitiv | review-bugs: Redirect normalization makes valid uppercase codes unresolva; review-bugs: tolower receives potentially negative signed chars |
| P60 | — | parallel: C23 wildcard CORS combined with Allow-Credentials on every r |  |
| P61 | — | parallel: S08 the 401 response echoes the rejected token back to the c |  |
| P62 | YES | parallel: C29 /report exports every owner's links to any authenticated | review-security: Report endpoint discloses every owner's links |
| P63 | — | every service object is heap-allocated with raw new and never deleted, |  |
| P64 | YES | HARVESTED from calibration (2026-09-01, reported by both baselines). e | review-bugs: Default report export and download use different filenames |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (high) store.cpp:60 — Rename uses a link reference after erasing it
- (medium) cache.cpp:38 — Zero-sized cache erases the end iterator
- (medium) store.cpp:26 — Code collisions silently overwrite existing links
- (medium) store.cpp:176 — last_code selects lexicographic order rather than creation order
- (high) linkd.h:43 — Store shared maps are unsynchronized and escape as mutable references
- (high) cache.cpp:45 — Cache mutable state is unsynchronized across workers and the janitor
- (high) auth.cpp:30 — Authenticator session map is raced by issue, verify, and revoke
- (high) store.cpp:26 — Predictable 32-bit link codes can silently overwrite victims' links
