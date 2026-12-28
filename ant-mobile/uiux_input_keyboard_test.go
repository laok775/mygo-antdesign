package antmobile

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
)

// MyGo 的 ui 包把 AutocorrectKind 放在 TextInputState().Traits 上，但没有
// re-export AutocorrectDefault/On/Off 常量；数值以
// internal/platform/surface.go 为准：Default=0、On=1、Off=2。
const (
	traitAutocorrectDefault = 0
	traitAutocorrectOn      = 1
	traitAutocorrectOff     = 2
)

func newMobileInputTester(t *testing.T, opts ...InputOption) (*ui.Tester, *ui.Signal[string]) {
	t.Helper()
	value := ui.NewSignal("")
	tt := ui.NewTester(func() {
		Apply(Light())
		all := make([]InputOption, 0, len(opts)+1)
		all = append(all, InputPlaceholder("输入"))
		all = append(all, opts...)
		Input(value, all...)
	}, 390, 80)
	t.Cleanup(tt.Close)
	tt.Frame()
	return tt, value
}

func newMobileTextAreaTester(t *testing.T, opts ...TextAreaOption) (*ui.Tester, *ui.Signal[string]) {
	t.Helper()
	value := ui.NewSignal("")
	tt := ui.NewTester(func() {
		Apply(Light())
		all := make([]TextAreaOption, 0, len(opts)+1)
		all = append(all, TextAreaPlaceholder("多行"))
		all = append(all, opts...)
		TextArea(value, all...)
	}, 390, 100)
	t.Cleanup(tt.Close)
	tt.Frame()
	return tt, value
}

func newMobileSearchBarTester(t *testing.T, opts ...SearchBarOption) (*ui.Tester, *ui.Signal[string]) {
	t.Helper()
	query := ui.NewSignal("")
	tt := ui.NewTester(func() {
		Apply(Light())
		all := make([]SearchBarOption, 0, len(opts)+1)
		all = append(all, SearchBarPlaceholder("搜"))
		all = append(all, opts...)
		SearchBar(query, all...)
	}, 390, 80)
	t.Cleanup(tt.Close)
	tt.Frame()
	return tt, query
}

func focusMobileField(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	if err := tt.Focus(name); err != nil {
		t.Fatalf("聚焦 %q 失败: %v", name, err)
	}
	tt.Frame()
	if !tt.Focused(name) || !tt.TextInputState().Active {
		t.Fatalf("聚焦 %q 后 focused=%v active=%v", name, tt.Focused(name), tt.TextInputState().Active)
	}
}

func mobileInputTraitOptions() []InputOption {
	return []InputOption{
		InputKeyboard(ui.KeyboardDecimal),
		InputReturnKey(ui.ReturnSend),
		InputCapitalize(ui.CapitalizeSentences),
		InputAutocorrect(false),
		InputAutofill(ui.AutofillOneTimeCode),
	}
}

func mobileTextAreaTraitOptions() []TextAreaOption {
	return []TextAreaOption{
		TextAreaKeyboard(ui.KeyboardEmail),
		TextAreaReturnKey(ui.ReturnNext),
		TextAreaCapitalize(ui.CapitalizeWords),
		TextAreaAutocorrect(true),
		TextAreaAutofill(ui.AutofillAddress),
	}
}

func TestUIUXMobileInputKeyboardTraits(t *testing.T) {
	const label = "输入"

	t.Run("default keeps MyGo traits", func(t *testing.T) {
		tt, _ := newMobileInputTester(t)
		if tt.Focused(label) || tt.TextInputState().Active {
			t.Fatal("默认 Input 不应自动聚焦")
		}
		focusMobileField(t, tt, label)
		tr := tt.TextInputState().Traits
		if tr.Keyboard != ui.KeyboardDefault ||
			tr.ReturnKey != ui.ReturnDefault ||
			tr.Capitalize != ui.CapitalizeDefault ||
			tr.Autocorrect != traitAutocorrectDefault ||
			tr.Autofill != ui.AutofillNone ||
			tr.Secure || tr.Multiline {
			t.Fatalf("未传 traits Option 时应保持 MyGo 默认 Traits: %+v", tr)
		}
	})

	t.Run("each keyboard kind", func(t *testing.T) {
		for _, k := range []ui.KeyboardKind{
			ui.KeyboardDefault, ui.KeyboardEmail, ui.KeyboardNumber, ui.KeyboardDecimal,
			ui.KeyboardPhone, ui.KeyboardURL, ui.KeyboardSearch, ui.KeyboardASCII,
		} {
			t.Run(fmt.Sprintf("kind-%d", k), func(t *testing.T) {
				tt, _ := newMobileInputTester(t, InputKeyboard(k))
				focusMobileField(t, tt, label)
				if got := tt.TextInputState().Traits.Keyboard; got != k {
					t.Fatalf("InputKeyboard(%d) 后 Traits.Keyboard=%d", k, got)
				}
			})
		}
	})

	t.Run("each return key", func(t *testing.T) {
		for _, k := range []ui.ReturnKeyKind{
			ui.ReturnDefault, ui.ReturnDone, ui.ReturnGo, ui.ReturnNext, ui.ReturnSearch, ui.ReturnSend,
		} {
			t.Run(fmt.Sprintf("kind-%d", k), func(t *testing.T) {
				tt, _ := newMobileInputTester(t, InputReturnKey(k))
				focusMobileField(t, tt, label)
				if got := tt.TextInputState().Traits.ReturnKey; got != k {
					t.Fatalf("InputReturnKey(%d) 后 Traits.ReturnKey=%d", k, got)
				}
			})
		}
	})

	t.Run("each capitalize kind", func(t *testing.T) {
		for _, k := range []ui.CapitalizeKind{
			ui.CapitalizeDefault, ui.CapitalizeNone, ui.CapitalizeWords,
			ui.CapitalizeSentences, ui.CapitalizeCharacters,
		} {
			t.Run(fmt.Sprintf("kind-%d", k), func(t *testing.T) {
				tt, _ := newMobileInputTester(t, InputCapitalize(k))
				focusMobileField(t, tt, label)
				if got := tt.TextInputState().Traits.Capitalize; got != k {
					t.Fatalf("InputCapitalize(%d) 后 Traits.Capitalize=%d", k, got)
				}
			})
		}
	})

	t.Run("autocorrect on and off", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			on   bool
			want int
		}{
			{"on", true, traitAutocorrectOn},
			{"off", false, traitAutocorrectOff},
		} {
			t.Run(tc.name, func(t *testing.T) {
				tt, _ := newMobileInputTester(t, InputAutocorrect(tc.on))
				focusMobileField(t, tt, label)
				if got := tt.TextInputState().Traits.Autocorrect; int(got) != tc.want {
					t.Fatalf("InputAutocorrect(%v) 后 Traits.Autocorrect=%v, want %d", tc.on, got, tc.want)
				}
			})
		}
	})

	t.Run("each autofill kind", func(t *testing.T) {
		for _, k := range []ui.AutofillKind{
			ui.AutofillNone, ui.AutofillUsername, ui.AutofillPassword, ui.AutofillNewPassword,
			ui.AutofillOneTimeCode, ui.AutofillEmail, ui.AutofillName, ui.AutofillPhone,
			ui.AutofillAddress, ui.AutofillPostalCode, ui.AutofillCreditCard,
		} {
			t.Run(fmt.Sprintf("kind-%d", k), func(t *testing.T) {
				tt, _ := newMobileInputTester(t, InputAutofill(k))
				focusMobileField(t, tt, label)
				if got := tt.TextInputState().Traits.Autofill; got != k {
					t.Fatalf("InputAutofill(%d) 后 Traits.Autofill=%d", k, got)
				}
			})
		}
	})

	t.Run("all options together keep editing and Enter behavior", func(t *testing.T) {
		value := ui.NewSignal("")
		submits, enters := 0, 0
		tt := ui.NewTester(func() {
			Apply(Light())
			Input(value, InputPlaceholder(label),
				InputKeyboard(ui.KeyboardDecimal),
				InputReturnKey(ui.ReturnSend),
				InputCapitalize(ui.CapitalizeSentences),
				InputAutocorrect(false),
				InputAutofill(ui.AutofillOneTimeCode),
				InputOnEnterPress(func() { enters++ }),
				InputOnSubmit(func() { submits++ }))
		}, 390, 80)
		t.Cleanup(tt.Close)
		tt.Frame()
		focusMobileField(t, tt, label)
		tr := tt.TextInputState().Traits
		if tr.Keyboard != ui.KeyboardDecimal || tr.ReturnKey != ui.ReturnSend ||
			tr.Capitalize != ui.CapitalizeSentences || tr.Autocorrect != traitAutocorrectOff ||
			tr.Autofill != ui.AutofillOneTimeCode || tr.Secure || tr.Multiline {
			t.Fatalf("同时传全部 traits Option 后 Traits=%+v", tr)
		}
		tt.Type("ab")
		tt.Key(0, ui.KeyLeft)
		tt.Type("X")
		if got := value.Peek(); got != "aXb" {
			t.Fatalf("设置 traits 后左方向键/键入异常: value=%q, want aXb", got)
		}
		tt.Key(0, ui.KeyEnter)
		if enters != 1 || submits != 1 || value.Peek() != "aXb" || !tt.Focused(label) {
			t.Fatalf("设置 traits 后 Enter 旧路径异常: enters=%d submits=%d value=%q focused=%v",
				enters, submits, value.Peek(), tt.Focused(label))
		}
	})

	t.Run("options leave pixels and focus unchanged", func(t *testing.T) {
		plain, _ := newMobileInputTester(t)
		withOpts, _ := newMobileInputTester(t, mobileInputTraitOptions()...)
		if !bytes.Equal(plain.Image().Pix, withOpts.Image().Pix) {
			t.Fatal("traits Option 不应改变 Input 初始外观")
		}
		if plain.Focused(label) || withOpts.Focused(label) {
			t.Fatal("traits Option 不应改变 Input 自动聚焦行为")
		}
		focusMobileField(t, plain, label)
		focusMobileField(t, withOpts, label)
		if !bytes.Equal(plain.Image().Pix, withOpts.Image().Pix) {
			t.Fatal("traits Option 不应改变聚焦后的 Input 外观")
		}
	})

	t.Run("InputPassword keeps secure trait", func(t *testing.T) {
		tt, _ := newMobileInputTester(t, InputPassword(true))
		focusMobileField(t, tt, label)
		st := tt.TextInputState()
		if st.Text != "" {
			t.Fatalf("密码框应向输入法隐藏文本，got %q", st.Text)
		}
		tr := st.Traits
		if !tr.Secure || tr.Multiline ||
			tr.Keyboard != ui.KeyboardDefault || tr.ReturnKey != ui.ReturnDefault ||
			tr.Capitalize != ui.CapitalizeDefault || tr.Autocorrect != traitAutocorrectDefault ||
			tr.Autofill != ui.AutofillNone {
			t.Fatalf("InputPassword 默认 Traits 不应被改变: %+v", tr)
		}
	})

	t.Run("InputPassword plus keyboard options keeps secure trait", func(t *testing.T) {
		tt, _ := newMobileInputTester(t, InputPassword(true),
			InputKeyboard(ui.KeyboardNumber), InputReturnKey(ui.ReturnNext),
			InputCapitalize(ui.CapitalizeNone), InputAutocorrect(false),
			InputAutofill(ui.AutofillPassword))
		focusMobileField(t, tt, label)
		st := tt.TextInputState()
		if st.Text != "" {
			t.Fatalf("密码框应向输入法隐藏文本，got %q", st.Text)
		}
		tr := st.Traits
		if !tr.Secure || tr.Keyboard != ui.KeyboardNumber || tr.ReturnKey != ui.ReturnNext ||
			tr.Capitalize != ui.CapitalizeNone || tr.Autocorrect != traitAutocorrectOff ||
			tr.Autofill != ui.AutofillPassword || tr.Multiline {
			t.Fatalf("InputPassword 与键盘 traits 组合后的 Traits=%+v", tr)
		}
	})
}

func TestUIUXMobileTextAreaKeyboardTraits(t *testing.T) {
	const label = "多行"

	t.Run("default keeps MyGo traits", func(t *testing.T) {
		tt, _ := newMobileTextAreaTester(t)
		if tt.Focused(label) || tt.TextInputState().Active {
			t.Fatal("默认 TextArea 不应自动聚焦")
		}
		focusMobileField(t, tt, label)
		tr := tt.TextInputState().Traits
		if tr.Keyboard != ui.KeyboardDefault ||
			tr.ReturnKey != ui.ReturnDefault ||
			tr.Capitalize != ui.CapitalizeDefault ||
			tr.Autocorrect != traitAutocorrectDefault ||
			tr.Autofill != ui.AutofillNone ||
			tr.Secure || !tr.Multiline {
			t.Fatalf("未传 traits Option 时应保持 MyGo 默认 Traits: %+v", tr)
		}
	})

	t.Run("each keyboard kind", func(t *testing.T) {
		for _, k := range []ui.KeyboardKind{
			ui.KeyboardDefault, ui.KeyboardEmail, ui.KeyboardNumber, ui.KeyboardDecimal,
			ui.KeyboardPhone, ui.KeyboardURL, ui.KeyboardSearch, ui.KeyboardASCII,
		} {
			t.Run(fmt.Sprintf("kind-%d", k), func(t *testing.T) {
				tt, _ := newMobileTextAreaTester(t, TextAreaKeyboard(k))
				focusMobileField(t, tt, label)
				tr := tt.TextInputState().Traits
				if tr.Keyboard != k || !tr.Multiline || tr.Secure {
					t.Fatalf("TextAreaKeyboard(%d) 后 Traits=%+v", k, tr)
				}
			})
		}
	})

	t.Run("each return key", func(t *testing.T) {
		for _, k := range []ui.ReturnKeyKind{
			ui.ReturnDefault, ui.ReturnDone, ui.ReturnGo, ui.ReturnNext, ui.ReturnSearch, ui.ReturnSend,
		} {
			t.Run(fmt.Sprintf("kind-%d", k), func(t *testing.T) {
				tt, _ := newMobileTextAreaTester(t, TextAreaReturnKey(k))
				focusMobileField(t, tt, label)
				if got := tt.TextInputState().Traits.ReturnKey; got != k {
					t.Fatalf("TextAreaReturnKey(%d) 后 Traits.ReturnKey=%d", k, got)
				}
			})
		}
	})

	t.Run("each capitalize kind", func(t *testing.T) {
		for _, k := range []ui.CapitalizeKind{
			ui.CapitalizeDefault, ui.CapitalizeNone, ui.CapitalizeWords,
			ui.CapitalizeSentences, ui.CapitalizeCharacters,
		} {
			t.Run(fmt.Sprintf("kind-%d", k), func(t *testing.T) {
				tt, _ := newMobileTextAreaTester(t, TextAreaCapitalize(k))
				focusMobileField(t, tt, label)
				if got := tt.TextInputState().Traits.Capitalize; got != k {
					t.Fatalf("TextAreaCapitalize(%d) 后 Traits.Capitalize=%d", k, got)
				}
			})
		}
	})

	t.Run("autocorrect on and off", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			on   bool
			want int
		}{
			{"on", true, traitAutocorrectOn},
			{"off", false, traitAutocorrectOff},
		} {
			t.Run(tc.name, func(t *testing.T) {
				tt, _ := newMobileTextAreaTester(t, TextAreaAutocorrect(tc.on))
				focusMobileField(t, tt, label)
				if got := tt.TextInputState().Traits.Autocorrect; int(got) != tc.want {
					t.Fatalf("TextAreaAutocorrect(%v) 后 Traits.Autocorrect=%v, want %d", tc.on, got, tc.want)
				}
			})
		}
	})

	t.Run("each autofill kind", func(t *testing.T) {
		for _, k := range []ui.AutofillKind{
			ui.AutofillNone, ui.AutofillUsername, ui.AutofillPassword, ui.AutofillNewPassword,
			ui.AutofillOneTimeCode, ui.AutofillEmail, ui.AutofillName, ui.AutofillPhone,
			ui.AutofillAddress, ui.AutofillPostalCode, ui.AutofillCreditCard,
		} {
			t.Run(fmt.Sprintf("kind-%d", k), func(t *testing.T) {
				tt, _ := newMobileTextAreaTester(t, TextAreaAutofill(k))
				focusMobileField(t, tt, label)
				if got := tt.TextInputState().Traits.Autofill; got != k {
					t.Fatalf("TextAreaAutofill(%d) 后 Traits.Autofill=%d", k, got)
				}
			})
		}
	})

	t.Run("all options together keep newline and Enter observer", func(t *testing.T) {
		value := ui.NewSignal("")
		enters := 0
		tt := ui.NewTester(func() {
			Apply(Light())
			TextArea(value, TextAreaPlaceholder(label),
				TextAreaKeyboard(ui.KeyboardEmail),
				TextAreaReturnKey(ui.ReturnSearch),
				TextAreaCapitalize(ui.CapitalizeWords),
				TextAreaAutocorrect(true),
				TextAreaAutofill(ui.AutofillAddress),
				TextAreaOnEnterPress(func() { enters++ }))
		}, 390, 120)
		t.Cleanup(tt.Close)
		tt.Frame()
		focusMobileField(t, tt, label)
		tr := tt.TextInputState().Traits
		if tr.Keyboard != ui.KeyboardEmail || tr.ReturnKey != ui.ReturnSearch ||
			tr.Capitalize != ui.CapitalizeWords || tr.Autocorrect != traitAutocorrectOn ||
			tr.Autofill != ui.AutofillAddress || !tr.Multiline || tr.Secure {
			t.Fatalf("同时传全部 traits Option 后 Traits=%+v", tr)
		}
		tt.Type("ab")
		tt.Key(0, ui.KeyEnter)
		tt.Type("cd")
		if value.Peek() != "ab\ncd" || enters != 1 {
			t.Fatalf("TextAreaReturnKey 不应改变 Enter 换行/观察回调: value=%q enters=%d", value.Peek(), enters)
		}
		tt.Key(0, ui.KeyLeft)
		tt.Type("X")
		if got := value.Peek(); got != "ab\ncXd" {
			t.Fatalf("设置 traits 后左方向键/键入异常: value=%q, want ab\\ncXd", got)
		}
	})

	t.Run("options leave pixels and focus unchanged", func(t *testing.T) {
		plain, _ := newMobileTextAreaTester(t)
		withOpts, _ := newMobileTextAreaTester(t, mobileTextAreaTraitOptions()...)
		if !bytes.Equal(plain.Image().Pix, withOpts.Image().Pix) {
			t.Fatal("traits Option 不应改变 TextArea 初始外观")
		}
		if plain.Focused(label) || withOpts.Focused(label) {
			t.Fatal("traits Option 不应改变 TextArea 自动聚焦行为")
		}
		focusMobileField(t, plain, label)
		focusMobileField(t, withOpts, label)
		if !bytes.Equal(plain.Image().Pix, withOpts.Image().Pix) {
			t.Fatal("traits Option 不应改变聚焦后的 TextArea 外观")
		}
	})
}

func TestUIUXMobileSearchBarReturnKeyTraits(t *testing.T) {
	const label = "搜"

	t.Run("default sets ReturnSearch only", func(t *testing.T) {
		tt, _ := newMobileSearchBarTester(t)
		if tt.Focused(label) || tt.TextInputState().Active {
			t.Fatal("默认 SearchBar 不应自动聚焦")
		}
		focusMobileField(t, tt, label)
		tr := tt.TextInputState().Traits
		if tr.ReturnKey != ui.ReturnSearch ||
			tr.Keyboard != ui.KeyboardDefault ||
			tr.Capitalize != ui.CapitalizeDefault ||
			tr.Autocorrect != traitAutocorrectDefault ||
			tr.Autofill != ui.AutofillNone ||
			tr.Secure || tr.Multiline {
			t.Fatalf("SearchBar 默认只应固定 ReturnSearch，其余 traits 保持 MyGo 默认: %+v", tr)
		}
	})

	t.Run("each override kind", func(t *testing.T) {
		for _, k := range []ui.ReturnKeyKind{
			ui.ReturnDefault, ui.ReturnDone, ui.ReturnGo, ui.ReturnNext, ui.ReturnSearch, ui.ReturnSend,
		} {
			t.Run(fmt.Sprintf("kind-%d", k), func(t *testing.T) {
				tt, _ := newMobileSearchBarTester(t, SearchBarReturnKey(k))
				focusMobileField(t, tt, label)
				tr := tt.TextInputState().Traits
				if tr.ReturnKey != k ||
					tr.Keyboard != ui.KeyboardDefault ||
					tr.Capitalize != ui.CapitalizeDefault ||
					tr.Autocorrect != traitAutocorrectDefault ||
					tr.Autofill != ui.AutofillNone ||
					tr.Secure || tr.Multiline {
					t.Fatalf("SearchBarReturnKey(%d) 后 Traits=%+v", k, tr)
				}
			})
		}
	})

	t.Run("options leave pixels and focus unchanged", func(t *testing.T) {
		plain, _ := newMobileSearchBarTester(t)
		explicit, _ := newMobileSearchBarTester(t, SearchBarReturnKey(ui.ReturnSearch))
		overridden, _ := newMobileSearchBarTester(t, SearchBarReturnKey(ui.ReturnSend))
		if !bytes.Equal(plain.Image().Pix, explicit.Image().Pix) ||
			!bytes.Equal(plain.Image().Pix, overridden.Image().Pix) {
			t.Fatal("SearchBarReturnKey 不应改变 SearchBar 初始外观")
		}
		if plain.Focused(label) || explicit.Focused(label) || overridden.Focused(label) {
			t.Fatal("SearchBarReturnKey 不应改变自动聚焦行为")
		}
		focusMobileField(t, plain, label)
		focusMobileField(t, explicit, label)
		focusMobileField(t, overridden, label)
		if !bytes.Equal(plain.Image().Pix, explicit.Image().Pix) ||
			!bytes.Equal(plain.Image().Pix, overridden.Image().Pix) {
			t.Fatal("SearchBarReturnKey 不应改变聚焦后的 SearchBar 外观")
		}
	})

	t.Run("override keeps Enter search behavior", func(t *testing.T) {
		query := ui.NewSignal("")
		searches := 0
		tt := ui.NewTester(func() {
			Apply(Light())
			SearchBar(query, SearchBarPlaceholder(label), SearchBarReturnKey(ui.ReturnSend),
				SearchBarOnSearch(func(v string) { searches++ }))
		}, 390, 80)
		t.Cleanup(tt.Close)
		tt.Frame()
		focusMobileField(t, tt, label)
		if got := tt.TextInputState().Traits.ReturnKey; got != ui.ReturnSend {
			t.Fatalf("SearchBarReturnKey(ReturnSend) 后 ReturnKey=%d", got)
		}
		tt.Type("abc")
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if searches != 1 || query.Peek() != "abc" || tt.Focused(label) {
			t.Fatalf("覆盖回车键文案后 Enter 搜索旧行为不应改变: searches=%d query=%q focused=%v",
				searches, query.Peek(), tt.Focused(label))
		}
	})
}

func TestUIUXMobileInputOnPaste(t *testing.T) {
	const label = "输入"

	t.Run("default paste unchanged", func(t *testing.T) {
		value := ui.NewSignal("hi")
		tt := ui.NewTester(func() {
			Apply(Light())
			Input(value, InputPlaceholder(label))
		}, 390, 80)
		t.Cleanup(tt.Close)
		tt.Frame()
		focusMobileField(t, tt, label)
		tt.SetClipboard("")
		if tt.Command("paste") {
			t.Fatal("默认 Input 空剪贴板不应启用 Paste 命令")
		}
		tt.SetClipboard("there")
		if !tt.Command("paste") {
			t.Fatal("默认 Input 有文本剪贴板时应能 Paste")
		}
		if got := value.Peek(); got != "hithere" {
			t.Fatalf("默认粘贴后 value=%q, want hithere", got)
		}
	})

	t.Run("OnPaste taken and passed through", func(t *testing.T) {
		value := ui.NewSignal("hi")
		var seen []string
		take := true
		tt := ui.NewTester(func() {
			Apply(Light())
			Input(value, InputPlaceholder(label), InputOnPaste(func(text string) bool {
				seen = append(seen, text)
				return take
			}))
		}, 390, 80)
		t.Cleanup(tt.Close)
		tt.Frame()
		focusMobileField(t, tt, label)
		tt.SetClipboard("")
		if !tt.Command("paste") {
			t.Fatal("注册 OnPaste 后空剪贴板也应允许 Paste 命令")
		}
		if value.Peek() != "hi" || len(seen) != 1 || seen[0] != "" {
			t.Fatalf("空剪贴板应调用 onPaste(\"\") 且不改值: value=%q seen=%q", value.Peek(), seen)
		}
		tt.SetClipboard("there")
		if !tt.Command("paste") {
			t.Fatal("有文本剪贴板时应能 Paste")
		}
		if value.Peek() != "hi" || len(seen) != 2 || seen[1] != "there" {
			t.Fatalf("返回 true 应接管粘贴、不改值: value=%q seen=%q", value.Peek(), seen)
		}
		take = false
		if !tt.Command("paste") {
			t.Fatal("返回 false 时应照常处理 Paste")
		}
		if got := value.Peek(); got != "hithere" || len(seen) != 3 || seen[2] != "there" {
			t.Fatalf("返回 false 应照常插入: value=%q seen=%q", got, seen)
		}
		if !tt.Focused(label) {
			t.Fatal("OnPaste 不应改变焦点")
		}
	})

	t.Run("nil OnPaste is the default path", func(t *testing.T) {
		plain, _ := newMobileInputTester(t)
		withNil, value := newMobileInputTester(t, InputOnPaste(nil))
		if !bytes.Equal(plain.Image().Pix, withNil.Image().Pix) {
			t.Fatal("InputOnPaste(nil) 应与未传整图一致")
		}
		focusMobileField(t, withNil, label)
		withNil.SetClipboard("")
		if withNil.Command("paste") {
			t.Fatal("InputOnPaste(nil) 空剪贴板不应启用 Paste 命令")
		}
		withNil.SetClipboard("there")
		if !withNil.Command("paste") || value.Peek() != "there" {
			t.Fatalf("InputOnPaste(nil) 应保持默认粘贴: value=%q", value.Peek())
		}
	})
}

func TestUIUXMobileTextAreaOnPaste(t *testing.T) {
	const label = "多行"

	t.Run("default paste unchanged", func(t *testing.T) {
		value := ui.NewSignal("hi")
		tt := ui.NewTester(func() {
			Apply(Light())
			TextArea(value, TextAreaPlaceholder(label))
		}, 390, 100)
		t.Cleanup(tt.Close)
		tt.Frame()
		focusMobileField(t, tt, label)
		tt.SetClipboard("")
		if tt.Command("paste") {
			t.Fatal("默认 TextArea 空剪贴板不应启用 Paste 命令")
		}
		tt.SetClipboard("there")
		if !tt.Command("paste") {
			t.Fatal("默认 TextArea 有文本剪贴板时应能 Paste")
		}
		if got := value.Peek(); got != "hithere" {
			t.Fatalf("默认粘贴后 value=%q, want hithere", got)
		}
	})

	t.Run("OnPaste taken and passed through", func(t *testing.T) {
		value := ui.NewSignal("hi")
		var seen []string
		take := true
		tt := ui.NewTester(func() {
			Apply(Light())
			TextArea(value, TextAreaPlaceholder(label), TextAreaOnPaste(func(text string) bool {
				seen = append(seen, text)
				return take
			}))
		}, 390, 100)
		t.Cleanup(tt.Close)
		tt.Frame()
		focusMobileField(t, tt, label)
		tt.SetClipboard("")
		if !tt.Command("paste") {
			t.Fatal("注册 TextAreaOnPaste 后空剪贴板也应允许 Paste 命令")
		}
		if value.Peek() != "hi" || len(seen) != 1 || seen[0] != "" {
			t.Fatalf("空剪贴板应调用 onPaste(\"\") 且不改值: value=%q seen=%q", value.Peek(), seen)
		}
		tt.SetClipboard("there")
		if !tt.Command("paste") {
			t.Fatal("有文本剪贴板时应能 Paste")
		}
		if value.Peek() != "hi" || len(seen) != 2 || seen[1] != "there" {
			t.Fatalf("返回 true 应接管粘贴、不改值: value=%q seen=%q", value.Peek(), seen)
		}
		take = false
		if !tt.Command("paste") {
			t.Fatal("返回 false 时应照常处理 Paste")
		}
		if got := value.Peek(); got != "hithere" || len(seen) != 3 || seen[2] != "there" {
			t.Fatalf("返回 false 应照常插入: value=%q seen=%q", got, seen)
		}
		if !tt.Focused(label) {
			t.Fatal("TextAreaOnPaste 不应改变焦点")
		}
	})

	t.Run("nil OnPaste is the default path", func(t *testing.T) {
		plain, _ := newMobileTextAreaTester(t)
		withNil, value := newMobileTextAreaTester(t, TextAreaOnPaste(nil))
		if !bytes.Equal(plain.Image().Pix, withNil.Image().Pix) {
			t.Fatal("TextAreaOnPaste(nil) 应与未传整图一致")
		}
		focusMobileField(t, withNil, label)
		withNil.SetClipboard("")
		if withNil.Command("paste") {
			t.Fatal("TextAreaOnPaste(nil) 空剪贴板不应启用 Paste 命令")
		}
		withNil.SetClipboard("there")
		if !withNil.Command("paste") || value.Peek() != "there" {
			t.Fatalf("TextAreaOnPaste(nil) 应保持默认粘贴: value=%q", value.Peek())
		}
	})
}
