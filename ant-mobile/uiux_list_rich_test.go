package antmobile

import (
	"bytes"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// newListTester 在亮色主题、390 宽下构建并渲染两帧（布局稳定）。
func newListTester(t *testing.T, w, h float32, build func()) *ui.Tester {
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

// sameImage 要求两张渲染帧逐像素一致；否则报告首个差异像素便于定位。
func sameImage(t *testing.T, got, want *ui.Tester, what string) {
	t.Helper()
	gi, wi := got.Image(), want.Image()
	if bytes.Equal(gi.Pix, wi.Pix) {
		return
	}
	if gi.Bounds() != wi.Bounds() {
		t.Fatalf("%s: 尺寸不一致 got=%v want=%v", what, gi.Bounds(), wi.Bounds())
	}
	for y := 0; y < gi.Bounds().Dy(); y++ {
		for x := 0; x < gi.Bounds().Dx(); x++ {
			g, w := gi.RGBAAt(x, y), wi.RGBAAt(x, y)
			if g != w {
				t.Fatalf("%s: 首个差异像素(%d,%d) got=%v want=%v", what, x, y, g, w)
			}
		}
	}
	t.Fatalf("%s: 存在像素差异", what)
}

// rectAnchorNear 比较左上角位置与高度（忽略因 extra 宽度不同而被 flex 拉伸的
// Text 盒宽度）。
func rectAnchorNear(t *testing.T, got, want ui.Rect, what string) {
	t.Helper()
	const eps = 0.05
	if math.Abs(float64(got.X-want.X)) > eps || math.Abs(float64(got.Y-want.Y)) > eps ||
		math.Abs(float64(got.H-want.H)) > eps {
		t.Fatalf("%s: 位置/高度不一致 got=%+v want=%+v", what, got, want)
	}
}

// TestUIUXMobileListRichSlots：Children（标题下、description 上）、
// DescriptionContent、ExtraContent 的渲染顺序与布局；Title 为空仍布局合理。
func TestUIUXMobileListRichSlots(t *testing.T) {
	tok := Light()
	tt := newListTester(t, 390, 260, func() {
		List([]ListItem{
			{
				Title: "订单标题",
				Children: func() {
					ui.Text("子内容行").Style(s.TextColor(tok.Text), s.FontSize(tok.FontSize7), s.LineHeight(1.5))
				},
				DescriptionContent: func() { ui.Text("描述内容行") },
				ExtraContent:       func() { ui.Text("右侧内容") },
				Arrow:              true,
			},
			{
				Children: func() { ui.Text("无标题子块") },
			},
		})
	})
	title, ok := tt.Find("订单标题")
	if !ok {
		t.Fatal("应渲染 Title")
	}
	child, ok := tt.Find("子内容行")
	if !ok {
		t.Fatal("应渲染 Children（标题下的自定义块）")
	}
	desc, ok := tt.Find("描述内容行")
	if !ok {
		t.Fatal("应渲染 DescriptionContent")
	}
	extra, ok := tt.Find("右侧内容")
	if !ok {
		t.Fatal("应渲染 ExtraContent")
	}
	if !(title.Y < child.Y && child.Y < desc.Y) {
		t.Fatalf("title < children < description 的纵向顺序不对: title=%+v child=%+v desc=%+v", title, child, desc)
	}
	if math.Abs(float64(child.X-title.X)) > 0.05 || math.Abs(float64(desc.X-title.X)) > 0.05 {
		t.Fatalf("Children/DescriptionContent 应与 Title 同在主列左对齐: title=%+v child=%+v desc=%+v", title, child, desc)
	}
	if extra.X <= title.X+title.W || extra.X < 220 {
		t.Fatalf("ExtraContent 应在主内容右侧: title=%+v extra=%+v", title, extra)
	}
	// 非可点行不会因 Arrow 单独开启而具备交互角色。
	if _, ok := tt.AccessByRole(ui.RoleButton, "订单标题"); ok {
		t.Fatal("非可点行不应成为 RoleButton")
	}
	if _, ok := tt.AccessByRole(ui.RoleLink, "订单标题"); ok {
		t.Fatal("非可点行不应成为 RoleLink")
	}
	// Title 为空但 Children 有内容：仍保留主列左内边距与行高，正常显示。
	noTitle, ok := tt.Find("无标题子块")
	if !ok {
		t.Fatal("Title 为空时仍应渲染 Children")
	}
	if math.Abs(float64(noTitle.X-title.X)) > 0.05 {
		t.Fatalf("无标题行 Children 应沿用 item 左内边距 12px: got.X=%v title.X=%v", noTitle.X, title.X)
	}
	if !(noTitle.Y > desc.Y) {
		t.Fatalf("第二行应在第一行下方: firstDesc=%+v second=%+v", desc, noTitle)
	}
}

// TestUIUXMobileListRichFallbacks：字符串回退、闭包优先于字符串、空字符串/
// nil 闭包不渲染、非 nil 空闭包不崩溃。
func TestUIUXMobileListRichFallbacks(t *testing.T) {
	plain := newListTester(t, 390, 160, func() {
		List([]ListItem{
			{Title: "回退标题", Description: "回退描述", Extra: "回退附加"},
			{Title: "仅标题", Description: "", Extra: "", Children: nil, DescriptionContent: nil, ExtraContent: nil},
		})
	})
	for _, text := range []string{"回退标题", "回退描述", "回退附加", "仅标题"} {
		if _, ok := plain.Find(text); !ok {
			t.Fatalf("字符串回退应渲染 %q", text)
		}
	}

	override := newListTester(t, 390, 180, func() {
		List([]ListItem{
			{
				Title:              "覆盖标题",
				Description:        "旧描述",
				DescriptionContent: func() { ui.Text("新描述") },
				Extra:              "旧附加",
				ExtraContent:       func() { ui.Text("新附加") },
			},
			{
				Title:              "空槽标题",
				Children:           func() {},
				DescriptionContent: func() {},
				ExtraContent:       func() {},
			},
		})
	})
	for _, text := range []string{"覆盖标题", "新描述", "新附加", "空槽标题"} {
		if _, ok := override.Find(text); !ok {
			t.Fatalf("应渲染 %q", text)
		}
	}
	for _, text := range []string{"旧描述", "旧附加"} {
		if _, ok := override.Find(text); ok {
			t.Fatalf("闭包非 nil 时应优先并忽略对应字符串字段 %q", text)
		}
	}
}

// TestUIUXMobileListExtraContentClicks：ExtraContent 里的 Switch / Button /
// 小图标按钮各自只触发自身，不冒泡到行 OnClick；行本身仍可点击、可键盘激活。
// MyGo 点击只派发给命中元素（Switch/Button），不冒泡到可点行；而旧 RoleButton
// 会把子控件从读屏树抹掉，因此富内容行使用 RoleLink（对应上游 <a> clickable），
// 使行内控件仍出现在 AccessAll 并可独立操作。
func TestUIUXMobileListExtraContentClicks(t *testing.T) {
	sw := ui.NewSignal(false)
	rowClicks, btnClicks, iconClicks := 0, 0, 0
	tt := newListTester(t, 390, 220, func() {
		List([]ListItem{
			{
				Title:        "通知设置",
				ExtraContent: func() { Switch(sw, SwitchAriaLabel("通知开关")) },
				OnClick:      func() { rowClicks++ },
			},
			{
				Title: "操作行",
				ExtraContent: func() {
					Button("内嵌操作", ButtonSize(SizeSmall), ButtonOnClick(func() { btnClicks++ }))
				},
				OnClick: func() { rowClicks++ },
			},
			{
				Title: "收藏行",
				ExtraContent: func() {
					Button("收藏", ButtonFill(FillNone), ButtonAriaLabel("收藏"),
						ButtonContent(func() { Icon(IconHeartOutline, IconSizeDIP(18)) }),
						ButtonOnClick(func() { iconClicks++ }))
				},
				OnClick: func() { rowClicks++ },
			},
		})
	})

	// 富内容可点行使用 RoleLink：行内 Switch/Button 仍在读屏树中。
	link, ok := tt.AccessByRole(ui.RoleLink, "通知设置")
	if !ok || !link.Focusable {
		t.Fatalf("富内容可点行应为可聚焦 RoleLink: ok=%v info=%+v", ok, link)
	}
	swInfo, ok := tt.AccessByRole(ui.RoleSwitch, "通知开关")
	if !ok || !swInfo.Focusable {
		t.Fatalf("ExtraContent 内 Switch 应出现在读屏树且可聚焦: ok=%v info=%+v", ok, swInfo)
	}
	btnInfo, ok := tt.AccessByRole(ui.RoleButton, "内嵌操作")
	if !ok || !btnInfo.Focusable {
		t.Fatalf("ExtraContent 内 Button 应出现在读屏树且可聚焦: ok=%v info=%+v", ok, btnInfo)
	}
	iconInfo, ok := tt.AccessByRole(ui.RoleButton, "收藏")
	if !ok || !iconInfo.Focusable {
		t.Fatalf("ExtraContent 内小图标按钮应出现在读屏树且可聚焦: ok=%v info=%+v", ok, iconInfo)
	}

	// Switch 点击：只切换自身，不触发行 OnClick。
	tt.ClickAt(swInfo.Bounds.Center())
	if !sw.Get() || rowClicks != 0 {
		t.Fatalf("点 ExtraContent 内 Switch: sw=%v rowClicks=%d, want true/0", sw.Get(), rowClicks)
	}
	// Button 点击：只触发按钮自身，不触发行 OnClick。
	tt.ClickAt(btnInfo.Bounds.Center())
	if btnClicks != 1 || rowClicks != 0 {
		t.Fatalf("点 ExtraContent 内 Button: btnClicks=%d rowClicks=%d, want 1/0", btnClicks, rowClicks)
	}
	// 小图标按钮点击：只触发自身，不触发行 OnClick。
	tt.ClickAt(iconInfo.Bounds.Center())
	if iconClicks != 1 || rowClicks != 0 {
		t.Fatalf("点 ExtraContent 内图标按钮: iconClicks=%d rowClicks=%d, want 1/0", iconClicks, rowClicks)
	}

	// 点标题（行本身）仍触发 OnClick。
	for _, title := range []string{"通知设置", "操作行", "收藏行"} {
		if err := tt.Click(title); err != nil {
			t.Fatalf("点击行标题 %q 失败: %v", title, err)
		}
	}
	if rowClicks != 3 {
		t.Fatalf("点击三行标题应各触发一次行 OnClick: rowClicks=%d want 3", rowClicks)
	}

	// 键盘 Enter / Space 仍可激活富内容行。
	if err := tt.Focus("通知设置"); err != nil {
		t.Fatalf("聚焦富内容行失败: %v", err)
	}
	if !tt.Focused("通知设置") {
		t.Fatal("富内容可点行应可获得焦点")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeySpace)
	if rowClicks != 5 {
		t.Fatalf("Enter/Space 应各触发一次行 OnClick: rowClicks=%d want 5", rowClicks)
	}
}

// TestUIUXMobileListClickableArrowSemantics：
// clickable = Clickable || OnClick != nil；旧 OnClick 默认箭头、Clickable 无
// OnClick 也显示箭头/具备可点语义；HideArrow 隐藏箭头（即使 Arrow/ArrowIcon/
// OnClick 同时存在）；Arrow:true 单独只显示箭头不变成可点；Enter/Space 可点。
func TestUIUXMobileListClickableArrowSemantics(t *testing.T) {
	newSingle := func(item ListItem) *ui.Tester {
		return newListTester(t, 390, 100, func() { List([]ListItem{item}) })
	}
	base := newSingle(ListItem{Title: "订单详情"})
	arrowOnly := newSingle(ListItem{Title: "订单详情", Arrow: true})
	clicks := 0
	clickRow := newSingle(ListItem{Title: "订单详情", OnClick: func() { clicks++ }})
	clickableRow := newSingle(ListItem{Title: "订单详情", Clickable: true})
	hiddenClicks := 0
	hideArrow := newSingle(ListItem{
		Title: "订单详情", Arrow: true, ArrowIcon: IconHeartFill, HideArrow: true,
		OnClick: func() { hiddenClicks++ },
	})
	hideClickable := newSingle(ListItem{Title: "订单详情", Clickable: true, HideArrow: true})

	if bytes.Equal(base.Image().Pix, arrowOnly.Image().Pix) {
		t.Fatal("Arrow:true 单独应显示箭头")
	}
	sameImage(t, clickRow, arrowOnly, "旧 OnClick 默认应显示箭头（与 Arrow:true 整图一致）")
	sameImage(t, clickableRow, arrowOnly, "Clickable=true 无 OnClick 也应显示箭头")
	sameImage(t, hideArrow, base, "HideArrow 应隐藏箭头（即使 Arrow/ArrowIcon/OnClick 存在）")
	sameImage(t, hideClickable, base, "HideArrow 应隐藏 Clickable 行的箭头")

	// Arrow:true 单独：只显示箭头，不具备交互角色。
	for _, name := range []string{"订单详情"} {
		if _, ok := base.AccessByRole(ui.RoleButton, name); ok {
			t.Fatal("纯展示行不应成为 RoleButton")
		}
		if _, ok := arrowOnly.AccessByRole(ui.RoleButton, name); ok {
			t.Fatal("Arrow:true 单独不应让行成为 RoleButton")
		}
		if _, ok := arrowOnly.AccessByRole(ui.RoleLink, name); ok {
			t.Fatal("Arrow:true 单独不应让行成为 RoleLink")
		}
	}
	for _, tc := range []struct {
		name string
		tt   *ui.Tester
	}{
		{"旧 OnClick 行", clickRow},
		{"Clickable 无 OnClick 行", clickableRow},
		{"HideArrow 的 OnClick 行", hideArrow},
		{"HideArrow 的 Clickable 行", hideClickable},
	} {
		info, ok := tc.tt.AccessByRole(ui.RoleButton, "订单详情")
		if !ok || !info.Focusable {
			t.Fatalf("%s 应保留可聚焦 RoleButton/读屏语义: ok=%v info=%+v", tc.name, ok, info)
		}
	}

	// 旧 OnClick 键盘激活。
	if err := clickRow.Focus("订单详情"); err != nil {
		t.Fatalf("聚焦旧 OnClick 行失败: %v", err)
	}
	if !clickRow.Focused("订单详情") {
		t.Fatal("旧 OnClick 行聚焦后应 Focused")
	}
	clickRow.Key(0, ui.KeyEnter)
	clickRow.Key(0, ui.KeySpace)
	if clicks != 2 {
		t.Fatalf("旧 OnClick 行 Enter/Space 应各触发一次: clicks=%d want 2", clicks)
	}

	// Clickable=true 无 OnClick：可点语义/视觉，但激活为空操作（不 panic）。
	if err := clickableRow.Click("订单详情"); err != nil {
		t.Fatalf("Clickable 无 OnClick 行应可点击（空操作）: %v", err)
	}
	if err := clickableRow.Focus("订单详情"); err != nil {
		t.Fatalf("聚焦 Clickable 无 OnClick 行失败: %v", err)
	}
	if !clickableRow.Focused("订单详情") {
		t.Fatal("Clickable 无 OnClick 行应可聚焦")
	}
	clickableRow.Key(0, ui.KeyEnter)
	clickableRow.Key(0, ui.KeySpace)

	// HideArrow 不改变点击/键盘语义。
	if err := hideArrow.Focus("订单详情"); err != nil {
		t.Fatalf("聚焦 HideArrow 行失败: %v", err)
	}
	hideArrow.Key(0, ui.KeyEnter)
	hideArrow.Key(0, ui.KeySpace)
	if hiddenClicks != 2 {
		t.Fatalf("HideArrow 行 Enter/Space 应各触发一次: hiddenClicks=%d want 2", hiddenClicks)
	}
}

// TestUIUXMobileListArrowContent：自定义箭头节点槽位优先于 ArrowIcon/默认箭头，
// 单独非 nil 即触发显示（对应 arrowIcon 为 ReactNode），仍受 HideArrow 控制。
func TestUIUXMobileListArrowContent(t *testing.T) {
	tok := Light()
	arrow := func() { Icon(IconHeartFill, IconColor(tok.Light), IconSizeDIP(19)) }
	newSingle := func(item ListItem) *ui.Tester {
		return newListTester(t, 390, 100, func() { List([]ListItem{item}) })
	}
	base := newSingle(ListItem{Title: "订单详情"})
	iconString := newSingle(ListItem{Title: "订单详情", ArrowIcon: IconHeartFill})
	contentAlone := newSingle(ListItem{Title: "订单详情", ArrowContent: arrow})
	contentArrow := newSingle(ListItem{Title: "订单详情", Arrow: true, ArrowContent: arrow})
	hidden := newSingle(ListItem{Title: "订单详情", Arrow: true, ArrowContent: arrow, HideArrow: true})
	clickableHidden := newSingle(ListItem{Title: "订单详情", Clickable: true, ArrowContent: arrow, HideArrow: true})

	if bytes.Equal(base.Image().Pix, iconString.Image().Pix) {
		t.Fatal("ArrowIcon 应显示箭头")
	}
	sameImage(t, contentAlone, iconString, "ArrowContent 单独非 nil 应显示自定义箭头")
	sameImage(t, contentArrow, iconString, "ArrowContent 应优先于默认箭头（复用 ArrowIcon 同节点）")
	sameImage(t, hidden, base, "HideArrow 应隐藏 ArrowContent")
	sameImage(t, clickableHidden, base, "HideArrow 应隐藏 Clickable 行的 ArrowContent")
	if _, ok := base.AccessByRole(ui.RoleButton, "订单详情"); ok {
		t.Fatal("纯展示行不应成为 RoleButton")
	}
	if _, ok := contentAlone.AccessByRole(ui.RoleButton, "订单详情"); ok {
		t.Fatal("仅 ArrowContent 不应让行自动成为可点击 RoleButton")
	}
	if _, ok := clickableHidden.AccessByRole(ui.RoleLink, "订单详情"); !ok {
		t.Fatal("Clickable + 自定义箭头行应保留可点语义（RoleLink）")
	}
}

// TestUIUXMobileListDisabledRich：禁用行自定义内容 40% 置灰，内部 Switch/Button
// 随行禁用（Access Disabled、不可聚焦、不可点），行 OnClick 与键盘拦截；启用行
// 仍可操作。
func TestUIUXMobileListDisabledRich(t *testing.T) {
	enabledSw := ui.NewSignal(false)
	disabledSw := ui.NewSignal(false)
	enabledRowClicks, disabledRowClicks, disabledBtnClicks := 0, 0, 0
	tt := newListTester(t, 390, 200, func() {
		List([]ListItem{
			{
				Title:        "启用行",
				ExtraContent: func() { Switch(enabledSw, SwitchAriaLabel("启用开关")) },
				OnClick:      func() { enabledRowClicks++ },
			},
			{
				Title:    "禁用行",
				Disabled: true,
				ExtraContent: func() {
					Switch(disabledSw, SwitchAriaLabel("禁用开关"))
					Button("禁用内嵌", ButtonSize(SizeSmall), ButtonOnClick(func() { disabledBtnClicks++ }))
				},
				OnClick: func() { disabledRowClicks++ },
			},
		})
	})

	disRow, ok := tt.AccessByRole(ui.RoleLink, "禁用行")
	if !ok || !disRow.Disabled || disRow.Focusable {
		t.Fatalf("禁用可点行应为不可聚焦的 Disabled RoleLink: ok=%v info=%+v", ok, disRow)
	}
	enabledSwitch, ok := tt.AccessByRole(ui.RoleSwitch, "启用开关")
	if !ok || enabledSwitch.Disabled || !enabledSwitch.Focusable {
		t.Fatalf("启用行开关应为可用可聚焦 Switch: ok=%v info=%+v", ok, enabledSwitch)
	}
	disabledSwitch, ok := tt.AccessByRole(ui.RoleSwitch, "禁用开关")
	if !ok || !disabledSwitch.Disabled {
		t.Fatalf("禁用行开关应为 Disabled Switch: ok=%v info=%+v", ok, disabledSwitch)
	}
	disabledBtn, ok := tt.AccessByRole(ui.RoleButton, "禁用内嵌")
	if !ok || !disabledBtn.Disabled {
		t.Fatalf("禁用行 Button 应为 Disabled: ok=%v info=%+v", ok, disabledBtn)
	}

	// 40% 置灰：禁用行内 Switch 轨道右端像素 = 启用行同行位置像素按 40% 与底色
	// 合成；不应被 DimDisabled 二次淡化（0.5）或保持全不透明。
	// 关态 Switch 的轨道白色内层 inset 2px，因此采最右侧 2px 描边（Border 色）。
	ex, ey := int(enabledSwitch.Bounds.X+enabledSwitch.Bounds.W)-1, int(enabledSwitch.Bounds.Y+enabledSwitch.Bounds.H/2)
	dx, dy := int(disabledSwitch.Bounds.X+disabledSwitch.Bounds.W)-1, int(disabledSwitch.Bounds.Y+disabledSwitch.Bounds.H/2)
	enabledPx := tt.Image().RGBAAt(ex, ey)
	disabledPx := tt.Image().RGBAAt(dx, dy)
	bgPx := tt.Image().RGBAAt(150, ey)
	if enabledPx == disabledPx {
		t.Fatalf("禁用行自定义内容未置灰: enabled=%v disabled=%v", enabledPx, disabledPx)
	}
	for _, ch := range []struct {
		name              string
		enabled, disabled uint8
		bg                uint8
	}{
		{"R", enabledPx.R, disabledPx.R, bgPx.R},
		{"G", enabledPx.G, disabledPx.G, bgPx.G},
		{"B", enabledPx.B, disabledPx.B, bgPx.B},
	} {
		want := 0.4*float64(ch.enabled) + 0.6*float64(ch.bg)
		if math.Abs(float64(ch.disabled)-want) > 2.0 {
			t.Fatalf("禁用行 40%% 合成 %s: got=%d want≈%.1f (enabled=%d bg=%d)", ch.name, ch.disabled, want, ch.enabled, ch.bg)
		}
	}

	// 禁用行内控件点击被拦截，且不触发行 OnClick。
	tt.ClickAt(disabledSwitch.Bounds.Center())
	if disabledSw.Get() || disabledRowClicks != 0 {
		t.Fatalf("禁用开关点击应被拦截: sw=%v rowClicks=%d", disabledSw.Get(), disabledRowClicks)
	}
	tt.ClickAt(disabledBtn.Bounds.Center())
	if disabledBtnClicks != 0 || disabledRowClicks != 0 {
		t.Fatalf("禁用 Button 点击应被拦截: btnClicks=%d rowClicks=%d", disabledBtnClicks, disabledRowClicks)
	}
	tt.ClickAt(ui.Point{X: disRow.Bounds.X + 20, Y: disRow.Bounds.Y + disRow.Bounds.H/2})
	if disabledRowClicks != 0 {
		t.Fatalf("禁用行本体点击应被拦截: rowClicks=%d", disabledRowClicks)
	}
	// Focus 对禁用元素无效；Tab 也不得落到禁用行及其内部控件。
	_ = tt.Focus("禁用行")
	_ = tt.Focus("禁用开关")
	_ = tt.Focus("禁用内嵌")
	if tt.Focused("禁用行") || tt.Focused("禁用开关") || tt.Focused("禁用内嵌") {
		t.Fatal("禁用行或其内部控件不应获得焦点")
	}
	if err := tt.Focus("启用行"); err != nil {
		t.Fatalf("聚焦启用行失败: %v", err)
	}
	for i := 0; i < 4; i++ {
		tt.Key(0, ui.KeyTab)
		if tt.Focused("禁用行") || tt.Focused("禁用开关") || tt.Focused("禁用内嵌") {
			t.Fatalf("Tab 第 %d 次落到禁用行/控件上", i+1)
		}
	}

	// 启用行仍可操作：点 Switch 只切开关，不触发行；点行触发一次。
	tt.ClickAt(enabledSwitch.Bounds.Center())
	if !enabledSw.Get() || enabledRowClicks != 0 {
		t.Fatalf("启用行 Switch 点击: sw=%v rowClicks=%d, want true/0", enabledSw.Get(), enabledRowClicks)
	}
	if err := tt.Click("启用行"); err != nil {
		t.Fatalf("点击启用行失败: %v", err)
	}
	if enabledRowClicks != 1 {
		t.Fatalf("启用行点击应触发一次 OnClick: %d", enabledRowClicks)
	}
}

// TestUIUXMobileListRichBaseline：富内容闭包复用旧槽位的视觉基线，且不改变
// list 分隔线/标题/间距；Title 为空时 Children/DescriptionContent 仍保持标题/描述
// 行的 padding 与行高基线。
func TestUIUXMobileListRichBaseline(t *testing.T) {
	tok := Light()

	// 1) ExtraContent 渲染纯文本 == 旧 Extra 字符串（含 header、两行、分隔线整图）。
	oldList := newListTester(t, 390, 140, func() {
		List([]ListItem{
			{Title: "订单详情", Extra: "查看", Arrow: true},
			{Title: "收货地址"},
		}, ListHeader("分组"))
	})
	newList := newListTester(t, 390, 140, func() {
		List([]ListItem{
			{Title: "订单详情", Arrow: true, ExtraContent: func() { ui.Text("查看") }},
			{Title: "收货地址"},
		}, ListHeader("分组"))
	})
	sameImage(t, newList, oldList, "ExtraContent 复用旧 Extra 文本应保持表头/标题/分隔线/间距基线")

	// 2) DescriptionContent 渲染纯文本 == 旧 Description 字符串。
	oldDesc := newListTester(t, 390, 90, func() {
		List([]ListItem{{Title: "订单详情", Description: "说明文字"}})
	})
	newDesc := newListTester(t, 390, 90, func() {
		List([]ListItem{{Title: "订单详情", DescriptionContent: func() { ui.Text("说明文字") }}})
	})
	sameImage(t, newDesc, oldDesc, "DescriptionContent 复用旧 Description 文本应保持基线")

	// 3) Title 为空、仅 Children：复刻标题行内边距/行高 == Title 字符串。
	titleBase := newListTester(t, 390, 90, func() {
		List([]ListItem{{Title: "占位标题"}})
	})
	childOnly := newListTester(t, 390, 90, func() {
		List([]ListItem{{Children: func() {
			ui.Text("占位标题").Style(
				s.TextColor(tok.Text),
				s.FontSize(tok.FontSize9),
				s.LineHeight(1.5),
				s.SingleLine(true),
			)
		}}})
	})
	sameImage(t, childOnly, titleBase, "Title 为空时 Children 应保持标题行的 padding/行高/边线基线")

	// 4) Title 为空、仅 DescriptionContent：复刻描述行基线 == Description 字符串。
	descString := newListTester(t, 390, 90, func() {
		List([]ListItem{{Description: "说明文字"}})
	})
	descContentOnly := newListTester(t, 390, 90, func() {
		List([]ListItem{{DescriptionContent: func() { ui.Text("说明文字") }}})
	})
	sameImage(t, descContentOnly, descString, "Title 为空时 DescriptionContent 应保持描述行基线")

	// 5) ExtraContent 内放 Switch 不应改变标题位置与下一行分隔线位置（行高不变）。
	plainTwo := newListTester(t, 390, 140, func() {
		List([]ListItem{
			{Title: "订单详情", Extra: "查看", Arrow: true},
			{Title: "收货地址"},
		})
	})
	richTwo := newListTester(t, 390, 140, func() {
		List([]ListItem{
			{Title: "订单详情", Arrow: true, ExtraContent: func() { Switch(ui.NewSignal(false)) }},
			{Title: "收货地址"},
		})
	})
	pt, ok := plainTwo.Find("订单详情")
	if !ok {
		t.Fatal("找不到基准标题")
	}
	rt, ok := richTwo.Find("订单详情")
	if !ok {
		t.Fatal("找不到富内容行标题")
	}
	rectAnchorNear(t, rt, pt, "ExtraContent 内 Switch 不应移动标题")
	pn, ok := plainTwo.Find("收货地址")
	if !ok {
		t.Fatal("找不到基准第二行")
	}
	rn, ok := richTwo.Find("收货地址")
	if !ok {
		t.Fatal("找不到富内容第二行")
	}
	rectAnchorNear(t, rn, pn, "ExtraContent 内 Switch 不应改变行高/分隔线位置")
}
