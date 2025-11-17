//go:build !bootstrap

package demo

import (
	"github.com/h423l-dev/boxer/public/imzero/dto"
	"github.com/h423l-dev/boxer/public/imzero/imgui"
)

func MakeParagraphDemo() func() {
	return func() {
		imgui.PushIsParagraphText(dto.IsParagraphTextAlways)
		imgui.TextUnformatted("this is a paragraph text")
		imgui.PopIsParagraphText()
	}
}
