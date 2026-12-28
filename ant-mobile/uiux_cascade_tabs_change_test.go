package antmobile

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileCascadeOnTabsChange(t *testing.T) {
	top := ui.NewSignal(0)
	data := []CascaderOptionData{
		{Label: "浙江", Children: []CascaderOptionData{
			{Label: "杭州", Children: []CascaderOptionData{{Label: "西湖"}, {Label: "滨江"}}},
			{Label: "宁波", Children: []CascaderOptionData{{Label: "海曙"}}},
		}},
		{Label: "江苏", Children: []CascaderOptionData{
			{Label: "南京", Children: []CascaderOptionData{{Label: "玄武"}, {Label: "鼓楼"}}},
			{Label: "苏州", Children: []CascaderOptionData{{Label: "姑苏"}}},
		}},
	}
	var seen []int
	var events []string
	tt := ui.NewTester(func() {
		Apply(Light())
		CascaderViewWith(top, data,
			CascadeAriaLabels([]string{"省份", "城市", "区县"}),
			CascadeOnChange(func(path []string) {
				events = append(events, "change:"+strings.Join(path, "/"))
			}),
			CascadeOnTabsChange(func(index int) {
				seen = append(seen, index)
				events = append(events, "tabs:"+strconv.Itoa(index))
			}),
		)
	}, 390, 300)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	if len(seen) != 0 || len(events) != 0 {
		t.Fatalf("初次构建不应回调: seen=%v events=%v", seen, events)
	}
	if info, ok := tt.AccessByRole(ui.RoleTab, "城市 请选择"); !ok || !info.Selected {
		t.Fatalf("初始应激活城市页签: ok=%v info=%+v", ok, info)
	}
	if err := tt.Click("杭州"); err != nil {
		t.Fatalf("点击杭州失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if !slices.Equal(seen, []int{2}) || !slices.Equal(events, []string{"change:浙江/杭州", "tabs:2"}) {
		t.Fatalf("选中杭州后 OnChange 应先于 tabs:2: seen=%v events=%v", seen, events)
	}
	if info, ok := tt.AccessByRole(ui.RoleTab, "区县 请选择"); !ok || !info.Selected {
		t.Fatalf("选中杭州后应自动跳到区县页签: ok=%v info=%+v", ok, info)
	}
	if err := tt.Click("城市 杭州"); err != nil {
		t.Fatalf("点击城市杭州页签失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if !slices.Equal(seen, []int{2, 1}) || !slices.Equal(events, []string{"change:浙江/杭州", "tabs:2", "tabs:1"}) {
		t.Fatalf("点页签应只追加 tabs:1、无 OnChange: seen=%v events=%v", seen, events)
	}
	if info, ok := tt.AccessByRole(ui.RoleTab, "城市 杭州"); !ok || !info.Selected {
		t.Fatalf("点击后城市页签应 Selected: ok=%v info=%+v", ok, info)
	}
	if err := tt.Click("宁波"); err != nil {
		t.Fatalf("点击宁波失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if !slices.Equal(seen, []int{2, 1, 2}) ||
		!slices.Equal(events, []string{"change:浙江/杭州", "tabs:2", "tabs:1", "change:浙江/宁波", "tabs:2"}) {
		t.Fatalf("选中宁波后应 OnChange→tabs:2: seen=%v events=%v", seen, events)
	}
	if err := tt.Click("省份 浙江"); err != nil {
		t.Fatalf("点击省份浙江页签失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if !slices.Equal(seen, []int{2, 1, 2, 0}) {
		t.Fatalf("点击省份页签应 tabs:0: seen=%v", seen)
	}
	if err := tt.Click("江苏"); err != nil {
		t.Fatalf("点击江苏失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if !slices.Equal(seen, []int{2, 1, 2, 0, 1}) ||
		!slices.Equal(events, []string{"change:浙江/杭州", "tabs:2", "tabs:1", "change:浙江/宁波", "tabs:2", "tabs:0", "change:江苏", "tabs:1"}) {
		t.Fatalf("选中江苏后应 OnChange→tabs:1: seen=%v events=%v", seen, events)
	}
	nBefore := len(seen)
	if err := tt.Click("省份 江苏"); err != nil {
		t.Fatalf("点击省份江苏页签失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if len(seen) != nBefore+1 {
		t.Fatalf("切至省份页签应回调一次: seen=%v", seen)
	}
	// 江苏下未选子项仍只有一个空城市页签；点已激活的同值页签不应重复回调。
	if err := tt.Click("省份 江苏"); err != nil {
		t.Fatalf("再次点击已激活省份页签失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if len(seen) != nBefore+1 {
		t.Fatalf("已激活页签同值不应重复回调: seen=%v", seen)
	}

	nilTop := ui.NewSignal(0)
	nilTT := ui.NewTester(func() {
		Apply(Light())
		CascaderViewWith(nilTop, data,
			CascadeAriaLabels([]string{"省份", "城市", "区县"}),
			CascadeOnTabsChange(nil))
	}, 390, 300)
	defer nilTT.Close()
	nilTT.Frame()
	nilTT.Frame()
	if err := nilTT.Click("杭州"); err != nil {
		t.Fatalf("nil 回调点击杭州失败: %v", err)
	}
	nilTT.Frame()
	nilTT.Frame()
	if info, ok := nilTT.AccessByRole(ui.RoleTab, "区县 请选择"); !ok || !info.Selected {
		t.Fatalf("nil 回调不应阻断默认页签自动切换: ok=%v info=%+v", ok, info)
	}

	wheelTop := ui.NewSignal(0)
	wheelCalls := 0
	wheel := ui.NewTester(func() {
		Apply(Light())
		CascadePickerViewWith(wheelTop, data,
			CascadeAriaLabels([]string{"省份", "城市", "区县"}),
			CascadeOnTabsChange(func(int) { wheelCalls++ }))
	}, 390, 300)
	defer wheel.Close()
	wheel.Frame()
	wheel.Frame()
	wheelTop.Set(1)
	wheel.Frame()
	wheel.Frame()
	if wheelCalls != 0 {
		t.Fatalf("滚轮 CascadePickerViewWith 无页签，不应触发 onTabsChange: %d", wheelCalls)
	}
}
