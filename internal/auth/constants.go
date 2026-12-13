package auth

const (
	// bcrypt ONLY READS THE FIRST 72 BYTES, SO LONGER PASSWORDS ARE REFUSED INSTEAD OF SILENTLY CUT
	MaxPasswordBytes  = 72
	MinPasswordLength = 12
	bcryptCost        = 12
)

const (
	// NAME OF THE COOKIE THAT CARRIES THE LOGIN TOKEN
	CookieName = "nj_session"
	// ONLY THIS SIGNING METHOD IS ACCEPTED, SO A TOKEN WITH alg "none" OR ANOTHER METHOD IS REFUSED
	signingMethod = "HS256"
)
