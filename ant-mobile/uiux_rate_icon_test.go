package antmobile

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileRateIcon(t *testing.T) {
	light := Light()
	newIntTT := func(icon string, value int) (*ui.Tester, *ui.Signal[int]) {
		sig := ui.NewSignal(value)
		tt := ui.NewTester(func() {
			Apply(Light())
			Rate(sig, RateCount(5), RateIcon(icon))
		}, 200, 60)
		tt.Frame()
		tt.Frame()
		return tt, sig
	}
	countColor := func(tt *ui.Tester, x0, x1, y0, y1 int, color s.Color) int {
		img := tt.Image()
		n := 0
		for y := y0; y < y1 && y < img.Bounds().Dy(); y++ {
			for x := x0; x < x1 && x < img.Bounds().Dx(); x++ {
				p := img.RGBAAt(x, y)
				if p.R == color.R && p.G == color.G && p.B == color.B && p.A == color.A {
					n++
				}
			}
		}
		return n
	}

	defTT, _ := newIntTT("", 3)
	defer defTT.Close()
	emptyTT, _ := newIntTT("", 3)
	defer emptyTT.Close()
	if !bytes.Equal(defTT.Image().Pix, emptyTT.Image().Pix) {
		t.Fatal("RateIcon(\"\") 应回落默认星并与未传整图一致")
	}
	invalidTT, _ := newIntTT("not svg", 3)
	defer invalidTT.Close()
	if !bytes.Equal(defTT.Image().Pix, invalidTT.Image().Pix) {
		t.Fatal("RateIcon(无效SVG) 应回落默认星整图")
	}
	customTT, _ := newIntTT(IconHeartFill, 3)
	defer customTT.Close()
	if bytes.Equal(defTT.Image().Pix, customTT.Image().Pix) {
		t.Fatal("RateIcon(IconHeartFill) 应替换默认星形")
	}
	dimg, cimg := defTT.Image(), customTT.Image()
	diff := 0
	for y := 0; y < cimg.Bounds().Dy(); y++ {
		for x := 0; x < cimg.Bounds().Dx(); x++ {
			if dimg.RGBAAt(x, y) == cimg.RGBAAt(x, y) {
				continue
			}
			diff++
			if x >= 156 || y >= 30 {
				t.Fatalf("RateIcon 应留在既有5星156×30区内，发现差异(%d,%d)", x, y)
			}
		}
	}
	if diff == 0 {
		t.Fatal("自定义 RateIcon 应产生可见像素差异")
	}

	zeroTT, zeroSig := newIntTT(IconHeartFill, 0)
	defer zeroTT.Close()
	fullTT, _ := newIntTT(IconHeartFill, 5)
	defer fullTT.Close()
	threeYellow := countColor(customTT, 0, 200, 0, 60, light.Yellow)
	threeBorder := countColor(customTT, 0, 200, 0, 60, light.Border)
	if threeYellow == 0 || threeBorder == 0 {
		t.Fatalf("3分时应同时有已选Yellow与未选Border: yellow=%d border=%d", threeYellow, threeBorder)
	}
	if got := countColor(zeroTT, 0, 200, 0, 60, light.Yellow); got != 0 {
		t.Fatalf("0分时自定义星不应有已选Yellow: %d", got)
	}
	if got := countColor(zeroTT, 0, 200, 0, 60, light.Border); got == 0 {
		t.Fatal("0分时自定义星应显示未选Border色")
	}
	if got := countColor(fullTT, 0, 200, 0, 60, light.Yellow); got == 0 {
		t.Fatal("5分时自定义星应显示已选Yellow色")
	}
	if got := countColor(fullTT, 0, 200, 0, 60, light.Border); got != 0 {
		t.Fatalf("5分时自定义星不应残留未选Border色: %d", got)
	}

	halfSig := ui.NewSignal(2.5)
	halfTT := ui.NewTester(func() {
		Apply(Light())
		RateFloat(halfSig, RateAllowHalf(true), RateCount(5), RateIcon(IconHeartFill))
	}, 200, 60)
	defer halfTT.Close()
	halfTT.Frame()
	halfTT.Frame()
	if got := countColor(halfTT, 66, 78, 3, 27, light.Yellow); got == 0 {
		t.Fatal("半星3/5的第三颗自定义图标左半应有Yellow像素")
	}
	if got := countColor(halfTT, 79, 90, 3, 27, light.Border); got == 0 {
		t.Fatal("半星3/5的第三颗自定义图标右半应有Border像素")
	}
	if got := countColor(halfTT, 79, 90, 3, 27, light.Yellow); got != 0 {
		t.Fatalf("半星3/5的第三颗自定义图标右半不应有Yellow: %d", got)
	}

	zeroTT.ClickAt(ui.Point{X: 7, Y: 15})
	zeroTT.Frame()
	if zeroSig.Get() != 1 {
		t.Fatalf("自定义 RateIcon 点击第一颗应仍将0分改为1: got=%d", zeroSig.Get())
	}
}
