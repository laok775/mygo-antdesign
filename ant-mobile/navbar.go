package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NavBar（antd-mobile v5.43.0 NavBar 封装+换肤，docs/design/16 §6.3）。
//
// 视觉规格（nav-bar.less）：高 45px、左右 12px；左区 / 右区各 flex:1、
// 标题居中第 10 档字号（18px）；返回箭头 24px + 返回文案第 7 档（15px）。
// 左右内容由调用方闭包给出（backArrow + backText 的点击语义走 OnBack）。
// 返回区可用 NavBarBackContent（整体替换）、NavBarBackIconContent（仅换箭头
// 节点）与 NavBarBackArrow(false)（仅文字返回）定制，默认视觉不变。

// NavBarOption 定制导航栏。
type NavBarOption func(*navBarConfig)

type navBarConfig struct {
	back            bool
	backArrow       bool
	backIcon        string
	backIconContent func()
	backContent     func()
	backText        string
	left            func()
	right           func()
	onBack          func()
	addTopIn        bool // 顶部加 SafeArea 占位
}

// NavBarBack 显示返回箭头（可选文案），点击触发 OnBack。
func NavBarBack(b bool) NavBarOption { return func(c *navBarConfig) { c.back = b } }

// NavBarBackText 返回文案（如「返回」或上一页标题）。
func NavBarBackText(text string) NavBarOption { return func(c *navBarConfig) { c.backText = text } }

// NavBarBackIcon 自定义返回箭头图标（SVG 源码常量，对应 antd-mobile backIcon
// 的 ReactNode 形态；空串回落默认 IconLeftOutline）。图标仍占既有24×24槽、
// 使用 Text 色，不改返回按钮的点击/OnBack/朗读名/返回文案与间距；不收
// bool/函数/任意 Element，也不提供独立隐藏箭头开关。
func NavBarBackIcon(svg string) NavBarOption {
	return func(c *navBarConfig) { c.backIcon = svg }
}

// NavBarBackContent 自定义返回按钮内部内容（对应 antd-mobile back 的 ReactNode
// 能力）：NavBarBack(true) 时用 fn 替换默认的「箭头 + 返回文案」，可放任意图标、
// 头像、Badge 或文字。外层按钮的 padding / 右间距、OnBack 点击与键盘激活、
// RoleButton 及朗读名（NavBarBackText，空则回退 Locale NavBarBack）都保留；
// backText 此时只作为可访问名，不再绘制成可见文字。未传或传 nil 时回退默认
// 箭头+文案。优先级：BackContent > BackIconContent > BackIcon > 默认箭头，且
// BackContent 与 NavBarBackArrow(false) 同设时仍完全以自定义内容替换（不渲染
// 箭头槽）。闭包内若放独立可点击控件，MyGo 命中最内层：点击该控件只触发它自己
// 的 OnClick，不会冒泡再触发 OnBack。
func NavBarBackContent(fn func()) NavBarOption {
	return func(c *navBarConfig) { c.backContent = fn }
}

// NavBarBackIconContent 自定义返回箭头槽内的节点（对应 antd-mobile backIcon 的
// ReactNode 能力；可与返回文案并存，放自定义图标、头像或小徽标）。仅当
// NavBarBack(true)、NavBarBackArrow(true) 且未设 NavBarBackContent 时渲染；
// 槽位保留箭头右侧 4px 间距，内容按自身尺寸布局（不再强制 24×24，内置/BackIcon
// 箭头仍走原 24×24 槽）。优先级：BackIconContent > BackIcon(svg) > 默认
// IconLeftOutline；传 nil 回退下一级，后传覆盖先传。
func NavBarBackIconContent(fn func()) NavBarOption {
	return func(c *navBarConfig) { c.backIconContent = fn }
}

// NavBarBackArrow 是否渲染返回箭头图标槽（默认 true）。对应 antd-mobile
// backIcon={false}：传 false 时省略 24px 箭头 + 4px 右距的整个槽位，只保留返回
// 文案与点击/键盘/可访问名；未给返回文案时仍保留带 Locale 朗读名的空返回按钮
// （给 24×24 最小命中区，保证 NavBarBack(true) 的点击不失效），不绘制箭头。
// 传 true 保持旧行为。BackContent 生效时本选项不参与（BackContent 完全替换）。
func NavBarBackArrow(b bool) NavBarOption {
	return func(c *navBarConfig) { c.backArrow = b }
}

// NavBarLeft 左区内容闭包（有返回箭头时排在箭头之后）。
func NavBarLeft(fn func()) NavBarOption { return func(c *navBarConfig) { c.left = fn } }

// NavBarRight 右区内容闭包。
func NavBarRight(fn func()) NavBarOption { return func(c *navBarConfig) { c.right = fn } }

// NavBarOnBack 返回回调（NavBarBack(true) 时生效）。
func NavBarOnBack(fn func()) NavBarOption { return func(c *navBarConfig) { c.onBack = fn } }

// NavBarSafeAreaTop 顶部垫出系统状态栏 inset（移动端全屏布局用）。
func NavBarSafeAreaTop(b bool) NavBarOption { return func(c *navBarConfig) { c.addTopIn = b } }

// NavBar 渲染导航栏：
//
//	antmobile.NavBar("订单详情",
//	    antmobile.NavBarBack(true),
//	    antmobile.NavBarOnBack(func() { /* pop */ }))
func NavBar(title string, opts ...NavBarOption) ui.Element {
	cfg := navBarConfig{backArrow: true}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	const height = float32(45) // nav-bar.css --height: 45px

	root := ui.Column().Style(s.AlignSelf(s.Stretch), s.Background(tok.Background))
	root.Role(ui.RoleNavigation)
	root.Children(func() {
		if cfg.addTopIn {
			SafeArea(SafeAreaTop)
		}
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
				if cfg.back {
					back := ui.ButtonBase().Style(
						s.Align(s.Center),
						s.Justify(s.Start),
						s.Padding(dip6, 0),
						s.MarginEnd(dip16),
						s.Shrink(0),
					)
					// 箭头槽整槽省略且没有文案时按钮会塌成 0 宽而无法命中；
					// 只在这种空返回区补最小命中框，不改变左区 flex:1 与标题居中。
					if cfg.backContent == nil && !cfg.backArrow && cfg.backText == "" {
						back.Style(s.MinWidth(dip24), s.MinHeight(dip24))
					}
					backLabel := cfg.backText
					if backLabel == "" {
						backLabel = loc().NavBarBack
						if backLabel == "" {
							backLabel = DefaultLocale().NavBarBack
						}
					}
					if backLabel != "" {
						back.Label(backLabel)
					}
					back.Children(func() {
						if cfg.backContent != nil {
							cfg.backContent()
							return
						}
						if cfg.backArrow {
							if cfg.backIconContent != nil {
								slot := ui.Box().Style(s.MarginEnd(dip4), s.Align(s.Center), s.Justify(s.Center))
								slot.Children(cfg.backIconContent)
							} else {
								arrow := ui.Box().Style(s.Width(dip24), s.Height(dip24), s.MarginEnd(dip4), s.Align(s.Center), s.Justify(s.Center))
								arrow.Children(func() {
									icon := cfg.backIcon
									if icon == "" {
										icon = IconLeftOutline
									}
									Icon(icon, IconColor(tok.Text), IconSizeDIP(24))
								})
							}
						}
						if cfg.backText != "" {
							ui.Text(cfg.backText).Style(
								s.TextColor(tok.Text),
								s.FontSize(tok.FontSize7),
								s.SingleLine(true),
							)
						}
					})
					if cfg.onBack != nil {
						back.OnClick(cfg.onBack)
					}
				}
				if cfg.left != nil {
					cfg.left()
				}
			})
			titleBox := ui.Row().Style(
				// nav-bar.css: 左右 flex:1（basis 0）、标题 flex:auto（basis 按
				// 内容宽）——标题先拿到自身宽度，左右再均分剩余空间；若标题
				// 也以 basis 0 参与等分，FloatingPanel 这类较长英文名在 390px
				// 屏上会被过早省略成「FloatingPa...」。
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
			right := ui.Row().Style(
				s.Grow(1), s.Shrink(1), s.Basis(0),
				s.Align(s.Center), s.Justify(s.End),
			)
			if cfg.right != nil {
				right.Children(cfg.right)
			}
		})
	})
	return root
}
