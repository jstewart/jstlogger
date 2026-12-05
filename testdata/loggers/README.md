# ADIF files from other loggers

Synthetic `.adi` files modeled on what other ham radio software writes. The
tests in `adif_loggers_test.go` import each one, check fields that must
survive, round-trip it through an export, and check the export against the
ADIF specification.

**These are not real logs, and not captured exports.** Every callsign, name
and QSO is made up; the station is `N0CALL`. Each file was written by hand to
reproduce the layout and quirks of its program's export, as far as they are
known. If you have a real export from one of these programs, check it with
`JSTLOGGER_ROUNDTRIP_ADIF` (see the main README) and update the matching file
here if it differs.

Field lengths count UTF-8 bytes. Edit a value and its length must change
with it.

| File | Modeled on | What it exercises |
|------|------------|-------------------|
| `lotw.adi` | LoTW download report | Multi-line preamble; lower-case `<eoh>`/`<eor>`; `APP_LoTW_*` fields in the header and records; `// ...` comments after values; upper-case `BAND`; zero-padded `MY_CQ_ZONE`; padded `FREQ`; FT4 as `MFSK`/`FT4`; LoTW confirmations in `QSL_RCVD`/`QSLRDATE`, imported as LoTW confirmations |
| `eqsl.adi` | eQSL.cc inbox download | Header fields after the preamble; mixed-case `ADIF_Ver`; records with no separators; 4-digit `TIME_ON`; lower-case grid letters; eQSLs received in `QSL_SENT`/`QSL_SENT_VIA=E`, imported as eQSL confirmations; `APP_EQSL_AG`; non-ASCII `QSLMSG` |
| `qrz.adi` | QRZ.com logbook export | Lower-case field names throughout; `app_qrzlog_*` fields; `LAT`/`LON`; `MY_*` fields; non-ASCII `NAME`, `QTH` and `COMMENT` |
| `wsjtx_log.adi` | WSJT-X `wsjtx_log.adi` | One-line header ending in `<eoh>`; one record per line; `TX_PWR` with a unit (`10w`); a QSO across midnight with `QSO_DATE_OFF` |
| `n1mm.adi` | N1MM Logger+ | Contest fields (`CONTEST_ID`, `SRX_STRING`, `STX_STRING`, `ARRL_SECT`); many `APP_N1MM_*` fields; zero-length fields; `TIME_OFF` with no `QSO_DATE_OFF`, including one past midnight |
| `log4om.adi` | Log4OM 2 | UTF-8 byte order mark; CRLF line endings; JSON in `APP_L4ONG_*` fields; 7-decimal `FREQ`; Polish and German names |
| `macloggerdx.adi` | MacLoggerDX | Mixed-case field names and markers (`<Eoh>`, `<Eor>`); 4-digit times; `TIME_OFF` past midnight; `K_INDEX`, `A_INDEX`, `SFI`, `QSL_VIA` |
| `hrd.adi` | Ham Radio Deluxe Logbook | `TX_PWR` and `RX_PWR` with decimals; `QSL_SENT=R`; `QSO_COMPLETE`, `ANT_AZ`, `AGE` |
