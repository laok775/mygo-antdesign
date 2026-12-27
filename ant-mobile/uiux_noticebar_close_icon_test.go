package antmobile

import (
	"bytes"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileNoticeBarCloseIcon(t *testing.T) {
	build := func(opts ...NoticeBarOption) (*ui.Tester, *int, *int) {
		closed := new(int)
		barClicks := new(int)
		base := []NoticeBarOption{
			NoticeBarClosable(true),
			NoticeBarOnClose(func() { *closed++ }),
			NoticeBarOnClick(func() { *barClicks++ }),
		}
		all := append(base, opts...)
		tt := ui.NewTester(func() {
			Apply(Light())
			NoticeBar("可关闭公告", all...)
		}, 360, 120)
		tt.Frame()
		tt.Frame()
		return tt, closed, barClicks
	}
	plain, _, _ := build()
	defer plain.Close()
	emptySvg, _, _ := build(NoticeBarCloseIcon(""))
	defer emptySvg.Close()
	if !bytes.Equal(plain.Image().Pix, emptySvg.Image().Pix) {
		t.Fatal("NoticeBarCloseIcon(\"\") 应回落默认 CloseOutline 并与不传逐字节相同")
	}
	plainRect, ok := plain.Find(loc().Close)
	if !ok {
		t.Fatal("默认关闭按钮应可见")
	}
	custom, closed, barClicks := build(NoticeBarCloseIcon(IconCheckOutline))
	defer custom.Close()
	if bytes.Equal(plain.Image().Pix, custom.Image().Pix) {
		t.Fatal("NoticeBarCloseIcon(IconCheckOutline) 应绘制不同图标")
	}
	customRect, ok := custom.Find(loc().Close)
	if !ok {
		t.Fatal("自定义关闭图标按钮应可见")
	}
	if math.Abs(float64(customRect.X-plainRect.X)) > 0.05 ||
		math.Abs(float64(customRect.Y-plainRect.Y)) > 0.05 ||
		math.Abs(float64(customRect.W-plainRect.W)) > 0.05 ||
		math.Abs(float64(customRect.H-plainRect.H)) > 0.05 {
		t.Fatalf("自定义关闭图标不应改变关闭按钮盒: plain=%+v custom=%+v", plainRect, customRect)
	}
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
		t.Fatalf("关闭图标差异应只在关闭按钮内: changed=%d outside=%d rect=%+v", changed, outside, plainRect)
	}
	if err := custom.Click(loc().Close); err != nil {
		t.Fatalf("自定义关闭图标按钮应可点击: %v", err)
	}
	custom.Frame()
	if *closed != 1 || *barClicks != 0 {
		t.Fatalf("点击自定义关闭图标应只触发 OnClose 一次: closed=%d barClicks=%d", *closed, *barClicks)
	}
	if _, ok := custom.Find(loc().Close); ok {
		t.Fatal("关闭后自定义图标按钮应隐藏")
	}
	if _, ok := custom.Find("可关闭公告"); ok {
		t.Fatal("关闭后整条 NoticeBar 应隐藏")
	}
}
