package antmobile

import (
	"bytes"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileInputOnEnterPress(t *testing.T) {
	q := ui.NewSignal("")
	enters, changes, submits := 0, 0, 0
	var during []string
	tt := ui.NewTester(func() {
		Apply(Light())
		ui.Column().Children(func() {
			Input(q, InputPlaceholder("输入"),
				InputOnChange(func() { changes++ }),
				InputOnEnterPress(func() {
					enters++
					during = append(during, q.Get())
				}),
				InputOnSubmit(func() { submits++ }))
			Button("外部区域", ButtonOnClick(func() {}))
		})
	}, 300, 180)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	if enters != 0 || changes != 0 || submits != 0 || tt.Focused("输入") || q.Get() != "" {
		t.Fatalf("初始不应触发 Enter/提交/改动: enters=%d changes=%d submits=%d focused=%v q=%q",
			enters, changes, submits, tt.Focused("输入"), q.Get())
	}
	if err := tt.Focus("输入"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Type("ab")
	tt.Frame()
	if q.Get() != "ab" || enters != 0 || submits != 0 || changes == 0 {
		t.Fatalf("聚焦输入 ab 应正常改值且不触发 Enter/提交: q=%q enters=%d submits=%d changes=%d",
			q.Get(), enters, submits, changes)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if enters != 1 || !slices.Equal(during, []string{"ab"}) || submits != 1 || q.Get() != "ab" {
		t.Fatalf("Enter 应先观察当前值 ab 再走既有 OnSubmit 一次且不改值: enters=%d during=%q submits=%d q=%q",
			enters, during, submits, q.Get())
	}
	tt.Type("c")
	tt.Frame()
	if q.Get() != "abc" {
		t.Fatalf("Enter 后继续输入应为 abc: %q", q.Get())
	}
	tt.Key(ui.Shift, ui.KeyEnter)
	tt.Frame()
	if enters != 2 || len(during) != 2 || during[1] != "abc" || q.Get() != "abc" {
		t.Fatalf("Shift+Enter 应触发观察且保持单行值 abc: enters=%d during=%q q=%q",
			enters, during, q.Get())
	}
	tt.Key(ui.Ctrl, ui.KeyEnter)
	tt.Frame()
	if enters != 3 || len(during) != 3 || during[2] != "abc" || q.Get() != "abc" {
		t.Fatalf("Ctrl+Enter 应触发观察且保持单行值 abc: enters=%d during=%q q=%q",
			enters, during, q.Get())
	}
	if err := tt.Click("外部区域"); err != nil {
		t.Fatalf("点击外部区域失败: %v", err)
	}
	tt.Frame()
	if tt.Focused("输入") {
		t.Fatal("点击外部区域后 Input 应失焦")
	}
	beforeVal, beforeEnter, beforeSubmit := q.Get(), enters, submits
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if enters != beforeEnter || submits != beforeSubmit || q.Get() != beforeVal {
		t.Fatalf("失焦后 Enter 不应触发回调/提交/改值: enters=%d submits=%d q=%q; before %d/%d/%q",
			enters, submits, q.Get(), beforeEnter, beforeSubmit, beforeVal)
	}

	plain := ui.NewTester(func() {
		Apply(Light())
		Input(ui.NewSignal(""), InputPlaceholder("输入"))
	}, 300, 180)
	defer plain.Close()
	nilTT := ui.NewTester(func() {
		Apply(Light())
		Input(ui.NewSignal(""), InputPlaceholder("输入"), InputOnEnterPress(nil))
	}, 300, 180)
	defer nilTT.Close()
	plain.Frame()
	nilTT.Frame()
	if !bytes.Equal(plain.Image().Pix, nilTT.Image().Pix) {
		t.Fatal("InputOnEnterPress(nil) 应与未传整图一致")
	}
	nilQ := ui.NewSignal("")
	nilSubmits := 0
	nilKey := ui.NewTester(func() {
		Apply(Light())
		Input(nilQ, InputPlaceholder("输入"), InputOnEnterPress(nil), InputOnSubmit(func() { nilSubmits++ }))
	}, 300, 180)
	defer nilKey.Close()
	nilKey.Frame()
	if err := nilKey.Focus("输入"); err != nil {
		t.Fatal(err)
	}
	nilKey.Frame()
	nilKey.Type("z")
	nilKey.Frame()
	nilKey.Key(0, ui.KeyEnter)
	nilKey.Frame()
	if nilQ.Get() != "z" || nilSubmits != 1 {
		t.Fatalf("nil 回调时 Enter 仍应正常走默认提交/保持值: q=%q submits=%d", nilQ.Get(), nilSubmits)
	}
}
