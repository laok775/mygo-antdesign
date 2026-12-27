package antmobile

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileRateReadOnly(t *testing.T) {
	mk := func(extra ...RateOption) (*ui.Tester, *ui.Signal[int], *int) {
		t.Helper()
		v := ui.NewSignal(3)
		ch := new(int)
		all := append([]RateOption{RateCount(5), RateAriaLabel("评分"), RateOnChange(func() { (*ch)++ })}, extra...)
		tt := ui.NewTester(func() {
			Apply(Light())
			Rate(v, all...)
		}, 320, 120)
		tt.Frame()
		return tt, v, ch
	}
	defTT, defValue, defChanges := mk()
	defer defTT.Close()
	falseTT, _, _ := mk(RateReadOnly(false))
	defer falseTT.Close()
	roTT, roValue, roChanges := mk(RateReadOnly(true))
	defer roTT.Close()

	if !bytes.Equal(defTT.Image().Pix, falseTT.Image().Pix) {
		t.Fatal("RateReadOnly(false) 应与未传整图一致")
	}
	if !bytes.Equal(defTT.Image().Pix, roTT.Image().Pix) {
		t.Fatal("RateReadOnly(true) 应只改变交互/读屏语义、静态整图不变")
	}
	di, ok := defTT.AccessByRole(ui.RoleSlider, "评分")
	if !ok || di.ReadOnly || !di.Focusable || di.Disabled || di.Value != "3" {
		t.Fatalf("默认 Rate 应为可交互/可聚焦/ReadOnly=false/值3: ok=%v info=%+v", ok, di)
	}
	ri, ok := roTT.AccessByRole(ui.RoleSlider, "评分")
	if !ok || !ri.ReadOnly || !ri.Focusable || ri.Disabled || ri.Value != "3" || ri.Now != 3 || ri.Max != 5 || ri.Step != 1 {
		t.Fatalf("RateReadOnly(true) 应为 ReadOnly/Focusable/非Disabled/Value3/Range 0..5 step1: ok=%v info=%+v", ok, ri)
	}

	if err := roTT.Focus("评分"); err != nil {
		t.Fatalf("只读 Rate 应仍可聚焦: %v", err)
	}
	roTT.Frame()
	for _, key := range []ui.Key{ui.KeyRight, ui.KeyUp, ui.KeyLeft, ui.KeyDown, ui.KeyHome, ui.KeyEnd, ui.KeyBackspace} {
		roTT.Key(0, key)
		roTT.Frame()
		if roValue.Get() != 3 || *roChanges != 0 {
			t.Fatalf("只读 Rate 按键 %v 不应改值/触发 OnChange: value=%d changes=%d", key, roValue.Get(), *roChanges)
		}
		if now, _ := roTT.AccessByRole(ui.RoleSlider, "评分"); now.Value != "3" || now.Now != 3 {
			t.Fatalf("只读 Rate 按键 %v 后读屏值应仍为3: %+v", key, now)
		}
	}

	// 指针点击/拖动均不得改值；相同坐标/拖动在默认 Rate 上应正常生效。
	roTT.ClickAt(ui.Point{X: 7, Y: 15})
	roTT.Frame()
	roTT.ClickAt(ui.Point{X: 51, Y: 15})
	roTT.Frame()
	if roValue.Get() != 3 || *roChanges != 0 {
		t.Fatalf("只读 Rate 点击星标不应改值: value=%d changes=%d", roValue.Get(), *roChanges)
	}
	roTT.FingerDown(ui.Point{X: 7, Y: 15})
	roTT.FingerMove(ui.Point{X: 95, Y: 15})
	roTT.FingerUp(ui.Point{X: 95, Y: 15})
	roTT.Frame()
	if roValue.Get() != 3 || *roChanges != 0 {
		t.Fatalf("只读 Rate 拖动星标不应改值: value=%d changes=%d", roValue.Get(), *roChanges)
	}
	defTT.FingerDown(ui.Point{X: 7, Y: 15})
	defTT.FingerMove(ui.Point{X: 95, Y: 15})
	defTT.FingerUp(ui.Point{X: 95, Y: 15})
	defTT.Frame()
	if defValue.Get() != 4 || *defChanges != 1 {
		t.Fatalf("默认 Rate 相同拖动应改值为4并触发一次 OnChange: value=%d changes=%d", defValue.Get(), *defChanges)
	}

	// 只读仅禁止用户交互，程序 Set 仍更新受控值与读屏。
	roValue.Set(4)
	roTT.Frame()
	if got, _ := roTT.AccessByRole(ui.RoleSlider, "评分"); got.Value != "4" || got.Now != 4 || *roChanges != 0 {
		t.Fatalf("只读 Rate 程序 Set(4) 后应显示4且不触发 OnChange: info=%+v changes=%d", got, *roChanges)
	}

	// RateFloat allowHalf 共用 rateOf；只读保留 3.5、Step=0.5。
	half := ui.NewSignal(3.5)
	halfChanges := 0
	halfTT := ui.NewTester(func() {
		Apply(Light())
		RateFloat(half, RateCount(5), RateAllowHalf(true), RateReadOnly(true),
			RateAriaLabel("半星评分"), RateOnChange(func() { halfChanges++ }))
	}, 320, 120)
	defer halfTT.Close()
	halfTT.Frame()
	hi, ok := halfTT.AccessByRole(ui.RoleSlider, "半星评分")
	if !ok || !hi.ReadOnly || !hi.Focusable || hi.Disabled || hi.Value != "3.5" || hi.Step != 0.5 {
		t.Fatalf("RateFloat RateReadOnly(true) 应保留3.5且 Step0.5/ReadOnly/Focusable: ok=%v info=%+v", ok, hi)
	}
	if err := halfTT.Focus("半星评分"); err != nil {
		t.Fatalf("只读 RateFloat 应仍可聚焦: %v", err)
	}
	halfTT.Frame()
	halfTT.Key(0, ui.KeyRight)
	halfTT.Frame()
	halfTT.ClickAt(ui.Point{X: 7, Y: 15})
	halfTT.Frame()
	if half.Get() != 3.5 || halfChanges != 0 {
		t.Fatalf("只读 RateFloat 按 Right/点击不应改值: value=%v changes=%d", half.Get(), halfChanges)
	}

	// disabled 既有语义保持；disabled+readOnly 两者叠加但不可聚焦。
	disTT := ui.NewTester(func() {
		Apply(Light())
		Rate(ui.NewSignal(3), RateDisabled(true), RateAriaLabel("禁用评分"))
	}, 320, 120)
	defer disTT.Close()
	disTT.Frame()
	if d, ok := disTT.AccessByRole(ui.RoleSlider, "禁用评分"); !ok || d.ReadOnly || !d.Disabled || d.Focusable {
		t.Fatalf("RateDisabled(true) 应保持 Disabled/不可聚焦/ReadOnly=false: ok=%v info=%+v", ok, d)
	}
	bothTT := ui.NewTester(func() {
		Apply(Light())
		Rate(ui.NewSignal(3), RateDisabled(true), RateReadOnly(true), RateAriaLabel("禁用只读评分"))
	}, 320, 120)
	defer bothTT.Close()
	bothTT.Frame()
	if b, ok := bothTT.AccessByRole(ui.RoleSlider, "禁用只读评分"); !ok || !b.ReadOnly || !b.Disabled || b.Focusable {
		t.Fatalf("RateDisabled(true)+RateReadOnly(true) 应同时 ReadOnly/Disabled/不可聚焦: ok=%v info=%+v", ok, b)
	}
}
