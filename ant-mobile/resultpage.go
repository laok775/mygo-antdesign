package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ResultPageDetail 是 ResultPage 详情行（antd-mobile ResultPageDetail）。
type ResultPageDetail struct {
	Label string
	Value string
	Bold  bool
}

// ResultPageOption 定制 ResultPageWith。
type ResultPageOption func(*resultPageConfig)

type resultPageConfig struct {
	status        ErrorBlockStatus
	title         string
	description   string
	icon          string
	details       []ResultPageDetail
	primaryText   string
	secondaryText string
	onPrimary     func()
	onSecondary   func()
	bg            s.Color
}

// ResultPageStatus 状态图标（默认info；支持 ResultSuccess/Error/Info/Waiting
// 及 ErrorBlock*，另接受 ErrorBlockStatus("warning") 显示感叹号图标）。
func ResultPageStatus(st ErrorBlockStatus) ResultPageOption {
	return func(c *resultPageConfig) { c.status = st }
}

// ResultPageTitle 结果页标题（上游必填title；本地空值不渲染）。
func ResultPageTitle(text string) ResultPageOption {
	return func(c *resultPageConfig) { c.title = text }
}

// ResultPageDescription 结果页描述（可选）。
func ResultPageDescription(text string) ResultPageOption {
	return func(c *resultPageConfig) { c.description = text }
}

// ResultPageIcon 覆盖头部状态图标（SVG源码常量；默认按状态择图标）。
func ResultPageIcon(svg string) ResultPageOption { return func(c *resultPageConfig) { c.icon = svg } }

// ResultPageDetails 详情行（超过3行折叠，点击展开全部；对齐上游 details）。
func ResultPageDetails(items []ResultPageDetail) ResultPageOption {
	return func(c *resultPageConfig) { c.details = items }
}

// ResultPagePrimaryButton 主按钮文案与回调（antd primaryButtonText /
// onPrimaryButtonClick）；空文案不显示。
func ResultPagePrimaryButton(text string, onClick func()) ResultPageOption {
	return func(c *resultPageConfig) { c.primaryText, c.onPrimary = text, onClick }
}

// ResultPageSecondaryButton 次按钮文案与回调（antd secondaryButtonText /
// onSecondaryButtonClick）；空文案不显示。
func ResultPageSecondaryButton(text string, onClick func()) ResultPageOption {
	return func(c *resultPageConfig) { c.secondaryText, c.onSecondary = text, onClick }
}

// ResultPageBackgroundColor 覆盖头部圆形背景色（antd
// --background-color，默认主题主色）。
func ResultPageBackgroundColor(color s.Color) ResultPageOption {
	return func(c *resultPageConfig) { c.bg = color }
}

func resultPageStatusIcon(st ErrorBlockStatus) string {
	switch st {
	case ResultSuccess, ErrorBlockDefault:
		return IconCheckCircleFill
	case ResultError, ErrorBlockDisconnected:
		return IconCloseCircleFill
	case ResultWaiting, ErrorBlockBusy:
		return IconClockCircleFill
	case ErrorBlockStatus("warning"):
		return IconExclamationCircleFill
	default:
		return IconInformationCircleFill
	}
}

// ResultPageWith 是 antd-mobile ResultPage 的完整形态（保留旧
// ResultPage(content) 简版不动）：
//
//	antmobile.ResultPageWith(nil,
//	    antmobile.ResultPageTitle("提交成功"),
//	    antmobile.ResultPageDescription("订单已提交"),
//	    antmobile.ResultPagePrimaryButton("完成", done))
//
// 对齐 result-page.css：灰色页面底、主色半圆背景（按头部实宽440vw比例
// 的大圆底弧）、白色32px状态图标与18px标题、60%白13px描述、白13px详情行/
// 加粗、超过3条可折叠、底部次按钮在前主按钮在后的等高Block按钮。上游
// ReactNode/事件对象Promise与details任意节点本地不接受，只收字符串/同步回调。
func ResultPageWith(content func(), opts ...ResultPageOption) ui.Element {
	cfg := resultPageConfig{}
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
	icon := cfg.icon
	if icon == "" {
		icon = resultPageStatusIcon(cfg.status)
	}
	bg := cfg.bg
	if bg == (s.Color{}) {
		bg = tok.Primary
	}

	root := ui.Column().Style(
		s.AlignSelf(s.Stretch), s.Grow(1), s.Shrink(1),
		s.Position(s.Relative), s.Overflow(s.Clip),
		s.Background(tok.Box),
	)
	var header ui.Element
	// 上游 .adm-result-page-bg 是直径440vw、圆心水平偏移-20px、底边约在
	// 头部末尾的大圆，只露出下方弧线。以头部实宽为基准画同比例圆底弧。
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		if header.ID() == 0 {
			return
		}
		hb := header.Bounds()
		if hb.W <= 0 || hb.H <= 0 {
			return
		}
		rad := hb.W * 2.2
		cx := hb.X + hb.W/2 - dip20
		bottom := hb.Y + hb.H
		p.Fill(ui.Rect{X: cx - rad, Y: bottom - 2*rad, W: 2 * rad, H: 2 * rad}, bg, rad)
	})

	expanded := ui.NewSignal(false)
	root.Children(func() {
		header = ui.Column().Style(
			s.AlignSelf(s.Stretch), s.Align(s.Center),
			s.Padding(dip20), s.PaddingBottom(dip100),
		)
		header.Children(func() {
			ui.Box().Style(
				s.Width(dip32), s.Height(dip32),
				s.Padding(dip2), s.MarginBottom(dip8),
				s.Align(s.Center), s.Justify(s.Center), s.Shrink(0),
			).Children(func() {
				Icon(icon, IconColor(tok.TextLightSolid), IconSizeDIP(32))
			})
			if cfg.title != "" {
				ui.Text(cfg.title).Style(
					s.TextColor(tok.TextLightSolid),
					s.FontSize(tok.FontSize10),
					s.LineHeight(1.4),
					s.TextAlign(s.Center),
					s.AlignSelf(s.Stretch),
				)
			}
			if cfg.description != "" {
				ui.Text(cfg.description).Style(
					s.TextColor(tok.TextLightSolid.Alpha(0.6)),
					s.FontSize(tok.FontSize6),
					s.LineHeight(1.4),
					s.TextAlign(s.Center),
					s.AlignSelf(s.Stretch),
					s.MarginTop(dip8), s.MarginBottom(dip24),
				)
			}
			if len(cfg.details) > 0 {
				ui.Column().Style(s.AlignSelf(s.Stretch)).Children(func() {
					ui.Dynamic(func() {
						n := len(cfg.details)
						if !expanded.Get() && n > 3 {
							n = 3
						}
						for i := 0; i < n; i++ {
							d := cfg.details[i]
							row := ui.Row().Style(
								s.Width(s.Fill), s.Justify(s.SpaceBetween),
								s.MarginBottom(dip5),
							)
							if d.Bold {
								row.Style(s.FontWeight(600))
							}
							row.Children(func() {
								ui.Text(d.Label).Style(
									s.TextColor(tok.TextLightSolid), s.FontSize(tok.FontSize6),
								)
								ui.Text(d.Value).Style(
									s.TextColor(tok.TextLightSolid), s.FontSize(tok.FontSize6),
								)
							})
						}
						if len(cfg.details) > 3 {
							toggle := ui.ButtonBase().Style(
								s.AlignSelf(s.Center), s.Padding(dip4), s.MarginBottom(dip5),
							).Role(ui.RoleButton).Label(loc().CollapseExpand)
							toggle.Children(func() {
								ui.Dynamic(func() {
									arrow := IconDownOutline
									if expanded.Get() {
										arrow = IconUpOutline
									}
									Icon(arrow, IconColor(tok.TextLightSolid.Alpha(0.6)), IconSizeDIP(12))
								})
							})
							toggle.OnClick(func() { expanded.Set(!expanded.Get()) })
						}
					})
				})
			}
		})

		body := ui.Column().Style(
			s.AlignSelf(s.Stretch), s.Grow(1), s.Shrink(1),
			s.Position(s.Relative), s.MarginTop(-dip100), s.Padding(dip12),
		)
		body.Children(func() {
			if content != nil {
				content()
			}
		})

		if cfg.primaryText != "" || cfg.secondaryText != "" {
			footer := ui.Row().Style(
				s.AlignSelf(s.Stretch), s.Align(s.Center), s.Gap(dip12),
				s.Padding(dip12), s.PaddingBottom(dip24),
			)
			footer.Children(func() {
				if cfg.secondaryText != "" {
					slot := ui.Box().Style(s.Grow(1), s.Basis(0))
					slot.Children(func() {
						Button(cfg.secondaryText,
							ButtonFill(FillSolid), ButtonSize(SizeLarge), ButtonBlock(),
							ButtonOnClick(cfg.onSecondary))
					})
				}
				if cfg.primaryText != "" {
					slot := ui.Box().Style(s.Grow(1), s.Basis(0))
					slot.Children(func() {
						Button(cfg.primaryText,
							ButtonColor(ColorPrimary), ButtonFill(FillSolid),
							ButtonSize(SizeLarge), ButtonBlock(),
							ButtonOnClick(cfg.onPrimary))
					})
				}
			})
		}
	})
	return root
}
