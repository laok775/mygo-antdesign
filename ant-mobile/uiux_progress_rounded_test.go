package antmobile

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileProgressBarRounded(t *testing.T) {
	newBar := func(pct float32, opts ...ProgressBarOption) *ui.Tester {
		p := ui.NewSignal(pct)
		tt := ui.NewTester(func() {
			Apply(Light())
			ProgressBar(p, opts...)
		}, 390, 60)
		tt.Frame()
		tt.Frame()
		return tt
	}
	full := newBar(100.0)
	defer full.Close()
	fullTrue := newBar(100.0, ProgressBarRounded(true))
	defer fullTrue.Close()
	if !bytes.Equal(full.Image().Pix, fullTrue.Image().Pix) {
		t.Fatal("ProgressBarRounded(true) 应与默认逐像素一致")
	}
	fullSquare := newBar(100.0, ProgressBarRounded(false))
	defer fullSquare.Close()
	if bytes.Equal(full.Image().Pix, fullSquare.Image().Pix) {
		t.Fatal("ProgressBarRounded(false) 应绘制直角轨道/填充")
	}
	primary := fullSquare.Image().RGBAAt(4, 4)
	if full.Image().RGBAAt(4, 4) != primary {
		t.Fatalf("默认圆角中部应为进度色: default=%v square=%v", full.Image().RGBAAt(4, 4), primary)
	}
	for _, pt := range [][2]int{{0, 0}, {0, 7}, {389, 0}, {389, 7}} {
		if fullSquare.Image().RGBAAt(pt[0], pt[1]) != primary {
			t.Fatalf("直角轨道/填充的角%v应为进度色: got=%v want=%v", pt, fullSquare.Image().RGBAAt(pt[0], pt[1]), primary)
		}
		if full.Image().RGBAAt(pt[0], pt[1]) == primary {
			t.Fatalf("默认圆角的角%v不应被进度色填满: %v", pt, full.Image().RGBAAt(pt[0], pt[1]))
		}
	}

	half := newBar(50.0)
	defer half.Close()
	halfTrue := newBar(50.0, ProgressBarRounded(true))
	defer halfTrue.Close()
	if !bytes.Equal(half.Image().Pix, halfTrue.Image().Pix) {
		t.Fatal("半数 ProgressBarRounded(true) 应与默认逐像素一致")
	}
	halfSquare := newBar(50.0, ProgressBarRounded(false))
	defer halfSquare.Close()
	if bytes.Equal(half.Image().Pix, halfSquare.Image().Pix) {
		t.Fatal("半数 ProgressBarRounded(false) 应显示直角终点")
	}
	track := halfSquare.Image().RGBAAt(200, 4)
	if halfSquare.Image().RGBAAt(0, 0) != primary {
		t.Fatalf("半数直角填充左上角应为进度色: got=%v want=%v", halfSquare.Image().RGBAAt(0, 0), primary)
	}
	for _, pt := range [][2]int{{389, 0}, {389, 7}} {
		if halfSquare.Image().RGBAAt(pt[0], pt[1]) != track {
			t.Fatalf("半数直角轨道右端%v应为轨道色: got=%v want=%v", pt, halfSquare.Image().RGBAAt(pt[0], pt[1]), track)
		}
		if half.Image().RGBAAt(pt[0], pt[1]) == track {
			t.Fatalf("半数圆角轨道右端%v应保留圆角（非轨道色）: %v", pt, half.Image().RGBAAt(pt[0], pt[1]))
		}
	}
	if half.Image().RGBAAt(0, 0) == primary {
		t.Fatalf("半数圆角填充左上角应保留圆角（非进度色）: %v", half.Image().RGBAAt(0, 0))
	}
	squareText := newBar(100.0, ProgressBarRounded(false), ProgressBarText(true))
	defer squareText.Close()
	if _, ok := squareText.Find("100%"); !ok {
		t.Fatal("ProgressBarRounded(false) 时文字显示仍应正常")
	}
}
