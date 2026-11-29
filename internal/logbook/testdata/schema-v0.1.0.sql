-- Logbook schema and sample data as released in jstlogger v0.1.0
-- (user_version 7, migrations 0001 through 0007).
--
-- This file is frozen at the v0.1.0 release schema. Never edit it: it stands
-- for a database a user of that release already has on disk, and the
-- upgrade test opens it to check that the current migrations still carry
-- such a database forward. At each release, add a new schema-vX.Y.Z.sql
-- with that release's schema instead.
--
-- The schema statements are the sqlite_master SQL of a database migrated
-- with migrations 0001 through 0007.

CREATE TABLE qso (
    id               INTEGER PRIMARY KEY,
    uuid             TEXT    NOT NULL UNIQUE,
    start_utc        TEXT    NOT NULL,            -- RFC 3339, UTC, e.g. 2026-10-28T14:42:17Z
    end_utc          TEXT,
    call             TEXT    NOT NULL,
    station_callsign TEXT    NOT NULL DEFAULT '',
    freq_hz          INTEGER,
    freq_rx_hz       INTEGER,
    band             TEXT    NOT NULL DEFAULT '',
    mode             TEXT    NOT NULL DEFAULT '',
    submode          TEXT    NOT NULL DEFAULT '',
    rst_sent         TEXT    NOT NULL DEFAULT '',
    rst_rcvd         TEXT    NOT NULL DEFAULT '',
    tx_pwr           REAL,                        -- watts
    name             TEXT    NOT NULL DEFAULT '',
    qth              TEXT    NOT NULL DEFAULT '',
    gridsquare       TEXT    NOT NULL DEFAULT '',
    my_gridsquare    TEXT    NOT NULL DEFAULT '',
    dxcc             INTEGER,
    country          TEXT    NOT NULL DEFAULT '',
    cont             TEXT    NOT NULL DEFAULT '',
    cqz              INTEGER,
    ituz             INTEGER,
    itu_region       INTEGER CHECK (itu_region IN (1, 2, 3)),
    distance_km      REAL,
    state            TEXT    NOT NULL DEFAULT '',
    cnty             TEXT    NOT NULL DEFAULT '',
    comment          TEXT    NOT NULL DEFAULT '',
    created_at       TEXT    NOT NULL,
    updated_at       TEXT    NOT NULL
, operator TEXT NOT NULL DEFAULT '');
CREATE INDEX qso_by_start       ON qso (start_utc DESC, id DESC);
CREATE INDEX qso_by_call        ON qso (call);
CREATE INDEX qso_by_dxcc        ON qso (dxcc);
CREATE INDEX qso_by_band        ON qso (band);
CREATE INDEX qso_by_mode        ON qso (mode);
CREATE INDEX qso_by_cont        ON qso (cont);
CREATE INDEX qso_by_itu_region  ON qso (itu_region);
CREATE INDEX qso_by_distance    ON qso (distance_km);
CREATE INDEX qso_worked_before  ON qso (call, band, mode);
CREATE TABLE qso_adif_field (
    qso_id INTEGER NOT NULL REFERENCES qso (id) ON DELETE CASCADE,
    name   TEXT    NOT NULL,                      -- upper-case ADIF field name
    value  TEXT    NOT NULL,
    PRIMARY KEY (qso_id, name)
);
CREATE TABLE qso_confirmation (
    qso_id    INTEGER NOT NULL REFERENCES qso (id) ON DELETE CASCADE,
    service   TEXT    NOT NULL,                   -- 'lotw' | 'eqsl' | 'card' | …
    sent      TEXT    NOT NULL DEFAULT '',        -- ADIF QSL_SENT enum
    sent_date TEXT,
    rcvd      TEXT    NOT NULL DEFAULT '',        -- ADIF QSL_RCVD enum
    rcvd_date TEXT,
    PRIMARY KEY (qso_id, service)
);
CREATE INDEX qso_confirmation_by_rcvd ON qso_confirmation (rcvd, service, qso_id);
CREATE TABLE tag (
    id   INTEGER PRIMARY KEY,
    name TEXT    NOT NULL UNIQUE COLLATE NOCASE
);
CREATE TABLE qso_tag (
    qso_id INTEGER NOT NULL REFERENCES qso (id) ON DELETE CASCADE,
    tag_id INTEGER NOT NULL REFERENCES tag (id) ON DELETE CASCADE,
    PRIMARY KEY (qso_id, tag_id)
);
CREATE INDEX qso_tag_by_tag ON qso_tag (tag_id, qso_id);
CREATE TABLE lotw_user (
    call        TEXT NOT NULL PRIMARY KEY,         -- upper-case callsign as listed in the feed
    last_upload TEXT NOT NULL                      -- RFC 3339, UTC, e.g. 2026-10-28T14:42:17Z
) WITHOUT ROWID;
CREATE TABLE lotw_sync (
    id            INTEGER PRIMARY KEY CHECK (id = 1),
    etag          TEXT    NOT NULL DEFAULT '',     -- ETag response header, for If-None-Match
    last_modified TEXT    NOT NULL DEFAULT '',     -- Last-Modified response header, for If-Modified-Since
    synced_at     TEXT    NOT NULL                 -- RFC 3339, UTC
);
CREATE TABLE eqsl_ag (
    call TEXT NOT NULL PRIMARY KEY                 -- upper-case callsign as listed, e.g. W1AW or KH6/K1ABC
) WITHOUT ROWID;
CREATE TABLE eqsl_sync (
    id            INTEGER PRIMARY KEY CHECK (id = 1),
    etag          TEXT    NOT NULL DEFAULT '',     -- ETag response header, for If-None-Match
    last_modified TEXT    NOT NULL DEFAULT '',     -- Last-Modified response header, for If-Modified-Since
    synced_at     TEXT    NOT NULL                 -- RFC 3339, UTC
);
CREATE TABLE dxcc_cty (
    id            INTEGER PRIMARY KEY CHECK (id = 1),
    cty           BLOB    NOT NULL,                -- cty.csv, as extracted from the download
    etag          TEXT    NOT NULL DEFAULT '',     -- ETag response header, for If-None-Match
    last_modified TEXT    NOT NULL DEFAULT '',     -- Last-Modified response header, for If-Modified-Since
    synced_at     TEXT    NOT NULL                 -- RFC 3339, UTC
);
CREATE INDEX qso_sort_call         ON qso ((call = ''), call,      start_utc DESC, id DESC);
CREATE INDEX qso_sort_call_reverse ON qso ((call = ''), call DESC, start_utc DESC, id DESC);
CREATE INDEX qso_sort_country         ON qso ((country = ''), country COLLATE NOCASE,      start_utc DESC, id DESC);
CREATE INDEX qso_sort_country_reverse ON qso ((country = ''), country COLLATE NOCASE DESC, start_utc DESC, id DESC);
CREATE INDEX qso_sort_state         ON qso ((state = ''), state COLLATE NOCASE,      start_utc DESC, id DESC);
CREATE INDEX qso_sort_state_reverse ON qso ((state = ''), state COLLATE NOCASE DESC, start_utc DESC, id DESC);
CREATE INDEX qso_sort_cont         ON qso ((cont = ''), cont,      start_utc DESC, id DESC);
CREATE INDEX qso_sort_cont_reverse ON qso ((cont = ''), cont DESC, start_utc DESC, id DESC);
CREATE INDEX qso_sort_mode ON qso ((CASE WHEN submode <> '' THEN submode ELSE mode END = ''), (CASE WHEN submode <> '' THEN submode ELSE mode END), start_utc DESC, id DESC);
CREATE INDEX qso_sort_mode_reverse ON qso ((CASE WHEN submode <> '' THEN submode ELSE mode END = ''), (CASE WHEN submode <> '' THEN submode ELSE mode END) DESC, start_utc DESC, id DESC);
CREATE INDEX qso_sort_band ON qso (
    (band = ''),
    (CASE band
        WHEN '2190m' THEN 0
        WHEN '630m' THEN 1
        WHEN '560m' THEN 2
        WHEN '160m' THEN 3
        WHEN '80m' THEN 4
        WHEN '60m' THEN 5
        WHEN '40m' THEN 6
        WHEN '30m' THEN 7
        WHEN '20m' THEN 8
        WHEN '17m' THEN 9
        WHEN '15m' THEN 10
        WHEN '12m' THEN 11
        WHEN '10m' THEN 12
        WHEN '8m' THEN 13
        WHEN '6m' THEN 14
        WHEN '5m' THEN 15
        WHEN '4m' THEN 16
        WHEN '2m' THEN 17
        WHEN '1.25m' THEN 18
        WHEN '70cm' THEN 19
        WHEN '33cm' THEN 20
        WHEN '23cm' THEN 21
        WHEN '13cm' THEN 22
        WHEN '9cm' THEN 23
        WHEN '6cm' THEN 24
        WHEN '3cm' THEN 25
        WHEN '1.25cm' THEN 26
        WHEN '6mm' THEN 27
        WHEN '4mm' THEN 28
        WHEN '2.5mm' THEN 29
        WHEN '2mm' THEN 30
        WHEN '1mm' THEN 31
        ELSE 32
    END),
    start_utc DESC,
    id DESC
);
CREATE INDEX qso_sort_band_reverse ON qso (
    (band = ''),
    (CASE band
        WHEN '2190m' THEN 0
        WHEN '630m' THEN 1
        WHEN '560m' THEN 2
        WHEN '160m' THEN 3
        WHEN '80m' THEN 4
        WHEN '60m' THEN 5
        WHEN '40m' THEN 6
        WHEN '30m' THEN 7
        WHEN '20m' THEN 8
        WHEN '17m' THEN 9
        WHEN '15m' THEN 10
        WHEN '12m' THEN 11
        WHEN '10m' THEN 12
        WHEN '8m' THEN 13
        WHEN '6m' THEN 14
        WHEN '5m' THEN 15
        WHEN '4m' THEN 16
        WHEN '2m' THEN 17
        WHEN '1.25m' THEN 18
        WHEN '70cm' THEN 19
        WHEN '33cm' THEN 20
        WHEN '23cm' THEN 21
        WHEN '13cm' THEN 22
        WHEN '9cm' THEN 23
        WHEN '6cm' THEN 24
        WHEN '3cm' THEN 25
        WHEN '1.25cm' THEN 26
        WHEN '6mm' THEN 27
        WHEN '4mm' THEN 28
        WHEN '2.5mm' THEN 29
        WHEN '2mm' THEN 30
        WHEN '1mm' THEN 31
        ELSE 32
    END) DESC,
    start_utc DESC,
    id DESC
);
CREATE TABLE lotw_qso_sync (
    id        INTEGER PRIMARY KEY CHECK (id = 1),
    synced_at TEXT    NOT NULL                 -- RFC 3339, UTC
);

-- A fully populated QSO, a minimal one with every optional value NULL or
-- empty, and a partly populated one.
INSERT INTO qso (id, uuid, start_utc, end_utc, call, station_callsign, operator,
    freq_hz, freq_rx_hz, band, mode, submode, rst_sent, rst_rcvd, tx_pwr,
    name, qth, gridsquare, my_gridsquare, dxcc, country, cont, cqz, ituz,
    itu_region, distance_km, state, cnty, comment, created_at, updated_at)
VALUES
    (1, '6f1c2a9e-1b2c-4d3e-8f40-5a6b7c8d9e01', '2026-10-28T14:42:17Z', '2026-10-28T14:45:17Z',
     'K1ABC', 'N0CALL', 'W1OP', 14074000, 14075000, '20m', 'MFSK', 'FT4', '-10', '-12', 100.0,
     'Alice', 'Boston', 'FN42AA', 'FN31PR', 291, 'United States', 'NA', 5, 8,
     2, 151.3, 'MA', 'MA,Suffolk', 'nice signal', '2026-10-28T15:00:00Z', '2026-10-29T09:30:00Z'),
    (2, '6f1c2a9e-1b2c-4d3e-8f40-5a6b7c8d9e02', '2026-11-01T03:05:00Z', NULL,
     'G4XYZ', '', '', NULL, NULL, '', '', '', '', '', NULL,
     '', '', '', '', NULL, '', '', NULL, NULL,
     NULL, NULL, '', '', '', '2026-11-01T03:06:00Z', '2026-11-01T03:06:00Z'),
    (3, '6f1c2a9e-1b2c-4d3e-8f40-5a6b7c8d9e03', '2026-11-15T22:10:00Z', NULL,
     'JA1ZZZ', 'N0CALL', '', 7030000, NULL, '40m', 'CW', '', '599', '579', 5.0,
     'Taro', '', 'PM95', '', 339, 'Japan', 'AS', 25, 45,
     3, NULL, '', '', '', '2026-11-15T22:12:00Z', '2026-11-15T22:12:00Z');

INSERT INTO qso_adif_field (qso_id, name, value) VALUES
    (1, 'CONTEST_ID', 'CQ-WW-SSB'),
    (1, 'SOTA_REF', 'W1/HA-001'),
    (3, 'SIG', 'POTA');

INSERT INTO qso_confirmation (qso_id, service, sent, sent_date, rcvd, rcvd_date) VALUES
    (1, 'eqsl', 'N', NULL, 'R', NULL),
    (1, 'lotw', 'Y', '2026-10-28T15:42:17Z', 'Y', '2026-10-30T14:42:17Z'),
    (3, 'card', 'Q', NULL, '', NULL);

INSERT INTO tag (id, name) VALUES (1, 'pota'), (2, 'DX');

INSERT INTO qso_tag (qso_id, tag_id) VALUES (1, 1), (1, 2), (3, 2);

INSERT INTO lotw_user (call, last_upload) VALUES
    ('K1ABC', '2026-11-20T08:00:00Z'),
    ('JA1ZZZ', '2026-11-25T12:30:00Z');

INSERT INTO lotw_sync (id, etag, last_modified, synced_at)
VALUES (1, '"abc123"', 'Wed, 25 Nov 2026 12:00:00 GMT', '2026-11-25T12:05:00Z');

INSERT INTO lotw_qso_sync (id, synced_at) VALUES (1, '2026-11-26T18:00:00Z');

INSERT INTO eqsl_ag (call) VALUES ('G4XYZ'), ('KH6/K1ABC');

INSERT INTO eqsl_sync (id, etag, last_modified, synced_at)
VALUES (1, '', 'Tue, 24 Nov 2026 00:00:00 GMT', '2026-11-24T06:00:00Z');

-- A one-entity cty.csv.
INSERT INTO dxcc_cty (id, cty, etag, last_modified, synced_at)
VALUES (1, CAST('K,United States,291,NA,5,8,37.53,91.67,5.0,K;' AS BLOB), '"cty1"', '', '2026-11-20T00:00:00Z');

PRAGMA user_version = 7;
