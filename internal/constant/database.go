package constant

// POSTGRES ERROR CODES THE API TURNS INTO A KNOWN ANSWER
const (
	PgUniqueViolation     = "23505"
	PgForeignKeyViolation = "23503"
	PgRestrictViolation   = "23001"
)
