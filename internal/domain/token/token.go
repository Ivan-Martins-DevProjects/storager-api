package token

type Token interface {
	generateClaims() jwtClaims
	GenerateToken(secret []byte) error
	GetValue() string
	GetUserID() string // Test Function
	GetOrganizationID() string
}
