package extrademo_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	"github.com/lishuangquan1987/mygo-antdesign/v2/samples/extrademo"
)

// newUploadDemoTester 在亮色桌面宿主中构建 UploadDemo；720×520 足以放下
// 拖放区、预置文件行与说明文案，且不会打开系统文件对话框。
func newUploadDemoTester(t *testing.T) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		extrademo.UploadDemo()
	}, 720, 520)
	tt.SetLocale("zh-Hans")
	t.Cleanup(tt.Close)
	tt.Frame()
	tt.Frame()
	return tt
}

// settleUploadDemo 等列表行 300ms 退场动画结束并稳定布局。
func settleUploadDemo(tt *ui.Tester) {
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	tt.Frame()
}

// TestUploadDemoPrefilledFileItemRenderAndRemoval 覆盖 UploadDemo 的首屏
// 预置文件与两个新示例 Tag：预置「设计规范.pdf」、行首 UploadItemRender 的
// 「自定义行」、文件名后 UploadListExtra 的「已选」与「已选 1 / 3 个文件」
// 说明首屏都可见；点击行内「移除 设计规范.pdf」后文件行/两个 Tag/说明文案
// 一起消失，拖放区保持、无 panic。不打开系统对话框，也不点拖放区。
func TestUploadDemoPrefilledFileItemRenderAndRemoval(t *testing.T) {
	tt := newUploadDemoTester(t)

	for _, want := range []string{
		"设计规范.pdf",
		"自定义行",
		"已选",
		"已选 1 / 3 个文件",
		"移除 设计规范.pdf",
		"点击选择或拖拽文件到此处",
	} {
		if !tt.HasText(want) {
			t.Fatalf("UploadDemo 首屏缺少 %q；texts=%q", want, tt.Texts())
		}
	}
	// 两个 Tag 是独立可见文本（证据在 Tester.Texts / Find），不是整段说明文案。
	for _, tag := range []string{"自定义行", "已选"} {
		if !tt.HasExactText(tag) {
			t.Errorf("Tag 文本 %q 未作为独立文本出现；texts=%q", tag, tt.Texts())
		}
	}

	// 行内结构顺序：自定义行(ItemRender) → 文件名 → 已选(ListExtra) → 移除按钮。
	// 仅断言先后，不把 R16-03 的「已选未紧邻文件名」固化成正确布局。
	customTag, ok := tt.Find("自定义行")
	if !ok {
		t.Fatal("未找到「自定义行」Tag 的可见边界")
	}
	fileName, ok := tt.Find("设计规范.pdf")
	if !ok {
		t.Fatal("未找到预置文件名「设计规范.pdf」的可见边界")
	}
	selectedTag, ok := tt.Find("已选")
	if !ok {
		t.Fatal("未找到「已选」Tag 的可见边界")
	}
	removeButton, ok := tt.Find("移除 设计规范.pdf")
	if !ok {
		t.Fatal("未找到「移除 设计规范.pdf」按钮的可见边界")
	}
	if !(customTag.X < fileName.X && fileName.X < selectedTag.X && selectedTag.X < removeButton.X) {
		t.Fatalf("文件行元素顺序异常：自定义行.X=%.1f 文件名.X=%.1f 已选.X=%.1f 移除按钮.X=%.1f",
			customTag.X, fileName.X, selectedTag.X, removeButton.X)
	}

	// 点击行内移除：文件退场后文件名、两个 Tag、计数说明均消失，拖放区仍在。
	if err := tt.Click("移除 设计规范.pdf"); err != nil {
		t.Fatalf("点击「移除 设计规范.pdf」失败：%v", err)
	}
	settleUploadDemo(tt)
	for _, gone := range []string{
		"设计规范.pdf",
		"自定义行",
		"已选",
		"已选 1 / 3 个文件",
		"移除 设计规范.pdf",
	} {
		if tt.HasText(gone) {
			t.Fatalf("移除预置文件后仍显示 %q；texts=%q", gone, tt.Texts())
		}
	}
	if !tt.HasText("点击选择或拖拽文件到此处") {
		t.Fatalf("移除文件后拖放区不应消失：%q", tt.Texts())
	}
	if got := fmt.Sprint(tt.Texts()); got == "" {
		t.Fatal("移除后视图无任何文本（疑似渲染失败）")
	}
}
