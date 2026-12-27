package antmobile

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileSearchBarShowCancelWhen(t *testing.T) {
	t.Run("initial option has no visual change", func(t *testing.T) {
		aQ, bQ := ui.NewSignal(""), ui.NewSignal("")
		a := ui.NewTester(func() {
			Apply(Light())
			SearchBar(aQ, SearchBarPlaceholder("搜"), SearchBarShowCancel(true))
		}, 390, 80)
		defer a.Close()
		b := ui.NewTester(func() {
			Apply(Light())
			SearchBar(bQ, SearchBarPlaceholder("搜"), SearchBarShowCancelWhen(nil))
		}, 390, 80)
		defer b.Close()
		a.Frame()
		b.Frame()
		if !bytes.Equal(a.Image().Pix, b.Image().Pix) {
			t.Fatal("SearchBarShowCancelWhen(nil) 应与未传整图一致")
		}
		if a.Focused("搜") || b.Focused("搜") {
			t.Fatal("SearchBarShowCancelWhen 不应自动聚焦")
		}
		if _, ok := a.Find(loc().CancelSearch); ok {
			t.Fatal("默认未聚焦的 SearchBar 不应显示取消按钮")
		}
		if _, ok := b.Find(loc().CancelSearch); ok {
			t.Fatal("SearchBarShowCancelWhen(nil) 不应显示取消按钮")
		}
	})

	t.Run("predicate follows focus and query", func(t *testing.T) {
		q := ui.NewSignal("")
		calls, changes, cancels := 0, 0, 0
		lastFocus, lastValue := false, ""
		tt := ui.NewTester(func() {
			Apply(Light())
			ui.Column().Children(func() {
				SearchBar(q, SearchBarPlaceholder("搜"),
					SearchBarShowCancelWhen(func(focus bool, value string) bool {
						calls++
						lastFocus, lastValue = focus, value
						return value != ""
					}),
					SearchBarOnChange(func() { changes++ }),
					SearchBarOnCancel(func() { cancels++ }))
				Button("外部", ButtonOnClick(func() {}))
			})
		}, 390, 140)
		defer tt.Close()
		tt.Frame()
		if calls == 0 || lastFocus || lastValue != "" {
			t.Fatalf("初始求值应收到 (false,\"\") 且被调用: calls=%d last=(%v,%q)", calls, lastFocus, lastValue)
		}
		if _, ok := tt.Find(loc().CancelSearch); ok || tt.Focused("搜") {
			t.Fatal("初始空值未聚焦应隐藏取消按钮且不聚焦")
		}
		if err := tt.Focus("搜"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if _, ok := tt.Find(loc().CancelSearch); ok {
			t.Fatal("聚焦但值为空时谓词返回 false，不应显示取消按钮")
		}
		if lastFocus != true || lastValue != "" || !tt.Focused("搜") || changes != 0 {
			t.Fatalf("聚焦空值后回调应收到 (true,\"\"): last=(%v,%q) focused=%v changes=%d", lastFocus, lastValue, tt.Focused("搜"), changes)
		}
		tt.Type("abc")
		tt.Frame()
		if _, ok := tt.Find(loc().CancelSearch); !ok {
			t.Fatal("query 非空时谓词返回 true，应显示取消按钮")
		}
		if lastFocus != true || lastValue != "abc" || q.Get() != "abc" || changes != 1 {
			t.Fatalf("输入后谓词应收到 (true,\"abc\"): last=(%v,%q) q=%q changes=%d", lastFocus, lastValue, q.Get(), changes)
		}
		if err := tt.Click("外部"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if _, ok := tt.Find(loc().CancelSearch); !ok {
			t.Fatal("失焦但 query 非空时谓词仍返回 true，应继续显示取消按钮")
		}
		if lastFocus != false || lastValue != "abc" || tt.Focused("搜") || !tt.Focused("外部") || changes != 1 {
			t.Fatalf("点击外部后谓词应收到 (false,\"abc\") 且输入框失焦: last=(%v,%q) focusedSearch=%v focusedExternal=%v changes=%d", lastFocus, lastValue, tt.Focused("搜"), tt.Focused("外部"), changes)
		}
		if err := tt.Click(loc().CancelSearch); err != nil {
			t.Fatalf("未聚焦但有值时取消按钮应可点击: %v", err)
		}
		tt.Frame()
		if q.Get() != "" || changes != 2 || cancels != 1 || tt.Focused("搜") {
			t.Fatalf("未聚焦取消应清空/OnChange/OnCancel: q=%q changes=%d cancels=%d focused=%v", q.Get(), changes, cancels, tt.Focused("搜"))
		}
		if _, ok := tt.Find(loc().CancelSearch); ok || lastFocus != false || lastValue != "" {
			t.Fatalf("取消清空后谓词应回到 (false,\"\") 并隐藏: last=(%v,%q) q=%q", lastFocus, lastValue, q.Get())
		}

		// 重新聚焦后空值隐藏，输入出现；清除按钮清空后即使仍聚焦也隐藏。
		if err := tt.Focus("搜"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if _, ok := tt.Find(loc().CancelSearch); ok || lastFocus != true || lastValue != "" {
			t.Fatalf("重新聚焦空值应隐藏并回调 (true,\"\"): last=(%v,%q)", lastFocus, lastValue)
		}
		tt.Type("xy")
		tt.Frame()
		if _, ok := tt.Find(loc().CancelSearch); !ok || lastValue != "xy" || changes != 3 {
			t.Fatalf("再次输入应显示取消并回调 (true,\"xy\"): lastValue=%q changes=%d", lastValue, changes)
		}
		if err := tt.Click(loc().Clear); err != nil {
			t.Fatalf("清除按钮应可点: %v", err)
		}
		tt.Frame()
		if q.Get() != "" || changes != 4 || cancels != 1 || !tt.Focused("搜") {
			t.Fatalf("清除按钮应清空并保持焦点且不触发 OnCancel: q=%q changes=%d cancels=%d focused=%v", q.Get(), changes, cancels, tt.Focused("搜"))
		}
		if _, ok := tt.Find(loc().CancelSearch); ok || lastFocus != true || lastValue != "" {
			t.Fatalf("清除清空后谓词应回到 (true,\"\") 并隐藏: last=(%v,%q) q=%q", lastFocus, lastValue, q.Get())
		}
	})

	t.Run("later option wins and nil closes", func(t *testing.T) {
		// 后传函数返回 false，应覆盖之前的 ShowCancel(true)。
		q1 := ui.NewSignal("")
		calls1 := 0
		tt1 := ui.NewTester(func() {
			Apply(Light())
			SearchBar(q1, SearchBarPlaceholder("搜"),
				SearchBarShowCancel(true),
				SearchBarShowCancelWhen(func(bool, string) bool { calls1++; return false }))
		}, 390, 80)
		defer tt1.Close()
		tt1.Frame()
		if err := tt1.Focus("搜"); err != nil {
			t.Fatal(err)
		}
		tt1.Frame()
		if _, ok := tt1.Find(loc().CancelSearch); ok || calls1 == 0 {
			t.Fatalf("后传 ShowCancelWhen(false) 应覆盖 ShowCancel(true) 并隐藏: calls=%d", calls1)
		}

		// 后传 ShowCancel(true)，应覆盖之前始终为 false 的函数：初始隐藏、聚焦显示。
		q2 := ui.NewSignal("")
		calls2 := 0
		tt2 := ui.NewTester(func() {
			Apply(Light())
			SearchBar(q2, SearchBarPlaceholder("搜"),
				SearchBarShowCancelWhen(func(bool, string) bool { calls2++; return false }),
				SearchBarShowCancel(true))
		}, 390, 80)
		defer tt2.Close()
		tt2.Frame()
		if _, ok := tt2.Find(loc().CancelSearch); ok || calls2 != 0 {
			t.Fatalf("后传 ShowCancel(true) 应覆盖之前的谓词且初始不聚焦隐藏: calls=%d", calls2)
		}
		if err := tt2.Focus("搜"); err != nil {
			t.Fatal(err)
		}
		tt2.Frame()
		if _, ok := tt2.Find(loc().CancelSearch); !ok || calls2 != 0 {
			t.Fatalf("后传 ShowCancel(true) 聚焦后应显示且不调用被覆盖谓词: calls=%d", calls2)
		}

		// 后传 ShowCancelWhen(nil) 关闭先前 ShowCancel(true)/谓词，不回退旧槽。
		q3 := ui.NewSignal("")
		calls3 := 0
		tt3 := ui.NewTester(func() {
			Apply(Light())
			SearchBar(q3, SearchBarPlaceholder("搜"),
				SearchBarShowCancel(true),
				SearchBarShowCancelWhen(func(bool, string) bool { calls3++; return true }),
				SearchBarShowCancelWhen(nil))
		}, 390, 80)
		defer tt3.Close()
		tt3.Frame()
		if _, ok := tt3.Find(loc().CancelSearch); ok || calls3 != 0 {
			t.Fatalf("ShowCancelWhen(nil) 应关闭初始取消显示且不调用旧谓词: calls=%d", calls3)
		}
		if err := tt3.Focus("搜"); err != nil {
			t.Fatal(err)
		}
		tt3.Frame()
		tt3.Type("x")
		tt3.Frame()
		if _, ok := tt3.Find(loc().CancelSearch); ok || calls3 != 0 {
			t.Fatalf("ShowCancelWhen(nil) 后聚焦/有值仍应隐藏且不回退旧谓词: calls=%d", calls3)
		}
	})
}
