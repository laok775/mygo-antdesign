package antmobile

import (
	"bytes"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// TestUIUXMobileTabsActiveLineModes 固定紧凑布局（TabsStretch(false)）隔离
// 墨条模式，对照 antd-mobile tabs.js：auto 用选中
// 文字宽，full 用整个页签宽，fixed 固定30px并居中；模式影响初始墨条和
// 切换到更长标题后的动画终态，但不改变页签本身宽度/点击/内容。
func TestUIUXMobileTabsActiveLineModes(t *testing.T) {
	items := []string{"首页", "订单详情", "我的"}
	build := func(opts ...TabsOption) (*ui.Tester, *ui.Signal[int]) {
		selected := ui.NewSignal(0)
		tt := ui.NewTester(func() {
			Apply(Light())
			Tabs(selected, items, opts...)
		}, 390, 140)
		tt.Frame()
		tt.Frame()
		tt.SetLocale("zh-Hans")
		return tt, selected
	}
	defaultTT, _ := build(TabsStretch(false))
	defer defaultTT.Close()
	autoTT, _ := build(TabsStretch(false), TabsActiveLineMode(TabsActiveLineAuto))
	defer autoTT.Close()
	if !bytes.Equal(defaultTT.Image().Pix, autoTT.Image().Pix) {
		t.Fatal("不传 TabsActiveLineMode 应与显式 TabsActiveLineAuto 逐像素一致")
	}
	for _, tc := range []struct {
		name string
		mode TabsActiveLineModeKind
	}{
		{"auto", TabsActiveLineAuto},
		{"full", TabsActiveLineFull},
		{"fixed", TabsActiveLineFixed},
		{"unknown-falls-back-auto", TabsActiveLineModeKind("unknown")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt, selected := build(TabsStretch(false), TabsActiveLineMode(tc.mode))
			defer tt.Close()
			want := func(b ui.Rect) (float32, float32) {
				switch tc.mode {
				case TabsActiveLineFull:
					return b.W, b.X
				case TabsActiveLineFixed:
					return dip30, b.X + (b.W-dip30)/2
				default:
					return b.W - 2*dip12, b.X + dip12
				}
			}
			inkBounds := func(label string) (ui.Rect, int, int, int) {
				info, ok := tt.AccessByRole(ui.RoleTab, label)
				if !ok || info.Bounds.W <= 0 || info.Bounds.H <= 0 {
					t.Fatalf("找不到页签 %q 的可访问 bounds: ok=%v info=%+v", label, ok, info)
				}
				headerBottom := int(info.Bounds.Y + info.Bounds.H)
				minX, maxX, w := uiuxMobileTabsInk(tt, headerBottom)
				if w == 0 {
					t.Fatalf("页签 %q 找不到主色墨条", label)
				}
				return info.Bounds, minX, maxX, w
			}
			check := func(stage, label string) int {
				bounds, minX, _, w := inkBounds(label)
				wantW, wantX := want(bounds)
				// uiuxMobileTabsInk 只数纯主色像素；2px 高墨条的圆角/抗锯齿边
				// 不满足阈值，所以实心像素宽比几何宽少2px，左缘约内收1px。
				if math.Abs(float64(float32(w)-(wantW-2))) > 1 {
					t.Errorf("%s 初始/终态墨条实心像素宽=%d want≈%.1f (%s bounds %.1f..%.1f)", stage, w, wantW-2, label, bounds.X, bounds.X+bounds.W)
				}
				if math.Abs(float64(float32(minX)-wantX)) > 1 {
					t.Errorf("%s 初始/终态墨条左缘=%d want≈%.1f (%s bounds %.1f..%.1f)", stage, minX, wantX, label, bounds.X, bounds.X+bounds.W)
				}
				return w
			}
			initialW := check("首页初始", "首页")
			if err := tt.Click("订单详情"); err != nil {
				t.Fatalf("点击更长标题失败: %v", err)
			}
			tt.Frame()
			for i := 0; i < 80 && tt.Animating(); i++ {
				tt.Advance(16 * time.Millisecond)
				tt.Frame()
			}
			if tt.Animating() {
				t.Fatal("切换后墨条动画未停稳")
			}
			if selected.Get() != 1 {
				t.Fatalf("点击后应选中订单详情: got=%d", selected.Get())
			}
			finalW := check("订单详情终态", "订单详情")
			if tc.mode == TabsActiveLineFixed {
				if finalW != initialW {
					t.Fatalf("fixed 墨条宽度应始终为30px: initial=%d final=%d", initialW, finalW)
				}
			} else if finalW <= initialW {
				t.Fatalf("%s 切换到更长标题后墨条应变宽: initial=%d final=%d", tc.mode, initialW, finalW)
			}
		})
	}
}
