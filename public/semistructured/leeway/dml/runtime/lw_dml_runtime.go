package runtime

import (
	"github.com/h423l-dev/boxer/public/observability/eh"
)

var ErrInvalidStateTransition = eh.Errorf("invalid state transition")
