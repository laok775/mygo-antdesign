package antmobile

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileSliderOnAfterChange(t *testing.T) {
	sig := ui.NewSignal(50.0)
	after, changes := 0, 0
	var during []float64
	tt := ui.NewTester(func() {
		Apply(Light())
		Slider(sig, SliderRange(0, 100), SliderStep(5), SliderAriaLabel("滑块"),
			SliderOnChange(func() { changes++ }),
			SliderOnAfterChange(func() {
				after++
				during = append(during, sig.Get())
			}))
	}, 390, 140)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	r, ok := tt.Find("滑块")
	if !ok {
		t.Fatal("找不到滑块")
	}
	at := func(f float32) ui.Point {
		return ui.Point{X: r.X + 14 + (r.W-28)*f, Y: r.Y + r.H/2}
	}
	if after != 0 || changes != 0 || sig.Get() != 50 {
		t.Fatalf("初始不应触发回调/改动: after=%d changes=%d sig=%v", after, changes, sig.Get())
	}
	if err := tt.Click("滑块"); err != nil {
		t.Fatalf("点击滑块中心失败: %v", err)
	}
	tt.Frame()
	if after != 1 || len(during) != 1 || during[0] != 50 || sig.Get() != 50 {
		t.Fatalf("轨道点击松手应回调一次（值不变仍回调）: after=%d during=%v sig=%v", after, during, sig.Get())
	}

	tt.Drag(at(0.2), at(0.8))
	if sig.Get() != 80 || after != 2 || len(during) != 2 || during[1] != 80 || changes == 0 {
		t.Fatalf("拖动到80松手应回调一次并保持原 OnChange 生效: sig=%v after=%d during=%v changes=%d", sig.Get(), after, during, changes)
	}
	if err := tt.Focus("滑块"); err != nil {
		t.Fatalf("聚焦滑块失败: %v", err)
	}
	tt.Key(0, ui.KeyRight)
	if sig.Get() != 85 || after != 2 {
		t.Fatalf("键盘 Right 应仍改值到85但不触发 afterChange: sig=%v after=%d", sig.Get(), after)
	}
	sig.Set(35)
	tt.Frame()
	if sig.Get() != 35 || after != 2 {
		t.Fatalf("程序 Set 应改值但不触发 afterChange: sig=%v after=%d", sig.Get(), after)
	}

	tt.FingerDown(at(0.3))
	if after != 2 {
		t.Fatalf("触摸按下不应立刻触发 afterChange: after=%d", after)
	}
	tt.FingerMove(at(0.7))
	tt.Frame()
	tt.FingerUp(at(0.7))
	if sig.Get() != 70 || after != 3 || len(during) != 3 || during[2] != 70 {
		t.Fatalf("触摸拖到70松手应回调一次: sig=%v after=%d during=%v", sig.Get(), after, during)
	}
	tt.FingerDown(at(0.4))
	tt.FingerMove(at(0.6))
	tt.Frame()
	tt.FingerCancel()
	if after != 3 {
		t.Fatalf("FingerCancel 不应触发 afterChange: after=%d", after)
	}

	dsig := ui.NewSignal(50.0)
	da := 0
	disabled := ui.NewTester(func() {
		Apply(Light())
		Slider(dsig, SliderRange(0, 100), SliderStep(5), SliderAriaLabel("禁用滑块"),
			SliderDisabled(true), SliderOnAfterChange(func() { da++ }))
	}, 390, 140)
	defer disabled.Close()
	disabled.Frame()
	dr, ok := disabled.Find("禁用滑块")
	if !ok {
		t.Fatal("找不到禁用滑块")
	}
	disabled.Drag(ui.Point{X: dr.X + 14 + (dr.W-28)*0.2, Y: dr.Y + dr.H/2},
		ui.Point{X: dr.X + 14 + (dr.W-28)*0.8, Y: dr.Y + dr.H/2})
	if da != 0 || dsig.Get() != 50 {
		t.Fatalf("禁用滑块拖动不应改值或触发 afterChange: da=%d sig=%v", da, dsig.Get())
	}

	plainSig := ui.NewSignal(50.0)
	plain := ui.NewTester(func() {
		Apply(Light())
		Slider(plainSig, SliderRange(0, 100), SliderStep(5), SliderAriaLabel("滑块"))
	}, 390, 140)
	defer plain.Close()
	nilSig := ui.NewSignal(50.0)
	nilTT := ui.NewTester(func() {
		Apply(Light())
		Slider(nilSig, SliderRange(0, 100), SliderStep(5), SliderAriaLabel("滑块"), SliderOnAfterChange(nil))
	}, 390, 140)
	defer nilTT.Close()
	plain.Frame()
	nilTT.Frame()
	plain.Frame()
	nilTT.Frame()
	if !bytes.Equal(plain.Image().Pix, nilTT.Image().Pix) {
		t.Fatal("SliderOnAfterChange(nil) 应与未传整图一致")
	}
	nr, ok := nilTT.Find("滑块")
	if !ok {
		t.Fatal("找不到 nil 回调滑块")
	}
	nilTT.Drag(ui.Point{X: nr.X + 14 + (nr.W-28)*0.2, Y: nr.Y + nr.H/2},
		ui.Point{X: nr.X + 14 + (nr.W-28)*0.4, Y: nr.Y + nr.H/2})
	if nilSig.Get() != 40 {
		t.Fatalf("nil 回调时拖动仍应正常改值到40: %v", nilSig.Get())
	}
}
