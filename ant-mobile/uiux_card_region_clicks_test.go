package antmobile

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileCardRegionClicks(t *testing.T) {
	type counts struct {
		header, body, root int
	}
	newTT := func(withRoot, withRegion bool) (*ui.Tester, *counts) {
		cts := &counts{}
		opts := []CardOption{CardTitle("卡片标题"), CardFooter("页脚文字"), CardAriaLabel("测试卡")}
		if withRegion {
			opts = append(opts,
				CardOnHeaderClick(func() { cts.header++ }),
				CardOnBodyClick(func() { cts.body++ }))
		}
		if withRoot {
			opts = append(opts, CardOnClick(func() { cts.root++ }))
		}
		tt := ui.NewTester(func() {
			Apply(Light())
			Card(func() { ui.Text("卡片正文") }, opts...)
		}, 300, 180)
		tt.Frame()
		return tt, cts
	}
	clickCenter := func(tt *ui.Tester, label string) {
		t.Helper()
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("找不到可见文字 %q 的矩形", label)
		}
		tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
		tt.Frame()
	}
	expect := func(step string, got counts, want counts) {
		t.Helper()
		if got != want {
			t.Fatalf("%s: got=%+v want=%+v", step, got, want)
		}
	}

	// 区域回调 + 根 CardOnClick：点标题/正文先触发区域回调再触发根一次（模拟上游冒泡）；
	// 点页脚只触发根。MyGo OnClick 实测不冒泡，所以区域 handler 内手动调用根一次。
	bothTT, both := newTT(true, true)
	defer bothTT.Close()
	clickCenter(bothTT, "卡片标题")
	expect("both-title", *both, counts{header: 1, root: 1})
	clickCenter(bothTT, "卡片正文")
	expect("both-body", *both, counts{header: 1, body: 1, root: 2})
	clickCenter(bothTT, "页脚文字")
	expect("both-footer", *both, counts{header: 1, body: 1, root: 3})

	// 仅区域回调：标题/正文各只触发自身，页脚无根回调时无动作。
	regTT, reg := newTT(false, true)
	defer regTT.Close()
	clickCenter(regTT, "卡片标题")
	expect("region-title", *reg, counts{header: 1})
	clickCenter(regTT, "卡片正文")
	expect("region-body", *reg, counts{header: 1, body: 1})
	clickCenter(regTT, "页脚文字")
	expect("region-footer", *reg, counts{header: 1, body: 1})

	// 仅根 CardOnClick（旧行为）：标题/正文/页脚都只触发根，不出现新区域回调。
	rootTT, root := newTT(true, false)
	defer rootTT.Close()
	clickCenter(rootTT, "卡片标题")
	expect("root-title", *root, counts{root: 1})
	clickCenter(rootTT, "卡片正文")
	expect("root-body", *root, counts{root: 2})
	clickCenter(rootTT, "页脚文字")
	expect("root-footer", *root, counts{root: 3})
}
