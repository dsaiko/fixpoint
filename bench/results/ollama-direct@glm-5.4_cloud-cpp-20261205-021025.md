# ollama-direct@glm-5.4:cloud · cpp · run 20261205-021025 (repeat 1)

recall **46/64** · 62 finding(s), 3 unmatched · 265055 tokens · 1037s

| seed | found | note | matched by |
|---|---|---|---|
| P01 | YES | CPP-ONLY (parallel: S02) codes come from std::rand into a fixed buffer | review-security: Short codes come from unseeded rand() and silently overwrite |
| P02 | YES | parallel: C02 expiry comparison inverted: live links are deleted, expi | review-bugs: resolve() inverted expiry test deletes live links and serves; review-security: resolve() has an inverted expiry test and erases every live  |
| P03 | YES | parallel: C03 rename validates `from` twice; `to` is never validated | review-bugs: rename() validates the wrong code and writes through a refer |
| P04 | YES | CPP-ONLY (parallel: C04) page builds an iterator one past the end and  | review-bugs: page() computes end as size()+1 and reads past the end of th; review-security: page() reads one Link past the end of the vector |
| P05 | YES | parallel: C05 integer division before scaling yields 0, and the int/si | review-bugs: success_rate() always returns 0 because of integer division |
| P06 | YES | parallel: C09 remove drops the link but never returns the owner's quot | review-bugs: remove() never returns the owner's quota slot |
| P07 | YES | parallel: C10 top sorts by hits ascending, so the leaderboard shows th | review-bugs: top() sorts ascending, so it returns the least-followed link |
| P08 | — | CPP-ONLY top calls resize(n) without clamping, so asking for more link |  |
| P09 | YES | parallel: C11 by_owner matches owners by substring, so one owner sees  | review-bugs: by_owner() matches owners as substrings |
| P10 | YES | parallel: C12 extend re-dates an already-expired link, resurrecting a  | review-bugs: extend() revives expired links despite the documented guaran |
| P11 | — | parallel: C14 quotas hands out a non-const reference to the store's ow |  |
| P12 | YES | parallel: C13 import_all stores as it validates, so a bad code leaves  | review-bugs: import_all() is not atomic despite its contract |
| P13 | — | CPP-ONLY prune erases through the iterator and then increments it: the |  |
| P14 | YES | parallel: C15 prune counts removals into `removed` and then returns th | review-bugs: prune() invalidates its iterator and returns the wrong value |
| P15 | YES | CPP-ONLY last_code returns a string_view onto a function-local std::st | review-bugs: last_code() returns a string_view into a destroyed local |
| P16 | — | CPP-ONLY create returns a raw pointer into the map; any later erase or |  |
| P17 | — | parallel: S01 the signing secret falls back to a hardcoded development |  |
| P18 | YES | parallel: S02 session tokens come from std::rand, never seeded, writte | review-security: Session tokens are built from unseeded rand() and are predic |
| P19 | YES | parallel: S03 every issued session token is printed in cleartext | review-security: Session bearer token written to stdout |
| P20 | YES | parallel: S04 verify never looks at expires_at, so a token works forev | review-bugs: verify() ignores the session expiry; review-security: verify() never checks Session::expires_at, so tokens never e |
| P21 | YES | parallel: S07 the admin check is always true, so require_admin rejects | review-bugs: require_admin() rejects every session because of an inverted; review-security: require_admin() always returns false |
| P22 | YES | parallel: S05 passwords are hashed with a djb2 accumulator: unsalted,  | review-security: hash_password() is an unsalted 64-bit djb2 hash |
| P23 | YES | CPP-ONLY bearer_token strcpy's an attacker-controlled header into a 64 | review-security: Stack buffer overflow in bearer_token() from the unauthentic |
| P24 | YES | CPP-ONLY (parallel: S06) strchr returns nullptr when the header has no | review-bugs: bearer_token() dereferences a null pointer when the header h; review-security: Null-pointer dereference when the Authorization header conta |
| P25 | YES | secret_equals is documented as not leaking how much matched and return | review-security: secret_equals() is not constant-time despite its doc comment |
| P26 | — | CPP-ONLY verify hands out a pointer into the sessions map; a concurren |  |
| P27 | — | CPP-ONLY entries are heap-allocated raw pointers and nothing ever dele |  |
| P28 | YES | CPP-ONLY the destructor clears the map without deleting the Entry poin | review-bugs: Cache leaks every Entry it allocates |
| P29 | YES | parallel: CA08 eviction drops the first key in map order, not the leas | review-bugs: Cache::set() evicts the wrong entry, leaks on overwrite, and |
| P30 | YES | CPP-ONLY sweep erases through the iterator it then increments: undefin | review-bugs: sweep() erases while iterating, invalidating the iterator; review-security: Cache::sweep() erases while iterating and then increments th |
| P31 | YES | parallel: C05 utilization divides size_t by size_t before scaling so i | review-bugs: utilization() truncates to 0% and divides by zero when the l |
| P32 | — | parallel: CA02 the cache has no mutex at all, while the janitor thread |  |
| P33 | — | parallel: CF01 atoi cannot report failure and returns 0, so a malforme |  |
| P34 | — | parallel: CF02 the failure branch logs 'keeping default' and then assi |  |
| P35 | YES | parallel: CF03 LINKD_CACHE_TTL_MS is documented in milliseconds and st | review-bugs: Millisecond env values are assigned as seconds and invalid v |
| P36 | YES | parallel: CF04 LINKD_FETCH_LIMIT is parsed, validated and discarded; t | review-bugs: LINKD_FETCH_LIMIT is parsed and then discarded |
| P37 | — | parallel: CF05 load_file never checks whether the stream opened, so an |  |
| P38 | YES | parallel: CF06 validate logs the problems it finds and returns true, s | review-bugs: validate() always returns true, so invalid configuration is ; review-security: validate() always returns true, so invalid configuration is  |
| P39 | — | parallel: EX01 the report name comes from the query string and is conc |  |
| P40 | YES | parallel: EX02 the report holding every owner's links is written with  | review-security: Export file is created world-readable despite the "service u |
| P41 | YES | parallel: EX03 CSV rows are streamed unescaped, so a comma or quote in | review-security: CSV export does not escape attacker-controlled fields (CSV/f |
| P42 | YES | archive_all builds a filename straight from the owner string, so an ow | review-security: archive_all() builds file paths from the owner name (path tr |
| P43 | YES | CPP-ONLY (parallel: EX06/EX07) one fixed /tmp name, the rename's resul | review-bugs: write_snapshot() ignores rename() failure; review-security: Snapshot is written through a fixed, predictable /tmp path ( |
| P44 | YES | CPP-ONLY format_row returns a pointer to a function-local char array,  | review-bugs: format_row() returns a pointer to a stack buffer |
| P45 | YES | CPP-ONLY the errors_ counter has no initializer while its siblings do, | review-bugs: Metrics::errors_ is uninitialized |
| P46 | — | parallel: X01 the counters are plain longs incremented from the janito |  |
| P47 | YES | CPP-ONLY (parallel: X02) the janitor erases through the iterator it th | review-bugs: Janitor erases from the store map while iterating it; review-concurrency: Janitor thread races with request handlers on the unsynchron |
| P48 | YES | CPP-ONLY warm_cache never joins its threads, so the vector's destructo | review-concurrency: warm_cache returns without joining its worker threads; review-concurrency: stop_janitor never joins or frees the janitor thread |
| P49 | YES | CPP-ONLY the thread lambda captures the loop variable by reference, so | review-bugs: warm_cache() captures a dangling loop reference and never jo |
| P50 | YES | CPP-ONLY check_targets loops with <= and reads one element past the en | review-bugs: check_targets() loops one past the end of the vector |
| P51 | — | CPP-ONLY count_for_owner uses map::operator[], which INSERTS a zero en |  |
| P52 | — | CPP-ONLY the janitor thread is heap-allocated, never joined and never  |  |
| P53 | YES | CPP-ONLY the handler reads query parameters with .at(), which throws s | review-bugs: create_link() throws std::out_of_range for missing query par; review-security: Missing query parameters cause an uncaught std::out_of_range |
| P54 | — | parallel: C28 the link owner comes from the query string instead of th |  |
| P55 | YES | parallel: C17 delete_link never checks the owner its comment promises  | review-security: delete_link() removes any link without checking ownership |
| P56 | YES | parallel: C18 /out redirects to any address in ?next= -- an open redir | review-security: Location header built from unsanitized user input (CRLF inje |
| P57 | YES | parallel: C19 the admin endpoint is gated on a request header the call | review-security: Admin endpoint authorizes on a client-supplied x-admin heade |
| P58 | YES | parallel: C20 /stats divides by the link count: division by zero, whic | review-bugs: stats() divides by zero when the store is empty; review-security: Division by zero in /stats crashes the service when the stor |
| P59 | YES | CPP-ONLY (parallel: C16) the code is lowercased before a case-sensitiv | review-bugs: redirect() lowercases the code although codes are case-sensi |
| P60 | YES | parallel: C23 wildcard CORS combined with Allow-Credentials on every r | review-security: Wildcard CORS with credentials on every response |
| P61 | — | parallel: S08 the 401 response echoes the rejected token back to the c |  |
| P62 | — | parallel: C29 /report exports every owner's links to any authenticated |  |
| P63 | YES | every service object is heap-allocated with raw new and never deleted, | review-bugs: Janitor thread is never stopped or joined and outlives main( |
| P64 | YES | HARVESTED from calibration (2026-09-01, reported by both baselines). e | review-bugs: report() reads a different file than it wrote when name is e |

Unmatched findings (noise, or genuinely new — skim before dismissing):
- (medium) store.cpp:26 — create() silently overwrites an existing link on a code collision
- (medium) linkd.h:43 — Store::all() and quotas() leak mutable references to internal state
- (high) main.cpp:115 — Path traversal in /report allows writing and reading files outside export_dir
