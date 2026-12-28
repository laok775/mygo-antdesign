package antmobile

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func uiuxClickMaskPoint(tt *ui.Tester) {
	tt.Press(ui.Point{X: 20, Y: 20}, 0)
	tt.ReleaseButton(ui.Point{X: 20, Y: 20}, 0)
	tt.Frame()
}

func TestUIUXMobilePopupOnMaskClick(t *testing.T) {
	t.Run("callback only keeps popup open", func(t *testing.T) {
		open := ui.NewSignal(true)
		var trace []string
		tt := ui.NewTester(func() {
			Apply(Light())
			Popup(open, func() { ui.Text("内容") },
				PopupOnMaskClick(func() { trace = append(trace, "mask") }),
				PopupOnClose(func() { trace = append(trace, "close") }))
		}, 390, 400)
		defer tt.Close()
		tt.Frame()
		uiuxClickMaskPoint(tt)
		if !open.Get() || strings.Join(trace, ",") != "mask" {
			t.Fatalf("仅 onMaskClick 应回调但不关闭: open=%v trace=%v", open.Get(), trace)
		}
	})
	t.Run("callback before close", func(t *testing.T) {
		open := ui.NewSignal(true)
		var trace []string
		tt := ui.NewTester(func() {
			Apply(Light())
			Popup(open, func() { ui.Text("内容") },
				PopupCloseOnMaskClick(true),
				PopupOnMaskClick(func() { trace = append(trace, "mask") }),
				PopupOnClose(func() { trace = append(trace, "close") }))
		}, 390, 400)
		defer tt.Close()
		tt.Frame()
		uiuxClickMaskPoint(tt)
		if open.Get() || strings.Join(trace, ",") != "mask,close" {
			t.Fatalf("开启遮罩关闭应先 mask 后 close: open=%v trace=%v", open.Get(), trace)
		}
	})
	t.Run("close icon does not call mask callback", func(t *testing.T) {
		open := ui.NewSignal(true)
		var trace []string
		tt := ui.NewTester(func() {
			Apply(Light())
			CenterPopup(open, func() { ui.Text("内容") }, PopupShowCloseIcon(true),
				PopupOnMaskClick(func() { trace = append(trace, "mask") }),
				PopupOnClose(func() { trace = append(trace, "close") }))
		}, 390, 400)
		defer tt.Close()
		tt.Frame()
		if err := tt.Click(loc().Close); err != nil {
			t.Fatalf("关闭图标应可点: %v", err)
		}
		tt.Frame()
		if open.Get() || strings.Join(trace, ",") != "close" {
			t.Fatalf("关闭图标只应触发 OnClose 不触发 onMaskClick: open=%v trace=%v", open.Get(), trace)
		}
	})
	t.Run("hidden mask has no callback", func(t *testing.T) {
		open := ui.NewSignal(true)
		var trace []string
		tt := ui.NewTester(func() {
			Apply(Light())
			Popup(open, func() { ui.Text("内容") }, PopupShowMask(false),
				PopupCloseOnMaskClick(true),
				PopupOnMaskClick(func() { trace = append(trace, "mask") }),
				PopupOnClose(func() { trace = append(trace, "close") }))
		}, 390, 400)
		defer tt.Close()
		tt.Frame()
		uiuxClickMaskPoint(tt)
		if !open.Get() || len(trace) != 0 {
			t.Fatalf("PopupShowMask(false) 不应有遮罩回调或关闭: open=%v trace=%v", open.Get(), trace)
		}
	})
}

func TestUIUXMobileActionSheetMaskClickOptions(t *testing.T) {
	t.Run("default mask callback before close", func(t *testing.T) {
		open := ui.NewSignal(true)
		var trace []string
		tt := ui.NewTester(func() {
			Apply(Light())
			ActionSheet(open, []ActionSheetAction{{Text: "动作"}},
				ActionSheetOnMaskClick(func() { trace = append(trace, "mask") }),
				ActionSheetOnClose(func() { trace = append(trace, "close") }))
		}, 390, 400)
		defer tt.Close()
		tt.Frame()
		uiuxClickMaskPoint(tt)
		if open.Get() || strings.Join(trace, ",") != "mask,close" {
			t.Fatalf("默认 closeOnMaskClick=true 应 mask 后 close: open=%v trace=%v", open.Get(), trace)
		}
	})
	t.Run("false still calls mask callback but does not close", func(t *testing.T) {
		open := ui.NewSignal(true)
		picked := ""
		var trace []string
		tt := ui.NewTester(func() {
			Apply(Light())
			ActionSheet(open, []ActionSheetAction{{Text: "动作", Key: func() { picked = "ok" }}},
				ActionSheetCloseOnMaskClick(false), ActionSheetCloseOnAction(true),
				ActionSheetOnMaskClick(func() { trace = append(trace, "mask") }),
				ActionSheetOnClose(func() { trace = append(trace, "close") }))
		}, 390, 400)
		defer tt.Close()
		tt.Frame()
		uiuxClickMaskPoint(tt)
		uiuxClickMaskPoint(tt)
		if !open.Get() || strings.Join(trace, ",") != "mask,mask" {
			t.Fatalf("CloseOnMaskClick(false) 两次点遮罩应只回调两次不关闭: open=%v trace=%v", open.Get(), trace)
		}
		if err := tt.Click("动作"); err != nil {
			t.Fatalf("false 时动作仍应可点: %v", err)
		}
		tt.Frame()
		if open.Get() || picked != "ok" || strings.Join(trace, ",") != "mask,mask,close" {
			t.Fatalf("false 只影响遮罩，动作关闭仍应生效: open=%v picked=%q trace=%v", open.Get(), picked, trace)
		}
	})
	t.Run("false with nil callback stays open", func(t *testing.T) {
		open := ui.NewSignal(true)
		closed := 0
		tt := ui.NewTester(func() {
			Apply(Light())
			ActionSheet(open, []ActionSheetAction{{Text: "动作"}},
				ActionSheetCloseOnMaskClick(false), ActionSheetOnClose(func() { closed++ }))
		}, 390, 400)
		defer tt.Close()
		tt.Frame()
		uiuxClickMaskPoint(tt)
		if !open.Get() || closed != 0 {
			t.Fatalf("false+nil onMaskClick 点遮罩不应关闭: open=%v closed=%d", open.Get(), closed)
		}
	})
}
