package antmobile

import (
	"bytes"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileDialogActions(t *testing.T) {
	near := func(got, want, tol float32) bool {
		d := got - want
		return d >= -tol && d <= tol
	}

	plain := ui.NewTester(func() {
		Apply(Light())
		Dialog(ui.NewSignal(true), "弹窗标题", DialogContent("确认提交当前内容吗？"), DialogOkText("原确认"), DialogCancelText("原取消"))
	}, 390, 500)
	defer plain.Close()
	noop := ui.NewTester(func() {
		Apply(Light())
		Dialog(ui.NewSignal(true), "弹窗标题", DialogContent("确认提交当前内容吗？"), DialogOkText("原确认"), DialogCancelText("原取消"),
			DialogActions(), DialogActions([]DialogAction(nil)), DialogOnAction(nil), DialogCloseOnAction(false))
	}, 390, 500)
	defer noop.Close()
	plain.Frame()
	plain.Frame()
	noop.Frame()
	noop.Frame()
	if !bytes.Equal(plain.Image().Pix, noop.Image().Pix) {
		t.Fatal("DialogActions 空/空行、DialogOnAction(nil)、DialogCloseOnAction(false) 应与未传整图一致")
	}
	if _, ok := noop.AccessByRole(ui.RoleButton, "原确认"); !ok {
		t.Fatal("没有有效 actions 行时应保留旧默认确认按钮")
	}
	if _, ok := noop.AccessByRole(ui.RoleButton, "原取消"); !ok {
		t.Fatal("没有有效 actions 行时应保留旧默认取消按钮")
	}

	mk := func(open *ui.Signal[bool], opts ...DialogOption) *ui.Tester {
		t.Helper()
		tt := ui.NewTester(func() {
			Apply(Light())
			all := append([]DialogOption{DialogContent("请选择操作")}, opts...)
			Dialog(open, "操作标题", all...)
		}, 390, 500)
		tt.Frame()
		tt.Frame()
		return tt
	}

	open := ui.NewSignal(true)
	type hit struct {
		key string
		idx int
	}
	var hits []hit
	var trace []string
	confirms, cancels, closes := 0, 0, 0
	tt := mk(open,
		DialogOkText("原确认"), DialogCancelText("原取消"),
		DialogOnConfirm(func() { confirms++ }),
		DialogOnCancel(func() { cancels++ }),
		DialogOnClose(func() { closes++ }),
		DialogActions(
			[]DialogAction{
				{Key: "later", Text: "稍后", OnClick: func() { trace = append(trace, "later-click") }},
				{Key: "go", Text: "处理", Bold: true, OnClick: func() { trace = append(trace, "go-click") }},
			},
			[]DialogAction{
				{Key: "del", Text: "删除", Danger: true, OnClick: func() { trace = append(trace, "del-click") }},
				{Key: "blocked", Text: "禁用动作", Disabled: true, OnClick: func() { trace = append(trace, "blocked-click") }},
			},
			[]DialogAction{
				{Key: "only", Text: "仅全局"},
			},
		),
		DialogOnAction(func(action DialogAction, index int) {
			hits = append(hits, hit{key: action.Key, idx: index})
			trace = append(trace, "global:"+action.Key)
		}),
	)
	defer tt.Close()
	if !open.Get() {
		t.Fatal("初始 open 应为 true")
	}
	if len(hits) != 0 || len(trace) != 0 || confirms != 0 || cancels != 0 || closes != 0 {
		t.Fatalf("初始不应有回调: hits=%v trace=%v confirms=%d cancels=%d closes=%d", hits, trace, confirms, cancels, closes)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "原确认"); ok {
		t.Fatal("有有效 actions 时不应渲染旧确认按钮")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "原取消"); ok {
		t.Fatal("有有效 actions 时不应渲染旧取消按钮")
	}
	bounds := map[string]ui.Rect{}
	for _, name := range []string{"稍后", "处理", "删除", "禁用动作", "仅全局"} {
		info, ok := tt.AccessByRole(ui.RoleButton, name)
		if !ok {
			t.Fatalf("找不到动作按钮 %q", name)
		}
		if info.Disabled != (name == "禁用动作") {
			t.Fatalf("动作 %q 的 Access Disabled=%v 不符合预期", name, info.Disabled)
		}
		bounds[name] = info.Bounds
	}
	bi, ok := tt.AccessByRole(ui.RoleDialog, "操作标题")
	if !ok {
		t.Fatal("找不到 Dialog 无障碍节点")
	}
	bodyW := bi.Bounds.W
	if !near(bounds["稍后"].W, bounds["处理"].W, 0.5) || !near(bounds["稍后"].W, bodyW/2, 1.0) {
		t.Fatalf("第一行两个动作应等分 body 宽: later=%+v go=%+v bodyW=%v", bounds["稍后"], bounds["处理"], bodyW)
	}
	if !near(bounds["删除"].W, bounds["禁用动作"].W, 0.5) || !near(bounds["删除"].W, bodyW/2, 1.0) {
		t.Fatalf("第二行两个动作应等分 body 宽: del=%+v blocked=%+v bodyW=%v", bounds["删除"], bounds["禁用动作"], bodyW)
	}
	if !near(bounds["仅全局"].W, bodyW, 1.0) {
		t.Fatalf("第三行单动作应占 body 宽: only=%+v bodyW=%v", bounds["仅全局"], bodyW)
	}
	if !near(bounds["稍后"].Y, bounds["处理"].Y, 0.2) {
		t.Fatalf("第一行动作应在同一基线/行高: later=%+v go=%+v", bounds["稍后"], bounds["处理"])
	}
	if bounds["删除"].Y < bounds["稍后"].Y+bounds["稍后"].H-0.2 {
		t.Fatalf("第二行应在第一行下方: row1=%+v row2=%+v", bounds["稍后"], bounds["删除"])
	}
	if bounds["仅全局"].Y < bounds["删除"].Y+bounds["删除"].H-0.2 {
		t.Fatalf("第三行应在第二行下方: row2=%+v row3=%+v", bounds["删除"], bounds["仅全局"])
	}

	if err := tt.Click("稍后"); err != nil {
		t.Fatalf("点击稍后失败: %v", err)
	}
	tt.Frame()
	if !open.Get() || !slices.Equal(hits, []hit{{"later", 0}}) || !slices.Equal(trace, []string{"later-click", "global:later"}) {
		t.Fatalf("稍后：默认 CloseOnAction=false 不应关闭，OnClick 应先于 OnAction: open=%v hits=%v trace=%v", open.Get(), hits, trace)
	}
	if err := tt.Click("处理"); err != nil {
		t.Fatalf("点击处理失败: %v", err)
	}
	tt.Frame()
	if !open.Get() || !slices.Equal(hits, []hit{{"later", 0}, {"go", 1}}) ||
		!slices.Equal(trace, []string{"later-click", "global:later", "go-click", "global:go"}) {
		t.Fatalf("处理：行内索引应为1且保持打开: open=%v hits=%v trace=%v", open.Get(), hits, trace)
	}
	if err := tt.Click("删除"); err != nil {
		t.Fatalf("点击删除失败: %v", err)
	}
	tt.Frame()
	if !open.Get() || !slices.Equal(hits, []hit{{"later", 0}, {"go", 1}, {"del", 0}}) {
		t.Fatalf("删除：第二行索引应从0重新开始且保持打开: open=%v hits=%v", open.Get(), hits)
	}
	beforeHits, beforeTrace := slices.Clone(hits), slices.Clone(trace)
	_ = tt.Click("禁用动作")
	tt.Frame()
	if !open.Get() || !slices.Equal(hits, beforeHits) || !slices.Equal(trace, beforeTrace) {
		t.Fatalf("点击禁用动作不应回调/关闭: open=%v hits=%v trace=%v", open.Get(), hits, trace)
	}
	if err := tt.Click("仅全局"); err != nil {
		t.Fatalf("点击仅全局失败: %v", err)
	}
	tt.Frame()
	if !open.Get() || !slices.Equal(hits, []hit{{"later", 0}, {"go", 1}, {"del", 0}, {"only", 0}}) ||
		!slices.Equal(trace, []string{"later-click", "global:later", "go-click", "global:go", "del-click", "global:del", "global:only"}) {
		t.Fatalf("仅全局：无 OnClick 时仍应调用 OnAction 且保持打开: open=%v hits=%v trace=%v", open.Get(), hits, trace)
	}
	if confirms != 0 || cancels != 0 || closes != 0 {
		t.Fatalf("actions/CloseOnAction=false 不应调用旧确认/取消/关闭: confirms=%d cancels=%d closes=%d", confirms, cancels, closes)
	}

	open2 := ui.NewSignal(true)
	var trace2 []string
	confirms2, cancels2, closes2 := 0, 0, 0
	var gotAction DialogAction
	gotIndex := -1
	tt2 := mk(open2,
		DialogOkText("原确认"), DialogCancelText("原取消"),
		DialogOnConfirm(func() { confirms2++ }),
		DialogOnCancel(func() { cancels2++ }),
		DialogOnClose(func() { trace2 = append(trace2, "close"); closes2++ }),
		DialogOnAction(func(action DialogAction, index int) {
			gotAction, gotIndex = action, index
			trace2 = append(trace2, "global:"+action.Key)
		}),
		DialogCloseOnAction(true),
		DialogActions([]DialogAction{
			{Key: "run", Text: "执行", OnClick: func() { trace2 = append(trace2, "click") }},
			{Key: "blocked", Text: "禁用动作", Disabled: true, OnClick: func() { trace2 = append(trace2, "blocked-click") }},
		}),
	)
	defer tt2.Close()
	_ = tt2.Click("禁用动作")
	tt2.Frame()
	if !open2.Get() || len(trace2) != 0 || closes2 != 0 {
		t.Fatalf("CloseOnAction=true 时禁用动作仍不应关闭/回调: open=%v trace=%v closes=%d", open2.Get(), trace2, closes2)
	}
	if err := tt2.Click("执行"); err != nil {
		t.Fatalf("点击执行失败: %v", err)
	}
	tt2.Frame()
	if open2.Get() || !slices.Equal(trace2, []string{"click", "global:run", "close"}) || closes2 != 1 {
		t.Fatalf("CloseOnAction=true 应先 OnClick→OnAction 再 close: open=%v trace=%v closes=%d", open2.Get(), trace2, closes2)
	}
	if gotAction.Key != "run" || gotAction.Text != "执行" || gotIndex != 0 {
		t.Fatalf("OnAction 应收到动作值与行内索引: action=%+v index=%d", gotAction, gotIndex)
	}
	if confirms2 != 0 || cancels2 != 0 {
		t.Fatalf("actions 关闭不应调用旧确认/取消: confirms=%d cancels=%d", confirms2, cancels2)
	}
}
