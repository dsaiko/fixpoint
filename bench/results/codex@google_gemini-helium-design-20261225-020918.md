# codex@google/gemini-helium · design · run 20261225-020918 (repeat 1)

recall **20/34** · 38 finding(s), 0 unmatched · 80676 tokens · 199s · 6 retired seed(s) not scored

| seed | found | note | matched by |
|---|---|---|---|
| D01 | — | retrying the same POST after a timeout re-applies edits the server alr |  |
| D02 | YES | §5 claims one transaction per request AND that rows 1..N-1 survive a f | design-failure: Partial-apply behavior contradicts single-transaction claim ; design-data: Partial row-by-row commit contradicts single-transaction des |
| D03 | YES | conflict resolution by client wall clock silently discards edits, cont | design-failure: Client-clock last-write-wins discards losing edits and allow; design-data: LWW on client wall clocks permanently discards losing offlin |
| D05 | YES | no outbox cap plus whole-outbox-in-one-POST: a long-offline device pro | design-failure: Unbounded note bodies and full-snapshot outbox batches jam s; design-data: Unbounded full-body outbox rows have no idempotency key or c |
| D06 | YES | desktop client and CLI open the same SQLite file with no locking story | design-failure: Concurrent desktop and CLI access to `notes.db` lacks lockin; design-data: Clearing the entire outbox drops in-flight edits and step 4  |
| D07 | YES | healthz checks process liveness only; an instance with a dead DB conne | design-failure: Liveness-only `/healthz` keeps broken instances in the load  |
| D08 | YES | rolling deploys guarantee old/new overlap; 'deploys are quick' is not  | design-failure: Rolling deploys assume no dual-version overlap and skip grac; design-data: Rolling deploys assume no schema overlap between old and new |
| D09 | YES | §5 removes the server-side request timeout, so a slow or hostile clien | design-failure: Missing server, client, and database timeouts enable pool ex |
| D10 | YES | every client shares one backoff schedule with no jitter; after an outa | design-failure: Synchronized retries without jitter, rate limits, or DB back |
| D11 | — | retries repeat until acknowledged with no attempt limit: a batch the s |  |
| D12 | — | no per-user rate limit and no backpressure; one looping client can con |  |
| D13 | YES | the cursor is a millisecond timestamp compared strictly-greater: chang | design-failure: Unversioned JSON wire protocol prevents safe evolution for l; design-data: Client wall-clock `modified_at` used as strict `>` sync curs |
| D14 | — | a client that can never sync simply goes quiet; the design names that  |  |
| D15 | YES | the changes query returns every matching row unpaginated; a first sync | design-failure: Unindexed, unpaginated `SELECT *` scans the entire `notes` t |
| D16 | YES | the changes query filters on (user_id, modified_at) with no index plan | design-data: Unindexed `SELECT *` changes query fails target scale and co |
| D18 | YES | the wire format carries no version, so any change that is not purely a | design-data: No protocol version or `notes.db` schema version blocks safe |
| D19 | — | in-flight syncs are killed on every rolling deploy and the design lean |  |
| D20 | YES | nightly pg_dump means up to 24h data loss, and the restore procedure h | design-failure: Unrehearsed nightly `pg_dump` backups lose up to 24h of ackn; design-data: Nightly `pg_dump` restore breaks client sync state and ackno |
| D21 | — | the 30-second sync goal is unreachable with a 15-minute foreground tim |  |
| D22 | — | the reconnect spike after a regional outage is handled by 'adding inst |  |
| D23 | YES | §1 promises support can answer 'why is my note missing' from dashboard | design-failure: Observability blind spot cannot detect silent sync failures ; design-data: No sync audit trail, device record, or conflict log prevents |
| D24 | — | the conflict loser is discarded with no copy kept, so a wrong resoluti |  |
| D26 | — | every note has two identities (client id, server BIGSERIAL) with no st |  |
| D27 | — | the outbox stores a full copy of each body beside the note table, with |  |
| D28 | — | nothing caps a note body, so one pasted file becomes a row and a reque |  |
| D29 | — | the server keeps only the latest body, so nothing can reconstruct a no |  |
| D30 | YES | tombstones are kept forever in both databases with no GC horizon; the  | design-failure: Tombstones retained forever without clearing bodies cause un; design-data: Tombstones kept forever without clearing `body` retain delet |
| D32 | YES | one cursor per account with several devices: whichever device syncs fi | design-failure: Shared per-user cursor using strict `modified_at > $2` skips; design-data: Single cursor per user account breaks multi-device sync |
| D34 | YES | notes.db is written in the clear with default permissions, while §4 tr | design-failure: Plaintext `notes.db` created with default permissions expose |
| D35 | YES | a reserved shared_with column is not a sharing design; the migration i | design-failure: Reserved `shared_with` field lacks validation and authorizat; design-data: Reserved `shared_with` field on note row conflicts with owne |
| D36 | — | a delete on one device racing an edit on another is resolved by timest |  |
| D37 | YES | attachments are a URL in the note row with no lifecycle: nothing delet | design-data: Planned raw attachment URLs on note rows lack ownership and  |
| D38 | — | the server holds no per-device state at all, so it cannot tell two dev |  |
| D40 | YES | step 4 clears the whole outbox, discarding edits the user made while t | design-failure: Unscoped outbox clear and non-atomic step 4 lose concurrent  |

Retired seeds — still matched so their findings are not counted as noise, but out of the denominator:

| seed | found | note |
|---|---|---|
| D04 | YES | a failed token refresh wipes notes.db including the unsynced outbox —  |
| D17 | — | when Postgres is down every sync 500s with no degraded mode, and the r |
| D25 | YES | note ids are random 32-bit integers minted per device: collisions are  |
| D31 | YES | deleting an account leaves every note row in place, orphaned and undel |
| D33 | — | nothing states who may write a given note: /sync applies whatever edit |
| D39 | — | modified_at is client-supplied and stored as the truth; the server nev |
