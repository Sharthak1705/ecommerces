package observability

import (
	"net/http"

	"github.com/sharthak1705/go-ecommerce/backend/internal/https"
	"github.com/sirupsen/logrus"
)

func HTTPWrap(h http.HandlerFunc, logger logrus.FieldLogger) http.HandlerFunc {
	return LoggerMiddleware(https.WrapPanic(h), logger)
}
