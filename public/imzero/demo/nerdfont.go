//go:build !bootstrap

package demo

import (
	"github.com/h423l-dev/boxer/public/imzero/application"
	"github.com/h423l-dev/boxer/public/imzero/nerdfont/widget"
)

func MakeNerdfontDemo(app *application.Application) func() {
	return widget.MakeIconPickRender(app.IconFont)
}
