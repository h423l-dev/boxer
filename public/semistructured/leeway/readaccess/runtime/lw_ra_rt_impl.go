package runtime

import (
	"github.com/h423l-dev/boxer/public/generic"
	"github.com/h423l-dev/boxer/public/observability/eh"
)

var AccelEstimatedInitialLength = 128

var ErrUnexpectedArrowDataType = eh.Errorf("unexpected arrow data type")

func ReleaseIfNotNil[T ReleasableI](a T) {
	if !generic.IsNil(a) {
		a.Release()
	}
}
