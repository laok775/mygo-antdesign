package antmobile

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileStepIcon(t *testing.T) {
	light := Light()
	titles := []string{"已完成", "进行中", "待处理", "出错了"}
	makeItems := func(icon string) []Step {
		items := []Step{
			{Title: titles[0]},
			{Title: titles[1]},
			{Title: titles[2]},
			{Title: titles[3], Status: "error"},
		}
		if icon != "" {
			for i := range items {
				items[i].Icon = icon
			}
		}
		return items
	}
	newTT := func(items []Step, vertical bool) *ui.Tester {
		cur := ui.NewSignal(1)
		tt := ui.NewTester(func() {
			Apply(Light())
			if vertical {
				Steps(cur, items, StepsVertical(true))
			} else {
				Steps(cur, items)
			}
		}, 390, 240)
		tt.Frame()
		tt.Frame()
		return tt
	}
	countIn := func(tt *ui.Tester, x0, x1, y0, y1 int, color s.Color) int {
		img := tt.Image()
		n := 0
		for y := y0; y < y1 && y < img.Bounds().Dy(); y++ {
			for x := x0; x < x1 && x < img.Bounds().Dx(); x++ {
				if x < 0 || y < 0 {
					continue
				}
				p := img.RGBAAt(x, y)
				if p.R == color.R && p.G == color.G && p.B == color.B && p.A == color.A {
					n++
				}
			}
		}
		return n
	}
	expected := []struct {
		name  string
		color s.Color
	}{
		{"finish", light.Primary},
		{"process", light.Primary},
		{"wait", light.Border},
		{"error", light.Danger},
	}

	for _, vertical := range []bool{false, true} {
		dir := "horizontal"
		if vertical {
			dir = "vertical"
		}
		base := newTT(makeItems(""), vertical)
		defer base.Close()
		emptyItems := makeItems("")
		for i := range emptyItems {
			emptyItems[i].Icon = ""
		}
		empty := newTT(emptyItems, vertical)
		defer empty.Close()
		if !bytes.Equal(base.Image().Pix, empty.Image().Pix) {
			t.Fatalf("%s: 显式 Step.Icon 空串应与未设整图一致", dir)
		}
		custom := newTT(makeItems(IconCheckCircleFill), vertical)
		defer custom.Close()
		bimg, cimg := base.Image(), custom.Image()
		if bytes.Equal(bimg.Pix, cimg.Pix) {
			t.Fatalf("%s: 非空 Step.Icon 应替换默认圆点", dir)
		}
		rects := make([]ui.Rect, len(titles))
		for i, title := range titles {
			r, ok := base.Find(title)
			cr, cok := custom.Find(title)
			if !ok || !cok || r != cr {
				t.Fatalf("%s: 自定义图标不应移动标题 %q: base=%+v custom=%+v", dir, title, r, cr)
			}
			rects[i] = r
		}
		perStep := make([]int, len(titles))
		for y := 0; y < bimg.Bounds().Dy(); y++ {
			for x := 0; x < bimg.Bounds().Dx(); x++ {
				if bimg.RGBAAt(x, y) == cimg.RGBAAt(x, y) {
					continue
				}
				owner := -1
				for i, r := range rects {
					if vertical {
						if x >= 16 && x < 40 && float32(y) >= r.Y-12 && float32(y) < r.Y+r.H+12 {
							owner = i
							break
						}
					} else if float32(x) >= r.X+r.W/2-12 && float32(x) < r.X+r.W/2+12 && float32(y) < r.Y {
						owner = i
						break
					}
				}
				if owner < 0 {
					t.Fatalf("%s: 自定义 Step.Icon 改动应仅在对应 indicator 区域，发现差异(%d,%d)", dir, x, y)
				}
				perStep[owner]++
			}
		}
		for i, n := range perStep {
			if n == 0 {
				t.Fatalf("%s: 第%d步自定义图标应渲染在 indicator 区域", dir, i)
			}
			r := rects[i]
			var x0, x1, y0, y1 int
			if vertical {
				x0, x1 = 16, 40
				y0, y1 = int(r.Y)-12, int(r.Y+r.H+12)
			} else {
				cx := int(r.X + r.W/2)
				x0, x1 = cx-12, cx+12
				y0, y1 = 0, int(r.Y)
			}
			if got := countIn(custom, x0, x1, y0, y1, expected[i].color); got == 0 {
				t.Fatalf("%s: 第%d步(%s)图标应呈状态色 %+v，区域内精确色计数为0", dir, i, expected[i].name, expected[i].color)
			}
			if expected[i].name != "error" {
				if got := countIn(custom, x0, x1, y0, y1, light.Danger); got != 0 {
					t.Fatalf("%s: 非 error 的第%d步(%s)不应出现危险色像素: %d", dir, i, expected[i].name, got)
				}
			} else if got := countIn(custom, x0, x1, y0, y1, light.Primary); got != 0 {
				t.Fatalf("%s: error 步骤 indicator 不应出现主色像素: %d", dir, got)
			}
		}
	}
}
