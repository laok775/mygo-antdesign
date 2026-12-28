package antmobile

import (
	"bytes"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileDropdownOnVisibleChange(t *testing.T) {
	open := ui.NewSignal(false)
	var seen []bool
	var events []string
	chosen := -1
	tt := ui.NewTester(func() {
		Apply(Light())
		ui.Column().Style().Children(func() {
			Dropdown(open, func() {
				Button("筛选", ButtonOnClick(func() { open.Set(!open.Peek()) }))
			}, DropdownOptions([]string{"全部", "进行中"}),
				DropdownOnSelect(func(index int) {
					chosen = index
					if index == 1 {
						events = append(events, "select:1")
					} else {
						events = append(events, "select:0")
					}
				}),
				DropdownOnVisibleChange(func(visible bool) {
					seen = append(seen, visible)
					if visible {
						events = append(events, "visible:true")
					} else {
						events = append(events, "visible:false")
					}
				}),
			)
			ui.Text("外部区域")
		})
	}, 390, 300)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	if len(seen) != 0 || len(events) != 0 || chosen != -1 || tt.HasText("进行中") {
		t.Fatalf("初始关闭不应回调/展开: seen=%v events=%v chosen=%d texts=%q", seen, events, chosen, tt.Texts())
	}
	if err := tt.Click("筛选"); err != nil {
		t.Fatalf("点击筛选失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if !open.Get() || !slices.Equal(seen, []bool{true}) || !slices.Equal(events, []string{"visible:true"}) || !tt.HasText("进行中") {
		t.Fatalf("锚点打开应回调 true 并显示菜单: open=%v seen=%v events=%v texts=%q", open.Get(), seen, events, tt.Texts())
	}
	open.Set(false)
	tt.Frame()
	tt.Frame()
	if open.Get() || !slices.Equal(seen, []bool{true, false}) || !slices.Equal(events, []string{"visible:true", "visible:false"}) || chosen != -1 {
		t.Fatalf("外部 Set false 应关闭并回调 false 且不选择: open=%v seen=%v events=%v chosen=%d", open.Get(), seen, events, chosen)
	}
	if err := tt.Click("筛选"); err != nil {
		t.Fatalf("第三次点击筛选失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if !open.Get() || !slices.Equal(seen, []bool{true, false, true}) {
		t.Fatalf("再次打开应回调 true: open=%v seen=%v", open.Get(), seen)
	}
	if err := tt.Click("进行中"); err != nil {
		t.Fatalf("点击进行中失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if open.Get() || chosen != 1 || !slices.Equal(seen, []bool{true, false, true, false}) ||
		!slices.Equal(events, []string{"visible:true", "visible:false", "visible:true", "select:1", "visible:false"}) {
		t.Fatalf("选项选中应先 OnSelect 再 visible:false 并关闭: open=%v chosen=%d seen=%v events=%v", open.Get(), chosen, seen, events)
	}
	if err := tt.Click("筛选"); err != nil {
		t.Fatalf("第四次点击筛选失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if !open.Get() || !slices.Equal(seen, []bool{true, false, true, false, true}) {
		t.Fatalf("重开应回调 true: open=%v seen=%v", open.Get(), seen)
	}
	tt.ClickAt(ui.Point{X: 360, Y: 280})
	tt.Frame()
	tt.Frame()
	if open.Get() || chosen != 1 || !slices.Equal(seen, []bool{true, false, true, false, true, false}) {
		t.Fatalf("遮罩外部点击应关闭并回调 false、不改选择: open=%v chosen=%d seen=%v", open.Get(), chosen, seen)
	}
	beforeEvents := len(events)
	open.Set(true)
	tt.Frame()
	tt.Frame()
	if !open.Get() || len(seen) != 7 || !seen[6] || chosen != 1 || len(events) != beforeEvents+1 {
		t.Fatalf("外部 Set true 应回调 true 且不改选择: open=%v seen=%v chosen=%d events=%v", open.Get(), seen, chosen, events)
	}
	open.Set(false)
	tt.Frame()
	tt.Frame()
	if len(seen) != 8 || seen[7] || chosen != 1 {
		t.Fatalf("外部 Set false 应回调 false 且不改选择: seen=%v chosen=%d", seen, chosen)
	}
	open.Set(false)
	tt.Frame()
	tt.Frame()
	if len(seen) != 8 {
		t.Fatalf("同值 Set false 不应重复回调: %v", seen)
	}

	open2 := ui.NewSignal(true)
	var seen2 []bool
	var events2 []string
	chosen2 := -1
	tt2 := ui.NewTester(func() {
		Apply(Light())
		Dropdown(open2, func() {
			Button("筛选二")
		}, DropdownOptions([]string{"全部", "进行中"}),
			DropdownOnSelect(func(index int) {
				chosen2 = index
				events2 = append(events2, "select")
			}),
			DropdownOnVisibleChange(func(visible bool) {
				seen2 = append(seen2, visible)
				events2 = append(events2, "visible")
			}),
		)
	}, 390, 300)
	defer tt2.Close()
	tt2.Frame()
	tt2.Frame()
	if len(seen2) != 0 || chosen2 != -1 || !tt2.HasText("进行中") {
		t.Fatalf("初始 open=true 不应回调，菜单应显示: seen=%v chosen=%d texts=%q", seen2, chosen2, tt2.Texts())
	}
	if err := tt2.Click("进行中"); err != nil {
		t.Fatalf("初始打开点击进行中失败: %v", err)
	}
	tt2.Frame()
	tt2.Frame()
	if open2.Get() || chosen2 != 1 || !slices.Equal(seen2, []bool{false}) || !slices.Equal(events2, []string{"select", "visible"}) {
		t.Fatalf("初始打开选中关闭应 select→visible false: open=%v chosen=%d seen=%v events=%v", open2.Get(), chosen2, seen2, events2)
	}

	plainOpen := ui.NewSignal(false)
	plain := ui.NewTester(func() {
		Apply(Light())
		Dropdown(plainOpen, func() {
			Button("筛选", ButtonOnClick(func() { plainOpen.Set(!plainOpen.Peek()) }))
		}, DropdownOptions([]string{"全部", "进行中"}), DropdownOnSelect(func(int) {}))
		ui.Text("外部区域")
	}, 390, 300)
	defer plain.Close()
	nilOpen := ui.NewSignal(false)
	nilChosen := -1
	nilTT := ui.NewTester(func() {
		Apply(Light())
		Dropdown(nilOpen, func() {
			Button("筛选", ButtonOnClick(func() { nilOpen.Set(!nilOpen.Peek()) }))
		}, DropdownOptions([]string{"全部", "进行中"}),
			DropdownOnSelect(func(i int) { nilChosen = i }),
			DropdownOnVisibleChange(nil))
		ui.Text("外部区域")
	}, 390, 300)
	defer nilTT.Close()
	plain.Frame()
	nilTT.Frame()
	plain.Frame()
	nilTT.Frame()
	if !bytes.Equal(plain.Image().Pix, nilTT.Image().Pix) {
		t.Fatal("DropdownOnVisibleChange(nil) 应与未传整图一致")
	}
	if err := nilTT.Click("筛选"); err != nil {
		t.Fatalf("nil 回调点击筛选失败: %v", err)
	}
	nilTT.Frame()
	nilTT.Frame()
	if !nilOpen.Get() || !nilTT.HasText("进行中") {
		t.Fatalf("nil 回调不应阻断默认打开: open=%v texts=%q", nilOpen.Get(), nilTT.Texts())
	}
	if err := nilTT.Click("全部"); err != nil {
		t.Fatalf("nil 回调点击全部失败: %v", err)
	}
	nilTT.Frame()
	nilTT.Frame()
	if nilOpen.Get() || nilChosen != 0 || nilTT.HasText("进行中") {
		t.Fatalf("nil 回调不应阻断正常选择关闭: open=%v chosen=%d texts=%q", nilOpen.Get(), nilChosen, nilTT.Texts())
	}
}
