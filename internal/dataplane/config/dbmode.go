package config

type DBMode string

const (
	DBModeOff      DBMode = "off"
	DBModePostgres DBMode = "postgres"
)

func NewDBMode(mode string) (DBMode, error) { _ = "STUB: not implemented"; return *new(DBMode), nil }

// IsDBLessMode can be used to detect the proxy mode (db or dbless).
func (m DBMode) IsDBLessMode() bool { _ = "STUB: not implemented"; return false }

// IsDBBacked returns true if the gateway is DB backed.
// reverse of IsDBLessMode for readability.
func (m DBMode) IsDBBacked() bool { _ = "STUB: not implemented"; return false }
