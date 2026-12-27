package antmobile

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileProgressBarTextFormat(t *testing.T) {
	p := ui.NewSignal[float32](72.0)
	newBar := func(opts ...ProgressBarOption) *ui.Tester {
		tt := ui.NewTester(func() {
			Apply(Light())
			ProgressBar(p, opts...)
		}, 390, 60)
		tt.Frame()
		tt.Frame()
		return tt
	}
	plain := newBar()
	defer plain.Close()
	defaultText := newBar(ProgressBarText(true))
	defer defaultText.Close()
	if _, ok := plain.Find("72%"); ok {
		t.Fatal("未开启文本时不应显示72%")
	}
	if _, ok := defaultText.Find("72%"); !ok {
		t.Fatal("ProgressBarText(true) 应显示默认72%文本")
	}
	nilThenTrue := newBar(ProgressBarTextFormat(nil), ProgressBarText(true))
	defer nilThenTrue.Close()
	if !bytes.Equal(defaultText.Image().Pix, nilThenTrue.Image().Pix) {
		t.Fatal("ProgressBarTextFormat(nil) 后接 ProgressBarText(true) 应与默认文本逐像素一致（示例路径）")
	}
	nilOnly := newBar(ProgressBarTextFormat(nil))
	defer nilOnly.Close()
	if !bytes.Equal(plain.Image().Pix, nilOnly.Image().Pix) {
		t.Fatal("ProgressBarTextFormat(nil) 单独应等同不显示文本")
	}

	customText := func(percent float32) string { return fmt.Sprintf("%.0f 分", percent) }
	formatted := newBar(ProgressBarTextFormat(customText))
	defer formatted.Close()
	if _, ok := formatted.Find("72 分"); !ok {
		t.Fatal("ProgressBarTextFormat 应显示自定义文本72 分")
	}
	if _, ok := formatted.Find("72%"); ok {
		t.Fatal("自定义文本不应再显示默认72%")
	}
	trueThenFormat := newBar(ProgressBarText(true), ProgressBarTextFormat(customText))
	defer trueThenFormat.Close()
	if !bytes.Equal(formatted.Image().Pix, trueThenFormat.Image().Pix) {
		t.Fatal("ProgressBarText(true) 后接 ProgressBarTextFormat 应用自定义格式化结果")
	}
	formatThenTrue := newBar(ProgressBarTextFormat(customText), ProgressBarText(true))
	defer formatThenTrue.Close()
	if !bytes.Equal(defaultText.Image().Pix, formatThenTrue.Image().Pix) {
		t.Fatal("ProgressBarTextFormat 后接 ProgressBarText(true) 应恢复默认文本整图")
	}
	if _, ok := formatThenTrue.Find("72%"); !ok {
		t.Fatal("后传 ProgressBarText(true) 应恢复72%文本")
	}
	formatThenFalse := newBar(ProgressBarTextFormat(customText), ProgressBarText(false))
	defer formatThenFalse.Close()
	if !bytes.Equal(plain.Image().Pix, formatThenFalse.Image().Pix) {
		t.Fatal("ProgressBarTextFormat 后接 ProgressBarText(false) 应恢复无文本整图")
	}

	live := ui.NewSignal[float32](72.0)
	var got float32
	dynamic := ui.NewTester(func() {
		Apply(Light())
		ProgressBar(live, ProgressBarTextFormat(func(percent float32) string {
			got = percent
			return fmt.Sprintf("%.0f", percent)
		}))
	}, 390, 60)
	defer dynamic.Close()
	dynamic.Frame()
	dynamic.Frame()
	if _, ok := dynamic.Find("72"); !ok || got != 72 {
		t.Fatalf("自定义文本初值应为72: got=%v ok=%v", got, ok)
	}
	for _, step := range []struct {
		set  float32
		want string
		arg  float32
	}{
		{40, "40", 40},
		{150, "100", 100},
		{-25, "0", 0},
	} {
		live.Set(step.set)
		dynamic.Frame()
		dynamic.Frame()
		if _, ok := dynamic.Find(step.want); !ok {
			t.Fatalf("percent.Set(%v) 后自定义文本应为 %q: got=%v", step.set, step.want, got)
		}
		if got != step.arg {
			t.Fatalf("formatter 应收到钳制后显示值 %v（set=%v），got=%v", step.arg, step.set, got)
		}
	}
}
