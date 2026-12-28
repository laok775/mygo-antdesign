package ant_test

import (
	"image"
	"math"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// stepsNarrowItems 是 nav-10 / samples/nav/demo.go StepsDemo 的三步文案（第 2 步
// 带副标题「剩余 00:00:08」）：480 宽曾把副标题压到第 3 步图标上（R257 §2 P2）。
func stepsNarrowItems() []ant.StepItem {
	return []ant.StepItem{
		{Title: "已完成", Content: "这是描述信息。"},
		{Title: "进行中", Content: "这是描述信息。", SubTitle: "剩余 00:00:08"},
		{Title: "等待中", Content: "这是描述信息。"},
	}
}

// stepsNarrowView 与 golden 的 controlView 一致：Light、16px 页边距、列间距 12px。
// 画布 480×360 或 900×360。
func stepsNarrowRender(t *testing.T, w int, opts ...ant.StepsOption) *ui.Tester {
	t.Helper()
	cur := ui.NewSignal(1)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		page := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16))
		page.Children(func() {
			col := ui.Column().Style(s.Width(s.Fill), s.Gap(12))
			col.Children(func() {
				ant.Steps(cur, stepsNarrowItems(), opts...)
			})
		})
	}, float32(w), 360)
	tt.SetLocale("zh-Hans")
	navFrames(tt)
	t.Cleanup(tt.Close)
	return tt
}

// stepsNarrowIcon 取 Steps 图标 Access 节点（32/24px 见方的状态 Box）：图标与标题
// 文案同名（如「进行中」），用尺寸区分。
func stepsNarrowIcon(tt *ui.Tester, label string) ui.Rect {
	for _, n := range navAccessWithLabel(tt, label) {
		if n.W >= 20 && n.W <= 44 && n.H >= 20 && n.H <= 44 {
			return ui.Rect{X: float32(n.X), Y: float32(n.Y), W: float32(n.W), H: float32(n.H)}
		}
	}
	return ui.Rect{}
}

// stepsNarrowTextRect 取文案 Access 节点（Role 非 0 = 文本节点）：小号 Steps 的
// 图标 24×24 也满足 navTextRect 的 H≤26 过滤，这里排除图标（图标 Role=0）。
func stepsNarrowTextRect(tt *ui.Tester, label string) (ui.Rect, bool) {
	for _, n := range navAccessWithLabel(tt, label) {
		if n.Role != 0 && n.H <= 30 && n.W >= 12 {
			return ui.Rect{X: float32(n.X), Y: float32(n.Y), W: float32(n.W), H: float32(n.H)}, true
		}
	}
	return ui.Rect{}, false
}

// stepsNarrowInkExtent 在矩形扫描区里找与背景不同的像素（可见墨迹/底色）的 x 范围。
func stepsNarrowInkExtent(img *image.RGBA, x0, x1, y0, y1 float32, bg uint32) (lo, hi, n int) {
	lo = 1 << 30
	hi = -1
	for y := int(math.Ceil(float64(y0))); y <= int(math.Floor(float64(y1))); y++ {
		for x := int(math.Ceil(float64(x0))); x <= int(math.Floor(float64(x1))); x++ {
			if uiuxPx(img, float32(x), float32(y)) != bg {
				if x < lo {
					lo = x
				}
				if x > hi {
					hi = x
				}
				n++
			}
		}
	}
	if n == 0 {
		return 0, 0, 0
	}
	return lo, hi, n
}

// stepsNarrowLongestRun 返回某一行的最长连续非背景像素段（用于确认 rail 在图标
// 中线高度上、位于副标题之后且不贴下一步图标）。
func stepsNarrowLongestRun(img *image.RGBA, x0, x1 float32, y int, bg uint32) (start, end int) {
	start, end = -1, -1
	cur := -1
	for x := int(math.Ceil(float64(x0))); x <= int(math.Floor(float64(x1))); x++ {
		if uiuxPx(img, float32(x), float32(y)) != bg {
			if cur < 0 {
				cur = x
			}
		} else if cur >= 0 {
			if x-cur > end-start+1 {
				start, end = cur, x-1
			}
			cur = -1
		}
	}
	if cur >= 0 && int(math.Floor(float64(x1)))-cur+1 > end-start+1 {
		start = cur
		end = int(math.Floor(float64(x1)))
	}
	return start, end
}

// TestUIUXStepsNarrowSubtitleDoesNotOverlapNextIcon 锁定 R257 §2 的 P2：
// 480 宽下第 2 步副标题「剩余 00:00:08」不再覆盖/紧贴第 3 步图标，标题与副标题
// 完整可读（空间不足时按 antd wordBreak: break-word 折到下一行）；900 宽保持单行。
// 旧实现（stepsTitle/副标题 NoShrink、head 单行不折）在 480 下副标题文字框
// 右缘 x≈355 压进第 3 步图标（x≈326..358），墨迹最右 x≈325 距图标仅 1px，
// 本测试的 Bounds 与墨迹断言均会失败。
func TestUIUXStepsNarrowSubtitleDoesNotOverlapNextIcon(t *testing.T) {
	dl := ant.DefaultLocale()
	for _, tc := range []struct {
		name     string
		w        int
		opts     []ant.StepsOption
		sameLine bool // 900 宽：标题与副标题同行；480 宽：副标题折到下一行/独占一行
	}{
		{"480-default", 480, nil, false},
		{"480-outlined-small", 480, []ant.StepsOption{ant.StepsOutlined(), ant.StepsSize(ant.Small)}, false},
		{"900-default", 900, nil, true},
		{"900-outlined-small", 900, []ant.StepsOption{ant.StepsOutlined(), ant.StepsSize(ant.Small)}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := stepsNarrowRender(t, tc.w, tc.opts...)
			icon2 := stepsNarrowIcon(tt, dl.StepProcess)
			icon3 := stepsNarrowIcon(tt, dl.StepWait)
			if icon2.W == 0 || icon3.W == 0 {
				t.Fatalf("找不到第 2/3 步图标节点：icon2=%+v icon3=%+v", icon2, icon3)
			}
			// 第 2、3 步图标保持水平次序与同一水平线（不会因副标题折行把图标挤歪）。
			if icon2.X+icon2.W > icon3.X {
				t.Errorf("图标次序错乱：第 2 步图标 x=%.1f..%.1f 应在第 3 步图标 x=%.1f 左侧", icon2.X, icon2.X+icon2.W, icon3.X)
			}
			if math.Abs(float64(icon2.Y-icon3.Y)) > 0.5 {
				t.Errorf("第 2/3 步图标未对齐同一水平线：y=%.1f vs %.1f", icon2.Y, icon3.Y)
			}

			// 所有标题完整可见且单行（48px 自然宽），不越过下一步图标。
			for _, title := range []string{"已完成", "进行中", "等待中"} {
				r, ok := stepsNarrowTextRect(tt, title)
				if !ok {
					t.Fatalf("标题 %q 未渲染", title)
				}
				if r.H > 26 {
					t.Errorf("%s 宽下标题 %q 折行/过高：h=%.1f", tc.name, title, r.H)
				}
				if r.W < 47.5 {
					t.Errorf("%s 宽下标题 %q 文字框宽 %.1f（自然宽 48），疑似被裁/压缩", tc.name, title, r.W)
				}
				if r.X+r.W > float32(tc.w)-16+0.5 {
					t.Errorf("%s 宽下标题 %q 越过页面内容右缘：right=%.1f > %.1f", tc.name, title, r.X+r.W, float32(tc.w)-16)
				}
				if title != "等待中" && r.X+r.W > icon3.X-8 {
					t.Errorf("%s 宽下标题 %q 贴近/覆盖第 3 步图标：right=%.1f，icon3.X=%.1f（须留 ≥8px）", tc.name, title, r.X+r.W, icon3.X)
				}
			}

			sub, ok := stepsNarrowTextRect(tt, "剩余 00:00:08")
			if !ok {
				t.Fatal("找不到副标题「剩余 00:00:08」")
			}
			title2, _ := stepsNarrowTextRect(tt, "进行中")
			// 副标题完整显示：自然宽 88.14px，单行（不出现「00:00:0 / 8」式拆字）。
			if sub.W < 87.5 {
				t.Errorf("%s 宽下副标题文字框宽 %.1f（自然宽 88.14），疑似被压缩", tc.name, sub.W)
			}
			if sub.H > 26 {
				t.Errorf("%s 宽下副标题折行：文字框高 %.1f（单行约 22）", tc.name, sub.H)
			}
			// 文字区域（Bounds）右缘与第 3 步图标留足间距，而不是压上去。
			if sub.X+sub.W > icon3.X-8 {
				t.Errorf("%s 宽下副标题文字区域右缘 %.1f 覆盖/紧贴第 3 步图标左缘 %.1f（须留 ≥8px）", tc.name, sub.X+sub.W, icon3.X)
			}
			if sub.X < icon2.X+icon2.W {
				t.Errorf("%s 宽下副标题越到第 2 步图标左侧：sub.X=%.1f icon2.right=%.1f", tc.name, sub.X, icon2.X+icon2.W)
			}
			if tc.sameLine {
				// 900 宽：副标题仍在标题右侧同行（不回归为折行）。
				if sub.Y < title2.Y-1 || sub.Y > title2.Y+title2.H-2 {
					t.Errorf("%s 宽下副标题不再与标题同行：title y=%.1f..%.1f sub y=%.1f..%.1f", tc.name, title2.Y, title2.Y+title2.H, sub.Y, sub.Y+sub.H)
				}
			} else {
				// 480 宽：副标题折到标题下一行（而不是挤在同一行里被压缩/裁切）。
				if sub.Y < title2.Y+title2.H-0.5 {
					t.Errorf("%s 宽下副标题仍在标题同一行（旧截断布局回归）：title y=%.1f..%.1f sub y=%.1f", tc.name, title2.Y, title2.Y+title2.H, sub.Y)
				}
			}

			// 墨迹断言：副标题所在竖带里，文字必须画满自己的文字框（≥ right-8），
			// 且最右墨迹距第 3 步图标 ≥8px。旧实现副标题墨迹最右约 x=325（图标
			// 左缘 326，仅 1px），且距文字框右缘 355 还差约 30px（被图标盖掉/截断）。
			img := tt.Image()
			bg := uiuxPx(img, 2, 2)
			x1 := float32(math.Min(float64(icon3.X-1), float64(sub.X+sub.W+2)))
			lo, hi, n := stepsNarrowInkExtent(img, icon2.X+icon2.W+0.5, x1, sub.Y+1, sub.Y+sub.H-2, bg)
			if n == 0 {
				t.Fatalf("%s 宽下副标题区域没有任何可见墨迹（未渲染）", tc.name)
			}
			if float32(hi) < sub.X+sub.W-8 {
				t.Errorf("%s 宽下副标题墨迹最右 x=%d 远未画满文字框（right=%.1f）：文字被裁/被遮挡", tc.name, hi, sub.X+sub.W)
			}
			if float32(hi) > icon3.X-8 {
				t.Errorf("%s 宽下副标题墨迹最右 x=%d 覆盖/紧贴第 3 步图标左缘 %.1f（须留 ≥8px）", tc.name, hi, icon3.X)
			}
			if !tc.sameLine {
				// 480 宽副标题独占一行：该竖带里不应混入标题墨迹（最小 x 从副标题左缘起）。
				if float32(lo) < sub.X-2 {
					t.Errorf("%s 宽下副标题竖带墨迹左缘 x=%d 早于副标题 x=%.1f（标题/其它内容混入同一行）", tc.name, lo, sub.X)
				}
			}

			// 第 3 步图标前的 16px 项间距（antd title-horizontal-item-margin）必须
			// 干净：副标题、rail 都不能画进这条留白或压到图标上。
			if _, _, gutter := stepsNarrowInkExtent(img, icon3.X-15.5, icon3.X-0.5, icon2.Y-1, icon2.Y+74, bg); gutter != 0 {
				t.Errorf("%s 宽下第 3 步图标前 16px 项间留白有 %d 个非背景像素（文字/rail 越界）", tc.name, gutter)
			}

			// 900 宽：第 2 步到第 3 步的 rail 仍在图标中线高度上，从副标题之后
			// 延伸、止于项末（不贴下一步图标）；480 宽空间不足时 rail 可为 0 宽
			// （antd rail flex: 1 1 0%，副标题用尽宽度即 0 宽），故只断言行内不越界。
			if tc.sameLine {
				cy := int(icon2.Y + icon2.H/2)
				best := 0
				for _, yy := range []int{cy - 1, cy, cy + 1} {
					start, end := stepsNarrowLongestRun(img, sub.X+sub.W+4, icon3.X-8, yy, bg)
					if start >= 0 && end-start+1 > best {
						best = end - start + 1
					}
				}
				if best < 40 {
					t.Errorf("%s 宽下第 2→3 步 rail 缺失/过短：图标中线附近最长连续段仅 %dpx（期望 ≥40px，从副标题后延伸到项末）", tc.name, best)
				}
			}
		})
	}
}

// TestUIUXStepsNarrowClickKeyboardAria 锁定 480 宽折行后的交互不回归：整项仍是
// RoleButton、可点击命中（含副标题/标题区域），点击切换 current，键盘仍可激活。
func TestUIUXStepsNarrowClickKeyboardAria(t *testing.T) {
	cur := ui.NewSignal(0)
	var changed []int
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		page := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16))
		page.Children(func() {
			col := ui.Column().Style(s.Width(s.Fill), s.Gap(12))
			col.Children(func() {
				ant.Steps(cur, stepsNarrowItems(), ant.StepsOnChange(func(i int) { changed = append(changed, i) }))
			})
		})
	}, 480, 360)
	tt.SetLocale("zh-Hans")
	navFrames(tt)
	defer tt.Close()

	// 整项可点击：第 2 步（含折到下一行的副标题）仍是带名称的 RoleButton。
	var second ui.Rect
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleButton && strings.Contains(a.Name, "进行中") && strings.Contains(a.Name, "剩余 00:00:08") {
			second = a.Bounds
			break
		}
	}
	if second.W == 0 {
		t.Fatal("480 宽下第 2 步整项不是含标题+副标题名称的 RoleButton（ARIA 回归）")
	}
	if second.W > 480 {
		t.Errorf("第 2 步 RoleButton bounds 过宽：%+v", second)
	}

	// 点击折行后的副标题区域仍命中第 2 步整项。
	sub, okFind := tt.Find("剩余 00:00:08")
	if !okFind {
		t.Fatal("找不到副标题「剩余 00:00:08」")
	}
	tt.ClickAt(sub.Center())
	tt.Frame()
	if cur.Peek() != 1 {
		t.Fatalf("点击副标题后 current=%d，want 1", cur.Peek())
	}
	if len(changed) == 0 || changed[len(changed)-1] != 1 {
		t.Fatalf("点击副标题后 onChange 记录=%v，want 末项 1", changed)
	}

	// 点击第 3 步标题切到末尾（图标/标题与前一步不再重叠，命中区域正确）。
	var title3 ui.Rect
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleButton && strings.Contains(a.Name, "等待中") {
			title3 = a.Bounds
			break
		}
	}
	if title3.W == 0 {
		t.Fatal("找不到第 3 步整项 RoleButton")
	}
	// 点第 3 步标题所在位置（项内图标右侧 40..88px、标题行 20..40px）。
	tt.ClickAt(ui.Point{X: title3.X + 64, Y: title3.Y + 16})
	tt.Frame()
	if cur.Peek() != 2 {
		t.Fatalf("点击第 3 步后 current=%d，want 2", cur.Peek())
	}

	// 键盘：焦点在第 3 步 RoleButton 上按 Enter 仍可激活（MyGo 焦点激活逻辑）。
	// 再点回第 2 步后从头 Tab 聚焦到第一个可点步骤，Enter 切到第 1 步。
	tt.ClickAt(ui.Point{X: second.X + 64, Y: second.Y + 16})
	tt.Frame()
	if cur.Peek() != 1 {
		t.Fatalf("点击第 2 步后 current=%d，want 1", cur.Peek())
	}
	// 上一次点击已把焦点放在第 2 步 RoleButton 上：Tab 到第 3 步，Enter 激活。
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if cur.Peek() != 2 {
		t.Fatalf("键盘 Tab+Enter 激活第 3 步后 current=%d，want 2", cur.Peek())
	}
}
