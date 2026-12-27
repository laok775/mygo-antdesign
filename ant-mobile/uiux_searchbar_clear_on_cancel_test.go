package antmobile

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileSearchBarClearOnCancel(t *testing.T) {
	// 显式 true 与默认一致：取消清空查询，触发清空引发的 onChange 与 onCancel。
	q1 := ui.NewSignal("abc")
	changes1, cancels1 := 0, 0
	tt1 := ui.NewTester(func() {
		SearchBar(q1, SearchBarPlaceholder("搜"), SearchBarShowCancel(true),
			SearchBarClearOnCancel(true),
			SearchBarOnChange(func() { changes1++ }),
			SearchBarOnCancel(func() { cancels1++ }))
	}, 390, 80)
	tt1.Frame()
	if err := tt1.Focus("搜"); err != nil {
		t.Fatalf("聚焦失败: %v", err)
	}
	tt1.Frame()
	if err := tt1.Click(loc().CancelSearch); err != nil {
		t.Fatalf("点击取消(clearOnCancel=true)失败: %v", err)
	}
	tt1.Frame()
	if q1.Get() != "" || changes1 != 1 || cancels1 != 1 {
		t.Fatalf("clearOnCancel=true 取消应清空并触发 change/cancel: query=%q changes=%d cancels=%d", q1.Get(), changes1, cancels1)
	}

	// false：取消保留 query、不触发清空引发的 onChange，但仍失焦并调用 onCancel。
	q2 := ui.NewSignal("abc")
	changes2, cancels2 := 0, 0
	tt2 := ui.NewTester(func() {
		SearchBar(q2, SearchBarPlaceholder("搜"), SearchBarShowCancel(true),
			SearchBarClearOnCancel(false),
			SearchBarOnChange(func() { changes2++ }),
			SearchBarOnCancel(func() { cancels2++ }))
	}, 390, 80)
	tt2.Frame()
	if err := tt2.Focus("搜"); err != nil {
		t.Fatalf("聚焦失败: %v", err)
	}
	tt2.Frame()
	if err := tt2.Click(loc().CancelSearch); err != nil {
		t.Fatalf("点击取消(clearOnCancel=false)失败: %v", err)
	}
	tt2.Frame()
	if q2.Get() != "abc" || changes2 != 0 || cancels2 != 1 {
		t.Fatalf("clearOnCancel=false 取消应保留 query、changes=0、cancels=1: query=%q changes=%d cancels=%d", q2.Get(), changes2, cancels2)
	}
	// 失焦后再次聚焦（取消按钮随焦点重新可见），清除按钮仍应清空并触发一次 onChange。
	if err := tt2.Focus("搜"); err != nil {
		t.Fatalf("取消后重新聚焦失败: %v", err)
	}
	tt2.Frame()
	if err := tt2.Click(loc().Clear); err != nil {
		t.Fatalf("clearOnCancel=false 时清除按钮仍应可点击: %v", err)
	}
	tt2.Frame()
	if q2.Get() != "" || changes2 != 1 || cancels2 != 1 {
		t.Fatalf("清除按钮应仍清空并触发一次 onChange: query=%q changes=%d cancels=%d", q2.Get(), changes2, cancels2)
	}
}
