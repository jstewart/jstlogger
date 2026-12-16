package logbook

// The ADIF names of promotedFields, the fields stored in QSO fields or
// Confirmations.
const (
	// The start and end of a QSO, in UTC.
	fieldQSODate    = "QSO_DATE"
	fieldTimeOn     = "TIME_ON"
	fieldQSODateOff = "QSO_DATE_OFF"
	fieldTimeOff    = "TIME_OFF"

	// The other fields stored in a QSO's own fields.
	fieldCall            = "CALL"
	fieldStationCallsign = "STATION_CALLSIGN"
	fieldOperator        = "OPERATOR"
	fieldFreq            = "FREQ"
	fieldFreqRx          = "FREQ_RX"
	fieldBand            = "BAND"
	fieldMode            = "MODE"
	fieldSubmode         = "SUBMODE"
	fieldRSTSent         = "RST_SENT"
	fieldRSTRcvd         = "RST_RCVD"
	fieldTxPwr           = "TX_PWR"
	fieldName            = "NAME"
	fieldQTH             = "QTH"
	fieldGridsquare      = "GRIDSQUARE"
	fieldMyGridsquare    = "MY_GRIDSQUARE"
	fieldDXCC            = "DXCC"
	fieldCountry         = "COUNTRY"
	fieldCont            = "CONT"
	fieldCQZ             = "CQZ"
	fieldITUZ            = "ITUZ"
	fieldDistance        = "DISTANCE"
	fieldState           = "STATE"
	fieldCnty            = "CNTY"
	fieldComment         = "COMMENT"

	// Card confirmations, which a service's own download also uses for that
	// service's confirmations (see downloadMoves).
	fieldQSLSent     = "QSL_SENT"
	fieldQSLRcvd     = "QSL_RCVD"
	fieldQSLSentDate = "QSLSDATE"
	fieldQSLRcvdDate = "QSLRDATE"

	// LoTW confirmations.
	fieldLoTWQSLSent     = "LOTW_QSL_SENT"
	fieldLoTWQSLRcvd     = "LOTW_QSL_RCVD"
	fieldLoTWQSLSentDate = "LOTW_QSLSDATE"
	fieldLoTWQSLRcvdDate = "LOTW_QSLRDATE"

	// eQSL confirmations.
	fieldEQSLQSLSent     = "EQSL_QSL_SENT"
	fieldEQSLQSLRcvd     = "EQSL_QSL_RCVD"
	fieldEQSLQSLSentDate = "EQSL_QSLSDATE"
	fieldEQSLQSLRcvdDate = "EQSL_QSLRDATE"
)
