package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Radio（antd-mobile v5.43.0 Radio 换肤，docs/design/16 §6.5）。
//
// 视觉规格（radio.css）：与 Checkbox 同尺寸图标（22px 圆、1px Light 描边），
// 选中为主色底 + 白色 CheckIcon（antd-mobile Radio 同样用对勾，不是圆点）；
// 文字 17px、左间距 8px；禁用文字 40%、图标 Light 色 + FillContent 底。
// 组用 selected 信号绑定（单值），条目切片驱动（1.0 公约第 5 条）。

// RadioOption 定制单选项。
type RadioOption func(*checkConfig)

// RadioGroupOption 定制单选组。与 RadioOption 是同一类型的别名：
// RadioGroup 沿用既有 RadioOption 参数以保持签名兼容，RadioDisabled /
// RadioOnChange / RadioOnClick / RadioBlock / RadioIcon / RadioLabelContent
// 等既有单选项可直接传给 RadioGroup / RadioGroupHorizontal；组专属的
// RadioGroupLabelContent 也返回本类型。
type RadioGroupOption = RadioOption

// RadioDisabled 禁用。
func RadioDisabled(b bool) RadioOption { return func(c *checkConfig) { c.disabled = b } }

// RadioOnChange 选中变化回调（切换后的选中项由信号持有）。
func RadioOnChange(fn func()) RadioOption { return func(c *checkConfig) { c.onChange = fn } }

// RadioOnClick 有效激活回调（对应 antd-mobile Radio 的 onClick；本地无事件
// 对象/参数）。在未禁用的点击或键盘 Enter/Space 激活中最先调用；即使本项已
// 选中也会调用，此时既有 OnChange 仍不触发。禁用时不调用；nil 不改变行为。
func RadioOnClick(fn func()) RadioOption { return func(c *checkConfig) { c.onClick = fn } }

// RadioLabelContent 自定义可见标签节点（对应 antd-mobile Radio 的 children
// ReactNode）：可为图标 + 文字 + Badge 等任意节点；多节点请自行用 Row/Column
// 组合。提供后替换原 ui.Text(label) 标签区并优先于 label 字符串；未传、传 nil
// 或回调返回零值 Element 时回退旧文本路径（逐像素一致）。
//
// label 字符串仍是本项的可访问名（RoleRadio 的 Label/Access）与状态名，不因
// 富节点内的可见文字或 Badge 数字而改变。label 为空且未传 AriaLabel 时，读屏名
// 按 MyGo 惯例取富节点内的文本；若富内容只有图标/Badge，请用 RadioAriaLabel
// 提供朗读名。富标签槽沿用原标签位置与前间距（8px），继承 17px 字号、25px 行高
// 与普通文字色（选中态不改标签色，显式样式仍优先），可随内容自然撑开/换行
// （请给多节点 Row 设 Wrap 以在窄宽折行）；不设单行裁剪。禁用时富标签与旧文字
// 一样 40% 淡化，点击/Enter/Space 不触发 OnClick/OnChange；整行 Disabled 也会
// 级联禁用富标签内的控件。
//
// 读屏边界：本项保持既有 RoleRadio（不因富内容改成其他角色），MyGo 按 ARIA 将
// 单选项子树视为 presentational，富标签内嵌套的 Button/Switch 等控件不会单独
// 出现在读屏树中，尽管指针可命中它们且不会冒泡触发行切换。因此不要把嵌套交互
// 控件作为无障碍可达的唯一入口；需要独立读屏操作时请把按钮放到行外。
// 把本选项传给 RadioGroup / RadioGroupHorizontal 时，同一构建闭包会应用到
// 每个条目（所有项共用；闭包拿不到索引，如需逐项不同的富标签请用
// RadioGroupLabelContent，它非 nil 时按项覆盖本选项）。
func RadioLabelContent(fn func() ui.Element) RadioOption {
	return func(c *checkConfig) { c.labelContent = fn }
}

// RadioGroupLabelContent 逐项自定义单选组内每个选项的可见标签节点
// （对应 antd-mobile Radio.Group children ReactNode 的逐项表达；本地 items
// 仍保持 []string，与 TabsTitleContent 的按索引构建同一形态）。回调收到从
// 0 开始的项索引与该索引对应的 items 字符串，返回一个 ui.Element，可放
// 图标 + 文字 + Badge 等任意节点（多节点请自行用 Row 组合）。每项只在自己的
// 标签槽构建时调用一次该索引的节点，索引/标签一一对应。
//
// 未传本选项、传入 nil，或回调返回零值 Element 时，该行回退旧的
// ui.Text(items[idx]) 路径（逐像素一致，默认布局/golden 不变）。同时传
// RadioLabelContent 时：本选项非 nil 的逐项 builder 优先生效（返回零值
// Element 时回退旧文本，不再用共享闭包）；本选项为 nil 时沿用共享的
// RadioLabelContent（两者都不传时即旧文本）。
//
// items 字符串仍是每项 RoleRadio 的可访问名（Label/Access），也是选中、
// 回调参数与排序的索引依据，不因富节点内的可见文字或 Badge 数字而改变。
// 富标签复用 RadioLabelContent 的标签槽规则：位于图标后 8px，继承 17px
// 字号、25px 行高与普通文字色（选中态不改标签色，显式样式优先），可随内容
// 自然撑开/换行；请给多节点 Row 设 Wrap 以便窄宽折行。RadioDisabled /
// RadioBlock / RadioIcon / RadioOnChange / RadioOnClick / RadioAriaLabel
// 等既有选项语义不变；禁用项仍按原规则 40% 淡化并拦截点击/键盘。
//
// 仅作用于 RadioGroup / RadioGroupHorizontal；单独 Radio 会忽略本选项
// （请改用 RadioLabelContent）。读屏边界：本项保持既有 RoleRadio（组根
// 保持 RoleRadioGroup，不因富内容改成其他角色），MyGo 按 ARIA 将单选项
// 子树视为 presentational，富标签内嵌套的 Button/Switch 等控件不会单独
// 出现在读屏树中，尽管指针可命中它们且不会冒泡触发行切换。因此不要把嵌套
// 交互控件作为无障碍可达的唯一入口；需要独立读屏操作时请把按钮放到行外。
func RadioGroupLabelContent(fn func(index int, label string) ui.Element) RadioGroupOption {
	return func(c *checkConfig) { c.groupLabelContent = fn }
}

// RadioAriaLabel 无障碍朗读名。
func RadioAriaLabel(label string) RadioOption { return func(c *checkConfig) { c.label = label } }

// RadioBlock 块级显示（antd-mobile block；默认 false）：行撑满所在纵向
// 容器的可用宽度，整行可点击/聚焦，图标与文字仍左对齐。RadioGroup 纵向组
// 的根已撑满父宽，传本项也可让每项撑满；RadioGroupHorizontal 仍保持横向
// 紧凑排布，不承诺让每项占满整行。
func RadioBlock(b bool) RadioOption { return func(c *checkConfig) { c.block = b } }

// RadioIcon 自定义图标（对应 antd-mobile Radio icon；builder 接收 checked，
// 在 ui.Dynamic 中调用随选中状态更新）。nil builder 回落默认 22px 圆框/
// 主色勾图标；自定义时仅替换图标槽，容器设 22px font-size，不自动套默认
// 图标的主色/灰化样式（文字禁用40%仍保留），不改变 label/间距/Role/
// Checked/点击/回调。
func RadioIcon(fn func(checked bool) ui.Element) RadioOption {
	return func(c *checkConfig) {
		if fn == nil {
			c.icon = nil
			return
		}
		c.icon = func(checked, _ bool) ui.Element { return fn(checked) }
	}
}

// Radio 受控单选项（与 Checkbox 同形态；选中值由 int 信号给出，本项是否
// 选中由 checked 参数判断）：
//
//	val := ui.NewSignal(1)
//	antmobile.Radio(val, 1, "选项甲") // val == 1 时选中
func Radio(selected *ui.Signal[int], value int, label string, opts ...RadioOption) ui.Element {
	if selected == nil {
		panic("antmobile.Radio: selected signal must not be nil")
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
	return radioRow(selected, value, label, cfg, tok)
}

// radioRow 按已解析配置构建单个单选行；RadioGroup 复用同一路径，以便在
// 不重复应用选项的前提下，为每项注入由 RadioGroupLabelContent 生成的闭包。
func radioRow(selected *ui.Signal[int], value int, label string, cfg checkConfig, tok *MobileToken) ui.Element {
	return checkRow(tok, label, cfg.label, ui.RoleRadio,
		func() bool { return selected.Get() == value }, cfg.disabled, cfg.block, cfg.labelContent, func() ui.Element {
			return checkIcon(tok,
				func() (bool, bool) { return selected.Get() == value, false },
				func() bool { return cfg.disabled },
				cfg.icon,
			)
		}, func() {
			if cfg.onClick != nil {
				cfg.onClick()
			}
			if selected.Get() == value {
				return
			}
			selected.Set(value)
			if cfg.onChange != nil {
				cfg.onChange()
			}
		})
}

// RadioGroup 一组单选项（竖排默认，横排用 RadioGroupHorizontal）：
//
//	val := ui.NewSignal(0)
//	antmobile.RadioGroup(val, []string{"甲", "乙", "丙"})
//
// 各选项默认渲染为 ui.Text(items[i])；需要逐项不同的图标/Badge 等富标签时
// 传 RadioGroupLabelContent。
func RadioGroup(selected *ui.Signal[int], items []string, opts ...RadioOption) ui.Element {
	return radioGroup(selected, items, false, opts)
}

// RadioGroupHorizontal 横排单选组。
func RadioGroupHorizontal(selected *ui.Signal[int], items []string, opts ...RadioOption) ui.Element {
	return radioGroup(selected, items, true, opts)
}

func radioGroup(selected *ui.Signal[int], items []string, horizontal bool, opts []RadioOption) ui.Element {
	if selected == nil {
		panic("antmobile.RadioGroup: selected signal must not be nil")
	}
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	base := checkConfig{}
	for _, o := range opts {
		if o != nil {
			o(&base)
		}
	}
	gap := tok.Space(2) // 8px（组件基准）
	var makeEl func() ui.Element
	if horizontal {
		makeEl = func() ui.Element {
			row := ui.Row().Style(s.Gap(gap), s.AlignSelf(s.Start))
			if base.groupLabelContent != nil {
				// 逐项富标签可能是长文本：不换行时 flex 收缩会把较短项挤到
				// 接近零宽（Badge/文字被裁切），故仅在逐项富标签启用时让横排
				// 组占满父宽并换行；默认旧文本组保持原紧凑单行布局不变。
				row.Style(s.Width(s.Fill), s.Wrap(true))
			}
			return row
		}
	} else {
		// 根撑满父宽，RadioBlock(true) 的行才能通过 AlignSelf(Stretch) 真正
		// 撑满；未传 block 的行仍 AlignSelf(Start)，保持内容宽。
		makeEl = func() ui.Element { return ui.Column().Style(s.Gap(gap), s.AlignSelf(s.Stretch)) }
	}
	el := makeEl()
	el.Role(ui.RoleRadioGroup)
	el.Children(func() {
		for i, label := range items {
			idx, lbl := i, label
			cfg := base
			if base.groupLabelContent != nil {
				build := base.groupLabelContent
				cfg.labelContent = func() ui.Element { return build(idx, lbl) }
			}
			radioRow(selected, idx, lbl, cfg, tok)
		}
	})
	return el
}
