package antmobile

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileSearchBarOnSearch(t *testing.T) {
	t.Run("initial option has no visual change", func(t *testing.T) {
		aQ, bQ := ui.NewSignal(""), ui.NewSignal("")
		a := ui.NewTester(func() {
			Apply(Light())
			SearchBar(aQ, SearchBarPlaceholder("搜"), SearchBarShowCancel(true))
		}, 390, 80)
		defer a.Close()
		b := ui.NewTester(func() {
			Apply(Light())
			SearchBar(bQ, SearchBarPlaceholder("搜"), SearchBarShowCancel(true), SearchBarOnSearch(nil))
		}, 390, 80)
		defer b.Close()
		a.Frame()
		b.Frame()
		if !bytes.Equal(a.Image().Pix, b.Image().Pix) {
			t.Fatal("SearchBarOnSearch(nil) 应与未传整图一致")
		}
		if a.Focused("搜") || b.Focused("搜") {
			t.Fatal("SearchBarOnSearch 不应自动聚焦")
		}
	})

	t.Run("legacy OnSubmit stays focused", func(t *testing.T) {
		q := ui.NewSignal("")
		submits, blurs := 0, 0
		tt := ui.NewTester(func() {
			Apply(Light())
			SearchBar(q, SearchBarPlaceholder("搜"), SearchBarShowCancel(true),
				SearchBarOnSubmit(func() { submits++ }),
				SearchBarOnBlur(func() { blurs++ }))
		}, 390, 80)
		defer tt.Close()
		tt.Frame()
		if err := tt.Focus("搜"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Type("abc")
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		if submits != 1 || q.Get() != "abc" || !tt.Focused("搜") || blurs != 0 {
			t.Fatalf("旧 OnSubmit 应在 Enter 触发一次且保持聚焦: submits=%d q=%q focused=%v blurs=%d", submits, q.Get(), tt.Focused("搜"), blurs)
		}
		tt.Frame()
		if submits != 1 || !tt.Focused("搜") || blurs != 0 {
			t.Fatalf("旧 OnSubmit 在 Frame 后不应额外失焦: submits=%d focused=%v blurs=%d", submits, tt.Focused("搜"), blurs)
		}
	})

	t.Run("value callback after blur", func(t *testing.T) {
		q := ui.NewSignal("")
		foci, blurs, changes, searches := 0, 0, 0, 0
		var got []string
		var events []string
		tt := ui.NewTester(func() {
			Apply(Light())
			SearchBar(q, SearchBarPlaceholder("搜"), SearchBarShowCancel(true),
				SearchBarOnChange(func() { changes++ }),
				SearchBarOnSearch(func(v string) {
					searches++
					got = append(got, v)
					events = append(events, "search:"+v)
				}),
				SearchBarOnFocus(func() { foci++; events = append(events, "focus") }),
				SearchBarOnBlur(func() { blurs++; events = append(events, "blur") }))
		}, 390, 80)
		defer tt.Close()
		mustFocus := func() {
			t.Helper()
			if err := tt.Focus("搜"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
		}
		tt.Frame()
		mustFocus()
		if foci != 1 || blurs != 0 || !tt.Focused("搜") {
			t.Fatalf("初始 Focus 应只触发一次 OnFocus: foci=%d blurs=%d focused=%v", foci, blurs, tt.Focused("搜"))
		}
		if _, ok := tt.Find(loc().CancelSearch); !ok {
			t.Fatal("聚焦后 ShowCancel(true) 应显示取消按钮")
		}
		tt.Type("abc")
		tt.Frame()
		if q.Get() != "abc" || changes != 1 {
			t.Fatalf("输入后 query/OnChange 不符: q=%q changes=%d", q.Get(), changes)
		}
		events = events[:0]
		tt.Key(0, ui.KeyEnter)
		if searches != 1 || len(got) != 1 || got[0] != "abc" || blurs != 1 || foci != 1 ||
			tt.Focused("搜") || q.Get() != "abc" || changes != 1 || strings.Join(events, "|") != "blur|search:abc" {
			t.Fatalf("Enter 应先失焦/OnBlur 再 onSearch(value)，且不改 query: searches=%d got=%q blurs=%d foci=%d focused=%v q=%q changes=%d events=%v",
				searches, got, blurs, foci, tt.Focused("搜"), q.Get(), changes, events)
		}
		tt.Frame()
		if _, ok := tt.Find(loc().CancelSearch); ok {
			t.Fatal("提交失焦后取消按钮应随 focus 信号隐藏")
		}
		if searches != 1 || blurs != 1 {
			t.Fatalf("Frame 不应重复回调: searches=%d blurs=%d", searches, blurs)
		}
		tt.Advance(2 * time.Millisecond)
		tt.Frame()
		if searches != 1 || blurs != 1 || tt.Focused("搜") {
			t.Fatalf("延迟隐藏计时器后不应重复失焦/搜索: searches=%d blurs=%d focused=%v", searches, blurs, tt.Focused("搜"))
		}

		// 不裁剪空白：onSearch 接收提交时的原值，query 保持不变。
		raw := "  a b  "
		q.Set(raw)
		tt.Frame()
		mustFocus()
		events = events[:0]
		tt.Key(0, ui.KeyEnter)
		if searches != 2 || got[len(got)-1] != raw || blurs != 2 || tt.Focused("搜") || q.Get() != raw {
			t.Fatalf("onSearch 应收到未裁剪的原值且不改 query: searches=%d got=%q blurs=%d focused=%v q=%q", searches, got, blurs, tt.Focused("搜"), q.Get())
		}
		if strings.Join(events, "|") != "blur|search:"+raw {
			t.Fatalf("原始空白值的回调顺序不对: events=%q", events)
		}
		tt.Frame()

		// 空查询按 Enter 也应提交一次并失焦。
		q.Set("")
		tt.Frame()
		mustFocus()
		events = events[:0]
		tt.Key(0, ui.KeyEnter)
		if searches != 3 || got[len(got)-1] != "" || blurs != 3 || tt.Focused("搜") || q.Get() != "" {
			t.Fatalf("空 query 应触发 onSearch(\"\") 并失焦: searches=%d got=%q blurs=%d focused=%v q=%q", searches, got, blurs, tt.Focused("搜"), q.Get())
		}
		tt.Frame()

		// 已失焦后重复按 Enter 不应再次搜索/失焦。
		beforeSearches, beforeBlurs, beforeEvents := searches, blurs, len(events)
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if searches != beforeSearches || blurs != beforeBlurs || len(events) != beforeEvents {
			t.Fatalf("失焦后 Enter 不应重复提交: searches=%d blurs=%d events=%v", searches, blurs, events)
		}

		// 输入法组合中的 Enter 不提交；提交完成后的 Enter 再触发一次。
		mustFocus()
		events = events[:0]
		tt.Compose("ご", 1)
		tt.Key(0, ui.KeyEnter)
		if searches != beforeSearches || blurs != beforeBlurs || !tt.Focused("搜") || q.Get() != "" || len(events) != 0 {
			t.Fatalf("组合中的 Enter 不应搜索/失焦: searches=%d blurs=%d focused=%v q=%q events=%v", searches, blurs, tt.Focused("搜"), q.Get(), events)
		}
		tt.Type("ご")
		tt.Key(0, ui.KeyEnter)
		if searches != beforeSearches+1 || got[len(got)-1] != "ご" || blurs != beforeBlurs+1 ||
			tt.Focused("搜") || q.Get() != "ご" || strings.Join(events, "|") != "blur|search:ご" {
			t.Fatalf("组合提交后 Enter 应触发 onSearch(\"ご\") 并失焦: searches=%d got=%q blurs=%d focused=%v q=%q events=%v", searches, got, blurs, tt.Focused("搜"), q.Get(), events)
		}
	})

	t.Run("later option wins and nil clears", func(t *testing.T) {
		// SearchBarOnSearch 后传覆盖旧 OnSubmit。
		q1 := ui.NewSignal("")
		old1, new1, blurs1 := 0, 0, 0
		got1 := ""
		tt1 := ui.NewTester(func() {
			Apply(Light())
			SearchBar(q1, SearchBarPlaceholder("搜"),
				SearchBarOnSubmit(func() { old1++ }),
				SearchBarOnSearch(func(v string) { new1++; got1 = v }),
				SearchBarOnBlur(func() { blurs1++ }))
		}, 390, 80)
		defer tt1.Close()
		tt1.Frame()
		if err := tt1.Focus("搜"); err != nil {
			t.Fatal(err)
		}
		tt1.Frame()
		tt1.Type("x")
		tt1.Frame()
		tt1.Key(0, ui.KeyEnter)
		tt1.Frame()
		if old1 != 0 || new1 != 1 || got1 != "x" || blurs1 != 1 || tt1.Focused("搜") || q1.Get() != "x" {
			t.Fatalf("后传 OnSearch 应覆盖旧 OnSubmit 并走失焦/带值路径: old=%d new=%d got=%q blurs=%d focused=%v q=%q", old1, new1, got1, blurs1, tt1.Focused("搜"), q1.Get())
		}

		// SearchBarOnSubmit 后传覆盖 OnSearch，保持旧无参/不失焦语义。
		q2 := ui.NewSignal("")
		old2, new2, blurs2 := 0, 0, 0
		tt2 := ui.NewTester(func() {
			Apply(Light())
			SearchBar(q2, SearchBarPlaceholder("搜"),
				SearchBarOnSearch(func(string) { new2++ }),
				SearchBarOnSubmit(func() { old2++ }),
				SearchBarOnBlur(func() { blurs2++ }))
		}, 390, 80)
		defer tt2.Close()
		tt2.Frame()
		if err := tt2.Focus("搜"); err != nil {
			t.Fatal(err)
		}
		tt2.Frame()
		tt2.Type("x")
		tt2.Frame()
		tt2.Key(0, ui.KeyEnter)
		tt2.Frame()
		if old2 != 1 || new2 != 0 || blurs2 != 0 || !tt2.Focused("搜") || q2.Get() != "x" {
			t.Fatalf("后传 OnSubmit 应覆盖 OnSearch 且保持旧语义: old=%d new=%d blurs=%d focused=%v q=%q", old2, new2, blurs2, tt2.Focused("搜"), q2.Get())
		}

		// OnSearch(nil) 关闭已设提交回调，不回退到更早的 OnSubmit，也不失焦。
		q3 := ui.NewSignal("")
		old3, new3, blurs3 := 0, 0, 0
		tt3 := ui.NewTester(func() {
			Apply(Light())
			SearchBar(q3, SearchBarPlaceholder("搜"),
				SearchBarOnSubmit(func() { old3++ }),
				SearchBarOnSearch(func(string) { new3++ }),
				SearchBarOnSearch(nil),
				SearchBarOnBlur(func() { blurs3++ }))
		}, 390, 80)
		defer tt3.Close()
		tt3.Frame()
		if err := tt3.Focus("搜"); err != nil {
			t.Fatal(err)
		}
		tt3.Frame()
		tt3.Type("y")
		tt3.Frame()
		tt3.Key(0, ui.KeyEnter)
		tt3.Frame()
		if old3 != 0 || new3 != 0 || blurs3 != 0 || !tt3.Focused("搜") || q3.Get() != "y" {
			t.Fatalf("OnSearch(nil) 应关闭提交回调且不回退旧回调: old=%d new=%d blurs=%d focused=%v q=%q", old3, new3, blurs3, tt3.Focused("搜"), q3.Get())
		}
	})
}
