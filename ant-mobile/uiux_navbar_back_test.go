package antmobile

import (
	"bytes"
	"reflect"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// navBarTester 在 390px 宽的 Light 主题下构建 NavBar（高 60 留出下方空白，便于
// 收集整图差异）。
func navBarTester(t *testing.T, build func()) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(func() {
		Apply(Light())
		build()
	}, 390, 60)
	tt.Frame()
	tt.Frame()
	t.Cleanup(func() { tt.Close() })
	return tt
}

func sameNavBarRect(a, b ui.Rect) bool {
	return a.X == b.X && a.Y == b.Y && a.W == b.W && a.H == b.H
}

// navBarChangedPixels 统计两张整图不同的像素；inRegion 非 nil 时，任何落在
// 区域外的差异都直接失败（用来证明默认区域没有被波及）。
func navBarChangedPixels(t *testing.T, base, other *ui.Tester, inRegion func(x, y int) bool, where string) int {
	t.Helper()
	bi, oi := base.Image(), other.Image()
	if bi.Bounds() != oi.Bounds() {
		t.Fatalf("整图尺寸不一致: %v vs %v", bi.Bounds(), oi.Bounds())
	}
	n := 0
	for y := 0; y < bi.Bounds().Dy(); y++ {
		for x := 0; x < bi.Bounds().Dx(); x++ {
			if bi.RGBAAt(x, y) == oi.RGBAAt(x, y) {
				continue
			}
			n++
			if inRegion != nil && !inRegion(x, y) {
				t.Fatalf("%s: 差异像素 (%d,%d) 超出预期区域", where, x, y)
			}
		}
	}
	return n
}

// legacyNavBarBack 是加入 BackContent/BackIconContent/BackArrow 之前的 NavBar
// 返回区实现（仅保留本测试用到的 title/back/backText/backIcon 形态），用于证明
// 默认路径的像素、几何与可访问树和旧实现完全一致。
func legacyNavBarBack(title string, back bool, backText, backIcon string) ui.Element {
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	const height = float32(45)

	root := ui.Column().Style(s.AlignSelf(s.Stretch), s.Background(tok.Background))
	root.Role(ui.RoleNavigation)
	root.Children(func() {
		ui.Row().Style(
			s.Height(height),
			s.Padding(0, dip12),
			s.Align(s.Center),
			s.AlignSelf(s.Stretch),
			s.Background(tok.Background),
		).Children(func() {
			left := ui.Row().Style(
				s.Grow(1), s.Shrink(1), s.Basis(0),
				s.Align(s.Center), s.Justify(s.Start),
			)
			left.Children(func() {
				if back {
					b := ui.ButtonBase().Style(
						s.Align(s.Center),
						s.Justify(s.Start),
						s.Padding(dip6, 0),
						s.MarginEnd(dip16),
						s.Shrink(0),
					)
					backLabel := backText
					if backLabel == "" {
						backLabel = loc().NavBarBack
						if backLabel == "" {
							backLabel = DefaultLocale().NavBarBack
						}
					}
					if backLabel != "" {
						b.Label(backLabel)
					}
					b.Children(func() {
						arrow := ui.Box().Style(s.Width(dip24), s.Height(dip24), s.MarginEnd(dip4), s.Align(s.Center), s.Justify(s.Center))
						arrow.Children(func() {
							icon := backIcon
							if icon == "" {
								icon = IconLeftOutline
							}
							Icon(icon, IconColor(tok.Text), IconSizeDIP(24))
						})
						if backText != "" {
							ui.Text(backText).Style(
								s.TextColor(tok.Text),
								s.FontSize(tok.FontSize7),
								s.SingleLine(true),
							)
						}
					})
				}
			})
			titleBox := ui.Row().Style(
				s.Grow(1), s.Shrink(1), s.Basis(s.Auto),
				s.MinWidth(0),
				s.Padding(0, dip12),
				s.Align(s.Center), s.Justify(s.Center),
				s.Overflow(s.Clip),
			)
			titleBox.Children(func() {
				ui.Text(title).Style(
					s.TextColor(tok.Text),
					s.FontSize(tok.FontSize10),
					s.SingleLine(true),
				).Role(ui.RoleHeading)
			})
			ui.Row().Style(
				s.Grow(1), s.Shrink(1), s.Basis(0),
				s.Align(s.Center), s.Justify(s.End),
			)
		})
	})
	return root
}

// 1) 未传新 Options 时，默认箭头+文案、无文案、自定义 SVG 的旧像素/几何/可访问树
// 与旧实现完全一致。
func TestUIUXMobileNavBarBackLegacyBaseline(t *testing.T) {
	tests := []struct {
		name  string
		build func() ui.Element
		opts  []NavBarOption
	}{
		{
			"无返回",
			func() ui.Element { return legacyNavBarBack("订单详情", false, "", "") },
			nil,
		},
		{
			"默认箭头+文案",
			func() ui.Element { return legacyNavBarBack("订单详情", true, "返回", "") },
			[]NavBarOption{NavBarBack(true), NavBarBackText("返回")},
		},
		{
			"默认箭头无文案",
			func() ui.Element { return legacyNavBarBack("订单详情", true, "", "") },
			[]NavBarOption{NavBarBack(true)},
		},
		{
			"自定义SVG箭头+文案",
			func() ui.Element { return legacyNavBarBack("订单详情", true, "返回", IconRightOutline) },
			[]NavBarOption{NavBarBack(true), NavBarBackText("返回"), NavBarBackIcon(IconRightOutline)},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			oldTT := navBarTester(t, func() { tc.build() })
			newTT := navBarTester(t, func() { NavBar("订单详情", tc.opts...) })
			if !bytes.Equal(oldTT.Image().Pix, newTT.Image().Pix) {
				t.Fatal("旧实现默认路径的整图像素应保持不变")
			}
			if !reflect.DeepEqual(oldTT.AccessAll(), newTT.AccessAll()) {
				t.Fatalf("旧实现的几何/可访问树应保持不变:\nold=%+v\nnew=%+v", oldTT.AccessAll(), newTT.AccessAll())
			}
			for _, label := range []string{"订单详情", "返回", loc().NavBarBack} {
				or, ok1 := oldTT.Find(label)
				nr, ok2 := newTT.Find(label)
				if ok1 != ok2 || !sameNavBarRect(or, nr) {
					t.Fatalf("旧实现 Find(%q) 几何应保持不变: old=%+v/%v new=%+v/%v", label, or, ok1, nr, ok2)
				}
			}
		})
	}
}

// 2) BackContent 用任意节点替换箭头+文案，保留按钮外层盒、点击/键盘/可访问名；
// 标题几何不动；BackText 只作为可访问名、不再绘制成默认文字。
func TestUIUXMobileNavBarBackContent(t *testing.T) {
	base := navBarTester(t, func() {
		NavBar("订单详情", NavBarBack(true), NavBarBackText("返回"))
	})
	baseTitle, _ := base.Find("订单详情")

	contentCalls := 0
	content := func() {
		contentCalls++
		ui.Row().Style(s.Gap(dip4), s.Align(s.Center)).Children(func() {
			Icon(IconUserOutline, IconColor(Light().Text), IconSizeDIP(20))
			Badge("3")
			ui.Text("我的").Style(s.TextColor(Light().Text), s.FontSize(15), s.SingleLine(true))
		})
	}
	backed := 0
	tt := navBarTester(t, func() {
		NavBar("订单详情",
			NavBarBack(true),
			NavBarBackText("回上一页"),
			NavBarOnBack(func() { backed++ }),
			NavBarBackContent(content))
	})
	ttBefore := append([]byte(nil), tt.Image().Pix...)
	if contentCalls == 0 {
		t.Fatal("BackContent 闭包应被调用")
	}
	if _, ok := tt.Find("我的"); !ok {
		t.Fatal("BackContent 的文字节点应渲染")
	}
	if _, ok := tt.Find("3"); !ok {
		t.Fatal("BackContent 的 Badge 应渲染")
	}
	title, ok := tt.Find("订单详情")
	if !ok || !sameNavBarRect(title, baseTitle) {
		t.Fatalf("BackContent 不应移动居中标题: base=%+v got=%+v/%v", baseTitle, title, ok)
	}
	changed := navBarChangedPixels(t, base, tt, func(x, y int) bool {
		return x >= 12 && x < 150 && y < 45
	}, "BackContent 自定义内容应只改左返回区")
	if changed == 0 {
		t.Fatal("BackContent 自定义内容应产生像素差异")
	}

	info, ok := tt.AccessByRole(ui.RoleButton, "回上一页")
	if !ok || !info.Focusable {
		t.Fatalf("BackContent 下返回按钮应保留 BackText 可访问名并聚焦: ok=%v info=%+v", ok, info)
	}
	if _, ok := tt.AccessByRole(ui.RoleNavigation, ""); !ok {
		t.Fatal("BackContent 下应保留导航地标")
	}
	if h, ok := tt.AccessByRole(ui.RoleHeading, "订单详情"); !ok || !sameNavBarRect(h.Bounds, baseTitle) {
		t.Fatalf("BackContent 下标题 heading 应保留: ok=%v info=%+v", ok, h)
	}
	baseInfo, _ := base.AccessByRole(ui.RoleButton, "返回")
	if sameNavBarRect(info.Bounds, baseInfo.Bounds) {
		t.Fatal("BackContent 应改变返回按钮几何（替换默认箭头+文案）")
	}

	if err := tt.Click("回上一页"); err != nil {
		t.Fatalf("点击 BackContent 返回按钮失败: %v", err)
	}
	if backed != 1 {
		t.Fatalf("点击 BackContent 返回按钮应触发 OnBack 一次: got=%d", backed)
	}
	if err := tt.Focus("回上一页"); err != nil {
		t.Fatalf("聚焦 BackContent 返回按钮失败: %v", err)
	}
	tt.Key(0, ui.KeyEnter)
	if backed != 2 {
		t.Fatalf("Enter 应触发 OnBack 一次: got=%d", backed)
	}
	tt.Key(0, ui.KeySpace)
	if backed != 3 {
		t.Fatalf("Space 应触发 OnBack 一次: got=%d", backed)
	}

	// BackText 在 BackContent 下只作朗读名：改名不应改变像素。
	sameContentNoText := navBarTester(t, func() {
		NavBar("订单详情", NavBarBack(true), NavBarOnBack(func() {}), NavBarBackContent(func() {
			ui.Row().Style(s.Gap(dip4), s.Align(s.Center)).Children(func() {
				Icon(IconUserOutline, IconColor(Light().Text), IconSizeDIP(20))
				Badge("3")
				ui.Text("我的").Style(s.TextColor(Light().Text), s.FontSize(15), s.SingleLine(true))
			})
		}))
	})
	if !bytes.Equal(ttBefore, sameContentNoText.Image().Pix) {
		t.Fatal("BackContent 下 BackText 不应再绘制成可见文字（仅可访问名）")
	}
	if _, ok := sameContentNoText.AccessByRole(ui.RoleButton, loc().NavBarBack); !ok {
		t.Fatal("BackContent 未给 BackText 时应回退 Locale NavBarBack 朗读名")
	}
	if err := sameContentNoText.Click(loc().NavBarBack); err != nil {
		t.Fatalf("按 Locale 朗读名点击返回失败: %v", err)
	}

	// 未传/nil 回退默认箭头+文案；后传覆盖先传。
	nilOnly := navBarTester(t, func() {
		NavBar("订单详情", NavBarBack(true), NavBarBackText("返回"), NavBarBackContent(nil))
	})
	if !bytes.Equal(base.Image().Pix, nilOnly.Image().Pix) {
		t.Fatal("NavBarBackContent(nil) 应回退默认箭头+文案")
	}
	customThenNil := navBarTester(t, func() {
		NavBar("订单详情", NavBarBack(true), NavBarBackText("返回"),
			NavBarBackContent(content), NavBarBackContent(nil))
	})
	if !bytes.Equal(base.Image().Pix, customThenNil.Image().Pix) {
		t.Fatal("先自定义再传 nil 应回退默认箭头+文案")
	}
	nilThenCustom := navBarTester(t, func() {
		NavBar("订单详情", NavBarBack(true), NavBarBackText("回上一页"),
			NavBarBackContent(nil), NavBarBackContent(content))
	})
	if !bytes.Equal(ttBefore, nilThenCustom.Image().Pix) {
		t.Fatal("先 nil 再自定义应与直接自定义一致")
	}
}

// 3) BackIconContent 自定义仅箭头节点：默认图标复刻旧整图；自定义节点与
// NavBarBackIcon(svg) 等价；优先级 BackIconContent > BackIcon > 默认。
func TestUIUXMobileNavBarBackIconContent(t *testing.T) {
	base := navBarTester(t, func() {
		NavBar("订单详情", NavBarBack(true), NavBarBackText("返回"))
	})
	svgCustom := navBarTester(t, func() {
		NavBar("订单详情", NavBarBack(true), NavBarBackText("返回"), NavBarBackIcon(IconRightOutline))
	})

	defaultArrow := navBarTester(t, func() {
		NavBar("订单详情", NavBarBack(true), NavBarBackText("返回"), NavBarBackIconContent(func() {
			Icon(IconLeftOutline, IconColor(Light().Text), IconSizeDIP(24))
		}))
	})
	if !bytes.Equal(base.Image().Pix, defaultArrow.Image().Pix) {
		t.Fatal("BackIconContent 渲染默认 24px 箭头应复刻旧整图")
	}
	if !reflect.DeepEqual(base.AccessAll(), defaultArrow.AccessAll()) {
		t.Fatal("BackIconContent 默认箭头不应改变几何/可访问树")
	}

	contentCustom := navBarTester(t, func() {
		NavBar("订单详情", NavBarBack(true), NavBarBackText("返回"), NavBarBackIconContent(func() {
			Icon(IconRightOutline, IconColor(Light().Text), IconSizeDIP(24))
		}))
	})
	if !bytes.Equal(svgCustom.Image().Pix, contentCustom.Image().Pix) {
		t.Fatal("BackIconContent 自定义箭头应与 NavBarBackIcon 同图")
	}

	overrideSvg := navBarTester(t, func() {
		NavBar("订单详情", NavBarBack(true), NavBarBackText("返回"),
			NavBarBackIcon(IconLeftOutline),
			NavBarBackIconContent(func() {
				Icon(IconRightOutline, IconColor(Light().Text), IconSizeDIP(24))
			}))
	})
	if !bytes.Equal(contentCustom.Image().Pix, overrideSvg.Image().Pix) {
		t.Fatal("BackIconContent 应优先于 NavBarBackIcon(svg)")
	}

	nilFallback := navBarTester(t, func() {
		NavBar("订单详情", NavBarBack(true), NavBarBackText("返回"),
			NavBarBackIcon(IconRightOutline), NavBarBackIconContent(nil))
	})
	if !bytes.Equal(svgCustom.Image().Pix, nilFallback.Image().Pix) {
		t.Fatal("BackIconContent(nil) 应回退 NavBarBackIcon(svg)")
	}
	customThenNil := navBarTester(t, func() {
		NavBar("订单详情", NavBarBack(true), NavBarBackText("返回"),
			NavBarBackIcon(IconRightOutline),
			NavBarBackIconContent(func() {
				Icon(IconRightOutline, IconColor(Light().Text), IconSizeDIP(24))
			}),
			NavBarBackIconContent(nil))
	})
	if !bytes.Equal(svgCustom.Image().Pix, customThenNil.Image().Pix) {
		t.Fatal("BackIconContent 先自定义再 nil 应回退 NavBarBackIcon(svg)")
	}

	// 自定义箭头节点按自身尺寸布局，不再被旧 24×24 槽撑宽。
	small := navBarTester(t, func() {
		NavBar("订单详情", NavBarBack(true), NavBarBackText("返回"), NavBarBackIconContent(func() {
			Icon(IconRightOutline, IconColor(Light().Text), IconSizeDIP(20))
		}))
	})
	baseInfo, _ := base.AccessByRole(ui.RoleButton, "返回")
	smallInfo, ok := small.AccessByRole(ui.RoleButton, "返回")
	if !ok {
		t.Fatal("BackIconContent 20px 箭头下应仍有返回按钮")
	}
	if smallInfo.Focusable == false {
		t.Fatal("BackIconContent 下返回按钮应保持可聚焦")
	}
	if got, want := smallInfo.Bounds.W, baseInfo.Bounds.W-4; got < want-0.01 || got > want+0.01 {
		t.Fatalf("自定义箭头应缩短 4px（24→20），got=%v want=%v", got, want)
	}
	baseTitle, _ := base.Find("订单详情")
	smallTitle, _ := small.Find("订单详情")
	if !sameNavBarRect(baseTitle, smallTitle) {
		t.Fatalf("自定义 20px 箭头不应移动标题: base=%+v got=%+v", baseTitle, smallTitle)
	}

	// BackArrow(false) 时箭头槽整体不渲染，IconContent 不应被调用。
	iconCalls := 0
	arrowOff := navBarTester(t, func() {
		NavBar("订单详情", NavBarBack(true), NavBarBackText("返回"), NavBarBackArrow(false))
	})
	arrowOffWithIconContent := navBarTester(t, func() {
		NavBar("订单详情", NavBarBack(true), NavBarBackText("返回"), NavBarBackArrow(false),
			NavBarBackIconContent(func() {
				iconCalls++
				Icon(IconRightOutline, IconColor(Light().Text), IconSizeDIP(24))
			}))
	})
	if iconCalls != 0 {
		t.Fatalf("BackArrow(false) 时不应调用 BackIconContent: calls=%d", iconCalls)
	}
	if !bytes.Equal(arrowOff.Image().Pix, arrowOffWithIconContent.Image().Pix) {
		t.Fatal("BackArrow(false) 时 BackIconContent 不应绘制")
	}
}

// 4) BackArrow(false) 对应上游 backIcon={false}：省略 24px 箭头 + 4px 右距的
// 整个槽，只留返回文案；标题仍在原位不裁切，点击/Enter/Space/朗读名均有效。
func TestUIUXMobileNavBarBackArrow(t *testing.T) {
	base := navBarTester(t, func() {
		NavBar("订单详情", NavBarBack(true), NavBarBackText("返回"))
	})
	baseTitle, _ := base.Find("订单详情")
	baseInfo, _ := base.AccessByRole(ui.RoleButton, "返回")

	backed := 0
	off := navBarTester(t, func() {
		NavBar("订单详情", NavBarBack(true), NavBarBackText("返回"), NavBarBackArrow(false),
			NavBarOnBack(func() { backed++ }))
	})
	offBefore := append([]byte(nil), off.Image().Pix...)
	offInfo, ok := off.AccessByRole(ui.RoleButton, "返回")
	if !ok || !offInfo.Focusable {
		t.Fatalf("BackArrow(false) 应保留有名可聚焦的返回按钮: ok=%v info=%+v", ok, offInfo)
	}
	if offInfo.Bounds.X != baseInfo.Bounds.X {
		t.Fatalf("BackArrow(false) 的返回按钮应仍从 x=%v 起: got=%v", baseInfo.Bounds.X, offInfo.Bounds.X)
	}
	if got, want := offInfo.Bounds.W, baseInfo.Bounds.W-28; got < want-0.01 || got > want+0.01 {
		t.Fatalf("BackArrow(false) 应省略 24+4 箭头槽，宽 %v → %v，got=%v", baseInfo.Bounds.W, want, got)
	}
	if offInfo.Bounds.Y+offInfo.Bounds.H/2 != baseInfo.Bounds.Y+baseInfo.Bounds.H/2 {
		t.Fatalf("BackArrow(false) 的返回按钮应仍垂直居中: base=%+v got=%+v", baseInfo.Bounds, offInfo.Bounds)
	}
	offTitle, ok := off.Find("订单详情")
	if !ok || !sameNavBarRect(baseTitle, offTitle) {
		t.Fatalf("BackArrow(false) 不应移动标题: base=%+v got=%+v/%v", baseTitle, offTitle, ok)
	}
	// 只允许左返回区变化（默认按钮占 x=12..70），标题与右侧区不变。
	changed := navBarChangedPixels(t, base, off, func(x, y int) bool {
		return x >= int(baseInfo.Bounds.X) && x < int(baseInfo.Bounds.X+baseInfo.Bounds.W)+1 && y < 45
	}, "BackArrow(false) 应只改左返回区")
	if changed == 0 {
		t.Fatal("BackArrow(false) 应移除箭头并左移返回文案")
	}

	if err := off.Click("返回"); err != nil {
		t.Fatalf("BackArrow(false) 点击返回失败: %v", err)
	}
	if backed != 1 {
		t.Fatalf("BackArrow(false) 点击应触发 OnBack 一次: got=%d", backed)
	}
	if err := off.Click("订单详情"); err != nil {
		t.Fatalf("点击标题失败: %v", err)
	}
	if backed != 1 {
		t.Fatalf("点击标题不应触发 OnBack: got=%d", backed)
	}
	if err := off.Focus("返回"); err != nil {
		t.Fatalf("聚焦返回失败: %v", err)
	}
	off.Key(0, ui.KeyEnter)
	if backed != 2 {
		t.Fatalf("Enter 应触发 OnBack 一次: got=%d", backed)
	}
	off.Key(0, ui.KeySpace)
	if backed != 3 {
		t.Fatalf("Space 应触发 OnBack 一次: got=%d", backed)
	}

	// 显式 true 保持旧行为整图不变。
	on := navBarTester(t, func() {
		NavBar("订单详情", NavBarBack(true), NavBarBackText("返回"), NavBarBackArrow(true))
	})
	if !bytes.Equal(base.Image().Pix, on.Image().Pix) {
		t.Fatal("NavBarBackArrow(true) 应与旧默认视觉完全一致")
	}

	// BackArrow(false) 同时传自定义图标：图标仍被隐藏，整图/几何等于不传图标。
	offWithIcon := navBarTester(t, func() {
		NavBar("订单详情", NavBarBack(true), NavBarBackText("返回"), NavBarBackArrow(false), NavBarBackIcon(IconRightOutline))
	})
	if !bytes.Equal(offBefore, offWithIcon.Image().Pix) {
		t.Fatal("BackArrow(false) 应隐藏箭头槽（包括 NavBarBackIcon 自定义图标）")
	}
}

// 5) BackArrow(false) + 无文案：返回区无可视内容（整图等于未开启返回），但
// 仍保留 Locale 朗读名、24×24 透明命中区与键盘激活，不 panic。
func TestUIUXMobileNavBarBackArrowEmpty(t *testing.T) {
	noBack := navBarTester(t, func() { NavBar("订单详情") })
	base := navBarTester(t, func() { NavBar("订单详情", NavBarBack(true)) })

	backed := 0
	empty := navBarTester(t, func() {
		NavBar("订单详情", NavBarBack(true), NavBarBackArrow(false), NavBarOnBack(func() { backed++ }))
	})
	if _, ok := empty.AccessByRole(ui.RoleButton, loc().NavBarBack); !ok {
		t.Fatalf("空返回区应保留 Locale NavBarBack 朗读名: access=%+v", empty.AccessAll())
	}
	info, _ := empty.AccessByRole(ui.RoleButton, loc().NavBarBack)
	if !info.Focusable {
		t.Fatal("空返回区应可聚焦")
	}
	if info.Bounds.W != dip24 || info.Bounds.H != dip24 {
		t.Fatalf("空返回区应保留 24×24 最小命中区: bounds=%+v", info.Bounds)
	}
	if !bytes.Equal(noBack.Image().Pix, empty.Image().Pix) {
		t.Fatal("BackArrow(false)+无文案不应绘制任何可见内容（整图应与无返回一致）")
	}
	baseTitle, _ := base.Find("订单详情")
	emptyTitle, _ := empty.Find("订单详情")
	if !sameNavBarRect(baseTitle, emptyTitle) {
		t.Fatalf("空返回区不应移动标题: base=%+v got=%+v", baseTitle, emptyTitle)
	}

	if err := empty.Click(loc().NavBarBack); err != nil {
		t.Fatalf("点击空返回区失败: %v", err)
	}
	if backed != 1 {
		t.Fatalf("点击空返回区应触发 OnBack 一次: got=%d", backed)
	}
	if err := empty.Focus(loc().NavBarBack); err != nil {
		t.Fatalf("聚焦空返回区失败: %v", err)
	}
	empty.Key(0, ui.KeyEnter)
	if backed != 2 {
		t.Fatalf("空返回区 Enter 应触发 OnBack 一次: got=%d", backed)
	}
	empty.Key(0, ui.KeySpace)
	if backed != 3 {
		t.Fatalf("空返回区 Space 应触发 OnBack 一次: got=%d", backed)
	}
}

// 6) back=false 时新 Options 全部不生效（不渲染、不调用闭包、不出现返回按钮）。
func TestUIUXMobileNavBarBackNewOptionsDisabled(t *testing.T) {
	base := navBarTester(t, func() { NavBar("订单详情") })

	contentCalls, iconCalls, backed := 0, 0, 0
	tt := navBarTester(t, func() {
		NavBar("订单详情",
			NavBarBack(false),
			NavBarBackText("返回"),
			NavBarBackArrow(false),
			NavBarBackIcon(IconRightOutline),
			NavBarBackIconContent(func() {
				iconCalls++
				Icon(IconRightOutline, IconColor(Light().Text), IconSizeDIP(24))
			}),
			NavBarBackContent(func() {
				contentCalls++
				ui.Text("自定义返回")
			}),
			NavBarOnBack(func() { backed++ }))
	})
	if contentCalls != 0 || iconCalls != 0 {
		t.Fatalf("back=false 时新内容闭包不应被调用: content=%d icon=%d", contentCalls, iconCalls)
	}
	if !bytes.Equal(base.Image().Pix, tt.Image().Pix) {
		t.Fatal("back=false 时新 Options 不应改变整图")
	}
	if !reflect.DeepEqual(base.AccessAll(), tt.AccessAll()) {
		t.Fatalf("back=false 时新 Options 不应改变几何/可访问树:\nbase=%+v\ngot=%+v", base.AccessAll(), tt.AccessAll())
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "返回"); ok {
		t.Fatal("back=false 时不应出现返回按钮")
	}
	if _, ok := tt.Find("自定义返回"); ok {
		t.Fatal("back=false 时 BackContent 内容不应渲染")
	}
	tt.ClickAt(ui.Point{X: 40, Y: 22})
	if backed != 0 {
		t.Fatalf("back=false 时点击返回区不应触发 OnBack: got=%d", backed)
	}
}

// 7) BackContent 与 BackArrow(false)/BackIcon/BackIconContent 同设：BackContent
// 完全替换，优先级 BackContent > BackIconContent > BackIcon > 默认。
func TestUIUXMobileNavBarBackContentPriority(t *testing.T) {
	content := func() {
		ui.Row().Style(s.Gap(dip4), s.Align(s.Center)).Children(func() {
			Icon(IconUserOutline, IconColor(Light().Text), IconSizeDIP(20))
			Badge("3")
			ui.Text("我的").Style(s.TextColor(Light().Text), s.FontSize(15), s.SingleLine(true))
		})
	}
	only := navBarTester(t, func() {
		NavBar("订单详情", NavBarBack(true), NavBarBackText("返回"), NavBarBackContent(content))
	})
	withArrowOff := navBarTester(t, func() {
		NavBar("订单详情", NavBarBack(true), NavBarBackText("返回"), NavBarBackArrow(false), NavBarBackContent(content))
	})
	if !bytes.Equal(only.Image().Pix, withArrowOff.Image().Pix) {
		t.Fatal("BackContent 与 BackArrow(false) 同设时 BackContent 应完全替换（不渲染箭头）")
	}
	withSvg := navBarTester(t, func() {
		NavBar("订单详情", NavBarBack(true), NavBarBackText("返回"),
			NavBarBackIcon(IconRightOutline), NavBarBackContent(content))
	})
	if !bytes.Equal(only.Image().Pix, withSvg.Image().Pix) {
		t.Fatal("BackContent 应优先于 NavBarBackIcon(svg)")
	}
	iconCalls := 0
	withIconContent := navBarTester(t, func() {
		NavBar("订单详情", NavBarBack(true), NavBarBackText("返回"),
			NavBarBackIconContent(func() {
				iconCalls++
				Icon(IconRightOutline, IconColor(Light().Text), IconSizeDIP(24))
			}),
			NavBarBackContent(content))
	})
	if iconCalls != 0 {
		t.Fatalf("BackContent 生效时不应调用 BackIconContent: calls=%d", iconCalls)
	}
	if !bytes.Equal(only.Image().Pix, withIconContent.Image().Pix) {
		t.Fatal("BackContent 应优先于 NavBarBackIconContent")
	}
	// 同一组内容仍保留返回按钮可访问名与标题。
	title, _ := only.Find("订单详情")
	if _, ok := only.AccessByRole(ui.RoleButton, "返回"); !ok {
		t.Fatal("BackContent 优先时返回按钮仍应存在")
	}
	if _, ok := only.Find("我的"); !ok {
		t.Fatal("BackContent 内容应渲染")
	}
	if title.W == 0 {
		t.Fatal("标题应有宽度")
	}
}

// 8) BackContent 内嵌独立可点击控件：MyGo 命中最内层，点内层只触发它自己，
// 不会冒泡触发 OnBack；点外层留白仍触发 OnBack 一次；键盘各自作用在焦点控件。
func TestUIUXMobileNavBarBackContentNestedControl(t *testing.T) {
	backed, innerClicks := 0, 0
	tt := navBarTester(t, func() {
		NavBar("订单详情",
			NavBarBack(true),
			NavBarBackText("返回"),
			NavBarOnBack(func() { backed++ }),
			NavBarBackContent(func() {
				ui.Row().Style(s.Gap(dip4), s.Align(s.Center)).Children(func() {
					ui.ButtonBase().Style(s.Padding(dip4, dip8), s.Radius(4)).
						Label("忽略").OnClick(func() { innerClicks++ }).
						Children(func() {
							ui.Text("忽略").Style(s.TextColor(Light().Text), s.FontSize(13), s.SingleLine(true))
						})
					ui.Text("更多").Style(s.TextColor(Light().Text), s.FontSize(15), s.SingleLine(true))
				})
			}))
	})
	if _, ok := tt.AccessByRole(ui.RoleButton, "返回"); !ok {
		t.Fatal("外层返回按钮应仍存在")
	}
	// 外层返回按钮带 Label 时 MyGo 的可访问树只保留外层（与上游把 back 内容包在
	// aria-hidden span 一致）；内层控件仍可定位、聚焦与键盘激活。
	if _, ok := tt.Find("忽略"); !ok {
		t.Fatal("BackContent 内嵌按钮应可定位")
	}
	outer, _ := tt.AccessByRole(ui.RoleButton, "返回")

	if err := tt.Click("忽略"); err != nil {
		t.Fatalf("点击内嵌按钮失败: %v", err)
	}
	if innerClicks != 1 || backed != 0 {
		t.Fatalf("点内嵌按钮应只触发自身一次、不触发 OnBack: inner=%d backed=%d", innerClicks, backed)
	}
	if err := tt.Focus("忽略"); err != nil {
		t.Fatalf("聚焦内嵌按钮失败: %v", err)
	}
	tt.Key(0, ui.KeyEnter)
	if innerClicks != 2 || backed != 0 {
		t.Fatalf("内嵌按钮 Enter 应只触发自身一次: inner=%d backed=%d", innerClicks, backed)
	}

	// 外层按钮左上 padding 内（内嵌控件之外）点击应触发 OnBack 一次。
	tt.ClickAt(ui.Point{X: outer.Bounds.X + 2, Y: outer.Bounds.Y + 2})
	if backed != 1 || innerClicks != 2 {
		t.Fatalf("点外层留白应只触发 OnBack 一次: inner=%d backed=%d", innerClicks, backed)
	}
	if err := tt.Focus("返回"); err != nil {
		t.Fatalf("聚焦外层返回按钮失败: %v", err)
	}
	tt.Key(0, ui.KeyEnter)
	if backed != 2 || innerClicks != 2 {
		t.Fatalf("外层按钮 Enter 应只触发 OnBack 一次: inner=%d backed=%d", innerClicks, backed)
	}
	tt.Key(0, ui.KeySpace)
	if backed != 3 || innerClicks != 2 {
		t.Fatalf("外层按钮 Space 应只触发 OnBack 一次: inner=%d backed=%d", innerClicks, backed)
	}
}
