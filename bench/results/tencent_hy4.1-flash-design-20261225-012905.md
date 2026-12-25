# tencent/hy4.1-flash · design · run 20261225-012905 (repeat 1)

recall **16/34** · 25 finding(s), 0 unmatched · 55575 tokens · 161s · 6 retired seed(s) not scored

| seed | found | note | matched by |
|---|---|---|---|
| D01 | — | retrying the same POST after a timeout re-applies edits the server alr |  |
| D02 | YES | §5 claims one transaction per request AND that rows 1..N-1 survive a f | design-failure: Server claims one transaction but applies partial batches on; design-data: Retried batches are not idempotent and the 'single transacti |
| D03 | YES | conflict resolution by client wall clock silently discards edits, cont | design-failure: Last-writer-wins by client clock irreversibly discards notes; design-data: Client wall-clock modified_at is both the cursor and the con |
| D05 | YES | no outbox cap plus whole-outbox-in-one-POST: a long-offline device pro | design-data: Unbounded outbox in one POST and unbounded unpaginated chang |
| D06 | YES | desktop client and CLI open the same SQLite file with no locking story | design-data: Client database has two uncoordinated writers and duplicated |
| D07 | YES | healthz checks process liveness only; an instance with a dead DB conne | design-failure: Healthz reports liveness only, keeping DB-broken instances i |
| D08 | YES | rolling deploys guarantee old/new overlap; 'deploys are quick' is not  | design-failure: Rolling deploys assume old and new versions never overlap, w |
| D09 | — | §5 removes the server-side request timeout, so a slow or hostile clien |  |
| D10 | YES | every client shares one backoff schedule with no jitter; after an outa | design-failure: Identical retry backoff with no jitter or rate limit causes  |
| D11 | — | retries repeat until acknowledged with no attempt limit: a batch the s |  |
| D12 | — | no per-user rate limit and no backpressure; one looping client can con |  |
| D13 | YES | the cursor is a millisecond timestamp compared strictly-greater: chang | design-failure: Client applies changes, advances cursor and clears outbox no |
| D14 | YES | a client that can never sync simply goes quiet; the design names that  | design-failure: No signal distinguishes a silent unsynced client from a heal |
| D15 | YES | the changes query returns every matching row unpaginated; a first sync | design-failure: Unindexed, unpaginated changes query and unbounded bodies sa |
| D16 | — | the changes query filters on (user_id, modified_at) with no index plan |  |
| D18 | YES | the wire format carries no version, so any change that is not purely a | design-data: Unversioned protocol and incompatible rolling-deploy schema  |
| D19 | — | in-flight syncs are killed on every rolling deploy and the design lean |  |
| D20 | YES | nightly pg_dump means up to 24h data loss, and the restore procedure h | design-failure: Nightly dump with unrehearsed restore violates the no-lost-a |
| D21 | — | the 30-second sync goal is unreachable with a 15-minute foreground tim |  |
| D22 | — | the reconnect spike after a regional outage is handled by 'adding inst |  |
| D23 | YES | §1 promises support can answer 'why is my note missing' from dashboard | design-data: No change history or sync audit, so stated support requireme |
| D24 | — | the conflict loser is discarded with no copy kept, so a wrong resoluti |  |
| D26 | — | every note has two identities (client id, server BIGSERIAL) with no st |  |
| D27 | — | the outbox stores a full copy of each body beside the note table, with |  |
| D28 | — | nothing caps a note body, so one pasted file becomes a row and a reque |  |
| D29 | — | the server keeps only the latest body, so nothing can reconstruct a no |  |
| D30 | — | tombstones are kept forever in both databases with no GC horizon; the  |  |
| D32 | YES | one cursor per account with several devices: whichever device syncs fi | design-failure: Cursor is a client millisecond timestamp with strict greater; design-data: A single per-user cursor cannot track per-device sync progre |
| D34 | YES | notes.db is written in the clear with default permissions, while §4 tr | design-failure: notes.db is plaintext with default file permissions |
| D35 | YES | a reserved shared_with column is not a sharing design; the migration i | design-data: Single reserved shared_with column does not accommodate futu |
| D36 | — | a delete on one device racing an edit on another is resolved by timest |  |
| D37 | — | attachments are a URL in the note row with no lifecycle: nothing delet |  |
| D38 | — | the server holds no per-device state at all, so it cannot tell two dev |  |
| D40 | — | step 4 clears the whole outbox, discarding edits the user made while t |  |

Retired seeds — still matched so their findings are not counted as noise, but out of the denominator:

| seed | found | note |
|---|---|---|
| D04 | YES | a failed token refresh wipes notes.db including the unsynced outbox —  |
| D17 | — | when Postgres is down every sync 500s with no degraded mode, and the r |
| D25 | YES | note ids are random 32-bit integers minted per device: collisions are  |
| D31 | YES | deleting an account leaves every note row in place, orphaned and undel |
| D33 | — | nothing states who may write a given note: /sync applies whatever edit |
| D39 | — | modified_at is client-supplied and stored as the truth; the server nev |
