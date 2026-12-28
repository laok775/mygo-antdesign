package antmobile

import (
	"bytes"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestUIUXMobilePopoverOnVisibleChange(t *testing.T) {
	open := ui.NewSignal(false)
	var seen []bool
	var events []string
	closed := 0
	tt := ui.NewTester(func() {
		Apply(Light())
		ui.Column().Style().Children(func() {
			btn := Button("更多", ButtonOnClick(func() { open.Set(!open.Peek()) }))
			Popover(btn, open,
				PopoverContent(func() { ui.Text("气泡内容") }),
				PopoverPlacementOf(PopoverBottom),
				PopoverOnClose(func() {
					closed++
					events = append(events, "close")
				}),
				PopoverOnVisibleChange(func(visible bool) {
					seen = append(seen, visible)
					if visible {
						events = append(events, "visible:true")
					} else {
						events = append(events, "visible:false")
					}
				}),
			)
			ui.Text("外部区域")
		})
	}, 390, 300)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	if len(seen) != 0 || closed != 0 || tt.HasText("气泡内容") {
		t.Fatalf("初始关闭不应回调/显示: seen=%v closed=%d texts=%q", seen, closed, tt.Texts())
	}
	if err := tt.Click("更多"); err != nil {
		t.Fatalf("点击更多失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if !open.Get() || !slices.Equal(seen, []bool{true}) || !slices.Equal(events, []string{"visible:true"}) || !tt.HasText("气泡内容") {
		t.Fatalf("锚点打开应回调 true 并显示气泡: open=%v seen=%v events=%v texts=%q", open.Get(), seen, events, tt.Texts())
	}
	if err := tt.Click("更多"); err != nil {
		t.Fatalf("再次点击更多失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if open.Get() || !slices.Equal(seen, []bool{true, false}) || closed != 0 || !slices.Equal(events, []string{"visible:true", "visible:false"}) {
		t.Fatalf("锚点关闭应回调 false，不应走 OnClose: open=%v seen=%v closed=%d events=%v", open.Get(), seen, closed, events)
	}
	if err := tt.Click("更多"); err != nil {
		t.Fatalf("第三次点击更多失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if !open.Get() || !slices.Equal(seen, []bool{true, false, true}) {
		t.Fatalf("再次打开应回调 true: open=%v seen=%v", open.Get(), seen)
	}
	if err := tt.Click("外部区域"); err != nil {
		t.Fatalf("点击外部区域失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if open.Get() || closed != 1 || !slices.Equal(seen, []bool{true, false, true, false}) ||
		!slices.Equal(events, []string{"visible:true", "visible:false", "visible:true", "close", "visible:false"}) {
		t.Fatalf("外部点击应先 OnClose 再回调 false: open=%v seen=%v closed=%d events=%v", open.Get(), seen, closed, events)
	}
	beforeLen := len(seen)
	open.Set(true)
	tt.Frame()
	tt.Frame()
	if !open.Get() || len(seen) != beforeLen+1 || !seen[len(seen)-1] || closed != 1 {
		t.Fatalf("外部 Set true 应回调 true 且不触发 OnClose: open=%v seen=%v closed=%d", open.Get(), seen, closed)
	}
	open.Set(false)
	tt.Frame()
	tt.Frame()
	if len(seen) != beforeLen+2 || seen[len(seen)-1] || closed != 1 {
		t.Fatalf("外部 Set false 应回调 false 且不触发 OnClose: seen=%v closed=%d", seen, closed)
	}
	sameLen := len(seen)
	open.Set(false)
	tt.Frame()
	tt.Frame()
	if len(seen) != sameLen {
		t.Fatalf("同值 Set false 不应重复回调: %v", seen)
	}

	open2 := ui.NewSignal(true)
	var got2 []bool
	closed2 := 0
	tt2 := ui.NewTester(func() {
		Apply(Light())
		ui.Column().Style().Children(func() {
			btn := Button("锚点")
			Popover(btn, open2,
				PopoverContent(func() { ui.Text("初始气泡") }),
				PopoverOnClose(func() { closed2++ }),
				PopoverOnVisibleChange(func(visible bool) { got2 = append(got2, visible) }),
			)
			ui.Text("外部二")
		})
	}, 390, 300)
	defer tt2.Close()
	tt2.Frame()
	tt2.Frame()
	if len(got2) != 0 || closed2 != 0 || !tt2.HasText("初始气泡") {
		t.Fatalf("初始 open=true 不应回调: got=%v closed=%d texts=%q", got2, closed2, tt2.Texts())
	}
	tt2.Key(0, ui.KeyEscape)
	tt2.Frame()
	tt2.Frame()
	if open2.Get() || closed2 != 1 || !slices.Equal(got2, []bool{false}) {
		t.Fatalf("初始打开后 Esc 应关闭并回调 false: open=%v closed=%d got=%v", open2.Get(), closed2, got2)
	}
	open2.Set(true)
	tt2.Frame()
	tt2.Frame()
	if !slices.Equal(got2, []bool{false, true}) {
		t.Fatalf("Esc 后外部重开应回调 true: %v", got2)
	}

	plainOpen := ui.NewSignal(false)
	plain := ui.NewTester(func() {
		Apply(Light())
		btn := Button("更多", ButtonOnClick(func() { plainOpen.Set(!plainOpen.Peek()) }))
		Popover(btn, plainOpen, PopoverContent(func() { ui.Text("气泡内容") }), PopoverPlacementOf(PopoverBottom))
		ui.Text("外部区域")
	}, 390, 300)
	defer plain.Close()
	nilOpen := ui.NewSignal(false)
	nilTT := ui.NewTester(func() {
		Apply(Light())
		btn := Button("更多", ButtonOnClick(func() { nilOpen.Set(!nilOpen.Peek()) }))
		Popover(btn, nilOpen, PopoverContent(func() { ui.Text("气泡内容") }), PopoverPlacementOf(PopoverBottom),
			PopoverOnVisibleChange(nil))
		ui.Text("外部区域")
	}, 390, 300)
	defer nilTT.Close()
	plain.Frame()
	nilTT.Frame()
	plain.Frame()
	nilTT.Frame()
	if !bytes.Equal(plain.Image().Pix, nilTT.Image().Pix) {
		t.Fatal("PopoverOnVisibleChange(nil) 应与未传整图一致")
	}
	if err := nilTT.Click("更多"); err != nil {
		t.Fatalf("nil 回调点击更多失败: %v", err)
	}
	nilTT.Frame()
	nilTT.Frame()
	if !nilOpen.Get() || !nilTT.HasText("气泡内容") {
		t.Fatalf("nil 回调不应阻断默认打开: open=%v texts=%q", nilOpen.Get(), nilTT.Texts())
	}
	if err := nilTT.Click("外部区域"); err != nil {
		t.Fatalf("nil 回点击外部区域失败: %v", err)
	}
	nilTT.Frame()
	nilTT.Frame()
	if nilOpen.Get() || nilTT.HasText("气泡内容") {
		t.Fatalf("nil 回调不应阻断默认外部关闭: open=%v texts=%q", nilOpen.Get(), nilTT.Texts())
	}
}
