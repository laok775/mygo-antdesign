package antmobile

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Input / TextArea / SearchBar（antd-mobile v5.43.0 Input 换肤，
// docs/design/16 §6.5）。
//
// 视觉规格（input.less）：透明底、文字第 9 档（17px）行高 1.5、min-height
// 24px；占位 Light 色；清除按钮 Light 色（第 7 档图标）、左间距 8px、
// 按压变 Weak；禁用整体 40%。输入域外框由 List.Item 或调用方提供
// （antd-mobile 的 Input 常嵌在 List 行内，本组件只画输入域本体）。

// InputOption 定制输入框。
type InputOption func(*inputConfig)

type inputConfig struct {
	placeholder            string
	disabled               bool
	onChange               func()
	onSubmit               func()
	onEnter                func()
	clear                  bool
	onlyShowClearWhenFocus bool
	onClear                func()
	clearIcon              string
	password               bool
	readonly               bool
	autoFocus              bool
	onFocus                func()
	onBlur                 func()
	maxLen                 int
	label                  string
	keyboard               ui.KeyboardKind
	keyboardSet            bool
	returnKey              ui.ReturnKeyKind
	returnKeySet           bool
	capitalize             ui.CapitalizeKind
	capitalizeSet          bool
	autocorrect            bool
	autocorrectSet         bool
	autofill               ui.AutofillKind
	autofillSet            bool
	onPaste                func(text string) bool
}

// InputPlaceholder 占位文案。
func InputPlaceholder(text string) InputOption { return func(c *inputConfig) { c.placeholder = text } }

// InputDisabled 禁用。
func InputDisabled(b bool) InputOption { return func(c *inputConfig) { c.disabled = b } }

// InputOnChange 输入变化回调（每次输入边沿）。
func InputOnChange(fn func()) InputOption { return func(c *inputConfig) { c.onChange = fn } }

// InputOnFocus 输入框获得焦点回调（对应 antd-mobile Input 继承原生 onFocus）。
// 本地回调无事件对象、无参数；内部焦点/清除状态先更新，再调用此回调。只读通知，
// 不改输入/清除/焦点行为。
func InputOnFocus(fn func()) InputOption { return func(c *inputConfig) { c.onFocus = fn } }

// InputOnBlur 输入框失去焦点回调（对应 antd-mobile Input 继承原生 onBlur）。
// 本地回调无事件对象、无参数；在内部焦点状态清假后调用，不改清除/焦点行为。
func InputOnBlur(fn func()) InputOption { return func(c *inputConfig) { c.onBlur = fn } }

// InputOnSubmit 键盘确认（Enter）。
func InputOnSubmit(fn func()) InputOption { return func(c *inputConfig) { c.onSubmit = fn } }

// InputOnEnterPress 单行输入框按 Enter 键的观察回调（对应 antd-mobile Input
// onEnterPress；本地无事件对象/无 preventDefault）。字段聚焦时每次按下 Enter
// （含修饰键/连按）先调用本回调，再让 MyGo TextInput 的默认编辑/既有 InputOnSubmit
// 继续；不消费按键、不阻止提交、不改变值/OnChange/OnSubmit/清除/焦点/只读/禁用
// 或其它 Option。nil 不挂 OnKey；本地回调不能取消默认行为。
func InputOnEnterPress(fn func()) InputOption {
	return func(c *inputConfig) { c.onEnter = fn }
}

// InputAllowClear 显示清除按钮（默认有内容且聚焦时；可用
// InputOnlyShowClearWhenFocus(false) 改为未聚焦也显示）。
func InputAllowClear(b bool) InputOption { return func(c *inputConfig) { c.clear = b } }

// InputOnlyShowClearWhenFocus 清除按钮是否仅在输入框聚焦时显示（对应
// antd-mobile onlyShowClearWhenFocus，默认 true）。false 时只要允许清除、
// 值非空且非只读就显示；未聚焦时点击清除不会把焦点抢回输入框。
func InputOnlyShowClearWhenFocus(b bool) InputOption {
	return func(c *inputConfig) { c.onlyShowClearWhenFocus = b }
}

// InputOnClear 点击清除按钮清空值后的回调（antd-mobile onClear；在既有
// onChange 之后调用，此时 value 已为空）。
func InputOnClear(fn func()) InputOption {
	return func(c *inputConfig) { c.onClear = fn }
}

// InputClearIcon 自定义清除按钮图标（SVG源码常量；对应 antd-mobile
// clearIcon，但本地只收 SVG 字符串）。空串回落内置 IconCloseCircleFill；
// 图标仍继承清除按钮的 token 颜色与 FontSize(7) 尺寸。
func InputClearIcon(svg string) InputOption {
	return func(c *inputConfig) { c.clearIcon = svg }
}

// InputPassword 密码模式。
func InputPassword(b bool) InputOption { return func(c *inputConfig) { c.password = b } }

// InputReadOnly 只读。
func InputReadOnly(b bool) InputOption { return func(c *inputConfig) { c.readonly = b } }

// InputAutoFocus 初始布局时自动聚焦输入框（antd-mobile Input 继承原生
// autoFocus，默认 false）。通过 MyGo AutoFocus 于布局前请求焦点；未显示或
// 禁用时由 MyGo 跳过。不改其它输入、清除、只读或回调行为。
func InputAutoFocus(b bool) InputOption { return func(c *inputConfig) { c.autoFocus = b } }

// InputMaxLength 最大长度。
func InputMaxLength(n int) InputOption { return func(c *inputConfig) { c.maxLen = n } }

// InputAriaLabel 无障碍朗读名。
func InputAriaLabel(label string) InputOption { return func(c *inputConfig) { c.label = label } }

// InputKeyboard 软键盘布局（对应 antd-mobile Input 的 inputMode，映射到
// MyGo TextInputElement.Keyboard）。收 ui.KeyboardKind：KeyboardEmail/Number/
// Decimal/Phone/URL/Search/ASCII 等；KeyboardDefault 表示不指定布局（系统
// 默认）。上游 inputMode 的 text/none 没有同名常量，用 KeyboardDefault 表达
// 不强制键盘布局。未传不调用 Keyboard，保持 MyGo 默认；不改输入、焦点或外观。
func InputKeyboard(k ui.KeyboardKind) InputOption {
	return func(c *inputConfig) { c.keyboard, c.keyboardSet = k, true }
}

// InputReturnKey 软键盘回车键文案（对应 antd-mobile enterKeyHint，映射到
// MyGo TextInputElement.ReturnKey）。收 ui.ReturnKeyKind：ReturnDone/Go/Next/
// Search/Send；ReturnDefault 不指定文案。上游 enterKeyHint 的 'enter' 与
// 'previous' 在 MyGo 无对应常量，可用 ReturnDefault 回落。未传不调用
// ReturnKey，保持 MyGo 默认（ReturnDefault）。
func InputReturnKey(k ui.ReturnKeyKind) InputOption {
	return func(c *inputConfig) { c.returnKey, c.returnKeySet = k, true }
}

// InputCapitalize 键入时自动大写规则（对应 antd-mobile autoCapitalize，映射到
// MyGo TextInputElement.Capitalize）。收 ui.CapitalizeKind：CapitalizeNone/
// Words/Sentences/Characters/Default。未传不调用 Capitalize，保持 MyGo 默认
// （CapitalizeDefault，不覆盖系统行为）。
func InputCapitalize(k ui.CapitalizeKind) InputOption {
	return func(c *inputConfig) { c.capitalize, c.capitalizeSet = k, true }
}

// InputAutocorrect 是否开启软键盘自动纠错（对应 antd-mobile autoCorrect，
// 映射到 MyGo TextInputElement.Autocorrect(b)）：true 为 AutocorrectOn，
// false 为 AutocorrectOff。未传不调用 Autocorrect，保持 MyGo 默认
// （AutocorrectDefault，既不强制开启也不强制关闭）。
func InputAutocorrect(b bool) InputOption {
	return func(c *inputConfig) { c.autocorrect, c.autocorrectSet = b, true }
}

// InputAutofill 系统自动填充建议（antd-mobile autoComplete 的本地近似，映射到
// MyGo TextInputElement.Autofill）。收 ui.AutofillKind：AutofillUsername/
// Password/NewPassword/OneTimeCode/Email/Name/Phone/Address/PostalCode/
// CreditCard；AutofillNone 不给提示。上游 HTML autoComplete token 与 MyGo 的
// 自动填充枚举语义不完全相同，因此不按字符串透传；未传不调用 Autofill，
// 保持 MyGo 默认（无提示）。
func InputAutofill(k ui.AutofillKind) InputOption {
	return func(c *inputConfig) { c.autofill, c.autofillSet = k, true }
}

// InputOnPaste 在粘贴插入前观察/接管粘贴文本（对应 antd-mobile Input 的
// onPaste，映射到 MyGo TextInputElement.OnPaste）。text 为剪贴板文本（空剪贴板
// 传 ""）；返回 true 表示已接管：MyGo 不改文本、选区与撤销历史；返回 false
// 按正常粘贴插入。上游 onPaste 是事件回调、需 preventDefault 才阻止插入；
// 本地用 bool 返回值表达同一语义。fn 为 nil 时不挂 OnPaste。未传/传 nil 保持
// 默认行为（空剪贴板不启用 Paste 命令）；传入非 nil 后 MyGo 即使剪贴板为空也
// 允许 Edit › Paste 并调用 fn("")。
func InputOnPaste(fn func(text string) bool) InputOption {
	return func(c *inputConfig) { c.onPaste = fn }
}

// Input 受控单行输入框（值由信号绑定）：
//
//	text := ui.NewSignal("")
//	antmobile.Input(text, antmobile.InputPlaceholder("请输入"))
func Input(value *ui.Signal[string], opts ...InputOption) ui.Element {
	if value == nil {
		panic("antmobile.Input: value signal must not be nil")
	}
	cfg := inputConfig{onlyShowClearWhenFocus: true}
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
	formScope, hasFormScope := activeFormItemScope(c)
	font17 := tok.FontSize(9)

	row := ui.Row().Style(
		s.Width(s.Fill),
		s.AlignSelf(s.Stretch),
		s.MinHeight(dip24),
		s.Align(s.Center),
	)
	row.Children(func() {
		field := ui.TextInputBase(value)
		if cfg.autoFocus {
			field.AutoFocus()
		}
		field.Placeholder(cfg.placeholder)
		if cfg.password {
			field.Password(true)
		}
		if cfg.readonly {
			field.ReadOnly(true)
		}
		if cfg.maxLen > 0 {
			field.MaxLength(cfg.maxLen)
		}
		if cfg.keyboardSet {
			field.Keyboard(cfg.keyboard)
		}
		if cfg.returnKeySet {
			field.ReturnKey(cfg.returnKey)
		}
		if cfg.capitalizeSet {
			field.Capitalize(cfg.capitalize)
		}
		if cfg.autocorrectSet {
			field.Autocorrect(cfg.autocorrect)
		}
		if cfg.autofillSet {
			field.Autofill(cfg.autofill)
		}
		if cfg.onPaste != nil {
			field.OnPaste(cfg.onPaste)
		}
		if cfg.onChange != nil {
			field.OnChange(cfg.onChange)
		}
		if cfg.onSubmit != nil {
			field.OnSubmit(cfg.onSubmit)
		}
		if cfg.onEnter != nil {
			field.OnKey(func(k ui.KeyEvent) bool {
				if k.Key == ui.KeyEnter {
					cfg.onEnter()
				}
				return false
			})
		}
		field.Style(
			s.Padding(0),
			s.MinWidth(0),
			s.MinHeight(dip24),
			s.Height(font17*1.5),
			s.Background(s.Transparent),
			s.BorderWidth(0),
			s.Radius(0),
			s.FontSize(font17),
			s.TextColor(tok.Text),
			s.LineHeight(1.5),
			s.PlaceholderColor(tok.Light),
			s.Grow(1),
			s.Shrink(1),
		)
		if cfg.label != "" {
			field.Label(cfg.label)
		}
		if hasFormScope {
			if cfg.label == "" {
				// 用 LabelledBy 关联可见 label，而不是覆盖 Label：保留
				// Tester/placeholder 仍可定位于未显式命名的输入框。
				field.LabelledBy(formScope.labelElement)
			}
			if formScope.description != nil {
				field.Description(formScope.description)
			}
			if formScope.invalid != nil {
				field.Invalid(formScope.invalid)
			}
		}
		if cfg.disabled {
			field.Disabled(true).DimDisabled(false)
		}
		var focus *ui.Signal[bool]
		if cfg.clear {
			focus = ui.NewSignal(false)
		}
		if cfg.clear || cfg.onFocus != nil || cfg.onBlur != nil {
			field.OnFocus(func(in bool) {
				if focus != nil {
					focus.Set(in)
				}
				if in {
					if cfg.onFocus != nil {
						cfg.onFocus()
					}
				} else if cfg.onBlur != nil {
					cfg.onBlur()
				}
			})
		}
		if cfg.clear {
			row.Children(func() {
				ui.Dynamic(func() {
					if value.Get() == "" || cfg.readonly || (cfg.onlyShowClearWhenFocus && !focus.Get()) {
						return
					}
					clear := ui.Box().Style(
						s.Shrink(0),
						s.MarginStart(dip8),
						s.Padding(dip4),
						s.TextColor(tok.Light),
						s.Pressed(s.TextColor(tok.Weak)),
					).Role(ui.RoleButton).KeepFocus()
					// KeepFocus：按下清除按钮不抢走输入框焦点（antd 用
					// mousedown preventDefault）。否则按下瞬间 field.OnFocus(false)
					// 会让 Dynamic 把清除按钮从树上移除，释放时点击落空、值清不掉。
					clear.Label(loc().Clear)
					clear.Children(func() {
						icon := cfg.clearIcon
						if icon == "" {
							icon = IconCloseCircleFill
						}
						Icon(icon, IconSizeDIP(tok.FontSize(7)))
					})
					clear.OnClick(func() {
						wasFocused := focus.Peek()
						value.Set("")
						if cfg.onChange != nil {
							cfg.onChange()
						}
						if cfg.onClear != nil {
							cfg.onClear()
						}
						if wasFocused {
							field.Focus() // 原已聚焦：保持焦点；仅always-show时未聚焦点击不抢焦点
						}
					})
				})
			})
		}
	})
	if cfg.disabled {
		row.Style(s.Opacity(0.4))
	}
	return row
}

// TextAreaOption 定制多行输入。
type TextAreaOption func(*textAreaConfig)

type textAreaConfig struct {
	placeholder    string
	disabled       bool
	onChange       func()
	autoFocus      bool
	onFocus        func()
	onBlur         func()
	onEnter        func()
	rows           int
	autoSize       bool
	minRows        int
	maxRows        int
	readOnly       bool
	maxLen         int
	showCount      bool
	label          string
	keyboard       ui.KeyboardKind
	keyboardSet    bool
	returnKey      ui.ReturnKeyKind
	returnKeySet   bool
	capitalize     ui.CapitalizeKind
	capitalizeSet  bool
	autocorrect    bool
	autocorrectSet bool
	autofill       ui.AutofillKind
	autofillSet    bool
	onPaste        func(text string) bool
}

// TextAreaPlaceholder 占位文案。
func TextAreaPlaceholder(text string) TextAreaOption {
	return func(c *textAreaConfig) { c.placeholder = text }
}

// TextAreaDisabled 禁用。
func TextAreaDisabled(b bool) TextAreaOption { return func(c *textAreaConfig) { c.disabled = b } }

// TextAreaOnChange 输入变化回调。
func TextAreaOnChange(fn func()) TextAreaOption { return func(c *textAreaConfig) { c.onChange = fn } }

// TextAreaOnFocus 多行输入框获得焦点回调（对应 antd-mobile TextArea 继承原生
// onFocus）。本地回调无事件对象、无参数；只读通知，不改输入/计数/焦点行为。
func TextAreaOnFocus(fn func()) TextAreaOption { return func(c *textAreaConfig) { c.onFocus = fn } }

// TextAreaOnBlur 多行输入框失去焦点回调（对应 antd-mobile TextArea 继承原生
// onBlur）。本地回调无事件对象、无参数；只读通知，不改输入/计数/焦点行为。
func TextAreaOnBlur(fn func()) TextAreaOption { return func(c *textAreaConfig) { c.onBlur = fn } }

// TextAreaOnEnterPress 多行输入框按 Enter 键的观察回调（对应 antd-mobile
// TextArea onEnterPress；本地无事件对象/无 preventDefault）。字段聚焦时
// 每次按下 Enter（含修饰键连按）先调用本回调，再让 MyGo TextArea 的默认
// 换行/编辑逻辑继续；不消费按键、不阻止换行/提交、不改变信号/OnChange/
// 计数/焦点/只读/禁用或其它 Option。nil 不挂 OnKey；本地回调不能取消默认行为。
func TextAreaOnEnterPress(fn func()) TextAreaOption {
	return func(c *textAreaConfig) { c.onEnter = fn }
}

// TextAreaAutoFocus 初始布局时自动聚焦多行输入框（antd-mobile TextArea 继承
// 原生 autoFocus，默认 false）。通过 MyGo AutoFocus 于布局前请求焦点；未显示
// 或禁用时由 MyGo 跳过。不改其它输入、计数、只读或回调行为。
func TextAreaAutoFocus(b bool) TextAreaOption {
	return func(c *textAreaConfig) { c.autoFocus = b }
}

// TextAreaRows 固定行数（默认 2，与 antd-mobile TextArea rows 一致）：内容
// 超出时在输入区内部滚动，不把页面布局撑高。n <= 0 时回落默认 2 行；与
// TextAreaAutoSize 同时传入时由自动增高接管。
func TextAreaRows(n int) TextAreaOption { return func(c *textAreaConfig) { c.rows = n } }

// textAreaAutoMaxRows 是 TextAreaAutoSize 未指定上限时的内部安全上界；
// MyGo Lines 以 max<=0 表示关闭自动增高，只能用足够大的正数表达“不限行”。
const textAreaAutoMaxRows = 10000

// TextAreaAutoSize 开启随内容自动增高（antd-mobile TextArea autoSize），
// 高度限制在 minRows..maxRows 行之间；minRows <= 0 时取 TextAreaRows（默认
// 2），maxRows <= 0 时不限行高（受窗口/父布局高度约束），maxRows < minRows
// 时按 minRows 处理。达到上限后内容在输入区内部滚动。
func TextAreaAutoSize(minRows, maxRows int) TextAreaOption {
	return func(c *textAreaConfig) {
		c.autoSize = true
		c.minRows = minRows
		c.maxRows = maxRows
	}
}

// TextAreaReadOnly 只读（antd-mobile TextArea readOnly）：仍可聚焦、选择、
// 复制与滚动，但不能修改文本；不改变文字颜色/禁用淡化，也不影响 Disabled、
// 字数统计、回调或校验语义。b=false 明确恢复可编辑。
func TextAreaReadOnly(b bool) TextAreaOption {
	return func(c *textAreaConfig) { c.readOnly = b }
}

// TextAreaMaxLength 最大长度。
func TextAreaMaxLength(n int) TextAreaOption { return func(c *textAreaConfig) { c.maxLen = n } }

// TextAreaShowCount 右下角字数统计。
func TextAreaShowCount(b bool) TextAreaOption { return func(c *textAreaConfig) { c.showCount = b } }

// TextAreaAriaLabel 无障碍朗读名。
func TextAreaAriaLabel(label string) TextAreaOption {
	return func(c *textAreaConfig) { c.label = label }
}

// TextAreaKeyboard 软键盘布局（映射到 MyGo TextAreaElement.Keyboard，能力同
// InputKeyboard）。收 ui.KeyboardKind：KeyboardEmail/Number/Decimal/Phone/URL/
// Search/ASCII 等；KeyboardDefault 不指定布局。上游 TextAreaProps 未暴露
// inputMode，这里作为本地加法 Option 直接透传 MyGo 能力。未传不调用 Keyboard，
// 保持 MyGo 默认；不改输入、换行、焦点或外观。
func TextAreaKeyboard(k ui.KeyboardKind) TextAreaOption {
	return func(c *textAreaConfig) { c.keyboard, c.keyboardSet = k, true }
}

// TextAreaReturnKey 软键盘回车键文案（对应 antd-mobile TextArea enterKeyHint，
// 映射到 MyGo TextAreaElement.ReturnKey）。收 ui.ReturnKeyKind：ReturnDone/Go/
// Next/Search/Send；ReturnDefault 不指定文案。上游 'enter'/'previous' 在 MyGo
// 无对应常量，可用 ReturnDefault 回落。只改软键盘文案，Enter 仍按 MyGo 换行，
// 不改变 TextAreaOnEnterPress/OnSubmit 行为。未传保持 MyGo 默认（ReturnDefault）。
func TextAreaReturnKey(k ui.ReturnKeyKind) TextAreaOption {
	return func(c *textAreaConfig) { c.returnKey, c.returnKeySet = k, true }
}

// TextAreaCapitalize 键入时自动大写规则（映射到 MyGo TextAreaElement.Capitalize，
// 能力同 InputCapitalize）。收 ui.CapitalizeKind：CapitalizeNone/Words/Sentences/
// Characters/Default。上游 TextAreaProps 未暴露 autoCapitalize，这里作为本地加法
// Option 透传 MyGo 能力。未传不调用 Capitalize，保持 MyGo 默认。
func TextAreaCapitalize(k ui.CapitalizeKind) TextAreaOption {
	return func(c *textAreaConfig) { c.capitalize, c.capitalizeSet = k, true }
}

// TextAreaAutocorrect 是否开启软键盘自动纠错（映射到 MyGo
// TextAreaElement.Autocorrect(b)，能力同 InputAutocorrect）：true 为
// AutocorrectOn，false 为 AutocorrectOff。上游 TextAreaProps 未暴露 autoCorrect，
// 这里作为本地加法 Option 透传 MyGo 能力。未传不调用 Autocorrect，保持 MyGo
// 默认（AutocorrectDefault）。
func TextAreaAutocorrect(b bool) TextAreaOption {
	return func(c *textAreaConfig) { c.autocorrect, c.autocorrectSet = b, true }
}

// TextAreaAutofill 系统自动填充建议（antd-mobile TextArea autoComplete 的本地
// 近似，映射到 MyGo TextAreaElement.Autofill）。收 ui.AutofillKind：
// AutofillUsername/Password/NewPassword/OneTimeCode/Email/Name/Phone/Address/
// PostalCode/CreditCard；AutofillNone 不给提示。上游 HTML autoComplete token
// 与 MyGo 自动填充枚举语义不完全相同，因此不按字符串透传；未传保持 MyGo 默认。
func TextAreaAutofill(k ui.AutofillKind) TextAreaOption {
	return func(c *textAreaConfig) { c.autofill, c.autofillSet = k, true }
}

// TextAreaOnPaste 在粘贴插入前观察/接管粘贴文本（映射到 MyGo
// TextAreaElement.OnPaste，语义同 InputOnPaste）。text 为剪贴板文本（空剪贴板
// 传 ""）；返回 true 表示已接管（不改文本、选区与撤销历史），false 按正常粘贴
// 插入。上游 TextAreaProps 未暴露 onPaste，这里作为本地加法 Option 透传 MyGo
// 能力。fn 为 nil 时不挂 OnPaste；未传/传 nil 保持默认行为，传入非 nil 后
// MyGo 即使剪贴板为空也允许 Edit › Paste 并调用 fn("")。
func TextAreaOnPaste(fn func(text string) bool) TextAreaOption {
	return func(c *textAreaConfig) { c.onPaste = fn }
}

// TextArea 受控多行输入框：
//
//	text := ui.NewSignal("")
//	antmobile.TextArea(text, antmobile.TextAreaPlaceholder("请输入描述"))
func TextArea(value *ui.Signal[string], opts ...TextAreaOption) ui.Element {
	if value == nil {
		panic("antmobile.TextArea: value signal must not be nil")
	}
	cfg := textAreaConfig{rows: 2}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	if cfg.rows <= 0 {
		cfg.rows = 2
	}
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	formScope, hasFormScope := activeFormItemScope(c)
	font17 := tok.FontSize(9)

	root := ui.Column().Style(
		s.Width(s.Fill),
		s.AlignSelf(s.Stretch),
	)
	root.Children(func() {
		field := ui.TextAreaBase(value)
		if cfg.autoFocus {
			field.AutoFocus()
		}
		if cfg.onFocus != nil || cfg.onBlur != nil {
			field.OnFocus(func(in bool) {
				if in {
					if cfg.onFocus != nil {
						cfg.onFocus()
					}
				} else if cfg.onBlur != nil {
					cfg.onBlur()
				}
			})
		}
		field.Placeholder(cfg.placeholder)
		if cfg.autoSize {
			lo := cfg.minRows
			if lo <= 0 {
				lo = cfg.rows
			}
			if lo <= 0 {
				lo = 2
			}
			hi := cfg.maxRows
			if hi <= 0 {
				hi = textAreaAutoMaxRows
			}
			if hi < lo {
				hi = lo
			}
			field.Lines(lo, hi)
		} else if cfg.rows > 0 {
			// MyGo 的 Lines(min, max) 在 max<=0 时把上下界一并清空并回落为
			// “至少 3 段”的无界高度；固定行数必须同时给 min/max，才真正生效。
			field.Lines(cfg.rows, cfg.rows)
		}
		if cfg.readOnly {
			field.ReadOnly(true)
		}
		if cfg.maxLen > 0 {
			field.MaxLength(cfg.maxLen)
		}
		if cfg.keyboardSet {
			field.Keyboard(cfg.keyboard)
		}
		if cfg.returnKeySet {
			field.ReturnKey(cfg.returnKey)
		}
		if cfg.capitalizeSet {
			field.Capitalize(cfg.capitalize)
		}
		if cfg.autocorrectSet {
			field.Autocorrect(cfg.autocorrect)
		}
		if cfg.autofillSet {
			field.Autofill(cfg.autofill)
		}
		if cfg.onPaste != nil {
			field.OnPaste(cfg.onPaste)
		}
		if cfg.onChange != nil {
			field.OnChange(cfg.onChange)
		}
		if cfg.onEnter != nil {
			field.OnKey(func(k ui.KeyEvent) bool {
				if k.Key == ui.KeyEnter {
					cfg.onEnter()
				}
				return false
			})
		}
		field.Style(
			s.Padding(0),
			s.MinWidth(0),
			s.MinHeight(font17*1.5),
			s.Background(s.Transparent),
			s.BorderWidth(0),
			s.Radius(0),
			s.FontSize(font17),
			s.TextColor(tok.Text),
			s.LineHeight(1.5),
			s.PlaceholderColor(tok.Light),
			s.Width(s.Fill),
			s.AlignSelf(s.Stretch),
		)
		if cfg.label != "" {
			field.Label(cfg.label)
		}
		if hasFormScope {
			if cfg.label == "" {
				field.LabelledBy(formScope.labelElement)
			}
			if formScope.description != nil {
				field.Description(formScope.description)
			}
			if formScope.invalid != nil {
				field.Invalid(formScope.invalid)
			}
		}
		if cfg.disabled {
			field.Disabled(true).DimDisabled(false)
			field.Style(s.TextColor(tok.Weak))
		}
		if cfg.showCount {
			ui.Dynamic(func() {
				n := len([]rune(value.Get()))
				text := ui.Textf("%d", n)
				if cfg.maxLen > 0 {
					text = ui.Textf("%d/%d", n, cfg.maxLen)
				}
				text.Style(
					s.TextColor(tok.Weak),
					s.FontSize(font17),
					s.PaddingTop(dip8),
					s.TextAlign(s.End),
					s.AlignSelf(s.Stretch),
				)
			})
		}
	})
	return root
}

// SearchBarOption 定制搜索栏。
type SearchBarOption func(*searchBarConfig)

type searchBarConfig struct {
	placeholder      string
	onChange         func()
	onSubmit         func()
	onSearch         func(string)
	onCancel         func()
	onClear          func()
	onFocus          func()
	onBlur           func()
	autoFocus        bool
	showCancel       bool
	showCancelWhen   func(focus bool, value string) bool
	clearable        bool
	showClearOnFocus bool
	searchIcon       string
	showSearchIcon   bool
	clearOnCancel    bool
	cancelText       string
	maxLen           int
	returnKey        ui.ReturnKeyKind
}

// SearchBarPlaceholder 占位文案。
func SearchBarPlaceholder(text string) SearchBarOption {
	return func(c *searchBarConfig) { c.placeholder = text }
}

// SearchBarMaxLength 输入最大长度（antd-mobile SearchBar maxLength，透传 Input）；
// n>0 时限制键入/粘贴的字符数，<=0 不限制。只影响编辑上限，不改已有外部值、
// 清除/取消/OnChange/OnSubmit/图标/焦点或静态视觉。
func SearchBarMaxLength(n int) SearchBarOption {
	return func(c *searchBarConfig) { c.maxLen = n }
}

// SearchBarReturnKey 覆盖搜索框软键盘回车键文案（默认 ui.ReturnSearch）。
// antd-mobile SearchBar 未暴露 enterKeyHint 等输入法 props，但内部固定给
// Input 传 enterKeyHint: 'search'；本地据此默认设置 MyGo
// TextInputElement.ReturnKey(ui.ReturnSearch)，本选项只提供显式覆盖（如
// ReturnSend/ReturnDone；ReturnDefault 还原 MyGo 默认）。只改软键盘 Traits，
// 不改搜索图标/占位/清除取消按钮/布局、OnSearch 提交或失焦、OnFocus/OnBlur。
func SearchBarReturnKey(k ui.ReturnKeyKind) SearchBarOption {
	return func(c *searchBarConfig) { c.returnKey = k }
}

// SearchBarOnChange 输入变化回调。
func SearchBarOnChange(fn func()) SearchBarOption {
	return func(c *searchBarConfig) { c.onChange = fn }
}

// SearchBarOnFocus 输入框获得焦点回调（对应 antd-mobile SearchBar 继承 Input 的
// onFocus；本地回调无事件对象、无参数）。在内部焦点状态置真后调用；清除/取消
// 按钮的 KeepFocus 继续避免额外失焦。
func SearchBarOnFocus(fn func()) SearchBarOption {
	return func(c *searchBarConfig) { c.onFocus = fn }
}

// SearchBarOnBlur 输入框失焦回调（对应 antd-mobile SearchBar 继承 Input 的
// onBlur；本地回调无事件对象、无参数）。在 field 失焦事件时调用；既有焦点视觉
// 仍延迟1ms隐藏以保留清除/取消按钮点击，不改该时序。
func SearchBarOnBlur(fn func()) SearchBarOption {
	return func(c *searchBarConfig) { c.onBlur = fn }
}

// SearchBarAutoFocus 显示时自动聚焦输入框（对应 antd-mobile SearchBar 继承
// Input 的 autoFocus，默认 false）。通过 MyGo AutoFocus 于布局前请求焦点，
// 沿用既有 FocusBind/focus 状态、取消按钮显隐与 OnFocus 回调。
func SearchBarAutoFocus(b bool) SearchBarOption {
	return func(c *searchBarConfig) { c.autoFocus = b }
}

// SearchBarOnClear 点击清除按钮清空查询后的回调（antd-mobile SearchBar 透传
// Input onClear；在既有 OnChange 之后触发，此时 query 已为空）。只有清除按钮
// 的点击路径触发；取消按钮的 clearOnCancel 清空不触发（上游 Input ref.clear
// 只重设为空串，不调用 onClear）。
func SearchBarOnClear(fn func()) SearchBarOption {
	return func(c *searchBarConfig) { c.onClear = fn }
}

// SearchBarOnSubmit 无参提交回调（Enter；本地旧入口，不使输入框失焦）。
// 与 SearchBarOnSearch 同槽，后传者生效。
func SearchBarOnSubmit(fn func()) SearchBarOption {
	return func(c *searchBarConfig) { c.onSubmit, c.onSearch = fn, nil }
}

// SearchBarOnSearch 搜索提交回调（对应 antd-mobile SearchBar onSearch(val)）。
// 仅在用户按 Enter 提交时（输入法组合中的 Enter 由 MyGo 拦下，不提交）：先通过
// 既有 FocusBind 让输入框真实失焦并触发 OnBlur，再以提交时的 query 值调用；
// 不清空或改写 query。与 SearchBarOnSubmit 同槽，后传者生效；后传 nil 关闭
// 提交回调。只读回调，不改变静态视觉或其它交互。
func SearchBarOnSearch(fn func(value string)) SearchBarOption {
	return func(c *searchBarConfig) { c.onSubmit, c.onSearch = nil, fn }
}

// SearchBarOnCancel 取消按钮回调（点击后先失焦并按 clearOnCancel 清空，随后调用）。
func SearchBarOnCancel(fn func()) SearchBarOption {
	return func(c *searchBarConfig) { c.onCancel = fn }
}

// SearchBarShowCancel 显示取消按钮（本地原 bool 入口；聚焦时显示）。
// 与 SearchBarShowCancelWhen 同槽，后传者生效。
func SearchBarShowCancel(b bool) SearchBarOption {
	return func(c *searchBarConfig) { c.showCancel, c.showCancelWhen = b, nil }
}

// SearchBarShowCancelWhen 按当前焦点与 query 决定是否显示取消按钮（对应
// antd-mobile showCancelButton 的函数重载 (focus, value) => boolean）。返回
// true 即显示（即使未聚焦也可显示），false 不显示。与 SearchBarShowCancel
// 同槽，后传者生效；后传 nil 关闭显示并回到默认隐藏。只决定按钮显隐，不改
// 取消按钮样式、文案、点击后的清空/失焦/回调或其它选项。
func SearchBarShowCancelWhen(fn func(focus bool, value string) bool) SearchBarOption {
	return func(c *searchBarConfig) { c.showCancel, c.showCancelWhen = false, fn }
}

// SearchBarCancelText 自定义取消按钮文案（antd-mobile cancelText）。空串回落
// 当前 Locale 的 CancelSearch；只改按钮文字，不改样式、清空/失焦/回调时机。
func SearchBarCancelText(text string) SearchBarOption {
	return func(c *searchBarConfig) { c.cancelText = text }
}

// SearchBarClearOnCancel 点击取消时是否清空查询（antd-mobile clearOnCancel，
// 默认 true）。false 时保留 query、不触发清空引发的 OnChange，仍失焦并调用
// SearchBarOnCancel；清除按钮与其它路径不变。
func SearchBarClearOnCancel(b bool) SearchBarOption {
	return func(c *searchBarConfig) { c.clearOnCancel = b }
}

// SearchBarClearable 显示清除按钮（默认开，与 antd-mobile SearchBar 的
// clearable 默认值一致）。
func SearchBarClearable(b bool) SearchBarOption {
	return func(c *searchBarConfig) { c.clearable = b }
}

// SearchBarOnlyShowClearWhenFocus 仅在聚焦时显示清除按钮（antd-mobile
// SearchBar 默认 false：有内容即显示；底层 Input 的默认才是 true）。
func SearchBarOnlyShowClearWhenFocus(b bool) SearchBarOption {
	return func(c *searchBarConfig) { c.showClearOnFocus = b }
}

// SearchBarSearchIcon 自定义搜索图标（SVG 源码常量；对应 antd-mobile searchIcon，
// 但本地只收 SVG 字符串）。空串或解析失败回落内置 IconSearchOutline；仍用
// 既有 Light 色与 FontSize(8) 尺寸、放在输入框左侧，不改清除/取消/输入行为。
func SearchBarSearchIcon(svg string) SearchBarOption {
	return func(c *searchBarConfig) { c.searchIcon = svg }
}

// SearchBarShowSearchIcon 是否显示左侧搜索图标（默认 true；对应 antd-mobile
// searchIcon 为空时不渲染并加 input-without-icon 的布局分支）。false 时不渲染
// 搜索图标，输入框左内边距由 4 改为 8（与上游 without-icon 一致），其它布局、
// 输入、清除/取消与回调不变；不影响 SearchBarSearchIcon 的 SVG 设置。
func SearchBarShowSearchIcon(b bool) SearchBarOption {
	return func(c *searchBarConfig) { c.showSearchIcon = b }
}

// loc 返回当前文案（Locale 的短名）。
func loc() *Locale { return installedLocale() }

// SearchBar 搜索栏（灰底圆角输入域 + 搜索图标 + 聚焦时显示取消按钮）。
//
//	query := ui.NewSignal("")
//	antmobile.SearchBar(query, antmobile.SearchBarPlaceholder("搜索"))
func SearchBar(query *ui.Signal[string], opts ...SearchBarOption) ui.Element {
	if query == nil {
		panic("antmobile.SearchBar: query signal must not be nil")
	}
	cfg := searchBarConfig{clearable: true, clearOnCancel: true, showSearchIcon: true, returnKey: ui.ReturnSearch}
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
	formScope, hasFormScope := activeFormItemScope(c)
	focus := ui.NewSignal(false)

	root := ui.Row().Style(
		s.Width(s.Fill),
		s.Height(dip32),
		s.AlignSelf(s.Stretch),
		s.Align(s.Center),
		s.Justify(s.Center),
	)
	root.Children(func() {
		box := ui.Row().Style(
			s.Grow(1),
			s.Shrink(1),
			s.Height(dip32),
			s.Align(s.Center),
			s.PaddingLeft(dip8),
			s.Radius(dip6),
			s.BorderWidth(1),
			s.Background(func() s.Color {
				if focus.Get() {
					return tok.Background
				}
				return tok.FillContent
			}),
			s.BorderColor(func() s.Color {
				if focus.Get() {
					return tok.Primary
				}
				return s.Transparent
			}),
		)
		box.Children(func() {
			if cfg.showSearchIcon {
				searchIcon := cfg.searchIcon
				if _, ok := parseSVG(searchIcon); !ok {
					searchIcon = IconSearchOutline
				}
				Icon(searchIcon, IconColor(tok.Light), IconSizeDIP(tok.FontSize(8)))
			}
			field := ui.TextInputBase(query)
			// 让内部 focus 信号与实际 field 焦点双向绑定：取消按钮的
			// focus.Set(false) 因而真正失焦并触发 OnFocus(false)/OnBlur。
			field.FocusBind(focus, true)
			if cfg.autoFocus {
				field.AutoFocus()
			}
			// antd-mobile SearchBar 内部固定 enterKeyHint: 'search'
			//（search-bar.js:105）；本地默认透传为 MyGo ReturnSearch，
			// 可用 SearchBarReturnKey 显式覆盖。
			field.ReturnKey(cfg.returnKey)
			field.Placeholder(loc().Search)
			if cfg.placeholder != "" {
				field.Placeholder(cfg.placeholder)
			}
			if cfg.maxLen > 0 {
				field.MaxLength(cfg.maxLen)
			}
			if hasFormScope {
				field.LabelledBy(formScope.labelElement)
				if formScope.description != nil {
					field.Description(formScope.description)
				}
				if formScope.invalid != nil {
					field.Invalid(formScope.invalid)
				}
			}
			if cfg.onChange != nil {
				field.OnChange(cfg.onChange)
			}
			var searchAfterBlur bool
			var searchValue string
			field.OnSubmit(func() {
				if cfg.onSearch != nil {
					// focus.Set 的失焦回调稍后派发：先记下提交值，等真实
					// OnFocus(false) 先调用 OnBlur 后再回调 onSearch。
					searchValue = query.Peek()
					searchAfterBlur = true
					focus.Set(false)
				} else if cfg.onSubmit != nil {
					cfg.onSubmit()
				}
			})
			var focusOff func()
			field.OnFocus(func(in bool) {
				if in {
					if focusOff != nil {
						focusOff()
						focusOff = nil
					}
					focus.Set(true)
					if cfg.onFocus != nil {
						cfg.onFocus()
					}
					return
				}
				if cfg.onBlur != nil {
					cfg.onBlur()
				}
				if searchAfterBlur {
					searchAfterBlur = false
					cfg.onSearch(searchValue)
				}
				// 延迟隐藏取消 / 清除按钮，避免按下按钮时输入框先失焦
				// 把按钮从树上移除而吞掉点击（antd 用 mousedown 阻止
				// 默认行为达到同样效果）。
				focusOff = c.After(time.Millisecond, func() {
					focusOff = nil
					focus.Set(false)
				})
			})
			fieldLeftPad := dip4
			if !cfg.showSearchIcon {
				fieldLeftPad = dip8
			}
			field.Style(
				s.Grow(1), s.Shrink(1),
				s.Height(dip30),
				s.Padding(dip4, dip8, dip4, fieldLeftPad),
				s.MinHeight(dip30),
				s.MinWidth(0),
				s.Background(s.Transparent),
				s.BorderWidth(0),
				s.Radius(0),
				s.FontSize(tok.FontSize(7)),
				s.TextColor(tok.Text),
				s.LineHeight(19.0/15.0),
				s.PlaceholderColor(func() s.Color {
					if focus.Get() {
						return tok.Light
					}
					return tok.Weak
				}),
			)
			ui.Dynamic(func() {
				// antd-mobile SearchBar 默认 clearable=true、onlyShowClearWhenFocus=false：
				// 有内容即显示清除按钮；只有显式开启聚焦限制时才随焦点显隐。
				if !cfg.clearable || query.Get() == "" || (cfg.showClearOnFocus && !focus.Get()) {
					return
				}
				clear := ui.Box().Style(
					s.Shrink(0), s.Padding(dip4),
					s.TextColor(tok.Light),
					s.Pressed(s.TextColor(tok.Weak)),
				).Role(ui.RoleButton).KeepFocus()
				clear.Label(loc().Clear)
				clear.Children(func() {
					Icon(IconCloseCircleFill, IconSizeDIP(tok.FontSize(7)))
				})
				// 按下时记住输入框是否聚焦：已聚焦则清除后回焦（antd 用
				// mousedown preventDefault 保持焦点），未聚焦时清除不抢焦点。
				wasFocused := false
				clear.OnPointer(func(ev ui.PointerEvent) {
					if ev.Kind == ui.PointerPress {
						wasFocused = focus.Peek()
					}
				})
				clear.OnClick(func() {
					query.Set("")
					if cfg.onChange != nil {
						cfg.onChange()
					}
					if cfg.onClear != nil {
						cfg.onClear()
					}
					if wasFocused {
						field.Focus()
					}
				})
			})
		})
		ui.Dynamic(func() {
			showCancel := cfg.showCancel && focus.Get()
			if cfg.showCancelWhen != nil {
				showCancel = cfg.showCancelWhen(focus.Get(), query.Get())
			}
			if !showCancel {
				return
			}
			suffix := ui.Row().Style(s.Shrink(0), s.MarginStart(dip4), s.Align(s.Center))
			suffix.Children(func() {
				cancel := ui.ButtonBase().Style(
					s.Padding(dip3, dip12),
					s.Shrink(0),
					s.Background(s.Transparent),
					s.Pressed(s.Background(overlayBlack(0.08))),
				).KeepFocus()
				// KeepFocus：按下取消按钮时不让输入框失焦，否则 focusOff 计时器
				// 在按下与释放之间把取消按钮卸载，点击回调不会触发。
				cancel.Children(func() {
					cancelText := cfg.cancelText
					if cancelText == "" {
						cancelText = loc().CancelSearch
					}
					ui.Text(cancelText).Style(
						s.TextColor(tok.Text),
						s.FontSize(tok.FontSize9),
						s.LineHeight(1.4),
						s.SingleLine(true),
					)
				})
				cancel.OnClick(func() {
					if cfg.clearOnCancel {
						cleared := query.Peek() != ""
						query.Set("")
						if cleared && cfg.onChange != nil {
							cfg.onChange()
						}
					}
					focus.Set(false)
					if cfg.onCancel != nil {
						cfg.onCancel()
					}
				})
			})
		})
	})
	return root
}
