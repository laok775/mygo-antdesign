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

// RadioDisabled 禁用。
func RadioDisabled(b bool) RadioOption { return func(c *checkConfig) { c.disabled = b } }

// RadioOnChange 选中变化回调（切换后的选中项由信号持有）。
func RadioOnChange(fn func()) RadioOption { return func(c *checkConfig) { c.onChange = fn } }

// RadioOnClick 有效激活回调（对应 antd-mobile Radio 的 onClick；本地无事件
// 对象/参数）。在未禁用的点击或键盘 Enter/Space 激活中最先调用；即使本项已
// 选中也会调用，此时既有 OnChange 仍不触发。禁用时不调用；nil 不改变行为。
func RadioOnClick(fn func()) RadioOption { return func(c *checkConfig) { c.onClick = fn } }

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
	return checkRow(tok, label, cfg.label, ui.RoleRadio,
		func() bool { return selected.Get() == value }, cfg.disabled, cfg.block, func() ui.Element {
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
	gap := tok.Space(2) // 8px（组件基准）
	var makeEl func() ui.Element
	if horizontal {
		makeEl = func() ui.Element { return ui.Row().Style(s.Gap(gap), s.AlignSelf(s.Start)) }
	} else {
		// 根撑满父宽，RadioBlock(true) 的行才能通过 AlignSelf(Stretch) 真正
		// 撑满；未传 block 的行仍 AlignSelf(Start)，保持内容宽。
		makeEl = func() ui.Element { return ui.Column().Style(s.Gap(gap), s.AlignSelf(s.Stretch)) }
	}
	el := makeEl()
	el.Role(ui.RoleRadioGroup)
	el.Children(func() {
		for i, label := range items {
			Radio(selected, i, label, opts...)
		}
	})
	return el
}
