package antmobile

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileNoticeBarShapeBordered(t *testing.T) {
	newBar := func(opts ...NoticeBarOption) *ui.Tester {
		all := append([]NoticeBarOption{NoticeBarScroll(false), NoticeBarColor(s.Hex("#1677ff"))}, opts...)
		tt := ui.NewTester(func() {
			Apply(Light())
			NoticeBar("公告内容", all...)
		}, 360, 120)
		tt.Frame()
		tt.Frame()
		return tt
	}
	plain := newBar()
	defer plain.Close()
	rect := newBar(NoticeBarShape(ShapeRectangular))
	defer rect.Close()
	def := newBar(NoticeBarShape(ShapeDefault))
	defer def.Close()
	if !bytes.Equal(plain.Image().Pix, rect.Image().Pix) {
		t.Fatal("NoticeBarShape(ShapeRectangular) 应与默认逐像素一致")
	}
	if !bytes.Equal(plain.Image().Pix, def.Image().Pix) {
		t.Fatal("NoticeBarShape(ShapeDefault) 应按默认直角矩形")
	}
	neutral := newBar(NoticeBarShape(ShapeNeutral))
	defer neutral.Close()
	rounded := newBar(NoticeBarShape(ShapeRounded))
	defer rounded.Close()
	if bytes.Equal(plain.Image().Pix, neutral.Image().Pix) {
		t.Fatal("ShapeNeutral 应有4px圆角差异")
	}
	if bytes.Equal(plain.Image().Pix, rounded.Image().Pix) {
		t.Fatal("ShapeRounded 应有胶囊圆角差异")
	}
	if bytes.Equal(neutral.Image().Pix, rounded.Image().Pix) {
		t.Fatal("ShapeNeutral 与 ShapeRounded 应不同")
	}
	nonWhite := func(img *image.RGBA) int {
		n := 0
		for y := 0; y < 6; y++ {
			for x := 0; x < 6; x++ {
				c := img.RGBAAt(x, y)
				if c.R != 255 || c.G != 255 || c.B != 255 {
					n++
				}
			}
		}
		return n
	}
	pn, nn, rn := nonWhite(plain.Image()), nonWhite(neutral.Image()), nonWhite(rounded.Image())
	if pn == 0 || nn >= pn || rn != 0 {
		t.Fatalf("圆角应减少左上角填充: plain=%d neutral=%d rounded=%d", pn, nn, rn)
	}
	if c := neutral.Image().RGBAAt(0, 0); c.R != 255 || c.G != 255 || c.B != 255 {
		t.Fatalf("neutral 的(0,0)角应被4px圆角裁成白色: %v", c)
	}
	if c := neutral.Image().RGBAAt(3, 3); c.R == 255 && c.G == 255 && c.B == 255 {
		t.Fatal("neutral 的(3,3)仍应在圆角内着色")
	}
	baseText, ok := plain.Find("公告内容")
	if !ok {
		t.Fatal("默认 NoticeBar 应能定位公告内容")
	}
	for name, tt := range map[string]*ui.Tester{"neutral": neutral, "rounded": rounded} {
		if r, ok := tt.Find("公告内容"); !ok ||
			math.Abs(float64(r.X-baseText.X)) > 0.05 ||
			math.Abs(float64(r.Y-baseText.Y)) > 0.05 {
			t.Fatalf("%s shape 不应改变内容位置: base=%+v got=%+v ok=%v", name, baseText, r, ok)
		}
	}

	bordered := newBar(NoticeBarBordered(true))
	defer bordered.Close()
	unbordered := newBar(NoticeBarBordered(false))
	defer unbordered.Close()
	if bytes.Equal(plain.Image().Pix, bordered.Image().Pix) ||
		bytes.Equal(plain.Image().Pix, unbordered.Image().Pix) ||
		bytes.Equal(bordered.Image().Pix, unbordered.Image().Pix) {
		t.Fatal("默认 block、Bordered(true)、Bordered(false) 三态图像应两两不同")
	}
	bg := plain.Image().RGBAAt(180, 20)
	border := plain.Image().RGBAAt(180, 0)
	if bg == border || (bg.R == 255 && bg.G == 255 && bg.B == 255) {
		t.Fatalf("测试用自定义色应区分背景与边框: bg=%v border=%v", bg, border)
	}
	edge := func(tt *ui.Tester) (left, top color.RGBA) {
		img := tt.Image()
		return img.RGBAAt(0, 20), img.RGBAAt(180, 0)
	}
	pl, pt := edge(plain)
	bl, bt := edge(bordered)
	ul, ut := edge(unbordered)
	if pl != bg || pt != border {
		t.Fatalf("默认 block 应仅上下边框: left=%v top=%v bg=%v border=%v", pl, pt, bg, border)
	}
	if bl != border || bt != border {
		t.Fatalf("Bordered(true) 应有四边边框: left=%v top=%v border=%v", bl, bt, border)
	}
	if ul != bg || ut != bg {
		t.Fatalf("Bordered(false) 应无边框（含上下）: left=%v top=%v bg=%v", ul, ut, bg)
	}
	if bordered.Image().RGBAAt(359, 20) != border || unbordered.Image().RGBAAt(180, 39) != bg {
		t.Fatal("Bordered 三态左右/下边像素应与语义一致")
	}
	for name, tt := range map[string]*ui.Tester{"true": bordered, "false": unbordered} {
		wantX := baseText.X
		if name == "true" {
			wantX++ // 左右各新增1px边框，border-box内容起点右移1px
		}
		if r, ok := tt.Find("公告内容"); !ok || math.Abs(float64(r.X-wantX)) > 0.05 ||
			math.Abs(float64(r.Y-baseText.Y)) > 0.05 {
			t.Fatalf("Bordered(%s) 内容位置不符: base=%+v wantX=%v got=%+v ok=%v", name, baseText, wantX, r, ok)
		}
	}
}
