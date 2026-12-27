package antmobile

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileSearchBarMaxLength(t *testing.T) {
	mk := func(initial string, extra ...SearchBarOption) (*ui.Tester, *ui.Signal[string], *int, *int) {
		t.Helper()
		q := ui.NewSignal(initial)
		changes, clears := new(int), new(int)
		opts := []SearchBarOption{SearchBarPlaceholder("搜"), SearchBarShowCancel(true),
			SearchBarOnChange(func() { (*changes)++ }), SearchBarOnClear(func() { (*clears)++ })}
		opts = append(opts, extra...)
		tt := ui.NewTester(func() {
			Apply(Light())
			SearchBar(q, opts...)
		}, 390, 80)
		tt.Frame()
		tt.Frame()
		return tt, q, changes, clears
	}
	typeCheck := func(tt *ui.Tester, q *ui.Signal[string], changes, clears *int, want string, wantChanges, wantClears int, step string) {
		t.Helper()
		if q.Get() != want || *changes != wantChanges || *clears != wantClears {
			t.Fatalf("%s: q=%q changes=%d clears=%d, want q=%q changes=%d clears=%d", step, q.Get(), *changes, *clears, want, wantChanges, wantClears)
		}
	}

	defTT, _, _, _ := mk("")
	defer defTT.Close()
	zeroTT, zeroVal, zeroChanges, zeroClears := mk("", SearchBarMaxLength(0))
	defer zeroTT.Close()
	negTT, negVal, _, _ := mk("", SearchBarMaxLength(-2))
	defer negTT.Close()
	maxTT, maxVal, maxChanges, maxClears := mk("", SearchBarMaxLength(3))
	defer maxTT.Close()
	// 构造期 maxLength 不改变静态画面：默认/0/3/负值 初始空输入整图相等。
	for name, img := range map[string][]byte{"zero": zeroTT.Image().Pix, "neg": negTT.Image().Pix, "max3": maxTT.Image().Pix} {
		if !bytes.Equal(defTT.Image().Pix, img) {
			t.Fatalf("SearchBarMaxLength 初始空输入整图应与未传一致（%s）", name)
		}
	}

	// maxLength=3：Type 超限截为3字符并触发一次 OnChange；继续输入不再改动/不回调。
	if err := maxTT.Focus("搜"); err != nil {
		t.Fatalf("聚焦有长度限制的 SearchBar 失败: %v", err)
	}
	maxTT.Frame()
	maxTT.Type("abcd")
	maxTT.Frame()
	typeCheck(maxTT, maxVal, maxChanges, maxClears, "abc", 1, 0, "max3 Type abcd")
	maxTT.Type("ef")
	maxTT.Frame()
	typeCheck(maxTT, maxVal, maxChanges, maxClears, "abc", 1, 0, "max3 Type ef (已达上限)")
	if _, ok := maxTT.Find(loc().Clear); !ok {
		t.Fatal("达到 maxLength 后非空 query 仍应显示清除按钮")
	}
	if err := maxTT.Click(loc().Clear); err != nil {
		t.Fatalf("未超限时清除按钮仍应可点: %v", err)
	}
	maxTT.Frame()
	typeCheck(maxTT, maxVal, maxChanges, maxClears, "", 2, 1, "max3 清除")
	maxTT.Type("de")
	maxTT.Frame()
	typeCheck(maxTT, maxVal, maxChanges, maxClears, "de", 3, 1, "max3 清除后 Type de")

	// Unicode 按字符计数：maxLength=3 时 4 字中文/ASCII 混合截为前3字符。
	uniTT, uniVal, uniChanges, _ := mk("", SearchBarMaxLength(3))
	defer uniTT.Close()
	if err := uniTT.Focus("搜"); err != nil {
		t.Fatalf("聚焦 Unicode 长度限制 SearchBar 失败: %v", err)
	}
	uniTT.Frame()
	uniTT.Type("搜a中文")
	uniTT.Frame()
	if uniVal.Get() != "搜a中" || len([]rune(uniVal.Get())) != 3 || *uniChanges != 1 {
		t.Fatalf("max3 Unicode Type 应截为3字符\"搜a中\": q=%q runes=%d changes=%d", uniVal.Get(), len([]rune(uniVal.Get())), *uniChanges)
	}

	// n=0 与负值同约：不限制输入长度。
	if err := zeroTT.Focus("搜"); err != nil {
		t.Fatalf("聚焦 maxLength=0 SearchBar 失败: %v", err)
	}
	zeroTT.Frame()
	zeroTT.Type("abcde")
	zeroTT.Frame()
	typeCheck(zeroTT, zeroVal, zeroChanges, zeroClears, "abcde", 1, 0, "max0 Type abcde 不限制")
	if err := negTT.Focus("搜"); err != nil {
		t.Fatalf("聚焦负 maxLength SearchBar 失败: %v", err)
	}
	negTT.Frame()
	negTT.Type("abcde")
	negTT.Frame()
	if negVal.Get() != "abcde" {
		t.Fatalf("负 maxLength 应不限制: q=%q", negVal.Get())
	}

	// 外部已有长值不被构建/键入截断；超上限与正好达上限时键入均不得改值/回调。
	preTT, preVal, preChanges, _ := mk("abcdef", SearchBarMaxLength(3))
	defer preTT.Close()
	if preVal.Get() != "abcdef" {
		t.Fatalf("外部预填值应保持不被 MaxLength 截断: q=%q", preVal.Get())
	}
	if err := preTT.Focus("搜"); err != nil {
		t.Fatalf("聚焦预填长值 SearchBar 失败: %v", err)
	}
	preTT.Frame()
	preTT.Type("x")
	preTT.Frame()
	if preVal.Get() != "abcdef" || *preChanges != 0 {
		t.Fatalf("超限外部值后键入不应改值/触发 OnChange: q=%q changes=%d", preVal.Get(), *preChanges)
	}
	atTT, atVal, atChanges, _ := mk("abc", SearchBarMaxLength(3))
	defer atTT.Close()
	if err := atTT.Focus("搜"); err != nil {
		t.Fatalf("聚焦已达上限 SearchBar 失败: %v", err)
	}
	atTT.Frame()
	atTT.Type("d")
	atTT.Frame()
	if atVal.Get() != "abc" || *atChanges != 0 {
		t.Fatalf("已达 maxLength 的预填值后键入不应改值/触发 OnChange: q=%q changes=%d", atVal.Get(), *atChanges)
	}
}
