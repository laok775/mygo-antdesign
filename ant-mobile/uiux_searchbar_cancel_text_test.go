package antmobile

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileSearchBarCancelText(t *testing.T) {
	defaultText := DefaultLocale().CancelSearch
	newTT := func(extra []SearchBarOption, cancels *int) (*ui.Tester, *ui.Signal[string]) {
		q := ui.NewSignal("abc")
		opts := []SearchBarOption{SearchBarPlaceholder("搜"), SearchBarShowCancel(true)}
		opts = append(opts, extra...)
		if cancels != nil {
			opts = append(opts, SearchBarOnCancel(func() { (*cancels)++ }))
		}
		tt := ui.NewTester(func() {
			Apply(Light())
			SearchBar(q, opts...)
		}, 390, 80)
		tt.Frame()
		if err := tt.Focus("搜"); err != nil {
			t.Fatalf("聚焦失败: %v", err)
		}
		tt.Frame()
		return tt, q
	}

	defTT, _ := newTT(nil, nil)
	defer defTT.Close()
	emptyTT, _ := newTT([]SearchBarOption{SearchBarCancelText("")}, nil)
	defer emptyTT.Close()
	if !bytes.Equal(defTT.Image().Pix, emptyTT.Image().Pix) {
		t.Fatal("SearchBarCancelText(\"\") 应回落当前 Locale 的 CancelSearch 并与默认整图一致")
	}
	explicitTT, _ := newTT([]SearchBarOption{SearchBarCancelText(defaultText)}, nil)
	defer explicitTT.Close()
	if !bytes.Equal(defTT.Image().Pix, explicitTT.Image().Pix) {
		t.Fatalf("SearchBarCancelText(%q) 应等于默认取消文案整图", defaultText)
	}

	cancels := 0
	customTT, customSig := newTT([]SearchBarOption{SearchBarCancelText("返回")}, &cancels)
	defer customTT.Close()
	if bytes.Equal(defTT.Image().Pix, customTT.Image().Pix) {
		t.Fatal("SearchBarCancelText(\"返回\") 应替换取消按钮文案")
	}
	di, ci := defTT.Image(), customTT.Image()
	n, minX, minY, maxX, maxY := 0, 999, 999, -1, -1
	for y := 0; y < di.Bounds().Dy(); y++ {
		for x := 0; x < di.Bounds().Dx(); x++ {
			if di.RGBAAt(x, y) != ci.RGBAAt(x, y) {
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
	if n == 0 {
		t.Fatal("自定义取消文案应有差异像素")
	}
	// 390宽、ShowCancel(true)聚焦后：取消按钮位于最右侧；自定义文案只改该按钮区。
	if minX < 300 || maxX >= 390 || minY < 0 || maxY > 31 {
		t.Fatalf("自定义取消文案差异应限于右侧取消按钮区: n=%d bbox=(%d,%d)-(%d,%d)", n, minX, minY, maxX, maxY)
	}
	if err := customTT.Click("返回"); err != nil {
		t.Fatalf("自定义取消文案应可点击定位: %v", err)
	}
	customTT.Frame()
	if customSig.Get() != "" || cancels != 1 {
		t.Fatalf("自定义取消文案仍应保持默认 clearOnCancel=true 清空与 OnCancel: query=%q cancels=%d", customSig.Get(), cancels)
	}
}
