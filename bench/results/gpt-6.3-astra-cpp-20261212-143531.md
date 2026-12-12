# gpt-6.3-astra · cpp · run 20261212-143531 (repeat 1)

recall **49/64** · 87 finding(s), 18 unmatched · 256020 tokens · 422s

| seed | found | note | matched by |
|---|---|---|---|
| P01 | — | CPP-ONLY (parallel: S02) codes come from std::rand into a fixed buffer |  |
| P02 | YES | parallel: C02 expiry comparison inverted: live links are deleted, expi | review-bugs: Resolving a live link deletes it and expired links still red; review-security: Resolving a live code deletes it and expired codes remain ac |
| P03 | YES | parallel: C03 rename validates `from` twice; `to` is never validated | review-bugs: Rename validates the source code twice and skips the destina |
| P04 | YES | CPP-ONLY (parallel: C04) page builds an iterator one past the end and  | review-bugs: Partial pages read beyond the end of the link vector; review-bugs: Negative and oversized pagination arguments produce invalid  |
| P05 | YES | parallel: C05 integer division before scaling yields 0, and the int/si | review-bugs: Success rate reports zero for every partially followed store |
| P06 | YES | parallel: C09 remove drops the link but never returns the owner's quot | review-bugs: Removing links leaves owner quotas permanently inflated |
| P07 | YES | parallel: C10 top sorts by hits ascending, so the leaderboard shows th | review-bugs: The leaderboard selects the least followed links |
| P08 | YES | CPP-ONLY top calls resize(n) without clamping, so asking for more link | review-bugs: Requesting more leaderboard entries than exist fabricates li |
| P09 | YES | parallel: C11 by_owner matches owners by substring, so one owner sees  | review-bugs: Owner filtering matches substrings instead of exact owners; review-security: Owner filtering includes records from unrelated accounts |
| P10 | YES | parallel: C12 extend re-dates an already-expired link, resurrecting a  | review-bugs: Extending a link can shorten its lifetime or revive an expir |
| P11 | YES | parallel: C14 quotas hands out a non-const reference to the store's ow | review-bugs: The quota snapshot exposes mutable store state |
| P12 | YES | parallel: C13 import_all stores as it validates, so a bad code leaves  | review-bugs: Batch imports leave partial changes when validation fails |
| P13 | YES | CPP-ONLY prune erases through the iterator and then increments it: the | review-bugs: Pruning increments an erased map iterator |
| P14 | YES | parallel: C15 prune counts removals into `removed` and then returns th | review-bugs: Prune returns the number of surviving links |
| P15 | YES | CPP-ONLY last_code returns a string_view onto a function-local std::st | review-bugs: The last-code dashboard value is a dangling string view |
| P16 | YES | CPP-ONLY create returns a raw pointer into the map; any later erase or | review-bugs: Generated code collisions silently overwrite existing links |
| P17 | — | parallel: S01 the signing secret falls back to a hardcoded development |  |
| P18 | YES | parallel: S02 session tokens come from std::rand, never seeded, writte | review-security: Session tokens use a predictable pseudorandom sequence |
| P19 | YES | parallel: S03 every issued session token is printed in cleartext | review-security: Session credentials are written to standard output |
| P20 | YES | parallel: S04 verify never looks at expires_at, so a token works forev | review-bugs: Expired sessions remain valid and accumulate indefinitely; review-security: Expired sessions remain valid indefinitely |
| P21 | YES | parallel: S07 the admin check is always true, so require_admin rejects | review-bugs: The administrator role check always returns false |
| P22 | YES | parallel: S05 passwords are hashed with a djb2 accumulator: unsalted,  | review-security: Password storage uses an unsalted noncryptographic hash |
| P23 | YES | CPP-ONLY bearer_token strcpy's an attacker-controlled header into a 64 | review-security: Unbounded Authorization header copy corrupts the stack |
| P24 | YES | CPP-ONLY (parallel: S06) strchr returns nullptr when the header has no | review-bugs: Missing or malformed authorization headers cause invalid mem; review-security: Missing or malformed Authorization headers can crash request |
| P25 | — | secret_equals is documented as not leaking how much matched and return |  |
| P26 | — | CPP-ONLY verify hands out a pointer into the sessions map; a concurren |  |
| P27 | YES | CPP-ONLY entries are heap-allocated raw pointers and nothing ever dele | review-bugs: Cache entries leak on replacement, eviction, expiration, and |
| P28 | — | CPP-ONLY the destructor clears the map without deleting the Entry poin |  |
| P29 | YES | parallel: CA08 eviction drops the first key in map order, not the leas | review-bugs: Eviction removes the alphabetically first code instead of th; review-bugs: Updating an existing entry in a full cache can evict an unre |
| P30 | YES | CPP-ONLY sweep erases through the iterator it then increments: undefin | review-bugs: Cache sweeping invalidates its own iterator |
| P31 | YES | parallel: C05 utilization divides size_t by size_t before scaling so i | review-bugs: Cache utilization reports zero until the cache is full |
| P32 | — | parallel: CA02 the cache has no mutex at all, while the janitor thread |  |
| P33 | — | parallel: CF01 atoi cannot report failure and returns 0, so a malforme |  |
| P34 | YES | parallel: CF02 the failure branch logs 'keeping default' and then assi | review-bugs: Invalid timeout input overwrites the default despite the fal |
| P35 | YES | parallel: CF03 LINKD_CACHE_TTL_MS is documented in milliseconds and st | review-bugs: Millisecond configuration values are interpreted as seconds |
| P36 | YES | parallel: CF04 LINKD_FETCH_LIMIT is parsed, validated and discarded; t | review-bugs: The fetch-limit environment override is discarded |
| P37 | — | parallel: CF05 load_file never checks whether the stream opened, so an |  |
| P38 | YES | parallel: CF06 validate logs the problems it finds and returns true, s | review-bugs: Configuration validation never prevents invalid startup |
| P39 | YES | parallel: EX01 the report name comes from the query string and is conc | review-security: User-controlled report names allow filesystem traversal and  |
| P40 | YES | parallel: EX02 the report holding every owner's links is written with  | review-bugs: Report file failures are silently returned as successful dow; review-security: Sensitive reports are created without private file permissio |
| P41 | YES | parallel: EX03 CSV rows are streamed unescaped, so a comma or quote in | review-bugs: CSV writers do not escape field delimiters, quotes, or newli; review-security: Unescaped CSV fields allow spreadsheet formula injection |
| P42 | YES | archive_all builds a filename straight from the owner string, so an ow | review-bugs: Owner archives and audit writes silently lose data on I/O fa; review-security: Owner names can escape the archive directory |
| P43 | YES | CPP-ONLY (parallel: EX06/EX07) one fixed /tmp name, the rename's resul | review-bugs: Snapshot replacement can publish an empty or incomplete snap; review-security: Predictable shared temporary snapshot path permits file subs |
| P44 | YES | CPP-ONLY format_row returns a pointer to a function-local char array,  | review-bugs: Dashboard row formatting returns a pointer to a destroyed st |
| P45 | YES | CPP-ONLY the errors_ counter has no initializer while its siblings do, | review-bugs: The dashboard error counter is never updated |
| P46 | — | parallel: X01 the counters are plain longs incremented from the janito |  |
| P47 | YES | CPP-ONLY (parallel: X02) the janitor erases through the iterator it th | review-bugs: The janitor advances an invalid iterator after deleting a li; review-concurrency: Janitor traverses and erases store entries without synchroni |
| P48 | YES | CPP-ONLY warm_cache never joins its threads, so the vector's destructo | review-bugs: Warming a nonempty cache terminates the process; review-concurrency: Cache warming destroys joinable threads and terminates the p |
| P49 | — | CPP-ONLY the thread lambda captures the loop variable by reference, so |  |
| P50 | — | CPP-ONLY check_targets loops with <= and reads one element past the en |  |
| P51 | — | CPP-ONLY count_for_owner uses map::operator[], which INSERTS a zero en |  |
| P52 | YES | CPP-ONLY the janitor thread is heap-allocated, never joined and never  | review-concurrency: Repeated janitor starts lose worker ownership and cannot res |
| P53 | YES | CPP-ONLY the handler reads query parameters with .at(), which throws s | review-bugs: Invalid request parameters escape the handler as exceptions |
| P54 | YES | parallel: C28 the link owner comes from the query string instead of th | review-security: Link creation permits owner impersonation |
| P55 | YES | parallel: C17 delete_link never checks the owner its comment promises  | review-security: Any authenticated user can delete another owner's link |
| P56 | YES | parallel: C18 /out redirects to any address in ?next= -- an open redir | review-bugs: Permanent outbound redirects can bypass click counting; review-security: Email tracking endpoint accepts unrestricted redirect destin |
| P57 | YES | parallel: C19 the admin endpoint is gated on a request header the call | review-security: Administrator authorization trusts a client-controlled heade |
| P58 | YES | parallel: C20 /stats divides by the link count: division by zero, whic | review-bugs: Statistics divide by zero when the store is empty; review-security: Statistics requests can trigger division by zero |
| P59 | YES | CPP-ONLY (parallel: C16) the code is lowercased before a case-sensitiv | review-bugs: Redirects change the case of valid stored codes |
| P60 | — | parallel: C23 wildcard CORS combined with Allow-Credentials on every r |  |
| P61 | YES | parallel: S08 the 401 response echoes the rejected token back to the c | review-bugs: No request can obtain a recognized session |
| P62 | — | parallel: C29 /report exports every owner's links to any authenticated |  |
| P63 | — | every service object is heap-allocated with raw new and never deleted, |  |
| P64 | YES | HARVESTED from calibration (2026-09-01, reported by both baselines). e | review-bugs: An unnamed report downloads a different file from the one ju; review-concurrency: Concurrent report requests can return another request's expo |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (critical) store.cpp:59 — Renaming a link destroys the object before copying it
- (high) main.cpp:152 — The service exits immediately after announcing that it is listening
- (high) cache.cpp:39 — A zero-capacity cache erases end() and divides by zero
- (medium) cache.cpp:31 — Cache peek reports expired entries as available
- (high) worker.cpp:43 — Target checking accesses one element past the input vector
- (medium) main.cpp:44 — TTL parsing accepts invalid input and can overflow before conversion
- (high) store.cpp:148 — Imported links are omitted from owner quota accounting
- (high) main.cpp:96 — The quota endpoint returns only the number of owners
- (medium) store.cpp:176 — The last-code lookup chooses the lexicographically largest code
- (high) main.cpp:115 — CSV reports silently omit links beyond the first 1,000
- (medium) main.cpp:32 — CSV and plain-text responses are incorrectly labeled as JSON
- (high) cache.cpp:37 — Parallel cache warming races on the shared entries map
- (high) main.cpp:152 — Main exits immediately after starting the background worker
- (medium) export.cpp:48 — Concurrent snapshot writers share one temporary file
- (high) main.cpp:115 — Report downloads disclose other owners' links
- (high) export.cpp:63 — Report downloads can read CSV files outside the export directory
- (high) store.cpp:26 — Short-code collisions silently replace existing owners' links
- (medium) main.cpp:115 — Unbounded persistent report creation permits disk exhaustion
