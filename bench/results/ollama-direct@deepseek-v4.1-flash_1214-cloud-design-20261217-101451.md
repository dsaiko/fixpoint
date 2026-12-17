# ollama-direct@deepseek-v4.1-flash:1214-cloud · design · run 20261217-101451 (repeat 1)

recall **14/34** · 28 finding(s), 0 unmatched · 65187 tokens · 159s · 6 retired seed(s) not scored

| seed | found | note | matched by |
|---|---|---|---|
| D01 | YES | retrying the same POST after a timeout re-applies edits the server alr | design-data: Concurrent sync requests have no atomic compare-and-set for ; design-data: The entire uncapped outbox is sent as one indivisible reques |
| D02 | YES | §5 claims one transaction per request AND that rows 1..N-1 survive a f | design-failure: Partial batch validation has no coherent commit or client-re; design-data: Single-transaction sync and partial batch application cannot |
| D03 | YES | conflict resolution by client wall clock silently discards edits, cont | design-failure: Conflict resolution deliberately discards acknowledged edits; design-data: Conflict resolution silently destroys one user's edit |
| D05 | — | no outbox cap plus whole-outbox-in-one-POST: a long-offline device pro |  |
| D06 | YES | desktop client and CLI open the same SQLite file with no locking story | design-failure: Desktop and CLI can run concurrent syncs over one SQLite dat; design-data: Desktop and CLI share the database without an ownership or s |
| D07 | YES | healthz checks process liveness only; an instance with a dead DB conne | design-failure: Load balancers keep routing to instances whose database is u |
| D08 | YES | rolling deploys guarantee old/new overlap; 'deploys are quick' is not  | design-failure: Rolling deploys necessarily run old and new versions against; design-data: Neither the wire protocol nor rolling schema changes have a  |
| D09 | YES | §5 removes the server-side request timeout, so a slow or hostile clien | design-failure: Sync has unbounded request, transaction, and response size w |
| D10 | YES | every client shares one backoff schedule with no jitter; after an outa | design-failure: Synchronized retries and polling create an unthrottled thund |
| D11 | — | retries repeat until acknowledged with no attempt limit: a batch the s |  |
| D12 | — | no per-user rate limit and no backpressure; one looping client can con |  |
| D13 | YES | the cursor is a millisecond timestamp compared strictly-greater: chang | design-failure: Wall-clock cursors permanently skip late-arriving edits |
| D14 | — | a client that can never sync simply goes quiet; the design names that  |  |
| D15 | — | the changes query returns every matching row unpaginated; a first sync |  |
| D16 | YES | the changes query filters on (user_id, modified_at) with no index plan | design-failure: Every sync query scans the whole notes table |
| D18 | — | the wire format carries no version, so any change that is not purely a |  |
| D19 | — | in-flight syncs are killed on every rolling deploy and the design lean |  |
| D20 | YES | nightly pg_dump means up to 24h data loss, and the restore procedure h | design-failure: Backups cannot meet the no-acknowledged-loss guarantee |
| D21 | — | the 30-second sync goal is unreachable with a 15-minute foreground tim |  |
| D22 | — | the reconnect spike after a regional outage is handled by 'adding inst |  |
| D23 | — | §1 promises support can answer 'why is my note missing' from dashboard |  |
| D24 | — | the conflict loser is discarded with no copy kept, so a wrong resoluti |  |
| D26 | — | every note has two identities (client id, server BIGSERIAL) with no st |  |
| D27 | — | the outbox stores a full copy of each body beside the note table, with |  |
| D28 | — | nothing caps a note body, so one pasted file becomes a row and a reque |  |
| D29 | — | the server keeps only the latest body, so nothing can reconstruct a no |  |
| D30 | — | tombstones are kept forever in both databases with no GC horizon; the  |  |
| D32 | — | one cursor per account with several devices: whichever device syncs fi |  |
| D34 | — | notes.db is written in the clear with default permissions, while §4 tr |  |
| D35 | — | a reserved shared_with column is not a sharing design; the migration i |  |
| D36 | — | a delete on one device racing an edit on another is resolved by timest |  |
| D37 | YES | attachments are a URL in the note row with no lifecycle: nothing delet | design-data: Account deletion leaves user content orphaned indefinitely |
| D38 | YES | the server holds no per-device state at all, so it cannot tell two dev | design-failure: A broken or stalled device is indistinguishable from a quiet; design-data: No sync provenance or device state makes the support goal un |
| D40 | YES | step 4 clears the whole outbox, discarding edits the user made while t | design-failure: An edit made during sync can be cleared without being sent |

Retired seeds — still matched so their findings are not counted as noise, but out of the denominator:

| seed | found | note |
|---|---|---|
| D04 | YES | a failed token refresh wipes notes.db including the unsynced outbox —  |
| D17 | — | when Postgres is down every sync 500s with no degraded mode, and the r |
| D25 | YES | note ids are random 32-bit integers minted per device: collisions are  |
| D31 | YES | deleting an account leaves every note row in place, orphaned and undel |
| D33 | — | nothing states who may write a given note: /sync applies whatever edit |
| D39 | — | modified_at is client-supplied and stored as the truth; the server nev |
