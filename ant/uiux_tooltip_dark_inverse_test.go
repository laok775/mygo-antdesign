package ant_test

import (
	"image"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

type uiuxR257ColorBox struct {
	n                      int
	minX, minY, maxX, maxY int
}

// uiuxR257FindColor 扫描整图或限定矩形内精确等于目标的灰阶像素；用于锁定
// Tooltip / Slider 值气泡的 colorBgSpotlight 底色与白字，避免只靠阈值放过
// 深色主题“亮灰底深字”的错误。
func uiuxR257FindColor(img *image.RGBA, c uint8, bounds image.Rectangle) uiuxR257ColorBox {
	b := uiuxR257ColorBox{minX: 1 << 30, minY: 1 << 30, maxX: -1, maxY: -1}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, bl, _ := img.At(x, y).RGBA()
			if uint8(r>>8) == c && uint8(g>>8) == c && uint8(bl>>8) == c {
				b.n++
				if x < b.minX {
					b.minX = x
				}
				if x > b.maxX {
					b.maxX = x
				}
				if y < b.minY {
					b.minY = y
				}
				if y > b.maxY {
					b.maxY = y
				}
			}
		}
	}
	return b
}

func uiuxR257TooltipTT(token *ant.AntToken) *ui.Tester {
	tt := ui.NewTester(func() {
		ant.Apply(token)
		ui.Column().Style(s.Padding(40)).Children(func() {
			ant.Tooltip("提示内容", func() {
				ant.Button("操作", ant.AriaLabel("操作目标"))
			})
		})
	}, 480, 220)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	return tt
}

// TestUIUXTooltipSpotlightInverseColors 对齐 antd 6.7.2：
//   - Light colorBgSpotlight = colorTextBase(黑) 85% => 白底合成 #262626(38)，
//     文字 colorTextLightSolid 恒白；旧实现用 Text(.88) 得 #1f1f1f(31)。
//   - Dark colorBgSpotlight = 黑色提亮 26% => #424242(66)，仍是暗底 + 白字；
//     旧实现未写 Theme.Inverse，落到 Text(.85 白) 叠深色 => #dcdcdc(220) +
//     深色字，反色方向相反。
//
// 本测直接扫描仅 Tooltip 存在时出现的精确灰阶像素并检查气泡 bbox 内白字，
// 旧实现（31/220 背景、无足够白字）必失败。
func TestUIUXTooltipSpotlightInverseColors(t *testing.T) {
	cases := []struct {
		name  string
		token *ant.AntToken
		bg    uint8
		oldBg uint8
	}{
		{"light", ant.Light(), 38, 31},
		{"dark", ant.Dark(), 66, 220},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tt := uiuxR257TooltipTT(tc.token)
			defer tt.Close()
			r, ok := tt.Find("操作目标")
			if !ok {
				t.Fatal("未找到 Tooltip 锚点")
			}
			tt.MoveTo(r.Center())
			tt.Advance(500 * time.Millisecond) // 150ms 进入延迟 + zoom 100ms + 余量
			img := tt.Image()
			all := img.Bounds()
			bg := uiuxR257FindColor(img, tc.bg, all)
			if bg.n < 800 {
				t.Fatalf("%s Tooltip 底色 %d 像素=%d，want ≥800（colorBgSpotlight）；旧实现底色为 %d", tc.name, tc.bg, bg.n, tc.oldBg)
			}
			if bg.maxX-bg.minX < 50 || bg.maxY-bg.minY < 20 {
				t.Fatalf("%s Tooltip 底色 bbox 过小: %+v", tc.name, bg)
			}
			// 气泡矩形内的白字（文本抗锯齿外仍有纯白核心像素）。
			region := image.Rect(bg.minX, bg.minY, bg.maxX+1, bg.maxY+1)
			white := uiuxR257FindColor(img, 255, region)
			minWhite := 15
			if tc.bg == 66 {
				// 暗色下整图还有别处的纯白元素，这里只限定在气泡矩形内。
				minWhite = 15
			}
			if white.n < minWhite {
				t.Fatalf("%s Tooltip 气泡内白字像素=%d，want ≥%d（colorTextLightSolid）；旧深色主题会落到深字", tc.name, white.n, minWhite)
			}
			old := uiuxR257FindColor(img, tc.oldBg, region)
			if old.n > 20 {
				t.Fatalf("%s Tooltip 气泡内仍出现旧底色 %d（%d 像素），说明反色映射回退", tc.name, tc.oldBg, old.n)
			}
		})
	}
}

// TestUIUXSliderValueBubbleSpotlightDark：Slider/RangeSlider 值气泡共用
// internal.InverseFill/InverseText；深色下也必须是 #424242 暗底 + 白字，
// 不能只修 Tooltip 本体。扫描悬停前基数、柄上方出现后的底色与白字。
func TestUIUXSliderValueBubbleSpotlightDark(t *testing.T) {
	v := ui.NewSignal(50.0)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Dark())
		c := ui.Current()
		ui.Column().Style(s.Padding(c.Theme().Space(10)), s.Width(s.Fill)).Children(func() {
			ant.Slider(v, ant.AriaLabel("音量")).Style(s.Width(360))
		})
	}, 480, 200)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	r, ok := tt.Find("音量")
	if !ok {
		t.Fatal("未找到 Slider")
	}
	before := uiuxR257FindColor(tt.Image(), 66, tt.Image().Bounds())
	cx := r.X + 5 + (r.W-10)*0.5
	cy := r.Y + r.H/2
	tt.MoveTo(ui.Point{X: cx, Y: cy})
	tt.Advance(500 * time.Millisecond)
	img := tt.Image()
	after := uiuxR257FindColor(img, 66, img.Bounds())
	if before.n != 0 {
		t.Fatalf("悬停前不应已有 #424242 气泡底，基线=%d 像素", before.n)
	}
	if after.n < 150 {
		t.Fatalf("深色 Slider 悬停后 #424242 值气泡底=%d 像素，want ≥150", after.n)
	}
	region := image.Rect(after.minX, after.minY, after.maxX+1, after.maxY+1)
	white := uiuxR257FindColor(img, 255, region)
	if white.n < 5 {
		t.Fatalf("深色 Slider 值气泡内白字像素=%d，want ≥5", white.n)
	}
}

// TestUIUXTooltipMinSizeAndLineHeight：antd tooltip/style/index.js:32-43 的
// 气泡最小 28×32、padding 6/8、行高 1.5715（14px→22px），单行气泡实际高 34。
// 旧实现未设 MinWidth/MinHeight/LineHeight，单行仅 30 高；本测按每行气泡底色
// 的宽度排除窄箭头行，量取气泡本体 bbox：极短文案宽应被 MinWidth 撑到 28，
// 单行高应为 34（22 行盒 + 上下各 6）。
func TestUIUXTooltipMinSizeAndLineHeight(t *testing.T) {
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(40)).Children(func() {
			ant.Tooltip("i", func() {
				ant.Button("操作", ant.AriaLabel("操作目标"))
			})
		})
	}, 480, 220)
	defer tt.Close()
	r, ok := tt.Find("操作目标")
	if !ok {
		t.Fatal("未找到 Tooltip 锚点")
	}
	tt.MoveTo(r.Center())
	tt.Advance(500 * time.Millisecond)
	img := tt.Image()
	b := img.Bounds()
	rowCount := make([]int, b.Dy())
	colCount := make([]int, b.Dx())
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			rr, gg, bb, _ := img.At(x, y).RGBA()
			if uint8(rr>>8) == 38 && uint8(gg>>8) == 38 && uint8(bb>>8) == 38 {
				rowCount[y-b.Min.Y]++
				colCount[x-b.Min.X]++
			}
		}
	}
	maxRow := 0
	for _, n := range rowCount {
		if n > maxRow {
			maxRow = n
		}
	}
	if maxRow < 28 {
		t.Fatalf("Tooltip 气泡最大行宽=%d，want ≥28（MinWidth 28）", maxRow)
	}
	// 只把宽度超过最大行宽一半的行算作气泡本体，排除窄箭头行与抗锯齿角行。
	bodyRows, bodyCols := 0, 0
	for _, n := range rowCount {
		if n > maxRow/2 {
			bodyRows++
		}
	}
	for _, n := range colCount {
		if n > 16 {
			bodyCols++
		}
	}
	t.Logf("tooltip background: maxRow=%d bodyRows=%d bodyCols=%d", maxRow, bodyRows, bodyCols)
	if bodyRows < 33 || bodyRows > 35 {
		t.Fatalf("Tooltip 单行气泡本体高=%d，want 34±1（行高22 + 上下padding6；旧实现30）", bodyRows)
	}
	if bodyCols != 28 {
		t.Fatalf("Tooltip 极短文案气泡本体宽=%d，want 28（MinWidth 28）", bodyCols)
	}
}
