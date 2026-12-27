package antmobile

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileInputOnlyShowClearWhenFocus(t *testing.T) {
	clearShown := func(tt *ui.Tester) bool {
		_, ok := tt.Find(loc().Clear)
		return ok
	}
	// 默认（以及显式 true）：有值但未聚焦时不显示，聚焦后才出现。
	for _, tc := range []struct {
		name string
		opts []InputOption
	}{
		{"default", nil},
		{"explicit-true", []InputOption{InputOnlyShowClearWhenFocus(true)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := ui.NewSignal("abc")
			tt := ui.NewTester(func() {
				Apply(Light())
				opts := []InputOption{InputPlaceholder("输入"), InputAllowClear(true)}
				Input(value, append(opts, tc.opts...)...)
			}, 300, 100)
			defer tt.Close()
			tt.Frame()
			if clearShown(tt) {
				t.Fatal("未聚焦时默认应隐藏清除按钮")
			}
			if err := tt.Focus("输入"); err != nil {
				t.Fatalf("聚焦输入框失败: %v", err)
			}
			tt.Frame()
			if !clearShown(tt) {
				t.Fatal("聚焦且有值时应显示清除按钮")
			}
		})
	}
	// false：只要有值且非只读就显示（即使未聚焦）；未聚焦点击清除不抢焦点。
	value := ui.NewSignal("abc")
	tt := ui.NewTester(func() {
		Apply(Light())
		Input(value, InputPlaceholder("输入"), InputAllowClear(true),
			InputOnlyShowClearWhenFocus(false))
	}, 300, 100)
	defer tt.Close()
	tt.Frame()
	if !clearShown(tt) {
		t.Fatal("onlyShowClearWhenFocus=false 未聚焦有值时应显示清除按钮")
	}
	if tt.Focused("输入") {
		t.Fatal("初始不应聚焦")
	}
	if !holdClick(tt, loc().Clear) {
		t.Fatal("未聚焦时清除按钮应可按压")
	}
	tt.Frame()
	if value.Get() != "" {
		t.Fatalf("点击清除后 value=%q want empty", value.Get())
	}
	if clearShown(tt) {
		t.Fatal("清空后清除按钮应消失")
	}
	if tt.Focused("输入") {
		t.Fatal("未聚焦时点击清除不应抢回输入焦点")
	}
	value.Set("xy")
	tt.Frame()
	if !clearShown(tt) {
		t.Fatal("onlyShowClearWhenFocus=false 重新有值后无需聚焦应再次显示清除")
	}
	if err := tt.Focus("输入"); err != nil {
		t.Fatalf("聚焦输入框失败: %v", err)
	}
	tt.Frame()
	if !holdClick(tt, loc().Clear) {
		t.Fatal("聚焦时清除按钮应可按压")
	}
	tt.Frame()
	if value.Get() != "" || !tt.Focused("输入") {
		t.Fatalf("原先聚焦时清除应保持焦点: value=%q focused=%v", value.Get(), tt.Focused("输入"))
	}
	tt.Type("ok")
	if value.Get() != "ok" {
		t.Fatalf("聚焦清除后可继续输入: got=%q want ok", value.Get())
	}
	// 只读输入框即使 onlyShowClearWhenFocus=false 也不显示清除。
	readonly := ui.NewSignal("abc")
	ro := ui.NewTester(func() {
		Apply(Light())
		Input(readonly, InputPlaceholder("只读"), InputAllowClear(true), InputReadOnly(true),
			InputOnlyShowClearWhenFocus(false))
	}, 300, 100)
	defer ro.Close()
	ro.Frame()
	if clearShown(ro) {
		t.Fatal("只读输入框不应显示清除按钮")
	}
}

func TestUIUXMobileInputOnClear(t *testing.T) {
	value := ui.NewSignal("abc")
	changes, clears := 0, 0
	seenValue := "<unset>"
	tt := ui.NewTester(func() {
		Apply(Light())
		Input(value, InputPlaceholder("输入"), InputAllowClear(true),
			InputOnlyShowClearWhenFocus(false),
			InputOnChange(func() { changes++ }),
			InputOnClear(func() {
				clears++
				seenValue = value.Peek()
			}))
	}, 300, 100)
	defer tt.Close()
	tt.Frame()
	if changes != 0 || clears != 0 {
		t.Fatalf("初始不应触发回调: changes=%d clears=%d", changes, clears)
	}
	if !holdClick(tt, loc().Clear) {
		t.Fatal("未聚焦时清除按钮应可按压")
	}
	tt.Frame()
	if value.Get() != "" || changes != 1 || clears != 1 {
		t.Fatalf("清除后 value=%q changes=%d clears=%d want \"\"/1/1", value.Get(), changes, clears)
	}
	if seenValue != "" {
		t.Fatalf("InputOnClear 应在值已清空后调用: saw %q", seenValue)
	}
	// 程序改信号为空不应冒充用户点击清除。
	value.Set("xyz")
	tt.Frame()
	value.Set("")
	tt.Frame()
	if clears != 1 {
		t.Fatalf("程序 Set 清空不应调用 InputOnClear: clears=%d want1", clears)
	}
	// 清空后重新输入仍走既有 onChange，onClear 只在点击清除时再触发。
	if err := tt.Focus("输入"); err != nil {
		t.Fatalf("聚焦输入框失败: %v", err)
	}
	tt.Type("d")
	tt.Frame()
	if value.Get() != "d" || changes != 2 || clears != 1 {
		t.Fatalf("重新输入后 value=%q changes=%d clears=%d want d/2/1", value.Get(), changes, clears)
	}
	if !holdClick(tt, loc().Clear) {
		t.Fatal("重新有值聚焦后清除按钮应可再次点击")
	}
	tt.Frame()
	if value.Get() != "" || changes != 3 || clears != 2 {
		t.Fatalf("再次清除后 value=%q changes=%d clears=%d want \"\"/3/2", value.Get(), changes, clears)
	}
}
