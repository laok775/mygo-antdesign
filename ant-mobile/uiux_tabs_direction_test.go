package antmobile

import (
	"bytes"
	"math"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// uiuxTabsDirectionLum 返回像素亮度和（0..765）/3，用于 RTL 遮罩渐隐断言。
func uiuxTabsDirectionLum(tt *ui.Tester, x, y int) int {
	p := tt.Image().RGBAAt(x, y)
	return (int(p.R) + int(p.G) + int(p.B)) / 3
}

// uiuxTabsDirectionInk 返回可见页签的 Access bounds 与实心墨条像素区间。
func uiuxTabsDirectionInk(t *testing.T, tt *ui.Tester, label string) (ui.Rect, int, int, int) {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleTab, label)
	if !ok || info.Bounds.W <= 0 || info.Bounds.H <= 0 {
		t.Fatalf("找不到可见 RoleTab %q: ok=%v bounds=%+v", label, ok, info.Bounds)
	}
	bottom := int(info.Bounds.Y + info.Bounds.H)
	minX, maxX, w := uiuxMobileTabsInk(tt, bottom)
	if w == 0 {
		t.Fatalf("RoleTab %q 找不到主色墨条: bounds=%+v bottom=%d", label, info.Bounds, bottom)
	}
	return info.Bounds, minX, maxX, w
}

// uiuxTabsDirectionAssertCentered 断言选中墨条中心仍贴住选中页签中心。
func uiuxTabsDirectionAssertCentered(t *testing.T, tt *ui.Tester, label string) (int, ui.Rect) {
	t.Helper()
	b, minX, maxX, w := uiuxTabsDirectionInk(t, tt, label)
	inkCenter := float32(minX+maxX+1) / 2
	if math.Abs(float64(inkCenter-b.Center().X)) > 2.5 {
		t.Fatalf("墨条应居中贴住 RTL 选中页签 %q: inkCenter=%.2f tabCenter=%.2f ink=%d..%d w=%d bounds=%+v",
			label, inkCenter, b.Center().X, minX, maxX, w, b)
	}
	return w, b
}

// uiuxTabsDirectionBounds 取每个页签的 Access bounds（读屏/DOM 顺序按 items）。
func uiuxTabsDirectionBounds(t *testing.T, tt *ui.Tester, items []string) []ui.Rect {
	t.Helper()
	out := make([]ui.Rect, len(items))
	for i, label := range items {
		info, ok := tt.AccessByRole(ui.RoleTab, label)
		if !ok {
			t.Fatalf("找不到 RoleTab %q", label)
		}
		out[i] = info.Bounds
	}
	return out
}

// uiuxTabsDirectionAssertOrder 断言 RTL 视觉顺序：items[0] 在最右、后续依次
// 向左首尾相接（所有页签均完整可见时使用）。
func uiuxTabsDirectionAssertOrder(t *testing.T, items []string, b []ui.Rect) {
	t.Helper()
	for i, label := range items {
		if b[i].W <= 0 || b[i].H <= 0 {
			t.Fatalf("RTL 页签 %q 应完整可见: bounds=%+v", label, b[i])
		}
		if i == 0 {
			continue
		}
		if !(b[i].X < b[i-1].X) {
			t.Fatalf("RTL 应视觉从右到左: items[%d]=%q X=%.2f 应在 items[%d]=%q X=%.2f 左侧",
				i, label, b[i].X, i-1, items[i-1], b[i-1].X)
		}
		if math.Abs(float64((b[i].X+b[i].W)-b[i-1].X)) > 0.5 {
			t.Fatalf("RTL 页签应首尾相接: %q right=%.2f != %q X=%.2f", label, b[i].X+b[i].W, items[i-1], b[i-1].X)
		}
	}
}

// TestUIUXMobileTabsDirectionOptionLTRPixelSame 验证导出常量、零值/未知值
// 回退 LTR、未传/显式 LTR 整图逐像素一致；并验证默认 LTR 不继承 RTL 窗口
// 方向（上游根节点显式 style.direction='ltr'）。
func TestUIUXMobileTabsDirectionOptionLTRPixelSame(t *testing.T) {
	if string(TabsDirectionLTR) != "ltr" || string(TabsDirectionRTL) != "rtl" {
		t.Fatalf("方向常量值错误: LTR=%q RTL=%q", TabsDirectionLTR, TabsDirectionRTL)
	}
	if TabsDirectionKind("") == TabsDirectionRTL {
		t.Fatal("零值方向不应等于 TabsDirectionRTL")
	}

	items := []string{"首页", "订单详情", "我的", "设置", "更多"}
	contents := []string{"内容一", "内容二", "内容三", "内容四", "内容五"}
	build := func(opts ...TabsOption) (*ui.Tester, *ui.Signal[int]) {
		cur := ui.NewSignal(0)
		all := []TabsOption{
			TabsOnChange(func(int) {}),
			TabsContent(func(i int) { ui.Text(contents[i]) }),
		}
		all = append(all, opts...)
		tt := ui.NewTester(func() {
			Apply(Light())
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				Tabs(cur, items, all...)
			})
		}, 390, 180)
		return tt, cur
	}
	for _, tc := range []struct {
		name string
		opts []TabsOption
	}{
		{"explicit LTR", []TabsOption{TabsDirection(TabsDirectionLTR)}},
		{"zero direction", []TabsOption{TabsDirection(TabsDirectionKind(""))}},
		{"unknown direction falls back LTR", []TabsOption{TabsDirection(TabsDirectionKind("rtl-unknown"))}},
		{"nil option still LTR", []TabsOption{nil}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			base, baseCur := build()
			defer base.Close()
			got, gotCur := build(tc.opts...)
			defer got.Close()
			uiuxTabsSettle(t, base)
			uiuxTabsSettle(t, got)
			if !bytes.Equal(base.Image().Pix, got.Image().Pix) {
				t.Fatal("未传方向应与显式 LTR/零值/未知值逐像素一致（默认 LTR 不变）")
			}
			bHome := uiuxTabsTabBounds(t, base, "首页")
			if math.Abs(float64(bHome.X)) > 1 {
				t.Fatalf("LTR 默认首页应贴左缘: X=%.2f", bHome.X)
			}
			if err := base.Click("我的"); err != nil {
				t.Fatalf("基准点击我的失败: %v", err)
			}
			if err := got.Click("我的"); err != nil {
				t.Fatalf("变体点击我的失败: %v", err)
			}
			uiuxTabsSettle(t, base)
			uiuxTabsSettle(t, got)
			if !bytes.Equal(base.Image().Pix, got.Image().Pix) {
				t.Fatal("点击切换后 LTR 变体应与默认逐像素一致")
			}
			baseCur.Set(4)
			gotCur.Set(4)
			uiuxTabsSettle(t, base)
			uiuxTabsSettle(t, got)
			if !bytes.Equal(base.Image().Pix, got.Image().Pix) {
				t.Fatal("外部改选中后 LTR 变体应与默认逐像素一致")
			}
			if baseCur.Get() != 4 || gotCur.Get() != 4 || !got.HasText("内容五") {
				t.Fatalf("LTR 默认行为异常: base=%d got=%d texts=%v", baseCur.Get(), gotCur.Get(), got.Texts())
			}
		})
	}

	t.Run("default pins LTR inside RTL window", func(t *testing.T) {
		newTT := func(opts ...TabsOption) *ui.Tester {
			cur := ui.NewSignal(0)
			tt := ui.NewTester(func() {
				Apply(Light())
				ui.Column().Children(func() {
					Tabs(cur, []string{"一", "二", "三"}, opts...)
				})
			}, 390, 120)
			tt.SetDirection(ui.RightToLeft)
			uiuxTabsSettle(t, tt)
			return tt
		}
		def := newTT()
		defer def.Close()
		rtl := newTT(TabsDirection(TabsDirectionRTL))
		defer rtl.Close()
		d := uiuxTabsDirectionBounds(t, def, []string{"一", "二", "三"})
		r := uiuxTabsDirectionBounds(t, rtl, []string{"一", "二", "三"})
		if !(d[0].X < d[1].X && d[1].X < d[2].X) || math.Abs(float64(d[0].X)) > 1 {
			t.Fatalf("未传方向在 RTL 窗口内仍应固定为 LTR: %+v", d)
		}
		if !(r[0].X > r[1].X && r[1].X > r[2].X) || math.Abs(float64(r[0].X+r[0].W-390)) > 1 {
			t.Fatalf("TabsDirectionRTL 在 RTL 窗口内应保持 RTL: %+v", r)
		}
	})
}

// TestUIUXMobileTabsDirectionNativeRTLSemantics 锁定本实现的 MyGo 前提（探针
// 转为回归）：局部 Element.Direction(RightToLeft) 让横向 ScrollView 从右排布
// 并从右滚动，ScrollState.X()/ScrollTo 以“距右起点的距离”计数，滚轮向左
// （dx<0）增大 X；但 Tab 焦点顺序仍是子节点/items 顺序（与 DOM 顺序一致）。
func TestUIUXMobileTabsDirectionNativeRTLSemantics(t *testing.T) {
	st := ui.NewScrollState()
	labels := []string{"T0", "T1", "T2", "T3", "T4"}
	var btns [5]ui.Element
	tt := ui.NewTester(func() {
		Apply(Light())
		ui.Column().Direction(ui.RightToLeft).Style(s.Width(s.Fill)).Children(func() {
			ui.ScrollView().Style(
				s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Align(s.Center), s.AlignSelf(s.Stretch), s.Height(60),
			).TrackScroll(st).Children(func() {
				for i, label := range labels {
					idx := i
					b := ui.ButtonBase().Style(s.Padding(8, 12, 10, 12), s.Shrink(0), s.Width(100)).Label(label)
					b.OnClick(func() {})
					btns[idx] = b
				}
			})
		})
	}, 390, 100)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	init := make([]ui.Rect, len(labels))
	for i := range btns {
		init[i] = btns[i].Bounds()
	}
	if st.X() != 0 || st.MaxX() != 110 {
		t.Fatalf("RTL 滚动起点应在右: X=%.2f MaxX=%.2f", st.X(), st.MaxX())
	}
	if init[0].X != 290 || init[0].W != 100 || !(init[0].X > init[1].X && init[1].X > init[2].X && init[2].X > init[3].X && init[3].X > init[4].X) {
		t.Fatalf("RTL 子项应从右到左排布: %+v", init)
	}
	if err := tt.Focus("T0"); err != nil {
		t.Fatalf("聚焦 T0 失败: %v", err)
	}
	for i := 1; i < len(labels); i++ {
		tt.Key(0, ui.KeyTab)
		if !tt.Focused(labels[i]) {
			t.Fatalf("Tab 焦点顺序应仍为 items 顺序: 第%d步应在 %q", i+1, labels[i])
		}
	}
	st.ScrollTo(100, 0)
	tt.Frame()
	tt.Frame()
	if st.X() != 100 || btns[0].Bounds().X != 390 {
		t.Fatalf("ScrollTo(100) 应以距右起点计且内容右移: X=%.2f T0.X=%.2f", st.X(), btns[0].Bounds().X)
	}
	st.ScrollTo(st.MaxX(), 0)
	tt.Frame()
	tt.Frame()
	if st.X() != 110 || btns[4].Bounds().X != 0 {
		t.Fatalf("ScrollTo(MaxX) 应把末项贴左缘: X=%.2f T4.X=%.2f", st.X(), btns[4].Bounds().X)
	}
	st.ScrollTo(0, 0)
	tt.Frame()
	tt.Frame()
	tt.Scroll(ui.Point{X: 195, Y: 20}, -60, 0)
	for i := 0; i < 10; i++ {
		tt.Frame()
	}
	if math.Abs(float64(st.X()-60)) > 1 {
		t.Fatalf("RTL 向左滚轮应增大 X 到约60: X=%.2f", st.X())
	}
	tt.Scroll(ui.Point{X: 195, Y: 20}, 60, 0)
	for i := 0; i < 10; i++ {
		tt.Frame()
	}
	if math.Abs(float64(st.X())) > 1 {
		t.Fatalf("RTL 向右滚轮应回起点: X=%.2f", st.X())
	}
}

// TestUIUXMobileTabsDirectionRTLGeometryAndInk 覆盖 RTL 页签顺序镜像与墨条：
// 紧凑/拉伸、auto/full/fixed/未知值、初始/点击切换、内容不足/溢出、动态
// 标题测量与 resize。默认（不传 activeLineMode）与显式 auto 的 RTL 整图相等。
func TestUIUXMobileTabsDirectionRTLGeometryAndInk(t *testing.T) {
	items := []string{"首页", "订单详情", "我的", "设置"}
	newCompact := func(mode TabsActiveLineModeKind, opts ...TabsOption) (*ui.Tester, *ui.Signal[int]) {
		cur := ui.NewSignal(0)
		all := []TabsOption{
			TabsDirection(TabsDirectionRTL),
			TabsStretch(false),
			TabsContent(func(i int) { ui.Text("内容" + items[i]) }),
		}
		if mode != "" {
			all = append(all, TabsActiveLineMode(mode))
		}
		all = append(all, opts...)
		tt := ui.NewTester(func() {
			Apply(Light())
			Tabs(cur, items, all...)
		}, 390, 140)
		return tt, cur
	}

	t.Run("compact active line modes", func(t *testing.T) {
		checkInk := func(t *testing.T, tt *ui.Tester, label string, mode TabsActiveLineModeKind) {
			t.Helper()
			b, minX, maxX, w := uiuxTabsDirectionInk(t, tt, label)
			var wantX, wantW float32
			switch mode {
			case TabsActiveLineFull:
				wantX, wantW = b.X, b.W
			case TabsActiveLineFixed:
				wantX, wantW = b.X+(b.W-dip30)/2, dip30
			default:
				wantX, wantW = b.X+dip12, b.W-2*dip12
			}
			if math.Abs(float64(float32(w)-(wantW-2))) > 1 {
				t.Fatalf("%s %q 墨条实心宽=%d want≈%.1f bounds=%+v", mode, label, w, wantW-2, b)
			}
			if math.Abs(float64(float32(minX)-wantX)) > 2 {
				t.Fatalf("%s %q 墨条左缘=%d want≈%.1f bounds=%+v", mode, label, minX, wantX, b)
			}
			if center := float32(minX+maxX+1) / 2; math.Abs(float64(center-b.Center().X)) > 2.5 {
				t.Fatalf("%s %q 墨条中心=%.1f 应贴住页签中心=%.1f", mode, label, center, b.Center().X)
			}
		}
		for _, tc := range []struct {
			name string
			mode TabsActiveLineModeKind
		}{
			{"default auto", ""},
			{"auto", TabsActiveLineAuto},
			{"full", TabsActiveLineFull},
			{"fixed", TabsActiveLineFixed},
			{"unknown falls back auto", TabsActiveLineModeKind("unknown")},
		} {
			t.Run(tc.name, func(t *testing.T) {
				tt, cur := newCompact(tc.mode)
				defer tt.Close()
				uiuxTabsSettle(t, tt)
				b := uiuxTabsDirectionBounds(t, tt, items)
				uiuxTabsDirectionAssertOrder(t, items, b)
				if math.Abs(float64(b[0].X+b[0].W-390)) > 1 {
					t.Fatalf("RTL 首项应贴右缘: %+v", b[0])
				}
				bHome := uiuxTabsTabBounds(t, tt, "首页")
				if math.Abs(float64(bHome.X)) <= 1 {
					t.Fatal("RTL 首页不应在左缘（顺序未镜像）")
				}
				checkInk(t, tt, "首页", tc.mode)
				if err := tt.Click("订单详情"); err != nil {
					t.Fatalf("点击订单详情失败: %v", err)
				}
				uiuxTabsSettle(t, tt)
				if cur.Get() != 1 || !tt.HasText("内容订单详情") {
					t.Fatalf("点击后 cur=%d texts=%v", cur.Get(), tt.Texts())
				}
				checkInk(t, tt, "订单详情", tc.mode)
				if err := tt.Click("设置"); err != nil {
					t.Fatalf("点击设置失败: %v", err)
				}
				uiuxTabsSettle(t, tt)
				if cur.Get() != 3 {
					t.Fatalf("点击设置后 cur=%d", cur.Get())
				}
				checkInk(t, tt, "设置", tc.mode)
				uiuxTabsAssertRest(t, tt, "compact "+tc.name)
			})
		}

		// 未传与显式 auto、未知值 auto 的 RTL 整图应逐像素一致。
		def, _ := newCompact("")
		defer def.Close()
		auto, _ := newCompact(TabsActiveLineAuto)
		defer auto.Close()
		unknown, _ := newCompact(TabsActiveLineModeKind("unknown"))
		defer unknown.Close()
		uiuxTabsSettle(t, def)
		uiuxTabsSettle(t, auto)
		uiuxTabsSettle(t, unknown)
		if !bytes.Equal(def.Image().Pix, auto.Image().Pix) {
			t.Fatal("RTL 未传 TabsActiveLineMode 应与显式 Auto 逐像素一致")
		}
		if !bytes.Equal(auto.Image().Pix, unknown.Image().Pix) {
			t.Fatal("RTL 未知 activeLineMode 应回退 Auto 并逐像素一致")
		}
	})

	// 内容不足：紧凑页签仍靠右（RTL 起点），选中末项不产生负向滚动。
	t.Run("insufficient content stays right anchored", func(t *testing.T) {
		tt, cur := newCompact(TabsActiveLineAuto, TabsAutoScroll(true))
		defer tt.Close()
		uiuxTabsSettle(t, tt)
		b := uiuxTabsDirectionBounds(t, tt, items)
		uiuxTabsDirectionAssertOrder(t, items, b)
		if math.Abs(float64(b[0].X+b[0].W-390)) > 1 {
			t.Fatalf("内容不足时 RTL 首项仍应贴右缘: %+v", b[0])
		}
		if b[3].X <= 1 {
			t.Fatalf("内容不足时末项应仍在视口内且不贴左缘（右靠齐）: %+v", b[3])
		}
		cur.Set(3)
		uiuxTabsSettle(t, tt)
		after := uiuxTabsDirectionBounds(t, tt, items)
		uiuxTabsDirectionAssertOrder(t, items, after)
		if math.Abs(float64(after[0].X-b[0].X)) > 0.5 || math.Abs(float64(after[3].X-b[3].X)) > 0.5 {
			t.Fatalf("内容不足时选中末项不应滚动: before=%+v after=%+v", b, after)
		}
		uiuxTabsDirectionAssertCentered(t, tt, "设置")
		if cur.Get() != 3 || !tt.HasText("内容设置") {
			t.Fatalf("选中末项后 cur=%d texts=%v", cur.Get(), tt.Texts())
		}
	})

	// 拉伸：页签从右往左等分 390；auto/full/fixed 墨条随拉伸后的页签居中/铺满。
	t.Run("stretch and resize", func(t *testing.T) {
		items3 := []string{"首页", "订单详情", "我的"}
		build := func(opts ...TabsOption) (*ui.Tester, *ui.Signal[int]) {
			cur := ui.NewSignal(0)
			all := []TabsOption{
				TabsDirection(TabsDirectionRTL),
				TabsContent(func(i int) { ui.Text("内容" + items3[i]) }),
			}
			all = append(all, opts...)
			tt := ui.NewTester(func() {
				Apply(Light())
				Tabs(cur, items3, all...)
			}, 390, 140)
			return tt, cur
		}
		compact, _ := build(TabsStretch(false))
		defer compact.Close()
		uiuxTabsSettle(t, compact)
		compactBounds := uiuxTabsDirectionBounds(t, compact, items3)

		stretched, cur := build()
		defer stretched.Close()
		uiuxTabsSettle(t, stretched)
		b := uiuxTabsDirectionBounds(t, stretched, items3)
		uiuxTabsDirectionAssertOrder(t, items3, b)
		var total float32
		for _, r := range b {
			total += r.W
		}
		if math.Abs(float64(total-390)) > 1 || math.Abs(float64(b[0].X+b[0].W-390)) > 1 {
			t.Fatalf("RTL 默认 stretch 应从右铺满 390: total=%.2f bounds=%+v", total, b)
		}
		for i := range items3 {
			if b[i].W <= compactBounds[i].W+20 {
				t.Fatalf("RTL 页签[%d] 拉伸后应更宽: compact=%.2f stretch=%.2f", i, compactBounds[i].W, b[i].W)
			}
		}
		// auto：墨条宽跟随实际文字宽，并居中于拉伸页签。
		textW0 := compactBounds[0].W - 2*dip12
		minX, maxX, w := uiuxMobileTabsInk(stretched, int(b[0].Y+b[0].H))
		if w == 0 || math.Abs(float64(float32(w)-(textW0-2))) > 1 {
			t.Fatalf("RTL stretch auto 墨条实心宽=%d want≈%.1f", w, textW0-2)
		}
		if center := float32(minX+maxX+1) / 2; math.Abs(float64(center-b[0].Center().X)) > 2 {
			t.Fatalf("RTL stretch auto 墨条应居中: inkCenter=%.1f tabCenter=%.1f", center, b[0].Center().X)
		}
		// full / fixed 在 stretch 下同样保持 RTL 居中几何。
		full, _ := build(TabsActiveLineMode(TabsActiveLineFull))
		defer full.Close()
		uiuxTabsSettle(t, full)
		fb, fmin, fmax, fw := uiuxTabsDirectionInk(t, full, "首页")
		if fw == 0 || math.Abs(float64(float32(fw)-(fb.W-2))) > 1 ||
			math.Abs(float64(float32(fmin)-fb.X)) > 2 || math.Abs(float64(float32(fmax)-(fb.X+fb.W-1))) > 2 {
			t.Fatalf("RTL stretch full 墨条应铺满整页签: ink=%d..%d w=%d bounds=%+v", fmin, fmax, fw, fb)
		}
		fixed, _ := build(TabsActiveLineMode(TabsActiveLineFixed))
		defer fixed.Close()
		uiuxTabsSettle(t, fixed)
		xb, xmin, xmax, xw := uiuxTabsDirectionInk(t, fixed, "首页")
		if math.Abs(float64(float32(xw)-(dip30-2))) > 1 {
			t.Fatalf("RTL stretch fixed 墨条实心宽应约28px: got=%d", xw)
		}
		if center := float32(xmin+xmax+1) / 2; math.Abs(float64(center-xb.Center().X)) > 2 {
			t.Fatalf("RTL stretch fixed 墨条应居中: ink=%.1f tab=%.1f", center, xb.Center().X)
		}
		// 切换后墨条跟随，再 Resize 300 重新分配拉伸宽并保持居中。
		cur.Set(1)
		uiuxTabsSettle(t, stretched)
		uiuxTabsDirectionAssertCentered(t, stretched, "订单详情")
		stretched.Resize(300, 140)
		uiuxTabsSettle(t, stretched)
		r := uiuxTabsDirectionBounds(t, stretched, items3)
		uiuxTabsDirectionAssertOrder(t, items3, r)
		var resizedTotal float32
		for _, rr := range r {
			resizedTotal += rr.W
		}
		if math.Abs(float64(resizedTotal-300)) > 1 || math.Abs(float64(r[0].X+r[0].W-300)) > 1 {
			t.Fatalf("RTL resize 300 后应从右铺满 300: total=%.2f bounds=%+v", resizedTotal, r)
		}
		uiuxTabsDirectionAssertCentered(t, stretched, "订单详情")
		uiuxTabsAssertRest(t, stretched, "RTL stretch resize")
	})

	// 动态富标题：选中标题变长时 auto 墨条随新测量变宽并居中；其它标题变长
	// 只移动布局，不改变选中/内容/OnChange。
	t.Run("dynamic title measurements", func(t *testing.T) {
		labels := []string{"一", "二", "三", "四"}
		titles := make([]*ui.Signal[string], len(labels))
		for i := range titles {
			titles[i] = ui.NewSignal("短")
		}
		cur := ui.NewSignal(1)
		changed := -1
		tt := ui.NewTester(func() {
			Apply(Light())
			Tabs(cur, labels,
				TabsDirection(TabsDirectionRTL),
				TabsStretch(false),
				TabsAutoScroll(false),
				TabsTitleContent(func(i int) ui.Element { return ui.Text(titles[i]) }),
				TabsOnChange(func(i int) { changed = i }),
				TabsContent(func(i int) { ui.Text("动态内容" + labels[i]) }),
			)
		}, 390, 120)
		defer tt.Close()
		uiuxTabsSettle(t, tt)
		oldB, _, _, oldW := uiuxTabsDirectionInk(t, tt, "二")
		if !tt.HasText("动态内容二") || changed != -1 {
			t.Fatalf("初始内容/OnChange 异常: texts=%v changed=%d", tt.Texts(), changed)
		}
		titles[1].Set("订单详情加长标题呀")
		uiuxTabsSettle(t, tt)
		newB, newMin, newMax, newW := uiuxTabsDirectionInk(t, tt, "二")
		if newB.W <= oldB.W+100 {
			t.Fatalf("选中自定义标题变长后页签应更宽: old=%.2f new=%.2f", oldB.W, newB.W)
		}
		if newW <= oldW+100 {
			t.Fatalf("选中自定义标题变长后 auto 墨条应随测量变宽: old=%d new=%d", oldW, newW)
		}
		if math.Abs(float64((newB.X+newB.W)-(oldB.X+oldB.W))) > 0.5 {
			t.Fatalf("RTL autoScroll=false 下选中标题变长应保持右缘(不滚): oldRight=%.2f newRight=%.2f", oldB.X+oldB.W, newB.X+newB.W)
		}
		if inkCenter := float32(newMin+newMax+1) / 2; math.Abs(float64(inkCenter-newB.Center().X)) > 2.5 {
			t.Fatalf("变长后墨条应居中贴住新测量页签: ink=%d..%d center=%.1f bounds=%+v", newMin, newMax, inkCenter, newB)
		}
		if cur.Get() != 1 || changed != -1 || !tt.HasText("动态内容二") || tt.HasText("动态内容一") {
			t.Fatalf("标题变长不应改选中/内容/OnChange: cur=%d changed=%d texts=%v", cur.Get(), changed, tt.Texts())
		}
		// 选中项右侧（items[0]）的标题变长：RTL 布局下选中项整体左移，墨条仍居中。
		titles[0].Set("第一项标题也变长了很多")
		uiuxTabsSettle(t, tt)
		shiftB, shiftMin, shiftMax, _ := uiuxTabsDirectionInk(t, tt, "二")
		if shiftB.X >= newB.X {
			t.Fatalf("RTL 右侧前项变宽应把选中项向左推: before X=%.2f after X=%.2f", newB.X, shiftB.X)
		}
		if inkCenter := float32(shiftMin+shiftMax+1) / 2; math.Abs(float64(inkCenter-shiftB.Center().X)) > 2.5 {
			t.Fatalf("前项变宽后墨条仍应贴近选中页签: inkCenter=%.1f tabCenter=%.1f", inkCenter, shiftB.Center().X)
		}
		uiuxTabsAssertRest(t, tt, "RTL 动态标题")
	})
}

// TestUIUXMobileTabsDirectionRTLAutoScroll 覆盖 RTL 自动滚动：首项贴右缘、
// 中间项居中、末项贴左缘；初始选中；autoScroll=false 手动滚轮（向左增大 X）
// 保持选中/内容、选中变化与 resize 重新居中、header 变宽保持滚动 X。
func TestUIUXMobileTabsDirectionRTLAutoScroll(t *testing.T) {
	newTen := func(initial int, opts ...TabsOption) (*ui.Tester, *ui.Signal[int], *int) {
		cur := ui.NewSignal(initial)
		changed := new(int)
		*changed = -1
		all := []TabsOption{
			TabsDirection(TabsDirectionRTL),
			TabsOnChange(func(i int) { *changed = i }),
			TabsContent(func(i int) { ui.Text(uiuxTabsAutoScrollContents[i]) }),
		}
		all = append(all, opts...)
		tt := ui.NewTester(func() {
			Apply(Light())
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				Tabs(cur, uiuxTabsAutoScrollItems, all...)
			})
		}, 390, 180)
		return tt, cur, changed
	}

	t.Run("initial and switch centering with boundaries", func(t *testing.T) {
		tt, cur, changed := newTen(0)
		defer tt.Close()
		uiuxTabsSettle(t, tt)
		b0 := uiuxTabsTabBounds(t, tt, "选项一")
		if b0.W <= 0 || math.Abs(float64(b0.X+b0.W-390)) > 1 {
			t.Fatalf("RTL 初始选中首项应贴右缘: %+v", b0)
		}
		uiuxTabsDirectionAssertCentered(t, tt, "选项一")
		if *changed != -1 || !tt.HasText("内容一") || tt.HasText("内容二") {
			t.Fatalf("初始内容/OnChange 异常: changed=%d texts=%v", *changed, tt.Texts())
		}
		// 中间项：滚到视口中心 195，墨条中心贴住选中项。
		cur.Set(5)
		uiuxTabsSettle(t, tt)
		sel := uiuxTabsTabBounds(t, tt, "选项六")
		if sel.W <= 0 || math.Abs(float64(sel.Center().X-195)) > 2 {
			t.Fatalf("RTL 选中中间项应滚到视口中心: %+v center=%.2f", sel, sel.Center().X)
		}
		uiuxTabsDirectionAssertCentered(t, tt, "选项六")
		if !tt.HasText("内容六") || tt.HasText("内容一") || *changed != -1 {
			t.Fatalf("外部切中间项内容/OnChange 异常: changed=%d texts=%v", *changed, tt.Texts())
		}
		if info, ok := tt.AccessByRole(ui.RoleTab, "选项六"); !ok || !info.Selected {
			t.Fatalf("选项六应为选中: ok=%v info=%+v", ok, info)
		}
		// 末项：右起点滚动已到 MaxX，选中末项贴左缘。
		cur.Set(9)
		uiuxTabsSettle(t, tt)
		last := uiuxTabsTabBounds(t, tt, "选项十")
		if last.W <= 0 || math.Abs(float64(last.X)) > 1 {
			t.Fatalf("RTL 选中末项应滚到左缘: %+v", last)
		}
		uiuxTabsDirectionAssertCentered(t, tt, "选项十")
		if !tt.HasText("内容十") || tt.HasText("内容六") {
			t.Fatalf("切末项内容异常: %v", tt.Texts())
		}
		// 回到首项：滚回起点，首项重新贴右缘。
		cur.Set(0)
		uiuxTabsSettle(t, tt)
		back := uiuxTabsTabBounds(t, tt, "选项一")
		if math.Abs(float64(back.X-b0.X)) > 1 || math.Abs(float64(back.X+back.W-390)) > 1 {
			t.Fatalf("RTL 回到首项应滚回起点: before=%+v after=%+v", b0, back)
		}
		uiuxTabsDirectionAssertCentered(t, tt, "选项一")
		uiuxTabsAssertRest(t, tt, "RTL autoScroll 首/中/末")

		// 初始即选中中间项/末项也要在首帧定位到中心/边界。
		midTT, midCur, midChanged := newTen(5)
		defer midTT.Close()
		uiuxTabsSettle(t, midTT)
		midSel := uiuxTabsTabBounds(t, midTT, "选项六")
		if midCur.Get() != 5 || *midChanged != -1 {
			t.Fatalf("初始选中中间项 cur=%d changed=%d", midCur.Get(), *midChanged)
		}
		if midSel.W <= 0 || math.Abs(float64(midSel.Center().X-195)) > 2 {
			t.Fatalf("RTL 初始即选中中间项应居首帧定位: %+v center=%.2f", midSel, midSel.Center().X)
		}
		uiuxTabsDirectionAssertCentered(t, midTT, "选项六")
		if !midTT.HasText("内容六") || midTT.HasText("内容一") {
			t.Fatalf("初始中间项内容异常: %v", midTT.Texts())
		}
		lastTT, lastCur, _ := newTen(9)
		defer lastTT.Close()
		uiuxTabsSettle(t, lastTT)
		lastInit := uiuxTabsTabBounds(t, lastTT, "选项十")
		if lastCur.Get() != 9 || lastInit.W <= 0 || math.Abs(float64(lastInit.X)) > 1 {
			t.Fatalf("RTL 初始即选中末项应贴左缘: cur=%d bounds=%+v", lastCur.Get(), lastInit)
		}
		uiuxTabsDirectionAssertCentered(t, lastTT, "选项十")
	})

	t.Run("autoScroll=false manual wheel selection and resize", func(t *testing.T) {
		items := append(append([]string{}, uiuxTabsAutoScrollItems...), "选项十一", "选项十二")
		contents := append(append([]string{}, uiuxTabsAutoScrollContents...), "内容十一", "内容十二")
		cur := ui.NewSignal(0)
		changed := -1
		tt := ui.NewTester(func() {
			Apply(Light())
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				Tabs(cur, items,
					TabsDirection(TabsDirectionRTL),
					TabsAutoScroll(false),
					TabsOnChange(func(i int) { changed = i }),
					TabsContent(func(i int) { ui.Text(contents[i]) }),
				)
			})
		}, 390, 180)
		defer tt.Close()
		uiuxTabsSettle(t, tt)
		first := uiuxTabsTabBounds(t, tt, "选项一")
		if first.W <= 0 || math.Abs(float64(first.X+first.W-390)) > 1 {
			t.Fatalf("RTL autoScroll=false 初始首项应贴右缘: %+v", first)
		}
		// 选中变化仍自动居中（对应上游 fromMutation=false）。
		cur.Set(6)
		uiuxTabsSettle(t, tt)
		sel := uiuxTabsTabBounds(t, tt, "选项七")
		if sel.W <= 0 || math.Abs(float64(sel.Center().X-195)) > 2 {
			t.Fatalf("RTL autoScroll=false 选中变化仍应居中: %+v center=%.2f", sel, sel.Center().X)
		}
		if cur.Get() != 6 || changed != -1 || !tt.HasText("内容七") || tt.HasText("内容一") {
			t.Fatalf("选中变化内容/OnChange 异常: cur=%d changed=%d texts=%v", cur.Get(), changed, tt.Texts())
		}
		uiuxTabsDirectionAssertCentered(t, tt, "选项七")
		// RTL 滚轮向左（dx<0）使 ScrollState.X 增大：选中项向右移动 60。
		tt.Scroll(ui.Point{X: 195, Y: 20}, -60, 0)
		uiuxTabsSettle(t, tt)
		afterWheel := uiuxTabsTabBounds(t, tt, "选项七")
		if afterWheel.X-sel.X < 10 {
			t.Fatalf("RTL 向左滚轮应把选中项右移(X 增大): before=%.2f after=%.2f", sel.X, afterWheel.X)
		}
		if cur.Get() != 6 || changed != -1 || !tt.HasText("内容七") || tt.HasText("内容八") {
			t.Fatalf("手动滚轮不应改选中/内容/OnChange: cur=%d changed=%d texts=%v", cur.Get(), changed, tt.Texts())
		}
		uiuxTabsDirectionAssertCentered(t, tt, "选项七")
		// 反向滚轮（dx>0）使 X 减小、选中项左移。
		tt.Scroll(ui.Point{X: 195, Y: 20}, 120, 0)
		uiuxTabsSettle(t, tt)
		afterBack := uiuxTabsTabBounds(t, tt, "选项七")
		if afterWheel.X-afterBack.X < 10 {
			t.Fatalf("RTL 向右滚轮应把选中项左移(X 减小): afterWheel=%.2f afterBack=%.2f", afterWheel.X, afterBack.X)
		}
		if cur.Get() != 6 || changed != -1 || !tt.HasText("内容七") {
			t.Fatalf("反向手动滚轮不应改选中/内容: cur=%d changed=%d texts=%v", cur.Get(), changed, tt.Texts())
		}
		uiuxTabsDirectionAssertCentered(t, tt, "选项七")
		uiuxTabsAssertRest(t, tt, "RTL false 手动滚轮后")
		// 手动滚动后选其它项：重新自动居中。
		cur.Set(7)
		uiuxTabsSettle(t, tt)
		sel8 := uiuxTabsTabBounds(t, tt, "选项八")
		if sel8.W <= 0 || math.Abs(float64(sel8.Center().X-195)) > 2 {
			t.Fatalf("手动滚动后选其它项应重新居中: %+v center=%.2f", sel8, sel8.Center().X)
		}
		if cur.Get() != 7 || !tt.HasText("内容八") || changed != -1 {
			t.Fatalf("选其它项 cur=%d changed=%d texts=%v", cur.Get(), changed, tt.Texts())
		}
		uiuxTabsDirectionAssertCentered(t, tt, "选项八")
		// 视口宽度变化：autoScroll=false 仍重新自动居中到新中心 150。
		tt.Resize(300, 180)
		uiuxTabsSettle(t, tt)
		resized := uiuxTabsTabBounds(t, tt, "选项八")
		if resized.W <= 0 || math.Abs(float64(resized.Center().X-150)) > 2 {
			t.Fatalf("RTL autoScroll=false resize 300 应重新居中于 150: %+v center=%.2f", resized, resized.Center().X)
		}
		if cur.Get() != 7 || changed != -1 || !tt.HasText("内容八") || tt.HasText("内容七") {
			t.Fatalf("resize 不应改选中/内容/OnChange: cur=%d changed=%d texts=%v", cur.Get(), changed, tt.Texts())
		}
		uiuxTabsDirectionAssertCentered(t, tt, "选项八")
		uiuxTabsAssertRest(t, tt, "RTL false resize 后")
	})

	t.Run("autoScroll=false header mutation keeps RTL scroll", func(t *testing.T) {
		labels := uiuxTabsAutoScrollItems
		titles := make([]*ui.Signal[string], len(labels))
		for i := range titles {
			titles[i] = ui.NewSignal("标题")
		}
		cur := ui.NewSignal(7)
		changed := -1
		tt := ui.NewTester(func() {
			Apply(Light())
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				Tabs(cur, labels,
					TabsDirection(TabsDirectionRTL),
					TabsAutoScroll(false),
					TabsTitleContent(func(i int) ui.Element { return ui.Text(titles[i]) }),
					TabsOnChange(func(i int) { changed = i }),
					TabsContent(func(i int) { ui.Text(uiuxTabsAutoScrollContents[i]) }),
				)
			})
		}, 390, 180)
		defer tt.Close()
		uiuxTabsSettle(t, tt)
		sel0, ink0Min, ink0Max, ink0W := uiuxTabsDirectionInk(t, tt, "选项八")
		if sel0.W <= 0 || cur.Get() != 7 || changed != -1 || !tt.HasText("内容八") {
			t.Fatalf("RTL false 初始靠后项应定位/显示: bounds=%+v cur=%d changed=%d texts=%v", sel0, cur.Get(), changed, tt.Texts())
		}
		if inkCenter := float32(ink0Min+ink0Max+1) / 2; math.Abs(float64(inkCenter-sel0.Center().X)) > 2.5 {
			t.Fatalf("初始墨条应贴住选项八: inkCenter=%.1f tab=%.1f", inkCenter, sel0.Center().X)
		}
		// 改变选中项之后的第 10 项标题：RTL 下更靠左的后续项变宽只增大
		// maxScroll，autoScroll=false 必须保持 X（选中项位置不动）。
		titles[9].Set("非常长的页签标题内容")
		uiuxTabsSettle(t, tt)
		sel1 := uiuxTabsTabBounds(t, tt, "选项八")
		if math.Abs(float64(sel1.X-sel0.X)) > 0.5 {
			t.Fatalf("RTL autoScroll=false header 宽度变化不应改滚动 X: X %.2f -> %.2f", sel0.X, sel1.X)
		}
		if cur.Get() != 7 || changed != -1 || !tt.HasText("内容八") || tt.HasText("内容九") {
			t.Fatalf("header 变化不应改选中/内容/OnChange: cur=%d changed=%d texts=%v", cur.Get(), changed, tt.Texts())
		}
		uiuxTabsAssertRest(t, tt, "RTL false 后续标题变长")
		// 选中页签自身标题变长：保持滚动 X（右缘不动）、墨条随新测量变宽且居中。
		titles[7].Set("选中页标题加长")
		uiuxTabsSettle(t, tt)
		sel2, ink2Min, ink2Max, ink2W := uiuxTabsDirectionInk(t, tt, "选项八")
		if sel2.W <= sel0.W+50 {
			t.Fatalf("选中标题变长后页签应更宽: before=%.2f after=%.2f", sel0.W, sel2.W)
		}
		if math.Abs(float64((sel2.X+sel2.W)-(sel0.X+sel0.W))) > 0.5 {
			t.Fatalf("RTL autoScroll=false 选中标题变长应保持右缘/滚动 X: oldRight=%.2f newRight=%.2f", sel0.X+sel0.W, sel2.X+sel2.W)
		}
		if ink2W <= ink0W+40 {
			t.Fatalf("选中标题变长后墨条应随新测量变宽: before=%d after=%d", ink0W, ink2W)
		}
		if inkCenter := float32(ink2Min+ink2Max+1) / 2; math.Abs(float64(inkCenter-sel2.Center().X)) > 2.5 {
			t.Fatalf("选中标题变长后墨条仍应贴住选中页签: inkCenter=%.1f tab=%.1f", inkCenter, sel2.Center().X)
		}
		if info, ok := tt.AccessByRole(ui.RoleTab, "选项八"); !ok || !info.Selected || cur.Get() != 7 || changed != -1 {
			t.Fatalf("选中标题变化后 ARIA/OnChange 异常: ok=%v info=%+v cur=%d changed=%d", ok, info, cur.Get(), changed)
		}
		if !tt.HasText("内容八") || tt.HasText("内容九") {
			t.Fatalf("选中标题变化后内容异常: %v", tt.Texts())
		}
		uiuxTabsAssertRest(t, tt, "RTL false 选中标题变长")
	})
}

// TestUIUXMobileTabsDirectionRTLMasks 用实心自定义标题块探测 RTL 遮罩像素：
// 初始 X=0 左遮罩淡出、右遮罩隐藏；向左滚到中间两者淡出；到 MaxX 后左遮罩
// 隐藏、右遮罩淡出。同图 LTR 的左右显隐保持不变（不误交换）。
func TestUIUXMobileTabsDirectionRTLMasks(t *testing.T) {
	build := func(direction TabsDirectionKind) *ui.Tester {
		tt := ui.NewTester(func() {
			Apply(Light())
			Tabs(ui.NewSignal(0), []string{"A", "B", "C", "D", "E"},
				TabsDirection(direction),
				TabsStretch(false),
				TabsAutoScroll(false),
				TabsActiveLineMode(TabsActiveLineFull),
				TabsTitleContent(func(int) ui.Element {
					return ui.Box().Style(s.Width(100), s.Height(20), s.Background(s.RGB(0, 0, 0)))
				}),
			)
		}, 390, 100)
		uiuxTabsSettle(t, tt)
		return tt
	}

	t.Run("RTL swaps left and right mask visibility", func(t *testing.T) {
		tt := build(TabsDirectionRTL)
		defer tt.Close()
		// 初始 X=0：视觉左侧仍有隐藏内容 → 左遮罩淡出实心块（0,2,5 变浅）；
		// 视觉右侧是起点 → 右遮罩隐藏，靠近右缘的 x=365 实心块仍纯黑。
		if l0, l2, l5 := uiuxTabsDirectionLum(tt, 0, 10), uiuxTabsDirectionLum(tt, 2, 10), uiuxTabsDirectionLum(tt, 5, 10); l0 >= 255 || l0 <= l2 || l2 <= l5 || l5 <= 80 {
			t.Fatalf("RTL 初始左遮罩应从左缘淡出: lum(0,2,5)=%d,%d,%d", l0, l2, l5)
		}
		if l := uiuxTabsDirectionLum(tt, 30, 10); l > 10 {
			t.Fatalf("RTL 初始左遮罩 30px 处应完全透出实心块: lum=%d", l)
		}
		if l := uiuxTabsDirectionLum(tt, 365, 10); l > 10 {
			t.Fatalf("RTL 初始右遮罩应隐藏（靠右缘实心块不应被淡出）: lum=%d", l)
		}
		// 向左滚轮 -100：X=100，两端都有隐藏内容 → 两侧遮罩同时淡出。
		tt.Scroll(ui.Point{X: 195, Y: 20}, -100, 0)
		uiuxTabsSettle(t, tt)
		if l := uiuxTabsDirectionLum(tt, 12, 10); l < 80 || l > 254 {
			t.Fatalf("RTL 中段左遮罩应淡出内容: lum(12)=%d", l)
		}
		if l := uiuxTabsDirectionLum(tt, 30, 10); l > 10 {
			t.Fatalf("RTL 中段左遮罩 30px 处应透明: lum=%d", l)
		}
		if l := uiuxTabsDirectionLum(tt, 385, 10); l < 80 || l > 254 {
			t.Fatalf("RTL 中段右遮罩应淡出内容: lum(385)=%d", l)
		}
		if l := uiuxTabsDirectionLum(tt, 389, 10); l < 80 {
			t.Fatalf("RTL 中段右遮罩应覆盖到最右缘: lum(389)=%d", l)
		}
		// 滚到最左端（X=MaxX=230）：视觉左侧已无隐藏内容 → 左遮罩隐藏，
		// 实心块 x=12 仍纯黑；右侧仍有隐藏内容 → 右遮罩淡出。
		tt.Scroll(ui.Point{X: 195, Y: 20}, -1000, 0)
		uiuxTabsSettle(t, tt)
		if l := uiuxTabsDirectionLum(tt, 12, 10); l > 10 {
			t.Fatalf("RTL 到最左端后左遮罩应隐藏（x=12 实心块保持纯黑）: lum=%d", l)
		}
		if l := uiuxTabsDirectionLum(tt, 388, 10); l < 80 || l > 254 {
			t.Fatalf("RTL 到最左端后右遮罩应淡出内容: lum(388)=%d", l)
		}
		// 滚回起点：左遮罩恢复、右遮罩收回。
		tt.Scroll(ui.Point{X: 195, Y: 20}, 1000, 0)
		uiuxTabsSettle(t, tt)
		if l := uiuxTabsDirectionLum(tt, 2, 10); l < 80 || l > 254 {
			t.Fatalf("RTL 滚回起点后左遮罩应恢复: lum(2)=%d", l)
		}
		if l := uiuxTabsDirectionLum(tt, 365, 10); l > 10 {
			t.Fatalf("RTL 滚回起点后右遮罩应隐藏: lum(365)=%d", l)
		}
		uiuxTabsAssertRest(t, tt, "RTL 遮罩首/中/末")
	})

	t.Run("LTR mask visibility unchanged", func(t *testing.T) {
		tt := build(TabsDirectionLTR)
		defer tt.Close()
		// LTR 起点：左遮罩隐藏（x=30 实心块纯黑），右遮罩淡出右缘实心块。
		if l := uiuxTabsDirectionLum(tt, 30, 10); l > 10 {
			t.Fatalf("LTR 初始左遮罩应隐藏: lum(30)=%d", l)
		}
		if l := uiuxTabsDirectionLum(tt, 388, 10); l < 80 || l > 254 {
			t.Fatalf("LTR 初始右遮罩应淡出右缘内容: lum(388)=%d", l)
		}
		if l := uiuxTabsDirectionLum(tt, 385, 10); l < 80 || l > 254 {
			t.Fatalf("LTR 初始右遮罩应在 385 处淡出: lum=%d", l)
		}
	})
}

// TestUIUXMobileTabsDirectionRTLKeyboard 覆盖 RTL 方向键交换：ArrowLeft 为
// 下一项（索引 +1）、ArrowRight 为上一项（-1）；跳过禁用、边界循环、从当前
// 焦点页签出发与 LTR 一致；Home/End 与既有 LTR 一样未实现（不改选中）。
func TestUIUXMobileTabsDirectionRTLKeyboard(t *testing.T) {
	items := []string{"甲", "乙", "丙", "丁", "戊"}
	disabled := []bool{false, true, false, true, false}
	contents := []string{"甲内容", "乙内容", "丙内容", "丁内容", "戊内容"}
	build := func(t *testing.T, dir TabsDirectionKind) (*ui.Tester, *ui.Signal[int], *int) {
		t.Helper()
		cur := ui.NewSignal(0)
		changed := -1
		tt := ui.NewTester(func() {
			Apply(Light())
			Tabs(cur, items,
				TabsDirection(dir),
				TabsDisabled(disabled),
				TabsOnChange(func(i int) { changed = i }),
				TabsContent(func(i int) { ui.Text(contents[i]) }),
			)
		}, 390, 140)
		uiuxTabsSettle(t, tt)
		return tt, cur, &changed
	}

	t.Run("RTL arrows go left for next and right for prev", func(t *testing.T) {
		tt, cur, changed := build(t, TabsDirectionRTL)
		defer tt.Close()
		if err := tt.Focus("甲"); err != nil {
			t.Fatalf("聚焦甲失败: %v", err)
		}
		steps := []struct {
			key   ui.Key
			want  int
			label string
		}{
			{ui.KeyLeft, 2, "丙"},  // 跳过禁用的乙
			{ui.KeyLeft, 4, "戊"},  // 跳过禁用的丁
			{ui.KeyLeft, 0, "甲"},  // 边界循环回第一项
			{ui.KeyRight, 4, "戊"}, // 从首项向前循环到末项
			{ui.KeyRight, 2, "丙"}, // 跳过丁
			{ui.KeyRight, 0, "甲"}, // 跳过乙
		}
		for i, st := range steps {
			tt.Key(0, st.key)
			uiuxTabsSettle(t, tt)
			if cur.Get() != st.want || *changed != st.want {
				t.Fatalf("RTL 第%d步 key=%v: cur=%d changed=%d want=%d", i+1, st.key, cur.Get(), *changed, st.want)
			}
			if !tt.Focused(st.label) {
				t.Fatalf("RTL 第%d步 key=%v 焦点应在 %q", i+1, st.key, st.label)
			}
			if !tt.HasText(contents[st.want]) || tt.HasText(contents[(st.want+1)%len(items)]) {
				t.Fatalf("RTL 第%d步内容应只含 %q: %v", i+1, contents[st.want], tt.Texts())
			}
			info, ok := tt.AccessByRole(ui.RoleTab, st.label)
			if !ok || !info.Selected {
				t.Fatalf("RTL 第%d步 %q 应为 selected: ok=%v info=%+v", i+1, st.label, ok, info)
			}
			uiuxTabsDirectionAssertCentered(t, tt, st.label)
		}
		uiuxTabsAssertRest(t, tt, "RTL 方向键循环")
	})

	t.Run("keyboard matches LTR with arrows swapped", func(t *testing.T) {
		ltr, ltrCur, ltrChanged := build(t, TabsDirectionLTR)
		defer ltr.Close()
		rtl, rtlCur, rtlChanged := build(t, TabsDirectionRTL)
		defer rtl.Close()
		if err := ltr.Focus("甲"); err != nil {
			t.Fatalf("LTR 聚焦甲失败: %v", err)
		}
		if err := rtl.Focus("甲"); err != nil {
			t.Fatalf("RTL 聚焦甲失败: %v", err)
		}
		ltr.Key(0, ui.KeyRight)
		uiuxTabsSettle(t, ltr)
		if ltrCur.Get() != 2 || *ltrChanged != 2 {
			t.Fatalf("LTR ArrowRight 应到下一启用项丙: cur=%d changed=%d", ltrCur.Get(), *ltrChanged)
		}
		rtl.Key(0, ui.KeyLeft)
		uiuxTabsSettle(t, rtl)
		if rtlCur.Get() != 2 || *rtlChanged != 2 {
			t.Fatalf("RTL ArrowLeft 应与 LTR ArrowRight 到同一项丙: cur=%d changed=%d", rtlCur.Get(), *rtlChanged)
		}
		if !rtl.Focused("丙") {
			t.Fatal("RTL ArrowLeft 后焦点应在丙")
		}
		ltr.Key(0, ui.KeyLeft)
		uiuxTabsSettle(t, ltr)
		if ltrCur.Get() != 0 {
			t.Fatalf("LTR ArrowLeft 应回甲: cur=%d", ltrCur.Get())
		}
		rtl.Key(0, ui.KeyRight)
		uiuxTabsSettle(t, rtl)
		if rtlCur.Get() != 0 || !rtl.Focused("甲") {
			t.Fatalf("RTL ArrowRight 应与 LTR ArrowLeft 回甲: cur=%d focused=%v", rtlCur.Get(), rtl.Focused("甲"))
		}
	})

	t.Run("starts from focused tab and skips duplicate onChange", func(t *testing.T) {
		tt, cur, changed := build(t, TabsDirectionRTL)
		defer tt.Close()
		cur.Set(2)
		uiuxTabsSettle(t, tt)
		if err := tt.Focus("甲"); err != nil {
			t.Fatalf("聚焦未选中的甲失败: %v", err)
		}
		tt.Key(0, ui.KeyLeft) // 从焦点甲出发下一项=丙，恰是当前选中
		uiuxTabsSettle(t, tt)
		if cur.Get() != 2 || *changed != -1 {
			t.Fatalf("从焦点项移到已选中项不应触发 OnChange: cur=%d changed=%d", cur.Get(), *changed)
		}
		if !tt.Focused("丙") {
			t.Fatal("从焦点甲按 ArrowLeft 后焦点应在丙")
		}
		tt.Key(0, ui.KeyLeft) // 丙 -> 跳过丁到戊，触发一次 OnChange(4)
		uiuxTabsSettle(t, tt)
		if cur.Get() != 4 || *changed != 4 || !tt.Focused("戊") {
			t.Fatalf("从丙再按 ArrowLeft 应到戊: cur=%d changed=%d focused=%v", cur.Get(), *changed, tt.Focused("戊"))
		}
	})

	t.Run("Home End and modifiers remain unhandled", func(t *testing.T) {
		tt, cur, changed := build(t, TabsDirectionRTL)
		defer tt.Close()
		if err := tt.Focus("甲"); err != nil {
			t.Fatalf("聚焦甲失败: %v", err)
		}
		tt.Key(0, ui.KeyEnd)
		uiuxTabsSettle(t, tt)
		if cur.Get() != 0 || *changed != -1 || !tt.Focused("甲") {
			t.Fatalf("RTL Home/End 既有未实现，End 不应改选中: cur=%d changed=%d", cur.Get(), *changed)
		}
		tt.Key(0, ui.KeyHome)
		tt.Key(ui.Shift, ui.KeyLeft)
		uiuxTabsSettle(t, tt)
		if cur.Get() != 0 || *changed != -1 || !tt.Focused("甲") {
			t.Fatalf("Home/带修饰方向键不应改选中: cur=%d changed=%d", cur.Get(), *changed)
		}
	})
}

// TestUIUXMobileTabsDirectionRTLClickContentAccess 覆盖 RTL 下点击/内容索引/
// OnChange 不变、ARIA role/name/selected/disabled、Tab 焦点顺序仍按 items（与
// 上游 DOM 顺序一致，视觉在 RTL 镜像）、富标题与保活/forceRender/destroyOnClose。
func TestUIUXMobileTabsDirectionRTLClickContentAccess(t *testing.T) {
	t.Run("click content index and ARIA unchanged", func(t *testing.T) {
		items := []string{"首页", "订单", "消息", "我的"}
		contents := []string{"内容一", "内容二", "内容三", "内容四"}
		cur := ui.NewSignal(0)
		changed := -1
		tt := ui.NewTester(func() {
			Apply(Light())
			Tabs(cur, items,
				TabsDirection(TabsDirectionRTL),
				TabsDisabled([]bool{false, false, true, false}),
				TabsOnChange(func(i int) { changed = i }),
				TabsContent(func(i int) { ui.Text(contents[i]) }),
			)
		}, 390, 200)
		defer tt.Close()
		uiuxTabsSettle(t, tt)
		if _, ok := tt.AccessByRole(ui.RoleTabList, ""); !ok {
			t.Fatal("RTL 应保留 RoleTabList")
		}
		b := uiuxTabsDirectionBounds(t, tt, items)
		uiuxTabsDirectionAssertOrder(t, items, b)
		for i, label := range items {
			info, ok := tt.AccessByRole(ui.RoleTab, label)
			if !ok || info.Name != label {
				t.Fatalf("RoleTab[%d] Label 应为 %q: ok=%v info=%+v", i, label, ok, info)
			}
			if info.Selected != (i == 0) {
				t.Fatalf("RoleTab[%d] %q Selected=%v want %v", i, label, info.Selected, i == 0)
			}
			if info.Disabled != (i == 2) {
				t.Fatalf("RoleTab[%d] %q Disabled=%v want %v", i, label, info.Disabled, i == 2)
			}
			if i != 2 && !info.Focusable {
				t.Fatalf("RoleTab[%d] %q 应可聚焦", i, label)
			}
		}
		// 读屏树中 RoleTab 顺序仍按 items（与上游 DOM 一致），不是视觉逆序。
		var tabNames []string
		for _, a := range tt.AccessAll() {
			if a.Role == ui.RoleTab {
				tabNames = append(tabNames, a.Name)
			}
		}
		if !slices.Equal(tabNames, items) {
			t.Fatalf("RTL 读屏 RoleTab 顺序应按 items: got=%v want=%v", tabNames, items)
		}
		if got := uiuxTabsPanelCount(tt); got != 1 {
			t.Fatalf("RTL 读屏树应只暴露当前一个 tabpanel: got=%d", got)
		}
		if !tt.HasText("内容一") || tt.HasText("内容二") {
			t.Fatalf("初始内容异常: %v", tt.Texts())
		}
		// 点击可见页签：选中索引、OnChange 与内容按 items 索引，不镜像。
		if err := tt.Click("订单"); err != nil {
			t.Fatalf("RTL 点击订单失败: %v", err)
		}
		uiuxTabsSettle(t, tt)
		if cur.Get() != 1 || changed != 1 || !tt.HasText("内容二") || tt.HasText("内容一") {
			t.Fatalf("RTL 点击订单后 cur=%d changed=%d texts=%v", cur.Get(), changed, tt.Texts())
		}
		if info, ok := tt.AccessByRole(ui.RoleTab, "订单"); !ok || !info.Selected {
			t.Fatalf("点击后订单应 selected: ok=%v info=%+v", ok, info)
		}
		if info, ok := tt.AccessByRole(ui.RoleTab, "首页"); !ok || info.Selected {
			t.Fatalf("点击后首页应取消 selected: ok=%v info=%+v", ok, info)
		}
		uiuxTabsDirectionAssertCentered(t, tt, "订单")
		// 禁用页签点击无效。
		_ = tt.Click("消息")
		uiuxTabsSettle(t, tt)
		if cur.Get() != 1 || changed != 1 || !tt.HasText("内容二") {
			t.Fatalf("RTL 禁用页签点击不应改选中: cur=%d changed=%d texts=%v", cur.Get(), changed, tt.Texts())
		}
		// 点击末项与回到首项。
		if err := tt.Click("我的"); err != nil {
			t.Fatalf("RTL 点击我的失败: %v", err)
		}
		uiuxTabsSettle(t, tt)
		if cur.Get() != 3 || changed != 3 || !tt.HasText("内容四") || tt.HasText("内容二") {
			t.Fatalf("RTL 点击我的后 cur=%d changed=%d texts=%v", cur.Get(), changed, tt.Texts())
		}
		uiuxTabsDirectionAssertCentered(t, tt, "我的")
		if err := tt.Click("首页"); err != nil {
			t.Fatalf("RTL 点击首页失败: %v", err)
		}
		uiuxTabsSettle(t, tt)
		if cur.Get() != 0 || changed != 0 || !tt.HasText("内容一") {
			t.Fatalf("RTL 点回首页后 cur=%d changed=%d texts=%v", cur.Get(), changed, tt.Texts())
		}
		uiuxTabsAssertRest(t, tt, "RTL 点击/内容")
	})

	t.Run("Tab focus order follows items while arrows follow RTL visuals", func(t *testing.T) {
		items := []string{"首页", "订单", "消息", "我的"}
		cur := ui.NewSignal(0)
		tt := ui.NewTester(func() {
			Apply(Light())
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				ui.Button("前")
				Tabs(cur, items,
					TabsDirection(TabsDirectionRTL),
					TabsContent(func(i int) { ui.Text("内容" + items[i]) }),
				)
				ui.Button("后")
			})
		}, 390, 180)
		defer tt.Close()
		uiuxTabsSettle(t, tt)
		b := uiuxTabsDirectionBounds(t, tt, items)
		uiuxTabsDirectionAssertOrder(t, items, b)
		if err := tt.Focus("前"); err != nil {
			t.Fatalf("聚焦前失败: %v", err)
		}
		want := []string{"首页", "订单", "消息", "我的", "后", "前"}
		for i, label := range want {
			tt.Key(0, ui.KeyTab)
			if !tt.Focused(label) {
				t.Fatalf("RTL Tab 第%d步焦点应在 %q（items/树顺序，不随视觉反转）", i+1, label)
			}
		}
		// Shift+Tab 反向仍按树顺序。
		if err := tt.Focus("后"); err != nil {
			t.Fatalf("聚焦后失败: %v", err)
		}
		for i, label := range []string{"我的", "消息", "订单", "首页", "前"} {
			tt.Key(ui.Shift, ui.KeyTab)
			if !tt.Focused(label) {
				t.Fatalf("RTL Shift+Tab 第%d步焦点应在 %q", i+1, label)
			}
		}
		// 但方向键遵循 RTL 视觉：从最右的首页按 ArrowLeft 选左侧的订单。
		if err := tt.Focus("首页"); err != nil {
			t.Fatalf("聚焦首页失败: %v", err)
		}
		tt.Key(0, ui.KeyLeft)
		uiuxTabsSettle(t, tt)
		if cur.Get() != 1 || !tt.Focused("订单") || !tt.HasText("内容订单") {
			t.Fatalf("RTL ArrowLeft 应从首页到订单: cur=%d focused=%v texts=%v", cur.Get(), tt.Focused("订单"), tt.Texts())
		}
		tt.Key(0, ui.KeyRight)
		uiuxTabsSettle(t, tt)
		if cur.Get() != 0 || !tt.Focused("首页") {
			t.Fatalf("RTL ArrowRight 应从订单回首页: cur=%d focused=%v", cur.Get(), tt.Focused("首页"))
		}
	})

	t.Run("rich titles disabled and RTL ink", func(t *testing.T) {
		light := Light()
		items := []string{"首页", "订单详情", "我的"}
		shown := []string{"精选", "待办事项", "个人"}
		cur := ui.NewSignal(0)
		changed := -1
		tt := ui.NewTester(func() {
			Apply(Light())
			Tabs(cur, items,
				TabsDirection(TabsDirectionRTL),
				TabsDisabled([]bool{false, false, true}),
				TabsTitleContent(uiuxRichTitleNode(shown)),
				TabsOnChange(func(i int) { changed = i }),
				TabsContent(func(i int) { ui.Text("富内容" + shown[i]) }),
			)
		}, 390, 200)
		defer tt.Close()
		uiuxTabsSettle(t, tt)
		b := uiuxTabsDirectionBounds(t, tt, items)
		uiuxTabsDirectionAssertOrder(t, items, b)
		for i, label := range items {
			info, ok := tt.AccessByRole(ui.RoleTab, label)
			if !ok || info.Name != label {
				t.Fatalf("RTL 富标题 RoleTab Label 应仍为 %q: ok=%v info=%+v", label, ok, info)
			}
			if info.Selected != (i == 0) || info.Disabled != (i == 2) {
				t.Fatalf("RTL 富标题 tab[%d] Selected/Disabled=%v/%v", i, info.Selected, info.Disabled)
			}
			if _, ok := tt.AccessByRole(ui.RoleTab, shown[i]); ok {
				t.Fatalf("可见富标题文字 %q 不应成为 RoleTab 的名字", shown[i])
			}
		}
		textBounds := make([]ui.Rect, len(shown))
		for i, text := range shown {
			r, ok := tt.Find(text)
			if !ok || r.W <= 0 || r.H <= 0 {
				t.Fatalf("找不到 RTL 富标题文字 %q: ok=%v r=%+v", text, ok, r)
			}
			textBounds[i] = r
			if extra := b[i].W - r.W; extra < 38 {
				t.Fatalf("RTL 富标题 tab[%d] 未为 Icon/Badge/间距留足宽度: tabW=%.2f textW=%.2f extra=%.2f", i, b[i].W, r.W, extra)
			}
		}
		uiuxRichCheckSelected(t, tt, "Tabs", textBounds[0], light)
		uiuxRichCheckIdle(t, tt, "Tabs", textBounds[1], light)
		idleLo, _ := uiuxRichLumaRange(tt, textBounds[1])
		disabledLo, _ := uiuxRichLumaRange(tt, textBounds[2])
		if disabledLo <= idleLo+40 {
			t.Fatalf("RTL 禁用富标题应整体 0.5 透明变浅: idleLo=%d disabledLo=%d", idleLo, disabledLo)
		}
		inkW0, _ := uiuxTabsDirectionAssertCentered(t, tt, "首页")
		if inkW0 >= int(b[0].W) {
			t.Fatalf("RTL 富标题 auto 墨条宽应跟随自定义标题而不是页签整宽: ink=%d tabW=%.2f", inkW0, b[0].W)
		}
		// 点击自定义标题文字：选中按 items 索引移动，选中色迁移、墨条随新宽度。
		if err := tt.Click(shown[1]); err != nil {
			t.Fatalf("RTL 点击富标题文字失败: %v", err)
		}
		uiuxTabsSettle(t, tt)
		if cur.Get() != 1 || changed != 1 || !tt.HasText("富内容"+shown[1]) || tt.HasText("富内容"+shown[0]) {
			t.Fatalf("RTL 点击富标题后 cur=%d changed=%d texts=%v", cur.Get(), changed, tt.Texts())
		}
		r0, _ := tt.Find(shown[0])
		r1, _ := tt.Find(shown[1])
		uiuxRichCheckIdle(t, tt, "Tabs", r0, light)
		uiuxRichCheckSelected(t, tt, "Tabs", r1, light)
		inkW1, tab1 := uiuxTabsDirectionAssertCentered(t, tt, "订单详情")
		if inkW1 <= inkW0+15 {
			t.Fatalf("RTL 切到更宽富标题后 auto 墨条应变宽: idx0=%d idx1=%d", inkW0, inkW1)
		}
		if inkW1 >= int(tab1.W) {
			t.Fatalf("RTL 富标题 auto 墨条不应铺满整页签: ink=%d tabW=%.2f", inkW1, tab1.W)
		}
		// 点击禁用富标题不切换。
		_ = tt.Click(shown[2])
		uiuxTabsSettle(t, tt)
		if cur.Get() != 1 {
			t.Fatalf("RTL 点击禁用富标题不应改选中: cur=%d", cur.Get())
		}
		// 方向键 RTL：从订单详情 ArrowLeft 下一项跳过禁用我的并循环回首页；
		// ArrowRight 从首页上一项回到订单详情。
		if err := tt.Focus("订单详情"); err != nil {
			t.Fatalf("聚焦订单详情失败: %v", err)
		}
		tt.Key(0, ui.KeyLeft)
		uiuxTabsSettle(t, tt)
		if cur.Get() != 0 || !tt.Focused("首页") {
			t.Fatalf("RTL 富标题 ArrowLeft 应跳过禁用项循环到首页: cur=%d focused=%v", cur.Get(), tt.Focused("首页"))
		}
		tt.Key(0, ui.KeyRight)
		uiuxTabsSettle(t, tt)
		if cur.Get() != 1 || !tt.Focused("订单详情") {
			t.Fatalf("RTL 富标题 ArrowRight 应跳回订单详情: cur=%d focused=%v", cur.Get(), tt.Focused("订单详情"))
		}
		info, ok := tt.AccessByRole(ui.RoleTab, "订单详情")
		if !ok || info.Name != "订单详情" || !info.Selected {
			t.Fatalf("RTL 富标题切换后 RoleTab 语义异常: ok=%v info=%+v", ok, info)
		}
		uiuxTabsAssertRest(t, tt, "RTL 富标题/禁用")
	})

	t.Run("keepalive forceRender destroyOnClose with RTL", func(t *testing.T) {
		labels := []string{"甲页", "乙页", "丙页"}
		newTT := func(labels []string, initial int, opts ...TabsOption) (*ui.Tester, *ui.Signal[int], []int) {
			cur := ui.NewSignal(initial)
			built := make([]int, len(labels))
			all := []TabsOption{
				TabsDirection(TabsDirectionRTL),
				TabsContent(uiuxTabsStateContent(labels, built)),
			}
			all = append(all, opts...)
			tt := ui.NewTester(func() {
				Apply(Light())
				ui.Column().Style(s.Width(s.Fill)).Children(func() {
					Tabs(cur, labels, all...)
				})
			}, 390, 520)
			uiuxTabsSettle(t, tt)
			return tt, cur, built
		}

		// 默认保活：首次访问构建一次，切走隐藏不重建，切回保留状态。
		tt, cur, built := newTT(labels, 0)
		defer tt.Close()
		if !slices.Equal(built, []int{1, 0, 0}) {
			t.Fatalf("RTL 默认初始只应构建首页: built=%v", built)
		}
		if !tt.HasText("甲页状态 0") || tt.HasText("乙页状态 0") {
			t.Fatalf("RTL 默认初始内容异常: %v", tt.Texts())
		}
		if err := tt.Click("甲页加一"); err != nil {
			t.Fatalf("RTL 点击甲页加一失败: %v", err)
		}
		uiuxTabsSettle(t, tt)
		if !tt.HasText("甲页状态 1") {
			t.Fatalf("RTL 点击后甲页计数应为1: %v", tt.Texts())
		}
		if err := tt.Click("乙页"); err != nil {
			t.Fatalf("RTL 点击乙页失败: %v", err)
		}
		uiuxTabsSettle(t, tt)
		if !slices.Equal(built, []int{1, 1, 0}) || cur.Get() != 1 || !tt.HasText("乙页状态 0") || tt.HasText("甲页状态 1") {
			t.Fatalf("RTL 切到乙页后 built=%v cur=%d texts=%v", built, cur.Get(), tt.Texts())
		}
		if got := uiuxTabsPanelCount(tt); got != 1 {
			t.Fatalf("RTL 切换后读屏树应只暴露当前一个 tabpanel: got=%d", got)
		}
		if err := tt.Click("乙页加一"); err != nil {
			t.Fatalf("RTL 点击乙页加一失败: %v", err)
		}
		uiuxTabsSettle(t, tt)
		if err := tt.Click("甲页"); err != nil {
			t.Fatalf("RTL 切回甲页失败: %v", err)
		}
		uiuxTabsSettle(t, tt)
		if !tt.HasText("甲页状态 1") || tt.HasText("乙页状态 1") || slices.Equal(built, []int{2, 1, 0}) {
			t.Fatalf("RTL 切回甲页应保活: built=%v texts=%v", built, tt.Texts())
		}
		if _, ok := tt.AccessNamed("乙页状态 1"); ok {
			t.Fatal("RTL 保活的非当前页不应进入读屏树")
		}
		if err := tt.Click("乙页"); err != nil {
			t.Fatalf("RTL 再次切到乙页失败: %v", err)
		}
		uiuxTabsSettle(t, tt)
		if !tt.HasText("乙页状态 1") || !slices.Equal(built, []int{1, 1, 0}) {
			t.Fatalf("RTL 再次切到乙页应保留状态且不重建: built=%v texts=%v", built, tt.Texts())
		}

		// ForceRender：预构建乙页但隐藏、不占读屏/焦点；切到后不重建、状态保留。
		fTT, fCur, fBuilt := newTT(labels, 0, TabsForceRender([]bool{false, true, false}))
		defer fTT.Close()
		if !slices.Equal(fBuilt, []int{1, 1, 0}) {
			t.Fatalf("RTL forceRender 首帧应预构建乙页、不构建丙页: built=%v", fBuilt)
		}
		if !fTT.HasText("甲页状态 0") || fTT.HasText("乙页状态 0") {
			t.Fatalf("RTL forceRender 隐藏页不应显示: %v", fTT.Texts())
		}
		if _, ok := fTT.AccessNamed("乙页状态 0"); ok {
			t.Fatal("RTL forceRender 隐藏页不应进入读屏树")
		}
		if err := fTT.Focus("乙页加一"); err == nil {
			t.Fatal("RTL forceRender 隐藏页控件不应可获得焦点")
		}
		if got := uiuxTabsPanelCount(fTT); got != 1 {
			t.Fatalf("RTL forceRender 读屏树应只暴露当前一个 tabpanel: got=%d", got)
		}
		if err := fTT.Click("乙页"); err != nil {
			t.Fatalf("RTL forceRender 切到乙页失败: %v", err)
		}
		uiuxTabsSettle(t, fTT)
		if fCur.Get() != 1 || fBuilt[1] != 1 || !fTT.HasText("乙页状态 0") {
			t.Fatalf("RTL forceRender 切到预构建页不应重建: cur=%d built=%v texts=%v", fCur.Get(), fBuilt, fTT.Texts())
		}
		if err := fTT.Click("乙页加一"); err != nil {
			t.Fatalf("RTL forceRender 点击乙页加一失败: %v", err)
		}
		uiuxTabsSettle(t, fTT)
		if err := fTT.Click("甲页"); err != nil {
			t.Fatalf("RTL forceRender 切回甲页失败: %v", err)
		}
		uiuxTabsSettle(t, fTT)
		if err := fTT.Click("乙页"); err != nil {
			t.Fatalf("RTL forceRender 再切到乙页失败: %v", err)
		}
		uiuxTabsSettle(t, fTT)
		if !fTT.HasText("乙页状态 1") || fBuilt[1] != 1 {
			t.Fatalf("RTL forceRender 页切回应保活: built=%v texts=%v", fBuilt, fTT.Texts())
		}

		// DestroyOnClose：指定页切走销毁、切回重建（局部计数归零）；未指定页保活。
		dLabels := []string{"甲页", "乙页"}
		dTT, dCur, dBuilt := newTT(dLabels, 0, TabsDestroyOnClose([]bool{true, false}))
		defer dTT.Close()
		if !slices.Equal(dBuilt, []int{1, 0}) || dCur.Get() != 0 {
			t.Fatalf("RTL destroy 初始应只构建甲页: built=%v cur=%d", dBuilt, dCur.Get())
		}
		if err := dTT.Click("甲页加一"); err != nil {
			t.Fatalf("RTL destroy 点击甲页加一失败: %v", err)
		}
		uiuxTabsSettle(t, dTT)
		if !dTT.HasText("甲页状态 1") {
			t.Fatalf("RTL destroy 点击后甲页计数应为1: %v", dTT.Texts())
		}
		if err := dTT.Click("乙页"); err != nil {
			t.Fatalf("RTL destroy 切到乙页失败: %v", err)
		}
		uiuxTabsSettle(t, dTT)
		if err := dTT.Click("乙页加一"); err != nil {
			t.Fatalf("RTL destroy 点击乙页加一失败: %v", err)
		}
		uiuxTabsSettle(t, dTT)
		if err := dTT.Click("甲页"); err != nil {
			t.Fatalf("RTL destroy 切回甲页失败: %v", err)
		}
		uiuxTabsSettle(t, dTT)
		if dBuilt[0] != 2 || !dTT.HasText("甲页状态 0") || dTT.HasText("甲页状态 1") {
			t.Fatalf("RTL destroy 页切回应重建并重置状态: built=%v texts=%v", dBuilt, dTT.Texts())
		}
		if err := dTT.Click("乙页"); err != nil {
			t.Fatalf("RTL destroy 再次切到乙页失败: %v", err)
		}
		uiuxTabsSettle(t, dTT)
		if dBuilt[1] != 1 || !dTT.HasText("乙页状态 1") {
			t.Fatalf("RTL 未 destroy 页应保活: built=%v texts=%v", dBuilt, dTT.Texts())
		}
		// ForceRender 优先于 DestroyOnClose（RTL 下同样保留）。
		bLabels := []string{"甲页", "乙页"}
		bTT, _, bBuilt := newTT(bLabels, 0,
			TabsForceRender([]bool{false, true}),
			TabsDestroyOnClose([]bool{false, true}),
		)
		defer bTT.Close()
		if !slices.Equal(bBuilt, []int{1, 1}) {
			t.Fatalf("RTL force+destroy 首帧应只预构建乙页: built=%v", bBuilt)
		}
		if err := bTT.Click("乙页"); err != nil {
			t.Fatalf("RTL force+destroy 切到乙页失败: %v", err)
		}
		uiuxTabsSettle(t, bTT)
		if err := bTT.Click("乙页加一"); err != nil {
			t.Fatalf("RTL force+destroy 点击乙页加一失败: %v", err)
		}
		uiuxTabsSettle(t, bTT)
		if err := bTT.Click("甲页"); err != nil {
			t.Fatalf("RTL force+destroy 切回甲页失败: %v", err)
		}
		uiuxTabsSettle(t, bTT)
		if err := bTT.Click("乙页"); err != nil {
			t.Fatalf("RTL force+destroy 再切乙页失败: %v", err)
		}
		uiuxTabsSettle(t, bTT)
		if bBuilt[1] != 1 || !bTT.HasText("乙页状态 1") {
			t.Fatalf("RTL ForceRender 应优先于 DestroyOnClose 保活: built=%v texts=%v", bBuilt, bTT.Texts())
		}
	})
}
