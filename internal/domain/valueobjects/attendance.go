package valueobjects

const (
	StatusPresent = "present"
	StatusLate    = "late"
	StatusAbsent  = "absent"
	StatusExcused = "excused"
)

const (
	ChannelQR       = "qr"
	ChannelCode     = "code"
	ChannelOverride = "override"
)

const (
	ExcuseCategoryMedical  = "medical"
	ExcuseCategoryAcademic = "academic"
	ExcuseCategoryPersonal = "personal"
	ExcuseCategoryOther    = "other"
)

const (
	ExcuseStatusPending  = "pending"
	ExcuseStatusApproved = "approved"
	ExcuseStatusRejected = "rejected"
)

func IsValidAttendanceStatus(status string) bool {
	switch status {
	case StatusPresent, StatusLate, StatusAbsent, StatusExcused:
		return true
	default:
		return false
	}
}

func IsValidAttendanceChannel(channel string) bool {
	switch channel {
	case ChannelQR, ChannelCode, ChannelOverride:
		return true
	default:
		return false
	}
}

func IsValidExcuseDecision(decision string) bool {
	return decision == ExcuseStatusApproved || decision == ExcuseStatusRejected
}
