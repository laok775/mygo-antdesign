package antmobile

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileSearchBarOnClear(t *testing.T) {
	// 点击清除按钮：先清空 query，再 OnChange，再 OnClear（此时 query 已为空）。
	q := ui.NewSignal("abc")
	changes, clears, cancels := 0, 0, 0
	var order []string
	seen := "unset"
	tt := ui.NewTester(func() {
		Apply(Light())
		SearchBar(q, SearchBarPlaceholder("搜"), SearchBarShowCancel(true),
			SearchBarOnChange(func() { changes++; order = append(order, "change") }),
			SearchBarOnClear(func() { clears++; seen = q.Peek(); order = append(order, "clear") }),
			SearchBarOnCancel(func() { cancels++ }))
	}, 390, 80)
	defer tt.Close()
	tt.Frame()
	if err := tt.Focus("搜"); err != nil {
		t.Fatalf("聚焦搜索栏失败: %v", err)
	}
	tt.Frame()
	if err := tt.Click(loc().Clear); err != nil {
		t.Fatalf("点击清除按钮失败: %v", err)
	}
	tt.Frame()
	if q.Get() != "" || changes != 1 || clears != 1 || cancels != 0 || seen != "" {
		t.Fatalf("清除按钮应清空并回调 change→clear（query 已空）: q=%q changes=%d clears=%d cancels=%d seen=%q", q.Get(), changes, clears, cancels, seen)
	}
	if len(order) != 2 || order[0] != "change" || order[1] != "clear" {
		t.Fatalf("清除回调顺序应为 change→clear，实际 %v", order)
	}
	if !tt.Focused("搜") {
		t.Fatal("已聚焦时点击清除按钮应保持输入框焦点")
	}
	if _, ok := tt.Find(loc().Clear); ok {
		t.Fatal("清除后 query 为空，清除按钮应消失")
	}

	// 重新给 query 值后再次点清除：应再触发一轮 OnChange→OnClear；程序 Set 本身不触发 OnClear。
	q.Set("xy")
	tt.Frame()
	if clears != 1 {
		t.Fatalf("程序设置 query 不应触发 OnClear: clears=%d", clears)
	}
	if err := tt.Click(loc().Clear); err != nil {
		t.Fatalf("第二次点击清除按钮失败: %v", err)
	}
	tt.Frame()
	if q.Get() != "" || changes != 2 || clears != 2 || cancels != 0 {
		t.Fatalf("第二次清除应再触发 change/clear 各一次: q=%q changes=%d clears=%d cancels=%d", q.Get(), changes, clears, cancels)
	}
	if len(order) != 4 || order[2] != "change" || order[3] != "clear" {
		t.Fatalf("第二次清除回调顺序应仍为 change→clear，实际 %v", order)
	}

	// 取消按钮 clearOnCancel=true 会清空 query 并触发 change/cancel，但上游 Input ref.clear
	// 只重设值，不调用 onClear；不能把取消清空误当清除按钮点击。
	q2 := ui.NewSignal("abc")
	ch2, cl2, can2 := 0, 0, 0
	tt2 := ui.NewTester(func() {
		Apply(Light())
		SearchBar(q2, SearchBarPlaceholder("搜"), SearchBarShowCancel(true), SearchBarClearOnCancel(true),
			SearchBarOnChange(func() { ch2++ }), SearchBarOnClear(func() { cl2++ }), SearchBarOnCancel(func() { can2++ }))
	}, 390, 80)
	defer tt2.Close()
	tt2.Frame()
	if err := tt2.Focus("搜"); err != nil {
		t.Fatalf("clearOnCancel=true 聚焦失败: %v", err)
	}
	tt2.Frame()
	if err := tt2.Click(loc().CancelSearch); err != nil {
		t.Fatalf("点击取消(clearOnCancel=true)失败: %v", err)
	}
	tt2.Frame()
	if q2.Get() != "" || ch2 != 1 || cl2 != 0 || can2 != 1 {
		t.Fatalf("clearOnCancel=true 取消应清空但不触发 OnClear: q=%q changes=%d clears=%d cancels=%d", q2.Get(), ch2, cl2, can2)
	}

	// clearOnCancel=false：取消保留 query、不触发 OnChange/OnClear，仅 OnCancel。
	q3 := ui.NewSignal("abc")
	cl3, can3 := 0, 0
	tt3 := ui.NewTester(func() {
		Apply(Light())
		SearchBar(q3, SearchBarPlaceholder("搜"), SearchBarShowCancel(true), SearchBarClearOnCancel(false),
			SearchBarOnClear(func() { cl3++ }), SearchBarOnCancel(func() { can3++ }))
	}, 390, 80)
	defer tt3.Close()
	tt3.Frame()
	if err := tt3.Focus("搜"); err != nil {
		t.Fatalf("clearOnCancel=false 聚焦失败: %v", err)
	}
	tt3.Frame()
	if err := tt3.Click(loc().CancelSearch); err != nil {
		t.Fatalf("点击取消(clearOnCancel=false)失败: %v", err)
	}
	tt3.Frame()
	if q3.Get() != "abc" || cl3 != 0 || can3 != 1 {
		t.Fatalf("clearOnCancel=false 取消应保留 query 且不触发 OnClear: q=%q clears=%d cancels=%d", q3.Get(), cl3, can3)
	}

	// clearable=false：没有清除按钮，OnClear 不会因程序 Set 或点击失败被触发。
	q4 := ui.NewSignal("abc")
	cl4 := 0
	tt4 := ui.NewTester(func() {
		Apply(Light())
		SearchBar(q4, SearchBarPlaceholder("搜"), SearchBarClearable(false), SearchBarShowCancel(true),
			SearchBarOnClear(func() { cl4++ }))
	}, 390, 80)
	defer tt4.Close()
	tt4.Frame()
	if _, ok := tt4.Find(loc().Clear); ok {
		t.Fatal("clearable=false 时不应显示清除按钮")
	}
	if err := tt4.Click(loc().Clear); err == nil {
		t.Fatal("clearable=false 时点击清除按钮应失败（不存在）")
	}
	q4.Set("")
	tt4.Frame()
	q4.Set("xyz")
	tt4.Frame()
	if cl4 != 0 {
		t.Fatalf("clearable=false/程序 Set 不应触发 OnClear: clears=%d", cl4)
	}
}
