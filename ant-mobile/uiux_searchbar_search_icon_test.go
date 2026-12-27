package antmobile

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileSearchBarSearchIcon(t *testing.T) {
	light := Light()
	newTT := func(q string, opts ...SearchBarOption) (*ui.Tester, *ui.Signal[string]) {
		sig := ui.NewSignal(q)
		tt := ui.NewTester(func() {
			Apply(Light())
			SearchBar(sig, opts...)
		}, 300, 60)
		tt.Frame()
		tt.Frame()
		return tt, sig
	}
	countColor := func(tt *ui.Tester, c s.Color, x0, x1, y0, y1 int) int {
		img := tt.Image()
		n := 0
		for y := y0; y < y1 && y < img.Bounds().Dy(); y++ {
			for x := x0; x < x1 && x < img.Bounds().Dx(); x++ {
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
	baseOpts := []SearchBarOption{SearchBarPlaceholder("搜索商品")}

	defTT, _ := newTT("hello", baseOpts...)
	defer defTT.Close()
	emptyTT, _ := newTT("hello", append(append([]SearchBarOption{}, baseOpts...), SearchBarSearchIcon(""))...)
	defer emptyTT.Close()
	if !bytes.Equal(defTT.Image().Pix, emptyTT.Image().Pix) {
		t.Fatal("SearchBarSearchIcon(\"\") 应回落默认搜索图标并与未传整图一致")
	}
	invalidTT, _ := newTT("hello", append(append([]SearchBarOption{}, baseOpts...), SearchBarSearchIcon("not svg"))...)
	defer invalidTT.Close()
	if !bytes.Equal(defTT.Image().Pix, invalidTT.Image().Pix) {
		t.Fatal("SearchBarSearchIcon(无效SVG) 应回落默认搜索图标整图")
	}

	customTT, customSig := newTT("hello", append(append([]SearchBarOption{}, baseOpts...), SearchBarSearchIcon(IconHeartFill))...)
	defer customTT.Close()
	if bytes.Equal(defTT.Image().Pix, customTT.Image().Pix) {
		t.Fatal("SearchBarSearchIcon(IconHeartFill) 应替换默认搜索图标")
	}
	di, ci := defTT.Image(), customTT.Image()
	n, minX, minY, maxX, maxY := 0, 999, 999, -1, -1
	for y := 0; y < di.Bounds().Dy(); y++ {
		for x := 0; x < di.Bounds().Dx(); x++ {
			if di.RGBAAt(x, y) != ci.RGBAAt(x, y) {
				n++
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
	if n == 0 {
		t.Fatal("自定义图标应有差异像素")
	}
	// 自定义图标只应改变左侧图标区域（约 x8..25、y7..24），不能移动文字/清除按钮。
	if minX < 0 || minY < 0 || maxX > 32 || maxY > 31 {
		t.Fatalf("自定义搜索图标差异应限于左侧图标区: n=%d bbox=(%d,%d)-(%d,%d)", n, minX, minY, maxX, maxY)
	}
	defBox := countColor(defTT, light.Light, 0, 35, 0, 32)
	customBox := countColor(customTT, light.Light, 0, 35, 0, 32)
	if customBox <= defBox+60 || !eq(customTT, 16, 12, light.Light) {
		t.Fatalf("自定义图标应继续使用 Light 色: defaultBox=%d customBox=%d p(16,12)=%+v", defBox, customBox, customTT.Image().RGBAAt(16, 12))
	}
	if !eq(defTT, 50, 16, light.FillContent) || !eq(customTT, 50, 16, light.FillContent) || !eq(defTT, 250, 16, light.FillContent) || !eq(customTT, 250, 16, light.FillContent) {
		t.Fatal("图标区之外（文字/清除区）应保持相同像素")
	}
	if err := customTT.Click(loc().Clear); err != nil {
		t.Fatalf("自定义搜索图标下清除按钮仍应可点击: %v", err)
	}
	customTT.Frame()
	if customSig.Get() != "" {
		t.Fatalf("清除按钮点击后查询应清空: got=%q", customSig.Get())
	}
}
