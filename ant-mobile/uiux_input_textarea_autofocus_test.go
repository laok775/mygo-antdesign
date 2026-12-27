package antmobile

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileInputAutoFocus(t *testing.T) {
	mk := func(initial string, opts ...InputOption) (*ui.Tester, *ui.Signal[string]) {
		t.Helper()
		q := ui.NewSignal(initial)
		all := append([]InputOption{InputPlaceholder("输入")}, opts...)
		tt := ui.NewTester(func() {
			Apply(Light())
			Input(q, all...)
		}, 300, 100)
		t.Cleanup(tt.Close)
		return tt, q
	}
	def, defQ := mk("")
	off, offQ := mk("", InputAutoFocus(false))
	def.Frame()
	off.Frame()
	if !bytes.Equal(def.Image().Pix, off.Image().Pix) {
		t.Fatal("InputAutoFocus(false) 应与未传整图一致")
	}
	if def.Focused("输入") || off.Focused("输入") || defQ.Get() != "" || offQ.Get() != "" {
		t.Fatalf("默认/显式 false 不应自动聚焦: def=%v off=%v", def.Focused("输入"), off.Focused("输入"))
	}

	on, onQ := mk("", InputAutoFocus(true))
	if !on.Focused("输入") {
		t.Fatal("InputAutoFocus(true) 初始布局后应已聚焦")
	}
	on.Frame()
	if !on.Focused("输入") {
		t.Fatal("InputAutoFocus(true) Frame 后应保持聚焦")
	}
	on.Type("abc")
	on.Frame()
	if onQ.Get() != "abc" || !on.Focused("输入") {
		t.Fatalf("Input AutoFocus 后应可直接 Type: q=%q focused=%v", onQ.Get(), on.Focused("输入"))
	}
	on.Frame()
	if !on.Focused("输入") || onQ.Get() != "abc" {
		t.Fatalf("再次 Frame 不应丢失焦点/值: q=%q focused=%v", onQ.Get(), on.Focused("输入"))
	}

	// 预填值 + AllowClear（默认 onlyShowClearWhenFocus=true）：AutoFocus 的真实
	// 焦点应驱动既有 OnFocus/清除按钮显隐，而不需手动 Focus。
	cdef, _ := mk("abc", InputAllowClear(true))
	cdef.Frame()
	if _, ok := cdef.Find(loc().Clear); ok || cdef.Focused("输入") {
		t.Fatal("未 AutoFocus 的预填 Input 应未聚焦且默认隐藏清除按钮")
	}
	cOn, cOnQ := mk("abc", InputAllowClear(true), InputAutoFocus(true))
	cOn.Frame()
	if _, ok := cOn.Find(loc().Clear); !ok || !cOn.Focused("输入") || cOnQ.Get() != "abc" {
		t.Fatalf("AutoFocus 应使预填 Input 聚焦并显示清除按钮: q=%q focused=%v", cOnQ.Get(), cOn.Focused("输入"))
	}

	dis, disQ := mk("", InputDisabled(true), InputAutoFocus(true))
	dis.Frame()
	if dis.Focused("输入") || disQ.Get() != "" {
		t.Fatalf("禁用的 Input 不应被 AutoFocus 聚焦: q=%q focused=%v", disQ.Get(), dis.Focused("输入"))
	}
}

func TestUIUXMobileTextAreaAutoFocus(t *testing.T) {
	mk := func(initial string, opts ...TextAreaOption) (*ui.Tester, *ui.Signal[string]) {
		t.Helper()
		q := ui.NewSignal(initial)
		all := append([]TextAreaOption{TextAreaPlaceholder("描述")}, opts...)
		tt := ui.NewTester(func() {
			Apply(Light())
			TextArea(q, all...)
		}, 300, 140)
		t.Cleanup(tt.Close)
		return tt, q
	}
	def, _ := mk("")
	off, _ := mk("", TextAreaAutoFocus(false))
	def.Frame()
	off.Frame()
	if !bytes.Equal(def.Image().Pix, off.Image().Pix) {
		t.Fatal("TextAreaAutoFocus(false) 应与未传整图一致")
	}
	if def.Focused("描述") || off.Focused("描述") {
		t.Fatal("默认/显式 false TextArea 不应自动聚焦")
	}

	on, onQ := mk("", TextAreaAutoFocus(true))
	if !on.Focused("描述") {
		t.Fatal("TextAreaAutoFocus(true) 初始布局后应已聚焦")
	}
	on.Frame()
	if !on.Focused("描述") {
		t.Fatal("TextAreaAutoFocus(true) Frame 后应保持聚焦")
	}
	on.Type("abc")
	on.Frame()
	if onQ.Get() != "abc" || !on.Focused("描述") {
		t.Fatalf("TextArea AutoFocus 后应可直接 Type: q=%q focused=%v", onQ.Get(), on.Focused("描述"))
	}
	on.Frame()
	if !on.Focused("描述") || onQ.Get() != "abc" {
		t.Fatalf("再次 Frame 不应丢失焦点/值: q=%q focused=%v", onQ.Get(), on.Focused("描述"))
	}

	dis, disQ := mk("", TextAreaDisabled(true), TextAreaAutoFocus(true))
	dis.Frame()
	if dis.Focused("描述") || disQ.Get() != "" {
		t.Fatalf("禁用的 TextArea 不应被 AutoFocus 聚焦: q=%q focused=%v", disQ.Get(), dis.Focused("描述"))
	}
}
