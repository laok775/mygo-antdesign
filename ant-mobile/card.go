package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Card（antd-mobile v5.43.0 Card 自建，docs/design/16 §6.4）。
//
// 视觉规格（card.css）：白底圆角卡片（RadiusM）、左右内边距 12px；标题行
// 上下 12px、标题 15px 粗体行高 1.4、副标题 13px 弱色、extra 13px 主文本色
// 靠右；标题有后续内容时下 0.5px 分隔线；正文区上下 12px；本地扩展页脚
// 上下 12px、上 0.5px 分隔线、15px 弱色；可点击时按压态底色变 Box。

// CardOption 定制卡片。
type CardOption func(*cardConfig)

type cardConfig struct {
	title           string
	subtitle        string
	extra           string
	footer          string
	icon            string
	titleContent    func()
	subtitleContent func()
	extraContent    func()
	footerContent   func()
	iconContent     func()
	onClick         func()
	onHeader        func()
	onBody          func()
	label           string
	hasBg           bool
	bg              s.Color
	radius          float32 // >0 覆盖默认 RadiusM
	bordered        bool
	flush           bool
}

// CardTitle 卡片标题（15px 粗体主文本色，行高 1.4）。CardTitleContent 非 nil
// 时忽略本项。
func CardTitle(text string) CardOption { return func(c *cardConfig) { c.title = text } }

// CardSubtitle 副标题（13px 弱色，标题下一行）。CardSubtitleContent 非 nil
// 时忽略本项。
func CardSubtitle(text string) CardOption { return func(c *cardConfig) { c.subtitle = text } }

// CardExtra 标题行右侧附加内容（13px 主文本色、不伸缩、单行省略）。
// CardExtraContent 非 nil 时忽略本项。
func CardExtra(text string) CardOption { return func(c *cardConfig) { c.extra = text } }

// CardFooter 页脚文案（分隔线下方 15px 弱色）。CardFooterContent 非 nil 时
// 忽略本项。
func CardFooter(text string) CardOption { return func(c *cardConfig) { c.footer = text } }

// CardTitleContent 自定义标题节点闭包（对应 antd-mobile Card 的 title
// ReactNode）。非 nil 时优先于 CardTitle 并启用标题行（即使字符串为空）；
// 可放文字、图标、Badge 等任意节点（多节点自行用 Row 组合）。槽位继承原
// 标题的 15px 字号、700 字重、1.4 行高与主题主文本色，节点自身显式样式
// 优先；不套用 SingleLine，长内容在标题列内换行。nil 回退 CardTitle 字符串；
// 本闭包沿用 ButtonContent 惯例、无返回值，故只以 nil（函数类型零值；相当于
// 返回零值 Element 的回退语义）回退旧文本，不存在返回零值 Element 的写法
// （非 nil 空闭包仍视为已提供槽位，空槽请传 nil）。
func CardTitleContent(fn func()) CardOption {
	return func(c *cardConfig) { c.titleContent = fn }
}

// CardSubtitleContent 自定义副标题节点闭包（对应 antd-mobile Card 的
// subtitle 能力）。非 nil 时优先于 CardSubtitle 并启用标题行；槽位继承副
// 标题的 13px 字号与弱文本色，节点自身显式样式优先；不套用 SingleLine，
// 窄宽下换行。nil（函数零值）回退 CardSubtitle 字符串；本闭包无返回值，不
// 存在返回零值 Element 的写法；空闭包仍视为已提供槽位。
func CardSubtitleContent(fn func()) CardOption {
	return func(c *cardConfig) { c.subtitleContent = fn }
}

// CardExtraContent 自定义标题行右侧节点闭包（对应 antd-mobile Card 的
// extra ReactNode）。非 nil 时优先于 CardExtra 并启用标题行；可放 Badge、
// Button、Switch、图标等任意节点。槽位保持右侧对齐、主题主文本色、13px
// 字号与不伸缩，最宽占标题行 50% 并允许换行（内容自身不强制单行），因此
// 不会把标题挤没或溢出裁切；节点自身显式样式优先。nil（函数零值）回退
// CardExtra 字符串；本闭包无返回值，不存在返回零值 Element 的写法；空闭包
// 仍视为已提供槽位。
func CardExtraContent(fn func()) CardOption {
	return func(c *cardConfig) { c.extraContent = fn }
}

// CardFooterContent 自定义页脚节点闭包（本地页脚槽位对称扩展）。非 nil
// 时优先于 CardFooter 并启用页脚分隔线；槽位继承页脚的 15px 字号与弱文本
// 色，节点自身显式样式优先；窄宽下换行。nil（函数零值）回退 CardFooter 字
// 符串；本闭包无返回值，不存在返回零值 Element 的写法；空闭包仍视为已提
// 供槽位。
func CardFooterContent(fn func()) CardOption {
	return func(c *cardConfig) { c.footerContent = fn }
}

// CardIconContent 自定义标题前图标节点闭包（对应 antd-mobile Card 的 icon
// ReactNode）。非 nil 时优先于 CardIcon 并独立启用标题行（即使没有标题/副
// 标题/extra）；槽位至少 18 DIP 宽、与标题列维持 header 的 8px gap，内容
// 在槽内居中并继承主题主文本色。任意节点不强制 18 DIP 尺寸：小于 18 的
// 内容居中于 18 DIP 槽，大于 18 的内容按实际尺寸撑开槽位且不裁切；旧
// CardIcon SVG 路径的 18 DIP 槽位与像素不变。nil 回退 CardIcon SVG（无效
// SVG 沿用旧图标回退）；单独 CardIcon 字符串仍不创建标题行。本闭包沿用
// ButtonContent 惯例、无返回值，故只以 nil（函数类型零值；相当于返回零值
// Element 的回退语义）回退旧 SVG，不存在返回零值 Element 的写法（非 nil 空
// 闭包仍视为已提供槽位，空槽请传 nil）。
func CardIconContent(fn func()) CardOption {
	return func(c *cardConfig) { c.iconContent = fn }
}

// CardIcon 标题前图标（SVG 源码常量，如 IconHeartOutline；对应 antd-mobile
// Card icon，但本地只收 SVG 字符串）。默认18 DIP、跟随主题文本色，图标与
// 标题列间隔沿用 header 的8px gap。仅在标题行存在（CardTitle/CardSubtitle/
// CardExtra 任一非空，或任一自定义 Content 槽位非 nil）时显示；空串不显
// 示，单独 CardIcon 不会创建标题行。CardIconContent 非 nil 时忽略本项。
// 不改变点击/按压/分隔线/页脚。
func CardIcon(svg string) CardOption { return func(c *cardConfig) { c.icon = svg } }

// CardOnClick 点击回调（整卡可点；默认底色按压态变 Box，自定义 CardBackground
// 时按压态按该底色压暗 8%）。
func CardOnClick(fn func()) CardOption { return func(c *cardConfig) { c.onClick = fn } }

// CardOnHeaderClick 标题行点击回调（对应 antd-mobile onHeaderClick）。仅有
// 标题行时生效；若同时设 CardOnClick，点击标题行先回调本项再回调根一次
// （MyGo OnClick 不冒泡，这里手动保持上游根卡片也收到点击）。
func CardOnHeaderClick(fn func()) CardOption { return func(c *cardConfig) { c.onHeader = fn } }

// CardOnBodyClick 正文区点击回调（对应 antd-mobile onBodyClick）。仅 body
// 非 nil 时生效；若同时设 CardOnClick，点击正文先回调本项再回调根一次。
func CardOnBodyClick(fn func()) CardOption { return func(c *cardConfig) { c.onBody = fn } }

// CardAriaLabel 无障碍朗读名。
func CardAriaLabel(label string) CardOption { return func(c *cardConfig) { c.label = label } }

// CardBackground 覆盖卡片底色（本地扩展；默认 tok.Background）。
// 可用于主色概览卡、强调卡等非白底场景，内容颜色仍由调用方用 token 指定。
func CardBackground(c s.Color) CardOption {
	return func(cfg *cardConfig) { cfg.hasBg, cfg.bg = true, c }
}

// CardRadiusDIP 覆盖卡片圆角（裸 DIP；<=0 保持默认 RadiusM）。
func CardRadiusDIP(dip float32) CardOption { return func(c *cardConfig) { c.radius = dip } }

// CardBordered 是否加 1px 主题描边（默认无描边，与 antd-mobile 一致）。
func CardBordered(b bool) CardOption { return func(c *cardConfig) { c.bordered = b } }

// CardFlush 去掉卡片外层左右内边距与正文区默认 12px 内边距（本地扩展）。
// 传入 true 后正文 / 自绘内容可从卡片边缘开始，由调用方自行设置内边距；
// 适合概览卡、图表卡或需要整块自定义布局的卡片。标题 / 页脚不受影响。
func CardFlush(b bool) CardOption { return func(c *cardConfig) { c.flush = b } }

// Card 渲染一张卡片，body 为正文区闭包（可为 nil）：
//
//	antmobile.Card(func() { ui.Text("卡片正文") },
//	    antmobile.CardTitle("标题"), antmobile.CardSubtitle("副标题"),
//	    antmobile.CardExtra("更多"), antmobile.CardFooter("更新时间 12:00"))
func Card(body func(), opts ...CardOption) ui.Element {
	cfg := cardConfig{}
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

	card := ui.Column().Style(
		s.AlignSelf(s.Stretch),
		s.Shrink(1),
		s.Background(tok.Background),
		s.Radius(tok.RadiusM),
		s.Padding(0, dip12),
	)
	if cfg.hasBg {
		card.Style(s.Background(cfg.bg))
	}
	if cfg.radius > 0 {
		card.Style(s.Radius(cfg.radius))
	}
	if cfg.bordered {
		card.Style(s.BorderWidth(1), s.BorderColor(tok.Border))
	}
	if cfg.flush {
		// Flush 允许正文从边缘铺满（彩色通栏 / 图片等），必须裁剪到卡片圆角内，
		// 否则子元素会盖住圆角外侧。
		card.Style(s.Padding(0), s.Overflow(s.Clip))
	}
	card.Children(func() {
		hasTitle := cfg.titleContent != nil || cfg.title != ""
		hasSubtitle := cfg.subtitleContent != nil || cfg.subtitle != ""
		hasExtra := cfg.extraContent != nil || cfg.extra != ""
		hasFooter := cfg.footerContent != nil || cfg.footer != ""
		hasHeader := hasTitle || hasSubtitle || hasExtra || cfg.iconContent != nil
		if hasHeader {
			header := ui.Row().Style(
				s.Padding(dip12, 0),
				s.Align(s.Center),
				s.Justify(s.SpaceBetween),
				s.Gap(dip8),
				s.AlignSelf(s.Stretch),
			)
			if cfg.flush {
				// Flush 只移除卡片外层左右内边距；标题行自带左右 12px，避免贴边。
				header.Style(s.Padding(dip12, dip12))
			}
			if body != nil || hasFooter {
				header.Style(s.BorderWidth(0, 0, 0.5, 0), s.BorderColor(tok.Border))
			}
			header.Children(func() {
				if cfg.iconContent != nil {
					// 自定义 icon 槽：至少 18 DIP、内容居中、继承主文本色；内容
					// 大于 18 时撑开槽位而不裁切，标题列仍由 Row 的 8px gap 分隔。
					iconSlot := ui.Row().Style(
						s.MinWidth(dip18),
						s.Shrink(0),
						s.Align(s.Center),
						s.Justify(s.Center),
						s.TextColor(tok.Text),
					)
					iconSlot.Children(cfg.iconContent)
				} else if cfg.icon != "" {
					Icon(cfg.icon, IconSizeDIP(18))
				}
				col := ui.Column().Style(s.Grow(1), s.Shrink(1), s.Gap(dip2))
				col.Children(func() {
					if cfg.titleContent != nil {
						// 标题槽：用包裹层继承旧标题样式；节点显式样式优先，且不
						// 套 SingleLine，让自定义长内容在列内自然换行。
						slot := ui.Box().Style(
							s.TextColor(tok.Text),
							s.FontSize(tok.FontSize7),
							s.FontWeight(700),
							s.LineHeight(1.4),
						)
						slot.Children(cfg.titleContent)
					} else if cfg.title != "" {
						ui.Text(cfg.title).Style(
							s.TextColor(tok.Text),
							s.FontSize(tok.FontSize7),
							s.FontWeight(700),
							s.LineHeight(1.4),
						)
					}
					if cfg.subtitleContent != nil {
						slot := ui.Box().Style(
							s.TextColor(tok.Weak),
							s.FontSize(tok.FontSizeMain),
						)
						slot.Children(cfg.subtitleContent)
					} else if cfg.subtitle != "" {
						ui.Text(cfg.subtitle).Style(
							s.TextColor(tok.Weak),
							s.FontSize(tok.FontSizeMain),
							s.SingleLine(true),
						)
					}
				})
				if cfg.extraContent != nil {
					// 自定义 extra 槽：右侧对齐（前面常驻 Grow 的标题列）、保留
					// 旧 extra 的 13px 主文本色与不伸缩；限制最宽 50% 并换行，
					// 让长内容与长标题互相让位，不被 SingleLine 截断或溢出。
					extraSlot := ui.Row().Style(
						s.TextColor(tok.Text),
						s.FontSize(tok.FontSizeMain),
						s.Shrink(0),
						s.MaxWidth(s.Percent(50)),
						s.MinWidth(0),
						s.Wrap(true),
						s.Justify(s.End),
						s.Align(s.Center),
					)
					extraSlot.Children(cfg.extraContent)
				} else if cfg.extra != "" {
					ui.Text(cfg.extra).Style(
						s.TextColor(tok.Text),
						s.FontSize(tok.FontSizeMain),
						s.Shrink(0),
						s.SingleLine(true),
					)
				}
			})
			if cfg.onHeader != nil {
				header.OnClick(func() {
					cfg.onHeader()
					if cfg.onClick != nil {
						cfg.onClick()
					}
				})
			}
		}
		if body != nil {
			section := ui.Box().Style(
				s.Padding(dip12, 0),
				s.AlignSelf(s.Stretch),
			)
			if cfg.flush {
				section.Style(s.Padding(0))
			}
			section.Children(body)
			if cfg.onBody != nil {
				section.OnClick(func() {
					cfg.onBody()
					if cfg.onClick != nil {
						cfg.onClick()
					}
				})
			}
		}
		if hasFooter {
			footer := ui.Box().Style(
				s.Padding(dip12, 0),
				s.AlignSelf(s.Stretch),
				s.BorderWidth(0.5, 0, 0, 0),
				s.BorderColor(tok.Border),
			)
			if cfg.flush {
				footer.Style(s.Padding(dip12, dip12))
			}
			footer.Children(func() {
				if cfg.footerContent != nil {
					slot := ui.Box().Style(
						s.TextColor(tok.Weak),
						s.FontSize(tok.FontSize7),
					)
					slot.Children(cfg.footerContent)
				} else {
					ui.Text(cfg.footer).Style(
						s.TextColor(tok.Weak),
						s.FontSize(tok.FontSize7),
					)
				}
			})
		}
	})
	guard := cfg.onClick != nil
	if guard {
		card.Focusable().Role(ui.RoleButton)
		card.OnKey(func(k ui.KeyEvent) bool {
			switch k.Key {
			case ui.KeyEnter, ui.KeySpace:
				cfg.onClick()
				return true
			}
			return false
		})
		card.OnClick(cfg.onClick)
		pressedBg := tok.Box
		if cfg.hasBg {
			if cfg.bg == s.Transparent {
				pressedBg = overlayBlack(0.08)
			} else {
				pressedBg = darken(cfg.bg, 0.08)
			}
		}
		card.Style(s.Pressed(s.Background(pressedBg)))
	}
	if cfg.label != "" {
		card.Label(cfg.label)
	} else if guard {
		for _, name := range []string{cfg.title, cfg.subtitle, cfg.footer} {
			if name != "" {
				card.Label(name)
				break
			}
		}
	}
	return card
}
