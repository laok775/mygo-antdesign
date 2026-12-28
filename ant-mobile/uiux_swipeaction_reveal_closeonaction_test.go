package antmobile

import (
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileSwipeActionRevealAndCloseOnAction(t *testing.T) {
	taps, closes, contentClicks := 0, 0, 0
	var reveals []bool
	tt := ui.NewTester(func() {
		Apply(Light())
		SwipeAction(func() {
			ui.Row().Style(s.Height(60), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.End), s.PaddingEnd(12)).Children(func() {
				Button("内容按钮", ButtonOnClick(func() { contentClicks++ }))
			})
		}, SwipeActionRight(SwipeActionAction{Text: "右动作", OnTap: func() { taps++ }}),
			SwipeActionLeft(SwipeActionAction{Text: "左动作", OnTap: func() { taps++ }}),
			SwipeActionCloseOnAction(false),
			SwipeActionOnClose(func() { closes++ }),
			SwipeActionOnActionsReveal(func(left bool) { reveals = append(reveals, left) }))
	}, 390, 120)
	defer tt.Close()
	tt.Frame()
	swipeLeft := func() {
		tt.FingerDown(ui.Point{X: 320, Y: 30})
		tt.FingerMove(ui.Point{X: 250, Y: 30})
		tt.FingerMove(ui.Point{X: 180, Y: 30})
		tt.FingerUp(ui.Point{X: 180, Y: 30})
		tt.Advance(600 * time.Millisecond)
		tt.Frame()
	}
	swipeRight := func() {
		tt.FingerDown(ui.Point{X: 70, Y: 30})
		tt.FingerMove(ui.Point{X: 150, Y: 30})
		tt.FingerMove(ui.Point{X: 330, Y: 30})
		tt.FingerUp(ui.Point{X: 330, Y: 30})
		tt.Advance(600 * time.Millisecond)
		tt.Frame()
	}

	tt.FingerDown(ui.Point{X: 120, Y: 30})
	tt.FingerMove(ui.Point{X: 60, Y: 30})
	tt.FingerCancel()
	tt.Advance(400 * time.Millisecond)
	if len(reveals) != 0 {
		t.Fatalf("取消手势不应触发 reveal: %v", reveals)
	}
	swipeLeft()
	if !slices.Equal(reveals, []bool{false}) {
		t.Fatalf("左滑露出右侧动作应 reveal(left=false): %v", reveals)
	}
	if err := tt.Click("右动作"); err != nil {
		t.Fatalf("左滑后右动作应可点: %v", err)
	}
	if err := tt.Click("右动作"); err != nil {
		t.Fatalf("CloseOnAction(false) 应保持展开、可再次点击: %v", err)
	}
	tt.Frame()
	if taps != 2 || closes != 0 {
		t.Fatalf("false 下动作点击只 OnTap 不 OnClose: taps=%d closes=%d", taps, closes)
	}
	tt.ClickAt(ui.Point{X: 195, Y: 100})
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	if closes != 1 {
		t.Fatalf("false 只影响动作点击，点行外仍应收起: closes=%d", closes)
	}
	swipeRight()
	if !slices.Equal(reveals, []bool{false, true}) {
		t.Fatalf("右滑露出左侧动作应 reveal(left=true): %v", reveals)
	}
	if err := tt.Click("左动作"); err != nil {
		t.Fatalf("右滑后左动作应可点: %v", err)
	}
	tt.Frame()
	if taps != 3 || closes != 1 {
		t.Fatalf("false 下左动作同样只 OnTap: taps=%d closes=%d", taps, closes)
	}
	swipeLeft()
	if !slices.Equal(reveals, []bool{false, true, false}) {
		t.Fatalf("再次左滑应再报 reveal(false): %v", reveals)
	}
	if contentClicks != 0 {
		t.Fatalf("这些手势/动作点击不应误触内容按钮: %d", contentClicks)
	}

	// 默认/显式 true：动作点击先收起并触发 OnClose；动作不再可点。
	defTaps, defCloses, defReveals := 0, 0, 0
	def := ui.NewTester(func() {
		Apply(Light())
		SwipeAction(func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(60)).Children(func() { ui.Text("默认内容") })
		}, SwipeActionRight(SwipeActionAction{Text: "默认删", OnTap: func() { defTaps++ }}),
			SwipeActionOnClose(func() { defCloses++ }),
			SwipeActionOnActionsReveal(func(bool) { defReveals++ }))
	}, 390, 120)
	defer def.Close()
	def.Frame()
	def.FingerDown(ui.Point{X: 120, Y: 30})
	def.FingerMove(ui.Point{X: 60, Y: 30})
	def.FingerCancel()
	def.Advance(400 * time.Millisecond)
	if defReveals != 0 {
		t.Fatalf("默认取消手势不应 reveal: %d", defReveals)
	}
	def.FingerDown(ui.Point{X: 320, Y: 30})
	def.FingerMove(ui.Point{X: 250, Y: 30})
	def.FingerMove(ui.Point{X: 180, Y: 30})
	def.FingerUp(ui.Point{X: 180, Y: 30})
	def.Advance(600 * time.Millisecond)
	def.Frame()
	if defReveals != 1 {
		t.Fatalf("默认左滑 reveal 应一次: %d", defReveals)
	}
	if err := def.Click("默认删"); err != nil {
		t.Fatalf("默认动作应可点: %v", err)
	}
	def.Advance(400 * time.Millisecond)
	def.Frame()
	if defTaps != 1 || defCloses != 1 {
		t.Fatalf("默认 closeOnAction=true 应 OnTap 一次并收起一次: taps=%d closes=%d", defTaps, defCloses)
	}
	if err := def.Click("默认删"); err == nil {
		t.Fatal("默认点击动作后应收起，动作不应仍可点")
	}
}
