package logging

import (
	"github.com/rs/zerolog"
	"github.com/h423l-dev/boxer/public/observability/eh"
)

func SetupZeroLog() {
	zerolog.ErrorMarshalFunc = eh.MarshalError
}
