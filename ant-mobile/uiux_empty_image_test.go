package antmobile

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileEmptyImage(t *testing.T) {
	const desc = "没有数据"
	mk := func(mode string) (*ui.Tester, ui.Rect, bool) {
		tt := ui.NewTester(func() {
			Apply(Light())
			opts := []EmptyOption{EmptyDescription(desc)}
			switch mode {
			case "nil":
				opts = append(opts, EmptyImage(ui.Element{}))
			case "custom":
				opts = append(opts, EmptyImage(ui.Box().Style(
					s.Width(dip64), s.Height(dip41), s.Background(s.Hex("#ff0000")))))
			}
			Empty(opts...)
		}, 300, 160)
		t.Cleanup(tt.Close)
		tt.Frame()
		r, ok := tt.Find(desc)
		return tt, r, ok
	}
	def, dr, dok := mk("default")
	nilTT, nr, nok := mk("nil")
	custom, cr, cok := mk("custom")
	if !dok || !nok || !cok {
		t.Fatalf("三种 Empty 都应显示自定义描述: default=%v nil=%v custom=%v", dok, nok, cok)
	}
	if !bytes.Equal(def.Image().Pix, nilTT.Image().Pix) {
		t.Fatal("EmptyImage(零值) 应与未传整图一致（回落内置空图）")
	}
	if bytes.Equal(def.Image().Pix, custom.Image().Pix) {
		t.Fatal("EmptyImage(自定义元素) 应替换默认空图，整图应与默认不同")
	}
	if dr != nr || dr != cr {
		t.Fatalf("同尺寸自定义图应保持描述矩形不变: default=%+v nil=%+v custom=%+v", dr, nr, cr)
	}
	for _, y := range []int{24, 44, 64} {
		px := custom.Image().RGBAAt(150, y)
		if px.R != 255 || px.G != 0 || px.B != 0 || px.A != 255 {
			t.Fatalf("自定义图应在原图区域中心显示为纯红: y=%d got=%v", y, px)
		}
	}
	for _, y := range []int{24, 44, 64} {
		px := def.Image().RGBAAt(150, y)
		if px.R == 255 && px.G == 0 && px.B == 0 {
			t.Fatalf("默认空图不应出现测试自定义的纯红像素: y=%d", y)
		}
	}
	if px, dpx := custom.Image().RGBAAt(150, 65), def.Image().RGBAAt(150, 65); px != dpx {
		t.Fatalf("自定义红块高度 41 之外应与默认一致: custom=%v default=%v", px, dpx)
	}
}
