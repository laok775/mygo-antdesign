package antmobile

import (
	"bytes"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// cardSlotsTester 在亮色主题、指定视口下构建并渲染两帧（布局稳定）。
func cardSlotsTester(t *testing.T, w, h float32, build func()) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(func() {
		Apply(Light())
		build()
	}, w, h)
	tt.Frame()
	tt.Frame()
	t.Cleanup(tt.Close)
	return tt
}

func cardSlotsSameImage(t *testing.T, got, want *ui.Tester, what string) {
	t.Helper()
	gi, wi := got.Image(), want.Image()
	if bytes.Equal(gi.Pix, wi.Pix) {
		return
	}
	if gi.Bounds() != wi.Bounds() {
		t.Fatalf("%s: 尺寸不一致 got=%v want=%v", what, gi.Bounds(), wi.Bounds())
	}
	b := gi.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			g, w := gi.RGBAAt(x, y), wi.RGBAAt(x, y)
			if g != w {
				t.Fatalf("%s: 首个差异像素(%d,%d) got=%v want=%v", what, x, y, g, w)
			}
		}
	}
	t.Fatalf("%s: 存在像素差异", what)
}

func cardSlotsSameRect(t *testing.T, got, want ui.Rect, what string) {
	t.Helper()
	const eps = 0.05
	if math.Abs(float64(got.X-want.X)) > eps ||
		math.Abs(float64(got.Y-want.Y)) > eps ||
		math.Abs(float64(got.W-want.W)) > eps ||
		math.Abs(float64(got.H-want.H)) > eps {
		t.Fatalf("%s 矩形不一致: got=%+v want=%+v", what, got, want)
	}
}

// TestUIUXMobileCardSlotsPrecedenceAndHeader：自定义 Title/Icon/Extra 节点可见，
// 非 nil 闭包优先于旧字符串，且仅自定义 extra/icon/title 槽位也会建立 header。
func TestUIUXMobileCardSlotsPrecedenceAndHeader(t *testing.T) {
	tok := Light()
	body := func() { ui.Text("卡片正文") }
	tt := cardSlotsTester(t, 390, 240, func() {
		Card(body,
			CardTitle("旧标题"), CardTitleContent(func() { ui.Text("自定义标题") }),
			CardSubtitle("旧副标题"), CardSubtitleContent(func() { ui.Text("自定义副标题") }),
			CardExtra("旧附加"), CardExtraContent(func() { ui.Text("自定义附加") }),
			CardFooter("旧页脚"), CardFooterContent(func() { ui.Text("自定义页脚") }),
			CardIcon(IconHeartOutline),
			CardIconContent(func() {
				ui.Box().Label("自定义图标").Style(s.Width(18), s.Height(18), s.Background(tok.Primary))
			}),
		)
	})
	for _, want := range []string{"自定义标题", "自定义副标题", "自定义附加", "自定义页脚", "自定义图标"} {
		if _, ok := tt.Find(want); !ok {
			t.Fatalf("应渲染自定义槽位节点 %q，texts=%v", want, tt.Texts())
		}
	}
	for _, old := range []string{"旧标题", "旧副标题", "旧附加", "旧页脚"} {
		if _, ok := tt.Find(old); ok {
			t.Fatalf("非 nil 内容闭包应优先于旧字符串并忽略 %q", old)
		}
	}
	title, _ := tt.Find("自定义标题")
	icon, _ := tt.Find("自定义图标")
	if math.Abs(float64(title.X-(icon.X+icon.W)-8)) > 0.75 {
		t.Fatalf("自定义 icon 槽与标题列应保持 8px gap: icon=%+v title=%+v", icon, title)
	}

	// 仅自定义 title：header 出现，标题在卡片内左边界。
	onlyTitle := cardSlotsTester(t, 390, 200, func() {
		Card(body, CardTitleContent(func() { ui.Text("仅自定义标题") }))
	})
	ot, ok := onlyTitle.Find("仅自定义标题")
	if !ok {
		t.Fatal("仅 CardTitleContent 也应建立 header 并显示标题")
	}
	ob, _ := onlyTitle.Find("卡片正文")
	if math.Abs(float64(ot.X-ob.X)) > 0.75 {
		t.Fatalf("仅自定义标题应与正文同左边界: title=%+v body=%+v", ot, ob)
	}

	// 仅自定义 extra：header 出现且节点右对齐到卡片内容右边界（宽 390 - 左右 12）。
	onlyExtra := cardSlotsTester(t, 390, 200, func() {
		Card(body, CardExtraContent(func() { ui.Text("仅自定义附加") }))
	})
	oe, ok := onlyExtra.Find("仅自定义附加")
	if !ok {
		t.Fatal("仅 CardExtraContent 也应建立 header 并显示 extra")
	}
	eb, _ := onlyExtra.Find("卡片正文")
	if math.Abs(float64(oe.X+oe.W-eb.X-eb.W)) > 0.75 {
		t.Fatalf("仅自定义 extra 应右对齐正文右边界: extra=%+v body=%+v", oe, eb)
	}

	// 仅自定义 icon：header 出现（旧 CardIcon 单独不建立 header 的行为不变）。
	bodyOnly := cardSlotsTester(t, 390, 200, func() { Card(body) })
	onlyIcon := cardSlotsTester(t, 390, 200, func() {
		Card(body, CardIconContent(func() {
			ui.Box().Label("仅自定义图标").Style(s.Width(18), s.Height(18), s.Background(tok.Primary))
		}))
	})
	oi, ok := onlyIcon.Find("仅自定义图标")
	if !ok {
		t.Fatal("仅 CardIconContent 也应建立 header 并显示自定义图标")
	}
	oib, _ := onlyIcon.Find("卡片正文")
	bb, _ := bodyOnly.Find("卡片正文")
	if !(oib.Y > bb.Y+20) {
		t.Fatalf("仅自定义 icon 时 header 应占位并把正文下移: icon=%+v bodyY=%v bodyOnlyY=%v", oi, oib.Y, bb.Y)
	}
	if math.Abs(float64(oi.X-bb.X)) > 0.75 {
		t.Fatalf("仅自定义 icon 应与正文同左边界: icon=%+v body=%+v", oi, bb)
	}

	// 旧 CardIcon 字符串单独仍不建立 header（保持已有契约）。
	oldIconOnly := cardSlotsTester(t, 390, 200, func() { Card(body, CardIcon(IconHeartOutline)) })
	cardSlotsSameImage(t, oldIconOnly, bodyOnly, "单独旧 CardIcon 不应创建 header")
}

// TestUIUXMobileCardSlotsNilFallbacks：nil 闭包（以及 nil CardOption）回退旧
// 字符串与旧 CardIcon SVG 路径；旧字符串像素/几何不变。
func TestUIUXMobileCardSlotsNilFallbacks(t *testing.T) {
	body := func() { ui.Text("卡片正文") }
	oldTT := cardSlotsTester(t, 390, 240, func() {
		Card(body,
			CardTitle("回退标题"), CardSubtitle("回退副标题"),
			CardExtra("回退附加"), CardFooter("回退页脚"),
			CardIcon(IconHeartOutline),
		)
	})
	nilTT := cardSlotsTester(t, 390, 240, func() {
		Card(body,
			CardTitle("回退标题"), CardSubtitle("回退副标题"),
			CardExtra("回退附加"), CardFooter("回退页脚"),
			CardIcon(IconHeartOutline),
			CardTitleContent(nil), CardSubtitleContent(nil),
			CardExtraContent(nil), CardFooterContent(nil),
			CardIconContent(nil), CardOption(nil),
		)
	})
	cardSlotsSameImage(t, nilTT, oldTT, "nil 内容闭包与 nil Option 应回退旧字符串/SVG")
	for _, text := range []string{"回退标题", "回退副标题", "回退附加", "回退页脚"} {
		if _, ok := nilTT.Find(text); !ok {
			t.Fatalf("nil 回退后应仍显示旧文本 %q", text)
		}
	}
}

// TestUIUXMobileCardSlotsTextParity：旧字符串与等内容的 ui.Text 自定义节点
// 在 title/subtitle/extra/footer 四个槽位上逐像素、逐矩形一致；节点自身显式
// 样式优先于槽位继承样式。
func TestUIUXMobileCardSlotsTextParity(t *testing.T) {
	tok := Light()
	body := func() { ui.Text("卡片正文") }
	const (
		title    = "订单卡片"
		subtitle = "副标题说明"
		extra    = "查看"
		footer   = "页脚文字"
	)
	newOld := func() *ui.Tester {
		return cardSlotsTester(t, 390, 260, func() {
			Card(body,
				CardTitle(title), CardSubtitle(subtitle), CardExtra(extra), CardFooter(footer),
				CardIcon(IconHeartOutline),
			)
		})
	}
	oldTT := newOld()
	for _, text := range []string{title, subtitle, extra, footer} {
		if _, ok := oldTT.Find(text); !ok {
			t.Fatalf("旧字符串卡片应显示 %q", text)
		}
	}
	cases := []struct {
		name string
		opt  CardOption
	}{
		{"title", CardTitleContent(func() { ui.Text(title) })},
		{"subtitle", CardSubtitleContent(func() { ui.Text(subtitle) })},
		{"extra", CardExtraContent(func() { ui.Text(extra) })},
		{"footer", CardFooterContent(func() { ui.Text(footer) })},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var tt *ui.Tester
			switch tc.name {
			case "title":
				tt = cardSlotsTester(t, 390, 260, func() {
					Card(body, tc.opt, CardSubtitle(subtitle), CardExtra(extra), CardFooter(footer), CardIcon(IconHeartOutline))
				})
			case "subtitle":
				tt = cardSlotsTester(t, 390, 260, func() {
					Card(body, CardTitle(title), tc.opt, CardExtra(extra), CardFooter(footer), CardIcon(IconHeartOutline))
				})
			case "extra":
				tt = cardSlotsTester(t, 390, 260, func() {
					Card(body, CardTitle(title), CardSubtitle(subtitle), tc.opt, CardFooter(footer), CardIcon(IconHeartOutline))
				})
			case "footer":
				tt = cardSlotsTester(t, 390, 260, func() {
					Card(body, CardTitle(title), CardSubtitle(subtitle), CardExtra(extra), tc.opt, CardIcon(IconHeartOutline))
				})
			}
			for _, text := range []string{title, subtitle, extra, footer} {
				got, ok := tt.Find(text)
				if !ok {
					t.Fatalf("%s 自定义槽位卡片缺少文本 %q", tc.name, text)
				}
				want, _ := oldTT.Find(text)
				cardSlotsSameRect(t, got, want, tc.name+"/"+text)
			}
			cardSlotsSameImage(t, tt, oldTT, tc.name+" 自定义 ui.Text 应与旧字符串逐像素一致")
		})
	}

	t.Run("combined", func(t *testing.T) {
		tt := cardSlotsTester(t, 390, 260, func() {
			Card(body,
				CardTitleContent(func() { ui.Text(title) }),
				CardSubtitleContent(func() { ui.Text(subtitle) }),
				CardExtraContent(func() { ui.Text(extra) }),
				CardFooterContent(func() { ui.Text(footer) }),
				CardIconContent(func() { Icon(IconHeartOutline, IconSizeDIP(18)) }),
			)
		})
		for _, text := range []string{title, subtitle, extra, footer} {
			got, ok := tt.Find(text)
			if !ok {
				t.Fatalf("全自定义文本槽位缺少 %q", text)
			}
			want, _ := oldTT.Find(text)
			cardSlotsSameRect(t, got, want, "combined/"+text)
		}
		cardSlotsSameImage(t, tt, oldTT, "全自定义文本槽位（含同图标）应与旧字符串卡片逐像素一致")
	})

	t.Run("explicit-style", func(t *testing.T) {
		tt := cardSlotsTester(t, 390, 200, func() {
			Card(body, CardTitleContent(func() {
				ui.Text(title).Style(s.FontSize(24), s.TextColor(tok.Primary), s.FontWeight(400))
			}))
		})
		got, ok := tt.Find(title)
		if !ok {
			t.Fatal("显式样式标题节点应可见")
		}
		if got.H <= 21.5 {
			t.Fatalf("节点显式 FontSize(24) 应覆盖槽位继承的 15px 行高: rect=%+v", got)
		}
		img := tt.Image()
		primary := 0
		for y := int(math.Floor(float64(got.Y))); y < int(math.Ceil(float64(got.Y+got.H))); y++ {
			for x := int(math.Floor(float64(got.X))); x < int(math.Ceil(float64(got.X+got.W))); x++ {
				if x < img.Bounds().Min.X || y < img.Bounds().Min.Y || x >= img.Bounds().Max.X || y >= img.Bounds().Max.Y {
					continue
				}
				px := img.RGBAAt(x, y)
				if cardSlotsAbsInt(int(px.R)-int(tok.Primary.R)) <= 2 &&
					cardSlotsAbsInt(int(px.G)-int(tok.Primary.G)) <= 2 &&
					cardSlotsAbsInt(int(px.B)-int(tok.Primary.B)) <= 2 {
					primary++
				}
			}
		}
		if primary == 0 {
			t.Fatal("节点显式 TextColor(Primary) 应覆盖槽位继承的主文本色")
		}
	})
}

func cardSlotsAbsInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// TestUIUXMobileCardSlotsIconLayout：自定义 icon 槽至少 18 DIP、与标题列 8px
// gap、内容居中并继承主文本色；旧 CardIcon SVG 槽位不变；任意节点不被强制
// 为 18 DIP。
func TestUIUXMobileCardSlotsIconLayout(t *testing.T) {
	tok := Light()
	body := func() { ui.Text("卡片正文") }
	baseTT := cardSlotsTester(t, 390, 200, func() { Card(body, CardTitle("订单卡片")) })
	baseTitle, _ := baseTT.Find("订单卡片")

	oldIconTT := cardSlotsTester(t, 390, 200, func() {
		Card(body, CardTitle("订单卡片"), CardIcon(IconHeartOutline))
	})
	oldTitle, _ := oldIconTT.Find("订单卡片")
	if d := oldTitle.X - baseTitle.X; math.Abs(float64(d-26)) > 0.75 {
		t.Fatalf("旧 CardIcon 应保持 18+8 的 26px 标题位移: delta=%v base=%+v old=%+v", d, baseTitle, oldTitle)
	}

	custom18TT := cardSlotsTester(t, 390, 200, func() {
		Card(body, CardTitle("订单卡片"), CardIconContent(func() {
			ui.Box().Label("自定义图标").Children(func() { Icon(IconHeartOutline, IconSizeDIP(18)) })
		}))
	})
	icon, ok := custom18TT.Find("自定义图标")
	if !ok {
		t.Fatal("自定义 18 DIP 图标节点应可定位")
	}
	customTitle, _ := custom18TT.Find("订单卡片")
	if math.Abs(float64(icon.W-18)) > 0.05 || math.Abs(float64(icon.H-18)) > 0.05 {
		t.Fatalf("自定义 18 DIP 图标节点尺寸应保持 18×18: %+v", icon)
	}
	if math.Abs(float64(customTitle.X-(icon.X+icon.W)-8)) > 0.75 {
		t.Fatalf("自定义图标槽与标题列应保持 8px gap: icon=%+v title=%+v", icon, customTitle)
	}
	if d := customTitle.X - baseTitle.X; math.Abs(float64(d-26)) > 0.75 {
		t.Fatalf("自定义 18 DIP 图标槽应把标题右移 26px: delta=%v title=%+v", d, customTitle)
	}
	if math.Abs(float64(icon.Center().Y-customTitle.Center().Y)) > 0.75 {
		t.Fatalf("自定义图标应与标题垂直居中: icon=%+v title=%+v", icon, customTitle)
	}
	t.Logf("icon18: icon=%+v title=%+v deltaX=%.2f gap=%.2f centerDy=%.2f",
		icon, customTitle, customTitle.X-baseTitle.X,
		customTitle.X-(icon.X+icon.W), icon.Center().Y-customTitle.Center().Y)
	cardSlotsSameRect(t, customTitle, oldTitle, "自定义 18 DIP 图标 vs 旧 CardIcon 标题")
	cardSlotsSameImage(t, custom18TT, oldIconTT, "自定义 18 DIP 图标应与旧 CardIcon 像素一致")
	// 文本色继承：图标内部实色像素应为主题主文本色（不是未设置的默认色）。
	img := custom18TT.Image()
	textColorPixels := 0
	for y := int(math.Floor(float64(icon.Y))); y < int(math.Ceil(float64(icon.Y+icon.H))); y++ {
		for x := int(math.Floor(float64(icon.X))); x < int(math.Ceil(float64(icon.X+icon.W))); x++ {
			if x < img.Bounds().Min.X || y < img.Bounds().Min.Y || x >= img.Bounds().Max.X || y >= img.Bounds().Max.Y {
				continue
			}
			px := img.RGBAAt(x, y)
			if cardSlotsAbsInt(int(px.R)-int(tok.Text.R)) <= 8 &&
				cardSlotsAbsInt(int(px.G)-int(tok.Text.G)) <= 8 &&
				cardSlotsAbsInt(int(px.B)-int(tok.Text.B)) <= 8 {
				textColorPixels++
			}
		}
	}
	if textColorPixels == 0 {
		t.Fatal("自定义图标未继承主题主文本色 tok.Text")
	}

	// 任意节点不强制 18：22 DIP 节点撑开槽位，标题 gap 仍为 8px，内容不裁切。
	largeTT := cardSlotsTester(t, 390, 200, func() {
		Card(body, CardTitle("订单卡片"), CardIconContent(func() {
			ui.Box().Label("大图标").Children(func() { Icon(IconHeartOutline, IconSizeDIP(22)) })
		}))
	})
	large, ok := largeTT.Find("大图标")
	if !ok {
		t.Fatal("22 DIP 自定义图标不应被裁掉")
	}
	largeTitle, _ := largeTT.Find("订单卡片")
	if math.Abs(float64(large.W-22)) > 0.05 || math.Abs(float64(large.H-22)) > 0.05 {
		t.Fatalf("22 DIP 内容应按实际尺寸撑开槽位: %+v", large)
	}
	if d := largeTitle.X - (large.X + large.W); math.Abs(float64(d-8)) > 0.75 {
		t.Fatalf("大图标槽与标题列 gap 应仍为 8px: icon=%+v title=%+v", large, largeTitle)
	}
	if d := largeTitle.X - baseTitle.X; math.Abs(float64(d-30)) > 0.75 {
		t.Fatalf("22 DIP 内容应按实际宽度把标题右移 30px（非强制 26）: delta=%v", d)
	}
	t.Logf("icon22: icon=%+v title=%+v deltaX=%.2f gap=%.2f",
		large, largeTitle, largeTitle.X-baseTitle.X, largeTitle.X-(large.X+large.W))

	// Badge 作为自定义 icon：18 DIP 槽居中、与标题垂直居中、继承槽位文字色。
	badgeTT := cardSlotsTester(t, 390, 200, func() {
		Card(body, CardTitle("订单卡片"), CardIconContent(func() {
			ui.Box().Label("徽标图标").Children(func() { Badge("5") })
		}))
	})
	badge, ok := badgeTT.Find("徽标图标")
	if !ok {
		t.Fatal("Badge 图标节点应可定位")
	}
	badgeTitle, _ := badgeTT.Find("订单卡片")
	slotW := math.Max(18, float64(badge.W))
	if d := badgeTitle.X - baseTitle.X; math.Abs(float64(d)-slotW-8) > 0.75 {
		t.Fatalf("Badge icon 槽宽应为 max(18, 内容宽) 加 8px gap: badge=%+v titleDelta=%v slotW=%v", badge, d, slotW)
	}
	if wantCenterX := float64(badgeTitle.X) - 8 - slotW/2; math.Abs(float64(badge.Center().X)-wantCenterX) > 0.75 {
		t.Fatalf("Badge 应在 18 DIP 槽内水平居中: badge=%+v title=%+v wantCenterX=%v", badge, badgeTitle, wantCenterX)
	}
	if math.Abs(float64(badge.Center().Y-badgeTitle.Center().Y)) > 0.75 {
		t.Fatalf("Badge 图标应与标题垂直居中: badge=%+v title=%+v", badge, badgeTitle)
	}
	t.Logf("badge: badge=%+v title=%+v deltaX=%.2f slotW=%.2f", badge, badgeTitle, badgeTitle.X-baseTitle.X, slotW)
}

// TestUIUXMobileCardSlotsClicks：ExtraContent 内 Button / Switch 命中自身且
// 不误触 header/card；点击 Badge/标题仍按 header→root、body→root 既有语义触发。
func TestUIUXMobileCardSlotsClicks(t *testing.T) {
	type counts struct {
		header, root, body, button int
	}
	sw := ui.NewSignal(false)
	cts := &counts{}
	tt := cardSlotsTester(t, 390, 300, func() {
		ui.Column().Style(s.Gap(dip8)).Children(func() {
			Card(func() { ui.Text("卡片正文") },
				CardTitle("订单卡片"),
				CardExtraContent(func() {
					ui.Row().Style(s.Gap(dip8), s.Align(s.Center)).Children(func() {
						Button("操作", ButtonSize(SizeSmall), ButtonOnClick(func() { cts.button++ }))
						Badge("5")
					})
				}),
				CardOnHeaderClick(func() { cts.header++ }),
				CardOnBodyClick(func() { cts.body++ }),
				CardOnClick(func() { cts.root++ }),
				CardAriaLabel("订单卡片"),
			)
			Card(func() { ui.Text("通知正文") },
				CardTitle("通知设置"),
				CardExtraContent(func() { Switch(sw, SwitchAriaLabel("通知开关")) }),
				CardOnHeaderClick(func() { cts.header++ }),
				CardOnBodyClick(func() { cts.body++ }),
				CardOnClick(func() { cts.root++ }),
				CardAriaLabel("通知设置"),
			)
		})
	})
	click := func(label string) {
		t.Helper()
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("找不到可点击目标 %q，texts=%v", label, tt.Texts())
		}
		tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
		tt.Frame()
	}
	expect := func(step string, want counts) {
		t.Helper()
		if *cts != want {
			t.Fatalf("%s: got=%+v want=%+v", step, *cts, want)
		}
	}

	// ExtraContent 内 Button：只触发按钮自身，不触发 header/root/body。
	click("操作")
	expect("click extra button", counts{button: 1})

	// ExtraContent 内 Badge 无自身点击处理器：命中 header，再由 header 调 root 一次。
	click("5")
	expect("click extra badge", counts{header: 1, root: 1, button: 1})

	// 点标题（header 文本）仍先 header 再 root。
	click("订单卡片")
	expect("click title", counts{header: 2, root: 2, button: 1})

	// ExtraContent 内 Switch：只切换自身，不触发 header/root/body。
	click("通知开关")
	if !sw.Get() {
		t.Fatal("点击 ExtraContent 内 Switch 应切换为开启")
	}
	expect("click extra switch", counts{header: 2, root: 2, button: 1})

	// 第二张卡标题仍可点。
	click("通知设置")
	expect("click second title", counts{header: 3, root: 3, button: 1})

	// body 点击只触发 body 再 root，不触发 header。
	click("卡片正文")
	expect("click body", counts{header: 3, root: 4, body: 1, button: 1})
	click("通知正文")
	expect("click second body", counts{header: 3, root: 5, body: 2, button: 1})
}

// TestUIUXMobileCardSlotsWrap：窄宽下长标题/长自定义 extra 自身换行，不裁切、
// 不把对方挤没，标题列与 extra 槽仍保持 8px gap 且不越过卡片内边界。
func TestUIUXMobileCardSlotsWrap(t *testing.T) {
	const (
		longTitle = "这是一段非常长的订单卡片标题用于验证窄宽下换行不会被裁切也不会把右侧内容挤掉"
		longExtra = "补充说明文字很长需要自动换行显示完整内容"
	)
	body := func() { ui.Text("卡片正文") }
	bodyTT := cardSlotsTester(t, 390, 300, func() { Card(body) })
	bodyRect, _ := bodyTT.Find("卡片正文")
	innerLeft, innerRight := bodyRect.X, bodyRect.X+bodyRect.W

	titleTT := cardSlotsTester(t, 390, 300, func() {
		Card(body, CardTitleContent(func() { ui.Text(longTitle) }))
	})
	tr, ok := titleTT.Find(longTitle)
	if !ok {
		t.Fatal("长自定义标题应完整渲染并可定位")
	}
	if tr.H <= 30 {
		t.Fatalf("长标题应在窄宽下换行增高（非 SingleLine 截断）: rect=%+v", tr)
	}
	if tr.X < innerLeft-0.75 || tr.X+tr.W > innerRight+0.75 {
		t.Fatalf("长标题应留在卡片内容区内、不越界: title=%+v inner=[%v,%v]", tr, innerLeft, innerRight)
	}
	titleBody, _ := titleTT.Find("卡片正文")
	if titleBody.Y < tr.Y+tr.H {
		t.Fatalf("长标题换行后正文应位于标题下方而非重叠: title=%+v body=%+v", tr, titleBody)
	}

	extraTT := cardSlotsTester(t, 390, 300, func() {
		Card(body, CardExtraContent(func() { ui.Text(longExtra) }))
	})
	er, ok := extraTT.Find(longExtra)
	if !ok {
		t.Fatal("长自定义 extra 应完整渲染并可定位")
	}
	if er.H <= 20 {
		t.Fatalf("长 extra 应在窄宽下换行增高（非 SingleLine 截断）: rect=%+v", er)
	}
	if er.X+er.W > innerRight+0.75 || er.X < innerLeft-0.75 {
		t.Fatalf("长 extra 应留在卡片内容区内、不越界: extra=%+v inner=[%v,%v]", er, innerLeft, innerRight)
	}
	if math.Abs(float64(er.X+er.W-innerRight)) > 0.75 {
		t.Fatalf("长 extra 应右对齐卡片内容右边界: extra=%+v innerRight=%v", er, innerRight)
	}
	extraBody, _ := extraTT.Find("卡片正文")
	if extraBody.Y < er.Y+er.H {
		t.Fatalf("长 extra 换行后正文应位于其下方而非重叠: extra=%+v body=%+v", er, extraBody)
	}

	bothTT := cardSlotsTester(t, 390, 320, func() {
		Card(body,
			CardTitleContent(func() { ui.Text(longTitle) }),
			CardExtraContent(func() { ui.Text(longExtra) }),
		)
	})
	bt, ok := bothTT.Find(longTitle)
	if !ok {
		t.Fatal("长标题 + 长 extra 时标题应仍可见")
	}
	be, ok := bothTT.Find(longExtra)
	if !ok {
		t.Fatal("长标题 + 长 extra 时 extra 应仍可见")
	}
	if bt.H <= 30 || be.H <= 20 {
		t.Fatalf("长标题与长 extra 都应各自换行增高: title=%+v extra=%+v", bt, be)
	}
	if bt.W <= 40 || be.W <= 40 {
		t.Fatalf("长标题/长 extra 不应互相挤压到不可读宽度: title=%+v extra=%+v", bt, be)
	}
	if gap := be.X - (bt.X + bt.W); gap < 7.5 {
		t.Fatalf("长标题列与 extra 槽应保持 8px gap 且不重叠: title=%+v extra=%+v gap=%v", bt, be, gap)
	}
	if bt.X < innerLeft-0.75 || be.X+be.W > innerRight+0.75 {
		t.Fatalf("长内容应留在卡片内容区内: title=%+v extra=%+v inner=[%v,%v]", bt, be, innerLeft, innerRight)
	}
	bb, _ := bothTT.Find("卡片正文")
	if bb.Y < bt.Y+bt.H || bb.Y < be.Y+be.H {
		t.Fatalf("标题/extra 换行后正文应在整个 header 下方: title=%+v extra=%+v body=%+v", bt, be, bb)
	}
	t.Logf("wrap: longTitle=%+v longExtra=%+v bothTitle=%+v bothExtra=%+v gap=%.2f inner=[%v,%v]",
		tr, er, bt, be, be.X-(bt.X+bt.W), innerLeft, innerRight)
}

// TestUIUXMobileCardSlotsPreserveLocalOptions：带自定义槽位时 CardBackground /
// CardRadiusDIP / CardBordered / CardFlush / CardAriaLabel / CardOnClick 仍生效，
// Flush 只去外层左右内边距而标题/页脚仍保留 12px 内边距。
func TestUIUXMobileCardSlotsPreserveLocalOptions(t *testing.T) {
	tok := Light()
	hits := 0
	tt := cardSlotsTester(t, 390, 240, func() {
		Card(func() { ui.Text("卡片正文") },
			CardTitleContent(func() { ui.Text("自定义标题") }),
			CardExtraContent(func() { ui.Text("自定义附加") }),
			CardFooterContent(func() { ui.Text("自定义页脚") }),
			CardBackground(tok.Box),
			CardRadiusDIP(16),
			CardBordered(true),
			CardFlush(true),
			CardAriaLabel("自定义选项卡片"),
			CardOnClick(func() { hits++ }),
		)
	})
	info, ok := tt.AccessByRole(ui.RoleButton, "自定义选项卡片")
	if !ok || !info.Focusable {
		t.Fatalf("自定义槽位卡片的 CardAriaLabel/可点 RoleButton 语义应保留: ok=%v info=%+v", ok, info)
	}
	title, ok := tt.Find("自定义标题")
	if !ok {
		t.Fatal("自定义标题应可见")
	}
	footer, ok := tt.Find("自定义页脚")
	if !ok {
		t.Fatal("自定义页脚应可见")
	}
	if title.X < 11.5 || footer.X < 11.5 {
		t.Fatalf("CardFlush 时标题/页脚仍应保留左右 12px 内边距: title=%+v footer=%+v", title, footer)
	}
	img := tt.Image()
	b := info.Bounds
	px := img.RGBAAt(int(b.X+8), int(b.Y+8))
	if px.R != tok.Box.R || px.G != tok.Box.G || px.B != tok.Box.B {
		t.Fatalf("CardBackground 应在自定义槽位卡片上生效: pixel=%v want=%v", px, tok.Box)
	}
	if err := tt.Click("自定义选项卡片"); err != nil {
		t.Fatalf("按 CardAriaLabel 点击带自定义槽位的卡片失败: %v", err)
	}
	if hits != 1 {
		t.Fatalf("CardOnClick 应仍触发一次: hits=%d", hits)
	}
}
