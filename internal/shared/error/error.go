package custom_error

type DomainError struct {
	Message string
	Status  int
}

func NewBadRequestError(e error) *DomainError {
	return &DomainError{
		Message: e.Error(),
		Status:  400,
	}
}

func NewNotFoundError(e error) *DomainError {
	return &DomainError{
		Message: e.Error(),
		Status:  404,
	}
}

func NewInternalServerError(e error) *DomainError {
	return &DomainError{
		Message: e.Error(),
		Status:  500,
	}
}
