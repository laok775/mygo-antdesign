package antmobile

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileImageUploaderImageFit(t *testing.T) {
	const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="80" height="40" viewBox="0 0 80 40"><rect width="80" height="40" fill="#0000ff"/><rect width="80" height="20" fill="#ff0000"/></svg>`
	light := Light()
	red := s.RGB(255, 0, 0)
	blue := s.RGB(0, 0, 255)
	newTT := func(opts ...ImageUploaderOption) *ui.Tester {
		items := ui.NewSignalFunc([]ImageUploadItem{{ID: "a", URL: svg}}, nil)
		tt := ui.NewTester(func() {
			Apply(Light())
			ImageUploader(items, opts...)
		}, 100, 100)
		tt.Frame()
		tt.Frame()
		return tt
	}
	eq := func(tt *ui.Tester, x, y int, c s.Color) bool {
		p := tt.Image().RGBAAt(x, y)
		return p.R == c.R && p.G == c.G && p.B == c.B && p.A == c.A
	}
	countColor := func(tt *ui.Tester, c s.Color) int {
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

	defTT := newTT()
	defer defTT.Close()
	emptyTT := newTT(ImageUploaderImageFit(""))
	defer emptyTT.Close()
	coverTT := newTT(ImageUploaderImageFit(ImageFitCover))
	defer coverTT.Close()
	if !bytes.Equal(defTT.Image().Pix, emptyTT.Image().Pix) {
		t.Fatal("ImageUploaderImageFit(\"\") 应回落默认 Cover 并与未传整图一致")
	}
	if !bytes.Equal(defTT.Image().Pix, coverTT.Image().Pix) {
		t.Fatal("ImageUploaderImageFit(ImageFitCover) 应与默认整图逐字节一致")
	}
	containTT := newTT(ImageUploaderImageFit(ImageFitContain))
	defer containTT.Close()
	if bytes.Equal(defTT.Image().Pix, containTT.Image().Pix) {
		t.Fatal("ImageUploaderImageFit(ImageFitContain) 应改变缩略图填充")
	}
	defRed, defBlue := countColor(defTT, red), countColor(defTT, blue)
	conRed, conBlue := countColor(containTT, red), countColor(containTT, blue)
	if defRed != 3019 || defBlue != 3184 {
		t.Fatalf("默认 Cover 应铺满80×80缩略图（探针红3019蓝3184）: red=%d blue=%d", defRed, defBlue)
	}
	if conRed != 1600 || conBlue != 1600 {
		t.Fatalf("Contain 应把80×40图按原比例完整显示为上下各20px（探针红蓝各1600）: red=%d blue=%d", conRed, conBlue)
	}
	if defRed <= conRed+1000 || defBlue <= conBlue+1000 {
		t.Fatalf("Contain 应露出上下背景而显著少于 Cover 的着色面积: def=(%d,%d) con=(%d,%d)", defRed, defBlue, conRed, conBlue)
	}
	// 默认 Cover 铺满整格：上半红、下半蓝。
	if !eq(defTT, 40, 5, red) || !eq(defTT, 40, 35, red) || !eq(defTT, 40, 45, blue) || !eq(defTT, 40, 75, blue) {
		t.Fatalf("默认 Cover 在对角采样应铺满: (40,5)=%+v (40,35)=%+v (40,45)=%+v (40,75)=%+v", defTT.Image().RGBAAt(40, 5), defTT.Image().RGBAAt(40, 35), defTT.Image().RGBAAt(40, 45), defTT.Image().RGBAAt(40, 75))
	}
	// Contain：80×40完整图垂直居中于80×80格 → y20..39红、y40..59蓝，上下为 FillContent。
	for _, y := range []int{5, 15, 65, 75} {
		if !eq(containTT, 40, y, light.FillContent) || eq(containTT, 40, y, red) || eq(containTT, 40, y, blue) {
			t.Fatalf("Contain 在(40,%d)应露出主题 FillContent 背景: %+v", y, containTT.Image().RGBAAt(40, y))
		}
	}
	if !eq(containTT, 40, 20, red) || !eq(containTT, 40, 25, red) || !eq(containTT, 40, 35, red) || !eq(containTT, 40, 45, blue) || !eq(containTT, 40, 55, blue) {
		t.Fatalf("Contain 完整图应居中显示红/蓝两半: (40,20)=%+v (40,25)=%+v (40,35)=%+v (40,45)=%+v (40,55)=%+v", containTT.Image().RGBAAt(40, 20), containTT.Image().RGBAAt(40, 25), containTT.Image().RGBAAt(40, 35), containTT.Image().RGBAAt(40, 45), containTT.Image().RGBAAt(40, 55))
	}
}
