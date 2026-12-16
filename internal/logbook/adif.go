package logbook

import (
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jstewart/jstlogger/internal/adif"
)

// ErrInvalidRecord is returned (wrapped) by QSOFromRecord when a required
// ADIF field is missing or a field's value cannot be parsed. The message
// names the field, and the value when there is one.
var ErrInvalidRecord = errors.New("logbook: invalid ADIF record")

// ADIF date and time layouts.
const (
	adifDate      = "20060102"
	adifTime      = "150405"
	adifShortTime = "1504"
)

// uuidField is jstlogger's application-defined ADIF field carrying QSO.UUID.
const uuidField = "APP_JSTLOGGER_UUID"

// StationField is jstlogger's application-defined ADIF field holding the
// name of the configured station a QSO was logged from. It rides in
// QSO.Fields, so it round-trips through ADIF import and export with no
// schema change. New QSO entry stores the selected station profile's name
// in it; imported ADIF may carry it too.
const StationField = "APP_JSTLOGGER_STATION"

// confSpec names the ADIF fields that hold one confirmation service.
type confSpec struct {
	service, sent, rcvd, sentDate, rcvdDate string
}

// confSpecs lists the confirmation services that map to ADIF, in the order
// they are exported. Other services are not exported.
var confSpecs = []confSpec{
	{ServiceCard, fieldQSLSent, fieldQSLRcvd, fieldQSLSentDate, fieldQSLRcvdDate},
	{ServiceLoTW, fieldLoTWQSLSent, fieldLoTWQSLRcvd, fieldLoTWQSLSentDate, fieldLoTWQSLRcvdDate},
	{ServiceEQSL, fieldEQSLQSLSent, fieldEQSLQSLRcvd, fieldEQSLQSLSentDate, fieldEQSLQSLRcvdDate},
}

// textFields returns the promoted ADIF fields that map one to one onto
// string fields of q, keyed by ADIF name.
func textFields(q *QSO) map[string]*string {
	return map[string]*string{
		fieldCall:            &q.Call,
		fieldStationCallsign: &q.StationCallsign,
		fieldOperator:        &q.Operator,
		fieldBand:            &q.Band,
		fieldMode:            &q.Mode,
		fieldSubmode:         &q.Submode,
		fieldRSTSent:         &q.RSTSent,
		fieldRSTRcvd:         &q.RSTRcvd,
		fieldName:            &q.Name,
		fieldQTH:             &q.QTH,
		fieldGridsquare:      &q.Gridsquare,
		fieldMyGridsquare:    &q.MyGridsquare,
		fieldCountry:         &q.Country,
		fieldCont:            &q.Cont,
		fieldState:           &q.State,
		fieldCnty:            &q.Cnty,
		fieldComment:         &q.Comment,
	}
}

// QSOFromRecord converts an ADIF record to a QSO.
//
// Values are trimmed, and fields whose value is empty are treated as
// absent. CALL, QSO_DATE and TIME_ON are required. QSO_DATE_OFF and TIME_OFF
// give EndUTC; a TIME_OFF without QSO_DATE_OFF falls on the start date, or
// the next day when it is earlier than TIME_ON, and a QSO_DATE_OFF without
// TIME_OFF is ignored. FREQ and FREQ_RX are read exactly as decimal MHz and
// rounded to the nearest Hz. The QSL_*, LOTW_* and EQSL_* fields become
// Confirmations, APP_JSTLOGGER_UUID becomes UUID, and every other field goes
// into Fields. Errors wrap ErrInvalidRecord.
//
// The QSO is not normalized; the store does that when it is written.
func QSOFromRecord(r adif.Record) (QSO, error) {
	var q QSO
	text := textFields(&q)
	times := make(map[string]string, 4) // QSO_DATE, TIME_ON, QSO_DATE_OFF, TIME_OFF
	confs := make(map[string]string)

	for _, f := range r {
		name := strings.ToUpper(strings.TrimSpace(f.Name))
		v := strings.TrimSpace(f.Value)
		if v == "" {
			continue
		}
		if p, ok := text[name]; ok {
			*p = v
			continue
		}
		if isConfField(name) {
			confs[name] = v
			continue
		}

		var err error
		switch name {
		case fieldQSODate, fieldTimeOn, fieldQSODateOff, fieldTimeOff:
			times[name] = v
		case fieldFreq:
			q.FreqHz, err = nullFreq(v)
		case fieldFreqRx:
			q.FreqRxHz, err = nullFreq(v)
		case fieldTxPwr:
			q.TxPwr, err = nullPower(v)
		case fieldDistance:
			q.DistanceKm, err = nullFloat(v)
		case fieldDXCC:
			q.DXCC, err = nullInt(v)
		case fieldCQZ:
			q.CQZ, err = nullInt(v)
		case fieldITUZ:
			q.ITUZ, err = nullInt(v)
		case uuidField:
			q.UUID = v
		default:
			if q.Fields == nil {
				q.Fields = make(map[string]string)
			}
			q.Fields[name] = v
		}
		if err != nil {
			return QSO{}, invalidValue(name, v, err)
		}
	}

	if q.Call == "" {
		return QSO{}, missingField(fieldCall)
	}
	if err := setTimes(&q, times); err != nil {
		return QSO{}, err
	}
	var err error
	if q.Confirmations, err = confirmationsFrom(confs); err != nil {
		return QSO{}, err
	}
	return q, nil
}

// setTimes sets q.StartUTC and q.EndUTC from the QSO_DATE, TIME_ON,
// QSO_DATE_OFF and TIME_OFF values in times.
func setTimes(q *QSO, times map[string]string) error {
	for _, name := range []string{fieldQSODate, fieldTimeOn} {
		if times[name] == "" {
			return missingField(name)
		}
	}
	date, err := parseDate(fieldQSODate, times[fieldQSODate])
	if err != nil {
		return err
	}
	on, err := parseClock(fieldTimeOn, times[fieldTimeOn])
	if err != nil {
		return err
	}
	q.StartUTC = date.Add(on)

	offText, ok := times[fieldTimeOff]
	if !ok {
		return nil
	}
	off, err := parseClock(fieldTimeOff, offText)
	if err != nil {
		return err
	}
	endDate := date
	if dateOff, ok := times[fieldQSODateOff]; ok {
		if endDate, err = parseDate(fieldQSODateOff, dateOff); err != nil {
			return err
		}
	} else if off < on {
		endDate = date.AddDate(0, 0, 1)
	}
	q.EndUTC = sql.Null[time.Time]{V: endDate.Add(off), Valid: true}
	return nil
}

// isConfField reports whether name is one of the confirmation fields.
func isConfField(name string) bool {
	return slices.ContainsFunc(confSpecs, func(s confSpec) bool {
		return name == s.sent || name == s.rcvd || name == s.sentDate || name == s.rcvdDate
	})
}

// confirmationsFrom builds a Confirmation for each service in confSpecs with
// at least one value in vals, which is keyed by ADIF field name.
func confirmationsFrom(vals map[string]string) ([]Confirmation, error) {
	var out []Confirmation
	for _, s := range confSpecs {
		sentDate, sdOK := vals[s.sentDate]
		rcvdDate, rdOK := vals[s.rcvdDate]
		c := Confirmation{Service: s.service, Sent: vals[s.sent], Rcvd: vals[s.rcvd]}
		if c.Sent == "" && c.Rcvd == "" && !sdOK && !rdOK {
			continue
		}
		var err error
		if c.SentDate, err = nullDate(s.sentDate, sentDate, sdOK); err != nil {
			return nil, err
		}
		if c.RcvdDate, err = nullDate(s.rcvdDate, rcvdDate, rdOK); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, nil
}

// RecordFromQSO converts q to an ADIF record.
//
// Promoted fields come first in a fixed order, then the card, LoTW and eQSL
// confirmations, then Fields sorted by name, then APP_JSTLOGGER_UUID. Times
// are converted to UTC and written as HHMMSS; QSO_DATE_OFF is written
// whenever there is an end time. Empty values are never written. ID,
// ITURegion, Tags, CreatedAt, UpdatedAt and confirmation services other than
// those three are not exported, nor are Fields entries that name a promoted
// field.
func RecordFromQSO(q QSO) adif.Record {
	var r adif.Record
	add := func(name, v string) {
		if v != "" {
			r = append(r, adif.Field{Name: name, Value: v})
		}
	}

	add(fieldCall, q.Call)
	if !q.StartUTC.IsZero() {
		start := q.StartUTC.UTC()
		add(fieldQSODate, start.Format(adifDate))
		add(fieldTimeOn, start.Format(adifTime))
	}
	if q.EndUTC.Valid {
		end := q.EndUTC.V.UTC()
		add(fieldQSODateOff, end.Format(adifDate))
		add(fieldTimeOff, end.Format(adifTime))
	}
	add(fieldBand, q.Band)
	add(fieldFreq, formatNull(q.FreqHz, FormatFreqMHz))
	add(fieldFreqRx, formatNull(q.FreqRxHz, FormatFreqMHz))
	add(fieldMode, q.Mode)
	add(fieldSubmode, q.Submode)
	add(fieldRSTSent, q.RSTSent)
	add(fieldRSTRcvd, q.RSTRcvd)
	add(fieldTxPwr, formatNull(q.TxPwr, formatFloat))
	add(fieldStationCallsign, q.StationCallsign)
	add(fieldOperator, q.Operator)
	add(fieldName, q.Name)
	add(fieldQTH, q.QTH)
	add(fieldGridsquare, q.Gridsquare)
	add(fieldMyGridsquare, q.MyGridsquare)
	add(fieldDXCC, formatNull(q.DXCC, strconv.Itoa))
	add(fieldCountry, q.Country)
	add(fieldCont, q.Cont)
	add(fieldCQZ, formatNull(q.CQZ, strconv.Itoa))
	add(fieldITUZ, formatNull(q.ITUZ, strconv.Itoa))
	add(fieldState, q.State)
	add(fieldCnty, q.Cnty)
	add(fieldDistance, formatNull(q.DistanceKm, formatFloat))
	add(fieldComment, q.Comment)

	for _, s := range confSpecs {
		i := slices.IndexFunc(q.Confirmations, func(c Confirmation) bool { return c.Service == s.service })
		if i < 0 {
			continue
		}
		c := q.Confirmations[i]
		add(s.sent, c.Sent)
		add(s.rcvd, c.Rcvd)
		add(s.sentDate, formatNull(c.SentDate, formatDate))
		add(s.rcvdDate, formatNull(c.RcvdDate, formatDate))
	}

	for _, name := range slices.Sorted(maps.Keys(q.Fields)) {
		if slices.Contains(promotedFields, strings.ToUpper(name)) {
			continue
		}
		add(strings.ToUpper(name), q.Fields[name])
	}

	add(uuidField, q.UUID)
	return r
}

// missingField returns an error for a required field that is absent.
func missingField(name string) error {
	return fmt.Errorf("%w: field %s is required", ErrInvalidRecord, name)
}

// invalidValue returns an error for a field whose value cannot be parsed,
// wrapping cause when there is one.
func invalidValue(name, v string, cause error) error {
	return &FieldError{Field: name, Value: v, Err: cause}
}

// FieldError is returned by QSOFromRecord when a field's value cannot be
// parsed. It matches ErrInvalidRecord and, when set, Err under errors.Is.
type FieldError struct {
	// Field is the upper-case ADIF field name.
	Field string
	// Value is the value that could not be parsed.
	Value string
	// Err is the parse error, or nil.
	Err error
}

func (e *FieldError) Error() string {
	msg := fmt.Sprintf("%v: field %s: invalid value %q", ErrInvalidRecord, e.Field, e.Value)
	if e.Err != nil {
		msg += ": " + e.Err.Error()
	}
	return msg
}

// Unwrap returns ErrInvalidRecord and, when set, the parse error.
func (e *FieldError) Unwrap() []error {
	if e.Err == nil {
		return []error{ErrInvalidRecord}
	}
	return []error{ErrInvalidRecord, e.Err}
}

// parseDate parses an ADIF date (YYYYMMDD) as midnight UTC.
func parseDate(name, v string) (time.Time, error) {
	if len(v) != len(adifDate) || !allDigits(v) {
		return time.Time{}, invalidValue(name, v, nil)
	}
	t, err := time.Parse(adifDate, v)
	if err != nil {
		return time.Time{}, invalidValue(name, v, err)
	}
	return t, nil
}

// nullDate parses an optional ADIF date; ok reports whether it is present.
func nullDate(name, v string, ok bool) (sql.Null[time.Time], error) {
	if !ok {
		return sql.Null[time.Time]{}, nil
	}
	t, err := parseDate(name, v)
	if err != nil {
		return sql.Null[time.Time]{}, err
	}
	return sql.Null[time.Time]{V: t, Valid: true}, nil
}

// parseClock parses an ADIF time (HHMM or HHMMSS) as the time since
// midnight.
func parseClock(name, v string) (time.Duration, error) {
	layout := adifTime
	if len(v) == len(adifShortTime) {
		layout = adifShortTime
	}
	if len(v) != len(layout) || !allDigits(v) {
		return 0, invalidValue(name, v, nil)
	}
	t, err := time.Parse(layout, v)
	if err != nil {
		return 0, invalidValue(name, v, err)
	}
	h, m, s := t.Clock()
	return time.Duration(h)*time.Hour + time.Duration(m)*time.Minute + time.Duration(s)*time.Second, nil
}

// maxWholeMHz is the largest whole number of MHz whose value in Hz, plus a
// rounded fraction, still fits in an int64.
const maxWholeMHz = math.MaxInt64/1_000_000 - 1

// parseFreqHz converts a decimal MHz value to Hz without going through
// floating point. Digits beyond the sixth decimal place round half up to
// the nearest Hz. Signs, exponents and anything but digits and one '.' are
// rejected.
func parseFreqHz(v string) (int64, error) {
	v = strings.TrimSpace(v)
	whole, frac, _ := strings.Cut(v, ".")
	if whole == "" && frac == "" || !allDigits(whole) || !allDigits(frac) {
		return 0, fmt.Errorf("invalid frequency %q", v)
	}
	var mhz int64
	if whole != "" {
		var err error
		if mhz, err = strconv.ParseInt(whole, 10, 64); err != nil || mhz > maxWholeMHz {
			return 0, fmt.Errorf("invalid frequency %q: out of range", v)
		}
	}
	roundUp := len(frac) > 6 && frac[6] >= '5'
	frac = (frac + "000000")[:6]
	hz, err := strconv.ParseInt(frac, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid frequency %q: %w", v, err)
	}
	hz += mhz * 1_000_000
	if roundUp {
		hz++
	}
	return hz, nil
}

// FormatFreqMHz formats hz as decimal MHz with trailing zeros trimmed, e.g.
// 14075219 as "14.075219" and 7000000 as "7".
func FormatFreqMHz(hz int64) string {
	whole := strconv.FormatInt(hz/1_000_000, 10)
	frac := strings.TrimRight(fmt.Sprintf("%06d", hz%1_000_000), "0")
	if frac == "" {
		return whole
	}
	return whole + "." + frac
}

// allDigits reports whether s holds only ASCII digits; "" is all digits.
func allDigits(s string) bool {
	return !strings.ContainsFunc(s, func(r rune) bool { return r < '0' || r > '9' })
}

// nullFreq parses an ADIF frequency in MHz as Hz.
func nullFreq(v string) (sql.Null[int64], error) {
	hz, err := parseFreqHz(v)
	if err != nil {
		return sql.Null[int64]{}, err
	}
	return sql.Null[int64]{V: hz, Valid: true}, nil
}

// nullFloat parses a finite decimal number.
func nullFloat(v string) (sql.Null[float64], error) {
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return sql.Null[float64]{}, fmt.Errorf("parse number: %w", err)
	}
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return sql.Null[float64]{}, fmt.Errorf("parse number %q: not finite", v)
	}
	return sql.Null[float64]{V: f, Valid: true}, nil
}

// nullPower parses a TX_PWR value in watts. ADIF wants a bare number, but
// WSJT-X and other loggers pass through what the operator typed, such as
// "10w" or "1.5 kW", so a trailing W or kW unit, in any case, is accepted.
func nullPower(v string) (sql.Null[float64], error) {
	num, scale := v, 1.0
	lower := strings.ToLower(v)
	switch {
	case strings.HasSuffix(lower, "kw"):
		num, scale = v[:len(v)-2], 1000
	case strings.HasSuffix(lower, "w"):
		num = v[:len(v)-1]
	}
	w, err := nullFloat(strings.TrimSpace(num))
	if err != nil {
		return w, err
	}
	w.V *= scale
	return w, nil
}

// nullInt parses a decimal integer.
func nullInt(v string) (sql.Null[int], error) {
	n, err := strconv.Atoi(v)
	if err != nil {
		return sql.Null[int]{}, fmt.Errorf("parse integer: %w", err)
	}
	return sql.Null[int]{V: n, Valid: true}, nil
}

// formatNull formats a valid value with format, and returns "" for NULL.
func formatNull[T any](n sql.Null[T], format func(T) string) string {
	if !n.Valid {
		return ""
	}
	return format(n.V)
}

// formatFloat formats f in the shortest decimal form, e.g. "10" or "7.5".
func formatFloat(f float64) string {
	return strconv.FormatFloat(f, 'f', -1, 64)
}

// formatDate formats t's UTC date as an ADIF date.
func formatDate(t time.Time) string {
	return t.UTC().Format(adifDate)
}
