package apperr

type AppError struct {
    Message string
    StatusCode int
    Cause error
}

func (appError *AppError) Error() string {
    if appError.Cause != nil {
        return appError.Message + ": " + appError.Cause.Error()
    }

    return appError.Message
}

func (appError *AppError) Unwrap() error {
    return appError.Cause
}
