package feedback_test

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/feedback"
)

// newOverlayDemoTester 在亮色桌面宿主中构建 OverlayDemo，并关闭时释放 Tester。
func newOverlayDemoTester(t *testing.T) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		feedback.OverlayDemo()
	}, 720, 520)
	tt.SetLocale("zh-Hans")
	t.Cleanup(tt.Close)
	tt.Frame()
	tt.Frame()
	return tt
}

// settleOverlayDemo 推进气泡开合动画并稳定布局。
func settleOverlayDemo(tt *ui.Tester) {
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	tt.Frame()
}

// TestOverlayDemoPopconfirmDisabledSignal 覆盖 OverlayDemo 的 Popconfirm
// 动态禁用接线：默认未勾选时点击「删除」可打开/取消/确定；勾选「禁用确认」
// 后只拦截气泡开合，触发器仍可点击且不置灰（PopconfirmOnTriggerClick 的
// Announce 仍执行）；取消勾选后恢复。默认/禁用/恢复三态与 Esc、取消、确定
// 每次开关都走真实 Tester 交互。
func TestOverlayDemoPopconfirmDisabledSignal(t *testing.T) {
	tt := newOverlayDemoTester(t)

	// 初始：默认未勾选「禁用确认」，没有气泡也没有已删除标记。
	checkbox, ok := tt.AccessByRole(ui.RoleCheckBox, "禁用确认")
	if !ok {
		t.Fatalf("未找到「禁用确认」复选框：%q", tt.Texts())
	}
	if checkbox.Checked {
		t.Fatal("「禁用确认」默认应为未勾选")
	}
	if checkbox.Disabled {
		t.Fatal("「禁用确认」复选框不应禁用")
	}
	deleteButton, ok := tt.AccessByRole(ui.RoleButton, "删除")
	if !ok {
		t.Fatalf("未找到「删除」触发器：%q", tt.Texts())
	}
	if deleteButton.Disabled || !deleteButton.Focusable {
		t.Fatalf("「删除」触发器初始应可聚焦且未禁用：%+v", deleteButton)
	}
	for _, absent := range []string{"删除确认", "确定删除这一项？", "已删除"} {
		if tt.HasText(absent) {
			t.Fatalf("初始不应显示 %q：%q", absent, tt.Texts())
		}
	}

	// 1) 点击「删除」打开气泡；Esc 关闭，不产生「已删除」。
	if err := tt.Click("删除"); err != nil {
		t.Fatalf("默认点击「删除」失败：%v", err)
	}
	settleOverlayDemo(tt)
	if !tt.HasText("删除确认") || !tt.HasText("确定删除这一项？") {
		t.Fatalf("默认点击「删除」应打开气泡：%q", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	settleOverlayDemo(tt)
	if tt.HasText("确定删除这一项？") {
		t.Fatalf("Esc 后气泡应关闭：%q", tt.Texts())
	}
	if tt.HasText("已删除") {
		t.Fatalf("Esc 关闭不应触发确认：%q", tt.Texts())
	}

	// 2) 再次打开后点「取消」：气泡关闭，不产生「已删除」。
	if err := tt.Click("删除"); err != nil {
		t.Fatalf("再次点击「删除」失败：%v", err)
	}
	settleOverlayDemo(tt)
	if !tt.HasText("确定删除这一项？") {
		t.Fatalf("再次点击「删除」应打开气泡：%q", tt.Texts())
	}
	if err := tt.Click("取消"); err != nil {
		t.Fatalf("点击气泡「取消」失败：%v", err)
	}
	settleOverlayDemo(tt)
	if tt.HasText("确定删除这一项？") {
		t.Fatalf("点击取消后气泡应关闭：%q", tt.Texts())
	}
	if tt.HasText("已删除") {
		t.Fatalf("取消不应触发确认：%q", tt.Texts())
	}

	// 3) 勾选「禁用确认」：复选框选中；删除触发器仍可点且不置灰（未变成
	//    Disabled），但点击只执行 OnTriggerClick 的 Announce，不打开气泡、
	//    不产生「已删除」。
	if err := tt.Click("禁用确认"); err != nil {
		t.Fatalf("勾选「禁用确认」失败：%v", err)
	}
	tt.Frame()
	checkbox, ok = tt.AccessByRole(ui.RoleCheckBox, "禁用确认")
	if !ok || !checkbox.Checked {
		t.Fatalf("点击后「禁用确认」应为选中：ok=%v info=%+v", ok, checkbox)
	}
	deleteButton, ok = tt.AccessByRole(ui.RoleButton, "删除")
	if !ok {
		t.Fatalf("勾选后「删除」触发器应仍存在：%q", tt.Texts())
	}
	if deleteButton.Disabled || !deleteButton.Focusable {
		t.Fatalf("禁用确认只拦气泡，不应把触发器置灰/移出焦点：%+v", deleteButton)
	}
	_ = tt.Announcements() // 丢弃前面打开/取消产生的同文案 Announce
	if err := tt.Click("删除"); err != nil {
		t.Fatalf("禁用确认时「删除」触发器应仍可点击：%v", err)
	}
	settleOverlayDemo(tt)
	if tt.HasText("确定删除这一项？") || tt.HasText("删除确认") {
		t.Fatalf("禁用确认时点击「删除」不应打开气泡：%q", tt.Texts())
	}
	if tt.HasText("已删除") {
		t.Fatalf("禁用确认时不应触发确认：%q", tt.Texts())
	}
	if got := tt.Announcements(); !slices.Contains(got, "已点击删除按钮") {
		t.Fatalf("禁用确认时点击触发器仍应执行 OnTriggerClick 的 Announce，got=%q", got)
	}

	// 4) 取消勾选恢复：再次点「删除」应打开气泡；点「确定」后「已删除」出现、
	//    气泡关闭。
	if err := tt.Click("禁用确认"); err != nil {
		t.Fatalf("取消勾选「禁用确认」失败：%v", err)
	}
	tt.Frame()
	checkbox, ok = tt.AccessByRole(ui.RoleCheckBox, "禁用确认")
	if !ok || checkbox.Checked {
		t.Fatalf("再次点击后「禁用确认」应恢复未勾选：ok=%v info=%+v", ok, checkbox)
	}
	if err := tt.Click("删除"); err != nil {
		t.Fatalf("取消禁用后点击「删除」失败：%v", err)
	}
	settleOverlayDemo(tt)
	if !tt.HasText("确定删除这一项？") {
		t.Fatalf("取消禁用后应恢复打开气泡：%q", tt.Texts())
	}
	if err := tt.Click("确定"); err != nil {
		t.Fatalf("点击气泡「确定」失败：%v", err)
	}
	settleOverlayDemo(tt)
	if tt.HasText("确定删除这一项？") {
		t.Fatalf("点击确定后气泡应关闭：%q", tt.Texts())
	}
	if !tt.HasText("已删除") {
		t.Fatalf("点击确定后应显示「已删除」Tag：%q", tt.Texts())
	}

	// 5) 已删除后仍可再次打开并取消：气泡开关正常，已删除 Tag 保留（removed
	//    信号未被取消操作改写）。
	if err := tt.Click("删除"); err != nil {
		t.Fatalf("已删除后再次点击「删除」失败：%v", err)
	}
	settleOverlayDemo(tt)
	if !tt.HasText("确定删除这一项？") {
		t.Fatalf("已删除后再次点击「删除」应打开气泡：%q", tt.Texts())
	}
	if err := tt.Click("取消"); err != nil {
		t.Fatalf("再次点击气泡「取消」失败：%v", err)
	}
	settleOverlayDemo(tt)
	if tt.HasText("确定删除这一项？") {
		t.Fatalf("再次取消后气泡应关闭：%q", tt.Texts())
	}
	if !tt.HasText("已删除") {
		t.Fatalf("取消操作不应清除已删除 Tag：%q", tt.Texts())
	}
}
