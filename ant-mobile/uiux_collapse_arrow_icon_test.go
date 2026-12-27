package antmobile

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileCollapseArrowIcon(t *testing.T) {
	newTT := func(opts ...CollapseOption) (*ui.Tester, *ui.Signal[int]) {
		active := ui.NewSignal(-1)
		tt := ui.NewTester(func() {
			Apply(Light())
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				Collapse(active, []CollapseItem{
					{Title: "高级", Content: func() { ui.Text("内容") }},
				}, opts...)
			})
		}, 390, 200)
		tt.Frame()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		return tt, active
	}

	defTT, _ := newTT()
	defer defTT.Close()
	emptyTT, _ := newTT(CollapseArrowIcon(""))
	defer emptyTT.Close()
	if !bytes.Equal(defTT.Image().Pix, emptyTT.Image().Pix) {
		t.Fatal("CollapseArrowIcon(\"\") 应回落默认箭头并与未传整图逐像素一致")
	}
	upTT, _ := newTT(CollapseArrowIcon(IconUpOutline))
	defer upTT.Close()
	if bytes.Equal(defTT.Image().Pix, upTT.Image().Pix) {
		t.Fatal("CollapseArrowIcon(IconUpOutline) 应换成自定义图形")
	}
	defTitle, ok1 := defTT.Find("高级")
	upTitle, ok2 := upTT.Find("高级")
	if !ok1 || !ok2 {
		t.Fatalf("标题应可定位: default=%v custom=%v", ok1, ok2)
	}
	if upTitle != defTitle {
		t.Fatalf("自定义箭头不应改变标题 Rect: default=%+v custom=%+v", defTitle, upTitle)
	}
	dimg, uimg := defTT.Image(), upTT.Image()
	changed := 0
	for y := 0; y < dimg.Bounds().Dy(); y++ {
		for x := 0; x < dimg.Bounds().Dx(); x++ {
			if dimg.RGBAAt(x, y) == uimg.RGBAAt(x, y) {
				continue
			}
			changed++
			if x < dimg.Bounds().Dx()-60 || y >= 43 {
				t.Fatalf("自定义箭头改动应在右端箭头区(x>=%d,y<43)，发现差异(%d,%d)", dimg.Bounds().Dx()-60, x, y)
			}
		}
	}
	if changed == 0 {
		t.Fatal("自定义箭头应在右端箭头区产生像素差异")
	}

	upThenEmpty, _ := newTT(CollapseArrowIcon(IconUpOutline), CollapseArrowIcon(""))
	defer upThenEmpty.Close()
	if !bytes.Equal(defTT.Image().Pix, upThenEmpty.Image().Pix) {
		t.Fatal("先自定义再传空串应恢复默认整图（后传 Option 生效）")
	}
	emptyThenUp, _ := newTT(CollapseArrowIcon(""), CollapseArrowIcon(IconUpOutline))
	defer emptyThenUp.Close()
	if !bytes.Equal(upTT.Image().Pix, emptyThenUp.Image().Pix) {
		t.Fatal("先空串再自定义应与直接自定义整图一致（后传 Option 生效）")
	}

	rightTT, rightActive := newTT(CollapseArrowIcon(IconRightOutline))
	defer rightTT.Close()
	rest := uiuxCollapseArrowScan(rightTT)
	if rest.w == 0 || rest.h <= rest.w || rest.tipDelta <= 1 {
		t.Fatalf("IconRightOutline 静止应为朝右箭头(tipDelta>1): %+v", rest)
	}
	if err := rightTT.Click("高级"); err != nil {
		t.Fatalf("展开点击失败: %v", err)
	}
	if rightActive.Get() != 0 {
		t.Fatalf("展开后 active=%d，want 0", rightActive.Get())
	}
	frames := 0
	for i := 0; i < 80; i++ {
		if !rightTT.Animating() {
			break
		}
		frames++
		rightTT.Advance(16 * time.Millisecond)
		rightTT.Frame()
	}
	if frames == 0 {
		t.Fatal("自定义箭头展开应启动旋转动画")
	}
	if rightTT.Animating() {
		t.Fatal("自定义箭头旋转未停稳")
	}
	after := uiuxCollapseArrowScan(rightTT)
	if after.tipDelta >= -1 {
		t.Fatalf("自定义箭头的 Rotate 应仍为 -180°（朝左 tipDelta<-1）: %+v", after)
	}
	if _, ok := rightTT.Find("内容"); !ok {
		t.Fatal("自定义箭头点击展开后内容应可见")
	}
}
