package antmobile

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileImageViewerOnIndexChange(t *testing.T) {
	open := ui.NewSignal(true)
	page := ui.NewSignal(0)
	var seen []int
	closed := 0
	tt := ui.NewTester(func() {
		Apply(Light())
		ImageViewer(open, page, 3, func(i int) {
			ui.Textf("图片 %d", i+1)
		}, ImageViewerOnClose(func() { closed++ }),
			ImageViewerOnIndexChange(func(index int) { seen = append(seen, index) }))
	}, 390, 400)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	if len(seen) != 0 || closed != 0 || !tt.HasText("1/3") || !open.Get() {
		t.Fatalf("初始不应回调/关闭且应显示1/3: seen=%v closed=%d texts=%q open=%v", seen, closed, tt.Texts(), open.Get())
	}
	page.Set(0)
	tt.Frame()
	tt.Frame()
	if len(seen) != 0 {
		t.Fatalf("同值 Set0 不应回调: %v", seen)
	}
	page.Set(1)
	tt.Frame()
	tt.Frame()
	if !slices.Equal(seen, []int{1}) || !tt.HasText("2/3") {
		t.Fatalf("Set1 应回调一次1并显示2/3: seen=%v texts=%q", seen, tt.Texts())
	}
	page.Set(1)
	tt.Frame()
	if !slices.Equal(seen, []int{1}) {
		t.Fatalf("再次同值 Set1 不应回调: %v", seen)
	}
	page.Set(5)
	tt.Frame()
	tt.Frame()
	if !slices.Equal(seen, []int{1, 2}) {
		t.Fatalf("Set5 应按有效页钳制为2回调一次: %v", seen)
	}
	page.Set(2)
	tt.Frame()
	if !slices.Equal(seen, []int{1, 2}) {
		t.Fatalf("Set2 与当前有效页2相同不应回调: %v", seen)
	}
	page.Set(-3)
	tt.Frame()
	tt.Frame()
	if !slices.Equal(seen, []int{1, 2, 0}) {
		t.Fatalf("Set-3 应按有效页钳制为0回调一次: %v", seen)
	}
	tt.Advance(400 * time.Millisecond)
	tt.Frame()

	// PageView 触摸翻页：390宽，从330滑到60超过半宽，应进入 page1。
	tt.FingerDown(ui.Point{X: 330, Y: 200})
	tt.FingerMove(ui.Point{X: 60, Y: 200})
	tt.FingerUp(ui.Point{X: 60, Y: 200})
	tt.Frame()
	if page.Get() != 1 || !slices.Equal(seen, []int{1, 2, 0, 1}) || !tt.HasText("2/3") {
		t.Fatalf("左滑触摸翻页应 page1 并回调1: page=%d seen=%v texts=%q", page.Get(), seen, tt.Texts())
	}
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	tt.FingerDown(ui.Point{X: 60, Y: 200})
	tt.FingerMove(ui.Point{X: 330, Y: 200})
	tt.FingerUp(ui.Point{X: 330, Y: 200})
	tt.Frame()
	if page.Get() != 0 || !slices.Equal(seen, []int{1, 2, 0, 1, 0}) || !tt.HasText("1/3") {
		t.Fatalf("右滑触摸回页应 page0 并回调0: page=%d seen=%v texts=%q", page.Get(), seen, tt.Texts())
	}
	if closed != 0 || !open.Get() {
		t.Fatalf("滑动翻页不应关闭查看层: closed=%d open=%v", closed, open.Get())
	}

	nilOpen := ui.NewSignal(true)
	nilPage := ui.NewSignal(0)
	nilTT := ui.NewTester(func() {
		Apply(Light())
		ImageViewer(nilOpen, nilPage, 2, func(i int) { ui.Textf("图片 %d", i+1) },
			ImageViewerOnIndexChange(nil))
	}, 390, 400)
	defer nilTT.Close()
	nilTT.Frame()
	nilTT.Frame()
	if !nilTT.HasText("1/2") {
		t.Fatalf("nil 回调初始应显示1/2: %q", nilTT.Texts())
	}
	nilPage.Set(1)
	nilTT.Frame()
	nilTT.Frame()
	if !nilTT.HasText("2/2") || !nilOpen.Get() {
		t.Fatalf("ImageViewerOnIndexChange(nil) 不应阻断默认翻页: texts=%q open=%v", nilTT.Texts(), nilOpen.Get())
	}
}
