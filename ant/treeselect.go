package ant

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// TreeSelect 树形下拉选择（antd TreeSelect）：触发器显示当前选中
// 节点，点击展开含树形结构的浮层，选中节点后浮层收起；选中变化经共享选项
// OnChange 回调，读取 selected.Peek() 即可：
//
//	ant.TreeSelect(org, []ant.TreeNode{
//	    {Label: "研发部", Key: "rd", Children: []ant.TreeNode{
//	        {Label: "前端组", Key: "fe"},
//	    }},
//	}, ant.OnChange(func() { app.setOrg(org.Peek()) }))
//
// 状态绑定为 *ui.Signal[string]（节点 Key）。共享选项 Size / Disabled / OnChange /
// Placeholder / AllowClear / AriaLabel / Invalid（含 Warning）可用；Loading /
// OnClick 不生效。
//
// 与 antd TreeSelect 一致：点击分支/叶子的标题行即选中并收起浮层（父分支也可
// 选）；点击节点前的展开箭头（switcher）只展开 / 折叠、不选中、不收起。键盘：
// Tab 进树后 ↑/↓/Home/End 移动高亮、→/← 展开收起或进出子节点、Enter 提交当前
// 高亮并收起、Esc 取消高亮并还原。方向键移动高亮时不提交（等 Enter 或点击）。
// 浮层展开集是控件内部 *ui.Set 信号，跨开关保留浏览进度。
func TreeSelect(selected *ui.Signal[string], nodes []TreeNode, opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := ui.Untrack(c.Theme)

	open := ui.NewSignal(false)
	// treeSel 是浮层里的高亮 / 键盘当前行；只有点击行或 Enter/双击才提交到
	// selected。方向键只移动高亮（Maintain treeSel），Esc/收起时还原。
	treeSel := ui.NewSignal(selected.Peek())
	// 逐节点展开集合（控件自管，跨浮层开关保留展开进度）。
	expanded := ui.NewSet[string]()
	suppress := ""
	// keyNav 标记“接下来 40ms 内的 treeSel 变化来自树上的按键（↑↓/Home/End 或
	// typeahead）”：键盘只移动高亮，等 Enter（treeOnActivate）或鼠标点击才提交。
	// 鼠标点击没有这个标记，所以点击行立即提交并收起（antd TreeSelect 语义）。
	keyNav := false
	var keyTimer func()
	ui.Watch(selected.Get, func(v, _ string) {
		if treeSel.Peek() != v {
			// 程序写 selected（或清空）：同步高亮但不提交、不触发 OnChange。
			suppress = v
			treeSel.Set(v)
		}
	})
	// 浮层收起（Esc / 再次点触发器 / 外部收起）时撤销未提交的键盘高亮，回到
	// 真正已选的值；点击行 / Enter 提交时 treeSel 已等于 selected，不会改变。
	ui.Watch(open.Get, func(on, prev bool) {
		if on || !prev {
			return
		}
		keyNav = false
		if keyTimer != nil {
			keyTimer()
			keyTimer = nil
		}
		if treeSel.Peek() != selected.Peek() {
			suppress = selected.Peek()
			treeSel.Set(selected.Peek())
		}
	})
	commit := func(key string) {
		keyNav = false
		if keyTimer != nil {
			keyTimer()
			keyTimer = nil
		}
		changed := selected.Peek() != key
		if changed {
			selected.Set(key)
		}
		open.Set(false)
		// OnChange 只在值真正变化时回调（重选同一个节点不重复触发）。
		if changed && cfg.onChg != nil {
			cfg.onChg()
		}
	}
	treeFirst := true
	ui.Watch(treeSel.Get, func(v, _ string) {
		if treeFirst {
			treeFirst = false
			return
		}
		if suppress == v {
			suppress = ""
			return
		}
		if !keyNav {
			// 鼠标点击行：TreeBase List 改 treeSel 时没有按键标记 → 提交并收起。
			commit(v)
		}
		keyNav = false
		if keyTimer != nil {
			keyTimer()
			keyTimer = nil
		}
		// 键盘（↑↓/Home/End/typeahead）只改高亮不提交；等 Enter（treeOnActivate）或点击。
	})

	// 触发器本身作为浮层的 anchor（保证浮层紧贴触发器下方）。
	trigger := triggerBox(t,
		func() string { return triggerSelectedText(selected.Get(), nodes, cfg.placeholder()) },
		func() bool { return selected.Get() == "" },
		cfg,
		func() {
			if selected.Peek() == "" {
				return
			}
			selected.Set("")
			if cfg.onChg != nil {
				cfg.onChg()
			}
		},
		open.Get,
	)
	trigger.Role(ui.RolePopUpButton).Focusable().FocusRing(false)
	if cfg.label == "" {
		// 显式给触发器一个干净的可访问名（当前节点 Label / 占位），不再由子元素
		// 文本与清除按钮的「清空选择」拼成「前端组 清空选择」。
		trigger.Label(func() string { return triggerSelectedText(selected.Get(), nodes, cfg.placeholder()) })
	}
	if cfg.disabled {
		trigger.Disabled(true).DimDisabled(false)
	} else {
		trigger.OnClick(func() {
			// 与 SelectMulti / Popconfirm / ColorPicker 同款 toggle：再点触发器收起浮层。
			open.Set(!open.Peek())
		})
		trigger.OnKey(func(k ui.KeyEvent) bool {
			if k.Mods != 0 {
				return false
			}
			switch k.Key {
			case ui.KeyEnter, ui.KeySpace:
				open.Set(!open.Peek())
				return true
			case ui.KeyDown:
				if !open.Peek() {
					open.Set(true)
				}
				return true
			}
			return false
		})
	}
	ui.PopoverBase(trigger, open, func(panel ui.Element) {
		internal.PopupPanelSlide(t, panel)
		// 与 Select / Cascader 一致：下拉最小宽度对齐触发器（antd
		// popupMatchSelectWidth 默认开启）。
		if w := trigger.Bounds().W; w > 0 {
			panel.Style(s.MinWidth(w))
		}
		box := ui.Column().
			Style(s.Width(t.Space(56)), s.MaxHeight(t.Space(40)), s.Padding(t.Space(1)))
		box.Children(func() {
			// antd TreeSelect 下拉在固定高度内滚动（rc-tree-select 的虚拟列表）：
			// 之前只给 Column 加 MaxHeight，TreeBase 仍按全部条目高度向下布局，
			// 超出的行会直接画到面板外（W260 open：部门-06 半裁切、07/08 溢出）。
			// 这里把 Tree 放进带 MaxHeight 的纵向滚动容器，面板高度保持不变
			// （4 + 152 + 4 = 160 = MaxHeight(t.Space(40))）。
			ui.Box().Style(
				s.Width(s.Fill),
				s.MaxHeight(t.Space(38)),
				s.Overflow(s.Scroll),
			).Children(func() {
				tree := Tree(nodes,
					TreeSelected(treeSel),
					TreeExpanded(expanded),
					treeSize(cfg.controlSize()),
					// Enter / 双击（ui.TreeBase 的 OnActivate）提交当前高亮行并收起。
					treeOnActivate(commit),
				)
				// 树上任何按键先打上 keyNav 标记（先于 TreeBase List 自己的按键处理），
				// 这样 ↑↓/Home/End/typeahead 改 treeSel 时不会被误当成鼠标点击提交。
				tree.OnKey(func(k ui.KeyEvent) bool {
					keyNav = true
					if keyTimer != nil {
						keyTimer()
					}
					keyTimer = c.After(40*time.Millisecond, func() {
						keyTimer = nil
						keyNav = false
					})
					return false // 不吞键：继续交给 TreeBase List 做方向键 / typeahead / Enter
				})
			})
		})
	})
	return trigger
}

// triggerSelectedText 触发器文字：selected 为 key，翻译成节点 Label。
func triggerSelectedText(selected string, nodes []TreeNode, placeholder string) string {
	if selected == "" {
		return placeholder
	}
	if label, ok := findTreeNodeLabel(nodes, selected); ok {
		return label
	}
	return selected
}

// findTreeNodeLabel 递归查 key 对应的 Label。
func findTreeNodeLabel(nodes []TreeNode, key string) (string, bool) {
	if n, ok := findTreeNode(nodes, key); ok {
		return n.Label, true
	}
	return "", false
}

// findTreeNode 递归查 key 对应的节点。
func findTreeNode(nodes []TreeNode, key string) (TreeNode, bool) {
	for _, n := range nodes {
		k := n.Key
		if k == "" {
			k = n.Label
		}
		if k == key {
			return n, true
		}
		if len(n.Children) > 0 {
			if c, ok := findTreeNode(n.Children, key); ok {
				return c, true
			}
		}
	}
	return TreeNode{}, false
}

// TreeSelectCheckStrictly 设置 TreeSelectChecked 的父子勾选是否完全解耦
// （antd TreeSelect 的 treeCheckStrictly，默认 false）。
//
// true 时父子勾选互不传导、不产生半选：checked 集合的成员即实际勾选，勾选/取消
// 只改当前节点，触发器按树前序显示 Set 中所有存在的已选节点（含父分支）。
// false 时沿用 Tree 的三态传导（父子全选/半选联动），触发器只显示全选叶子。
// 本选项仅 TreeSelectChecked 读取；旧单值 TreeSelect 与其它控件忽略它。
func TreeSelectCheckStrictly(b bool) ControlOption {
	return func(c *controlConfig) { c.treeCheckStrictly = b }
}

// TreeSelectChecked 可勾选的树形下拉多选（antd TreeSelect 的 treeCheckable
// 入口）；旧单值 TreeSelect(selected *ui.Signal[string], …) 的签名、交互、外观
// 与测试全部保持不变，二者互不影响。
//
// checked 是勾选状态的真源（*ui.Set[string]，不可为 nil；传 nil 按包 nil 契约
// 在构建期 panic）。非严格模式（默认）下它使用 TreeChecked 的规范 checkedKeys：
// 全选叶子 + 完全选中的父分支，半选父分支不写入、由树结构实时推导；严格模式
// （TreeSelectCheckStrictly(true)）下 Set 成员就是实际勾选，父子解耦且无半选。
// 用户勾选/取消会把规范化后的新集合写回 checked，然后调用一次共享 OnChange
// （无参数，读取 checked.Peek()/PeekKeys()）；程序写 checked 只刷新界面/摘要，
// 不触发 OnChange。Set 中不存在于树的未知 Key 被忽略（下次用户写回时剔除）。
//
// 触发器摘要对齐上游默认 SHOW_CHILD（非严格模式）：只显示全选叶子的 Label
// （含完全选中父分支下的叶子），按树前序以 ", " 连接，不显示仅半选或已被叶子
// 代表的父节点；严格模式显示 Set 中所有已选节点的 Label（树前序，含父分支）。
// 摘要取节点 Label，Label 为空时回退节点 Key（空 Key 回退 Label），两者都空则
// 跳过该节点；全部已选节点都没有可显示文字时按无选中显示 Placeholder。未知
// Key 不显示为原文（与 TreeChecked 忽略未知 Key 一致）。无选中显示 Placeholder。
// 文字单行省略、不引入 tag/换行，不增高触发器；旧单值触发器不变。
//
// 共享选项 Size / Disabled / OnChange / Placeholder / AllowClear / AriaLabel /
// Invalid / Warning 生效（Loading / OnClick 不生效，与旧 TreeSelect 一致）；
// TreeSelectCheckStrictly 仅本入口读取。无选中时 AllowClear 按钮隐藏；有可显示
// 选中项时显示清除按钮，点击清空 checked 并恰调用一次 OnChange（Set 本来为空
// 时不清空、不回调）。Disabled(true) 只禁止打开/触发与清除，不清空已有 Set。
//
// 浮层复用 Tree 的三态复选框（TreeCheckable / TreeChecked / TreeCheckStrictly /
// TreeExpanded / TreeSelected / TreeOnCheck），并做 TreeSelect 专属交互：
//   - 点击节点标题 / 整行（复选框与展开箭头自身的命中区除外）切换该行勾选，
//     浮层保持打开；该行同时成为键盘当前行/高亮（控件内部状态，不提交单值
//     selected 语义）。TreeNode.Disabled 的节点不可由用户勾选（标题/整行点击
//     也不切换），程序 Set 仍可显式包含它。
//   - 点击复选框只切换勾选，不改当前行高亮，不展开、不收起。
//   - 点击 switcher 只展开/折叠，不勾选、不高亮、不收起；折叠分支上的勾选仍
//     包含隐藏后代（Tree 的三态传导语义）。
//   - 键盘：Tab 把树作为一个焦点站；↑/↓/Home/End 移动当前行，→/← 展开折叠或
//     进出子节点；Space 与 Enter 都切换当前行勾选且**不关闭浮层、不展开分支**
//     （对齐 rc-tree-select：checkable 等价 multiple，Enter 走勾选而不是提交；
//     本库 Space 同样切勾选）。带修饰键的 Space/Enter 不处理。方向键移动当前
//     行不触发 OnChange；禁用当前行上 Space/Enter 无操作（吞掉）。
//   - Esc、点击外部、再次点击触发器都会收起浮层，不改 checked、不回调；展开
//     集合由控件内部持有，跨开关保留（程序 Set 刷新也不重置）；重建整个控件时
//     内部展开与当前行重新开始（不暴露 Expanded 选项）。
//
// 无障碍：触发器是 RolePopUpButton，读屏名为 AriaLabel（显式给出时）否则为
// 当前摘要 / 占位文字；浮层是 RoleTree + RoleTreeItem，Tab 仍只停在触发器和树
// （复选框不新增 Tab 站）。与 TreeCheckable 相同的已知 MyGo 边界：当前
// RoleTreeItem 的 presentational 语义使树内复选框的 RoleCheckBox / Checked /
// AccessMixed / Disabled / Label 不进入无障碍树，仅暴露树行本身的 Selected /
// Expanded / 焦点；不宣称完整读屏复选语义。
//
// 与上游差异：Set 是 Tree 的规范全集（非严格含被叶子代表的父分支），而上游
// SHOW_CHILD 对外回传/显示过滤后的 keys；本地 OnChange 无参数，调用方读 Set
// 全集。非严格摘要按上游 SHOW_CHILD 的过滤规则取“全选叶子”；被禁用而无法
// 带选后代的显式已选分支（没有任何已选子项）保留自身 Label，避免选中后摘要
// 为空。不提供 search / labelInValue / tags / maxCount / showCheckedStrategy
// 选项（固定为默认 SHOW_CHILD / 严格全量）、无复选框的 multiple、draggable、
// loadData、treeTitleRender 等；旧 TreeSelect 的 OnActivate 单值提交语义不用于
// 本入口。勾选并由 Tree 既有实现承担三态/Disabled/单 mark 绘制与读屏边界。
func TreeSelectChecked(checked *ui.Set[string], nodes []TreeNode, opts ...ControlOption) ui.Element {
	if checked == nil {
		panic("ant.TreeSelectChecked: checked is nil")
	}
	c := ui.Current()
	cfg := &controlConfig{}
	applyOptions(cfg, opts)
	t := ui.Untrack(c.Theme)
	strict := cfg.treeCheckStrictly

	checkInfo := treeCheckIndex(nodes, treeSelectNodeKey)
	labels := treeSelectNodeLabels(nodes)

	open := ui.NewSignal(false)
	// treeSel 只维护浮层里的当前行/键盘高亮（与旧 TreeSelect 的内部高亮类似），
	// 不是对外状态；本入口没有单值 selected 信号。由 Tree 的 listSel 同步写入。
	treeSel := ui.NewSignal("")
	// 控件自持展开集，跨浮层开关与程序 Set 刷新保留；不暴露。
	expanded := ui.NewSet[string]()

	summary := func() string {
		return treeSelectCheckedSummary(checkInfo, labels, checked, strict)
	}
	// TreeOnCheck 只在用户经复选框、整行点击、Space/Enter（或双击激活）改选后
	// 调用一次，此时 Tree 已把新集合写回 checked 并必然改变了集合；程序写 Set
	// 不进入这里。回调无参数，调用方读 checked.Peek()。
	onTreeCheck := func(_, _ []string) {
		if cfg.onChg != nil {
			cfg.onChg()
		}
	}

	trigger := triggerBox(t,
		summary,
		func() bool { return summary() == "" },
		cfg,
		func() {
			if checked.PeekLen() == 0 {
				return
			}
			if checked.Clear() && cfg.onChg != nil {
				cfg.onChg()
			}
		},
		open.Get,
	)
	trigger.Role(ui.RolePopUpButton).Focusable().FocusRing(false)
	if cfg.label == "" {
		// 显式 AriaLabel 由 triggerBox 设置；否则读屏名为当前摘要（空则占位），
		// 不让子元素（清除按钮「清空选择」等）拼进名字。
		trigger.Label(func() string {
			if s := summary(); s != "" {
				return s
			}
			return cfg.placeholder()
		})
	}
	if cfg.disabled {
		// 只禁触发/开合/清除；不清空已选 Set，程序写 Set 仍刷新摘要。
		trigger.Disabled(true).DimDisabled(false)
	} else {
		trigger.OnClick(func() {
			// 与旧 TreeSelect 相同的 toggle：再次点触发器收起浮层，不改值。
			open.Set(!open.Peek())
		})
		trigger.OnKey(func(k ui.KeyEvent) bool {
			if k.Mods != 0 {
				return false
			}
			switch k.Key {
			case ui.KeyEnter, ui.KeySpace:
				open.Set(!open.Peek())
				return true
			case ui.KeyDown:
				if !open.Peek() {
					open.Set(true)
				}
				return true
			}
			return false
		})
	}
	ui.PopoverBase(trigger, open, func(panel ui.Element) {
		internal.PopupPanelSlide(t, panel)
		// 与旧 TreeSelect / Select / Cascader 一致：下拉最小宽度对齐触发器。
		if w := trigger.Bounds().W; w > 0 {
			panel.Style(s.MinWidth(w))
		}
		box := ui.Column().
			Style(s.Width(t.Space(56)), s.MaxHeight(t.Space(40)), s.Padding(t.Space(1)))
		box.Children(func() {
			// 与旧 TreeSelect 相同的固定高度滚动视口（Tree 超出行不溢出面板）。
			ui.Box().Style(
				s.Width(s.Fill),
				s.MaxHeight(t.Space(38)),
				s.Overflow(s.Scroll),
			).Children(func() {
				Tree(nodes,
					TreeCheckable(),
					TreeChecked(checked),
					TreeCheckStrictly(strict),
					TreeExpanded(expanded),
					TreeSelected(treeSel),
					TreeOnCheck(onTreeCheck),
					treeSize(cfg.controlSize()),
					// 私有：整行/标题点击与 Enter 切勾选且不关闭、不展开、不提交
					// 单值；复选框与 switcher 的独立命中区保持原语义。
					treeCheckRowClick(),
				)
			})
		})
	})
	return trigger
}

// treeSelectNodeKey 与 Tree 的节点 Key 回退规则一致：Key 留空时用 Label。
func treeSelectNodeKey(n TreeNode) string {
	if n.Key != "" {
		return n.Key
	}
	return n.Label
}

// treeSelectNodeLabels 按与 treeCheckIndex 相同的前序（重复 Key 只取首项并跳过
// 其子树）收集 Key → Label，供触发器摘要按树前序取 Label。
func treeSelectNodeLabels(nodes []TreeNode) map[string]string {
	labels := make(map[string]string, len(nodes))
	var walk func([]TreeNode)
	walk = func(ns []TreeNode) {
		for _, n := range ns {
			k := treeSelectNodeKey(n)
			if _, seen := labels[k]; seen {
				continue
			}
			labels[k] = n.Label
			if len(n.Children) > 0 {
				walk(n.Children)
			}
		}
	}
	walk(nodes)
	return labels
}

// treeSelectCheckedSummary 生成 TreeSelectChecked 的触发器摘要：
//   - 非严格（strict=false）：按 Tree 的三态规范化视图，取全选节点中相当于
//     上游 SHOW_CHILD 过滤后保留的那些——普通情况下即全选叶子（完全选中父分支
//     下的叶子在视图里也已全选）；父分支的子节点既有全选项且全部（未禁用）子
//     节点都全选时省去父分支本身。被禁用、没有已选子项的显式已选父分支保留
//     自身 Label；半选父分支不显示；
//   - 严格（strict=true）：显示 Set 存在成员的全部节点 Label（树前序），不折叠
//     父子、不做 SHOW_CHILD 过滤。
//
// 顺序固定为树前序；Label 空回退 Key，两者都空跳过。未知 Key 不显示。开头用
// checked.Len() 订阅整个 Set，使程序写 Set / 用户勾选都即时刷新文字；PeekHas
// 只读不额外订阅。无任何可显示项时返回 ""（触发器按 Placeholder 渲染）。
func treeSelectCheckedSummary(info *treeCheckInfo, labels map[string]string, checked *ui.Set[string], strict bool) string {
	if checked.Len() == 0 {
		return ""
	}
	raw := make(map[string]bool, len(info.keys))
	for _, k := range info.keys {
		if checked.PeekHas(k) {
			raw[k] = true
		}
	}
	var view treeCheckView
	if strict {
		view = treeCheckStrictView(info, raw)
	} else {
		view = treeCheckFill(info, raw)
	}
	var parts []string
	add := func(k string) {
		label := labels[k]
		if label == "" {
			label = k
		}
		if label != "" {
			parts = append(parts, label)
		}
	}
	if strict {
		for _, k := range view.checkedKeys {
			add(k)
		}
		return strings.Join(parts, ", ")
	}
	for _, k := range info.keys {
		if !view.checked[k] {
			continue
		}
		ent := info.nodes[k]
		if ent != nil && len(ent.children) > 0 {
			some, every := false, true
			for _, ck := range ent.children {
				ce := info.nodes[ck]
				disabled := ce != nil && ce.disabled
				if view.checked[ck] {
					some = true
				}
				if !disabled && !view.checked[ck] {
					every = false
				}
			}
			// 上游 SHOW_CHILD：子项里已有被选中的，且每个子项都已全选或禁用
			// （被父分支的选中代表），则摘要省去父分支，只留其全选叶子/后代。
			if some && every {
				continue
			}
		}
		add(k)
	}
	return strings.Join(parts, ", ")
}
