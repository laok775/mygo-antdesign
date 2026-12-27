package antmobile

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileInputFocusCallbacks(t *testing.T) {
	def := ui.NewTester(func() {
		Apply(Light())
		Input(ui.NewSignal(""), InputPlaceholder("输入"))
	}, 300, 100)
	defer def.Close()
	nilTT := ui.NewTester(func() {
		Apply(Light())
		Input(ui.NewSignal(""), InputPlaceholder("输入"), InputOnFocus(nil), InputOnBlur(nil))
	}, 300, 100)
	defer nilTT.Close()
	def.Frame()
	nilTT.Frame()
	if !bytes.Equal(def.Image().Pix, nilTT.Image().Pix) {
		t.Fatal("InputOnFocus(nil)/InputOnBlur(nil) 应与未传整图一致")
	}

	q := ui.NewSignal("abc")
	foci, blurs := 0, 0
	tt := ui.NewTester(func() {
		Apply(Light())
		ui.Column().Children(func() {
			Input(q, InputPlaceholder("输入"), InputAllowClear(true),
				InputOnFocus(func() { foci++ }), InputOnBlur(func() { blurs++ }))
			Button("外部", ButtonOnClick(func() {}))
		})
	}, 300, 140)
	defer tt.Close()
	tt.Frame()
	if foci != 0 || blurs != 0 || tt.Focused("输入") {
		t.Fatalf("初始不应触发焦点回调/聚焦: foci=%d blurs=%d focused=%v", foci, blurs, tt.Focused("输入"))
	}
	if _, ok := tt.Find(loc().Clear); ok {
		t.Fatal("未聚焦的预填 Input 默认不应显示清除按钮")
	}
	if err := tt.Focus("输入"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if foci != 1 || blurs != 0 || !tt.Focused("输入") {
		t.Fatalf("Focus 应触发一次 OnFocus 且不触发 OnBlur: foci=%d blurs=%d focused=%v", foci, blurs, tt.Focused("输入"))
	}
	if _, ok := tt.Find(loc().Clear); !ok {
		t.Fatal("获得焦点后预填 Input 应显示清除按钮（内部焦点先更新）")
	}
	if err := tt.Click(loc().Clear); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if q.Get() != "" || foci != 1 || blurs != 0 || !tt.Focused("输入") {
		t.Fatalf("清除保持焦点且不应重复焦点回调: q=%q foci=%d blurs=%d focused=%v", q.Get(), foci, blurs, tt.Focused("输入"))
	}
	if _, ok := tt.Find(loc().Clear); ok {
		t.Fatal("清空后清除按钮应消失")
	}
	tt.Type("ab")
	tt.Frame()
	if q.Get() != "ab" || foci != 1 || blurs != 0 || !tt.Focused("输入") {
		t.Fatalf("清除后仍可输入且不重复 OnFocus: q=%q foci=%d blurs=%d focused=%v", q.Get(), foci, blurs, tt.Focused("输入"))
	}
	if err := tt.Click("外部"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if foci != 1 || blurs != 1 || tt.Focused("输入") || !tt.Focused("外部") || q.Get() != "ab" {
		t.Fatalf("点外部应触发一次 OnBlur 并保持值: foci=%d blurs=%d focused=%v external=%v q=%q", foci, blurs, tt.Focused("输入"), tt.Focused("外部"), q.Get())
	}
	if _, ok := tt.Find(loc().Clear); ok {
		t.Fatal("失焦后默认仅聚焦显示的清除按钮应隐藏")
	}
	if err := tt.Focus("输入"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if foci != 2 || blurs != 1 || !tt.Focused("输入") {
		t.Fatalf("重新聚焦应再次触发 OnFocus: foci=%d blurs=%d focused=%v", foci, blurs, tt.Focused("输入"))
	}

	// AutoFocus 路径也要经过同一 OnFocus 桥接，且外部点按触发一次 OnBlur。
	aq := ui.NewSignal("xyz")
	af, ab := 0, 0
	auto := ui.NewTester(func() {
		Apply(Light())
		ui.Column().Children(func() {
			Input(aq, InputPlaceholder("自动"), InputAllowClear(true), InputAutoFocus(true),
				InputOnFocus(func() { af++ }), InputOnBlur(func() { ab++ }))
			Button("外部自动", ButtonOnClick(func() {}))
		})
	}, 300, 140)
	defer auto.Close()
	if !auto.Focused("自动") || af != 1 || ab != 0 {
		t.Fatalf("InputAutoFocus 初始布局应聚焦并触发一次 OnFocus: focused=%v foci=%d blurs=%d", auto.Focused("自动"), af, ab)
	}
	auto.Frame()
	if !auto.Focused("自动") || af != 1 || ab != 0 {
		t.Fatalf("InputAutoFocus Frame 后不应重复 OnFocus: focused=%v foci=%d blurs=%d", auto.Focused("自动"), af, ab)
	}
	if _, ok := auto.Find(loc().Clear); !ok || aq.Get() != "xyz" {
		t.Fatalf("InputAutoFocus 后预填值应显示清除且 q 不变: q=%q", aq.Get())
	}
	if err := auto.Click("外部自动"); err != nil {
		t.Fatal(err)
	}
	auto.Frame()
	if af != 1 || ab != 1 || auto.Focused("自动") {
		t.Fatalf("InputAutoFocus 后点外部应触发一次 OnBlur: foci=%d blurs=%d focused=%v", af, ab, auto.Focused("自动"))
	}

	// 不启用 AllowClear 时没有内部 focus 信号，用户回调仍应独立工作。
	pq := ui.NewSignal("")
	pf, pb := 0, 0
	plain := ui.NewTester(func() {
		Apply(Light())
		ui.Column().Children(func() {
			Input(pq, InputPlaceholder("普通"), InputOnFocus(func() { pf++ }), InputOnBlur(func() { pb++ }))
			Button("外部普通", ButtonOnClick(func() {}))
		})
	}, 300, 140)
	defer plain.Close()
	plain.Frame()
	if err := plain.Focus("普通"); err != nil {
		t.Fatal(err)
	}
	plain.Frame()
	if pf != 1 || pb != 0 || !plain.Focused("普通") {
		t.Fatalf("无清除的 Input 应独立触发 OnFocus: foci=%d blurs=%d focused=%v", pf, pb, plain.Focused("普通"))
	}
	if err := plain.Click("外部普通"); err != nil {
		t.Fatal(err)
	}
	plain.Frame()
	if pf != 1 || pb != 1 || plain.Focused("普通") {
		t.Fatalf("无清除的 Input 点外部应独立触发 OnBlur: foci=%d blurs=%d focused=%v", pf, pb, plain.Focused("普通"))
	}
}

func TestUIUXMobileTextAreaFocusCallbacks(t *testing.T) {
	def := ui.NewTester(func() {
		Apply(Light())
		TextArea(ui.NewSignal(""), TextAreaPlaceholder("描述"))
	}, 300, 140)
	defer def.Close()
	nilTT := ui.NewTester(func() {
		Apply(Light())
		TextArea(ui.NewSignal(""), TextAreaPlaceholder("描述"), TextAreaOnFocus(nil), TextAreaOnBlur(nil))
	}, 300, 140)
	defer nilTT.Close()
	def.Frame()
	nilTT.Frame()
	if !bytes.Equal(def.Image().Pix, nilTT.Image().Pix) {
		t.Fatal("TextAreaOnFocus(nil)/TextAreaOnBlur(nil) 应与未传整图一致")
	}

	q := ui.NewSignal("")
	foci, blurs := 0, 0
	tt := ui.NewTester(func() {
		Apply(Light())
		ui.Column().Children(func() {
			TextArea(q, TextAreaPlaceholder("描述"),
				TextAreaOnFocus(func() { foci++ }), TextAreaOnBlur(func() { blurs++ }))
			Button("外部区域", ButtonOnClick(func() {}))
		})
	}, 300, 160)
	defer tt.Close()
	tt.Frame()
	if foci != 0 || blurs != 0 || tt.Focused("描述") {
		t.Fatalf("TextArea 初始不应触发回调/聚焦: foci=%d blurs=%d focused=%v", foci, blurs, tt.Focused("描述"))
	}
	if err := tt.Focus("描述"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if foci != 1 || blurs != 0 || !tt.Focused("描述") {
		t.Fatalf("TextArea Focus 应触发一次 OnFocus: foci=%d blurs=%d focused=%v", foci, blurs, tt.Focused("描述"))
	}
	tt.Type("xy")
	tt.Frame()
	if q.Get() != "xy" || foci != 1 || blurs != 0 || !tt.Focused("描述") {
		t.Fatalf("TextArea 聚焦后输入不应重复聚焦回调: q=%q foci=%d blurs=%d focused=%v", q.Get(), foci, blurs, tt.Focused("描述"))
	}
	if err := tt.Click("外部区域"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if foci != 1 || blurs != 1 || tt.Focused("描述") || !tt.Focused("外部区域") || q.Get() != "xy" {
		t.Fatalf("TextArea 点外部应触发一次 OnBlur并保持值: foci=%d blurs=%d focused=%v external=%v q=%q", foci, blurs, tt.Focused("描述"), tt.Focused("外部区域"), q.Get())
	}
	if err := tt.Focus("描述"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if foci != 2 || blurs != 1 || !tt.Focused("描述") {
		t.Fatalf("TextArea 重新聚焦应再次触发 OnFocus: foci=%d blurs=%d focused=%v", foci, blurs, tt.Focused("描述"))
	}

	// AutoFocus 路径应与用户 OnFocus 接通（独立计数器，避免沿用上段）。
	af, ab := 0, 0
	auto := ui.NewTester(func() {
		Apply(Light())
		ui.Column().Children(func() {
			TextArea(ui.NewSignal(""), TextAreaPlaceholder("自动描述"), TextAreaAutoFocus(true),
				TextAreaOnFocus(func() { af++ }), TextAreaOnBlur(func() { ab++ }))
			Button("外部自动区域", ButtonOnClick(func() {}))
		})
	}, 300, 160)
	defer auto.Close()
	if !auto.Focused("自动描述") || af != 1 || ab != 0 {
		t.Fatalf("TextAreaAutoFocus 初始布局应聚焦并触发一次 OnFocus: focused=%v foci=%d blurs=%d", auto.Focused("自动描述"), af, ab)
	}
	auto.Frame()
	if !auto.Focused("自动描述") || af != 1 || ab != 0 {
		t.Fatalf("TextAreaAutoFocus Frame 后不应重复 OnFocus: focused=%v foci=%d blurs=%d", auto.Focused("自动描述"), af, ab)
	}
	if err := auto.Click("外部自动区域"); err != nil {
		t.Fatal(err)
	}
	auto.Frame()
	if af != 1 || ab != 1 || auto.Focused("自动描述") {
		t.Fatalf("TextAreaAutoFocus 后点外部应触发一次 OnBlur: foci=%d blurs=%d focused=%v", af, ab, auto.Focused("自动描述"))
	}
}
