package antmobile

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileCollapseItemArrowIcon(t *testing.T) {
	newTT := func(items []CollapseItem, opts ...CollapseOption) (*ui.Tester, *ui.Signal[int]) {
		active := ui.NewSignal(-1)
		tt := ui.NewTester(func() {
			Apply(Light())
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				Collapse(active, items, opts...)
			})
		}, 390, 200)
		tt.Frame()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		return tt, active
	}
	item := func(title, icon string) CollapseItem {
		return CollapseItem{Title: title, Content: func() { ui.Text("内容") }, ArrowIcon: icon}
	}

	defTT, _ := newTT([]CollapseItem{item("高级", "")})
	defer defTT.Close()
	itemUpTT, _ := newTT([]CollapseItem{item("高级", IconUpOutline)})
	defer itemUpTT.Close()
	groupUpTT, _ := newTT([]CollapseItem{item("高级", "")}, CollapseArrowIcon(IconUpOutline))
	defer groupUpTT.Close()
	itemRightTT, _ := newTT([]CollapseItem{item("高级", IconRightOutline)})
	defer itemRightTT.Close()
	groupUpItemRightTT, _ := newTT([]CollapseItem{item("高级", IconRightOutline)}, CollapseArrowIcon(IconUpOutline))
	defer groupUpItemRightTT.Close()

	defTitle, ok1 := defTT.Find("高级")
	upTitle, ok2 := itemUpTT.Find("高级")
	if !ok1 || !ok2 || defTitle != upTitle {
		t.Fatalf("项级 ArrowIcon 不应改变标题 Rect: default=%+v up=%+v", defTitle, upTitle)
	}
	dimg, uimg := defTT.Image(), itemUpTT.Image()
	changed := 0
	for y := 0; y < dimg.Bounds().Dy(); y++ {
		for x := 0; x < dimg.Bounds().Dx(); x++ {
			if dimg.RGBAAt(x, y) == uimg.RGBAAt(x, y) {
				continue
			}
			changed++
			if x < dimg.Bounds().Dx()-60 || y >= 43 {
				t.Fatalf("项级箭头改动应在右端箭头区(x>=%d,y<43)，发现差异(%d,%d)", dimg.Bounds().Dx()-60, x, y)
			}
		}
	}
	if changed == 0 {
		t.Fatal("非空项级 ArrowIcon 应覆盖默认 DownOutline")
	}
	if !bytes.Equal(groupUpTT.Image().Pix, itemUpTT.Image().Pix) {
		t.Fatal("项级 ArrowIcon 为空应继承组级 CollapseArrowIcon(IconUpOutline)")
	}
	if !bytes.Equal(groupUpItemRightTT.Image().Pix, itemRightTT.Image().Pix) {
		t.Fatal("非空项级 ArrowIcon 应覆盖组级 CollapseArrowIcon")
	}

	allUpTT, _ := newTT([]CollapseItem{item("第一项", ""), item("第二项", "")}, CollapseArrowIcon(IconUpOutline))
	defer allUpTT.Close()
	secondRightTT, _ := newTT([]CollapseItem{item("第一项", ""), item("第二项", IconRightOutline)}, CollapseArrowIcon(IconUpOutline))
	defer secondRightTT.Close()
	firstRect, okFirst := allUpTT.Find("第一项")
	secondRect, okSecond := allUpTT.Find("第二项")
	secondRightRect, okSecondRight := secondRightTT.Find("第二项")
	if !okFirst || !okSecond || !okSecondRight || secondRect != secondRightRect {
		t.Fatalf("仅第二项 ArrowIcon 变化不应移动标题: first=%+v second=%+v secondRight=%+v", firstRect, secondRect, secondRightRect)
	}
	allImg, rightImg := allUpTT.Image(), secondRightTT.Image()
	diff := 0
	for y := 0; y < allImg.Bounds().Dy(); y++ {
		for x := 0; x < allImg.Bounds().Dx(); x++ {
			if allImg.RGBAAt(x, y) == rightImg.RGBAAt(x, y) {
				continue
			}
			diff++
			if x < allImg.Bounds().Dx()-60 || float32(y) < secondRect.Y || float32(y) >= secondRect.Y+secondRect.H {
				t.Fatalf("第二项 ArrowIcon 覆盖只能改第二项右端箭头区(y=%.1f..%.1f)，发现差异(%d,%d)", secondRect.Y, secondRect.Y+secondRect.H, x, y)
			}
		}
	}
	if diff == 0 {
		t.Fatal("第二项 ArrowIcon 覆盖应只改第二项箭头")
	}

	rotTT, rotActive := newTT([]CollapseItem{item("高级", IconRightOutline)})
	defer rotTT.Close()
	rest := uiuxCollapseArrowScan(rotTT)
	if rest.w == 0 || rest.h <= rest.w || rest.tipDelta <= 1 {
		t.Fatalf("项级 IconRightOutline 静止应为朝右箭头(tipDelta>1): %+v", rest)
	}
	if err := rotTT.Click("高级"); err != nil {
		t.Fatalf("项级箭头展开点击失败: %v", err)
	}
	if rotActive.Get() != 0 {
		t.Fatalf("展开后 active=%d，want 0", rotActive.Get())
	}
	frames := 0
	for i := 0; i < 80; i++ {
		if !rotTT.Animating() {
			break
		}
		frames++
		rotTT.Advance(16 * time.Millisecond)
		rotTT.Frame()
	}
	if frames == 0 {
		t.Fatal("项级自定义箭头展开应启动旋转动画")
	}
	if rotTT.Animating() {
		t.Fatal("项级自定义箭头旋转未停稳")
	}
	after := uiuxCollapseArrowScan(rotTT)
	if after.tipDelta >= -1 {
		t.Fatalf("项级自定义箭头 Rotate 应仍为 -180°（朝左 tipDelta<-1）: %+v", after)
	}
}
