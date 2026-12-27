package antmobile

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// uiuxMobileTabsInk 只扫描页签头部底部几行：选中项文字也是主色，不能混入
// 2px 墨条。返回纯色墨条左端、右端与宽度。
func uiuxMobileTabsInk(tt *ui.Tester, headerBottom int) (int, int, int) {
	img := tt.Image()
	b := img.Bounds()
	minX, maxX, n := b.Max.X, -1, 0
	for y := headerBottom - 8; y < headerBottom; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			p := img.RGBAAt(x, y)
			if p.R > 15 && p.R < 70 && p.G > 95 && p.G < 155 && p.B > 230 {
				if x < minX {
					minX = x
				}
				if x > maxX {
					maxX = x
				}
				n++
			}
		}
	}
	if n == 0 {
		return -1, -1, 0
	}
	return minX, maxX, maxX - minX + 1
}

// TestUIUXMobileTabsInkClamped 对齐 antd-mobile tabs.js inkApi 的
// useSpring({tension:300, clamp:true})：旧spring的active line真实
// spring过冲（扫描到右缘163、宽35，终态右缘160/宽32）后回弹；现clamped
// 曲线必须逐帧右缘/宽度不超终态、左缘单调向右并真正动起来。
func TestUIUXMobileTabsInkClamped(t *testing.T) {
	cur := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		Apply(Light())
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			Tabs(cur, []string{"首页", "订单", "我的"})
		})
	}, 390, 120)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	tt.SetLocale("zh-Hans")
	tab0, ok := tt.AccessByRole(ui.RoleTab, "首页")
	if !ok {
		t.Fatal("找不到首页Tab")
	}
	headerBottom := int(tab0.Bounds.Y + tab0.Bounds.H)
	initialMin, initialMax, initialW := uiuxMobileTabsInk(tt, headerBottom)
	if initialW != 32 || initialMax-initialMin+1 != 32 {
		t.Fatalf("初始墨条应32px宽: min=%d max=%d w=%d", initialMin, initialMax, initialW)
	}
	if err := tt.Click("我的"); err != nil {
		t.Fatalf("点击我的失败: %v", err)
	}
	tt.Frame()
	positions := []int{}
	peakW, peakMax := 0, initialMax
	for i := 0; i < 50; i++ {
		minX, maxX, w := uiuxMobileTabsInk(tt, headerBottom)
		if w == 0 {
			t.Fatalf("frame=%d 找不到主色墨条", i)
		}
		positions = append(positions, minX)
		if w > peakW {
			peakW = w
		}
		if maxX > peakMax {
			peakMax = maxX
		}
		if !tt.Animating() {
			break
		}
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
	}
	if tt.Animating() {
		t.Fatal("Tabs墨条动画未停稳")
	}
	finalMin, finalMax, finalW := uiuxMobileTabsInk(tt, headerBottom)
	if finalMin <= initialMin || finalW != initialW {
		t.Fatalf("墨条应从首页移向我的且宽不变: initial=%d..%d/%d final=%d..%d/%d", initialMin, initialMax, initialW, finalMin, finalMax, finalW)
	}
	if len(positions) < 3 {
		t.Fatalf("墨条过渡帧太少，未真正动效: positions=%v", positions)
	}
	sawIntermediate := false
	for i, x := range positions {
		if i > 0 && x < positions[i-1]-1 {
			t.Fatalf("clamped墨条左缘不应倒退: positions=%v", positions)
		}
		if x < initialMin-1 || x > finalMax {
			t.Fatalf("墨条左缘越界: x=%d initialMin=%d finalMax=%d positions=%v", x, initialMin, finalMax, positions)
		}
		if x > initialMin+1 && x < finalMin-1 {
			sawIntermediate = true
		}
	}
	if !sawIntermediate {
		t.Fatalf("墨条没有真实中间过渡: positions=%v finalMin=%d", positions, finalMin)
	}
	if peakW > finalW || peakMax > finalMax {
		t.Fatalf("Tabs墨条不应越过终态（antd clamp:true）：peakW=%d finalW=%d peakMax=%d finalMax=%d positions=%v", peakW, finalW, peakMax, finalMax, positions)
	}
	if positions[len(positions)-1] != finalMin {
		t.Fatalf("墨条终帧左缘应稳定在%d: positions=%v", finalMin, positions)
	}
}

// TestUIUXMobileTabScrollClamped 验证 Tabs、CapsuleTabs 与 JumboTabs 的
// 自动横向滚动（tabs.js scrollApi / use-tab-list-scroll.js: tension300,
// clamp:true）不再越过居中目标回弹。
// 以未选中但可见的“选项九”屏幕X为标尺：滚动时它单调减小，clamp后不得
// 低于终态X（旧spring实测可多滚约8px再回弹），且最终停稳。
func TestUIUXMobileTabScrollClamped(t *testing.T) {
	items := []string{"选项一", "选项二", "选项三", "选项四", "选项五", "选项六", "选项七", "选项八", "选项九", "选项十"}
	jumboItems := make([]JumboTab, len(items))
	for i, title := range items {
		jumboItems[i] = JumboTab{Title: title, Description: "说明"}
	}
	for _, tc := range []struct {
		name string
		view func(cur *ui.Signal[int]) ui.Element
	}{
		{"tabs", func(cur *ui.Signal[int]) ui.Element { return Tabs(cur, items) }},
		{"capsule", func(cur *ui.Signal[int]) ui.Element { return CapsuleTabs(cur, items) }},
		{"jumbo", func(cur *ui.Signal[int]) ui.Element { return JumboTabs(cur, jumboItems) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cur := ui.NewSignal(0)
			tt := ui.NewTester(func() {
				Apply(Light())
				ui.Column().Style(s.Width(s.Fill)).Children(func() {
					tc.view(cur)
				})
			}, 390, 180)
			defer tt.Close()
			tt.Frame()
			tt.Frame()
			tt.SetLocale("zh-Hans")
			r9 := func() (float32, bool) {
				a, ok := tt.AccessByRole(ui.RoleTab, "选项九")
				return a.Bounds.X, ok
			}
			initialX, ok := r9()
			if !ok {
				t.Fatal("初始找不到选项九")
			}
			cur.Set(6) // 选项七：居中滚动目标位于区间中部，不被MaxX遮住过冲。
			tt.Frame()
			var xs []float32
			for i := 0; i < 60; i++ {
				x, ok := r9()
				if !ok {
					t.Fatalf("frame=%d 找不到选项九", i)
				}
				xs = append(xs, x)
				if !tt.Animating() {
					break
				}
				tt.Advance(16 * time.Millisecond)
				tt.Frame()
			}
			if tt.Animating() {
				t.Fatal("自动滚动动画未停稳")
			}
			if len(xs) < 3 {
				t.Fatalf("滚动过渡帧太少: xs=%v", xs)
			}
			finalX := xs[len(xs)-1]
			if initialX-float32(finalX) < 100 {
				t.Fatalf("未发生足够滚动: initial=%.3f final=%.3f xs=%v", initialX, finalX, xs)
			}
			sawIntermediate := false
			for i, x := range xs {
				if x < finalX-0.02 {
					t.Fatalf("滚动越过了居中目标（旧spring过冲后回弹）: frame=%d x=%.3f final=%.3f xs=%v", i, x, finalX, xs)
				}
				if i > 0 && x > xs[i-1]+0.05 {
					t.Fatalf("clamped滚动位置不应向回走: frame=%d prev=%.3f x=%.3f xs=%v", i, xs[i-1], x, xs)
				}
				if x > finalX+0.05 && x < initialX-0.05 {
					sawIntermediate = true
				}
			}
			if !sawIntermediate {
				t.Fatalf("没有中间滚动位置: initial=%.3f final=%.3f xs=%v", initialX, finalX, xs)
			}
			if math.Abs(float64(xs[len(xs)-1]-xs[len(xs)-2])) > 0.01 {
				t.Fatalf("滚动终帧不稳定: tail=%v", xs[len(xs)-2:])
			}
			// 保持最终值再推进一帧也不应重新移动（没有滞后的回弹）。
			tt.Frame()
			if x, _ := r9(); math.Abs(float64(x-finalX)) > 0.01 {
				t.Fatalf("停稳后出现滞后回弹: before=%.3f after=%.3f", finalX, x)
			}
		})
	}
}
