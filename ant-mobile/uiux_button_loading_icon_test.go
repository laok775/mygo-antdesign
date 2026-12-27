package antmobile

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileButtonLoadingIcon(t *testing.T) {
	newButton := func(loading bool, opts ...ButtonOption) *ui.Tester {
		base := []ButtonOption{ButtonColor(ColorPrimary)}
		if loading {
			base = append(base, ButtonLoading(true))
		}
		all := append(base, opts...)
		tt := ui.NewTester(func() {
			Apply(Light())
			Button("加载按钮", all...)
		}, 320, 100)
		tt.Frame()
		tt.Frame()
		return tt
	}
	plainLoading := newButton(true)
	defer plainLoading.Close()
	nilIcon := newButton(true, ButtonLoadingIcon(nil))
	defer nilIcon.Close()
	if !bytes.Equal(plainLoading.Image().Pix, nilIcon.Image().Pix) {
		t.Fatal("ButtonLoadingIcon(nil) 应回落默认 DotLoading 并与不传逐像素一致")
	}

	idleCalls := 0
	plainIdle := newButton(false)
	defer plainIdle.Close()
	idle := newButton(false, ButtonLoadingIcon(func() ui.Element {
		idleCalls++
		return ui.Text("不应出现")
	}))
	defer idle.Close()
	if idleCalls != 0 {
		t.Fatalf("未 loading 时不应调用 loadingIcon builder: calls=%d", idleCalls)
	}
	if !bytes.Equal(plainIdle.Image().Pix, idle.Image().Pix) {
		t.Fatal("未 loading 时 ButtonLoadingIcon 不应改变图像")
	}
	if _, ok := idle.Find("不应出现"); ok {
		t.Fatal("未 loading 时自定义加载图不应出现")
	}

	calls := 0
	clicks := 0
	custom := ui.NewTester(func() {
		Apply(Light())
		Button("加载按钮", ButtonColor(ColorPrimary), ButtonLoading(true),
			ButtonLoadingText("处理中"),
			ButtonLoadingIcon(func() ui.Element {
				calls++
				mark := ui.Box().Style(s.Width(18), s.Height(18), s.Background(s.Hex("#ff0000")))
				mark.Label("自定义加载图")
				return mark
			}),
			ButtonOnClick(func() { clicks++ }))
	}, 320, 100)
	defer custom.Close()
	custom.Frame()
	custom.Frame()
	if calls == 0 {
		t.Fatal("loading 时 ButtonLoadingIcon builder 应被调用")
	}
	if bytes.Equal(plainLoading.Image().Pix, custom.Image().Pix) {
		t.Fatal("自定义 loadingIcon 应绘制与默认 DotLoading 不同的加载行")
	}
	iconRect, ok := custom.Find("自定义加载图")
	if !ok || iconRect.W != 18 || iconRect.H != 18 {
		t.Fatalf("自定义加载图应可见且为18×18: ok=%v rect=%+v", ok, iconRect)
	}
	textRect, ok := custom.Find("处理中")
	if !ok {
		t.Fatal("自定义 loadingIcon 时 loadingText 仍应显示")
	}
	if iconRect.X+iconRect.W > textRect.X+0.05 {
		t.Fatalf("自定义加载图应位于 loadingText 左侧: icon=%+v text=%+v", iconRect, textRect)
	}
	info, ok := custom.AccessByRole(ui.RoleButton, "加载按钮")
	if !ok || !info.Disabled {
		t.Fatalf("自定义加载图下加载按钮仍应保留可访问名/Disabled: ok=%v info=%+v", ok, info)
	}
	custom.ClickAt(info.Bounds.Center())
	custom.Frame()
	if clicks != 0 {
		t.Fatalf("自定义 loadingIcon 不应绕开 loading 点击拦截: clicks=%d", clicks)
	}
}
