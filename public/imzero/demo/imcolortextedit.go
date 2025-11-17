//go:build !bootstrap

package demo

import "github.com/h423l-dev/boxer/public/imzero/imcolortextedit/demo"

func MakeRenderImColorTextDemo() func() {
	return demo.MakeColorTextEditDemo()
}
