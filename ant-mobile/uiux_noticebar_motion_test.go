package antmobile

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// TestUIUXMobileNoticeBarScrollDurations 对齐 antd-mobile notice-bar.js:
//   - 默认 delay 2000ms、speed 50px/s（:13-14）；
//   - 首轮 translateX(0)→-textWidth，distance=textWidth（:46,:53）；
//   - 后续先瞬移到 containerWidth，再滚到 -textWidth，
//     distance=containerWidth+textWidth（:50-52,:53）；
//   - 每段 transitionDuration = Math.round(distance / speed)s（:55），
//     即四舍五入到整秒，而不是保留小数秒。
//
// 测试用 Tester.NextTimer 读取真实排定的下一轮定时器：旧的精确线速
// 给出 32.368s/39.168s 与 13.768s/20.584s，必须变成上游整秒。
func TestUIUXMobileNoticeBarScrollDurations(t *testing.T) {
	for _, tc := range []struct {
		name  string
		text  string
		first time.Duration
		next  time.Duration
	}{
		{
			"repeat12",
			strings.Repeat("很长的活动公告内容", 12),
			32 * time.Second,
			39 * time.Second,
		},
		{
			"plain",
			"超长公告内容测试：这是一条需要滚动展示的公告，用于核对跑马灯的每一轮时长是否按上游整秒取整。",
			14 * time.Second,
			21 * time.Second,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func() {
				Apply(Light())
				NoticeBar(tc.text)
			}, 390, 120)
			defer tt.Close()
			tt.Frame()
			tt.Frame()
			tt.SetLocale("zh-Hans")
			delay, ok := tt.NextTimer()
			if !ok || delay <= 0 {
				t.Fatalf("超长公告应先排2s延迟定时器: delay=%v ok=%v", delay, ok)
			}
			tt.Advance(delay)
			first, ok := tt.NextTimer()
			if !ok {
				t.Fatal("延迟结束后跑马灯应排下一轮定时器")
			}
			// NextTimer 读的是 Tester 当前帧步进后的剩余量，允许不超过一帧
			// 级别的±100ms余量；旧分数秒值偏368ms/232ms，仍会被判错。
			const slack = 100 * time.Millisecond
			near := func(got, want time.Duration) bool {
				d := got - want
				if d < 0 {
					d = -d
				}
				return d <= slack
			}
			if !near(first, tc.first) {
				t.Fatalf("首轮 transitionDuration=%v，应约等于上游整秒%v（distance=textWidth）", first, tc.first)
			}
			for round := 1; round <= 2; round++ {
				tt.Advance(first)
				first, ok = tt.NextTimer()
				if !ok {
					t.Fatalf("第%d轮结束后应继续排下一轮", round)
				}
				if !near(first, tc.next) {
					t.Fatalf("第%d轮 transitionDuration=%v，应约等于上游整秒%v（distance=container+text）", round+1, first, tc.next)
				}
			}
		})
	}
}

func uiuxNoticeBarTextX(tt *ui.Tester, text string) float32 {
	r, ok := tt.Find(text)
	if !ok {
		return 1 << 20
	}
	return r.X
}

func uiuxNoticeBarAbs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

// TestUIUXMobileNoticeBarResizeFollow 对齐 notice-bar.js:39-45,58-64：
// ResizeEffect 会在每次尺寸变化后再调 start()；delayLock 期间早退，2s
// timeout 后才按当时的可容纳宽度决定停或滚；若 container>=text，立即
// 清 transition/transform、停止且不再排 cycle。之后恢复窄窗时 delay
// 已解锁，应立刻重新从初始 translateX(0) 开始（不是重新等2s）。
func TestUIUXMobileNoticeBarResizeFollow(t *testing.T) {
	const text = "超长公告内容测试：这是一条需要滚动展示的公告，用于核对跑马灯的每一轮时长是否按上游整秒取整。"
	tt := ui.NewTester(func() {
		Apply(Light())
		NoticeBar(text)
	}, 390, 120)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	tt.SetLocale("zh-Hans")
	if _, ok := tt.Find(text); !ok {
		t.Fatal("找不到公告文本")
	}
	if _, ok := tt.NextTimer(); !ok {
		t.Fatal("初始应排2s delay定时器")
	}
	// delay未解锁时变宽到可完整容纳。
	tt.Resize(800, 120)
	tt.Frame()
	tt.Frame()
	wideX := uiuxNoticeBarTextX(tt, text)
	delay, ok := tt.NextTimer()
	if !ok || delay <= 0 {
		t.Fatalf("Resize后delay定时器应仍待触发: %v ok=%v", delay, ok)
	}
	tt.Advance(delay)
	tt.Frame()
	if d, ok := tt.NextTimer(); ok || tt.Timers() != 0 || tt.Animating() {
		t.Fatalf("宽窗可容纳时delay结束不应开始滚动: next=%v ok=%v timers=%d anim=%v", d, ok, tt.Timers(), tt.Animating())
	}
	if x := uiuxNoticeBarTextX(tt, text); uiuxNoticeBarAbs(x-wideX) > 1 {
		t.Fatalf("宽窗停滚后文本应回到布局原位: x=%.2f wide=%.2f", x, wideX)
	}
	tt.Advance(2 * time.Second)
	tt.Frame()
	if tt.Timers() != 0 || tt.Animating() {
		t.Fatalf("宽窗停滚后推进2s仍不应重新启动: timers=%d anim=%v", tt.Timers(), tt.Animating())
	}
	// delay已解锁；恢复窄窗应立刻重新进入初始滚动。
	tt.Resize(390, 120)
	tt.Frame()
	tt.Frame()
	next, ok := tt.NextTimer()
	if !ok || next <= 0 || tt.Timers() != 1 || !tt.Animating() {
		t.Fatalf("恢复窄窗应立即重启滚动: next=%v ok=%v timers=%d anim=%v", next, ok, tt.Timers(), tt.Animating())
	}
	tt.Advance(time.Second)
	tt.Frame()
	if x := uiuxNoticeBarTextX(tt, text); x >= wideX-10 {
		t.Fatalf("恢复窄窗后1s文本应已真实左移: x=%.2f static=%.2f", x, wideX)
	}
}

// TestUIUXMobileNoticeBarResizeDuringAnimationStops：动画中容器变宽到
// 可完整容纳文本时，upstream start() 在 animating 判断前先命中
// container>=text，立即移除transform与duration并停止；不是等本轮结束。
func TestUIUXMobileNoticeBarResizeDuringAnimationStops(t *testing.T) {
	const text = "超长公告内容测试：这是一条需要滚动展示的公告，用于核对跑马灯的每一轮时长是否按上游整秒取整。"
	tt := ui.NewTester(func() {
		Apply(Light())
		NoticeBar(text)
	}, 390, 120)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	tt.SetLocale("zh-Hans")
	staticX := uiuxNoticeBarTextX(tt, text)
	delay, ok := tt.NextTimer()
	if !ok {
		t.Fatal("初始应排2s delay定时器")
	}
	tt.Advance(delay)
	tt.Frame()
	if _, ok := tt.NextTimer(); !ok || !tt.Animating() {
		t.Fatalf("delay结束超宽时应开始滚动: ok=%v anim=%v", ok, tt.Animating())
	}
	tt.Advance(time.Second)
	tt.Frame()
	if x := uiuxNoticeBarTextX(tt, text); x >= staticX-10 {
		t.Fatalf("滚动1s后文本应已左移: x=%.2f staticX=%.2f", x, staticX)
	}
	tt.Resize(800, 120)
	tt.Frame()
	tt.Frame()
	if d, ok := tt.NextTimer(); ok || tt.Timers() != 0 || tt.Animating() {
		t.Fatalf("动画中变宽到可容纳应立即停滚: next=%v ok=%v timers=%d anim=%v", d, ok, tt.Timers(), tt.Animating())
	}
	if x := uiuxNoticeBarTextX(tt, text); uiuxNoticeBarAbs(x-staticX) > 1 {
		t.Fatalf("停滚应清除位移回原位: x=%.2f staticX=%.2f", x, staticX)
	}
	tt.Advance(2 * time.Second)
	tt.Frame()
	if tt.Timers() != 0 || tt.Animating() {
		t.Fatalf("停滚后不应残留帧/timer: timers=%d anim=%v", tt.Timers(), tt.Animating())
	}
}
