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
