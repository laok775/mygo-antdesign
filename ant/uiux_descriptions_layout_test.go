package ant_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// Descriptions 纵向布局（DescriptionsVertical）与冒号控制（DescriptionsColon）
// 的布局 / 几何 / 主题 / RTL / 重建回归。默认路径的整图 sha256 取自改动前
// HEAD（4630a113）的独立副本，显式传回旧配置与默认逐字节相同。
const (
	dlPad = 24

	dlLegacyDefaultLightHash  = "05b1c5956dd93602d2f9bf27164086c7f643a17d434b048f84ae4ba873df7f0f"
	dlLegacyDefaultDarkHash   = "4b1be7cbe5379bee9a85dfdb540804867b4441d23afa40c91b6ab5db72076936"
	dlLegacyExplicitLightHash = "d9780b276dace2826821b794894663569054b36e660731b904c773e301e0c307"
	dlLegacyExplicitDarkHash  = "681813626485519df60b4b13563015514263e7a1b5a7f3831a92d4e33146a725"
	dlLegacyBorderedLightHash = "a2a2229016a7f968b817f8e4e73e19aa1a1d608870a79117ccc1edfbc7c17d35"
	dlLegacyBorderedDarkHash  = "d11f0708806674638c1d8cd5df4dcc6f181a1a4fb70aaa257b5cedfbec8af446"
)

// dlShotDir 渲染 24px 外边距、16px 间距的描述列表页面，返回 tester 与帧缓冲副本。
func dlShotDir(t *testing.T, token *ant.AntToken, dir ui.Direction, width, height float32, build func()) (*ui.Tester, []byte) {
	t.Helper()
	tt := ui.NewTester(func() {
		ant.Apply(token)
		if dir == ui.RightToLeft {
			ui.Column().Style(s.Width(s.Fill), s.Padding(dlPad), s.Gap(16)).Direction(dir).Children(build)
			return
		}
		// LTR 不显式钉 Direction，运行期 SetDirection 才能镜像整个窗口。
		ui.Column().Style(s.Width(s.Fill), s.Padding(dlPad), s.Gap(16)).Children(build)
	}, width, height)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	return tt, append([]byte(nil), tt.Image().Pix...)
}

func dlShot(t *testing.T, token *ant.AntToken, width, height float32, build func()) (*ui.Tester, []byte) {
	t.Helper()
	return dlShotDir(t, token, ui.LeftToRight, width, height, build)
}

func dlHash(img []byte) string {
	sum := sha256.Sum256(img)
	return hex.EncodeToString(sum[:])
}

func dlRect(t *testing.T, tt *ui.Tester, text string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(text)
	if !ok {
		t.Fatalf("未找到节点 %q（texts=%v）", text, tt.Texts())
	}
	return r
}

func dlNear(a, b, tol float32) bool {
	d := a - b
	if d < 0 {
		d = -d
	}
	return d <= tol
}

func dlMustNear(t *testing.T, what string, got, want, tol float32) {
	t.Helper()
	if !dlNear(got, want, tol) {
		t.Errorf("%s=%v，期望≈%v（容差 %v）", what, got, want, tol)
	}
}

// dlInside 断言矩形完整落在窗口内容区（窗口边距 dlPad）内，没有横向溢出。
func dlInside(t *testing.T, r ui.Rect, width, height float32, what string) {
	t.Helper()
	if r.X < dlPad-0.5 || r.X+r.W > width-dlPad+0.5 || r.Y < -0.5 || r.Y+r.H > height+0.5 {
		t.Errorf("%s 溢出内容区 [%v,%v]×[0,%v]: %+v", what, dlPad, width-dlPad, height, r)
	}
}

func dlPx(tt *ui.Tester, x, y float32) [4]uint8 {
	c := tt.Image().RGBAAt(int(x), int(y))
	return [4]uint8{c.R, c.G, c.B, c.A}
}

func dlSameColor(p [4]uint8, c s.Color) bool {
	return p[0] == c.R && p[1] == c.G && p[2] == c.B && p[3] == c.A
}

func dlMustPixel(t *testing.T, tt *ui.Tester, x, y float32, c s.Color, what string) {
	t.Helper()
	if p := dlPx(tt, x, y); !dlSameColor(p, c) {
		t.Errorf("%s: 像素 (%v,%v)=%v，期望 {%d %d %d %d}", what, x, y, p, c.R, c.G, c.B, c.A)
	}
}

func dlNearColor(p [4]uint8, c s.Color, tol int) bool {
	diff := func(a, b uint8) int {
		d := int(a) - int(b)
		if d < 0 {
			d = -d
		}
		return d
	}
	return diff(p[0], c.R) <= tol && diff(p[1], c.G) <= tol && diff(p[2], c.B) <= tol
}

// dlOver 把可能带透明度的主题色（如 internal.SplitColor 的 rgba 混合色）合成
// 到不透明背景上，得到绘制后的实际像素色。
func dlOver(bg, c s.Color) s.Color {
	a := float32(c.A) / 255
	mix := func(b, f uint8) uint8 { return uint8(float32(b)*(1-a) + float32(f)*a + 0.5) }
	return s.RGB(mix(bg.R, c.R), mix(bg.G, c.G), mix(bg.B, c.B))
}

// dlBandHasColor 在 (x, y0..y1) 的竖向扫描带里找与 c 容差 tol 内的像素。
// 边框在分数坐标上会抗锯齿（如 240 混成 235），用扫描带避免依赖精确行号；
// 网格线背景与填充色（255 / 250）与 split 色（240）差 >8，不会被误认。
func dlBandHasColor(tt *ui.Tester, x, y0, y1 float32, c s.Color, tol int) bool {
	for y := int(y0); y <= int(y1); y++ {
		if dlNearColor(dlPx(tt, x, float32(y)), c, tol) {
			return true
		}
	}
	return false
}

// dlItems 返回 n（≤8）个彼此不重复的标签 / 值，用于 1/2/3 列几何检查。
func dlItems(n int) []ant.DescriptionItem {
	names := []string{"甲", "乙", "丙", "丁", "戊", "己", "庚", "辛"}
	nums := []string{"一", "二", "三", "四", "五", "六", "七", "八"}
	out := make([]ant.DescriptionItem, n)
	for i := range out {
		out[i] = ant.DescriptionItem{Label: "字段" + names[i], Value: "值" + nums[i] + "号"}
	}
	return out
}

// dlLegacyItems 与改动前基线探针的夹具完全一致（默认 hash 的输入）。
func dlLegacyItems() []ant.DescriptionItem {
	return []ant.DescriptionItem{
		{Label: "用户名", Value: "张三"},
		{Label: "手机号", Value: "13800000000"},
		{Label: "状态", Value: "已启用"},
		{Label: "部门", Value: "研发中心"},
		{Label: "备注", Value: "无"},
	}
}

// TestDescriptionsLegacyHashAndExplicitOptionsPixelIdentity 锁定默认旧路径：
// 不传新选项、显式传回旧配置（Columns/Title/Bordered）、以及显式 Colon(true)
// 在亮 / 暗主题下的整图 sha256 与改动前基线一致，且显式旧配置与默认逐字节相同。
func TestDescriptionsLegacyHashAndExplicitOptionsPixelIdentity(t *testing.T) {
	items := dlLegacyItems()
	items3 := items[:3]
	cases := []struct {
		name                string
		width, height       float32
		lightHash, darkHash string
		build               func(mode string) func()
	}{
		{
			"default-no-options", 560, 240, dlLegacyDefaultLightHash, dlLegacyDefaultDarkHash,
			func(mode string) func() {
				return func() {
					switch mode {
					case "default":
						ant.Descriptions(items)
					case "explicit":
						ant.Descriptions(items, ant.DescriptionsColumns(3))
					case "colon-true":
						ant.Descriptions(items, ant.DescriptionsColumns(3), ant.DescriptionsColon(true))
					}
				}
			},
		},
		{
			"explicit-old", 560, 360, dlLegacyExplicitLightHash, dlLegacyExplicitDarkHash,
			func(mode string) func() {
				return func() {
					opts := []ant.DescriptionsOption{ant.DescriptionsColumns(2), ant.DescriptionsTitle("账号信息")}
					if mode == "colon-true" {
						opts = append(opts, ant.DescriptionsColon(true))
					}
					ant.Descriptions(items, opts...)
				}
			},
		},
		{
			"bordered-old", 560, 300, dlLegacyBorderedLightHash, dlLegacyBorderedDarkHash,
			func(mode string) func() {
				return func() {
					opts := []ant.DescriptionsOption{ant.DescriptionsColumns(2), ant.DescriptionsTitle("账号信息"), ant.DescriptionsBordered()}
					if mode == "colon-true" {
						opts = append(opts, ant.DescriptionsColon(true))
					}
					ant.Descriptions(items3, opts...)
				}
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			for _, dark := range []bool{false, true} {
				token, want, themeName := ant.Light(), c.lightHash, "light"
				if dark {
					token, want, themeName = ant.Dark(), c.darkHash, "dark"
				}
				var ref []byte
				for _, mode := range []string{"default", "explicit", "colon-true"} {
					tt, img := dlShot(t, token, c.width, c.height, c.build(mode))
					if mode == "default" {
						ref = img
						if got := dlHash(img); got != want {
							t.Errorf("%s 默认整图 hash=%s，期望改动前基线 %s", themeName, got, want)
						}
					} else if !bytes.Equal(ref, img) {
						t.Errorf("%s mode %s 与默认整图不一致（显式旧配置必须逐字节不变）", themeName, mode)
					}
					if !tt.HasText("用户名") || !tt.HasText("张三") {
						t.Errorf("%s mode %s: 基础文案缺失", themeName, mode)
					}
					tt.Close()
				}
			}
		})
	}
}

// TestDescriptionsVerticalColumnsGeometry 覆盖纵向布局 1/2/3 列几何：每列 label
// 行在 content 行上方、列宽与列间距、行间距、总高、同排对齐、末行不足列数时
// 条目留在各自列上；Columns(0)/负数归一为 1 列。
func TestDescriptionsVerticalColumnsGeometry(t *testing.T) {
	const width, height float32 = 640, 420
	cases := []struct {
		name        string
		cols, count int
	}{
		{"one-column", 1, 4},
		{"two-columns-partial-row-one", 2, 5},
		{"three-columns-partial-row-two", 3, 5},
		{"three-columns-partial-row-one", 3, 7},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			items := dlItems(tc.count)
			var th *ui.Theme
			tt, _ := dlShot(t, ant.Light(), width, height, func() {
				th = ui.Current().Theme()
				ant.Descriptions(items, ant.DescriptionsColumns(tc.cols), ant.DescriptionsVertical())
			})
			defer tt.Close()
			gap := th.Space(4)
			colW := (width - 2*dlPad - float32(tc.cols-1)*gap) / float32(tc.cols)
			rows := (tc.count + tc.cols - 1) / tc.cols

			labels := make([]ui.Rect, tc.count)
			values := make([]ui.Rect, tc.count)
			for i, it := range items {
				labels[i] = dlRect(t, tt, it.Label)
				values[i] = dlRect(t, tt, it.Value)
				if tt.HasExactText(it.Label + ":") {
					t.Errorf("纵向布局不应显示冒号: %q", it.Label+":")
				}
			}
			labelH, valueH := labels[0].H, values[0].H

			for r := 0; r < rows; r++ {
				first := r * tc.cols
				rowLabelY := dlPad + float32(r)*(labelH+gap+valueH+gap)
				rowValueY := rowLabelY + labelH + gap
				for c := 0; c < tc.cols && first+c < tc.count; c++ {
					i := first + c
					wantX := dlPad + float32(c)*(colW+gap)
					dlMustNear(t, fmt.Sprintf("%s 标签 X", items[i].Label), labels[i].X, wantX, 1.5)
					dlMustNear(t, fmt.Sprintf("%s 值 X", items[i].Value), values[i].X, wantX, 1.5)
					dlMustNear(t, fmt.Sprintf("%s 标签列宽", items[i].Label), labels[i].W, colW, 1.5)
					dlMustNear(t, fmt.Sprintf("%s 值列宽", items[i].Value), values[i].W, colW, 1.5)
					dlMustNear(t, fmt.Sprintf("%s 标签行 Y", items[i].Label), labels[i].Y, rowLabelY, 1.0)
					dlMustNear(t, fmt.Sprintf("%s 内容行 Y", items[i].Value), values[i].Y, rowValueY, 1.0)
					dlMustNear(t, fmt.Sprintf("%s 标签→内容间距", items[i].Label), values[i].Y-(labels[i].Y+labels[i].H), gap, 1.0)
					dlInside(t, labels[i], width, height, "纵向标签")
					dlInside(t, values[i], width, height, "纵向值")
					if !(labels[i].Y+labels[i].H <= values[i].Y+0.5) {
						t.Errorf("%s 标签未在内容上方: label=%+v value=%+v", items[i].Label, labels[i], values[i])
					}
					if c > 0 {
						if !dlNear(labels[i].Y, labels[first].Y, 0.6) {
							t.Errorf("同一行标签 Y 未对齐: %v vs %v", labels[i].Y, labels[first].Y)
						}
						if !dlNear(values[i].Y, values[first].Y, 0.6) {
							t.Errorf("同一行内容 Y 未对齐: %v vs %v", values[i].Y, values[first].Y)
						}
					}
				}
			}
			// 行间：上一排内容底 → 下一排标签顶 = 主题间距。
			for r := 1; r < rows; r++ {
				prev := (r - 1) * tc.cols
				next := r * tc.cols
				dlMustNear(t, "内容行→下一行标签间距", labels[next].Y-(values[prev].Y+values[prev].H), gap, 1.0)
			}
			// 总高：最后一行值底边 = 顶 + rows*(labelH+gap+valueH+gap) - gap。
			last := values[tc.count-1]
			wantBottom := dlPad + float32(rows)*(labelH+gap+valueH+gap) - gap
			dlMustNear(t, "纵向布局总高（最后值底边）", last.Y+last.H, wantBottom, 1.0)
			if last.Y+last.H > height-dlPad+0.5 {
				t.Errorf("纵向布局高度超出内容区: bottom=%v", last.Y+last.H)
			}
			// 末行不足列数：最后一项应落在第 count%cols 列，且不挤到前面的列。
			if rem := tc.count % tc.cols; rem != 0 {
				wantX := dlPad + float32(rem-1)*(colW+gap)
				dlMustNear(t, "末行最后一项列位", labels[tc.count-1].X, wantX, 1.5)
				if rem < tc.cols {
					// 末行尚未占用的列里不应出现任何文本：最后一个值是唯一的末行项。
					if tt.HasText(items[tc.count-1].Value) && last.X+last.W > width-dlPad-1 {
						t.Errorf("末行最后一项越过内容区: %+v", last)
					}
				}
			}
			if tt.FrameRequested() {
				t.Error("静态 Descriptions 不应持续请求帧")
			}
		})
	}

	t.Run("columnsZeroNormalizesToOne", func(t *testing.T) {
		items := dlItems(4)
		for _, bordered := range []bool{false, true} {
			name := "unbordered"
			if bordered {
				name = "bordered"
			}
			t.Run(name, func(t *testing.T) {
				build := func(cols int) func() {
					return func() {
						opts := []ant.DescriptionsOption{ant.DescriptionsColumns(cols), ant.DescriptionsVertical()}
						if bordered {
							opts = append(opts, ant.DescriptionsBordered())
						}
						ant.Descriptions(items, opts...)
					}
				}
				refTT, refImg := dlShot(t, ant.Light(), 480, 420, build(1))
				defer refTT.Close()
				for _, cols := range []int{0, -3} {
					tt, img := dlShot(t, ant.Light(), 480, 420, build(cols))
					if !bytes.Equal(refImg, img) {
						t.Errorf("Columns(%d) 与 Columns(1) 整图不一致（应归一为 1 列）", cols)
					}
					if !tt.HasExactText(items[0].Label) {
						t.Errorf("Columns(%d) 标签未渲染", cols)
					}
					tt.Close()
				}
			})
		}
	})
}

// TestDescriptionsVerticalBorderedGridGeometry 覆盖 bordered + vertical：保持外框、
// 网格线、标签/内容底色、圆角与列布局；无冒号；末行不足列数时空列不画标签底色
// 或横线；列宽 / 单元格尺寸与主题度量一致。
func TestDescriptionsVerticalBorderedGridGeometry(t *testing.T) {
	t.Run("gridLinesBackgroundsAndPartialRow", func(t *testing.T) {
		items := []ant.DescriptionItem{
			{Label: "用户名", Value: "张三"},
			{Label: "手机号", Value: "13800000000"},
			{Label: "状态", Value: "已启用"},
		}
		var th *ui.Theme
		tt, _ := dlShot(t, ant.Light(), 560, 300, func() {
			th = ui.Current().Theme()
			ant.Descriptions(items, ant.DescriptionsColumns(2), ant.DescriptionsVertical(), ant.DescriptionsBordered())
		})
		defer tt.Close()
		alter := internal.FillAlter(th)
		splitRaw := internal.SplitColor(th)
		split, splitAlter := dlOver(th.Surface, splitRaw), dlOver(alter, splitRaw)
		surface := th.Surface
		labels := []ui.Rect{dlRect(t, tt, "用户名"), dlRect(t, tt, "手机号"), dlRect(t, tt, "状态")}
		values := []ui.Rect{dlRect(t, tt, "张三"), dlRect(t, tt, "13800000000"), dlRect(t, tt, "已启用")}
		for _, it := range items {
			if tt.HasExactText(it.Label + ":") {
				t.Errorf("bordered vertical 不应显示冒号: %q", it.Label+":")
			}
		}
		cellLeft := float32(dlPad + 1)
		cellW := float32(560-2*dlPad-2) / 2
		padX, padY := th.Space(6), th.Space(4)
		for i := range items {
			col := i % 2
			wantX := cellLeft + float32(col)*cellW + padX
			dlMustNear(t, fmt.Sprintf("%s 标签 X", items[i].Label), labels[i].X, wantX, 1.5)
			dlMustNear(t, fmt.Sprintf("%s 值 X", items[i].Value), values[i].X, wantX, 1.5)
			dlMustNear(t, fmt.Sprintf("%s 标签内容宽", items[i].Label), labels[i].W, cellW-1-2*padX, 1.5)
			dlMustNear(t, fmt.Sprintf("%s 值内容宽", items[i].Value), values[i].W, cellW-1-2*padX, 1.5)
			dlInside(t, labels[i], 560, 300, "bordered vertical 标签")
			dlInside(t, values[i], 560, 300, "bordered vertical 值")
		}
		lineH := labels[0].H
		cellH := padY + lineH + padY + 1 // 单元格高 = 上下内边距 + 一行文字 + 1px 底边线
		dlMustNear(t, "首行标签 Y", labels[0].Y, dlPad+1+padY, 1.0)
		dlMustNear(t, "首行值 Y", values[0].Y, labels[0].Y+lineH+padY+1+padY, 1.5)
		dlMustNear(t, "第二行标签 Y", labels[2].Y, labels[0].Y+2*cellH, 1.5)
		dlMustNear(t, "第二行值 Y", values[2].Y, values[0].Y+2*cellH, 1.5)
		dlMustNear(t, "同列标签/值 X", values[2].X, labels[2].X, 1.0)

		// 外框：左右竖线、顶线、底线。
		dlMustPixel(t, tt, dlPad, labels[0].Y+4, split, "外框左竖线")
		dlMustPixel(t, tt, 560-dlPad-1, labels[0].Y+4, split, "外框右竖线")
		dlMustPixel(t, tt, 280, dlPad, split, "外框顶线")
		last := values[2]
		if !dlBandHasColor(tt, 280, last.Y+last.H, last.Y+last.H+40, split, 8) {
			t.Error("外框底线缺失")
		}
		// 列间竖线（左列单元格右边线）在标签行与内容行都存在。
		innerX := cellLeft + cellW - 1
		dlMustPixel(t, tt, innerX, labels[0].Y+4, splitAlter, "列间竖线（标签行）")
		dlMustPixel(t, tt, innerX, values[0].Y+4, split, "列间竖线（内容行）")
		// 标签/内容之间的横线，以及内容行与下一排标签之间的横线。
		if !dlBandHasColor(tt, cellLeft+cellW/2, labels[0].Y+lineH, values[0].Y, split, 8) {
			t.Error("标签/内容横向网格线缺失")
		}
		if !dlBandHasColor(tt, cellLeft+cellW/2, values[0].Y+values[0].H, labels[2].Y, split, 8) {
			t.Error("内容行/下一排标签横向网格线缺失")
		}
		// 标签底色 FillAlter、内容底色 Surface（取文字上方 / 下方内边距处，避开字形）。
		bgX := labels[0].X + 100
		dlMustPixel(t, tt, bgX, labels[0].Y-8, alter, "首列标签底色")
		dlMustPixel(t, tt, bgX+cellW, labels[1].Y-8, alter, "第二列标签底色")
		dlMustPixel(t, tt, bgX, values[0].Y+values[0].H+8, surface, "内容格底色")
		dlMustPixel(t, tt, bgX+cellW, values[1].Y+values[1].H+8, surface, "第二列内容格底色")
		// 圆角：左上角（网格外框外）应露出页面背景，不是边框色。
		pageBg := dlPx(tt, 2, 2)
		corner := dlPx(tt, dlPad, dlPad)
		if corner != pageBg {
			t.Errorf("左上圆角未裁切: corner=%v，页面背景=%v", corner, pageBg)
		}
		if dlNearColor(corner, split, 8) {
			t.Error("左上圆角仍画成边框色")
		}
		// 末行只有第一列有单元格：空列不画标签底色，也没有标签/内容横线，但背景沿用 Surface。
		emptyX := cellLeft + cellW + 100
		if dlSameColor(dlPx(tt, emptyX, labels[2].Y-8), alter) {
			t.Error("末行空列被画成标签底色")
		}
		dlMustPixel(t, tt, emptyX, labels[2].Y-8, surface, "末行空列背景")
		if dlBandHasColor(tt, emptyX, labels[2].Y+lineH, values[2].Y, split, 8) {
			t.Error("末行空列不应画横向网格线")
		}
		if !dlBandHasColor(tt, cellLeft+cellW/2, labels[2].Y+lineH, values[2].Y, split, 8) {
			t.Error("末行有内容的列缺少标签/内容横线")
		}
	})

	t.Run("titleBelowBorderAndThreeColumns", func(t *testing.T) {
		items := dlItems(4)
		var th *ui.Theme
		tt, _ := dlShot(t, ant.Light(), 560, 360, func() {
			th = ui.Current().Theme()
			ant.Descriptions(items, ant.DescriptionsColumns(3), ant.DescriptionsTitle("账号信息"), ant.DescriptionsVertical(), ant.DescriptionsBordered())
		})
		defer tt.Close()
		title := dlRect(t, tt, "账号信息")
		labels := make([]ui.Rect, len(items))
		values := make([]ui.Rect, len(items))
		for i, it := range items {
			labels[i] = dlRect(t, tt, it.Label)
			values[i] = dlRect(t, tt, it.Value)
		}
		split := dlOver(th.Surface, internal.SplitColor(th))
		cellLeft := float32(dlPad + 1)
		cellW := float32(560-2*dlPad-2) / 3
		padX, padY := th.Space(6), th.Space(4)
		gridTop := title.Y + title.H + th.Space(5.5)
		dlMustNear(t, "bordered 首标签在标题下方（titleMarginBottom + 外框 + 内边距）", labels[0].Y, gridTop+1+padY, 1.5)
		lineH := labels[0].H
		cellH := padY + lineH + padY + 1
		for i := 0; i < 3; i++ {
			wantX := cellLeft + float32(i)*cellW + padX
			dlMustNear(t, fmt.Sprintf("3列 bordered 标签 X[%d]", i), labels[i].X, wantX, 1.5)
			dlMustNear(t, fmt.Sprintf("3列 bordered 值 X[%d]", i), values[i].X, wantX, 1.5)
			dlMustNear(t, fmt.Sprintf("3列 bordered 标签宽[%d]", i), labels[i].W, cellW-1-2*padX, 1.5)
		}
		// 第 4 项换到下一排第一列（末行只有一项），不是挤在第 3 列。
		dlMustNear(t, "末行单项标签 X", labels[3].X, cellLeft+padX, 1.5)
		dlMustNear(t, "末行单项标签 Y", labels[3].Y, labels[0].Y+2*cellH, 1.5)
		dlMustNear(t, "末行单项值 Y", values[3].Y, values[0].Y+2*cellH, 1.5)
		dlMustPixel(t, tt, dlPad, labels[0].Y+4, split, "带标题 bordered vertical 左边线")
		for _, it := range items {
			if tt.HasExactText(it.Label + ":") {
				t.Errorf("bordered vertical + title 不应显示冒号: %q", it.Label+":")
			}
		}
	})
}

// TestDescriptionsVerticalLongTextWrapsAndAlignsRow 覆盖纵向布局长标签 / 长值在
// 320 窄窗换行：列宽相等、同排 label 行高共享（长标签换行后右列内容仍与左列
// 内容同行）、行高由最高内容决定、不横向溢出、不与下一行重叠。
func TestDescriptionsVerticalLongTextWrapsAndAlignsRow(t *testing.T) {
	const width, height float32 = 320, 480
	longLabel := "很长很长的标签文字需要换行显示"
	longValue := "很长很长的描述值需要换行显示并且不能横向溢出窗口"
	items := []ant.DescriptionItem{
		{Label: longLabel, Value: longValue},
		{Label: "短标签", Value: "短值"},
		{Label: "下一行", Value: "下一行值"},
	}
	var th *ui.Theme
	tt, _ := dlShot(t, ant.Light(), width, height, func() {
		th = ui.Current().Theme()
		ant.Descriptions(items, ant.DescriptionsColumns(2), ant.DescriptionsVertical())
	})
	defer tt.Close()
	gap := th.Space(4)
	colW := (width - 2*dlPad - gap) / 2
	ll, lv := dlRect(t, tt, longLabel), dlRect(t, tt, longValue)
	sl, sv := dlRect(t, tt, "短标签"), dlRect(t, tt, "短值")
	nl, nv := dlRect(t, tt, "下一行"), dlRect(t, tt, "下一行值")
	lineH := sl.H
	if ll.H < 1.8*lineH {
		t.Errorf("长标签未换行: H=%v（行高≈%v）", ll.H, lineH)
	}
	if lv.H < 2.5*lineH {
		t.Errorf("长值未换行: H=%v（行高≈%v）", lv.H, lineH)
	}
	// 同排 label 行 / content 行对齐：长标签换行抬高 label 行，右列内容仍与左列同行。
	dlMustNear(t, "同排标签 Y", sl.Y, ll.Y, 0.6)
	dlMustNear(t, "同排内容 Y", sv.Y, lv.Y, 0.6)
	dlMustNear(t, "长标签→长值间距", lv.Y-(ll.Y+ll.H), gap, 1.0)
	// 右列标签只有一行，但同排标签行由最高的长标签决定，所以它的内容要等
	// 长标签行高结束后再隔一个 gap。
	dlMustNear(t, "短标签→短值间距（同排最高标签行）", sv.Y-(sl.Y+ll.H), gap, 1.0)
	dlMustNear(t, "长标签列宽", ll.W, colW, 1.5)
	dlMustNear(t, "短标签列宽", sl.W, colW, 1.5)
	dlMustNear(t, "右列标签 X", sl.X, dlPad+colW+gap, 1.5)
	if ll.X+ll.W > sl.X+0.5 {
		t.Errorf("左右列重叠: 左=%+v 右=%+v", ll, sl)
	}
	for _, r := range []ui.Rect{ll, lv, sl, sv, nl, nv} {
		dlInside(t, r, width, height, "窄窗长文")
	}
	// 行高由最高内容决定：下一行标签在最高内容底 + gap。
	maxBottom := lv.Y + lv.H
	if sv.Y+sv.H > maxBottom {
		maxBottom = sv.Y + sv.H
	}
	dlMustNear(t, "最高内容底→下一行标签间距", nl.Y-maxBottom, gap, 1.0)
	dlMustNear(t, "下一行标签回到第一列", nl.X, ll.X, 1.0)
	dlMustNear(t, "下一行值 Y", nv.Y, nl.Y+lineH+gap, 1.0)
	if nl.Y < lv.Y+lv.H+gap-1 {
		t.Errorf("下一行与上一行长内容重叠: 长值底=%v 下一行标签顶=%v", lv.Y+lv.H, nl.Y)
	}
}

// TestDescriptionsVerticalPartialRowsAndEmptyFields 覆盖纵向布局空 Label / 空值 /
// 全空条目与不整除末行：空标签行仍占位、内容行仍对齐；bordered 下空标签仍有
// 标签底色与网格线、空值仍有内容格底色；末行空列不画单元格。
func TestDescriptionsVerticalPartialRowsAndEmptyFields(t *testing.T) {
	t.Run("unbordered", func(t *testing.T) {
		items := []ant.DescriptionItem{
			{Label: "", Value: "空标签值"},
			{Label: "空值", Value: ""},
			{Label: "", Value: ""},
			{Label: "正常", Value: "正常值"},
		}
		var th *ui.Theme
		tt, _ := dlShot(t, ant.Light(), 560, 420, func() {
			th = ui.Current().Theme()
			ant.Descriptions(items, ant.DescriptionsColumns(3), ant.DescriptionsVertical())
		})
		defer tt.Close()
		gap := th.Space(4)
		colW := (560 - 2*dlPad - 2*gap) / 3
		v0 := dlRect(t, tt, "空标签值") // 第 0 项：空标签，内容在第 1 行第 1 列
		l1 := dlRect(t, tt, "空值")   // 第 1 项：空值，标签在第 1 行第 2 列
		l3 := dlRect(t, tt, "正常")   // 第 3 项：末行第 1 列
		v3 := dlRect(t, tt, "正常值")
		lineH := l1.H
		dlMustNear(t, "空标签内容仍在 label 行下方", v0.Y, dlPad+lineH+gap, 1.0)
		dlMustNear(t, "空标签内容 X", v0.X, dlPad, 1.5)
		dlMustNear(t, "第二列标签 X", l1.X, dlPad+colW+gap, 1.5)
		dlMustNear(t, "末行标签 Y（空内容行仍占行高）", l3.Y, v0.Y+lineH+gap, 1.0)
		dlMustNear(t, "末行值 Y", v3.Y, l3.Y+lineH+gap, 1.0)
		dlMustNear(t, "末行标签回到第一列", l3.X, dlPad, 1.5)
		dlInside(t, v0, 560, 420, "空标签值")
		dlInside(t, l1, 560, 420, "空值标签")
		dlInside(t, l3, 560, 420, "末行标签")
		dlInside(t, v3, 560, 420, "末行值")
		if tt.HasExactText(":") || tt.HasText(":") {
			t.Error("纵向空字段不应出现冒号")
		}
	})

	t.Run("bordered", func(t *testing.T) {
		items := []ant.DescriptionItem{
			{Label: "", Value: "空标签值"},
			{Label: "空值", Value: ""},
			{Label: "正常", Value: "正常值"},
		}
		var th *ui.Theme
		tt, _ := dlShot(t, ant.Light(), 560, 360, func() {
			th = ui.Current().Theme()
			ant.Descriptions(items, ant.DescriptionsColumns(2), ant.DescriptionsVertical(), ant.DescriptionsBordered())
		})
		defer tt.Close()
		alter := internal.FillAlter(th)
		splitRaw := internal.SplitColor(th)
		split, splitAlter := dlOver(th.Surface, splitRaw), dlOver(alter, splitRaw)
		surface := th.Surface
		v0 := dlRect(t, tt, "空标签值")
		l1 := dlRect(t, tt, "空值")
		l2, v2 := dlRect(t, tt, "正常"), dlRect(t, tt, "正常值")
		padX, padY := th.Space(6), th.Space(4)
		lineH := l1.H
		cellH := padY + lineH + padY + 1
		cellLeft := float32(dlPad + 1)
		dlMustNear(t, "空标签内容 Y", v0.Y, dlPad+1+cellH+padY, 1.5)
		dlMustNear(t, "空标签内容 X", v0.X, cellLeft+padX, 1.5)
		dlMustNear(t, "空值标签 Y", l1.Y, dlPad+1+padY, 1.0)
		dlMustNear(t, "第二排标签 Y", l2.Y, l1.Y+2*cellH, 1.5)
		dlMustNear(t, "第二排值 Y", v2.Y, v0.Y+2*cellH, 1.5)
		dlMustNear(t, "末行单项标签 X", l2.X, cellLeft+padX, 1.0)
		// 空标签仍保留标签格底色与列间竖线。
		dlMustPixel(t, tt, 200, dlPad+1+8, alter, "空标签格底色")
		dlMustPixel(t, tt, cellLeft+255-1, dlPad+1+8, splitAlter, "空标签行竖线")
		dlMustPixel(t, tt, cellLeft+255-1, dlPad+1+cellH+8, split, "空值内容行竖线")
		if !dlBandHasColor(tt, cellLeft+255/2, l1.Y+lineH, v0.Y, split, 8) {
			t.Error("空标签行下边线缺失")
		}
		// 空值列的内容格仍有 Surface 底色；末行空列（第 2 列）保持 Surface，不画标签底色。
		dlMustPixel(t, tt, 400, dlPad+1+cellH+padY-8, surface, "空值内容格底色")
		if !dlNearColor(dlPx(tt, 400, l2.Y-8), surface, 3) {
			t.Errorf("末行空列背景应为 Surface，实际 %v", dlPx(tt, 400, l2.Y-8))
		}
		if dlSameColor(dlPx(tt, 400, l2.Y-8), alter) {
			t.Error("末行空列被画成标签底色")
		}
		if !dlBandHasColor(tt, cellLeft+255/2, l2.Y+lineH, v2.Y, split, 8) {
			t.Error("末行有内容列缺少横线")
		}
		if dlBandHasColor(tt, 400, l2.Y+lineH, v2.Y, split, 8) {
			t.Error("末行空列不应画横线")
		}
		for _, it := range items {
			if tt.HasExactText(it.Label + ":") {
				t.Errorf("bordered vertical 空字段不应显示冒号: %q", it.Label+":")
			}
		}
	})
}

// TestDescriptionsColonFalseHorizontalGeometry 覆盖非边框水平布局 Colon(false)：
// 标签原文自然占宽（少掉冒号宽度，所有标签一致）、与值间距不变、值起点左移
// 冒号宽而右缘不变；行高 / 行 Y 不变；空标签自然占宽；Colon(true) 与默认一致。
func TestDescriptionsColonFalseHorizontalGeometry(t *testing.T) {
	items := []ant.DescriptionItem{
		{Label: "用户名", Value: "张三"},
		{Label: "手机号", Value: "13800000000"},
		{Label: "状态", Value: "已启用"},
	}
	var th *ui.Theme
	ttBase, imgBase := dlShot(t, ant.Light(), 560, 300, func() {
		th = ui.Current().Theme()
		ant.Descriptions(items, ant.DescriptionsColumns(2))
	})
	ttTrue, imgTrue := dlShot(t, ant.Light(), 560, 300, func() {
		ant.Descriptions(items, ant.DescriptionsColumns(2), ant.DescriptionsColon(true))
	})
	ttFalse, imgFalse := dlShot(t, ant.Light(), 560, 300, func() {
		ant.Descriptions(items, ant.DescriptionsColumns(2), ant.DescriptionsColon(false))
	})
	defer ttBase.Close()
	defer ttTrue.Close()
	defer ttFalse.Close()
	if !bytes.Equal(imgBase, imgTrue) {
		t.Error("显式 Colon(true) 与非边框水平默认整图不一致")
	}
	if bytes.Equal(imgBase, imgFalse) {
		t.Error("Colon(false) 未改变非边框水平布局")
	}
	if !ttBase.HasExactText("用户名:") || !ttBase.HasExactText("手机号:") || !ttBase.HasExactText("状态:") {
		t.Error("默认水平布局标签应带冒号")
	}
	gap := th.Space(2)
	colonWidths := []float32{}
	for i, it := range items {
		lc := dlRect(t, ttBase, it.Label+":")
		ln := dlRect(t, ttFalse, it.Label)
		vc := dlRect(t, ttBase, it.Value)
		vn := dlRect(t, ttFalse, it.Value)
		if ttFalse.HasExactText(it.Label + ":") {
			t.Errorf("Colon(false) 仍显示带冒号标签 %q", it.Label+":")
		}
		if !ttFalse.HasExactText(it.Label) {
			t.Errorf("Colon(false) 标签 %q 未渲染", it.Label)
		}
		dlMustNear(t, fmt.Sprintf("%s 标签 X 不变", it.Label), ln.X, lc.X, 0.6)
		dlMustNear(t, fmt.Sprintf("%s 标签 Y 不变", it.Label), ln.Y, lc.Y, 0.6)
		dlMustNear(t, fmt.Sprintf("%s 标签行高不变", it.Label), ln.H, lc.H, 0.6)
		colonW := lc.W - ln.W
		if colonW < 2 || colonW > 8 {
			t.Errorf("%s 冒号宽度异常: 带冒号宽=%v 无冒号宽=%v", it.Label, lc.W, ln.W)
		}
		colonWidths = append(colonWidths, colonW)
		dlMustNear(t, fmt.Sprintf("%s 带冒号标签与值间距", it.Label), vc.X-(lc.X+lc.W), gap, 1.0)
		dlMustNear(t, fmt.Sprintf("%s 去冒号标签与值间距", it.Label), vn.X-(ln.X+ln.W), gap, 1.0)
		dlMustNear(t, fmt.Sprintf("%s 值起点左移=冒号宽", it.Label), vc.X-vn.X, colonW, 0.8)
		dlMustNear(t, fmt.Sprintf("%s 值右缘不变", it.Label), vn.X+vn.W, vc.X+vc.W, 0.8)
		dlMustNear(t, fmt.Sprintf("%s 值 Y 不变", it.Label), vn.Y, vc.Y, 0.6)
		dlMustNear(t, fmt.Sprintf("%s 值行高不变", it.Label), vn.H, vc.H, 0.6)
		if i > 0 {
			dlMustNear(t, "不同标签的冒号宽度一致", colonW, colonWidths[0], 0.5)
		}
		dlInside(t, ln, 560, 300, "无冒号标签")
		dlInside(t, vn, 560, 300, "无冒号值")
	}
	// 行距 / 第二行 Y 不变。
	row0c, row1c := dlRect(t, ttBase, items[0].Label+":"), dlRect(t, ttBase, items[2].Label+":")
	row0n, row1n := dlRect(t, ttFalse, items[0].Label), dlRect(t, ttFalse, items[2].Label)
	dlMustNear(t, "行间距不变", row1c.Y-row0c.Y, row0c.H+th.Space(4), 1.0)
	dlMustNear(t, "第一行 Y 不变", row0n.Y, row0c.Y, 0.6)
	dlMustNear(t, "第二行 Y 不变", row1n.Y, row1c.Y, 0.6)

	t.Run("empty-label-natural-width", func(t *testing.T) {
		item := []ant.DescriptionItem{{Label: "", Value: "只有值"}}
		ttC, _ := dlShot(t, ant.Light(), 560, 160, func() {
			ant.Descriptions(item, ant.DescriptionsColumns(1), ant.DescriptionsColon(true))
		})
		ttF, _ := dlShot(t, ant.Light(), 560, 160, func() {
			ant.Descriptions(item, ant.DescriptionsColumns(1), ant.DescriptionsColon(false))
		})
		defer ttC.Close()
		defer ttF.Close()
		vc := dlRect(t, ttC, "只有值")
		vf := dlRect(t, ttF, "只有值")
		if ttF.HasExactText(":") || ttF.HasText(":") {
			t.Error("空标签 + Colon(false) 不应显示冒号")
		}
		if !ttF.HasExactText("只有值") {
			t.Error("空标签 + Colon(false) 值未渲染")
		}
		dlMustNear(t, "空标签无冒号时值 X（仅剩 8px 间距）", vf.X, dlPad+th.Space(2), 1.0)
		dlMustNear(t, "空标签时值右缘不变", vf.X+vf.W, vc.X+vc.W, 0.8)
		dlMustNear(t, "空标签时值 Y 不变", vf.Y, vc.Y, 0.6)
		if vf.X >= vc.X {
			t.Errorf("去掉空标签的冒号后值应左移: 带冒号 X=%v 无冒号 X=%v", vc.X, vf.X)
		}
	})
}

// TestDescriptionsColonIgnoredForBorderedAndVertical 覆盖 Colon(false/true) 对
// bordered 水平、非边框 vertical、bordered vertical 均无影响（始终无冒号、整图
// 逐字节相同），并且默认 horizontal 仍显示冒号。
func TestDescriptionsColonIgnoredForBorderedAndVertical(t *testing.T) {
	items := []ant.DescriptionItem{
		{Label: "用户名", Value: "张三"},
		{Label: "手机号", Value: "13800000000"},
		{Label: "状态", Value: "已启用"},
	}
	cases := []struct {
		name  string
		build func(colon *bool) func()
	}{
		{
			"bordered-horizontal",
			func(colon *bool) func() {
				return func() {
					opts := []ant.DescriptionsOption{ant.DescriptionsColumns(2), ant.DescriptionsTitle("账号信息"), ant.DescriptionsBordered()}
					if colon != nil {
						opts = append(opts, ant.DescriptionsColon(*colon))
					}
					ant.Descriptions(items, opts...)
				}
			},
		},
		{
			"vertical-unbordered",
			func(colon *bool) func() {
				return func() {
					opts := []ant.DescriptionsOption{ant.DescriptionsColumns(2), ant.DescriptionsTitle("账号信息"), ant.DescriptionsVertical()}
					if colon != nil {
						opts = append(opts, ant.DescriptionsColon(*colon))
					}
					ant.Descriptions(items, opts...)
				}
			},
		},
		{
			"vertical-bordered",
			func(colon *bool) func() {
				return func() {
					opts := []ant.DescriptionsOption{ant.DescriptionsColumns(2), ant.DescriptionsTitle("账号信息"), ant.DescriptionsVertical(), ant.DescriptionsBordered()}
					if colon != nil {
						opts = append(opts, ant.DescriptionsColon(*colon))
					}
					ant.Descriptions(items, opts...)
				}
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ttDef, imgDef := dlShot(t, ant.Light(), 560, 320, c.build(nil))
			defer ttDef.Close()
			if !ttDef.HasExactText(items[0].Label) || ttDef.HasExactText(items[0].Label+":") || ttDef.HasText(items[0].Label+":") {
				t.Errorf("%s 默认应无冒号且标签存在", c.name)
			}
			for _, colon := range []bool{false, true} {
				tt, img := dlShot(t, ant.Light(), 560, 320, c.build(&colon))
				if !bytes.Equal(imgDef, img) {
					t.Errorf("%s Colon(%v) 与默认整图不同（bordered/vertical 下 colon 应无效）", c.name, colon)
				}
				for _, it := range items {
					if tt.HasExactText(it.Label+":") || tt.HasText(it.Label+":") {
						t.Errorf("%s Colon(%v) 出现冒号 %q", c.name, colon, it.Label+":")
					}
					if !tt.HasExactText(it.Label) || !tt.HasExactText(it.Value) {
						t.Errorf("%s Colon(%v) 缺少文案 %q/%q", c.name, colon, it.Label, it.Value)
					}
				}
				tt.Close()
			}
		})
	}
}

// TestDescriptionsTitleAndOptionCombination 覆盖 vertical 与 Title / Columns(2,3) /
// Bordered / Colon(false) 组合：标题位置与水平布局一致，vertical 标签位于标题
// 下方（非边框为 titleMarginBottom，边框额外加外框与内边距），并检查带标题和
// 边框时 Colon(false/true) 无差异。
func TestDescriptionsVerticalTitleAndOptionCombination(t *testing.T) {
	items := dlLegacyItems()
	ttH, _ := dlShot(t, ant.Light(), 560, 360, func() {
		ant.Descriptions(items, ant.DescriptionsColumns(2), ant.DescriptionsTitle("账号信息"))
	})
	titleH := dlRect(t, ttH, "账号信息")
	ttH.Close()

	var th *ui.Theme
	ttV, _ := dlShot(t, ant.Light(), 560, 360, func() {
		th = ui.Current().Theme()
		ant.Descriptions(items, ant.DescriptionsColumns(2), ant.DescriptionsTitle("账号信息"), ant.DescriptionsVertical())
	})
	defer ttV.Close()
	titleV := dlRect(t, ttV, "账号信息")
	lab0 := dlRect(t, ttV, "用户名")
	val0 := dlRect(t, ttV, "张三")
	lab1 := dlRect(t, ttV, "手机号")
	dlMustNear(t, "vertical 标题 X 与水平一致", titleV.X, titleH.X, 0.6)
	dlMustNear(t, "vertical 标题 Y 与水平一致", titleV.Y, titleH.Y, 0.6)
	dlMustNear(t, "vertical 标题宽与水平一致", titleV.W, titleH.W, 0.6)
	dlMustNear(t, "vertical 首标签在标题下（titleMarginBottom）", lab0.Y, titleV.Y+titleV.H+th.Space(5.5), 1.0)
	dlMustNear(t, "vertical 首标签 X", lab0.X, dlPad, 1.5)
	dlMustNear(t, "vertical 第二列标签 X", lab1.X, dlPad+248+16, 1.5)
	dlMustNear(t, "vertical 标签→值间距", val0.Y-(lab0.Y+lab0.H), th.Space(4), 1.0)
	if ttV.HasExactText("用户名:") || ttV.HasText("用户名:") {
		t.Error("vertical + title 不应显示冒号")
	}

	// bordered + vertical + title + Colon(false/true)：标题位置不变、无冒号、整图一致。
	ttB, imgB := dlShot(t, ant.Light(), 560, 360, func() {
		ant.Descriptions(items[:3], ant.DescriptionsColumns(2), ant.DescriptionsTitle("账号信息"),
			ant.DescriptionsVertical(), ant.DescriptionsBordered(), ant.DescriptionsColon(false))
	})
	defer ttB.Close()
	titleB := dlRect(t, ttB, "账号信息")
	labB := dlRect(t, ttB, "用户名")
	dlMustNear(t, "bordered vertical 标题 X", titleB.X, titleH.X, 0.6)
	dlMustNear(t, "bordered vertical 标题 Y", titleB.Y, titleH.Y, 0.6)
	dlMustNear(t, "bordered vertical 首标签 Y", labB.Y, titleB.Y+titleB.H+th.Space(5.5)+1+th.Space(4), 1.5)
	dlMustPixel(t, ttB, dlPad, labB.Y+4, dlOver(th.Surface, internal.SplitColor(th)), "bordered vertical 标题下左边线")
	ttBTrue, imgBTrue := dlShot(t, ant.Light(), 560, 360, func() {
		ant.Descriptions(items[:3], ant.DescriptionsColumns(2), ant.DescriptionsTitle("账号信息"),
			ant.DescriptionsVertical(), ant.DescriptionsBordered(), ant.DescriptionsColon(true))
	})
	defer ttBTrue.Close()
	if !bytes.Equal(imgB, imgBTrue) {
		t.Error("bordered+vertical+title 下 Colon(false/true) 整图不一致")
	}
	if !ttB.HasExactText("用户名") || ttB.HasExactText("用户名:") || ttB.HasText("用户名:") {
		t.Error("bordered+vertical+title 应无冒号且标签存在")
	}
}

// TestDescriptionsVerticalRTLGeometry 覆盖构建期 RTL 下 vertical 的列镜像与
// bordered 网格 / 底色 / 无冒号：逻辑第 1 列在物理最右，同列 label/content
// 对齐，末行单个条目仍在逻辑第 1 列（物理最右），不溢出。
func TestDescriptionsVerticalRTLGeometry(t *testing.T) {
	t.Run("unbordered", func(t *testing.T) {
		items := dlItems(5)
		var th *ui.Theme
		tt, _ := dlShotDir(t, ant.Light(), ui.RightToLeft, 560, 360, func() {
			th = ui.Current().Theme()
			ant.Descriptions(items, ant.DescriptionsColumns(2), ant.DescriptionsVertical())
		})
		defer tt.Close()
		gap := th.Space(4)
		colW := (560 - 2*dlPad - gap) / 2
		labels := make([]ui.Rect, len(items))
		values := make([]ui.Rect, len(items))
		for i, it := range items {
			labels[i] = dlRect(t, tt, it.Label)
			values[i] = dlRect(t, tt, it.Value)
			dlInside(t, labels[i], 560, 360, "RTL vertical 标签")
			dlInside(t, values[i], 560, 360, "RTL vertical 值")
			if tt.HasExactText(it.Label + ":") {
				t.Errorf("RTL vertical 不应有冒号: %q", it.Label+":")
			}
		}
		// 逻辑第 1 列（index 0,2,4）在物理右侧；第 2 列（index 1,3）在物理左侧。
		rightX := float32(dlPad + colW + gap)
		for _, i := range []int{0, 2, 4} {
			dlMustNear(t, fmt.Sprintf("RTL 第1列标签 X[%d]", i), labels[i].X, rightX, 1.5)
			dlMustNear(t, fmt.Sprintf("RTL 第1列值 X[%d]", i), values[i].X, rightX, 1.5)
			dlMustNear(t, fmt.Sprintf("RTL 第1列标签宽[%d]", i), labels[i].W, colW, 1.5)
		}
		for _, i := range []int{1, 3} {
			dlMustNear(t, fmt.Sprintf("RTL 第2列标签 X[%d]", i), labels[i].X, dlPad, 1.5)
			dlMustNear(t, fmt.Sprintf("RTL 第2列值 X[%d]", i), values[i].X, dlPad, 1.5)
		}
		// 同排 label / content 对齐、label 在上。
		for _, pair := range [][2]int{{0, 1}, {2, 3}} {
			a, b := pair[0], pair[1]
			dlMustNear(t, "RTL 同行标签 Y", labels[a].Y, labels[b].Y, 0.6)
			dlMustNear(t, "RTL 同行内容 Y", values[a].Y, values[b].Y, 0.6)
			dlMustNear(t, "RTL 标签→内容间距", values[a].Y-(labels[a].Y+labels[a].H), gap, 1.0)
			dlMustNear(t, "RTL 标签→内容间距（左列）", values[b].Y-(labels[b].Y+labels[b].H), gap, 1.0)
		}
		if labels[2].Y <= labels[0].Y {
			t.Errorf("RTL 第二排未下移: row0=%v row1=%v", labels[0].Y, labels[2].Y)
		}
		// 左右列不重叠：左列右缘 <= 右列左缘 - gap。
		if labels[1].X+labels[1].W > labels[0].X-gap+0.5 {
			t.Errorf("RTL 左右列重叠/间距异常: 左=%+v 右=%+v", labels[1], labels[0])
		}
	})

	t.Run("bordered", func(t *testing.T) {
		items := []ant.DescriptionItem{
			{Label: "用户名", Value: "张三"},
			{Label: "手机号", Value: "13800000000"},
			{Label: "状态", Value: "已启用"},
		}
		var th *ui.Theme
		tt, _ := dlShotDir(t, ant.Light(), ui.RightToLeft, 560, 300, func() {
			th = ui.Current().Theme()
			ant.Descriptions(items, ant.DescriptionsColumns(2), ant.DescriptionsVertical(), ant.DescriptionsBordered())
		})
		defer tt.Close()
		alter := internal.FillAlter(th)
		splitRaw := internal.SplitColor(th)
		split, splitAlter := dlOver(th.Surface, splitRaw), dlOver(alter, splitRaw)
		surface := th.Surface
		labels := []ui.Rect{dlRect(t, tt, "用户名"), dlRect(t, tt, "手机号"), dlRect(t, tt, "状态")}
		values := []ui.Rect{dlRect(t, tt, "张三"), dlRect(t, tt, "13800000000"), dlRect(t, tt, "已启用")}
		padX, padY := th.Space(6), th.Space(4)
		cellLeft := float32(dlPad + 1)
		cellW := float32(560-2*dlPad-2) / 2
		lineH := labels[0].H
		cellH := padY + lineH + padY + 1
		// 逻辑第 1 列（item0/2）在物理右格：文字起点 = 左格起点 + 格宽 + 内边距。
		rightTextX := cellLeft + cellW + padX
		for _, i := range []int{0, 2} {
			dlMustNear(t, fmt.Sprintf("RTL bordered 右格标签 X[%d]", i), labels[i].X, rightTextX, 1.5)
			dlMustNear(t, fmt.Sprintf("RTL bordered 右格值 X[%d]", i), values[i].X, rightTextX, 1.5)
		}
		dlMustNear(t, "RTL bordered 左格标签 X", labels[1].X, cellLeft+padX, 1.5)
		dlMustNear(t, "RTL bordered 左格值 X", values[1].X, cellLeft+padX, 1.5)
		dlMustNear(t, "RTL bordered 首标签 Y", labels[0].Y, dlPad+1+padY, 1.0)
		dlMustNear(t, "RTL bordered 首值 Y", values[0].Y, labels[0].Y+lineH+padY+1+padY, 1.5)
		dlMustNear(t, "RTL bordered 第二排标签 Y", labels[2].Y, labels[0].Y+2*cellH, 1.5)
		for _, it := range items {
			if tt.HasExactText(it.Label+":") || tt.HasText(it.Label+":") {
				t.Errorf("RTL bordered vertical 不应显示冒号: %q", it.Label+":")
			}
		}
		// 外框左右竖线、内列间竖线。
		dlMustPixel(t, tt, dlPad, labels[0].Y+4, split, "RTL 外框左竖线")
		dlMustPixel(t, tt, 560-dlPad-1, labels[0].Y+4, split, "RTL 外框右竖线")
		innerX := cellLeft + cellW - 1
		dlMustPixel(t, tt, innerX, labels[0].Y+4, splitAlter, "RTL 列间竖线（标签行）")
		dlMustPixel(t, tt, innerX, values[0].Y+4, split, "RTL 列间竖线（内容行）")
		// 标签底色两块都在（左右格），内容底色 Surface。
		dlMustPixel(t, tt, labels[0].X+40, labels[0].Y-8, alter, "RTL 右格标签底色")
		dlMustPixel(t, tt, labels[1].X+40, labels[1].Y-8, alter, "RTL 左格标签底色")
		dlMustPixel(t, tt, labels[0].X+40, values[0].Y+values[0].H+8, surface, "RTL 右格内容底色")
	})
}

// TestDescriptionsHorizontalRTLAndRuntimeDirection 覆盖非边框水平 RTL 的
// Colon(false) 几何（标签贴物理右缘、值左缘不变、值右缘右移冒号宽、间距 8），
// 以及运行期 SetDirection 在 LTR↔RTL 间切换时纵向布局重新镜像并复原。
func TestDescriptionsHorizontalRTLAndRuntimeDirection(t *testing.T) {
	t.Run("colon-false-rtl-geometry", func(t *testing.T) {
		items := []ant.DescriptionItem{
			{Label: "用户名", Value: "张三"},
			{Label: "手机号", Value: "13800000000"},
		}
		var th *ui.Theme
		ttC, imgC := dlShotDir(t, ant.Light(), ui.RightToLeft, 560, 240, func() {
			th = ui.Current().Theme()
			ant.Descriptions(items, ant.DescriptionsColumns(2))
		})
		ttN, imgN := dlShotDir(t, ant.Light(), ui.RightToLeft, 560, 240, func() {
			ant.Descriptions(items, ant.DescriptionsColumns(2), ant.DescriptionsColon(false))
		})
		defer ttC.Close()
		defer ttN.Close()
		if bytes.Equal(imgC, imgN) {
			t.Error("RTL 下 Colon(false) 未改变像素")
		}
		gap := th.Space(2)
		colGap := th.Space(4)
		colW := (560 - 2*dlPad - colGap) / 2
		for i, it := range items {
			lc := dlRect(t, ttC, it.Label+":")
			ln := dlRect(t, ttN, it.Label)
			vc := dlRect(t, ttC, it.Value)
			vn := dlRect(t, ttN, it.Value)
			if ttN.HasExactText(it.Label+":") || ttN.HasText(it.Label+":") {
				t.Errorf("RTL Colon(false) 出现冒号 %q", it.Label+":")
			}
			colRight := float32(560-dlPad) - float32(i%2)*(colW+colGap)
			dlMustNear(t, fmt.Sprintf("%s RTL 标签右缘贴本列右缘", it.Label), lc.X+lc.W, colRight, 0.8)
			dlMustNear(t, fmt.Sprintf("%s RTL 去冒号后标签右缘不变", it.Label), ln.X+ln.W, colRight, 0.8)
			if ln.W >= lc.W {
				t.Errorf("%s RTL 去冒号后标签应更窄: 带=%v 无=%v", it.Label, lc.W, ln.W)
			}
			colonW := lc.W - ln.W
			dlMustNear(t, fmt.Sprintf("%s RTL 标签在值右侧", it.Label), lc.X-(vc.X+vc.W), gap, 1.0)
			dlMustNear(t, fmt.Sprintf("%s RTL 去冒号后间距仍为 8", it.Label), ln.X-(vn.X+vn.W), gap, 1.0)
			if !(lc.X > vc.X) {
				t.Errorf("%s RTL 标签应在值右侧: 标签=%+v 值=%+v", it.Label, lc, vc)
			}
			dlMustNear(t, fmt.Sprintf("%s RTL 值左缘不变", it.Label), vn.X, vc.X, 0.8)
			dlMustNear(t, fmt.Sprintf("%s RTL 值右缘右移冒号宽", it.Label), vn.X+vn.W, vc.X+vc.W+colonW, 1.0)
			dlMustNear(t, fmt.Sprintf("%s RTL 值 Y 不变", it.Label), vn.Y, vc.Y, 0.6)
			dlInside(t, ln, 560, 240, "RTL 无冒号标签")
			dlInside(t, vn, 560, 240, "RTL 无冒号值")
		}
	})

	t.Run("runtime-direction-switch", func(t *testing.T) {
		items := dlItems(5)
		tt, imgL := dlShot(t, ant.Light(), 560, 360, func() {
			ant.Descriptions(items, ant.DescriptionsColumns(2), ant.DescriptionsVertical())
		})
		defer tt.Close()
		lab0 := dlRect(t, tt, items[0].Label)
		dlMustNear(t, "LTR 首项 X", lab0.X, dlPad, 1.5)
		tt.SetDirection(ui.RightToLeft)
		tt.Frame()
		tt.Frame()
		tt.Frame()
		lab0R := dlRect(t, tt, items[0].Label)
		lab1R := dlRect(t, tt, items[1].Label)
		dlMustNear(t, "运行期切 RTL 后首项在右列", lab0R.X, dlPad+248+16, 1.5)
		dlMustNear(t, "运行期切 RTL 后次项在左列", lab1R.X, dlPad, 1.5)
		if bytes.Equal(imgL, tt.Image().Pix) {
			t.Error("运行期切 RTL 后整图像素未变化")
		}
		tt.SetDirection(ui.LeftToRight)
		tt.Frame()
		tt.Frame()
		tt.Frame()
		if !bytes.Equal(imgL, tt.Image().Pix) {
			t.Error("运行期切回 LTR 后布局像素未恢复")
		}
	})
}

// TestDescriptionsVerticalNarrowAndDensityThemes 在 320 窄窗覆盖亮/暗 × 标准/
// 紧凑档的 vertical（非边框 + bordered）：1/2 列宽、长文本换行、无横向溢出 /
// 重叠、列间距跟随主题 Space(4)、标签/值上下间距随密度变化、边框/底色跟随主题；
// 并确认亮暗与密度之间的整图确实不同。
func TestDescriptionsVerticalNarrowAndDensityThemes(t *testing.T) {
	const width, height float32 = 320, 900
	longLabel := "很长很长的标签文字需要换行显示"
	longValue := "很长很长的描述值需要换行显示并且不能横向溢出窗口"
	boxLongValue := "边框里的很长描述值需要换行显示且不溢出窗口"
	items := []ant.DescriptionItem{
		{Label: longLabel, Value: longValue},
		{Label: "右列标签", Value: "右列值"},
		{Label: "第三行", Value: "第三行值"},
	}
	bitems := []ant.DescriptionItem{
		{Label: "框内左", Value: boxLongValue},
		{Label: "框内右", Value: "框内值"},
	}
	cases := []struct {
		name  string
		token *ant.AntToken
	}{
		{"light-standard", ant.Light()},
		{"light-compact", ant.Light(ant.WithDensity(ant.Compact))},
		{"dark-standard", ant.Dark()},
		{"dark-compact", ant.Dark(ant.WithDensity(ant.Compact))},
	}
	hashes := map[string]string{}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var th *ui.Theme
			tt, img := dlShot(t, tc.token, width, height, func() {
				th = ui.Current().Theme()
				ant.Descriptions(items, ant.DescriptionsColumns(2), ant.DescriptionsTitle("纵向布局"), ant.DescriptionsVertical())
				ant.Descriptions(bitems, ant.DescriptionsColumns(2), ant.DescriptionsTitle("边框纵向"), ant.DescriptionsVertical(), ant.DescriptionsBordered())
			})
			defer tt.Close()
			hashes[tc.name] = dlHash(img)
			gap := th.Space(4)
			colW := (width - 2*dlPad - gap) / 2

			// ---- 非边框纵向 ----
			ll, lv := dlRect(t, tt, longLabel), dlRect(t, tt, longValue)
			rl, rv := dlRect(t, tt, "右列标签"), dlRect(t, tt, "右列值")
			nl, nv := dlRect(t, tt, "第三行"), dlRect(t, tt, "第三行值")
			lineH := rl.H
			dlMustNear(t, "窄窗列宽=主题计算值", ll.W, colW, 1.5)
			dlMustNear(t, "窄窗右列 X", rl.X, dlPad+colW+gap, 1.5)
			dlMustNear(t, "同排标签 Y", rl.Y, ll.Y, 0.6)
			dlMustNear(t, "同排内容 Y", rv.Y, lv.Y, 0.6)
			dlMustNear(t, "标签→内容间距 Space(4)", lv.Y-(ll.Y+ll.H), gap, 1.0)
			dlMustNear(t, "右列标签→内容间距（按同排最高标签行）", rv.Y-(rl.Y+ll.H), gap, 1.0)
			if ll.H < 1.8*lineH {
				t.Errorf("窄窗长标签未换行: H=%v 行高=%v", ll.H, lineH)
			}
			if lv.H < 2.5*lineH {
				t.Errorf("窄窗长值未换行: H=%v 行高=%v", lv.H, lineH)
			}
			if ll.X+ll.W > rl.X+0.5 {
				t.Errorf("窄窗左右列重叠: 左=%+v 右=%+v", ll, rl)
			}
			for _, r := range []ui.Rect{ll, lv, rl, rv, nl, nv} {
				dlInside(t, r, width, height, "窄窗非边框")
			}
			maxBottom := lv.Y + lv.H
			if rv.Y+rv.H > maxBottom {
				maxBottom = rv.Y + rv.H
			}
			dlMustNear(t, "非边框行距 Space(4)", nl.Y-maxBottom, gap, 1.0)
			dlMustNear(t, "第三行标签回到第一列", nl.X, ll.X, 1.0)

			// ---- bordered 纵向 ----
			titleB := dlRect(t, tt, "边框纵向")
			bl, bv := dlRect(t, tt, "框内左"), dlRect(t, tt, boxLongValue)
			brl, brv := dlRect(t, tt, "框内右"), dlRect(t, tt, "框内值")
			bcellW := (width - 2*dlPad - 2) / 2
			bGridTop := titleB.Y + titleB.H + th.Space(5.5)
			dlMustNear(t, "bordered 首标签 Y（标题下 titleMarginBottom+外框+内边距）", bl.Y, bGridTop+1+th.Space(4), 1.5)
			dlMustNear(t, "bordered 左列标签 X", bl.X, dlPad+1+th.Space(6), 1.5)
			dlMustNear(t, "bordered 左列标签宽", bl.W, bcellW-1-2*th.Space(6), 1.5)
			dlMustNear(t, "bordered 右列标签 X", brl.X, dlPad+1+bcellW+th.Space(6), 1.5)
			lineHB := brl.H
			dlMustNear(t, "bordered 标签→内容间距（含 1px 网格线）", bv.Y-(bl.Y+bl.H), th.Space(4)+1+th.Space(4), 1.5)
			if bv.H < 2.0*lineHB {
				t.Errorf("bordered 窄窗长值未换行: H=%v 行高=%v", bv.H, lineHB)
			}
			if bv.X+bv.W > brl.X+0.5 {
				t.Errorf("bordered 窄窗左右列重叠: 左值=%+v 右标签=%+v", bv, brl)
			}
			dlMustNear(t, "bordered 同排标签 Y", brl.Y, bl.Y, 0.6)
			dlMustNear(t, "bordered 同排内容 Y", brv.Y, bv.Y, 0.6)
			for _, r := range []ui.Rect{titleB, bl, bv, brl, brv} {
				dlInside(t, r, width, height, "窄窗边框")
			}
			alter := internal.FillAlter(th)
			splitRaw := internal.SplitColor(th)
			split, splitAlter := dlOver(th.Surface, splitRaw), dlOver(alter, splitRaw)
			surface := th.Surface
			dlMustPixel(t, tt, dlPad, bl.Y+4, split, "外框左边线跟随主题")
			dlMustPixel(t, tt, width-dlPad-1, bl.Y+4, split, "外框右边线跟随主题")
			dlMustPixel(t, tt, bl.X+40, bl.Y-8, alter, "标签底色跟随主题")
			dlMustPixel(t, tt, brl.X+40, brl.Y-8, alter, "右列标签底色跟随主题")
			dlMustPixel(t, tt, bl.X+40, bv.Y+bv.H+8, surface, "内容底色跟随主题")
			innerX := float32(dlPad+1) + bcellW - 1
			dlMustPixel(t, tt, innerX, bl.Y+4, splitAlter, "bordered 窄窗列间竖线（标签行）")
			dlMustPixel(t, tt, innerX, bv.Y+4, split, "bordered 窄窗列间竖线（内容行）")
			for _, txt := range []string{"框内左:", "框内右:", "右列标签:", "第三行:"} {
				if tt.HasExactText(txt) || tt.HasText(txt) {
					t.Errorf("窄窗主题用例出现冒号 %q", txt)
				}
			}
			if tt.FrameRequested() {
				t.Error("静态 Descriptions 不应持续请求帧")
			}
		})
	}
	if hashes["light-standard"] == hashes["dark-standard"] {
		t.Error("暗色主题整图与亮色相同（主题未生效）")
	}
	if hashes["light-standard"] == hashes["light-compact"] {
		t.Error("紧凑档整图与标准档相同（密度未生效）")
	}
	if hashes["dark-standard"] == hashes["dark-compact"] {
		t.Error("暗色紧凑档整图与暗色标准档相同（密度未生效）")
	}
}

// TestDescriptionsResizeAndDynamicRebuild 覆盖动态宽度（Tester.Resize 320↔640）
// 与 ui.Dynamic 重建（Columns 2→3→1、vertical true→false→true、主题 Light→Dark）：
// 几何随宽度/列数/布局/主题重新计算，切回原状态像素复原，无 stale 布局或 panic。
func TestDescriptionsResizeAndDynamicRebuild(t *testing.T) {
	t.Run("resize", func(t *testing.T) {
		longValue := "很长很长的描述值需要换行显示并且不能横向溢出窗口"
		items := []ant.DescriptionItem{
			{Label: "长标签需要换行显示", Value: longValue},
			{Label: "短标签", Value: "短值"},
		}
		tt, imgWide := dlShot(t, ant.Light(), 640, 420, func() {
			ant.Descriptions(items, ant.DescriptionsColumns(2), ant.DescriptionsVertical())
		})
		defer tt.Close()
		wideLab := dlRect(t, tt, items[0].Label)
		wideVal := dlRect(t, tt, longValue)
		wideLab2 := dlRect(t, tt, items[1].Label)
		wideColW := float32(640-2*dlPad-16) / 2
		dlMustNear(t, "宽窗列宽", wideLab.W, wideColW, 1.5)
		dlMustNear(t, "宽窗右列 X", wideLab2.X, dlPad+wideColW+16, 1.5)

		tt.Resize(320, 420)
		tt.Frame()
		tt.Frame()
		narrowLab := dlRect(t, tt, items[0].Label)
		narrowVal := dlRect(t, tt, longValue)
		narrowLab2 := dlRect(t, tt, items[1].Label)
		narrowColW := float32(320-2*dlPad-16) / 2
		dlMustNear(t, "Resize 窄窗列宽", narrowLab.W, narrowColW, 1.5)
		dlMustNear(t, "Resize 窄窗右列 X", narrowLab2.X, dlPad+narrowColW+16, 1.5)
		dlInside(t, narrowLab, 320, 420, "Resize 后标签")
		dlInside(t, narrowVal, 320, 420, "Resize 后值")
		dlInside(t, narrowLab2, 320, 420, "Resize 后右列标签")
		if narrowVal.H <= wideVal.H {
			t.Errorf("Resize 变窄后长值未重新换行: wideH=%v narrowH=%v", wideVal.H, narrowVal.H)
		}
		tt.Resize(640, 420)
		tt.Frame()
		tt.Frame()
		if !bytes.Equal(imgWide, tt.Image().Pix) {
			t.Error("Resize 回原宽后布局像素未恢复（疑似测量/布局 stale）")
		}
	})

	t.Run("dynamic-rebuild", func(t *testing.T) {
		cols := ui.NewSignal(2)
		vertical := ui.NewSignal(true)
		theme := ui.NewSignal(ant.Light())
		items := dlItems(5)
		var th *ui.Theme
		tt := ui.NewTester(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(dlPad)).Children(func() {
				ui.Dynamic(func() {
					ant.Apply(theme.Get())
					// 读取主题本身会注册响应式依赖，需 Untrack；否则 Apply 写主题
					// 会回头唤醒同一个 Dynamic 重建 effect，形成自激循环。
					th = ui.Untrack(ui.Current().Theme)
					opts := []ant.DescriptionsOption{ant.DescriptionsColumns(cols.Get()), ant.DescriptionsTitle("动态描述")}
					if vertical.Get() {
						opts = append(opts, ant.DescriptionsVertical())
					}
					ant.Descriptions(items, opts...)
				})
			})
		}, 560, 480)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()

		// 初始：2 列纵向，标签无冒号。
		lab1 := dlRect(t, tt, items[1].Label)
		dlMustNear(t, "Dynamic 初始 2 列第二列 X", lab1.X, dlPad+248+16, 1.5)
		if tt.HasExactText(items[0].Label+":") || tt.HasText(items[0].Label+":") {
			t.Error("Dynamic 初始纵向不应显示冒号")
		}
		if !tt.HasExactText(items[0].Label) {
			t.Error("Dynamic 初始标签缺失")
		}

		// 列数 2 → 3 重建。
		cols.Set(3)
		tt.Frame()
		tt.Frame()
		cellW3 := float32(560-2*dlPad-2*16) / 3
		lab1 = dlRect(t, tt, items[1].Label)
		lab2 := dlRect(t, tt, items[2].Label)
		dlMustNear(t, "Dynamic 3 列第二列 X", lab1.X, dlPad+cellW3+16, 1.5)
		dlMustNear(t, "Dynamic 3 列第三列 X", lab2.X, dlPad+2*(cellW3+16), 1.5)
		dlMustNear(t, "Dynamic 3 列第二列标签/值同列", dlRect(t, tt, items[1].Value).X, lab1.X, 1.0)
		dlMustNear(t, "Dynamic 3 列标签/值上下间距", dlRect(t, tt, items[0].Value).Y-(dlRect(t, tt, items[0].Label).Y+dlRect(t, tt, items[0].Label).H), 16, 1.0)
		if tt.HasText(":") {
			t.Error("Dynamic 3 列纵向不应出现冒号")
		}

		// 列数 3 → 1 重建。
		cols.Set(1)
		tt.Frame()
		tt.Frame()
		lab1 = dlRect(t, tt, items[1].Label)
		lab0 := dlRect(t, tt, items[0].Label)
		dlMustNear(t, "Dynamic 1 列第二项 X", lab1.X, dlPad, 1.5)
		dlMustNear(t, "Dynamic 1 列第二项列宽", lab1.W, 560-2*dlPad, 1.5)
		if lab1.Y <= lab0.Y {
			t.Errorf("Dynamic 1 列后第二项未换到下一行: y0=%v y1=%v", lab0.Y, lab1.Y)
		}
		dlInside(t, lab1, 560, 480, "Dynamic 1 列")

		// 关纵向：回到水平 + 冒号。
		vertical.Set(false)
		tt.Frame()
		tt.Frame()
		if !tt.HasExactText(items[0].Label + ":") {
			t.Error("Dynamic 关纵向后水平布局应恢复冒号")
		}
		hl := dlRect(t, tt, items[0].Label+":")
		hv := dlRect(t, tt, items[0].Value)
		dlMustNear(t, "Dynamic 水平标签/值同行", hv.Y, hl.Y, 1.0)
		if hv.X <= hl.X+hl.W {
			t.Errorf("Dynamic 水平值应在标签右侧: label=%+v value=%+v", hl, hv)
		}
		lightHash := dlHash(append([]byte(nil), tt.Image().Pix...))

		// 主题 Light → Dark 重建。
		theme.Set(ant.Dark())
		tt.Frame()
		tt.Frame()
		tt.Frame()
		darkHash := dlHash(tt.Image().Pix)
		if darkHash == lightHash {
			t.Error("Dynamic 切暗色主题后整图像素未变化")
		}
		if !th.Dark {
			t.Error("Dynamic 暗色重建后构建期主题不是 Dark")
		}
		dlMustPixel(t, tt, 2, 2, th.Background, "Dynamic 暗色窗口底色")

		// 再开纵向：无冒号、标签在上，颜色沿用新主题。
		vertical.Set(true)
		tt.Frame()
		tt.Frame()
		if tt.HasExactText(items[0].Label+":") || tt.HasText(items[0].Label+":") {
			t.Error("Dynamic 重新开启纵向后不应显示冒号")
		}
		vl := dlRect(t, tt, items[0].Label)
		vv := dlRect(t, tt, items[0].Value)
		if !(vl.Y+vl.H <= vv.Y+0.5) {
			t.Errorf("Dynamic 重新开启纵向后标签未在值上方: label=%+v value=%+v", vl, vv)
		}
		if tt.FrameRequested() {
			t.Error("Dynamic 重建后静态 Descriptions 不应持续请求帧")
		}
	})
}

// TestDescriptionsOptionsOrderNilAndEmptyItems 覆盖 nil 选项跳过、重复
// DescriptionsVertical 幂等、DescriptionsColon 多次调用以最后一次为准、以及
// 空条目在水平 / 纵向 / bordered / Columns(0) 组合下不 panic、标题仍渲染。
func TestDescriptionsOptionsOrderNilAndEmptyItems(t *testing.T) {
	items := dlItems(3)
	t.Run("nil-and-duplicate-options", func(t *testing.T) {
		ttRef, imgRef := dlShot(t, ant.Light(), 560, 300, func() {
			ant.Descriptions(items, ant.DescriptionsColumns(2), ant.DescriptionsVertical(), ant.DescriptionsColon(false))
		})
		tt, img := dlShot(t, ant.Light(), 560, 300, func() {
			ant.Descriptions(items, nil, ant.DescriptionsColumns(2), nil, ant.DescriptionsVertical(), nil, ant.DescriptionsColon(false), ant.DescriptionsVertical(), nil)
		})
		defer tt.Close()
		defer ttRef.Close()
		if !bytes.Equal(imgRef, img) {
			t.Error("nil 选项或重复 DescriptionsVertical 改变了布局像素")
		}
		if !tt.HasExactText(items[0].Label) || tt.HasExactText(items[0].Label+":") {
			t.Error("nil/重复选项下纵向标签渲染异常")
		}
	})

	t.Run("colon-last-wins", func(t *testing.T) {
		build := func(opts ...ant.DescriptionsOption) func() {
			return func() {
				all := append([]ant.DescriptionsOption{ant.DescriptionsColumns(2)}, opts...)
				ant.Descriptions(items, all...)
			}
		}
		ttDef, imgDef := dlShot(t, ant.Light(), 560, 240, build())
		ttTrue, imgTrue := dlShot(t, ant.Light(), 560, 240, build(ant.DescriptionsColon(false), ant.DescriptionsColon(true)))
		ttFalse, imgFalse := dlShot(t, ant.Light(), 560, 240, build(ant.DescriptionsColon(true), ant.DescriptionsColon(false)))
		ttFalseRef, imgFalseRef := dlShot(t, ant.Light(), 560, 240, build(ant.DescriptionsColon(false)))
		defer ttDef.Close()
		defer ttTrue.Close()
		defer ttFalse.Close()
		defer ttFalseRef.Close()
		if !bytes.Equal(imgDef, imgTrue) {
			t.Error("Colon(false) 后 Colon(true)：最后一次应为 true，整图应与默认一致")
		}
		if !bytes.Equal(imgFalseRef, imgFalse) {
			t.Error("Colon(true) 后 Colon(false)：最后一次应为 false，整图应与 Colon(false) 一致")
		}
		if !ttTrue.HasExactText(items[0].Label + ":") {
			t.Error("最后 Colon(true) 应显示冒号")
		}
		if ttFalse.HasExactText(items[0].Label + ":") {
			t.Error("最后 Colon(false) 不应显示冒号")
		}
	})

	t.Run("empty-items", func(t *testing.T) {
		for _, vertical := range []bool{false, true} {
			for _, bordered := range []bool{false, true} {
				name := fmt.Sprintf("vertical=%v-bordered=%v", vertical, bordered)
				t.Run(name, func(t *testing.T) {
					tt, _ := dlShot(t, ant.Light(), 480, 200, func() {
						opts := []ant.DescriptionsOption{ant.DescriptionsColumns(0), ant.DescriptionsTitle("空列表")}
						if vertical {
							opts = append(opts, ant.DescriptionsVertical())
						}
						if bordered {
							opts = append(opts, ant.DescriptionsBordered())
						}
						ant.Descriptions(nil, opts...)
					})
					defer tt.Close()
					if !tt.HasExactText("空列表") {
						t.Errorf("%s: 空列表标题未渲染", name)
					}
					title := dlRect(t, tt, "空列表")
					dlMustNear(t, name+" 标题 X", title.X, dlPad, 0.8)
					if tt.HasText(":") || tt.HasExactText(":") {
						t.Errorf("%s: 空列表不应出现冒号", name)
					}
				})
			}
		}
	})
}
