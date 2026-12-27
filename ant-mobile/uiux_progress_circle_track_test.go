package antmobile

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileProgressCircleTrackOptions(t *testing.T) {
	light := Light()
	newTT := func(pct float32, opts ...ProgressCircleOption) *ui.Tester {
		p := ui.NewSignal(pct)
		tt := ui.NewTester(func() {
			Apply(Light())
			ProgressCircle(p, opts...)
		}, 60, 60)
		tt.Frame()
		tt.Frame()
		return tt
	}
	countColor := func(tt *ui.Tester, color s.Color) int {
		img := tt.Image()
		n := 0
		for y := 0; y < img.Bounds().Dy(); y++ {
			for x := 0; x < img.Bounds().Dx(); x++ {
				p := img.RGBAAt(x, y)
				if p.R == color.R && p.G == color.G && p.B == color.B && p.A == color.A {
					n++
				}
			}
		}
		return n
	}
	red := s.RGB(255, 0, 0)
	blue := s.RGB(0, 0, 255)
	type circleBBox struct {
		minX, minY, maxX, maxY int
	}
	redBBox := func(tt *ui.Tester) circleBBox {
		img := tt.Image()
		minX, minY, maxX, maxY := 999, 999, -1, -1
		for y := 0; y < img.Bounds().Dy(); y++ {
			for x := 0; x < img.Bounds().Dx(); x++ {
				p := img.RGBAAt(x, y)
				if p.R == red.R && p.G == red.G && p.B == red.B && p.A == red.A {
					if x < minX {
						minX = x
					}
					if y < minY {
						minY = y
					}
					if x > maxX {
						maxX = x
					}
					if y > maxY {
						maxY = y
					}
				}
			}
		}
		return circleBBox{minX, minY, maxX, maxY}
	}

	defTT := newTT(0)
	defer defTT.Close()
	explicitTT := newTT(0, ProgressCircleTrackColor(light.Border), ProgressCircleTrackWidthDIP(3))
	defer explicitTT.Close()
	if !bytes.Equal(defTT.Image().Pix, explicitTT.Image().Pix) {
		t.Fatal("显式默认轨道色 Border + 线宽3 应与未传整图逐像素一致")
	}
	zeroTT := newTT(0, ProgressCircleTrackColor(s.Color{}))
	defer zeroTT.Close()
	if !bytes.Equal(defTT.Image().Pix, zeroTT.Image().Pix) {
		t.Fatal("ProgressCircleTrackColor(零值色) 应回落默认 Border 轨道")
	}
	if countColor(defTT, light.Border) == 0 || countColor(defTT, red) != 0 {
		t.Fatal("默认轨道应显示 Border 色且无红色像素")
	}

	red3TT := newTT(0, ProgressCircleTrackColor(red), ProgressCircleTrackWidthDIP(3))
	defer red3TT.Close()
	red5TT := newTT(0, ProgressCircleTrackColor(red), ProgressCircleTrackWidthDIP(5))
	defer red5TT.Close()
	red3 := countColor(red3TT, red)
	if countColor(red3TT, light.Border) != 0 || red3 == 0 {
		t.Fatalf("自定义红色轨道应完全替换默认Border轨道: red=%d border=%d", red3, countColor(red3TT, light.Border))
	}
	red5 := countColor(red5TT, red)
	if red5 <= red3*3/2 {
		t.Fatalf("线宽3→5 应显著增加轨道精确像素: width3=%d width5=%d", red3, red5)
	}
	bbox3 := redBBox(red3TT)
	bbox5 := redBBox(red5TT)
	if bbox3 != bbox5 || bbox3.minX < 0 || bbox3.minY < 0 || bbox3.maxX >= 50 || bbox3.maxY >= 50 {
		t.Fatalf("加宽应以内半径调整向内加厚，外bbox应保持50×50环范围: width3=%v width5=%v", bbox3, bbox5)
	}

	comboTT := newTT(50, ProgressCircleTrackColor(red), ProgressCircleTrackWidthDIP(5), ProgressCircleColor(blue))
	defer comboTT.Close()
	if countColor(comboTT, red) == 0 || countColor(comboTT, blue) == 0 || countColor(comboTT, light.Border) != 0 {
		t.Fatalf("50%% 自定义红轨/蓝fill/宽5 应同时显示两色且无默认Border: red=%d blue=%d border=%d", countColor(comboTT, red), countColor(comboTT, blue), countColor(comboTT, light.Border))
	}
}
