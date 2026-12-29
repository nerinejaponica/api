package auth

import "time"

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
	// A LOGIN FAILS WHEN THE EMAIL HAS MaxLoginFailures FAILED TRIES INSIDE LoginWindow
	MaxLoginFailures = 5
	LoginWindow      = 15 * time.Minute
	MaxEmailLength   = 254
)

const (
	ResetTokenTTL = 30 * time.Minute
	// ONE EMAIL PER ADMIN IN THIS TIME, SO NOBODY CAN FLOOD AN INBOX
	ResetCooldown       = time.Minute
	resetTokenBytes     = 32
	maxResetTokenLength = 256
)
