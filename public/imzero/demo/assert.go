//go:build !bootstrap

package demo

import "github.com/h423l-dev/boxer/public/imzero/imgui"

func RenderAssertDemo() {
	if imgui.Button("trigger assertion in ImGui::EndFrame(...)") {
		imgui.End()
	}
	if imgui.Button("trigger immediate assertion") {
		imgui.PopStyleColor()
	}
}
