package antmobile

import (
	"bytes"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileInputClearIcon(t *testing.T) {
	build := func(opts ...InputOption) (*ui.Tester, *ui.Signal[string]) {
		value := ui.NewSignal("abc")
		tt := ui.NewTester(func() {
			Apply(Light())
			base := []InputOption{
				InputPlaceholder("输入"),
				InputAllowClear(true),
				InputOnlyShowClearWhenFocus(false),
			}
			Input(value, append(base, opts...)...)
		}, 300, 100)
		tt.Frame()
		tt.Frame()
		return tt, value
	}
	plain, _ := build()
	defer plain.Close()
	emptySvg, _ := build(InputClearIcon(""))
	defer emptySvg.Close()
	custom, value := build(InputClearIcon(IconCheckOutline))
	defer custom.Close()
	if !bytes.Equal(plain.Image().Pix, emptySvg.Image().Pix) {
		t.Fatal("InputClearIcon(\"\") 应回落默认 CloseCircleFill 并与不传图标逐字节相同")
	}
	if bytes.Equal(plain.Image().Pix, custom.Image().Pix) {
		t.Fatal("InputClearIcon(IconCheckOutline) 应绘制不同图标")
	}
	plainRect, ok := plain.Find(loc().Clear)
	if !ok {
		t.Fatal("默认清除按钮应可见")
	}
	customRect, ok := custom.Find(loc().Clear)
	if !ok {
		t.Fatal("自定义图标清除按钮应可见")
	}
	if math.Abs(float64(customRect.X-plainRect.X)) > 0.05 ||
		math.Abs(float64(customRect.Y-plainRect.Y)) > 0.05 ||
		math.Abs(float64(customRect.W-plainRect.W)) > 0.05 ||
		math.Abs(float64(customRect.H-plainRect.H)) > 0.05 {
		t.Fatalf("自定义图标不应改变清除按钮盒: plain=%+v custom=%+v", plainRect, customRect)
	}
	// 两图差异只能落在清除按钮图标区域，不能引起文字/输入域布局位移。
	a, b := plain.Image(), custom.Image()
	bounds := a.Bounds()
	loX, loY := int(math.Floor(float64(plainRect.X))), int(math.Floor(float64(plainRect.Y)))
	hiX, hiY := int(math.Ceil(float64(plainRect.X+plainRect.W))), int(math.Ceil(float64(plainRect.Y+plainRect.H)))
	changed, outside := 0, 0
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			pa, pb := a.RGBAAt(x, y), b.RGBAAt(x, y)
			if pa == pb {
				continue
			}
			changed++
			if x < loX || x >= hiX || y < loY || y >= hiY {
				outside++
			}
		}
	}
	if changed == 0 || outside != 0 {
		t.Fatalf("图标差异应只在清除按钮内: changed=%d outside=%d rect=%+v", changed, outside, plainRect)
	}
	if !holdClick(custom, loc().Clear) {
		t.Fatal("自定义图标清除按钮应可按压")
	}
	custom.Frame()
	if value.Get() != "" {
		t.Fatalf("自定义图标点击清除后 value=%q want empty", value.Get())
	}
	if _, ok := custom.Find(loc().Clear); ok {
		t.Fatal("清空后自定义图标清除按钮应消失")
	}
}
