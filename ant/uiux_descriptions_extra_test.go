package ant_test

import (
	"bytes"
	"fmt"
	"reflect"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// DescriptionsExtra（antd extra 标题栏额外区）回归：旧无 extra / title-only /
// 代表配置 hash 逐字节不变；extra header 只在非 nil 时生成，四布局/亮暗/紧凑/
// RTL/320 窄窗/长标题省略/多子项固有宽度/点击隔离/Dynamic/Resize/组合与读屏契约。
const (
	exHashDefault               = "05b1c5956dd93602d2f9bf27164086c7f643a17d434b048f84ae4ba873df7f0f"
	exHashTitle                 = "d9780b276dace2826821b794894663569054b36e660731b904c773e301e0c307"
	exHashBorderedTitle         = "a2a2229016a7f968b817f8e4e73e19aa1a1d608870a79117ccc1edfbc7c17d35"
	exHashVerticalTitle         = "5daaecd802f4d9df60a6a648f9250a6a0bcfdb43bde11d19fdfd6dac6804bdb4"
	exHashBorderedVerticalTitle = "4db195abeaf87b26172c2e565b00af6553b1dd1c0ebab85ddec6ffffeb5c1503"
	exHashColonFalseTitle       = "b10bd62ce7b78d376aad5974819afc2873865e651f75cd1acd5d3d5c4bb8d98d"
)

func exOptions(base []ant.DescriptionsOption, more ...ant.DescriptionsOption) []ant.DescriptionsOption {
	out := append([]ant.DescriptionsOption(nil), base...)
	return append(out, more...)
}

// exRingGutter 返回 extra 槽四边为 MyGo 焦点环预留的透明环槽宽度：
// t.FocusRingOffset + t.FocusRingWidth（负值按 0；标准/紧凑均为 4 DIP）。
func exRingGutter(t *ui.Theme) float32 {
	r := t.FocusRingOffset + t.FocusRingWidth
	if r < 0 {
		r = 0
	}
	return r
}

// TestDescriptionsExtraLegacyHashesUnchanged 锁定 cfg.extra == nil 的旧路径：
// 不传 extra、显式 DescriptionsExtra(nil)、以及 Extra(fn) 后传 nil 清除，六个
// 代表配置（默认 / title / bordered / vertical / bordered-vertical / colon(false)）
// 整图 sha256 与加入 extra 前基线一致，清除场景的闭包不被调用。
func TestDescriptionsExtraLegacyHashesUnchanged(t *testing.T) {
	items5 := dlLegacyItems()
	items3 := items5[:3]
	cases := []struct {
		name  string
		w, h  float32
		items []ant.DescriptionItem
		opts  []ant.DescriptionsOption
		want  string
	}{
		{"default-5", 560, 240, items5, nil, exHashDefault},
		{"title-5", 560, 360, items5, []ant.DescriptionsOption{ant.DescriptionsColumns(2), ant.DescriptionsTitle("账号信息")}, exHashTitle},
		{"bordered-title-3", 560, 300, items3, []ant.DescriptionsOption{ant.DescriptionsColumns(2), ant.DescriptionsTitle("账号信息"), ant.DescriptionsBordered()}, exHashBorderedTitle},
		{"vertical-title-3", 560, 320, items3, []ant.DescriptionsOption{ant.DescriptionsColumns(2), ant.DescriptionsTitle("账号信息"), ant.DescriptionsVertical()}, exHashVerticalTitle},
		{"bordered-vertical-title-3", 560, 320, items3, []ant.DescriptionsOption{ant.DescriptionsColumns(2), ant.DescriptionsTitle("账号信息"), ant.DescriptionsVertical(), ant.DescriptionsBordered()}, exHashBorderedVerticalTitle},
		{"colon-false-title-3", 560, 300, items3, []ant.DescriptionsOption{ant.DescriptionsColumns(2), ant.DescriptionsTitle("账号信息"), ant.DescriptionsColon(false)}, exHashColonFalseTitle},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ttBase, imgBase := dlShot(t, ant.Light(), tc.w, tc.h, func() {
				ant.Descriptions(tc.items, tc.opts...)
			})
			defer ttBase.Close()
			if got := dlHash(imgBase); got != tc.want {
				t.Errorf("%s 无 extra 旧路径 hash=%s，期望改动前基线 %s", tc.name, got, tc.want)
			}

			ttNil, imgNil := dlShot(t, ant.Light(), tc.w, tc.h, func() {
				ant.Descriptions(tc.items, exOptions(tc.opts, ant.DescriptionsExtra(nil))...)
			})
			defer ttNil.Close()
			if !bytes.Equal(imgBase, imgNil) {
				t.Errorf("%s 显式 DescriptionsExtra(nil) 整图与旧路径不同", tc.name)
			}
			if !reflect.DeepEqual(ttBase.Texts(), ttNil.Texts()) {
				t.Errorf("%s DescriptionsExtra(nil) 改变 Texts: base=%v nil=%v", tc.name, ttBase.Texts(), ttNil.Texts())
			}

			calls := 0
			ttClear, imgClear := dlShot(t, ant.Light(), tc.w, tc.h, func() {
				ant.Descriptions(tc.items, exOptions(tc.opts,
					ant.DescriptionsExtra(func() { calls++; ant.Button("不应显示") }),
					ant.DescriptionsExtra(nil))...)
			})
			defer ttClear.Close()
			if !bytes.Equal(imgBase, imgClear) {
				t.Errorf("%s Extra(fn) 后传 nil 未回到旧路径（整图不同）", tc.name)
			}
			if calls != 0 {
				t.Errorf("%s Extra(fn) 后传 nil 仍调用旧闭包 %d 次", tc.name, calls)
			}
			if ttClear.HasText("不应显示") {
				t.Errorf("%s Extra(nil) 清除后旧 extra 节点仍显示", tc.name)
			}
		})
	}
}

// TestDescriptionsExtraTitleAndExtraHeaderGeometry 覆盖 title + extra 的 header：
// title 视觉保持旧字号/粗细/颜色并单行省略，extra 槽末端靠右且不拉伸，header
// 底部承接 titleMarginBottom（原 22px），网格列几何与无 extra 参考一致。
func TestDescriptionsExtraTitleAndExtraHeaderGeometry(t *testing.T) {
	items := dlLegacyItems()[:3]
	var th *ui.Theme
	calls := 0
	tt, _ := dlShot(t, ant.Light(), 560, 300, func() {
		th = ui.Current().Theme()
		ant.Descriptions(items, ant.DescriptionsColumns(2), ant.DescriptionsTitle("账号信息"),
			ant.DescriptionsExtra(func() {
				calls++
				ant.Button("编辑", ant.ButtonLink())
			}))
	})
	defer tt.Close()
	if calls != 1 {
		t.Errorf("extra 闭包应在构建时调用一次，实际 %d", calls)
	}
	title := dlRect(t, tt, "账号信息")
	btn, ok := tt.AccessByRole(ui.RoleButton, "编辑")
	if !ok {
		t.Fatalf("extra 中 ButtonLink 未以 RoleButton「编辑」暴露: access=%v", tt.AccessAll())
	}
	if btn.Bounds.W < 40 || btn.Bounds.W >= 100 {
		t.Errorf("extra 按钮应保持固有宽度（不应被拉满标题栏）: %+v", btn.Bounds)
	}
	if btn.Bounds.H < 28 || btn.Bounds.H > 36 {
		t.Errorf("extra 按钮高度异常: %+v", btn.Bounds)
	}
	dlMustNear(t, "extra 按钮右侧贴内容区右缘（留出焦点环槽）", btn.Bounds.X+btn.Bounds.W, 560-dlPad-exRingGutter(th), 0.8)
	dlMustNear(t, "extra 按钮顶部", btn.Bounds.Y, dlPad, 0.8)
	dlMustNear(t, "title X", title.X, dlPad, 0.8)
	dlMustNear(t, "title 与 extra 间距 Space(2)", btn.Bounds.X-(title.X+title.W), th.Space(2), 1.0)
	headerH := btn.Bounds.H
	if title.H > headerH {
		headerH = title.H
	}
	dlMustNear(t, "title 在 header 中垂直居中", title.Y, dlPad+(headerH-title.H)/2, 1.0)

	oldTT, _ := dlShot(t, ant.Light(), 560, 300, func() {
		ant.Descriptions(items, ant.DescriptionsColumns(2), ant.DescriptionsTitle("账号信息"))
	})
	defer oldTT.Close()
	oldTitle := dlRect(t, oldTT, "账号信息")
	dlMustNear(t, "title 行高与旧 title-only 相同", title.H, oldTitle.H, 0.6)
	if !vcRectHasColor(tt, title, th.Text, 100) {
		t.Errorf("title 颜色未保持主题正文色: title=%+v", title)
	}

	lab := dlRect(t, tt, "用户名:")
	val := dlRect(t, tt, "张三")
	dlMustNear(t, "header 底距 titleMarginBottom：首标签 Y", lab.Y, dlPad+headerH+th.Space(5.5), 1.0)
	dlMustNear(t, "首标签 X 不变", lab.X, dlPad, 0.8)
	dlMustNear(t, "首标签值 X 仍为标签后 8px", val.X, lab.X+lab.W+th.Space(2), 1.0)
	dlMustNear(t, "值 Y 与标签同行", val.Y, lab.Y, 0.8)
	dlMustNear(t, "第二列标签 X 仍按 2 列网格", dlRect(t, tt, "手机号:").X, dlPad+248+16, 1.0)
	if btn.Bounds.Y+btn.Bounds.H > lab.Y {
		t.Errorf("extra 不应进入网格/标签区域: button=%+v label=%+v", btn.Bounds, lab)
	}
	if tt.FrameRequested() {
		t.Error("静态 Descriptions 不应请求帧")
	}
}

// TestDescriptionsExtraOnlyExtraHeader 覆盖仅 extra（无标题）：header 仍生成，
// extra 末端对齐，网格位于 header + 原底部间距之下。
func TestDescriptionsExtraOnlyExtraHeader(t *testing.T) {
	items := dlLegacyItems()[:3]
	var th *ui.Theme
	tt, _ := dlShot(t, ant.Light(), 560, 300, func() {
		th = ui.Current().Theme()
		ant.Descriptions(items, ant.DescriptionsColumns(2),
			ant.DescriptionsExtra(func() { ant.Button("刷新") }))
	})
	defer tt.Close()
	btn, ok := tt.AccessByRole(ui.RoleButton, "刷新")
	if !ok {
		t.Fatalf("仅 extra 时按钮未进入可达树: access=%v", tt.AccessAll())
	}
	if btn.Bounds.W < 40 || btn.Bounds.W >= 100 {
		t.Errorf("仅 extra 时按钮被拉伸: %+v", btn.Bounds)
	}
	dlMustNear(t, "仅 extra 按钮贴内容区右缘（留出焦点环槽）", btn.Bounds.X+btn.Bounds.W, 560-dlPad-exRingGutter(th), 0.8)
	dlMustNear(t, "仅 extra 按钮顶部", btn.Bounds.Y, dlPad, 0.8)
	lab := dlRect(t, tt, "用户名:")
	dlMustNear(t, "仅 extra header 底距", lab.Y, dlPad+btn.Bounds.H+th.Space(5.5), 1.0)
	dlMustNear(t, "仅 extra 首标签 X", lab.X, dlPad, 0.8)
	dlMustNear(t, "仅 extra 第二列 X", dlRect(t, tt, "手机号:").X, dlPad+248+16, 1.0)
	if tt.HasText("账号信息") {
		t.Error("未传标题时不应渲染标题文本")
	}
	if _, ok := tt.AccessNamed("账号信息"); ok {
		t.Error("未传标题时不应有标题可访问节点")
	}
}

// TestDescriptionsExtraFourLayoutsHeaderConsistency 覆盖四种布局（非边框/bordered ×
// 水平/vertical）header 一致位于网格上方、title/extra 同行居中、extra 靠右不拉满；
// 各布局原有网格几何/冒号/边框/底色保持，首标签位置仅按各自标题下距/外框/内边距
// 与 header 高度顺延。
func TestDescriptionsExtraFourLayoutsHeaderConsistency(t *testing.T) {
	items := dlLegacyItems()[:3]
	for _, lc := range vcLayouts() {
		t.Run(lc.name, func(t *testing.T) {
			var th *ui.Theme
			opts := append(lc.titled(2), ant.DescriptionsExtra(func() { ant.Tag("运行中", ant.TagSuccess()) }))
			tt, _ := dlShot(t, ant.Light(), 560, 360, func() {
				th = ui.Current().Theme()
				ant.Descriptions(items, opts...)
			})
			defer tt.Close()
			title := dlRect(t, tt, "账号信息")
			tag := dlRect(t, tt, "运行中")
			// header 在四布局一致：title 顶部/宽度/单行高度与 extra 相对位置不变。
			dlMustNear(t, lc.name+" 标题 X", title.X, dlPad, 0.8)
			dlMustNear(t, lc.name+" 标题 Y", title.Y, dlPad, 0.8)
			ring := exRingGutter(th)
			dlMustNear(t, lc.name+" 标题宽（让出焦点环槽）", title.W, 452-ring, 1.0)
			dlMustNear(t, lc.name+" 标题行高", title.H, 21.117, 0.8)
			dlMustNear(t, lc.name+" Tag X（留出焦点环槽）", tag.X, 492-ring, 1.0)
			dlMustNear(t, lc.name+" Tag Y", tag.Y, 26.64, 1.0)
			if tag.X+tag.W > 560-dlPad+0.5 {
				t.Errorf("%s Tag 超出内容区: %+v", lc.name, tag)
			}
			if title.X+title.W > tag.X+0.5 {
				t.Errorf("%s 标题与 Tag 重叠: title=%+v tag=%+v", lc.name, title, tag)
			}
			labelName := "用户名"
			if !lc.bordered && !lc.vertical {
				labelName = "用户名:"
			}
			lab := dlRect(t, tt, labelName)
			val := dlRect(t, tt, "张三")
			baseY := title.Y + title.H + th.Space(5.5)
			if lc.bordered {
				baseY += 1 + th.Space(4)
			}
			dlMustNear(t, lc.name+" 首标签 Y", lab.Y, baseY, 1.5)
			if lc.vertical {
				wantGap := th.Space(4)
				if lc.bordered {
					wantGap = 2*th.Space(4) + 1
				}
				dlMustNear(t, lc.name+" 纵向值 Y", val.Y, lab.Y+lab.H+wantGap, 1.5)
			} else {
				dlMustNear(t, lc.name+" 水平值 Y 与标签同行", val.Y, lab.Y, 0.8)
			}
			switch {
			case lc.bordered:
				if tt.HasExactText("用户名:") || tt.HasText("用户名:") {
					t.Errorf("%s bordered 不应显示冒号", lc.name)
				}
				split := dlOver(th.Surface, internal.SplitColor(th))
				alter := internal.FillAlter(th)
				dlMustPixel(t, tt, dlPad, lab.Y+4, split, lc.name+" 外框左边线")
				dlMustPixel(t, tt, lab.X+40, lab.Y-8, alter, lc.name+" 标签底色")
			case lc.vertical:
				if tt.HasExactText("用户名:") || tt.HasText("用户名:") {
					t.Errorf("%s vertical 不应显示冒号", lc.name)
				}
			default:
				if !tt.HasExactText("用户名:") {
					t.Errorf("%s 非边框水平默认应保留冒号", lc.name)
				}
			}
			if tt.FrameRequested() {
				t.Errorf("%s 静态 Descriptions 不应请求帧", lc.name)
			}
		})
	}
}

// TestDescriptionsExtraHitIsolation 覆盖 extra 内 Button/Link 风格按钮与行 OnClick
// 的命中隔离：hover 不触发回调；点击 extra 按钮只触发自身一次、不触发行 OnClick；
// 点击标题/标签只触发行、不误触 extra 按钮；extra 按钮仅以自身语义/名称进入
// 可访问树（无自动 Description/DescribedBy、无重复焦点停靠）。
func TestDescriptionsExtraHitIsolation(t *testing.T) {
	items := dlLegacyItems()[:3]
	refreshClicks, editClicks, rowClicks := 0, 0, 0
	extraCalls := 0
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Box().Style(s.Width(s.Fill), s.Padding(dlPad)).OnClick(func() { rowClicks++ }).Children(func() {
			ant.Descriptions(items, ant.DescriptionsColumns(2), ant.DescriptionsTitle("账号信息"),
				ant.DescriptionsExtra(func() {
					extraCalls++
					ant.Button("刷新", ant.OnClick(func() { refreshClicks++ }))
					ant.Button("编辑", ant.ButtonLink(), ant.OnClick(func() { editClicks++ }))
					ui.Text("附加说明")
				}))
		})
	}, 560, 300)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	defer tt.Close()
	if extraCalls != 1 {
		t.Fatalf("extra 闭包应调用一次，实际 %d", extraCalls)
	}
	if buttons, focusables := vcAccessStats(tt); buttons != 2 || focusables != 2 {
		t.Errorf("只应有调用方两个 extra 按钮及其聚焦: buttons=%d focusables=%d", buttons, focusables)
	}
	btnR, _ := tt.AccessByRole(ui.RoleButton, "刷新")
	tt.MoveTo(ui.Point{X: btnR.Bounds.X + btnR.Bounds.W/2, Y: btnR.Bounds.Y + btnR.Bounds.H/2})
	tt.Frame()
	if refreshClicks+editClicks+rowClicks != 0 {
		t.Errorf("hover extra 按钮不应触发任何回调: refresh=%d edit=%d row=%d", refreshClicks, editClicks, rowClicks)
	}
	if err := tt.Click("刷新"); err != nil {
		t.Fatalf("点击 extra 刷新按钮失败: %v", err)
	}
	tt.Frame()
	if refreshClicks != 1 || editClicks != 0 || rowClicks != 0 {
		t.Errorf("点击 extra 刷新应只触发自身一次: refresh=%d edit=%d row=%d", refreshClicks, editClicks, rowClicks)
	}
	if err := tt.Click("编辑"); err != nil {
		t.Fatalf("点击 extra 链接风格按钮失败: %v", err)
	}
	tt.Frame()
	if editClicks != 1 || refreshClicks != 1 || rowClicks != 0 {
		t.Errorf("点击 extra 编辑应只触发自身一次: refresh=%d edit=%d row=%d", refreshClicks, editClicks, rowClicks)
	}

	title := dlRect(t, tt, "账号信息")
	tt.ClickAt(ui.Point{X: title.X + title.W/2, Y: title.Y + title.H/2})
	tt.Frame()
	if rowClicks != 1 || refreshClicks != 1 || editClicks != 1 {
		t.Errorf("点击标题应只触发行 OnClick，不误触 extra: refresh=%d edit=%d row=%d", refreshClicks, editClicks, rowClicks)
	}
	lab := dlRect(t, tt, "用户名:")
	tt.ClickAt(ui.Point{X: lab.X + lab.W/2, Y: lab.Y + lab.H/2})
	tt.Frame()
	if rowClicks != 2 || refreshClicks != 1 || editClicks != 1 {
		t.Errorf("点击标签行应只触发行，不误触 extra: refresh=%d edit=%d row=%d", refreshClicks, editClicks, rowClicks)
	}
	for _, name := range []string{"刷新", "编辑"} {
		info, ok := tt.AccessByRole(ui.RoleButton, name)
		if !ok {
			t.Fatalf("extra 按钮 %q 不可访问", name)
		}
		if info.Description != "" || len(info.DescribedBy) != 0 {
			t.Errorf("extra 按钮 %q 不应自动获得 Description/DescribedBy: %+v", name, info)
		}
	}
	if _, ok := tt.AccessNamed("附加说明"); !ok {
		t.Errorf("extra 文本应自然进入可达树: access=%v", tt.AccessAll())
	}
}

// TestDescriptionsExtraMultipleItemsIntrinsicAndGap 覆盖多个 extra 子项（Button、
// Link 风格 Button、着色 Text）并排：各自保持固有宽度、按 Space(2) 间距排列、
// 末端贴内容区右缘、调用方颜色保留不被覆盖；title 让出剩余宽度并单行。
func TestDescriptionsExtraMultipleItemsIntrinsicAndGap(t *testing.T) {
	items := dlLegacyItems()[:3]
	var th *ui.Theme
	tt, _ := dlShot(t, ant.Light(), 560, 300, func() {
		th = ui.Current().Theme()
		ant.Descriptions(items, ant.DescriptionsColumns(2), ant.DescriptionsTitle("账号信息"),
			ant.DescriptionsExtra(func() {
				ant.Button("刷新")
				ant.Button("编辑", ant.ButtonLink())
				ui.Text("附加").Style(s.TextColor(th.Accent), s.FontSize(th.FontSize))
			}))
	})
	defer tt.Close()
	refresh, okR := tt.AccessByRole(ui.RoleButton, "刷新")
	edit, okE := tt.AccessByRole(ui.RoleButton, "编辑")
	if !okR || !okE {
		t.Fatalf("多 extra 按钮不可访问: refresh=%v edit=%v access=%v", okR, okE, tt.AccessAll())
	}
	extraText := dlRect(t, tt, "附加")
	title := dlRect(t, tt, "账号信息")
	if refresh.Bounds.W < 40 || refresh.Bounds.W >= 100 || edit.Bounds.W < 40 || edit.Bounds.W >= 100 {
		t.Errorf("多 extra 按钮应保持固有宽度: refresh=%+v edit=%+v", refresh.Bounds, edit.Bounds)
	}
	dlMustNear(t, "extra 文本右缘贴内容区右缘（留出焦点环槽）", extraText.X+extraText.W, 560-dlPad-exRingGutter(th), 0.8)
	dlMustNear(t, "ButtonLink 与后续文本间距 Space(2)", extraText.X-(edit.Bounds.X+edit.Bounds.W), th.Space(2), 1.0)
	dlMustNear(t, "两个 Button 之间间距 Space(2)", edit.Bounds.X-(refresh.Bounds.X+refresh.Bounds.W), th.Space(2), 1.0)
	dlMustNear(t, "title 与首个 extra 间距 Space(2)", refresh.Bounds.X-(title.X+title.W), th.Space(2), 1.0)
	if title.H > 25 {
		t.Errorf("多 extra 下 title 应单行: %+v", title)
	}
	if !vcRectHasColor(tt, extraText, th.Accent, 45) {
		t.Errorf("extra 文本调用方 Accent 颜色被覆盖: %+v", extraText)
	}
	if _, ok := tt.AccessNamed("附加"); !ok {
		t.Error("extra 文本应自然进入可达树")
	}
	if buttons, focusables := vcAccessStats(tt); buttons != 2 || focusables != 2 {
		t.Errorf("多 extra 只应有两个调用方按钮/焦点停靠: buttons=%d focusables=%d", buttons, focusables)
	}
}

// TestDescriptionsExtraLongTitleNarrow320 覆盖 320 窄窗：长 title 单行省略不挤掉
// extra，extra 保持固有宽度贴右缘不溢出、不重叠；多 extra 子项都能排在 content
// 区内；仅 extra 与空闭包路径同样正确，旧 nil title-only 仍换行（路径区分）。
func TestDescriptionsExtraLongTitleNarrow320(t *testing.T) {
	items := dlLegacyItems()[:3]
	longTitle := "这是一个非常非常长的描述列表标题用于验证单行省略并且不能挤掉右侧的额外操作区"
	var th *ui.Theme
	tt, _ := dlShot(t, ant.Light(), 320, 300, func() {
		th = ui.Current().Theme()
		ant.Descriptions(items, ant.DescriptionsColumns(1), ant.DescriptionsTitle(longTitle),
			ant.DescriptionsExtra(func() { ant.Button("刷新") }))
	})
	defer tt.Close()
	title := dlRect(t, tt, longTitle)
	btn, ok := tt.AccessByRole(ui.RoleButton, "刷新")
	if !ok {
		t.Fatalf("窄窗 extra 按钮不可访问: access=%v", tt.AccessAll())
	}
	if title.H > 25 {
		t.Errorf("320 长标题应单行省略: %+v", title)
	}
	if !(title.W > 0 && title.W < 220) {
		t.Errorf("320 长标题宽度应受 extra 压缩: %+v", title)
	}
	dlInside(t, title, 320, 300, "窄窗长标题")
	dlMustNear(t, "窄窗 title 与 extra 间距 Space(2)", btn.Bounds.X-(title.X+title.W), th.Space(2), 1.0)
	dlMustNear(t, "窄窗 extra 贴右缘（留出焦点环槽）", btn.Bounds.X+btn.Bounds.W, 320-dlPad-exRingGutter(th), 0.8)
	lab := dlRect(t, tt, "用户名:")
	dlMustNear(t, "窄窗 header 下首标签 Y", lab.Y, dlPad+btn.Bounds.H+th.Space(5.5), 1.0)
	if btn.Bounds.X < title.X+title.W-0.5 {
		t.Errorf("窄窗 extra 与标题重叠: title=%+v button=%+v", title, btn.Bounds)
	}

	// 旧 title-only（nil）在 320 仍换行：与 extra header 的 SingleLine 路径不同。
	oldTT, _ := dlShot(t, ant.Light(), 320, 300, func() {
		ant.Descriptions(items, ant.DescriptionsColumns(1), ant.DescriptionsTitle(longTitle))
	})
	defer oldTT.Close()
	oldTitle := dlRect(t, oldTT, longTitle)
	if oldTitle.H <= title.H*1.5 {
		t.Errorf("nil title-only 应保持旧换行路径，而 extra header 单行: old=%+v extra=%+v", oldTitle, title)
	}
	dlMustNear(t, "nil title-only 标题宽仍为旧满宽", oldTitle.W, 320-2*dlPad, 1.0)

	// 320 多 extra 子项全部在内容区内，间距 8，title 仍有正宽。
	tt2, _ := dlShot(t, ant.Light(), 320, 300, func() {
		ant.Descriptions(items, ant.DescriptionsColumns(1), ant.DescriptionsTitle(longTitle),
			ant.DescriptionsExtra(func() {
				ant.Button("刷新")
				ant.Button("编辑", ant.ButtonLink())
				ui.Text("附加").Style(s.TextColor(th.Accent), s.FontSize(th.FontSize))
			}))
	})
	defer tt2.Close()
	title2 := dlRect(t, tt2, longTitle)
	refresh, okR := tt2.AccessByRole(ui.RoleButton, "刷新")
	edit, okE := tt2.AccessByRole(ui.RoleButton, "编辑")
	extraText := dlRect(t, tt2, "附加")
	if !okR || !okE {
		t.Fatalf("窄窗多 extra 按钮不可访问: okR=%v okE=%v", okR, okE)
	}
	if title2.H > 25 || title2.W <= 0 {
		t.Errorf("窄窗多 extra 下标题应单行且保留宽度: %+v", title2)
	}
	dlInside(t, title2, 320, 300, "窄窗多 extra 标题")
	dlInside(t, refresh.Bounds, 320, 300, "窄窗 refresh")
	dlInside(t, edit.Bounds, 320, 300, "窄窗 edit")
	dlInside(t, extraText, 320, 300, "窄窗附加")
	dlMustNear(t, "窄窗多 extra 文本右缘（留出焦点环槽）", extraText.X+extraText.W, 320-dlPad-exRingGutter(th), 0.8)
	dlMustNear(t, "窄窗多 extra edit→text 间距", extraText.X-(edit.Bounds.X+edit.Bounds.W), th.Space(2), 1.0)
	dlMustNear(t, "窄窗多 extra refresh→edit 间距", edit.Bounds.X-(refresh.Bounds.X+refresh.Bounds.W), th.Space(2), 1.0)
	dlMustNear(t, "窄窗多 extra title→refresh 间距", refresh.Bounds.X-(title2.X+title2.W), th.Space(2), 1.0)
	if extraText.X+extraText.W > 320-dlPad+0.5 || refresh.Bounds.X < title2.X {
		t.Errorf("窄窗多 extra 横向溢出/重叠: title=%+v refresh=%+v text=%+v", title2, refresh.Bounds, extraText)
	}

	// 仅 extra（无 title）窄窗：贴右缘、header 下首标签 Y 正确。
	tt3, _ := dlShot(t, ant.Light(), 320, 300, func() {
		ant.Descriptions(items, ant.DescriptionsColumns(1), ant.DescriptionsExtra(func() { ant.Button("刷新") }))
	})
	defer tt3.Close()
	btn3, ok3 := tt3.AccessByRole(ui.RoleButton, "刷新")
	if !ok3 {
		t.Fatalf("窄窗仅 extra 按钮不可访问")
	}
	dlMustNear(t, "窄窗仅 extra 贴右缘（留出焦点环槽）", btn3.Bounds.X+btn3.Bounds.W, 320-dlPad-exRingGutter(th), 0.8)
	dlMustNear(t, "窄窗仅 extra 首标签 Y", dlRect(t, tt3, "用户名:").Y, dlPad+btn3.Bounds.H+th.Space(5.5), 1.0)

	// 空闭包：仍走 extra header 路径（标题单行规则生效），无额外节点；与 nil 换行不同。
	ttEmpty, _ := dlShot(t, ant.Light(), 320, 300, func() {
		ant.Descriptions(items, ant.DescriptionsColumns(1), ant.DescriptionsTitle(longTitle),
			ant.DescriptionsExtra(func() {}))
	})
	defer ttEmpty.Close()
	emptyTitle := dlRect(t, ttEmpty, longTitle)
	if emptyTitle.H > 25 {
		t.Errorf("空闭包 extra 路径下标题应单行: %+v", emptyTitle)
	}
	if emptyTitle.W >= oldTitle.W-2 {
		t.Errorf("空闭包 extra header 应给 extra 槽留空间/单行规则，标题宽=%v 旧=%v", emptyTitle.W, oldTitle.W)
	}
	dlMustNear(t, "空闭包首标签 Y（无 extra 高度时 title 高 + 底距）", dlRect(t, ttEmpty, "用户名:").Y, emptyTitle.Y+emptyTitle.H+th.Space(5.5), 1.0)
	if buttons, focusables := vcAccessStats(ttEmpty); buttons != 0 || focusables != 0 {
		t.Errorf("空闭包不应渲染额外按钮/焦点: buttons=%d focusables=%d", buttons, focusables)
	}

	// 超宽多 extra（4 个按钮总量超出 320 内容宽）：extra 槽在 MaxWidth(100%) 内折行，
	// 每个按钮保持固有宽度且不横向溢出；title 单行让位，网格随 header 高度下移。
	ttWide, _ := dlShot(t, ant.Light(), 320, 360, func() {
		ant.Descriptions(items, ant.DescriptionsColumns(1), ant.DescriptionsTitle(longTitle),
			ant.DescriptionsExtra(func() {
				for i := 0; i < 4; i++ {
					ant.Button(fmt.Sprintf("宽按钮%d", i))
				}
			}))
	})
	defer ttWide.Close()
	wideTitle := dlRect(t, ttWide, longTitle)
	if wideTitle.H > 25 {
		t.Errorf("超宽 extra 下 title 仍应单行: %+v", wideTitle)
	}
	rows := map[int]bool{}
	maxBottom := float32(0)
	for i := 0; i < 4; i++ {
		b, ok := ttWide.AccessByRole(ui.RoleButton, fmt.Sprintf("宽按钮%d", i))
		if !ok {
			t.Fatalf("超宽 extra 第 %d 个按钮不可访问", i)
		}
		dlInside(t, b.Bounds, 320, 360, fmt.Sprintf("超宽 extra 按钮%d", i))
		if b.Bounds.W < 40 || b.Bounds.W >= 120 {
			t.Errorf("超宽 extra 按钮%d 应保持固有宽度: %+v", i, b.Bounds)
		}
		rows[int(b.Bounds.Y)] = true
		if b.Bounds.Y+b.Bounds.H > maxBottom {
			maxBottom = b.Bounds.Y + b.Bounds.H
		}
	}
	if len(rows) < 2 {
		t.Errorf("超宽 extra 应在窄窗折成多行，实际按钮 Y 行=%v", rows)
	}
	if ttWide.HasExactText("宽按钮3") == false {
		t.Error("超宽 extra 折行后按钮3文本缺失")
	}
	wideLab := dlRect(t, ttWide, "用户名:")
	if wideLab.Y < maxBottom+th.Space(5.5)-1 {
		t.Errorf("超宽 extra 折行后网格未顺延（重叠）: label=%+v extraBottom=%v", wideLab, maxBottom)
	}
}

// TestDescriptionsExtraNilEmptyAndLastWins 覆盖 DescriptionsExtra 选项语义：
// 多次调用以最后一次为准（前一个闭包不调用）；Extra(nil) 清除回旧路径；
// Extra(nil) 之后再传 fn 恢复；空闭包仍生成 header 并调用一次但不渲染内容。
func TestDescriptionsExtraNilEmptyAndLastWins(t *testing.T) {
	items := dlLegacyItems()[:3]
	firstCalls, secondCalls := 0, 0
	tt, _ := dlShot(t, ant.Light(), 560, 300, func() {
		ant.Descriptions(items, ant.DescriptionsColumns(2), ant.DescriptionsTitle("账号信息"),
			ant.DescriptionsExtra(func() { firstCalls++; ui.Text("第一额外") }),
			ant.DescriptionsExtra(func() { secondCalls++; ui.Text("第二额外") }))
	})
	defer tt.Close()
	if firstCalls != 0 || secondCalls != 1 {
		t.Errorf("多次 DescriptionsExtra 应只调用最后一个闭包: first=%d second=%d", firstCalls, secondCalls)
	}
	if !tt.HasExactText("第二额外") || tt.HasText("第一额外") {
		t.Errorf("最后一次 extra 内容应为唯一显示: texts=%v", tt.Texts())
	}

	// nil 清除（含前一个非 nil）回旧 title-only 基线。
	baseTT, baseImg := dlShot(t, ant.Light(), 560, 300, func() {
		ant.Descriptions(items, ant.DescriptionsColumns(2), ant.DescriptionsTitle("账号信息"))
	})
	defer baseTT.Close()
	fnCalls := 0
	ttNil, imgNil := dlShot(t, ant.Light(), 560, 300, func() {
		ant.Descriptions(items, ant.DescriptionsColumns(2), ant.DescriptionsTitle("账号信息"),
			ant.DescriptionsExtra(func() { fnCalls++; ui.Text("不应显示") }),
			ant.DescriptionsExtra(nil))
	})
	defer ttNil.Close()
	if !bytes.Equal(baseImg, imgNil) {
		t.Error("Extra(fn) 后传 nil 未逐字节回到旧 title-only 路径")
	}
	if fnCalls != 0 || ttNil.HasText("不应显示") {
		t.Errorf("被 nil 清除的闭包不应调用/显示: calls=%d texts=%v", fnCalls, ttNil.Texts())
	}

	ttRestored, _ := dlShot(t, ant.Light(), 560, 300, func() {
		ant.Descriptions(items, ant.DescriptionsColumns(2), ant.DescriptionsTitle("账号信息"),
			ant.DescriptionsExtra(nil),
			ant.DescriptionsExtra(func() { ui.Text("恢复额外") }))
	})
	defer ttRestored.Close()
	if !ttRestored.HasExactText("恢复额外") {
		t.Error("Extra(nil) 之后再传闭包应恢复额外区")
	}

	// 空闭包：调用一次、无内容/无额外按钮，但走 header 路径（长标题单行）。
	longTitle := "这是一个非常非常长的描述列表标题用于验证单行省略并且不能挤掉右侧的额外操作区"
	emptyCalls := 0
	ttEmpty, _ := dlShot(t, ant.Light(), 320, 300, func() {
		ant.Descriptions(items, ant.DescriptionsColumns(1), ant.DescriptionsTitle(longTitle),
			ant.DescriptionsExtra(func() { emptyCalls++ }))
	})
	defer ttEmpty.Close()
	if emptyCalls != 1 {
		t.Errorf("空闭包仍应在构建时调用一次，实际 %d", emptyCalls)
	}
	emptyTitle := dlRect(t, ttEmpty, longTitle)
	if emptyTitle.H > 25 {
		t.Errorf("空闭包应走 extra header 路径（title 单行）: %+v", emptyTitle)
	}
	if buttons, focusables := vcAccessStats(ttEmpty); buttons != 0 || focusables != 0 {
		t.Errorf("空闭包不应渲染额外按钮/焦点: buttons=%d focusables=%d", buttons, focusables)
	}
}

// TestDescriptionsExtraRTLBuildAndRuntime 覆盖构建期 RTL 与运行期 SetDirection：
// title 与 extra 镜像（LTR extra 靠右、RTL extra 靠左，均保持末位）、宽度/间距不变、
// extra 按钮仍可点击；切回 LTR 后整图像素恢复。
func TestDescriptionsExtraRTLBuildAndRuntime(t *testing.T) {
	items := dlLegacyItems()[:3]
	clicks := 0
	var th *ui.Theme
	build := func() {
		th = ui.Current().Theme()
		ant.Descriptions(items, ant.DescriptionsColumns(2), ant.DescriptionsTitle("账号信息"),
			ant.DescriptionsExtra(func() {
				ant.Button("编辑", ant.ButtonLink(), ant.OnClick(func() { clicks++ }))
			}))
	}
	ttL, _ := dlShot(t, ant.Light(), 560, 300, build)
	defer ttL.Close()
	titleL := dlRect(t, ttL, "账号信息")
	btnL, okL := ttL.AccessByRole(ui.RoleButton, "编辑")
	if !okL {
		t.Fatalf("LTR extra 按钮不可访问: access=%v", ttL.AccessAll())
	}
	dlMustNear(t, "LTR title X", titleL.X, dlPad, 0.8)
	dlMustNear(t, "LTR extra 贴右缘（留出焦点环槽）", btnL.Bounds.X+btnL.Bounds.W, 560-dlPad-exRingGutter(th), 0.8)
	dlMustNear(t, "LTR title↔extra 间距", btnL.Bounds.X-(titleL.X+titleL.W), th.Space(2), 1.0)

	ttR, _ := dlShotDir(t, ant.Light(), ui.RightToLeft, 560, 300, build)
	defer ttR.Close()
	titleR := dlRect(t, ttR, "账号信息")
	btnR, okR := ttR.AccessByRole(ui.RoleButton, "编辑")
	if !okR {
		t.Fatalf("RTL extra 按钮不可访问: access=%v", ttR.AccessAll())
	}
	dlMustNear(t, "RTL extra 贴左缘（留出焦点环槽）", btnR.Bounds.X, dlPad+exRingGutter(th), 0.8)
	dlMustNear(t, "RTL title 贴右缘", titleR.X+titleR.W, 560-dlPad, 0.8)
	dlMustNear(t, "RTL title↔extra 间距", titleR.X-(btnR.Bounds.X+btnR.Bounds.W), th.Space(2), 1.0)
	dlMustNear(t, "RTL 按钮固有宽度与 LTR 一致", btnR.Bounds.W, btnL.Bounds.W, 0.8)
	dlMustNear(t, "RTL title 宽与 LTR 一致", titleR.W, titleL.W, 1.0)
	dlMustNear(t, "RTL title Y 与 LTR 一致", titleR.Y, titleL.Y, 0.8)
	labR := dlRect(t, ttR, "用户名:")
	dlMustNear(t, "RTL 首标签贴右缘", labR.X+labR.W, 560-dlPad, 0.8)
	dlMustNear(t, "RTL 首标签 Y 与 header 顺延", labR.Y, dlPad+btnR.Bounds.H+th.Space(5.5), 1.0)

	// 运行期 LTR→RTL：复用同一 tester，header 镜像并保持按钮可点击。
	tt, imgL := dlShot(t, ant.Light(), 560, 300, build)
	defer tt.Close()
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	tt.Frame()
	tt.Frame()
	titleRT := dlRect(t, tt, "账号信息")
	btnRT, _ := tt.AccessByRole(ui.RoleButton, "编辑")
	dlMustNear(t, "运行期 RTL extra 贴左缘（留出焦点环槽）", btnRT.Bounds.X, dlPad+exRingGutter(th), 0.8)
	dlMustNear(t, "运行期 RTL title 贴右缘", titleRT.X+titleRT.W, 560-dlPad, 0.8)
	dlMustNear(t, "运行期 RTL title↔extra 间距", titleRT.X-(btnRT.Bounds.X+btnRT.Bounds.W), th.Space(2), 1.0)
	tt.SetDirection(ui.LeftToRight)
	tt.Frame()
	tt.Frame()
	tt.Frame()
	if !bytes.Equal(imgL, tt.Image().Pix) {
		t.Error("运行期切回 LTR 后 extra header 布局未恢复初始像素")
	}
	// 交互在 RTL 运行期仍可用（放在像素恢复断言之后，避免 hover/focus 状态影响整图比较）。
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	tt.Frame()
	if err := tt.Click("编辑"); err != nil {
		t.Errorf("运行期 RTL 下 extra 按钮应可点击: %v", err)
	}
	tt.Frame()
	if clicks != 1 {
		t.Errorf("RTL 下点击 extra 应触发自身回调一次: clicks=%d", clicks)
	}
}

// TestDescriptionsExtraThemesAndDensity 覆盖亮/暗 × 标准/紧凑 × 四种布局：
// title 正文色与 extra 调用方 Accent 颜色随主题保留，header/extra 间距与底部
// 间距跟随主题密度，extra 不拉伸贴右缘；亮暗与密度整图互不相同。
func TestDescriptionsExtraThemesAndDensity(t *testing.T) {
	tokens := []struct {
		name  string
		token *ant.AntToken
	}{
		{"light-standard", ant.Light()},
		{"light-compact", ant.Light(ant.WithDensity(ant.Compact))},
		{"dark-standard", ant.Dark()},
		{"dark-compact", ant.Dark(ant.WithDensity(ant.Compact))},
	}
	hashes := map[string]string{}
	for _, lc := range vcLayouts() {
		for _, tk := range tokens {
			name := lc.name + "/" + tk.name
			t.Run(name, func(t *testing.T) {
				items := dlLegacyItems()[:3]
				var th *ui.Theme
				opts := append(lc.options(2), ant.DescriptionsTitle("账号信息"),
					ant.DescriptionsExtra(func() {
						ui.Text("附加A").Style(s.TextColor(th.Accent), s.FontSize(th.FontSize))
						ant.Button("编辑", ant.ButtonLink())
					}))
				tt, img := dlShot(t, tk.token, 560, 360, func() {
					th = ui.Current().Theme()
					ant.Descriptions(items, opts...)
				})
				defer tt.Close()
				hashes[name] = dlHash(img)
				title := dlRect(t, tt, "账号信息")
				extraA := dlRect(t, tt, "附加A")
				btn, ok := tt.AccessByRole(ui.RoleButton, "编辑")
				if !ok {
					t.Fatalf("%s extra 按钮不可访问: access=%v", name, tt.AccessAll())
				}
				dlMustNear(t, name+" extra 文本↔按钮间距 Space(2)", btn.Bounds.X-(extraA.X+extraA.W), th.Space(2), 1.0)
				dlMustNear(t, name+" extra 按钮贴右缘（留出焦点环槽）", btn.Bounds.X+btn.Bounds.W, 560-dlPad-exRingGutter(th), 0.8)
				if btn.Bounds.W < 40 || btn.Bounds.W >= 100 {
					t.Errorf("%s extra 按钮应保持固有宽度: %+v", name, btn.Bounds)
				}
				if !vcRectHasColor(tt, extraA, th.Accent, 45) {
					t.Errorf("%s extra Text Accent 颜色未跟随主题保留: %+v", name, extraA)
				}
				if !vcRectHasColor(tt, title, th.Text, 100) {
					t.Errorf("%s title 正文色未跟随主题: %+v", name, title)
				}
				headerH := btn.Bounds.H
				if title.H > headerH {
					headerH = title.H
				}
				dlMustNear(t, name+" title 垂直居中", title.Y, dlPad+(headerH-title.H)/2, 1.0)
				labName := "用户名"
				if !lc.bordered && !lc.vertical {
					labName = "用户名:"
				}
				lab := dlRect(t, tt, labName)
				wantY := dlPad + headerH + th.Space(5.5)
				if lc.bordered {
					wantY += 1 + th.Space(4)
				}
				dlMustNear(t, name+" header 下首标签 Y（密度/边框）", lab.Y, wantY, 1.5)
				if lc.bordered {
					split := dlOver(th.Surface, internal.SplitColor(th))
					alter := internal.FillAlter(th)
					dlMustPixel(t, tt, dlPad, lab.Y+4, split, name+" 外框左边线跟随主题")
					dlMustPixel(t, tt, lab.X+40, lab.Y-8, alter, name+" 标签底色跟随主题")
				}
				if tt.FrameRequested() {
					t.Errorf("%s 静态 Descriptions 不应请求帧", name)
				}
			})
		}
	}
	for _, lc := range vcLayouts() {
		if hashes[lc.name+"/light-standard"] == hashes[lc.name+"/dark-standard"] {
			t.Errorf("%s 暗色整图与亮色相同（主题未生效）", lc.name)
		}
		if hashes[lc.name+"/light-standard"] == hashes[lc.name+"/light-compact"] {
			t.Errorf("%s 紧凑档整图与标准档相同（密度未生效）", lc.name)
		}
		if hashes[lc.name+"/dark-standard"] == hashes[lc.name+"/dark-compact"] {
			t.Errorf("%s 暗色紧凑档整图与暗色标准档相同（密度未生效）", lc.name)
		}
	}
}

// TestDescriptionsExtraDynamicAndThemeRebuild 覆盖 ui.Dynamic 整 Descriptions 重建：
// mode 0 extra 闭包 / mode 1 空闭包 / mode 2 nil 旧标题路径；切主题/纵向时 extra
// 闭包重新调用、旧节点失效、新节点身份不同且颜色跟随新主题；空闭包单行与 nil
// 换行路径可区分；旧 Value 不显示。
func TestDescriptionsExtraDynamicAndThemeRebuild(t *testing.T) {
	mode := ui.NewSignal(0)
	theme := ui.NewSignal(ant.Light())
	vertical := ui.NewSignal(false)
	items := dlLegacyItems()[:3]
	longTitle := "这是一个非常非常长的描述列表标题用于验证单行省略并且不能挤掉右侧的额外操作区"
	extraCalls := 0
	var nodes []ui.Element
	var builtTheme *ui.Theme
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(dlPad)).Children(func() {
			ui.Dynamic(func() {
				ant.Apply(theme.Get())
				builtTheme = ui.Untrack(ui.Current().Theme)
				opts := []ant.DescriptionsOption{ant.DescriptionsColumns(2), ant.DescriptionsTitle(longTitle)}
				if vertical.Get() {
					opts = append(opts, ant.DescriptionsVertical())
				}
				switch mode.Get() {
				case 0:
					opts = append(opts, ant.DescriptionsExtra(func() {
						extraCalls++
						e := ui.Text("动态额外").Style(s.TextColor(builtTheme.Accent), s.FontSize(builtTheme.FontSize))
						nodes = append(nodes, e)
					}))
				case 1:
					opts = append(opts, ant.DescriptionsExtra(func() { extraCalls++ }))
				case 2:
					opts = append(opts, ant.DescriptionsExtra(nil))
				}
				ant.Descriptions(items, opts...)
			})
		})
	}, 560, 360)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	defer tt.Close()

	if extraCalls != 1 || len(nodes) != 1 || !nodes[0].Valid() {
		t.Fatalf("初始 Dynamic extra 构建异常: calls=%d nodes=%d valid=%v", extraCalls, len(nodes), len(nodes) > 0 && nodes[0].Valid())
	}
	title0 := dlRect(t, tt, longTitle)
	if title0.H > 25 {
		t.Errorf("初始 extra header 下长标题应单行: %+v", title0)
	}
	if !tt.HasExactText("动态额外") {
		t.Errorf("初始 extra 文本缺失: texts=%v", tt.Texts())
	}
	label0 := dlRect(t, tt, "用户名:")
	header0 := title0.H // "动态额外" 文本行高 < 标题行高，header 高由 title 决定。
	dlMustNear(t, "初始 header 下首标签 Y", label0.Y, dlPad+header0+builtTheme.Space(5.5), 1.5)

	// mode 1：空闭包（有 header、无节点、title 单行规则）。
	mode.Set(1)
	tt.Frame()
	tt.Frame()
	if extraCalls != 2 || len(nodes) != 1 || nodes[0].Valid() {
		t.Errorf("空闭包重建计数/旧节点状态异常: calls=%d nodes=%d oldValid=%v", extraCalls, len(nodes), nodes[0].Valid())
	}
	if tt.HasText("动态额外") {
		t.Error("空闭包重建后旧 extra 节点仍显示")
	}
	title1 := dlRect(t, tt, longTitle)
	if title1.H > 25 {
		t.Errorf("空闭包重建后 title 应单行: %+v", title1)
	}
	if title1.W <= title0.W {
		t.Errorf("空闭包释放 extra 槽后 title 应更宽: mode0=%+v mode1=%+v", title0, title1)
	}

	// mode 2：nil 清除 → 旧 title-only 换行路径。
	mode.Set(2)
	tt.Frame()
	tt.Frame()
	if extraCalls != 2 {
		t.Errorf("Extra(nil) 重建不应调用 extra 闭包: calls=%d", extraCalls)
	}
	title2 := dlRect(t, tt, longTitle)
	if title2.H <= title0.H*1.5 {
		t.Errorf("Extra(nil) 重建后应回旧 title-only 换行路径: %+v", title2)
	}

	// 重新开启 extra（新节点）再切纵向 + 暗色主题：闭包重新调用，新节点重新着色。
	mode.Set(0)
	tt.Frame()
	tt.Frame()
	if extraCalls != 3 || len(nodes) != 2 || !nodes[1].Valid() {
		t.Fatalf("重新开启 extra 构建异常: calls=%d nodes=%d valid=%v", extraCalls, len(nodes), len(nodes) > 1 && nodes[1].Valid())
	}
	vertical.Set(true)
	tt.Frame()
	tt.Frame()
	if extraCalls != 4 || len(nodes) != 3 || nodes[1].Valid() || !nodes[2].Valid() {
		t.Errorf("切纵向重建 extra 计数/节点状态异常: calls=%d nodes=%d prevValid=%v newValid=%v", extraCalls, len(nodes), nodes[1].Valid(), nodes[2].Valid())
	}
	lightHash := dlHash(append([]byte(nil), tt.Image().Pix...))
	theme.Set(ant.Dark())
	tt.Frame()
	tt.Frame()
	tt.Frame()
	if extraCalls != 5 || len(nodes) != 4 || nodes[2].Valid() || !nodes[3].Valid() {
		t.Fatalf("切暗色重建 extra 计数/节点状态异常: calls=%d nodes=%d prevValid=%v newValid=%v", extraCalls, len(nodes), nodes[2].Valid(), nodes[3].Valid())
	}
	if builtTheme == nil || !builtTheme.Dark {
		t.Error("暗色重建后构建期主题不是 Dark")
	}
	extra := dlRect(t, tt, "动态额外")
	if !vcRectHasColor(tt, extra, builtTheme.Accent, 45) {
		t.Errorf("暗色重建后 extra 颜色未跟随新主题: %+v", extra)
	}
	if dlHash(tt.Image().Pix) == lightHash {
		t.Error("切暗色主题重建后整图像素未变化")
	}
	dlMustPixel(t, tt, 2, 2, builtTheme.Background, "暗色重建后窗口底色")
	titleD := dlRect(t, tt, longTitle)
	if titleD.H > 25 {
		t.Errorf("纵向+暗色+extra 下长标题应单行: %+v", titleD)
	}
	labD := dlRect(t, tt, "用户名")
	valD := dlRect(t, tt, "张三")
	if !(valD.Y > labD.Y+labD.H) {
		t.Errorf("纵向+extra 下值应在标签下方: label=%+v value=%+v", labD, valD)
	}
	if tt.HasExactText("用户名:") || tt.HasText("用户名:") {
		t.Error("纵向+extra 不应显示冒号")
	}
	if !tt.HasText("动态额外") {
		t.Error("暗色重建后 extra 文本缺失")
	}
	if tt.FrameRequested() {
		t.Error("Dynamic 重建后静态 Descriptions 不应持续请求帧")
	}
}

// TestDescriptionsExtraValueContentCombination 覆盖 Extra 与 ValueContent / Title /
// Columns / Bordered / Vertical / Colon 的组合：四布局 header 一致位于网格上方、
// 自定义值替换旧文本并保留颜色/标签/冒号/网格；Colon(false) 水平生效、vertical
// bordered 下 Colon(false/true) 无差异。
func TestDescriptionsExtraValueContentCombination(t *testing.T) {
	items := []ant.DescriptionItem{
		{Label: "用户名", Value: "旧值甲", ValueContent: vcAccentText("自定义甲")},
		{Label: "手机号", Value: "旧值乙", ValueContent: vcAccentText("自定义乙")},
		{Label: "状态", Value: "已启用"},
	}
	for _, lc := range vcLayouts() {
		t.Run(lc.name, func(t *testing.T) {
			var th *ui.Theme
			opts := append(lc.titled(2), ant.DescriptionsExtra(func() { ant.Button("编辑", ant.ButtonLink()) }))
			tt, _ := dlShot(t, ant.Light(), 560, 360, func() {
				th = ui.Current().Theme()
				ant.Descriptions(items, opts...)
			})
			defer tt.Close()
			title := dlRect(t, tt, "账号信息")
			btn, ok := tt.AccessByRole(ui.RoleButton, "编辑")
			if !ok {
				t.Fatalf("%s extra 按钮不可访问", lc.name)
			}
			dlMustNear(t, lc.name+" extra 贴右缘（留出焦点环槽）", btn.Bounds.X+btn.Bounds.W, 560-dlPad-exRingGutter(th), 0.8)
			dlMustNear(t, lc.name+" title↔extra 间距", btn.Bounds.X-(title.X+title.W), th.Space(2), 1.0)
			if title.H > 25 {
				t.Errorf("%s title 应单行: %+v", lc.name, title)
			}
			headerH := btn.Bounds.H
			dlMustNear(t, lc.name+" title 垂直居中", title.Y, dlPad+(headerH-title.H)/2, 1.0)
			labelName := "用户名"
			if !lc.bordered && !lc.vertical {
				labelName = "用户名:"
			}
			lab := dlRect(t, tt, labelName)
			wantY := dlPad + headerH + th.Space(5.5)
			if lc.bordered {
				wantY += 1 + th.Space(4)
			}
			dlMustNear(t, lc.name+" ValueContent+extra 首标签 Y", lab.Y, wantY, 1.5)
			for _, old := range []string{"旧值甲", "旧值乙"} {
				if tt.HasText(old) {
					t.Errorf("%s 有效 ValueContent 下旧 Value %q 仍显示", lc.name, old)
				}
			}
			for _, want := range []string{"自定义甲", "自定义乙", "已启用"} {
				if !tt.HasExactText(want) {
					t.Errorf("%s 缺少文本 %q: texts=%v", lc.name, want, tt.Texts())
				}
			}
			for _, want := range []string{"自定义甲", "自定义乙"} {
				if !vcRectHasColor(tt, dlRect(t, tt, want), th.Accent, 45) {
					t.Errorf("%s %q Accent 颜色未保留", lc.name, want)
				}
			}
			switch {
			case lc.bordered || lc.vertical:
				if tt.HasExactText("用户名:") || tt.HasText("用户名:") {
					t.Errorf("%s bordered/vertical 不应显示冒号", lc.name)
				}
			default:
				if !tt.HasExactText("用户名:") {
					t.Errorf("%s 非边框水平默认应保留冒号", lc.name)
				}
			}
			if lc.bordered {
				split := dlOver(th.Surface, internal.SplitColor(th))
				alter := internal.FillAlter(th)
				dlMustPixel(t, tt, dlPad, lab.Y+4, split, lc.name+" 外框左边线")
				dlMustPixel(t, tt, lab.X+40, lab.Y-8, alter, lc.name+" 标签底色")
			}
		})
	}

	t.Run("colon-false-horizontal", func(t *testing.T) {
		var th *ui.Theme
		tt, _ := dlShot(t, ant.Light(), 560, 360, func() {
			th = ui.Current().Theme()
			ant.Descriptions(items, ant.DescriptionsColumns(2), ant.DescriptionsTitle("账号信息"),
				ant.DescriptionsColon(false), ant.DescriptionsExtra(func() { ant.Button("编辑", ant.ButtonLink()) }))
		})
		defer tt.Close()
		if tt.HasExactText("用户名:") || tt.HasText("用户名:") {
			t.Error("Colon(false)+Extra 不应显示冒号")
		}
		if !tt.HasExactText("用户名") || !tt.HasExactText("自定义甲") {
			t.Error("Colon(false)+Extra 下标签/自定义值缺失")
		}
		title := dlRect(t, tt, "账号信息")
		btn, _ := tt.AccessByRole(ui.RoleButton, "编辑")
		dlMustNear(t, "Colon(false)+Extra title↔extra 间距", btn.Bounds.X-(title.X+title.W), th.Space(2), 1.0)
		lab := dlRect(t, tt, "用户名")
		dlMustNear(t, "Colon(false)+Extra 首标签 Y", lab.Y, dlPad+btn.Bounds.H+th.Space(5.5), 1.5)
	})

	t.Run("vertical-bordered-colon-ignored", func(t *testing.T) {
		optsFalse := append(vcLayouts()[3].options(2), ant.DescriptionsTitle("账号信息"), ant.DescriptionsColon(false),
			ant.DescriptionsExtra(func() { ant.Button("编辑", ant.ButtonLink()) }))
		optsTrue := append(vcLayouts()[3].options(2), ant.DescriptionsTitle("账号信息"), ant.DescriptionsColon(true),
			ant.DescriptionsExtra(func() { ant.Button("编辑", ant.ButtonLink()) }))
		var th *ui.Theme
		ttFalse, imgFalse := dlShot(t, ant.Light(), 560, 360, func() {
			th = ui.Current().Theme()
			ant.Descriptions(items, optsFalse...)
		})
		defer ttFalse.Close()
		ttTrue, imgTrue := dlShot(t, ant.Light(), 560, 360, func() {
			ant.Descriptions(items, optsTrue...)
		})
		defer ttTrue.Close()
		if !bytes.Equal(imgFalse, imgTrue) {
			t.Error("vertical+bordered+Extra 下 Colon(false/true) 整图不同")
		}
		if ttFalse.HasExactText("用户名:") || ttFalse.HasText("用户名:") {
			t.Error("vertical+bordered+Extra 不应显示冒号")
		}
		if !ttFalse.HasExactText("自定义甲") || !ttFalse.HasExactText("已启用") {
			t.Error("vertical+bordered+Extra 下自定义/回退值缺失")
		}
		lab := dlRect(t, ttFalse, "用户名")
		val := dlRect(t, ttFalse, "自定义甲")
		if !(val.Y > lab.Y+lab.H) {
			t.Errorf("vertical+bordered+Extra 值应在标签下方: label=%+v value=%+v", lab, val)
		}
		btn, _ := ttFalse.AccessByRole(ui.RoleButton, "编辑")
		title := dlRect(t, ttFalse, "账号信息")
		dlMustNear(t, "vertical+bordered+Extra title X", title.X, dlPad, 0.8)
		dlMustNear(t, "vertical+bordered+Extra title 垂直居中", title.Y, dlPad+(btn.Bounds.H-title.H)/2, 1.0)
		dlMustNear(t, "vertical+bordered+Extra 首标签 Y", lab.Y, btn.Bounds.Y+btn.Bounds.H+th.Space(5.5)+1+th.Space(4), 1.5)
		dlMustNear(t, "vertical+bordered+Extra extra 贴右缘（留出焦点环槽）", btn.Bounds.X+btn.Bounds.W, 560-dlPad-exRingGutter(th), 0.8)
	})
}

// TestDescriptionsExtraResizeReflow 覆盖动态宽度：640→320→640 时 header 重排，
// 长标题在窄窗保持单行省略、extra 按钮保持固有宽度贴右缘不溢出/不重叠，网格
// 随 header 顺延；Resize 在 MyGo 是纯重排（extra 闭包不重新调用），回宽后整图
// 像素/位置恢复。
func TestDescriptionsExtraResizeReflow(t *testing.T) {
	items := dlLegacyItems()[:3]
	longTitle := "这是一个非常非常长的描述列表标题用于验证单行省略并且不能挤掉右侧的额外操作区"
	calls := 0
	var th *ui.Theme
	tt, imgWide := dlShot(t, ant.Light(), 640, 360, func() {
		th = ui.Current().Theme()
		ant.Descriptions(items, ant.DescriptionsColumns(2), ant.DescriptionsTitle(longTitle),
			ant.DescriptionsExtra(func() {
				calls++
				ant.Button("编辑", ant.ButtonLink())
			}))
	})
	defer tt.Close()
	if calls != 1 {
		t.Fatalf("初始构建应调用 extra 闭包一次，实际 %d", calls)
	}
	wideTitle := dlRect(t, tt, longTitle)
	wideBtn, okW := tt.AccessByRole(ui.RoleButton, "编辑")
	if !okW {
		t.Fatalf("宽窗 extra 按钮不可访问")
	}
	dlMustNear(t, "宽窗 extra 贴右缘（留出焦点环槽）", wideBtn.Bounds.X+wideBtn.Bounds.W, 640-dlPad-exRingGutter(th), 0.8)
	wideLab := dlRect(t, tt, "用户名:")
	dlMustNear(t, "宽窗首标签 Y", wideLab.Y, dlPad+wideBtn.Bounds.H+22, 1.0)
	if wideTitle.H > 25 {
		t.Errorf("宽窗 title 应单行: %+v", wideTitle)
	}

	tt.Resize(320, 360)
	tt.Frame()
	tt.Frame()
	if calls != 1 {
		t.Errorf("Resize 纯重排不应重新调用 extra 闭包: calls=%d", calls)
	}
	narrowTitle := dlRect(t, tt, longTitle)
	narrowBtn, okN := tt.AccessByRole(ui.RoleButton, "编辑")
	if !okN {
		t.Fatalf("窄窗 extra 按钮不可访问")
	}
	if narrowTitle.H > 25 {
		t.Errorf("窄窗 title 应保持单行: %+v", narrowTitle)
	}
	if narrowTitle.W >= wideTitle.W {
		t.Errorf("窄窗 title 应被 extra 压窄: wide=%+v narrow=%+v", wideTitle, narrowTitle)
	}
	dlInside(t, narrowTitle, 320, 360, "Resize 窄窗 title")
	dlMustNear(t, "Resize 窄窗 extra 贴右缘（留出焦点环槽）", narrowBtn.Bounds.X+narrowBtn.Bounds.W, 320-dlPad-exRingGutter(th), 0.8)
	dlMustNear(t, "Resize 窄窗 title↔extra 间距", narrowBtn.Bounds.X-(narrowTitle.X+narrowTitle.W), 8, 1.0)
	if narrowTitle.X+narrowTitle.W > narrowBtn.Bounds.X+0.5 {
		t.Errorf("Resize 窄窗 title 与 extra 重叠: title=%+v button=%+v", narrowTitle, narrowBtn.Bounds)
	}
	dlMustNear(t, "Resize 窄窗首标签 Y 仍由 header 顺延", dlRect(t, tt, "用户名:").Y, dlPad+narrowBtn.Bounds.H+22, 1.0)
	dlMustNear(t, "Resize 窄窗按钮宽不变", narrowBtn.Bounds.W, wideBtn.Bounds.W, 0.8)

	tt.Resize(640, 360)
	tt.Frame()
	tt.Frame()
	if calls != 1 {
		t.Errorf("Resize 回宽不应重新调用 extra 闭包: calls=%d", calls)
	}
	if !bytes.Equal(imgWide, tt.Image().Pix) {
		t.Error("Resize 回宽后 extra header 整图未恢复初始像素")
	}
	backTitle := dlRect(t, tt, longTitle)
	backBtn, _ := tt.AccessByRole(ui.RoleButton, "编辑")
	dlMustNear(t, "Resize 回宽 title X", backTitle.X, wideTitle.X, 0.8)
	dlMustNear(t, "Resize 回宽 title W", backTitle.W, wideTitle.W, 0.8)
	dlMustNear(t, "Resize 回宽按钮 X", backBtn.Bounds.X, wideBtn.Bounds.X, 0.8)
}

// TestDescriptionsExtraAccessibilityAndNoAutoRole 覆盖读屏契约：extra 不自动
// 添加 Role/Description/LabelledBy/焦点；Button 仅以自身语义进入，Text 按 MyGo
// 自然静态文本可访问；title 与标签/值仍可访问；无 extra 时无按钮/焦点停靠。
func TestDescriptionsExtraAccessibilityAndNoAutoRole(t *testing.T) {
	items := dlLegacyItems()[:3]
	// 无 extra：0 按钮 / 0 焦点停靠。
	baseTT, _ := dlShot(t, ant.Light(), 560, 300, func() {
		ant.Descriptions(items, ant.DescriptionsColumns(2), ant.DescriptionsTitle("账号信息"))
	})
	defer baseTT.Close()
	if buttons, focusables := vcAccessStats(baseTT); buttons != 0 || focusables != 0 {
		t.Errorf("无 extra 的 Descriptions 不应有按钮/焦点停靠: buttons=%d focusables=%d", buttons, focusables)
	}

	// extra 为 Button：仅调用方按钮以自身名称/可聚焦进入，Description/DescribedBy 为空。
	tt, _ := dlShot(t, ant.Light(), 560, 300, func() {
		ant.Descriptions(items, ant.DescriptionsColumns(2), ant.DescriptionsTitle("账号信息"),
			ant.DescriptionsExtra(func() { ant.Button("编辑", ant.ButtonLink()) }))
	})
	defer tt.Close()
	btn, ok := tt.AccessByRole(ui.RoleButton, "编辑")
	if !ok {
		t.Fatalf("extra 按钮未进入可达树: access=%v", tt.AccessAll())
	}
	if btn.Name != "编辑" || !btn.Focusable {
		t.Errorf("extra 按钮应以自身名称/可聚焦暴露: %+v", btn)
	}
	if btn.Description != "" || len(btn.DescribedBy) != 0 {
		t.Errorf("extra 按钮不应自动获得 Description/DescribedBy: %+v", btn)
	}
	if buttons, focusables := vcAccessStats(tt); buttons != 1 || focusables != 1 {
		t.Errorf("extra 只应有调用方一个按钮/焦点停靠: buttons=%d focusables=%d", buttons, focusables)
	}
	for _, name := range []string{"账号信息", "用户名:", "张三", "手机号:", "13800000000"} {
		info, ok := tt.AccessNamed(name)
		if !ok {
			t.Errorf("extra 存在时 %q 仍应可访问: access=%v", name, tt.AccessAll())
			continue
		}
		if info.Description != "" || len(info.DescribedBy) != 0 {
			t.Errorf("%q 不应因 extra 获得 Description/DescribedBy: %+v", name, info)
		}
	}
	if err := tt.Focus("编辑"); err != nil || !tt.Focused("编辑") {
		t.Errorf("extra 按钮应可按名称聚焦: err=%v focused=%v", err, tt.Focused("编辑"))
	}

	// extra 为 Text：自然静态文本可访问，不加任何角色/按钮/焦点；标签值保持几何分离。
	ttText, _ := dlShot(t, ant.Light(), 560, 300, func() {
		ant.Descriptions(items, ant.DescriptionsColumns(2), ant.DescriptionsTitle("账号信息"),
			ant.DescriptionsExtra(func() { ui.Text("附加文本") }))
	})
	defer ttText.Close()
	extraInfo, ok := ttText.AccessNamed("附加文本")
	if !ok {
		t.Fatalf("extra 文本未按自身文本进入可达树: access=%v", ttText.AccessAll())
	}
	if extraInfo.Description != "" || len(extraInfo.DescribedBy) != 0 {
		t.Errorf("extra 文本不应获得自动 Description/DescribedBy: %+v", extraInfo)
	}
	if buttons, focusables := vcAccessStats(ttText); buttons != 0 || focusables != 0 {
		t.Errorf("extra 纯文本不应新增按钮/焦点停靠: buttons=%d focusables=%d", buttons, focusables)
	}
	extraRect := dlRect(t, ttText, "附加文本")
	lab := dlRect(t, ttText, "用户名:")
	if extraRect.Y+extraRect.H >= lab.Y {
		t.Errorf("extra 文本不应进入标签/值槽区域: extra=%+v label=%+v", extraRect, lab)
	}
	if extraRect.X < 560-dlPad-160 {
		t.Errorf("extra 文本应在 header 末端靠右: %+v", extraRect)
	}
}

// exRegionHasNonBg 在给定像素区域寻找与 bg 不同的像素（容差 2，避开内容/边线
// 抗锯齿边界）；用于验证 header 不把 extra/标题画到内容区外。
func exRegionHasNonBg(tt *ui.Tester, x0, x1, y0, y1 int, bg s.Color) bool {
	img := tt.Image()
	b := img.Bounds()
	if x0 < b.Min.X {
		x0 = b.Min.X
	}
	if x1 > b.Max.X {
		x1 = b.Max.X
	}
	if y0 < b.Min.Y {
		y0 = b.Min.Y
	}
	if y1 > b.Max.Y {
		y1 = b.Max.Y
	}
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			c := img.RGBAAt(x, y)
			if !dlNearColor([4]uint8{c.R, c.G, c.B, c.A}, bg, 2) {
				return true
			}
		}
	}
	return false
}

// exMarginHasNonBg 检查窗口左右 24px 外边距带（header 高度范围内）是否有内容被
// 画到内容区之外；内容区右缘像素本身（x=width-24）不计入。
func exMarginHasNonBg(tt *ui.Tester, width float32, yBottom int, bg s.Color) bool {
	if exRegionHasNonBg(tt, 0, dlPad, 0, yBottom, bg) {
		return true
	}
	return exRegionHasNonBg(tt, int(width-dlPad)+1, int(width), 0, yBottom, bg)
}

// TestDescriptionsExtraWideContentStaysInHeader 锁定 R20-02 修复：320/560 宽 ×
// 超长短静态 Text（重复长句）/ 超长 Button（中英混合）/ 多个长 Button × 有标题 /
// 仅 extra 的 header 总内容（title + 间距 + extra）都留在内容区内；有标题时
// title 保留正宽（MinWidth Space(6)，单行省略）且与 extra 不重叠；extra 在槽内
// 折行或按槽边界裁剪（具名按钮 Access 边界被裁剪到槽内），内容区外像素干净，
// 下一网格首标签按 header 高度 + Space(5.5) 顺延。RTL 构建期与运行期 SetDirection
// 同样不越界，切回 LTR 后整图像素恢复。
func TestDescriptionsExtraWideContentStaysInHeader(t *testing.T) {
	longText := strings.Repeat("超长额外说明", 10)
	longButton := "导出订单并同步到 ERP 系统（含全部明细）"
	longButton2 := "再次导出订单并同步到 ERP 系统（含全部明细）"
	titleText := "订单详情"
	items := dlLegacyItems()[:3]
	cases := []struct {
		name    string
		text    string
		buttons []string
		primary bool
	}{
		{"long-text", longText, nil, false},
		{"long-button", "", []string{longButton}, false},
		{"long-button-primary", "", []string{longButton}, true},
		{"multi-long-buttons", "", []string{longButton, longButton2}, false},
	}
	for _, width := range []float32{320, 560} {
		for _, withTitle := range []bool{true, false} {
			for _, tc := range cases {
				withTitle := withTitle
				width := width
				t.Run(fmt.Sprintf("%s/%s/title=%v/w=%v",
					"ltr", tc.name, withTitle, width), func(t *testing.T) {
					opts := []ant.DescriptionsOption{ant.DescriptionsColumns(2)}
					if withTitle {
						opts = append(opts, ant.DescriptionsTitle(titleText))
					}
					opts = append(opts, ant.DescriptionsExtra(func() {
						if tc.text != "" {
							ui.Text(tc.text)
							return
						}
						for i, label := range tc.buttons {
							if i == 0 && tc.primary {
								ant.Button(label, ant.Primary())
							} else {
								ant.Button(label)
							}
						}
					}))
					var th *ui.Theme
					tt, _ := dlShot(t, ant.Light(), width, 420, func() {
						th = ui.Current().Theme()
						ant.Descriptions(items, opts...)
					})
					defer tt.Close()

					var title ui.Rect
					headerBottom := float32(0)
					if withTitle {
						if !tt.HasExactText(titleText) {
							t.Errorf("有标题场景缺少标题文本: texts=%v", tt.Texts())
						}
						title = dlRect(t, tt, titleText)
						dlInside(t, title, width, 420, "宽 extra 标题")
						if title.W <= 0 || title.W < th.Space(6)-0.5 {
							t.Errorf("超宽 extra 下标题应保留正宽（至少 Space(6)=%v）: %+v", th.Space(6), title)
						}
						if title.H > 25 {
							t.Errorf("超宽 extra 下标题应保持单行: %+v", title)
						}
						headerBottom = title.Y + title.H
					} else if tt.HasText(titleText) {
						t.Error("仅 extra（无标题）场景不应出现标题文本")
					}

					if tc.text != "" {
						extra := dlRect(t, tt, tc.text)
						dlInside(t, extra, width, 420, "长 Text extra")
						if extra.Y+extra.H > headerBottom {
							headerBottom = extra.Y + extra.H
						}
						if withTitle {
							dlMustNear(t, "标题↔长 Text 间距 Space(2)", extra.X-(title.X+title.W), th.Space(2), 0.9)
							if extra.X+0.5 < title.X+title.W {
								t.Errorf("标题与长 Text 重叠: title=%+v extra=%+v", title, extra)
							}
						}
					} else {
						rows := map[int]bool{}
						for _, label := range tc.buttons {
							btn, ok := tt.AccessByRole(ui.RoleButton, label)
							if !ok {
								t.Fatalf("长 extra 按钮 %q 不可访问: access=%v", label, tt.AccessAll())
							}
							dlInside(t, btn.Bounds, width, 420, "长 extra 按钮 "+label)
							if btn.Bounds.W < 200 || btn.Bounds.W > width-2*dlPad+0.5 {
								t.Errorf("长 Button 宽度异常（应保持固有宽度并在槽内裁剪）: %+v width=%v", btn.Bounds, width)
							}
							if btn.Description != "" || len(btn.DescribedBy) != 0 {
								t.Errorf("长 extra 按钮不应自动获得 Description/DescribedBy: %+v", btn)
							}
							rows[int(btn.Bounds.Y)] = true
							if btn.Bounds.Y+btn.Bounds.H > headerBottom {
								headerBottom = btn.Bounds.Y + btn.Bounds.H
							}
							if withTitle {
								dlMustNear(t, "标题↔长 Button 间距 Space(2)", btn.Bounds.X-(title.X+title.W), th.Space(2), 0.9)
								if btn.Bounds.X+0.5 < title.X+title.W {
									t.Errorf("标题与长 Button 重叠: title=%+v button=%+v", title, btn.Bounds)
								}
							}
						}
						if len(tc.buttons) > 1 && len(rows) < 2 {
							t.Errorf("多个长 Button 应在 extra 槽内折成多行，实际 Y 行=%v", rows)
						}
					}
					if headerBottom <= dlPad {
						t.Fatalf("未测得 header 内容底: title=%+v texts=%v", title, tt.Texts())
					}
					lab := dlRect(t, tt, "用户名:")
					dlMustNear(t, "超宽 extra 后首标签 Y=header 底+Space(5.5)", lab.Y, headerBottom+th.Space(5.5), 1.2)
					if withTitle {
						dlMustNear(t, "超宽 extra 下标题垂直居中", title.Y, dlPad+(headerBottom-dlPad-title.H)/2, 1.2)
					}
					// content 外左右 24px 外边距带（header 高度范围）必须全是背景色，
					// 即标题与 extra 的裁剪都不会在内容区外留下任何按钮/文字像素。
					if exMarginHasNonBg(tt, width, int(headerBottom)+2, th.Background) {
						t.Errorf("超宽 extra 有像素画到内容区外（左右外边距带）: headerBottom=%v", headerBottom)
					}
					if !exRegionHasNonBg(tt, dlPad, int(width-dlPad)+1, 0, int(headerBottom)+1, th.Background) {
						t.Error("header 内容区带内未检测到绘制像素（内容未渲染？）")
					}
				})
			}
		}
	}

	// RTL：构建期 RTL 与运行期 LTR→RTL→LTR，长 Text / 长 Button / 多长按钮 ×
	// 有标题 / 仅 extra × 320/560 均不越界、不压掉标题、不重叠、网格顺延正确，
	// 运行期几何与构建期一致，切回 LTR 整图像素恢复。
	for _, width := range []float32{320, 560} {
		for _, withTitle := range []bool{true, false} {
			for _, tc := range cases {
				withTitle := withTitle
				width := width
				t.Run(fmt.Sprintf("%s/%s/title=%v/w=%v",
					"rtl", tc.name, withTitle, width), func(t *testing.T) {
					opts := []ant.DescriptionsOption{ant.DescriptionsColumns(2)}
					if withTitle {
						opts = append(opts, ant.DescriptionsTitle(titleText))
					}
					opts = append(opts, ant.DescriptionsExtra(func() {
						if tc.text != "" {
							ui.Text(tc.text)
							return
						}
						for i, label := range tc.buttons {
							if i == 0 && tc.primary {
								ant.Button(label, ant.Primary())
							} else {
								ant.Button(label)
							}
						}
					}))
					var th, thRun *ui.Theme
					ttR, _ := dlShotDir(t, ant.Light(), ui.RightToLeft, width, 420, func() {
						th = ui.Current().Theme()
						ant.Descriptions(items, opts...)
					})
					check := func(stage string, tt *ui.Tester, bg *ui.Theme) (ui.Rect, map[string]ui.Rect, ui.Rect) {
						t.Helper()
						title := ui.Rect{}
						headerBottom := float32(0)
						if withTitle {
							title = dlRect(t, tt, titleText)
							dlInside(t, title, width, 420, stage+" RTL 标题")
							if title.W <= 0 || title.W < bg.Space(6)-0.5 {
								t.Errorf("%s RTL 标题应保留正宽（至少 Space(6)）: %+v", stage, title)
							}
							if title.H > 25 {
								t.Errorf("%s RTL 标题应保持单行: %+v", stage, title)
							}
							dlMustNear(t, stage+" RTL 标题贴右内容缘", title.X+title.W, width-dlPad, 0.9)
							headerBottom = title.Y + title.H
						} else if tt.HasText(titleText) {
							t.Errorf("%s RTL 仅 extra 不应出现标题", stage)
						}
						btnRects := map[string]ui.Rect{}
						var textRect ui.Rect
						if tc.text != "" {
							extra := dlRect(t, tt, tc.text)
							dlInside(t, extra, width, 420, stage+" RTL 长 Text extra")
							textRect = extra
							if extra.Y+extra.H > headerBottom {
								headerBottom = extra.Y + extra.H
							}
							if withTitle {
								dlMustNear(t, stage+" RTL 标题↔长 Text 间距 Space(2)", title.X-(extra.X+extra.W), bg.Space(2), 0.9)
								if extra.X+extra.W+0.5 > title.X {
									t.Errorf("%s RTL 标题与长 Text 重叠: title=%+v extra=%+v", stage, title, extra)
								}
							}
						} else {
							rows := map[int]bool{}
							for _, label := range tc.buttons {
								btn, ok := tt.AccessByRole(ui.RoleButton, label)
								if !ok {
									t.Fatalf("%s RTL 长 extra 按钮 %q 不可访问: access=%v", stage, label, tt.AccessAll())
								}
								dlInside(t, btn.Bounds, width, 420, stage+" RTL 长 Button "+label)
								if btn.Bounds.W < 200 || btn.Bounds.W > width-2*dlPad+0.5 {
									t.Errorf("%s RTL 长 Button 宽度异常: %+v width=%v", stage, btn.Bounds, width)
								}
								btnRects[label] = btn.Bounds
								rows[int(btn.Bounds.Y)] = true
								if btn.Bounds.Y+btn.Bounds.H > headerBottom {
									headerBottom = btn.Bounds.Y + btn.Bounds.H
								}
								if withTitle {
									dlMustNear(t, stage+" RTL 标题↔长 Button 间距 Space(2)", title.X-(btn.Bounds.X+btn.Bounds.W), bg.Space(2), 0.9)
									if btn.Bounds.X+btn.Bounds.W+0.5 > title.X {
										t.Errorf("%s RTL 标题与长 Button 重叠: title=%+v button=%+v", stage, title, btn.Bounds)
									}
								}
							}
							if len(tc.buttons) > 1 && len(rows) < 2 {
								t.Errorf("%s RTL 多个长 Button 应折成多行，实际 Y=%v", stage, rows)
							}
						}
						if headerBottom <= dlPad {
							t.Fatalf("%s RTL 未测得 header 内容底", stage)
						}
						lab := dlRect(t, tt, "用户名:")
						dlMustNear(t, stage+" RTL 超宽 extra 后首标签 Y", lab.Y, headerBottom+bg.Space(5.5), 1.2)
						if withTitle {
							dlMustNear(t, stage+" RTL 标题垂直居中", title.Y, dlPad+(headerBottom-dlPad-title.H)/2, 1.2)
						}
						if exMarginHasNonBg(tt, width, int(headerBottom)+2, bg.Background) {
							t.Errorf("%s RTL 超宽 extra 有像素画到内容区外", stage)
						}
						return title, btnRects, textRect
					}
					titleBuild, btnsBuild, textBuild := check("构建期", ttR, th)
					ttR.Close()

					// 运行期：同一 LTR 视图切到 RTL，几何与构建期一致；再切回整图恢复。
					ttLive, imgL := dlShot(t, ant.Light(), width, 420, func() {
						thRun = ui.Current().Theme()
						ant.Descriptions(items, opts...)
					})
					defer ttLive.Close()
					ttLive.SetDirection(ui.RightToLeft)
					ttLive.Frame()
					ttLive.Frame()
					ttLive.Frame()
					titleRun, btnsRun, textRun := check("运行期", ttLive, thRun)
					if withTitle {
						dlMustNear(t, "运行期 RTL 标题 X 与构建期一致", titleRun.X, titleBuild.X, 0.9)
						dlMustNear(t, "运行期 RTL 标题 Y 与构建期一致", titleRun.Y, titleBuild.Y, 0.9)
						dlMustNear(t, "运行期 RTL 标题 W 与构建期一致", titleRun.W, titleBuild.W, 0.9)
					}
					if tc.text != "" {
						dlMustNear(t, "运行期 RTL 长 Text X 与构建期一致", textRun.X, textBuild.X, 0.9)
						dlMustNear(t, "运行期 RTL 长 Text Y 与构建期一致", textRun.Y, textBuild.Y, 0.9)
						dlMustNear(t, "运行期 RTL 长 Text W 与构建期一致", textRun.W, textBuild.W, 0.9)
					}
					for label, br := range btnsBuild {
						rr, ok := btnsRun[label]
						if !ok {
							t.Errorf("运行期 RTL 缺少按钮 %q", label)
							continue
						}
						dlMustNear(t, "运行期 RTL 按钮 X 与构建期 "+label, rr.X, br.X, 0.9)
						dlMustNear(t, "运行期 RTL 按钮 Y 与构建期 "+label, rr.Y, br.Y, 0.9)
						dlMustNear(t, "运行期 RTL 按钮 W 与构建期 "+label, rr.W, br.W, 0.9)
					}
					ttLive.SetDirection(ui.LeftToRight)
					ttLive.Frame()
					ttLive.Frame()
					ttLive.Frame()
					if !bytes.Equal(imgL, ttLive.Image().Pix) {
						t.Error("RTL→LTR 切回后超宽 extra header 整图像素未恢复")
					}
				})
			}
		}
	}
}

type exFocusStats struct {
	Rect       ui.Rect
	Inside     int
	Outside    int
	Sides      [4]int // 左 / 右 / 上 / 下（按 x 优先归类，角计入左右）
	ColorSides [4]int // 与主题 Focus 色接近的像素
}

// exFocusStatsOf 在目标节点 rect 外扩 6 DIP 的带内统计聚焦前/后差异像素
// （focusNow=true），以及带内与主题 Focus 色接近的像素（四边分别计数）。focusNow=false
// 用于已聚焦状态下切换方向后的环颜色复测（只统计 Focus 色，不依赖聚焦前基线）。
func exFocusStatsOf(t *testing.T, tt *ui.Tester, role ui.AccessRole, name string, focusColor s.Color, focusNow bool) exFocusStats {
	t.Helper()
	node, ok := tt.AccessByRole(role, name)
	if !ok {
		t.Fatalf("未找到可聚焦节点 %q: access=%v", name, tt.AccessAll())
	}
	st := exFocusStats{Rect: node.Bounds}
	before := append([]byte(nil), tt.Image().Pix...)
	if focusNow {
		if err := tt.Focus(name); err != nil {
			t.Fatalf("聚焦 %q 失败: %v", name, err)
		}
		tt.Frame()
		tt.Frame()
	}
	img := tt.Image()
	after := img.Pix
	b := img.Bounds()
	r := st.Rect
	x0, x1 := int(r.X)-6, int(r.X+r.W)+7
	y0, y1 := int(r.Y)-6, int(r.Y+r.H)+7
	for y := y0; y < y1; y++ {
		if y < b.Min.Y || y >= b.Max.Y {
			continue
		}
		for x := x0; x < x1; x++ {
			if x < b.Min.X || x >= b.Max.X {
				continue
			}
			inX := float32(x) >= r.X && float32(x) < r.X+r.W
			inY := float32(y) >= r.Y && float32(y) < r.Y+r.H
			if inX && inY {
				if focusNow {
					i := (y*b.Dx() + x) * 4
					if before[i] != after[i] || before[i+1] != after[i+1] || before[i+2] != after[i+2] || before[i+3] != after[i+3] {
						st.Inside++
					}
				}
				continue
			}
			if focusNow {
				i := (y*b.Dx() + x) * 4
				if before[i] != after[i] || before[i+1] != after[i+1] || before[i+2] != after[i+2] || before[i+3] != after[i+3] {
					st.Outside++
					st.Sides[exFocusSide(x, y, r)]++
				}
			}
			c := img.RGBAAt(x, y)
			if dlNearColor([4]uint8{c.R, c.G, c.B, c.A}, focusColor, 8) {
				st.ColorSides[exFocusSide(x, y, r)]++
			}
		}
	}
	return st
}

func exFocusSide(x, y int, r ui.Rect) int {
	fx, fy := float32(x), float32(y)
	switch {
	case fx < r.X:
		return 0
	case fx >= r.X+r.W:
		return 1
	case fy < r.Y:
		return 2
	default:
		return 3
	}
}

func exMustFocusSides(t *testing.T, what string, st exFocusStats) {
	t.Helper()
	if st.Outside <= 0 {
		t.Errorf("%s 聚焦前后 rect 外无差异像素（焦点环被裁剪）: %+v", what, st)
	}
	for i, name := range []string{"左", "右", "上", "下"} {
		if st.Sides[i] <= 0 {
			t.Errorf("%s 焦点环 %s 边无差异像素: stats=%+v", what, name, st)
		}
		if st.ColorSides[i] <= 0 {
			t.Errorf("%s 焦点环 %s 边无主题 Focus 色像素: stats=%+v", what, name, st)
		}
	}
}

func exMustMatchFocusRef(t *testing.T, what string, got, ref exFocusStats) {
	t.Helper()
	if got.Outside != ref.Outside || got.Sides != ref.Sides || got.ColorSides != ref.ColorSides || got.Inside != ref.Inside {
		t.Errorf("%s 焦点环统计与独立参照不一致:\n got=%+v\n ref=%+v", what, got, ref)
	}
}

// exFocusReference 在同主题/同密度下渲染独立 ButtonLink / Button / Link 参照，
// 用同一 exFocusStatsOf 统计完整焦点环基线。
func exFocusReference(t *testing.T, token *ant.AntToken, kind string) exFocusStats {
	t.Helper()
	var th *ui.Theme
	tt := ui.NewTester(func() {
		ant.Apply(token)
		th = ui.Current().Theme()
		ui.Column().Style(s.Width(s.Fill), s.Padding(dlPad)).Children(func() {
			switch kind {
			case "buttonlink":
				ant.Button("编辑", ant.ButtonLink())
			case "button":
				ant.Button("刷新")
			case "link":
				// 放入 Row 保持自然宽度（与 extra 槽内不拉伸的节点同宽）。
				ui.Row().Children(func() { ant.Link("文档", "https://example.com") })
			}
		})
	}, 320, 160)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	role, name := ui.RoleButton, "编辑"
	switch kind {
	case "button":
		name = "刷新"
	case "link":
		role, name = ui.RoleLink, "文档"
	}
	st := exFocusStatsOf(t, tt, role, name, th.Focus, true)
	tt.Close()
	return st
}

// TestDescriptionsExtraFocusRingVisible 锁定 R21-01 修复：extra 槽四边为 MyGo
// 焦点环预留 t.FocusRingOffset+t.FocusRingWidth 的透明环槽，槽边仍停在内容区
// 末端，因而不裁剪任何正常 fit 的 Button / ButtonLink / Link 的四边焦点环。
// ButtonLink「编辑」与 ant.Link「文档」在标准/紧凑、亮/暗、LTR/RTL 构建与运行期
// 外扩 6 DIP 的像素差异、四边计数与 Focus 色计数均与独立参照完全一致；默认
// Button「刷新」因小数像素相位差与独立参照总差异在 ±15% 内且四边均有环颜色。
// 320/560 × 有标题/仅 extra 的几何仍守住“内容缘 − 环槽宽”，R20-02 宽内容回归
// TestDescriptionsExtraWideContentStaysInHeader 同时继续通过（长 Button 仍在
// 内容区边缘/Access 被裁，无内容区外像素）。
func TestDescriptionsExtraFocusRingVisible(t *testing.T) {
	titleText := "订单详情"
	items := dlLegacyItems()[:3]
	tokens := []struct {
		name  string
		token *ant.AntToken
		light bool
	}{
		{"light-standard", ant.Light(), true},
		{"light-compact", ant.Light(ant.WithDensity(ant.Compact)), true},
		{"dark-standard", ant.Dark(), false},
		{"dark-compact", ant.Dark(ant.WithDensity(ant.Compact)), false},
	}
	refs := map[string]exFocusStats{}
	for _, tk := range tokens {
		for _, kind := range []string{"buttonlink", "button", "link"} {
			refs[tk.name+"/"+kind] = exFocusReference(t, tk.token, kind)
		}
	}

	t.Run("buttonlink-exact", func(t *testing.T) {
		for _, tk := range tokens {
			for _, width := range []float32{320, 560} {
				for _, withTitle := range []bool{true, false} {
					what := fmt.Sprintf("%s/%s/w=%v/title=%v", "buttonlink", tk.name, width, withTitle)
					t.Run(what, func(t *testing.T) {
						ref := refs[tk.name+"/buttonlink"]
						exMustFocusSides(t, what+" 参照", ref)
						build := func(thOut **ui.Theme) func() {
							return func() {
								*thOut = ui.Current().Theme()
								opts := []ant.DescriptionsOption{ant.DescriptionsColumns(2)}
								if withTitle {
									opts = append(opts, ant.DescriptionsTitle(titleText))
								}
								opts = append(opts, ant.DescriptionsExtra(func() { ant.Button("编辑", ant.ButtonLink()) }))
								ant.Descriptions(items, opts...)
							}
						}

						// LTR 构建期
						var th *ui.Theme
						ttL, _ := dlShot(t, tk.token, width, 260, build(&th))
						stL := exFocusStatsOf(t, ttL, ui.RoleButton, "编辑", th.Focus, true)
						exMustFocusSides(t, what+" LTR", stL)
						exMustMatchFocusRef(t, what+" LTR", stL, ref)
						ring := exRingGutter(th)
						dlInside(t, stL.Rect, width, 260, what+" LTR 按钮")
						dlMustNear(t, what+" LTR 按钮位于内容右缘−环槽", stL.Rect.X+stL.Rect.W, width-dlPad-ring, 0.9)
						if withTitle {
							title := dlRect(t, ttL, titleText)
							dlMustNear(t, what+" LTR title X", title.X, dlPad, 0.8)
						}
						lab := dlRect(t, ttL, "用户名:")
						dlMustNear(t, what+" LTR 首标签 Y 不因环槽改变", lab.Y, dlPad+stL.Rect.Y+stL.Rect.H-dlPad+th.Space(5.5), 1.0)
						ttL.Close()

						// RTL 构建期
						var thR *ui.Theme
						ttR, _ := dlShotDir(t, tk.token, ui.RightToLeft, width, 260, build(&thR))
						stR := exFocusStatsOf(t, ttR, ui.RoleButton, "编辑", thR.Focus, true)
						exMustFocusSides(t, what+" RTL", stR)
						exMustMatchFocusRef(t, what+" RTL", stR, ref)
						dlInside(t, stR.Rect, width, 260, what+" RTL 按钮")
						dlMustNear(t, what+" RTL 按钮位于内容左缘+环槽", stR.Rect.X, dlPad+exRingGutter(thR), 0.9)
						if withTitle {
							titleR := dlRect(t, ttR, titleText)
							dlMustNear(t, what+" RTL title 贴右缘", titleR.X+titleR.W, width-dlPad, 0.9)
						}
						ttR.Close()

						// 运行期 LTR→RTL 聚焦、切回 LTR 与再切 RTL 时环仍在。
						var thRun *ui.Theme
						ttRun, _ := dlShot(t, tk.token, width, 260, build(&thRun))
						ttRun.SetDirection(ui.RightToLeft)
						ttRun.Frame()
						ttRun.Frame()
						ttRun.Frame()
						stRun := exFocusStatsOf(t, ttRun, ui.RoleButton, "编辑", thRun.Focus, true)
						exMustFocusSides(t, what+" 运行期RTL聚焦", stRun)
						exMustMatchFocusRef(t, what+" 运行期RTL聚焦", stRun, ref)
						dlMustNear(t, what+" 运行期RTL 按钮位于内容左缘+环槽", stRun.Rect.X, dlPad+exRingGutter(thRun), 0.9)
						ttRun.SetDirection(ui.LeftToRight)
						ttRun.Frame()
						ttRun.Frame()
						ttRun.Frame()
						stBack := exFocusStatsOf(t, ttRun, ui.RoleButton, "编辑", thRun.Focus, false)
						if stBack.ColorSides != ref.ColorSides {
							t.Errorf("%s 运行期切回LTR后焦点环 Focus 色四边=%v，期望参照 %v", what, stBack.ColorSides, ref.ColorSides)
						}
						dlMustNear(t, what+" 运行期切回LTR 按钮位于内容右缘−环槽", stBack.Rect.X+stBack.Rect.W, width-dlPad-exRingGutter(thRun), 0.9)
						exMustFocusSides(t, what+" 运行期切回LTR", exFocusStats{Rect: stBack.Rect, Outside: 1, Sides: stBack.ColorSides, ColorSides: stBack.ColorSides})
						ttRun.SetDirection(ui.RightToLeft)
						ttRun.Frame()
						ttRun.Frame()
						ttRun.Frame()
						stAgain := exFocusStatsOf(t, ttRun, ui.RoleButton, "编辑", thRun.Focus, false)
						if stAgain.ColorSides != ref.ColorSides {
							t.Errorf("%s 运行期再切RTL后焦点环 Focus 色四边=%v，期望参照 %v", what, stAgain.ColorSides, ref.ColorSides)
						}
						dlMustNear(t, what+" 运行期再切RTL 按钮位于内容左缘+环槽", stAgain.Rect.X, dlPad+exRingGutter(thRun), 0.9)
						ttRun.Close()
					})
				}
			}
		}
	})

	t.Run("link-exact", func(t *testing.T) {
		for _, tk := range tokens {
			for _, width := range []float32{320, 560} {
				what := fmt.Sprintf("%s/%s/w=%v", "link", tk.name, width)
				t.Run(what, func(t *testing.T) {
					ref := refs[tk.name+"/link"]
					exMustFocusSides(t, what+" 参照", ref)
					build := func(thOut **ui.Theme) func() {
						return func() {
							*thOut = ui.Current().Theme()
							opts := []ant.DescriptionsOption{ant.DescriptionsColumns(2), ant.DescriptionsTitle(titleText),
								ant.DescriptionsExtra(func() { ant.Link("文档", "https://example.com") })}
							ant.Descriptions(items, opts...)
						}
					}
					var th *ui.Theme
					ttL, _ := dlShot(t, tk.token, width, 260, build(&th))
					stL := exFocusStatsOf(t, ttL, ui.RoleLink, "文档", th.Focus, true)
					exMustFocusSides(t, what+" LTR", stL)
					exMustMatchFocusRef(t, what+" LTR", stL, ref)
					dlInside(t, stL.Rect, width, 260, what+" LTR Link")
					dlMustNear(t, what+" LTR Link 位于内容右缘−环槽", stL.Rect.X+stL.Rect.W, width-dlPad-exRingGutter(th), 0.9)
					ttL.Close()

					var thR *ui.Theme
					ttR, _ := dlShotDir(t, tk.token, ui.RightToLeft, width, 260, build(&thR))
					stR := exFocusStatsOf(t, ttR, ui.RoleLink, "文档", thR.Focus, true)
					exMustFocusSides(t, what+" RTL", stR)
					exMustMatchFocusRef(t, what+" RTL", stR, ref)
					dlInside(t, stR.Rect, width, 260, what+" RTL Link")
					dlMustNear(t, what+" RTL Link 位于内容左缘+环槽", stR.Rect.X, dlPad+exRingGutter(thR), 0.9)
					ttR.Close()

					var thRun *ui.Theme
					ttRun, _ := dlShot(t, tk.token, width, 260, build(&thRun))
					ttRun.SetDirection(ui.RightToLeft)
					ttRun.Frame()
					ttRun.Frame()
					ttRun.Frame()
					stRun := exFocusStatsOf(t, ttRun, ui.RoleLink, "文档", thRun.Focus, true)
					exMustFocusSides(t, what+" 运行期RTL聚焦", stRun)
					exMustMatchFocusRef(t, what+" 运行期RTL聚焦", stRun, ref)
					ttRun.SetDirection(ui.LeftToRight)
					ttRun.Frame()
					ttRun.Frame()
					ttRun.Frame()
					stBack := exFocusStatsOf(t, ttRun, ui.RoleLink, "文档", thRun.Focus, false)
					if stBack.ColorSides != ref.ColorSides {
						t.Errorf("%s 运行期切回LTR后 Link Focus 色四边=%v，期望参照 %v", what, stBack.ColorSides, ref.ColorSides)
					}
					ttRun.Close()
				})
			}
		}
	})

	t.Run("default-button-comparable", func(t *testing.T) {
		for _, tk := range tokens[:2] {
			for _, width := range []float32{320, 560} {
				what := fmt.Sprintf("%s/%s/w=%v", "button", tk.name, width)
				t.Run(what, func(t *testing.T) {
					ref := refs[tk.name+"/button"]
					exMustFocusSides(t, what+" 参照", ref)
					build := func(thOut **ui.Theme) func() {
						return func() {
							*thOut = ui.Current().Theme()
							opts := []ant.DescriptionsOption{ant.DescriptionsColumns(2), ant.DescriptionsTitle(titleText),
								ant.DescriptionsExtra(func() { ant.Button("刷新") })}
							ant.Descriptions(items, opts...)
						}
					}
					var th *ui.Theme
					ttL, _ := dlShot(t, tk.token, width, 260, build(&th))
					stL := exFocusStatsOf(t, ttL, ui.RoleButton, "刷新", th.Focus, true)
					exMustFocusSides(t, what+" LTR", stL)
					if stL.Outside < ref.Outside*85/100 || stL.Outside > ref.Outside*115/100 {
						t.Errorf("%s LTR 默认 Button 焦点环 total outside=%d 与独立参照=%d 相差超过15%%", what, stL.Outside, ref.Outside)
					}
					dlInside(t, stL.Rect, width, 260, what+" LTR 按钮")
					dlMustNear(t, what+" LTR 默认 Button 位于内容右缘−环槽", stL.Rect.X+stL.Rect.W, width-dlPad-exRingGutter(th), 0.9)
					ttL.Close()

					var thR *ui.Theme
					ttR, _ := dlShotDir(t, tk.token, ui.RightToLeft, width, 260, build(&thR))
					stR := exFocusStatsOf(t, ttR, ui.RoleButton, "刷新", thR.Focus, true)
					exMustFocusSides(t, what+" RTL", stR)
					if stR.Outside < ref.Outside*85/100 || stR.Outside > ref.Outside*115/100 {
						t.Errorf("%s RTL 默认 Button 焦点环 total outside=%d 与独立参照=%d 相差超过15%%", what, stR.Outside, ref.Outside)
					}
					dlInside(t, stR.Rect, width, 260, what+" RTL 按钮")
					dlMustNear(t, what+" RTL 默认 Button 位于内容左缘+环槽", stR.Rect.X, dlPad+exRingGutter(thR), 0.9)
					ttR.Close()
				})
			}
		}
	})
	_ = titleText
}
