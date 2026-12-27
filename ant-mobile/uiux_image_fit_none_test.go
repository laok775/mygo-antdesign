package antmobile

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileImageFitNone(t *testing.T) {
	const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="80" height="40" viewBox="0 0 80 40"><rect x="0" y="0" width="80" height="10" fill="#ff0000"/><rect x="0" y="10" width="80" height="10" fill="#00ff00"/><rect x="0" y="20" width="80" height="10" fill="#0000ff"/><rect x="0" y="30" width="80" height="10" fill="#ffff00"/></svg>`
	if string(ImageFitNone) != "none" {
		t.Fatalf("ImageFitNone = %q，want antd-mobile none", ImageFitNone)
	}
	makeTT := func(fits ...ImageFitKind) *ui.Tester {
		opts := []ImageOption{
			ImageWidthDIP(40), ImageHeightDIP(100), ImageAriaLabel("裁切图"),
		}
		for _, fit := range fits {
			opts = append(opts, ImageFit(fit))
		}
		tt := ui.NewTester(func() {
			Apply(Light())
			Image(svg, opts...)
		}, 40, 100)
		tt.Frame()
		tt.Frame()
		return tt
	}

	noneTT := makeTT(ImageFitNone)
	defer noneTT.Close()
	noneImg := noneTT.Image()
	r, ok := noneTT.Find("裁切图")
	if !ok || r.W != 40 || r.H != 100 {
		t.Fatalf("ImageFitNone 应保持容器40×100且可用 aria 定位: ok=%v rect=%+v", ok, r)
	}
	if px := noneImg.RGBAAt(20, 35); px.R < 200 || px.G > 80 || px.B > 80 {
		t.Fatalf("固有尺寸首条红带应在 y=35: %+v", px)
	}
	if px := noneImg.RGBAAt(20, 45); px.G < 200 || px.R > 80 || px.B > 80 {
		t.Fatalf("固有尺寸第二条绿带应在 y=45: %+v", px)
	}
	if px := noneImg.RGBAAt(20, 55); px.B < 200 || px.R > 80 || px.G > 80 {
		t.Fatalf("固有尺寸第三条蓝带应在 y=55: %+v", px)
	}
	if px := noneImg.RGBAAt(20, 65); px.R < 200 || px.G < 200 || px.B > 80 {
		t.Fatalf("固有尺寸第四条黄带应在 y=65: %+v", px)
	}
	if noneImg.RGBAAt(20, 35) != noneImg.RGBAAt(0, 35) || noneImg.RGBAAt(20, 65) != noneImg.RGBAAt(39, 65) {
		t.Fatal("固有80宽的图应横向居中并裁切到容器全宽，色带应铺满 x=0..39")
	}
	blankTT := ui.NewTester(func() {
		Apply(Light())
		ui.Box().Style(s.Width(40), s.Height(100))
	}, 40, 100)
	defer blankTT.Close()
	blankTT.Frame()
	if noneImg.RGBAAt(20, 15) != blankTT.Image().RGBAAt(20, 15) || noneImg.RGBAAt(20, 85) != blankTT.Image().RGBAAt(20, 85) {
		t.Fatalf("固有40高应垂直居中：上下各30留白应等于空背景 top=%v bottom=%v", noneImg.RGBAAt(20, 15), noneImg.RGBAAt(20, 85))
	}

	parsed, err := ui.ParseSVG([]byte(svg))
	if err != nil {
		t.Fatalf("测试用内联 SVG 解析失败: %v", err)
	}
	expectedTT := ui.NewTester(func() {
		Apply(Light())
		ui.Image(parsed).Fit(ui.NaturalSize).Style(s.Width(40), s.Height(100))
	}, 40, 100)
	defer expectedTT.Close()
	expectedTT.Frame()
	if !bytes.Equal(expectedTT.Image().Pix, noneImg.Pix) {
		t.Fatal("ImageFitNone 应与 MyGo ui.NaturalSize 的固有尺寸居中裁切逐像素一致")
	}

	otherTTs := []struct {
		name string
		tt   *ui.Tester
	}{
		{"fill", makeTT(ImageFitFill)},
		{"contain", makeTT(ImageFitContain)},
		{"cover", makeTT(ImageFitCover)},
		{"scale-down", makeTT(ImageFitScaleDown)},
	}
	for _, other := range otherTTs {
		defer other.tt.Close()
		if bytes.Equal(noneImg.Pix, other.tt.Image().Pix) {
			t.Fatalf("ImageFitNone 不应与 ImageFit%s 图相同", other.name)
		}
	}

	overrideTT := makeTT(ImageFitNone, ImageFitCover)
	defer overrideTT.Close()
	if !bytes.Equal(overrideTT.Image().Pix, otherTTs[2].tt.Image().Pix) {
		t.Fatal("先 ImageFitNone 后 ImageFitCover 应由后传 Cover 生效（示例路径）")
	}
}
