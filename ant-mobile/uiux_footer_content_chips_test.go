package antmobile

import (
	"bytes"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileFooterContent(t *testing.T) {
	mk := func(opts ...FooterOption) *ui.Tester {
		t.Helper()
		tt := ui.NewTester(func() {
			Apply(Light())
			Footer(opts...)
		}, 390, 180)
		tt.Frame()
		tt.Frame()
		return tt
	}
	def := mk(FooterLinks([]string{"官网"}))
	defer def.Close()
	empty := mk(FooterLinks([]string{"官网"}), FooterContent(""))
	defer empty.Close()
	if !bytes.Equal(def.Image().Pix, empty.Image().Pix) {
		t.Fatal("FooterContent(\"\") 应与未传整图一致")
	}

	tt := mk(FooterLinks([]string{"官网"}), FooterContent("版权所有 © 2026"))
	defer tt.Close()
	cr, ok := tt.Find("版权所有 © 2026")
	if !ok {
		t.Fatal("FooterContent 文案应可见可定位")
	}
	lr, ok := tt.Find("官网")
	if !ok {
		t.Fatal("FooterLinks 链接应仍可见")
	}
	if cr.Y <= lr.Y+lr.H/2 {
		t.Fatalf("FooterContent 应位于链接行之后: link=%+v content=%+v", lr, cr)
	}
	if bytes.Equal(def.Image().Pix, tt.Image().Pix) {
		t.Fatal("FooterContent 非空应改变画面")
	}
}

func TestUIUXMobileFooterChips(t *testing.T) {
	mk := func(opts ...FooterOption) *ui.Tester {
		t.Helper()
		tt := ui.NewTester(func() {
			Apply(Light())
			Footer(opts...)
		}, 390, 180)
		tt.Frame()
		tt.Frame()
		return tt
	}
	fired := []int{}
	linkClicks := 0
	chips := []FooterChip{{Text: "帮助"}, {Text: "反馈", Link: true}}
	tt := mk(
		FooterLinks([]string{"官网"}),
		FooterContent("版权说明"),
		FooterChips(chips),
		FooterOnChipClick(func(i int) { fired = append(fired, i) }),
		FooterOnLink(func(int) { linkClicks++ }),
	)
	defer tt.Close()
	plain, ok := tt.Find("帮助")
	if !ok {
		t.Fatal("普通 FooterChip 应可见")
	}
	link, ok := tt.Find("反馈")
	if !ok {
		t.Fatal("link 型 FooterChip 应可见")
	}
	content, ok := tt.Find("版权说明")
	if !ok {
		t.Fatal("FooterContent 应仍可见")
	}
	linkText, ok := tt.Find("官网")
	if !ok {
		t.Fatal("FooterLinks 应仍可见")
	}
	if plain.Y <= content.Y || link.Y <= content.Y || content.Y <= linkText.Y {
		t.Fatalf("顺序应为 links < content < chips: linkText=%+v content=%+v plain=%+v link=%+v", linkText, content, plain, link)
	}
	if link.Y != plain.Y {
		t.Fatalf("同一行 chips 应有相同 Y: plain=%+v link=%+v", plain, link)
	}
	if !mathNear(link.X-plain.X, plain.W+12+20+12) {
		t.Fatalf("相邻 chips 的水平间距应含内边距/右距: plain=%+v link=%+v", plain, link)
	}
	// 从文字左侧的 padding 中采样胶囊底色：普通 FillContent #f5f5f5、Link Wathet #e7f1ff。
	plainBg := tt.Image().RGBAAt(int(plain.X)-6, int(plain.Y+plain.H/2))
	linkBg := tt.Image().RGBAAt(int(link.X)-6, int(link.Y+link.H/2))
	if plainBg.R != 245 || plainBg.G != 245 || plainBg.B != 245 {
		t.Fatalf("普通 chip 底色应为 FillContent #f5f5f5: %v", plainBg)
	}
	if linkBg.R != 231 || linkBg.G != 241 || linkBg.B != 255 {
		t.Fatalf("link chip 底色应为 Wathet #e7f1ff: %v", linkBg)
	}

	if _, isButton := tt.AccessByRole(ui.RoleButton, "帮助"); isButton {
		t.Fatal("普通 chip 不应暴露 RoleButton")
	}
	_ = tt.Click("帮助")
	if len(fired) != 0 || linkClicks != 0 {
		t.Fatalf("普通 chip 点击不应触发任何回调: fired=%v linkClicks=%d", fired, linkClicks)
	}
	if _, isButton := tt.AccessByRole(ui.RoleButton, "反馈"); !isButton {
		t.Fatal("link chip 应暴露 RoleButton")
	}
	if err := tt.Click("反馈"); err != nil {
		t.Fatalf("link chip 应可点击: %v", err)
	}
	if !slices.Equal(fired, []int{1}) || linkClicks != 0 {
		t.Fatalf("点击反馈应触发 onChipClick(index=1) 且不触发 onLink: fired=%v linkClicks=%d", fired, linkClicks)
	}
	if err := tt.Click("官网"); err != nil {
		t.Fatalf("FooterLinks 链接应仍可点击: %v", err)
	}
	if linkClicks != 1 || !slices.Equal(fired, []int{1}) {
		t.Fatalf("点官网应只触发 onLink: fired=%v linkClicks=%d", fired, linkClicks)
	}

	empty := mk(FooterLinks([]string{"官网"}), FooterChips(nil), FooterOnChipClick(func(int) {
		t.Fatal("空 chips 不应触发 onChipClick")
	}))
	defer empty.Close()
	base := mk(FooterLinks([]string{"官网"}))
	defer base.Close()
	if !bytes.Equal(base.Image().Pix, empty.Image().Pix) {
		t.Fatal("FooterChips(nil) 应与未传整图一致")
	}
}

func mathNear(got, want float32) bool {
	d := got - want
	return d >= -0.01 && d <= 0.01
}
