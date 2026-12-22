package chat

import (
    "errors"
    "github.com/hafidluqman50/keplerai-backend/src/service/apperr"
    "github.com/hafidluqman50/keplerai-backend/src/service/external"
    "net/http"
)

func providerError(err error) error {
    var upstream *external.UpstreamError
    if errors.As(err, &upstream) {
        return &apperr.AppError{Message: upstream.Error(), StatusCode: http.StatusBadGateway, Cause: err}
    }

    if errors.Is(err, external.ErrBlockedAddress) {
        return &apperr.AppError{Message: external.ErrBlockedAddress.Error(), StatusCode: http.StatusBadGateway, Cause: err}
    }

    return err
}
