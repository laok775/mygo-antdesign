package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Checkbox / Radio（antd-mobile v5.43.0 换肤，docs/design/16 §6.5）。
//
// 视觉规格（checkbox.css / radio.css）：图标 22px 圆（box-sizing border-box）、
// 1px Light 描边；选中主色底 + 白色 CheckIcon（40×40 对勾，Radio 同形）；
// indeterminate 为白底 + 主色 IndeterminateIcon（实心圆）；文字 17px、左间距
// 8px；禁用文字 40%，图标变 Light 色 + FillContent 底；容器 inline-flex 居中，
// block 模式撑满。CheckIcon / IndeterminateIcon 对齐 antd-mobile 原生 SVG。

const checkboxSize = float32(22)

// antd-mobile checkbox/check-icon.js 与 indeterminate-icon.js 的原生 SVG。
const (
	checkIconSVG         = `<svg viewBox="0 0 40 40" xmlns="http://www.w3.org/2000/svg"><path d="M31.5541766,15 L28.0892433,15 L28.0892434,15 C27.971052,15 27.8576674,15.044522 27.7740471,15.1239792 L18.2724722,24.1625319 L13.2248725,19.3630279 L13.2248725,19.3630279 C13.1417074,19.2834412 13.0287551,19.2384807 12.9107898,19.2380079 L9.44474455,19.2380079 L9.44474454,19.2380079 C9.19869815,19.2384085 8.99957935,19.4284738 9,19.66253 C9,19.7747587 9.04719253,19.8823283 9.13066188,19.9616418 L17.0907466,27.5338228 C17.4170809,27.8442545 17.8447695,28 18.2713393,28 L18.2980697,28 C18.7168464,27.993643 19.133396,27.8378975 19.4530492,27.5338228 L31.8693384,15.7236361 L31.8693384,15.7236361 C32.0434167,15.5582251 32.0435739,15.2898919 31.8696892,15.1242941 C31.7860402,15.0446329 31.6725052,15 31.5541421,15 L31.5541766,15 Z" fill="currentColor"/></svg>`
	indeterminateIconSVG = `<svg viewBox="0 0 40 40" xmlns="http://www.w3.org/2000/svg"><path d="M20,9 C26.0752953,9 31,13.9247047 31,20 C31,26.0752953 26.0752953,31 20,31 C13.9247047,31 9,26.0752953 9,20 C9,13.9247047 13.9247047,9 20,9 Z" fill="currentColor"/></svg>`
)

// checkIconBox 构造 22px 勾选/单选图标（状态经 Dynamic 订阅）。
func checkIconBox(tok *MobileToken, state func() (checked, indeterminate bool), disabled func() bool) ui.Element {
	box := ui.Box().Style(
		s.Width(checkboxSize), s.Height(checkboxSize),
		s.Shrink(0),
		s.Radius(checkboxSize),
		s.BorderWidth(1),
		s.Align(s.Center),
		s.Justify(s.Center),
	)
	box.Style(s.Dynamic(func() s.Attr {
		checked, ind := state()
		if disabled() {
			return s.Of(s.BorderColor(tok.Light), s.Background(tok.FillContent))
		}
		if ind {
			// antd-mobile checkbox.js:74 只在 checked && !indeterminate 时加
			// adm-checkbox-checked（主色边框）；半选态外框保持默认 Light
			// （checkbox.css:14-18），覆盖背景/图标色但不改描边。
			return s.Of(s.BorderColor(tok.Light), s.Background(tok.Background))
		}
		if checked {
			return s.Of(s.BorderColor(tok.Primary), s.Background(tok.Primary))
		}
		return s.Of(s.BorderColor(tok.Light), s.Background(s.Transparent))
	}))
	box.Children(func() {
		ui.Dynamic(func() {
			checked, ind := state()
			color := tok.TextLightSolid
			if disabled() {
				color = tok.Light
			}
			if ind {
				if !disabled() {
					color = tok.Primary
				}
				Icon(indeterminateIconSVG, IconColor(color), IconSizeDIP(checkboxSize-2))
				return
			}
			if checked {
				Icon(checkIconSVG, IconColor(color), IconSizeDIP(checkboxSize-2))
			}
		})
	})
	return box
}

// checkIcon selects the default 22px check/radio box or a custom icon builder.
// The custom builder runs inside ui.Dynamic so its checked/indeterminate
// arguments follow the same state the default icon renders from.
func checkIcon(tok *MobileToken, state func() (checked, indeterminate bool), disabled func() bool, custom func(checked, indeterminate bool) ui.Element) ui.Element {
	if custom == nil {
		return checkIconBox(tok, state, disabled)
	}
	box := ui.Box().Style(s.FontSize(checkboxSize))
	box.Children(func() {
		ui.Dynamic(func() {
			checked, ind := state()
			custom(checked, ind)
		})
	})
	return box
}

// checkRow 构造勾选/单选行（图标 + 文字或富标签节点）。row 本身是可聚焦的
// 复选框 / 单选按钮语义（Role + Checked + 键盘 Enter/Space 激活），不只靠
// 父容器代理点击；读屏名称优先取 AriaLabel，其次富标签路径显式使用 label
// 字符串，旧文本路径 / 空 label 由子文本作名。
//
// labelContent 非 nil 时先尝试在标签槽中构建任意节点；根元素为零值 Element
// 时移除空槽并回退旧 ui.Text(label) 路径（像素一致）。富标签槽只施加可继承
// 的文字色/字号/行高与前间距，自身显式样式优先；不设单行裁剪，随内容自然
// 撑开换行。禁用时标签槽 40% 淡化，点击/键盘由整行 Disabled 拦截。富标签
// 路径的 Row 可收缩并限宽到父宽，避免窄宽溢出。
func checkRow(tok *MobileToken, label, ariaLabel string, role ui.AccessRole, checked func() bool, disabled, block bool, labelContent func() ui.Element, iconFn func() ui.Element, onClick func()) ui.Element {
	row := ui.Row().Style(
		s.Align(s.Center),
		s.AlignSelf(s.Start),
		s.Shrink(0),
	)
	if block {
		row.Style(s.AlignSelf(s.Stretch))
	}
	row.Focusable().Role(role)
	if checked != nil {
		row.Checked(checked)
	}
	row.Children(func() {
		iconFn()
		if labelContent != nil {
			// 富标签槽位于旧文字所在位置，继承原字号/行高/文字色；不设
			// SingleLine，由内容自然决定高度与换行。disabled 与旧文字一样
			// 只淡化标签区（图标自带禁用配色），40% 对齐 antd-mobile。
			slot := ui.Box().Style(
				s.TextColor(tok.Text),
				s.FontSize(tok.FontSize9),
				s.LineHeight(25.0/17.0),
				s.PaddingStart(dip8),
				s.Grow(1),
				s.Shrink(1),
				s.MinWidth(0),
			)
			if disabled {
				slot.Style(s.Opacity(0.4))
			}
			var built ui.Element
			slot.Children(func() { built = labelContent() })
			if built.ID() != 0 {
				// 富标签行参与收缩并限制在父宽内：窄宽时长文本/可换行的
				// 节点得到有界宽度自然折行，不裁切也不撑破容器。
				row.Style(s.Shrink(1), s.MaxWidth(s.Fill))
				if ariaLabel == "" && label != "" {
					// Rich nodes may add their own visible text (Badge, icon
					// labels); keep the positional label as the read name.
					row.Label(label)
				}
				return
			}
			// 零值 Element = builder 未产出节点：移除空槽，走旧文本路径。
			slot.Remove()
		}
		if label != "" {
			text := ui.Text(label).Style(
				s.TextColor(tok.Text),
				s.FontSize(tok.FontSize9),
				s.LineHeight(25.0/17.0),
				s.PaddingStart(dip8),
				s.SingleLine(true),
			)
			if disabled {
				text.Style(s.Opacity(0.4))
			}
		}
	})
	row.Disabled(disabled).DimDisabled(false)
	if ariaLabel != "" {
		row.Label(ariaLabel)
	}
	if !disabled && onClick != nil {
		row.OnClick(onClick)
		row.OnKey(func(k ui.KeyEvent) bool {
			switch k.Key {
			case ui.KeyEnter, ui.KeySpace:
				onClick()
				return true
			}
			return false
		})
	}
	return row
}

// CheckboxOption 定制复选项。
type CheckboxOption func(*checkConfig)

type checkConfig struct {
	disabled     bool
	onChange     func()
	onClick      func()
	label        string
	labelContent func() ui.Element
	// groupLabelContent 仅由 RadioGroup / RadioGroupHorizontal 读取：按项
	// 覆盖共享 labelContent，单个 Radio 忽略它。
	groupLabelContent func(index int, label string) ui.Element
	indeterminate     bool
	block             bool
	icon              func(checked, indeterminate bool) ui.Element
}

// CheckboxDisabled 禁用。
func CheckboxDisabled(b bool) CheckboxOption { return func(c *checkConfig) { c.disabled = b } }

// CheckboxOnChange 状态切换回调。
func CheckboxOnChange(fn func()) CheckboxOption { return func(c *checkConfig) { c.onChange = fn } }

// CheckboxOnClick 有效激活回调（对应 antd-mobile Checkbox 的 onClick；本地无
// 事件对象/参数）。在未禁用的点击或键盘 Enter/Space 激活中最先调用，随后仍
// 切换 checked 并触发既有 OnChange；禁用时不调用。nil 不改变原有行为。
func CheckboxOnClick(fn func()) CheckboxOption { return func(c *checkConfig) { c.onClick = fn } }

// CheckboxIndeterminate 半选态（部分子项选中的父项）。
func CheckboxIndeterminate(b bool) CheckboxOption {
	return func(c *checkConfig) { c.indeterminate = b }
}

// CheckboxBlock 块级显示（撑满行宽）。
func CheckboxBlock(b bool) CheckboxOption { return func(c *checkConfig) { c.block = b } }

// CheckboxIcon 自定义图标（对应 antd-mobile Checkbox icon；builder 接收
// checked 与 indeterminate，在 ui.Dynamic 中调用随二者更新）。nil builder
// 回落默认 22px 圆框/勾/半选图标；自定义时仅替换图标槽，容器设 22px
// font-size，不自动套默认图标的主色/灰化样式（文字禁用40%仍保留），
// 不改变 label/间距/Role/Checked/AccessMixed/点击/回调。
func CheckboxIcon(fn func(checked, indeterminate bool) ui.Element) CheckboxOption {
	return func(c *checkConfig) { c.icon = fn }
}

// CheckboxLabelContent 自定义可见标签节点（对应 antd-mobile Checkbox 的
// children ReactNode）：可为图标 + 文字 + Badge 等任意节点；多节点请自行用
// Row/Column 组合。提供后替换原 ui.Text(label) 标签区并优先于 label 字符串；
// 未传、传 nil 或回调返回零值 Element 时回退旧文本路径（逐像素一致）。
//
// label 字符串仍是本项的可访问名（RoleCheckBox 的 Label/Access）与状态名，
// 不因富节点内的可见文字或 Badge 数字而改变。label 为空且未传 AriaLabel 时，
// 读屏名按 MyGo 惯例取富节点内的文本；若富内容只有图标/Badge，请用
// CheckboxAriaLabel 提供朗读名。富标签槽沿用原标签位置与前间距（8px），
// 继承 17px 字号、25px 行高与普通文字色（选中态不改标签色，显式样式仍优先），
// 可随内容自然撑开/换行（请给多节点 Row 设 Wrap 以在窄宽折行）；不设单行裁剪。
// 禁用时富标签与旧文字一样 40% 淡化，点击/Enter/Space 不触发 OnClick/OnChange；
// 整行 Disabled 也会级联禁用富标签内的控件。
//
// 读屏边界：本项保持既有 RoleCheckBox（不因富内容改成其他角色），MyGo 按
// ARIA 将复选框子树视为 presentational，富标签内嵌套的 Button/Switch 等控件
// 不会单独出现在读屏树中，尽管指针可命中它们且不会冒泡触发行切换。因此不要把
// 嵌套交互控件作为无障碍可达的唯一入口；需要独立读屏操作时请把按钮放到行外。
func CheckboxLabelContent(fn func() ui.Element) CheckboxOption {
	return func(c *checkConfig) { c.labelContent = fn }
}

// CheckboxAriaLabel 无障碍朗读名。
func CheckboxAriaLabel(label string) CheckboxOption { return func(c *checkConfig) { c.label = label } }

// Checkbox 受控复选项（状态由信号绑定）：
//
//	checked := ui.NewSignal(false)
//	antmobile.Checkbox(checked, "选项文字", antmobile.CheckboxOnChange(...))
func Checkbox(checked *ui.Signal[bool], label string, opts ...CheckboxOption) ui.Element {
	if checked == nil {
		panic("antmobile.Checkbox: checked signal must not be nil")
	}
	cfg := checkConfig{}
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
	el := checkRow(tok, label, cfg.label, ui.RoleCheckBox,
		func() bool { return checked.Get() }, cfg.disabled, cfg.block, cfg.labelContent, func() ui.Element {
			return checkIcon(tok,
				func() (bool, bool) { return checked.Get(), cfg.indeterminate },
				func() bool { return cfg.disabled },
				cfg.icon,
			)
		}, func() {
			if cfg.onClick != nil {
				cfg.onClick()
			}
			checked.Set(!checked.Get())
			if cfg.onChange != nil {
				cfg.onChange()
			}
		})
	// 半选是独立于 checked 的读屏状态：仅画成短横线而 Access 仍报未选，
	// 会让读屏用户误解父项状态。
	return el.AccessMixed(cfg.indeterminate)
}

// CheckboxGroupOption 定制复选组。
type CheckboxGroupOption func(*checkboxGroupConfig)

type checkboxGroupConfig struct {
	vertical     bool
	disabled     []bool
	disabledAll  bool
	onChange     func(index int)
	label        string
	labelContent func(index int, label string) ui.Element
}

// CheckboxGroupVertical 纵向排列（默认横向流式换行）。
func CheckboxGroupVertical(b bool) CheckboxGroupOption {
	return func(c *checkboxGroupConfig) { c.vertical = b }
}

// CheckboxGroupDisabled 逐项禁用（按索引）。
func CheckboxGroupDisabled(disabled []bool) CheckboxGroupOption {
	return func(c *checkboxGroupConfig) { c.disabled = disabled }
}

// CheckboxGroupDisabledAll 整组统一禁用（antd-mobile Checkbox.Group disabled，
// 默认 false）。与逐项 CheckboxGroupDisabled 取或：任一开关禁用即禁用该行
// （内容40%淡化，点击/键盘都不触发变更）；false 时仍按逐项切片生效。
func CheckboxGroupDisabledAll(b bool) CheckboxGroupOption {
	return func(c *checkboxGroupConfig) { c.disabledAll = b }
}

// CheckboxGroupOnChange 勾选变化回调（参数为索引）。
func CheckboxGroupOnChange(fn func(index int)) CheckboxGroupOption {
	return func(c *checkboxGroupConfig) { c.onChange = fn }
}

// CheckboxGroupAriaLabel 无障碍朗读名。
func CheckboxGroupAriaLabel(label string) CheckboxGroupOption {
	return func(c *checkboxGroupConfig) { c.label = label }
}

// CheckboxGroupLabelContent 逐项自定义复选组内每个选项的可见标签节点
// （对应 antd-mobile Checkbox.Group children ReactNode 的逐项表达；本地
// items 仍保持 []string，与 TabsTitleContent 的按索引构建同一形态）。
// 回调收到从 0 开始的项索引与该索引对应的 items 字符串，返回一个
// ui.Element，可放图标 + 文字 + Badge 等任意节点（多节点请自行用 Row 组合）。
// 每项只在自己的标签槽构建时调用一次该索引的节点，索引/标签一一对应。
//
// 未传本选项、传入 nil，或回调返回零值 Element 时，该行回退旧的
// ui.Text(items[idx]) 路径（逐像素一致，默认布局/golden 不变）。
//
// items 字符串仍是每项 RoleCheckBox 的可访问名（Label/Access），也是选中、
// 回调参数与排序的索引依据，不因富节点内的可见文字或 Badge 数字而改变。
// 富标签复用 CheckboxLabelContent 的标签槽规则：位于图标后 8px，继承 17px
// 字号、25px 行高与普通文字色（选中态不改标签色，显式样式优先），可随内容
// 自然撑开/换行；请给多节点 Row 设 Wrap 以便窄宽折行。禁用项与
// CheckboxGroupDisabledAll 仍按原规则 40% 淡化并拦截点击/键盘，不改变
// Checked、OnChange 与逐项/整组禁用语义。
//
// 读屏边界：本项保持既有 RoleCheckBox（组根沿用 CheckboxGroupAriaLabel
// 的 RoleGroup 语义，不因富内容改成其他角色），MyGo 按 ARIA 将复选框子树
// 视为 presentational，富标签内嵌套的 Button/Switch 等控件不会单独出现在
// 读屏树中，尽管指针可命中它们且不会冒泡触发行切换。因此不要把嵌套交互
// 控件作为无障碍可达的唯一入口；需要独立读屏操作时请把按钮放到行外。
func CheckboxGroupLabelContent(fn func(index int, label string) ui.Element) CheckboxGroupOption {
	return func(c *checkboxGroupConfig) { c.labelContent = fn }
}

// CheckboxGroup 受控复选框组（选中集合由 ui.Set 绑定；横向 wrap 或纵向列）：
//
//	sel := ui.NewSet[int]()
//	antmobile.CheckboxGroup(sel, []string{"选项甲", "选项乙"},
//	    antmobile.CheckboxGroupOnChange(func(i int) {}))
//
// 各选项默认渲染为 ui.Text(items[i])；需要逐项不同的图标/Badge 等富标签时
// 传 CheckboxGroupLabelContent。
func CheckboxGroup(selected *ui.Set[int], items []string, opts ...CheckboxGroupOption) ui.Element {
	if selected == nil {
		panic("antmobile.CheckboxGroup: selected set must not be nil (ui.Set)")
	}
	cfg := checkboxGroupConfig{}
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
	sp := tok.Spacing

	var root ui.Element
	if cfg.vertical {
		root = ui.Column().Style(s.AlignSelf(s.Start), s.Gap(sp*2))
	} else {
		root = ui.Row().Style(s.AlignSelf(s.Stretch), s.Gap(sp*2), s.Wrap(true), s.Align(s.Center))
	}
	root.Children(func() {
		for i := range items {
			idx := i
			disabled := cfg.disabledAll || (idx < len(cfg.disabled) && cfg.disabled[idx])
			var labelContent func() ui.Element
			if cfg.labelContent != nil {
				labelContent = func() ui.Element { return cfg.labelContent(idx, items[idx]) }
			}
			checkRow(tok, items[idx], "", ui.RoleCheckBox,
				func() bool { return selected.Has(idx) }, disabled, false, labelContent, func() ui.Element {
					return checkIconBox(tok,
						func() (bool, bool) { return selected.Has(idx), false },
						func() bool { return disabled },
					)
				}, func() {
					selected.Toggle(idx)
					if cfg.onChange != nil {
						cfg.onChange(idx)
					}
				})
		}
	})
	if cfg.label != "" {
		root.Label(cfg.label)
	}
	return root
}
