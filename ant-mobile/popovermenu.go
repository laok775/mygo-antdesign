package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PopoverMenuItem 描述 PopoverMenu 的一个动作项（antd-mobile Popover.Menu 的
// Action）。Text 为显示文字；Icon 为可选的 ant-mobile 内建 SVG 图标字符串
// （如 IconEditSOutline）；Disabled 项40%且不响应；Key 供回调辨识；OnClick
// 是该项自身回调。全局 PopoverMenuOnAction 先于 OnClick 触发，随后气泡关闭。
type PopoverMenuItem struct {
	Text     string
	Icon     string
	Disabled bool
	Key      string
	OnClick  func()
}

// PopoverMenuOnAction 任意可用菜单项被点击时回调（先于该项 OnClick 与关闭）。
// 禁用项不触发 OnAction/OnClick，也不关闭气泡。
func PopoverMenuOnAction(fn func(PopoverMenuItem)) PopoverOption {
	return func(c *popoverConfig) { c.onAction = fn }
}

// PopoverMenuMaxCount 菜单最多直接显示的动作数（antd-mobile maxCount）：
// n>0 时列表固定高度 n×48；动作数超过 n 时改为可纵向滚动列表并留2px右内边距。
func PopoverMenuMaxCount(n int) PopoverOption {
	return func(c *popoverConfig) {
		if n > 0 {
			c.maxCount = n
		}
	}
}

// PopoverMenu 是 antd-mobile Popover.Menu 的菜单气泡：由 open 信号控制的受控
// 锚定浮层，actions 纵向展示，每项占据整行、带可选图标与分隔线，默认浅色；
// PopoverDark(true) 时用菜单专用90%黑底与 #333 分隔/按压（patch.css）；
// PopoverArrow(false)/PopoverPlacementOf/PopoverOnClose 与 Popover 同义。
// 默认底部、箭头开、点外部/Esc 关闭，选择可用项会先 OnAction 再关闭并调用
// 该项 OnClick。MaxCount(limit) 超出时可用滚轮/拖动手柄纵向滚动。
//
//	open := ui.NewSignal(false)
//	more := antmobile.Button("更多", antmobile.ButtonOnClick(func() { open.Set(!open.Peek()) }))
//	antmobile.PopoverMenu(more, open, []antmobile.PopoverMenuItem{
//	    {Text: "编辑", Icon: antmobile.IconEditSOutline, OnClick: edit},
//	}, antmobile.PopoverMenuOnAction(func(item antmobile.PopoverMenuItem) {}))
func PopoverMenu(anchor ui.Element, open *ui.Signal[bool], actions []PopoverMenuItem, opts ...PopoverOption) ui.Element {
	if open == nil {
		panic("antmobile.PopoverMenu: open signal must not be nil")
	}
	all := make([]PopoverOption, 0, len(opts)+1)
	all = append(all, opts...)
	all = append(all, func(c *popoverConfig) {
		c.isMenu = true
		c.menuActions = actions
	})
	return Popover(anchor, open, all...)
}

// renderPopoverMenu 在 Popover 的面板内按 antd-mobile popover-menu.css/patch.css
// 绘制菜单列表：min-width120、overflow隐藏；项 padding-left20，图标20px且
// 右距8，文字 padding 14/20/14/0、每项上边1px分隔线；可用项按压缩放统一
// border（浅色#eee / 暗色#333）背景，禁用项整体40%。首项上边线按上游列表
// inner margin-top:-1 + overflow hidden 的效果省去，视觉上与外层圆角贴合。
func renderPopoverMenu(cfg *popoverConfig, tok *MobileToken, border s.Color, closePop func()) {
	textColor := tok.Text
	if cfg.dark {
		textColor = tok.TextLightSolid
	}
	list := ui.Column().Style(
		s.MinWidth(dip120),
		s.AlignSelf(s.Stretch),
		s.Overflow(s.Clip),
	)
	renderRows := func() {
		for i, action := range cfg.menuActions {
			a := action
			attrs := []s.Attr{
				s.AlignSelf(s.Stretch),
				s.Align(s.Center),
				s.Justify(s.Start),
				s.Padding(0, 0, 0, dip20),
				s.Position(s.Relative),
				s.Background(s.Transparent),
				s.TextColor(textColor),
				s.FontSize(tok.FontSize7),
			}
			if !a.Disabled {
				attrs = append(attrs, s.Pressed(s.Background(border)))
			} else {
				attrs = append(attrs, s.Opacity(0.4))
			}
			row := ui.ButtonBase().Style(attrs...).Label(a.Text).DimDisabled(false).Group()
			row.Disabled(a.Disabled)
			row.Children(func() {
				if a.Icon != "" {
					ui.Box().Style(s.Shrink(0), s.PaddingRight(dip8), s.Align(s.Center)).Children(func() {
						Icon(a.Icon, IconSizeDIP(20))
					})
				}
				textAttrs := []s.Attr{
					s.Grow(1),
					s.Shrink(1),
					s.Padding(dip14, dip20, dip14, 0),
					s.TextColor(textColor),
					s.FontSize(tok.FontSize7),
					s.BorderColor(border),
				}
				if i > 0 {
					textAttrs = append(textAttrs, s.BorderWidth(1, 0, 0, 0))
				}
				ui.Text(a.Text).Style(textAttrs...)
				if !a.Disabled {
					// popover-menu.css 的 :active::after：width:100%;height:1px;
					// bottom:-1px，整行底部向下补一条 border色线。用GroupPressed
					// 只在按下时显示，绝对定位不占布局；父list Overflow Clip会在
					// 末项/列表底裁掉超出的1px，与CSS一致。
					ui.Box().Style(
						s.Position(s.Absolute),
						s.Left(0), s.Right(0), s.Bottom(-tok.Space(0.25)),
						s.Height(1),
						s.Background(s.Transparent),
						s.GroupPressed(s.Background(border)),
					)
				}
			})
			row.OnClick(func() {
				if a.Disabled {
					return
				}
				if cfg.onAction != nil {
					cfg.onAction(a)
				}
				closePop()
				if a.OnClick != nil {
					a.OnClick()
				}
			})
		}
	}
	list.Children(func() {
		if cfg.maxCount > 0 {
			const itemHeight = float32(48)
			height := float32(cfg.maxCount) * itemHeight
			if len(cfg.menuActions) > cfg.maxCount {
				// popover-menu.css: `.list-scroll::-webkit-scrollbar {width:4px}`
				// `.list-scroll::-webkit-scrollbar-thumb {border-radius:4px;
				// background:#ddd}`；无hover/active变色/轨道。MyGo默认滚动条
				// 为6px主题色，超出会不一致；用主题token派生#ddd（Light:
				// Border#eee×.93；Dark patch虽仍用#ddd，取Text#e6×.961），
				// Flush去掉默认两端2px空隙，Hover/Active与Thumb同色。
				thumb := darken(tok.Border, 0.07)
				if cfg.dark {
					thumb = darken(tok.Text, 0.039)
				}
				scrollbar := ui.ScrollbarStyle{
					TrackWidth: dip4,
					ThumbWidth: dip4,
					Radius:     dip4,
					Flush:      true,
					Thumb:      thumb,
					Hover:      thumb,
					Active:     thumb,
				}
				ui.ScrollView().Style(
					s.Height(height),
					s.Overflow(s.Scroll),
					s.PaddingRight(dip2),
				).ScrollbarStyle(scrollbar).Children(renderRows)
			} else {
				ui.Column().Style(s.Height(height), s.Overflow(s.Clip)).Children(renderRows)
			}
			return
		}
		renderRows()
	})
}
