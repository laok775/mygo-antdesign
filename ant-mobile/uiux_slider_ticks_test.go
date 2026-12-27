package antmobile

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileSliderTicks(t *testing.T) {
	light := Light()
	newTT := func(v float64, opts ...SliderOption) (*ui.Tester, *ui.Signal[float64]) {
		sig := ui.NewSignal(v)
		tt := ui.NewTester(func() {
			Apply(Light())
			Slider(sig, opts...)
		}, 300, 60)
		tt.Frame()
		tt.Frame()
		return tt, sig
	}
	baseOpts := []SliderOption{SliderRange(0, 20), SliderStep(5), SliderAriaLabel("刻度滑块")}
	withTicks := func(other ...SliderOption) []SliderOption {
		out := append([]SliderOption{}, baseOpts...)
		return append(out, other...)
	}
	eq := func(tt *ui.Tester, x, y int, c s.Color) bool {
		p := tt.Image().RGBAAt(x, y)
		return p.R == c.R && p.G == c.G && p.B == c.B && p.A == c.A
	}
	countExact := func(tt *ui.Tester, c s.Color) int {
		img := tt.Image()
		n := 0
		for y := 0; y < img.Bounds().Dy(); y++ {
			for x := 0; x < img.Bounds().Dx(); x++ {
				p := img.RGBAAt(x, y)
				if p.R == c.R && p.G == c.G && p.B == c.B && p.A == c.A {
					n++
				}
			}
		}
		return n
	}

	defTT, _ := newTT(10, baseOpts...)
	defer defTT.Close()
	offTT, _ := newTT(10, withTicks(SliderTicks(false))...)
	defer offTT.Close()
	if !bytes.Equal(defTT.Image().Pix, offTT.Image().Pix) {
		t.Fatal("SliderTicks(false) 应与未传默认整图逐字节相同")
	}
	onTT, onSig := newTT(10, withTicks(SliderTicks(true))...)
	defer onTT.Close()
	if bytes.Equal(defTT.Image().Pix, onTT.Image().Pix) {
		t.Fatal("SliderTicks(true) 应在轨道上显示刻度点")
	}
	// 300宽、范围0..20、步长5：刻度中心 x=14/82/150/218/286，y=12 位于3px轨道之外。
	if !eq(onTT, 14, 12, light.Primary) || !eq(onTT, 82, 12, light.Primary) {
		t.Fatalf("值10时刻度0/5应为激活 Primary: p0=%+v p5=%+v", onTT.Image().RGBAAt(14, 12), onTT.Image().RGBAAt(82, 12))
	}
	if !eq(onTT, 218, 12, light.FillContent) || !eq(onTT, 286, 12, light.FillContent) {
		t.Fatalf("值10时刻度15/20应为未激活 FillContent: p15=%+v p20=%+v", onTT.Image().RGBAAt(218, 12), onTT.Image().RGBAAt(286, 12))
	}

	zeroTT, _ := newTT(0, withTicks(SliderTicks(true))...)
	defer zeroTT.Close()
	if !eq(zeroTT, 14, 12, light.Primary) || !eq(zeroTT, 82, 12, light.FillContent) {
		t.Fatalf("值0时仅刻度0激活: p0=%+v p5=%+v", zeroTT.Image().RGBAAt(14, 12), zeroTT.Image().RGBAAt(82, 12))
	}
	topTT, _ := newTT(20, withTicks(SliderTicks(true))...)
	defer topTT.Close()
	if !eq(topTT, 82, 12, light.Primary) || !eq(topTT, 218, 12, light.Primary) || !eq(topTT, 286, 12, light.Primary) {
		t.Fatalf("值20时所有刻度应激活: p5=%+v p15=%+v p20=%+v", topTT.Image().RGBAAt(82, 12), topTT.Image().RGBAAt(218, 12), topTT.Image().RGBAAt(286, 12))
	}

	disabledTT, _ := newTT(10, withTicks(SliderTicks(true), SliderDisabled(true))...)
	defer disabledTT.Close()
	if n := countExact(disabledTT, light.Primary); n != 0 {
		t.Fatalf("禁用时所有激活轨道/刻度应被白叠层淡化，不应有精确 Primary: %d", n)
	}
	dp := disabledTT.Image().RGBAAt(82, 12)
	if dp.R <= 150 || dp.G <= 190 || !eq(disabledTT, 218, 12, light.FillContent) {
		t.Fatalf("禁用激活刻度应提亮而未激活刻度保持 FillContent: active=%+v inactive=%+v", dp, disabledTT.Image().RGBAAt(218, 12))
	}

	onTT.ClickAt(ui.Point{X: 250, Y: 18})
	onTT.Frame()
	if onSig.Get() != 15 {
		t.Fatalf("点击 x250 应吸附到刻度15: got=%v", onSig.Get())
	}
	if !eq(onTT, 218, 12, light.Primary) || eq(onTT, 286, 12, light.Primary) {
		t.Fatalf("值15时刻度15应变 Primary、刻度20仍 FillContent: p15=%+v p20=%+v", onTT.Image().RGBAAt(218, 12), onTT.Image().RGBAAt(286, 12))
	}
	if err := onTT.Focus("刻度滑块"); err != nil {
		t.Fatalf("聚焦刻度 Slider 失败: %v", err)
	}
	onTT.Key(0, ui.KeyHome)
	onTT.Frame()
	if onSig.Get() != 0 || !eq(onTT, 82, 12, light.FillContent) {
		t.Fatalf("Home 应回到0并把刻度5变回 FillContent: v=%v p5=%+v", onSig.Get(), onTT.Image().RGBAAt(82, 12))
	}
	onTT.Key(0, ui.KeyRight)
	onTT.Frame()
	if onSig.Get() != 5 || !eq(onTT, 82, 12, light.Primary) || !eq(onTT, 218, 12, light.FillContent) {
		t.Fatalf("Right 应到5并让刻度5变 Primary: v=%v p5=%+v p15=%+v", onSig.Get(), onTT.Image().RGBAAt(82, 12), onTT.Image().RGBAAt(218, 12))
	}
}
