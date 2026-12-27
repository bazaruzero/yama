package dynamic

// Status codes returned alongside a successful group snapshot.
const (
	StatusOK                     = "ok"
	StatusPartialPrivileges      = "partial_privileges"
	StatusEmpty                  = "empty"
	StatusChecksumsDisabled      = "checksums_disabled"
	StatusInsufficientPrivileges = "insufficient_privileges"
	StatusUnavailable            = "unavailable"
)

// Runtime status codes describe a decision or failed poll without a snapshot.
const (
	StatusUnsupportedVersion = "unsupported_version"
	StatusUnknownVersion     = "unknown_version"
	StatusExcludedRole       = "excluded_role"
	StatusUnknownRole        = "unknown_role"
	StatusMissingExtension   = "missing_extension"
	StatusPollFailed         = "poll_failed"
)

// MatchesSnapshot checks the evidence supplied by the SQL row. Runtime
// failures and job selection decisions cannot be declared by a query.
func MatchesSnapshot(status string, members int) bool {
	switch status {
	case StatusOK, StatusPartialPrivileges:
		return members > 0
	case StatusEmpty, StatusChecksumsDisabled, StatusInsufficientPrivileges, StatusUnavailable:
		return members == 0
	default:
		return false
	}
}
