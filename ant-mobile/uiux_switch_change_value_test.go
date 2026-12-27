package antmobile

import (
	"bytes"
	"reflect"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileSwitchOnChangeValue(t *testing.T) {
	newTT := func(on *ui.Signal[bool], opts ...SwitchOption) *ui.Tester {
		tt := ui.NewTester(func() {
			Apply(Light())
			Switch(on, opts...)
		}, 100, 60)
		tt.Frame()
		tt.Frame()
		return tt
	}
	plain := newTT(ui.NewSignal(false))
	defer plain.Close()
	nilOnly := newTT(ui.NewSignal(false), SwitchOnChangeValue(nil))
	defer nilOnly.Close()
	if !bytes.Equal(plain.Image().Pix, nilOnly.Image().Pix) {
		t.Fatal("SwitchOnChangeValue(nil) 初始画面应与未传回调一致")
	}

	on := ui.NewSignal(false)
	var values, signalAtCallback []bool
	tt := newTT(on, SwitchOnChangeValue(func(checked bool) {
		values = append(values, checked)
		signalAtCallback = append(signalAtCallback, on.Get())
	}))
	defer tt.Close()
	if len(values) != 0 {
		t.Fatalf("初始 false 不应调用 SwitchOnChangeValue: %v", values)
	}
	on.Set(true)
	tt.Frame()
	on.Set(false)
	tt.Frame()
	if len(values) != 0 {
		t.Fatalf("程序化 Set 不应调用 SwitchOnChangeValue: %v", values)
	}
	if err := tt.Click(""); err != nil {
		t.Fatalf("首次点击失败: %v", err)
	}
	if !on.Get() || !reflect.DeepEqual(values, []bool{true}) {
		t.Fatalf("首次点击应切换 true 并回调 [true]: signal=%v calls=%v", on.Get(), values)
	}
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	if err := tt.Click(""); err != nil {
		t.Fatalf("第二次点击失败: %v", err)
	}
	if on.Get() || !reflect.DeepEqual(values, []bool{true, false}) {
		t.Fatalf("第二次点击应切换 false 并回调 [true false]: signal=%v calls=%v", on.Get(), values)
	}
	if !reflect.DeepEqual(signalAtCallback, values) {
		t.Fatalf("回调应在信号更新后看到相同新值: got=%v calls=%v", signalAtCallback, values)
	}
	tt.Advance(250 * time.Millisecond)
	tt.Frame()

	for _, tc := range []struct {
		name string
		opt  SwitchOption
	}{
		{"disabled", SwitchDisabled(true)},
		{"loading", SwitchLoading(true)},
	} {
		guardOn := ui.NewSignal(false)
		var calls []bool
		guardTT := newTT(guardOn, SwitchOnChangeValue(func(checked bool) {
			calls = append(calls, checked)
		}), tc.opt)
		_ = guardTT.Click("")
		guardTT.Frame()
		if guardOn.Get() || len(calls) != 0 {
			t.Fatalf("%s 守卫应拦截切换及回调: signal=%v calls=%v", tc.name, guardOn.Get(), calls)
		}
		guardTT.Close()
	}

	legacyCount := 0
	var mixedCalls []bool
	mixedOn := ui.NewSignal(false)
	mixedTT := newTT(mixedOn,
		SwitchOnChange(func() { legacyCount++ }),
		SwitchOnChangeValue(func(checked bool) { mixedCalls = append(mixedCalls, checked) }),
	)
	defer mixedTT.Close()
	if err := mixedTT.Click(""); err != nil {
		t.Fatalf("后传 Value 点击失败: %v", err)
	}
	if !mixedOn.Get() || legacyCount != 0 || !reflect.DeepEqual(mixedCalls, []bool{true}) {
		t.Fatalf("后传 Value 应只调用新回调: signal=%v legacy=%d values=%v", mixedOn.Get(), legacyCount, mixedCalls)
	}
	mixedTT.Advance(250 * time.Millisecond)
	mixedTT.Frame()
	if err := mixedTT.Click(""); err != nil {
		t.Fatalf("后传 Value 二次点击失败: %v", err)
	}
	if mixedOn.Get() || legacyCount != 0 || !reflect.DeepEqual(mixedCalls, []bool{true, false}) {
		t.Fatalf("后传 Value 应连续收到新值且旧回调不调用: signal=%v legacy=%d values=%v", mixedOn.Get(), legacyCount, mixedCalls)
	}

	legacyBack := 0
	var clearedCalls []bool
	backOn := ui.NewSignal(false)
	backTT := newTT(backOn,
		SwitchOnChangeValue(func(checked bool) { clearedCalls = append(clearedCalls, checked) }),
		SwitchOnChange(func() { legacyBack++ }),
	)
	defer backTT.Close()
	if err := backTT.Click(""); err != nil {
		t.Fatalf("后传旧回调点击失败: %v", err)
	}
	if !backOn.Get() || legacyBack != 1 || len(clearedCalls) != 0 {
		t.Fatalf("后传旧回调应只调用旧回调: signal=%v legacy=%d values=%v", backOn.Get(), legacyBack, clearedCalls)
	}

	nilClearsLegacy := 0
	clearOn := ui.NewSignal(false)
	clearTT := newTT(clearOn,
		SwitchOnChange(func() { nilClearsLegacy++ }),
		SwitchOnChangeValue(nil),
	)
	defer clearTT.Close()
	if err := clearTT.Click(""); err != nil {
		t.Fatalf("nil 清除回调点击失败: %v", err)
	}
	if !clearOn.Get() || nilClearsLegacy != 0 {
		t.Fatalf("后传 SwitchOnChangeValue(nil) 应清除旧回调但仍切换信号: signal=%v legacy=%d", clearOn.Get(), nilClearsLegacy)
	}
}
