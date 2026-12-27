package antmobile

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileNavBarBackIcon(t *testing.T) {
	newTT := func(opts ...NavBarOption) *ui.Tester {
		tt := ui.NewTester(func() {
			Apply(Light())
			NavBar("订单详情", opts...)
		}, 390, 60)
		tt.Frame()
		tt.Frame()
		return tt
	}
	defTT := newTT(NavBarBack(true), NavBarBackText("返回"))
	defer defTT.Close()
	emptyTT := newTT(NavBarBack(true), NavBarBackIcon(""), NavBarBackText("返回"))
	defer emptyTT.Close()
	if !bytes.Equal(defTT.Image().Pix, emptyTT.Image().Pix) {
		t.Fatal("NavBarBackIcon(\"\") 应回落 IconLeftOutline 并与未传整图一致")
	}
	defTitle, okTitle := defTT.Find("订单详情")
	defBack, okBack := defTT.Find("返回")
	if !okTitle || !okBack {
		t.Fatalf("默认标题/返回文字应可定位: title=%v back=%v", okTitle, okBack)
	}

	backed := 0
	customTT := newTT(NavBarBack(true), NavBarBackIcon(IconRightOutline), NavBarBackText("返回"),
		NavBarOnBack(func() { backed++ }))
	defer customTT.Close()
	if bytes.Equal(defTT.Image().Pix, customTT.Image().Pix) {
		t.Fatal("NavBarBackIcon(IconRightOutline) 应替换返回箭头图形")
	}
	customTitle, okTitle := customTT.Find("订单详情")
	customBack, okBack := customTT.Find("返回")
	if !okTitle || !okBack || customTitle != defTitle || customBack != defBack {
		t.Fatalf("自定义返回图标不应移动标题或返回文字: title=%+v/%+v back=%+v/%+v", defTitle, customTitle, defBack, customBack)
	}
	dimg, cimg := defTT.Image(), customTT.Image()
	changed := 0
	for y := 0; y < dimg.Bounds().Dy(); y++ {
		for x := 0; x < dimg.Bounds().Dx(); x++ {
			if dimg.RGBAAt(x, y) == cimg.RGBAAt(x, y) {
				continue
			}
			changed++
			if x < 12 || x >= 40 || y >= 45 {
				t.Fatalf("自定义返回图标改动应在左返回箭头区(x=12..39,y<45)，发现差异(%d,%d)", x, y)
			}
		}
	}
	if changed == 0 {
		t.Fatal("自定义返回图标应在左返回箭头区产生像素差异")
	}
	if err := customTT.Click("返回"); err != nil {
		t.Fatalf("自定义返回图标后点击返回失败: %v", err)
	}
	if backed != 1 {
		t.Fatalf("自定义返回图标后点击返回应触发 OnBack 一次: got=%d", backed)
	}

	customThenEmpty := newTT(NavBarBack(true), NavBarBackIcon(IconRightOutline), NavBarBackIcon(""), NavBarBackText("返回"))
	defer customThenEmpty.Close()
	if !bytes.Equal(defTT.Image().Pix, customThenEmpty.Image().Pix) {
		t.Fatal("先自定义再传空串应恢复默认整图（后传生效）")
	}
	emptyThenCustom := newTT(NavBarBack(true), NavBarBackIcon(""), NavBarBackIcon(IconRightOutline), NavBarBackText("返回"))
	defer emptyThenCustom.Close()
	if !bytes.Equal(customTT.Image().Pix, emptyThenCustom.Image().Pix) {
		t.Fatal("先空串再自定义应与直接自定义整图一致（后传生效）")
	}

	noBack := newTT()
	defer noBack.Close()
	noBackWithIcon := newTT(NavBarBackIcon(IconRightOutline))
	defer noBackWithIcon.Close()
	if !bytes.Equal(noBack.Image().Pix, noBackWithIcon.Image().Pix) {
		t.Fatal("未开启 NavBarBack(true) 时自定义返回图标不应显示")
	}
	if _, ok := noBackWithIcon.Find(loc().NavBarBack); ok {
		t.Fatal("未开启返回时不应出现返回按钮")
	}
}
