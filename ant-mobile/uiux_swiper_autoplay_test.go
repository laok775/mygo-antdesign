package antmobile

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func uiuxSwiperTimerNear(got, want time.Duration) bool {
	d := got - want
	if d < 0 {
		d = -d
	}
	return d <= 100*time.Millisecond
}

// TestUIUXMobileSwiperAutoplayInterval 对齐 antd-mobile swiper.js:
// autoplayInterval 默认3000ms可传（:26,:232-239 用 props.autoplayInterval），
// 向前每tick调 swipeNext（:233-237），loop时索引按 modulus 回绕。本地新增
// SwiperAutoplayInterval(time.Duration)，并用 NextTimer+真实 page 信号/
// OnChange 验证 1.2s 间隔下向前循环 0→1→2→0→1。
func TestUIUXMobileSwiperAutoplayInterval(t *testing.T) {
	page := ui.NewSignal(0)
	var changed []int
	tt := ui.NewTester(func() {
		Apply(Light())
		Swiper(page, 3, func(i int) { ui.Textf("第 %d 页", i+1) },
			SwiperAutoplay(true),
			SwiperAutoplayInterval(1200*time.Millisecond),
			SwiperLoop(true),
			SwiperOnChange(func(i int) { changed = append(changed, i) }))
	}, 390, 200)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	tt.SetLocale("zh-Hans")
	if page.Get() != 0 {
		t.Fatalf("初始页=%d want0", page.Get())
	}
	next, ok := tt.NextTimer()
	if !ok || !uiuxSwiperTimerNear(next, 1200*time.Millisecond) {
		t.Fatalf("自定义 autoplayInterval 1.2s未生效: next=%v ok=%v", next, ok)
	}
	want := []int{1, 2, 0, 1}
	for i, w := range want {
		// 固定多等20ms以覆盖 timer 到期，tick回调后重新排下一轮。
		tt.Advance(1220 * time.Millisecond)
		if got := page.Get(); got != w {
			t.Fatalf("tick%d page=%d want%d（序列应1→2→0→1）", i, got, w)
		}
		if n, ok := tt.NextTimer(); !ok || n <= 0 {
			t.Fatalf("tick%d后应继续排下一轮: next=%v ok=%v", i, n, ok)
		}
	}
	if len(changed) != len(want) {
		t.Fatalf("OnChange调用=%v want=%v", changed, want)
	}
	for i := range want {
		if changed[i] != want[i] {
			t.Fatalf("OnChange[%d]=%d want%d（全部=%v）", i, changed[i], want[i], changed)
		}
	}

	t.Run("non-positive-interval-falls-back-3s", func(t *testing.T) {
		page := ui.NewSignal(0)
		tt := ui.NewTester(func() {
			Apply(Light())
			Swiper(page, 3, func(i int) { ui.Textf("第 %d 页", i+1) },
				SwiperAutoplay(true),
				SwiperAutoplayInterval(0),
				SwiperLoop(true))
		}, 390, 200)
		defer tt.Close()
		tt.Frame()
		tt.Frame()
		tt.SetLocale("zh-Hans")
		next, ok := tt.NextTimer()
		if !ok || !uiuxSwiperTimerNear(next, swiperAutoplayInterval) {
			t.Fatalf("非正interval应回退默认3s: next=%v ok=%v", next, ok)
		}
	})
}

// TestUIUXMobileSwiperAutoplayNonLoopKeepsTimer 对齐 swiper.js:231-247：
// runTimeSwiper 在 timeout 后无条件续排；非loop时 swipeNext/swipePrev 通过
// swipeTo 的 bound 停在边界，并不退役 timer。因此 page 在末页保持2时
// 定时器仍存活，手动回0后下轮自动播放继续到1（旧本地在边界 return 停表）。
func TestUIUXMobileSwiperAutoplayNonLoopKeepsTimer(t *testing.T) {
	page := ui.NewSignal(1)
	tt := ui.NewTester(func() {
		Apply(Light())
		Swiper(page, 3, func(i int) { ui.Textf("第 %d 页", i+1) },
			SwiperAutoplay(true),
			SwiperAutoplayInterval(500*time.Millisecond),
			SwiperLoop(false))
	}, 390, 200)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	tt.SetLocale("zh-Hans")
	tt.Advance(600 * time.Millisecond)
	if got := page.Get(); got != 2 {
		t.Fatalf("非loop第一tick应从1到2: got%d", got)
	}
	if n, ok := tt.NextTimer(); !ok || n <= 0 {
		t.Fatalf("到末页后timer不应消失: next=%v ok=%v", n, ok)
	}
	tt.Advance(600 * time.Millisecond)
	if got := page.Get(); got != 2 {
		t.Fatalf("已到末页应保持2: got%d", got)
	}
	if n, ok := tt.NextTimer(); !ok || n <= 0 {
		t.Fatalf("末页tick后仍应续排: next=%v ok=%v", n, ok)
	}
	page.Set(0)
	tt.Frame()
	if n, ok := tt.NextTimer(); !ok || n <= 0 {
		t.Fatalf("手动回0不应丢失autoplay timer: next=%v ok=%v", n, ok)
	}
	tt.Advance(600 * time.Millisecond)
	if got := page.Get(); got != 1 {
		t.Fatalf("手动回0后timer仍应自动前进到1: got%d", got)
	}
}
