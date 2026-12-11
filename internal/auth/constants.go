package auth

const (
	// bcrypt ONLY READS THE FIRST 72 BYTES, SO LONGER PASSWORDS ARE REFUSED INSTEAD OF SILENTLY CUT
	MaxPasswordBytes  = 72
	MinPasswordLength = 12
	bcryptCost        = 12
)
