package antmobile

import (
	"bytes"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	uiuxTabsAutoScrollItems = []string{
		"选项一", "选项二", "选项三", "选项四", "选项五",
		"选项六", "选项七", "选项八", "选项九", "选项十",
	}
	uiuxTabsAutoScrollContents = []string{
		"内容一", "内容二", "内容三", "内容四", "内容五",
		"内容六", "内容七", "内容八", "内容九", "内容十",
	}
)

// uiuxTabsSettle 跑帧直到 Tabs 的墨条/滚动/遮罩弹簧停稳且无残留 timer 或帧请求。
func uiuxTabsSettle(t *testing.T, tt *ui.Tester) {
	t.Helper()
	tt.Frame()
	for i := 0; i < 360; i++ {
		if !tt.Animating() && tt.Timers() == 0 && !tt.FrameRequested() {
			tt.Frame()
			if !tt.Animating() && tt.Timers() == 0 && !tt.FrameRequested() {
				return
			}
		}
		tt.Advance(16 * time.Millisecond)
	}
	t.Fatalf("Tabs 未停稳: anim=%v frame=%v timers=%d", tt.Animating(), tt.FrameRequested(), tt.Timers())
}

// uiuxTabsAssertRest 断言 Tabs 静止后不残留动画、帧请求或 timer。
func uiuxTabsAssertRest(t *testing.T, tt *ui.Tester, stage string) {
	t.Helper()
	if tt.Animating() || tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("%s: 静止后仍残留动画/帧/timer: anim=%v frame=%v timers=%d",
			stage, tt.Animating(), tt.FrameRequested(), tt.Timers())
	}
	if d, ok := tt.NextTimer(); ok {
		t.Fatalf("%s: 静止后仍排定定时器 %v", stage, d)
	}
}

func uiuxTabsTabBounds(t *testing.T, tt *ui.Tester, label string) ui.Rect {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleTab, label)
	if !ok {
		t.Fatalf("找不到 RoleTab %q", label)
	}
	return info.Bounds
}

func uiuxTabsInkCenter(t *testing.T, tt *ui.Tester, headerBottom int) float32 {
	t.Helper()
	minX, maxX, w := uiuxMobileTabsInk(tt, headerBottom)
	if w == 0 {
		t.Fatalf("找不到主色墨条: headerBottom=%d", headerBottom)
	}
	return float32(minX+maxX+1) / 2
}

// TestUIUXMobileTabsAutoScrollDefaultAndTrue 验证未传 TabsAutoScroll 与显式
// TabsAutoScroll(true) 保持旧行为：切到靠后页签后横向滚动把选中项居中、
// 墨条跟随、内容/OnChange/选中语义正常。
func TestUIUXMobileTabsAutoScrollDefaultAndTrue(t *testing.T) {
	for _, tc := range []struct {
		name string
		set  bool
	}{
		{"default", false},
		{"explicit true", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cur := ui.NewSignal(0)
			changed := -1
			opts := []TabsOption{
				TabsOnChange(func(i int) { changed = i }),
				TabsContent(func(i int) { ui.Text(uiuxTabsAutoScrollContents[i]) }),
			}
			if tc.set {
				opts = append(opts, TabsAutoScroll(true))
			}
			tt := ui.NewTester(func() {
				Apply(Light())
				ui.Column().Style(s.Width(s.Fill)).Children(func() {
					Tabs(cur, uiuxTabsAutoScrollItems, opts...)
				})
			}, 390, 180)
			defer tt.Close()
			uiuxTabsSettle(t, tt)

			tab0 := uiuxTabsTabBounds(t, tt, "选项一")
			if math.Abs(float64(tab0.X)) > 1 {
				t.Fatalf("初始 scroll X 应为 0（选项一 X=%.2f）", tab0.X)
			}
			if !tt.HasText("内容一") || changed != -1 {
				t.Fatalf("初始内容/OnChange 异常: texts=%v changed=%d", tt.Texts(), changed)
			}
			// 点击当前可见页签：OnChange 仍正常；选项三的居中目标被左边界
			// 钳到 0，不改变初始 scroll X。
			if err := tt.Click("选项三"); err != nil {
				t.Fatalf("点击可见页签选项三失败: %v", err)
			}
			uiuxTabsSettle(t, tt)
			if cur.Get() != 2 || changed != 2 || !tt.HasText("内容三") {
				t.Fatalf("点击可见页签后 cur=%d changed=%d texts=%v", cur.Get(), changed, tt.Texts())
			}
			ref0 := uiuxTabsTabBounds(t, tt, "选项五")
			if ref0.W <= 0 {
				t.Fatalf("初始参考页签选项五不可见: %+v", ref0)
			}

			cur.Set(6)
			uiuxTabsSettle(t, tt)

			ref1 := uiuxTabsTabBounds(t, tt, "选项五")
			scrollX := ref0.X - ref1.X
			t.Logf("%s: ref0.X=%.2f ref1.X=%.2f scrollX=%.2f", tc.name, ref0.X, ref1.X, scrollX)
			if scrollX < 100 {
				t.Fatalf("切到靠后页签应自动横向滚动: scrollX=%.2f ref0=%+v ref1=%+v", scrollX, ref0, ref1)
			}
			// 外部改选中信号不调用 OnChange（既有语义），changed 仍为点击值 2。
			if cur.Get() != 6 || changed != 2 {
				t.Fatalf("切到选项七后 cur=%d changed=%d，want 6/2", cur.Get(), changed)
			}
			if !tt.HasText("内容七") || tt.HasText("内容一") {
				t.Fatalf("内容面板应只显示选项七: %v", tt.Texts())
			}
			info, ok := tt.AccessByRole(ui.RoleTab, "选项七")
			if !ok || !info.Selected {
				t.Fatalf("选项七应为 selected tab: ok=%v info=%+v", ok, info)
			}
			sel := uiuxTabsTabBounds(t, tt, "选项七")
			if sel.W <= 0 {
				t.Fatalf("自动滚动后选中页签应可见: %+v", sel)
			}
			if math.Abs(float64(sel.Center().X-195)) > 2 {
				t.Fatalf("选中页签应滚动到视口居中: centerX=%.2f sel=%+v", sel.Center().X, sel)
			}
			inkCenter := uiuxTabsInkCenter(t, tt, int(sel.Y+sel.H))
			t.Logf("%s: sel=%+v inkCenter=%.2f", tc.name, sel, inkCenter)
			if math.Abs(float64(inkCenter-sel.Center().X)) > 2.5 {
				t.Fatalf("墨条应跟随居中后的选中页签: inkCenter=%.2f selCenter=%.2f", inkCenter, sel.Center().X)
			}
			uiuxTabsAssertRest(t, tt, "默认/true 选中居中后")
		})
	}
}

// TestUIUXMobileTabsAutoScrollDefaultPixelSame 验证未传选项与显式
// TabsAutoScroll(true) 的渲染逐像素一致（默认自动滚动行为完全不变）。
func TestUIUXMobileTabsAutoScrollDefaultPixelSame(t *testing.T) {
	newTT := func(opts ...TabsOption) (*ui.Tester, *ui.Signal[int]) {
		cur := ui.NewSignal(0)
		all := []TabsOption{
			TabsContent(func(i int) { ui.Text(uiuxTabsAutoScrollContents[i]) }),
		}
		all = append(all, opts...)
		return ui.NewTester(func() {
			Apply(Light())
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				Tabs(cur, uiuxTabsAutoScrollItems, all...)
			})
		}, 390, 180), cur
	}
	base, baseCur := newTT()
	defer base.Close()
	explicit, explicitCur := newTT(TabsAutoScroll(true))
	defer explicit.Close()
	uiuxTabsSettle(t, base)
	uiuxTabsSettle(t, explicit)
	baseCur.Set(6)
	explicitCur.Set(6)
	uiuxTabsSettle(t, base)
	uiuxTabsSettle(t, explicit)
	if !bytes.Equal(base.Image().Pix, explicit.Image().Pix) {
		t.Fatal("未传 TabsAutoScroll 应与 TabsAutoScroll(true) 逐像素一致（旧默认行为不变）")
	}
}

// TestUIUXMobileTabsAutoScrollFalseSelectionKeyboardManual 对齐上游
// tabs.js: autoScroll=false 只拦截 fromMutation=true 的滚动；选中/键盘切换
// 仍自动居中（fromMutation=false），手动滚轮/拖动横向滚动仍改变 scroll X。
func TestUIUXMobileTabsAutoScrollFalseSelectionKeyboardManual(t *testing.T) {
	// 12 个页签留出足够滚动余量，键盘从选项七右移到选项九仍可继续居中。
	items := append(append([]string{}, uiuxTabsAutoScrollItems...), "选项十一", "选项十二")
	contents := append(append([]string{}, uiuxTabsAutoScrollContents...), "内容十一", "内容十二")
	cur := ui.NewSignal(0)
	changed := -1
	tt := ui.NewTester(func() {
		Apply(Light())
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			Tabs(cur, items,
				TabsAutoScroll(false),
				TabsOnChange(func(i int) { changed = i }),
				TabsContent(func(i int) { ui.Text(contents[i]) }),
			)
		})
	}, 390, 180)
	defer tt.Close()
	uiuxTabsSettle(t, tt)

	ref0 := uiuxTabsTabBounds(t, tt, "选项五")
	if ref0.W <= 0 {
		t.Fatalf("初始参考页签选项五不可见: %+v", ref0)
	}
	// 点击当前可见页签仍正常。
	if err := tt.Click("选项三"); err != nil {
		t.Fatalf("点击可见页签选项三失败: %v", err)
	}
	uiuxTabsSettle(t, tt)
	if cur.Get() != 2 || changed != 2 || !tt.HasText("内容三") {
		t.Fatalf("点击可见页签后 cur=%d changed=%d texts=%v", cur.Get(), changed, tt.Texts())
	}

	// 选中变化仍自动居中（autoScroll=false 不拦 selected 变化）。
	cur.Set(6)
	uiuxTabsSettle(t, tt)
	ref6 := uiuxTabsTabBounds(t, tt, "选项五")
	scrollX := ref0.X - ref6.X
	t.Logf("false selected=6: ref0.X=%.2f ref6.X=%.2f scrollX=%.2f", ref0.X, ref6.X, scrollX)
	if scrollX < 100 {
		t.Fatalf("autoScroll=false 仍应响应选中变化自动滚动: scrollX=%.2f", scrollX)
	}
	// 外部改选中信号不触发 OnChange（既有语义），changed 仍为点击选项三的 2。
	if cur.Get() != 6 || changed != 2 {
		t.Fatalf("选中后 cur=%d changed=%d，want 6/2", cur.Get(), changed)
	}
	sel := uiuxTabsTabBounds(t, tt, "选项七")
	if sel.W <= 0 || math.Abs(float64(sel.Center().X-195)) > 2 {
		t.Fatalf("选中页签应可见并居中: %+v center=%.2f", sel, sel.Center().X)
	}
	if !tt.HasText("内容七") || tt.HasText("内容一") {
		t.Fatalf("选中变化后内容面板异常: %v", tt.Texts())
	}
	info, ok := tt.AccessByRole(ui.RoleTab, "选项七")
	if !ok || !info.Selected {
		t.Fatalf("选项七应为 selected tab: ok=%v info=%+v", ok, info)
	}
	inkCenter := uiuxTabsInkCenter(t, tt, int(sel.Y+sel.H))
	if math.Abs(float64(inkCenter-sel.Center().X)) > 2.5 {
		t.Fatalf("选中后墨条应跟随: inkCenter=%.2f selCenter=%.2f", inkCenter, sel.Center().X)
	}
	uiuxTabsAssertRest(t, tt, "false 选中后")

	// 键盘右移两步 6 -> 7 -> 8：仍应自动滚动、聚焦/选中/内容/墨条更新。
	if err := tt.Focus("选项七"); err != nil {
		t.Fatalf("聚焦选项七失败: %v", err)
	}
	uiuxTabsSettle(t, tt)
	x6Before := uiuxTabsTabBounds(t, tt, "选项七").X
	tt.Key(0, ui.KeyRight)
	uiuxTabsSettle(t, tt)
	if cur.Get() != 7 || changed != 7 {
		t.Fatalf("右方向键一次后 cur=%d changed=%d，want 7", cur.Get(), changed)
	}
	if !tt.Focused("选项八") {
		t.Fatal("右方向键一次后焦点应在选项八")
	}
	if !tt.HasText("内容八") || tt.HasText("内容七") {
		t.Fatalf("右方向键一次后内容应为内容八: %v", tt.Texts())
	}
	x6After := uiuxTabsTabBounds(t, tt, "选项七").X
	t.Logf("false keyboard 6->7: x6Before=%.2f x6After=%.2f delta=%.2f", x6Before, x6After, x6Before-x6After)
	if x6Before-x6After < 20 {
		t.Fatalf("键盘选中变化仍应自动滚动: x6Before=%.2f x6After=%.2f", x6Before, x6After)
	}
	sel7 := uiuxTabsTabBounds(t, tt, "选项八")
	if sel7.W <= 0 {
		t.Fatalf("键盘切到选项八后应可见: %+v", sel7)
	}
	ink7 := uiuxTabsInkCenter(t, tt, int(sel7.Y+sel7.H))
	if math.Abs(float64(ink7-sel7.Center().X)) > 2.5 {
		t.Fatalf("键盘切到选项八后墨条应跟随: ink=%.2f selCenter=%.2f", ink7, sel7.Center().X)
	}

	x7Before := uiuxTabsTabBounds(t, tt, "选项八").X
	tt.Key(0, ui.KeyRight)
	uiuxTabsSettle(t, tt)
	if cur.Get() != 8 || changed != 8 {
		t.Fatalf("右方向键两次后 cur=%d changed=%d，want 8", cur.Get(), changed)
	}
	if !tt.Focused("选项九") {
		t.Fatal("右方向键两次后焦点应在选项九")
	}
	if !tt.HasText("内容九") || tt.HasText("内容八") {
		t.Fatalf("右方向键两次后内容应为内容九: %v", tt.Texts())
	}
	x7After := uiuxTabsTabBounds(t, tt, "选项八").X
	t.Logf("false keyboard 7->8: x7Before=%.2f x7After=%.2f delta=%.2f", x7Before, x7After, x7Before-x7After)
	if x7Before-x7After < 20 {
		t.Fatalf("第二次键盘右移仍应自动滚动: x7Before=%.2f x7After=%.2f", x7Before, x7After)
	}
	sel8 := uiuxTabsTabBounds(t, tt, "选项九")
	if sel8.W <= 0 {
		t.Fatalf("键盘切到选项九后应可见: %+v", sel8)
	}
	ink8 := uiuxTabsInkCenter(t, tt, int(sel8.Y+sel8.H))
	if math.Abs(float64(ink8-sel8.Center().X)) > 2.5 {
		t.Fatalf("键盘切到选项九后墨条应跟随: ink=%.2f selCenter=%.2f", ink8, sel8.Center().X)
	}
	uiuxTabsAssertRest(t, tt, "false 键盘切页后")

	// 回到中段选中项后手动滚轮横向滚动：应改变 scroll X，选中/内容不变，
	// 墨条仍贴住手动滚动后的选中页签。
	cur.Set(6)
	uiuxTabsSettle(t, tt)
	beforeWheel := uiuxTabsTabBounds(t, tt, "选项七")
	if math.Abs(float64(beforeWheel.Center().X-195)) > 2 {
		t.Fatalf("回到选项七应重新居中: %+v center=%.2f", beforeWheel, beforeWheel.Center().X)
	}
	tt.Scroll(ui.Point{X: 195, Y: 20}, 60, 0)
	uiuxTabsSettle(t, tt)
	afterWheel := uiuxTabsTabBounds(t, tt, "选项七")
	t.Logf("false manual wheel: before.X=%.2f after.X=%.2f delta=%.2f", beforeWheel.X, afterWheel.X, beforeWheel.X-afterWheel.X)
	if beforeWheel.X-afterWheel.X < 10 {
		t.Fatalf("手动横向滚轮应改变 scroll X: beforeX=%.2f afterX=%.2f", beforeWheel.X, afterWheel.X)
	}
	if cur.Get() != 6 || changed != 8 || !tt.HasText("内容七") || tt.HasText("内容八") {
		t.Fatalf("手动滚动不应改选中/内容: cur=%d changed=%d texts=%v", cur.Get(), changed, tt.Texts())
	}
	afterInk := uiuxTabsInkCenter(t, tt, int(afterWheel.Y+afterWheel.H))
	if math.Abs(float64(afterInk-afterWheel.Center().X)) > 2.5 {
		t.Fatalf("手动滚动后墨条仍应贴住选中页签: ink=%.2f selCenter=%.2f", afterInk, afterWheel.Center().X)
	}
	// 反向手动滚轮也应生效。
	tt.Scroll(ui.Point{X: 195, Y: 20}, -120, 0)
	uiuxTabsSettle(t, tt)
	backWheel := uiuxTabsTabBounds(t, tt, "选项七")
	t.Logf("false manual wheel back: X=%.2f", backWheel.X)
	if backWheel.X-afterWheel.X < 10 {
		t.Fatalf("反向手动横向滚轮应改变 scroll X: afterX=%.2f backX=%.2f", afterWheel.X, backWheel.X)
	}
	if cur.Get() != 6 || changed != 8 || !tt.HasText("内容七") {
		t.Fatalf("反向手动滚动不应改选中/内容: cur=%d changed=%d texts=%v", cur.Get(), changed, tt.Texts())
	}
	// 手指横向拖动同样可手动滚动页签行（不依赖 autoScroll）。
	beforeDrag := uiuxTabsTabBounds(t, tt, "选项七")
	tt.FingerDown(ui.Point{X: 300, Y: 20})
	tt.Advance(16 * time.Millisecond)
	tt.FingerMove(ui.Point{X: 280, Y: 20})
	tt.Advance(16 * time.Millisecond)
	tt.FingerMove(ui.Point{X: 220, Y: 20})
	tt.Advance(16 * time.Millisecond)
	tt.FingerMove(ui.Point{X: 200, Y: 20})
	tt.Frame()
	tt.FingerUp(ui.Point{X: 200, Y: 20})
	uiuxTabsSettle(t, tt)
	afterDrag := uiuxTabsTabBounds(t, tt, "选项七")
	t.Logf("false manual drag: before.X=%.2f after.X=%.2f", beforeDrag.X, afterDrag.X)
	if beforeDrag.X-afterDrag.X < 20 {
		t.Fatalf("手动拖动应改变 scroll X: beforeX=%.2f afterX=%.2f", beforeDrag.X, afterDrag.X)
	}
	if cur.Get() != 6 || changed != 8 || !tt.HasText("内容七") {
		t.Fatalf("手动拖动不应改选中/内容: cur=%d changed=%d texts=%v", cur.Get(), changed, tt.Texts())
	}
	dragInk := uiuxTabsInkCenter(t, tt, int(afterDrag.Y+afterDrag.H))
	if math.Abs(float64(dragInk-afterDrag.Center().X)) > 2.5 {
		t.Fatalf("手动拖动后墨条仍应贴住选中页签: ink=%.2f selCenter=%.2f", dragInk, afterDrag.Center().X)
	}
	uiuxTabsAssertRest(t, tt, "false 手动滚动后")
}

// TestUIUXMobileTabsAutoScrollFalseHeaderMutation 对齐上游 tabs.js 的
// useMutationEffect/fromMutation 分支：autoScroll=false 时 header 宽度或富标题
// 内容变化只更新布局/墨条，保持 scroll X 且不触发 OnChange；默认/true 时同一
// 变化仍会重新定位。初始 active 靠后页仍按首帧定位；resize 另见独立用例。
func TestUIUXMobileTabsAutoScrollFalseHeaderMutation(t *testing.T) {
	type fixture struct {
		tt      *ui.Tester
		cur     *ui.Signal[int]
		changed *int
		titles  []*ui.Signal[string]
	}
	newFixture := func(auto bool) *fixture {
		f := &fixture{cur: ui.NewSignal(8), changed: new(int)}
		*f.changed = -1
		for range uiuxTabsAutoScrollItems {
			f.titles = append(f.titles, ui.NewSignal("标题"))
		}
		opts := []TabsOption{
			TabsTitleContent(func(i int) ui.Element { return ui.Text(f.titles[i]) }),
			TabsOnChange(func(i int) { *f.changed = i }),
			TabsContent(func(i int) { ui.Text(uiuxTabsAutoScrollContents[i]) }),
		}
		if auto {
			opts = append(opts, TabsAutoScroll(true))
		} else {
			opts = append(opts, TabsAutoScroll(false))
		}
		f.tt = ui.NewTester(func() {
			Apply(Light())
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				Tabs(f.cur, uiuxTabsAutoScrollItems, opts...)
			})
		}, 390, 180)
		return f
	}

	t.Run("false mutation keeps scroll", func(t *testing.T) {
		f := newFixture(false)
		defer f.tt.Close()
		uiuxTabsSettle(t, f.tt)
		sel0 := uiuxTabsTabBounds(t, f.tt, "选项九")
		t.Logf("false init selected=8: sel=%+v", sel0)
		if sel0.W <= 0 || f.cur.Get() != 8 || *f.changed != -1 {
			t.Fatalf("初始靠后页应定位且选中/OnChange 正常: sel=%+v cur=%d changed=%d", sel0, f.cur.Get(), *f.changed)
		}
		if !f.tt.HasText("内容九") || f.tt.HasText("内容一") {
			t.Fatalf("初始内容应显示内容九: %v", f.tt.Texts())
		}
		info, ok := f.tt.AccessByRole(ui.RoleTab, "选项九")
		if !ok || !info.Selected {
			t.Fatalf("选项九应为 selected tab: ok=%v info=%+v", ok, info)
		}
		ink0Min, ink0Max, ink0W := uiuxMobileTabsInk(f.tt, int(sel0.Y+sel0.H))
		t.Logf("false init ink: min=%d max=%d w=%d", ink0Min, ink0Max, ink0W)

		// 仅改变选中项之后的页签标题（idx9）：selected 及之前各页的布局位置
		// 不变，只有 maxScroll 增大；true 会重新 ScrollTo，false 必须保持 X。
		f.titles[9].Set("非常长的页签标题内容")
		uiuxTabsSettle(t, f.tt)
		sel1 := uiuxTabsTabBounds(t, f.tt, "选项九")
		t.Logf("false after later title grows: sel=%+v", sel1)
		if math.Abs(float64(sel1.X-sel0.X)) > 0.5 {
			t.Fatalf("autoScroll=false 时 header 宽度变化不应改 scroll X: X %.2f -> %.2f", sel0.X, sel1.X)
		}
		if f.cur.Get() != 8 || *f.changed != -1 {
			t.Fatalf("header 内容变化不应改选中/触发 OnChange: cur=%d changed=%d", f.cur.Get(), *f.changed)
		}
		if !f.tt.HasText("内容九") || f.tt.HasText("内容十") {
			t.Fatalf("header 内容变化不应改当前页内容: %v", f.tt.Texts())
		}
		uiuxTabsAssertRest(t, f.tt, "false 后续标题变长后")

		// 选中页签自身标题变长：保持 scroll X，但墨条宽度应随新标题测量更新
		//（上游 animate 的墨条 start 不受 autoScroll 限制）。
		f.titles[8].Set("选中页很长的富标题")
		uiuxTabsSettle(t, f.tt)
		sel2 := uiuxTabsTabBounds(t, f.tt, "选项九")
		ink2Min, ink2Max, ink2W := uiuxMobileTabsInk(f.tt, int(sel2.Y+sel2.H))
		t.Logf("false after selected title grows: sel=%+v ink min=%d max=%d w=%d (before min=%d max=%d w=%d)",
			sel2, ink2Min, ink2Max, ink2W, ink0Min, ink0Max, ink0W)
		if math.Abs(float64(sel2.X-sel0.X)) > 0.5 {
			t.Fatalf("autoScroll=false 时选中标题变长仍应保持 scroll X: X %.2f -> %.2f", sel0.X, sel2.X)
		}
		if sel2.W <= 0 {
			t.Fatalf("选中页签仍应可见: %+v", sel2)
		}
		if ink2W <= ink0W+30 {
			t.Fatalf("标题变长后墨条应随测量变宽: beforeW=%d afterW=%d", ink0W, ink2W)
		}
		info2, ok2 := f.tt.AccessByRole(ui.RoleTab, "选项九")
		if !ok2 || !info2.Selected || f.cur.Get() != 8 || *f.changed != -1 {
			t.Fatalf("选中标题变化后选中/OnChange 异常: ok=%v info=%+v cur=%d changed=%d", ok2, info2, f.cur.Get(), *f.changed)
		}
		if !f.tt.HasText("内容九") {
			t.Fatalf("选中标题变化后当前页内容异常: %v", f.tt.Texts())
		}
		uiuxTabsAssertRest(t, f.tt, "false 选中标题变长后")
	})

	t.Run("true mutation still scrolls", func(t *testing.T) {
		f := newFixture(true)
		defer f.tt.Close()
		uiuxTabsSettle(t, f.tt)
		sel0 := uiuxTabsTabBounds(t, f.tt, "选项九")
		if sel0.W <= 0 {
			t.Fatalf("初始选中页应可见: %+v", sel0)
		}
		f.titles[9].Set("非常长的页签标题内容")
		uiuxTabsSettle(t, f.tt)
		sel1 := uiuxTabsTabBounds(t, f.tt, "选项九")
		t.Logf("true after later title grows: sel0=%+v sel1=%+v", sel0, sel1)
		if sel0.X-sel1.X < 50 {
			t.Fatalf("autoScroll=true 时 header 宽度变化应重新滚动定位: X %.2f -> %.2f", sel0.X, sel1.X)
		}
		if sel1.W <= 0 || math.Abs(float64(sel1.Center().X-195)) > 2 {
			t.Fatalf("重新定位后选中页签应居中可见: %+v center=%.2f", sel1, sel1.Center().X)
		}
		inkCenter := uiuxTabsInkCenter(t, f.tt, int(sel1.Y+sel1.H))
		if math.Abs(float64(inkCenter-sel1.Center().X)) > 2.5 {
			t.Fatalf("重新定位后墨条应跟随: ink=%.2f selCenter=%.2f", inkCenter, sel1.Center().X)
		}
		if f.cur.Get() != 8 || *f.changed != -1 || !f.tt.HasText("内容九") {
			t.Fatalf("header 内容变化不应改选中/内容/OnChange: cur=%d changed=%d texts=%v", f.cur.Get(), *f.changed, f.tt.Texts())
		}
	})
}

// TestUIUXMobileTabsAutoScrollFalseResize 对齐上游 useResizeEffect 的
// fromMutation=false animate：autoScroll=false 时容器 resize 仍会重新居中。
func TestUIUXMobileTabsAutoScrollFalseResize(t *testing.T) {
	cur := ui.NewSignal(8)
	changed := -1
	tt := ui.NewTester(func() {
		Apply(Light())
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			Tabs(cur, uiuxTabsAutoScrollItems,
				TabsAutoScroll(false),
				TabsOnChange(func(i int) { changed = i }),
				TabsContent(func(i int) { ui.Text(uiuxTabsAutoScrollContents[i]) }),
			)
		})
	}, 390, 180)
	defer tt.Close()
	uiuxTabsSettle(t, tt)
	before := uiuxTabsTabBounds(t, tt, "选项九")
	t.Logf("false resize before: %+v", before)
	if before.W <= 0 || cur.Get() != 8 || changed != -1 {
		t.Fatalf("初始靠后页应定位: %+v cur=%d changed=%d", before, cur.Get(), changed)
	}
	tt.Resize(300, 180)
	uiuxTabsSettle(t, tt)
	after := uiuxTabsTabBounds(t, tt, "选项九")
	t.Logf("false resize after 300: %+v", after)
	if after.W <= 0 {
		t.Fatalf("resize 后选中页仍应可见: %+v", after)
	}
	if before.X-after.X < 40 {
		t.Fatalf("autoScroll=false 时 resize 仍应重新自动滚动: X %.2f -> %.2f", before.X, after.X)
	}
	if cur.Get() != 8 || changed != -1 || !tt.HasText("内容九") || tt.HasText("内容八") {
		t.Fatalf("resize 不应改选中/内容/OnChange: cur=%d changed=%d texts=%v", cur.Get(), changed, tt.Texts())
	}
	info, ok := tt.AccessByRole(ui.RoleTab, "选项九")
	if !ok || !info.Selected {
		t.Fatalf("resize 后选项九仍应为 selected: ok=%v info=%+v", ok, info)
	}
	inkCenter := uiuxTabsInkCenter(t, tt, int(after.Y+after.H))
	if math.Abs(float64(inkCenter-after.Center().X)) > 2.5 {
		t.Fatalf("resize 后墨条应跟随: ink=%.2f selCenter=%.2f", inkCenter, after.Center().X)
	}
	uiuxTabsAssertRest(t, tt, "false resize 后")
}
