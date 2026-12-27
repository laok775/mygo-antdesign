package antmobile

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileEllipsisDefaultExpandedAndOnExpand(t *testing.T) {
	const content = "一段很长的描述文字，用于验证省略状态切换，并且确保在三百九十宽度两行限制下一定发生截断，还能继续显示更多后续内容以观察按钮文案的变化。"
	newTT := func(opts ...EllipsisOption) *ui.Tester {
		tt := ui.NewTester(func() {
			Apply(Light())
			Ellipsis(content, opts...)
		}, 390, 160)
		tt.Frame()
		tt.Frame()
		return tt
	}

	base := newTT(EllipsisRows(2), EllipsisExpandable(true))
	defer base.Close()
	if _, ok := base.Find(loc().NoticeExpand); !ok {
		t.Fatal("默认收起应显示展开按钮")
	}
	if _, ok := base.Find(loc().NoticeCollapse); ok {
		t.Fatal("默认收起不应显示收起按钮")
	}
	explicitFalse := newTT(EllipsisRows(2), EllipsisExpandable(true),
		EllipsisDefaultExpanded(false), EllipsisOnExpand(nil))
	defer explicitFalse.Close()
	if !bytes.Equal(base.Image().Pix, explicitFalse.Image().Pix) {
		t.Fatal("默认/显式 defaultExpanded(false)+onExpand(nil) 应与未传新 Option 整图一致")
	}

	var calls []bool
	expandedTT := newTT(EllipsisRows(2), EllipsisExpandable(true),
		EllipsisDefaultExpanded(true), EllipsisOnExpand(func(expanded bool) {
			calls = append(calls, expanded)
		}))
	defer expandedTT.Close()
	if len(calls) != 0 {
		t.Fatalf("defaultExpanded 初始化不应触发 onExpand: calls=%v", calls)
	}
	if _, ok := expandedTT.Find(loc().NoticeCollapse); !ok {
		t.Fatal("defaultExpanded(true) 初始应显示收起按钮")
	}
	if _, ok := expandedTT.Find(loc().NoticeExpand); ok {
		t.Fatal("defaultExpanded(true) 初始不应显示展开按钮")
	}
	if bytes.Equal(base.Image().Pix, expandedTT.Image().Pix) {
		t.Fatal("defaultExpanded(true) 初始应与默认收起整图不同（显示全文）")
	}
	fullPix := append([]byte(nil), expandedTT.Image().Pix...)

	if err := expandedTT.Click(loc().NoticeCollapse); err != nil {
		t.Fatalf("点击收起失败: %v", err)
	}
	expandedTT.Frame()
	if !reflect.DeepEqual(calls, []bool{false}) {
		t.Fatalf("收起点击后 onExpand 应收到 [false]: %v", calls)
	}
	if _, ok := expandedTT.Find(loc().NoticeExpand); !ok {
		t.Fatal("收起后应显示展开按钮")
	}
	if _, ok := expandedTT.Find(loc().NoticeCollapse); ok {
		t.Fatal("收起后不应显示收起按钮")
	}
	if !bytes.Equal(base.Image().Pix, expandedTT.Image().Pix) {
		t.Fatal("defaultExpanded(true) 点击收起后应与默认收起整图一致")
	}

	if err := expandedTT.Click(loc().NoticeExpand); err != nil {
		t.Fatalf("点击展开失败: %v", err)
	}
	expandedTT.Frame()
	if !reflect.DeepEqual(calls, []bool{false, true}) {
		t.Fatalf("再次展开后 onExpand 应收到 [false true]: %v", calls)
	}
	if !bytes.Equal(fullPix, expandedTT.Image().Pix) {
		t.Fatal("再次展开后应回到初始 defaultExpanded 全文整图")
	}

	collapsedOrder := newTT(EllipsisRows(2), EllipsisExpandable(true),
		EllipsisDefaultExpanded(true), EllipsisDefaultExpanded(false))
	defer collapsedOrder.Close()
	if !bytes.Equal(base.Image().Pix, collapsedOrder.Image().Pix) {
		t.Fatal("EllipsisDefaultExpanded 后传 false 应生效")
	}
	expandedOrder := newTT(EllipsisRows(2), EllipsisExpandable(true),
		EllipsisDefaultExpanded(false), EllipsisDefaultExpanded(true))
	defer expandedOrder.Close()
	if !bytes.Equal(fullPix, expandedOrder.Image().Pix) {
		t.Fatal("EllipsisDefaultExpanded 后传 true 应生效")
	}
	var firstCalls, secondCalls []bool
	callbackOrder := newTT(EllipsisRows(2), EllipsisExpandable(true),
		EllipsisOnExpand(func(expanded bool) { firstCalls = append(firstCalls, expanded) }),
		EllipsisOnExpand(func(expanded bool) { secondCalls = append(secondCalls, expanded) }))
	defer callbackOrder.Close()
	if err := callbackOrder.Click(loc().NoticeExpand); err != nil {
		t.Fatalf("回调后传测试点击失败: %v", err)
	}
	callbackOrder.Frame()
	if len(firstCalls) != 0 || !reflect.DeepEqual(secondCalls, []bool{true}) {
		t.Fatalf("EllipsisOnExpand 后传回调应覆盖前一个: first=%v second=%v", firstCalls, secondCalls)
	}

	noToggleBase := newTT(EllipsisRows(2))
	defer noToggleBase.Close()
	noToggleFalse := newTT(EllipsisRows(2), EllipsisDefaultExpanded(false))
	defer noToggleFalse.Close()
	if !bytes.Equal(noToggleBase.Image().Pix, noToggleFalse.Image().Pix) {
		t.Fatal("无 Expandable 时 defaultExpanded(false) 应与默认整图一致")
	}
	noToggleExpanded := newTT(EllipsisRows(2), EllipsisDefaultExpanded(true))
	defer noToggleExpanded.Close()
	if bytes.Equal(noToggleBase.Image().Pix, noToggleExpanded.Image().Pix) {
		t.Fatal("无 Expandable 时 defaultExpanded(true) 也应显示全文")
	}
	if _, ok := noToggleExpanded.Find(loc().NoticeExpand); ok {
		t.Fatal("无 Expandable 时不应出现展开按钮")
	}
	if _, ok := noToggleExpanded.Find(loc().NoticeCollapse); ok {
		t.Fatal("无 Expandable 时不应出现收起按钮")
	}
}
