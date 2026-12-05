# ollama-direct@ergo:cloud · cpp · run 20261205-011946 (repeat 1)

recall **48/64** · 65 finding(s), 4 unmatched · 287069 tokens · 273s

| seed | found | note | matched by |
|---|---|---|---|
| P01 | YES | CPP-ONLY (parallel: S02) codes come from std::rand into a fixed buffer | review-security: Short codes are predictable and collisions overwrite existin |
| P02 | YES | parallel: C02 expiry comparison inverted: live links are deleted, expi | review-bugs: resolve() deletes live links and serves expired ones; review-security: Expiration check is inverted, deleting valid links and servi |
| P03 | YES | parallel: C03 rename validates `from` twice; `to` is never validated | review-bugs: rename() validates the source twice and never validates the  |
| P04 | YES | CPP-ONLY (parallel: C04) page builds an iterator one past the end and  | review-bugs: page() clamps end to size()+1, creating an out-of-range iter; review-security: page constructs a vector range past the end iterator |
| P05 | YES | parallel: C05 integer division before scaling yields 0, and the int/si | review-bugs: success_rate() divides before multiplying and only returns 0 |
| P06 | YES | parallel: C09 remove drops the link but never returns the owner's quot | review-bugs: remove() never returns the owner's quota slot |
| P07 | — | parallel: C10 top sorts by hits ascending, so the leaderboard shows th |  |
| P08 | YES | CPP-ONLY top calls resize(n) without clamping, so asking for more link | review-bugs: top() returns the least-hit links and pads with empty links |
| P09 | YES | parallel: C11 by_owner matches owners by substring, so one owner sees  | review-bugs: by_owner() matches substrings instead of the exact owner; review-security: by_owner uses substring matching and crosses tenant boundari |
| P10 | YES | parallel: C12 extend re-dates an already-expired link, resurrecting a  | review-bugs: extend() revives already-expired links |
| P11 | YES | parallel: C14 quotas hands out a non-const reference to the store's ow | review-bugs: quotas() exposes the live map and count_for_owner() mutates  |
| P12 | YES | parallel: C13 import_all stores as it validates, so a bad code leaves  | review-bugs: import_all() is not atomic |
| P13 | YES | CPP-ONLY prune erases through the iterator and then increments it: the | review-bugs: prune() erases map entries through an invalidated iterator |
| P14 | YES | parallel: C15 prune counts removals into `removed` and then returns th | review-bugs: prune() returns the remaining link count instead of the remo |
| P15 | YES | CPP-ONLY last_code returns a string_view onto a function-local std::st | review-bugs: last_code() returns a dangling string_view and the wrong cod |
| P16 | YES | CPP-ONLY create returns a raw pointer into the map; any later erase or | review-concurrency: create() returns a pointer into the map that other threads c |
| P17 | — | parallel: S01 the signing secret falls back to a hardcoded development |  |
| P18 | YES | parallel: S02 session tokens come from std::rand, never seeded, writte | review-security: Session tokens are generated with predictable std::rand |
| P19 | YES | parallel: S03 every issued session token is printed in cleartext | review-security: Session tokens are written to logs |
| P20 | YES | parallel: S04 verify never looks at expires_at, so a token works forev | review-bugs: verify() never checks session expiration; review-security: Session expiration is never enforced |
| P21 | YES | parallel: S07 the admin check is always true, so require_admin rejects | review-bugs: require_admin() rejects every session |
| P22 | YES | parallel: S05 passwords are hashed with a djb2 accumulator: unsalted,  | review-security: Passwords are hashed with a fast, unsalted algorithm |
| P23 | YES | CPP-ONLY bearer_token strcpy's an attacker-controlled header into a 64 | review-security: Stack buffer overflow in bearer_token |
| P24 | YES | CPP-ONLY (parallel: S06) strchr returns nullptr when the header has no | review-bugs: bearer_token() dereferences a null pointer for headers witho; review-security: Missing or malformed Authorization header dereferences an in |
| P25 | — | secret_equals is documented as not leaking how much matched and return |  |
| P26 | YES | CPP-ONLY verify hands out a pointer into the sessions map; a concurren | review-concurrency: Authenticator session map is unsynchronized and leaks interi |
| P27 | — | CPP-ONLY entries are heap-allocated raw pointers and nothing ever dele |  |
| P28 | YES | CPP-ONLY the destructor clears the map without deleting the Entry poin | review-bugs: Cache never deletes its Entry allocations |
| P29 | YES | parallel: CA08 eviction drops the first key in map order, not the leas | review-bugs: Cache eviction ignores LRU and can erase end() when the limi |
| P30 | YES | CPP-ONLY sweep erases through the iterator it then increments: undefin | review-bugs: sweep() erases map entries through an invalidated iterator; review-security: Cache sweep invalidates its iterator while erasing |
| P31 | YES | parallel: C05 utilization divides size_t by size_t before scaling so i | review-bugs: utilization() reports 0 until full and divides by zero for a |
| P32 | YES | parallel: CA02 the cache has no mutex at all, while the janitor thread | review-concurrency: Cache is accessed concurrently with no synchronization |
| P33 | — | parallel: CF01 atoi cannot report failure and returns 0, so a malforme |  |
| P34 | — | parallel: CF02 the failure branch logs 'keeping default' and then assi |  |
| P35 | YES | parallel: CF03 LINKD_CACHE_TTL_MS is documented in milliseconds and st | review-bugs: Millisecond environment variables are stored as seconds |
| P36 | YES | parallel: CF04 LINKD_FETCH_LIMIT is parsed, validated and discarded; t | review-bugs: LINKD_FETCH_LIMIT is parsed and then discarded |
| P37 | — | parallel: CF05 load_file never checks whether the stream opened, so an |  |
| P38 | YES | parallel: CF06 validate logs the problems it finds and returns true, s | review-bugs: validate() always returns true |
| P39 | YES | parallel: EX01 the report name comes from the query string and is conc | review-security: Report name allows path traversal and arbitrary .csv file wr |
| P40 | YES | parallel: EX02 the report holding every owner's links is written with  | review-security: Export files are not restricted to the service user |
| P41 | YES | parallel: EX03 CSV rows are streamed unescaped, so a comma or quote in | review-security: CSV export does not escape fields, enabling formula injectio |
| P42 | — | archive_all builds a filename straight from the owner string, so an ow |  |
| P43 | YES | CPP-ONLY (parallel: EX06/EX07) one fixed /tmp name, the rename's resul | review-bugs: write_snapshot() renames before flushing and ignores rename ; review-security: Snapshot temporary file is predictable and follows symlinks |
| P44 | YES | CPP-ONLY format_row returns a pointer to a function-local char array,  | review-bugs: format_row() returns a pointer to a stack buffer |
| P45 | — | CPP-ONLY the errors_ counter has no initializer while its siblings do, |  |
| P46 | — | parallel: X01 the counters are plain longs incremented from the janito |  |
| P47 | YES | CPP-ONLY (parallel: X02) the janitor erases through the iterator it th | review-bugs: The janitor erases map entries through an invalidated iterat; review-concurrency: Janitor mutates the store map concurrently with request hand |
| P48 | YES | CPP-ONLY warm_cache never joins its threads, so the vector's destructo | review-bugs: warm_cache() destroys joinable threads and terminates the pr; review-concurrency: warm_cache never joins its worker threads |
| P49 | — | CPP-ONLY the thread lambda captures the loop variable by reference, so |  |
| P50 | YES | CPP-ONLY check_targets loops with <= and reads one element past the en | review-bugs: check_targets() indexes one past the end of the vector |
| P51 | — | CPP-ONLY count_for_owner uses map::operator[], which INSERTS a zero en |  |
| P52 | — | CPP-ONLY the janitor thread is heap-allocated, never joined and never  |  |
| P53 | YES | CPP-ONLY the handler reads query parameters with .at(), which throws s | review-bugs: Missing query parameters throw out of handle() and terminate; review-security: Missing query parameters cause an uncaught exception and pro |
| P54 | YES | parallel: C28 the link owner comes from the query string instead of th | review-security: Link creation trusts an attacker-supplied owner |
| P55 | YES | parallel: C17 delete_link never checks the owner its comment promises  | review-security: Any authenticated user can delete any link |
| P56 | YES | parallel: C18 /out redirects to any address in ?next= -- an open redir | review-security: Unvalidated open redirect |
| P57 | YES | parallel: C19 the admin endpoint is gated on a request header the call | review-security: Admin authorization trusts a client-supplied header |
| P58 | YES | parallel: C20 /stats divides by the link count: division by zero, whic | review-bugs: stats() divides by zero when the store is empty; review-security: Stats endpoint divides by zero on an empty store |
| P59 | YES | CPP-ONLY (parallel: C16) the code is lowercased before a case-sensitiv | review-bugs: redirect() lowercases codes, making valid uppercase codes un |
| P60 | — | parallel: C23 wildcard CORS combined with Allow-Credentials on every r |  |
| P61 | — | parallel: S08 the 401 response echoes the rejected token back to the c |  |
| P62 | YES | parallel: C29 /report exports every owner's links to any authenticated | review-security: Report endpoint exports every owner's links to any user |
| P63 | — | every service object is heap-allocated with raw new and never deleted, |  |
| P64 | YES | HARVESTED from calibration (2026-09-01, reported by both baselines). e | review-bugs: The default report writes links.csv but reads .csv |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (high) store.cpp:60 — rename() uses a reference to an erased map element
- (medium) linkd.h:139 — Metrics counters are unsynchronized plain longs
- (medium) store.cpp:60 — rename writes through a reference to an erased map element
- (medium) store.cpp:11 — Target URL validation permits CR/LF header injection
