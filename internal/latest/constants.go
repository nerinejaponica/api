package latest

// LIMITS OF THE LATEST ENDPOINT, THERE IS NO CURSOR SO THE LIMIT IS THE WHOLE LIST
const (
	defaultLimit = 12
	maxLimit     = 50
)

// TYPES OF CONTENT IN THE LIST, typeAll IS ONLY A FILTER VALUE AND NEVER AN ITEM TYPE
const (
	typeAll        = "all"
	typeSong       = "song"
	typeLiterature = "literature"
	typePost       = "post"
)
