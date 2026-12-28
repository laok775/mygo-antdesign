package ant_test

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// TestCollapsePanelSameTickOpenClose：受控 CollapseActiveKeys 在两次 Set 之间
// 没有帧时先开再关（Round 7 F5）：保活内容不应卡在 visible=true。验证同 tick
// 开→关后 Find / HasText / Access / Focus / Click 全部不可用、下一项回到初始
// 布局、无持续请求帧；随后点击头部可正常展开、内部控件可聚焦/点击，正常收起
// 仍保留 200ms 退场中间帧，再次打开复用已构建节点与局部状态。
func TestCollapsePanelSameTickOpenClose(t *testing.T) {
	keys := ui.NewSignalFunc([]string(nil), nil)
	var builds, buttonClicks int
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(s.Fill)).Children(func() {
			ant.Collapse([]ant.CollapseItem{
				{Key: "a", Header: "项目A", Content: func() {
					builds++
					switchOn := ui.NewSignal(false)
					ui.Column().Style(s.Gap(8)).Children(func() {
						ui.Switch(switchOn, "A开关")
						ant.Button("A按钮", ant.OnClick(func() { buttonClicks++ }))
						ui.Text("A正文")
					})
				}},
				{Key: "b", Header: "项目B", Content: func() { ui.Text("B正文") }},
			}, ant.CollapseActiveKeys(keys))
		})
	}, 560, 320)
	tt.Frame()
	tt.Frame()
	baseB, ok := tt.Find("项目B")
	if !ok {
		t.Fatal("初始找不到项目B")
	}
	if builds != 0 || tt.HasText("A正文") {
		t.Fatalf("初始未展开不应预建/显示内容: builds=%d", builds)
	}

	// 同一 tick 内开→关：两次 Set 之间不推进任何帧。
	keys.Set([]string{"a"})
	keys.Set(nil)
	collapseSettle(tt, 40)
	if builds != 1 {
		t.Errorf("同 tick 开→关应先挂载保活内容一次: builds=%d，want 1", builds)
	}
	if tt.HasText("A正文") {
		t.Error("同 tick 开→关后 A正文 仍在 Texts/HasText 中（visible 卡在 true）")
	}
	if _, ok := tt.Find("A正文"); ok {
		t.Error("同 tick 开→关后 A正文 仍参与布局（Find 不应找到）")
	}
	if _, ok := tt.Find("A按钮"); ok {
		t.Error("同 tick 开→关后 A按钮 仍参与布局（Find 不应找到）")
	}
	if _, ok := tt.AccessNamed("A按钮"); ok {
		t.Error("同 tick 开→关后 A按钮 仍在可访问树")
	}
	head, ok := tt.AccessByRole(ui.RoleButton, "项目A")
	if !ok {
		t.Fatal("同 tick 开→关后找不到头部按钮 项目A")
	}
	if head.Expanded {
		t.Error("同 tick 开→关后头部按钮 aria-expanded 应恢复为 false")
	}
	if err := tt.Focus("A按钮"); err == nil && tt.Focused("A按钮") {
		t.Error("同 tick 开→关后 A按钮 不应可聚焦")
	}
	if err := tt.Click("A按钮"); err == nil {
		t.Error("同 tick 开→关后 A按钮 不应可点击（应报找不到/不可点）")
	}
	if buttonClicks != 0 {
		t.Errorf("同 tick 开→关后隐藏内容仍收到点击: buttonClicks=%d", buttonClicks)
	}
	if y, ok := tt.Find("项目B"); !ok {
		t.Fatal("同 tick 开→关后找不到项目B")
	} else if math.Abs(float64(y.Y-baseB.Y)) > 0.5 {
		t.Errorf("同 tick 开→关后内容仍占布局: 项目B.Y=%.1f want %.1f", y.Y, baseB.Y)
	}
	if tt.FrameRequested() {
		t.Error("同 tick 开→关停稳后仍持续请求帧")
	}

	// 点击头部恢复正常展开：复用已挂载节点，内部控件可聚焦/点击。
	if err := tt.Click("项目A"); err != nil {
		t.Fatalf("同 tick 开→关后点击头部重开失败: %v", err)
	}
	collapseSettle(tt, 80)
	if builds != 1 {
		t.Errorf("点击重开应复用已构建内容: builds=%d，want 1", builds)
	}
	if !tt.HasText("A正文") {
		t.Fatal("点击重开后 A正文 未显示")
	}
	if a, ok := tt.AccessByRole(ui.RoleButton, "项目A"); !ok || !a.Expanded {
		t.Errorf("点击重开后头部 aria-expanded 应为 true: ok=%v expanded=%v", ok, a.Expanded)
	}
	if err := tt.Focus("A按钮"); err != nil {
		t.Fatalf("重开后聚焦 A按钮 失败: %v", err)
	}
	if !tt.Focused("A按钮") {
		t.Error("重开后 A按钮 未获得焦点")
	}
	if err := tt.Click("A按钮"); err != nil {
		t.Fatalf("重开后点击 A按钮 失败: %v", err)
	}
	if buttonClicks != 1 {
		t.Errorf("重开后 A按钮 点击数=%d，want 1", buttonClicks)
	}
	if err := tt.Click("A开关"); err != nil {
		t.Fatalf("重开后点击 A开关 失败: %v", err)
	}
	tt.Frame()
	if !tt.Checked("A开关") {
		t.Error("重开后 A开关 应可选中")
	}
	expandedB, ok := tt.Find("项目B")
	if !ok {
		t.Fatal("重开后找不到项目B")
	}
	if expandedB.Y <= baseB.Y+10 {
		t.Errorf("重开后下一项应下移: base=%.1f expanded=%.1f", baseB.Y, expandedB.Y)
	}

	// 正常收起：已呈现过的内容必须仍走 200ms 退场，不得被门闩立即隐藏。
	if err := tt.Click("项目A"); err != nil {
		t.Fatalf("再次点击项目A收起失败: %v", err)
	}
	tt.Frame()
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	midB, ok := tt.Find("项目B")
	if !ok {
		t.Fatal("正常收起中间帧找不到项目B")
	}
	if !(midB.Y > baseB.Y+0.5 && midB.Y < expandedB.Y-0.5) {
		t.Errorf("正常收起没有中间高度帧（退场动画被提前隐藏）: base=%.1f mid=%.1f expanded=%.1f", baseB.Y, midB.Y, expandedB.Y)
	}
	if !tt.HasText("A正文") {
		t.Error("正常收起退场中内容应仍可见")
	}
	collapseSettle(tt, 80)
	if tt.HasText("A正文") || tt.HasText("A开关") {
		t.Error("正常收起停稳后内容仍未隐藏")
	}
	if _, ok := tt.Find("A正文"); ok {
		t.Error("正常收起停稳后 A正文 仍参与布局")
	}
	if y, ok := tt.Find("项目B"); !ok {
		t.Fatal("正常收起停稳后找不到项目B")
	} else if math.Abs(float64(y.Y-baseB.Y)) > 0.5 {
		t.Errorf("正常收起停稳后内容仍占布局: 项目B.Y=%.1f want %.1f", y.Y, baseB.Y)
	}

	// 再次正常打开：节点保活（builds 仍为 1）且局部开关状态保留。
	keys.Set([]string{"a"})
	collapseSettle(tt, 80)
	if builds != 1 {
		t.Errorf("再次打开应复用保活内容: builds=%d，want 1", builds)
	}
	if !tt.HasText("A正文") {
		t.Error("再次打开后 A正文 未显示")
	}
	if !tt.Checked("A开关") {
		t.Error("再次打开后 A开关 的选中状态丢失（保活节点被重建）")
	}
	if y, ok := tt.Find("项目B"); !ok {
		t.Fatal("再次打开后找不到项目B")
	} else if y.Y <= baseB.Y+10 {
		t.Errorf("再次打开后下一项未下移: base=%.1f now=%.1f", baseB.Y, y.Y)
	}
	// 点击头部后鼠标仍悬停在头部；移开并等 hover 过渡停稳，再确认没有状态机
	// 残留的帧请求（hover 颜色过渡本身与 Collapse 状态无关）。
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	collapseSettle(tt, 80)
	if tt.FrameRequested() {
		t.Error("再次打开停稳后仍持续请求帧")
	}
	tt.Close()
}

// TestCollapsePanelSameTickCloseOpen：同一 tick 内关→开（及开→关→开）最终
// 状态应一致可见/展开，不应因中途的同 tick 隐藏而残留 Hidden=true 或丢失布局；
// 从展开稳态先关后开、以及从已隐藏态先关后开都要保持正常。
func TestCollapsePanelSameTickCloseOpen(t *testing.T) {
	keys := ui.NewSignalFunc([]string(nil), nil)
	var builds int
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(s.Fill)).Children(func() {
			ant.Collapse([]ant.CollapseItem{
				{Key: "a", Header: "项目A", Content: func() {
					builds++
					switchOn := ui.NewSignal(false)
					ui.Column().Style(s.Gap(8)).Children(func() {
						ui.Switch(switchOn, "C开关")
						ui.Text("C正文")
					})
				}},
				{Key: "b", Header: "项目B", Content: func() { ui.Text("B正文") }},
			}, ant.CollapseActiveKeys(keys))
		})
	}, 560, 320)
	tt.Frame()
	tt.Frame()
	baseB, ok := tt.Find("项目B")
	if !ok {
		t.Fatal("初始找不到项目B")
	}

	// 从隐藏态同一 tick 开→关→开（无帧）：最终应正常展开。
	keys.Set([]string{"a"})
	keys.Set(nil)
	keys.Set([]string{"a"})
	collapseSettle(tt, 80)
	if builds != 1 {
		t.Errorf("开→关→开后构建次数=%d，want 1", builds)
	}
	if !tt.HasText("C正文") {
		t.Fatal("开→关→开（同 tick）后正文未显示（Hidden 残留）")
	}
	if a, ok := tt.AccessByRole(ui.RoleButton, "项目A"); !ok || !a.Expanded {
		t.Errorf("开→关→开后头部 aria-expanded 应为 true: ok=%v expanded=%v", ok, a.Expanded)
	}
	expandedB, ok := tt.Find("项目B")
	if !ok {
		t.Fatal("开→关→开后找不到项目B")
	}
	if expandedB.Y <= baseB.Y+10 {
		t.Errorf("开→关→开后内容未撑开布局: base=%.1f now=%.1f", baseB.Y, expandedB.Y)
	}
	if err := tt.Click("C开关"); err != nil {
		t.Fatalf("开→关→开后点击内部开关失败: %v", err)
	}
	tt.Frame()
	if !tt.Checked("C开关") {
		t.Error("开→关→开后内部开关不可用")
	}

	// 从展开稳态同一 tick 关→开（无帧）：净状态仍展开，画面与布局不变。
	keys.Set(nil)
	keys.Set([]string{"a"})
	collapseSettle(tt, 40)
	if builds != 1 {
		t.Errorf("关→开（同 tick）后构建次数=%d，want 1", builds)
	}
	if !tt.HasText("C正文") || !tt.HasText("C开关") {
		t.Error("关→开（同 tick）后正文/开关丢失")
	}
	if _, ok := tt.Find("C正文"); !ok {
		t.Error("关→开（同 tick）后正文不再参与布局")
	}
	if y, ok := tt.Find("项目B"); !ok {
		t.Fatal("关→开后找不到项目B")
	} else if math.Abs(float64(y.Y-expandedB.Y)) > 0.5 {
		t.Errorf("关→开（同 tick）后布局变化: 项目B.Y=%.1f want %.1f", y.Y, expandedB.Y)
	}
	if tt.FrameRequested() {
		t.Error("关→开（同 tick）停稳后仍持续请求帧")
	}

	// 正常收起后再从隐藏态同一 tick 关→开：应能正常重新展开并保留局部状态。
	keys.Set(nil)
	collapseSettle(tt, 80)
	if tt.HasText("C正文") {
		t.Fatal("正常收起后正文仍未隐藏")
	}
	keys.Set(nil)
	keys.Set([]string{"a"})
	collapseSettle(tt, 80)
	if builds != 1 {
		t.Errorf("隐藏态关→开后构建次数=%d，want 1（保活）", builds)
	}
	if !tt.HasText("C正文") {
		t.Error("隐藏态关→开后正文未显示")
	}
	if !tt.Checked("C开关") {
		t.Error("隐藏态关→开后开关状态丢失")
	}
	if y, ok := tt.Find("项目B"); !ok {
		t.Fatal("隐藏态关→开后找不到项目B")
	} else if y.Y <= baseB.Y+10 {
		t.Errorf("隐藏态关→开后内容未撑开布局: base=%.1f now=%.1f", baseB.Y, y.Y)
	}
	tt.Close()
}
