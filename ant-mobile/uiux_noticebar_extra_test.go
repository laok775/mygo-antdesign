package antmobile

import (
	"bytes"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileNoticeBarExtra(t *testing.T) {
	newBar := func(opts ...NoticeBarOption) *ui.Tester {
		all := append([]NoticeBarOption{NoticeBarScroll(false)}, opts...)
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
	explicitEmpty := newBar(NoticeBarExtra(""))
	defer explicitEmpty.Close()
	if !bytes.Equal(plain.Image().Pix, explicitEmpty.Image().Pix) {
		t.Fatal("NoticeBarExtra(\"\") 应与不传逐像素一致")
	}
	contentRect, ok := plain.Find("公告内容")
	if !ok {
		t.Fatal("默认 NoticeBar 应能定位公告内容")
	}
	if _, ok := plain.Find("详情"); ok {
		t.Fatal("默认 NoticeBar 不应有 extra 文案")
	}
	extraOnly := newBar(NoticeBarExtra("详情"))
	defer extraOnly.Close()
	if bytes.Equal(plain.Image().Pix, extraOnly.Image().Pix) {
		t.Fatal("NoticeBarExtra(详情) 应绘制右侧附加文案")
	}
	extraRect, ok := extraOnly.Find("详情")
	if !ok {
		t.Fatal("仅 NoticeBarExtra、未 Closable 时也应显示 extra 文案")
	}
	if extraRect.X <= contentRect.X+contentRect.W {
		t.Fatalf("extra 应在公告内容右侧: content=%+v extra=%+v", contentRect, extraRect)
	}
	if _, ok := extraOnly.Find(loc().Close); ok {
		t.Fatal("仅 NoticeBarExtra、未 Closable 时不应显示关闭按钮")
	}

	closablePlain := newBar(NoticeBarClosable(true))
	defer closablePlain.Close()
	withExtra := newBar(NoticeBarClosable(true), NoticeBarExtra("详情"))
	defer withExtra.Close()
	plainClose, ok := closablePlain.Find(loc().Close)
	if !ok {
		t.Fatal("默认 closable NoticeBar 应显示关闭按钮")
	}
	extraClose, ok := withExtra.Find(loc().Close)
	if !ok {
		t.Fatal("合并 Closable 与 Extra 时仍应显示关闭按钮")
	}
	if math.Abs(float64(extraClose.X-plainClose.X)) > 0.05 ||
		math.Abs(float64(extraClose.Y-plainClose.Y)) > 0.05 ||
		math.Abs(float64(extraClose.W-plainClose.W)) > 0.05 ||
		math.Abs(float64(extraClose.H-plainClose.H)) > 0.05 {
		t.Fatalf("NoticeBarExtra 不应移动关闭按钮: plain=%+v with=%+v", plainClose, extraClose)
	}
	withExtraRect, ok := withExtra.Find("详情")
	if !ok {
		t.Fatal("合并 Closable 与 Extra 时 extra 文案应可见")
	}
	if withExtraRect.X+withExtraRect.W > extraClose.X+0.05 {
		t.Fatalf("extra 应位于关闭按钮左侧: extra=%+v close=%+v", withExtraRect, extraClose)
	}

	closed := new(int)
	clicks := new(int)
	clickable := newBar(NoticeBarClosable(true), NoticeBarExtra("详情"),
		NoticeBarOnClose(func() { *closed++ }),
		NoticeBarOnClick(func() { *clicks++ }))
	defer clickable.Close()
	if err := clickable.Click("详情"); err != nil {
		t.Fatalf("extra 文案应可点击: %v", err)
	}
	clickable.Frame()
	if *clicks != 1 || *closed != 0 {
		t.Fatalf("点击 extra 应触发整条 OnClick 一次且不关闭: clicks=%d closed=%d", *clicks, *closed)
	}
	if _, ok := clickable.Find("详情"); !ok {
		t.Fatal("点击 extra 后整条公告应仍可见")
	}
}
