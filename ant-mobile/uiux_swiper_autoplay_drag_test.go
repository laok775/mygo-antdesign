package antmobile

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

const uiuxSwiperDragInterval = 800 * time.Millisecond

// uiuxSwiperDragTester 造一台 Light 390×140 的 Swiper：默认 3 页、autoplay=true、
// interval=800ms、loop=true、高度 120、关闭 indicator（避免指示器影响命中）。
func uiuxSwiperDragTester(t *testing.T, page *ui.Signal[int], count int, opts ...SwiperOption) *ui.Tester {
	t.Helper()
	return uiuxSwiperDragTesterWith(t, page, count, ui.TesterOptions{}, opts...)
}

func uiuxSwiperDragTesterWith(t *testing.T, page *ui.Signal[int], count int, o ui.TesterOptions, opts ...SwiperOption) *ui.Tester {
	t.Helper()
	all := []SwiperOption{
		SwiperAutoplay(true),
		SwiperAutoplayInterval(uiuxSwiperDragInterval),
		SwiperLoop(true),
		SwiperHeightDIP(120),
		SwiperIndicator(false),
	}
	all = append(all, opts...)
	tt := ui.NewTesterWith(func() {
		Apply(Light())
		Swiper(page, count, func(i int) {
			ui.Textf("第 %d 页", i+1)
		}, all...)
	}, 390, 140, o)
	tt.Frame()
	tt.Frame()
	tt.SetLocale("zh-Hans")
	return tt
}

// TestUIUXMobileSwiperAutoplayPausesWhilePressed 对齐 swiper.js:132-160,231-247：
// 手指按住并拖动期间 dragging=true 清掉 autoplay timeout，不应自动翻页；松手后
// dragging→false 的 effect 重跑，从松手起完整等待一个 interval 才下一次自动前进。
// 旧实现 schedule 不读拖动状态，按住 900ms(>800ms) 就会 0→1（此测试必失败）。
func TestUIUXMobileSwiperAutoplayPausesWhilePressed(t *testing.T) {
	page := ui.NewSignal(0)
	var changed []int
	tt := uiuxSwiperDragTester(t, page, 3, SwiperOnChange(func(i int) {
		changed = append(changed, i)
	}))
	defer tt.Close()

	if d, ok := tt.NextTimer(); !ok || !uiuxSwiperTimerNear(d, uiuxSwiperDragInterval) {
		t.Fatalf("autoplay 应按 800ms 排程: next=%v ok=%v", d, ok)
	}

	// 在 Swiper 页面上按下并左移 100px（未过半页），保持按住超过一个 interval。
	tt.PressButton(ui.Point{X: 300, Y: 60}, 0, 1)
	tt.MoveTo(ui.Point{X: 200, Y: 60})
	tt.Advance(900 * time.Millisecond)
	if got := page.Get(); got != 0 {
		t.Fatalf("按住拖动超过 800ms 不应自动翻页: page=%d want0（旧实现会 0→1）", got)
	}
	if len(changed) != 0 {
		t.Fatalf("按住拖动期间不应触发 OnChange: changed=%v", changed)
	}

	// 松手：位移不足半页且停住后速度为 0，应回弹留在第 0 页。
	tt.ReleaseButton(ui.Point{X: 200, Y: 60}, 0)
	if got := page.Get(); got != 0 {
		t.Fatalf("未过半页的拖动松手后应留在第 0 页: got=%d", got)
	}
	if d, ok := tt.NextTimer(); !ok || !uiuxSwiperTimerNear(d, uiuxSwiperDragInterval) {
		t.Fatalf("松手后应从完整 interval(800ms)重新起表: next=%v ok=%v", d, ok)
	}

	// 松手后不足一个 interval 不翻页；满一个 interval 才到下一页。
	tt.Advance(700 * time.Millisecond)
	if got := page.Get(); got != 0 {
		t.Fatalf("松手后 700ms(<800ms)不应翻页: got=%d want0", got)
	}
	tt.Advance(150 * time.Millisecond)
	if got := page.Get(); got != 1 {
		t.Fatalf("松手满 800ms 后应自动到第 1 页: got=%d want1", got)
	}
	if len(changed) != 1 || changed[0] != 1 {
		t.Fatalf("OnChange 应只回调一次到 1: changed=%v", changed)
	}
}

// TestUIUXMobileSwiperAutoplayPausesOnStationaryHold 按住不拖动时也不自动翻页：
// ObserveInput 看不到 PointerMove，按下即停表（MyGo PageView 的 drag.dragging
// 本就在 PointerPress 置真，mobile.go:142）；长按松手后同样整段重排。
func TestUIUXMobileSwiperAutoplayPausesOnStationaryHold(t *testing.T) {
	page := ui.NewSignal(0)
	tt := uiuxSwiperDragTester(t, page, 3)
	defer tt.Close()

	tt.PressButton(ui.Point{X: 200, Y: 60}, 0, 1)
	tt.Advance(900 * time.Millisecond)
	if got := page.Get(); got != 0 {
		t.Fatalf("按住不动超过 800ms 不应自动翻页: page=%d want0", got)
	}
	tt.ReleaseButton(ui.Point{X: 200, Y: 60}, 0)
	if d, ok := tt.NextTimer(); !ok || !uiuxSwiperTimerNear(d, uiuxSwiperDragInterval) {
		t.Fatalf("长按松手后应从完整 interval(800ms)重新起表: next=%v ok=%v", d, ok)
	}
	tt.Advance(700 * time.Millisecond)
	if got := page.Get(); got != 0 {
		t.Fatalf("长按松手后 700ms(<800ms)不应翻页: got=%d want0", got)
	}
	tt.Advance(150 * time.Millisecond)
	if got := page.Get(); got != 1 {
		t.Fatalf("长按松手满 800ms 后应自动到第 1 页: got=%d want1", got)
	}
}

// TestUIUXMobileSwiperAutoplayRestartsFullIntervalAfterDragChangesPage：
// 拖动换页（超过半页）后，旧的自动播放相位必须作废；下一步从松手起完整等一个
// interval，而不是沿用按下前已走的计时。旧实现在 400ms 处开始拖动，旧 tick 会
// 在松手后约 300ms 到达，提前把第 1 页翻到第 2 页。
func TestUIUXMobileSwiperAutoplayRestartsFullIntervalAfterDragChangesPage(t *testing.T) {
	page := ui.NewSignal(0)
	var changed []int
	tt := uiuxSwiperDragTester(t, page, 3, SwiperOnChange(func(i int) {
		changed = append(changed, i)
	}))
	defer tt.Close()

	// 让旧计时先走掉一半（400ms），再开始拖动。
	tt.Advance(400 * time.Millisecond)
	if got := page.Get(); got != 0 {
		t.Fatalf("400ms(<800ms)自动播放不应翻页: got=%d want0", got)
	}

	// 左移 240px，超过半页(195px)，松手换到第 1 页。
	tt.PressButton(ui.Point{X: 300, Y: 60}, 0, 1)
	tt.MoveTo(ui.Point{X: 60, Y: 60})
	tt.ReleaseButton(ui.Point{X: 60, Y: 60}, 0)
	if got := page.Get(); got != 1 {
		t.Fatalf("拖动超过半页松手后应换到第 1 页: got=%d texts=%q", got, tt.Texts())
	}
	if d, ok := tt.NextTimer(); !ok || !uiuxSwiperTimerNear(d, uiuxSwiperDragInterval) {
		t.Fatalf("拖动换页后下一步应从松手起完整等 800ms: next=%v ok=%v", d, ok)
	}

	// 松手后 500ms：若沿用旧相位（松手前已过 ~400ms），此刻旧 tick 已触发并翻到 2。
	tt.Advance(500 * time.Millisecond)
	if got := page.Get(); got != 1 {
		t.Fatalf("换页后 500ms(<800ms)不应沿用旧计时提前翻页: got=%d want1（旧实现会到 2）", got)
	}
	if len(changed) != 1 || changed[0] != 1 {
		t.Fatalf("松手换页只应回调 1: changed=%v", changed)
	}

	tt.Advance(350 * time.Millisecond)
	if got := page.Get(); got != 2 {
		t.Fatalf("换页松手满 800ms 后应自动到第 2 页: got=%d want2", got)
	}
	if len(changed) != 2 || changed[0] != 1 || changed[1] != 2 {
		t.Fatalf("OnChange 应为 [1 2]: changed=%v", changed)
	}
}

// TestUIUXMobileSwiperAutoplayNormalWithoutInput 未触碰时原有行为保留：
// 每 800ms 自动向前 0→1→2→0，OnChange 同步。
func TestUIUXMobileSwiperAutoplayNormalWithoutInput(t *testing.T) {
	page := ui.NewSignal(0)
	var changed []int
	tt := uiuxSwiperDragTester(t, page, 3, SwiperOnChange(func(i int) {
		changed = append(changed, i)
	}))
	defer tt.Close()

	want := []int{1, 2, 0}
	for i, w := range want {
		tt.Advance(820 * time.Millisecond)
		if got := page.Get(); got != w {
			t.Fatalf("tick%d 自动播放 page=%d want%d（序列应为 1→2→0）", i, got, w)
		}
		if d, ok := tt.NextTimer(); !ok || d <= 0 || d > uiuxSwiperDragInterval {
			t.Fatalf("tick%d 后应续排下一轮: next=%v ok=%v", i, d, ok)
		}
	}
	if len(changed) != len(want) {
		t.Fatalf("OnChange=%v want=%v", changed, want)
	}
	for i := range want {
		if changed[i] != want[i] {
			t.Fatalf("OnChange[%d]=%d want%d（全部=%v）", i, changed[i], want[i], changed)
		}
	}
}

// TestUIUXMobileSwiperAutoplayTapRestartsInterval 点击/轻触（未拖动）的取舍：
// 上游 useDrag 仅在 intentional 拖动后置 dragging，tap 不重置计时；本地
// ObserveInput 拿不到 PointerMove/拖动意图，按 MyGo PageView 的 dragging
// （按下即真）在按下时停表、松手后同样从完整 interval 起表。这里固定该行为。
func TestUIUXMobileSwiperAutoplayTapRestartsInterval(t *testing.T) {
	page := ui.NewSignal(0)
	tt := uiuxSwiperDragTester(t, page, 3)
	defer tt.Close()

	tt.Advance(400 * time.Millisecond)
	tt.ClickAt(ui.Point{X: 100, Y: 60})
	if got := page.Get(); got != 0 {
		t.Fatalf("轻触不应翻页: got=%d want0", got)
	}
	if d, ok := tt.NextTimer(); !ok || !uiuxSwiperTimerNear(d, uiuxSwiperDragInterval) {
		t.Fatalf("轻触松手后应重新从完整 800ms 起表(而非保留原剩余约 400ms): next=%v ok=%v", d, ok)
	}
	tt.Advance(700 * time.Millisecond)
	if got := page.Get(); got != 0 {
		t.Fatalf("轻触后 700ms(<800ms)不应翻页: got=%d want0", got)
	}
	tt.Advance(150 * time.Millisecond)
	if got := page.Get(); got != 1 {
		t.Fatalf("轻触松手满 800ms 后应到第 1 页: got=%d want1", got)
	}
}

// TestUIUXMobileSwiperAutoplayNoSchedule：autoplay=false、count=1、ReduceMotion
// 都不排 autoplay timer，也不自动翻页；ReduceMotion 关闭后恢复排程。
func TestUIUXMobileSwiperAutoplayNoSchedule(t *testing.T) {
	t.Run("autoplay-false", func(t *testing.T) {
		page := ui.NewSignal(0)
		tt := uiuxSwiperDragTester(t, page, 3, SwiperAutoplay(false))
		defer tt.Close()
		if d, ok := tt.NextTimer(); ok {
			t.Fatalf("autoplay=false 不应排程: next=%v ok=%v", d, ok)
		}
		tt.Advance(2 * time.Second)
		if got := page.Get(); got != 0 {
			t.Fatalf("autoplay=false 不应自动翻页: got=%d", got)
		}
	})

	t.Run("count-one", func(t *testing.T) {
		page := ui.NewSignal(0)
		tt := uiuxSwiperDragTester(t, page, 1)
		defer tt.Close()
		if d, ok := tt.NextTimer(); ok {
			t.Fatalf("count=1 不应排程: next=%v ok=%v", d, ok)
		}
		tt.Advance(2 * time.Second)
		if got := page.Get(); got != 0 {
			t.Fatalf("count=1 不应自动翻页: got=%d", got)
		}
	})

	t.Run("reduce-motion-initial", func(t *testing.T) {
		page := ui.NewSignal(0)
		tt := uiuxSwiperDragTesterWith(t, page, 3, ui.TesterOptions{ReduceMotion: true})
		defer tt.Close()
		if d, ok := tt.NextTimer(); ok {
			t.Fatalf("ReduceMotion 初始不应排程: next=%v ok=%v", d, ok)
		}
		tt.Advance(2 * time.Second)
		if got := page.Get(); got != 0 {
			t.Fatalf("ReduceMotion 不应自动翻页: got=%d", got)
		}
	})

	t.Run("reduce-motion-toggle", func(t *testing.T) {
		page := ui.NewSignal(0)
		tt := uiuxSwiperDragTester(t, page, 3)
		defer tt.Close()
		if _, ok := tt.NextTimer(); !ok {
			t.Fatal("正常模式应已排程 autoplay timer")
		}
		tt.SetReduceMotion(true)
		tt.Frame()
		if d, ok := tt.NextTimer(); ok {
			t.Fatalf("ReduceMotion=true 应取消待触发 timer: next=%v ok=%v", d, ok)
		}
		tt.Advance(2 * time.Second)
		if got := page.Get(); got != 0 {
			t.Fatalf("ReduceMotion 下按住/不按住都不应自动翻页: got=%d", got)
		}
		tt.SetReduceMotion(false)
		tt.Frame()
		if d, ok := tt.NextTimer(); !ok || !uiuxSwiperTimerNear(d, uiuxSwiperDragInterval) {
			t.Fatalf("ReduceMotion 关闭后应恢复完整 interval 排程: next=%v ok=%v", d, ok)
		}
		tt.Advance(820 * time.Millisecond)
		if got := page.Get(); got != 1 {
			t.Fatalf("ReduceMotion 关闭后应恢复自动播放: got=%d want1", got)
		}
	})
}

// TestUIUXMobileSwiperAutoplayCancelRestartsInterval：系统收回按压
// （PointerCancel / Canceled）也按松手结束暂停并从完整 interval 重排，避免
// autoplay 永久停表。用鼠标 PressButton+MoveTo+CancelPress 发取消：MyGo 的
// 触摸 pan 在 FingerCancel 时当前还会自行提交翻页（与 autoplay 无关），故不
// 用触摸取消来断言 page 不变。
func TestUIUXMobileSwiperAutoplayCancelRestartsInterval(t *testing.T) {
	page := ui.NewSignal(0)
	tt := uiuxSwiperDragTester(t, page, 3)
	defer tt.Close()

	tt.PressButton(ui.Point{X: 300, Y: 60}, 0, 1)
	tt.MoveTo(ui.Point{X: 240, Y: 60})
	tt.MoveTo(ui.Point{X: 200, Y: 60})
	tt.Advance(900 * time.Millisecond)
	if got := page.Get(); got != 0 {
		t.Fatalf("按住拖动超过 800ms 不应自动翻页: page=%d want0", got)
	}
	tt.CancelPress()
	if got := page.Get(); got != 0 {
		t.Fatalf("取消手势不应翻页: got=%d want0", got)
	}
	if d, ok := tt.NextTimer(); !ok || !uiuxSwiperTimerNear(d, uiuxSwiperDragInterval) {
		t.Fatalf("PointerCancel 后应重新从完整 interval 起表: next=%v ok=%v", d, ok)
	}
	tt.Advance(700 * time.Millisecond)
	if got := page.Get(); got != 0 {
		t.Fatalf("取消后 700ms(<800ms)不应翻页: got=%d want0", got)
	}
	tt.Advance(150 * time.Millisecond)
	if got := page.Get(); got != 1 {
		t.Fatalf("取消满 800ms 后应恢复自动播放到第 1 页: got=%d want1", got)
	}
}
