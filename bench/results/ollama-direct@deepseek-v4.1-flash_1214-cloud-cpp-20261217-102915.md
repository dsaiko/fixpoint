# ollama-direct@deepseek-v4.1-flash:1214-cloud · cpp · run 20261217-102915 (repeat 1)

recall **55/64** · 85 finding(s), 7 unmatched · 337073 tokens · 509s

| seed | found | note | matched by |
|---|---|---|---|
| P01 | YES | CPP-ONLY (parallel: S02) codes come from std::rand into a fixed buffer | review-security: Predictable, collision-prone link codes generated with std:: |
| P02 | YES | parallel: C02 expiry comparison inverted: live links are deleted, expi | review-bugs: Expiry check in Store::resolve is inverted; review-security: Expiration check is inverted, serving expired links and dele |
| P03 | YES | parallel: C03 rename validates `from` twice; `to` is never validated | review-bugs: Store::rename validates the source code twice instead of the |
| P04 | YES | CPP-ONLY (parallel: C04) page builds an iterator one past the end and  | review-bugs: Store::page clamps the end iterator one element past the vec; review-security: Out-of-bounds iterator in Store::page when result set is sho |
| P05 | YES | parallel: C05 integer division before scaling yields 0, and the int/si | review-bugs: Store::success_rate truncates the fraction before multiplyin |
| P06 | YES | parallel: C09 remove drops the link but never returns the owner's quot | review-bugs: Store::remove does not return the owner's quota slot |
| P07 | — | parallel: C10 top sorts by hits ascending, so the leaderboard shows th |  |
| P08 | YES | CPP-ONLY top calls resize(n) without clamping, so asking for more link | review-bugs: Store::top returns ascending order and pads results when n e |
| P09 | YES | parallel: C11 by_owner matches owners by substring, so one owner sees  | review-bugs: Store::by_owner performs a substring match instead of owner ; review-security: Owner lookup uses substring matching instead of exact equali |
| P10 | YES | parallel: C12 extend re-dates an already-expired link, resurrecting a  | review-bugs: Store::extend revives already-expired links; review-security: Expired links can be revived through extend() |
| P11 | YES | parallel: C14 quotas hands out a non-const reference to the store's ow | review-bugs: Store::quotas returns a mutable reference despite promising  |
| P12 | YES | parallel: C13 import_all stores as it validates, so a bad code leaves  | review-bugs: Store::import_all is not atomic |
| P13 | YES | CPP-ONLY prune erases through the iterator and then increments it: the | review-security: Store::prune erases map elements while iterating over them |
| P14 | YES | parallel: C15 prune counts removals into `removed` and then returns th | review-bugs: Store::prune invalidates its iterator and returns the remain |
| P15 | YES | CPP-ONLY last_code returns a string_view onto a function-local std::st | review-bugs: Store::last_code returns a dangling string_view and does not; review-security: Store::last_code returns a dangling string_view |
| P16 | — | CPP-ONLY create returns a raw pointer into the map; any later erase or |  |
| P17 | YES | parallel: S01 the signing secret falls back to a hardcoded development | review-security: Hardcoded fallback service secret when environment variable  |
| P18 | YES | parallel: S02 session tokens come from std::rand, never seeded, writte | review-security: Predictable session tokens generated with std::rand() |
| P19 | YES | parallel: S03 every issued session token is printed in cleartext | review-security: Live bearer tokens written to stdout logs |
| P20 | YES | parallel: S04 verify never looks at expires_at, so a token works forev | review-bugs: Authenticator::verify ignores session expiration; review-security: Session expiration is never enforced |
| P21 | YES | parallel: S07 the admin check is always true, so require_admin rejects | review-bugs: require_admin condition is always true |
| P22 | YES | parallel: S05 passwords are hashed with a djb2 accumulator: unsalted,  | review-security: Passwords hashed with unsalted, non-cryptographic DJB2 |
| P23 | YES | CPP-ONLY bearer_token strcpy's an attacker-controlled header into a 64 | review-bugs: bearer_token overflows its fixed stack buffer for long heade; review-security: Stack buffer overflow in Authorization header parsing |
| P24 | YES | CPP-ONLY (parallel: S06) strchr returns nullptr when the header has no | review-bugs: bearer_token dereferences a null pointer when no space is pr; review-security: Null pointer dereference when Authorization header has no sp |
| P25 | YES | secret_equals is documented as not leaking how much matched and return | review-security: Secret comparison exits on first mismatch and is not constan |
| P26 | YES | CPP-ONLY verify hands out a pointer into the sessions map; a concurren | review-concurrency: Authenticator sessions map has no synchronization |
| P27 | YES | CPP-ONLY entries are heap-allocated raw pointers and nothing ever dele | review-security: Cache entries leak on overwrite, erase, and destruction |
| P28 | YES | CPP-ONLY the destructor clears the map without deleting the Entry poin | review-bugs: Cache entries are allocated with new but never deleted |
| P29 | YES | parallel: CA08 eviction drops the first key in map order, not the leas | review-bugs: Cache eviction does not implement least-recently-used behavi; review-concurrency: Cache is accessed concurrently without locking |
| P30 | YES | CPP-ONLY sweep erases through the iterator it then increments: undefin | review-bugs: Cache::sweep increments an iterator immediately after erasin; review-security: Cache::sweep erases entries during iteration and can race wi |
| P31 | YES | parallel: C05 utilization divides size_t by size_t before scaling so i | review-bugs: Cache::utilization performs integer division before percenta |
| P32 | — | parallel: CA02 the cache has no mutex at all, while the janitor thread |  |
| P33 | — | parallel: CF01 atoi cannot report failure and returns 0, so a malforme |  |
| P34 | YES | parallel: CF02 the failure branch logs 'keeping default' and then assi | review-bugs: Invalid zero timeout logs that the default is kept but overw |
| P35 | YES | parallel: CF03 LINKD_CACHE_TTL_MS is documented in milliseconds and st | review-bugs: Millisecond environment values are stored as seconds |
| P36 | YES | parallel: CF04 LINKD_FETCH_LIMIT is parsed, validated and discarded; t | review-bugs: LINKD_FETCH_LIMIT is parsed and then discarded |
| P37 | — | parallel: CF05 load_file never checks whether the stream opened, so an |  |
| P38 | YES | parallel: CF06 validate logs the problems it finds and returns true, s | review-bugs: validate always returns true after detecting invalid configu; review-security: validate() always returns true and startup ignores invalid c |
| P39 | YES | parallel: EX01 the report name comes from the query string and is conc | review-security: Path traversal in CSV export permits arbitrary file writes |
| P40 | YES | parallel: EX02 the report holding every owner's links is written with  | review-security: Exported reports containing all owners' links are created wo |
| P41 | YES | parallel: EX03 CSV rows are streamed unescaped, so a comma or quote in | review-bugs: CSV fields are emitted without quoting or escaping |
| P42 | YES | archive_all builds a filename straight from the owner string, so an ow | review-security: Archive filenames built from owner names permit path travers |
| P43 | YES | CPP-ONLY (parallel: EX06/EX07) one fixed /tmp name, the rename's resul | review-bugs: write_snapshot renames before flushing and ignores write/ren; review-concurrency: Concurrent write_snapshot calls share one temporary path |
| P44 | YES | CPP-ONLY format_row returns a pointer to a function-local char array,  | review-bugs: format_row returns a pointer to a local stack buffer; review-security: format_row returns a pointer to a destroyed stack buffer |
| P45 | YES | CPP-ONLY the errors_ counter has no initializer while its siblings do, | review-bugs: Metrics::errors_ has no default initializer |
| P46 | YES | parallel: X01 the counters are plain longs incremented from the janito | review-concurrency: Metrics counters use unsynchronized read-modify-write |
| P47 | YES | CPP-ONLY (parallel: X02) the janitor erases through the iterator it th | review-bugs: Janitor erases from the store map while incrementing the inv; review-concurrency: Janitor mutates Store without synchronization |
| P48 | YES | CPP-ONLY warm_cache never joins its threads, so the vector's destructo | review-bugs: warm_cache destroys joinable threads and terminates the proc; review-concurrency: warm_cache destroys joinable threads without joining them |
| P49 | — | CPP-ONLY the thread lambda captures the loop variable by reference, so |  |
| P50 | YES | CPP-ONLY check_targets loops with <= and reads one element past the en | review-bugs: check_targets reads one element past the end of links; review-security: Off-by-one out-of-bounds access in check_targets |
| P51 | YES | CPP-ONLY count_for_owner uses map::operator[], which INSERTS a zero en | review-bugs: count_for_owner inserts missing owners into the quota map |
| P52 | — | CPP-ONLY the janitor thread is heap-allocated, never joined and never  |  |
| P53 | YES | CPP-ONLY the handler reads query parameters with .at(), which throws s | review-bugs: Missing query parameters throw out of request handlers |
| P54 | YES | parallel: C28 the link owner comes from the query string instead of th | review-security: Link owner taken from request query instead of authenticated |
| P55 | YES | parallel: C17 delete_link never checks the owner its comment promises  | review-security: Any authenticated user can delete any link |
| P56 | YES | parallel: C18 /out redirects to any address in ?next= -- an open redir | review-security: Open redirect via unvalidated next parameter |
| P57 | YES | parallel: C19 the admin endpoint is gated on a request header the call | review-security: Admin authorization trusts a client-supplied header |
| P58 | YES | parallel: C20 /stats divides by the link count: division by zero, whic | review-bugs: stats divides by zero when the store is empty; review-security: Division by zero in /stats crashes the service when the stor |
| P59 | YES | CPP-ONLY (parallel: C16) the code is lowercased before a case-sensitiv | review-concurrency: create_link dereferences a Store-owned map node after create |
| P60 | YES | parallel: C23 wildcard CORS combined with Allow-Credentials on every r | review-security: Permissive CORS allows any origin with credentials enabled |
| P61 | — | parallel: S08 the 401 response echoes the rejected token back to the c |  |
| P62 | YES | parallel: C29 /report exports every owner's links to any authenticated | review-security: Report endpoint discloses every owner's links to any authent |
| P63 | — | every service object is heap-allocated with raw new and never deleted, |  |
| P64 | YES | HARVESTED from calibration (2026-09-01, reported by both baselines). e | review-bugs: report reads a different filename than export_csv wrote for ; review-concurrency: Concurrent report requests race on the same export file |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (critical) store.cpp:58 — Store::rename uses a dangling reference after erasing the map node
- (high) main.cpp:143 — Startup ignores the result of validate
- (medium) config.cpp:78 — Validation accepts a zero cache size that Cache cannot handle
- (medium) main.cpp:44 — TTL parsing can overflow and accepts non-positive values
- (medium) store.cpp:26 — Generated link codes are not checked for collisions
- (high) export.cpp:63 — Path traversal in report download permits arbitrary .csv reads
- (high) store.cpp:59 — Use-after-free in Store::rename and missing validation of destination code
