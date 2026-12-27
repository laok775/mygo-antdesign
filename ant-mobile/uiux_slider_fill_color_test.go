package antmobile

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileSliderFillColor(t *testing.T) {
	light := Light()
	red := s.RGB(255, 0, 0)
	blue := s.RGB(0, 0, 255)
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
	eq := func(tt *ui.Tester, x, y int, c s.Color) bool {
		p := tt.Image().RGBAAt(x, y)
		return p.R == c.R && p.G == c.G && p.B == c.B && p.A == c.A
	}
	base := func(extra ...SliderOption) []SliderOption {
		out := []SliderOption{SliderRange(0, 20), SliderStep(5), SliderTicks(true)}
		return append(out, extra...)
	}

	defTT, _ := newTT(10, base()...)
	defer defTT.Close()
	explicitTT, _ := newTT(10, base(SliderFillColor(light.Primary))...)
	defer explicitTT.Close()
	zeroTT, _ := newTT(10, base(SliderFillColor(s.Color{}))...)
	defer zeroTT.Close()
	if !bytes.Equal(defTT.Image().Pix, explicitTT.Image().Pix) {
		t.Fatal("SliderFillColor(Light().Primary) 应与未传默认整图逐字节相同")
	}
	if !bytes.Equal(defTT.Image().Pix, zeroTT.Image().Pix) {
		t.Fatal("SliderFillColor(s.Color{}) 应回落默认 Primary 整图")
	}
	defaultPrimary := countExact(defTT, light.Primary)
	if defaultPrimary == 0 {
		t.Fatal("默认 Slider 应有精确 Primary 像素")
	}

	redTT, redSig := newTT(10, base(SliderFillColor(red))...)
	defer redTT.Close()
	if bytes.Equal(defTT.Image().Pix, redTT.Image().Pix) {
		t.Fatal("SliderFillColor(red) 应改变可见着色")
	}
	if n := countExact(redTT, light.Primary); n != 0 {
		t.Fatalf("自定义填充色后不应残留精确 Primary: %d", n)
	}
	if got := countExact(redTT, red); got != defaultPrimary {
		t.Fatalf("红色应等量替换默认 Primary 像素: red=%d defaultPrimary=%d", got, defaultPrimary)
	}
	// 值10：填充中心(30,14)、激活刻度(82,12)、thumb 图标(150,10)均应红色；
	// 未激活刻度(218,12)/(286,12)仍 FillContent。
	if !eq(redTT, 30, 14, red) || !eq(redTT, 82, 12, red) || !eq(redTT, 150, 10, red) {
		t.Fatalf("fill/激活刻度/thumb图标应使用红填充色: fill=%+v tick=%+v icon=%+v", redTT.Image().RGBAAt(30, 14), redTT.Image().RGBAAt(82, 12), redTT.Image().RGBAAt(150, 10))
	}
	if !eq(redTT, 218, 12, light.FillContent) || eq(redTT, 218, 12, red) {
		t.Fatalf("未激活刻度应保持 FillContent: %+v", redTT.Image().RGBAAt(218, 12))
	}

	noTicksTT, _ := newTT(10, SliderRange(0, 20), SliderStep(5), SliderFillColor(red))
	defer noTicksTT.Close()
	if n := countExact(noTicksTT, light.Primary); n != 0 {
		t.Fatalf("无 ticks 的红填充色仍不应残留 Primary: %d", n)
	}
	if !eq(noTicksTT, 30, 14, red) || !eq(noTicksTT, 150, 10, red) || eq(noTicksTT, 82, 12, red) {
		t.Fatalf("无 ticks 时仍应红填充/红图标且(82,12)无红刻度: fill=%+v icon=%+v p82=%+v", noTicksTT.Image().RGBAAt(30, 14), noTicksTT.Image().RGBAAt(150, 10), noTicksTT.Image().RGBAAt(82, 12))
	}

	blueTT, _ := newTT(10, base(SliderFillColor(red), SliderFillColor(blue))...)
	defer blueTT.Close()
	if countExact(blueTT, red) != 0 || countExact(blueTT, blue) != defaultPrimary {
		t.Fatalf("红后蓝应仅保留蓝色: red=%d blue=%d", countExact(blueTT, red), countExact(blueTT, blue))
	}
	if !eq(blueTT, 30, 14, blue) || !eq(blueTT, 82, 12, blue) || !eq(blueTT, 150, 10, blue) {
		t.Fatalf("后传蓝色应作用于fill/tick/icon: fill=%+v tick=%+v icon=%+v", blueTT.Image().RGBAAt(30, 14), blueTT.Image().RGBAAt(82, 12), blueTT.Image().RGBAAt(150, 10))
	}

	disabledTT, _ := newTT(10, base(SliderFillColor(red), SliderDisabled(true))...)
	defer disabledTT.Close()
	if countExact(disabledTT, red) != 0 || countExact(disabledTT, light.Primary) != 0 {
		t.Fatal("禁用红色填充后不应有精确 red/Primary（应被白叠层/alpha淡化）")
	}
	for _, pt := range [][2]int{{30, 14}, {82, 12}, {150, 10}} {
		p := disabledTT.Image().RGBAAt(pt[0], pt[1])
		if p.R != 255 || p.G != 153 || p.B != 153 || p.A != 255 {
			t.Fatalf("禁用红色 fill/激活刻度/thumb图标应为白.6叠层后的(255,153,153): p(%d,%d)=%+v", pt[0], pt[1], p)
		}
	}
	if !eq(disabledTT, 218, 12, light.FillContent) {
		t.Fatalf("禁用时未激活刻度应保持 FillContent: %+v", disabledTT.Image().RGBAAt(218, 12))
	}

	redTT.ClickAt(ui.Point{X: 250, Y: 18})
	redTT.Frame()
	if redSig.Get() != 15 || !eq(redTT, 218, 12, red) || !eq(redTT, 286, 12, light.FillContent) {
		t.Fatalf("自定义填充色下点击10→15仍应让刻度15变红、刻度20仍FillContent: v=%v p15=%+v p20=%+v", redSig.Get(), redTT.Image().RGBAAt(218, 12), redTT.Image().RGBAAt(286, 12))
	}
}
