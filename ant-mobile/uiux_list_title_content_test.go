package antmobile

import (
	"bytes"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// listTitleHasRoleText 报告读屏树里是否存在名为 text 的 RoleText 叶节点。
// Tester.HasText/Find 会同时命中元素的 Label（可访问名），不能用来证明
// 某个字符串没有作为可见文本渲染；这里只看真正的文本节点。
func listTitleHasRoleText(tt *ui.Tester, text string) bool {
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleText && a.Name == text {
			return true
		}
	}
	return false
}

// TestUIUXMobileListTitleContentRichAndA11y：TitleContent 的 Icon + 文字 +
// Badge 节点占据原 Title 槽（main 列顶、主列左 12px、17px/1.5、主文字色），
// Title 字符串仍是可点击 RoleLink 的 Label/读屏名，而不是可见文字本身；
// 可见标题文字节点仍在读屏树中，Description/Extra/Arrow 保持原位与基线，
// 点击可见标题/Badge 与 Enter/Space 均触发行 OnClick。
func TestUIUXMobileListTitleContentRichAndA11y(t *testing.T) {
	tok := Light()
	rowClicks := 0
	tt := newListTester(t, 390, 260, func() {
		List([]ListItem{
			{
				Title: "订单通知设置",
				TitleContent: func() {
					ui.Row().Style(s.Gap(dip4), s.Align(s.Center)).Children(func() {
						Icon(IconStarFill, IconSizeDIP(16))
						ui.Text("订单消息")
						Badge("3")
					})
				},
				Description: "查看订单与通知",
				Extra:       "查看",
				Arrow:       true,
				OnClick:     func() { rowClicks++ },
			},
			{Title: "收货地址"},
		})
	})

	titleRect, ok := tt.Find("订单消息")
	if !ok || titleRect.W <= 0 || titleRect.H <= 0 {
		t.Fatalf("TitleContent 的可见文字应渲染: ok=%v rect=%+v", ok, titleRect)
	}
	if listTitleHasRoleText(tt, "订单通知设置") {
		t.Fatal("TitleContent 非 nil 时不应再渲染旧 Title 文本")
	}
	if !tt.HasText("3") {
		t.Fatal("TitleContent 内的 Badge 应渲染")
	}

	// 继承原标题样式：17px × 行高 1.5 = 25.5；左缘 = main 左 12 + 图标 16 + gap 4。
	if math.Abs(float64(titleRect.H-25.5)) > 0.75 {
		t.Fatalf("TitleContent 文字应继承 17px/1.5 行高: rect=%+v", titleRect)
	}
	if math.Abs(float64(titleRect.X-32)) > 0.75 {
		t.Fatalf("Icon + 4px gap 应位于文字左侧、沿用 main 左 12px: text.X=%v", titleRect.X)
	}
	if !uiuxRichHasColor(tt, titleRect, tok.Text, 24) {
		t.Fatalf("TitleContent 文字应继承主文字色 %v: rect=%+v", tok.Text, titleRect)
	}
	// 图标位于文本左侧 16px 槽内（Row AlignCenter，纵向居中于整行）。
	iconStrip := ui.Rect{X: 12, Y: titleRect.Y, W: 16, H: titleRect.H}
	if !uiuxRichHasColor(tt, iconStrip, tok.Text, 24) {
		t.Fatalf("TitleContent 内的 Icon 应实际绘制在左侧 16px 槽: strip=%+v", iconStrip)
	}

	// 可点击富标题行走 RoleLink；Title 字符串作 Label/可访问名，可见文字不是行名。
	link, ok := tt.AccessByRole(ui.RoleLink, "订单通知设置")
	if !ok || !link.Focusable || link.Name != "订单通知设置" {
		t.Fatalf("可点富标题行应为可聚焦 RoleLink 且以 Title 为 Label: ok=%v info=%+v", ok, link)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "订单通知设置"); ok {
		t.Fatal("TitleContent 非 nil 的可点行不应走旧 RoleButton 路径")
	}
	named, ok := tt.AccessNamed("订单通知设置")
	if !ok || named.Role != ui.RoleLink || named.Name != "订单通知设置" {
		t.Fatalf("Title 字符串应作为 AccessNamed 的可访问名: ok=%v info=%+v", ok, named)
	}
	if _, ok := tt.AccessByRole(ui.RoleLink, "订单消息"); ok {
		t.Fatal("可见标题文字不应成为 RoleLink 的可访问名")
	}
	txt, ok := tt.AccessNamed("订单消息")
	if !ok || txt.Role != ui.RoleText || txt.Name != "订单消息" {
		t.Fatalf("可见标题文字节点仍应进入读屏树: ok=%v info=%+v", ok, txt)
	}
	if !uiuxRichHasColor(tt, link.Bounds, tok.Highlight, 12) {
		t.Fatalf("TitleContent 的 Badge 底色（Highlight）应绘制在行内: bounds=%+v", link.Bounds)
	}

	desc, ok := tt.Find("查看订单与通知")
	if !ok || desc.W <= 0 || desc.H <= 0 {
		t.Fatalf("Description 应保留: ok=%v rect=%+v", ok, desc)
	}
	extra, ok := tt.Find("查看")
	if !ok || extra.W <= 0 {
		t.Fatalf("Extra 应保留: ok=%v rect=%+v", ok, extra)
	}
	if desc.Y < titleRect.Y+titleRect.H-0.5 {
		t.Fatalf("Description 应位于长标题下方而非重叠: title=%+v desc=%+v", titleRect, desc)
	}
	if math.Abs(float64(desc.X-12)) > 0.5 {
		t.Fatalf("Description 应仍在 main 列左 12px: desc=%+v", desc)
	}
	if extra.X <= titleRect.X+titleRect.W {
		t.Fatalf("Extra 应在标题/主列右侧: title=%+v extra=%+v", titleRect, extra)
	}
	arrowRegion := ui.Rect{
		X: link.Bounds.X + link.Bounds.W - 23, Y: link.Bounds.Y,
		W: 23, H: link.Bounds.H,
	}
	if !uiuxRichHasColor(tt, arrowRegion, tok.Light, 6) {
		t.Fatalf("箭头应仍绘制在最右 23px 槽内（4px 外边距 + 19px 图标）: region=%+v", arrowRegion)
	}
	next, ok := tt.Find("收货地址")
	if !ok {
		t.Fatal("下一行应保留")
	}
	if next.Y < desc.Y+desc.H {
		t.Fatalf("第二行应在第一行 Description 下方: desc=%+v next=%+v", desc, next)
	}

	// 点击可见标题文字与 Badge 均触发行 OnClick。
	if err := tt.Click("订单消息"); err != nil {
		t.Fatalf("点击可见标题文字失败: %v", err)
	}
	if rowClicks != 1 {
		t.Fatalf("点击可见标题文字应触发一次行 OnClick: rowClicks=%d", rowClicks)
	}
	badgeRect, ok := tt.Find("3")
	if !ok {
		t.Fatal("找不到 Badge 文本")
	}
	tt.ClickAt(badgeRect.Center())
	if rowClicks != 2 {
		t.Fatalf("点击 Badge 应触发行 OnClick: rowClicks=%d", rowClicks)
	}

	// 行聚焦后的 Enter/Space 仍触发行 OnClick。
	if err := tt.Focus("订单通知设置"); err != nil {
		t.Fatalf("聚焦富标题行失败: %v", err)
	}
	if !tt.Focused("订单通知设置") {
		t.Fatal("富标题 RoleLink 应可获得焦点")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeySpace)
	if rowClicks != 4 {
		t.Fatalf("Enter/Space 应各触发行 OnClick 一次: rowClicks=%d want 4", rowClicks)
	}
}

// TestUIUXMobileListTitleContentExplicitStyle：TitleContent 槽默认继承 17px/1.5/
// 主文字色；节点自身显式样式优先（更小字号与主色不能被槽覆盖）。
func TestUIUXMobileListTitleContentExplicitStyle(t *testing.T) {
	tok := Light()
	defaultTT := newListTester(t, 390, 100, func() {
		List([]ListItem{{TitleContent: func() { ui.Text("默认标题") }}})
	})
	def, ok := defaultTT.Find("默认标题")
	if !ok {
		t.Fatal("默认 TitleContent 应渲染")
	}
	if math.Abs(float64(def.H-25.5)) > 0.75 || !uiuxRichHasColor(defaultTT, def, tok.Text, 24) {
		t.Fatalf("默认 TitleContent 应继承 17px/1.5/主文字色: rect=%+v", def)
	}
	if uiuxRichHasColor(defaultTT, def, tok.Primary, 24) {
		t.Fatalf("默认 TitleContent 不应被强制成主色: rect=%+v", def)
	}

	explicitTT := newListTester(t, 390, 100, func() {
		List([]ListItem{{
			TitleContent: func() {
				ui.Text("醒目标题").Style(s.TextColor(tok.Primary), s.FontSize(tok.FontSize7))
			},
		}})
	})
	exp, ok := explicitTT.Find("醒目标题")
	if !ok {
		t.Fatal("显式样式 TitleContent 应渲染")
	}
	if math.Abs(float64(exp.H-22.5)) > 0.75 {
		t.Fatalf("节点显式 15px/1.5 应优先于槽的 17px: rect=%+v", exp)
	}
	if !uiuxRichHasColor(explicitTT, exp, tok.Primary, 24) {
		t.Fatalf("节点显式主色应优先于槽的主文字色: rect=%+v", exp)
	}
	if uiuxRichHasColor(explicitTT, exp, tok.Text, 24) {
		t.Fatalf("显式主色节点不应仍以主文字色绘制: rect=%+v", exp)
	}
}

// TestUIUXMobileListTitleContentInnerControls：TitleContent 内的 Button/Switch
// 仍在读屏树并可独立聚焦；鼠标点击只触发自身，不冒泡到行 OnClick；键盘
// Enter/Space 在子控件聚焦时由子控件自己处理（行的 OnKey 不截获）；行自身
// 聚焦时 Enter/Space 仍触发行。
func TestUIUXMobileListTitleContentInnerControls(t *testing.T) {
	rowClicks, btnClicks := 0, 0
	sw := ui.NewSignal(false)
	tt := newListTester(t, 390, 140, func() {
		List([]ListItem{{
			Title: "通知设置",
			TitleContent: func() {
				ui.Row().Style(s.Wrap(true), s.Align(s.Center), s.Gap(dip6)).Children(func() {
					Icon(IconHeartFill, IconSizeDIP(16))
					ui.Text("通知消息")
					Badge("3")
					Button("内嵌操作", ButtonSize(SizeSmall), ButtonOnClick(func() { btnClicks++ }))
					Switch(sw, SwitchAriaLabel("标题开关"))
				})
			},
			OnClick: func() { rowClicks++ },
		}})
	})

	link, ok := tt.AccessByRole(ui.RoleLink, "通知设置")
	if !ok || !link.Focusable {
		t.Fatalf("富标题可点行应为可聚焦 RoleLink: ok=%v info=%+v", ok, link)
	}
	btnInfo, ok := tt.AccessByRole(ui.RoleButton, "内嵌操作")
	if !ok || !btnInfo.Focusable {
		t.Fatalf("TitleContent 内 Button 应进入读屏树且可聚焦: ok=%v info=%+v", ok, btnInfo)
	}
	swInfo, ok := tt.AccessByRole(ui.RoleSwitch, "标题开关")
	if !ok || !swInfo.Focusable {
		t.Fatalf("TitleContent 内 Switch 应进入读屏树且可聚焦: ok=%v info=%+v", ok, swInfo)
	}

	// 点击 Button：只触发自身。
	tt.ClickAt(btnInfo.Bounds.Center())
	if btnClicks != 1 || rowClicks != 0 {
		t.Fatalf("点 TitleContent 内 Button: btnClicks=%d rowClicks=%d, want 1/0", btnClicks, rowClicks)
	}
	// 点击 Switch：只切换自身。
	tt.ClickAt(swInfo.Bounds.Center())
	if !sw.Get() || rowClicks != 0 || btnClicks != 1 {
		t.Fatalf("点 TitleContent 内 Switch: sw=%v rowClicks=%d btnClicks=%d, want true/0/1", sw.Get(), rowClicks, btnClicks)
	}
	// 点击可见标题文字 / Badge：触发行 OnClick（二者自身无交互处理器）。
	titleRect, ok := tt.Find("通知消息")
	if !ok {
		t.Fatal("找不到 TitleContent 可见标题文字")
	}
	tt.ClickAt(titleRect.Center())
	if rowClicks != 1 {
		t.Fatalf("点击可见标题文字应触发行一次: rowClicks=%d", rowClicks)
	}
	badgeRect, ok := tt.Find("3")
	if !ok {
		t.Fatal("找不到 TitleContent 内 Badge 文本")
	}
	tt.ClickAt(badgeRect.Center())
	if rowClicks != 2 {
		t.Fatalf("点击 Badge 应触发行一次: rowClicks=%d", rowClicks)
	}

	// Button 聚焦：Enter/Space 由 Button 自己激活，不触发行 OnClick。
	if err := tt.Focus("内嵌操作"); err != nil {
		t.Fatalf("聚焦内嵌 Button 失败: %v", err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeySpace)
	if btnClicks != 3 || rowClicks != 2 {
		t.Fatalf("Button 聚焦后 Enter/Space 应各触发按钮自身一次: btnClicks=%d rowClicks=%d want 3/2", btnClicks, rowClicks)
	}
	// Switch 聚焦：Space 只切换开关，不触发行 OnClick。
	if err := tt.Focus("标题开关"); err != nil {
		t.Fatalf("聚焦内嵌 Switch 失败: %v", err)
	}
	tt.Key(0, ui.KeySpace)
	if sw.Get() || rowClicks != 2 {
		t.Fatalf("Switch 聚焦后 Space 应只切换自身: sw=%v rowClicks=%d want false/2", sw.Get(), rowClicks)
	}

	// 行自身聚焦：Enter/Space 仍触发行 OnClick。
	if err := tt.Focus("通知设置"); err != nil {
		t.Fatalf("聚焦行失败: %v", err)
	}
	if !tt.Focused("通知设置") {
		t.Fatal("行应可获得焦点")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeySpace)
	if rowClicks != 4 || btnClicks != 3 || sw.Get() {
		t.Fatalf("行聚焦 Enter/Space 应各触发行一次且不影响内层: rowClicks=%d btnClicks=%d sw=%v", rowClicks, btnClicks, sw.Get())
	}
}

// TestUIUXMobileListTitleContentLongWrap：390 宽下长标题（多节点：Icon + 长
// Text + Badge）自然换行增高，不裁切、不压缩自身宽度，Description 顺延到
// 标题下方，Extra/箭头仍保留在右侧原槽且不被挤掉/覆盖，下一行顺延。
func TestUIUXMobileListTitleContentLongWrap(t *testing.T) {
	tok := Light()
	const longTitle = "这是一段非常长的订单通知标题用于验证在窄宽下换行不会被裁切也不会把右侧内容挤掉"
	tt := newListTester(t, 390, 280, func() {
		List([]ListItem{
			{
				Title: "订单通知设置",
				TitleContent: func() {
					ui.Row().Style(s.Gap(dip4), s.Align(s.Center)).Children(func() {
						Icon(IconStarFill, IconSizeDIP(16))
						ui.Text(longTitle)
						Badge("3")
					})
				},
				Description: "说明文字",
				Extra:       "查看",
				Arrow:       true,
				Clickable:   true,
			},
			{Title: "下一行"},
		})
	})

	title, ok := tt.Find(longTitle)
	if !ok || title.W <= 0 || title.H <= 0 {
		t.Fatalf("长自定义标题应完整渲染: ok=%v rect=%+v", ok, title)
	}
	if title.H <= 40 {
		t.Fatalf("长标题应在 390 宽下换行增高而非被裁切为单行: rect=%+v", title)
	}
	if title.W <= 120 {
		t.Fatalf("长标题不应被挤成过窄的一列: rect=%+v", title)
	}
	if tt.HasText("?") {
		t.Fatal("Icon 不应因解析失败退化为 \"?\" 文本")
	}
	if !tt.HasText("3") {
		t.Fatal("长标题行内 Badge 应保留")
	}
	link, ok := tt.AccessByRole(ui.RoleLink, "订单通知设置")
	if !ok || !link.Focusable {
		t.Fatalf("长标题行设 Clickable 后应为可聚焦 RoleLink: ok=%v info=%+v", ok, link)
	}
	if title.X < 11.5 || title.X+title.W > 390-11.5 {
		t.Fatalf("长标题应留在行内、不越过内容区: rect=%+v", title)
	}
	if title.Y+title.H > link.Bounds.Y+link.Bounds.H+0.5 {
		t.Fatalf("换行后的标题不应溢出本行底部: title=%+v link=%+v", title, link.Bounds)
	}

	desc, ok := tt.Find("说明文字")
	if !ok || desc.W <= 0 || desc.H <= 0 {
		t.Fatalf("Description 应保留: ok=%v rect=%+v", ok, desc)
	}
	extra, ok := tt.Find("查看")
	if !ok || extra.W <= 0 || extra.H <= 0 {
		t.Fatalf("Extra 应保留: ok=%v rect=%+v", ok, extra)
	}
	if desc.Y < title.Y+title.H-0.5 {
		t.Fatalf("Description 应位于换行后的标题下方: title=%+v desc=%+v", title, desc)
	}
	if desc.X+desc.W > extra.X+0.5 {
		t.Fatalf("Description 不应侵入右侧 Extra 槽: desc=%+v extra=%+v", desc, extra)
	}
	if extra.X <= 200 {
		t.Fatalf("Extra 应仍在主列右侧: extra=%+v title=%+v", extra, title)
	}
	if extra.X+extra.W > 390-12+0.5 {
		t.Fatalf("Extra 不应越过行右内边距: extra=%+v", extra)
	}
	arrowRegion := ui.Rect{
		X: link.Bounds.X + link.Bounds.W - 23, Y: link.Bounds.Y,
		W: 23, H: link.Bounds.H,
	}
	if !uiuxRichHasColor(tt, arrowRegion, tok.Light, 6) {
		t.Fatalf("长标题换行不应挤掉/覆盖右箭头: region=%+v", arrowRegion)
	}
	next, ok := tt.Find("下一行")
	if !ok {
		t.Fatal("下一行应保留")
	}
	if next.Y < desc.Y+desc.H {
		t.Fatalf("下一行应在第一行 Description 下方: desc=%+v next=%+v", desc, next)
	}
}

// TestUIUXMobileListTitleContentFallbacks：TitleContent nil 回退旧 Title 文本，
// 旧列表/可点旧路径（RoleButton）逐像素与语义不变；显式 nil 与省略一致。
// 非 nil 空闭包仍占标题槽（不回落 Title 文本），与 DescriptionContent/
// ExtraContent 现有语义一致；空槽行视觉等同无标题行，可点行仍保留 Title 的
// Label 与 RoleLink（因 TitleContent 属于富内容）。func() 无零值 Element，
// 因而没有“零值节点回退”分支，仅 nil 回退。
func TestUIUXMobileListTitleContentFallbacks(t *testing.T) {
	// 1) 完整列表（header + 多行 + 分隔线）nil 回退逐像素一致。
	build := func(nilField bool) *ui.Tester {
		return newListTester(t, 390, 150, func() {
			item := ListItem{Title: "订单详情", Description: "说明文字", Extra: "查看", Arrow: true}
			second := ListItem{Title: "收货地址"}
			if nilField {
				item.TitleContent = nil
				second.TitleContent = nil
			}
			List([]ListItem{item, second}, ListHeader("分组"))
		})
	}
	sameImage(t, build(true), build(false), "TitleContent:nil 应与省略字段逐像素一致（旧文本回退）")

	// 2) 旧可点行仍走 RoleButton（richContent 不含 nil TitleContent）。
	oldTT := newListTester(t, 390, 100, func() {
		List([]ListItem{{Title: "订单详情", OnClick: func() {}}})
	})
	nilTT := newListTester(t, 390, 100, func() {
		List([]ListItem{{Title: "订单详情", TitleContent: nil, OnClick: func() {}}})
	})
	sameImage(t, nilTT, oldTT, "TitleContent:nil 的可点旧行应与旧图一致")
	for name, tt := range map[string]*ui.Tester{"旧 OnClick 行": oldTT, "显式 nil TitleContent 行": nilTT} {
		info, ok := tt.AccessByRole(ui.RoleButton, "订单详情")
		if !ok || !info.Focusable {
			t.Fatalf("%s 应保留可聚焦 RoleButton: ok=%v info=%+v", name, ok, info)
		}
		if _, ok := tt.AccessByRole(ui.RoleLink, "订单详情"); ok {
			t.Fatalf("%s 不应变为 RoleLink", name)
		}
		if !tt.HasText("订单详情") {
			t.Fatalf("%s 应渲染旧 Title 文本", name)
		}
	}

	// 3) TitleContent 用普通 Text 复刻旧标题：短标题与旧字符串整图逐像素一致
	//    （证明槽位继承 17px/1.5/主文字色且位置/上下留白不变）。
	oldTitle := newListTester(t, 390, 100, func() {
		List([]ListItem{{Title: "订单详情"}})
	})
	contentTitle := newListTester(t, 390, 100, func() {
		List([]ListItem{{Title: "订单详情", TitleContent: func() { ui.Text("订单详情") }}})
	})
	sameImage(t, contentTitle, oldTitle, "TitleContent 普通 Text 复刻短标题应与旧 Title 整图一致")

	// 4) 非 nil 空闭包占槽但不绘制，忽略 Title 文本；视觉等同无标题行。
	empty := newListTester(t, 390, 100, func() {
		List([]ListItem{{Title: "旧标题", TitleContent: func() {}}})
	})
	blank := newListTester(t, 390, 100, func() {
		List([]ListItem{{Title: ""}})
	})
	if empty.HasText("旧标题") {
		t.Fatal("非 nil 空闭包应占槽并忽略 Title 文本（不回落旧文本）")
	}
	sameImage(t, empty, blank, "非 nil 空标题槽的视觉应与无标题行一致")

	// 5) 空闭包 + OnClick：Title 仍作 Label，且因 TitleContent 非 nil 走 RoleLink。
	emptyClick := newListTester(t, 390, 100, func() {
		List([]ListItem{{Title: "空槽标题", TitleContent: func() {}, OnClick: func() {}}})
	})
	if listTitleHasRoleText(emptyClick, "空槽标题") {
		t.Fatal("空闭包可点行不应回落显示 Title 文本")
	}
	link, ok := emptyClick.AccessByRole(ui.RoleLink, "空槽标题")
	if !ok || !link.Focusable {
		t.Fatalf("空闭包可点行应以 Title 为 Label 且为可聚焦 RoleLink: ok=%v info=%+v", ok, link)
	}
	if _, ok := emptyClick.AccessByRole(ui.RoleButton, "空槽标题"); ok {
		t.Fatal("TitleContent 非 nil 的空闭包可点行不应走旧 RoleButton")
	}
}

// TestUIUXMobileListTitleContentClickableHideArrow：Clickable/OnClick 与
// TitleContent 组合仍按 clickable 规则显示箭头并走 RoleLink；Clickable=true 无
// OnClick 也显示箭头/可聚焦/激活为空操作；HideArrow 优先于 Arrow/Clickable，
// 像素回退到无箭头图，但不改变点击/键盘与角色语义。
func TestUIUXMobileListTitleContentClickableHideArrow(t *testing.T) {
	node := func() { ui.Text("订单消息") }
	newSingle := func(item ListItem) *ui.Tester {
		return newListTester(t, 390, 100, func() { List([]ListItem{item}) })
	}
	base := newSingle(ListItem{Title: "订单详情", TitleContent: node})
	arrowOnly := newSingle(ListItem{Title: "订单详情", TitleContent: node, Arrow: true})
	clickableOnly := newSingle(ListItem{Title: "订单详情", TitleContent: node, Clickable: true})
	hiddenClicks := 0
	hideArrow := newSingle(ListItem{
		Title: "订单详情", TitleContent: node, Arrow: true,
		Clickable: true, HideArrow: true, OnClick: func() { hiddenClicks++ },
	})

	if bytes.Equal(base.Image().Pix, arrowOnly.Image().Pix) {
		t.Fatal("Arrow:true 应与无箭头基线不同（显示箭头）")
	}
	sameImage(t, clickableOnly, arrowOnly, "Clickable=true + TitleContent 也应显示箭头（与 Arrow:true 一致）")
	sameImage(t, hideArrow, base, "HideArrow 应隐藏 TitleContent 可点行的箭头（优先级高于 Arrow/Clickable）")

	for _, name := range []string{"基线无箭头行", "仅 Arrow 行"} {
		tt := base
		if name == "仅 Arrow 行" {
			tt = arrowOnly
		}
		if _, ok := tt.AccessByRole(ui.RoleLink, "订单详情"); ok {
			t.Fatalf("%s 不应成为 RoleLink", name)
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "订单详情"); ok {
			t.Fatalf("%s 不应成为 RoleButton", name)
		}
	}
	if _, ok := base.AccessByRole(ui.RoleLink, "订单详情"); ok {
		t.Fatal("仅 TitleContent、非可点行不应自动成为 RoleLink")
	}

	if info, ok := clickableOnly.AccessByRole(ui.RoleLink, "订单详情"); !ok || !info.Focusable {
		t.Fatalf("Clickable 无 OnClick + TitleContent 应为可聚焦 RoleLink: ok=%v info=%+v", ok, info)
	}
	if err := clickableOnly.Focus("订单详情"); err != nil {
		t.Fatalf("Clickable 无 OnClick 富标题行应可聚焦: %v", err)
	}
	// 空操作激活不应 panic。
	clickableOnly.Key(0, ui.KeyEnter)
	clickableOnly.Key(0, ui.KeySpace)
	if err := clickableOnly.Click("订单消息"); err != nil {
		t.Fatalf("Clickable 无 OnClick 富标题行可点击（空操作）: %v", err)
	}

	if info, ok := hideArrow.AccessByRole(ui.RoleLink, "订单详情"); !ok || !info.Focusable {
		t.Fatalf("HideArrow + Clickable + TitleContent 仍应保留可聚焦 RoleLink: ok=%v info=%+v", ok, info)
	}
	if err := hideArrow.Click("订单消息"); err != nil {
		t.Fatalf("HideArrow 富标题行点击失败: %v", err)
	}
	if err := hideArrow.Focus("订单详情"); err != nil {
		t.Fatalf("聚焦 HideArrow 富标题行失败: %v", err)
	}
	hideArrow.Key(0, ui.KeyEnter)
	hideArrow.Key(0, ui.KeySpace)
	if hiddenClicks != 3 {
		t.Fatalf("HideArrow 不改变激活语义：点击+Enter+Space 应共触发 3 次: clicks=%d", hiddenClicks)
	}
}

// TestUIUXMobileListTitleContentDisabled：Disabled + TitleContent 时标题槽随
// main 列整体 40% 淡化（按主题文字色/底色合成），整行禁用并拦截行/内层
// Button/Switch 的鼠标与焦点；可点禁用 RichTitle 行走不可聚焦 Disabled RoleLink。
// 启用行对应内层控件与行自身仍正常可用（点击只触发各自目标）。
func TestUIUXMobileListTitleContentDisabled(t *testing.T) {
	tok := Light()
	enSw, disSw := ui.NewSignal(false), ui.NewSignal(false)
	enRow, disRow, enBtn, disBtn := 0, 0, 0, 0
	tt := newListTester(t, 390, 200, func() {
		List([]ListItem{
			{
				Title: "启用通知",
				TitleContent: func() {
					ui.Row().Style(s.Wrap(true), s.Align(s.Center), s.Gap(dip6)).Children(func() {
						Icon(IconHeartOutline, IconSizeDIP(16))
						ui.Text("通知消息")
						Badge("3")
						Button("启用内嵌", ButtonSize(SizeSmall), ButtonOnClick(func() { enBtn++ }))
						Switch(enSw, SwitchAriaLabel("启用标题开关"))
					})
				},
				OnClick: func() { enRow++ },
			},
			{
				Title:     "禁用通知",
				Disabled:  true,
				HideArrow: true,
				TitleContent: func() {
					ui.Row().Style(s.Wrap(true), s.Align(s.Center), s.Gap(dip6)).Children(func() {
						Icon(IconHeartOutline, IconSizeDIP(16))
						ui.Text("通知消息")
						Badge("3")
						Button("禁用内嵌", ButtonSize(SizeSmall), ButtonOnClick(func() { disBtn++ }))
						Switch(disSw, SwitchAriaLabel("禁用标题开关"))
					})
				},
				OnClick: func() { disRow++ },
			},
		})
	})

	enLink, ok := tt.AccessByRole(ui.RoleLink, "启用通知")
	if !ok || enLink.Disabled || !enLink.Focusable {
		t.Fatalf("启用可点富标题行应为可用可聚焦 RoleLink: ok=%v info=%+v", ok, enLink)
	}
	disLink, ok := tt.AccessByRole(ui.RoleLink, "禁用通知")
	if !ok || !disLink.Disabled || disLink.Focusable {
		t.Fatalf("禁用可点富标题行应为不可聚焦 Disabled RoleLink: ok=%v info=%+v", ok, disLink)
	}
	enBtnInfo, ok := tt.AccessByRole(ui.RoleButton, "启用内嵌")
	if !ok || enBtnInfo.Disabled || !enBtnInfo.Focusable {
		t.Fatalf("启用行内 Button 应为可用可聚焦 Button: ok=%v info=%+v", ok, enBtnInfo)
	}
	disBtnInfo, ok := tt.AccessByRole(ui.RoleButton, "禁用内嵌")
	if !ok || !disBtnInfo.Disabled {
		t.Fatalf("禁用行内 Button 应为 Disabled Button: ok=%v info=%+v", ok, disBtnInfo)
	}
	enSwInfo, ok := tt.AccessByRole(ui.RoleSwitch, "启用标题开关")
	if !ok || enSwInfo.Disabled || !enSwInfo.Focusable {
		t.Fatalf("启用行内 Switch 应为可用可聚焦 Switch: ok=%v info=%+v", ok, enSwInfo)
	}
	disSwInfo, ok := tt.AccessByRole(ui.RoleSwitch, "禁用标题开关")
	if !ok || !disSwInfo.Disabled {
		t.Fatalf("禁用行内 Switch 应为 Disabled Switch: ok=%v info=%+v", ok, disSwInfo)
	}

	// 40% 淡化：取两行同名可见文字（RoleText）的实体墨色像素，与 0.4*Text +
	// 0.6*Background 合成比较（启用/禁用两行都足够高以落到实心笔画像素）。
	var textRects []ui.Rect
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleText && a.Name == "通知消息" {
			textRects = append(textRects, a.Bounds)
		}
	}
	if len(textRects) != 2 {
		t.Fatalf("应找到启用/禁用两行标题文字节点各一个: got=%d", len(textRects))
	}
	enLo, _ := uiuxRichLumaRange(tt, textRects[0])
	disLo, _ := uiuxRichLumaRange(tt, textRects[1])
	textL := (int(tok.Text.R) + int(tok.Text.G) + int(tok.Text.B)) / 3
	bgL := (int(tok.Background.R) + int(tok.Background.G) + int(tok.Background.B)) / 3
	wantDis := 0.4*float64(textL) + 0.6*float64(bgL)
	if math.Abs(float64(enLo-textL)) > 2.0 {
		t.Fatalf("启用行标题文字应为实心主文字色 luma≈%d: got=%d rect=%+v", textL, enLo, textRects[0])
	}
	if math.Abs(float64(disLo)-wantDis) > 2.5 {
		t.Fatalf("禁用行标题槽应 40%% 淡化：luma got=%d want≈%.1f (text=%d bg=%d) rect=%+v",
			disLo, wantDis, textL, bgL, textRects[1])
	}

	// 禁用行内 Button / Switch / 标题文字 / 行本体点击全部被拦截。
	tt.ClickAt(disBtnInfo.Bounds.Center())
	if disBtn != 0 || disRow != 0 {
		t.Fatalf("禁用行内 Button 点击应被拦截: btn=%d row=%d", disBtn, disRow)
	}
	tt.ClickAt(disSwInfo.Bounds.Center())
	if disSw.Get() || disRow != 0 {
		t.Fatalf("禁用行内 Switch 点击应被拦截: sw=%v row=%d", disSw.Get(), disRow)
	}
	tt.ClickAt(textRects[1].Center())
	if disRow != 0 {
		t.Fatalf("禁用行标题文字点击应被拦截: row=%d", disRow)
	}
	tt.ClickAt(ui.Point{X: disLink.Bounds.X + 20, Y: disLink.Bounds.Y + disLink.Bounds.H/2})
	if disRow != 0 {
		t.Fatalf("禁用行本体点击应被拦截: row=%d", disRow)
	}

	// 禁用行及其内部控件不可聚焦；Tab 也不得落入。
	_ = tt.Focus("禁用通知")
	_ = tt.Focus("禁用内嵌")
	_ = tt.Focus("禁用标题开关")
	if tt.Focused("禁用通知") || tt.Focused("禁用内嵌") || tt.Focused("禁用标题开关") {
		t.Fatal("禁用行或其内部控件不应获得焦点")
	}
	if err := tt.Focus("启用通知"); err != nil {
		t.Fatalf("聚焦启用行失败: %v", err)
	}
	for i := 0; i < 6; i++ {
		tt.Key(0, ui.KeyTab)
		if tt.Focused("禁用通知") || tt.Focused("禁用内嵌") || tt.Focused("禁用标题开关") {
			t.Fatalf("Tab 第 %d 次落到禁用行/控件上", i+1)
		}
	}

	// 启用行：点击内层只触发各自，标题文字/行本体触发行；行聚焦 Enter/Space 生效。
	tt.ClickAt(enBtnInfo.Bounds.Center())
	if enBtn != 1 || enRow != 0 {
		t.Fatalf("启用行内 Button 点击应只触发按钮: btn=%d row=%d want 1/0", enBtn, enRow)
	}
	tt.ClickAt(enSwInfo.Bounds.Center())
	if !enSw.Get() || enRow != 0 || enBtn != 1 {
		t.Fatalf("启用行内 Switch 点击应只切换自身: sw=%v row=%d btn=%d", enSw.Get(), enRow, enBtn)
	}
	tt.ClickAt(textRects[0].Center())
	if enRow != 1 {
		t.Fatalf("启用行标题文字点击应触发行一次: row=%d", enRow)
	}
	if err := tt.Focus("启用通知"); err != nil {
		t.Fatalf("启用行应可聚焦: %v", err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeySpace)
	if enRow != 3 {
		t.Fatalf("启用行聚焦 Enter/Space 应各触发行一次: row=%d want 3", enRow)
	}
	if disRow != 0 || disBtn != 0 || disSw.Get() {
		t.Fatalf("禁用行不应受启用交互影响: row=%d btn=%d sw=%v", disRow, disBtn, disSw.Get())
	}
}

// TestUIUXMobileListTitleContentTitleEmptyA11y：Title 为空而 TitleContent 非 nil
// 时按 List 现有规则不设显式 Label；可点 RoleLink 由 MyGo 从行内文本派生可访问
// 名（内层各文本按读屏顺序以空格连接，包含 Description 等整行文本）。非可点行
// 不产生 RoleLink/RoleButton，TitleContent 内文本仍为普通 RoleText 可读。
func TestUIUXMobileListTitleContentTitleEmptyA11y(t *testing.T) {
	clicks := 0
	tt := newListTester(t, 390, 240, func() {
		List([]ListItem{
			{
				TitleContent: func() { ui.Text("仅富标题") },
				OnClick:      func() { clicks++ },
			},
			{
				TitleContent: func() { ui.Text("带描述标题") },
				Description:  "第二行描述",
				OnClick:      func() { clicks++ },
			},
			{
				TitleContent: func() { ui.Text("纯展示富标题") },
			},
		})
	})

	// Title 为空时没有显式 Label；MyGo 的 RoleLink 按内容派生名字。
	only, ok := tt.AccessByRole(ui.RoleLink, "仅富标题")
	if !ok || !only.Focusable || only.Name != "仅富标题" {
		t.Fatalf("Title 为空的可点富标题行应由行内文本派生可访问名: ok=%v info=%+v", ok, only)
	}
	combined, ok := tt.AccessByRole(ui.RoleLink, "带描述标题 第二行描述")
	if !ok || !combined.Focusable || combined.Name != "带描述标题 第二行描述" {
		t.Fatalf("Title 为空时现有规则取整行内容文本（含 Description）为名: ok=%v info=%+v", ok, combined)
	}
	if _, ok := tt.AccessByRole(ui.RoleLink, "带描述标题"); ok {
		t.Fatal("带 Description 的 Title 为空行不应只以标题槽文字为名")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, ""); ok {
		t.Fatal("Title 为空的富标题可点行仍应为 RoleLink，不应出现 RoleButton")
	}

	// 非可点行没有交互角色，但 TitleContent 文本仍进读屏树。
	if _, ok := tt.AccessByRole(ui.RoleLink, "纯展示富标题"); ok {
		t.Fatal("非可点 TitleContent 行不应成为 RoleLink")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "纯展示富标题"); ok {
		t.Fatal("非可点 TitleContent 行不应成为 RoleButton")
	}
	plain, ok := tt.AccessNamed("纯展示富标题")
	if !ok || plain.Role != ui.RoleText || plain.Name != "纯展示富标题" {
		t.Fatalf("非可点 TitleContent 文本应为可读 RoleText: ok=%v info=%+v", ok, plain)
	}

	// 点击可见文字与行聚焦后的键盘激活仍生效（行名来自内容文本）。
	first, ok := tt.Find("仅富标题")
	if !ok {
		t.Fatal("找不到 Title 为空的富标题文字")
	}
	tt.ClickAt(first.Center())
	if clicks != 1 {
		t.Fatalf("点击 Title 为空的富标题文字应触发行 OnClick: clicks=%d", clicks)
	}
	if err := tt.Focus("仅富标题"); err != nil {
		t.Fatalf("聚焦 Title 为空的富标题行失败: %v", err)
	}
	if !tt.Focused("仅富标题") {
		t.Fatal("Title 为空的 RoleLink 应可聚焦")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeySpace)
	if clicks != 3 {
		t.Fatalf("Title 为空的富标题行 Enter/Space 应各触发行一次: clicks=%d want 3", clicks)
	}
}
