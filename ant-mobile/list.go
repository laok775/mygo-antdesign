package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// List（antd-mobile v5.43.0 List 封装+换肤，docs/design/16 §6.4）。
//
// 视觉规格（list.css）：header 弱文本色、字号第 7 档（15px）、内边距 8px 12px
// （card 模式左内边距 0）；body 背景 Background、仅上下 1px 边（card 模式
// 12px 外边距 + 8px 圆角、无描边）；item 左内边距 12px、行高 1.5；content
// 右内边距 12px、上 1px 分隔线；main 上下 12px；主文字 17px、description
// 弱色 13px；prefix 右内边距 12px；extra 弱色 15px、左内边距 12px、最宽 70%；
// arrow 浅色 19px、左外边距 4px。禁用仅内容 40%；可点击 item 按压底色变
// Border 色并补底部 1px 线。

// ListItem 描述一个列表行（antd-mobile List.Item 的数据形态）。
//
// 标题 / 描述 / 右侧 extra / 箭头都支持字符串回退与自定义闭包槽位：
// Children（标题下、描述上的自定义块）、DescriptionContent、ExtraContent、
// ArrowContent。闭包非 nil 时优先于对应字符串字段；nil 闭包与空字符串不渲染。
// 行是否可点由 OnClick 或显式 Clickable 决定（等价于上游 clickable =
// Clickable ?? !!OnClick），可点行默认显示右箭头，HideArrow 可显式隐藏箭头。
type ListItem struct {
	// Title 行主标题（主文字，17px；对应 antd-mobile List.Item 的 title）。
	Title string
	// Description 次行描述（弱色 13px）。DescriptionContent 非 nil 时忽略本字段。
	Description string
	// Extra 右侧附加文字（弱色 15px）。ExtraContent 非 nil 时忽略本字段。
	Extra string
	// Children 标题下方、Description 上方的自定义内容块（对应 antd-mobile
	// List.Item 的 children，在 title 之后、description 之前渲染）。nil 不渲染；
	// 可直接渲染多个节点，不加额外外壳/间距；Title 为空时仍保留 main 的上下
	// 12px 内边距与整行布局基线。
	Children func()
	// DescriptionContent 自定义描述块（对应 antd-mobile description 的
	// ReactNode 形态）。非 nil 时优先于 Description 字符串并忽略之；内容继承
	// description 的弱色、13px 字号、行高 1.5。nil 闭包或空字符串不渲染；
	// 非 nil 闭包即使不绘制节点也会启用该槽位，空槽请传 nil。
	DescriptionContent func()
	// ExtraContent 右侧任意节点（Switch / Badge / Button / 图标等，对应
	// antd-mobile extra 的 ReactNode 形态）。非 nil 时优先于 Extra 字符串并
	// 忽略之；沿用 extra 槽位：左内边距 12px、弱色、15px、行高 1.5、最大宽度
	// 70%、不伸缩，内容排成一行并垂直居中；不套用字符串的 SingleLine 截断，
	// 由内容自行控制。禁用行整槽 40% 不透明度并随行禁用拦截。nil 回落 Extra
	// 字符串；非 nil 闭包即使不绘制节点也会占用槽位（含 12px 左内边距），
	// 空槽请传 nil。
	ExtraContent func()
	// Prefix 左侧前缀（图标 / 头像），内容闭包。
	Prefix func()
	// Arrow 是否显示右箭头（可点击行的惯例；单独置 true 仍只显示箭头，不会
	// 因此让行变成可点）。HideArrow 为 true 时不显示。
	Arrow bool
	// ArrowIcon 自定义右箭头（SVG 源码常量，对应 antd-mobile arrowIcon 的图形
	// 形态；本地只收 SVG 字符串）。非空即显示并替换默认 IconRightOutline；空串
	// 沿用 Arrow/OnClick 的显隐规则与默认箭头；无效源码回落默认箭头。仍固定
	// 19DIP Light 色、原槽位与禁用40%不透明度。ArrowContent 非 nil 时忽略本字段。
	ArrowIcon string
	// ArrowContent 自定义右箭头节点（对应 antd-mobile arrow / arrowIcon 的
	// ReactNode 形态）。非 nil 时优先于 ArrowIcon 与默认箭头并触发箭头显示
	// （除非 HideArrow）；仍占原箭头槽位（左内边距 4px）并在禁用行 40% 不
	// 透明度，节点自身颜色/尺寸不强制为 19DIP Light。nil 回落 ArrowIcon/默认；
	// 非 nil 即视为提供箭头（即使闭包不绘制节点），不需要箭头请传 nil。
	ArrowContent func()
	// Clickable 显式声明行可点击（对应 antd-mobile clickable）。取值为
	// clickable = Clickable || OnClick != nil：即使没有 OnClick 也显示箭头
	// （除非 HideArrow）、按压态、Role/读屏与 Enter/Space 键盘语义；本地没有
	// 真实点击回调时只提供语义/视觉（激活为空操作）。Go 的 bool 零值无法区分
	// “未设置”与“显式 false”，因此不能用 Clickable:false 关闭已有 OnClick 的
	// 可点行为；要不可点请不传 OnClick。Disabled 优先：禁用行不可点、不聚焦。
	Clickable bool
	// HideArrow 显式隐藏右箭头（对应 antd-mobile arrow=false 的隐藏语义），
	// 即使 Arrow / ArrowIcon / ArrowContent 非空或行可点也不显示。默认 false
	// 保持旧行为：Arrow、非空 ArrowIcon、ArrowContent 或可点行显示箭头。
	HideArrow bool
	// Disabled 禁用行（内容 40% 不透明度、不响应点击/键盘/读屏激活，内部
	// 自定义控件也随行禁用、不可聚焦）。
	Disabled bool
	// OnClick 点击回调（设置后行可点击、按压态生效）。
	OnClick func()
}

// ListOption 定制列表容器。
type ListOption func(*listConfig)

type listConfig struct {
	header string
	footer string
	card   bool
}

// ListHeader 列表头文案（弱色 15px）。
func ListHeader(text string) ListOption { return func(c *listConfig) { c.header = text } }

// ListFooter 列表尾文案（与 header 同样式）。
func ListFooter(text string) ListOption { return func(c *listConfig) { c.footer = text } }

// ListCard 卡片形态：外边距 12px、圆角 8px、无上下描边。
func ListCard(b bool) ListOption { return func(c *listConfig) { c.card = b } }

// List 渲染一个 antd-mobile 列表（条目切片驱动，见 1.0 公约第 5 条）：
//
//	antmobile.List([]antmobile.ListItem{
//	    {Title: "标题", Extra: "内容", Arrow: true, OnClick: ...},
//	}, antmobile.ListHeader("分组"))
func List(items []ListItem, opts ...ListOption) ui.Element {
	cfg := listConfig{}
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
	container := ui.Column().Style(s.AlignSelf(s.Stretch))
	if cfg.card {
		// card 模式：外边距 12px。
		container.Style(s.Margin(dip12))
	}
	container.Children(func() {
		if cfg.header != "" {
			padLeft := float32(12)
			if cfg.card {
				padLeft = 0
			}
			ui.Text(cfg.header).Style(
				s.TextColor(tok.Weak),
				s.FontSize(tok.FontSize7),
				s.Padding(dip8, dip12, dip8, padLeft),
				s.AlignSelf(s.Stretch),
			)
		}
		body := ui.Column().Style(
			s.Background(tok.Background),
			s.Overflow(s.Clip),
			s.AlignSelf(s.Stretch),
		)
		if cfg.card {
			// card 模式：body 圆角 8px、无边框。
			body.Style(s.Radius(tok.RadiusM))
		} else {
			// default 模式：body 仅上下 1px 边。
			body.Style(
				s.BorderWidth(1, 0, 1, 0),
				s.BorderColor(tok.Border),
			)
		}
		body.Children(func() {
			for i := range items {
				listItem(&items[i], tok, i > 0)
			}
		})
		if cfg.footer != "" {
			ui.Text(cfg.footer).Style(
				s.TextColor(tok.Weak),
				s.FontSize(tok.FontSize7),
				s.Padding(dip8, dip12, dip8, dip12),
				s.AlignSelf(s.Stretch),
			)
		}
	})
	return container
}

// listItem 渲染一行（content 的上描边从第二行开始，首行与 body 上边合并）。
//
// 可点语义：clickable = Clickable || OnClick != nil；showArrow = !HideArrow &&
// (Arrow || ArrowIcon != "" || ArrowContent != nil || clickable)。旧字段组合
// 仍用 RoleButton，保持既有读屏/键盘行为；使用新富内容槽位（Children /
// DescriptionContent / ExtraContent / ArrowContent）的可点行改用 RoleLink
// （与上游 clickable 渲染 <a> 一致），因为 MyGo 按 ARIA 把 RoleButton 的子树
// 视为 presentational，会把 ExtraContent 内的 Switch/Button 从读屏树里抹掉，
// 而它们实际仍可 Tab 聚焦；RoleLink 的子树保持可访问，Enter/Space 仍由本行
// OnKey 统一处理。
func listItem(item *ListItem, tok *MobileToken, withTopBorder bool) {
	clickable := item.Clickable || item.OnClick != nil
	richContent := item.Children != nil || item.DescriptionContent != nil ||
		item.ExtraContent != nil || item.ArrowContent != nil
	showArrow := !item.HideArrow &&
		(item.Arrow || item.ArrowIcon != "" || item.ArrowContent != nil || clickable)
	row := ui.Box().Style(
		s.PaddingStart(dip12),
		s.Background(tok.Background),
		s.LineHeight(1.5),
		s.Position(s.Relative),
		s.AlignSelf(s.Stretch),
	)
	row.Children(func() {
		content := ui.Row().Style(
			s.Align(s.Center),
			s.PaddingEnd(dip12),
			s.BorderColor(tok.Border),
		)
		if withTopBorder {
			content.Style(s.BorderWidth(1, 0, 0, 0))
		}
		// antd 禁用规则作用于 content 的每个直接子项（不淡化分隔线）。
		content.Children(func() {
			if item.Prefix != nil {
				prefix := ui.Row().Style(s.Shrink(0), s.PaddingEnd(dip12), s.Align(s.Center))
				if item.Disabled {
					prefix.Style(s.Opacity(0.4))
				}
				prefix.Children(item.Prefix)
			}
			main := ui.Column().Style(s.Grow(1), s.Shrink(1), s.Padding(dip12, 0))
			if item.Disabled {
				main.Style(s.Opacity(0.4))
			}
			main.Children(func() {
				if item.Title != "" {
					ui.Text(item.Title).Style(
						s.TextColor(tok.Text),
						s.FontSize(tok.FontSize9),
						s.LineHeight(1.5),
						s.SingleLine(true),
					)
				}
				if item.Children != nil {
					// 上游 children 位于 title 下、description 上；不额外包壳。
					item.Children()
				}
				if item.DescriptionContent != nil {
					desc := ui.Box().Style(
						s.TextColor(tok.Weak),
						s.FontSize(tok.FontSizeMain),
						s.LineHeight(1.5),
						s.AlignSelf(s.Stretch),
					)
					desc.Children(item.DescriptionContent)
				} else if item.Description != "" {
					ui.Text(item.Description).Style(
						s.TextColor(tok.Weak),
						s.FontSize(tok.FontSizeMain),
						s.LineHeight(1.5),
					)
				}
			})
			if item.ExtraContent != nil {
				extra := ui.Row().Style(
					s.Shrink(0),
					s.PaddingStart(dip12),
					s.MaxWidth(s.Percent(70)),
					s.TextColor(tok.Weak),
					s.FontSize(tok.FontSize7),
					s.LineHeight(1.5),
				)
				if item.Disabled {
					extra.Style(s.Opacity(0.4))
				}
				extra.Children(item.ExtraContent)
			} else if item.Extra != "" {
				extraText := ui.Text(item.Extra).Style(
					s.TextColor(tok.Weak),
					s.FontSize(tok.FontSize7),
					s.LineHeight(1.5),
					s.Shrink(0),
					s.PaddingStart(dip12),
					s.MaxWidth(s.Percent(70)),
					s.SingleLine(true),
				)
				if item.Disabled {
					extraText.Style(s.Opacity(0.4))
				}
			}
			// antd List.Item：showArrow = arrow ?? arrowIcon ?? clickable；
			// 本地以 HideArrow 对应 arrow=false，并保留旧 Arrow 单独开启。
			if showArrow {
				arrow := ui.Row().Style(s.Shrink(0), s.PaddingStart(dip4), s.Align(s.Center))
				if item.Disabled {
					arrow.Style(s.Opacity(0.4))
				}
				arrow.Children(func() {
					if item.ArrowContent != nil {
						item.ArrowContent()
						return
					}
					arrowIcon := item.ArrowIcon
					if _, ok := parseSVG(arrowIcon); !ok {
						arrowIcon = IconRightOutline
					}
					Icon(arrowIcon, IconColor(tok.Light), IconSizeDIP(19))
				})
			}
		})
		if clickable && !item.Disabled {
			row.Style(s.Pressed(
				s.Background(tok.Border),
				s.BorderWidth(0, 0, 1, 0),
				s.BorderColor(tok.Border),
			))
		}
	})
	guard := item.Disabled
	row.Disabled(guard).DimDisabled(false)
	if clickable {
		// 可点击行具备交互角色与键盘激活；读屏名称取自行内标题。
		if richContent {
			row.Role(ui.RoleLink)
		} else {
			row.Role(ui.RoleButton)
		}
		if item.Title != "" {
			row.Label(item.Title)
		}
		if !guard {
			row.Focusable()
			activate := item.OnClick
			if activate == nil {
				// Clickable 无 OnClick：仅语义/视觉，激活为空操作。
				activate = func() {}
			}
			row.OnClick(activate)
			row.OnKey(func(k ui.KeyEvent) bool {
				switch k.Key {
				case ui.KeyEnter, ui.KeySpace:
					activate()
					return true
				}
				return false
			})
		}
	}
}
