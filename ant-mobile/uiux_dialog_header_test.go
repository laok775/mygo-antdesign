package antmobile

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileDialogHeader(t *testing.T) {
	mk := func(header *string) (*ui.Tester, *ui.Signal[bool], *int, *int) {
		t.Helper()
		open := ui.NewSignal(true)
		confirmed, canceled := new(int), new(int)
		opts := []DialogOption{
			DialogContent("正文说明"), DialogOkText("继续"), DialogCancelText("返回"),
			DialogOnConfirm(func() { (*confirmed)++ }),
			DialogOnCancel(func() { (*canceled)++ }),
		}
		if header != nil {
			opts = append(opts, DialogHeader(*header))
		}
		tt := ui.NewTester(func() {
			Apply(Light())
			Dialog(open, "弹窗标题", opts...)
		}, 390, 500)
		tt.Frame()
		tt.Frame()
		return tt, open, confirmed, canceled
	}
	def, _, _, _ := mk(nil)
	defer def.Close()
	emptyText := ""
	empty, _, _, _ := mk(&emptyText)
	defer empty.Close()
	if !bytes.Equal(def.Image().Pix, empty.Image().Pix) {
		t.Fatal("DialogHeader(\"\") 应与未传整图一致")
	}

	headerText := "头部提示"
	tt, open, confirmed, canceled := mk(&headerText)
	defer tt.Close()
	hr, ok := tt.Find("头部提示")
	if !ok {
		t.Fatal("DialogHeader 非空时头部文案应可见可定位")
	}
	cr, ok := tt.Find("正文说明")
	if !ok {
		t.Fatal("DialogContent 正文应仍可见")
	}
	if hr.Y >= cr.Y {
		t.Fatalf("DialogHeader 应位于正文上方: header=%+v content=%+v", hr, cr)
	}
	if bytes.Equal(def.Image().Pix, tt.Image().Pix) {
		t.Fatal("DialogHeader 非空应改变对话框画面")
	}
	if _, ok := tt.AccessByRole(ui.RoleDialog, "弹窗标题"); !ok {
		t.Fatal("加 header 后 Dialog 无障碍名仍应为 title")
	}
	if _, ok := tt.AccessByRole(ui.RoleDialog, "头部提示"); ok {
		t.Fatal("DialogHeader 不应替换 Dialog 无障碍名")
	}
	if err := tt.Click("继续"); err != nil {
		t.Fatalf("加 header 后确认按钮应仍可点: %v", err)
	}
	tt.Frame()
	if open.Get() || *confirmed != 1 || *canceled != 0 {
		t.Fatalf("确认后应关闭/OnConfirm1/OnCancel0: open=%v confirmed=%d canceled=%d", open.Get(), *confirmed, *canceled)
	}

	otherText := "另一头部"
	tt2, open2, confirmed2, canceled2 := mk(&otherText)
	defer tt2.Close()
	if err := tt2.Click("返回"); err != nil {
		t.Fatalf("加 header 后取消按钮应仍可点: %v", err)
	}
	tt2.Frame()
	if open2.Get() || *confirmed2 != 0 || *canceled2 != 1 {
		t.Fatalf("取消后应关闭/OnConfirm0/OnCancel1: open=%v confirmed=%d canceled=%d", open2.Get(), *confirmed2, *canceled2)
	}
}
