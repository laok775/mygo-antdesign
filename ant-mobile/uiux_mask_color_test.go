package antmobile

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileMaskColor(t *testing.T) {
	newTT := func(opts ...MaskOption) *ui.Tester {
		tt := ui.NewTester(func() {
			ui.Overlay(func() {
				Mask(opts...)
			})
		}, 200, 200)
		tt.Frame()
		tt.Frame()
		return tt
	}
	defTT := newTT()
	defer defTT.Close()
	def := defTT.Image().RGBAAt(50, 50)
	blackTT := newTT(MaskColor(s.RGB(0, 0, 0)))
	defer blackTT.Close()
	if !bytes.Equal(defTT.Image().Pix, blackTT.Image().Pix) {
		t.Fatal("MaskColor(显式黑) 应与默认黑遮罩整图一致")
	}
	zeroTT := newTT(MaskColor(s.Color{}))
	defer zeroTT.Close()
	if !bytes.Equal(defTT.Image().Pix, zeroTT.Image().Pix) {
		t.Fatal("MaskColor(零值) 应回落默认黑遮罩整图")
	}
	blackOverrideTT := newTT(MaskColor(s.RGB(255, 0, 0)), MaskColor(s.RGB(0, 0, 0)))
	defer blackOverrideTT.Close()
	if !bytes.Equal(blackTT.Image().Pix, blackOverrideTT.Image().Pix) {
		t.Fatal("MaskColor 后传黑色应覆盖前一个红色")
	}

	redTT := newTT(MaskColor(s.RGB(255, 0, 0)))
	defer redTT.Close()
	red := redTT.Image().RGBAAt(50, 50)
	if red.R < 240 || red.R <= def.R+100 {
		t.Fatalf("红色遮罩中心 R 应显著高于默认黑遮罩: red=%+v default=%+v", red, def)
	}
	if absDiff(int(red.G), int(def.G)) > 1 || absDiff(int(red.B), int(def.B)) > 1 {
		t.Fatalf("红色遮罩白底衰减后的 G/B 应与默认黑遮罩同透明度: red=%+v default=%+v", red, def)
	}

	halfTT := newTT(MaskColor(s.RGBA(255, 0, 0, 0.5)))
	defer halfTT.Close()
	half := halfTT.Image().RGBAAt(50, 50)
	refTT := newTT(MaskOpacity(0.275))
	defer refTT.Close()
	ref := refTT.Image().RGBAAt(50, 50)
	if half.R < 240 || half.G <= def.G+40 {
		t.Fatalf("颜色自带 alpha0.5 × 默认 opacity0.55 应较默认更浅: half=%+v default=%+v", half, def)
	}
	if absDiff(int(half.G), int(ref.G)) > 1 || absDiff(int(half.B), int(ref.B)) > 1 {
		t.Fatalf("alpha0.5×0.55 的衰减应等效 MaskOpacity(0.275) 的黑遮罩: half=%+v ref=%+v", half, ref)
	}

	dimRedTT := newTT(MaskColor(s.RGB(255, 0, 0)), MaskOpacity(0.2))
	defer dimRedTT.Close()
	dimBlackTT := newTT(MaskOpacity(0.2))
	defer dimBlackTT.Close()
	dimRed := dimRedTT.Image().RGBAAt(50, 50)
	dimBlack := dimBlackTT.Image().RGBAAt(50, 50)
	if dimRed.R < 240 || dimRed.R <= dimBlack.R+30 || absDiff(int(dimRed.G), int(dimBlack.G)) > 1 {
		t.Fatalf("MaskOpacity(0.2) 应调制彩色遮罩: red=%+v black=%+v", dimRed, dimBlack)
	}
	zeroOpRedTT := newTT(MaskColor(s.RGB(255, 0, 0)), MaskOpacity(0))
	defer zeroOpRedTT.Close()
	zeroOpDefTT := newTT(MaskOpacity(0))
	defer zeroOpDefTT.Close()
	if !bytes.Equal(zeroOpRedTT.Image().Pix, zeroOpDefTT.Image().Pix) {
		t.Fatal("MaskOpacity(0)+MaskColor 应完全透明并等同于无色的 MaskOpacity(0)")
	}

	clicked := 0
	clickTT := newTT(MaskColor(s.RGB(255, 0, 0)), MaskOnClick(func() { clicked++ }))
	defer clickTT.Close()
	clickTT.Press(ui.Point{X: 50, Y: 50}, 0)
	clickTT.ReleaseButton(ui.Point{X: 50, Y: 50}, 0)
	clickTT.Frame()
	if clicked != 1 {
		t.Fatalf("彩色遮罩应保留 MaskOnClick 点击: got=%d", clicked)
	}
}

func absDiff(a, b int) int {
	d := a - b
	if d < 0 {
		return -d
	}
	return d
}
