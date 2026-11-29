-- A single row recording when QSOs were last synced with Logbook of The
-- World (uploaded and their confirmations downloaded), so the program can
-- warn before syncing again too soon.

-- Only written by a sync that finished without error, so a missing row
-- means "never synced".
CREATE TABLE lotw_qso_sync (
    id        INTEGER PRIMARY KEY CHECK (id = 1),
    synced_at TEXT    NOT NULL                 -- RFC 3339, UTC
);
