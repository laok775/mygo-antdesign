package antmobile

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileDialogImage(t *testing.T) {
	mk := func(mode string) (*ui.Tester, *ui.Signal[bool], *int) {
		t.Helper()
		open := ui.NewSignal(true)
		confirmed := new(int)
		tt := ui.NewTester(func() {
			Apply(Light())
			opts := []DialogOption{
				DialogContent("正文说明"), DialogHeader("头部提示"),
				DialogOkText("继续"), DialogCancelText("返回"),
				DialogOnConfirm(func() { (*confirmed)++ }),
			}
			switch mode {
			case "zero":
				opts = append(opts, DialogImage(func() ui.Element { return ui.Element{} }))
			case "image":
				opts = append(opts, DialogImage(func() ui.Element {
					return ui.Box().Style(
						s.Width(dip64), s.Height(dip60), s.Background(s.Hex("#ff0000")),
					).Role(ui.RoleImage).Label("头部图")
				}))
			}
			Dialog(open, "弹窗标题", opts...)
		}, 390, 500)
		tt.Frame()
		tt.Frame()
		return tt, open, confirmed
	}
	def, _, _ := mk("default")
	defer def.Close()
	zero, _, _ := mk("zero")
	defer zero.Close()
	if !bytes.Equal(def.Image().Pix, zero.Image().Pix) {
		t.Fatal("DialogImage(builder 返回零值) 应与未传整图一致")
	}

	tt, open, confirmed := mk("image")
	defer tt.Close()
	if bytes.Equal(def.Image().Pix, tt.Image().Pix) {
		t.Fatal("DialogImage(有效元素) 应改变对话框画面")
	}
	ii, ok := tt.AccessByRole(ui.RoleImage, "头部图")
	if !ok {
		t.Fatal("DialogImage 图片元素应可定位")
	}
	bi, ok := tt.AccessByRole(ui.RoleDialog, "弹窗标题")
	if !ok {
		t.Fatal("加 image 后 Dialog 无障碍名仍应为 title")
	}
	ib, bb := ii.Bounds, bi.Bounds
	near := func(got, want, tol float32) bool {
		d := got - want
		return d >= -tol && d <= tol
	}
	if !near(ib.Y, bb.Y, 0.1) {
		t.Fatalf("image 形态 body 不应有顶部 20px padding，图片应贴顶: image=%+v body=%+v", ib, bb)
	}
	if !near(ib.W, bb.W, 0.1) {
		t.Fatalf("DialogImage 应强制图片宽 Fill 等于 body 宽: image=%+v body=%+v", ib, bb)
	}
	if !near(ib.H, dip60, 0.1) {
		t.Fatalf("图片保留调用方配置高度 60: %+v", ib)
	}
	hr, ok := tt.Find("头部提示")
	if !ok {
		t.Fatal("加 image 后 DialogHeader 应仍可见")
	}
	cr, ok := tt.Find("正文说明")
	if !ok {
		t.Fatal("加 image 后 DialogContent 正文应仍可见")
	}
	gap := hr.Y - (ib.Y + ib.H)
	if !near(gap, dip12, 1.0) {
		t.Fatalf("image 与 header 间距应约 12px: gap=%v image=%+v header=%+v", gap, ib, hr)
	}
	if hr.Y >= cr.Y {
		t.Fatalf("头部仍应在正文上方: header=%+v content=%+v", hr, cr)
	}
	px := tt.Image().RGBAAt(int(ib.X+ib.W/2), int(ib.Y+ib.H/2))
	if px.R != 255 || px.G != 0 || px.B != 0 {
		t.Fatalf("图片中心应见调用方绘制的红色内容: %v", px)
	}
	if err := tt.Click("继续"); err != nil {
		t.Fatalf("加 image 后确认按钮应仍可点: %v", err)
	}
	tt.Frame()
	if open.Get() || *confirmed != 1 {
		t.Fatalf("确认应关闭并触发 OnConfirm 一次: open=%v confirmed=%d", open.Get(), *confirmed)
	}
}
