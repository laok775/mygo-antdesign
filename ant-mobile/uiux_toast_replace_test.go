package antmobile

import (
	"bytes"
	"image"
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Round 257 §3 回归：同一 key（默认 key 或显式 key）连续 Toast 时，antd-mobile
// 是 currentHandler.replace 的原地瞬时换内容，不重播入场 spring、不留下旧
// 条目退场 ghost。本文件用 Tester 几何/像素断言这一行为，并覆盖位置、图标、
// maskClickable、计时重置与不同 key 并存。

// toastReplaceKey 在包内设置显式 key（公共 API 没有 ToastKey，只用测试验证
// 不同 key 分支）。
func toastReplaceKey(key string) ToastOption {
	return func(c *toastConfig) { c.key = key }
}

func toastReplaceCopy(img *image.RGBA) *image.RGBA {
	dst := image.NewRGBA(img.Bounds())
	copy(dst.Pix, img.Pix)
	return dst
}

func toastReplaceShade(c color.RGBA) int { return int(c.R) + int(c.G) + int(c.B) }

func toastReplaceNear(got, want float32, tol float32) bool {
	d := got - want
	return d >= -tol && d <= tol
}

// toastReplaceSettle 推进到所有动画停止，返回推进的时长（用于对齐另一个
// 定时器）。动画应在 1.5s 内停止。
func toastReplaceSettle(t *testing.T, tt *ui.Tester) time.Duration {
	t.Helper()
	tt.Frame()
	elapsed := time.Duration(0)
	for waited := 0; waited < 1500 && tt.Animating(); waited += 50 {
		tt.Advance(50 * time.Millisecond)
		tt.Frame()
		elapsed += 50 * time.Millisecond
	}
	if tt.Animating() {
		t.Fatal("动画 1.5s 内未稳定")
	}
	return elapsed
}

// toastReplaceAwait 持续推进到替换后的文案出现且旧文案消失。Tester 的
// NextTimer 可能先遇到加载动画等每帧重排的定时器（16ms），因此逐枚推进，
// 不假设下一枚定时器就是替换定时器。
func toastReplaceAwait(t *testing.T, tt *ui.Tester, want, gone string) {
	t.Helper()
	for i := 0; i < 600; i++ {
		if tt.HasText(want) && (gone == "" || !tt.HasText(gone)) {
			return
		}
		d, ok := tt.NextTimer()
		if !ok {
			t.Fatalf("等待替换为 %q 时已无定时器: texts=%v", want, tt.Texts())
		}
		if d <= 0 {
			d = 16 * time.Millisecond
		}
		tt.Advance(d)
	}
	t.Fatalf("等待替换为 %q 超时: texts=%v", want, tt.Texts())
}

// toastReplaceSample 取两张卡片水平/垂直重叠区域内的左内边距纯背景点
// （6 DIP 离左缘、垂直居中），避开白色文案与图标。
func toastReplaceSample(t *testing.T, a, b ui.Rect) (int, int) {
	t.Helper()
	x0, x1 := a.X, a.X+a.W
	if b.X > x0 {
		x0 = b.X
	}
	if b.X+b.W < x1 {
		x1 = b.X + b.W
	}
	y0, y1 := a.Y, a.Y+a.H
	if b.Y > y0 {
		y0 = b.Y
	}
	if b.Y+b.H < y1 {
		y1 = b.Y + b.H
	}
	if x1-x0 < 16 || y1-y0 < 16 {
		t.Fatalf("两张 Toast 卡片重叠区域过小，无法采样: a=%+v b=%+v", a, b)
	}
	return int(x0) + 6, int((y0 + y1) / 2)
}

// TestUIUXToastReplaceSameKeyInPlace：默认 key 连续显示 A → B（duration=0）。
// 替换后首帧/100ms 卡片背景必须与替换前稳定帧同深（不得出现旧 ghost/叠加
// 亮斑），卡片中心不变、旧文案消失、新文案出现且读屏 RoleStatus 更新；
// 替换本身不触发 OnClose 也不重播入场 spring；之后 ToastClear 正常走退场
// ghost 并只回调最新 OnClose。
func TestUIUXToastReplaceSameKeyInPlace(t *testing.T) {
	oldClosed, newClosed := 0, 0
	tt := ui.NewTester(func() {
		Apply(Light())
		ui.Column().Style(s.Padding(dip12), s.Gap(dip8)).Children(func() {
			Button("显示旧提示", ButtonOnClick(func() {
				Toast("AAAAAA", ToastDuration(0), ToastOnClose(func() { oldClosed++ }))
				ui.Current().After(1200*time.Millisecond, func() {
					Toast("BBBBBB", ToastDuration(0), ToastOnClose(func() { newClosed++ }))
				})
			}))
			Button("清空提示", ButtonOnClick(ToastClear))
		})
	}, 390, 300)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	baseline := toastReplaceCopy(tt.Image())

	if err := tt.Click("显示旧提示"); err != nil {
		t.Fatalf("点击显示旧提示失败: %v", err)
	}
	toastReplaceSettle(t, tt)
	rectA, ok := tt.Find("AAAAAA")
	if !ok {
		t.Fatalf("稳定后找不到旧 Toast: %v", tt.Texts())
	}
	oldStatus, ok := tt.AccessByRole(ui.RoleStatus, "AAAAAA")
	if !ok {
		t.Fatalf("稳定后找不到旧 RoleStatus: %v", tt.Texts())
	}
	if oldStatus.Bounds != rectA {
		t.Fatalf("RoleStatus 边界应与卡片一致: status=%+v rect=%+v", oldStatus.Bounds, rectA)
	}
	t.Logf("Toast A settled rect=%+v", rectA)

	// 等替换定时器触发。
	toastReplaceAwait(t, tt, "BBBBBB", "AAAAAA")
	if tt.Animating() {
		t.Fatal("同 key 替换后不应重播入场/退场动画（Animating=true）")
	}
	rectB, ok := tt.Find("BBBBBB")
	if !ok {
		t.Fatalf("替换后找不到新 Toast: %v", tt.Texts())
	}
	if tt.HasText("AAAAAA") {
		t.Fatal("替换后旧文案 AAAAAA 仍存在")
	}
	statusB, ok := tt.AccessByRole(ui.RoleStatus, "BBBBBB")
	if !ok {
		t.Fatalf("替换后找不到新 RoleStatus: %v", tt.Texts())
	}
	if statusB.Bounds != rectB {
		t.Fatalf("替换后 RoleStatus 边界应与卡片一致: status=%+v rect=%+v", statusB.Bounds, rectB)
	}
	if _, ok := tt.AccessByRole(ui.RoleStatus, "AAAAAA"); ok {
		t.Fatal("替换后旧 RoleStatus 仍存在")
	}
	if !toastReplaceNear(rectB.Center().Y, rectA.Center().Y, 0.01) ||
		!toastReplaceNear(rectB.Center().Y, 150, 1.5) {
		t.Errorf("替换后卡片中心应保持 150 且不变: A=%+v B=%+v", rectA, rectB)
	}
	if oldClosed != 0 || newClosed != 0 {
		t.Errorf("替换本身不应触发 OnClose: old=%d new=%d", oldClosed, newClosed)
	}
	if got := tt.Announcements(); len(got) == 0 || got[len(got)-1] != "BBBBBB" {
		t.Errorf("替换后应向读屏朗读新文案 BBBBBB，实际 %q", got)
	}

	px, py := toastReplaceSample(t, rectA, rectB)
	basePx := baseline.RGBAAt(px, py)
	aPx := tt.Image().RGBAAt(px, py) // 替换前稳定帧在共同采样点的颜色
	if aPx == basePx {
		t.Fatalf("测试场景不成立：Toast A 未覆盖采样点 (%d,%d)", px, py)
	}
	shadeA := toastReplaceShade(aPx)

	// 记录替换后首帧（toEqual 于替换后的帧）的整图快照，等 100ms 检查没有
	// 中间态的亮斑/叠加。
	first := toastReplaceCopy(tt.Image())
	firstPx := first.RGBAAt(px, py)
	if shadeA != toastReplaceShade(firstPx) {
		t.Errorf("替换后首帧卡片背景 shade=%d，替换前稳定帧=%d（应原地替换，不得变浅/叠加）", toastReplaceShade(firstPx), shadeA)
	}
	// 旧卡片比新卡片宽的部分（旧 A 独有区域）在替换后首帧应立刻恢复底色，
	// 证明没有旧节点 Exit ghost 留在原位淡出。
	stripY := int(rectA.Center().Y)
	if rectB.X > rectA.X+1 {
		// 旧卡片左侧独有：不在新卡片内，应等于底色。
		stripX := int((rectA.X + rectB.X) / 2)
		got := first.RGBAAt(stripX, stripY)
		want := baseline.RGBAAt(stripX, stripY)
		if got != want {
			t.Errorf("替换后首帧旧卡片左侧独有区域仍有 ghost 残留: (%d,%d) got=%v want=%v", stripX, stripY, got, want)
		}
	}
	if rectA.X+rectA.W > rectB.X+rectB.W+1 {
		// 旧卡片右侧独有：同样应立刻恢复底色。
		stripX := int((rectA.X + rectA.W + rectB.X + rectB.W) / 2)
		got := first.RGBAAt(stripX, stripY)
		want := baseline.RGBAAt(stripX, stripY)
		if got != want {
			t.Errorf("替换后首帧旧卡片右侧独有区域仍有 ghost 残留: (%d,%d) got=%v want=%v", stripX, stripY, got, want)
		}
	}

	tt.Advance(100 * time.Millisecond)
	tt.Frame()
	if tt.Animating() {
		t.Fatal("替换 100ms 后不应仍在动画")
	}
	midPx := tt.Image().RGBAAt(px, py)
	if toastReplaceShade(midPx) != shadeA {
		t.Errorf("替换 100ms 后卡片背景 shade=%d，替换前=%d（不得出现中途转亮）", toastReplaceShade(midPx), shadeA)
	}
	if !bytes.Equal(tt.Image().Pix, first.Pix) {
		t.Error("替换后 100ms 画面与替换后首帧不同：原地替换不应有渐变动画")
	}
	// 稳定后仍同为 228 深（0.70 α 黑叠白）。
	if !toastReplaceNear(float32(shadeA), 228, 4) {
		t.Errorf("Toast 卡片背景稳定 shade=%d，want≈228（0.70 α 黑叠白）", shadeA)
	}
	t.Logf("replace A→B: rectA=%+v rectB=%+v sample=(%d,%d) shade base=%d A=%d first=%d mid=%d final=%d",
		rectA, rectB, px, py, toastReplaceShade(basePx), shadeA, toastReplaceShade(firstPx), toastReplaceShade(midPx), toastReplaceShade(tt.Image().RGBAAt(px, py)))

	// 替换后再 CloseToast（ToastClear）应正常退场：先保留 ghost、中间态变浅、
	// 最终无残留，且只触发最新一次配置的 OnClose。
	if err := tt.Click("清空提示"); err != nil {
		t.Fatalf("点击清空提示失败: %v", err)
	}
	tt.Frame()
	if !tt.Animating() {
		t.Fatal("ToastClear 后应仍有退场 spring 动画")
	}
	exit0 := toastReplaceShade(tt.Image().RGBAAt(px, py))
	if exit0 >= toastReplaceShade(basePx) {
		t.Errorf("ToastClear 后首帧应仍保留 ghost（shade=%d < base=%d）", exit0, toastReplaceShade(basePx))
	}
	tt.Advance(100 * time.Millisecond)
	tt.Frame()
	if !tt.Animating() {
		t.Fatal("Toast 退场 100ms 已停止，未走 spring 过渡")
	}
	exitMid := toastReplaceShade(tt.Image().RGBAAt(px, py))
	if exitMid <= exit0 || exitMid >= toastReplaceShade(basePx) {
		t.Errorf("Toast 退场 100ms 应为中间态: exit0=%d mid=%d base=%d", exit0, exitMid, toastReplaceShade(basePx))
	}
	for waited := 0; waited < 1500 && tt.Animating(); waited += 50 {
		tt.Advance(50 * time.Millisecond)
		tt.Frame()
	}
	if tt.Animating() {
		t.Fatal("Toast 退场 spring 1.5s 内未稳定")
	}
	if tt.HasText("BBBBBB") {
		t.Error("退场稳定后文案 BBBBBB 仍存在")
	}
	if got := tt.Image().RGBAAt(px, py); got != basePx {
		t.Errorf("退场结束采样点有残留像素: got=%v want=%v", got, basePx)
	}
	if oldClosed != 0 || newClosed != 1 {
		t.Errorf("退场后 OnClose 应只回调最新配置一次: old=%d new=%d want old=0 new=1", oldClosed, newClosed)
	}
}

// TestUIUXToastReplaceLoadingToSuccess：loading → success 的原地替换。旧
// spinner 与新对勾不得叠影；卡片按新 kind 改变尺寸（icon 36 vs spin 48），
// 中心保持 150；背景首帧/100ms/最终一致且画面无任何过渡变化。
func TestUIUXToastReplaceLoadingToSuccess(t *testing.T) {
	tt := ui.NewTester(func() {
		Apply(Light())
		ui.Column().Style(s.Padding(dip12), s.Gap(dip8)).Children(func() {
			Button("显示加载提示", ButtonOnClick(func() {
				Toast("加载中", ToastIcon(ToastLoading), ToastDuration(0))
				ui.Current().After(1500*time.Millisecond, func() {
					Toast("完成", ToastIcon(ToastSuccess), ToastDuration(0))
				})
			}))
		})
	}, 390, 300)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	baseline := toastReplaceCopy(tt.Image())
	if err := tt.Click("显示加载提示"); err != nil {
		t.Fatalf("点击显示加载提示失败: %v", err)
	}
	tt.Frame()
	// loading spinner 自身持续动画，不能用 Animating 判定 spring 是否稳定；
	// 1.2s 足够 spring rest（既有回归在 1.5s 内必停），仍在 1.5s 替换前。
	tt.Advance(1200 * time.Millisecond)
	tt.Frame()
	if !tt.HasText("加载中") {
		t.Fatalf("loading Toast 未显示: %v", tt.Texts())
	}
	rectLoad, ok := tt.Find("加载中")
	if !ok {
		t.Fatal("找不到 loading Toast 卡片")
	}
	if _, ok := tt.AccessByRole(ui.RoleStatus, "加载中"); !ok {
		t.Fatal("loading Toast 缺少 RoleStatus")
	}

	// 到点触发替换。
	toastReplaceAwait(t, tt, "完成", "加载中")
	if tt.Animating() {
		t.Fatal("loading→success 替换后不应仍在动画（spinner 应已消失且不重播入场）")
	}
	rectDone, ok := tt.Find("完成")
	if !ok {
		t.Fatalf("替换后找不到新 Toast: %v", tt.Texts())
	}
	if tt.HasText("加载中") {
		t.Fatal("替换后旧 loading 文案仍在")
	}
	if _, ok := tt.AccessByRole(ui.RoleStatus, "加载中"); ok {
		t.Fatal("替换后旧 RoleStatus 仍在")
	}
	if _, ok := tt.AccessByRole(ui.RoleStatus, "完成"); !ok {
		t.Fatal("替换后缺少新 RoleStatus")
	}
	if !toastReplaceNear(rectDone.Center().Y, 150, 1.5) || !toastReplaceNear(rectDone.Center().X, 195, 1.5) {
		t.Errorf("替换后卡片应仍居中: %+v", rectDone)
	}
	if rectDone.H >= rectLoad.H {
		t.Errorf("success 图标(36)应比 loading spinner(48)矮: loading=%+v success=%+v", rectLoad, rectDone)
	}
	if rectDone.W > rectLoad.W {
		// 两个 icon 卡片都有 min-width 150；宽度不应因替换变宽。
		t.Errorf("替换后卡片宽度不应增大: loading=%+v success=%+v", rectLoad, rectDone)
	}

	px, py := toastReplaceSample(t, rectLoad, rectDone)
	basePx := baseline.RGBAAt(px, py)
	if tt.Image().RGBAAt(px, py) == basePx {
		t.Fatal("测试场景不成立：loading Toast 未覆盖采样点")
	}
	// 替换前 loading 稳定帧的 shade 由姑且算为采样点当前像素，但 loading 图标
	// 不在左内边距内；用替换后立即/100ms 的 shade 对比最终。
	first := toastReplaceCopy(tt.Image())
	shadeFirst := toastReplaceShade(first.RGBAAt(px, py))
	tt.Advance(100 * time.Millisecond)
	tt.Frame()
	if tt.Animating() {
		t.Fatal("loading→success 100ms 后不应有动画")
	}
	shadeMid := toastReplaceShade(tt.Image().RGBAAt(px, py))
	if shadeFirst != shadeMid {
		t.Errorf("loading→success 首帧/100ms 背景不一致: first=%d mid=%d", shadeFirst, shadeMid)
	}
	if !toastReplaceNear(float32(shadeFirst), 228, 4) {
		t.Errorf("loading→success 首帧卡片背景 shade=%d，want≈228", shadeFirst)
	}
	if !bytes.Equal(tt.Image().Pix, first.Pix) {
		t.Error("loading→success 替换后 100ms 画面与首帧不同：不应有 crossfade/重播入场")
	}
	t.Logf("loading→success: rectLoad=%+v rectDone=%+v sample=(%d,%d) shade first=%d mid=%d",
		rectLoad, rectDone, px, py, shadeFirst, shadeMid)
}

// TestUIUXToastReplacePositionAndGeometry：同 key 替换改变位置与文案长度时，
// 卡片位置/尺寸按新内容立即更新（center→top→bottom），不重播入场。
func TestUIUXToastReplacePositionAndGeometry(t *testing.T) {
	tt := ui.NewTester(func() {
		Apply(Light())
		ui.Column().Style(s.Padding(dip12), s.Gap(dip8)).Children(func() {
			Button("显示居中提示", ButtonOnClick(func() {
				Toast("居中小提示", ToastDuration(0))
				ui.Current().After(1200*time.Millisecond, func() {
					Toast("顶部提示文案", ToastDuration(0), ToastPositionOf(ToastPositionTop))
				})
				ui.Current().After(2000*time.Millisecond, func() {
					Toast("底部提示文案要更长一些", ToastDuration(0), ToastPositionOf(ToastPositionBottom))
				})
			}))
		})
	}, 390, 300)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	if err := tt.Click("显示居中提示"); err != nil {
		t.Fatal(err)
	}
	toastReplaceSettle(t, tt)
	rectCenter, ok := tt.Find("居中小提示")
	if !ok {
		t.Fatal("找不到居中 Toast")
	}
	if !toastReplaceNear(rectCenter.Center().Y, 150, 1.5) {
		t.Fatalf("初始 Toast 未居中: %+v", rectCenter)
	}

	toastReplaceAwait(t, tt, "顶部提示文案", "居中小提示")
	if tt.Animating() {
		t.Fatal("center→top 替换不应重播入场")
	}
	rectTop, ok := tt.Find("顶部提示文案")
	if !ok {
		t.Fatalf("替换后找不到 top Toast: %v", tt.Texts())
	}
	if tt.HasText("居中小提示") {
		t.Fatal("center→top 后旧文案仍在")
	}
	if !toastReplaceNear(rectTop.Center().Y, 60, 1.5) || !toastReplaceNear(rectTop.Center().X, 195, 1.5) {
		t.Errorf("top Toast 中心应为 (195,60)，实际 (%v,%v) rect=%+v", rectTop.Center().X, rectTop.Center().Y, rectTop)
	}
	pxTop, pyTop := int(rectTop.X)+6, int(rectTop.Center().Y)
	shadeTop := toastReplaceShade(tt.Image().RGBAAt(pxTop, pyTop))
	if !toastReplaceNear(float32(shadeTop), 228, 4) {
		t.Errorf("top Toast 卡片背景 shade=%d，want≈228", shadeTop)
	}
	topFirst := toastReplaceCopy(tt.Image())

	toastReplaceAwait(t, tt, "底部提示文案要更长一些", "顶部提示文案")
	if tt.Animating() {
		t.Fatal("top→bottom 替换不应重播入场")
	}
	rectBottom, ok := tt.Find("底部提示文案要更长一些")
	if !ok {
		t.Fatalf("替换后找不到 bottom Toast: %v", tt.Texts())
	}
	if tt.HasText("顶部提示文案") {
		t.Fatal("top→bottom 后旧文案仍在")
	}
	if !toastReplaceNear(rectBottom.Center().Y, 240, 1.5) || !toastReplaceNear(rectBottom.Center().X, 195, 1.5) {
		t.Errorf("bottom Toast 中心应为 (195,240)，实际 (%v,%v) rect=%+v", rectBottom.Center().X, rectBottom.Center().Y, rectBottom)
	}
	if rectBottom.W <= rectTop.W {
		t.Errorf("更长文案应使卡片变宽: top=%+v bottom=%+v", rectTop, rectBottom)
	}
	if rectBottom.Y+rectBottom.H > 300 || rectBottom.Y < 0 {
		t.Errorf("bottom Toast 越出窗口: %+v", rectBottom)
	}
	pxBottom, pyBottom := int(rectBottom.X)+6, int(rectBottom.Center().Y)
	shadeBottom := toastReplaceShade(tt.Image().RGBAAt(pxBottom, pyBottom))
	if !toastReplaceNear(float32(shadeBottom), 228, 4) {
		t.Errorf("bottom Toast 卡片背景 shade=%d，want≈228", shadeBottom)
	}
	// 原 top 卡片区域在替换后应恢复底色（没有旧卡片残影）。
	// 用原来位于 top 卡片内的一个点（取新卡不覆盖的 y）确认是底色。
	if got := tt.Image().RGBAAt(pxTop, pyTop); got == topFirst.RGBAAt(pxTop, pyTop) {
		t.Errorf("top→bottom 后原位仍有旧卡片像素: (%d,%d)=%v", pxTop, pyTop, got)
	}
	t.Logf("position replace: rectCenter=%+v rectTop=%+v rectBottom=%+v shades top=%d bottom=%d",
		rectCenter, rectTop, rectBottom, shadeTop, shadeBottom)
}

// TestUIUXToastReplaceMaskClickable：同 key 替换时 maskClickable 也能原地
// 切换：true→false 出现透明全屏拦截层（背后点击被挡、不染色、卡片仍为
// RoleStatus），false→true 移除拦截（背后点击恢复穿透），全程不重播入场。
func TestUIUXToastReplaceMaskClickable(t *testing.T) {
	clicks := 0
	tt := ui.NewTester(func() {
		Apply(Light())
		ui.Column().Style(
			s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center),
		).Children(func() {
			Button("显示提示", ButtonOnClick(func() {
				Toast("穿透提示", ToastDuration(0), ToastMaskClickable(true))
				ui.Current().After(1500*time.Millisecond, func() {
					Toast("阻隔提示", ToastDuration(0), ToastMaskClickable(false))
				})
				ui.Current().After(2100*time.Millisecond, func() {
					Toast("恢复穿透", ToastDuration(0), ToastMaskClickable(true))
				})
			})).Style(s.AlignSelf(s.Center))
			Button("背后按钮", ButtonOnClick(func() { clicks++ })).Style(s.AlignSelf(s.Center))
		})
	}, 390, 300)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	baseline := toastReplaceCopy(tt.Image())

	if err := tt.Click("显示提示"); err != nil {
		t.Fatalf("点击显示提示失败: %v", err)
	}
	toastReplaceSettle(t, tt)
	rectTrue0, ok := tt.Find("穿透提示")
	if !ok {
		t.Fatal("找不到穿透 Toast")
	}
	statusTrue0, ok := tt.AccessByRole(ui.RoleStatus, "穿透提示")
	if !ok || statusTrue0.Bounds != rectTrue0 {
		t.Fatalf("穿透 Toast 应只有卡片 RoleStatus: ok=%v status=%+v rect=%+v", ok, statusTrue0.Bounds, rectTrue0)
	}
	behind, ok := tt.Find("背后按钮")
	if !ok {
		t.Fatal("找不到背后按钮")
	}
	center := behind.Center()
	if center.X < rectTrue0.X || center.X > rectTrue0.X+rectTrue0.W ||
		center.Y < rectTrue0.Y || center.Y > rectTrue0.Y+rectTrue0.H {
		t.Fatalf("测试布局不成立: 背后按钮中心 %+v 不在 Toast 矩形 %+v 内", center, rectTrue0)
	}
	if err := tt.Click("背后按钮"); err != nil {
		t.Fatalf("maskClickable=true 时背后按钮应可点: %v", err)
	}
	tt.Frame()
	if clicks != 1 {
		t.Fatalf("穿透期间点击背后按钮次数=%d，want 1", clicks)
	}
	// 走到 1.5s 的替换定时器（背后按钮的反馈动画无需等完；await 只推进到
	// 替换文案出现）。
	toastReplaceAwait(t, tt, "阻隔提示", "穿透提示")
	if tt.Animating() {
		t.Fatal("true→false 替换不应重播入场")
	}
	rectFalse, ok := tt.Find("阻隔提示")
	if !ok {
		t.Fatalf("替换后找不到阻隔 Toast: %v", tt.Texts())
	}
	if tt.HasText("穿透提示") {
		t.Fatal("true→false 后旧文案仍在")
	}
	statusFalse, ok := tt.AccessByRole(ui.RoleStatus, "阻隔提示")
	if !ok {
		t.Fatal("阻隔 Toast 缺少 RoleStatus")
	}
	if statusFalse.Bounds != rectFalse {
		t.Errorf("阻隔 Toast RoleStatus 应仍包住卡片: status=%+v rect=%+v", statusFalse.Bounds, rectFalse)
	}
	if rectFalse.W >= 390 || rectFalse.H >= 300 {
		t.Errorf("阻隔 Toast RoleStatus 不应变成全屏: %+v", rectFalse)
	}
	if !toastReplaceNear(rectFalse.Center().Y, 150, 1.5) || !toastReplaceNear(rectFalse.Center().X, 195, 1.5) {
		t.Errorf("true→false 后卡片位置应保持居中: %+v", rectFalse)
	}
	if got := tt.Image().RGBAAt(5, 5); got != baseline.RGBAAt(5, 5) {
		t.Errorf("全屏拦截层不应染色/压暗背景: corner %v → %v", baseline.RGBAAt(5, 5), got)
	}
	pxFalse, pyFalse := int(rectFalse.X)+6, int(rectFalse.Center().Y)
	if got := tt.Image().RGBAAt(pxFalse, pyFalse); got == baseline.RGBAAt(pxFalse, pyFalse) {
		t.Errorf("阻隔 Toast 内层卡片应仍绘制深色背景: (%d,%d)=%v", pxFalse, pyFalse, got)
	}
	if shade := toastReplaceShade(tt.Image().RGBAAt(pxFalse, pyFalse)); shade > 400 {
		t.Errorf("true→false 后卡片背景 shade=%d，应仍为深色卡片（semi-transparent 70%% 黑）", shade)
	}
	if err := tt.Click("背后按钮"); err == nil {
		t.Fatal("maskClickable=false 时背后按钮不应被点击命中")
	}
	tt.Frame()
	if clicks != 1 {
		t.Fatalf("阻隔期间背后点击次数=%d，want 1", clicks)
	}

	// false→true：到 2.1s 定时器触发替换，拦截层消失、背后恢复可点。
	toastReplaceAwait(t, tt, "恢复穿透", "阻隔提示")
	if tt.Animating() {
		t.Fatal("false→true 替换不应重播入场")
	}
	rectRestored, ok := tt.Find("恢复穿透")
	if !ok {
		t.Fatalf("替换后找不到恢复穿透 Toast: %v", tt.Texts())
	}
	if tt.HasText("阻隔提示") {
		t.Fatal("false→true 后旧阻隔文案仍在")
	}
	if !toastReplaceNear(rectRestored.Center().Y, 150, 1.5) || !toastReplaceNear(rectRestored.Center().X, 195, 1.5) {
		t.Errorf("false→true 后卡片位置应保持居中: %+v", rectRestored)
	}
	if err := tt.Click("背后按钮"); err != nil {
		t.Fatalf("maskClickable 恢复 true 后背后按钮应可点: %v", err)
	}
	tt.Frame()
	if clicks != 2 {
		t.Fatalf("恢复穿透后点击次数=%d，want 2", clicks)
	}
	if !tt.HasText("恢复穿透") {
		t.Fatal("恢复穿透后 Toast 文案不应消失")
	}
	t.Logf("mask replace: rectTrue0=%+v rectFalse=%+v rectRestored=%+v clicks=%d", rectTrue0, rectFalse, rectRestored, clicks)
}

// TestUIUXToastReplaceResetsDuration：替换按新 duration 重新计时（旧计时被
// 取消，不会在旧到期点误关新 Toast）；新 duration=0 则变成常驻。
func TestUIUXToastReplaceResetsDuration(t *testing.T) {
	t.Run("positive-reset", func(t *testing.T) {
		oldClosed, newClosed := 0, 0
		tt := ui.NewTester(func() {
			Apply(Light())
			Button("显示旧计时", ButtonOnClick(func() {
				Toast("旧计时", ToastDuration(80*time.Millisecond), ToastOnClose(func() { oldClosed++ }))
				ui.Current().After(50*time.Millisecond, func() {
					Toast("新计时", ToastDuration(200*time.Millisecond), ToastOnClose(func() { newClosed++ }))
				})
			}))
		}, 390, 300)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		if err := tt.Click("显示旧计时"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		// 下一枚定时器应是 50ms 的替换（旧 Toast 的 80ms 到期还在后面）。
		delay, ok := tt.NextTimer()
		if !ok || delay <= 0 {
			t.Fatalf("替换定时器应已排定: delay=%v ok=%v timers=%d", delay, ok, tt.Timers())
		}
		tt.Advance(delay)
		tt.Frame()
		// 替换定时器已触发：现在文本应为新计时，旧计时器应已被取消。
		if !tt.HasText("新计时") {
			t.Fatalf("替换定时器触发时应已原地替换为新计时: %v", tt.Texts())
		}
		delay, ok = tt.NextTimer()
		if !ok || delay <= 0 {
			t.Fatalf("新 Toast 应重排新 duration 的定时器: delay=%v ok=%v timers=%d", delay, ok, tt.Timers())
		}
		if delay < 100*time.Millisecond {
			t.Fatalf("下一枚定时器距替换仅 %v，旧 80ms 计时未取消或新 200ms 未从替换时重置", delay)
		}
		tt.Advance(delay - 40*time.Millisecond) // 距新到期尚余 ~24ms；旧 80ms 到期点早已过
		tt.Frame()
		if oldClosed != 0 {
			t.Errorf("替换后旧计时器的到期不应关闭新 Toast: oldClosed=%d", oldClosed)
		}
		if newClosed != 0 || !tt.HasText("新计时") {
			t.Errorf("新 duration 到期前新 Toast 应仍在（从替换时起算 200ms）: newClosed=%d texts=%v", newClosed, tt.Texts())
		}
		tt.Advance(60 * time.Millisecond)
		if newClosed != 1 || oldClosed != 0 {
			t.Errorf("新 duration 到点应只回调新 OnClose 一次: old=%d new=%d want old=0 new=1", oldClosed, newClosed)
		}
	})
	t.Run("to-permanent", func(t *testing.T) {
		newClosed := 0
		tt := ui.NewTester(func() {
			Apply(Light())
			Button("显示旧计时", ButtonOnClick(func() {
				Toast("旧计时", ToastDuration(80*time.Millisecond))
				ui.Current().After(50*time.Millisecond, func() {
					Toast("改为常驻", ToastDuration(0), ToastOnClose(func() { newClosed++ }))
				})
			}))
			Button("清空提示", ButtonOnClick(ToastClear))
		}, 390, 300)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		if err := tt.Click("显示旧计时"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Advance(150 * time.Millisecond)
		tt.Frame()
		if !tt.HasText("改为常驻") {
			t.Fatalf("替换为 duration=0 后应常驻: %v", tt.Texts())
		}
		if newClosed != 0 {
			t.Errorf("常驻 Toast 不应自动关闭: newClosed=%d", newClosed)
		}
		if err := tt.Click("清空提示"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if newClosed != 1 {
			t.Errorf("ToastClear 后应回调新 OnClose 一次: newClosed=%d", newClosed)
		}
	})
}

// TestUIUXToastReplaceDifferentKeysCoexist：不同 key 的 Toast 仍各自独立进出，
// 同 key 原地替换只影响自己（不重建/不扰动另一条），ToastClear 时两条都走
// 退场 ghost 并各自回调 OnClose。
func TestUIUXToastReplaceDifferentKeysCoexist(t *testing.T) {
	oldOne, oldTwo, newOne := 0, 0, 0
	tt := ui.NewTester(func() {
		Apply(Light())
		ui.Column().Style(s.Padding(dip12), s.Gap(dip8)).Children(func() {
			Button("显示一号", ButtonOnClick(func() {
				Toast("一号提示", ToastDuration(0), toastReplaceKey("toast-one"), ToastOnClose(func() { oldOne++ }))
				ui.Current().After(1200*time.Millisecond, func() {
					Toast("一号更新", ToastDuration(0), toastReplaceKey("toast-one"), ToastOnClose(func() { newOne++ }))
				})
			}))
			Button("显示二号", ButtonOnClick(func() {
				Toast("二号提示", ToastDuration(0), toastReplaceKey("toast-two"), ToastOnClose(func() { oldTwo++ }))
			}))
			Button("清空提示", ButtonOnClick(ToastClear))
		})
	}, 390, 300)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	if err := tt.Click("显示一号"); err != nil {
		t.Fatal(err)
	}
	toastReplaceSettle(t, tt)
	rectOne, ok := tt.Find("一号提示")
	if !ok {
		t.Fatal("找不到一号 Toast")
	}

	if err := tt.Click("显示二号"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.Animating() {
		t.Fatal("不同 key 的新 Toast 应独立走入场 spring")
	}
	toastReplaceSettle(t, tt)
	rectTwo, ok := tt.Find("二号提示")
	if !ok {
		t.Fatalf("找不到二号 Toast: %v", tt.Texts())
	}
	if !tt.HasText("一号提示") {
		t.Fatal("不同 key 的多 Toast 应并存（一号消失）")
	}
	if toastReplaceNear(rectOne.Center().Y, rectTwo.Center().Y, 0.5) {
		t.Fatalf("两条 Toast 应各占一行而非重叠: one=%+v two=%+v", rectOne, rectTwo)
	}

	// 一号原地替换：不影响二号的位置/存在，也不重播入场。
	toastReplaceAwait(t, tt, "一号更新", "一号提示")
	if tt.Animating() {
		t.Fatal("不同 key 并存时原地替换一号不应触发动画")
	}
	if !tt.HasText("一号更新") || tt.HasText("一号提示") {
		t.Fatalf("一号应原地换为更新文案: %v", tt.Texts())
	}
	if !tt.HasText("二号提示") {
		t.Fatal("一号替换不应影响二号 Toast")
	}
	rectTwoAfter, ok := tt.Find("二号提示")
	if !ok {
		t.Fatal("一号替换后找不到二号 Toast")
	}
	if rectTwoAfter != rectTwo {
		t.Errorf("一号替换不应改变二号卡片几何: before=%+v after=%+v", rectTwo, rectTwoAfter)
	}
	if _, ok := tt.AccessByRole(ui.RoleStatus, "一号更新"); !ok {
		t.Fatal("一号替换后缺少新 RoleStatus")
	}
	if _, ok := tt.AccessByRole(ui.RoleStatus, "一号提示"); ok {
		t.Fatal("一号替换后旧 RoleStatus 仍在")
	}
	if oldOne != 0 || oldTwo != 0 || newOne != 0 {
		t.Errorf("替换/并存期间不应触发 OnClose: oldOne=%d oldTwo=%d newOne=%d", oldOne, oldTwo, newOne)
	}

	// ToastClear：两条同时退场 ghost，各自回调用最新配置的回调一次。
	if err := tt.Click("清空提示"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.Animating() {
		t.Fatal("ToastClear 后两条 Toast 应一起走退场动画")
	}
	for waited := 0; waited < 1500 && tt.Animating(); waited += 50 {
		tt.Advance(50 * time.Millisecond)
		tt.Frame()
	}
	if tt.Animating() {
		t.Fatal("多 Toast 退场 1.5s 内未稳定")
	}
	if tt.HasText("一号更新") || tt.HasText("二号提示") {
		t.Errorf("退场稳定后仍残留 Toast: %v", tt.Texts())
	}
	if oldOne != 0 || newOne != 1 || oldTwo != 1 {
		t.Errorf("OnClose 次数异常: oldOne=%d newOne=%d oldTwo=%d want 0/1/1", oldOne, newOne, oldTwo)
	}
	t.Logf("multi-key: rectOne=%+v rectTwo=%+v rectTwoAfter=%+v", rectOne, rectTwo, rectTwoAfter)
}
