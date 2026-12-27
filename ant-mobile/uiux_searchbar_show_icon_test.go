package antmobile

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileSearchBarShowSearchIcon(t *testing.T) {
	t.Run("default and explicit true match", func(t *testing.T) {
		defQ, trueQ := ui.NewSignal(""), ui.NewSignal("")
		def := ui.NewTester(func() {
			Apply(Light())
			SearchBar(defQ, SearchBarPlaceholder("搜"))
		}, 390, 80)
		defer def.Close()
		tr := ui.NewTester(func() {
			Apply(Light())
			SearchBar(trueQ, SearchBarPlaceholder("搜"), SearchBarShowSearchIcon(true))
		}, 390, 80)
		defer tr.Close()
		def.Frame()
		tr.Frame()
		if !bytes.Equal(def.Image().Pix, tr.Image().Pix) {
			t.Fatal("SearchBarShowSearchIcon(true) 应与未传整图一致")
		}
		dr, okD := def.Find("搜")
		trRE, okT := tr.Find("搜")
		if !okD || !okT || dr != trRE {
			t.Fatalf("显式 true 的输入域矩形应与默认相同: def=%+v/%v true=%+v/%v", dr, okD, trRE, okT)
		}
	})

	t.Run("false hides icon with without-icon padding", func(t *testing.T) {
		defQ := ui.NewSignal("")
		def := ui.NewTester(func() {
			Apply(Light())
			SearchBar(defQ, SearchBarPlaceholder("搜"))
		}, 390, 80)
		defer def.Close()
		offQ := ui.NewSignal("")
		off := ui.NewTester(func() {
			Apply(Light())
			SearchBar(offQ, SearchBarPlaceholder("搜"), SearchBarShowSearchIcon(false))
		}, 390, 80)
		defer off.Close()
		customQ := ui.NewSignal("")
		custom := ui.NewTester(func() {
			Apply(Light())
			SearchBar(customQ, SearchBarPlaceholder("搜"), SearchBarShowSearchIcon(false), SearchBarSearchIcon(IconHeartFill))
		}, 390, 80)
		defer custom.Close()
		def.Frame()
		off.Frame()
		custom.Frame()
		if bytes.Equal(def.Image().Pix, off.Image().Pix) {
			t.Fatal("SearchBarShowSearchIcon(false) 应与默认整图不同")
		}
		if !bytes.Equal(off.Image().Pix, custom.Image().Pix) {
			t.Fatal("false 应隐藏自定义搜索图标，整图应与无图标默认搜索图一致")
		}

		ia, ib := def.Image(), off.Image()
		if ia.Bounds() != ib.Bounds() {
			t.Fatalf("窗口图尺寸不同: %v vs %v", ia.Bounds(), ib.Bounds())
		}
		n := 0
		minX, minY, maxX, maxY := ia.Bounds().Dx(), ia.Bounds().Dy(), -1, -1
		for y := 0; y < ia.Bounds().Dy(); y++ {
			for x := 0; x < ia.Bounds().Dx(); x++ {
				i := ia.PixOffset(x, y)
				if !bytes.Equal(ia.Pix[i:i+4], ib.Pix[i:i+4]) {
					n++
					if x < minX {
						minX = x
					}
					if y < minY {
						minY = y
					}
					if x > maxX {
						maxX = x
					}
					if y > maxY {
						maxY = y
					}
				}
			}
		}
		if n != 311 || minX != 10 || minY != 9 || maxX != 44 || maxY != 22 {
			t.Fatalf("无图标变化应仅落在左端图标/占位文字区域: n=%d bbox=(%d,%d)-(%d,%d)", n, minX, minY, maxX, maxY)
		}
		dr, okD := def.Find("搜")
		orr, okO := off.Find("搜")
		if !okD || !okO {
			t.Fatalf("两种模式都应可按「搜」找到/聚焦输入域: def=%v off=%v", okD, okO)
		}
		if orr.X != dr.X-16 || orr.W != dr.W+16 || orr.Y != dr.Y || orr.H != dr.H ||
			orr.X+orr.W != dr.X+dr.W {
			t.Fatalf("无图标左内边距应前移16且右缘/高度不变: def=%+v off=%+v", dr, orr)
		}

		if err := off.Focus("搜"); err != nil {
			t.Fatal(err)
		}
		off.Frame()
		off.Type("abc")
		off.Frame()
		if offQ.Get() != "abc" || !off.Focused("搜") {
			t.Fatalf("无图标搜索栏应仍可 Focus/Type: q=%q focused=%v", offQ.Get(), off.Focused("搜"))
		}
		if _, ok := off.Find(loc().Clear); !ok {
			t.Fatal("无图标搜索栏有值时仍应显示清除按钮")
		}
		if err := off.Click(loc().Clear); err != nil {
			t.Fatal(err)
		}
		off.Frame()
		if offQ.Get() != "" || !off.Focused("搜") {
			t.Fatalf("无图标搜索栏清除应清空并保持焦点: q=%q focused=%v", offQ.Get(), off.Focused("搜"))
		}
	})
}
