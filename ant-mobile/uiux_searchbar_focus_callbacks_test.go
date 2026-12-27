package antmobile

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileSearchBarFocusCallbacks(t *testing.T) {
	q := ui.NewSignal("abc")
	foci, blurs, changes, clears, cancels := 0, 0, 0, 0, 0
	tt := ui.NewTester(func() {
		Apply(Light())
		ui.Column().Children(func() {
			SearchBar(q, SearchBarPlaceholder("搜"), SearchBarShowCancel(true), SearchBarClearable(true),
				SearchBarOnChange(func() { changes++ }),
				SearchBarOnClear(func() { clears++ }),
				SearchBarOnCancel(func() { cancels++ }),
				SearchBarOnFocus(func() { foci++ }),
				SearchBarOnBlur(func() { blurs++ }))
			Button("外部", ButtonOnClick(func() {}))
		})
	}, 390, 140)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	if foci != 0 || blurs != 0 || tt.Focused("搜") {
		t.Fatalf("初始不应聚焦/回调: foci=%d blurs=%d focused=%v", foci, blurs, tt.Focused("搜"))
	}
	if err := tt.Focus("搜"); err != nil {
		t.Fatalf("聚焦 SearchBar 失败: %v", err)
	}
	tt.Frame()
	if foci != 1 || blurs != 0 || !tt.Focused("搜") {
		t.Fatalf("首次聚焦应触发一次 OnFocus 且真实聚焦: foci=%d blurs=%d focused=%v", foci, blurs, tt.Focused("搜"))
	}

	// 清除按钮 KeepFocus：清除数据/触发 OnClear/OnChange，但不额外失焦或重聚焦。
	if err := tt.Click(loc().Clear); err != nil {
		t.Fatalf("清除按钮应可点: %v", err)
	}
	tt.Frame()
	if q.Get() != "" || changes != 1 || clears != 1 || cancels != 0 {
		t.Fatalf("清除路径数据回调应保持: q=%q changes=%d clears=%d cancels=%d", q.Get(), changes, clears, cancels)
	}
	if foci != 1 || blurs != 0 || !tt.Focused("搜") {
		t.Fatalf("清除按钮不应触发额外 OnFocus/OnBlur 或失焦: foci=%d blurs=%d focused=%v", foci, blurs, tt.Focused("搜"))
	}

	// 点外部按钮：真实失焦触发一次 OnBlur。
	if err := tt.Click("外部"); err != nil {
		t.Fatalf("点击外部按钮失败: %v", err)
	}
	tt.Frame()
	if foci != 1 || blurs != 1 || tt.Focused("搜") || !tt.Focused("外部") {
		t.Fatalf("外部聚焦应触发一次 OnBlur 并离开搜索框: foci=%d blurs=%d focusedSearch=%v focusedExternal=%v", foci, blurs, tt.Focused("搜"), tt.Focused("外部"))
	}
	if err := tt.Focus("搜"); err != nil {
		t.Fatalf("重新聚焦 SearchBar 失败: %v", err)
	}
	tt.Frame()
	if foci != 2 || blurs != 1 || !tt.Focused("搜") {
		t.Fatalf("重新聚焦应再触发一次 OnFocus: foci=%d blurs=%d focused=%v", foci, blurs, tt.Focused("搜"))
	}

	// 取消按钮 clearOnCancel=true：清空、OnCancel，且既有内部 focus.Set(false) 现在通过
	// FocusBind 真正失焦（上游 inputRef.blur），触发一次 OnBlur 且不再保持字段焦点。
	q.Set("xy")
	tt.Frame()
	changesBeforeCancel := changes
	if err := tt.Click(loc().CancelSearch); err != nil {
		t.Fatalf("取消按钮应可点: %v", err)
	}
	tt.Frame()
	if q.Get() != "" || changes != changesBeforeCancel+1 || cancels != 1 {
		t.Fatalf("取消应清空并触发 OnChange/OnCancel: q=%q changes=%d cancels=%d", q.Get(), changes, cancels)
	}
	if foci != 2 || blurs != 2 || tt.Focused("搜") {
		t.Fatalf("取消按钮应真实失焦并只触发一次 OnBlur: foci=%d blurs=%d focused=%v", foci, blurs, tt.Focused("搜"))
	}
	tt.Advance(2 * time.Millisecond)
	tt.Frame()
	if foci != 2 || blurs != 2 || tt.Focused("搜") {
		t.Fatalf("取消后延迟计时器不应再产生重复焦点回调: foci=%d blurs=%d focused=%v", foci, blurs, tt.Focused("搜"))
	}

	// 取消后已失焦，再显式 Focus 外部不能重复 OnBlur。
	if err := tt.Focus("外部"); err != nil {
		t.Fatalf("取消后 Focus 外部失败: %v", err)
	}
	tt.Frame()
	if foci != 2 || blurs != 2 || tt.Focused("搜") || !tt.Focused("外部") {
		t.Fatalf("取消后外部 Focus 不应重复 OnBlur: foci=%d blurs=%d focusedSearch=%v focusedExternal=%v", foci, blurs, tt.Focused("搜"), tt.Focused("外部"))
	}
	if err := tt.Focus("搜"); err != nil {
		t.Fatalf("再次聚焦 SearchBar 失败: %v", err)
	}
	tt.Frame()
	if foci != 3 || blurs != 2 || !tt.Focused("搜") {
		t.Fatalf("再次聚焦应使 OnFocus 到3: foci=%d blurs=%d focused=%v", foci, blurs, tt.Focused("搜"))
	}
}
