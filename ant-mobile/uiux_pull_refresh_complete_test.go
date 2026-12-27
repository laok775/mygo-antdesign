package antmobile

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func uiuxPullRefreshTester(t *testing.T, refreshing *ui.Signal[bool], opts ...PullToRefreshOption) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(func() {
		Apply(Light())
		PullToRefresh(refreshing, func() {
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				ui.Text("刷新内容")
			})
		}, opts...)
	}, 390, 300)
	tt.Frame()
	tt.Frame()
	tt.SetLocale("zh-Hans")
	return tt
}

// TestUIUXMobilePullToRefreshCompleteDelay 对齐 antd-mobile
// pull-to-refresh.js:13-18,67-84：刷新完成后先进入 complete 显示
// completeText(=Locale.PullDone「刷新成功」)，等待 completeDelay(默认500ms)
// 后再 reset 收起；旧本地直接把 external refreshing 交给 MyGo，一置false
// 立刻消失且从不显示完成态。测试直接驱动外部信号（与既有TestPullToRefresh
// 相同），验证 loading→complete→500ms收起、重新刷新取消旧timer、自定义
// completeDelay，以及<=0立即收起。
func TestUIUXMobilePullToRefreshCompleteDelay(t *testing.T) {
	t.Run("default-500ms", func(t *testing.T) {
		refreshing := ui.NewSignal(false)
		tt := uiuxPullRefreshTester(t, refreshing)
		defer tt.Close()
		refreshing.Set(true)
		tt.Frame()
		if !tt.HasText(loc().PullLoading) || tt.HasText(loc().PullDone) {
			t.Fatalf("刷新中应显示加载态: texts=%q", tt.Texts())
		}
		refreshing.Set(false)
		tt.Frame()
		if !tt.HasText(loc().PullDone) || tt.HasText(loc().PullLoading) {
			t.Fatalf("刷新完成后应显示完成态: texts=%q", tt.Texts())
		}
		delay, ok := tt.NextTimer()
		if !ok || delay <= 300*time.Millisecond || delay > 500*time.Millisecond {
			t.Fatalf("默认完成态应约500ms后收起: next=%v ok=%v", delay, ok)
		}
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		if !tt.HasText(loc().PullDone) {
			t.Fatal("completeDelay未结束不应提前收起完成态")
		}
		if rem, ok := tt.NextTimer(); !ok {
			t.Fatal("完成后应仍排有收起timer")
		} else {
			tt.Advance(rem)
			tt.Frame()
		}
		if tt.HasText(loc().PullDone) || tt.HasText(loc().PullLoading) {
			t.Fatalf("完成态500ms后应消失: texts=%q", tt.Texts())
		}
	})

	t.Run("custom-delay-and-rerefresh-cancels", func(t *testing.T) {
		refreshing := ui.NewSignal(false)
		tt := uiuxPullRefreshTester(t, refreshing, PullToRefreshCompleteDelay(1200*time.Millisecond))
		defer tt.Close()
		refreshing.Set(true)
		tt.Frame()
		refreshing.Set(false)
		tt.Frame()
		if !tt.HasText(loc().PullDone) {
			t.Fatal("自定义delay下刷新完成应显示完成态")
		}
		tt.Advance(800 * time.Millisecond)
		tt.Frame()
		if !tt.HasText(loc().PullDone) {
			t.Fatal("1200ms完成态不应在800ms就收起")
		}
		// 完成态期间再次刷新：取消旧完成timer，回到loading并保持。
		refreshing.Set(true)
		tt.Frame()
		if !tt.HasText(loc().PullLoading) || tt.HasText(loc().PullDone) {
			t.Fatalf("重新刷新应回到加载态: texts=%q", tt.Texts())
		}
		tt.Advance(1500 * time.Millisecond)
		tt.Frame()
		if !tt.HasText(loc().PullLoading) || tt.HasText(loc().PullDone) {
			t.Fatalf("旧完成timer应被取消，loading保持: texts=%q", tt.Texts())
		}
		if timers := tt.Timers(); timers != 0 {
			t.Fatalf("重新刷新后旧完成timer数=%d want0", timers)
		}
	})

	t.Run("non-positive-delay-hides-immediately", func(t *testing.T) {
		refreshing := ui.NewSignal(false)
		tt := uiuxPullRefreshTester(t, refreshing, PullToRefreshCompleteDelay(0))
		defer tt.Close()
		refreshing.Set(true)
		tt.Frame()
		if !tt.HasText(loc().PullLoading) {
			t.Fatal("刷新中应显示loading")
		}
		refreshing.Set(false)
		tt.Frame()
		if tt.HasText(loc().PullDone) || tt.HasText(loc().PullLoading) {
			t.Fatalf("completeDelay=0应立即收起无完成态: texts=%q", tt.Texts())
		}
	})
}

// TestUIUXMobilePullToRefreshTextOptions 对齐上游 PullToRefresh 的
// refreshingText / completeText 两个文本prop（pull-to-refresh.js:13-31,
// 150-153）：本地默认走 Locale.PullLoading / Locale.PullDone，显式Option
// 覆盖对应阶段文案且互不串用。
func TestUIUXMobilePullToRefreshTextOptions(t *testing.T) {
	refreshing := ui.NewSignal(false)
	tt := uiuxPullRefreshTester(t, refreshing,
		PullToRefreshRefreshingText("正在同步"),
		PullToRefreshCompleteText("同步完成"))
	defer tt.Close()
	refreshing.Set(true)
	tt.Frame()
	if !tt.HasText("正在同步") || tt.HasText("加载中...") || tt.HasText("同步完成") {
		t.Fatalf("自定义refreshingText应只显示在刷新中: texts=%q", tt.Texts())
	}
	refreshing.Set(false)
	tt.Frame()
	if !tt.HasText("同步完成") || tt.HasText("刷新成功") || tt.HasText("正在同步") {
		t.Fatalf("自定义completeText应只显示在完成态: texts=%q", tt.Texts())
	}
	if !tt.HasText("刷新内容") {
		t.Fatal("覆盖文案不应影响内容")
	}
}
