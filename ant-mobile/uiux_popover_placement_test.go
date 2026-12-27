package antmobile

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// renderPopoverPlacement 在460×360浅色窗口内固定锚点：x150..210、y140..179.8。
// PopoverMenu 的单个菜单行就是整个120×47.797面板（菜单padding0），便于用可访问
// bounds验证方位。arrow=false 只测几何；箭头另有像素断言。
func renderPopoverPlacement(t *testing.T, placement PopoverPlacement, arrow bool, colored bool, topAnchor bool) (*ui.Tester, ui.Rect, ui.Rect) {
	t.Helper()
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		Apply(Light())
		col := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill))
		if topAnchor {
			col.Style(s.Padding(24))
		} else {
			col.Style(s.Padding(140, 150, 0, 150))
		}
		if colored {
			col.Style(s.Background(s.Hex("#93c5fd")))
		}
		col.Children(func() {
			btn := Button("锚点")
			var opts []PopoverOption
			if placement != "" {
				opts = append(opts, PopoverPlacementOf(placement))
			}
			if !arrow {
				opts = append(opts, PopoverArrow(false))
			}
			PopoverMenu(btn, open, []PopoverMenuItem{{Text: "菜单"}}, opts...)
		})
	}, 460, 360)
	t.Cleanup(tt.Close)
	tt.Frame()
	tt.Frame()
	anchor, ok := tt.AccessByRole(ui.RoleButton, "锚点")
	if !ok {
		t.Fatal("找不到 Popover 锚点")
	}
	menu, ok := tt.AccessByRole(ui.RoleButton, "菜单")
	if !ok {
		t.Fatal("找不到 PopoverMenu 菜单行")
	}
	return tt, anchor.Bounds, menu.Bounds
}

// TestUIUXMobilePopoverPlacements：antd-mobile Popover 支持12个现代placement
// （top/right/bottom/left × 无后缀居中 / -start贴起边 / -end贴终边）与8个旧
// 别名（normalize-placement.js）。MyGo ui.Placement已有Side+Align：无后缀沿
// 锚点居中（旧本地Bottom为左对齐，本轮校正）；-start/-end对齐锚点起/终边；
// Offset保持12，空间不足由MyGo翻面。旧别名必须归一到同结果。
func TestUIUXMobilePopoverPlacements(t *testing.T) {
	type placementCase struct {
		modern    PopoverPlacement
		legacy    PopoverPlacement // 可空
		side      string
		alignment string
	}
	cases := []placementCase{
		{PopoverBottom, "bottom", "bottom", "center"},
		{PopoverBottomStart, "bottomLeft", "bottom", "start"},
		{PopoverBottomEnd, "bottomRight", "bottom", "end"},
		{PopoverTop, "top", "top", "center"},
		{PopoverTopStart, "topLeft", "top", "start"},
		{PopoverTopEnd, "topRight", "top", "end"},
		{PopoverLeft, "left", "left", "center"},
		{PopoverLeftStart, "leftTop", "left", "start"},
		{PopoverLeftEnd, "leftBottom", "left", "end"},
		{PopoverRight, "right", "right", "center"},
		{PopoverRightStart, "rightTop", "right", "start"},
		{PopoverRightEnd, "rightBottom", "right", "end"},
	}
	check := func(t *testing.T, placement PopoverPlacement, side, alignment string) {
		t.Helper()
		_, a, m := renderPopoverPlacement(t, placement, false, false, false)
		if !uiuxPopoverMenuNear(a.X, 150) || !uiuxPopoverMenuNear(a.Y, 140) || !uiuxPopoverMenuNear(m.W, 120) {
			t.Fatalf("探针锚点/菜单几何前提变了：anchor=%+v menu=%+v", a, m)
		}
		switch side {
		case "bottom":
			if !uiuxPopoverMenuNear(m.Y, a.Y+a.H+12) {
				t.Fatalf("%s应位于锚点下方12：anchor=%+v menu=%+v", placement, a, m)
			}
		case "top":
			if !uiuxPopoverMenuNear(m.Y, a.Y-12-m.H) {
				t.Fatalf("%s应位于锚点上方12：anchor=%+v menu=%+v", placement, a, m)
			}
		case "left":
			if !uiuxPopoverMenuNear(m.X, a.X-12-m.W) {
				t.Fatalf("%s应位于锚点左侧12：anchor=%+v menu=%+v", placement, a, m)
			}
		case "right":
			if !uiuxPopoverMenuNear(m.X, a.X+a.W+12) {
				t.Fatalf("%s应位于锚点右侧12：anchor=%+v menu=%+v", placement, a, m)
			}
		}
		if side == "bottom" || side == "top" {
			switch alignment {
			case "start":
				if !uiuxPopoverMenuNear(m.X, a.X) {
					t.Fatalf("%s应贴锚点起边：anchor=%+v menu=%+v", placement, a, m)
				}
			case "end":
				if !uiuxPopoverMenuNear(m.X+m.W, a.X+a.W) {
					t.Fatalf("%s应贴锚点终边：anchor=%+v menu=%+v", placement, a, m)
				}
			default:
				if !uiuxPopoverMenuNear(m.X+m.W/2, a.X+a.W/2) {
					t.Fatalf("%s应沿锚点水平居中：anchor=%+v menu=%+v", placement, a, m)
				}
			}
		} else {
			switch alignment {
			case "start":
				if !uiuxPopoverMenuNear(m.Y, a.Y) {
					t.Fatalf("%s应贴锚点起边：anchor=%+v menu=%+v", placement, a, m)
				}
			case "end":
				if !uiuxPopoverMenuNear(m.Y+m.H, a.Y+a.H) {
					t.Fatalf("%s应贴锚点终边：anchor=%+v menu=%+v", placement, a, m)
				}
			default:
				if !uiuxPopoverMenuNear(m.Y+m.H/2, a.Y+a.H/2) {
					t.Fatalf("%s应沿锚点垂直居中：anchor=%+v menu=%+v", placement, a, m)
				}
			}
		}
	}
	for _, tc := range cases {
		t.Run("modern/"+string(tc.modern), func(t *testing.T) { check(t, tc.modern, tc.side, tc.alignment) })
		if tc.legacy != "" {
			t.Run("legacy/"+string(tc.legacy), func(t *testing.T) { check(t, tc.legacy, tc.side, tc.alignment) })
		}
	}
	t.Run("default-is-antd-top", func(t *testing.T) {
		_, a, m := renderPopoverPlacement(t, "", false, false, false)
		if !uiuxPopoverMenuNear(m.Y, a.Y-12-m.H) || !uiuxPopoverMenuNear(m.X+m.W/2, a.X+a.W/2) {
			t.Fatalf("未传placement应默认antd top并沿锚点居中：anchor=%+v menu=%+v", a, m)
		}
	})
}

func whiteArrowRow(tt *ui.Tester, y, x0, x1 int) (n, min, max int) {
	min, max = 9999, -1
	for x := x0; x < x1; x++ {
		p := tt.Image().RGBAAt(x, y)
		if p.R >= 250 && p.G >= 250 && p.B >= 250 {
			if x < min {
				min = x
			}
			if x > max {
				max = x
			}
			n++
		}
	}
	return n, min, max
}

func whiteArrowCol(tt *ui.Tester, x, y0, y1 int) (n, min, max int) {
	min, max = 9999, -1
	for y := y0; y < y1; y++ {
		p := tt.Image().RGBAAt(x, y)
		if p.R >= 250 && p.G >= 250 && p.B >= 250 {
			if y < min {
				min = y
			}
			if y > max {
				max = y
			}
			n++
		}
	}
	return n, min, max
}

// TestUIUXMobilePopoverArrow：antd-mobile arrow.js 的SVG path(30×16，圆角尖端)
// 本地按0.5缩小为15×8(bottom顶部行宽1→12，top底高12→2，left/right竖向同样
// 递减)，DrawOver从面板边向外伸8px并沿锚点中心夹在面板内12px。旧实现是固定
// 左/上16px的8×8旋转方块；蓝色背景让白箭头在gap中可辨。底部三个对齐(居中、
// start、end)虽面板x不同，箭头仍同宽同中心=锚点x180，证明确实跟随锚点。
func TestUIUXMobilePopoverArrow(t *testing.T) {
	bottomCounts := []int{1, 4, 4, 6, 8, 10, 12}
	for _, placement := range []PopoverPlacement{PopoverBottom, PopoverBottomStart, PopoverBottomEnd} {
		t.Run("bottom/"+string(placement), func(t *testing.T) {
			tt, a, m := renderPopoverPlacement(t, placement, true, true, false)
			top := int(m.Y + 0.5)
			for i, want := range bottomCounts {
				y := top - 8 + i
				n, min, max := whiteArrowRow(tt, y, int(m.X), int(m.X+m.W))
				if n != want {
					t.Fatalf("%s箭头 y=%d(top%+d)白宽=%d，want %d（1→12递增的15×8楔形）", placement, y, y-top, n, want)
				}
				if (min+max)/2 > int(a.X+a.W/2)+1 || (min+max)/2 < int(a.X+a.W/2)-1 {
					t.Fatalf("%s箭头中心=(%d+%d)/2应约锚点x%.1f，不是面板固定x16", placement, min, max, a.X+a.W/2)
				}
			}
		})
	}

	t.Run("top-points-down", func(t *testing.T) {
		tt, a, m := renderPopoverPlacement(t, PopoverTop, true, true, false)
		bottom := int(m.Y + m.H + 0.5)
		for i, want := range []int{12, 12, 10, 8, 6, 4, 2} {
			n, min, max := whiteArrowRow(tt, bottom+i, int(m.X), int(m.X+m.W))
			if n != want {
				t.Fatalf("top箭头 y=%d(bottom%+d)白宽=%d，want %d", bottom+i, i, n, want)
			}
			if (min+max)/2 > int(a.X+a.W/2)+1 || (min+max)/2 < int(a.X+a.W/2)-1 {
				t.Fatalf("top箭头应居中锚点x%.1f，got bounds[%d,%d]", a.X+a.W/2, min, max)
			}
		}
	})

	t.Run("left-points-right", func(t *testing.T) {
		tt, a, m := renderPopoverPlacement(t, PopoverLeft, true, true, false)
		right := int(m.X + m.W + 0.5)
		for i, want := range []int{12, 10, 9, 7, 6, 4, 2} {
			n, min, max := whiteArrowCol(tt, right+i, int(m.Y), int(m.Y+m.H))
			if n != want {
				t.Fatalf("left箭头 x=%d(right%+d)白高=%d，want %d", right+i, i, n, want)
			}
			if (min+max)/2 > int(a.Y+a.H/2)+1 || (min+max)/2 < int(a.Y+a.H/2)-1 {
				t.Fatalf("left箭头应居中锚点y%.1f，got bounds[%d,%d]", a.Y+a.H/2, min, max)
			}
		}
	})

	t.Run("right-points-left", func(t *testing.T) {
		tt, a, m := renderPopoverPlacement(t, PopoverRight, true, true, false)
		left := int(m.X + 0.5)
		for i, want := range []int{2, 4, 6, 7, 9, 10, 12} {
			n, min, max := whiteArrowCol(tt, left-7+i, int(m.Y), int(m.Y+m.H))
			if n != want {
				t.Fatalf("right箭头 x=%d(left%+d)白高=%d，want %d", left-7+i, i-7, n, want)
			}
			if (min+max)/2 > int(a.Y+a.H/2)+1 || (min+max)/2 < int(a.Y+a.H/2)-1 {
				t.Fatalf("right箭头应居中锚点y%.1f，got bounds[%d,%d]", a.Y+a.H/2, min, max)
			}
		}
	})

	t.Run("flipped-uses-actual-side", func(t *testing.T) {
		// 请求top但锚点在窗口顶24px，顶部空间不足MyGo翻到下方；箭头必须按
		// AttachedPlacement实际bottom向上画，而非仍按请求top向下。
		tt, a, m := renderPopoverPlacement(t, PopoverTop, true, true, true)
		if !uiuxPopoverMenuNear(m.Y, a.Y+a.H+12) {
			t.Fatalf("顶部空间不足应将top翻到锚点下方：anchor=%+v menu=%+v", a, m)
		}
		top := int(m.Y + 0.5)
		for i, want := range bottomCounts {
			n, _, _ := whiteArrowRow(tt, top-8+i, int(m.X), int(m.X+m.W))
			if n != want {
				t.Fatalf("翻面后 actual bottom箭头 y=%d白宽=%d，want %d", top-8+i, n, want)
			}
		}
	})
}
