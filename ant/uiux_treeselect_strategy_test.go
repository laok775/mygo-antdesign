package ant_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// ---- Round 14 C3 测试辅助 ----------------------------------------------

// tscStrategies 依次是 SHOW_CHILD / SHOW_PARENT / SHOW_ALL；表驱动用例的
// want [3]string 与此顺序一一对应。
var tscStrategies = []struct {
	name string
	kind ant.TreeSelectStrategyKind
}{
	{"show-child", ant.TreeSelectShowChild},
	{"show-parent", ant.TreeSelectShowParent},
	{"show-all", ant.TreeSelectShowAll},
}

// tscOldTester 构建旧单值 TreeSelect（440×420、24 边距、380 宽、Light）。
func tscOldTester(t *testing.T, sel *ui.Signal[string], nodes []ant.TreeNode, opts ...ant.ControlOption) *ui.Tester {
	t.Helper()
	all := append([]ant.ControlOption{ant.Placeholder("选择部门")}, opts...)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(380)).Children(func() {
			ant.TreeSelect(sel, nodes, all...)
		})
	}, 440, 420)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	return tt
}

// tscSceneHashes 返回 Checked 默认关闭态与打开态（指针移出、动画稳定）的整图
// FNV-64a 哈希。
func tscSceneHashes(t *testing.T, keys []string, opts ...ant.ControlOption) (uint64, uint64) {
	t.Helper()
	tt := tscTester(t, ui.NewSet(keys...), tcbNodes(), opts...)
	defer tt.Close()
	closed := tcbImageHash(tt.Image())
	tscOpen(t, tt)
	tt.MoveTo(ui.Point{X: 430, Y: 410})
	tcbReplay(tt)
	return closed, tcbImageHash(tt.Image())
}

// tscOpenHash 返回 Checked 打开态（指针移出、动画稳定）的整图哈希。
func tscOpenHash(t *testing.T, checked *ui.Set[string], opts ...ant.ControlOption) uint64 {
	t.Helper()
	tt := tscTester(t, checked, tcbNodes(), opts...)
	defer tt.Close()
	tscOpen(t, tt)
	tt.MoveTo(ui.Point{X: 430, Y: 410})
	tcbReplay(tt)
	return tcbImageHash(tt.Image())
}

// tscRunStrategyTable 用同一组 want[3] 依次跑三策略，检查摘要、Set 不被改写、
// 程序写 Set 的渲染阶段不触发 OnChange。
func tscRunStrategyTable(t *testing.T, nodes []ant.TreeNode, strict bool, cases []struct {
	name string
	keys []string
	want [3]string
}) {
	t.Helper()
	for _, c := range cases {
		for i, st := range tscStrategies {
			t.Run(c.name+"/"+st.name, func(t *testing.T) {
				set := ui.NewSet(c.keys...)
				fired := 0
				opts := []ant.ControlOption{
					ant.TreeSelectShowCheckedStrategy(st.kind),
					ant.OnChange(func() { fired++ }),
				}
				if strict {
					opts = append(opts, ant.TreeSelectCheckStrictly(true))
				}
				tt := tscTester(t, set, nodes, opts...)
				defer tt.Close()
				tscAssertSummary(t, tt, c.want[i])
				if set.PeekLen() != len(c.keys) {
					t.Errorf("策略 %s 改写了 checked Set：%v，want 原样 %v", st.name, set.PeekKeys(), c.keys)
				}
				if fired != 0 {
					t.Errorf("仅程序 Set/渲染就触发 OnChange %d 次", fired)
				}
			})
		}
	}
}

// ---- 1. 默认 hash / 显式 SHOW_CHILD / 零值·非法回落 / 旧入口忽略 -----------

// TestUIUXTreeSelectStrategyDefaultHash 锁定 C3 改动前默认整图哈希（关闭态与
// 打开态），并验证显式 SHOW_CHILD、零值/非法策略回落与默认逐字节一致；旧单值
// TreeSelect 忽略策略选项、默认哈希不变。
func TestUIUXTreeSelectStrategyDefaultHash(t *testing.T) {
	cases := []struct {
		name         string
		keys         []string
		closed, open uint64
	}{
		{"empty", nil, 0x00f4a2742f4ee9ee, 0xd30f868b87ccad66},
		{"fe", []string{"fe"}, 0x648149a23b015df4, 0x3ae4d55f0835459c},
		{"rd-pm", []string{"rd", "pm"}, 0xd85b4ada4dc73833, 0x34a4fe8a3b561bce},
	}
	variants := []struct {
		name string
		opts []ant.ControlOption
	}{
		{"default", nil},
		{"explicit-child", []ant.ControlOption{ant.TreeSelectShowCheckedStrategy(ant.TreeSelectShowChild)}},
		{"zero-falls-back-child", []ant.ControlOption{ant.TreeSelectShowCheckedStrategy(ant.TreeSelectStrategyKind(""))}},
		{"invalid-falls-back-child", []ant.ControlOption{ant.TreeSelectShowCheckedStrategy(ant.TreeSelectStrategyKind("SHOW_BOGUS"))}},
	}
	for _, c := range cases {
		for _, v := range variants {
			t.Run(c.name+"/"+v.name, func(t *testing.T) {
				closed, open := tscSceneHashes(t, c.keys, v.opts...)
				if closed != c.closed {
					t.Errorf("关闭态整图哈希=%016x，want %016x", closed, c.closed)
				}
				if open != c.open {
					t.Errorf("打开态整图哈希=%016x，want %016x", open, c.open)
				}
			})
		}
	}
	t.Run("old-single-ignores-strategy", func(t *testing.T) {
		empty := tscOldTester(t, ui.NewSignal(""), tcbNodes(),
			ant.TreeSelectShowCheckedStrategy(ant.TreeSelectShowParent))
		defer empty.Close()
		if got := tcbImageHash(empty.Image()); got != 0x76367f88af74a6f2 {
			t.Errorf("旧单值 TreeSelect 空选择哈希=%016x，want 76367f88af74a6f2（策略应忽略）", got)
		}
		sel := tscOldTester(t, ui.NewSignal("fe"), tcbNodes(),
			ant.TreeSelectShowCheckedStrategy(ant.TreeSelectShowAll))
		defer sel.Close()
		if got := tcbImageHash(sel.Image()); got != 0x648149a23b015df4 {
			t.Errorf("旧单值 TreeSelect 选中 fe 哈希=%016x，want 648149a23b015df4（策略应忽略）", got)
		}
	})
}

// ---- 2. 非严格模式：三策略摘要 ------------------------------------------

// TestUIUXTreeSelectStrategyNonStrict 覆盖默认非严格三态视图下 SHOW_CHILD /
// SHOW_PARENT / SHOW_ALL：父全选由叶子/父分别代表，半选父不进入任何策略，
// 叶子单勾各策略一致，输出保持树前序。
func TestUIUXTreeSelectStrategyNonStrict(t *testing.T) {
	tscRunStrategyTable(t, tcbNodes(), false, []struct {
		name string
		keys []string
		want [3]string
	}{
		{
			"parent-only",
			[]string{"rd"},
			[3]string{"前端组, 后端组", "研发中心", "研发中心, 前端组, 后端组"},
		},
		{
			"parent-plus-root-leaf",
			[]string{"rd", "pm"},
			[3]string{"前端组, 后端组, 产品部", "研发中心, 产品部", "研发中心, 前端组, 后端组, 产品部"},
		},
		{
			"two-leaves-make-parent-full",
			[]string{"fe", "be"},
			[3]string{"前端组, 后端组", "研发中心", "研发中心, 前端组, 后端组"},
		},
		{
			"single-leaf",
			[]string{"fe"},
			[3]string{"前端组", "前端组", "前端组"},
		},
		{
			"half-parent-and-other-leaf",
			[]string{"fe", "pm"},
			[3]string{"前端组, 产品部", "前端组, 产品部", "前端组, 产品部"},
		},
		{
			"full-set",
			[]string{"rd", "fe", "be", "pm"},
			[3]string{"前端组, 后端组, 产品部", "研发中心, 产品部", "研发中心, 前端组, 后端组, 产品部"},
		},
	})
}

// ---- 3. 严格模式：三策略摘要（Set 即过滤视图） -----------------------------

// TestUIUXTreeSelectStrategyStrict 验证严格模式（Set 成员即勾选）同样套用三
// 策略：父子同选时 SHOW_CHILD 隐藏全选父、SHOW_PARENT 由父代表隐藏子、
// SHOW_ALL 显示全部；父未全选时 SHOW_CHILD 保留父；Set 不被改写。
func TestUIUXTreeSelectStrategyStrict(t *testing.T) {
	tscRunStrategyTable(t, tcbNodes(), true, []struct {
		name string
		keys []string
		want [3]string
	}{
		{
			"parent-and-all-children",
			[]string{"rd", "fe", "be"},
			[3]string{"前端组, 后端组", "研发中心", "研发中心, 前端组, 后端组"},
		},
		{
			"parent-and-one-child",
			[]string{"rd", "fe"},
			[3]string{"研发中心, 前端组", "研发中心", "研发中心, 前端组"},
		},
		{
			"child-only",
			[]string{"be"},
			[3]string{"后端组", "后端组", "后端组"},
		},
		{
			"parent-only",
			[]string{"rd"},
			[3]string{"研发中心", "研发中心", "研发中心"},
		},
		{
			"parent-and-other-root",
			[]string{"rd", "pm"},
			[3]string{"研发中心, 产品部", "研发中心, 产品部", "研发中心, 产品部"},
		},
		{
			"two-children-without-parent",
			[]string{"fe", "be"},
			[3]string{"前端组, 后端组", "前端组, 后端组", "前端组, 后端组"},
		},
	})
}

// ---- 4. 非严格禁用规则 ----------------------------------------------------

// TestUIUXTreeSelectStrategyDisabledNonStrict 用 tcbDisabledNodes（禁用叶 nd、
// 禁用分支 db→g）验证三策略的禁用父/子规则：
//   - 父全选只按未禁用子；允许禁用叶/禁用分支由 Set 显式已选并显示；
//   - SHOW_CHILD 的已选父被全选子代表，但禁用分支无子可选时保留自身；
//   - SHOW_PARENT 中禁用子不被所选父隐藏、禁用父不隐藏其子；
//   - SHOW_ALL 全量按树前序。
func TestUIUXTreeSelectStrategyDisabledNonStrict(t *testing.T) {
	tscRunStrategyTable(t, tcbDisabledNodes(), false, []struct {
		name string
		keys []string
		want [3]string
	}{
		{
			"parent-full",
			[]string{"rd"},
			[3]string{"前端组, 后端组", "研发中心", "研发中心, 前端组, 后端组"},
		},
		{
			"parent-plus-disabled-leaf",
			[]string{"rd", "nd"},
			[3]string{"前端组, 后端组, 禁用叶", "研发中心, 禁用叶", "研发中心, 前端组, 后端组, 禁用叶"},
		},
		{
			"disabled-branch-with-child",
			[]string{"db", "g"},
			[3]string{"支内叶", "禁用支, 支内叶", "禁用支, 支内叶"},
		},
		{
			"disabled-branch-only",
			[]string{"db"},
			[3]string{"禁用支", "禁用支", "禁用支"},
		},
		{
			"disabled-leaf-only",
			[]string{"nd"},
			[3]string{"禁用叶", "禁用叶", "禁用叶"},
		},
		{
			"all-selected-including-disabled",
			[]string{"rd", "fe", "be", "nd", "db", "g"},
			[3]string{"前端组, 后端组, 禁用叶, 支内叶", "研发中心, 禁用叶, 禁用支, 支内叶", "研发中心, 前端组, 后端组, 禁用叶, 禁用支, 支内叶"},
		},
	})
}

// ---- 5. 严格禁用规则 ------------------------------------------------------

// TestUIUXTreeSelectStrategyDisabledStrict 验证严格模式下禁用父/子规则：
// 父子都启用才由父代表隐藏子；禁用子保留自身；禁用父不隐藏其子且 SHOW_PARENT
// 不因父被选而隐藏子；SHOW_CHILD 仍按“全选子项”隐藏父（启用或禁用的子都算）。
func TestUIUXTreeSelectStrategyDisabledStrict(t *testing.T) {
	tscRunStrategyTable(t, tcbDisabledNodes(), true, []struct {
		name string
		keys []string
		want [3]string
	}{
		{
			"parent-and-disabled-leaf",
			[]string{"rd", "nd"},
			[3]string{"研发中心, 禁用叶", "研发中心, 禁用叶", "研发中心, 禁用叶"},
		},
		{
			"selected-parent-disabled-branch-child",
			[]string{"rd", "db", "g"},
			[3]string{"研发中心, 支内叶", "研发中心, 禁用支, 支内叶", "研发中心, 禁用支, 支内叶"},
		},
		{
			"all-selected-including-disabled",
			[]string{"rd", "fe", "be", "nd", "db", "g"},
			[3]string{"前端组, 后端组, 禁用叶, 支内叶", "研发中心, 禁用叶, 禁用支, 支内叶", "研发中心, 前端组, 后端组, 禁用叶, 禁用支, 支内叶"},
		},
		{
			"enabled-children-with-disabled-sibling",
			[]string{"rd", "fe", "be"},
			[3]string{"前端组, 后端组", "研发中心", "研发中心, 前端组, 后端组"},
		},
	})
}

// ---- 6. 空 Label / 重复 Label ----------------------------------------------

// TestUIUXTreeSelectStrategyEmptyLabelsAndDuplicates 用含空 Label（回退 Key）、
// 重名不同 Key 的树验证三策略仍按 Tree 前序输出、空 Label 回落 Key、重复 Label
// 各出现一次；严格与非严格都覆盖。
func TestUIUXTreeSelectStrategyEmptyLabelsAndDuplicates(t *testing.T) {
	nodes := []ant.TreeNode{
		{Label: "研发中心", Key: "rd", Children: []ant.TreeNode{
			{Label: "", Key: "empty"},
			{Label: "重名", Key: "d1"},
			{Label: "重名", Key: "d2"},
		}},
		{Label: "", Key: "pm"},
	}
	tscRunStrategyTable(t, nodes, false, []struct {
		name string
		keys []string
		want [3]string
	}{
		{
			"parent-full-with-empty-and-duplicate-labels",
			[]string{"rd", "pm"},
			[3]string{"empty, 重名, 重名, pm", "研发中心, pm", "研发中心, empty, 重名, 重名, pm"},
		},
		{
			"two-same-label-leaves",
			[]string{"d2", "d1"},
			[3]string{"重名, 重名", "重名, 重名", "重名, 重名"},
		},
	})
	tscRunStrategyTable(t, nodes, true, []struct {
		name string
		keys []string
		want [3]string
	}{
		{
			"strict-parent-and-empty-label-child",
			[]string{"rd", "empty"},
			[3]string{"研发中心, empty", "研发中心", "研发中心, empty"},
		},
	})
}

// ---- 7. 未知 Key / 占位 / 空 Label+Key ------------------------------------

// TestUIUXTreeSelectStrategyUnknownKeysAndPlaceholder 验证未知 Key 在所有策略中
// 均不显示、不改变摘要/Set；只有未知 Key 或空 Label+空 Key 节点时回落自定义
// Placeholder；显式/严格模式同规则。
func TestUIUXTreeSelectStrategyUnknownKeysAndPlaceholder(t *testing.T) {
	for _, st := range tscStrategies {
		t.Run("unknown-with-valid/"+st.name, func(t *testing.T) {
			set := ui.NewSet("ghost", "fe")
			tt := tscTester(t, set, tcbNodes(), ant.TreeSelectShowCheckedStrategy(st.kind))
			defer tt.Close()
			tscAssertSummary(t, tt, "前端组")
			if set.PeekLen() != 2 || !set.PeekHas("ghost") {
				t.Errorf("渲染改写未知 Key：%v", set.PeekKeys())
			}
		})
		t.Run("unknown-only-custom-placeholder/"+st.name, func(t *testing.T) {
			set := ui.NewSet("ghost")
			tt := tscTester(t, set, tcbNodes(),
				ant.TreeSelectShowCheckedStrategy(st.kind),
				ant.Placeholder("无匹配"))
			defer tt.Close()
			tscAssertSummary(t, tt, "无匹配")
			if set.PeekLen() != 1 || !set.PeekHas("ghost") {
				t.Errorf("渲染改写未知 Key：%v", set.PeekKeys())
			}
		})
		t.Run("both-empty-label-and-key/"+st.name, func(t *testing.T) {
			only := []ant.TreeNode{{Label: "", Key: ""}}
			set := ui.NewSet("")
			tt := tscTester(t, set, only, ant.TreeSelectShowCheckedStrategy(st.kind))
			defer tt.Close()
			tscAssertSummary(t, tt, "选择部门")
		})
	}
	t.Run("strict-unknown-ignored", func(t *testing.T) {
		for _, st := range tscStrategies {
			set := ui.NewSet("ghost", "be")
			tt := tscTester(t, set, tcbNodes(),
				ant.TreeSelectCheckStrictly(true),
				ant.TreeSelectShowCheckedStrategy(st.kind))
			tscAssertSummary(t, tt, "后端组")
			tt.Close()
		}
	})
}

// ---- 8. 过滤后摘要为空 → 隐藏 Clear ----------------------------------------

// TestUIUXTreeSelectStrategyFilteredEmptyHidesClear 验证审计裁决：策略/空 Label
// 过滤后摘要为空时按无选中显示 Placeholder，且即使 AllowClear 且 Set 非空也不
// 显示清除入口；Set 不被清空或改写。
func TestUIUXTreeSelectStrategyFilteredEmptyHidesClear(t *testing.T) {
	for _, st := range tscStrategies {
		t.Run("unknown-only/"+st.name, func(t *testing.T) {
			set := ui.NewSet("ghost")
			tt := tscTester(t, set, tcbNodes(),
				ant.TreeSelectShowCheckedStrategy(st.kind), ant.AllowClear())
			defer tt.Close()
			tscAssertSummary(t, tt, "选择部门")
			if tscClearVisible(tt) {
				t.Error("过滤后摘要为空时 AllowClear 清除按钮应隐藏")
			}
			if set.PeekLen() != 1 || !set.PeekHas("ghost") {
				t.Errorf("过滤后 Set 被改写：%v", set.PeekKeys())
			}
		})
		t.Run("empty-label-and-key/"+st.name, func(t *testing.T) {
			only := []ant.TreeNode{{Label: "", Key: ""}}
			set := ui.NewSet("")
			tt := tscTester(t, set, only,
				ant.TreeSelectShowCheckedStrategy(st.kind), ant.AllowClear())
			defer tt.Close()
			tscAssertSummary(t, tt, "选择部门")
			if tscClearVisible(tt) {
				t.Error("空 Label+Key 过滤后摘要为空，AllowClear 应隐藏")
			}
		})
	}
}

// ---- 9. AllowClear 清空整个 Set（含未显示子项）并恰一次 OnChange ------------

// TestUIUXTreeSelectStrategyAllowClearClearsFullSet 验证策略只改摘要不改清除
// 语义：SHOW_PARENT 只显示父（研发中心）时点击清除，仍清空整个规范 Set（含
// rd/fe/be/pm），恰一次 OnChange，摘要回占位、按钮隐藏。
func TestUIUXTreeSelectStrategyAllowClearClearsFullSet(t *testing.T) {
	wants := [3]string{
		"前端组, 后端组, 产品部",
		"研发中心, 产品部",
		"研发中心, 前端组, 后端组, 产品部",
	}
	for i, st := range tscStrategies {
		t.Run(st.name, func(t *testing.T) {
			set := ui.NewSet("rd", "pm")
			fired := 0
			tt := tscTester(t, set, tcbNodes(),
				ant.TreeSelectShowCheckedStrategy(st.kind),
				ant.AllowClear(),
				ant.OnChange(func() { fired++ }))
			defer tt.Close()
			tscAssertSummary(t, tt, wants[i])
			if !tscClearVisible(tt) {
				t.Fatal("有可显示选中项时应显示清除按钮")
			}
			if !tscClickClear(t, tt) {
				t.Fatal("未命中清除按钮")
			}
			uiuxSelSettle(tt)
			if set.PeekLen() != 0 {
				t.Errorf("清除后 Set=%v，want 空（含未显示的 fe/be 也清除）", set.PeekKeys())
			}
			if fired != 1 {
				t.Errorf("清除后 OnChange=%d，want 1", fired)
			}
			tscAssertSummary(t, tt, "选择部门")
			if tscClearVisible(tt) {
				t.Error("清空后清除按钮应隐藏")
			}
		})
	}
}

// ---- 10. 策略上下文中的 AriaLabel 与 Disabled ------------------------------

// TestUIUXTreeSelectStrategyAriaLabelAndDisabled 验证：显式 AriaLabel 在策略
// 过滤/过滤为空时仍是读屏名（覆盖摘要）；Disabled(true) 仍显示过滤后摘要，但
// 不显示清除、不能打开、Set 不被清空、不回调。
func TestUIUXTreeSelectStrategyAriaLabelAndDisabled(t *testing.T) {
	t.Run("aria-label-overrides-filtered-summary", func(t *testing.T) {
		set := ui.NewSet("rd", "pm")
		tt := tscTester(t, set, tcbNodes(),
			ant.TreeSelectShowCheckedStrategy(ant.TreeSelectShowParent),
			ant.AriaLabel("部门"))
		defer tt.Close()
		tscAssertSummary(t, tt, "部门")
	})
	t.Run("aria-label-with-filtered-empty", func(t *testing.T) {
		set := ui.NewSet("ghost")
		tt := tscTester(t, set, tcbNodes(),
			ant.TreeSelectShowCheckedStrategy(ant.TreeSelectShowAll),
			ant.AriaLabel("部门"), ant.AllowClear())
		defer tt.Close()
		tscAssertSummary(t, tt, "部门")
		if tscClearVisible(tt) {
			t.Error("过滤后摘要为空时即使有 AriaLabel 也不应显示清除")
		}
	})
	t.Run("disabled", func(t *testing.T) {
		set := ui.NewSet("rd", "pm")
		fired := 0
		tt := tscTester(t, set, tcbNodes(),
			ant.TreeSelectShowCheckedStrategy(ant.TreeSelectShowParent),
			ant.Disabled(true), ant.AllowClear(),
			ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tscAssertSummary(t, tt, "研发中心, 产品部")
		tr, ok := uiuxSelAccessItem(tt, ui.RolePopUpButton, "")
		if !ok || !tr.Disabled {
			t.Fatalf("Disabled 触发器状态=%+v ok=%v，want Disabled", tr, ok)
		}
		if tscClearVisible(tt) {
			t.Error("Disabled 时即使有过滤后摘要也不应有清除按钮")
		}
		tcbClickAt(tt, tr.Bounds.Center())
		if tscPopupOpen(tt) {
			t.Error("Disabled 触发器被点击后不应打开")
		}
		if set.PeekLen() != 2 || fired != 0 {
			t.Errorf("Disabled 下 Set=%v fired=%d，want 保留 rd/pm、0 回调", set.PeekKeys(), fired)
		}
	})
}

// ---- 11. 策略只影响显示：Set 全集 / OnChange 读全集不变 ---------------------

// TestUIUXTreeSelectStrategyOnlyDisplay 用 SHOW_PARENT 交互验证：Set 始终保存
// 规范全集（含被父代表的叶子），OnChange 回调里读到全集；触发器只显示父。
// 用户取消/重新勾选叶子仍按 Tree 三态传播写回完整 Set。
func TestUIUXTreeSelectStrategyOnlyDisplay(t *testing.T) {
	set := ui.NewSet("rd")
	fired := 0
	seenFull := []bool{}
	tt := tscTester(t, set, tcbNodes(),
		ant.TreeSelectShowCheckedStrategy(ant.TreeSelectShowParent),
		ant.OnChange(func() {
			fired++
			seenFull = append(seenFull, set.PeekHas("rd") && set.PeekHas("fe") && set.PeekHas("be"))
		}))
	defer tt.Close()
	tscAssertSummary(t, tt, "研发中心")
	tscOpen(t, tt)
	rd := tcbRow(t, tt, "研发中心")
	tcbClickAt(tt, ui.Point{X: rd.X + 12, Y: rd.Y + rd.H/2})
	uiuxSelSettle(tt)
	if !tscHasRow(tt, "前端组") || !tscHasRow(tt, "后端组") {
		t.Fatal("展开 rd 后未显示叶子")
	}

	// 取消 fe：Set 规范写回只剩 be（rd 半选不入 Set），摘要只显示 be。
	tcbClickCheckName(t, tt, "前端组", 1)
	tcbReplay(tt)
	tcbSetEqual(t, set, "be")
	if fired != 1 || len(seenFull) != 1 || seenFull[0] {
		t.Errorf("取消 fe 后 fired=%d seenFull=%v，want 1/[false]（Set 不含 rd）", fired, seenFull)
	}
	tscAssertSummary(t, tt, "后端组")

	// 再勾 fe：Tree 三态传导写回完整 {rd,fe,be}，但 SHOW_PARENT 摘要只显示父。
	tcbClickCheckName(t, tt, "前端组", 1)
	tcbReplay(tt)
	tcbSetEqual(t, set, "rd", "fe", "be")
	if fired != 2 || len(seenFull) != 2 || !seenFull[1] {
		t.Errorf("重新勾 fe 后 fired=%d seenFull=%v，want 2/[false true]（回调读全集）", fired, seenFull)
	}
	tscAssertSummary(t, tt, "研发中心")

	// 程序 Set 加 pm：摘要变父+产品部，Set 保持规范全集，不回调。
	set.Add("pm")
	tcbReplay(tt)
	tscAssertSummary(t, tt, "研发中心, 产品部")
	if fired != 2 {
		t.Errorf("程序 Set 触发 OnChange=%d，want 2", fired)
	}
	if !set.PeekHas("rd") || !set.PeekHas("fe") || !set.PeekHas("be") || !set.PeekHas("pm") {
		t.Errorf("Set 规范全集被改写：%v", set.PeekKeys())
	}
}

// ---- 12. 三策略下程序 Set 刷新摘要但不回调 ---------------------------------

// TestUIUXTreeSelectStrategyProgramSetNoCallback 验证所有策略下程序
// Set.Add/Replace/Clear 只刷新摘要与占位，不触发 OnChange；策略不缓存摘要。
func TestUIUXTreeSelectStrategyProgramSetNoCallback(t *testing.T) {
	wants := [3][4]string{
		{"前端组, 后端组", "前端组, 后端组, 产品部", "前端组", "选择部门"},
		{"研发中心", "研发中心, 产品部", "前端组", "选择部门"},
		{"研发中心, 前端组, 后端组", "研发中心, 前端组, 后端组, 产品部", "前端组", "选择部门"},
	}
	for i, st := range tscStrategies {
		t.Run(st.name, func(t *testing.T) {
			set := ui.NewSet("rd")
			fired := 0
			tt := tscTester(t, set, tcbNodes(),
				ant.TreeSelectShowCheckedStrategy(st.kind),
				ant.OnChange(func() { fired++ }))
			defer tt.Close()
			tscAssertSummary(t, tt, wants[i][0])
			set.Add("pm")
			tcbReplay(tt)
			tscAssertSummary(t, tt, wants[i][1])
			set.Replace("fe")
			tcbReplay(tt)
			tscAssertSummary(t, tt, wants[i][2])
			set.Clear()
			tcbReplay(tt)
			tscAssertSummary(t, tt, wants[i][3])
			if fired != 0 {
				t.Errorf("程序 Set 改值/清空触发 OnChange=%d，want 0", fired)
			}
			if set.PeekLen() != 0 {
				t.Errorf("程序 Set 被改写：%v", set.PeekKeys())
			}
		})
	}
}

// ---- 13. 外观透传：TreeLine ------------------------------------------------

// TestUIUXTreeSelectTreeLine 验证 TreeSelectTreeLine 透传 TreeShowLine 到浮层
// 树（Checked 与旧单值都生效，默认开/关像素不同、行高/边界不变、点击/展开/
// 勾选照常）。默认关闭时旧哈希由既有测试与上面的默认哈希测试锁定。
func TestUIUXTreeSelectTreeLine(t *testing.T) {
	t.Run("checked", func(t *testing.T) {
		def := tscTester(t, ui.NewSet[string](), tcbNodes())
		tscOpen(t, def)
		defRow := tcbRow(t, def, "研发中心")
		def.MoveTo(ui.Point{X: 430, Y: 410})
		tcbReplay(def)
		defHash := tcbImageHash(def.Image())
		def.Close()

		set := ui.NewSet[string]()
		fired := 0
		tt := tscTester(t, set, tcbNodes(), ant.TreeSelectTreeLine(), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tscOpen(t, tt)
		row := tcbRow(t, tt, "研发中心")
		if row != defRow {
			t.Errorf("TreeLine 改变了树行边界：%+v，want %+v", row, defRow)
		}
		tt.MoveTo(ui.Point{X: 430, Y: 410})
		tcbReplay(tt)
		if got := tcbImageHash(tt.Image()); got == defHash {
			t.Error("TreeSelectTreeLine 打开态像素与默认相同（选项未生效）")
		}
		// 行点击/复选框/switcher 仍正常：展开 rd → 勾 fe。
		tcbClickAt(tt, ui.Point{X: row.X + 12, Y: row.Y + row.H/2})
		uiuxSelSettle(tt)
		if !tscHasRow(tt, "前端组") {
			t.Fatal("TreeLine 下点 switcher 未展开")
		}
		tcbClickCheckName(t, tt, "前端组", 1)
		uiuxSelSettle(tt)
		tcbSetEqual(t, set, "fe")
		if fired != 1 {
			t.Errorf("TreeLine 下复选框勾选后 OnChange=%d，want 1", fired)
		}
		tscAssertSummary(t, tt, "前端组")
	})
	t.Run("old-single", func(t *testing.T) {
		def := tscOldTester(t, ui.NewSignal(""), tcbNodes())
		tscOpen(t, def)
		def.MoveTo(ui.Point{X: 430, Y: 410})
		tcbReplay(def)
		defHash := tcbImageHash(def.Image())
		def.Close()

		org := ui.NewSignal("")
		tt := tscOldTester(t, org, tcbNodes(), ant.TreeSelectTreeLine())
		defer tt.Close()
		tscOpen(t, tt)
		tt.MoveTo(ui.Point{X: 430, Y: 410})
		tcbReplay(tt)
		if got := tcbImageHash(tt.Image()); got == defHash {
			t.Error("旧 TreeSelect 的 TreeSelectTreeLine 未生效")
		}
		rd := tcbRow(t, tt, "研发中心")
		tcbClickAt(tt, ui.Point{X: rd.X + 12, Y: rd.Y + rd.H/2})
		uiuxSelSettle(tt)
		if !tscHasRow(tt, "前端组") {
			t.Fatal("旧 TreeSelect TreeLine 下点 switcher 未展开")
		}
		tcbClickAt(tt, tcbRow(t, tt, "前端组").Center())
		uiuxSelSettle(tt)
		if org.Get() != "fe" || tscPopupOpen(tt) {
			t.Errorf("旧 TreeSelect TreeLine 点叶子后 org=%q open=%v，want fe/false", org.Get(), tscPopupOpen(tt))
		}
	})
}

// ---- 14. 外观透传：BlockNode -----------------------------------------------

// TestUIUXTreeSelectTreeBlockNode 验证 TreeSelectTreeBlockNode 透传
// TreeBlockNode：Checkable 的选中胶囊铺到行右沿（默认只包标题）、行高/边界
// 不变、行右空白点击仍能切勾选、复选框/switcher 照常；旧单值入口同样生效且
// 点行仍提交收起。
func TestUIUXTreeSelectTreeBlockNode(t *testing.T) {
	t.Run("checked", func(t *testing.T) {
		// 默认：点标题使 pm 成为当前行，量选中胶囊的横向范围。
		def := tscTester(t, ui.NewSet[string](), tcbNodes())
		tscOpen(t, def)
		tcbClickAt(def, tcbRow(t, def, "产品部").Center())
		uiuxSelSettle(def)
		tcbRest(def)
		rowD := tcbRow(t, def, "产品部")
		loD, hiD, okD := tcbColorSpan(def.Image(), int(rowD.Y+5), int(rowD.X), int(rowD.X+rowD.W), tcbSelectedBg)
		def.Close()
		if !okD {
			t.Fatalf("默认选中胶囊未找到颜色 span：lo=%d hi=%d", loD, hiD)
		}

		set := ui.NewSet[string]()
		fired := 0
		tt := tscTester(t, set, tcbNodes(), ant.TreeSelectTreeBlockNode(), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tscOpen(t, tt)
		tcbClickAt(tt, tcbRow(t, tt, "产品部").Center())
		uiuxSelSettle(tt)
		tcbRest(tt)
		rowB := tcbRow(t, tt, "产品部")
		loB, hiB, okB := tcbColorSpan(tt.Image(), int(rowB.Y+5), int(rowB.X), int(rowB.X+rowB.W), tcbSelectedBg)
		if !okB {
			t.Fatalf("BlockNode 选中胶囊未找到颜色 span：lo=%d hi=%d", loB, hiB)
		}
		if rowB.H != rowD.H || rowB.W != rowD.W {
			t.Errorf("BlockNode 改变了行几何：%+v，want H/W 与默认一致 %+v", rowB, rowD)
		}
		if hiB <= hiD+30 {
			t.Errorf("BlockNode 选中胶囊右沿=%d，默认=%d：未铺满剩余宽度", hiB, hiD)
		}
		if hiB < int(rowB.X+rowB.W)-4 {
			t.Errorf("BlockNode 选中胶囊右沿=%d，行右沿=%d：未到行尾", hiB, int(rowB.X+rowB.W))
		}
		if fired != 1 {
			t.Fatalf("点 pm 标题后 OnChange=%d，want 1", fired)
		}

		// BlockNode 下点击行右侧空白（标题胶囊区域）仍切勾选：取消 pm。
		tcbClickAt(tt, ui.Point{X: rowB.X + rowB.W - 12, Y: rowB.Y + rowB.H/2})
		uiuxSelSettle(tt)
		if set.PeekLen() != 0 || fired != 2 {
			t.Errorf("BlockNode 点行右侧后 Set=%v fired=%d，want 空/2", set.PeekKeys(), fired)
		}
		if !tscPopupOpen(tt) {
			t.Error("BlockNode 行点击后浮层不应关闭")
		}
		// switcher / 复选框仍独立：展开 rd 后点 fe 复选框。
		rd := tcbRow(t, tt, "研发中心")
		tcbClickAt(tt, ui.Point{X: rd.X + 12, Y: rd.Y + rd.H/2})
		uiuxSelSettle(tt)
		if !tscHasRow(tt, "前端组") {
			t.Fatal("BlockNode 下点 switcher 未展开")
		}
		tcbClickCheckName(t, tt, "前端组", 1)
		uiuxSelSettle(tt)
		tcbSetEqual(t, set, "fe")
		if fired != 3 {
			t.Errorf("BlockNode 下点 fe 复选框后 OnChange=%d，want 3", fired)
		}
	})
	t.Run("old-single", func(t *testing.T) {
		def := tscOldTester(t, ui.NewSignal(""), tcbNodes())
		tscOpen(t, def)
		// 空选中时 BlockNode 的静态画面与默认相同（没有选中/悬停底色）；
		// 指针悬停在行中心：默认标题胶囊不覆盖行中心，BlockNode 铺满才有底色。
		def.MoveTo(tcbRow(t, def, "产品部").Center())
		tcbReplay(def)
		defHash := tcbImageHash(def.Image())
		def.Close()

		org := ui.NewSignal("")
		tt := tscOldTester(t, org, tcbNodes(), ant.TreeSelectTreeBlockNode())
		defer tt.Close()
		tscOpen(t, tt)
		tt.MoveTo(tcbRow(t, tt, "产品部").Center())
		tcbReplay(tt)
		if got := tcbImageHash(tt.Image()); got == defHash {
			t.Error("旧 TreeSelect 的 TreeSelectTreeBlockNode 未生效")
		}
		row := tcbRow(t, tt, "研发中心")
		tcbClickAt(tt, ui.Point{X: row.X + row.W - 12, Y: row.Y + row.H/2})
		uiuxSelSettle(tt)
		if org.Get() != "rd" || tscPopupOpen(tt) {
			t.Errorf("旧 TreeSelect BlockNode 点行右空白后 org=%q open=%v，want rd/false", org.Get(), tscPopupOpen(tt))
		}
	})
}

// ---- 15. 外观透传：DefaultExpandAll（Checked） ------------------------------

// TestUIUXTreeSelectTreeDefaultExpandAllChecked 验证 Checked 初始展开全部分支；
// 用户手动折叠后保持（跨帧、程序 Set、关闭重开）；重建控件重新按选项展开。
func TestUIUXTreeSelectTreeDefaultExpandAllChecked(t *testing.T) {
	def := tscTester(t, ui.NewSet[string](), tcbNodes())
	tscOpen(t, def)
	if tscHasRow(def, "前端组") {
		t.Error("默认 TreeSelectChecked 不应初始展开分支")
	}
	def.Close()

	set := ui.NewSet[string]()
	fired := 0
	tt := tscTester(t, set, tcbNodes(),
		ant.TreeSelectTreeDefaultExpandAll(), ant.OnChange(func() { fired++ }))
	defer tt.Close()
	tscOpen(t, tt)
	if !tscHasRow(tt, "前端组") || !tscHasRow(tt, "后端组") {
		t.Fatal("TreeSelectTreeDefaultExpandAll 初始未展开全部分支")
	}
	if fired != 0 {
		t.Errorf("初始展开触发 OnChange=%d，want 0", fired)
	}

	// 用户折叠 rd：保持折叠（多帧 + 程序 Set 也不重新展开）。
	rd := tcbRow(t, tt, "研发中心")
	tcbClickAt(tt, ui.Point{X: rd.X + 12, Y: rd.Y + rd.H/2})
	uiuxSelSettle(tt)
	if tscHasRow(tt, "前端组") {
		t.Error("点 switcher 折叠 rd 后仍显示子节点")
	}
	tcbReplay(tt)
	if tscHasRow(tt, "前端组") {
		t.Error("折叠后多帧未保持")
	}
	set.Add("pm")
	tcbReplay(tt)
	if tscHasRow(tt, "前端组") {
		t.Error("程序 Set 刷新不应重新展开用户已折叠的分支")
	}
	tscAssertSummary(t, tt, "产品部")
	if fired != 0 {
		t.Errorf("程序 Set 触发 OnChange=%d，want 0", fired)
	}

	// 关闭再打开：展开集保留（rd 仍折叠）。
	tr, ok := uiuxSelAccessItem(tt, ui.RolePopUpButton, "")
	if !ok {
		t.Fatal("未找到触发器")
	}
	tcbClickAt(tt, tr.Bounds.Center())
	uiuxSelSettle(tt)
	if tscPopupOpen(tt) {
		t.Fatal("再次点触发器未收起")
	}
	tscOpen(t, tt)
	if tscHasRow(tt, "前端组") {
		t.Error("close-reopen 后用户折叠结果未保持")
	}

	// 重建整个控件：重新按 TreeSelectTreeDefaultExpandAll 初始化。
	set2 := ui.NewSet("be")
	tt2 := tscTester(t, set2, tcbNodes(), ant.TreeSelectTreeDefaultExpandAll())
	defer tt2.Close()
	tscOpen(t, tt2)
	if !tscHasRow(tt2, "前端组") || !tscHasRow(tt2, "后端组") {
		t.Error("重建控件后 TreeSelectTreeDefaultExpandAll 未重新展开全部分支")
	}
}

// ---- 16. 外观透传：DefaultExpandAll（旧单值） ------------------------------

// TestUIUXTreeSelectTreeDefaultExpandAllOldSingle 验证旧单值 TreeSelect 也支持
// TreeSelectTreeDefaultExpandAll：初始全展开、手动折叠后保持、关闭重开保持、
// 重建重置；全展开状态下点叶子仍提交单值并收起。
func TestUIUXTreeSelectTreeDefaultExpandAllOldSingle(t *testing.T) {
	def := tscOldTester(t, ui.NewSignal(""), tcbNodes())
	tscOpen(t, def)
	if tscHasRow(def, "前端组") {
		t.Error("默认旧 TreeSelect 不应初始展开分支")
	}
	def.Close()

	org := ui.NewSignal("")
	tt := tscOldTester(t, org, tcbNodes(), ant.TreeSelectTreeDefaultExpandAll())
	defer tt.Close()
	tscOpen(t, tt)
	if !tscHasRow(tt, "前端组") || !tscHasRow(tt, "后端组") {
		t.Fatal("旧 TreeSelect TreeSelectTreeDefaultExpandAll 初始未展开全部分支")
	}
	// 折叠 rd；关闭重开后仍折叠。
	rd := tcbRow(t, tt, "研发中心")
	tcbClickAt(tt, ui.Point{X: rd.X + 12, Y: rd.Y + rd.H/2})
	uiuxSelSettle(tt)
	if tscHasRow(tt, "前端组") {
		t.Error("旧 TreeSelect 点 switcher 折叠 rd 后仍显示子节点")
	}
	tr, ok := uiuxSelAccessItem(tt, ui.RolePopUpButton, "")
	if !ok {
		t.Fatal("未找到旧 TreeSelect 触发器")
	}
	tcbClickAt(tt, tr.Bounds.Center())
	uiuxSelSettle(tt)
	tscOpen(t, tt)
	if tscHasRow(tt, "前端组") {
		t.Error("旧 TreeSelect close-reopen 后折叠结果未保持")
	}
	if org.Get() != "" {
		t.Errorf("旧 TreeSelect 展开/折叠改了 selected=%q", org.Get())
	}

	// 重建后重新全展开；点叶子仍提交并收起。
	org2 := ui.NewSignal("")
	tt2 := tscOldTester(t, org2, tcbNodes(), ant.TreeSelectTreeDefaultExpandAll())
	defer tt2.Close()
	tscOpen(t, tt2)
	if !tscHasRow(tt2, "前端组") {
		t.Fatal("旧 TreeSelect 重建后未重新全展开")
	}
	tcbClickAt(tt2, tcbRow(t, tt2, "前端组").Center())
	uiuxSelSettle(tt2)
	if org2.Get() != "fe" || tscPopupOpen(tt2) {
		t.Errorf("旧 TreeSelect 全展开点叶子后 selected=%q open=%v，want fe/false", org2.Get(), tscPopupOpen(tt2))
	}
}

// ---- 17. 外观透传：SwitcherIcon --------------------------------------------

// TestUIUXTreeSelectTreeSwitcherIcon 验证自定义分支图标（Checked 与旧单值）：
// 折叠显示 "+"、展开显示 "-"，配置变化仍只展开不勾选/不提交；nil 不启用、
// 打开态与默认逐字节一致。
func TestUIUXTreeSelectTreeSwitcherIcon(t *testing.T) {
	icon := func(expanded bool) ui.Element {
		if expanded {
			return ui.Text("-")
		}
		return ui.Text("+")
	}
	t.Run("checked", func(t *testing.T) {
		set := ui.NewSet[string]()
		fired := 0
		tt := tscTester(t, set, tcbNodes(),
			ant.TreeSelectTreeSwitcherIcon(icon), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tscOpen(t, tt)
		if !tt.HasText("+") {
			t.Error("TreeSelectTreeSwitcherIcon 折叠分支未显示自定义 +")
		}
		rd := tcbRow(t, tt, "研发中心")
		tcbClickAt(tt, ui.Point{X: rd.X + 12, Y: rd.Y + rd.H/2})
		uiuxSelSettle(tt)
		if !tscHasRow(tt, "前端组") || !tt.HasText("-") {
			t.Error("展开分支后未显示自定义 - 或未展开")
		}
		if set.PeekLen() != 0 || fired != 0 {
			t.Errorf("switcher 自定义图标下点箭头改了勾选/回调：Set=%v fired=%d", set.PeekKeys(), fired)
		}
		// 再次点箭头折叠回自定义 +。
		tcbClickAt(tt, ui.Point{X: rd.X + 12, Y: rd.Y + rd.H/2})
		uiuxSelSettle(tt)
		if tscHasRow(tt, "前端组") || !tt.HasText("+") {
			t.Error("折叠后未回到自定义 +")
		}
		// 行标题点击仍切勾选（图标不影响行命中）。
		tcbClickAt(tt, tcbRow(t, tt, "产品部").Center())
		uiuxSelSettle(tt)
		tcbSetEqual(t, set, "pm")
		if fired != 1 {
			t.Errorf("自定义图标下点行标题后 OnChange=%d，want 1", fired)
		}
	})
	t.Run("old-single", func(t *testing.T) {
		org := ui.NewSignal("")
		tt := tscOldTester(t, org, tcbNodes(), ant.TreeSelectTreeSwitcherIcon(icon))
		defer tt.Close()
		tscOpen(t, tt)
		if !tt.HasText("+") {
			t.Error("旧 TreeSelect TreeSwitcherIcon 未显示自定义 +")
		}
		rd := tcbRow(t, tt, "研发中心")
		tcbClickAt(tt, ui.Point{X: rd.X + 12, Y: rd.Y + rd.H/2})
		uiuxSelSettle(tt)
		if !tscHasRow(tt, "前端组") || !tt.HasText("-") {
			t.Error("旧 TreeSelect 展开后未显示自定义 -")
		}
		if org.Get() != "" {
			t.Errorf("旧 TreeSelect 点自定义 switcher 改了 selected=%q", org.Get())
		}
		tcbClickAt(tt, tcbRow(t, tt, "前端组").Center())
		uiuxSelSettle(tt)
		if org.Get() != "fe" || tscPopupOpen(tt) {
			t.Errorf("旧 TreeSelect 点叶子后 selected=%q open=%v，want fe/false", org.Get(), tscPopupOpen(tt))
		}
	})
	t.Run("nil-ignored", func(t *testing.T) {
		if got := tscOpenHash(t, ui.NewSet[string](), ant.TreeSelectTreeSwitcherIcon(nil)); got != 0xd30f868b87ccad66 {
			t.Errorf("TreeSelectTreeSwitcherIcon(nil) 打开态哈希=%016x，want 默认 d30f868b87ccad66", got)
		}
	})
}

// ---- 18. 外观透传组合（Line + BlockNode + DefaultExpandAll + SwitcherIcon） --

// TestUIUXTreeSelectAppearanceCombined 验证四个外观开关组合使用（Checked +
// SHOW_PARENT；旧单值）：行几何与默认一致、全展开、自定义图标、线/整块标题
// 不破坏行点击/复选框/switcher/展开/收起/提交。
func TestUIUXTreeSelectAppearanceCombined(t *testing.T) {
	icon := func(expanded bool) ui.Element {
		if expanded {
			return ui.Text("-")
		}
		return ui.Text("+")
	}
	t.Run("checked", func(t *testing.T) {
		def := tscTester(t, ui.NewSet[string](), tcbNodes())
		tscOpen(t, def)
		defRow := tcbRow(t, def, "研发中心")
		def.Close()

		set := ui.NewSet[string]()
		fired := 0
		tt := tscTester(t, set, tcbNodes(),
			ant.TreeSelectTreeLine(),
			ant.TreeSelectTreeBlockNode(),
			ant.TreeSelectTreeDefaultExpandAll(),
			ant.TreeSelectTreeSwitcherIcon(icon),
			ant.TreeSelectShowCheckedStrategy(ant.TreeSelectShowParent),
			ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tscOpen(t, tt)
		row := tcbRow(t, tt, "研发中心")
		if row != defRow {
			t.Errorf("组合外观改了行几何：%+v，want %+v", row, defRow)
		}
		if !tscHasRow(tt, "前端组") || !tscHasRow(tt, "后端组") || !tt.HasText("-") {
			t.Error("组合外观下未默认全展开或未显示自定义展开图标")
		}

		// 复选框勾 fe：Set {fe}，SHOW_PARENT 摘要“前端组”。
		tcbClickCheckName(t, tt, "前端组", 1)
		uiuxSelSettle(tt)
		tcbSetEqual(t, set, "fe")
		if fired != 1 {
			t.Errorf("组合外观下勾 fe 后 OnChange=%d，want 1", fired)
		}
		tscAssertSummary(t, tt, "前端组")

		// BlockNode 行右空白点击 pm：切勾选并保持打开，摘要加产品部。
		pm := tcbRow(t, tt, "产品部")
		tcbClickAt(tt, ui.Point{X: pm.X + pm.W - 12, Y: pm.Y + pm.H/2})
		uiuxSelSettle(tt)
		tcbSetEqual(t, set, "fe", "pm")
		if fired != 2 {
			t.Errorf("组合外观下点 pm 行右空白后 OnChange=%d，want 2", fired)
		}
		if !tscPopupOpen(tt) {
			t.Error("组合外观下行点击后浮层不应关闭")
		}
		tscAssertSummary(t, tt, "前端组, 产品部")

		// switcher 折叠 rd：子行隐藏、自定义图标回 +、Set 不变。
		rd := tcbRow(t, tt, "研发中心")
		tcbClickAt(tt, ui.Point{X: rd.X + 12, Y: rd.Y + rd.H/2})
		uiuxSelSettle(tt)
		if tscHasRow(tt, "前端组") {
			t.Error("组合外观下点 switcher 未折叠")
		}
		if !tt.HasText("+") {
			t.Error("组合外观折叠后自定义图标未回到 +")
		}
		if fired != 2 || set.PeekLen() != 2 {
			t.Errorf("组合外观折叠改值/回调：Set=%v fired=%d", set.PeekKeys(), fired)
		}
	})
	t.Run("old-single", func(t *testing.T) {
		org := ui.NewSignal("")
		tt := tscOldTester(t, org, tcbNodes(),
			ant.TreeSelectTreeLine(),
			ant.TreeSelectTreeBlockNode(),
			ant.TreeSelectTreeDefaultExpandAll(),
			ant.TreeSelectTreeSwitcherIcon(icon))
		defer tt.Close()
		tscOpen(t, tt)
		if !tscHasRow(tt, "前端组") || !tt.HasText("-") {
			t.Error("旧 TreeSelect 组合外观下未全展开或未显示自定义图标")
		}
		rd := tcbRow(t, tt, "研发中心")
		tcbClickAt(tt, ui.Point{X: rd.X + 12, Y: rd.Y + rd.H/2})
		uiuxSelSettle(tt)
		if tscHasRow(tt, "前端组") || !tt.HasText("+") {
			t.Error("旧 TreeSelect 组合外观下折叠失败或图标未回到 +")
		}
		// 再展开（自定义 + → -），确认仍可展开，然后点叶子提交并收起。
		tcbClickAt(tt, ui.Point{X: rd.X + 12, Y: rd.Y + rd.H/2})
		uiuxSelSettle(tt)
		if !tscHasRow(tt, "前端组") || !tt.HasText("-") {
			t.Fatal("旧 TreeSelect 组合外观下再次展开失败")
		}
		tcbClickAt(tt, tcbRow(t, tt, "前端组").Center())
		uiuxSelSettle(tt)
		if org.Get() != "fe" || tscPopupOpen(tt) {
			t.Errorf("旧 TreeSelect 组合外观点叶子后 selected=%q open=%v，want fe/false", org.Get(), tscPopupOpen(tt))
		}
	})
}
