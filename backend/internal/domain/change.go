package domain

// ChangeOp is the operation a commit applies to one key.
type ChangeOp string

const (
	OpSet    ChangeOp = "set"
	OpDelete ChangeOp = "delete"
)

// ClientKind distinguishes browser sessions (cookie) from CLI sessions (bearer token).
type ClientKind string

const (
	ClientWeb ClientKind = "web"
	ClientCLI ClientKind = "cli"
)
