package antmobile

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileSearchBarAutoFocus(t *testing.T) {
	mk := func(explicit bool, auto bool) (*ui.Tester, *ui.Signal[string], *int, *int) {
		t.Helper()
		q := ui.NewSignal("")
		foci, blurs := new(int), new(int)
		opts := []SearchBarOption{SearchBarPlaceholder("搜"), SearchBarShowCancel(true),
			SearchBarOnFocus(func() { (*foci)++ }), SearchBarOnBlur(func() { (*blurs)++ })}
		if explicit {
			opts = append(opts, SearchBarAutoFocus(auto))
		}
		tt := ui.NewTester(func() {
			Apply(Light())
			SearchBar(q, opts...)
		}, 390, 80)
		return tt, q, foci, blurs
	}
	defTT, _, defFoci, defBlurs := mk(false, false)
	defer defTT.Close()
	falseTT, _, falseFoci, falseBlurs := mk(true, false)
	defer falseTT.Close()
	defTT.Frame()
	falseTT.Frame()
	if !bytes.Equal(defTT.Image().Pix, falseTT.Image().Pix) {
		t.Fatal("SearchBarAutoFocus(false) 应与未传整图一致")
	}
	if defTT.Focused("搜") || *defFoci != 0 || *defBlurs != 0 {
		t.Fatalf("默认 SearchBar 不应自动聚焦/触发焦点回调: focused=%v foci=%d blurs=%d", defTT.Focused("搜"), *defFoci, *defBlurs)
	}
	if falseTT.Focused("搜") || *falseFoci != 0 || *falseBlurs != 0 {
		t.Fatalf("SearchBarAutoFocus(false) 不应自动聚焦/触发回调: focused=%v foci=%d blurs=%d", falseTT.Focused("搜"), *falseFoci, *falseBlurs)
	}
	if _, ok := defTT.Find(loc().CancelSearch); ok {
		t.Fatal("默认未聚焦的 SearchBar 不应显示取消按钮")
	}

	// true：初始布局后即真实聚焦，触发一次 OnFocus；既有 focus 信号也变真（取消按钮可见）。
	autoTT, autoQ, foci, blurs := mk(true, true)
	defer autoTT.Close()
	if !autoTT.Focused("搜") {
		t.Fatal("SearchBarAutoFocus(true) 初始布局后应已聚焦输入框")
	}
	autoTT.Frame()
	if *foci != 1 || *blurs != 0 || !autoTT.Focused("搜") {
		t.Fatalf("AutoFocus 应只触发一次 OnFocus 并保持聚焦: foci=%d blurs=%d focused=%v", *foci, *blurs, autoTT.Focused("搜"))
	}
	if _, ok := autoTT.Find(loc().CancelSearch); !ok {
		t.Fatal("AutoFocus 后 focus 信号应为真，显示取消按钮（ShowCancel(true)）")
	}
	autoTT.Frame()
	if *foci != 1 || *blurs != 0 {
		t.Fatalf("再次 Frame 不应重复 OnFocus: foci=%d blurs=%d", *foci, *blurs)
	}
	// 无需手动 Focus 即可直接输入，证明自动焦点作用在真实输入框。
	autoTT.Type("abc")
	autoTT.Frame()
	if autoQ.Get() != "abc" || *foci != 1 || *blurs != 0 {
		t.Fatalf("AutoFocus 后应可直接 Type 且不额外回调: q=%q foci=%d blurs=%d", autoQ.Get(), *foci, *blurs)
	}

	// AutoFocus 与 FocusBind/OnBlur 协同：点外部按钮应真实失焦并触发一次 OnBlur。
	q2 := ui.NewSignal("")
	f2, b2 := 0, 0
	auto2 := ui.NewTester(func() {
		Apply(Light())
		ui.Column().Children(func() {
			SearchBar(q2, SearchBarPlaceholder("搜"), SearchBarShowCancel(true), SearchBarAutoFocus(true),
				SearchBarOnFocus(func() { f2++ }), SearchBarOnBlur(func() { b2++ }))
			Button("外部", ButtonOnClick(func() {}))
		})
	}, 390, 140)
	defer auto2.Close()
	if !auto2.Focused("搜") {
		t.Fatal("带外部按钮的 AutoFocus SearchBar 初始也应聚焦")
	}
	auto2.Frame()
	if f2 != 1 || b2 != 0 {
		t.Fatalf("带外部按钮的 AutoFocus 初始回调应 foci1/blur0: foci=%d blurs=%d", f2, b2)
	}
	if err := auto2.Click("外部"); err != nil {
		t.Fatalf("点击外部按钮失败: %v", err)
	}
	auto2.Frame()
	if f2 != 1 || b2 != 1 || auto2.Focused("搜") || !auto2.Focused("外部") {
		t.Fatalf("AutoFocus 后点外部应失焦并 OnBlur一次: foci=%d blurs=%d focusedSearch=%v focusedExternal=%v", f2, b2, auto2.Focused("搜"), auto2.Focused("外部"))
	}
}
