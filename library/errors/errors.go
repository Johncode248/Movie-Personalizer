package errors

type Error int

const (
	NotFound Error = iota + 1
	Conflict
	Unauthorized
	InvalidCredentials
	TokenReused
	InvalidInput
)

func (e Error) String() string {
	switch e {
	case NotFound:
		return "not found"
	case Conflict:
		return "already exists"
	case Unauthorized:
		return "unauthorized"
	case InvalidCredentials:
		return "invalid credentials"
	case TokenReused:
		return "refresh token reuse detected"
	case InvalidInput:
		return "invalid input"
	}
	return "unknown error"
}

func (e Error) Error() string {
	return e.String()
}
