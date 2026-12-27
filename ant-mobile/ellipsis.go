package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Ellipsis（antd-mobile v5.43.0 Ellipsis 自建，docs/design/16 §6.4）。
//
// 单行 / 多行省略由 MyGo 文本的 MaxLines 截断并补「…」；expandable 时
// 下方给出展开 / 收起切换（默认收起为 rows 行，展开后显示全文）。
// 文本起始方向（direction）与中间省略由应用自行截串；本控件聚焦
// 端上最常用的「末尾省略 + 展开收起」。

// EllipsisOption 定制文本省略。
type EllipsisOption func(*ellipsisConfig)

type ellipsisConfig struct {
	rows            int
	expandable      bool
	expandText      string
	collapseText    string
	onClick         func()
	onExpand        func(expanded bool)
	label           string
	defaultExpanded bool
}

// EllipsisRows 收起时显示的行数（默认 1；多行超出以「…」截断）。
func EllipsisRows(n int) EllipsisOption { return func(c *ellipsisConfig) { c.rows = n } }

// EllipsisExpandable 显示展开 / 收起切换（默认收起）。
func EllipsisExpandable(b bool) EllipsisOption { return func(c *ellipsisConfig) { c.expandable = b } }

// EllipsisDefaultExpanded 初始是否展开（对应 antd-mobile defaultExpanded，默认
// false）。true 时首次绘制即显示全文，不受 EllipsisExpandable 影响；可展开时
// 初始按钮为「收起」且点击可收起。默认 false 完全保留原展开/收起行为。
func EllipsisDefaultExpanded(b bool) EllipsisOption {
	return func(c *ellipsisConfig) { c.defaultExpanded = b }
}

// EllipsisExpandText 展开按钮文案（默认 Locale「展开」）。
func EllipsisExpandText(text string) EllipsisOption {
	return func(c *ellipsisConfig) { c.expandText = text }
}

// EllipsisCollapseText 收起按钮文案（默认 Locale「收起」）。
func EllipsisCollapseText(text string) EllipsisOption {
	return func(c *ellipsisConfig) { c.collapseText = text }
}

// EllipsisOnClick 文本点击回调。
func EllipsisOnClick(fn func()) EllipsisOption { return func(c *ellipsisConfig) { c.onClick = fn } }

// EllipsisOnExpand 展开状态切换回调（对应 antd-mobile onExpand）。仅用户点击
// 展开/收起按钮后以新状态调用（true=展开，false=收起）；初始
// EllipsisDefaultExpanded 不触发，nil 无操作。只收 bool，不携带上游事件对象。
func EllipsisOnExpand(fn func(expanded bool)) EllipsisOption {
	return func(c *ellipsisConfig) { c.onExpand = fn }
}

// EllipsisAriaLabel 无障碍朗读名。
func EllipsisAriaLabel(label string) EllipsisOption {
	return func(c *ellipsisConfig) { c.label = label }
}

// Ellipsis 文本省略控件：
//
//	antmobile.Ellipsis("一段很长的描述文字……", antmobile.EllipsisRows(2),
//	    antmobile.EllipsisExpandable(true))
func Ellipsis(content string, opts ...EllipsisOption) ui.Element {
	cfg := ellipsisConfig{rows: 1}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	if cfg.rows < 1 {
		cfg.rows = 1
	}
	if cfg.expandText == "" {
		cfg.expandText = loc().NoticeExpand
	}
	if cfg.collapseText == "" {
		cfg.collapseText = loc().NoticeCollapse
	}
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	sp := tok.Spacing

	expanded := ui.NewSignal(cfg.defaultExpanded)
	root := ui.Column().Style(
		s.AlignSelf(s.Stretch),
		s.Shrink(1),
		s.Gap(sp*0.5),
		s.LineHeight(1.5), // ellipsis.css line-height: 1.5
		s.Overflow(s.Clip),
	)
	root.Children(func() {
		ui.Dynamic(func() {
			rows := cfg.rows
			if expanded.Get() {
				rows = 0 // 展开：不限行数
			}
			text := ui.Text(content)
			attrs := []s.Attr{
				s.TextColor(tok.Text),
				s.FontSize(tok.FontSizeMain),
				s.LineHeight(1.5),
			}
			if rows == 1 {
				attrs = append(attrs, s.SingleLine(true))
			} else if rows > 1 {
				attrs = append(attrs, s.MaxLines(rows))
			}
			text.Style(attrs...)
			if cfg.onClick != nil {
				name := cfg.label
				if name == "" {
					name = content
				}
				makeClickable(text, name, cfg.onClick)
			}
		})
		if cfg.expandable {
			toggle := ui.ButtonBase().Style(
				s.AlignSelf(s.Start),
				s.Background(s.Transparent),
				s.Padding(0),
				s.Shrink(0),
			)
			toggle.Children(func() {
				ui.Text(func() string {
					if expanded.Get() {
						return cfg.collapseText
					}
					return cfg.expandText
				}).Style(
					s.TextColor(tok.Primary),
					s.FontSize(tok.FontSizeMain),
					s.LineHeight(1.5),
					s.SingleLine(true),
				)
			})
			toggle.OnClick(func() {
				next := !expanded.Get()
				expanded.Set(next)
				if cfg.onExpand != nil {
					cfg.onExpand(next)
				}
			})
		}
	})
	if cfg.label != "" {
		root.Label(cfg.label)
	}
	return root
}
