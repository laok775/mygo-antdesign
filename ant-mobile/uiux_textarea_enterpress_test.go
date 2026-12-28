package antmobile

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileTextAreaOnEnterPress(t *testing.T) {
	q := ui.NewSignal("")
	enters, changes := 0, 0
	var during []string
	tt := ui.NewTester(func() {
		Apply(Light())
		ui.Column().Children(func() {
			TextArea(q, TextAreaPlaceholder("描述"),
				TextAreaOnChange(func() { changes++ }),
				TextAreaOnEnterPress(func() {
					enters++
					during = append(during, q.Get())
				}))
			Button("外部区域", ButtonOnClick(func() {}))
		})
	}, 300, 180)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	if enters != 0 || changes != 0 || tt.Focused("描述") || q.Get() != "" {
		t.Fatalf("初始不应触发 Enter/改动: enters=%d changes=%d focused=%v q=%q", enters, changes, tt.Focused("描述"), q.Get())
	}
	if err := tt.Focus("描述"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Type("ab")
	tt.Frame()
	if q.Get() != "ab" || enters != 0 || changes == 0 {
		t.Fatalf("聚焦输入 ab 应正常改值且不触发 Enter: q=%q enters=%d changes=%d", q.Get(), enters, changes)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if enters != 1 || !slices.Equal(during, []string{"ab"}) || q.Get() != "ab\n" {
		t.Fatalf("Enter 应回调一次（回调时值仍 ab）再按默认换行为 ab\\n: enters=%d during=%q q=%q", enters, during, q.Get())
	}
	tt.Type("c")
	tt.Frame()
	if q.Get() != "ab\nc" {
		t.Fatalf("换行后继续输入应为 ab\\nc: %q", q.Get())
	}
	tt.Key(ui.Shift, ui.KeyEnter)
	tt.Frame()
	if enters != 2 || len(during) != 2 || during[1] != "ab\nc" || q.Get() != "ab\nc\n" {
		t.Fatalf("Shift+Enter 仍应回调并保留默认换行: enters=%d during=%q q=%q", enters, during, q.Get())
	}
	tt.Key(ui.Ctrl, ui.KeyEnter)
	tt.Frame()
	if enters != 3 || len(during) != 3 || during[2] != "ab\nc\n" {
		t.Fatalf("Ctrl+Enter 也应触发 Enter 观察回调（不拦默认行为）: enters=%d during=%q q=%q", enters, during, q.Get())
	}

	if err := tt.Click("外部区域"); err != nil {
		t.Fatalf("点击外部区域失败: %v", err)
	}
	tt.Frame()
	if tt.Focused("描述") {
		t.Fatal("点击外部区域后 TextArea 应失焦")
	}
	beforeVal, beforeEnter := q.Get(), enters
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if enters != beforeEnter || q.Get() != beforeVal {
		t.Fatalf("失焦后按 Enter 不应触发 Enter 回调/改值: enters=%d q=%q beforeVal=%q", enters, q.Get(), beforeVal)
	}
	if !strings.Contains(q.Get(), "ab") {
		t.Fatalf("既有文本应保留: %q", q.Get())
	}

	plain := ui.NewTester(func() {
		Apply(Light())
		TextArea(ui.NewSignal(""), TextAreaPlaceholder("描述"))
	}, 300, 180)
	defer plain.Close()
	nilTT := ui.NewTester(func() {
		Apply(Light())
		TextArea(ui.NewSignal(""), TextAreaPlaceholder("描述"), TextAreaOnEnterPress(nil))
	}, 300, 180)
	defer nilTT.Close()
	plain.Frame()
	nilTT.Frame()
	if !bytes.Equal(plain.Image().Pix, nilTT.Image().Pix) {
		t.Fatal("TextAreaOnEnterPress(nil) 应与未传整图一致")
	}
	nilQ := ui.NewSignal("")
	nilKey := ui.NewTester(func() {
		Apply(Light())
		TextArea(nilQ, TextAreaPlaceholder("描述"), TextAreaOnEnterPress(nil))
	}, 300, 180)
	defer nilKey.Close()
	nilKey.Frame()
	if err := nilKey.Focus("描述"); err != nil {
		t.Fatal(err)
	}
	nilKey.Frame()
	nilKey.Key(0, ui.KeyEnter)
	nilKey.Frame()
	if nilQ.Get() != "\n" {
		t.Fatalf("nil 回调时 Enter 仍应正常换行: %q", nilQ.Get())
	}
}
