package antmobile

import (
	"bytes"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// withPickerDefaultLocale 固定 antmobile Locale 为默认中文文案，并在测试结束
// 后恢复，避免全局文案状态串扰其他用例。
func withPickerDefaultLocale(t *testing.T) *Locale {
	t.Helper()
	saved := CurrentLocale()
	def := DefaultLocale()
	SetLocale(def)
	t.Cleanup(func() { SetLocale(saved) })
	return def
}

// pickerAssertTextInsideButton 校验按钮文字实际落在按钮边界内（含换行场景），
// 文字与按钮都可见且非空。
func pickerAssertTextInsideButton(t *testing.T, text string, button, textRect ui.Rect) {
	t.Helper()
	const tol = float32(1)
	if textRect.W <= 0 || textRect.H <= 0 {
		t.Fatalf("按钮文案 %q 应可见，文字区域=%+v", text, textRect)
	}
	if textRect.X < button.X-tol || textRect.Y < button.Y-tol ||
		textRect.X+textRect.W > button.X+button.W+tol || textRect.Y+textRect.H > button.Y+button.H+tol {
		t.Errorf("按钮文案 %q 越出按钮边界: text=%+v button=%+v", text, textRect, button)
	}
}

func TestUIUXMobilePickerButtonTexts(t *testing.T) {
	def := withPickerDefaultLocale(t)
	cases := []struct {
		name     string
		confirm  string
		cancel   string
		keyboard bool
		wrapped  bool
	}{
		{name: "chinese", confirm: "确认提交", cancel: "暂不选择"},
		{name: "english", confirm: "Confirm", cancel: "Cancel", keyboard: true},
		{name: "long-chinese", confirm: "确认并继续下一步操作", cancel: "取消并返回上一级"},
		{name: "long-english-wrap", confirm: "Confirm and continue to the next step", cancel: "Cancel and go back", wrapped: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			selected := ui.NewSignal(0)
			selects, confirms, cancels, closes, changes := 0, 0, 0, 0, 0
			tt := ui.NewTester(func() {
				Apply(Light())
				Picker(selected, []string{"甲", "乙"}, PickerTitle("选择日期"),
					PickerConfirmText(tc.confirm),
					PickerCancelText(tc.cancel),
					PickerOnSelect(func([]int) { selects++ }),
					PickerOnConfirm(func([]int) { confirms++ }),
					PickerOnCancel(func() { cancels++ }),
					PickerOnChange(func([]int) { changes++ }),
					PickerOnClose(func() { closes++ }),
				)
			}, 390, 600)
			defer tt.Close()
			tt.Frame()

			if !tt.HasExactText(tc.confirm) {
				t.Errorf("自定义确认文案 %q 不可见：%q", tc.confirm, tt.Texts())
			}
			if !tt.HasExactText(tc.cancel) {
				t.Errorf("自定义取消文案 %q 不可见：%q", tc.cancel, tt.Texts())
			}
			if tt.HasExactText(def.ConfirmPicker) {
				t.Errorf("自定义确认文案后不应仍显示 Locale 默认 %q", def.ConfirmPicker)
			}
			if tt.HasExactText(def.Cancel) {
				t.Errorf("自定义取消文案后不应仍显示 Locale 默认 %q", def.Cancel)
			}
			if !tt.HasExactText("选择日期") {
				t.Errorf("自定义按钮文案后标题应保留：%q", tt.Texts())
			}

			confirmInfo, ok := tt.AccessByRole(ui.RoleButton, tc.confirm)
			if !ok {
				t.Fatalf("确认文案应作为 RoleButton 可访问名，AccessAll=%+v", tt.AccessAll())
			}
			if !confirmInfo.Focusable || confirmInfo.Disabled {
				t.Errorf("自定义确认按钮应为可聚焦且未禁用：%+v", confirmInfo)
			}
			cancelInfo, ok := tt.AccessByRole(ui.RoleButton, tc.cancel)
			if !ok {
				t.Fatalf("取消文案应作为 RoleButton 可访问名，AccessAll=%+v", tt.AccessAll())
			}
			if !cancelInfo.Focusable || cancelInfo.Disabled {
				t.Errorf("自定义取消按钮应为可聚焦且未禁用：%+v", cancelInfo)
			}
			for name, b := range map[string]ui.Rect{tc.confirm: confirmInfo.Bounds, tc.cancel: cancelInfo.Bounds} {
				if b.W <= 0 || b.H <= 0 || b.X < -0.5 || b.X+b.W > 390.5 {
					t.Errorf("按钮 %q 在 390 宽内应完整可见：%+v", name, b)
				}
			}
			confirmRect, ok := tt.Find(tc.confirm)
			if !ok {
				t.Fatalf("找不到确认按钮文字 %q", tc.confirm)
			}
			cancelRect, ok := tt.Find(tc.cancel)
			if !ok {
				t.Fatalf("找不到取消按钮文字 %q", tc.cancel)
			}
			pickerAssertTextInsideButton(t, tc.confirm, confirmInfo.Bounds, confirmRect)
			pickerAssertTextInsideButton(t, tc.cancel, cancelInfo.Bounds, cancelRect)
			if tc.wrapped {
				if confirmRect.H <= 26 || cancelRect.H <= 26 {
					t.Errorf("超长英文按钮文案应换行而不是裁剪：confirm=%+v cancel=%+v", confirmRect, cancelRect)
				}
			}

			// 滚轮草稿变化只触发实时 OnChange；点自定义确认按钮仍命中并提交。
			if err := tt.Click("乙"); err != nil {
				t.Fatalf("点击滚轮项失败: %v", err)
			}
			if selected.Peek() != 0 || changes != 1 {
				t.Fatalf("草稿变化后 selected=%d changes=%d，want 0/1", selected.Peek(), changes)
			}
			// 等滚轮弹簧动画稳定，避免下一次点击按动画中间位置落点。
			tt.Advance(500 * time.Millisecond)
			if tc.keyboard {
				if err := tt.Focus(tc.confirm); err != nil {
					t.Fatalf("聚焦自定义确认按钮失败: %v", err)
				}
				tt.Frame()
				if fi, ok := tt.AccessByRole(ui.RoleButton, tc.confirm); !ok || !fi.Focused {
					t.Fatalf("自定义确认按钮应获得焦点: ok=%v info=%+v", ok, fi)
				}
				tt.Key(0, ui.KeyEnter)
				tt.Frame()
			} else if err := tt.Click(tc.confirm); err != nil {
				t.Fatalf("点击自定义确认按钮失败: %v", err)
			}
			if selected.Peek() != 1 || selects != 1 || confirms != 1 || cancels != 0 || closes != 1 || changes != 1 {
				t.Errorf("自定义确认按钮提交结果不对：selected=%d selects=%d confirms=%d cancels=%d closes=%d changes=%d",
					selected.Peek(), selects, confirms, cancels, closes, changes)
			}

			// 再改草稿后点自定义取消按钮：只回调取消/关闭，不回滚已确认值之外的任何写入。
			if err := tt.Click("甲"); err != nil {
				t.Fatalf("再次点击滚轮项失败: %v", err)
			}
			if tc.keyboard {
				if err := tt.Focus(tc.cancel); err != nil {
					t.Fatalf("聚焦自定义取消按钮失败: %v", err)
				}
				tt.Frame()
				tt.Key(0, ui.KeyEnter)
				tt.Frame()
			} else if err := tt.Click(tc.cancel); err != nil {
				t.Fatalf("点击自定义取消按钮失败: %v", err)
			}
			if selected.Peek() != 1 || selects != 1 || confirms != 1 || cancels != 1 || closes != 2 || changes != 2 {
				t.Errorf("自定义取消按钮结果不对：selected=%d selects=%d confirms=%d cancels=%d closes=%d changes=%d",
					selected.Peek(), selects, confirms, cancels, closes, changes)
			}
		})
	}
}

func TestUIUXMobilePickerButtonTextLocaleFallback(t *testing.T) {
	t.Run("default locale", func(t *testing.T) {
		def := withPickerDefaultLocale(t)
		mk := func(extra ...PickerOption) *ui.Tester {
			t.Helper()
			sel := ui.NewSignal(0)
			tt := ui.NewTester(func() {
				Apply(Light())
				opts := []PickerOption{PickerTitle("选择")}
				opts = append(opts, extra...)
				Picker(sel, []string{"甲", "乙"}, opts...)
			}, 390, 600)
			tt.Frame()
			tt.Frame()
			return tt
		}
		plain := mk()
		defer plain.Close()
		empty := mk(PickerConfirmText(""), PickerCancelText(""))
		defer empty.Close()
		withNil := mk(PickerConfirmText(""), PickerCancelText(""), nil)
		defer withNil.Close()
		for name, tt := range map[string]*ui.Tester{"default": plain, "empty": empty, "nil option": withNil} {
			if !tt.HasExactText(def.ConfirmPicker) || !tt.HasExactText(def.Cancel) {
				t.Errorf("%s 应显示 Locale 默认取消/确定文案：%q", name, tt.Texts())
			}
		}
		if !bytes.Equal(plain.Image().Pix, empty.Image().Pix) {
			t.Error("PickerConfirmText(\"\")/PickerCancelText(\"\") 应与未传文案整图一致")
		}
		if !bytes.Equal(plain.Image().Pix, withNil.Image().Pix) {
			t.Error("空字符串与 nil 选项应回落同一默认 Locale 文案整图")
		}
	})

	t.Run("custom locale fallback", func(t *testing.T) {
		saved := CurrentLocale()
		t.Cleanup(func() { SetLocale(saved) })
		custom := DefaultLocale()
		custom.Cancel = "再等等"
		custom.ConfirmPicker = "就这样"
		SetLocale(custom)

		mk := func(extra ...PickerOption) *ui.Tester {
			t.Helper()
			sel := ui.NewSignal(0)
			tt := ui.NewTester(func() {
				Apply(Light())
				opts := []PickerOption{PickerTitle("选择")}
				opts = append(opts, extra...)
				Picker(sel, []string{"甲", "乙"}, opts...)
			}, 390, 600)
			tt.Frame()
			tt.Frame()
			return tt
		}
		plain := mk()
		defer plain.Close()
		empty := mk(PickerConfirmText(""), PickerCancelText(""))
		defer empty.Close()
		if !plain.HasExactText("就这样") || !plain.HasExactText("再等等") {
			t.Fatalf("未传文案应使用当前自定义 Locale：%q", plain.Texts())
		}
		if !empty.HasExactText("就这样") || !empty.HasExactText("再等等") {
			t.Fatalf("空字符串应回落当前自定义 Locale：%q", empty.Texts())
		}
		if !bytes.Equal(plain.Image().Pix, empty.Image().Pix) {
			t.Error("空字符串回退应与当前自定义 Locale 默认整图一致")
		}
	})
}

func TestUIUXMobilePickerCallbacks(t *testing.T) {
	withPickerDefaultLocale(t)
	selected := ui.NewSignal(0)
	var trace []string
	var changes, selects, confirms [][]int
	var changeSees, selectSees, confirmSees, cancelSees, closeSees []int

	tt := ui.NewTester(func() {
		Apply(Light())
		Picker(selected, []string{"甲", "乙", "丙"},
			PickerTitle("选择"),
			PickerOnSelect(func(v []int) {
				trace = append(trace, "select")
				selects = append(selects, append([]int(nil), v...))
				selectSees = append(selectSees, selected.Peek())
			}),
			PickerOnConfirm(func(v []int) {
				trace = append(trace, "confirm")
				confirms = append(confirms, append([]int(nil), v...))
				confirmSees = append(confirmSees, selected.Peek())
			}),
			PickerOnCancel(func() {
				trace = append(trace, "cancel")
				cancelSees = append(cancelSees, selected.Peek())
			}),
			PickerOnChange(func(v []int) {
				trace = append(trace, "change")
				changes = append(changes, append([]int(nil), v...))
				changeSees = append(changeSees, selected.Peek())
			}),
			PickerOnClose(func() {
				trace = append(trace, "close")
				closeSees = append(closeSees, selected.Peek())
			}),
		)
	}, 390, 600)
	defer tt.Close()
	tt.Frame()

	if len(trace) != 0 || selected.Peek() != 0 {
		t.Fatalf("初始挂载不应触发任何回调或改写信号：trace=%v selected=%d", trace, selected.Peek())
	}

	// 滚轮草稿变化：实时 OnChange 只拿到草稿值，selected 不动。
	if err := tt.Click("乙"); err != nil {
		t.Fatalf("点击乙失败: %v", err)
	}
	if selected.Peek() != 0 || len(trace) != 1 || trace[0] != "change" {
		t.Fatalf("改草稿后 selected=%d trace=%v，want 0/[change]", selected.Peek(), trace)
	}
	// 等滚轮弹簧动画稳定，避免下一次点击按动画中间位置落点。
	tt.Advance(500 * time.Millisecond)
	// 点已选中的滚轮项不是有效变化，不应重复回调。
	if err := tt.Click("乙"); err != nil {
		t.Fatalf("再次点击乙失败: %v", err)
	}
	if len(trace) != 1 {
		t.Fatalf("无效变化不应重复 OnChange：trace=%v", trace)
	}
	if err := tt.Click("丙"); err != nil {
		t.Fatalf("点击丙失败: %v", err)
	}
	if selected.Peek() != 0 || len(changes) != 2 || !slices.Equal(changes[1], []int{2}) {
		t.Fatalf("连续草稿变化记录不对：selected=%d changes=%v", selected.Peek(), changes)
	}
	tt.Advance(500 * time.Millisecond)

	// 取消：草稿复位，但不写回 selected；只触发 OnCancel → OnClose。
	if err := tt.Click(loc().Cancel); err != nil {
		t.Fatalf("点击取消失败: %v", err)
	}
	wantAfterCancel := []string{"change", "change", "cancel", "close"}
	if !slices.Equal(trace, wantAfterCancel) {
		t.Fatalf("取消回调顺序=%v，want %v", trace, wantAfterCancel)
	}
	if selected.Peek() != 0 || len(selects) != 0 || len(confirms) != 0 || len(changes) != 2 {
		t.Fatalf("取消不应触发确认类回调或改写信号：selected=%d selects=%v confirms=%v changes=%v",
			selected.Peek(), selects, confirms, changes)
	}
	if !slices.Equal(cancelSees, []int{0}) || !slices.Equal(closeSees, []int{0}) {
		t.Errorf("取消回调时 selected 应保持原值 0：cancel=%v close=%v", cancelSees, closeSees)
	}
	// 取消会把草稿滚轮弹回原值；等回弹稳定后再继续操作。
	tt.Advance(500 * time.Millisecond)

	// 取消后草稿已回到原值 0：直接确定应得到 [0]，且不重新触发 OnChange。
	if err := tt.Click(loc().ConfirmPicker); err != nil {
		t.Fatalf("取消后点击确定失败: %v", err)
	}
	if len(trace) != 7 || !slices.Equal(trace[4:7], []string{"select", "confirm", "close"}) {
		t.Fatalf("取消后确定的回调顺序不对：trace=%v", trace)
	}
	if len(changes) != 2 || !slices.Equal(selects[0], []int{0}) || !slices.Equal(confirms[0], []int{0}) {
		t.Errorf("取消复位后确定应提交原值且不触发 OnChange：changes=%v selects=%v confirms=%v", changes, selects, confirms)
	}

	// 改草稿后确定：先写回 selected，再 OnSelect → OnConfirm → OnClose。
	if err := tt.Click("乙"); err != nil {
		t.Fatalf("确定前点击乙失败: %v", err)
	}
	if selected.Peek() != 0 || len(changes) != 3 || !slices.Equal(changes[2], []int{1}) {
		t.Fatalf("确定前应仍是草稿状态：selected=%d changes=%v", selected.Peek(), changes)
	}
	if err := tt.Click(loc().ConfirmPicker); err != nil {
		t.Fatalf("点击确定失败: %v", err)
	}
	wantTrace := []string{"change", "change", "cancel", "close", "select", "confirm", "close", "change", "select", "confirm", "close"}
	if !slices.Equal(trace, wantTrace) {
		t.Fatalf("完整回调顺序=%v，want %v", trace, wantTrace)
	}
	if selected.Peek() != 1 {
		t.Errorf("确定应写回 selected=1，got %d", selected.Peek())
	}
	if len(selects) != 2 || !slices.Equal(selects[1], []int{1}) ||
		len(confirms) != 2 || !slices.Equal(confirms[1], []int{1}) {
		t.Errorf("旧 OnSelect 与新 OnConfirm 都应以最终值 [1] 各调一次：selects=%v confirms=%v", selects, confirms)
	}
	if !slices.Equal(changeSees, []int{0, 0, 0}) {
		t.Errorf("实时 OnChange 应看到草稿值且此时 selected 未变：%v", changeSees)
	}
	if !slices.Equal(selectSees, []int{0, 1}) || !slices.Equal(confirmSees, []int{0, 1}) {
		t.Errorf("确定回调应在写入 selected 之后看到新值：select=%v confirm=%v", selectSees, confirmSees)
	}
	if !slices.Equal(closeSees, []int{0, 0, 1}) {
		t.Errorf("OnClose 看到的 selected 序列=%v，want [0 0 1]", closeSees)
	}
	if len(cancelSees) != 1 {
		t.Errorf("取消不应在确定时再次触发：%v", cancelSees)
	}
}

func TestUIUXMobilePickerColumnsDraftValues(t *testing.T) {
	withPickerDefaultLocale(t)
	selected := ui.NewSignal(1)
	changes, selects, confirms := 0, 0, 0
	var changeVals, selectVals, confirmVals []int
	tt := ui.NewTester(func() {
		Apply(Light())
		Picker(selected, nil,
			PickerTitle("选择"),
			PickerColumns([]PickerColumn{
				{Options: []string{"A", "B"}},
				{Options: []string{"甲", "乙"}},
			}),
			PickerOnSelect(func(v []int) {
				selects++
				selectVals = append([]int(nil), v...)
			}),
			PickerOnConfirm(func(v []int) {
				confirms++
				confirmVals = append([]int(nil), v...)
			}),
			PickerOnChange(func(v []int) {
				changes++
				changeVals = append([]int(nil), v...)
			}),
		)
	}, 390, 600)
	defer tt.Close()
	tt.Frame()
	if changes != 0 || selects != 0 || confirms != 0 {
		t.Fatalf("初始挂载不应回调整列草稿：changes=%d selects=%d confirms=%d", changes, selects, confirms)
	}
	if err := tt.Click("乙"); err != nil {
		t.Fatalf("点击第二列乙失败: %v", err)
	}
	if changes != 1 || !slices.Equal(changeVals, []int{1, 1}) || selected.Peek() != 1 {
		t.Fatalf("第二列草稿变化应回调 [1 1] 且不改 selected：changes=%d vals=%v selected=%d", changes, changeVals, selected.Peek())
	}
	if err := tt.Click("A"); err != nil {
		t.Fatalf("点击第一列 A 失败: %v", err)
	}
	if changes != 2 || !slices.Equal(changeVals, []int{0, 1}) || selected.Peek() != 1 {
		t.Fatalf("第一列草稿变化应回调 [0 1] 且仍不写 selected：changes=%d vals=%v selected=%d", changes, changeVals, selected.Peek())
	}
	if err := tt.Click(loc().ConfirmPicker); err != nil {
		t.Fatalf("点击确定失败: %v", err)
	}
	if selected.Peek() != 0 || selects != 1 || confirms != 1 ||
		!slices.Equal(selectVals, []int{0, 1}) || !slices.Equal(confirmVals, []int{0, 1}) || changes != 2 {
		t.Errorf("多列确定应提交 [0 1] 并同时调用旧/新确认：selected=%d selects=%d confirms=%d selectVals=%v confirmVals=%v changes=%d",
			selected.Peek(), selects, confirms, selectVals, confirmVals, changes)
	}
}

func TestUIUXMobilePickerViewRealtimeChange(t *testing.T) {
	withPickerDefaultLocale(t)
	val := ui.NewSignal(0)
	var trace []string
	var changes, selects [][]int
	confirms, cancels, closes := 0, 0, 0
	tt := ui.NewTester(func() {
		Apply(Light())
		PickerView(val, []string{"甲", "乙", "丙"},
			PickerTitle("列表"),
			PickerOnSelect(func(v []int) {
				trace = append(trace, "select")
				selects = append(selects, append([]int(nil), v...))
			}),
			PickerOnChange(func(v []int) {
				trace = append(trace, "change")
				changes = append(changes, append([]int(nil), v...))
			}),
			PickerOnConfirm(func([]int) { confirms++ }),
			PickerOnCancel(func() { cancels++ }),
			PickerOnClose(func() { closes++ }),
			PickerConfirmText("确认"),
			PickerCancelText("取消"),
		)
	}, 390, 260)
	defer tt.Close()
	tt.Frame()
	if len(trace) != 0 || val.Peek() != 0 {
		t.Fatalf("PickerView 初始挂载不应回调：trace=%v val=%d", trace, val.Peek())
	}
	if err := tt.Click("乙"); err != nil {
		t.Fatalf("点击乙失败: %v", err)
	}
	if val.Peek() != 1 || len(trace) != 2 || trace[0] != "select" || trace[1] != "change" ||
		len(selects) != 1 || !slices.Equal(selects[0], []int{1}) ||
		len(changes) != 1 || !slices.Equal(changes[0], []int{1}) {
		t.Fatalf("PickerView 滚轮变化应触发旧 OnSelect→新 OnChange：val=%d trace=%v selects=%v changes=%v", val.Peek(), trace, selects, changes)
	}
	// 外部受控值变化对 PickerView 也是有效值变化。
	val.Set(2)
	tt.Frame()
	if len(trace) != 4 || len(changes) != 2 || !slices.Equal(changes[1], []int{2}) {
		t.Fatalf("PickerView 外部写值应触发一次 OnChange：trace=%v changes=%v", trace, changes)
	}
	// 等滚轮弹簧动画稳定，避免下一次点击按动画中间位置落点。
	tt.Advance(500 * time.Millisecond)
	// 点当前选中项不产生有效变化。
	if err := tt.Click("丙"); err != nil {
		t.Fatalf("点击已选中的丙失败: %v", err)
	}
	if len(trace) != 4 {
		t.Fatalf("无变化点击不应重复回调：trace=%v", trace)
	}
	if err := tt.Click("甲"); err != nil {
		t.Fatalf("点击甲失败: %v", err)
	}
	if val.Peek() != 0 || len(trace) != 6 || !slices.Equal(changes[2], []int{0}) {
		t.Fatalf("PickerView 再次变化应回调 [0]：val=%d trace=%v changes=%v", val.Peek(), trace, changes)
	}
	if len(selects) != len(changes) || confirms != 0 || cancels != 0 || closes != 0 {
		t.Errorf("PickerView 只应调用实时回调，不调用确认/取消/关闭：selects=%d changes=%d confirms=%d cancels=%d closes=%d",
			selects, len(changes), confirms, cancels, closes)
	}
}

func TestUIUXMobileDatePickerButtonTexts(t *testing.T) {
	def := withPickerDefaultLocale(t)
	cases := []struct {
		name     string
		confirm  string
		cancel   string
		keyboard bool
	}{
		{name: "chinese", confirm: "确认日期", cancel: "返回修改", keyboard: true},
		{name: "english", confirm: "Set date", cancel: "Back"},
		{name: "long-chinese", confirm: "确认并继续下一步操作", cancel: "取消并返回上一级"},
		{name: "long-english-wrap", confirm: "Confirm and continue to the next step", cancel: "Cancel and go back"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			initial := time.Date(2026, 12, 20, 0, 0, 0, 0, time.Local)
			date := ui.NewSignal(initial)
			selects, confirms, cancels, closes, changes := 0, 0, 0, 0, 0
			tt := ui.NewTester(func() {
				Apply(Light())
				DatePicker(date, DatePickerTitle("选择日期"),
					DatePickerConfirmText(tc.confirm),
					DatePickerCancelText(tc.cancel),
					DatePickerOnSelect(func() { selects++ }),
					DatePickerOnConfirm(func(time.Time) { confirms++ }),
					DatePickerOnCancel(func() { cancels++ }),
					DatePickerOnChange(func(time.Time) { changes++ }),
					DatePickerOnClose(func() { closes++ }),
				)
			}, 390, 320)
			defer tt.Close()
			tt.Frame()

			if !tt.HasExactText(tc.confirm) || !tt.HasExactText(tc.cancel) || !tt.HasExactText("选择日期") {
				t.Errorf("自定义 DatePicker 文案或标题不可见：%q", tt.Texts())
			}
			if tt.HasExactText(def.ConfirmPicker) || tt.HasExactText(def.Cancel) {
				t.Errorf("自定义文案后不应仍显示 Locale 默认取消/确定：%q", tt.Texts())
			}
			confirmInfo, ok := tt.AccessByRole(ui.RoleButton, tc.confirm)
			if !ok || !confirmInfo.Focusable || confirmInfo.Disabled {
				t.Fatalf("DatePicker 确认按钮应为按自定义文案命名的可聚焦 RoleButton：ok=%v info=%+v", ok, confirmInfo)
			}
			cancelInfo, ok := tt.AccessByRole(ui.RoleButton, tc.cancel)
			if !ok || !cancelInfo.Focusable || cancelInfo.Disabled {
				t.Fatalf("DatePicker 取消按钮应为按自定义文案命名的可聚焦 RoleButton：ok=%v info=%+v", ok, cancelInfo)
			}
			for name, b := range map[string]ui.Rect{tc.confirm: confirmInfo.Bounds, tc.cancel: cancelInfo.Bounds} {
				if b.W <= 0 || b.H <= 0 || b.X < -0.5 || b.X+b.W > 390.5 {
					t.Errorf("DatePicker 按钮 %q 在 390 宽内应完整可见：%+v", name, b)
				}
			}
			confirmRect, _ := tt.Find(tc.confirm)
			cancelRect, _ := tt.Find(tc.cancel)
			pickerAssertTextInsideButton(t, tc.confirm, confirmInfo.Bounds, confirmRect)
			pickerAssertTextInsideButton(t, tc.cancel, cancelInfo.Bounds, cancelRect)

			if err := tt.Click("2027"); err != nil {
				t.Fatalf("点击年份 2027 失败: %v", err)
			}
			if date.Get().Year() != 2026 || changes != 1 {
				t.Fatalf("DatePicker 草稿变化不应写外部信号：Year=%d changes=%d", date.Get().Year(), changes)
			}
			if tc.keyboard {
				if err := tt.Focus(tc.confirm); err != nil {
					t.Fatalf("聚焦自定义确认按钮失败: %v", err)
				}
				tt.Frame()
				tt.Key(0, ui.KeyEnter)
				tt.Frame()
			} else if err := tt.Click(tc.confirm); err != nil {
				t.Fatalf("点击自定义确认按钮失败: %v", err)
			}
			if date.Get().Year() != 2027 || selects != 1 || confirms != 1 || cancels != 0 || closes != 1 || changes != 1 {
				t.Errorf("自定义 DatePicker 确定结果不对：Year=%d selects=%d confirms=%d cancels=%d closes=%d changes=%d",
					date.Get().Year(), selects, confirms, cancels, closes, changes)
			}
			// 等滚轮弹簧动画稳定，避免下一次点击按动画中间位置落点。
			tt.Advance(500 * time.Millisecond)

			if err := tt.Click("2026"); err != nil {
				t.Fatalf("再次点击年份 2026 失败: %v", err)
			}
			if tc.keyboard {
				if err := tt.Focus(tc.cancel); err != nil {
					t.Fatalf("聚焦自定义取消按钮失败: %v", err)
				}
				tt.Frame()
				tt.Key(0, ui.KeyEnter)
				tt.Frame()
			} else if err := tt.Click(tc.cancel); err != nil {
				t.Fatalf("点击自定义取消按钮失败: %v", err)
			}
			if date.Get().Year() != 2027 || selects != 1 || confirms != 1 || cancels != 1 || closes != 2 || changes != 2 {
				t.Errorf("自定义 DatePicker 取消结果不对：Year=%d selects=%d confirms=%d cancels=%d closes=%d changes=%d",
					date.Get().Year(), selects, confirms, cancels, closes, changes)
			}
		})
	}
}

func TestUIUXMobileDatePickerButtonTextLocaleFallback(t *testing.T) {
	t.Run("default locale", func(t *testing.T) {
		def := withPickerDefaultLocale(t)
		mk := func(extra ...DatePickerOption) *ui.Tester {
			t.Helper()
			date := ui.NewSignal(time.Date(2026, 12, 20, 0, 0, 0, 0, time.Local))
			tt := ui.NewTester(func() {
				Apply(Light())
				opts := []DatePickerOption{DatePickerTitle("选择日期")}
				opts = append(opts, extra...)
				DatePicker(date, opts...)
			}, 390, 320)
			tt.Frame()
			tt.Frame()
			return tt
		}
		plain := mk()
		defer plain.Close()
		empty := mk(DatePickerConfirmText(""), DatePickerCancelText(""))
		defer empty.Close()
		withNil := mk(DatePickerConfirmText(""), DatePickerCancelText(""), nil)
		defer withNil.Close()
		for name, tt := range map[string]*ui.Tester{"default": plain, "empty": empty, "nil option": withNil} {
			if !tt.HasExactText(def.ConfirmPicker) || !tt.HasExactText(def.Cancel) {
				t.Errorf("%s 应显示默认 Locale 取消/确定文案：%q", name, tt.Texts())
			}
		}
		if !bytes.Equal(plain.Image().Pix, empty.Image().Pix) {
			t.Error("DatePickerConfirmText(\"\")/DatePickerCancelText(\"\") 应与未传文案整图一致")
		}
		if !bytes.Equal(plain.Image().Pix, withNil.Image().Pix) {
			t.Error("DatePicker 空字符串与 nil 选项应回落同一默认 Locale 文案整图")
		}
	})

	t.Run("custom locale fallback", func(t *testing.T) {
		saved := CurrentLocale()
		t.Cleanup(func() { SetLocale(saved) })
		custom := DefaultLocale()
		custom.Cancel = "先不选"
		custom.ConfirmPicker = "提交日期"
		SetLocale(custom)
		date := ui.NewSignal(time.Date(2026, 12, 20, 0, 0, 0, 0, time.Local))
		tt := ui.NewTester(func() {
			Apply(Light())
			DatePicker(date, DatePickerTitle("选择日期"), DatePickerConfirmText(""), DatePickerCancelText(""))
		}, 390, 320)
		defer tt.Close()
		tt.Frame()
		if !tt.HasExactText("提交日期") || !tt.HasExactText("先不选") {
			t.Errorf("DatePicker 空字符串应回落当前自定义 Locale：%q", tt.Texts())
		}
	})
}

func TestUIUXMobileDatePickerCallbacks(t *testing.T) {
	withPickerDefaultLocale(t)
	initial := time.Date(2026, 12, 20, 9, 15, 30, 0, time.Local)
	draft2027 := time.Date(2027, 12, 20, 9, 15, 30, 0, time.Local)
	date := ui.NewSignal(initial)
	var trace []string
	var changes, confirms []time.Time
	var changeSees, selectSees, confirmSees, cancelSees, closeSees []time.Time

	tt := ui.NewTester(func() {
		Apply(Light())
		DatePicker(date, DatePickerTitle("选择日期"),
			DatePickerOnSelect(func() {
				trace = append(trace, "select")
				selectSees = append(selectSees, date.Peek())
			}),
			DatePickerOnConfirm(func(v time.Time) {
				trace = append(trace, "confirm")
				confirms = append(confirms, v)
				confirmSees = append(confirmSees, date.Peek())
			}),
			DatePickerOnCancel(func() {
				trace = append(trace, "cancel")
				cancelSees = append(cancelSees, date.Peek())
			}),
			DatePickerOnChange(func(v time.Time) {
				trace = append(trace, "change")
				changes = append(changes, v)
				changeSees = append(changeSees, date.Peek())
			}),
			DatePickerOnClose(func() {
				trace = append(trace, "close")
				closeSees = append(closeSees, date.Peek())
			}),
		)
	}, 390, 320)
	defer tt.Close()
	tt.Frame()

	if len(trace) != 0 || !date.Peek().Equal(initial) {
		t.Fatalf("初始挂载不应触发任何回调或改写日期：trace=%v date=%v", trace, date.Peek())
	}

	// 滚轮草稿变化：OnChange 拿到当前草稿日期，外部 date 不变。
	if err := tt.Click("2027"); err != nil {
		t.Fatalf("点击年份 2027 失败: %v", err)
	}
	if !date.Peek().Equal(initial) || len(trace) != 1 || trace[0] != "change" ||
		len(changes) != 1 || !changes[0].Equal(draft2027) {
		t.Fatalf("改草稿后应为 change/2027 且 date 不变：trace=%v changes=%v date=%v", trace, changes, date.Peek())
	}
	if len(changeSees) != 1 || !changeSees[0].Equal(initial) {
		t.Errorf("实时 OnChange 时不应提前写回 date：%v", changeSees)
	}
	// 等滚轮弹簧动画稳定，避免下一次点击按动画中间位置落点。
	tt.Advance(500 * time.Millisecond)
	// 点已选年份不是有效变化。
	if err := tt.Click("2027"); err != nil {
		t.Fatalf("再次点击年份 2027 失败: %v", err)
	}
	if len(trace) != 1 || len(changes) != 1 {
		t.Fatalf("无变化点击不应重复 OnChange：trace=%v", trace)
	}

	// 取消：复位草稿，不写回 date；只触发 OnCancel → OnClose。
	if err := tt.Click(loc().Cancel); err != nil {
		t.Fatalf("点击取消失败: %v", err)
	}
	wantAfterCancel := []string{"change", "cancel", "close"}
	if !slices.Equal(trace, wantAfterCancel) {
		t.Fatalf("DatePicker 取消顺序=%v，want %v", trace, wantAfterCancel)
	}
	if !date.Peek().Equal(initial) || len(confirms) != 0 || len(selectSees) != 0 || len(changes) != 1 {
		t.Fatalf("DatePicker 取消不应确认或改写日期：date=%v confirms=%v selectSees=%v changes=%v",
			date.Peek(), confirms, selectSees, changes)
	}
	if len(cancelSees) != 1 || !cancelSees[0].Equal(initial) || len(closeSees) != 1 || !closeSees[0].Equal(initial) {
		t.Errorf("取消回调时 date 应保持原值：cancel=%v close=%v", cancelSees, closeSees)
	}
	// 取消会把草稿滚轮弹回原值；等回弹稳定后再继续操作。
	tt.Advance(500 * time.Millisecond)

	// 取消后草稿已复位：直接确定应提交原日期，且不补发 OnChange。
	if err := tt.Click(loc().ConfirmPicker); err != nil {
		t.Fatalf("取消后点击确定失败: %v", err)
	}
	if len(trace) != 6 || trace[3] != "select" || trace[4] != "confirm" || trace[5] != "close" {
		t.Fatalf("取消后确定顺序不对：trace=%v", trace)
	}
	if !date.Peek().Equal(initial) || len(changes) != 1 {
		t.Errorf("取消复位后确定应提交原日期且不触发 OnChange：date=%v changes=%v", date.Peek(), changes)
	}
	if len(confirms) != 1 || !confirms[0].Equal(initial) || len(selectSees) != 1 || !selectSees[0].Equal(initial) {
		t.Errorf("取消复位后确定应回调原日期：confirms=%v selectSees=%v", confirms, selectSees)
	}

	// 再次改草稿并确定：先写 date，再 OnSelect → OnConfirm → OnClose。
	if err := tt.Click("2027"); err != nil {
		t.Fatalf("确定前点击 2027 失败: %v", err)
	}
	if !date.Peek().Equal(initial) || len(changes) != 2 || !changes[1].Equal(draft2027) {
		t.Fatalf("确定前仍应是草稿：date=%v changes=%v", date.Peek(), changes)
	}
	if err := tt.Click(loc().ConfirmPicker); err != nil {
		t.Fatalf("点击确定失败: %v", err)
	}
	wantTrace := []string{"change", "cancel", "close", "select", "confirm", "close", "change", "select", "confirm", "close"}
	if !slices.Equal(trace, wantTrace) {
		t.Fatalf("DatePicker 完整回调顺序=%v，want %v", trace, wantTrace)
	}
	if !date.Peek().Equal(draft2027) {
		t.Errorf("确定应写回 2027 日期，got %v", date.Peek())
	}
	if len(confirms) != 2 || !confirms[1].Equal(draft2027) {
		t.Errorf("DatePickerOnConfirm 应以最终日期调用一次：%v", confirms)
	}
	if len(selectSees) != 2 || !selectSees[1].Equal(draft2027) || len(confirmSees) != 2 || !confirmSees[1].Equal(draft2027) {
		t.Errorf("确认回调应在写入 date 后看到新值：select=%v confirm=%v", selectSees, confirmSees)
	}
	if !slices.Equal(closeSees, []time.Time{initial, initial, draft2027}) {
		t.Errorf("OnClose 看到的日期序列=%v，want [initial initial 2027]", closeSees)
	}
	if len(cancelSees) != 1 || !cancelSees[0].Equal(initial) {
		t.Errorf("取消仅应触发一次且看到原值：%v", cancelSees)
	}
}

func TestUIUXMobileDatePickerZeroInitial(t *testing.T) {
	withPickerDefaultLocale(t)
	date := ui.NewSignal(time.Time{})
	changes, confirms, closes, cancels := 0, 0, 0, 0
	tt := ui.NewTester(func() {
		Apply(Light())
		DatePicker(date, DatePickerTitle("选择日期"),
			DatePickerOnChange(func(time.Time) { changes++ }),
			DatePickerOnConfirm(func(time.Time) { confirms++ }),
			DatePickerOnCancel(func() { cancels++ }),
			DatePickerOnClose(func() { closes++ }),
		)
	}, 390, 320)
	defer tt.Close()
	tt.Frame()
	if !date.Peek().IsZero() || changes != 0 || confirms != 0 || cancels != 0 || closes != 0 {
		t.Fatalf("零值日期初始挂载不应写回或回调：date=%v changes=%d confirms=%d cancels=%d closes=%d",
			date.Peek(), changes, confirms, cancels, closes)
	}
	if err := tt.Click("2027"); err != nil {
		t.Fatalf("点击年份 2027 失败: %v", err)
	}
	if !date.Peek().IsZero() || changes != 1 {
		t.Fatalf("零值日期滚轮草稿不应写回 date：date=%v changes=%d", date.Peek(), changes)
	}
	if err := tt.Click(loc().Cancel); err != nil {
		t.Fatalf("点击取消失败: %v", err)
	}
	if !date.Peek().IsZero() || cancels != 1 || closes != 1 || confirms != 0 || changes != 1 {
		t.Fatalf("零值日期取消应保持零值并只触发取消/关闭：date=%v changes=%d confirms=%d cancels=%d closes=%d",
			date.Peek(), changes, confirms, cancels, closes)
	}
	if err := tt.Click("2027"); err != nil {
		t.Fatalf("再次点击年份 2027 失败: %v", err)
	}
	if err := tt.Click(loc().ConfirmPicker); err != nil {
		t.Fatalf("点击确定失败: %v", err)
	}
	if date.Peek().Year() != 2027 || confirms != 1 || cancels != 1 || closes != 2 || changes != 2 {
		t.Errorf("零值日期确定后应写回 2027 并回调：date=%v changes=%d confirms=%d cancels=%d closes=%d",
			date.Peek(), changes, confirms, cancels, closes)
	}
}

func TestUIUXMobileDatePickerViewRealtimeChange(t *testing.T) {
	withPickerDefaultLocale(t)
	t.Run("value changes", func(t *testing.T) {
		initial := time.Date(2026, 12, 20, 0, 0, 0, 0, time.Local)
		external := time.Date(2028, 3, 5, 0, 0, 0, 0, time.Local)
		date := ui.NewSignal(initial)
		var trace []string
		var changes []time.Time
		confirms, cancels, closes := 0, 0, 0
		tt := ui.NewTester(func() {
			Apply(Light())
			DatePickerView(date,
				DatePickerTitle("选择日期"),
				DatePickerOnSelect(func() { trace = append(trace, "select") }),
				DatePickerOnChange(func(v time.Time) {
					trace = append(trace, "change")
					changes = append(changes, v)
				}),
				DatePickerOnConfirm(func(time.Time) { confirms++ }),
				DatePickerOnCancel(func() { cancels++ }),
				DatePickerOnClose(func() { closes++ }),
				DatePickerConfirmText("确认"),
				DatePickerCancelText("取消"),
			)
		}, 390, 260)
		defer tt.Close()
		tt.Frame()
		if len(trace) != 0 || !date.Peek().Equal(initial) {
			t.Fatalf("DatePickerView 初始挂载不应回调：trace=%v date=%v", trace, date.Peek())
		}
		if err := tt.Click("2027"); err != nil {
			t.Fatalf("点击年份 2027 失败: %v", err)
		}
		if date.Peek().Year() != 2027 || len(trace) != 2 || trace[0] != "select" || trace[1] != "change" ||
			len(changes) != 1 || !changes[0].Equal(date.Peek()) {
			t.Fatalf("DatePickerView 滚轮变化应触发旧 OnSelect→新 OnChange：date=%v trace=%v changes=%v",
				date.Peek(), trace, changes)
		}
		// 外部写值对 DatePickerView 也是有效变化。
		date.Set(external)
		tt.Frame()
		if len(trace) != 4 || len(changes) != 2 || !changes[1].Equal(external) {
			t.Fatalf("DatePickerView 外部写值应触发一次 OnChange：trace=%v changes=%v", trace, changes)
		}
		// 写成相同瞬间不重复回调。
		date.Set(time.Date(2028, 3, 5, 0, 0, 0, 0, time.Local))
		tt.Frame()
		if len(trace) != 4 {
			t.Fatalf("相同值写入不应重复回调：trace=%v", trace)
		}
		if confirms != 0 || cancels != 0 || closes != 0 {
			t.Errorf("DatePickerView 不应调用确认/取消/关闭：confirms=%d cancels=%d closes=%d", confirms, cancels, closes)
		}
	})

	t.Run("zero initial", func(t *testing.T) {
		date := ui.NewSignal(time.Time{})
		selects, changes := 0, 0
		tt := ui.NewTester(func() {
			Apply(Light())
			DatePickerView(date,
				DatePickerOnSelect(func() { selects++ }),
				DatePickerOnChange(func(time.Time) { changes++ }),
			)
		}, 390, 260)
		defer tt.Close()
		tt.Frame()
		if !date.Peek().IsZero() || selects != 0 || changes != 0 {
			t.Fatalf("零值 DatePickerView 初始挂载不应写回或回调：date=%v selects=%d changes=%d", date.Peek(), selects, changes)
		}
		if err := tt.Click("2027"); err != nil {
			t.Fatalf("点击年份 2027 失败: %v", err)
		}
		if date.Peek().Year() != 2027 || selects != 1 || changes != 1 {
			t.Fatalf("零值 DatePickerView 首次滚动后应写回并各回调一次：date=%v selects=%d changes=%d", date.Peek(), selects, changes)
		}
	})
}

func TestUIUXMobilePickerNilCallbacksAndOptions(t *testing.T) {
	withPickerDefaultLocale(t)
	t.Run("Picker", func(t *testing.T) {
		selected := ui.NewSignal(0)
		tt := ui.NewTester(func() {
			Apply(Light())
			Picker(selected, []string{"甲", "乙"},
				nil,
				PickerOnSelect(nil),
				PickerOnConfirm(nil),
				PickerOnCancel(nil),
				PickerOnChange(nil),
				PickerOnClose(nil),
				PickerConfirmText(""),
				PickerCancelText(""),
			)
		}, 390, 600)
		defer tt.Close()
		tt.Frame()
		if err := tt.Click("乙"); err != nil {
			t.Fatalf("nil 回调时滚轮应可用: %v", err)
		}
		if err := tt.Click(loc().Cancel); err != nil {
			t.Fatalf("nil 回调时取消失败: %v", err)
		}
		if selected.Peek() != 0 {
			t.Fatalf("取消后 selected=%d want 0", selected.Peek())
		}
		if err := tt.Click("乙"); err != nil {
			t.Fatalf("nil 回调时再次点击滚轮失败: %v", err)
		}
		if err := tt.Click(loc().ConfirmPicker); err != nil {
			t.Fatalf("nil 回调时确定失败: %v", err)
		}
		if selected.Peek() != 1 {
			t.Fatalf("nil 回调时确定仍应写回 selected=1，got %d", selected.Peek())
		}
	})

	t.Run("DatePicker", func(t *testing.T) {
		date := ui.NewSignal(time.Date(2026, 12, 20, 0, 0, 0, 0, time.Local))
		tt := ui.NewTester(func() {
			Apply(Light())
			DatePicker(date,
				nil,
				DatePickerOnSelect(nil),
				DatePickerOnConfirm(nil),
				DatePickerOnCancel(nil),
				DatePickerOnChange(nil),
				DatePickerOnClose(nil),
				DatePickerConfirmText(""),
				DatePickerCancelText(""),
			)
		}, 390, 320)
		defer tt.Close()
		tt.Frame()
		for i := 0; i < 2; i++ {
			if err := tt.Click("2027"); err != nil {
				t.Fatalf("nil 回调时点击 2027 失败: %v", err)
			}
			if err := tt.Click(loc().Cancel); err != nil {
				t.Fatalf("nil 回调时取消失败: %v", err)
			}
			if date.Get().Year() != 2026 {
				t.Fatalf("nil 回调取消后 Year=%d want 2026", date.Get().Year())
			}
		}
		if err := tt.Click("2027"); err != nil {
			t.Fatalf("nil 回调时确定前点击 2027 失败: %v", err)
		}
		if err := tt.Click(loc().ConfirmPicker); err != nil {
			t.Fatalf("nil 回调时确定失败: %v", err)
		}
		if date.Get().Year() != 2027 {
			t.Fatalf("nil 回调时确定仍应写回 2027，got %d", date.Get().Year())
		}
	})

	t.Run("PickerView", func(t *testing.T) {
		val := ui.NewSignal(0)
		tt := ui.NewTester(func() {
			Apply(Light())
			PickerView(val, []string{"甲", "乙"}, nil,
				PickerOnSelect(nil), PickerOnChange(nil),
				PickerOnConfirm(nil), PickerOnCancel(nil), PickerOnClose(nil),
			)
		}, 390, 260)
		defer tt.Close()
		tt.Frame()
		if err := tt.Click("乙"); err != nil {
			t.Fatalf("nil 回调 PickerView 滚轮应可用: %v", err)
		}
		if val.Peek() != 1 {
			t.Fatalf("nil 回调 PickerView 值=%d want 1", val.Peek())
		}
	})

	t.Run("DatePickerView", func(t *testing.T) {
		date := ui.NewSignal(time.Date(2026, 12, 20, 0, 0, 0, 0, time.Local))
		tt := ui.NewTester(func() {
			Apply(Light())
			DatePickerView(date, nil,
				DatePickerOnSelect(nil), DatePickerOnChange(nil),
				DatePickerOnConfirm(nil), DatePickerOnCancel(nil), DatePickerOnClose(nil),
			)
		}, 390, 260)
		defer tt.Close()
		tt.Frame()
		if err := tt.Click("2027"); err != nil {
			t.Fatalf("nil 回调 DatePickerView 滚轮应可用: %v", err)
		}
		if date.Get().Year() != 2027 {
			t.Fatalf("nil 回调 DatePickerView 值 Year=%d want 2027", date.Get().Year())
		}
	})
}

func TestUIUXMobilePickerCallbacksWhileLoading(t *testing.T) {
	withPickerDefaultLocale(t)
	selected := ui.NewSignal(0)
	confirms, cancels, selects, changes, closes := 0, 0, 0, 0, 0
	tt := ui.NewTester(func() {
		Apply(Light())
		Picker(selected, []string{"甲", "乙"},
			PickerTitle("选择"),
			PickerLoading(true),
			PickerOnConfirm(func([]int) { confirms++ }),
			PickerOnSelect(func([]int) { selects++ }),
			PickerOnCancel(func() { cancels++ }),
			PickerOnChange(func([]int) { changes++ }),
			PickerOnClose(func() { closes++ }),
		)
	}, 390, 600)
	defer tt.Close()
	tt.Frame()
	if r, ok := tt.Find(loc().ConfirmPicker); ok {
		tt.ClickAt(r.Center())
		tt.Frame()
	}
	if selected.Peek() != 0 || confirms != 0 || selects != 0 || cancels != 0 || changes != 0 || closes != 0 {
		t.Fatalf("loading 点确定不应写回/回调：selected=%d confirms=%d selects=%d cancels=%d changes=%d closes=%d",
			selected.Peek(), confirms, selects, cancels, changes, closes)
	}
	if err := tt.Click(loc().Cancel); err != nil {
		t.Fatalf("loading 时点击取消失败: %v", err)
	}
	tt.Frame()
	if selected.Peek() != 0 || cancels != 1 || closes != 1 || confirms != 0 || selects != 0 || changes != 0 {
		t.Errorf("loading 时取消只应触发 OnCancel→OnClose：selected=%d confirms=%d selects=%d cancels=%d changes=%d closes=%d",
			selected.Peek(), confirms, selects, cancels, changes, closes)
	}
}
