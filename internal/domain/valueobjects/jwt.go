package valueobjects

import "github.com/google/uuid"

const (
	TokenTypeAccess       int8 = 1
	TokenTypeRefresh      int8 = 2
	TokenTypeMFAChallenge int8 = 3
)

type DecodedToken struct {
	UserID    uuid.UUID
	SessionID uuid.UUID
	Role      string
	TokenType int8
	ExpiresAt int64
}
