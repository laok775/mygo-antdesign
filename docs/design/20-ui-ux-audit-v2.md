# 20 · v2 全控件 + Gallery 深度 UI/UX 审核（antd 6.7.2）

> 执行日期：2026-12-24 ~ 2026-12-25（Round 3 追加至 2026-12-25）。范围：v2 桌面 `ant` 全控件、**105 个控件页 / 389 个示例**，以及 Gallery 壳层（首页 / 侧栏 / 页头 / 工具条 / 示例卡 / 代码区）。
> 基线提交：Round 1/2 起点 `ee8e7e9`，Round 3 起点 `f8963ca`。原始审核报告、探针与截图在 `.audit/round1/`、`.audit/round2/`、`.audit/round3/`（gitignore，不入库）；**§4–§8 是 Round 1/2 当时的历史记录，最终状态与 Round 3 结果以 §9 为准**。
> 本文是 [11 · antd 6.7.2 一致性审核台账](11-antd-audit.md)（v1.0 时期）的 v2 续篇，并更正其中若干已经过时的结论；未覆盖的旧台账内容仍作历史参考。

## 1. 目标、范围与方法

**目标**：不只看“能不能用”，而是逐控件、逐 Gallery 页检查四件事：

1. 是否遵守 **antd 6.7.2** 的规范（默认值、状态色、尺寸档、ARIA / 键盘交互、动效）；
2. 在合规前提下，UI 细节、交互反馈、动画、层次与审美能否更好；
3. 示例描述 / 页面文案 / 代码片段是否与真实实现一致，是否存在误导；
4. Gallery 壳层在宽 / 窄屏、主题 / 尺寸切换、搜索、对比、代码展开与长内容下是否完整、可读、可操作。

**方法**：

- `ui-ux-pro-max` 本地检索库（无障碍、交互、响应式、对比度、动效等经验条目）作为启发式清单；
- 以 antd 6.7.2 组件文档与 `es/**` 源码为准（不凭记忆；关键结论如 Radio.Button 默认 `outline`、Table size 映射、Title 行高均附源码依据，见 `.audit/round1/`）；
- 使用 MyGo `ui.Tester` 的 **可访问性树**、`AccessByRole` / `AccessAll` 状态断言、**像素探针**（颜色 / 几何 / 中间帧）与 Gallery 离屏截图交叉验证；
- 每个域只读审核 → Lead 汇总 → 按写入范围并行修复 → 同域只读复审。**不以“测试绿”替代视觉 / 可访问性检查**。

**组织方式**：

1. **Round 1 审核**：16 个子智能体（按钮/滑块、排版/主题、布局、文本输入、表单/日期、基础选择、Select 家族、数据展示 1/2、数据/表格/上传、反馈浮层、导航、原生补充、Gallery 壳层、Gallery 示例卡、Gallery 工具条），逐控件页 / 逐 Gallery 页出报告与证据。
2. **Round 1 修复**：Lead 建立 `.audit/round1/findings-index.md` 并拆分互不重叠的写范围；14 个修复任务 + Lead 负责跨域项（`feedback_more.go`、`bridge.go`、`internal/style.go`、`samples/`、`tools/statecapture/`）。每个域只改自己的文件，测试辅助函数加域前缀避免重名。
3. **Round 2 复审**：同一 16 个代理只读复看，逐项核对 P0/P1、回归与新风险。共发现 **4 项新 P1**，再由 Lead 修复并补测试，4 项均闭环后签收。
4. **集成**：全量重拍截图基线、跑全仓测试与静态检查，统一清理文档计数与旧结论。
5. **Round 3（P2 清零）**：用户指出 NumberInput 截图问题并要求“未解决项全部解决”；14 个域并行修复仍开放的 P2（并补做原接受边界 TimeInput 面板、ShortcutRecorder 自绘等），2 个域只读盘点 Gallery 示例覆盖并转交修复；随后追加“动效重点对齐 antd”。结果见 §9。

**不在范围**：`ant-mobile` 的 antd-mobile 规范审核（见 [16-mobile](16-mobile.md)）；真实屏幕阅读器 / 真机触屏的人工验收；RTL 与系统缩放可访问性；MyGo 上游引擎缺陷（仅登记边界）。

## 2. Round 1 规模与分布

共 16 个域，发现 **P0 1 项、P1 63 项、P2 177 项**，另有 P3 4 项、Polish 8 项。

| 域 | P0 | P1 | P2 | 备注 |
| --- | ---: | ---: | ---: | --- |
| Button / Slider / Rating / FloatButton | 0 | 4 | 8 | |
| Typography / Theme / Divider / Link | 0 | 4 | 7 | |
| Layout（Space/Flex/Affix/Anchor 等） | 0 | 2 | 11 | |
| TextInput / TextArea / Search / EditableText | 0 | 4 | 11 | |
| Forms / Date / Time / Mentions / Autocomplete / ColorPicker | 0 | 6 | 12 | Polish 3 |
| Selection（Checkbox/Radio/Switch/Toggle/Segmented） | 0 | 7 | 6 | |
| Select / Tree / TreeSelect / Cascader / Dropdown | 0 | 5 | 16 | P3 2 |
| 数据展示（Tag/Badge/Avatar/Card/Empty/Result/Skeleton…） | 0 | 3 | 12 | |
| 数据展示高级（Collapse/Descriptions/Timeline/List/Image…） | **1** | 1 | 11 | P0：CollapseGhost 内容全空白 |
| Table / Pagination / Upload / Carousel / QRCode | 0 | 3 | 22 | |
| Feedback（Modal/Confirm/Message/Notification/Tooltip/Tour/Drawer…） | 0 | 8 | 14 | |
| Navigation（Tabs/Steps/Transfer/Sidebar） | 0 | 6 | 15 | Polish 4 |
| Native（EditableText/OTP/FindBar/ShortcutRecorder…） | 0 | 2 | 11 | |
| Gallery 壳层（首页/侧栏/页头） | 0 | 2 | 9 | Polish 4 |
| Gallery 示例卡 / 代码视图 | 0 | 2 | 4 | P3 2 |
| Gallery 工具条（响应式/对比/可访问性） | 0 | 4 | 8 | |
| **合计** | **1** | **63** | **177** | P3 4、Polish 8 |

## 3. P0 / P1 结果

### 3.1 P0（1 项，已修）

| ID | 问题 | 根因与修复 |
| --- | --- | --- |
| D2-P0-01 | `CollapseGhost` 展开后的内容被画成全空白（滚到视口内仍无正文） | `ant/collapse.go` 在 ghost 模式下仍套 `ClipInset` / Overlay 裁剪，把内容裁掉；ghost 改回只保留 `Width(Fill)`，不上 `ClipInset`。有滚动态像素回归测试 `TestDisplay2CollapseGhostPaintsInScrolledHost`；Gallery 亮/暗截图复核。 |

### 3.2 Round 1/2 P1（63 项，历史）：**59 项完全关闭，1 项部分关闭，3 项明确接受 / 转后续**

> Round 3 已关闭其中的 ⚠️ 项（Slider 值气泡、TimeInput 面板、Transfer 全选/反选下拉、ShortcutRecorder 自绘、HighContrast 浅主色焦点），详见 §9.3；下表保留 Round 1/2 当时状态。

状态：✅ 已关闭；⚠️ 部分关闭或按边界接受（均在 §5 记录）。

| 域 | P1 结果 | 关键修复 / 变更 |
| --- | --- | --- |
| Button/Slider | P1-01 ✅ P1-02 ✅ **P1-03 ⚠️ 部分** P1-04 ✅ | 紧凑档 RangeSlider 用应用层高度钉住原生 20/28px，消除游离刻度/月牙残影；Slider 焦点手柄 12px + 2.5px 主色 + halo，RangeSlider `FocusWithin` 并抹掉原生括号；**所有 Slider/RangeSlider 示例补实时读数**（`音量：30 · 评分：3` / `当前区间：…`），控件级 hover/focus 值气泡仍留后续；FloatButton square+description 去掉 `SingleLine` + `MinWidth` + 横向 padding，紧凑档 `HELP` 不再截成 `HE…`。 |
| Typography/Theme | 4/4 ✅ | Title H1–H5 用 `FixedLineHeight` 精确落 46/38/32/28/24px；HighContrast 派生文字色加深、焦点环改主色（默认主色对白 4.10:1）、默认主题外 Focus 不变；Link 示例/godoc 改为“系统浏览器打开，应用内路由请用原生 `ui.Link` / OnClick”；Locale 示例 `OnCleanup` 复位 + **Gallery 切页前复位**（Round 2 补），消除离开页面后首个新页仍显示 OK/Cancel。 |
| Layout | 2/2 ✅ | `SpaceCompact` 默认不再强制首项 `Grow`（自然宽）；新增 `SpaceCompactGrowFirst`（`SpaceCompactBlock` 保留为兼容别名并标 `Deprecated:`）用于输入占满；Example 同步。Anchor 当前项加 `Current(ui.CurrentLocation)`，点击 / 回车都能读屏感知。 |
| TextInput | 4/4 ✅ | TextArea clear 移入框内右上角（Row 内 `Grow` 输入区 + 固定宽 clear）；TextInputBuffer 外层/内层 `Height(Fill)/MinHeight(0)/Overflow(Clip)`，多行 buffer 不再溢出 32px 框；EditableText 重写为常驻铅笔 + 单击/键盘进入、Enter/失焦保存、Esc 取消；`tools/statecapture` 加 `settle()` 推进 `Transition` 后再截图（hover / pressed 像素断言）。 |
| Forms | 5/6 ✅，F06 ⚠️ 接受 | Autocomplete 键入即触发 OnChange（去重）；Mentions ↑↓/Enter/Esc + listbox/option/selected 语义；Inline Form 内 Date/Time/DateRange 改 `Width(Fill)` 不压右侧按钮；FormItem 校验改 touched 门控（首帧不报错、首次值变化后校验，静态错误仍立即）；label→可访问名 / 点标签聚焦 / 错误 RoleAlert / 描述关联，显式 AriaLabel 优先；ColorPicker 尺寸与打开光环；RangeCalendar 按内容宽排布、翻月箭头回位；水平 Form 标签显示冒号。F06 TimeInput 是 MyGo 分段式输入、无 antd 下拉时间面板，按原生边界记录。 |
| Selection | 7/7 ✅ | ToggleGroup 文案改 **outline**（主色描边 + 主色字）；Segmented / ToggleGroup 补 hover / pressed；Checkbox/Radio 焦点环只圈 16px 本体；Switch 紧凑档扩轨宽/缩间隙，轨道文字不裁；RadioGroup 默认横向；SwitchWithLabel 可用可见文案作可访问名，显式 AriaLabel 优先。 |
| Select 家族 | 5/5 ✅ | TreeSelect 弹层内部滚动；SelectMulti 标签 Wrap、触发器随行增高；Cascader/TreeSelect 聚焦主色描边 + 2px 光环；Cascader 重开恢复路径、active 列；暗色浮层用 `BgElevated`；Dropdown 32px/危险/hover、菜单语义；Tree 展开箭头不选中节点；Select clear/arrow 互斥、多选禁用/上限/高度。SEL-11（Tree aria-selected）、SEL-13（Search popup 下边框 3px）定为 P2。 |
| Display 基础 | 3/3 ✅ | `CardBordered(false)` 加阴影；`CardHoverable` 三层阴影过渡；无标题 `CardExtra` 始终右对齐；Result 长标题/副标题换行；Badge processing 1.2s 脉冲（曲线已由 Round 89 §97 对齐 CSS ease-in-out）；Avatar 方形圆角 / 各档字号；Badge/Avatar 反色恒白；Tag 预设/自定义色示例补齐。 |
| Display 高级 | 1/1 + P0 ✅ | Collapse `Expanded(isOpen)` + 200ms 高度/透明度动效；CollapseGhost 修复；Result/Descriptions 间距与换行；新增独立 Collapsible / Accordion / Masonry / BorderBeam 示例；**Collapsible / Accordion 补 200ms 高度 + 透明度过渡**（Round 2 发现旧文案称有动画但实际硬切，已补实现并加中间帧测试）。List 末行 1px 底边仍为 P2。 |
| Data | 3/3 ✅ | Table 尺寸重新映射（不传 16×16 / Middle 12×8 / Small 8×8 / Large 16×16）并补测试与示例第三张；分页“选项”三只各自独立 page 信号（不再 28 页被钳回 2 页）；Upload 用唯一 Key（空路径也稳定）并修正删除；行 hover / 排序底色 / 选中 hover / 汇总行 / 表头边框 / aria-sort / Pagination disabled 语义。 |
| Feedback | 8/8 ✅ | Modal 窄窗边距 + 长文滚动（footer 固定）；Confirm 默认 416px / 无关闭 / warning 图标；Notification 默认 stack（最新在顶、>3 条折叠缩放/裁切、悬停展开，Round 11 对齐；含 Dynamic 重建后的重排，Round 2 NEW-01）；Tour 改真模态（DialogBase，Esc / 方向键 / 焦点隔离）；Tooltip 长文 250px 换行、默认延迟 100ms；Drawer 贴边 / 关闭按钮 / 宽度下限 160px；Message 长文换行 + 默认 3s；Alert 带描述度量；Banner 默认 warning；Popconfirm 图标/描述色；Popover 去多余分割线。Mentions / Anchor / FloatButton 由 Lead 补。 |
| Navigation | 5/6 ✅，NAV-P1-06 ⚠️ 部分 | Tabs 居中改逐页签下划线（对齐正确；居中模式无滑动墨条，P2）；Steps title-below / 点状 rail 全连到下一图标；`current==len` 全完成；900px 窄屏不折行；Transfer 固定 200px + 内部滚动；头部改三态全选 + `已选/总数` + 标题右对齐，**全选/反选下拉未做**；Tabs `tablist/tab/aria-selected` + 方向/Home/End，Sidebar menu/menuitem/selected/expanded + 方向键未做（P2）。 |
| Native | 1/2 ✅，NAT-02 ⚠️ 接受 | FindBar 计数 `RoleStatus`，按钮改「上一个/下一个」（Locale 新增 `FindPrevious/FindNext`）；EditableText 已重写；ShortcutRecorder `AriaLabel` 未落到 MyGo 可聚焦内部控件、清空按钮中文界面仍读 "Clear"——MyGo `v1.0.0-beta.14` 上游限制，godoc 写明，测试 SKIP 守卫（上游修复后自动断言）。示例字号由 `Rem(0.86)` 改 12；OTP 初始空与状态一致；Toolbar 文案改“当前不提供溢出收纳”；Buffer 示例改单行输入；FindBar 描述校正。 |
| Gallery 壳层 | 2/2 ✅ | 搜索无结果改中性「搜索结果」页头 + 清空 CTA（不再出现 `Gallery Gallery` / 开发者占位）；侧栏选中项文字按 WCAG 对比度提升（4 品牌 × 亮暗 ≥4.6:1）；宽屏工具条 `Wrap` + `NoShrink`（769–960 / 大尺寸标签不省略）；密度对比用专用 token（标准 32 / 紧凑 24，不受全局尺寸污染）；skip link 首 Tab 直达首卡「复制代码」；分类 `aria-expanded`；当前导航 `aria-current=page`；搜索期间强制展开分类；footer padding 顺序修正（FloatButton 不再压按钮）；展开代码「收起」移入代码区顶部 + 编辑器限高内滚；暗色代码外框与编辑器同底。 |
| Gallery 示例卡 | 2/2 ✅ | FloatButton 页避让修复；Collapsible / Accordion / Masonry / BorderBeam 四个原“共享单卡”页面各补独立示例（追加在注册表末尾，既有示例索引不位移；共享卡改为只映射 Meter / Anchor）；示例说明与实现对齐（ToggleGroup outline、Table 档位、Pagination 500 页、Masonry 轮流、OTP 初始空、Tooltip、EditableText 等）。 |
| Gallery 工具条 | 4/4 ✅ | T-01 标签截断→换行不缩；T-02 密度对比失真→专用 `densityCompareToken`；T-03 搜索空态占位→中性页头 + 移动顶栏同一页名；T-04 123 次 Tab→skip link + `FocusBind`。品牌色色块补 `RoleToggleButton + Checked`、hover 外环、浅色块深色对勾；对比度低的选中项已修。 |

**P1 统计（Round 1/2 当时）**：63 = 59 完全关闭 + 1 部分（Slider 值反馈：示例读数已补，控件 Tooltip 留后续）+ 3 接受/后续（F06 TimeInput 原生边界、NAT-02 上游限制、NAV-P1-06 全选/反选下拉）。Round 3 已将上述 4 项全部解决（§9.3）。

### 3.3 Round 2 新发现并修复（4 项新 P1）

| ID / 域 | 问题 | 修复与回归 |
| --- | --- | --- |
| NEW-01（Feedback） | Notification 注册表只在首次看到某 `open` 信号时注册 `ui.Watch`；通知子树经 `ui.Dynamic` 重建后旧 Watch 被清理，重建后的卡片关闭时 `rev` 不再推进，后续通知不上移。Gallery 的 Notification 示例正好是 Dynamic + 同一 open，真实触发。 | `ant/feedback_more.go` 改为**每次构建都注册 Watch**（靠作用域清理）；`TestNotificationStackSurvivesDynamicRebuild`：Dynamic 重建第一条后关闭 A，断言 B 上移。反馈代理复跑多次重建 / 开关循环均正确。 |
| P1-04 残留（Type） | Locale 示例的 `OnCleanup` 晚于新页子树构建（Dynamic 先建新后清旧），切页后的第一个新页（如 Popconfirm）仍显示 OK/Cancel。 | `gallery/app.go` 的 `pageColumn` → `DynamicOn` 回调开头先 `ant.SetLocale(ant.DefaultLocale())`；`TestGalleryLeavingLocaleDemoDoesNotLeakIntoNextPage`（Theme 打开英文 → 切 Popconfirm → 按钮为确定/取消，无 OK/Cancel）。 |
| F-05b（Forms） | FormItem 无条件 `LabelledBy(labelText)` 会覆盖自带可见文案控件（Checkbox「我已阅读并同意」、Radio、SwitchWithLabel）的本名，读屏名与屏幕文字不一致（WCAG 2.5.3）。 | `buildScope` 增加共享 `selfNamed *bool`；Checkbox / CheckboxState / CheckboxGroup / Radio / Toggle / SwitchWithLabel 在 label 非空时标真；FormItem 对这类内容改用 `RoleGroup + Label`（同 MyGo `ui.Field` 的 namesItself 语义）。`TestUXFormsSelfNamedControlKeepsOwnLabel`；复审核对 Checkbox/Radio/Switch 本名保留、FormItem group 名正确、AriaLabel 优先仍成立。 |
| G2-P1-01（Gallery 壳层） | 侧栏「大」尺寸封顶 280px 后，首页卡片算法仍按 minCol=210 算，1280 宽首页从 3 列变 4 列（约 214px），「大文本缓…」等被截断。 | `gallery/home.go::overviewCardWidth` 在 `t.FontSize > 14` 时按字号同比放大 `minCol`（16px → 240px）；1280 大尺寸回到 3 列（约 290px），1440 → 4 列 / 253.8px，960 → 2 列 / 282.5px。`TestGalleryOverviewLargeKeepsReadableCardWidth` 断言首行 3 列、单卡 ≥240px。 |

另：Round 2 发现 Collapsible / Accordion 旧文案称“带 200ms 展开动画”但实际硬切（P2 级文案失真）；本轮已在 `ant/native.go::collapsiblePanel` 补同 Collapse 的 `MotionMid + Opacity/Size + Enter/Exit`，并加 `TestDisplay2CollapsibleAnimatesClose` 中间帧断言，文案现在属实。

**Round 2 签收**：16/16 个域均无未决 P0/P1；4 项新 P1 与 1 项 P2 文案/动效在签收前闭环。所有域仍保留 P2 清单（§6）。

## 4. Round 1/2 行为 / API 变更与有意取舍（历史；Round 3 见 §9.1）

> 本章记录 Round 1/2 当时新增的 API 与取舍；Round 3 又新增了一批 API 并改变若干行为，**当前完整清单以 §9.1 为准**。

**新增导出 API（均为兼容新增）**：

- `ant.SpaceCompactGrowFirst(items ...func()) ui.Element`：撑满可用宽度且仅首项 `Grow`，用于「输入框 + 按钮」等组合；`ant.SpaceCompactBlock(items ...func())` 保留为兼容别名并标 `Deprecated:`（同行为）。`SpaceCompact` 默认回到自然宽（修复被撑成两端）。
- `ant.Locale.FindPrevious` / `ant.Locale.FindNext`：FindBar 上一处 / 下一处，默认「上一个 / 下一个」。
- `internal.HighContrast(t *ui.Theme) bool`（internal 助手，供桥接判定高对比预设）。
- 因此控件构造函数口径由 **144 → 145**；`README` / `README.zh-CN` / 文档计数与 `api/ant.txt`、`api/internal.txt`、`api/ant-mobile.txt` 基线已重新生成。`api/ant-mobile.txt` 只是工具生成顺序差异，无新增 API。**未引入新依赖，未改 Go / MyGo 版本。**

**行为语义（有意向 antd 对齐，已有测试更新）**：

- FormItem 校验：首帧不报必填，首次值变化（含清空）后进入 touched 并校验；静态 `FormItemErrorText` 仍立即显示。`touched` 是 FormItem 局部信号，整棵 FormItem 被 `ui.Dynamic` 重建会重置（P2 边界）。
- Autocomplete：键入即 OnChange；Combobox 仍仅候选落定触发。外部 signal 重置后的 `notified` 同步是已知 P2。
- Steps `current == len(items)` 表示全部完成；`> len` 仍夹到末位（保留原 clamp 测试）。
- Radio.Button 系：`ToggleGroup` 按默认 **outline**；单按钮 `Toggle` 是主色实底 + 反色文字（单按钮开关，非连体组）。

**已知但不阻断的边界**：

- HighContrast 预设下焦点环改用 `Primary`；默认主色 #1677ff 对白 4.10:1，正常；若调用方 `HighContrast(WithPrimary(#faad14))` 这类浅主色，焦点环可能 <3:1（P2，已记录）。
- ShortcutRecorder 与 TimeInput 是 MyGo 原生能力边界，不在 ant 层硬造替代控件。
- Tooltip / Slider 值气泡等需浮层锚点 / 上溢的交互留后续；本轮已用示例实时读数缓解无法读值的问题。

## 5. Round 1/2 已接受 / 转后续的高优先项（历史；Round 3 关闭结果见 §9.3）

| 项 | 状态 | 说明 / 后续建议 |
| --- | --- | --- |
| Button P1-03 Slider / RangeSlider 值反馈 | **部分** | 示例（滑动条与评分、双滑块范围、滑块刻度、滑轨禁用、固定步长、范围刻度与步长、范围滑块禁用）均加实时读数，用户可读到当前值；控件级 hover/focus/drag Tooltip 尚未实现——需 `Overlay` 锚定与上溢方案，单列后续任务（勿在 DrawOver 里上画气泡压到邻居）。 |
| Forms F06 TimeInput 时间面板 | **接受** | antd TimePicker 有下拉面板；本库是 MyGo 原生 12/24 小时分段输入。godoc / 页面简介已明确“非 antd 下拉时间面板”，不在 v2 假造。 |
| Navigation NAV-P1-06 Transfer 全选/反选下拉 | **部分/后续** | 三态全选、已选/总数、标题右对齐已做；`header-dropdown` 的全选/反选菜单未做（需新增 Locale 字段与菜单，留后续）。 |
| Native NAT-02 ShortcutRecorder 可访问名 | **接受（上游）** | `AriaLabel` 未落到 MyGo 内部可聚焦控件、中文界面清空按钮读英文 "Clear"；ant 层无解。`godoc` 写明，`ant/uiux_native_test.go` 以 SKIP 守卫，上游修后自动断言。 |
| HighContrast + 自定义浅主色 | **P2** | 默认 HighContrast 焦点 4.10:1 已修；浅色品牌主色下仍可能不足 3:1，建议按对比度回退。 |
| Collapsible/Accordion 的展开动画 | **已在本轮补** | Round 2 新发现文案失实；现已加 200ms 高度/透明度动效与测试（不再是后续）。 |

## 6. Round 1/2 P2 清单（历史；Round 3 清零与剩余边界见 §9.4）

> 下表是 Round 1/2 当时的 P2 剩余；**Round 3 已逐域修复并给出证据，最终已关闭项与真正剩余/上游边界见 §9.4**。历史文字中“未全清/留后续”不表示当前状态。

| 域 | 主要剩余 P2 / 边界 |
| --- | --- |
| Button / Slider | 值气泡（见上）；RangeSlider 组内聚焦时两颗手柄同亮（MyGo 不暴露具体 knob）；无 200/300ms 过渡；marks 不支持点击；Rating 焦点语义；暗色 defaultShadow 未做像素对照；FloatButton 长 description 撑宽而非 40px 内换行。 |
| Typography / Theme / Divider | 省略号无溢出 Tooltip；两行省略示例 1280 下不溢出；HighContrast+浅主色（见 §5）；Divider 点线亮色可见性待对照；预设指向 4.17:1 亮色注释对比度；`ant/preset.go` 等过期注释。 |
| Layout | Anchor 墨条 300ms 过渡（`feedback_more.go`，由 feedback 域处理）；Split 分隔条 1px / hover 主色与 antd 2px / `controlItemBgHover → Active → ActiveHover`（MyGo 引擎 `split.go` 上游，无宽度/颜色 API）；Split 读屏名仍 "Divider"（MyGo 硬编码，BLOCKED-UPSTREAM）；`SpaceCompactGrowFirst` 的首项须为输入类（godoc 已明示），纯按钮组应使用 `SpaceCompact`。 |
| TextInput | SearchInput clear 不触发 OnSubmit；DecimalInput 仍是 MyGo 原生 `−/+` 按钮（禁用态像可点）；Password 单眼图标；showCount 单行不显示；校验态 hover 无变化；TextArea 行高；DateRangeInput 仅 1 示例；`States` 已拆独立信号。 |
| Forms / 日期 | Autocomplete 外部 reset 后旧 notified 未同步（重新键入同文本可能漏一次 OnChange）；Mentions `expanded` 挂外层 group、无 `aria-activedescendant`；FormItem touched 为局部信号、整棵 Dynamic 重建会丢失；静态错误字段 `AccessInfo.Invalid=false`；显式 AriaLabel 字段失去点击标签聚焦（取舍）。 |
| Selection | CheckboxGroup 示例启用/禁用项仍共用 `agree`（会串联）；Switch 带文字示例全禁用且与“开关禁用”重复；Toggle/ToggleGroup 无 Size 示例；Segmented 无 300ms thumb 滑动；Toggle 无 pressed 态。 |
| Select 家族 | SEL-11 Tree aria-selected 未暴露；SEL-12 Tree/Cascader/TreeSelect 缺方向键导航（Tab+Enter 可用）；SEL-13 SelectSearch popup 顶边盖触发器 3px 下边框；SEL-19 Cascader 列宽/高度/分隔线未完全对齐；SEL-21 TreeSelect 父分支不可选；SEL-18/20/22/23 示例注释、覆盖、打开淡化、可访问名。 |
| Display 基础 | SkeletonActive 是透明度呼吸而非 antd 渐变扫光；Skeleton 段落间距/圆角；Result 留白偏紧；CardActions 非等宽；Badge 白字默认对比度（与 antd 默认一致）；Tag 示例孤立关闭叉 / 状态标签重复。 |
| Display 高级 | List 末行多 1px 底边；Timeline 仍是 v5 形态（pending 空心点 / Title/Description 堆叠）；Image 缩略图无 hover 遮罩、预览无组图切换；Meter 无可访问名称；`Descriptions` 的个别主题像素、其余 P2 未逐项重审。 |
| Data | 第三次点击取消排序（回调签名限制）；Carousel 箭头/自动播放进度点；Upload disabled/进度/错误态；Pagination 省略号静态；Table 树形箭头不可展开；QRCode 状态/颜色；Carousel 行高等。 |
| Feedback | Tour 末步按钮替换后焦点丢失 / 仍为右下卡片（无目标镂空）；Notification registry 按 `*ui.Context` 不清理 + 高度估算；Tooltip 无箭头；Mentions a11y 细节；Modal bodyMax 打开后改窗高不重算；Alert 默认图标 16 vs 14 未确认。 |
| Navigation | Tabs 居中改逐页签下划线后无滑动墨条（P1-01 的代价）；Steps hover 作用于当前步（未排除 active）；Tabs 仍是每个 tab 可 Tab 聚焦（无 roving tabindex）；Sidebar 无上下方向键 / Home/End；Transfer 全选/反选下拉、搜索框样式、操作按钮圆角/描边、行 ellipsis/行级 Disabled；Breadcrumb 示例注释。 |
| Native | EditableText 的 AriaLabel 挂在不可聚焦根 Row / 编辑态 TextField 未命名；未改动 Enter 保持编辑态（有意，但文案需注明）；IDE 代码区比例字体、文件树无 hover；ShortcutRecorder 示例全宽居中且缺录制/校验态；CodeEditor / RichTextEditor 只有只读示例；Scroll 示例无边界提示；NAT-06 基础示例排第二等。 |
| Gallery 壳层 / 工具条 | 触控目标：390 顶栏亮/暗 36×28、搜索清空 16×16、Drawer 关闭 24×24；对比模式部分 pane 无高度上限（Table/Upload）；品牌色只有可访问名，无可见名称/HEX Tooltip；skip link 常显 + 侧栏翻页滚动位置的观感为已知取舍；T-11 等。 |
| Gallery 示例卡 / 代码 | 示例覆盖缺口：10 页支持 Size 仍无尺寸示例（TextArea、Autocomplete、ColorPicker、Mentions、Toggle、ToggleGroup、Cascader、TreeSelect、TextInputBuffer、DateRangeInput），2 页无 Disabled 示例；26 页单示例、47 页 ≤2；ColorPicker 仍有两张“取色块”同名近似；代码片段无 `package/import` 头（按 docs/07 已说明复制到已导入 `ant`/`style`/`ui` 的 Go 文件，不再声称整文件可独立编译）；亮色代码注释对比度 4.17:1；展开后的“收起代码”随外层下滚会离开视口（代码内滚时仍在）。 |

**跨域浏览器 / 可访问性说明**：所有视觉与可访问性验证均基于 `ui.Tester` / 离屏截图 / 像素与几何探针，未做真实屏幕阅读器、触屏、RTL 或非 100% 缩放的逐项人工验收；带环境的端到端检查仍应以 Gallery 实际窗口与 CI 的跨平台容差基线补充。

## 7. Round 1/2 验证（历史；最终验证见 §9.5）

本轮最终自测（2026-12-25，Windows / Go 1.27.3）：

- `gofmt -l`（所有跟踪的 `.go`）无输出；
- `go vet ./...` 无报错；
- `go test ./... -count=1` 全部通过（含 `ant`、`ant-mobile`、`samples`、`gallery`、`tools`、各示例包；1460 张逐示例基线与 4 张 Gallery 级基线逐字节通过）；
- `go run ./internal/check`：样式铁律检查通过；
- `go test ./gallery -run '^TestGalleryBaselines$' -count=1`：PASS（4 张）；
- `golangci-lint run ./...`（v2.15.0，与 CI 一致）：**0 issues**；
- API：`api/ant.txt` / `api/internal.txt` / `api/ant-mobile.txt` 用固定版本 apidiff 重新生成；`apidiff` 对照输出无 `Incompatible changes`。

**基线更新**：

- 逐示例 4 组合基线：`samples/testdata/golden/controls/` 由 1444 → **1460** 张（新增 4 个独立示例 = 16 张；全量重拍，696+ 张因有意视觉修复变化，含 Slider 示例读数 28 张）。
- Gallery 级 4 张：`gallery-light-standard.png`、`gallery-dark-standard.png`、`gallery-light-compact.png`、`gallery-dark-compact-largefont.png` 重拍；均通过二次比对。
- 截图基线生成方式（无专门脚本）：缺失的 Gallery 基线由 `go test ./gallery -run TestGalleryBaselines` 自动生成；逐示例可用 `GOLDEN_ONLY='滑动条与评分,双滑块范围,…' go test ./samples -run '^TestControlScreenshots$'` 局部重拍，或 `GOLDEN_OUT` 全量到临时目录后核对替换。

**新增回归测试（主要在 `ant/uiux_*_test.go`、`gallery/uiux_*.go`）**：覆盖各域 P1/P2 修复、焦点可见性、像素 / 几何断言、A11y 角色/名称/状态、Notification 重建、FormItem 自名、Gallery 搜索空态、工具条换行、密度对比、skip link、Locale 切页、大尺寸首页列宽、代码展开/收起等。另有 `tools/statecapture/main_test.go` 验证过渡态推进。

## 8. Round 1/2 证据索引（Round 3 证据见 §9.6）

- Round 1 报告：`.audit/round1/audit-{button,type,layout,textinput,forms,selection,select,display1,display2,data,feedback,navigation,native,gallery-shell,gallery-cards,gallery-toolbar}.md`；索引 `.audit/round1/findings-index.md`。
- Round 2 复审：`.audit/round2/<domain>/`（多数含 `verdict.md`、探针日志、复拍截图；Gallery 壳层 Round 3 复验在 `.audit/round3/gallery-shell/`）。
- 修复后截图 / 探针：各域 `.audit/audit-*/`（Round 1 修复）、`.audit/round2/*/shots`。这些目录均被 `.gitignore` 忽略，**不作为发布产物提交**；关键结论已固化到本文与测试。
- 关联文档：[11 · antd 6.7.2 审核台账](11-antd-audit.md)、[07 · 示例与 Gallery](07-samples-gallery.md)、[16 · 移动端](16-mobile.md)、[06 · 开发计划](06-development-plan.md)。

## 9. Round 3：P2 清零、NumberInput 与动效对齐（2026-12-25，最终状态）

### 9.0 触发与范围

- 用户截图指出 **NumberInput** 默认态无上下步进箭头、Small 框只剩括号状边框、箭头游离；并要求把 Round 1/2 仍未解决的 P2 “全部解决”。随后补充“**动画方面重点与 ant design 对齐**”。
- 14 个域并行修复 P2（另 2 个 Gallery 只读盘点域、1 个动效审计域），统一在 `f8963ca` 之上的工作区完成；所有证据在 `.audit/round3/`（不提交）。
- 动效：以“**对齐 antd 6.7.2 的进入/退出曲线与关键流程动效**”为目标；`audit-motion` 先完成源码级审计（见 §9.7），高优先级项已在最终冻结前落地（结果见 §9.8）。若某些项确受 MyGo 引擎/API 限制，登记在 §9.4，不夸大。

### 9.1 Round 3 新增 API（均为兼容新增）

| 类别 | 新增 | 说明 |
| --- | --- | --- |
| 布局 | `SpaceCompactGrowFirst(items ...func()) ui.Element` | 撑满且只让首项 `Grow`，用于「输入 + 按钮」；旧 `SpaceCompactBlock` 保留为 `Deprecated:` 兼容别名。 |
| 展示 | `CardActionsEach(items ...func()) CardOption`、`ImageGroup(items []ui.ImageSource, opts ...ImageOption) ui.Element`、`MeterLabel(s string) MeterOption` | 卡片 actions 等宽、组图共享预览与左右切换、Meter 自定义朗读名。 |
| 输入 | `SearchEnterButton() ControlOption`、`InputShowCount() ControlOption` | SearchInput 主色实底 Enter 按钮；单行 TextInput 框内字数 `n / max`。 |
| 选择 | `ToggleGroupSolid() ControlOption`、`TransferItem.Disabled bool` | Radio.Button 实底样式；穿梭框行级禁用。 |
| 数据 | `TableOnSortClear(func(col string)) TableOption`、`TableExpandable(children func(row int) []int, expanded *ui.Set[int]) TableOption`、`UploadStatus`（`UploadDone`/`UploadUploading`/`UploadError`）、`UploadFile.Status/Percent/Error`、`UploadDisabled()`、`UploadOnReject(func([]UploadFile))`、`QRCodeStatusKind`（`QRCodeActive/Loading/Expired/Scanned`）、`QRCodeColor/QRCodeBgColor/QRCodeBordered/QRCodeStatus/QRCodeOnRefresh` | 第三次点击取消排序、树形表格、上传进度/错误/禁用/拒绝、二维码状态与配色。 |
| Locale | `QRCodeExpired/QRCodeScanned/QRCodeRefresh/UploadError`、`NumberIncrease/NumberDecrease`、`TableExpand/TableCollapse`、`TransferSelectAll/TransferDeselectAll/TransferSelectInvert/TransferSelectMenu` | 默认中文；选择类旧自定义 Locale 字段为空时回退默认值。 |

- **构造口径**：144（Round1 前）→ 145（Round1）→ **147**（Round3 新增 `SpaceCompactGrowFirst`、`ImageGroup`、`CardActionsEach`、`MeterLabel`、`TableExpandable` 等按 `tools/docsite/constructors_test.go` 口径计入；实际以 `tools/docsite` 统计与 `api/ant.txt` 为准）。
- **示例口径**：105 页 / 365 片段 → **105 页 / 389 片段**（Round 3 新增示例都归入既有页面，页数不变；Web/WASM 口径 86/341 → **86/356**）；逐示例基线与 4 张 Gallery 基线全量重拍（**1556** 张，`tools/docsite` stats 测试通过）。
- `api/ant.txt`、`api/internal.txt`、`api/ant-mobile.txt` 用固定版本 apidiff 重新生成；没有删除或改签名。

### 9.2 Round 3 行为变化与设计取舍

- **NumberInput**：enabled 时步进按钮此前**常显**（与 antd 6.7.2 默认 `handleVisible="auto"` 不同，是为可发现性有意采用；Round150 §158 已关闭该取舍，改为静止隐藏、悬停/聚焦200ms展开）；disabled / readonly 隐藏。步进按钮有 `NumberIncrease/NumberDecrease` 朗读名，可 Tab 聚焦、Enter 步进。外框内输入区 `MinWidth(0)/MinHeight(0)`、高度扣描边；Small/Middle/Large 与紧凑密度都不再溢出。修复根因是 MyGo `ui.TextInput` 基础样式带 `MinWidth(80)/MinHeight(28)`，而外框固定 90px。
- **SearchInput**：默认改为白底描边的 icon-only 按钮（antd 默认），`SearchEnterButton()` 切主色实底；`AllowClear` 清除也触发 `OnSubmit`。单行 `InputShowCount()`；Password 二态显示用 Eye + 斜线绘制（MyGo 无 EyeInvisible 图标）；Input status 悬停走语义 hover 色；TextArea 行高按 antd 1.5715。
- **TimeInput**：在原生 12/24 小时分段编辑之上增加**右侧时钟按钮 + HH/MM 两列面板**（listbox/option、选中/active descendant、↑↓/→/Enter/Esc、点击小时保持/点击分钟提交并关闭）；原分段键入与 ↑↓ 步进保持。Disabled/ReadOnly 不出按钮；零值以当天承载。
- **ShortcutRecorder**：改为 **ant 自绘**（不再只是 MyGo 原生控件）：可聚焦 ButtonBase 接受 AriaLabel，清空/取消走 Locale，录制组合键、校验拒绝（Danger/保持录制）、Esc 取消、Delete 清空、失焦结束。NAT-02 上游限制解除。
- **EditableText**：Enter 总是退出（未改动不写回、不触发 OnChange）；AriaLabel 落可聚焦按钮，编辑态 TextField 继承命名。
- **Mentions a11y**：`TextInput` 提供包内 `captureTextInput`，Mentions 把 `Expanded` / `ActiveDescendant` 挂在真正持焦点的内层 TextField（此前挂外层包装，读屏看不到）；listbox/option/selected 与高亮项 active descendant 生效。
- **SEL-13 SelectSearch 弹层**：因 MyGo `ComboboxBase` 的 `anchorTo` 未导出且 `Popup` 固定以输入元素为锚，ant 层把 SelectSearch 输入撑满外框（高度=外框、内边距移到输入、右端箭头/清除按钮改为绝对定位叠加），使弹层与外框同宽、顶部在外框底 +4，不再压住 3px 底边框；有 `TestUIUXTooltip...` 之外不影响其它弹层。Small/Middle/Large 与紧凑一致。**残余**：左缘相对外框约有 4px 缩进（MyGo popup 定位内部），无 expose API 可调。
- **Select 家族**：Tree 接 `ui.TreeBase(...).Select`（aria-selected + 方向键/Home/End/←→ 等）；TreeSelect 父分支可选中，点 switcher 仅展开；Cascader 列宽 111/高 180/边框/键盘；trigger 打开后已选文案淡化。旧测试 `TestTreeSelectBranchExpandsWithoutSelecting` 改名 `TestTreeSelectParentSelectableAndSwitcherExpands`。
- **Breadcrumb**：末项若配置 Href/OnClick/Menu 也按 antd 渲染为可交互链接（当前正文色、可聚焦/展开菜单）；未配置交互的末项仍为纯文本。链接加 `margin-inline: -4px` 抵消 4px 内边距，首项文字与内容左缘对齐、文字末到分隔符为 8px。
- **Form**：`AutoComplete/Combobox` 外部 reset 后同步 `notified`（reset→重新键入/点选同名候选都能再触发 OnChange）；FormItem `touched` 提升到 `formConfig.touched`（按 label 复用，Dynamic 无关重建不丢错误；同一 Form 同 label 共享，整 Form 重建重置）；静态 `FormItemErrorText` 使字段 `AccessInfo.Invalid=true`；显式 AriaLabel 字段点击标签仍聚焦（隐藏命名标签覆盖读屏名，可见标签不改名）。
- **Table**：`TableOnSortClear` 让第三次点击取消排序时不误报 OnSort；`TableExpandable`（`expanded=nil` 自管、受控 Set、箭头展开/收起、逐级缩进、隐藏后代）；空态走 `Empty`；分页省略号悬停双箭头 ±5 页；表头全选 HitSlop 32×32 但可见框仍 32×16；`TableExpandable + TablePageSize` 组合**未实现**（godoc 注明）。
- **Upload / QRCode / Carousel / Pagination**：Upload 行内 uploading 进度/error/disabled/picker Filters/OnReject；QRCode 状态覆盖层/颜色/bg/bordered/onRefresh；Carousel 32px hit 箭头（16px 透明 chevron）、当前点 24px、16→24 自动进度、hover 暂停、dots 不占行；Pagination 省略号交互与 `AccessSelected`。
- **Feedback**：Tour 末步/方向键后焦点回当前主按钮；Notification 注册表引用计数 + 卸载清理、卡片实测高度变化重排、默认 4.5s（显式 0 常驻；hover 暂停未做，**已由 §13 关闭**）；Tooltip 箭头；ContextMenu 度量；Watermark 16px/-22° 奇偶错位；Anchor 墨条 300ms；FloatButton 长 description 固定 40px 换行；Modal bodyMax 随窗高重算；Alert 默认图标 14；Drawer 关闭按钮 36×36（项目触控口径取舍，antd 为 24）。
- **Navigation**：Tabs 居中恢复全局墨条 300ms（基于本帧 tab 几何求差，resize 对齐）、roving tabindex；Steps 当前步 hover 不变；Sidebar RoleMenu + FocusGroup 方向键/Home/End/循环 + 缩进重算；Transfer 头部全选/取消全选/反选（只作用可见未禁用）、行级 Disabled、标准 TextInput 搜索（放大镜前缀+AllowClear+32px）、24×24 操作按钮、行高/ellipsis/空态。
- **Display**：Badge 对比自适应；Tag 高 21/padding 7/关闭 icon 距 3；Avatar image Label；SkeletonActive 1.4s 无限渐变扫光（ReduceMotion 静态）+ 间距/圆角；Result 48/32 留白；Timeline 6.x 三列 + pending 主色旋转；Descriptions bordered 无冒号；Image hover/focus 遮罩 + 预览工具条 + `ImageGroup` 组图；List 末行不再有底边（改为非首行顶线）。
- **Native**：IDE 等宽字体/常量 hover；ChartPlot Fill；PreviewCard 受控打开示例；Scroll 边界提示；OTP/FindBar 新示例；RemoteImage 256 解码；`MeterLabel` + 示例文字不只靠颜色；Link disabled 不可聚焦/NotAllowed。
- **Gallery**：390 顶栏 36 高；搜索清空 24/36；769 工具条不越界；T-11 对比 pane 同高 174 + pane 内滚；品牌色 Tooltip 名称 #HEX（390 常显）；搜索清空回原页；抽屉深页不自动滚；gutter 24/16；面包屑可点；IDE 标题单一；skip link 首个 Tab 且 FocusVisible 才显示；侧栏翻页滚动；sticky 收起代码条；亮色代码注释 #57606a 对比 5.86:1。
- **Round 3 示例**：新增三档尺寸（ColorPicker/Cascader/TreeSelect/TextArea/Autocomplete/Mentions/DateRange/TextInputBuffer）、Rating 尺寸、Selection 变体、Native 9 例、Upload 状态/禁用、QRCode 状态配色、ImageGroup、Table 树形/排序取消回调等；ColorPicker 两张「取色块」重名消除（extrademo 改「取色块三档尺寸」）；新增 `pageOverrides` 与 pageSummary 同步。

### 9.3 Round 3 对原高优先项 / 接受边界的关闭结果

| 原项 | Round 3 结果 |
| --- | --- |
| Button P1-03 Slider/RangeSlider 值反馈 | **已关闭**：控件级值气泡（悬停/按下/FocusVisible；RangeSlider 只活动柄显示气泡与 halo）；200/300ms 过渡；marks 点击；Rating 语义与三档尺寸 15/20/25px；Button 阴影 token。RangeSlider 精确“哪只 knob 有焦点”仍为近似（见 §9.4）。 |
| Forms F06 TimeInput 面板 | **已关闭**：时钟按钮 + HH/MM 两列面板（见 §9.2）；不再是“非 antd 面板”的接受边界。 |
| Navigation NAV-P1-06 Transfer 全选/反选 | **已关闭**：头部下拉全选/取消全选/反选 + 只作用可见未禁用项；新增 4 个 Locale 字段。 |
| Native NAT-02 ShortcutRecorder | **已关闭**：ant 层自绘，AriaLabel 落可聚焦按钮、Clear/Cancel 走 Locale、录制/校验/清空/Esc 全有测试。 |
| HighContrast + 浅自定义主色焦点 | **已关闭**：按对比度回退 `out.Text`；#faad14 等浅主色 <3:1 时回退，默认 #1677ff 保持。 |
| Collapsible/Accordion | 之前已补 200ms 内容区动画；Round 3 追加 header 颜色 300ms + 箭头 Right 旋转 90° 的 Pose 300ms 对齐（已落地并有测试）。 |

### 9.4 Round 3 P2 逐域最终状态与真正剩余

| 域 | 本轮关闭（代表项） | 仍剩余 / 上游边界 |
| --- | --- | --- |
| Button / Slider / Rating | 值气泡、过渡、marks、Rating 语义+Size、阴影、disabled/hover、FloatButton 长描述（feedback 域） | RangeSlider Tab 到高柄不改值时活动柄不切换（MyGo 引擎消费 Tab、`FocusWithin` 仅 bool，无 focused 子节点 API）；值气泡画在 DrawOver、贴顶可能裁剪（**后续 Round142 §150 补窗口顶部翻转、Round143 §151 补左右边界夹取；父容器局部裁切等其它边界仍保留**）；Rating 每星一个 Tab 站（同 rc-rate） |
| Typography / Theme / Divider | Ellipsis 截断才出 Tooltip、两行省略示例真溢出、浅主色焦点回退、点线 2px、CodeBlock 行高、注释清理 | 示例代码在 Gallery 编辑器亮色注释对比度由 Gallery 主题单独修；其余视觉/语义以回执为准 |
| Layout | SpaceCompactGrowFirst 明确首项 Grow；Anchor 墨条 300ms（feedback）；示例同步 | **Splitter**：MyGo `ui/split.go` 只有 1px colorBorder、hover 主色、读屏名硬编码 "Divider"，无宽度/颜色 API（BLOCKED-UPSTREAM，SKIP 守卫）；`SpaceCompactGrowFirst` 首项须为输入类 |
| TextInput | NumberInput（常显取舍后由 §158 改为悬停展开）/框内/键盘/紧凑；Search 形态+EnterButton+clear→OnSubmit；showCount；Password 二态；clear hover；TextArea 行高；status hover；输入圆角 | **DecimalInput −/+**：MyGo `ui/number.go` 原生按钮不读外层 disabled、英文 Decrease/Increase，ant 仅统一灰显（BLOCKED-UPSTREAM）；单行输入字号 Small 仍 14（共享 `ControlFont`，改会影响全库）；占位符 `colorTextPlaceholder .25` 对比偏低（antd token 一致性取舍） |
| Forms / 日期 / Mentions / ColorPicker | reset notified、touched、静态错误 Invalid、AriaLabel 标签聚焦、TimeInput 面板、Mentions a11y 内层接线 | ColorPicker F11 仍是 MyGo 原生面板结构（接受边界；F12/F15 已修）；ColorPicker 另有 themed fixes 见 media；其余回执若有残余以 `.audit/round3/forms/` 为准 |
| Selection | CheckboxGroup 独立信号；Switch 可交互/加载；Toggle/ToggleGroup Size 与 pressed；Segmented 300ms thumb；色阶函数传 token bug；`ToggleGroupSolid`；Radio 示例 | 无已知未决 P2（以 selection 回执） |
| Select / Tree / TreeSelect / Cascader / Dropdown | SEL-11 aria-selected；SEL-12 键盘；SEL-21 父分支可选；SEL-19 列宽/高/分隔；SEL-22 打开淡化；SEL-18/20/23 示例与命名 | SEL-13 为 ant workaround（左缘 ~4px 缩进，无上游 anchor API）；Cascader 选项内部焦点方向键有限（trigger 上完整）；AllowClear/Invalid 示例覆盖少；TreeSelect parent+switcher 语义与 antd 默认有取舍 |
| Display 基础 / 高级 | Badge/Tag/Avatar/Card 残余；Skeleton 扫光/间距/圆角；Result 留白；Timeline 6.x；Descriptions；Image 遮罩/预览/ImageGroup；List 末行底边；示例去重 | 无已知阻断；Descriptions“个别主题像素”无可复现项；Image 组图仅在示例/组图 API 中支持，非通用全局预览 |
| Data | Table 第三次取消/树形/空态；Pagination 省略号；Carousel 箭头/点/进度/行高；Upload 状态/禁用/拒绝；QRCode 状态/颜色 | Table P2-07 实心 caret 图标缺（`icons_gen.go` 无 CaretUp/Down）；`TableExpandable + TablePageSize` 未支持；QRCode `icon`/`errorLevel`/`type` 未做；Table total 语义为文档化取舍 |
| Feedback / Overlay | Tour 焦点；Notification registry/高度/默认 4.5s；Tooltip 箭头；ContextMenu 度量；Watermark；Anchor 墨条；FloatButton 40px 换行；Modal bodyMax；Alert 图标；Drawer 关闭 36；Tour 末步；Mentions 已接线 | **Tour 目标镂空/锚点**：`TourStep` 无 target/placement 字段（BLOCKED-UPSTREAM，需新增公开 API）；Notification hover 暂停计时未做（**已由 §13 关闭**）；Message/Notify 走 MyGo Toast 无独立入场曲线 |
| Navigation | Tabs 墨条+roving；Steps hover；Sidebar FocusGroup/键；Transfer 下拉/行禁/搜索/按钮/行高；Breadcrumb 末项+对齐 | 无已知未决 P2（Breadcrumb 末项为 Round3 lead 修改；见 §9.2） |
| Native | EditableText AriaLabel/Enter；ShortcutRecorder 自绘；IDE 等宽/hover；CodeEditor/RTE 可编辑示例；Scroll 边界；MeterLabel a11y/不只靠色；ChartPlot 宽；PreviewCard；RemoteImage | DecimalInput 同 TextInput 域 BLOCKED-UPSTREAM；RemoteImage loaded 态受无外网环境限制；真实桌面窗口/读屏器未验收 |
| Gallery 壳层 / 工具条 / 示例卡 | T-05b/T-06/T-07/T-11、769 换行、搜索/gutter/抽屉/面包屑/IDE 标题/skip link/侧栏滚动/GC-03/GC-08、品牌色等 | SH-P2-03 固定页头高度（769×600 仍高）结构性未改；GC-02 仍有少量单示例页（以当前页面统计为准）；GC-06 示例无 import 按 docs/07 文档边界关闭；占位符/Empty 说明色对比偏低仍未统一提升；`T-12` docs 已部分更新，最终见 §9.5 |
| 动效（新增） | 缓动补齐；Popup/Tooltip/Modal/Drawer enter+exit；TimeInput 面板 slide；Radio/Checkbox；Collapse/Collapsible 箭头；Upload 列表/图片卡片 Enter/Exit（见 §9.8） | Progress 轨道过渡受静态 value API 限制未做（**已由 §14 关闭**）；slide 的 placement 说明见 **§15 更正**；Upload 进度条 / Carousel / Tour / Notification / Message / Tabs 换行 / Rating 颜色过渡未做（后续 §10–§13 已关闭）；ReduceMotion 下 colors/opacity 仍平滑（MyGo 限制） |

### 9.5 最终验证（2026-12-25 收尾，Windows / Go 1.27.3）

- `go test ./ant -count=1`：**PASS**（最终全量运行中 11.4s；含新增 `uiux_motion_test.go`、`uiux_r3_lead_test.go`）。
- `go test ./... -count=1`：**全部通过**（ant / ant-mobile / docs tutorial / gallery / gallery-mobile / habit-mobile / internal… / samples / tools…）。含 1556 张逐示例基线、4 张 Gallery 级基线、`tools/docsite` stats/coverage。
- `go test ./gallery -run '^TestGalleryBaselines$' -count=1`：4 张 PASS（删除旧图自动重生成后二次比对）。
- `go test ./tools/docsite -run 'TestDocsStatsUpToDate|TestSamplesCoverExportedAPI' -count=1`：**PASS**（147 构造 / 105 页 / 389 片段 / 1556 基线 / Web 86 页 356 示例）。
- `gofmt -l ant internal samples gallery tools`：空；`go vet ./...`：无输出；`golangci-lint run ./...`（v2.15.0）：**0 issues**；`go run ./internal/check`：通过（无裸色/裸间距，Locale 合规）；`git diff --check`：无输出。
- API：固定 apidiff 重新生成 `api/ant.txt` / `api/internal.txt` / `api/ant-mobile.txt`；不带 `-w` 的比对无任何输出（无 `Incompatible changes`；仅预期的新增导出）。
- 基线：`samples/testdata/golden/controls/` = **1556** PNG（389×4）+ manifest（windows/amd64）；`gallery-light-standard.png`、`gallery-dark-standard.png`、`gallery-light-compact.png`、`gallery-dark-compact-largefont.png` 4 张重拍并 PASS。
- 失败过的两项已修复：`TestPageOverridesValid`（反馈「可交互进度条」改名导致 stale override）与 `TestDemoViewsRenderAllThemes`（Timeline pending / Skeleton 无限动画登记 allowlist）；同时纠正统计为 **105 页 / 86 Web 页**（此前短暂误算 106/87，原因是 stale override 把示例落到默认分组「反馈」）。

### 9.6 Round 3 证据索引

- 逐域回执：`.audit/round3/{button,type,layout,textinput,select,forms,selection,display1,display2,data,native,feedback,navigation,gallery-shell,gallery-cards,gallery-toolbar}/…`（`report.md` / `receipt.md` / `verdict.md` / `*.log`；feedback 另有 `.audit/audit-feedback/`）。
- NumberInput 探针：`.audit/numprobe/`；SEL-13 探针：`.audit/sel13probe/main.go`；动效审计见 §9.7。
- 完整交接（含恢复步骤、命令、未完成清单）：仓库根 `handoff.md`。

### 9.7 动效对齐审计发现（Round 3 追加；以最终实现为准）

只读审计基于 antd 6.7.2 源码（`.audit/audit-display1/antd-pkg/package/es`），初始 **0 文件改动**；随后按优先级实现，最终改动/测试以提交前代码为准。初始发现（供复核是否关闭）：

- `internal/motion.go` 缺 `EaseOutCirc(0.08,0.82,0.17,1)`、`EaseInQuint(0.755,0.05,0.855,0.06)`、`EaseInBack(0.71,-0.46,0.88,0.6)`；浮层 `/PopupPanel`/`PopupPanelSlide`/Tooltip 需 enter/exit 分曲线（zoom-big: enter EaseOutCirc / exit EaseInOutCirc 200ms；zoom-big-fast: 100ms；slide-up/down: enter EaseOutQuint / exit EaseInQuint 200ms；MyGo `ui.Transition` 支持 `ExitDuration/ExitEase/ExitDelay`）。
- Modal/Confirm：mask 200ms linear；面板 enter 300ms EaseOutCirc / exit 200ms EaseInOutCirc、scale 0.2→1；Drawer：mask 300ms、面板 300ms CSS default ease、opacity .7→1；TimeInput 面板应 slide 而非 zoom（DateInput 用原生选择层，无自绘面板）；Radio 内点 300ms EaseInOutCirc scale 0→1+opacity；Collapse/Collapsible 箭头 300ms 旋转；Progress 轨道 300ms / active 条纹 2.4s、Checkbox box 300ms/勾 delay 100ms/exit 100ms EaseInBack、Carousel dot 300ms、Upload 列表项 300ms、Tour/Notification（200ms/600ms）。
- **MyGo 能力边界**：`ui/transition.go` 支持 Exit（见源码 `:35-41`、`:61-73`、`:1204-1210`、`:1587-1600`），旧文档“关闭即卸载无退场”过时；DialogBase/PopoverBase 的真实 exit 中帧已在 Round 3 测试中验证（见 §9.8）。`ReduceMotion` 只让 Pose/Position/Size 直达，colors/opacity/radius/shadows 仍平滑，与 antd `genNoMotionStyle` 有差异（循环动画仍需控件自行判断）。
- 已对齐不必动：Switch 200ms EaseInOutCSS、Segmented 300ms thumb/200ms item、Tabs 线型墨条 300ms EaseCSS、Collapse 内容 200ms、Skeleton 1.4s+ReduceMotion、Slider 200/300ms AnimateTo、Button 200ms EaseInOut、Rating 缩放 200ms。（后续：其中 Skeleton 当轮只核对时长/ReduceMotion；逐周期 ease 曲线由 Round175 §183 补齐。）

### 9.8 动效落地结果（最终）

**已实现（`ant/uiux_motion_test.go` 5 组回归 + `go test ./ant -count=1` 通过）**：

- `internal/motion.go`：新增 `EaseOutCirc`、`EaseInBack`、`EaseInQuint` 与 `MotionZoomIn(200ms/EaseOutCirc)`、`MotionZoomFastIn(100ms/EaseOutCirc)`、`MotionSlideIn(200ms/EaseOutQuint)`、`MotionCollapse(300ms/EaseCSS)`。
- `internal/popup.go`：`PopupPanel` 入场 200ms EaseOutCirc / 退场 200ms EaseInOutCirc；`PopupPanelSlide` 入场 200ms EaseOutQuint / 退场 200ms EaseInQuint。当时写的 `originBottom` 原点开关在 §15 复核中被删除（实测由 MyGo 按定位结果自动取锚点边）。
- `ant/overlay.go`：Tooltip 改 zoom-big-fast（100ms，入场 EaseOutCirc / 退场 EaseInOutCirc）。
- `ant/feedback.go`：Modal/Confirm 遮罩 200ms linear；面板入场 300ms EaseOutCirc、退场 200ms EaseInOutCirc，scale 0.2→1。
- `ant/drawer.go`：遮罩 300ms EaseCSS；面板 300ms EaseCSS，X 位移 + opacity 0.7→1（退场回 0.7）。
- `ant/picker.go`：**TimeInput（TimePicker 风格）面板** 由 zoom-big 改走 `PopupPanelSlide`（slide-up/down，与 antd date/time picker 一致）。注：`DateInput` 本身是 MyGo 原生选择层，没有自绘面板。
- `ant/checkbox.go`：Checkbox 方块 300ms EaseCSS；勾入场 200ms EaseOutBack + 100ms delay、退场 100ms EaseInBack；半选点 100ms EaseInBack；Radio 内点 300ms EaseInOutCirc、scale(0)→1 + opacity 0→1。
- `ant/collapse.go` + `ant/native.go`：Collapse/Collapsible 的 header 颜色 300ms；箭头统一 `Right` + Rotate 0/90° + Pose 300ms（替换 Down/Right 硬切换）。
- `ant/upload.go`：Upload 列表项 Enter/Exit（Collapse + Opacity，300ms EaseCSS）；图片卡片 Enter/Exit（300ms EaseInOutCirc，Size + Opacity）。

回归测试覆盖：Popover 入场中间帧 + 退场全程（Tester 可观察退出中间帧与 ghost 清理）、Modal 入场/退场中间帧、Drawer 150ms 中间帧与退场、Collapse/Collapsible 箭头 220ms 中间帧与 90° 终态、Upload list/picture 增删中间帧。由此确认 **MyGo beta.14 的 `Exit` 在 PopoverBase/DialogBase 上真实可播放**，“关闭即卸载无退场”的旧说法作废。

**未实现 / 保留**：

- Progress 轨道过渡：`Progress(value float64)` 是静态位置参数，v2 单次视图无信号绑定；`ui.Dynamic` 重建会丢节点身份，直接加过渡不会触发；需 API 变更（信号绑定/内部动画值）后续做。**（已由 §14 的 `ProgressValue` 关闭）**
- slide 的 **placement 感知**：当时的结论是“只按 `originBottom` 补了原点、11 处传 false”。**§15 复核更正**：该参数在 Transition 中不生效，实际像素证明 MyGo 已按真实侧别取锚点边；本轮删除了误导性的参数与显式原点并补上下翻转的逐帧回归。
- Upload 进度条过渡、Carousel 250/300ms 收口、Tour/Notification/Message 入场、Tabs 换行/卡片下划线、Rating 颜色过渡未动（见 §9.7）。
- 静态基线影响：Modal/Drawer/Popup/Tooltip/Checkbox/Radio/Upload 的 settled 终态与改动前一致；**Collapse/Collapsible 默认展开态的箭头形状由 Down 改为 Right 旋转 90°**，相关逐示例基线随本轮全量重拍更新。
- MyGo `ReduceMotion` 仅让 Pose/Position/Size 立即到位，colors/opacity/radius/shadows 仍会平滑过渡（antd `genNoMotionStyle` 会全禁）；循环动画均已由控件自行判断 `Preferences.ReduceMotion`。属引擎限制，登记后续。

## 10. Round 4：点击 Wave 与交互环动画（2026-12-25，本轮进行中）

### 10.1 缺口定位

前轮把键盘 `:focus-visible` 3px 焦点环、颜色/尺寸过渡、浮层进出场当成“动效对齐”的大部分，但漏了 antd 每次 **click** 都触发的 `_util/wave`：`box-shadow: 0 0 0 0 currentcolor` → `0 0 0 6px currentcolor`、`opacity .2 → 0`，阴影 400ms + 透明度 2s，均 `motionEaseOutCirc`（`_util/wave/style.js:15-31`）。Checkbox / Radio 图标本体的 `wave-quick` 两段都是 300ms `motionEaseInOut`。这正是“点击后周围有一圈边框动画”的来源；焦点环只属于键盘 focus-visible，不能替代鼠标点击反馈。

### 10.2 本轮实现

- 新增 `ant/wave.go`（未导出 API）：用 `DrawOver` 按 `Painter.Now` 逐帧画外扩环，不占布局、不切圆角盒/Transition；颜色在触发时按 antd `getTargetWaveColor` 规则取目标 border → background 的首个有效色，透明/纯白不算，回退 `colorPrimary`。常规版 6px / 400ms `motionEaseOutCirc` + 2s 淡出；quick 版 300ms `motionEaseInOut`。`ReduceMotion` 下不启动；无外观上的残余像素。
- 接入 antd 6.7.2 实际使用 Wave 的桌面控件：`Button`（`text`/`link` 不挂；`disabled`/`loading` 不播）、`FloatButton`、`Checkbox`/`CheckboxState`/`CheckboxGroup`、`Radio`、`Switch`、`Toggle`/`ToggleGroup`（Radio.Button 为整颗按钮、普通版时长）、`Steps`（可点击且非禁用项，仅图标本体）。`Checkbox` 只在勾选后（WaveEffect 对 unchecked input 提前 return）播 quick，取消勾选不播；已选 `Radio`/Radio.Button 重复点击仍播，拖出取消不播。`Tag` 的 antd Wave 只在传入 `onClick` 时启用，本库当时 `Tag` 没有 onClick API，故无边（**已由 §17 的 `TagOnClick` 与 Wave 补齐**）；`Segmented` 不在 antd Wave 范围，不加。
- 环色取点击后的最终状态色：Button / FloatButton / Switch / 复选与单选 / Toggle 族按 :hover 后的边框或底色，Steps 按点击后新状态的 filled icon color 或 outlined border。`Steps` 的 `current` 变化会整段重建 `ui.Dynamic`，故 Wave 状态挂在稳定 host 上、触发时保存目标盒；否则点击刚发生环就被卸载。
- 点击波在键盘 Enter/Space 激活时同样触发（与 DOM click 一致），不会抢键盘焦点环的绘制（face 控件把 Wave 与 FocusRing 合并在一个 DrawOver 里）。`tools/statecapture` 的点击后截图改为等待 Wave 结束，`-focus` 图不再混入瞬时环。

### 10.3 回归与视觉复核

- 新增 `ant/uiux_wave_test.go`：Button 的 0px→约5px→400ms 6px→2.1s 完全消失/无帧请求/回调只一次、主色蓝调；text/link/disabled/loading 不播；Checkbox 勾选 quick 300ms、取消无波；已选 Radio 重复点击与改选；Switch、ToggleGroup、Toggle、FloatButton 的普通时长；Steps 横/竖/标题置底三布局跨重建；Enter 键盘激活与 ReduceMotion。
- 逐帧探针 `.audit/waveprobe/`（gitignored）在 100ms 目视确认：主/默认/禁用态 Button、Checkbox、Radio、Switch、Toggle、ToggleGroup 圆角、Steps 圆形图标、FloatButton 的环均居中扩散、无布局位移、无遮住文字。源对比：`.audit/audit-display1/antd-pkg/package/es/_util/wave/{style,useWave,WaveEffect,util}.js`、`button/Button.js`、`checkbox/Checkbox.js`、`radio/radio.js`、`switch/index.js`、`steps/index.js`、`tag/index.js`。
- 94 张逐示例基线因 popup 示例在 `click` 后 300ms 捕获，落在 Wave 2s 淡出期内而更新（7 个 feedback 等分组 × 4 主题组合）；1556 张总数不变，Gallery 基线无变化。是否保留这 300ms 的即时反馈可视作截图语义；当前基线保持真实点击 300ms 状态。

### 10.4 本轮结束时的剩余动效（下一轮继续）

仍沿用 §9.8 的保留项，本轮未扩大宣称：Progress 轨道（静态 value 无信号 API）、slide 的 placement 感知、Upload 进度条过渡、Carousel 250/300ms、Tour/Notification/Message 入场、Tabs 换行/卡片下划线、Rating 颜色过渡，以及 MyGo `ReduceMotion` 对 colors/opacity/radius/shadows 仍平滑的引擎边界。本轮只关闭“点击波纹缺口”，**不将整体目标标为完成**。

### 10.5 本轮验证（2026-12-25）

- `go test ./... -count=1`：全绿（含 ant 8.7s、samples 43.9s、gallery 8.6s、docs/tutorial 64.3s、tools/docsite 19.7s；1556 张逐示例基线重拍后二次比对 PASS）。
- `go test ./ant -run '^TestUIUXClickWave' -count=1 -v`：PASS（7 个顶层测试 + 各控件子测试，覆盖 400ms 0→6px 几何、2s 清除、quick 300ms、Steps 三布局重建等）。`go test ./ant -count=1` PASS。
- `go test ./gallery -count=1` PASS（4 张 Gallery 基线未变）；`go test ./tools/statecapture -count=1` PASS。
- `gofmt -l ant internal samples gallery tools` 空；`go vet ./...` 无输出；`go run ./internal/check` 通过；`golangci-lint run ./...` v2.15.0 **0 issues**；`git diff --check` 无输出。
- 未新增/修改公开 API（`ant/wave.go` 全部未导出），因此不需要重生成 API 基线；构造数 / 控件页 / 示例 / 基线总数均不变。

## 11. 后续动效收口：Rating / Tabs / Carousel / Tour（2026-12-25，goal round 2）

### 11.1 对照来源与落地

- **Rating 颜色**（`rate/style/index.js:18,32`：`star-first/second` 的 `transition: all motionDurationMid`，CSS 默认 `ease`）：每颗星用 `ui.AnimateColorTo` 在 `antdYellow` 与 `internal.FillSecondary`（colorFillContent）间做 200ms 过渡；悬停预览、点击选值、清零都走同一动画。星标缩放也由原先的 `MotionMid`（EaseInOut）改为 antd 实际的 200ms EaseCSS。修复了此前 `painted` 颜色硬切。
- **Tabs 换行 / 卡片下划线**（`tabs/style/index.js:23,188,253-256,546,744-752,813`）：线型换行页签的逐项墨条、竖向页签右侧 2px 指示条改为常驻并用 300ms EaseCSS 做颜色交叉过渡；卡片页签原来 `ui.Show` 硬切的 1px 遮线改为常驻 opacity 300ms 过渡（旧项渐隐/新项渐显，等价于 antd border-bottom-color→colorBgContainer 的 300ms 过渡）。**如实边界**：换行/竖向是逐项交叉淡出，不是 antd 单一 ink-bar 的几何 width/left 或 height/top 滑动；非换行水平线型页签仍保留既有真实几何墨条 300ms。
- **Carousel 收口**（`carousel/style/index.js:200,232,251-254,337-340` + arrows 的 `opacity motionDurationSlow`）：指示点宽度加 300ms Size 过渡（旧点 24→16、新点 16→24），点内轨道色 300ms Colors；箭头 hover `.4→1` 改为 300ms（原 200ms）。自动播放的 `dotProgress` 保留原 16→24 间隔进度，现有 `TestCarouselDotsAndProgress` 通过。严格 antd 6 的 `autoplay={{dotDuration:true}}` 对象选项与 ::after 进度分层未改 API（`CarouselAutoplay(d)` 属既有 Go 设计）。
- **Tour 入场/退场**（`ant/tour/index.js:99 animated:true` + Trigger zoom-big 200ms）：DialogBase 的面板加 zoom-big 200ms（scale .8→1 + opacity，入 EaseOutCirc / 出 EaseInOutCirc），退出经 ghost 层播完再清理。对照 `@rc-component/tour@2.4.0/es/Mask.js`，遮罩本身无 fade，故**不加**遮罩过渡。

### 11.2 回归证据

- 新增 `ant/uiux_motion_r4_test.go`（7 个顶层测试）：Rating 80ms 中间色 `(249,222,52)` 介于灰 `(240,240,240)` 与黄 `(250,219,20)`；Tabs 卡片底边 `(240,240,240)→(243,243,243)→(255,255,255)`、换行下划线 80ms 中间蓝 `(105,168,255)`、竖向指示条同上；Carousel 指示点 80ms `old=19.6/new=20.4`、300ms 后为 16/24；箭头 hover 80ms 有中间帧；Tour 打开/关闭均有中间帧且 ghost 清理后回到关闭前像素。
- 既有 `TestCarouselDotsAndProgress` / `TestCarouselAutoplay` / `Tour|Feedback` / `TestUIUXRatingSemanticsSizeAndFocus` 全部通过；`go test ./ant -count=1` PASS。`samples` 的 1556 张逐示例基线二次比对 PASS（静态终态无变，不重拍）。

### 11.3 本轮后仍保留（下一轮继续）

- **（已由 §14 以 `ProgressValue` 关闭）** Progress 轨道过渡：原静态位置参数无信号绑定，见 §14。
- **（已由 §15 更正并关闭）** slide 的 placement 感知：旧记录写的“固定 `originBottom=false` 不切原点”是误判，实际由 MyGo 自动锚点按翻转结果选择。
- **（已由 §12 关闭）** Upload 进度条：本轮探针发现 `Percent` 改变时 `ui.For` 把同 key 的整行重建（`Animating=true`，行 Enter 过渡重播），不能只在内层加 Width Transition；需先改用 `ui.ForStore` 保持行身份（或引入逐文件动画状态）再接 300ms EaseInOutCirc。
- **Notification 卡片 enter/exit 已由 §12 关闭**；Message/Notify 仍受 MyGo Toast 底座限制。Notification 的 rc CSS 对照：300ms `translateX(64px)+opacity`、曲线 cubic-bezier(.22,1,.36,1)，列表高度 600ms（见 §12.3 的剩余细分）。
- MyGo `ReduceMotion` 对 colors/opacity/radius/shadows 仍平滑（Pose/Position/Size 已遵循 ReduceMotion，自动播放 loops 已由控件自行判断）——引擎边界。整体目标保持 active。
- **目标 rev.2 追加**：用户补充“交互等方面”与“还有要有一种精致感”。后续除了上列动效，还需继续做交互细节、跨控件一致性与精细度审查；本文件 §11 只代表动效部分收口，不代表整个 goal 已完成。

## 12. Round 3：Upload 行身份 + Notification Motion（2026-12-25，goal round 3）

### 12.1 落地

- **Upload 行身份（`ant/upload.go`）**：列表和图片卡片的 `ui.For` 改为 `ui.ForStore`，`Percent` / `Status` / `Error` 变化只刷新 `ui.Dynamic` 绑定及行内控件，不重建整行、不重播 300ms Enter。列表进度条使用每行持久的 `ui.Animated`：初值直接到位，Percent 改变后 300ms EaseInOutCirc 移动；宽度在布局后由 `bar.Size().Get().Width × pctAnim/100` 计算，随主题/窗口宽度自动回算。错误→红实线、上传中→虚线、完成→灰线由动态 border 状态映射；错误态不挂主色 hover。移除按钮/卡片点击从 Store 当前值取文件，避免闭包旧值。图片卡片只更新百分比/错误文案，不重播整卡动画。
- **Notification Motion（`ant/feedback_more.go`）**：对照 `@rc-component/notification@2.1.1/assets/index.css`（antd 6.7.2 依赖 `~2.1.1`，经 unpkg 查阅）：topRight notice enter 从 `translateX(64px)+opacity:0` 到 `0 / 1`，leave 回到 `+64px / 0`，300ms `cubic-bezier(.22,1,.36,1)`（新增 `internal.EaseOutQuintCSS` 以区别于 antd 旧 token 的 `0.23,1,.32,1`）。`ui.Show` 立即卸载改为单行 `ui.For` + `s.Enter/s.Exit`，靠 MyGo ghost 层保留到退场结束再卸载。卡片同时开启 300ms Position，向后卡片在通知增减时跟随上移/下移而不是瞬移。
- **对照依据**：`@rc-component/notification@2.1.1` 的 `assets/index.css` / `es/Notification.js` / `es/Notifications.js`；unpkg meta 列表确认 antd 6.7.2 依赖版本；`@rc-component/tour@2.4.0/es/Mask.js` 确认 Tour 遮罩无 fade（§11 已同步）。

### 12.2 回归与证据

- 新增 4 个测试（`ant/uiux_motion_r4_test.go`，该文件现 11 个顶层测试）：`TestUIUXMotionUploadProgress`（初始 45% 填充宽 219px → 80ms 258px → 70% 终态 342px；Percent 更新前后移除按钮 bounds 完全相同；Animating 等断言）；`TestUIUXMotionUploadPictureKeepsRow`（Percent 更新/错误态切换都不 Animating、bounds 不变）；`TestUIUXMotionNotificationEnterExit`（打开/关闭均有 100ms 中间帧，ghost 结束后回得到关闭前像素）；`TestUIUXMotionNotificationStackGlide`（第二条 top：147.6 → 80ms 54.4 → 终态44.0，确认是过渡不是跳变）。
- `go test ./ant -count=1` PASS；`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 张静态基线无变）。完整门禁见下轮提交日志。

### 12.3 仍未关闭

- Progress 轨道（`Progress(value float64)` 静态参数无信号 API）**已由 §14 关闭**；placement 感知 slide **已由 §15 更正并关闭**（删除无效的 originBottom 与显式原点，补上下翻转回归）。
- Notification 的 **stack 收拢缩放/裁切**与 rc-notification 的列表高度 `600ms + 200ms delay` 近似未全接：当前以卡片 300ms Position 平滑补位；Message/Notify 仍由 MyGo Toast 限制。
- MyGo ReduceMotion 对 colors/opacity/radius/shadows 的引擎边界。
- “精致感”与交互层面的逐控件审查仍未完成；整体 goal 保持 active。

## 13. Round 4：Notification 悬停暂停计时（2026-12-25，goal round 4）

### 13.1 对照与实现

- antd 6.7.2 `es/notification/useNotification.js:55` 的 `pauseOnHover` 默认是 `true`；`@rc-component/notification@2.1.1` 的 `es/Notification.js` 把鼠标进入/离开挂到 notice 根元素，`es/hooks/useNoticeTimer.js` 用 `passTimeRef` 累计已用时间：`onPause` 先把当前这段 raf 时间并入累计再停表，`onResume` 从已用时间继续走剩余时长，而不是重新计满一轮。
- `ant/feedback_more.go` 新增未导出 `notifTimer`，把既有基于 `c.After` 的一次性计时改为可暂停的剩余时长计时：每轮打开/重开用完整 duration 调 `reset`；指针进入卡片时以 `c.Now()` 扣掉已用时间并取消当前 timer；移到卡片内其它子元素时 MyGo 的祖先悬停链不会触发离开；移出后只安排剩余时长。`NotificationDuration` 的 godoc 已删除“悬停不会暂停”的简化说明。显式 `NotificationDuration(0)` 仍不建计时器。

### 13.2 回归与证据

- 新增 `ant/uiux_feedback_test.go::TestUIUXNotificationHoverPausesAndResumesTimer`：2s 通知先走过 800ms → 指针进入标题悬停 3s 仍不关闭 → 在卡片内移到描述再等 2s 仍不关闭 → 移出后 700ms 尚未关闭、再 450ms（已超过剩余约 1.2s）关闭。
- 既有 `TestNotificationDurationAndAction`、`TestNotificationActionReopenRestartsDuration`（操作按钮重开重新计满）、`TestUIUXNotificationDefaultDuration`、堆叠与 motion 回归全部通过。
- 静态基线：`feedback-17-light-standard.png` / `feedback-17-dark-standard.png` 两张预期更新（总数仍 1556）。原因：卡片现在必须接收悬停事件才能暂停计时，于是参与指针命中；`反馈/水印、引导与通知` 截图在点击“显示通知”后指针停在通知与背后按钮的重叠边缘，新卡片截获悬停，背后按钮的蓝色 hover 边框消失（差异仅按钮顶边 x112–199 / y16–23，112 像素）；compact 两张保持逐字节一致。其余 1554 张通过，重跑 `TestControlScreenshots` PASS。

### 13.3 仍保留

- Progress 轨道过渡**已由 §14 关闭**；placement 感知 slide **已由 §15 更正并关闭**；Notification stack 的 600ms 列表高度/收拢裁切；Message/Notify 的 Toast 底座；ReduceMotion 对 colors/opacity/radius/shadows 的引擎边界。
- 逐控件的“交互 / 精致感”审查仍未完成；整体 goal 保持 active，本轮不宣称结项。Notification 的 `pauseOnHover` 关闭选项当时未提供，**已由 §16 的 `NotificationPauseOnHover(false)` 补齐**。

## 14. Round 5：Progress 动态值、宽度与状态色过渡（2026-12-25，goal round 5）

### 14.1 对照与 API

- antd 6.7.2 `es/progress/style/index.js:100-106` 的线形 `track`：`transition: all 300ms motionEaseInOutCirc`，`Line.js` 设 `width: ${percent}%`。同一 `all` 也过渡 `background: colorPrimary` → `colorSuccess` / `colorError`。v6 线形是 div 轨道（不是 rc-progress SVG）；`@rc-component/progress@1.1.0` 只用于 Circle：`Circle/util.js` 的 `stroke-dashoffset`/`stroke-dasharray`/`stroke` 都是 `.3s ease`（`useTransitionDuration` 把时长钉在 300ms）。
- 新增兼容导出 **`func ProgressValue(v *ui.Signal[float64]) ProgressOption`**（`ant/feedback.go`，已重新生成 `api/ant.txt`）。传 Signal 后信号即 0–100 值来源并忽略位置参数 `value`（示例写 `ant.Progress(0, ant.ProgressValue(value))`）；未传时仍走原来的静态路径、不建动画节点。`Progress` 与 `ProgressCircle` 共用该选项。

### 14.2 落地

- **线形**：信号变化时由持久的 `ui.Animated` 推动填充宽度（`track.Size().Get().Width × pctAnim/100`）；同时用 `ui.AnimateColorTo` 在 accent / success / danger 间走 300ms EaseInOutCirc。尾部百分比和 success/error 徽标由 `ui.Dynamic` 按目标值即时更新（success icon、100% 文字替换、0–100 钳制同静态路径）。`samples/feedback/demo.go::ProgressDemo` 的线形/环形两条都不再 `ui.Dynamic` 整块重建，拖动滑块能连续看到 300ms 过渡。
- **环形**：Canvas 自绘（同 Rating 星标需显式 `Repaint`），`pctAnim` 驱动弧长、`colorAnim` 驱动 stroke 色，时长 300ms EaseCSS；`ui.Effect` 订阅这两个动画值并 `box.Repaint()`，中心文字/勾叉仍按目标值即时更新。静态调用保持原路径；`ProgressStatus` 显式 success/error 与自动 ≥100 success 均生效。
- **边界**：绑定 `ProgressValue(nil)` 不在接口契约内（signal 不可为 nil）；未做 antd `Progress` 的 `steps` / `percentPosition` / `loading` 条纹等未移植维度；ReduceMotion 对 colors/opacity 的 MyGo 引擎边界仍在。placement 感知 slide 已在 §15 复核并关闭；Notification stack 600ms 等保留项不变。

### 14.3 回归与证据

- 新增 `ant/uiux_progress_motion_test.go` 3 组（instrumented `ui.NewTester`，精确主色像素）：线形 20% 填充宽 **85px → 80ms 154px → 70% 303px**（文字在 `Set(70)` 后即 70%、settle 后不请求帧）；自动 success 时取样点轨道色在 80ms **既非 accent 也非 success 绿**，再等 300ms 后为 success（失败/成功徽标随目标值切换）；环形主色像素 **20%=389 → 80ms 1066 → 70%=1323**，100 时 100% 文字换成勾图标，最终无动画请求。
- `go test ./ant` 全绿；既有 `TestProgressLine`、`TestProgressCircle`、`TestFeedbackFollowsThemeAndDensity` 通过；全量逐示例截图 `TestControlScreenshots` PASS、1556 张静态基线**无变**（静态路径未动；ProgressDemo 初始 68 的最终像素与旧版一致）。

## 15. Round 6：placement 感知 slide 的实测更正与清理（2026-12-25，goal round 6）

### 15.1 对照与复核

- antd 6.7.2 `es/dropdown/dropdown.js:90-104` 按请求 placement 选 `slide-up`（bottom*）或 `slide-down`（top*）；`es/style/motion/slide.js` 的 `slideUpIn` 是 scaleY(.8)→1、`transformOrigin: 0% 0%`，`slideDownIn` 是 `100% 100%`；`es/select/style/dropdown.js:52-74` 也把 bottomLeft 映到 slideUpIn、topLeft/topRight 映到 slideDownIn。即原点必须跟**实际**贴在锚点的哪一侧走。
- 用真实 `ui.PopoverBase` 浮层（上方放大内容盒、锚点分别在顶部与底部）复核：顶部锚点 `AttachedPlacement().Side == SideBottom (1)`，底部空间不足会翻成 `SideTop (2)`。把原 `originBottom` 传 `false` 与 `true` 的逐帧主色内容盒边界完全一致：下方时初始 `(25,35)-(142,176)` → 终态 `(25,35)-(142,186)`（**顶边固定 35**，底边展开）；翻上方时初始 `(25,112)-(142,216)` → 终态 `(25,87)-(142,216)`（**底边固定 216**，顶边展开）。两个方向的内容宽度都保持 118px，说明只做 scaleY。故旧参数在 Transition 的 Pose 插值中未生效，实际原点已由 MyGo 的 attached-origin 按翻面结果自动算出；§9.8/§11.3/§12.3 里“仍固定 false、翻上方不从底边展开”的旧结论是误判。

### 15.2 改动

- `internal.PopupPanelSlide` 删除误导性的 `originBottom bool` 参数与 `s.Enter/s.Exit` 里的显式 `OriginX/OriginY`，只保留容器外观、200ms 入场 EaseOutQuint / 退场 EaseInQuint、Opacity 与 `ScaleY(0.8)`。原点交给 MyGo 对 `AttachedPlacement` 浮层的自动锚点（贴锚点侧固定，向锚点收拢）。11 处调用（cascader / combobox / nav×2 / picker / select / select_multi / select_search / transfer / treeselect）全部去掉第三个 `false`；公开 `ant` API 无变化，`api/internal.txt` 因内部 helper 签名清理已重生（内部包、非公开 API；原因与证据即本节）。`api/ant.txt` 本轮未变。
- 新增 `ant/uiux_slide_placement_test.go::TestUIUXMotionSlideFollowsAttachedPlacement`，对上述两个方向逐帧断言：真实 `Side`；入场 t=0 内容盒比终态短、顶/底哪边固定、方向与 `SideBottom/SideTop` 一致；宽度不变（仅纵向缩放）；80ms 有中间帧；380ms 已静止。**没有把旧参数设为 `true` 当作替代，而是删掉死参数根因。**

### 15.3 仍保留

- Notification stack 的 600ms 列表高度/收拢裁切与 200ms delay 仅部分近似；Message/Notify 的 MyGo Toast 底座无独立入场曲线；ReduceMotion 对 colors/opacity/radius/shadows 的引擎边界；Progress 的 steps/percentPosition/loading 等未移植维度。
- 退场沿用既有 MyGo 浮层 ghost 路径，本轮只回归入场原点；逐控件的“交互 / 精致感”审查仍未完成，整体 goal 保持 active。

## 16. Round 7：NotificationPauseOnHover 开关（2026-12-25，goal round 7）

### 16.1 对照与 API

- antd 6.7.2 `es/notification/useNotification.js:55` 的 `pauseOnHover` 默认 `true`，并原始传给 `useRcNotification`；`@rc-component/notification@2.1.1` 的 `useNoticeTimer` 在 false/true 时切换是否暂停已用时间。上一轮已实现默认冻结/续跑，但 Go 侧没有关闭入口；antd 的 API 允许显式 `pauseOnHover: false` 后仍照常计时。
- `ant/feedback_more.go` 新增兼容导出 **`func NotificationPauseOnHover(b bool) NotificationOption`**；`notificationConfig.pauseOnHover` 默认 `true`（默认开启故用 bool 选项，符合仓库选项约定）。计时仍由 `notifTimer` 管理：`PauseOnHover(false)` 时 `card.OnHover` 不调用 `timer.hover`，到 `NotificationDuration` 仍自动把 `open` 写回 false；`true` 与默认一样冻结并续跑。即使 false 仍挂 `OnHover` 回调，卡片保持与真实通知 DOM 一致的悬停命中、不会把指针漏给背后的按钮。`NotificationDuration(0)` 仍无常驻计时可暂停。`samples/feedback/demo.go::GuideDemo` 的 5s 通知显式带 `NotificationPauseOnHover(true)`；`api/ant.txt` 已重生。

### 16.2 回归与证据

- 新增 `ant/uiux_feedback_test.go::TestUIUXNotificationPauseOnHoverOption` 两个子例（1.2s 通知，指针进入标题后等 1.5s）：`disabled=false` 时 open 到点变 false；`enabled=true` 时仍暂停、open 保持 true。既有 `TestUIUXNotificationHoverPausesAndResumesTimer`（默认暂停与剩余时长续跑）、`TestNotificationActionReopenRestartsDuration`、`TestUIUXNotificationDefaultDuration`、堆叠与 motion 回归全部通过。
- `go test ./ant -count=1` PASS；`TestControlScreenshots` PASS，1556 张静态基线无变（选项不改变默认外观/初始截图）。`api/ant.txt` 新增该选项导出，`api/internal.txt` 本轮不变。

### 16.3 仍保留 / 新记录边界

- Notification stack 的 600ms 列表高度/收拢裁切与 200ms delay 仍只是部分近似；Message/Notify 的 MyGo Toast 底座、ReduceMotion 对 colors/opacity/radius/shadows 的引擎边界、Progress 的 `steps`/`percentPosition`/`loading` 等未移植维度仍在。
- **本轮排查中另发现的 MyGo ghost 边界（未修）**：用真实 `Select` 按 Esc 关闭，退场首帧起选项文本已从画面/文本树消失，只面板壳仍缩放淡出；`Tester.Animating()` 在关闭后 380ms/1380ms 仍为 true，到 6380ms 才停（最小自绘 `PopupPanelSlide` 探针在关闭后 400ms 已静止，但内容子树同样随关闭被移除）。这说明退出时内容保持需 MyGo 层 ghost 保留子树，或为所有浮层另建持久内容包装；不在上层控件本轮安全修复范围，待后续评估。逐控件的“交互 / 精致感”审查仍未完成，整体 goal 保持 active。

## 17. Round 8：TagOnClick 与点击 Wave（2026-12-25，goal round 8）

### 17.1 对照与实现

- antd 6.7.2 `es/tag/index.js:159`：`isNeedWave = isFunction(restProps.onClick) || children?.type === 'a'`；为真时第 187 行用 `<Wave component="Tag">` 包住整颗标签。Wave 是默认 slow 版（6px / 400ms EaseOutCirc，2s 淡出），不像 Checkbox/Radio 走 quick。普通无点击 Tag 不挂 Wave；关闭图标是独立 click 目标，antd 第 106 行 `stopPropagation`。
- `ant/display.go` 新增兼容导出 **`func TagOnClick(fn func()) TagOption`**（`tagConfig.onClick`）；仅当回调非 nil 时给标签本体 `attachClickWave`（圆角 `ControlRadius(t, Small)`、波色取 `pal.Border` 并按 `validWaveColor` 回退到 `t.Accent`，对应 antd `getTargetWaveColor` 的 border→background→primary 顺序），并在 `el.OnClick` 中先 `wave.start()` 再运行回调。无 `TagOnClick` 的标签路径完全不变。
- `samples/display/demo.go::Tags` 的「默认」标签带 `TagOnClick`，点击后下方 `ui.Dynamic` 显示「已点选：默认」；初始画面与旧基线一致。`api/ant.txt` 已重生。

### 17.2 回归与证据

- 新增 `ant/uiux_wave_tag_test.go`：`TestUIUXClickWaveTag`（Tag 64×21；点击 96ms 外围扩 5px、400ms 扩到 6px、2.2s 后 0 环像素且不请求帧，回调只触发 1 次）；`TestTagOnClickCloseDoesNotBubble`（点文字只触发 `TagOnClick`；点 × 只触发 `TagOnClose`，不触发标签本体回调）。
- `go test ./ant -count=1`、`TestControlScreenshots`（1556 张）全绿且静态基线无变；既有 Wave 全套（Button/FloatButton/Checkbox/Radio/Switch/Steps 排除项）和 Tag 示例均通过。

### 17.3 仍保留 / 尝试记录

- Notification stack 600ms 列表高度/收拢裁切、Message/Notify Toast 底座、ReduceMotion 引擎边界、Progress 的 `steps`/`percentPosition`/`loading` 等、MyGo ghost 退场内容子树边界，以及逐控件“交互/精致感”审查仍在；整体 goal 保持 active。
- **已回退的试验**：尝试在 `PopupPanel`/`PopupPanelSlide` 内加带同周期 `Exit(opacity .9999)` 的透明内容包装来保住 ghost 退场子树——探针中确实能让内容继续绘制（红盒退场首帧仍有完整边界），但 MyGo 以“当前父节点”决定新节点归属，直接 `sel.Item(...)` / 子构造器仍挂到原根，导致 40 张弹出示例最终内边距/布局变化（如 Select 下拉 padding 4 被绕过）。因此已 `git restore` 该试验、未提交。若续作要修 ghost，必须同时重构各调用点的 children 构造上下文（而非只改 helper），并重拍受影响基线；不要直接复活这个半成品。

## 18. Round 9：ProgressActive 扫光状态（2026-12-25，goal round 9）

### 18.1 对照与实现

- antd 6.7.2 `es/progress/style/index.js:5-20,86-98`：线形 `status-active` 时 `.ant-progress-track:after` 使用 `genAntProgressActive` 关键帧——0–20% 为 `translateX(-100%) scaleX(0)`、opacity `.1→.5`；20%→100% 在 `motionEaseOutQuint` 下走到 `translateX(0) scaleX(1)`、opacity 0。`progressActiveMotionDuration=2.4s`（同文件 282 行），infinite。`progress.js:59-64` 把显式 `active` 保留为 active，即使 value≥100 也不自动切 success；`background: colorBgContainer`（`style.Palette.Background`）。
- `ant/feedback.go` 新增兼容导出 **`func ProgressActive() ProgressOption`**（`progressStatusActive Status = "active"` 显式设置 `statusSet`）。线形 `Progress` 的填充盒（静态宽度或 `ProgressValue` 的 Animated 宽度两种路径）挂 `progressActiveStripe` DrawOver：从首次绘制起算每 2.4s 一周期；只在前 20% 不画，之后 `e=EaseOutQuint((phase-.2)/.8)`，在填充圆角 `Clip` 内叠加 `Background.Alpha(.5*(1-e))`，矩形取 `X=r.X-r.W*(1-e)/2, W=r.W*e`（等价于 CSS 的 translateX(-100%)+scaleX(e) 左侧展开）。回调调用 `p.AnimationFrame()` 无限循环；`p.ReduceMotion()` 时不画且不请求帧。`ProgressCircle` 不画条纹（antd 的 active 规则仅 line track::after），传选项只作为显式 active 状态。`api/ant.txt` 已重生。
- `samples/feedback/demo.go::ProgressDemo` 线形进度使用 `ProgressActive()`，拖动滑块时扫光随填充盒持续循环；该示例的静态截图相位为 0（无高光），基线哈希不变。

### 18.2 回归与证据

- 新增 `ant/uiux_progress_motion_test.go::TestUIUXProgressActiveStripe`：静态 60% active 的填充取样点初始为主色 `#1677ff`；600ms 后为 `#5ea1ff`（严格介于主色与容器色 `#ffffff` 之间）；再 1.8s（整一周期）回到主色起点；`FrameRequested()` 为 true 证明 infinite 扫光在走帧；ReduceMotion 分支 `FrameRequested()` false 且填充存在。既有静态/`ProgressValue` 线宽、色过渡、环形回归全过。
- `go test ./ant -count=1`、既有 1556 张静态截图基线不变；文档站 API 覆盖用例随新选项同步（示例已真实调用）。`samples/typography/typography_test.go` 的 infiniteMotion 白名单登记 `Feedback/可交互进度条`（ProgressActive 的 2.4s 无限扫光）；其余示例仍受“持续请求帧即失败”的守卫。

### 18.3 仍保留

- Notification stack 的 600ms 高度/裁切细节、Message/Notify Toast 底座、ReduceMotion 对 colors/opacity/radius/shadows 的引擎边界、Progress 的 `steps`/`percentPosition` 等未移植维度、MyGo ghost 退场内容子树边界，以及逐控件“交互 / 精致感”审查仍在；整体 goal 保持 active。

## 19. Round 10：ProgressSteps 分段进度（2026-12-25，goal round 10）

### 19.1 对照与实现

- antd 6.7.2 `es/progress/Steps.js` + `progress/style/index.js:219-245`：`steps` 时 line progress 改为 n 个独立 `.ant-progress-steps-item`，每段默认宽 14px、高 8px、间隔 2px（`progressStepMarginInlineEnd = marginXXS/2`）、无圆角；`current = customRounding(steps × percent /100)`（默认 `Math.round`），索引 `i <= current-1` 点亮为 `defaultColor`，其余 `remainingColor=colorFillSecondary`。`steps-item` 的 `transition: all 300ms`（CSS 默认 ease）；`steps` 不会进入 continuous track 的 active `::after` 扫光。
- `ant/feedback.go` 新增兼容导出 **`func ProgressSteps(n int) ProgressOption`**：n>0 时改渲染 n 段 `t.Space(3.5) × h`（14×8 标准档）的方段，间距 `t.Space(0.5)`（2px），余段 `internal.FillSecondary(t)`（colorFillSecondary）。静态值直接按 `round(n × clamp(value)/100)` 点亮；配 `ProgressValue` 时每段用 `ui.AnimateColorTo` 在点亮/未点亮色间做 300ms EaseCSS 过渡。状态色仍走既有 default/success/error 语义，分段模式不叠加 `ProgressActive` 的 continuous 扫光；n≤0 回退连续线形。`api/ant.txt` 已重生。
- `samples/feedback/demo.go::ProgressStatusDemo` 增加 `ant.Progress(60, ant.ProgressSteps(7))`（`round(7×0.6)=4` 段点亮，亮 4 段/余 3 段）；`feedback-05-*` 四张基线已重拍，总数仍 1556。

### 19.2 回归与证据

- 新增 `ant/uiux_progress_motion_test.go::TestUIUXProgressSteps`：5 段 60% 点亮前 3 段（单段纯主色连续宽 14px）；第 4 段初始非主色，`ProgressValue.Set(80)`（`round(4)=4` 应点亮索引 0–3）后 80ms 为 `#5399fb`（主色 `#1677ff` 过渡途中），再 300ms 到主色；最终不请求帧。60/80% 文字即时更新。既有 Progress（静态/动态线宽、状态色、环形、active 扫光）与全部 ant 回归通过。
- `go test ./ant -count=1`；`TestControlScreenshots`（`feedback-05-*` 预期更新后）1556 张通过；示例/API 覆盖与文档站门禁通过。

### 19.3 仍保留

- Notification stack 的 600ms 高度/裁切细节、Message/Notify Toast 底座、ReduceMotion 对 colors/opacity/radius/shadows 的引擎边界、Progress 的 `percentPosition` 等未移植维度、MyGo ghost 退场内容子树边界，以及逐控件“交互 / 精致感”审查仍在；整体 goal 保持 active。

## 20. Round 11：Notification 默认 stack 折叠、缩放裁切与悬停展开（2026-12-25，goal round 11）

### 20.1 对照与实现

- antd 6.7.2 `es/notification/useNotification.js:22-24,80-101` 的 `DEFAULT_STACK_CONFIG={offset:8}` 会传给 rc-notification，`useStackConfig` 保留该默认，所以 **stack 默认开启**；`@rc-component/notification@2.1.1` 的 `hooks/useStack.js` 默认 `threshold=3`，`NotificationList/index.js:109-126` 的 `expanded = stackEnabled && (listHovering || keys.length <= threshold)`。此前本库一直按旧版线性列表渲染、旧卡在顶部，属于行为差异，不只是“尾部动画细节”。
- rc `useListPosition/index.js` 从 `configList`（最旧→最新）反序遍历：`getIndex` 返回 `keys.length-index-1`，index 0 是最新、位于 y=0（顶部）；折叠时旧卡 `y = 前一张底 + offset(8) - 自身高`，展开时按列表顺序自上而下留 16px gap。CSS `notification/style/index.js:122-133` 折叠且悬停时 `expanded`：最新以外的 index 1/2 分别 scale `.94`/`.88`（`1-min(index,2)*0.06`），index 0 不裁切、旧卡 `clip-path:inset(50% -50% -50% -50%)` 只露下半部，index≥threshold 的旧卡 opacity 0 且 pointer-events:none；notice transition 300ms `cubic-bezier(.22,1,.36,1)`，作用于 transform/inset/clip-path/opacity。antd 的列表内容容器高度下降另有 600ms delay 200ms 的过渡（本轮未做该容器层，见 20.3）。
- `ant/feedback_more.go` 的 `notifRegistry.layout` 按活跃（open）通知重算：活跃数≤3 或任一条 hover 时展开，最新在顶、旧卡按 gap 向下排；>3 且未 hover 时折叠，offset 取 `t.Space(2)`（8px），index 1/2/≥3 的 scale 对齐 `.94`/`.88` 并封顶 `.88`，旧卡 `ClipInset` 只露下半部，超过 threshold 的最旧卡隐藏且 `HitTest` 不接收指针。hover 用 registry 的任一活跃卡 `hover` 状态驱动（`setHover` 递增 `rev`），触发展开/离开收拢，均走既有 300ms EaseOutQuintCSS 过渡（新增 `ClipInset:true`、`Shadow:true`）。
- 隐藏卡在 MyGo 中 `Opacity(0)` 仍会绘制独立 boxShadow，且 `ClipInset` 不遮阴影；因此隐藏时同时把 `style.Shadow` 归零（随 300ms Shadow 过渡）并整盒 `ClipInset(100%)`。退场中的卡使用最后一次布局缓存（`entry.last`），避免关闭隐藏卡时 `open=false` 把布局回退成可见状态；修复了 5→4 条关闭隐藏旧卡时阴影多一层的泄漏。
- 既有回归按 antd 正确顺序更新预期：`TestNotificationStacksAndMovesUp`、`TestNotificationStackSurvivesDynamicRebuild`、`TestUIUXMotionNotificationStackGlide`（关闭最新通知，旧通知上移）；`TestUIUXNotificationRegistryCleansAfterUnmount` 与 `TestUIUXNotificationHeightChangeReflows`（最新通知长高后旧卡下移）。新增 `ant/uiux_notification_stack_test.go::TestUIUXNotificationDefaultStackCollapse`。

### 20.2 回归与证据

- 新测试用 5 条默认时长 0 的通知（900×860、Light）：折叠稳态最新标题宽 302px、y≈44；index 1 宽 283.88 = 302×.94、y≈56.1；index 2 宽 265.76 = 302×.88、y≈68.1；index≥3 同样 .88 但被隐藏。折叠稳态 `FrameRequested()==false`；关闭最旧隐藏卡 400ms 后文本树移除且与关闭前**逐字节截图像素完全一致**（证明隐藏卡的 opacity/阴影都被隐藏）。悬停最新卡后 100ms 图像既不同于折叠也不同于展开（300ms 过渡有中间帧），500ms 后四条剩余通知宽度全部为 302、标题 y≈44/147.6/251.2/354.8，`Animating()==false`；指针移出 100ms 时为收拢途中，再 400ms 后与折叠原图逐字节一致。
- 既有 Notification 默认时长、hover 暂停/恢复、`NotificationPauseOnHover(false/true)`、操作重开、Dynamic 重建、堆叠上移/高度回流与退场 ghost 测试全部 PASS；`go test ./ant -count=1` PASS，1556 张静态截图基线未变（示例只展示单条通知，不影响 settled golden）。`gofmt`/`go vet`/`internal/check`/`golangci-lint`/全量 `go test ./...` 证据见收尾记录。

### 20.3 仍保留 / 边界

- 已对齐 antd 默认 stack 的 offset 8/threshold 3、折叠/展开、最新在顶、缩放/裁切/隐藏、300ms 过渡与 hover 展开；**未**暴露 antd 的 `stack` 配置面（`stack:false`、自定义 threshold/offset），也**未**复刻列表内容容器 `height 600ms delay 200ms` 这一容器层（当前每张卡独立 300ms 位移动画）。Message/Notify 的 Toast 底座、ReduceMotion 对 colors/opacity/radius/shadows 的引擎边界、Progress `percentPosition` 等未移植维度、MyGo ghost 退场内容子树边界，以及逐控件“交互 / 精致感”审查仍在；整体 goal 保持 active。

## 21. Round 12：ProgressPercentPosition 数值位置与 ProgressHeight（2026-12-25，goal round 12）

### 21.1 对照与实现

- antd 6.7.2 `es/progress/progress.js:38-45,92-116,139-155`：`percentPosition` 默认解构为 `align='end'`、`type='outer'`；`Line.js:42-...,145-155` 把 `progressInfo` 作为 rail 后的子节点（outer）或放进填充 track 内（inner）。`progress/style/index.js:124-152`：outer + start 用 `order:-1` 放到轨道前，outer + center 用 `-body-layout-bottom` 改为 `flex-direction:column; align-items:center; gap:marginXXS(4px)`（DOM 仍 rail 在前、数值在下）；inner 的 `indicator-inner` 是白色（`colorWhite`）、`paddingInline:paddingXXS(4px)`、宽 100% 的 flex，`align=start/center/end` 对应 `justify-content:start/center/end`。`track` 的 `min-width:max-content` 保证低进度时百分比仍完整；`progress.js:101-107` 的 inner 始终走百分比 Text 分支（即使 success / error，不切状态徽标）。antd 6.7.2 的 Progress 源码/d.ts **没有 `loading` 属性**，旧台账中的 `loading` 条目不再列为缺口。
- `ant/feedback.go` 新增兼容导出：
  - `type ProgressAlignKind` + `ProgressAlignStart/Center/End`；
  - `type ProgressPositionKind` + `ProgressPositionOuter/Inner`；
  - `func ProgressPercentPosition(align ProgressAlignKind, placement ProgressPositionKind) ProgressOption`；
  - `func ProgressHeight(units float32) ProgressOption`（主题单位，默认 2=8px；对应 antd size 的线形高度子集，文档给出的 inner 示例用 20px 高）。
  `ProgressPercentPosition` 保持默认 end+outer 像素不变；start outer 把数值放左、轨道在右；center outer 用全宽 Column 把数值放轨道下方居中（gap 4px）；inner 把白色百分比放进填充轨道，start/center/end 沿填充区对齐并加 4px 横向 padding；填充轨道用 MyGo `ui.ShapeText` 实测标签宽度 + 8px padding 作为 `MinWidth`，保证 0%/100% 不被零宽轨道裁掉。Dynamic 的 `ProgressHeight` 用于连续与分段轨道；Circle 忽略高度/对齐（但 inner 时 antd 共享 Text 分支让它 success 也显示百分比，本库同步该文字行为）。`ProgressSteps` 的 inner 只强制百分比文字、不改变分段轨道后的布局。`api/ant.txt` 已重生。
- `samples/feedback/demo.go::ProgressDemo` 追加两条示例：`center+outer`（条下居中 60%）与 `start+inner + ProgressHeight(5)`（蓝条内左对齐白色 60%）；`feedback-04-*` 四张基线已预期更新，总数仍 1556。

### 21.2 回归与证据

- 新增 `ant/uiux_progress_motion_test.go::TestUIUXProgressPercentPosition`：480×180、内容区 432px、padding 24；start outer 数值 x=24、填充从 62 开始；center outer 数值 y=36 位于填充底 32 下方、中心 240 对齐进度区中心 240；inner center 填充宽 51%、文字中心 134.2 vs 填充中心 134.0，轨道高 20，白色文字像素 108；inner start 文字 x=28（填充左界+4），inner end 右界对齐填充右界−4；inner success 显示 100%、Circle inner success 显示 100%；percent=0 的 inner center 仍显示 0% 且文字宽 19px、填充扩到能容纳文字。
- 新增 `TestUIUXProgressPercentPositionDynamic`：`ProgressValue` 20→70，文字即时变 70%，内嵌填充中心 20%=67.0 → 80ms=101.5（中间帧）→ 终态 175.0，300ms 后不再请求帧。既有 Progress 线宽/状态色/Circle/Active/Steps 测试全部 PASS；`go test ./ant -count=1` PASS，`feedback-04-*` 更新后 1556 张静态基线全部通过，文档/示例/API 覆盖与全量门禁通过。

### 21.3 仍保留 / 边界

- 本轮补齐 percentPosition 的四组线形位置 + 可加高轨道；未实现 antd `format` 自定义模板、success 分段、`railColor/strokeColor` 自定义色板与 `size` 的小/任意档完整面，这些仍属未移植的 Progress 维度。旧台账所列 `loading` 不是 antd 6.7.2 的 API，已从缺口清单删除。Notification 自定义 stack 配置/600ms 容器高度、Message/Toast、ReduceMotion 引擎边界、MyGo ghost 退场子树及逐控件“交互 / 精致感”审查仍在；整体 goal 保持 active。

## 22. Round 13：ProgressFormat 自定义进度文字（2026-12-25，goal round 13）

### 22.1 对照与实现

- antd 6.7.2 `es/progress/progress.js:93-116`：`format(percent, successPercent)` 存在时 `progressInfo` 始终走 Text 分支（即使 status 为 success / exception，也不切实心勾/叉）；默认格式是 `${percent}%`。`progress/style/index.js:37-56` 的 `.indicator` 默认 `colorText`，外层 `status-exception` / `status-success` 分别把文字色改成 `colorError` / `colorSuccess`；inner 的 `.indicator-inner { color: colorWhite }` 优先级更高。Circle 的 `.circle .indicator { color: circleTextColor }` 在后续样式覆盖状态色；Steps 不套用 inner 白色/布局样式。
- `ant/feedback.go` 新增兼容导出 **`func ProgressFormat(fn func(int) string) ProgressOption`**。Go 简化为单参数：fn 收到本库既有规则下钳制并四舍五入的 0–100 整数，返回完整文案（不再传 antd 的 successPercent）。默认 `"%d%%"`；传 nil 恢复默认。传了模板时：线形外置文字即使自动 success（value≥100）或显式 error 也显示模板文字，文字颜色取 `progressIndicatorColor` 对应的主题 Success / Danger / Text；inner 仍为白色；Steps inner 只强制文字并使用状态色；Circle 显示模板文字且保持 circle 文字色。
- inner 的最小宽度实测从默认 `"%d%%"` 改为实际模板输出（`progressText` → `ui.ShapeText` + 8px padding），所以 `format` 返回较长文案时，0% 也会按文字宽度扩展填充轨道而不裁字。`ProgressValue` 动态改变目标值时，`ui.Dynamic` 立即用新值调用模板重建文案（所以模板应保持轻量、幂等）。
- `samples/feedback/demo.go::ProgressDemo` 追加 `ant.Progress(68, ant.ProgressFormat(func(p int) string { return fmt.Sprintf("%d / 100", p) }))`，四张 `feedback-04-*` 基线已预期更新，总数仍 1556。`api/ant.txt` 已重生。

### 22.2 回归与证据

- 新增 `ant/uiux_progress_motion_test.go::TestUIUXProgressFormat`：68.4 的模板收到 68 并只显示 `68 pts`（不残留默认 `68%`）；100 的 success 显示 `done 100` 且文字矩形内纯 success 主题色像素 32 个；error 显示 `bad 68` 且纯 danger 主题色像素 77 个（不再夹杂状态徽标）；inner center 0% 的自定义 `0 points remaining` 宽 115.9px、填充包围盒宽 123px 且文字完整落在填充内；Circle success 的 `done 100` 显示文字；ProgressValue 20→70 时文案立即由 `20 pts` 变 `70 pts`，400ms 后无动画帧。既有 Progress 对齐/高度/动态/Circle/Active/Steps 回归全部 PASS。
- `go test ./ant -count=1`；`feedback-04-*` 更新后 1556 张静态基线、Gallery、文档站、API 覆盖与全量 `go test ./...` 通过（收尾记录见提交说明）。

### 22.3 仍保留 / 边界

- 未移植 antd `format` 的第二参数 `successPercent`（本库没有 success 并行进度）；Progress 的 success 分段、`railColor/strokeColor` 自定义色板与完整 `size` 档仍留待后续。Notification 自定义 stack 配置/600ms 容器高度、Message/Toast、ReduceMotion 引擎边界、MyGo ghost 退场子树及逐控件“交互 / 精致感”审查仍在；整体 goal 保持 active。

## 23. Round 14：Message / Notify Toast 入场与退场 Motion（2026-12-25，goal round 14）

### 23.1 对照与实现

- antd 6.7.2 `es/message/PureList.js` 的 Message 直接复用 `@rc-component/notification` 的 `NotificationList placement="top"`（`stack:false`），并非无 Motion 的独立静态提示。`@rc-component/notification@2.1.1 assets/index.css` 的 `.rc-notification-top` 进入/出现从 `translateY(-64px)+opacity 0` 到原位，退场从原位回到 `translateY(-64px)+opacity 0`；antd `notification/style/notification.js` 的 `genNotificationItemMotionStyle` 以 `motionDurationMid=200ms`、`motionEaseInOut`（`cubic-bezier(.645,.045,.355,1)`）过渡 `transform/inset/clip-path/opacity`，覆盖 rc 资源里的 300ms/Quint 默认值。Message 2 秒/3 秒计时仍与 Motion 独立，退场期间保留 ghost。
- `ant/feedback.go::antToastViewport` 的 `msg.Root.Style(...)` 增加 `ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200ms, Ease: internal.EaseAntdInOut}, Pose: true, Opacity: true})` 与 `style.Enter/Exit(style.Pose(style.Transform{Y: -t.Space(16)}), style.Opacity(0))`。标准档 `t.Space(16)=64px`，曲线用 `EaseAntdInOut`；`Pose` 移动由 MyGo 的 `Pose` 过渡负责（ReducedMotion 下遵循既有引擎策略），`Opacity` 同步。`entering/leaving` 都作用于 MyGo `For` 行的根，故退出时自动保留 ghost 到 200ms 再卸载。Message 与 Notify 共用该 root，两者同时补齐；无公开 API 变化，也不改静态外观/示例截图。

### 23.2 回归与证据

- 新增 `ant/uiux_message_motion_test.go`：
  - `TestUIUXMessageMotion`：点击后 `Animating()==true`；入场首帧标题 y≈−53.7（低于稳态 8.0）、采样中间帧 y≈6.0 位于两端之间且与首帧/稳态像素都不同；300ms 后静止、文案仍在；2 秒后默认 3s 的 Message 仍显示；`MessageDismissAll` 后立即 `Animating()==true`，退场中间帧与起点不同，再 200ms 后文案从文本树移除、居中提示区域与入场前逐像素一致。
  - `TestUIUXNotifyMotion`：Notify 同样验证入场的上落中间帧、标题与描述到终态、退场中帧、200ms 后 ghost 卸载且区域无残留。残留断言只看居中提示区域（点击按钮自身的 hover/focus 像素不计）。
- 既有 `TestUIUXMessageWrapsAndDefaultsToThreeSeconds`（默认3s、长文换行）、`TestMessageNotifyReturnKey`、`TestNotifyRendersDescriptionAndAction` 等 Message/Notify 回归全部 PASS；`go test ./ant -count=1` PASS；静态 1556 张基线预期无变化。全量 `go test ./...`、`gofmt`/`go vet`/`internal/check`/`golangci-lint`/API 检查收尾通过（见提交说明）。

### 23.3 仍保留 / 边界

- 本轮关闭“Message/Notify Toast 无独立入场曲线”这一项；仍有 Notification 自定义 stack 配置与 600ms 容器高度、Progress success 分段/自定义色板/完整 size 档、ReduceMotion 对 colors/opacity/radius/shadows 的 MyGo 引擎边界、MyGo ghost 退场内容子树边界，以及逐控件“交互 / 精致感”审查；整体 goal 保持 active。

## 24. Round 15：ProgressStrokeColor / ProgressRailColor 自定义色（2026-12-25，goal round 15）

### 24.1 对照与实现

- antd 6.7.2 `es/progress/Line.js` 的 `strokeColor` 把颜色写到 track 的内联 `background`（覆盖 CSS 的 default/success/exception 状态色），`railColor` 是未完成 rail 的 `backgroundColor`；`Circle.js` 从 `getStrokeColor` 取弧线 stroke 并支持 railColor；Steps 的每段用相同 strokeColor（数组）与 `mergedRailColor=railColor ?? trailColor`。`progress.js:48-54,99-116` 的 `strokeColorIsBright` 仅在调用方显式给非数组颜色时计算，line+inner 会加 `indicator-bright`，CSS 把内嵌文字从 white 改成 `rgba(0,0,0,.45)`，确保浅色轨道可读。`strokeLinecap`、渐变/数组/Done 分段等不在本轮范围。
- `ant/feedback.go` 新增兼容导出：
  - `func ProgressStrokeColor(color style.Color) ProgressOption`：自定义实色填充；覆盖状态色，作用于连续线形填充、`ProgressSteps` 点亮段与 `ProgressCircle` 进度弧；状态徽标/外置文字仍各按语义色；`ProgressValue` 的 300ms 颜色动画与 `ProgressActive` 的高光继续复用。传零值恢复主题色。
  - `func ProgressRailColor(color style.Color) ProgressOption`：未完成轨道（线形 rail、Steps 未点亮段、Circle 底轨）的自定义实色；传零值恢复主题默认。
  - 线形 inner 显式浅色 `strokeColor` 时按 antd `indicator-bright` 改用 `black.Alpha(0.45)` 文字；实现用 YIQ 加权 `(299R+587G+114B)/1000 ≥128` 的亮色判断（@ant-design/fast-color 的亮度思想，边界为近似）；深色/默认主色仍用白字。`ProgressStrokeColor` 不做渐变/数组色与 `success.strokeColor`，godoc 写明。
- `samples/feedback/demo.go::ProgressDemo` 的 start+inner 示例现在显式用 `ProgressStrokeColor(#B7EB8F)` + `ProgressRailColor(#E6F4FF)` 展示浅底深字；其余示例保持默认色。`feedback-04-*` 四张基线预期更新，1556 张总数不变。`api/ant.txt` 已重生。

### 24.2 回归与证据

- 新增 `ant/uiux_progress_motion_test.go::TestUIUXProgressCustomColors`：40% 连续线形自定义 fill `#7c3aed` 纯色区间 (25..181)、rail `#e9d5ff` (181..418)，填充占整条 fill+rail 轨道 39.6%（≈40%），全图无主题 Accent 残留；`value=100` 自动 success 仍画自定义填充（覆盖成功绿）；Steps(5)60% 的点亮段=fill、未点亮段=rail；Circle(40) 弧=fill、底轨=rail 且两类像素都存在；浅色 `#B7EB8F` inner(60%) 的百分比字形像素含 75 个深色回退像素（白字在浅底上不可读的问题已避免），深色 `#001342` inner 仍采样到白字像素。截图四主题均确认内嵌文字清晰。
- `go test ./ant -count=1`、`feedback-04-*` 更新后 1556 张静态截图、Gallery、文档站、API 覆盖与全量 `go test ./...` PASS（收尾记录见提交说明）；`gofmt`/`go vet`/`internal/check`/`golangci-lint`/API 检查通过。

### 24.3 仍保留 / 边界

- 未移植 Progress 渐变 `strokeColor`、数组分段色、`success.strokeColor`、success 分段、`format` 第二参和完整 `size` 档；自定义色亮度边界按加权阈值近似，不提供 antd 的 `style`/语义 DOM 覆盖。Notification 自定义 stack 配置/600ms 容器高度、ReduceMotion 引擎边界、MyGo ghost 退场子树及逐控件“交互 / 精致感”审查仍在；整体 goal 保持 active。

## 25. Round 16：ProgressSuccess 成功段（2026-12-25，goal round 16）

### 25.1 对照与实现

- antd 6.7.2 `es/progress/Line.js:121-155` 的 `successTrackStyle` 为 `width:${validProgress(successPercent)}%`，但该 `div.ant-progress-track-success` 嵌在已完成 `track`（宽 `${percent}%`）内部且共享绝对定位样式，因此实际宽度是完成填充的 `successPercent%`（整条轨道 `percent%×successPercent%`）；`progress.js` 的 `getSuccessPercent` 缺省 `undefined`。用本机 Edge 无头渲染按 antd CSS 复现 `percent60/success30`（rail360）：绿色63px≈17.5%整轨、蓝色到216px（60%），确认这是 antd 6.7.2 的真实行为而不是误读。`Steps` 不消费 `success`；`Circle` 的 success 走 rc-progress 双段弧，本轮未做。
- `ant/feedback.go` 新增兼容导出：
  - `func ProgressSuccess(percent float64) ProgressOption`：只作用于连续线形；success percent 钳制0–100；在已完成填充内画成功色段，宽度=当前填充宽×percent/100，因此 `Progress(60, ProgressSuccess(30))` 的绿色段约占整轨18%、占当前填充30%；随 `ProgressValue` 的 300ms 宽度动画每帧按 `DrawOver` 的当前 `r.W` 重新计算，成功段同步伸缩。`0` 不显示；`Steps` 不影响（antd 一样不使用 success）；Circle 暂不支持（godoc 写明）。
  - `func ProgressSuccessColor(color style.Color) ProgressOption`：成功段实色的 antd `success.strokeColor`，默认主题 Success，零值恢复默认；不影响整体 status 或自定义 strokeColor 的完成色。
  - 成功段用与线形 h 相同的圆角半径（`h/2`），在 inner 文字之后绘制（与 antd 的 success track 在 DOM 中位于 children 之后一致）；若同时 active，`progressActiveStripe` 再覆盖其上。`api/ant.txt` 已重生。
- `samples/feedback/demo.go::ProgressDemo` 追加 `ant.Progress(60, ant.ProgressSuccess(30), ant.ProgressSuccessColor(#389e0d))` 成功段示例（显式覆盖默认成功绿并满足导出 API 示例覆盖守卫）；`feedback-04-*` 四张基线预计更新，总数仍1556。

### 25.2 回归与证据

- 新增 `ant/uiux_progress_motion_test.go::TestUIUXProgressSuccessSegment`：静态 `Progress(60, ProgressSuccess(30))` 绿色边界 (25..94)、蓝色到260，完整填充236px、绿色纯色69px占当前填充29.2%（整轨≈18%），绿色在填充左端；ProgressValue 60→80 动态时绿色宽 69→77（80ms 中间帧）→93，占当前填充始终≈30%；`ProgressSuccessColor(#fa541c)` 覆盖默认成功绿；`ProgressSteps(5)` 加 ProgressSuccess 不出现成功色段。
- `go test ./ant -count=1`；`feedback-04-*` 更新后1556张静态截图、Gallery/文档站/API覆盖及全量 `go test ./...` PASS；`gofmt`/`go vet`/`internal/check`/`golangci-lint`/API检查通过（收尾记录见提交说明）。

### 25.3 仍保留 / 边界

- 未移植 antd Circle 的 success 双段弧、Progress 渐变/数组色（success.strokeColor 的实色已支持）、`format` 第二参 `successPercent`、完整 `size` 档；成功段沿用 antd 当前嵌套比例（不是绝对百分比），不得在文档里误写为整轨 percent%。Notification 自定义 stack 配置/600ms 容器高度、ReduceMotion 引擎边界、MyGo ghost 退场子树及逐控件“交互 / 精致感”审查仍在；整体 goal 保持 active。

## 26. Round 17：Circle 的 ProgressSuccess 双段弧（2026-12-25，goal round 17）

### 26.1 对照与实现

- antd 6.7.2 `es/progress/Circle.js` 调 `getPercentage({percent,success})`（`utils.js:34-42`）得到 `[realSuccessPercent, validProgress(percent-successPercent)]`，再由 `@rc-component/progress@1.1.0 es/Circle/index.js`（[Circle/index.js](https://unpkg.com/@rc-component/progress@1.1.0/es/Circle/index.js)、[util.js](https://unpkg.com/@rc-component/progress@1.1.0/es/Circle/util.js)）按 `stackPtg` 从12点起画两段**绝对弧**：成功段 `0→success%`，剩余段 `success%→percent%`；`percentList.map(...).reverse()` 后剩余段先画、成功段后画（圆帽交界处成功色在上）。`getStrokeColor` 返回成功色（主题绿，可由 `success.strokeColor` 覆盖）与剩余色（`strokeColor` 或状态色）。与 Line 的“嵌套在当前填充内”不同，Circle 的 success 独立于整体 percent；`success>percent` 时剩余长度为0但仍画成功弧。
- `ant/feedback.go::ProgressCircle` 的 Draw 回调抽出 `drawArc(start,span,color)`：`cfg.successOn` 时计算 `successFrac=clamp(success)/100`、`remain=max(frac-successFrac,0)`，**先** `drawArc(successFrac,remain,arcColor)`、**后** `drawArc(0,successFrac,successColor)`；成功色取主题 Success 或 `ProgressSuccessColor` 的实色。`frac` 仍取 `ProgressValue` 的 pctAnim 值（整圆目标）及状态 `colorAnim`：动态60→80时成功弧固定0→30%，剩余弧从30%平滑延长到80%。自定义 strokeColor/railColor、状态色外环逻辑、中心文字与 percentPosition.inner 行为不变。`ProgressSuccess` godoc 改为同时描述线形嵌套与 Circle 绝对分段；`ProgressSuccessColor` 同步用于两者。
- `samples/feedback/demo.go::ProgressDemo` 在第一只动态 Circle 旁新增 `ant.ProgressCircle(0, ProgressValue(value), ProgressSuccess(30))`，显示68%时固定的0→30%绿色弧和30→68%蓝色剩余弧；`feedback-04-*` 四张基线预计更新，1556 张总数不变。无需新增公开 API（复用 Round16 的 `ProgressSuccess/ProgressSuccessColor`）。

### 26.2 回归与证据

- 新增 `ant/uiux_progress_motion_test.go::TestUIUXProgressCircleSuccess`：Circle 中心(84,84)、半径57 处顺时针采样：20°（success区）为主题 Success、120°/180°（剩余区）为主色、270°为底轨无色；`ProgressValue` 60→80 时主色弧像素 554→824→924（80ms中间帧后到终态），成功弧像素 577→577→577 固定，证明成功段不随整体伸长；`ProgressSuccessColor(#fa541c)` 在 Circle 上生效；`ProgressCircle(20, ProgressSuccess(30))` 仅绘0→30%成功弧、主色剩余弧像素为0（与 rc-progress 的 `[30,0]` 一致）。四主题截图确认双段弧清晰无断裂。
- 既有 `TestUIUXProgressSuccessSegment`（线形仍为嵌套比例）、Progress 对齐/高度/Format/颜色/Active/Steps 等回归全部 PASS；`go test ./ant -count=1`、`feedback-04-*` 更新后1556张静态截图、Gallery/文档站/API覆盖及全量 `go test ./...` PASS；`gofmt`/`go vet`/`internal/check`/`golangci-lint`/API检查通过（收尾记录见提交说明）。

### 26.3 仍保留 / 边界

- Circle 的 success 双段弧已补齐，`ProgressSuccessColor` 实色同时支持 Line/Circle；仍未移植 progress 渐变/数组色、`format(percent, successPercent)` 第二参、完整 `size` 档与 Circle steps；Notification 自定义 stack 配置/600ms 容器高度、ReduceMotion 引擎边界、MyGo ghost 退场子树及逐控件“交互 / 精致感”审查仍在；整体 goal 保持 active。

## 27. Round 18：NotificationShowProgress 底部倒计时条（2026-12-25，goal round 18）

### 27.1 对照与实现

- antd 6.7.2 `notification/interface.d.ts` 的每通知 `showProgress?: boolean`（默认关）由 `notification/index.js`/`useNotification.js` 透传 rc-notification。`@rc-component/notification@2.1.1 es/Notification.js:171-175` 只在 `showProgress && typeof duration==='number' && duration>0` 时渲染底部 `<progress max=100 value=validPercent>`；`validPercent=100-min(max(percent*100,0),100)`，`useNoticeTimer.js` 用 rAF 把 elapsed/duration 每秒推进并在 pause 时停止 walking、resume 继续。`notification/style/notification.js:203-229` 给进度条绝对定位 `bottom:0`、左右各让出 `borderRadiusLG(8px)`、高 `notificationProgressHeight(2px)`、圆角8；底轨 `rgba(0,0,0,.04)`，进度值用 `progressBg=linear-gradient(90deg, colorPrimaryBorderHover, colorPrimary)`（`index.js:13,35`），剩余条从满宽向右收缩，到期随卡片退场。
- `ant/feedback_more.go` 新增兼容导出 **`func NotificationShowProgress() NotificationOption`**（默认关的无参开关；未传时不画）。`notificationConfig.showProgress` 只在 `timer!=nil`（即 `NotificationDuration` 正数；默认4.5s）时把 `notificationCountdown(t,timer)` 加到卡片最后一子项：绝对底边、`Left/Right` 让出 `ControlRadius(Large)`、高 `t.Space(0.5)`=2px、圆角；Draw 画底轨 `internal.FillQuaternary` 和以 `HoverColor(t,t.Accent)→t.Accent` 的90° `ui.LinearGradient` 填充，宽度=`r.W × timer.fraction()`。`notifTimer.fraction()` 在运行中用 `remaining-(now-started)`，暂停后直接用已冻结的 `remaining`，避免重复扣时。常驻 `NotificationDuration(0)` 与负数没有 ticker，所以传 ShowProgress 也不画（与 rc 条件一致）。
- 倒计时 Draw 在 `timer.running` 时 `p.AnimationFrame()` 逐帧重绘；首次/到期由正常帧驱动。**测试发现的真实缺陷**：悬停暂停后移出，`timer.resume()` 虽已重启 schedule，但卡片没有触发重绘，条会停在暂停宽度直到关闭。修复：`notifTimer.wake func()`，`notificationCountdown` 登记为 `bar.Repaint`，`notifTimer.start()` 成功后调用 wake 请求一帧，后续 Draw 再自行续帧。`NotificationPauseOnHover(false)` 时悬停不调用 pause，条继续收缩。ReduceMotion 下仍按真实剩余时间重绘（它是计时指示，不做运动插值）。
- `samples/feedback/demo.go::GuideDemo` 的 5s 通知显式加 `NotificationShowProgress()`，示例说明注明底部倒计时条；该示例的通知初始可见，因此 `feedback-17-*` 四张静态基线随底部倒计时条全部预期更新（总数仍 1556）。`api/ant.txt` 已重生。

### 27.2 回归与证据

- 新增 `ant/uiux_notification_progress_test.go::TestUIUXNotificationShowProgressCountdown`：1.2s 通知 + ShowProgress，入场后 +400ms 条包围盒 (500,84)-(731,86)、像素462（x500=卡片左492+8，底边 y86=卡片24+61）；+700ms 宽缩到129；运行中 `FrameRequested()==true`；悬停标题后宽129 暂停400ms 仍129 且不再请求帧；移出后（修复 wake）FrameRequested=true，300ms 后宽缩到17；到期通知退场后整图蓝色条像素归零。
- 新增 `TestUIUXNotificationShowProgressDefaultsAndPauseOff`：未传选项的1.2s通知无条；Duration(0)+ShowProgress 无条；900ms通知 + `NotificationPauseOnHover(false)` 悬停时宽226→77继续收缩且仍到期把 open 写回 false。`GuideDemo` 通知初始可见，`feedback-17-light-standard.png` 等四主题静态基线已随底部倒计时条预期更新（总数仍 1556）；视觉抽帧 `.audit/r21-showprogress.png` 确认为卡片底部细圆角渐变条。
- `go test ./ant -count=1`、文档/API覆盖与全量 `go test ./...` PASS（收尾记录见提交说明）；`gofmt`/`go vet`/`internal/check`/`golangci-lint`/API检查通过。

### 27.3 仍保留 / 边界

- showProgress 已补齐；Notification 的 stack=false/自定义 threshold/offset 配置面、列表容器 600ms delay200 高度过渡、鼠标悬停中 `pauseOnHover=false` 的条连续性已由测试覆盖；`showProgress` 的 `styles/classNames` 覆盖不提供。Progress 渐变/数组色、`format` 第二参、完整 `size` 档/Circle steps、ReduceMotion 引擎边界、MyGo ghost 退场子树及逐控件“交互 / 精致感”审查仍在；整体 goal 保持 active。

## 28. Round 19：Notification 列表 stack 配置（2026-12-25，goal round 19）

### 28.1 对照与实现

- antd 6.7.2 `es/notification/interface.d.ts` 的 `NotificationConfig.stack?: boolean | { threshold?: number }` 是**列表级**配置；`useNotification.js:22-24,80-101` 用内部默认 `{offset:8}` 与它合并，`useStackConfig` 在传 `false` 时返回 false，传 `true` 时保留 offset8，传 `{threshold:n}` 时在默认 offset8 上覆盖 threshold。`@rc-component/notification@2.1.1 es/hooks/useStack.js` 的 threshold 缺省3；`NotificationList/index.js` 的 `expanded = stackEnabled && (listHovering || keys.length <= threshold)`；`useListPosition` 仅在 `stackEnabled && !expanded` 时使用叠加定位（新卡的 y 递推 = 前一张底 + offset8 − 自身高），展开或 stack=false 时一律线性 gap 排列。**更正旧记录**：antd 6.7.2 的公开 config 没有 offset 字段，offset 固定由内部默认8传入（本库仍取 `t.Space(2)`=8），本轮不虚构公开 offset  API。
- antd `notification/style/index.js:7,85-86,117-130` 的 `DEFAULT_COLLAPSED_STACK_VISIBLE_COUNT=3`：折叠时 `clip-path` 旧卡自上半裁切、`--notification-scale=1-min(index,2)*.06`，且 `:not(.stack-in-threshold)` 与 `:nth-last-child(n+4)` 都会把卡设为 opacity0/pointer-events:none。因此 **threshold 只决定展开边界与低于3时的可见数**：threshold=5 在6条折叠时仍最多露出最新3条，index=3/4 都隐藏；threshold=1 则 index≥1 都隐藏。`stack:false` 完全不施加上述裁切/缩放/隐藏/指针限制。
- `ant/feedback_more.go` 新增两个兼容导出（均返回 `NotificationOption`）：
  - **`func NotificationStack(b bool) NotificationOption`**：antd stack 开关（默认开启，默认-on 选项用 bool 形式）；`false` 时所有通知始终最新在顶、线性全宽，悬停不改变布局，旧卡可点击。
  - **`func NotificationStackThreshold(n int) NotificationOption`**：antd stack.threshold（默认3；负数归一为0），仅在 stack 启用时生效。折叠条件改为 `len(active)>threshold && !hovering`；隐藏条件改为 `index>=threshold || index>=3`；`pointerEnabled` 使用 `min(threshold,3)`（threshold≤0 时折叠态全部不接指针，与 rc 的 `stackInThreshold` 一致）。
  - 这两个选项作用于**当前 Context 的整个通知列表**（registry 新增 `stack`/`threshold` 字段）。未显式传选项的卡不会重置列表值；多张卡传不同值时后构建的一张覆盖先前值；由 false 恢复默认需再显式传 `NotificationStack(true)`，由自定义阈值恢复需再传 `NotificationStackThreshold(3)`。`registry.configure` 检测到变化后经既有 Post→`rev` 流程重算所有卡，因此信号驱动的 `ui.Dynamic` 可原地切换，不必重新挂载通知。
- `samples/feedback/demo.go::NotificationTypeDemo` 在既有类型按钮下加入「显示4条通知 / 关闭全部 / 关闭堆叠 / 恢复阈值2」真实操作；四条常驻通知位于各自的 `ui.Dynamic`，读取 `stacked` 信号后选择 `NotificationStack(true/false)` 并始终展示 `NotificationStackThreshold(2)`。通知初始关闭，因此静态截图不显示折叠态，但多出的按钮改变初始布局。

### 28.2 回归与证据

- 新增 `ant/uiux_notification_stack_config_test.go` 四组顶层回归：
  - `TestUIUXNotificationStackDisabled`：900×900 下 5 条通知全部宽302px，标题 y=44/191.6/339.2/486.8/634.4（最新在顶、间距147.6），稳态无帧；悬停最新卡前后逐字节相同；最旧卡「查看日志1」动作真实可点并关闭（clicks=[1 0 0 0 0]）；关闭最新卡后下一张上移到 y44 顶部。
  - `TestUIUXNotificationStackThresholdLower`：threshold=1、4条时折叠：标题宽302/283.88(.94)/265.76(.88)/265.76(.88)；悬停最新卡100ms为过渡中间帧，500ms全部变302并线性排到 y44/147.6/251.2/354.8；移出恢复折叠且逐字节一致；关闭三条隐藏旧卡后文本树移除且折叠画面逐字节不变。
  - `TestUIUXNotificationStackThresholdRaised`：threshold=4 时4条自动全宽（y44/147.6/251.2/354.8，非折叠）；6条时折叠缩到 .94/.88，关闭最旧两条（隐藏卡）后剩4条自动恢复全宽线性；同样6条 threshold=4 的折叠截图与默认 threshold=3 逐字节相同，证明「折叠最多3条」上限。
  - `TestUIUXNotificationStackConfigDynamicToggle`：`ui.Dynamic` 中由信号切换 stack=true(threshold2)→false→true；关掉后四条全宽302、y44..354.8；切回后恢复 index1=.94、index2=.88 的折叠比例，两端稳态均不再请求帧。
- 既有默认 stack/悬停展开/声明周期/Notification 计时回归 `go test ./ant -run 'Notification|Stack'` PASS。`NotificationTypeDemo` 的 `feedback-18-*` 四张静态基线随新增按钮与说明更新（960×360，总数仍1556）。`api/ant.txt` 已重生；示例真实调用两个新导出并满足覆盖守卫。
- 全量门禁 `go test ./... -count=1`、`gofmt`/`go vet`/`internal/check`/`golangci-lint`/API 检查以提交前日志为准（通过后提交与推送）。

### 28.3 仍保留 / 边界

- Notification 列表内容容器 `height 600ms delay 200ms` 的容器层过渡仍未复刻（当前每张卡独立 300ms 位移动画）；`styles/classNames` 语义覆盖不提供。Progress 渐变/数组色、`format` 第二参、完整 `size` 档/Circle steps、ReduceMotion 引擎边界、MyGo ghost 退场内容子树及逐控件“交互 / 精致感”审查仍在；整体 goal 保持 active。

## 29. Round 20：Table 排序指示实心 Caret 与列右缘对齐（2026-12-25，goal round 20）

### 29.1 对照与实现

- antd 6.7.2 `es/table/hooks/useSorter.js` 导入 `CaretUpOutlined`/`CaretDownOutlined`，`sortOrder === ascend/descend` 给对应箭头加 `active`。`es/table/style/sorter.js`：`.column-sorters` 为 `display:flex; flex:auto; align-items:center; justify-content:space-between`，`.column-title` 为 `position:relative; z-index:1; flex:1; minWidth:0`；sorter `marginInlineStart:marginXXS(4px)`、整体 `color:headerIconColor`、`transition:color motionDurationSlow(300ms)`，箭头字号 `fontSizeIcon`、激活 `colorPrimary`，`up + down { marginTop:-0.3em }`；悬停整格时 `.column-sorters:hover .column-sorter { color:headerIconHoverColor }`，激活子节点因自身 colorPrimary 不被继承色覆盖。`theme/util/alias.js:72` 的 `fontSizeIcon=fontSizeSM(12px)`；`table/style/index.js:193,230-231` 的 `headerIconColor=colorIcon(colorTextTertiary)×opacityLoading(.65)`、`headerIconHoverColor=colorIconHover(colorText)×.65`。此前本库用线形 `Up`/`Down`、约 11px、紧贴标题、恒为 `TextMuted(.65)` 且无悬停着色/过渡，未对齐 P2-07 所述的实心 caret。
- `ant/icons_gen.go` 增加两个 outlined SVG 常量 `CaretDown`、`CaretUp`：路径来自 [@ant-design/icons-svg@4.4.2 CaretUpOutlined](https://unpkg.com/@ant-design/icons-svg@4.4.2/es/asn/CaretUpOutlined.js) 与 [CaretDownOutlined](https://unpkg.com/@ant-design/icons-svg@4.4.2/es/asn/CaretDownOutlined.js)，并与 antd 6.7.2 实际依赖的 [@ant-design/icons@6.3.4 CaretUpOutlined](https://unpkg.com/@ant-design/icons@6.3.4/es/icons/CaretUpOutlined.js) / [CaretDownOutlined](https://unpkg.com/@ant-design/icons@6.3.4/es/icons/CaretDownOutlined.js) 核对路径一致；在 `.audit` 临时目录经 `go run ./tools/genicons` 生成常量文本后以补丁加入生成文件。`api/ant.txt` 因新增两个导出常量而重生（纯新增，无破坏性变更）。
- `ant/table.go` 可排序表头：标题包进 `Grow(1)` 的 Row，并按 `cellJustify(col.Align)` 对齐文字（对应 antd `.column-title` flex1 与 th 的 `text-align` 继承）；可排序 `cell` 标记 `Group()`，箭头用 `style.TextColor` + `style.GroupHover(TextColor)` + `ui.Animate(&ui.Transition{Animation: internal.MotionSlow(), Colors:true})` 对齐整格悬停颜色与 300ms 过渡。图标为 `CaretUp`/`CaretDown`，尺寸 `internal.Rem(t,0.86)`≈12px，`CaretDown` 的 `MarginTop(-size*0.3)`≈-3.6px（-0.3em）；idle=`internal.TextTertiary(t).Alpha(.65)`，hover=`style.Palette.Text.Alpha(.65)`；激活方向与 hover 都用 `style.Palette.Accent`（激活时悬停仍主色，另一端悬停灰）。非排序表头和单元格保持原路径。

### 29.2 回归与证据

- 新增 `ant/uiux_table_sorter_test.go::TestUIUXTableSorterCaret`：760×260 标准亮色表格中，首个排序箭头像素中心 x=239.5，对应表头列右缘−padding16−6=239.67；idle 最深灰 #b0b0b0（56 个灰像素，0 蓝像素），行轮廓上三角宽 2→4→6→8→8、下三角宽 8→8→6→4→2（实心方向正确，末行49到下首行52仅隔2空行，体现 -0.3em 叠放）；悬停表头100ms 箭头灰为 #7f7f7f 中间态，400ms 到 #676767 且动画结束，移出400ms 回到 #b0 且整图像素与初始逐字节一致。点击表头升序：上箭头 `bluePixels=28, gray=0`、下箭头保持悬停灰103；第二次降序上下互换；第三次取消排序无蓝像素，移出后整图恢复初始。
- 新增 `TestUIUXTableSortableHeaderAlign`：三个180px可排序列表头在左/中/右 align 下标题暗像素范围分别 x=42..81（距单元格左17px）、274..299（中心286.5，与扣除 sorter/gap 后的标题弹性区中心287对齐）、492..531（距标题区右缘约2px内），证明 flex:1 标题区保留列对齐且 sorter 在列右缘。
- `go test ./ant -count=1` PASS。既有 `table-01/02/03/05` 与 `extra-17` 五个可排序表示例 × 四主题共20张静态基线随新 caret/颜色/右对齐更新（总数仍1556，其他1536张不变）；已抽查 `table-01-light-standard`、`table-02-light-standard`、`extra-17-dark-standard`，标题对齐/选择列/行底色未回退。本轮无需新增示例，既有可排序示例直接展示。
- 收尾 `gofmt`/`go vet`/`internal/check`/`golangci-lint`/API 检查/全量 `go test ./... -count=1` 全部通过（含20张更新基线在内的1556张静态截图、Gallery、文档站与 API 覆盖）。

### 29.3 仍保留 / 边界

- P2-07 的实心 caret 已关闭。Table 的 `TableExpandable + TablePageSize` 组合仍不支持（godoc 已注明）；Notification 列表容器 600ms delay200 高度过渡、Progress 渐变/数组色、`format` 第二参、完整 `size` 档/Circle steps、ReduceMotion 引擎边界、MyGo ghost 退场内容子树及逐控件“交互 / 精致感”审查仍在；整体 goal 保持 active。

## 30. Round 21：TableExpandable 与 TablePageSize 组合（2026-12-25，goal round 21）

### 30.1 对照与实现

- antd 6.7.2 `es/table/InternalTable.js:288,304,310-329`：`mergedData = getFilterData(sortedData,…)`（树形数据只在这里按**顶层行**排序/过滤），`usePagination(mergedData.length,…)` 按顶层行数算 total/pageCount，`pageData = mergedData.slice((current-1)*pageSize,current*pageSize)` 只切顶层行；rc-table 再渲染 pageData 每一项，并按展开键递归收纳其 `children`。因此展开后的所有后代与该顶层行同页，收起只隐藏后代、不改变页数；分页条也只在顶层行数大于 pageSize 时出现。旧实现先把全部可见行扁平、再按 `cfg.pageSize` 切片，页数与页内容都不符合树形语义，所以此前明确标注组合不支持。
- `ant/table.go`：构造树形关系时并发计算 `expandRoot[i]`（沿 `expandParent` 找到所属顶层根）与 `rootCount`；`pageCount` 对 `TableExpandable` 使用 `rootCount` 计算，非树形保持 `len(rows)`。行区 `ui.Dynamic` 中：树形且分页时，先按已排序的 `order` 收集顶层根并取当前页 `roots[start:end]` 设为 `selectedRoot`，再按排序序输出 `rowVisible(idx) && selectedRoot[expandRoot[idx]]` 的原始行；非树形仍按原逻辑切 `view`。分页条显示条件同样按 `rootCount > pageSize`，否则仅在 `len(rows)>pageSize` 时显示。
- 页面页码仍用既有 `effPage()` 钳在 `[1,pageCount]` 且只读，不写回调用方 `TableCurrent`；展开/收起只影响 `rowVisible`，所以与页数解耦。排序与树形分组同时使用时，后代始终跟随所属顶层根整体进入该根所在的页；`TableVirtualHeightDIP` 也消费同一个已分组 `view`。`TablePageSize` / `TableExpandable` godoc 已更新为支持组合及其顶层行语义（无新公开 API，`api` 基线无需变更）。
- `samples/extrademo/demo.go::TableTreeDemo` 扩为 9 行、4 个顶层行（src/docs/assets/tests，各带子行），调用 `TableExpandable(...)+TablePageSize(2)` 并更新 Description；初始第1页显示 src/docs 与页码 1、2，演示后代的页归属。`extra-38-*` 四张静态基线已重拍，1556 张总数不变。

### 30.2 回归与证据

- 新增 `ant/uiux_data_test.go::TestTableExpandableWithPagination`：8 行只有 3 个顶层根（src=0、docs=4、assets=6），展开集 `{0,1,4,6}` 预置，`TablePageSize(2)`+`TableCurrent(page)`。第1页显示 src/main.go/util.go/ant.go（含孙级 util.go）与 docs/README.md，不显示 assets/logo.svg；分页只有页码1、2（无3）。`page.Set(2)` 后只显示 assets/logo.svg，src/docs 全隐藏。回到第1页 `expanded.Toggle(0)` 收起 src 后仅 src/docs/README.md，main.go/util.go/ant.go 隐藏且仍有第2页。`page.Set(99)` 钳到末页显示 assets/logo.svg，`page.Peek()` 仍为99未被控件写回。
- `go test ./ant -run 'Table|Pagination' -count=1` PASS（含既有 `TestTableExpandable`、各表尺寸/对齐/排序与分页回归）。全量门禁 `go test ./... -count=1`、`gofmt`/`go vet`/`internal/check`/`golangci-lint`/API 检查见收尾记录；保持 1556 张逐示例基线与既有文档统计。

### 30.3 仍保留 / 边界

- `TableExpandable + TablePageSize` 已支持。Table 的排序递归层级仍沿用现有扁平行排序模型（非树形行序），本轮不扩展排序语义；Notification 列表容器 600ms delay200 高度过渡、Progress 渐变/数组色、`format` 第二参、完整 `size` 档/Circle steps、ReduceMotion 引擎边界、MyGo ghost 退场内容子树及逐控件“交互 / 精致感”审查仍在；整体 goal 保持 active。

## 31. Round 22：QRCode errorLevel 与中心 icon（2026-12-25，goal round 22）

### 31.1 对照与实现

- antd 6.7.2 `es/qr-code/interface.d.ts` 暴露 `errorLevel?: 'L'|'M'|'Q'|'H'`、`icon?: string`、`iconSize?: number|{width,height}`；`es/qr-code/index.js` 默认 `errorLevel='M'`、`iconSize` 缺省时宽高各40，并把 `imageSettings={src:icon,x:undefined,y:undefined,height/width:iconSize??40,excavate:true}` 交给 `@rc-component/qrcode@~2.0.0`；`type` 仅决定 DOM 用 canvas 还是 SVG。`errorLevel==='L'` 配 icon 时 antd 自己会发开发告警（容错最低）。[rc-qrcode utils.js](https://unpkg.com/@rc-component/qrcode@2.0.0/es/utils.js) 的 `getImageSettings`：`numCells=模块数`、`scale=numCells/size`、`w=h=(iconSize)*scale`、`x=y=numCells/2-w/2`，`excavate` 时取 `floorX/floorY/ceilW/ceilH` 的整数模块矩形；[QRCodeCanvas.js](https://unpkg.com/@rc-component/qrcode@2.0.0/es/QRCodeCanvas.js) 在图标加载后把该矩形内 cells 置 false（`excavateModules`），再按 x/y/w/h 叠画图标。antd 的 margin 默认0（`includeMargin` 未传），所以模块网格从 0 铺满 size。
- `ant/qrcode.go` 新增兼容导出：
  - `type QRCodeErrorLevelKind int` 与四个常量：`QRCodeErrorMedium`（零值默认，15%）、`QRCodeErrorLow`（L，7%）、`QRCodeErrorQuartile`（Q，25%）、`QRCodeErrorHigh`（H，30%）；内部映射到 `qrcode.Medium/Low/High/Highest`（该内部编码器用 High 表示 Q、Highest 表示 H）。**`func QRCodeErrorLevel(level QRCodeErrorLevelKind) QRCodeOption`** 设置级别，未知枚举回落 M。级别纳入位图缓存键，避免同一内容的 L/M/Q/H 错复用旧码图。
  - **`func QRCodeIcon(img *ui.Bitmap) QRCodeOption`**（antd icon；MyGo 不做 URL 图片加载，直接收已解码位图；nil 清除）与 **`func QRCodeIconSizeDIP(dip float32) QRCodeOption`**（默认40 DIP；<=0 恢复默认；仅正方形，antd 的对象宽高暂未分设）。`qrIconLayers` 按上面的 rc 公式把模块坐标换算为 DIP：先叠一层按 `floor/ceil` 矩形、颜色取实际不透明底色的遮罩清掉旧码点（背景带透明度时按与白色面板合成后的颜色完全盖掉原模块），再按精确 x/y/w/h 叠 `ui.Image(icon)`；未传 icon 或 iconSize 时路径不变。
- 同时修复探针发现的 QR 既有超采样缺陷：内部 `QRCode.Bitmap()` 默认带 4 模块 quiet zone（`len=矩阵+8`），原 `qrEncode` 先 `len(Bitmap())` 再 `DisableBorder=true`，使 k 按带边框的模块数算（例：Q 级57而非实际49，k=6 而非7）。现在先关闭 border 再计数，矩阵真正铺满160px（原暗码 bbox 11..148，现 0..159）；同例顶行左 finder 黑 run 从20px 变为与 `round(7×160/49)=23` 一致的23px。`qrBitmap` 返回 `(bmp, modules)` 并把实际模块数供 icon 几何使用；缓存条目改为 `{bmp,modules}`。
- `samples/extrademo/demo.go::QRCodeOptionsDemo` 追加「纠错 H」与「图标 24 · 纠错 Q」两张卡（后者 `QRCodeIconSizeDIP(24)`+纯色16×16 `ui.Bitmap` 图标），Description 同步；`QRCodeLongDemo`/走马灯二维码因超采样修正也随之更清晰。`api/ant.txt` 已重生（3个 option + 类型/4常量，均纯新增）。

### 31.2 回归与证据

- 新增 `ant/uiux_qrcode_options_test.go::TestUIUXQRCodeErrorLevel`：同一长 URL、160px borderless 时内部实际矩阵 L/M/Q/H=37/41/49/53 模块；顶行 finder run 分别30/27/23/21px，均与 `round(7×160/模块数)` 一致；连续四级位图两两不同（验证缓存键含级别）；默认、显式 Medium、未知枚举99与首次 Medium 四张逐字节一致。
- `TestUIUXQRCodeIcon`：16×16橙色图标默认40px渲染为橙色 bbox `(60,60)-(100,100)`、1600像素、中心(80,80)；同内容 Medium 实际25模块、mod=6.40px，icon 6.25模块、x=y9.375，excavation=floor9..ceil7×7模块（像素约57.6..102.4）。逐像素扫描该矩形内图标外的窄白环：无图标原图中被码点占据的暗像素在带 icon 图中全部变回底色白；未挖空 finder 中心仍暗。`QRCodeIconSizeDIP(64)` 橙色块为 `(48,48)-(112,112)` 仍居中；`QRCodeIcon(nil)` 与只传 iconSize 与原图逐字节一致。
- `go test ./ant -run 'QRCode|Extra' -count=1` PASS；`go test ./ant -count=1` 见收尾记录。`extra-08`（走马灯与二维码）、`extra-18`（长文本二维码）、`extra-43`（二维码状态与配色）三个示例×四主题共12张静态基线预期更新，总数仍1556；已目检 light extra08/extra43、dark extra18/extra43 的码点清晰度与图标居中。
- 收尾 `gofmt`/`go vet`/`internal/check`/`golangci-lint`/API 检查/全量 `go test ./... -count=1` 见提交前日志。

### 31.3 仍保留 / 边界

- QRCode `icon`/`errorLevel` 已补齐并关闭相应 P2 项；`type`（canvas/svg DOM 选择）因 MyGo 单一离屏位图渲染不提供一个无行为差异的伪选项；`iconSize` 暂不支持 antd 宽高对象（非正方形），icon 参数由 URL 改为 `*ui.Bitmap`。Notification 列表容器 600ms delay200 高度过渡、Progress 渐变/数组色、`format` 第二参、完整 `size` 档/Circle steps、ReduceMotion 引擎边界、MyGo ghost 退场内容子树及逐控件“交互 / 精致感”审查仍在；整体 goal 保持 active。

## 32. Round 23：ProgressFormatWithSuccess 双参 format（2026-12-25，goal round 23）

### 32.1 对照与实现

- antd 6.7.2 `es/progress/progress.js:97-117`：`successPercent=getSuccessPercent(props)`，`textFormatter=format || (number => number + "%")`，统一调用 `textFormatter(validProgress(percent), validProgress(successPercent))`；`progressInfo` 在全局 `Text` 分支消费，线形/Steps/Circle 都经过它；`format` 存在时一定走文字（success/error 亦不换钩/叉徽标）。`validProgress(undefined)` 返回0，因此未传 `success` 时第二参为0；Steps 虽不画 success 段，format 的第二参仍会收到 success 值。`progress.d.ts:55` 的 format 类型是 `(percent?: number, successPercent?: number)=>ReactNode`；本库既有 `ProgressFormat(func(int)string)` 为兼容 Go 无法重载而保留单参简化，并用文档明示。
- `ant/feedback.go` 新增兼容导出 **`func ProgressFormatWithSuccess(fn func(percent, successPercent int) string) ProgressOption`**：与 `ProgressFormat` 共用同一个 antd `format` 槽（`format2` 字段）；后调用者覆盖前者，传 nil 恢复默认 `"%d%%"`。`percent` 保留既有整数约定：当前值钳制0–100并四舍五入；`successPercent` 同样把 `ProgressSuccess` 值钳制/取整（未传 ProgressSuccess 时为0）——这是对 antd JS 保留小数传参的已有 Go 简化口径，不声称浮点原值。`progressText` 在 `format2` 存在时先处理双参；`progressHasFormat` 统一线形 `progressLineIndicator` 与 `progressCircleIndicator` 的“自定义模板强制文字分支”条件，线形/outer/inner/Steps/Circle、ProgressValue 动态刷新均生效。
- `samples/feedback/demo.go::ProgressDemo` 在 `ProgressSuccess(30)` 行之后追加 `ProgressFormatWithSuccess("%d%% · 成功 %d%%")` 示例行；Description 同步提及单参/双参两种模板，`feedback-04-*` 四张基线更新（总数1556不变）。`api/ant.txt` 已重生（仅新增该 option）。

### 32.2 回归与证据

- 新增 `ant/uiux_progress_format_success_test.go::TestUIUXProgressFormatWithSuccess`：`Progress(68.4, ProgressSuccess(30.6),…)` 的回调收到 `(68,31)` 并显示 `68|31`；未传 success 的 `Progress(45)` 收到 `(45,0)` 并显示 `p45 s0`；`Steps + ProgressSuccess(20)` 的 format 第二参收到20并显示 `steps 60/20`；`ProgressValue` 从68.4改为70.6后同帧回调/文字更新为 `(71,31)` / `71|31`，证明第一参跟随目标值且第二参保持。
- 同测试验证 Circle100%（自动 success）双参模板显示 `完成 100 / 30`（回调 `(100,30)`，未退回钩图标）；线形 explicit error 显示 `ERR 50-0`；`ProgressFormatWithSuccess` 后接 `ProgressFormat` 时仅显示“单参覆盖”，反向顺序仅显示“双参覆盖”（旧文案不残留）；`ProgressFormatWithSuccess(nil)` 恢复默认 `50%`。
- 既有 Progress 颜色/动画/Steps/成功段/Circle 全部回归通过；`feedback-04-*` 四张基线已目检：亮色标准/暗色紧凑新增行显示“60% · 成功 30%”，成功段仍绿且无溢出。`api/ant.txt` 新增导出且示例真实调用通过覆盖守卫；收尾全量门禁见提交前日志。

### 32.3 仍保留 / 边界

- `format` 第二参已补齐（整数简化口径），仍未移植 Progress 渐变/数组 strokeColor、完整 `size` 档与 Circle steps；Notification 列表容器 600ms delay200 高度过渡、ReduceMotion 引擎边界、MyGo ghost 退场内容子树及逐控件“交互 / 精致感”审查仍在；整体 goal 保持 active。

## 33. Round 24：ProgressCircle 分段圆环 steps 与 gap（2026-12-25，goal round 24）

### 33.1 对照与实现

- antd 6.7.2 `es/progress/Circle.js:30,35,80-90` 把 `steps` 原样交给 rc-progress；有 `steps` 时传 `percent: percentArray[1]`、`strokeColor: strokeColor[1]`（`percentArray = [success, percent-success]`，所以 `ProgressSuccess` 组合按“当前值−成功值”的剩余百分比分段，不画成功弧、不用成功色）。此前本库 `ProgressSteps` 只作用于线形，Circle 会静默忽略；本轮复用既有 `ProgressSteps(n)` 让 Circle 消费它（不新增构造函数重载），线形仍每段14×8、间隔2。
- rc-progress 1.1.0 [Circle/index.js](https://unpkg.com/@rc-component/progress@1.1.0/es/Circle/index.js) `getStepStokeList`：`current=round(stepCount × percentList[0]/100)`，前 `current` 段取点亮色、其余取 `railColor`；`stepPtg=100/n`、累计旋转 `stackPtg=i×stepPtg`；每段用 [Circle/util.js](https://unpkg.com/@rc-component/progress@1.1.0/es/Circle/util.js) `getCircleStyle(..., 'butt', strokeWidth, stepGap)`，`strokeDashoffset=(100-stepPtg)/100×P+gap`，即从 `i×360/n` 起画、段尾扣 gap；`steps>0` 时 `!stepCount` 分支不画整圈 rail。`steps` 为 number 时默认 gap=2 个100-viewBox单位，`object` 时取 `{count,gap}`。
- `ant/feedback.go`：`progressConfig` 增加 `stepsGapDIP/stepsGapSet`，新增兼容导出 **`ProgressStepsGapDIP(dip float32) ProgressOption`**（按仓库 `*Gap` 单位公约使用 DIP 后缀而不是 viewBox 原值；负数→0；只影响 Circle `ProgressSteps(n>0)`）。Circle Draw 按 rc 几何画 n 段等角弧、`ui.ButtCap`、不画整圈底轨；默认段尾 gap 随圆直径按 antd `gap=2` 折算（120px 圆为 2.4 DIP），显式 GapDIP 固定 DIP；`span=1/n−gap/(2πradius)`。取整用 `math.Round` 并钳回 `0..n`，与 JS `Math.round` 的 .5 向上一致。`n≤0` 仍是连续圆环，线形 Steps / 未启用 steps 的 Circle 忽略该 gap。
- 动态：`ProgressValue` 绑定后弧的位置/角度固定，每段各建 `AnimatedColor` 按 antd `.circle-path` 的 300ms ease 在 rail 与 `progressLineColor`（主色/显式 ProgressStrokeColor/状态色）间过渡，并接入统一 `ui.Effect` 重绘；连续圆环的弧长+颜色动画保持。静态调用不建动画。
- **默认 rail 的有意偏差**：antd `Circle.js:35,87` 在未传 `railColor`/`trailColor` 时把 `railColor: undefined` 传给 rc（覆盖 rc 默认 `#D9D9D9`）；rc step 在 jsx 上给未亮段 `stroke: undefined`，而 step 路径共用 `.ant-progress-circle-path { stroke: defaultColor }`，默认未传 strokeColor 时亮段 `null` 也回退该 CSS 色，源码上可能整环同色。本库未复刻这个可疑回退：默认未亮段用 `internal.FillSecondary(t)`（colorFillSecondary）保证分段可读，显式 `ProgressRailColor` 严格生效；不声称默认轨道逐像素等价。
- `ProgressSteps` godoc 已同步覆盖线形与 Circle，新增 `ProgressStepsGapDIP` godoc；`api/ant.txt` 重生（新 option）。未触碰 Circle 既有 120px 默认几何、线形 Steps 或连续/成功弧分支。

### 33.2 示例与回归

- `samples/feedback/demo.go::ProgressDemo` 的进度行新增第三个动态圆环 `ProgressCircle(0, ProgressValue(value), ProgressSteps(8), ProgressStepsGapDIP(4))`（与滑块联动 300ms 逐段点亮），Description 同步；`feedback-04-*` 四张基线更新，1556 张基线总数不变。目检亮色标准/暗色紧凑：8段分隔清晰、68% 显示 5 段亮、无溢出。
- 新增 `ant/uiux_progress_circle_steps_test.go`：
  - `TestUIUXProgressCircleSteps`：120px 圆 steps4/50% 的 45°/135° 为主色、225°/315° 为显式 rail，段起点与 88.8°/178.8°/268.8°/358.8° 段尾 gap 露背景（butt 端帽），无连续底轨；12→0、13→1、62→2、62.5→3、87.5→4 的取整边界；默认 rail 为 FillSecondary、点亮段为 Accent，无 success 色。
  - `TestUIUXProgressCircleStepsGap`：默认与 `GapDIP(2.4)` 逐字节一致；gap 0/2.4/6 DIP 的红+蓝着色像素 1868/1772/1728 依次减少；负值=0；GapDIP(6) 的 gap 中点露背景；线形 Steps 与连续 Circle 忽略 gap（截图逐字节相等）。
  - `TestUIUXProgressCircleStepsDynamic`：ProgressValue 12→75 后 80ms 前三段处于 rail→active 中间色、第四段仍 rail；380ms 后三段 active；随后回 12，80ms 反向中间色、再稳定全部 rail。
  - `TestUIUXProgressCircleStepsSuccess`：60%+ProgressSuccess30%+steps4 仅第0段 Accent、其余 rail、整图无 Success 绿；20%+ProgressSuccess30% 全 rail、无 Accent/Success 弧。
- 既有 Progress 宽度/颜色/Steps/Circle/Active/成功弧/双参 format 全部回归通过；收尾全量门禁见提交前日志。

### 33.3 仍保留 / 边界

- Circle steps 已关闭旧缺口。仍未移植 Progress 渐变/数组 strokeColor、完整 `size` 档（含 Circle 默认线宽 antd 折算约 7.2px 与本库 6px 的差异）；`ProgressSteps` 的 count 仍是 int（antd `{count,gap}` 的 gap 由 `ProgressStepsGapDIP` 表达）；渐变×Circle steps 因 rc 1.1.0 缺 gradient defs 不作承诺。
- TableExpandable 递归排序随后已在 Round 25 关闭；Notification 16px 悬停桥/列表级暂停与容器 600ms delay200 高度过渡、Pagination small 尺寸、ReduceMotion 引擎边界、MyGo ghost 退场内容子树及逐控件“交互 / 精致感”审查仍在；整体 goal 保持 active。

## 34. Round 25：TableExpandable 树形递归排序（2026-12-25，goal round 25）

### 34.1 对照与实现

- antd 6.7.2 `es/table/hooks/useSorter.js:238-279` 的 `getSortData`：先对当前层数组按活动 sorter 稳定排序，随后 `.map(record => children ? getSortData(children,…) : record)` 对每个父节点的直接 children 独立递归排序；渲染是父→完整子树→下一兄弟的深度优先前序。父子不互相比较：即使父键为 `""`，父仍永远在自己的子之前；同层同值保持原始顺序（JS 稳定排序）；没有 children 的记录不受影响。`InternalTable.js:268-329` 先排序后按顶层 `mergedData` 分页，一页包含该页根及全部可见后代，页数仍按顶层行计。
- 旧实现 `sortIndexes` 对整张扁平表排序：排序只改 `ord`，但子/孙会按自身键值跨根穿插、甚至排到父之前。例：`根A("")→[根A子]`、`根B("")→[根B子]` 全展开，旧升序 `0,2,3,1` 会把根A子挤到根B子树之后；降序则子出现在父前并被 `TablePageSize(1)` 页内选中，破坏层级。
- `ant/table.go` 新增私有 `tableSortLess`：从原 `sortIndexes` 抽出“列存在检查 + Column.Comparator / 数字优先 / 字符串 + 降序翻转”比较规则，平面与树形共用防漂移；`sortIndexes` 行为不变。新增私有 `sortTreeIndexes(columns, rows, sortOrder, parent)`：无有效排序（未排/列不存在/取消）返回 `[0..n)` 原序；有效排序时用现有 `expandParent` 邻接生成 roots 与 `kids`（按原行号扫描，初始即稳定），对 roots 与每组兄弟各用 `sort.SliceStable`，再 DFS 输出父→子树前序。visited 防环，异常未访问行按原序补回，保证每行恰好一次。
- `order` memo 从树元数据之前挪到之后，按 `cfg.expand != nil` 选择 `sortTreeIndexes(..., expandParent)` 或原 `sortIndexes`。不改变任何行下标身份：`expanded`、选择集、`expandRoot/Depth`、`TableRender` 回调仍用原始行号；排好根序后现有树形分页 `roots[start:end]` 自动得到排序后根页与完整子树。排序不改页数、不重置当前页、不按展开态过滤。
- `TableExpandable` / `Table` godoc 同步声明树形递归排序语义。无新增/改动导出 API，`api/ant.txt` 不需重生。当前 Table 仍只有单一 `ui.SortOrder`；antd 多列 sorter 优先级、controlled/defaultSortOrder、过滤后排序等不在此任务范围；异常环用上述兜底而非算法承诺。

### 34.2 示例与回归

- `samples/extrademo/demo.go::TableTreeDemo` 的名称列改为 `Sortable: true`，Description 说明点击表头体验每层递归排序/子树前序/随根分页；`extra-38-*` 四张基线更新（1556不变）。目检亮色标准：树表表头出现 antd 实心 caret，其余展开/分页布局不变。
- 新增 `ant/uiux_table_tree_sort_test.go`：
  - `TestUIUXTableExpandableRecursiveSort`：10行、3层、4根森林全展开。升序 `assets,logo.svg,docs,README.md,src,ant.go,main.go,util.go,tests,smoke_test.go`（src 子树内 ant.go 先于 main.go，util.go 紧随其父 main.go）；降序 `tests,smoke_test.go,src,main.go,util.go,ant.go,docs,README.md,assets,logo.svg`；第三次点击取消恢复原始前序。
  - `TestUIUXTableExpandableRecursiveSortStable`：根键 `2,2,3` 升/降序都保持 rootB 在 rootA 前（稳定），子键同为1保持 childA1→childA2；显式空 `[]int{}` 与 nil children 均作叶子不丢行；取消恢复原序。
  - `TestUIUXTableExpandableRecursiveSortPagination`：升序第1页 assets/docs 子树、第2页 src/tests 全部后代；第2页切降序后为 docs/assets 子树，第三次取消恢复 assets/tests；排序切换保持 `page=2`，页数仍按4根/每页2=2页。
  - 既有平面排序、比较器/数字排序、TableExpandable 展开/收起、TableExpandable+TablePageSize、sorter aria/第三次点击等 Table 测试全部回归通过；全量门禁见提交前日志。

### 34.3 仍保留 / 边界

- TableExpandable 递归排序已关闭；多列 sorter 优先级与 antd 完整排序状态控制仍未移植。Progress 渐变/数组色与完整 size；Notification 16px 悬停桥/列表级暂停与 600ms 容器高度；Pagination small；ReduceMotion 引擎边界、MyGo ghost 退场内容子树及逐控件“交互 / 精致感”审查仍在。整体 goal 保持 active（目标已包含 ant-mobile，另有并行只读审查供后续轮次选点）。

## 35. Round 27：Input / NumberInput 焦点边框与步进按钮过渡（2026-12-25，goal round 27）

### 35.1 对照与实现

- antd 6.7.2 `es/input/style/index.js:56` 是 `transition: all ${token.motionDurationMid}`，未写 timing-function，所以 `motionDurationMid=0.2s` 配的是 **CSS 默认 ease** `cubic-bezier(.25,.1,.25,1)`，不是 `motionEaseInOut`。`input/style/variants.js:25-39` 的 hover 改 borderColor；`:focus/:focus-within` 同时改 borderColor、boxShadow（activeShadow = 2px 10%）与 backgroundColor。`input-number/style/index.js:46-48` 继承该基本样式，其 action 与内层 input 另声明 `all .2s linear`（`:154` / `:123`）。
- 此前 `ant/input.go:106` 的共享 `inputFrame` 用 `internal.MotionMid()`（antd motionEaseInOut），与真实 CSS ease 的中间帧不同；NumberInput 的自建 `frameAttrs` 更完全没有 `ui.Animate`，点击聚焦后的 1px 状态色边和外侧 2px 10% 光环在下一帧硬切，步进按钮 hover/到达边界禁用颜色也硬切。
- `ant/input.go`：`inputFrame` 的 Transition 改为 `ui.Animation{Duration: 200ms, Ease: internal.EaseCSS}`（Colors+Shadow，TextInput/TextArea 等共用）；NumberInput 的 `frameAttrs` 加同款 200ms CSS ease 的 Colors+Shadow Transition；步进按钮 battrs 加 200ms `ui.Linear` + Colors（与 antd action 的 `.2s linear` 一致）。静态外观、尺寸、现有 hover/pressed 配色与步骤逻辑不变，无新导出 API。
- 边界：本轮只对齐既有状态变化的时长/缓动；步进按钮保持此前“常显（后由 §158 关闭）、hover 用 SurfaceHover 背景+Text 色”的发现性简化，未改 antd 默认 hover 的高度 50%→60% 几何或 hover 仅变主色文字/active 用 colorFillAlter（这些是状态配色/布局差，留待后续控件级审查；其中 active 背景已由 Round 74（§82）补齐）。`MotionMid()` 仍是 antd motionEaseInOut 的共用 helper，其它控件按其各自 antd 源使用，不能全局替换成 CSS ease。Round 107（§115）已补齐步进按钮初始/hover/disabled 配色；常显仍保留；hover 高度 50%→60% 几何已由 Round 108（§116）补齐。

### 35.2 测试与证据

- 新增 `ant/uiux_input_focus_motion_test.go`：
  - `TestUIUXInputFocusMotionCSSEase`（TextInput / NumberInput 子测试）：初始边框 R=217，聚焦后 `Tester.Focus` 自带一帧 + 5 帧（共 96ms）R=65，稳定 R=22；归一进度 `.779` 对齐 `internal.EaseCSS(.48)=.782`（±.035）；旧的 EaseAntdInOut(.48)=.462 或 NumberInput 硬切到 1 都会被拒。96ms 外层光环（y=22）R 从 255→237→231 为中间态。192ms 仍 `Animating()`，208ms 后停止（200ms 上限）。
  - `TestUIUXNumberInputHoverMotionCSSEase`：指针移入外框后 96ms 边框 R=97，hover 终态 R=64，进度 `.784` 对齐 CSS ease；移出后经中间色回落且稳定像素等于初始。
  - `TestUIUXNumberInputStepMotionLinear`：步进按钮 hover 96ms 背景 R=255→250→245，进度 `.500` 对齐 linear 的 `.48`（±.06；CSS ease 会到 .78，硬切会到1）；仅 hover 不改数值。
- 既有 Input/Select/Form 回归通过；静态截图基线应不变（过渡仅影响中间帧，无 golden/API 基线改动）；收尾全量门禁见提交前日志。

### 35.3 仍保留 / 边界

- 本轮已关闭“NumberInput 焦点框无过渡 / inputFrame 用错曲线”缺口。步进按钮常显（后由 §158 关闭）与 hover 配色/高度几何（随后由 §115/§116 关闭）仍按既有简化（active 背景已由 Round 74（§82）补齐），未冒充逐状态像素对齐；Progress 渐变/数组色与完整 size、Notification 16px 悬停桥/列表级暂停/600ms 容器高度、Pagination small、Menu 300ms 颜色过渡、Alert 高度退场、ReduceMotion 引擎边界、MyGo ghost 退场内容子树及逐控件“交互 / 精致感”审查仍在；整体 goal 保持 active。Round 107（§115）已补齐步进按钮配色（初始/hover/disabled）；常显仍保留；高度 50%→60% 几何已由 Round 108（§116）补齐。

## 36. Round 28：Menu / Sidebar / Dropdown 的 300ms 颜色过渡（2026-12-26，goal round 28；Dropdown 条目 200ms 更正见 §100）

### 36.1 对照与实现

- antd 6.7.2 `es/menu/style/index.js:23-38,194-195`：`menu-item` / `submenu-title` 的 `border-color`、`background-color` 及图标/标题 `color` 为 `motionDurationSlow=300ms`，这些声明未写 timing-function，即 **CSS 默认 ease**（`padding` 才另用 `motionEaseInOut`，本库不做该项几何动画）。`menu/style/theme.js:82-98` 给未选中项的 hover/active 背景（itemHoverBg / itemActiveBg），危险项另有状态色；Dropdown 直接复用 Menu 样式（`dropdown/dropdown.js:19,164-176`），Breadcrumb.Item.Menu 与 Transfer 表头菜单也复用本库同一个 `dropdownMenu`。
- 此前 `sidebarItem`（`ant/sidebar.go:209-225`）只有 `s.Hover` / `s.When(chosen)` / `s.Pressed`，`SidebarSection` 可折叠标题（`:326-342`）只有 `s.Hover`，`dropdownMenu` 的普通/危险项行（`ant/nav.go:377-410`）也只有状态样式；切换选中项、hover、按下时颜色都下一帧硬切。选中/悬停的静态配色早已按 antd，无本次修改。
- `ant/nav.go` 新增包内 `menuColorMotion = ui.Animation{Duration:300ms,Ease:internal.EaseCSS}`；给侧栏项、可折叠分区标题、Dropdown/Breadcrumb/Transfer 菜单行统一挂 `ui.Animate(&ui.Transition{Animation: menuColorMotion, Colors:true})`。`Colors` 同时覆盖背景、边框与继承文字/图标色，State（Hover/Pressed/When(chosen)/Disabled）变化会自动过渡；静态终态、尺寸、API 均不变。
- 边界：只补齐颜色/背景过渡；antd Menu 还有 padding（300ms+.1s EaseInOut）、图标 margin/font-size 等几何过渡，以及 SubMenu inline 展开的高度动画，本轮未扩。Sidebar 的键盘焦点/选中语义和既有 geometry 保持不变。

### 36.2 测试与证据

- 新增 `ant/uiux_menu_motion_test.go`：
  - `TestUIUXSidebarMenuColorMotion`：初始 inbox 选中/已发送未选中的背景 R 通道分别为 230/255；点击「已发送」后 96ms（t=.32），新旧两项的归一进度均 `.560`，对齐 `internal.EaseCSS(.32)=.552`（±.05）；第18帧288ms仍 `Animating()`，第19帧304ms停；终态两项背景互换。旧选中项文字 `minG=119→70→31`，证明继承文字色也平滑过渡而非仅背景。
  - `TestUIUXSidebarSectionHoverMotion`：可折叠标题 hover 后 96ms 有中间背景色，288ms 仍动画、304ms 停。
  - `TestUIUXDropdownMenuColorMotion`：普通项 96ms R 进度 `.600`（白→245，10级色差量化误差，±.09）、危险项 G 进度 `.551`（255→157→77，±.04）对齐 CSS ease；按下态 G 进度 `.565`（77→64→54，±.09）也对齐 300ms ease。浮层打开用既有 `uiuxSelSettle` 先稳定，hover/pressed 单独计帧。
- 既有 `Sidebar|Dropdown|Breadcrumb|Transfer` 测试与整个 `go test ./ant -count=1` 通过；仅中途帧变化，静态 golden / API 基线不变（收尾全量门禁见提交前日志）。

### 36.3 仍保留 / 边界

- Menu 颜色过渡已关闭；Menu 几何过渡（padding、icon margin/font-size）、SubMenu 展开高度动画仍未做。Pagination small、Alert 高度退场、Progress 渐变/数组色与完整 size、Notification 16px 悬停桥/列表级暂停/600ms 容器高度、ant-mobile Picker/PickerView loading 与 Popup closeOnSwipe、ReduceMotion 引擎边界、MyGo ghost 退场内容子树及逐控件“交互 / 精致感”审查仍在；整体 goal 保持 active。

## 37. Round 29：Pagination size 三档与紧凑 Small 输入框描边（2026-12-26，goal round 29）

### 37.1 先纠错：Alert 高度退场不是缺口

- 开始本轮前计划从 Alert 关闭切入，依据是旧实现注释只提透明度。临时逐帧探针（已删除，日志在 ignored `.audit/`）推翻了这个推断：480×300 的测试视图里，关闭第一条 Alert 后下一条的 Y 是 77.5 → 77.1（第1帧）→ 58.2（第9帧）→ 41.3（第18帧，仍 Animating）→ 41.0（第19帧停止），并在后续帧稳定。MyGo `ui.Transition.props()` 末尾始终把 `propCollapse` 计入动画属性，`style.Collapse` 的 godoc 也明确“在 Column 里收起高度并裁剪内容，在 Enter/Exit 中推动兄弟”。所以 `Alert` 现有的 `Exit(Collapse(true), Opacity(0))` **已经在做约 300ms 的高度+透明度退场**，无需重做。
- 对照 antd 6.7.2 `es/alert/Alert.js:201-220` 与 `style/index.js`，真正的剩余差异是关闭时同时把 padding-top / padding-bottom、margin-bottom、max-height 一起收束。MyGo `Transition` 没有内边距/外边距过渡属性，改这项需要另造内容收缩容器，收益与风险不匹配，本轮不冒险改 Alert。**§35.3、§36.3 与 Round 27/28 handoff 中“Alert 高度退场未做”的待办均为误记，以本节为准。**

### 37.2 antd 6.7.2 对照与实现

- antd `es/pagination/style/index.js:464-474` 用 CSS 变量 `item-size-actual` / `item-spacing-actual` 随 `size` 切换：默认 `itemSize=controlHeight=32`、`item-spacing=marginXS=8`；`small` 用 `itemSizeSM=controlHeightSM=24`、`item-spacing=marginXXS=4`；`large` 用 `itemSizeLG=controlHeightLG=40`、`item-spacing=marginSM=12`。`genPaginationSmallStyle`（:80-94）把 options 的 `marginInlineStart` 从 `margin=16` 改为 `marginXXS/2=2`，并给小档快跳输入框套 `genInputSmallStyle`、宽改为 `controlHeightLG*1.1=44`（高随 Input 24）；`genPaginationLargeStyle`（:96-108）给大档快跳输入框套 `genInputLargeStyle`（高40、宽仍50）。默认快跳框宽 `controlHeightLG*1.25=50`、高32。`Pagination.js:132` 把同一个 `mergedSize` 传给 SizeChanger Select，`SizeContext.d.ts` 的 SizeType 接受 small/middle/large。
- 旧 `Pagination` 把页码项 32×32、项间距8、快跳框50×32、options 左外边距16、每页条数 Select 中档全部写死，没有尺寸选项。本轮在 `ant/pagination.go` 新增 `PaginationSize(s SizeKind) PaginationOption`（`Small`/`Middle`/`Large`，零值即 Middle；非法值归一化为 Middle），用 `t.Space(...)` 表达三套数值：

  | 档位 | 页码 / 箭头 / 省略号 | 项间距 | options MarginStart | 快跳输入框 宽×高 | 每页条数 Select 高 |
  | --- | --- | --- | --- | --- | --- |
  | Small | 24×24 | 4 | 2 | 44×24 | 24 |
  | Middle（默认） | 32×32 | 8 | 16 | 50×32 | 32 |
  | Large | 40×40 | 12 | 16 | 50×40 | 40 |

- 根 Row 的 Gap、页码项 Height/MinWidth（含 padding 仍为6px）、上下箭头宽高、`pagerEllipsis` 的宽/最小宽/高、快跳外框宽、`TextInput Size`、每页条数 Select `Size` 及其两个 options 块的 MarginStart 全部按档取值。圆形/字号沿用原值（antd 这三档只改 item size/spacing 与 Input 尺寸；item padding、圆角和14px 字号不随档变）。`pagerEllipsis` 新增 `itemSize float32` 形参，`ant/table.go` 的调用固定传 `t.Space(8)`，Table footer 的32×32行为不变。紧凑密度的 `t.Space` 单位为3，按比例得到 Small 18/3/1.5/33×18 等，与既有密度机制一致。
- **顺带修复既有紧凑 Small `TextInput` 描边缺口**：新增的 Pagination Small + QuickJumper 在紧凑密度截图里快跳框只剩左右括号。根因不在 Pagination：外框高18、内容区16，而 `TextInput` 内层用 `Height(Fill)` 时 MyGo 仍按约17.2px 的自然单行行高绘制不透明底色，上下盖住1px描边（标准档内容区足够高，所以以前没暴露）。`ant/input.go` 现在仅当 `ContentHeight < FontSize*1.5` 时把内层显式设为 `Height(ControlHeight−2)`，与 NumberInput 的内容高规则一致；标准三档、紧凑 Middle/Large 不触发，既有可访问框矩形与视觉不变。这样紧凑 Small 的完整四边描边恢复，其他密度/尺寸不受影响。
- 新增导出 `PaginationSize` 已写入 `api/ant.txt`（该二进制基线也包含配置里的私有 `sizeKind` 字段）；`go vet` 与 apidiff 通过。没有改 Table footer、没有加 TableSize↔Pagination 的联动。

### 37.3 测试、示例与证据

- 新增 `ant/uiux_pagination_size_test.go`：
  - `TestUIUXPaginationSizeGeometry`（Small / Middle / Large）：42条、每页5条得到9页窗口，9 个页码/箭头/省略号按钮每个都严格等于档位宽高；相邻页码项间距4/8/12；SizeChanger Select 高24/32/40；由 Select、快跳文案的 X 反推 options MarginStart 分别2/16/16；像素扫空输入框中央的外框，实测44×24 / 50×32 / 50×40；三档键盘输入2回车都能跳页。
  - `TestUIUXPaginationSizeNormalization`：不传、显式 Middle、非法值99的画面逐像素相同；Small 与它们不同，证明零值归一化未吞掉小档。
  - `TestUIUXPaginationCompactSmallGeometry`：紧凑 Small 页码高18、箭头宽18、数字页宽≥18；项间距3、两个 options MarginStart 1.5、Select 高18；快跳外框33×18（修复前高度像素扫描找不到上下描边，只见左右括号）。
- `ant/uiux_textinput_test.go` 增 `TestUIUXTextInputFrameAllDensities`：标准 Small/Middle/Large 与紧凑 Small/Middle/Large 共6组，在框顶/底的三处横向采样都要求有描边像素，守住本次紧凑 Small 外框回归。
- `samples/nav/demo.go::PaginationOptionsDemo` 追加 Small（28页，含快跳）与 Large（4页，含快跳）两条，Description 同步；`nav-06-{light,dark}-{standard,compact}.png` 四张 golden 更新，基线仍为1556张。放大目检亮/暗紧凑：快跳框四边闭合，大档页码40px，小档页码24px，无文字/边框溢出。TextInput 修复还使使用小号输入框/搜索框/提及的 `input-04`（尺寸与状态）、`input-14`（输入尺寸）、`input-31`（搜索框尺寸）、`input-60`（提及三档尺寸）的 light/dark compact 共8张基线更新；逐像素 diff 仅落在18px高输入框的上/下1px描边带，标准8张重拍与基线哈希一致，累计本轮12张 golden、总数不变。
- 既有 Pagination/Input/Form 测试与 `go test ./ant -count=1` 通过；静态门禁与全量 `go test ./... -count=1` 见本轮提交前日志。

### 37.4 仍保留 / 边界

- Pagination 已补齐 small/large；尚未做 antd 的 responsive 自动降 small、simple 模式、showQuickJumper 的 goButton 对象、自定义 pageSizeOptions/受控 sizeChanger、Table footer 的尺寸选项。尺寸切档是构造期 Option，不是运行期信号。
- Alert 的高度+透明度退场已存在（§37.1 纠误）；精确的 padding-top/bottom、margin-bottom、max-height 同步收束仍缺。Menu 几何过渡（padding、icon margin/font-size、SubMenu展开高度）、Progress 渐变/数组色/完整 size、Notification 16px 悬停桥与列表级暂停（已由 §38 关闭）/600ms 容器高度、ant-mobile Picker loading/Popup closeOnSwipe、ReduceMotion 引擎边界、MyGo ghost 退场内容子树及逐控件“交互 / 精致感”审查仍在；整体 goal 保持 active。

## 38. Round 30：Notification 16px 悬停桥与 stack 列表级暂停（2026-12-26，goal round 30）

### 38.1 对照与缺口

- antd 6.7.2 `es/notification/style/notification.js:62-68` 给 `.ant-notification-notice` 加了透明 `::after`：`position:absolute; insetInline:0; top:-margin; height:margin`。标准主题 `margin=16px`，它把每张卡上方 16px 空隙也变成悬停命中区，使指针从卡片滑入与上一张之间的间隔、或滑出上沿时悬停不中断。此前本库卡片 `OnHover` 只覆盖卡片自身；指针进空隙就离开通知，计时恢复、堆叠列表立即收拢。紧凑密度夹在同一条「主题单位间距」上（3 单位=12px）。
- `@rc-component/notification@2.1.1` `es/NotificationList/index.js`（Content 的 `onMouseEnter/onMouseLeave`→`listHovering`，`NotificationListItem` 传 `hovering: stackEnabled && listHovering`、`pauseOnHover: config.pauseOnHover ?? pauseOnHover`）与 `es/Notification.js`（仅 `pauseOnHover=true` 时受 `forcedHovering`/本卡 `hovering` 控制，`onPause`/`onResume` 冻结/续跑剩余时长）：**默认 stack 开启时，悬停列表中任一通知是列表级状态，会暂停全部启用 pauseOnHover 的计时器**；某卡自己的 `pauseOnHover=false` 仍照常计时。`NotificationStack(false)` 时 `forcedHovering` 为 false，只有指针所在卡自己的计时器暂停。此前本库的 `timer.hover(in)` 只作用于被悬停的那一张，其它卡的定时器会继续到点关闭；`pauseOnHover=false` 与 `stack=false` 的静态语义已正确，但缺这层列表协调。
- 未做：`notification/style/index.js:54-66` 的列表内容容器高度 `height 600ms ease-in-out 200ms`（仅 decrease）以及 pointer over Content 整块区域的 hover 状态仍是后续项。本轮不把它伪装为已对齐。

### 38.2 实现

- `ant/feedback_more.go` 的卡片 `Children` 开头加一枚透明绝对定位子节点：`Position(Absolute)`、`Left(0)`、`Right(0)`、`Top(-t.Space(4))`、`Height(t.Space(4))`，并挂空 `OnHover(func(bool){})` 使其接收指针。它作为卡片子节点继承同一 clip/transform/scale，折叠时随卡片裁切，展开时覆盖上方间距；从卡片移入桥时祖先悬停链仍含卡片，不会先发 `OnHover(false)` 再 true。标准档卡片 top=24、桥覆盖 y∈[8,24)，紧凑按 `t.Space` 等比例缩为 12。
- `notifEntry` 增加当前 `timer` 与 `pauseOnHover`；`notifRegistry` 增加 context 引用、`listHover` 与 `hoverSync`。`setHover` 更新条目后调用 `refreshListHover`：`active := stack && 任一打开卡片 hover`，false→true 时立即暂停所有 **打开且 pauseOnHover=true** 的条目计时器；true→false 经 `Context.Post` 延迟一拍确认，若仍无悬停才恢复这些计时器。延迟续跑避免 MyGo `moveHover` 先发旧祖先 false、再发新祖先 true 时在卡片间移动造成瞬时 resume；这对应 rc 列表容器连续的 `listHovering` 状态。`stack=false` 保持原语义：`setHover` 只暂停/续跑本条目的 timer。
- `setTimer` 登记每次构建/重建的 timer（即使 timer 为 nil 也登记以清除旧引用），并按 `fresh` 与 `listHover` 处理新打开通知：列表已悬停时，新条的首次计时器立即暂停（对应 `forcedHovering` effect）。既有条目重建或 Action 点击后重开不会因为悬停残留而被强制暂停——`useNoticeTimer` 的悬停 effect 依赖未变，刚 reset 的新 walking 会继续走；这保留了既有 `TestNotificationActionReopenRestartsDuration` 的语义。`release` 清空 `listHover/hoverSync`。无导出 API 变化，`api/ant.txt` 不变。
- `NotificationDuration` / `NotificationPauseOnHover` godoc 同步说明默认 stack 的列表级暂停和 stack=false 的局部暂停语义。

### 38.3 测试与证据

- 新增 `ant/uiux_notification_hover_bridge_test.go`：
  - `TestUIUXNotificationHoverBridgePausesTimer`：单个 2s 通知先走 800ms，指针放于卡片 top=24 上方桥中心 `(350,16)`，计时暂停 3s 不关闭；移出到桥上方 `(350,4)` 后按剩余约1.2s续跑：700ms仍开、再600ms关闭。桥不是卡片本体，旧实现必失败。
  - `TestUIUXNotificationStackHoverPausesAllTimers`：两条3s通知，800ms 时悬停最新卡 3s，旧/新都未到点关闭（旧实现会有旧卡到期）；移出列表后1.5s仍未到剩余约2.2s，再1s两张都关闭。
  - `TestUIUXNotificationStackHoverRespectsPauseOnHover`（三组）：旧/新卡 PauseOnHover 为 (false,true)/(true,false)/(false,false)，800ms 后悬停最新卡再走1.3s；到期结果严格跟随各卡自己的开关，而列表悬停仍成立并暂停其它 true 卡。
  - `TestUIUXNotificationStackDisabledHoverPausesOnlyHovered`：两条2s通知、全部 `NotificationStack(false)`，悬停最新卡再走1.5s，旧卡到期关闭、新卡保留；移出再走1.3s后新卡关闭。
- 既有 `TestUIUXNotificationHoverPausesAndResumesTimer`、`TestUIUXNotificationPauseOnHoverOption`、`TestNotificationActionReopenRestartsDuration`、stack 折叠/阈值/动态切换/高度回流/清理、timer/progress 等 Notification 测试全部通过；`go test ./ant -count=1` PASS。悬停桥透明且不影响静态布局，黄金基线应保持 1556 张；静态门禁与全量 `go test ./... -count=1` 见提交前日志。

### 38.4 仍保留 / 边界

- 16px 悬停桥与默认 stack 列表级暂停已关闭；`Notification` 的 `600ms + 200ms delay` 列表内容容器高度过渡仍未做（卡片 300ms Position 补位保留）；列表级状态在 Go 侧由打开卡片的 hover 聚合近似 rc 的 Content `listHovering`，指针只悬停在“刚移除的卡留下的空白列表区”时不单独维持该状态，后续 rehover/指针移动会按剩余可见卡更新。Menu 几何、Progress 渐变/数组色、数值/数组 size（预设 size 已在 §39 补齐）、ant-mobile Picker loading/Popup closeOnSwipe、ReduceMotion、MyGo ghost 退场子树及逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 39. Round 31：Progress 预设尺寸（2026-12-26，goal round 31）

### 39.1 antd 6.7.2 对照

- `es/progress/progress.d.ts:24-35`：`ProgressSize = Exclude<SizeType, 'large'> | 'default'`，所以 antd Progress **没有 large 预设**；`progress.js:32` 未传 `size` 是 `'medium'`。`es/progress/utils.js:39-73` 的 `getSize`：Line 的字符串 size 为 small→高6，否则8（宽仍100%）；Steps 的 small→每段宽2、默认14，高度对两种预设都是 strokeWidth??8；Circle small→60×60，否则120×120。medium/default 与未传相同。Large 不属于类型，但运行时 string fallback 会按默认值走。
- `es/progress/style/index.js:252-261`：`.ant-progress-small.ant-progress-line` 的 indicator / icon 字号取 `fontSizeSM=12px`（默认14）。`Circle.js:36-47,94-105`：直径60/120时中心文字 `fontSize = width*0.15+6` →15/24px，圆环线宽 `max(3/width*100,6)` 是 viewBox 单位（经缩放实际为 max(3,width×.06)：120→7.2px、60→3.6px；§47.1 纠误）；`width<=20` 才隐藏文字并改用 Tooltip，60 的小圆仍显示文字。Steps 两份宽度之间仍保留2px gap。
- 旧实现固定：线形默认 h=`t.Space(2)=8`、indicator=`t.FontSize=14`；Steps 段宽 `t.Space(3.5)=14`；Circle 直径 `t.Space(30)=120`、字体 `Rem(t,1.7)=24`、线宽 `t.Space(1.5)=6`。线形 success/error 状态徽标固定14px（检查/叉纹8px），Circle 中心图标固定24px。`ProgressHeight(units)` 是此前自定义线高的入口，默认/覆盖规则保持不变。

### 39.2 实现

- `ant/feedback.go` 的 `progressConfig` 增 `size SizeKind`；新增兼容导出 **`func ProgressSize(s SizeKind) ProgressOption`**。只实现 antd 的 Small 预设：发出 `size="small"` 的 Line 高6/文字12、Steps 每段2×8、Circle直径60/中心文字15；Middle/零值不动默认像素，Large/未知值也按默认（与 antd 类型不含 large、运行时回退一致）。显式 `ProgressHeight` 仍优先于 Small 的线高预设。

  | 几何 | Small | Middle（默认） |
  | --- | --- | --- |
  | Line 轨道高度 | 6px（`t.Space(1.5)`） | 8px（`t.Space(2)`） |
  | Line / Steps 百分比字号 | 12px（`Rem(t,.86)`） | 14px（`t.FontSize`） |
  | Steps 每段宽 × 高 | 2×8px（`t.Space(.5)`） | 14×8px（`t.Space(3.5)`） |
  | Circle 直径 / 中心字号 | 60 / 15px | 120 / 24px |
  | Line 成功/失败状态徽标 | 12px（纹7px） | 14px（纹8px） |
  | Circle 中心状态图标 | 15px | 24px（既有默认不变） |

- 当时线宽仍6px（后由 §47 校正为随直径缩放），圆角仍走 `Radius(h)`，Steps gap 仍2px；`ProgressValue` 的300ms宽度/弧长/颜色过渡、success、active、inner/steps 的位置逻辑不变。Small 尺寸全部用 `t.Space`/`internal.Rem` 表达（compact 密度随现有间距机制缩放）。
- 与 antd 精度边界：Circle 中心成功/失败图标 browser CSS 是 indicator 字号的 `14/12 = 1.1667em`（120圆约28、60圆约17.5）；本库当时120圆固定24px，Small 取60/120比例缩为15px。该字号链差距已由 §51 关闭；其余上述几何与文字字号按 antd 数值。

### 39.3 测试、示例与证据

- 新增 `ant/uiux_progress_size_test.go`（分辨率标准档）：
  - `TestUIUXProgressSizeLineAndSteps`：扫描红色填充像素。Line 轨道高 未传/Middle/Large回退=8、Small=6；Steps 首段宽14/14/14/2且段高全部8。未传/Middle/Large 三张图 `uiuxSameRGBA` 逐像素一致。
  - `TestUIUXProgressSizeCircle`：由红色50%弧外接框上下跨度实测直径：120/120/120/60；中心“50%”文字 bounds 高31.68→19.80，Small 缩小；未传/Middle/Large 图逐像素一致。
  - `TestUIUXProgressSizeText`：线形与 Steps 的“60%”文字 bounds 高 18.48→15.84（14→12字号）；`Small+ProgressHeight(5)` 红条实测20px，确认显式高度优先。
  - `TestUIUXProgressSizeStatusIcons`：蓝色填充与绿色状态分色后量绿框：线形成功徽标14→12px；Circle成功图标绿框明显缩小（默认`(70,72)-(90,88)`、Small`(45,45)-(56,55)`）。
- `samples/feedback/demo.go::ProgressDemo`（“可交互进度条”）末尾追加 Small 行：`ProgressCircle(42, ProgressSize(Small))` 与右列 `Progress(42, ProgressSize(Small))`、`Progress(60, ProgressSteps(5), ProgressSize(Small))`；Description 已写。`feedback-04-{light,dark}-{standard,compact}.png` 四张 golden 更新（高度随新行增到424px），基线总数仍1556。
- `api/ant.txt` 重生（新增 `ProgressSize`）；API/文档覆盖检查通过。既有全部 Progress 测试（Size 默认、Steps/Circle steps/Gap、success、format、stroke/rail、active、percentPosition、300ms Motion）与 `go test ./ant -count=1` 通过；静态门禁与全量 `go test ./... -count=1` 见本轮提交前日志。

### 39.4 仍保留 / 边界

- Progress 的预设 Small/Middle 已补齐；antd 的数值/数组 size 已由 §47 补齐，`Large` 在 antd ProgressSize 类型之外，本库按默认而非另造160px档。未声明可用的 `strokeWidth`/`gapDegree`/`dashboard` 等仍不在范围。
- `success.strokeColor` 实色已由 Round16/17（§25/§26）的 `ProgressSuccessColor` 支持（antd `SuccessProps.strokeColor` 类型仅 string，无渐变/对象形式）；`strokeColor` 渐变对象后续由 Round35/36（§43/§44）的 `ProgressStrokeGradient` 支持；Steps 的逐段颜色数组已由 §40 补齐。Notification 600ms 列表容器高度、Menu 几何过渡、ant-mobile Picker/Popup、ReduceMotion 引擎边界、MyGo ghost 子树及逐控件精致感等旧 backlog 不变。整体 goal 保持 active。

## 40. Round 32：Progress Steps 的逐段 strokeColor 数组（2026-12-26，goal round 32）

### 40.1 antd 6.7.2 对照

- `es/progress/progress.js:46-47`：`strokeColorNotArray = Array.isArray(strokeColor) ? strokeColor[0] : strokeColor`，`strokeColorNotGradient = typeof string || Array ? strokeColor : undefined`。Line（连续）与 Circle 拿到的是**首项**；Steps 拿到完整数组。
- `es/progress/Steps.js:33-35,39-55`：`color = Array.isArray(strokeColor) ? strokeColor[i] : strokeColor`，第 i 个 `.steps-item` 点亮（`i <= round(steps*percent/100)-1`）时 `backgroundColor: color`；未点亮用 `railColor ?? trailColor`。数组缺项/项为 undefined 时内联色不存在，点亮项回退 `style/index.js:236-243` 的 `.steps-item-active { backgroundColor: token.defaultColor }`（本库 Accent/状态色），不会自动取第一项或前一项。渐变对象不进 Steps（被 `strokeColorNotGradient` 排除），Steps 只支持 `string[]`。
- 本库 `ProgressStrokeColor` 此前只有单实色：Steps 全部点亮段共用这一色，不能按索引表达成功/进度分段的渐变色阶（例如教学/阶梯进度常用 5 段五色）。当轮 antd 的渐变 strokeColor、success.strokeColor 尚未移植，本轮不把它们标成已做。（后续：Round35/36 §43/§44 已补 `ProgressStrokeGradient`；Round16/17 §25/§26 的 `ProgressSuccessColor` 已补 success.strokeColor 实色——antd `SuccessProps` 该字段类型仅 string，无渐变形式。）

### 40.2 实现

- `ant/feedback.go` 的 `progressConfig` 新增 `strokeColors []style.Color` 与 `strokeColorsSet bool`，新增兼容导出 **`func ProgressStrokeColors(colors []style.Color) ProgressOption`**。本库用 `style.Color`（可由主题/`s.Hex` 等产生），不引入裸字符串色；调用时复制切片，之后修改原切片不会影响已构建控件。`ProgressStrokeColor` 设置单色时清空数组，`ProgressStrokeColors` 设置数组时清空单色；两者是同一槽的“后调用者覆盖”，与既有选项风格一致。
- Steps 的每段在 `progressSegmentColor` 中优先读取 `strokeColors[index]`（只在点亮时）；数组短于点亮段或该槽为零值时回退当前 default/status 语义色（Accent / Success / Danger）；未点亮段仍取 ProgressRailColor/默认 rail。空数组恢复默认状态色。`ProgressValue` 绑定时的 `ui.AnimateColorTo` 过渡自然复用新目标色，300ms 逐段亮灭不变。
- 连续 Line/Circle 通过共享 `progressPrimaryStroke` 只取数组第一项；零值首项回退状态色（不偷取后续色）。线形 inner 的 indicator-bright 判断也使用这个有效首色，因此浅色数组首色仍正确切深色百分比文字。无新默认外观变化（未传新选项像素不变），既有无数组颜色路径全保留。

### 40.3 测试、示例与证据

- 新增 `ant/uiux_progress_colors_array_test.go`：
  - `TestUIUXProgressStrokeColorsSteps`：5段、60%（3段点亮），`[]style.Color{红,绿,紫,橙,青}` 的段0/1/2各自出现、像素数与各自包围盒面积一致且从左到右按索引排序；段3/4仍为 rail 色；数组色不污染外置百分比文字（`ProgressShowText(false)`）。
  - `TestUIUXProgressStrokeColorsFallbackAndOrder`：短数组〔红,绿〕→前两段红/绿、第3点亮段回退 Accent；空数组恢复 Accent；`StrokeColor→StrokeColors` 与反向均由后调用者覆盖且无残留；生成 option 后修改原切片不影响渲染；value=100 自动 success + 空数组回退 Success 状态色。
  - `TestUIUXProgressStrokeColorsLineCircleFirst`：Line 的 `[红,绿]` 与单色红整图逐像素一致、无第二色；Circle 同理；首项为零值时回退 Accent 而不是第二色。
- `samples/feedback/demo.go::ProgressDemo` 末尾追加一行五段 `ProgressSteps(5)+ProgressStrokeColors([]s.Color{ #1677ff,#13c2c2,#52c41a,#faad14,#f5222d })`（Description 同步）；目检亮/暗紧凑：60%点亮前三段为蓝/青/绿，后两段保持浅轨，无文字/宽度溢出。`feedback-04-*` 四张 golden 更新（480×440），基线仍1556张。
- `api/ant.txt` 重生（新增 `ProgressStrokeColors`）；`go test ./ant -run Progress` 与新增数组测试通过；静态门禁与全量 `go test ./... -count=1` 见本轮提交前日志。

### 40.4 仍保留 / 边界

- 本轮只补 Steps 的逐段数组实色；antd 的 `strokeColor` 渐变对象（线形/环形）、`success.strokeColor`、圆环 gradient、数值/数组 size、success 渐变仍未移植。`ProgressStrokeColors` 不支持数组元素为渐变或字符串格式，空数组/短数组语义按上；不会自动推断颜色。
- Notification 600ms 列表容器高度、Menu 几何过渡、ant-mobile Popup closeOnSwipe（Picker/PickerView loading 已由 §41 关闭）、ReduceMotion 引擎边界、MyGo ghost 退场子树及逐控件“交互 / 精致感”审查仍在；整体 goal 保持 active。

## 41. Round 33：ant-mobile Picker / PickerView loading 状态（2026-12-26，goal round 33）

### 41.1 antd-mobile v5.43.0 对照

- `es/components/picker-view/picker-view.d.ts` 的 `PickerViewProps` 有 `loading?: boolean`、`loadingContent?: ReactNode`；`picker-view.js` 的 defaultProps 把 `loadingContent` 默认成包含 `<SpinLoading />` 的 `.adm-picker-view-loading-content`，并在 `props.loading` 时用 loadingContent 整体替代 wheels 与 mask。`picker-view.css` 的该容器为 `width:100%; height:100%; display:flex; justify-content:center; align-items:center`，PickerView 基础高 240；`spin-loading.css` 的 SpinLoading 默认 32×32、Weak 色。
- `es/components/picker/picker.d.ts` 的 `PickerProps` 同样有 `loading`/`loadingContent`。`picker.js` 的确定点击处理以 `if (props.loading) return;` 早退；确定按钮同时加 `-disabled` class 与 `aria-disabled=props.loading`，并把 `loading` 传给 PickerView；取消逻辑不受影响。`picker.css` 的禁用按钮为 `opacity:.4; cursor:not-allowed`。
- 此前本库 `PickerOption` 没有 loading 槽，PickerView 总是渲染滚轮、Picker 的确定始终可点击。这个 ant-mobile 审计遗留（docs/16 §12.8 等早期记录）由本轮关闭；只实现默认 loadingContent（SpinLoading），不暴露自定义 loadingContent。

### 41.2 实现

- `ant-mobile/picker.go` 的 `pickerConfig` 新增 `loading bool`，新增兼容导出 **`func PickerLoading(b bool) PickerOption`**（默认 false，传 false 保持原滚轮与确定行为）。`PickerOption` 用于 Picker 与 PickerView；DatePicker / CascadePicker 等使用各自的 Option 类型，本轮不改变它们的签名和外观。
- 内部 `pickerHeader` 末尾加 `okDisabled bool`（datePicker / cascade 调用传 false，原有画面不变）。loading 时确定按钮设 `Disabled(true).DimDisabled(false)` 防止通用禁用淡化再叠层，并按上游加 `Opacity(0.4)`、`Cursor(s.CursorNotAllowed)`；确定回调顶部再以 `cfg.loading` 早退，保证无法写回 selected、触发 onSelect 或 onClose。取消按钮、标题与头部高度位置均保留。
- Picker loading 时在头部下方渲染撑满剩余高度的 `ui.Box`，用生长/收缩与 Align/Justify Center 居中 32×32 `SpinLoading()`，不渲染 `pickerWheelsRow`（滚轮、选项、选中边框与遮罩都消失）；PickerView loading 时提前返回 `Width(Fill)`×`pickerWheelHeightDIP`(240)、主题背景、裁切、居中的 SpinLoading 容器，不创建原滚轮。selected 信号不被改写。未传/ false 仍走原实现，默认截图不变。

### 41.3 测试、示例与证据

- 新增 `ant-mobile/uiux_picker_loading_test.go`（package antmobile）三组：
  - `TestPickerViewLoadingState`：390×260 的 loading PickerView，通过无障碍 `RoleProgress` 找到 SpinLoading，实测 32×32 且中心为 (195,120)（240 高滚轮区中心）；周一/周二/周三全部不在文本树，原 selected=1 未改写。
  - `TestPickerLoadingState`：390×600 的 loading Picker 保留标题「选择」与取消，按钮无障碍 Disabled 中确定=true、取消=false；甲/乙/丙滚轮项消失，SpinLoading 位于头部下方剩余区中点 (195,173.27)；实测点击确定不写回（val 0）、onSelect=0、onClose=0；点击取消 onClose=1。
  - `TestPickerLoadingFalseKeepsWheels`：PickerLoading(false) 的甲/乙/丙滚轮与确定正常，点击确定触发回调。
- `samples/mobile/demos_more.go::PickerViewDemo` 末尾加「加载状态：PickerLoading(true)」文字与一个 loading 的 PickerView（选项甲/乙），并将注册 Description 更新。移动示例不在 goldens 的 8 张 mobile/ 基础截图 shots 中（`ant-mobile/golden_test.go` 自有独立清单，未变），桌面 `feedback-04-*` 四张 golden 仍为本轮之前的 Round 32 基线且未改；总数 1556。
- 另用离屏 Tester 目检 390×320 的 Picker loading（取消正常、确定淡化、SpinLoading 在头部下剩余区居中，无滚轮残影）与 390×1050 的 PickerViewDemo（新增标签/加载区不与前两个滚轮重叠）；并生成 gallery-mobile 的 Picker 详情亮/暗整页图核对入口 Description。
- `api/ant-mobile.txt` 经 apidiff 重生（新增 `PickerLoading`，兼容 addition 校验无输出）。`go test ./ant-mobile -run 'Picker' -count=1`、新三组测试、全量 `go test ./... -count=1` 与静态门禁/lint/文档覆盖检查见本轮提交前日志。

### 41.4 仍保留 / 边界

- loading 只补 antd-mobile Picker / PickerView 的默认 SpinLoading 语义；上游的 `loadingContent` 自定义节点、DatePicker/CascadePicker 系列是否继承 loading 的 API 仍未移植。底部 Popup 的 closeOnSwipe 手势关闭已由 §42 关闭；ReduceMotion 引擎边界、MyGo ghost 退场内容子树与其他逐控件“交互 / 精致感”项仍未做；整体 goal 保持 active。

## 42. Round 34：ant-mobile Popup closeOnSwipe 手势关闭（2026-12-26，goal round 34）

### 42.1 antd-mobile v5.43.0 对照

- `es/components/popup/popup.d.ts` 的 `PopupProps` 在 position 之外有 `closeOnSwipe?: boolean`；`popup.js` 的 defaultProps 为 `closeOnSwipe: false`。`CenterPopupProps`（center-popup.d.ts）只继承 `PopupBaseProps`，没有 closeOnSwipe。
- `popup.js` 把 `useDrag(({swipe:[, swipeY]}) => { if (!props.closeOnSwipe) return; if (swipeY === 1 && position === 'bottom' || swipeY === -1 && position === 'top') props.onClose?.(); }, { axis:'y', enabled:['top','bottom'].includes(position) })` 的 bind 挂在包含 mask 与 body 的 `.adm-popup` 根节点。即只有 top/bottom 响应纵向手势，bottom 向下、top 向上才调 onClose；左右侧与 CenterPopup 不生效。它只在不满足 swipe 判定时发出 onClose，并不让 body 跟手位移。
- `@use-gesture/core` 10.3.0（antd-mobile 依赖 @use-gesture/react 10.3.0）`dragConfigResolver.ts` 的 swipe 默认值是 velocity 0.5、distance 50、duration 250；`DragEngine.ts:pointerUp` 以 `elapsedTime < duration`、末次 delta 速度 > velocity、`|movement| > distance` 设置 swipe 的方向符号。本库没有直接读指针末次 delta，改用整段手势的均速近似；50 DIP / 250ms / 0.5 DIP/ms 的严格阈值一致。
- 此前 PopupOption 只有遮罩点击 / 关闭图标 / onClose，没有 closeOnSwipe，本轮补上。docs/16 的早期 Popup/Picker 遗留只作历史；此条为 Round 34 新增并已关闭的顶层层手势缺口。

### 42.2 实现

- `ant-mobile/popup.go` 的 `popupConfig` 新增 `closeOnSwipe bool`，新增兼容导出 **`func PopupCloseOnSwipe(b bool) PopupOption`**（默认 false；显式 false 与未传均不安装手势；`PopupOnClose(fn)` 的用户交互触发范围同步补充轻扫）。选项对 `CenterPopup` 也可传入但无效果，和上游 CenterPopupProps 不带该属性一致。
- 仅当 closeOnSwipe 为 true 且 position 为 PopupBottom / PopupTop 时，在覆盖整屏的 `layer`（mask + body 的共同祖先）挂 `DragAxis(s.Vertical).OnPointer`。PointerPress（primary button）记录窗口起点与 `Context.Now()`；PointerRelease 时且 open 仍为 true，计算窗口 dy 与按压-松手 elapsed，经 `popupSwipeCloses` 判定成功则先调用 onClose、再 open.Set(false)。PointerCancel 只清除按压态，不触发回调。反向（bottom 向上 / top 向下）、横向、过短、过慢、未启用、左右侧与 Center 都不关闭。
- `popupSwipeCloses` 的严格边界：`elapsed >= 250ms`、`|dy| <= 50 DIP`、或均速 `<= 0.5 DIP/ms` 拒绝；elapsed 为 0 的极短样本在距离够时视为够快。仅新增手势触发，不改遮罩、关闭图标、弹层入场/退场的弹簧、默认外观和焦点模态逻辑；普通点击内容按钮不触发手势关闭。

### 42.3 测试、示例与证据

- 新增 `ant-mobile/uiux_popup_swipe_test.go`：
  - `TestUIUXPopupCloseOnSwipeDirections`（10 组）：bottom 向下 100 DIP/80ms 关闭且 onClose=1；bottom 向上、top 向下、横向、未传/显式 false、left/right/CenterPopup 均不关闭；top 向上关闭。方向表用独立新开的 390×500 Popup，文本在 240×240 内容中心。
  - `TestUIUXPopupCloseOnSwipeThresholds`：50 DIP 拒/51 DIP 收；250ms 拒/249ms 收；均速 0.5 拒/0.505 收；PointerCancel 不关闭（onClose=0）。Tester 的 FingerMove/Advance 末尾会各补 16ms 帧，助手按实测偏移补偿 Advance，使 249/250 的松手时间精确落在边界上。
  - `TestUIUXPopupCloseOnSwipeMouse`：用 PressButton/MoveTo/ReleaseButton 的鼠标纵向拖动也关闭（use-gesture 本就绑 pointer 而不是只绑 touch）；`TestUIUXPopupCloseOnSwipeKeepsContentClicks`：启用 closeOnSwipe 后点 Popup 内按钮仍点击 1 次、open 保持 true、onClose=0。
- `samples/mobile/demos.go::PopupDemo` 的底部 Popup 增加 `PopupCloseOnSwipe(true)`，弹层内容增加「向下轻扫可关闭」提示，注册 Description 更新为包含向下轻扫关闭；CenterPopup 不加入该选项。移动 golden 的 8 个固定截图 shots 不拍这个样例且默认关闭时无外观变化，桌面 1556 张 golden 未改。
- `api/ant-mobile.txt` 经 apidiff 重生并校验兼容（新增 PopupCloseOnSwipe）；`go test ./ant-mobile -count=1`、`go test ./samples/mobile -count=1`、全量 `go test ./... -count=1`、静态门禁/lint/API/文档覆盖检查见本轮提交前日志。

### 42.4 仍保留 / 边界

- closeOnSwipe 已补默认关闭的 top/bottom 快速轻扫判定与 onClose；仍不复制 @use-gesture 的末段采样/delta 计算（本库用 Context.Now 均速近似），也不做拖动跟手、阈值可视化或进度。内嵌 ScrollView/子控件仍按 MyGo 的手势优先级先消费其滚动方向与自身拖动（可在滚动顶端回拉时把整层轻扫交给浮层）。loadingContent、DatePicker/CascadePicker loading，Message/Notification 高度过渡、Menu 几何过渡、Progress Circle 渐变/数值 size（连续 Line 渐变已由 §43 关闭）、ReduceMotion 引擎边界、MyGo ghost 退场内容子树与逐控件精致感仍在；整体 goal 保持 active。

## 43. Round 35：Progress 连续线形的渐变 strokeColor（2026-12-26，goal round 35）

### 43.1 antd 6.7.2 对照

- `es/progress/progress.js:46-47`：`strokeColorNotArray = Array.isArray(strokeColor) ? strokeColor[0] : strokeColor`，`strokeColorNotGradient = typeof strokeColor === 'string' || Array.isArray(strokeColor) ? strokeColor : undefined`；Line 接 `strokeColorNotArray`，Steps 接 `strokeColorNotGradient`，所以 object 渐变只在 Line 生效、Steps 将其忽略。
- `es/progress/Line.js:50-70,110-120`：`handleGradient` 缺省 for/to 都是 `presetPrimaryColors.blue`，缺省 direction 为 `to right`（rtl 才 `to left`），其余百分比键排序成 stops；`backgroundProps` 把 `linear-gradient(...)` 设到 `percentTrackStyle` 的 `background`，而该元素的 `width` 正是 `percent%`、高轨也是填充高。渐变盒因此是填充块自身而不是整条 rail：40% 时终点色在 40% 的填充右端。`strokeColorIsBright` 用 object 第一个颜色值判 inner 的 indicator-bright。
- 本库上一轮已有单实色与 Steps 数组实色；`ProgressStrokeGradient` 是本轮新增的 Line 线性渐变。antd 的 Circle 渐变走 `@rc-component/progress` PtgCircle mask+conic+linear 组合（并把 linecap 改 butt），本轮不实现，仍记在边界。

### 43.2 实现

- `ant/feedback.go` 的 `progressConfig` 新增 `strokeGradient ui.LinearGradient` 与 `gradientSet bool`；新增兼容导出 **`func ProgressStrokeGradient(g ui.LinearGradient) ProgressOption`**。调用时复制 `g.Stops`，防止之后改调用方切片污染构建结果。它和 ProgressStrokeColor / ProgressStrokeColors 共用 `strokeColor` 槽，后调用者清空另两者，先调渐变的单色/数组被覆盖。
- `progressLineGradient`：Stops 非空优先（同 antd rest 分支）；From / To 某边为零值时分别回退主题 Accent（antd 缺省回退 blue），两边都缺省时得到 Accent 实色渐变而非透明。inner 文字亮度取首个有效 Stops 色（否则 From）判断，沿用既有 `progressStrokeIsLight` weighted 阈值；浅色首色就用黑色 45% 文字。
- 连续 Line 的静态填充与 ProgressValue 动态填充分支都改用 `ui.GradientFill(lineGradient)`；ProgressValue 仍通过原 pctAnim 300ms 改变填充宽度，渐变按新填充矩形伸缩（渐变无需独立颜色 tween）。Angle 直接遵循 MyGo：0 自向上、90 左→右（等同 antd 默认 to right）。`progressSuccessSegment` 与 `ProgressActive` 的既有 overlay 仍画在渐变之上；无自定义渐变时沿用 barColor/colorAnim，默认外观逐像素不变。Steps 保持 `strokeColorNotGradient` 语义忽略渐变；Circle 仍用状态色，不把 LinearGradient 伪装为实色或近似 conic。

### 43.3 测试、示例与证据

- 新增 `ant/uiux_progress_gradient_test.go`：
  - `TestUIUXProgressStrokeGradientLine`：40%×432px 轨道的渐变填充实测 x=24..196（173px，期望 172.8px）；中心行左=(248,_,7)、中=(128,_,128)、右=(7,_,248)，红→紫→蓝单调；填充右界外立即回到透明 rail/主题背景（证明不是整轨渐变）。
  - `TestUIUXProgressStrokeGradientStopsAndCopy`：Stops 优先于 From/To（From/To 红，Stops 绿→黄；实测左=(4,177,79)、右=(251,223,1)）；调用选项后再改 Stops 原切片，渲染仍绿→黄。
  - `TestUIUXProgressStrokeGradientFillRelativeDynamic`：25% 时填充右端已到蓝（若按整轨渐变则只会到 25% 的混色）；ProgressValue 25→75 的宽度过渡开始、80ms 宽度居中，停稳后按 75% 新宽再铺满渐变。
  - `TestUIUXProgressStrokeGradientOverrides`：solid→gradient、gradient→solid、array→gradient 都以后调用者为准；Steps+gradient 与未设渐变逐像素等价（忽略）；Circle 渐变未实现时仍回到 Accent，不出现红/蓝假渐变。
  - `TestUIUXProgressStrokeGradientDefaults`：From/To 缺省为 Accent、40% 填充完整约 173px；`TestUIUXProgressStrokeGradientBrightInner`：首色 #B7EB8F 的渐变 inner 文字变深（dark=620 / white-like=31）。
- `samples/feedback/demo.go::ProgressDemo` 末尾新增 `Progress(68, ProgressStrokeGradient(ui.LinearGradient{From:#722ed1, To:#13c2c2, Angle:90}))`，Description 同步；`feedback-04-{light,dark}-{standard,compact}.png` 四张 golden 更新为 480×472（基线仍 1556）。目检亮/暗标准与亮紧凑：渐变终色停在 68% 填充右界、68% 文字可读、无裁切。
- `api/ant.txt` 经 apidiff 重生（新增 `ProgressStrokeGradient`）并校验兼容；全量 Progress 回归、静态门禁/lint/API/文档覆盖及 `go test ./... -count=1` 见本轮提交前日志。

### 43.4 仍保留 / 边界

- 本轮只关闭连续 Line 的 LinearGradient 填充：Circle 的 mask/conic/linear 梯度仍缺（保持状态色），Steps 按上游忽略 object 渐变；`ProgressStrokeColors` 数组元素仍只能是 style.Color，不混合渐变；success.strokeColor 上游类型仅为 string（无渐变对象接口）；数值/数组 size 已由 §47 关闭。渐变颜色本身不做多步颜色过渡（CSS 渐变 background-image 也不是可插值属性）；只有原有填充宽 300ms 过渡继续生效。
- Notification 容器 600ms/200ms delay、Menu 几何过渡、ant-mobile loadingContent/DatePicker/Cascade loading、ReduceMotion 引擎边界、MyGo ghost 退场内容子树及逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 44. Round 36：Progress Circle 的 conic 渐变 strokeColor（2026-12-26，goal round 36）

### 44.1 antd 6.7.2 / rc-progress 1.1.0 对照

- `@rc-component/progress@1.1.0/es/Circle/index.js:51-54,66-96`：`strokeColorList = toArray(strokeColor)`，找到第一个 object 即 `isConicGradient`，随后 `mergedStrokeLinecap = 'butt'`；PtgCircle 以该 color 绘弧（每个 percent 弧取 `strokeColorList[index] || last`）。antd `progress.js:46-47,159` 把 `strokeColorNotArray` 传给 Circle，因此完整 object 不会被当成数组裁到首项。
- `Circle/PtgCircle.js:56-74`：渐变的圆环用 `getPtgColors(color, (360-gapDegree)/360)` 生成 `conic-gradient(from 0deg, ...)`（顶部 0、顺时针一整圈）与 `linear-gradient(to top, ...)` 底层；mask 是原 circle stroke。`gapDegree` 默认 0，所以颜色按整圈比例而不是当前弧长分配；线帽变 butt。本库不暴露 gapDegree/dashboard，故只取整圈 conic 的取色；不透明颜色时顶层 conic 覆盖 linear 底层，alpha 色的两层合成不复刻。
- 上一轮已把 `ProgressStrokeGradient(ui.LinearGradient)` 做到 Line；Circle 当时保守回退状态色。本轮用 MyGo 自带 `StrokePathConicGradient` 把同一个 Stops/From/To 描述映射到 Circle，新增行为不改 API。

### 44.2 实现

- `ant/feedback.go` 新增 `progressCircleGradient(cfg)`：复用 `progressLineGradient` 的 Stops 优先、From/To 缺失回退 Accent 语义；无 Stops 时把 From/To 映成 conic At=0/1，有 Stops 时直接沿用（At 为整圈 0..1）。圆环忽略 `Angle`（对应 antd 固定 from 0deg；Oklab 仍随用户渐变传递）。
- `ProgressCircle` 计算 `circleGradientOn = gradientSet && steps<=0 && !successOn`。仅连续单弧（含 value=100 自动 Success 状态、渐变仍覆盖）走 `drawGradientArc`：把原 1° 折线弧的 `arc.Bounds()` 扩展到半线宽后，把整圈圆心 (cx,cy) 换算成 `ui.ConicGradient.Center` 在该矩形中的比例，再调用 `StrokePathConicGradient(arc, thick, g)`。这个换算是必要的：StrokePathConicGradient 默认以传入路径包围盒中心为圆心，25%/50% 的残缺弧若不校正会按偏移的包围盒中心取色。`arcPath` 抽成闭包供实色/渐变共用；渐变弧 `.Cap(ui.ButtCap)`，实色路径 RoundCap 行为不变。
- `ProgressSteps` 仍不接渐变（antd strokeColorNotGradient）；`ProgressSuccess` + Circle 的两条绝对弧本轮仍走既有成功色/主色实弧，不把 gradient 半途叠入成功分段（边界）。`ProgressValue` 的 300ms 弧长动画继续由 pctAnim 驱动，渐变仅在当前可见弧范围显示，新增弧段自动露出其整圈角度对应颜色；ProgressStrokeColor/Colors 仍与 Gradient 后调用者覆盖。

### 44.3 测试、示例与证据

- 扩展 `ant/uiux_progress_gradient_test.go`（旧「Circle 忽略梯度」断言已由实际逻辑替换）：
  - `TestUIUXProgressStrokeGradientCircleConic`：120 圆 6px 线宽、24 Padding（圆心 84,84、中心线半径57）的 50% 弧，Stops 红0/绿.25/蓝.5/黄1、输入 Angle=23 仍按圆顶起色。采样 t=.02=(234,21,0)、.25=(0,254,1)、.49=(0,13,242)；弧外 .60=(255,255,255) 背景。渐变按 full-circle center 取色，不是按残缺弧包围盒中心。扫描有色像素左界 x=84（圆心 cx=84），未向左伸出 RoundCap 的约 3px，验证 butt 端帽。
  - `TestUIUXProgressStrokeGradientCircleFromToDynamic`：From 红 / To 蓝、无 Stops 的 25% 弧，弧端内 .24 约红3:蓝1；ProgressValue 25→70 开始 300ms 弧长动画、80ms 仍在动画、停稳后 .24 取色保持(±16)，新露出的 .60 已是蓝侧混色（说明整圈相位未随弧长缩放）。
  - `TestUIUXProgressStrokeGradientCircleSuccessBoundary`：Circle+ProgressSuccess+渐变时主弧仍为 Accent 实弧、无红/蓝假色（边界按上）。
- `samples/feedback/demo.go::ProgressDemo` 末行改为「线形 + 圆环共用渐变」：同一 `ui.LinearGradient{From:#722ed1, To:#13c2c2, Angle:90}` 画 68% 线形和 68% 圆环，右侧加「线形 / 圆环共用同一组渐变色」小字，Description 同步。目检亮/暗标准与亮紧凑截图：圆形渐变从顶部紫向弧尾蓝青自然推进、butt 端帽平切，文字与右侧线形不挤压。`feedback-04-*` 四张 golden 更新为 480×576，基线仍 1556。无新增导出 API（`api/ant.txt` 无需改）。

### 44.4 仍保留 / 边界

- Circle 渐变已补整圈 conic 取色 + butt cap；不复刻 PtgCircle 的第二层 linear-gradient 与带 alpha 的合成，不提供 antd `gapDegree`/`dashboard`，`ProgressSuccess` 双弧仍不接渐变，Steps 不接渐变，数组元素仍只接受实色；success.strokeColor 上游类型仅为 string、数值/数组 size 已由 §47 关闭。Circle 渐变不会有额外颜色补间（同 CSS），仅沿用既有 300ms 弧长过渡。
- Notification 容器 600ms/200ms delay、Menu 几何过渡、ReduceMotion 引擎边界、MyGo ghost 退场内容子树及逐控件“交互 / 精致感”等旧 backlog 不变；ant-mobile Picker 家族 loading 与自定义 loadingContent 已分别由 §45/§46 关闭。整体 goal 保持 active。

## 45. Round 37：ant-mobile DatePicker / Cascade 系列 loading 状态（2026-12-26，goal round 37）

### 45.1 antd-mobile v5.43.0 对照

- `date-picker.d.ts` 的 `DatePickerProps` 用 `Pick<PickerProps, ... 'loading' | 'loadingContent' ...>`，`date-picker-view.d.ts` 的 `DatePickerViewProps` 用 `Pick<PickerViewProps, 'style' | 'mouseWheel' | 'loading' | 'loadingContent'>`；两者把 loading 传给 Picker / PickerView。`date-picker-view.js` 直接把 `loading`/`loadingContent` 传给 `<PickerView>`；DatePicker 同样由 Picker 承载。因此 DatePicker loading 时应禁用头部确定（opacity .4、cursor not-allowed、点击 early return）并保留取消，DatePickerView 用居中 32×32 SpinLoading 替换轮盘。
- `cascade-picker.d.ts` 的 `CascadePickerProps = Omit<PickerProps,'columns'>`、`cascade-picker-view.d.ts` 的 `CascadePickerViewProps = Omit<PickerViewProps,'columns'>`，因此 CascadePicker / CascadePickerView 同样带 loading；行为继承 Pickers：弹层确认禁用、取消可用，内嵌视图为居中 SpinLoading 替换级联滚轮。
- `cascader.d.ts` / `cascader-view.d.ts` 也有 loading；但 CascaderView 的 loading 不是 SpinLoading。`cascader-view.js` 的 `whetherLoading = options => props.loading || options === optionSkeleton` 决定当前 level 内容换成 `.adm-cascader-view-skeleton`（4 行 Skeleton；tabs 保留）；`cascader-view.css` 给该块 padding 16px 12px、每行高18、宽80%/80%/90%/60%、下间距16、圆角2。`cascader.js` 的 confirm onClick 没有 loading 早退，所以 Cascader 头部确定不像 Picker 那样自动禁用。此前只覆盖 Picker/PickerView（Round 33），其余 Picker 家族是 §41.4 的遗留。

### 45.2 实现

- `ant-mobile/picker.go` 抽出两个内部 helper：`pickerLoadingView(tok)` 为 PickerView 形态（宽填满 × 240、主题背景、裁切、AlignSelf Stretch、中心 32×32 SpinLoading），`pickerLoadingBody()` 为 Picker 弹层形态（Stretch/Grow/Shrink + 中心 SpinLoading）；Picker/PickerView 改用它们，输出不变，new 家族复用同一 loading 语义。
- `datePickerConfig` 新增 `loading bool`，新增兼容导出 **`func DatePickerLoading(b bool) DatePickerOption`**。DatePicker：header 传 `cfg.loading`，确定 onOK 顶部 `if cfg.loading { return }`，header 下加载区改为 `pickerLoadingBody()`，否则原 `datePickerWheels(draft,true)`；DatePickerView 在构造滚轮前返回 `pickerLoadingView(tok)`，不再建滚轮/改 value。
- `cascadeConfig` 新增 `loading bool`，新增兼容导出 **`func CascadeLoading(b bool) CascadeOption`**。
  - 滚轮型：CascadePickerViewWith 在 cfg 后早返回 `pickerLoadingView(tok)`（不建级联信号/滚轮）；cascadePopup 给 `pickerHeader` 传 `cfg.loading`，onConfirm 早退，loading 时在 header 下 `pickerLoadingBody()`，否则 `cascadeColumns`。取消/关闭/回滚仍走原路。
  - 列表型：Cascader 把含 loading 的 cfg 传给 `cascaderViewWith`（头部 confirm 不禁用，对齐上游）；CascaderViewWith loading 时 `renderList` 在 Tabs 头下返回 `ui.Column`（宽度填满、Padding(16,12)）里 4 个现有 `skeletonBlock(width,18,true)`，宽依次 80/80/90/60、MarginBottom(16)，自带渐变扫光且 ReduceMotion 下静止。切换 loading=false 恢复原 CheckList/Dynamic 分支。

### 45.3 测试、示例与证据

- 新增 `ant-mobile/uiux_picker_family_loading_test.go` 8 个测试（含 2 个 false 回归）：
  - `TestDatePickerLoadingState`：保留「选择日期」；无「12」月份滚轮文本；SpinLoading 32×32 中心 (195,173.27)；确定 Disabled、取消可用；点确定不改日期/onSelect0/onClose0；点取消 onClose1 且日期不变。`TestDatePickerLoadingFalseKeepsWheels`：仍见「12」，确定触发 onSelect=1。
  - `TestDatePickerViewLoadingState`：无「12」，32×32 SpinLoading 居中 (195,120)，日期值不变。
  - `TestCascadePickerLoadingState`：保留「选择地区」，五组级联标签都不在文本树；32×32 SpinLoading 在 600 高 bottom Popup 的中心 (195,473.27)；确定 Disabled，点确定 open/top/回调全不变；取消后 open=false、onCancel=1、onClose=1、onSelect=0。
  - `TestCascadePickerViewLoadingState`：无五组级联标签，SpinLoading 32×32 居中 (195,120)，selected/onChange 未动；`…LoadingFalseKeepsWheels`：浙A/苏B 滚轮可见、无 RoleProgress。
  - `TestCascadeViewLoadingSkeleton`：loading 时「选项乙」不在文本树、无 RoleProgress；Advance 200ms 后像素变化（Skeleton 扫光），false 后仍见「选项乙」。`TestCascaderLoadingSkeleton`：保留标题、无选项乙/无 RoleProgress；确定 AccessByRole 仍 Disabled=false；入场 600ms 停稳后再 Advance200ms 像素仍变化（持续扫光）。
- 示例：`samples/mobile/demos.go::DatePickerDemo` 增 `DatePickerLoading(true)` 日期弹层；`demos_extra.go::DatePickerViewDemo` 增 loading 内嵌日期滚轮；`demos_more.go::PickerViewDemo` 增 `CascadePickerViewWith(...CascadeLoading(true))`，`CascadeDemo` 增 `CascaderViewWith(...CascadeLoading(true))` 的 Skeleton；对应注册 Description 全部同步。`go test ./samples/mobile -count=1` 通过（原 DatePicker/Cascade 交互测试无歧义）；重新用 GALLERY_MOBILE_SHOTS 渲染并目检 DatePicker/Cascader 页 Description 换行无裁切；无 golden 变更（mobile 固定8张 + 桌面1556张均未改）。
- 另用临时离屏图目检：DatePicker loading（390×320，标题/取消/淡化确定/SpinLoading）、CascadePicker loading（390×600，底部面板/禁用确定）、CascadeView Skeleton（390×400，Tabs + 4行）及 Cascader loading（390×600，保留可点确定）均正常。`api/ant-mobile.txt` 经 apidiff 重生（新增两个导出选项）并校验兼容；全量 `go test ./... -count=1`、静态门禁/lint/API/文档覆盖见本轮提交前日志。

### 45.4 仍保留 / 边界

- 本轮补的是 `loading bool` 与默认 SpinLoading：DatePicker/DatePickerView、CascadePicker/CascadePickerView 继承 Picker 的 SpinLoading 语义，Cascader/CascaderView 用 Skeleton；当时尚未暴露的可定制 `loadingContent` 已由 §46 关闭。loading 是静态切换选项（同 Round 33 PickerLoading），不是动态信号；Cascader 的 loading 头部确定不禁用是上游现状，不是遗漏。
## 46. Round 38：ant-mobile loadingContent 自定义加载内容（2026-12-26，goal round 38）

### 46.1 antd-mobile v5.43.0 对照

- `picker-view.d.ts` 的 `PickerViewProps` 与 `picker.d.ts` 的 `PickerProps` 都带 `loading?: boolean` 与 `loadingContent?: ReactNode`。`picker-view.js` 在 loading 时以 `.adm-picker-view-loading-content` 的居中 flex 容器承载 `loadingContent`，未传时其默认值为 `SpinLoading`；该容器填满原滚轮视图（240 高）。`picker.js` 把 Props 传给 PickerView，并只给头部确定加 loading 禁用与点击早退。本库 Round 33/37 已有默认 SpinLoading，但未暴露内容节点，是当时登记的遗留。
- `date-picker.d.ts` 的 `DatePickerProps` 与 `date-picker-view.d.ts` 的 `DatePickerViewProps` 分别从 PickerProps/PickerViewProps `Pick` 了 `loadingContent`；`cascade-picker.d.ts` 的 `CascadePickerProps = Omit<PickerProps,'columns'>`、`cascade-picker-view.d.ts` 的 `CascadePickerViewProps = Omit<PickerViewProps,'columns'>` 也随之继承。因此 DatePicker/DatePickerView 与滚轮型 CascadePicker/CascadePickerViewWith 要能把自定义 ReactNode 放进同一个居中 loading 容器。
- `cascader.d.ts`、`cascader-view.d.ts` 只有 `loading`，没有 `loadingContent`；列表型 loading 按上游固定显示 Tabs + 4 行动画 Skeleton，不接收自定义加载节点，本库保持该边界。

### 46.2 实现

- 三个 config 增加 `loadingContent func() ui.Element`。新增兼容导出：**`func PickerLoadingContent(content func() ui.Element) PickerOption`**、**`func DatePickerLoadingContent(content func() ui.Element) DatePickerOption`**、**`func CascadeLoadingContent(content func() ui.Element) CascadeOption`**。均对齐其他内容闭包使用 `func() ui.Element` 构建闭包惯例。
- `pickerLoadingView(tok, content)`（内嵌 PickerView 形态）与 `pickerLoadingBody(content)`（Picker 弹层头部下方）在 `content != nil` 时把 `content()` 放进原居中容器并取代默认 32×32 `SpinLoading`；nil 仍画默认 SpinLoading。容器尺寸、240 高主题背景、裁切、Grow/Shrink 与头部/按钮布局均不变。各 Picker 家族只在对应 `loading` 为真时走该分支，loading=false 或未传内容时完全不调用闭包（统一测试）。
- `DatePicker`/`DatePickerView` 用 `datePickerConfig.loadingContent`，`CascadePicker`/`CascadePickerViewWith` 用 `cascadeConfig.loadingContent`。弹层确定仍 40% 禁用、点击早退，取消仍可关闭；PickerView/DatePickerView/CascadePickerViewWith 仍隐藏滚轮。`CascadeLoadingContent` 对 `Cascader`/`CascaderViewWith` 按上游没有 `loadingContent` 而忽略：即使传入闭包，仍只显示 Skeleton 且不调用闭包。
- loadingContent 是静态（非信号）选项：调用方给出一个返单个 `ui.Element` 的构建闭包，只在构建 loading 区域时调用一次，内部布局/尺寸由调用方负责。默认 SpinLoading 不变，不存在运行时切换 loading 的额外信号接口。

### 46.3 测试、示例与证据

- `ant-mobile/uiux_picker_family_loading_test.go` 追加四组（含子测试）：
  - `TestPickerLoadingContent`：PickerView 自定义文本落在 (195,120) 中心且滚轮甲/乙消失、闭包调用 1 次、无 RoleProgress（默认 Spin 被替换）；Picker 保留标题与“加载时段中”自定义文本、确定仍禁用且滚轮隐藏。
  - `TestDatePickerLoadingContent`：DatePicker 保留标题/自定义文本、无“12”、确定仍 Disabled、无 SpinLoading；DatePickerView 自定义文本中心 (195,120)、无滚轮。
  - `TestCascadeLoadingContent`：CascadePicker 保留标题/无级联标签/确定 Disabled、自定义文本可见；CascadePickerViewWith 自定义文本中心 (195,120)、无滚轮；CascaderViewWith 忽略内容，闭包调用 0 次、仍 Skeleton、不显示自定义文本与列表选项。
  - `TestLoadingContentNotCalledWhenNotLoading`：同一闭包传给 Picker/DatePickerView/CascadePickerViewWith 且 loading=false 时调用 0 次、“不应出现”不进入文本树。
- 示例：`samples/mobile/demos_more.go::PickerViewDemo` 的 PickerView loading 用 `PickerLoadingContent` 显示「正在加载选项…」，CascadePickerViewWith loading 用 `CascadeLoadingContent` 显示「正在加载地区…」；`demos_extra.go::DatePickerViewDemo` 的加载态改用 `DatePickerLoadingContent` 显示「正在加载日期…」。三处注册 Description 同步，`go test ./samples/mobile -count=1`、`go test ./ant-mobile -count=1` 通过（日志 `.audit/r42-*`）。DatePicker/CascadeDemo 的默认 SpinLoading/Skeleton 示例保留，默认行为由测试固定。
- `api/ant-mobile.txt` 经 apidiff 重生（新增三个导出选项）并校验兼容；`go test ./tools/docsite -run '^TestSamplesCoverExportedAPI$'` 及全量测试/静态门禁见本轮提交前日志。无 golden 变更（mobile 固定 8 张、桌面 1556 张均未变）。

### 46.4 仍保留 / 边界

- 自定义内容只替换 loading 容器中的默认 SpinLoading；容器仍由组件控制，内容尺寸与内部布局由调用方负责。loadingContent 为静态构建闭包而非动态信号；Cascader/CascaderView 按上游无 loadingContent，传入会被忽略并继续 Skeleton（不是遗漏）。loading bool 的静态切换、Cascader loading 头部确定不禁用等 Round 37 边界不变。
- Notification 容器 600ms/200ms delay、Menu 几何过渡、ReduceMotion 引擎边界、MyGo ghost 退场内容子树、success.strokeColor（上游仅 string）、Progress 数值/数组 size（已由 §47 关闭）与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 47. Round 39：Progress 数值/数组 size 与圆环几何校正（2026-12-26，goal round 39）

### 47.1 antd 6.7.2 / rc-progress 1.1.0 对照

- `es/progress/progress.d.ts` 的 `size?: number | [number | string, number] | ProgressSize | { width?: number; height?: number }`；`utils.js getSize`：Line 的数值给出 `[width,height]=[size,size]`，数组/对象缺 width 时为 `-1`（Line.js 用 `width>0 ? width : '100%'` 回落到整行），height 缺省 8；Steps 的数值给出每段 `size×size`，数组/对象 width 缺省 14、height 缺省 8，随后 `width *= steps` 只用于总量、每段宽仍是数组 width；Circle 数值即正方形直径（数组分支在 `progress.js` 被 warning 明确标为不接受，故本库按用法约束忽略）。
- Line/Steps 的数值/数组尺寸只改变线体：进度百分比字号仍为 14（Small 12），success/error 徽标不跟 size 缩放。Circle 不同：`Circle.js` 中心 `fontSize = width×0.15+6`，`width<=20` 时 `smallCircle` 隐藏全部 children（真实 DOM 另包 Tooltip）。本库本轮复用同一公式并把字号取整以保持 DirectWrite 清晰；≤20 隐藏中心文字/状态图标，但未另包 Tooltip（边界）。
- **Round 31 的线宽结论纠误**：`Circle.js` 传 `strokeWidth = max(3/width×100, 6)` 是 rc-progress 100 单位 viewBox 中的单位，不是 CSS 像素；经 `viewBox 100 → 直径 width` 缩放后实际线宽为 `max(3, width×0.06)` DIP。旧实现固定 6 DIP，因此默认 120 应约 7.2（旧6）、Small 60 应约3.6（旧6）；紧凑档同时受影响（默认直径 90：5.4、Small 45：3）。本轮改为统一公式，默认/紧凑与数值尺寸使用同一几何来源。

### 47.2 实现

- `progressConfig` 新增 `sizeDIP/sizeDIPSet`（数值尺寸）与 `sizeWidth/sizeHeight/sizePairSet`（数组/对象等价对）。新增兼容导出：**`func ProgressSizeDIP(dip float32) ProgressOption`**（antd `size` 数值；Line 总宽+高、Steps 每段宽+高、Circle 直径）与 **`func ProgressSizePairDIP(width, height float32) ProgressOption`**（[width,height]/对象宽高；Line 总宽和轨道高、Steps 每段宽和段高；Circle 忽略）。三个尺寸入口共用槽，后调用的 `ProgressSize` / `ProgressSizeDIP` / `ProgressSizePairDIP` 覆盖前一个；dip≤0 清除数值并恢复默认，Pair 的 0 表示该维沿用默认或 `ProgressHeight`。`ProgressHeight` 仍是主题单位，数组/数值显式 height 优先于它。宽度只收数值，不支持 antd 数组中允许的百分比/CSS 字符串。
- Line：数值/数组 height>0 直接覆盖 `h`（DIP）；数值同时固定外框宽与连续轨道宽，数组 width>0 固定连续 Line 的外层 body 宽（center/outer、inner、普通三种排列都套用），width≤0 时保持原 100%/Fill 宽度。Steps：数值让每段 `Width/Height` 都等于 size；Pair width>0 改每段宽、width≤0 用默认 14 DIP，height>0 覆盖段高（Small/ProgressHeight 回退按上）。
- Circle：`progressCircleDiameter` 取数值 DIP（优先）或预设直径（Small=60 单位、默认=120，仍由 `t.Space` 随密度缩放）；`progressCircleStrokeDIP` 用 `clamp(max(3,D×.06), ≤D)`；`progressCircleFontDIP` 取整 `D×.15+6`，中心文字与现有状态图标（原先与文字同大小）共用此字号缩放，标准 24/15 与既有值一致，紧凑默认 22→20、Small 14→13。窄于等于 20 的圆环不再建中心文字/图标。`ProgressSizePairDIP` 对 Circle 不生效（按上游用法 warning 忽略），也不改变 Circle 的默认/预设/数值几何。
- 示例 `samples/feedback/demo.go::ProgressDemo` 末尾新增「自定义尺寸：ProgressSizeDIP / ProgressSizePairDIP」：96 DIP 的 64% 圆环、220×12 线形 56% 与每段12 DIP 的六段 Steps 60%；Description 同步。页高 576→704。

### 47.3 测试、示例与证据

- 新增 `ant/uiux_progress_size_dip_test.go` 三组（package ant_test）：
  - `TestUIUXProgressSizeDIPLine`：`ProgressSizeDIP(44)` 的 50% 填充实测22×44；`ProgressSizePairDIP(160,12)` 为80×12；数值44与 Pair(44,44)逐像素一致。Pair(0,16)+调用方 Fill=240→50%填充120×16，并与 `ProgressHeight(4)`（4单位=16px）逐像素一致；显式 Pair height12 覆盖 ProgressHeight(5)=20，Pair height=0 回退20；数值44也覆盖 ProgressHeight(5)。
  - `TestUIUXProgressSizeDIPSteps`：数值16→首段16×16；Pair(20,6)→20×6；Pair(0,10)→14×10；Small 后传数值16→16×16，数值16后传 Small→2×8，验证覆盖顺序。
  - `TestUIUXProgressSizeDIPCircle`：默认120 与数值120、Small60 与数值60逐像素一致（覆盖渐变/Steps/Success 既有路径）；默认 50% 红弧的实红线宽扫描=7，D44=3、D200=12，44/200 上下跨度各为44/200；200 中心文字大于默认；Pair 用于 Circle 与默认整图一致；D20 无「50%」文字；紧凑默认=数值90 且直径90（30单位×Spacing3）。
- 重拍并逐张目检 `feedback-04-{light,dark}-{standard,compact}.png`（480×576→480×704）与 `feedback-05`、`feedback-28` 的 8 张 480×360（圆环线宽/中心字号变化）；亮暗和标准/紧凑下新行文字不裁切、96 圆环不压右列、Pair 线未溢出、Steps 六段+外置百分比正常。`go test ./samples -run '^TestControlScreenshots$' -count=1` 通过；本轮 golden 共更新12张，基线总数仍1556。
- `api/ant.txt` 经 apidiff 重生（新增两个导出选项）并校验兼容；`go test ./ant -count=1`、静态门禁/lint/API/文档覆盖及全量 `go test ./... -count=1` 见本轮提交前日志。

### 47.4 仍保留 / 边界

- `ProgressSizeDIP` / `ProgressSizePairDIP` 是构造期静态选项而非信号；未实现 responsive `size` 或字符串宽度；Circle 按上游用法 warning 忽略 Pair（antd 实际代码仍能算出数值，但明确不支持数组/对象）。Circle 的 ≤20 直径隐藏文字但没有上游的 Tooltip 包装。中心状态图标的 antd 1.1667em 字号倍率已由 §51 关闭；其更早的“与文字同尺寸”边界不再成立。
- `success.strokeColor` 只是实色 string，无渐变对象接口；不实现 gapDegree/dashboard、成功弧/Steps 渐变；`ProgressValue` 的300ms宽度/弧长/颜色过渡和所有其它既有未变。Notification 容器 600ms/200ms delay、Menu padding/icon margin/font-size 几何过渡（inline SubMenu 展开/收起高度+透明度已由 §48 关闭，标题箭头翻转已由 §49 关闭）、ReduceMotion 引擎边界、MyGo ghost 退场内容子树与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 48. Round 40：Sidebar inline SubMenu 展开/收起高度与透明度动效（2026-12-26，goal round 40）

### 48.1 antd 6.7.2 对照

- `es/style/motion/collapse.js` 的 `.ant-motion-collapse` 为 `overflow:hidden; transition: height 200ms cubic-bezier(.645,.045,.355,1), opacity 200ms ... !important`——即 `motionDurationMid` + `motionEaseInOut`。`es/menu/style/index.js:538` 的 Menu style hook 把 `genCollapseMotion(menuToken)` 与 slide-up/slide-down/zoom-big 一起注册，供 rc-menu inline SubMenu 的 collapse motion 使用。antd 展开与收起都做 height+opacity，不是硬切。
- 本库 `ant/sidebar.go::SidebarSection` 的可折叠分区对应 antd inline SubMenu（分区标题是 submenu-title，子项缩进每层 +24px）。Round 34 已补标题/条目 300ms 颜色，但子项区仍是 `Hidden(!open)`：点击后整块跳出/消失，且旧注释明确“收起后保留挂载以维持子项状态”。本轮补高度+透明度并保留这个状态语义；**不**改成会重建子树的 `ui.Show`。
- `SidebarSectionCollapsible` 与受控 `SidebarSectionOpen` 共用该 body，所以两者同时获得动画。Menu 的 padding / icon margin/font-size 几何过渡（不同项）和标题箭头的旋转仍未做，不冒充已做。

### 48.2 实现

- 子项区仍是构建期一次建好、跨开合一直挂载的持久子树：外层 `body` 的 `.Hidden(!bodyShown)` 只在收起动画完成后隐藏；内层 `inner := ui.Column().Width(Fill)` 持有原 `fn()`，其自然高度 `inner.Size().Get().Height` 不受外层裁切影响。`body` 自身 `Width(Fill), Overflow(Clip)` 仍保持原静态几何。
- 高度用显式 `height := ui.NewAnimated(0, internal.MotionMid())`；`ui.Watch` 跟踪 `ready/open/inner.Size()` 目标，按 `height.Set` 走 200ms EaseAntdInOut。由 `.Height(func() s.Length {...})` 绑定：`ready` 前返回 `s.Auto`；之后返回 `s.Px(height.Get())`（`Px(0)` 是显式零高，`Length(0)` 会被当未设置→Auto，不能用）。Opacity 仍是 `s.Opacity(open?1:0)` + `ui.Animate(&ui.Transition{Animation: motion, Opacity:true})`，两者同长同曲线并发。
- **初始受控展开不做入场动画**：受控示例从 open=true 起画，首帧 `ready=false` 用 Auto 一次排到自然全高；`c.Post` 一帧后把 `ready=true`。初始收起则在同一 Post 把起点显式 prime 成 `Jump(0)`；初始展开/首次测得的自然高度走 `Jump(next)`，不播放过渡。此后用户点击的每次开合走 Set 过渡。该分离修复了曾产生的错误：nav-08/12/18/22 的受控初始展开被当入场动画，截图落在中段（16 张 golden 假失败），最终 1556 张保持原基线。
- 嵌套分区：父级仍展开且高度已 `Settled()` 时，内层 SubMenu 展开使 `inner.Size` 变化应像 CSS auto 高度一样即时跟随，使用 `Jump(next)`；父级自身的 open↔closed 切换才走 Set。此改动让嵌套展开不再重跑父级 200ms，测试 24 帧窗口内完成。
- 收起：`ui.Watch(open.Get)` 关闭时用 `c.After(motion.Duration, …)` 在 200ms 后置 `bodyShown=false`（Hidden）；期间子项仍挂载并放到文本/无障碍树供渐隐。重新打开立即取消旧 hideTimer；`ui.OnCleanup` 取消待执行定时器。`c.Preferences().ReduceMotion` 为真时 delay=0，且 Animated 引擎本身直接到目标，即无高度中间态、立即 Hidden。

### 48.3 测试、示例与证据

- 新增 `ant/uiux_menu_submenu_motion_test.go` 四组（package ant_test）：
  - `TestUIUXSidebarSubmenuExpandCollapseMotion`：320×400 侧栏，两子项下固定「底部条目」Y=44。点击展开后底部条目进入124（两行×40=80px）；记录到多个中间高度（首可见步44→44.887→46.865→…→123.897→124），首步0.89、峰值16.83，验证不是线性硬切并符合 MotionMid 的 EaseAntdInOut 曲线（测量帧后再起步）。收起 124→123.112→121.135→…→44.103→Hidden 回44，中间帧仍有子项文本供渐隐，Hidden 后 `HasText("收件箱")==false`、停稳后 `Animating()==false`。
  - `TestUIUXSidebarSubmenuMotionKeepsNestedState`：外层（受控）内嵌 `SidebarSectionCollapsible` 内层；展开内层→收起外层→重新展开外层，24帧 settle 后「深层条目」仍可见，证明未用 ui.Show 重建。
  - `TestUIUXSidebarSubmenuMotionReduceMotion`：先预悬停并等完颜色过渡隔离 MyGo 颜色边界；点击展开后4帧内无中间高度，底部条目直接44→84，收起3帧内 Hidden 且回44，不等待200ms。
  - `TestUIUXSidebarSubmenuMotionQuickReopenCancelsHide`：展开→收起→48ms内重新展开，停稳并 `Advance(300ms)` 后仍 open 且显示「收件箱」，验证旧 hideTimer 被取消。
- 临时离屏预览（ignored `.audit/r44-submenu-preview`，已删除临时测试）目检 collapsed / opening-mid / open / closing-mid / closed：展开中段文字按高度裁切、渐显且不溢出边缘；收起中段只留半透明内容；箭头与条目终态无误。临时预览测试已删除。
- 影响：`go test ./ant -count=1`、`go test ./samples -run '^TestControlScreenshots$' -count=1` 通过；最终无 golden 变化（1556）、无导出 API 变化；静态门禁/lint/API/文档覆盖与全量 `go test ./... -count=1` 见本轮提交前日志。

### 48.4 仍保留 / 边界

- 展开/收起 body 保有 200ms 高度+透明度；首个用户展开在测量帧后起步约1帧。嵌套父级已经停稳时子展开即时跟随；若父级子展开同时发生，父目标仍可能继续用 Set 延伸动画（罕见），但终态正确。持久挂载的隐藏 inner 会占少量节点/内存，是保留嵌套状态的必要代价。
- Menu padding/icon margin/font-size 几何过渡仍缺；SubMenu 标题箭头翻转已由 §49 关闭、Alert 精确退场已由 §52 关闭。Notification 600ms/200ms 容器高度、ReduceMotion 引擎对颜色等其它属性边界、MyGo ghost 退场内容子树与逐控件“交互 / 精致感”仍属旧 backlog。整体 goal 保持 active。

## 49. Round 41：Sidebar SubMenu 标题箭头纵向翻转动效（2026-12-26，goal round 41）

### 49.1 antd 6.7.2 对照

- `es/menu/style/index.js:68-107,315-333`：inline SubMenu 箭头是两个伪元素笔画 `.ant-menu-submenu-arrow::before/::after`。收起时伪元素各 `rotate(±45deg)` 拼成 ↓；`.ant-menu-submenu-open ... > .ant-menu-submenu-arrow` 时两条各换到 `rotate(∓45deg)` 并拼成 ↑，容器同时 `translateY(-menuArrowSize×0.2)`。箭头/笔画 `transform` 与 `opacity` transition 均 300ms，笔画 transform 用 `motionEaseInOut`。这是**两条斜线各转90°、视觉上箭头由∨合拢为横线再张成∧**的纵向翻转，不是把整只箭头平面旋转180°；其间也无渐隐换图标。
- 本库 Round 40 已补 inline SubMenu 内容区 200ms height+opacity，但标题右侧箭头仍 `ui.Show(isOpen, Icon(Up), Icon(Down))`：展开/收起瞬间换图标，无过渡。本轮补上 300ms 翻转，同时保持既有 Up/Down 终态（两头像素不变，golden 不变）。

### 49.2 实现

- `ant/sidebar.go::SidebarSection` 在标题构建前创建 `arrowFlip := ui.NewAnimated(1, internal.MotionSlow())`（300ms EaseAntdInOut）与 `lastOpen := open.Peek()`。`ui.Watch(open.Get, …)` 仅在值改变时执行：`arrowFlip.Jump(-arrowFlip.Peek())`，再 `arrowFlip.Set(1)`。触发器与 `ui.Show(isOpen, Up, Down)` 在同一 open 改动里切到目标图标；ScaleY 负值让目标图标先呈现上一朝向，随后纵向展开到恒等 ScaleY=1。收起时同理从 Up 镜像（ScaleY=-1）翻回 Down。终态 `arrowFlip=1`，所以 Up/Down 图标像素与 Round40 完全相同。快速反向时以当前 ScaleY 镜像接续，不重置为固定-1（中途视觉连续）。
- 图标外层 `ui.Box().Style(Width/Height t.Space(3), s.ScaleY(func() float32 { return arrowFlip.Get() }))`；保留原 Up/Down 的 `IconSizeDIP(t.Space(3))` 与 `TextTertiary` 色。`reduceMotion` 时 Animated.Set 直接到1，初始 `arrowFlip=1` 为恒等 ScaleY、无入场动画。中途 ScaleY 经过0时箭头合拢为一条横向细线，对应 antd 两笔画合拢的中间形态。
- 只改图标动效，不修改逻辑 Expanded/aria、颜色 hover、高度/透明度、嵌套 body 状态；不新增导出 API。未复刻 antd 的 -2px 容器位移和伪元素各自 CSS transform/anti-alias 路径（本库用等价 ScaleY，终态旧图标保留）；这是表现近似边界。

### 49.3 测试、示例与证据

- `ant/uiux_menu_submenu_motion_test.go` 追加 `TestUIUXSidebarSubmenuArrowFlipMotion`：空子项、程序改 open、无 hover 干扰，仅看标题箭头。初始不 Animating；展开后 96ms 中段图与收起/展开终态均不逐像素相同，300ms 级别停稳后与收起终态不同；收起 96ms 中段也不同，停稳后整图逐像素==初始 Down 图（恒等 ScaleY 还原）。同时验证切换确实创建动画而不仅是颜色/高度。
- 既有 `TestUIUXSidebarSubmenuExpandCollapseMotion` 的收起断言改为：内容200ms Hidden 后再等箭头300ms停稳（`menuSubmenuWaitUntil` 12帧），说明箭头比内容晚100ms结束；其余嵌套/ReduceMotion/快速重开三组分项测试通过。
- 临时离屏预览 `.audit/r45-arrow-preview`：closed、open-80ms（仍近向下）、open-160ms（两笔画合拢成横向细线）、open-240ms（向上）、opened；目检后已删除临时预览测试。`go test ./ant -count=1`、`go test ./samples -run '^TestControlScreenshots$' -count=1` 通过；golden 仍1556，无 API 基线变化。

### 49.4 仍保留 / 边界

- SubMenu 标题箭头翻转已补（ScaleY 等价纵向折叠，300ms EaseAntdInOut；不复刻 -2px 位移与两条伪元素笔画各自 transform）。Menu padding/icon margin/font-size 几何过渡仍未做；Notification 600ms 容器高度、ReduceMotion 引擎对颜色等其它属性边界、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”仍是旧 backlog；Alert 精确退场已由 §52 关闭。整体 goal 保持 active。

## 50. Round 42：BorderBeam 旋转流光描边（2026-12-26，goal round 42）

### 50.1 背景与设计

- `ant/feedback_more.go::BorderBeam` 是本库自建的装饰控件（非 antd 组件），示例页一直称「渐变流光描边」，但旧 godoc 明写「简化：静态渐变，未做旋转动画」，旧 `TestBorderBeamRenders` 还断言 `FrameRequested()==false`。这正对应用户强调的“控件周围一圈边框动画”与精致感：主色→成功→警告的三色 conic 边框是静态的，没有“流”的感觉。
- 无 antd 上游规格可抄，本轮自定**每 3 秒线性顺时针转一整圈、无限循环**：原有渐变 stops 与主题语义色不变（0 primary accent / .35 success / .7 warning / 1 primary accent），不改内外层尺寸、描边宽度、圆角、内容布局。`ReduceMotion` 时完全退回此前的静态 conic（角度0），不创建循环、不请求帧。

### 50.2 实现

- 新增包内 `borderBeamPeriod = 3 * time.Second`，把原内联 Stops 提成 `stops` 切片复用。`BorderBeam` 的 `attrs`（Padding half line、Radius、BorderWidth/Color）不变。
- `!ui.Untrack(c.Preferences).ReduceMotion` 时：`turn := ui.Loop(borderBeamPeriod, ui.Linear)`（自带 RepeatForever 的 0→1 相位），通过 `style.Dynamic(func() style.Attr { return ui.BorderGradient(ui.ConicGradient{Stops: stops, Angle: turn.Get() * 360}) })` 每帧更新边框渐变的 conic 起点角；动态只重算该盒的边框样式，不重建子内容、不改布局。角度随相位递增，色段绕整圈顺时针移动。
- ReduceMotion 时仍走原来的 `ui.BorderGradient(ui.ConicGradient{Stops: stops})`（Angle 0），没有 `ui.Loop`、没有额外样式绑定。无新导出 API、无 API 基线变化。
- `samples/display/demo.go` 两条注册 Description 都更新为“旋转的渐变流光边框”，独立示例正文改“渐变每 3 秒旋转一圈”，保留颜色语义说明；另一示例页卡片/说明不变。

### 50.3 测试、示例与证据

- 更新 `ant/feedback_more_test.go::TestBorderBeamRenders`：初始仍渲染内容，且第一帧后 `FrameRequested()==true`（旧断言相反）；`Advance(750ms)+Frame` 后整图与初始不同（色段旋转四分之一圈）；再 `Advance(2250ms)+Frame` 仍请求帧（无限循环）。新建 Tester 并 `SetReduceMotion(true)` 后：不请求动画帧，`Advance(750ms)+Frame` 整图逐像素保持不变。
- 临时离屏预览（ignored `.audit/r46-borderbeam-preview`，临时测试已删除）保存并目检 `t750ms/t1500ms/t2250ms/t3000ms`：色段沿边框依次移动，四边颜色按主色/成功/警告循环；圆角处描边连续、无缺口，内层白底/内容不变。预览帧相对初帧仅边框像素变化（约880像素），内容与布局不动。
- 持续动画登记：`samples/typography/typography_test.go` 的 `infiniteMotion` 增加 `Display/锚点、瀑布流与边框流光`、`Display/渐变流光描边`；`samples/golden_test.go` 的 `animated` 与 `samples/animated_test.go` 的 `endlessAnimations` 同步登记中文 `数据展示/...` 同名两例。三处都是明确原因注释的单项白名单，不将“持续请求帧”检查放宽到其它示例。
- 预期 golden 更新：`display-15-{light,dark}-{standard,compact}.png`（“锚点、瀑布流与边框流光”内嵌 BorderBeam）与 `display-58-{light,dark}-{standard,compact}.png`（“渐变流光描边”独立页，同时改了示例正文）共8张；亮/暗标准紧凑目检，正文新句完整换行不裁切，边框色段位置因动画相位不同于旧静态图。`go test ./samples -run '^TestControlScreenshots$' -count=1` 通过，总数仍1556，无其它示例变化。

### 50.4 仍保留 / 边界

- BorderBeam 仍是自建装饰非 antd 规格：3s/线性的周期与方向是本轮自定设计，不是 antd token；只旋转整圈 conic 渐变，不做多段拖尾、发光模糊、每段不同速度或方向/速度选项。`ReduceMotion` 保留原静态外观；主题/密度切换仍按既有重建机制。每帧经动态样式重算边框渐变角度，会比较整盒样式但不重建布局/子树；没有独立的 per-frame Painter 优化（实测只改边框像素）。
- Notification 600ms/200ms 列表容器高度、Menu padding/icon margin/font-size 几何过渡、ReduceMotion 引擎对颜色等其它属性边界、MyGo ghost 退场内容子树及逐控件“交互 / 精致感”仍是旧 backlog；Alert 精确退场已由 §52 关闭；整体 goal 保持 active。

## 51. Round 43：Progress Circle 状态图标按 antd fontSize/fontSizeSM 比例（2026-12-26，goal round 43）

### 51.1 对照与缺口

- Round 39 把 Circle 中心文字与状态图标都按 `width×0.15+6` 缩放，并在 §47.4 登记后者仍是“与文字同字号”的边界。antd 6.7.2 `progress/style/index.js:275` 定义 `circleIconFontSize: token.fontSize / token.fontSizeSM em`，圆形 indicator 中 icon 才用这个倍率（`fontSize: token.circleIconFontSize`，同文件 `circleIconFontSize` 应用处）；text 仍是 `1em`。默认 fontSize=14/fontSizeSM=12，所以中心字号24时状态图标28 DIP（不是24）；Small 字号15时17.5 DIP（不是15）。
- 此前本库默认 120 圆成功/失败图标请求24 DIP（实测外接框20×16），Small 请求15 DIP（11×10）；图标相对圆环偏小约14%。线形 state badge 的字号/徽标（默认14/Small12）不受影响，本轮只改 Circle 的状态图标。

### 51.2 实现

- `ant/feedback.go::progressCircleIconSize` 改为 `font := progressCircleFontDIP(diameter) ; font × t.FontSize / internal.MinFont(12)`（t.FontSize<=0 回退14，避免除零/缺省）。默认 24×14/12=28 → 实测外接框22×18；Small 15×14/12=17.5 → 实测14×12；紧凑/自定义直径随之按同一倍率缩放（紧凑默认字体20、t.FontSize13 →21.67）。`progressCircleText` 仍用原 `progressCircleFontDIP` 不改。线形徽标与 Steps 不受影响。
- 没有新增导出 API。`ProgressSize` 的 godoc 里旧的“状态图标15px”说明同步改为 14/12 倍率与默认/Small 请求尺寸；`ProgressSizeDIP` 文档说明文字按 D×.15+6、图标再乘字体小号比例。

### 51.3 测试与证据

- `ant/uiux_progress_size_test.go::TestUIUXProgressSizeStatusIcons` 的 Circle 子测由“Small 比默认小”升级为精确像素外接框：默认 `(69,71)-(91,89)` 即22×18；Small `(43,44)-(57,56)` 即14×12（此前分别是20×16与11×10）。线形 badge 仍14/12。
- `TestUIUXProgressSizeCircle`（120/60直径与文字）、`TestUIUXProgressSizeDIPCircle`（数值/预设/紧凑/渐变等路径）及 `go test ./ant -count=1` 全通过。只更新 `feedback-05-{light,dark}-{standard,compact}.png` 4张：成功勾/失败叉变大但未超出圆轨、不挤压中心；目检亮暗标准/紧凑无裁切，生成后 `TestControlScreenshots` 通过，总数仍1556。无其它示例/文档文句变化。
- `api/ant.txt` 无变化（未增导出）；全量 `go test ./... -count=1` 与静态门禁/lint/API/文档覆盖见本轮提交前日志。

### 51.4 仍保留 / 边界

- MyGo Theme 无独立 fontSizeSM 字段，本库以 `internal.MinFont(12)` 为小号基准，compact t.FontSize=13 得到13/12倍率；antd compact 算法下的小号字号亦是12，故标准档精确对齐。图标先使用取整后的字号再乘倍率（避免非整数字体栅格化），自定义直径与 antd 的分数 em 可能有 <1px 的取整差。无 Tooltip、gapDegree/dashboard、成功/Steps 渐变等旧边界不变；Notification 容器高度、Menu padding/icon margin/font-size、ReduceMotion 引擎与 MyGo ghost 等旧 backlog 仍保持 active；Alert 精确退场已由 §52 关闭。

## 52. Round 44：Alert 关闭退场同步收束上下内边距（2026-12-26，goal round 44）

### 52.1 对照与缺口

- antd 6.7.2 `es/alert/style/index.js:78-89`：`.ant-alert-motion-leave` 的 transition 同时含 `max-height`、`opacity`、`padding-top`、`padding-bottom`、`margin-bottom`（300ms，`cubic-bezier(.78,.14,.15,.86)`）；`-leave-active` 对应 `maxHeight:0; marginBottom:0; paddingTop:0; paddingBottom:0; opacity:0`。`Alert.js:201-205` 的 `onLeaveStart` 用实测 `node.offsetHeight` 写 max-height；点击关闭时 `setClosed(true)` 与调用 `onClose` 同刻，Alert 自身的 CSSMotion 继续播退场（父组件同刻卸载才会截断）。另核对：`style/index.js` 基础 Alert 没有通用 `margin-bottom`，8px 只属于 `&-with-description .&-title`（`marginXS`，同文件98-103），banner 还显式归0，因此不能给 Alert 外盒补不存在的 margin。
- §37.1 已确认旧实现有 300ms 高度（MyGo 的 Collapse）+透明度退场。本轮探针进一步量到：关闭后标题 y 停在 33.00，直到被盒子从下方裁掉，因为上下内边距不在 Collapse 里。先尝试保留 `style.Exit(Collapse, Opacity)`、再给 Row 绑 `ui.Animated` 的上下内边距，逐帧轨迹与旧实现相同（退出影子不重跑这段动态样式）；故改为原地 live 动画、退场结束再移除节点。

### 52.2 实现

- `ant/feedback.go::Alert` 新增局部 `alertMotion = ui.Animation{Duration:300ms, Ease: internal.EaseInOutCirc}`（非导出）。顶部按原规则算 `padV,padH`（8/12 常规，20/24 with-description）。保留 `visible`，新增 `closing := ui.NewSignal(false)` 与 `padVAnim := ui.NewAnimated(padV, alertMotion)`；`ui.OnCleanup` 取消 `closeTimer`。
- Row 样式：`style.Dynamic` 返回 `style.Padding(padVAnim.Get(), padH)`（高度退场同时收束 padding-top/bottom，左右内边距不变）；另一个 Dynamic 在 closing 时返回 `Collapse(true)+Opacity(0)`，否则 `Collapse(false)+Opacity(1)`；`ui.Animate(&ui.Transition{Animation: alertMotion, Opacity:true})` 让这次 live 样式变更同时走 Collapse 与 Opacity 的 300ms EaseInOutCirc 轨道。`el.AccessHidden(closing)` 让退场当帧立即从无障碍树隐藏（仍绘制，Tester.Find 仍可读布局）。
- 关闭按钮：先 `if closing.Peek() { return }` 防重复；非 ReduceMotion 时 `closing.Set(true); padVAnim.Set(0)`，并用 `c.After(300ms, func(){ visible.Set(false) })` 在退场结束后才移出 `ui.Show` 分支；ReduceMotion 直接 `visible.Set(false)`，不建退场帧、不加 timer。`AlertOnClose` 仍点击当刻调用（同 antd），且只调用一次。
- 示例：`samples/feedback/demo.go` 的 `AlertDescDemo` / `AlertNoIconCloseDemo` 原先在 `AlertOnClose` 里立刻 `hidden.Set(true)`，会在同一事件里从父级卸载 Alert 而截断任何退场。改为 `c.After(300ms, func(){ hidden.Set(true) })`（后者补 `c := ui.Current()`），让占位文案在自身退场结束后出现。没有新增导出 API，无 API 基线变化。

### 52.3 测试、证据

- 新增 `ant/uiux_alert_exit_motion_test.go` 三组。`TestUIUXAlertCloseExitMotion`：8px Gap 的上下两条 Alert，点击关闭后同帧 `tt.Access()` 无标题、`HasText` 仍真、`FrameRequested` true，标题 y 开始低于 33.00；在 Tester 48ms 一档的帧序列中找到标题 y≤29.00 且下方提示 y≤57.48 的中间帧（仍在请求帧）；在途重复点关闭不重复回调；结束时提示移除、无剩余帧请求、下方提示停在 41.00、onClose 恰一次。`TestUIUXAlertCloseExitDescriptionPadding`：with-description 标题 45.00、描述 74.12，退场中间帧二者一起上移≥10px（20px 上内边距收束）且仍在绘制；结束后只剩 下方提示（y=33.00）。`TestUIUXAlertCloseReduceMotion`：SetReduceMotion(true) 后点击立即移除、不请求帧、onClose 一次。
- 更新 `ant/feedback_test.go::TestAlertVariantsAndClose`：点击后 300ms 内仍要求文本存在，`Advance(300ms)` 后才断言消失（旧断言依赖立即移除）。
- `go test ./ant -count=1` 通过。改动只影响关闭后的帧，初始渲染与旧实现逐像素一致：`go test ./samples -run '^TestControlScreenshots$' -count=1` 通过、golden 总数仍1556、无新 golden 变化（未重拍任何图）。离屏日志/预览 `.audit/r48-alert-*` 显示默认标题 33.00→32.91→31.81→26.52→25.22；description 标题 45→28.79、描述 74.12→57.91；下方条目 77.48→…→41.00。静态门禁/lint/API 兼容/文档覆盖与 `go test ./... -count=1` 见收尾日志。
- 新增 `samples/feedback/alert_close_motion_test.go::TestAlertDemoCloseExitMotion`（with-description / no-icon-close 两子测）：点击关闭的同帧 Alert 仍在绘制并请求帧、100ms 时仍未移除、最终切到「提示已关闭」且不再请求帧，验证两个示例的延后卸载确实保住整段退场。

### 52.4 仍保留 / 边界

- 未做不存在的通用 margin-bottom 动画：antd 基础 Alert 为 0；with-description 的标题 margin-bottom 8px 也不在 `-leave-active` 的命中范围（该规则只作用根 Alert 的 padding/margin）。高度用 MyGo Collapse按比例裁切，而非把实测 max-height 写成固定像素；视觉时序同为 300ms EaseInOutCirc，padding 用 `ui.Animated` 显式驱动，同曲线同起止。
- 若调用方在 `AlertOnClose` 里同步卸载 Alert（或祖先），退场仍会被截断——这是调用方生命周期，当前没有 `AlertAfterClose` 可等（本轮未新增 API）；本库两个示例已改为延后 300ms 切换占位。`AlertOnClose` 当刻调用（同 antd）。
- Menu padding/icon margin/font-size 几何过渡、Notification 600ms/200ms 列表容器高度、ReduceMotion 引擎对颜色等其它属性边界、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”仍是旧 backlog；整体 goal 保持 active。

## 53. Round 45：Mentions 候选行背景色 300ms ease 过渡（2026-12-26，goal round 45）

### 53.1 对照与缺口

- antd 6.7.2 `mentions/style/index.js:54-68`：`.ant-mentions-dropdown-menu-item` 声明 `transition: background-color ${motionDurationSlow} ease`（300ms、CSS `ease`）。`&:hover` 用 `controlItemBgHover`；`&-selected` 也取 `controlItemBgHover`。
- 本库之前只有 `style.Dynamic` 在 active 与 hover 间直接切换 `SelectionBg(t)` / `internal.FillSecondary(t)`，没有 `ui.Transition`：↑/↓ 移动键盘高亮或鼠标悬停候选行都硬切背景（读源码可确认没有过渡属性）。加过渡后的像素探针记录见 §53.3。本轮把它补齐。

### 53.2 实现

- `ant/feedback_more.go::Mentions` 的候选项 `ui.ButtonBase().Style(...)` 增加 `ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseCSS}, Colors: true})`，位于 `style.Dynamic` 之前；其它字样/高度/圆角/内边距与 active 判定不变。`Colors` 覆盖变化的背景色（该项不改变文字/边框色，和只写 `background-color` 的 CSS 过渡等价）。
- 键盘高亮切换（`activeIdx`）与鼠标悬停（`style.Hover`）都会走同一 live 样式变化，因此分别得到 300ms `EaseCSS` 插值；高亮语义本身仍即时更新（无障碍状态不等动画）。无新增导出 API。

### 53.3 测试、证据

- 新增 `ant/uiux_mentions_motion_test.go::TestUIUXMentionsOptionColorTransition`：输入 `@张` 打开候选并等入场停稳；首项选中底与次项普通底必须不同。`KeyDown` 后 `FrameRequested` 为 true，原高亮项在按键首帧即非起/终态，48ms 后仍为另一个中间色且继续请求帧；再 300ms 回 `plain` 底色、新 active 项到 `activeColor`、无帧请求。随后 `Hover("张三")` 同样验证 `FrameRequested`、48ms 中间态和 300ms 稳定 hover 底色（不等于普通底色或中间色）。
- 探针实测：键盘换项时首项 `#e6f4ff → #e9f5ff → #f4faff → #fefeff → #ffffff`；悬停从 `#ffffff → #fefefe → #f4f4f4 → #f0f0f0`。`go test ./ant -count=1`、`go test ./samples -run '^TestControlScreenshots$' -count=1` 通过；初始候选外观不变，1556 张 golden 无变化。静态门禁/lint/API/文档覆盖与全量测试见收尾日志。

### 53.4 仍保留 / 边界

- 只补了候选行的背景色过渡；没有给 Mentions 增加 antd 的 disabled option、`loading`、`onSelect` 或自定义 option 节点等未移植 API。背景插值由 MyGo `Transition.Colors` 完成，RGB 中间值与浏览器合成可能有个别像素取整差。
- Menu padding/icon margin/font-size 几何过渡、Notification 600ms/200ms 列表容器高度、ReduceMotion 引擎对颜色等其它属性边界、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”仍是旧 backlog；整体 goal 保持 active。

## 54. Round 46：Cascader 选项悬停背景 200ms 过渡（2026-12-26，goal round 46）

### 54.1 对照与缺口

- antd 6.7.2 `cascader/style/columns.js:56-68`：`.ant-cascader-menu-item` 声明 `transition: all ${motionDurationMid}`（200ms；没写 timing-function 即 CSS 默认 `ease`）。`&:hover` 背景 `controlItemBgHover`；`&-active:not(&-disabled)` 的底色 `optionSelectedBg`。
- 本库 `ant/cascader.go::renderCascaderColumns` 的候选项有 `s.Hover(s.Background(hoverBg))` 与 active 的 `SelectionBg(t)`，但没挂 `ui.Transition`，移入移出选项背景硬切。antd 的 `transition: all` 也覆盖 active 变色，但本库 `idx` 改变时外层 `ui.Dynamic` 会整列重建（`cascader.go:198`），节点不能保留做补间；本轮当时明确只补**悬停**。同列 active 过渡的边界随后由 §55 关闭。

### 54.2 实现

- `renderCascaderColumns` 的选项 `attrs` 增加 `ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseCSS}, Colors: true})`，同时为动画字面量导入 `time`。悬停时只改变背景（`t.SurfaceHover`）；`Colors` 负责背景色插值，其它布局、圆角、文字样式、active 判定、disabled 行为不变。
- 选项仍由 `ui.Dynamic` 的列 builder 每次重建；悬停不改变 `idx`，所以选项节点保留、`s.Hover` 的状态变化触发颜色轨道。没有新增导出 API。

### 54.3 测试、证据

- 新增 `ant/uiux_cascader_motion_test.go::TestUIUXCascaderOptionHoverColorTransition`：点击触发器展开并等入场停稳；取「广东」行内 x≈55% 的纯背景像素（避开标签与右箭头）。初始须为 `#ffffff` 且无帧请求。`Hover("广东")` 后 `FrameRequested` 为 true，首帧已开始离开白；`Advance(32ms)` 得到另一个既非初始也非首帧的中间色并仍请求帧；再 200ms 到稳定 hover 灰 `#f5f5f5` 且停帧。`MoveTo(4,4)` 移出后同样有中间色，最终回初始白且停帧。
- 临时像素探针 `.audit/r50-cascader-probe.log`（探针已删）：`#ffffff → #fefefe → #f9f9f9 → #f6f6f6 → #f5f5f5`，请求帧直到稳定。`go test ./ant -count=1`、`go test ./samples -run '^TestControlScreenshots$' -count=1` 通过；初始候选外观未变，1556 张 golden 无变化。静态门禁/lint/API 兼容/文档覆盖与 `go test ./... -count=1` 见收尾日志。

### 54.4 仍保留 / 边界

- **同列 active 过渡已由 §55 关闭**（列改 keyed 保留、同列 active 走动态样式后，旧/新选中底同时 200ms 插值）。antd `transition: all` 还涵盖 fontWeight 等属性，MyGo 字体粗细不参与补间；本库文字色未随 active 变化。跨列/下钻到另一分支时仍换列重建，新列选项不继承旧列表中不存在节点的过渡。
- Menu padding/icon margin/font-size 几何过渡、Notification 600ms/200ms 列表容器高度、ReduceMotion 引擎对颜色等其它属性边界、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”仍是旧 backlog；整体 goal 保持 active。

## 55. Round 47：Cascader 同列 active 路径颜色过渡（2026-12-26，goal round 47）

### 55.1 为什么改列结构

- §54.4 登记了边界：键盘 ↓/↑ 移动当前路径高亮或下钻后，`idx` 改变会让外层 `ui.Dynamic` 整列重建（`renderCascaderColumns` 顶部读取 `idx.Get()`），旧节点消失，新节点直接带选中底出现；已挂上的 200ms `Transition.Colors` 只能处理节点存活的样式变化，不能补“节点被换掉”的过渡。
- antd 中同一列的选项 `<li>` 节点保留，active 只是 class 变化，所以 `transition: all 200ms` 会让旧项选中底淡出、新项淡入。本轮把列改为按 key 保留，并把 active 从构建期布尔改为动态样式；下钻/换父分支仍按前缀换列（新节点理应直接呈现）。

### 55.2 实现

- `ant/cascader.go` 新增 `cascadeColumn{level int; prefix string; cur []CascaderNode}` 与 `cascadeColumns(nodes, pathIdx)`（复现原逐列循环：沿 `pathIdx` 的有效分支取 children，`prefix` 为父级下标路径字符串）；`ui.PopoverBase` 内层不再是 `ui.Dynamic`，改为 `ui.For(func() []cascadeColumn {...}, key = strconv.Itoa(level)+":"+prefix, row = renderCascadeColumn(...))`。原 `renderCascaderColumns` 整个删除，重建逻辑拆到 `renderCascadeColumn(t, nodes, col, idx, open, path, cfg)`。
- `ui.For` 对同 key 且 item 深等价的列保留节点：`idx` 仅移动同列 active 时，列 0 的 key（"0:"）与 `cur` 都不变；其它列按父前缀重新键控。`renderCascadeColumn` 内：
  - 列右侧 1px 分隔线改为 `s.Dynamic`，读 `idx.Get()` 判断当前 active 节点是否有 children；同列 active 移动时无须重建列即可增删分隔线。
  - 选项底色改为 `s.Dynamic`：读 `idx.Get()` 计算 `active`；`active` 时 `SelectionBg(t)`（hover 同样维持），否则 hover 用 `t.SurfaceHover`；disabled 仍不挂 hover。原来挂上的 200ms `EaseCSS` `Transition.Colors` 保留，于是旧/新 active 底色同时插值；hover 的 200ms 过渡也保留。
  - 选中字重由构建期条件改为 `s.FontWeight(func() s.Weight { active ? s.Semibold : s.Regular })`，语义即时切换（字重不参与 CSS 可插值属性补间）；文字色仍为 `t.Text`（antd 选中色变化未移植）。
  - 点击回调、下钻 `idx.Set(next)`、叶子 `open.Set(false)` / `path.Set(nextPath)` / `onChg` 的原逻辑与顺序不变。
- 无新增导出 API。`ui.For` 自带的按 key 复用只改变列节点的生命周期，不改变布局、间距、焦点、语义。

### 55.3 测试、证据

- 新增 `TestUIUXCascaderActivePathColorTransition`（`ant/uiux_cascader_motion_test.go`）：`Tab` 后 `↓` 打开并高亮浙江，候选项与入场停稳；随后再按 `↓` 使 active 移到广东。断言 `FrameRequested` true；首帧浙江底既非选中蓝也非普通白，广东底也非白/蓝；`Advance(32ms)` 后两者继续为新的中间色且仍请求帧；再 `Advance(200ms)` 旧项回到普通白、新项到选中蓝，`FrameRequested` false。hover 测试提取 `cascaderOptionPoint` 共用采样点。
- 探针 `.audit/r51-cascader-active-probe.log`（临时测试已删）：浙江 `#e6f4ff→#ebf6ff→#f7fcff→#ffffff`；广东 `#ffffff→#fafdff→#eef7ff→#e6f4ff`。既有 9 组 Cascader 测试（列度量、键盘导航、选值/重选、禁用、触发器开合、option 高度按 Size 等）全部通过；`go test ./ant -count=1`、`go test ./samples -run '^TestControlScreenshots$' -count=1` 通过，初始外观与 1556 张 golden 无变化。静态门禁/lint/API 兼容/文档覆盖与全量 `go test ./... -count=1` 见收尾日志。

### 55.4 仍保留 / 边界

- 跨列/下钻后新出现的列选项没有旧节点，直接呈现；本库只补同列旧/新 active 的状态过渡。antd `transition: all` 的 `fontWeight` 等离散属性不补间，文字色也保持 `t.Text`。列分隔线宽度为 1px 的显隐，尚未做 border 的逐帧过渡。
- Menu padding/icon margin/font-size 几何过渡、Notification 600ms/200ms 列表容器高度、ReduceMotion 引擎对颜色等其它属性边界、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”仍是旧 backlog；整体 goal 保持 active。

## 56. Round 48：Form 校验说明 Enter/Exit 100ms 动效（2026-12-26，goal round 48）

### 56.1 对照与缺口

- antd 6.7.2 `form/style/explain.js` 的 `genFormValidateMotionStyle`：help 容器 opacity `motionDurationFast`(100ms) `motionEaseInOut`；help item 有 `overflow:hidden` 并 `transition: height 100ms ease-in-out, opacity 100ms ease-in-out, transform 100ms ease-in-out !important`；enter/appear 从 `translateY(-5px); opacity:0` 到 `translateY(0); opacity:1`，leave-active 回到 `translateY(-5px)`。
- 本库 `ant/form.go::FormItem` 的动态消息（`FormItemValue` + `Rules` / `Required` / `Depends`）只用 `ui.Show(errMemo.Get()!="", error, help)` 直接换分支：错误出现/修正时整条高度、文字出现和消失都硬切，没有 enter/exit 过渡；静态 `FormItemErrorText` / `FormItemHelp` 不变，本轮不需动。

### 56.2 实现

- `FormItem` 的 `messages` 前新增局部 `explainMotion = ui.Animation{Duration:100ms, Ease:internal.EaseAntdInOut}` 与 `explainHidden()`（返回 `Opacity(0)`、`Collapse(true)`、`Pose(Transform{Y: -t.Space(1.25)})`，标准档 5px）。
- 动态分支的错误 Text 与帮助 Text 都加 `ui.Animate(&ui.Transition{Animation: explainMotion, Opacity:true, Pose:true})` 及 `s.Enter(explainHidden()...)` / `s.Exit(explainHidden()...)`。MyGo 的 Transition 总把 `propCollapse` 计入属性，于是 Collapse 高度过渡 + 透明度 + 上移位移同时 100ms；错误仍保留 `Role(ui.RoleAlert)` live region，帮助/错误的 `Description` 关联、touched 门控、Invalid 描边逻辑不动。
- 默认使用 `t.Space(1.25)` 表达 antd 固定 `-5px`，随密度档缩放（紧凑档小于 5px）；`form.go` 新增 `time` import。无新增导出 API。

### 56.3 测试、证据

- 新增 `ant/uiux_form_explain_motion_test.go` 两组：
  - `TestUIUXFormExplainEnterExitMotion`（无 help）：`name` 从 `"x"` 清空触发 touched；错误出现时同帧 `HasText`/`FrameRequested`、首帧字段下方内容 y 从 90.48 开始下移（91.19）；随后 8 轮帧序列有 106.76 的中间高度并最终稳定在 110.32（>初始+15），错误文字 y 在入场偏上位置 80.86 → 落位 82.48（-5px translate）；约 100ms 后停止请求帧。修正为 `"abc"` 后错误立即离开文本树、下方内容 110.32→109.60→94.04 中间高度→90.48 回到初始，再停帧。
  - `TestUIUXFormExplainSwapMotion`（有 help）：错误出现时 help 立即让位，错误文本 y 92.93 → 84.42 → 82.48 经中间位置落位，之后停帧；修正后 help 回来，help y 84.42 → 82.48，回位到初始 y（82.48），结束停帧。
- `go test ./ant -count=1`、`go test ./samples -run '^TestControlScreenshots$' -count=1` 通过；错误/帮助只在交互后出现，初始渲染与 1556 张 golden 无变化（未重拍）。全部既有 Form 校验/touched/Rules/Depends/Invalid/模板测试通过。静态门禁/lint/API 兼容/文档覆盖与全量 `go test ./... -count=1` 见收尾日志。

### 56.4 仍保留 / 边界

- 只动画动态错误/帮助条目的 Enter/Exit；静态 `FormItemErrorText` / `FormItemHelp` 与同为动态分支内“错误文案从 A 变成 B（条件仍为真）”只即时换文字，不重新进入。未单独做 antd `.ant-form-item-explain` 外层容器的 opacity 过渡（本库条目自身已过渡 opacity）。`-5px` 用 `t.Space(1.25)` 随密度缩放，紧凑档与 antd 固定像素略有差。
- MyGo 的 ReduceMotion 只让 Collapse/Pose 等“moves”属性直达，opacity 仍平滑（既有引擎边界）；本轮未给 explain 增加额外 ReduceMotion 分支。Menu padding/icon margin/font-size 几何过渡、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 57. Round 49：Steps 可点击悬停反馈 300ms 颜色过渡（2026-12-26，goal round 49）

### 57.1 对照与缺口

- antd 6.7.2 `steps/style/index.js:82-85`：`item-title, item-subtitle, item-content, item-rail { transition: all ${motionDurationSlow} }`（300ms，未写 timing-function → CSS 默认 `ease`）；`style/icon.js:32` 对 item-icon 声明 `background-color / border / color / inset / transform` 300ms。可点击步骤 hover 时标题/描述主色、图标底/边框、编号文字换色都由 CSS 过渡。
- 本库 `ant/steps.go` 此前没有 `ui.Animate`：可点击非当前步的 `GroupHover`（图标背景/描边、编号色、title/content 色）全部硬切；本轮只关闭这个悬停状态路径。当前步骤变化（`current.Set`）仍由 `ui.Dynamic` 重建整段 Steps，状态切换的 300ms 过渡当时尚未做（见 §57.4；已由 Round 76 §84 补齐）。

### 57.2 实现

- `ant/steps.go` 新增包级 `stepColorMotion = ui.Animation{Duration: 300ms, Ease: internal.EaseCSS}`（并导入 `time`）— 对齐 antd 省略 timing-function 时的 CSS `ease`。
- `stepsIcon` 的图标基础 Style 追加入 `ui.Animate(&ui.Transition{Animation: stepColorMotion, Colors: true})`：`GroupHover` 改动的 `Background` / `BorderColor` 走 300ms 插值。编号的 `numAttrs` 在可点击悬停分支中同样附上该 `Transition Colors`，编号文字颜色平滑过渡。
- `stepsTextHover` 返回的 hover attrs 加 `ui.Animate(&ui.Transition{Animation: stepColorMotion, Colors: true})`；所有 title/content 调用点自动得到平滑文字色。该 helper 在无 `onChange` / disabled / active 时仍返回 nil，不改变原 hover 适用范围；`SubTitle` 与 rail 未参与 hover 变色，本轮不改它们的样式。
- 布局、圆角、字重、点击 Wave（稳定 host）、可用性与 API 均不变；`Colors: true` 只负责颜色轨道，不新增位移/border 宽度补间。无新导出 API。

### 57.3 测试、证据

- 新增 `ant/uiux_steps_motion_test.go::TestUIUXStepsHoverColorTransition`：三步 `StepsClickable`（current=0），取第二步可点击项 bounds、其图标内部底点与第二步标题最暗像素。初始标题 `#8c8c8c`、图标底 `#f5f5f5`、无帧请求。`Hover("第二步")` 后 `FrameRequested` true 且首帧标题已离开灰；随后按 16/32/100/200ms 逐段取样，标题 `8c8c8c → 898d90 → 7c8ea4 → 6292cc → 4495f8 → 4096ff`，图标底 `f5f5f5 → e9f1f7 → d4e9fb → bde1fe → bae0ff`，中间样本均不同于首帧/终态，结束后停帧。`MoveTo(714,210)` 移出后再次请求帧，16ms 有中间色，再 300ms 精确回到初始标题/图标色并停帧。
- 既有 `TestUIUXNavigationStepsClickableHover`（悬停曲线/恢复等待色）仍通过；`go test ./ant -count=1`、`go test ./samples -run '^TestControlScreenshots$' -count=1` 通过，静态基线 1556 张无变化。静态门禁/lint/API 兼容/文档覆盖与全量 `go test ./... -count=1` 见收尾日志。

### 57.4 仍保留 / 边界

- **本轮只补了可点击步骤的 hover 颜色过渡**。当时 `current` 信号改变时 Steps 仍整段 `ui.Dynamic` 重建，图标/连接线/文字色状态切换仍即时；antd `transition: all` 对其余状态变化（以及 subtitle/rail、transform/inset）的补间未迁移。其中 current 切换的图标/标题/详情/rail 颜色已由 Round 76（§84）用持久 `stepMotion` 补齐；titleBelow/dot 的 overlay rail 已由 Round 77（§85）补齐；dot 尺寸、icon transform/inset 几何仍未迁。
- MyGo ReduceMotion 引擎仅让 moves 属性直达，颜色仍会平滑（既有边界）。Menu padding/icon margin/font-size 几何过渡、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 58. Round 50：Table 数据行悬停底色 200ms 过渡（2026-12-26，goal round 50）

### 58.1 对照与缺口

- antd 6.7.2 `table/style/index.js:114-116` 给 `tbody > tr > th/td` 声明 `background-color` 与 `border-color` 各 200ms（无 timing-function → CSS 默认 ease）；表头 th 也有 background-color 200ms ease。行悬停时 `rowHoverBg = colorFillAlterSolid`（与表头同 FillAlter），行底色应由白平滑过渡到 #fafafa。
- 本库 `ant/table.go` 数据行（普通路径与限高虚拟化 `ui.List` 路径）只有 `style.Hover(style.Background(internal.FillAlter(t)))` 和选中行 `SelectionBg` 的 When 分支，没有 `ui.Transition`，悬停/选中背景瞬时切换。

### 58.2 实现

- `ant/table.go` 新增包级 `tableColorMotion = ui.Animation{Duration:200ms, Ease:internal.EaseCSS}`（导入 `time`）。普通数据行在 `rowEl.Style(rowStyle...)` 之后追加 `ui.Animate(&ui.Transition{Animation: tableColorMotion, Colors: true})`；`ui.List` 限高虚拟化的行 Style 同样加该 Transition。
- 只追加颜色过渡，不改行高/分隔线/选中判定/排序/固定列/表头样式。`Colors` 覆盖行级 `Background` 变化（白→FillAlter→BgHoverColor(selected) 等）、因行 Transition 也在选中态变化时生效（与 antd td background-color 过渡一致）。表头、filter dropdown 等其它 Table CSS transition 未迁，见 §58.4。无新导出 API。

### 58.3 测试、证据

- 新增 `ant/uiux_table_hover_motion_test.go::TestUIUXTableRowHoverColorTransition`（800×340，Table「部门/人数」，两行）：在宽列空白点 x=500 取行背景。初始行底 `#ffffff`、表头 `#fafafa`、无帧请求。`Hover("平台研发")` 后 `FrameRequested` true，首帧 `#fefefe`；逐帧采样出现 `#fcfcfc` 等中间色，最后到 `#fafafa`（等于表头 FillAlter）且停帧。`MoveTo(4,330)` 移出后首帧 `#fbfbfb`，继续过 `#fdfdfd` 回 `#ffffff` 并停帧。中间样本均不同于起/终态。
- 既有 `TestTableRowHoverMatchesHeaderFill` 在同帧断言前加 `Advance(300ms)+Frame`（原来只等 `Frame()` 就比终态，加入真实 200ms 过渡后首帧中间色不再等于头底）；`TestTableSelectedRowHover` 仍通过。`go test ./ant -count=1`、`go test ./samples -run '^TestControlScreenshots$' -count=1` 通过；静止外观不变、1556 张 golden 无变化。静态门禁/lint/API 兼容/文档覆盖与全量 `go test ./... -count=1` 见收尾日志。

### 58.4 仍保留 / 边界

- 只覆盖数据行 hover 的 200ms 底色（普通与限高 `ui.List` 行均挂属性；自动化像素验证只做了普通行）。antd Table 的 filter 下拉 all 300ms、fixed 阴影等尚未迁移；expand 图标 300ms ease-out 旋转已由 Round 75（§83）补齐；可排序表头的 background-color 200ms 过渡已由 Round 65（§73）补齐（普通表头没有状态色变化）；自定义列背景/行状态导致的其它 CSS transition 也未逐项对齐。
- MyGo ReduceMotion 引擎仅让 moves 属性直达，Colors 仍平滑（既有边界）。Steps hover 与 current 状态颜色过渡已由 Round 76（§84）补齐；Menu padding/icon margin/font-size 几何过渡、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 59. Round 51：Tree 节点悬停/选中与 switcher 悬停颜色过渡（2026-12-26，goal round 51）

> **更正（Round 54，§62）：** 本节当时把 Tree 整行 hover 当作 `FillSecondary #f0f0f0`、switcher hover 当作 `SurfaceHover #f5f5f5`；核对 antd alias 后两者正好相反：Tree `nodeHoverBg = controlItemBgHover = colorFillTertiary`（`#f5f5f5`），`switcher:hover:before` 的 `colorBgTextHover = colorFillSecondary`（`#f0f0f0`）。Round 54 已对调修正并更新像素断言；下文 §59.3 的旧数值仅保留为历史记录。

### 59.1 对照与缺口

- antd 6.7.2 `tree/style/index.js:293` 的 `node-content-wrapper` 声明 `transition: all 200ms`（未写 timing-function → CSS 默认 `ease`）：hover 的 `nodeHoverBg` 与选中的 `nodeSelectedBg`（本库对应内层标题胶囊 `SelectionBg`）都由 CSS 补间；`:231` 的 switcher 声明 `transition: all 300ms`，hover 底（本库 `SurfaceHover`，与整个行 hover 的 `FillSecondary` 不同）也是 300ms 渐变。
- 本库 `ant/tree.go` 此前外层 Row 的 `s.Hover(Background(FillSecondary))`、内层标题胶囊的 `s.When(selected==k, Background(SelectionBg))`、switcher 的 `Hover(Background(t.SurfaceHover))` 都没有 `ui.Transition`，悬停与选中背景硬切。本轮只补这些状态颜色路径。

### 59.2 实现

- `ant/tree.go` 新增包级变量 `treeNodeColorMotion = ui.Animation{Duration: 200ms, Ease: internal.EaseCSS}` 与 `treeSwitcherColorMotion = ui.Animation{Duration: 300ms, Ease: internal.EaseCSS}`（`time` 原本已导入）。
- 树节点整行 Row 的 Style 追加 `ui.Animate(&ui.Transition{Animation: treeNodeColorMotion, Colors: true})`：行 `Hover(FillSecondary)` 底色 200ms 插值。
- 内层标题胶囊（含 `When(selected==k, Background(SelectionBg))` 的 Row）同样追加 200ms `Colors`：程序或点击切换 `TreeSelected` 时，旧胶囊淡出、新胶囊淡入同时发生。
- switcher 的基础 Style 追加 `ui.Animate(&ui.Transition{Animation: treeSwitcherColorMotion, Colors: true})`：其 `Hover(SurfaceHover)` 300ms 插值。不改变 switcher 命中区、展开/选中语义、行高、缩进或布局；无新导出 API。

### 59.3 测试、证据

- 新增 `ant/uiux_tree_motion_test.go` 两组（440×260 Tester；Column padding24 width380；Tree 研发中心(rd)→前端组(fe)/后端组(be)、产品部(pm)；`TreeDefaultExpand`、`TreeSelected(sel)` 初始 `fe`、`TreeOnSelect` 空回调）。Access `后端组` 的 TreeItem bounds 为整行 `{X:24,Y:80,W:332,H:28}`。
- `TestUIUXTreeHighlightColorTransitions`：① 行 hover 采样 `X+W-8`、行中心纯行底：初始 `#ffffff`、无帧请求；`Hover("后端组")` 后 `FrameRequested`，首帧 `#fcfcfc`，随后 `#f5f5f5 → #f1f1f1 → #f0f0f0`（FillSecondary），停帧并出现中间色。② `MoveTo(4,250)`、`Advance(400ms)` 稳定后 `sel.Set("be")`：旧选中胶囊（`fe`）`#e6f4ff → #e8f5ff → #f4faff → #fbfdff → #feffff → #ffffff`；新选中胶囊（`be`）`#ffffff → #eff0f1 → #eaf2f8 → #e8f4fd → #e7f4ff → #e6f4ff`，终态正确、停帧。胶囊纯底采样点为行 X+56、y 为各级行中心（避开文字）。
- `TestUIUXTreeSwitcherHoverColorTransition`：研发中心 TreeItem 内 (`X+2`, 行中心) 采样；`MoveTo` 到 switcher 后 `FrameRequested`，采样含中间色，最终 `#f5f5f5`（SurfaceHover）并停帧；`MoveTo(4,250)`、400ms 后精确回白且无帧请求。
- 探针时序日志 `.audit/r55-tree-probe*.log`（临时 `ant/r55_tree_probe_test.go` 已删除）。既有 Tree/TreeSelect 测试无需改动：`go test ./ant -count=1` 通过；`go test ./samples -run '^TestControlScreenshots$' -count=1` 通过（1556 张 golden 无变化）。静态门禁/lint/API 兼容/文档覆盖与全量 `go test ./... -count=1` 见收尾日志。

### 59.4 仍保留 / 边界

- 只迁 `Colors`（行 hover 200ms、标题胶囊 hover/selected 背景 200ms、switcher hover 底 300ms）；antd `transition: all` 的其它属性未迁：树根 `background-color` 300ms（`tree/style/index.js:71`）无对应动态状态，switcher 箭头 `transform` 300ms 也没做（本库仍用 `ui.Dynamic` 在 `Right`/`Down` 图标间切换，未做旋转补间）。树展开/收起内容布局过渡未做；数据/结构变化仍按原逻辑重建。
- MyGo ReduceMotion 引擎仅让 moves 属性直达，Colors 仍平滑（既有边界）。Steps hover 与 current 状态颜色过渡已由 Round 76（§84）补齐；Table 表头 th/其它 transition 未迁（§58.4）；Menu padding/icon margin/font-size 几何过渡、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 60. Round 52：Transfer 列表项状态色 300ms 过渡与已选 hover 底色修正（2026-12-26，goal round 52）

### 60.1 对照与缺口

- antd 6.7.2 `transfer/style/index.js:170-175` 的 `list-content-item` 声明 `transition: all 300ms`（未写 timing-function → CSS 默认 `ease`）；`:197-208` 规定 hover=`controlItemBgHover`、checked=`controlItemBgActive`、checked:hover=`controlItemBgActiveHover`。
- 本库 `ant/transfer.go` 的行此前没有 `ui.Transition`：`s.Hover(Background(SurfaceHover))` 与 `s.When(picked, Background(SelectionBg), Hover(Background(SelectionBg)))` 都硬切。并且选中行 hover 仍保持 `SelectionBg #e6f4ff`，与 antd `controlItemBgActiveHover`（本库同源 `BgHoverColor(t,t.Accent)`=`#bae0ff`，Table 选中 hover 已用）不一致，是同一状态路径上的静态色差，本轮一并修正。

### 60.2 实现

- `ant/transfer.go` 新增包级 `transferItemColorMotion = ui.Animation{Duration: 300ms, Ease: internal.EaseCSS}`（`time` 原本已导入）。
- 列表行 `rowAttrs`（`ui.ButtonBase().Style(rowAttrs...)`）追加 `ui.Animate(&ui.Transition{Animation: transferItemColorMotion, Colors: true})`：行 hover 白→SurfaceHover；选中 `When` 白→SelectionBg；取消选择回白；以及已选行 hover 选中底→ActiveHover，全部 300ms 插值。
- 选中行 `When` 分支的 hover 色由 `SelectionBg(t)` 改为 `BgHoverColor(t, t.Accent)`（antd `controlItemBgActiveHover` / `colorPrimaryBgHover`，与 §58 Table 选中 hover 同源），并更新注释。行高、padding、复选框、搜索、全选、移动/`right` 信号语义均未改；无新导出 API。

### 60.3 测试、证据

- 新增 `ant/uiux_transfer_motion_test.go::TestUIUXTransferListItemColorTransitions`（560×340 Tester；`Transfer(right, A/B/C)`，right 初始为空）。Access `候选 B` RoleButton 的整行 bounds 为 `{X:1,Y:73,W:178,H:32}`；在行右侧纯底点 (163,89) 采样（探针扫描 x=103..163 均为白）。
- ① 未选行 hover：初始 `#ffffff`、无帧请求；`MoveTo` 后 `FrameRequested`，首帧 `#fefefe`，随后 `#fbfbfb → #f8f8f8 → #f6f6f6 → #f5f5f5`（SurfaceHover/controlItemBgHover）并停帧；`MoveTo(4,330)`、`Advance(500ms)` 后精确回白且无帧请求。
- ② `Focus("候选 B")` 后 `KeySpace`（不移动指针，避免 hover 叠加）：首帧 `#fcfeff`，随后 `#f4faff → #edf7ff → #e9f5ff → #e7f4ff → #e6f4ff`（SelectionBg），停帧。③ 再按 Space 取消选择：首帧 `#e9f5ff`，随后 `#f1f9ff → #f8fcff → #fcfeff → #feffff → #ffffff` 回白，停帧（测试只断言中间色存在与终态，不锁死每一帧）。④ 重新勾选后 `MoveTo` 已选行：`#e6f4ff → #e1f2ff → #d2ebff → #c6e6ff → #bfe2ff → #bce1ff → #bae0ff`（controlItemBgActiveHover）停帧；移出 500ms 后回 `#e6f4ff`，仍为勾选态。
- 探针日志 `.audit/r56-transfer-probe*.log`（临时 `ant/r56_transfer_probe_test.go` 已删）。`go test ./ant -count=1`、`go test ./samples -run '^TestControlScreenshots$' -count=1` 通过（1556 张 golden 无变化）；静态门禁/lint/API 兼容/文档覆盖与全量 `go test ./... -count=1` 见收尾日志。

### 60.4 仍保留 / 边界

- 只迁列表项 `Colors` 300ms（hover / checked / checked:hover / 取消）；antd `transition: all` 中的布局类属性不随结构/尺寸变化补间，搜索过滤导致的行增删（`ui.Dynamic`）没有 enter/exit 动画；Transfer 的按钮、头部下拉菜单（已有 §51 前 `menuColorMotion`）等路径未改。
- MyGo ReduceMotion 引擎仅让 moves 属性直达，Colors 仍平滑（既有边界）。Steps hover 与 current 状态颜色过渡已由 Round 76（§84）补齐；Tree 箭头旋转/树根背景等边界（§59.4）；Table 表头 th/其它 transition（§58.4）；Menu padding/icon margin/font-size 几何过渡、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 61. Round 53：Tree switcher 箭头 300ms 旋转过渡（2026-12-26，goal round 53）

### 61.1 对照与缺口

- antd 6.7.2 `tree/style/index.js:18-24` 对 `.tree-switcher-icon svg` 声明 `transition: transform 300ms`（未写 timing-function → CSS 默认 `ease`）；`:252-254` 在折叠态把同一枚向下箭头 `transform: rotate(-90deg)`，展开时回到基础朝向。§59.4 已登记本库仍用 `ui.Dynamic` 在 `Right` / `Down` 两枚图标间硬切换，没有旋转补间。
- 本库现改为与 Collapse 箭头相同的做法（Round 早期已把 Collapse 的 `Down/Right` 硬切换成统一 `Right` + Rotate + Pose）：常驻同一枚 `Right` 图标，折叠 0°（保持原 Right 静态字形）、展开顺时针 90°（原 Down 朝向），旋转由 `Transition{Pose:true}` 补间。

### 61.2 实现

- `ant/tree.go` 的包级动效变量新增 `treeSwitcherArrowMotion = ui.Animation{Duration: 300ms, Ease: internal.EaseCSS}`。
- 分支 switcher 内删除 `ui.Dynamic(func(){ arrow := Right; if r.Expanded() { arrow = Down }; Icon(arrow,...) })`，改为同一 `Icon(Right, IconSizeDIP(t.Space(3)), IconColor(internal.TextTertiary(t)))`：`s.Rotate(func() float32 { if r.Expanded() { return 90 }; return 0 })` + `ui.Animate(&ui.Transition{Animation: treeSwitcherArrowMotion, Pose: true})`。旋转作用于 12px 图标本身，Pose 只改变绘制位置，switcher 24px 命中区、28px 行高、缩进/布局与展开/选中语义都不变；无新导出 API。ReduceMotion 下 MyGo 的 Pose 直接到位（既有引擎行为）。

### 61.3 测试、证据

- 新增 `ant/uiux_tree_arrow_motion_test.go::TestUIUXTreeSwitcherArrowRotation`（440×260 Tester；Column padding24 width380；Tree 研发中心(rd)→前端组(fe)/后端组(be)、产品部(pm)；`TreeExpanded(open)` 初始 `ui.NewSet("rd")`、`TreeSelected(sel=fe)`，不依赖 default expand）。研发中心 TreeItem bounds `{X:24,Y:24,W:332,H:28}`，取 switcher 槽 rect `(24,24)-(48,52)` 做帧 diff。
- `open.Toggle("rd")` 折叠：`FrameRequested`；`Advance(100ms)+Frame` 后仍请求帧，mid 与初始/final 都不同；`Advance(400ms)+Frame` 后停帧，final 与初始不同（90°→0°）。再 `Toggle("rd")` 展开：`FrameRequested`，100ms mid 与折叠终态/展开初始都不同，400ms 后停帧且与初始 `motionDiffRect == 0`（逐像素回到 90° 状态）。全程未移动指针，不含 hover 色干扰。
- 静态基线：展开箭头由旧 `Down` 字形改为 `Right` 旋转 90°，与旧图仅箭头抗锯齿像素不同。重新生成并目检 4 个 Tree 示例 × 4 主题组合共 16 张 golden：`extra-01`（树形控件）、`extra-25`（默认展开树）、`extra-26`（受控展开树）、`extra-45`（受控展开集合）。像素 diff 32–105 px/张，变化区域只在各级箭头槽（x17–56，y 对应各分支行），无文字/布局变化；其余 1540 张不变。第一次 `TestControlScreenshots` 报这 16 张不一致，更新后重跑通过（1556 张）。
- `go test ./ant -count=1` 通过；探针日志 `.audit/r57-tree-arrow-probe*.log`（临时探针已删）。静态门禁/lint/API 兼容/文档覆盖与全量 `go test ./... -count=1` 见收尾日志。

### 61.4 仍保留 / 边界

- 树根 `background-color` 300ms（`tree/style/index.js:71`）仍无动态状态未迁；`transition: all` 的其它属性（节点 wrapper 的 border/line-height 等）与展开/收起内容布局过渡未做。展开箭头改用 RightOutlined 旋转 90°（与 Collapse 一致），不是 antd Tree 默认的 Caret/Outlined Down 字形，但视觉近似，静态 golden 已目检仅箭头抗锯齿差异。
- MyGo ReduceMotion 仅让 moves（Pose/Position/Size）直达，Colors 仍平滑（既有边界）。Steps hover 与 current 状态颜色过渡已由 Round 76（§84）补齐；Table 表头 th/其它 transition（§58.4）；Menu padding/icon margin/font-size 几何过渡、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 62. Round 54：TimeInput 时间格 200ms 背景过渡与 hover 静态色更正（2026-12-26，goal round 54）

### 62.1 对照与缺口

- antd 6.7.2 `date-picker/style/panel.js:478-497` 的 `time-panel-cell-inner` 声明 `transition: background-color 200ms`（未写 timing-function → CSS 默认 `ease`）；hover 取 `cellHoverBg = controlItemBgHover = colorFillTertiary`（亮色 `#f5f5f5`），selected 取 `controlItemBgActive`（`#e6f4ff`）。
- 本库 `ant/picker.go` 的 `TimeInput` 小时 / 分钟选项（`buildColumn`）是 `ui.Box` + `s.Dynamic` 在 `Background(SelectionBg)` 与 `Hover(Background(...))` 间直接切换，没有 `ui.Transition`；且 hover 使用了 `internal.FillSecondary`（`#f0f0f0`）而非 antd `controlItemBgHover`。核对 token 时还发现 Round 51 的 Tree 两个 hover 色也对调了。
- antd alias 确证：`controlItemBgHover = colorFillTertiary`（本库 `t.SurfaceHover`，`#f5f5f5`）；`colorBgTextHover = colorFillSecondary`（本库 `internal.FillSecondary`，`#f0f0f0`）。Tree `nodeHoverBg = controlItemBgHover`（行 `#f5f5f5`），`switcher:hover:before` 用 `colorBgTextHover`（`#f0f0f0`）。Round 51 把两者写反；TimeInput 时间格 hover 沿用了 `FillSecondary`，同样应改 `#f5f5f5`。

### 62.2 实现

- `ant/picker.go` 新增包级 `pickerCellColorMotion = ui.Animation{Duration: 200ms, Ease: internal.EaseCSS}`；`TimeInput` 的每个 HH/MM 选项 Box Style 追加 `ui.Animate(&ui.Transition{Animation: pickerCellColorMotion, Colors: true})`，`s.Dynamic` 返回的选中/悬停背景变化走 200ms 插值。hover 分支 `internal.FillSecondary(t)` 改 `t.SurfaceHover`（antd cellHoverBg=controlItemBgHover）。面板 slide、键盘滚动 reveal、选中语义不变；无新 API；只有 HH/MM 自绘时间格，日期/日历仍走 MyGo 原生选择层，不在本轮范围。
- `ant/tree.go` 静态色更正（无布局/行为改动）：节点行 `s.Hover(Background(internal.FillSecondary(t)))` → `s.Hover(Background(t.SurfaceHover))`（nodeHoverBg=controlItemBgHover=`#f5f5f5`）；switcher `s.Hover(Background(t.SurfaceHover))` → `s.Hover(Background(internal.FillSecondary(t)))`（colorBgTextHover=`#f0f0f0`）。注释一并更正。`ant/uiux_tree_motion_test.go` 两个测试增加精确终态断言（行 `f5f5f5`、switcher `f0f0f0`），原中间色断言保留。

### 62.3 测试、证据

- 新增 `ant/uiux_time_cell_motion_test.go::TestUIUXTimeInputCellColorTransitions`（640×580 Tester；Column padding24 width600 height500；`TimeInput(tm=2026-11-27 14:30, AriaLabel("开始时间"))`）。点时钟按钮打开面板、等 slide 稳定；小时选项 bounds 宽 60 高 32，取右侧 x+W-10 纯底点（探针确认 30px 内无字形）。
- `Key(0, ui.KeyDown)` 后 `tm.Hour` 14→15、`AccessSelected` 随之为 15；列表 reveal 滚动 32px（14 由 y129→y97，15 由 y161→y129，采样必须按滚动后的 bounds 重取）。旧 14：`#e6f4ff → #e8f5ff → #f4faff → #fbfdff → #feffff → #ffffff`；新 15：`#ffffff → #fdfeff → #f1f9ff → #eaf6ff → #e7f4ff → #e6f4ff`；逐帧 `FrameRequested`，停帧。未选 16 hover：`#ffffff → #fdfdfd → #f8f8f8 → #f6f6f6 → #f5f5f5`（controlItemBgHover/SurfaceHover），移出 500ms 回白且无帧请求。
- 更正后 Tree 复测（临时探针，已删）：行 hover `#ffffff → #f8f8f8 → #f6f6f6 → #f5f5f5`，switcher hover `#ffffff → #f4f4f4 → #f1f1f1 → #f0f0f0`，均经中间色并停帧；两个既有动画测试通过。探针日志 `.audit/r58-*`（临时 `r58_*_probe_test.go`、`r58_tree_reprobe_test.go` 已删）。
- `go test ./ant -count=1`、`go test ./samples -run '^TestControlScreenshots$' -count=1`（1556 张，静态无 hover 的 golden 无变化）通过；静态门禁/lint/API 兼容/文档覆盖与全量 `go test ./... -count=1` 见收尾日志。

### 62.4 仍保留 / 边界

- 只迁 `TimeInput` HH/MM 单元格的 `Colors`；antd 时间面板其它 transition（列 background、date cells、header button color 等）与 `DateInput` 原生选择层未做；TimeInput 输入区 caret/原生焦点会保持 `FrameRequested`（`Animating()==false`），测试只在过渡段判帧，不把它当作动画。Tree 静态色按 §62.1 已更正；§59 的相关旧数值以本节更正为准。（Round110 §118 已补 DateInput / TimeInput / DateRangeInput 输入区的 outlined focus ring 与 200ms 过渡；面板内部其它 transition 仍如前。）
- MyGo ReduceMotion 仅让 moves（Pose/Position/Size）直达，Colors 仍平滑（既有边界）。Steps `current` 状态颜色过渡已由 Round 76（§84）补齐；Table 表头 th/其它 transition（§58.4）、Menu padding/icon margin/font-size 几何过渡、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 63. Round 55：Upload 上传区/列表行 hover 300ms 颜色过渡与 Dragger hover 色更正（2026-12-26，goal round 55）

### 63.1 对照与缺口

- antd 6.7.2 `upload/style/dragger.js:18` 给 `.ant-upload-drag` 声明 `transition: border-color 300ms`（未写 timing-function → CSS 默认 `ease`），`:36-41` hover/`-hover` 描边取 `colorPrimaryHover`；`picture.js:103` 给 picture-card 上传格（select）声明 `border-color 300ms`，`:111-113` hover 描边取 `colorPrimary`；`list.js:27` 给 list-item 声明 `background-color 300ms`，hover 取 `controlItemBgHover`。
- 本库 `ant/upload.go` 此前 dragger 的 `Hover(BorderColor(s.Palette.Accent))`、picture-card 上传格的 `Hover(BorderColor(s.Palette.Accent))` 以及列表行 `Hover(Background(SurfaceHover))` 都没有颜色过渡（既有三处 `ui.Animate` 只负责增删 Enter/Exit、Size/Opacity）。并且 Dragger hover 用了主色 `Accent #1677ff`，antd 此处是 `colorPrimaryHover #4096ff`；picture-card 上传格用主色才是对的。

### 63.2 实现

- `ant/upload.go` 新增包级 `uploadHoverColorMotion = ui.Animation{Duration: 300ms, Ease: internal.EaseCSS}`；Dragger zone Style 与 picture-card「+ 上传」格 Style 各追加 `ui.Animate(&ui.Transition{Animation: uploadHoverColorMotion, Colors: true})`。
- Dragger hover 色改为 `HoverColor(t, t.Accent)`（colorPrimaryHover）；picture-card 上传格继续保持 `s.Palette.Accent`（colorPrimary）。Dragger `s.When(dragOver, ...)` 的既有背景/描边也由同一条 Colors 补间（antd dragger 只声明 border-color；这是 MyGo 颜色整体过渡带来的超出，见 §63.4）。
- Upload 列表行原本已有 `ui.Animate{Animation: 300ms EaseCSS, Opacity:true, Size:true}`（list.js:95 Enter/Exit）。本轮把 `Colors: true` 合并进同一条 Transition：同一元素不能再叠第二条 `ui.Animate`（MyGo 单槽），而且 antd list-item 的 background-color 与 Enter/Exit 同用 300ms 缺省 CSS ease，合并没有缓动误差。行 hover 底色仍 `SurfaceHover #f5f5f5` = controlItemBgHover。

### 63.3 测试、证据

- 新增 `ant/uiux_upload_hover_motion_test.go::TestUIUXUploadHoverColorTransitions`，三段子测试（800×420 Tester；Column padding24 width700）：
  - **Dragger**：Access RoleButton `dl.UploadHint` bounds `{24,24,652,127.1}`；顶边 y24 虚线扫描取最深像素 (32,24) 初始 `#d9d9d9`。`Hover(UploadHint)` 后 `FrameRequested`，首帧 `#c9d2dd`，随后 `#95bbea → #6ba9f4 → #539efa → #4699fd → #4196ff → #4096ff`（colorPrimaryHover）停帧；`MoveTo(4,400)+Advance(500ms)` 回 `#d9d9d9` 且无帧请求。
  - **列表行**：文件 `完成.pdf` 的文本 Access bounds 宽 584；取 `x=text.X+text.W-100`（=540）、行中心为纯行底（避开字形/移除按钮）。初始 `#ffffff`；`Hover("完成.pdf")` 后首帧 `#fefefe`，随后 `#fbfbfb → #f8f8f8 → #f6f6f6 → #f5f5f5` 停帧；移出 500ms 回白。
  - **picture-card 上传格**：Access RoleButton `dl.UploadClick` bounds `{24,24,104,104}`；顶边虚线取最深像素 (36,24) `#d9d9d9`。`Hover(UploadClick)` 后首帧 `#c4cfdd`，随后 `#82adea → #4d93f4 → #2e83fa → #1e7bfd → #1777ff → #1677ff`（colorPrimary）停帧；移出回 `#d9d9d9`。
- 探针日志 `.audit/r59-upload-probe*.log` 与截图 `.audit/r59-{dragger,list,picture}.png`（临时 `ant/r59_upload_probe_test.go` 已删）。`go test ./ant -count=1`、`go test ./samples -run '^TestControlScreenshots$' -count=1`（1556 张，静态无 hover 的 golden 无变化）通过；静态门禁/lint/API 兼容/文档覆盖与全量 `go test ./... -count=1` 见收尾日志。

### 63.4 仍保留 / 边界

- 只补 Dragger hover / list-item hover / picture-card 上传格（select）hover 的颜色过渡；**已选 picture-card 文件格**（已有 300ms EaseInOutCirc 的 Enter/Exit + Size/Opacity Transition，MyGo 单槽无法再叠 Colors）hover 描边仍硬切，antd picture.js:103 的 border-color 300ms 尚未对已选卡片迁移；upload list.js 的文件名/操作图标 `transition: all 300ms`、list.js:37/51 文本色路径也未做。Dragger 的 Colors 会把 dragOver 的背景色也补间 300ms（antd 此处只声明 border-color）。

> **后续（Round 57，§65）：** 已选 picture-card 文件格 hover 描边已用独立覆盖层关闭；upload list.js 文件名/操作图标与 Dragger dragOver 边界仍如本段。
- MyGo ReduceMotion 仅让 moves（Pose/Position/Size）直达，Colors 仍平滑（既有边界）。Steps `current` 状态颜色过渡已由 Round 76（§84）补齐；Tree token 已由 §62 更正；Table 表头 th/其它 transition（§58.4）、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 64. Round 56：ColorPicker trigger hover / 展开 200ms 颜色与阴影过渡（2026-12-26，goal round 56）

### 64.1 对照与缺口

- antd 6.7.2 `color-picker/style/index.js:203-213` 的 trigger 声明 `transition: all 200ms`（未写 timing-function → CSS 默认 `ease`）：hover 描边转 `colorPrimaryHover`，展开时描边转 `colorPrimary` 并出现 2px 10% 的 `controlOutline` 阴影，全由该 transition 补间。
- 本库 `ant/media.go::ColorPicker` 的 trigger 此前只有 `s.Hover(s.BorderColor(inputStatusColorWith(...)))`（默认 `#4096ff`）和 `s.Dynamic` 在 `open` 时返回 `BorderColor(statusColor #1677ff)+Shadow(spread 2, alpha .1)`，没有 `ui.Animate`，hover 边框、展开描边与光环都硬切。

### 64.2 实现

- `ant/media.go` 导入 `time`；ColorPicker trigger 的 `attrs` 追加 `ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200ms, Ease: internal.EaseCSS}, Colors: true, Shadow: true})`。覆盖 hover 边框、open 展开描边与 2px 10% 光环阴影、以及展开态指针移出 hover 后描边色的过渡。
- 不改 trigger 32px 尺寸/圆角/边框、色块、点击开关、Popup/原生 `ui.ColorPicker` 面板与 API。无新导出 API。

### 64.3 测试、证据

- 新增 `ant/uiux_colorpicker_motion_test.go::TestUIUXColorPickerTriggerColorTransitions`（480×320 Tester；Column padding24 width240；`ColorPicker(ui.NewSignal(s.Hex("#1677ff")))`）。Access `选择颜色` RoleButton bounds `{24,24,32,32}`；顶边 y24 scan 得最深描边像素 (30,24) 初始 `#d9d9d9`；光环采样在顶边外 2px 中线 `(x=40,y=22)`。
- ① `Hover` 后 `FrameRequested`，首帧 `#b9cbe1`，逐帧 `#71abf3 → #4e9cfc → #4197ff → #4096ff`（colorPrimaryHover）停帧；hover 不出现 open 光环。
- ② 点击展开（指针仍在 trigger 上，hover 色压过 open 色，border 全程 `#4096ff`）：`FrameRequested`；光环从 `#ffffff` → `#e9f2ff` → `#e7f1ff`（2px 10% 主色叠白结果）淡入并停帧，证明 `Shadow:true` 生效。
- ③ `MoveTo(4,310)` 移出 hover（面板保持打开）：border `#4096ff → #3790ff → #2381ff → #1a7aff → #1677ff`（colorPrimary）停帧。三段断言均含中间色与终态。
- 探针日志 `.audit/r60-colorpicker-probe*.log`（临时 `ant/r60_colorpicker_probe_test.go` 已删）。`go test ./ant -count=1`、`go test ./samples -run '^TestControlScreenshots$' -count=1`（1556 张，静态无 hover 的 golden 无变化）通过；静态门禁/lint/API 兼容/文档覆盖与全量 `go test ./... -count=1` 见收尾日志。

### 64.4 仍保留 / 边界

- 只迁 ColorPicker **trigger** 的 `all 200ms` 颜色/阴影路径；内部色块 `Background(color)` 换色、清除按钮（index.js:54 `all 50ms`）、presets 色块 `border-color 200ms EaseInBack`/`transform 200ms EaseOutBack` 等 popup 内过渡未做；Popup 内容仍然是 MyGo 原生 `ui.ColorPicker` 面板，未重写。ColorPanel 常驻面板未改。
- MyGo ReduceMotion 仅让 moves（Pose/Position/Size）直达，Colors/Shadow 仍平滑（既有边界）。Steps `current` 状态颜色过渡已由 Round 76（§84）补齐；已选 picture-card 文件格 hover 描边（§63.4）已由 §65 关闭；Table 表头 th/其它 transition（§58.4）、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 65. Round 57：Upload 已选 picture-card 文件格 hover 描边 300ms（覆盖层解耦单槽 Transition）（2026-12-26，goal round 57）

### 65.1 对照与缺口

- antd 6.7.2 `upload/style/picture.js:103` 给已选 picture-card 文件格（`.ant-upload-select` 同级 `.ant-upload-list-item` 的外层）声明 `transition: border-color 300ms`（缺省 CSS ease）；hover 时 `borderColor: token.colorPrimary`（`#1677ff`）。
- §63.4 已登记：本库 `ant/upload.go` 的已选 picture-card cell 已有一个 300ms `EaseInOutCirc` 的 `Opacity:true, Size:true` Transition 用于 Enter/Exit（upload/style/motion.js），而 MyGo 的 `ui.Animate` 只存一个 Transition；直接再加 Colors 会覆盖或改变原有 Enter/Exit 曲线。本轮用**独立覆盖层**解耦：cell 原 Transition 不动，描边交给覆盖 Box 自己的 300ms Colors。

### 65.2 实现

- `ant/upload.go` 的已选 picture-card cell：
  - cell 保留 `s.BorderWidth(1)` 占位但 `s.BorderColor(s.Transparent)`；删除 cell 上原本硬切的 `s.Dynamic{BorderColor/BorderStyle/Hover}` 块。cell 的 300ms `EaseInOutCirc` `Opacity+Size` Transition 与 Enter/Exit 保持不变。
  - cell.Children 末尾新增一个 `ui.Box()` 覆盖层：`s.Position(s.Absolute)`、`Left/Top/Right/Bottom(-1)`（相对父级 border 内的 padding box，正好盖住外 1px 边框）、相同 `Radius`、`s.BorderWidth(1)`，`.PassThrough(true)` 不抢点击/焦点；挂 `ui.Animate(&ui.Transition{Animation: uploadHoverColorMotion, Colors: true})` 与 `s.Dynamic`：从原 cell 逻辑迁移状态描边（错误红实线、上传中虚线、其余灰实线），错误/禁用不挂主色；`hovered.Get()` 为真时 hover 色取 `s.Palette.Accent`（colorPrimary）。
- 复用既有 `hovered` 信号（cell.OnHover 写入，原用于显示「移除」文案）；覆盖层透明的其余区域不影响内容。静态像素/布局不变；无新导出 API。状态切换（如 Uploading→Error）的描边色也因同一覆盖层走 300ms Colors；BorderStyle 离散切换（dashed/solid）不补间，与 antd border-color-only 一致。

### 65.3 测试、证据

- 扩展 `ant/uiux_upload_hover_motion_test.go::TestUIUXUploadHoverColorTransitions`，新增第四段 `picture_file_border`（800×420 Tester；`Upload(files=[封面.png], UploadPictureCard())`）。Access RoleButton `移除 封面.png` bounds `{24,24,104,104}`；顶边 y24 最深边框像素 (32,24) 初始 `#d9d9d9`。`Hover("封面.png")` 后 `FrameRequested`，首帧 `#c4cfdd`，逐帧 `#82adea → #4d93f4 → #2e83fa → #1e7bfd → #1777ff → #1677ff`（colorPrimary）停帧；移出 500ms 回 `#d9d9d9`。
- 原 `ant/uiux_motion_r4_test.go::TestUIUXMotionUploadPictureKeepsRow` 之前把错误态切换 `Animating()==false` 当作“不重播 Enter”；现在描边色合法地走 300ms，改为：立即检查 bounds 不变，再 `Advance(400ms)+Frame` 等描边结束后断言 `!Animating()` 且 bounds 仍不变（仍能抓整卡重建）。
- 探针日志 `.audit/r61-picture-border-probe.log`（临时 `ant/r61_picture_border_probe_test.go` 已删）。`go test ./ant -count=1`、`go test ./samples -run '^TestControlScreenshots$' -count=1`（1556 张，静态边框位置/像素无变化）通过；静态门禁/lint/API 兼容/文档覆盖与全量 `go test ./... -count=1` 见收尾日志。

### 65.4 仍保留 / 边界

- 本轮只关闭已选 picture-card 文件格 hover 描边。Upload 列表的文件名/操作图标 `transition: all 300ms`（list.js:37/51）与 list.js:37 文本色路径仍未做；Dragger 的 Colors 对 dragOver 背景的额外补间边界不变（§63.4）。覆盖层让状态切换时描边色也平滑 300ms（新增的合法行为）。
- MyGo ReduceMotion 仅让 moves（Pose/Position/Size）直达，Colors 仍平滑（既有边界）。Steps `current` 状态颜色过渡已由 Round 76（§84）补齐；Table 表头 th/其它 transition（§58.4）、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

> **后续（Round 58，§66）：** 已选 picture-card 的「移除」提示 hover opacity 0→1 300ms 已关闭；list.js:37/51 的文件名/操作图标与 list.js 文本色路径仍未做。

## 66. Round 58：Upload picture-card「移除」提示 hover opacity 300ms 淡入（2026-12-26，goal round 58）

### 66.1 对照与缺口

- antd 6.7.2 `upload/style/picture.js:157-170`：picture-card item hover 时 `actions` 容器 `opacity: 1`，actions 容器声明 `transition: all 300ms`（默认 CSS ease，line 170），初始 opacity 0；图标子项另有 `all 300ms`。
- 本库 `ant/upload.go` 的已选 picture-card 文件格把「移除」提示做成一个始终占位、固定行高的 `ui.Text`（避免 hover 引起高度跳动），其 `s.Opacity(func() { hovered ? 1 : 0 })` 是硬切。这一 hover 提示对应 antd actions 的 0→1 opacity 过渡，但此前没有 `ui.Animate`。

### 66.2 实现

- 在 `ui.Text(loc().UploadRemove).Style(...)` 的 Style 末尾追加 `ui.Animate(&ui.Transition{Animation: uploadHoverColorMotion, Opacity: true})`（复用 300ms `EaseCSS` 共享动画）。hover 只在透明度 0↔1 间渐变；布局占位、字号、Danger 色、文本内容都不变。
- 仅 picture-card 的「移除」提示；没有给 Upload 列表行移除按钮的 `opacity` 加过渡——antd list.js 的 list action 没有声明 opacity transition（仅 icon color `all 300ms`，不是本轮目标），保持瞬时显示。

### 66.3 测试、证据

- 扩展 `ant/uiux_upload_hover_motion_test.go::TestUIUXUploadHoverColorTransitions` 第五段 `picture_file_remove_text_fade`（800×420；`Upload([封面.png], UploadPictureCard())`）。`tt.Find(dl.UploadRemove)` 的 Text bounds `{X:52,Y:95,W:48,H:15.84}`；在矩形内取最深像素的 RGB 和作 opacity 指标（白底/全透明 = 765，全显 Danger #ff4d4f = 255+77+79 = 411）。
- 初始 metric 765（全透明、无帧请求）；`Hover("封面.png")` 后 `FrameRequested`，首帧 727，随后 `608 → 511 → 455 → 425 → 413 → 411` 停帧（中间透明度均异于 765/411）；`MoveTo(4,400)` 移出后 `FrameRequested`，淡出经中间值回 765 停帧。
- 探针日志 `.audit/r62-upload-fade-probe.log`（临时 `ant/r62_upload_fade_probe_test.go` 已删）。`go test ./ant -count=1`、`go test ./samples -run '^TestControlScreenshots$' -count=1`（1556 张 golden，静态无 hover 无变化）通过；静态门禁/lint/API 兼容/文档覆盖与全量 `go test ./... -count=1` 见收尾日志。

### 66.4 仍保留 / 边界

- 只给 picture-card actions 的「移除」提示 opacity 铺了 300ms；list.js:37 的 file name `all 300ms` 已由 Round 67（§75）用持久行 TextColor 继承补齐；list.js:51 的 action icon color transition 已由 Round 69（§77）用持久 AnimatedColor 补齐；picture.js:181 的图标 color hover 尚未迁移（部分还在 `ui.Dynamic` 重建路径上）。Upload 列表的移除按钮 opacity 在 antd 中无 transition，故意保持瞬时。
- MyGo ReduceMotion 仅让 moves（Pose/Position/Size）直达，Opacity/Colors 仍平滑（既有边界）。Steps `current` 状态颜色过渡已由 Round 76（§84）补齐；Table 表头 th/其它 transition（§58.4）、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 67. Round 59：Select 家族下拉选项 300ms 背景过渡（2026-12-26，goal round 59）

### 67.1 对照与缺口

- antd 6.7.2 `select/style/dropdown.js:87` 给 dropdown option 行声明 `background-color 300ms ease`；hover / active 用 `optionActiveBg`（=controlItemBgHover，本库 `#f5f5f5`），selected 用 `optionSelectedBg`（`#e6f4ff`）。
- 本库 Select 家族四控件的下拉选项此前都没有 `ui.Animate`：`ant/select.go` 单选用 `s.Focused(Background(FillTertiary))` + `s.Checked(Background(SelectionBg))`，`ant/select_multi.go` 用 `Focused(Background(SurfaceHover))` + `Checked(SelectionBg)`，`ant/select_search.go` 与 `ant/combobox.go` 用 `s.Dynamic` 在 `Background(SelectionBg)` / `Checked(Background(SurfaceHover))` 间硬切。

### 67.2 实现

- `ant/select.go` 新增包级 `selectOptionColorMotion = ui.Animation{Duration: 300ms, Ease: internal.EaseCSS}`，注释引用 dropdown.js:87。
- 四处 option 行 Style 各追加 `ui.Animate(&ui.Transition{Animation: selectOptionColorMotion, Colors: true})`：Select 单选项、SelectMulti 多项、SelectSearch 可搜索选项（`ui.For` 持久项）、Combobox/Autocomplete 候选。仅给已有 Focused/Checked/Dynamic 背景状态加 300ms 颜色补间；不改 option 高度、padding、字体权重、选中/回调、键盘导航，无新 API。

### 67.3 测试、证据

- 新增 `ant/uiux_select_option_motion_test.go::TestUIUXSelectOptionColorTransitions`，六段：`select_hover`、`select_selected_change`、`selectmulti_hover_and_selected_change`、`selectsearch_hover`、`autocomplete_hover`、`combobox_hover`。
- Select 面板 option Access bounds `{X:29,Y:65,W:182,H:32}`（sample x=199），初始未选白。hover 北京：`#ffffff → #fefefe → #fbfbfb → #f8f8f8 → #f6f6f6 → #f5f5f5`（optionActiveBg）停帧。打开后 active 在旧选中 上海；先 hover 北京移走 active，再 `city.Set("广州")`：旧上海 `#e6f4ff → #e7f4ff → #eef8ff → #f6fbff → #fbfdff → #fdfeff → #ffffff`，新广州 `#ffffff → #feffff → #f7fbff → #eff8ff → #eaf6ff → #e8f5ff → #e6f4ff`，停帧。
- SelectMulti option bounds 宽 216；hover 前端同样经 `#fefefe → … → #f5f5f5`；`tags.Set(["设计"])` 时旧后端 `#e6f4ff→…→#ffffff`、新设计 `#ffffff→…→#e6f4ff` 停帧。SelectSearch / Autocomplete / Combobox 的 option hover（上海 / 北海 / 重启网关）均 `#ffffff → #fefefe → #fbfbfb → #f8f8f8 → #f6f6f6 → #f5f5f5` 停帧。
- 探针日志 `.audit/r63-select-option-probe.log`、`.audit/r63-select-family-probe.log`（临时探针已删）。**截图步骤修正**：`TestControlScreenshots` 发现 `input-08/select-23/select-32` 三个 Autocomplete 示例（`combo:0 type:上/产 wait:200`）在新 transition 的 200ms 中间帧截图，`samples/golden_test.go:142-144` 的 wait 延长为 400ms；只重渲染这三组后所有 PNG 与旧 golden 字节一致（无需更新基线），全 1556 张 `TestControlScreenshots` 通过。
- `go test ./ant -count=1` 通过；静态门禁/lint/API 兼容/文档覆盖与全量 `go test ./... -count=1` 见收尾日志。

### 67.4 仍保留 / 边界

- 这轮只迁选项的 `background-color` 过渡，未改变 active/focus 的语义：鼠标离开下拉后 antd 的 active option 保持高亮（本库同样保持）。antd `option-selected + option-active` 的静态色当时未修；**Round 61 已修**（§69）：选中项同时 active 时取 `controlItemBgActiveHover #bae0ff`（暗色 `#15417e`），不再是 `SelectionBg #e6f4ff`。menu item font-weight 600 是离散切换（antd 未声明 font-weight transition）。
- MyGo ReduceMotion 仅让 moves（Pose/Position/Size）直达，Colors 仍平滑（既有边界）。Steps `current` 状态颜色过渡已由 Round 76（§84）补齐；Upload list.js 文件名/操作图标未做（§66.4）；Table 表头 th/其它 transition（§58.4）、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 68. Round 60：FloatButton / BackTop hover 200ms 颜色过渡（2026-12-26，goal round 60）

### 68.1 对照与缺口

- antd 6.7.2 FloatButton 以 `ant-btn` 外观渲染（`float-button/style/button.js:65-85` 也直接使用 `${antCls}-btn` 选择器）；Button 基础样式 `button/style/index.js:34` 声明 `color / background-color / border-color / box-shadow` 200ms `motionEaseInOut`。因此 FloatButton 的 hover/pressed 配色（含 BackTop 用的默认内容）应从旧色平滑过渡。
- 本库 `ant/feedback_more.go::FloatButton` 复用 `buttonPalette2` 并实现 Hover/Pressed（`Background/TextColor/BorderColor`），但漏了 Button 已有的 `ui.Animate{Animation: internal.MotionMid(), Colors:true, Shadow:true}`。`BackTop` 只是 `FloatButton` 的包装（Up 图标 + 文案），同样缺失。

### 68.2 实现

- `ant/feedback_more.go::FloatButton` 的 `attrs` 追加 `ui.Animate(&ui.Transition{Animation: internal.MotionMid(), Colors: true, Shadow: true})`（`internal.MotionMid()` = 200ms antd ease-in-out，与 Button 同一写法）。Hover/Pressed 的 `Background / TextColor / BorderColor` 与可能变化的 Shadow 都平滑过渡；`BackTop` 自动继承。
- 不改 40px 圆形/方形尺寸、图标/文字布局、Hover/Pressed 目标色、点击/Disabled 语义，无新 API。

### 68.3 测试、证据

- 新增 `ant/uiux_floatbutton_motion_test.go::TestUIUXFloatButtonHoverColorTransition` 两段：`FloatButton(FloatInline(), FloatPrimary())` 与 `BackTop(FloatInline(), FloatPrimary())`（300×220 Tester；Column padding24）。
- 按钮 Access bounds `{24,24,40,40}`；实底纯背景点 (56,44)（右缘内 8px、行中心）。初始 `#1677ff`（colorPrimary）。`MoveTo` hover 后 `FrameRequested`，首帧 `#1878ff`，随后 `#2280ff → #3890ff → #3f96ff → #4096ff`（colorPrimaryHover）停帧；移出后同样请求帧、经过中间色平滑回到 `#1677ff`。FloatButton 与 BackTop 两段均通过。
- 探针日志 `.audit/r64-floatbutton-probe*.log`（临时 `ant/r64_floatbutton_probe_test.go` 已删）。默认 outlined 版在探针里也请求过渡帧（文字/描边颜色变化）；本轮像素断言用实底 primary 的背景变化做量化。`go test ./ant -count=1`、`go test ./samples -run '^TestControlScreenshots$' -count=1`（1556 张，无变化）通过；静态门禁/lint/API 兼容/文档覆盖与全量 `go test ./... -count=1` 见收尾日志。

### 68.4 仍保留 / 边界

- 只补 FloatButton（及 BackTop 包装）的 `Colors + Shadow` 200ms 过渡；antd float-button 的进度/Group 组动效、Badge 数字对 FloatButton 叠加、自定义 tooltip 动效未改。BackTop 的滚动显隐 API 未改（当前由调用方控制）。
- MyGo ReduceMotion 仅让 moves（Pose/Position/Size）直达，Colors 仍平滑（既有边界）。Steps `current` 状态颜色过渡已由 Round 76（§84）补齐；Select option selected+active 静态色已由 Round 61 修复（§69）；Table 表头 th/其它 transition（§58.4）、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 69. Round 61：Select 家族 selected+active 底色更正为 controlItemBgActiveHover（2026-12-26，goal round 61）

### 69.1 对照与缺口

- antd 6.7.2 `select/style/dropdown.js` 的 dropdown option 规则：普通无底、active/hover 用 `optionActiveBg`（=controlItemBgHover，本库 `#f5f5f5`）、selected 用 `optionSelectedBg`（本库 `#e6f4ff`），而 `option-selected + option-active` 叠加用 `controlItemBgActiveHover`（=colorPrimaryBgHover；亮 `#bae0ff`、暗 `#15417e`）。Round 59 只加了 300ms 过渡，选中且 active 的静态底仍是 `SelectionBg`，即 §67.4 留的边界。
- MyGo 的状态没有合并选择器：`SelectBase.Item` 的 `Checked`=已选、`Focused`=实际焦点/active（`SelectParts.Item` 在打开时把焦点给选中项）；`SelectBaseMultiple` 的 active 也是 `Focused`。`ComboboxBase` 正相反：其 `Checked` 是当前高亮（active）。SelectSearch / Combobox / Autocomplete 的选中不是 MyGo 状态，是控件按信号另画，所以要在选中分支里用 `s.Checked(...)` 把 active 时的底色覆盖成 `controlItemBgActiveHover`。

### 69.2 实现

- `ant/select.go` 新增 `selectOptionBackground(t *ui.Theme, selected, active bool, activeBg s.Color) s.Attr`：`selected && active → Background(BgHoverColor(t,t.Accent))`、`selected → Background(SelectionBg(t))`、`active → Background(activeBg)`，否则 `s.Attr{}`（无底）。全部颜色来自主题 token，无新 API。
- 四个 option 的 Style 把原 `s.Focused/s.Checked/Background` 硬切换成一个 `s.Dynamic`：
  - `ant/select.go` 单选（含 SelectGrouped / SelectOf）：`selected.Get() == opt` 且 `item.Focused()`；
  - `ant/select_multi.go`：`slices.Contains(selected.Get(), o)` 且 `item.Focused()`；
  - `ant/select_search.go` 的 `ui.For` 项与 `ant/combobox.go::comboboxCore`（覆盖 Combobox/Autocomplete）：保留 `s.Dynamic` 的选中分支，已选时返回普通 `Background(SelectionBg)` + `s.Checked(Background(BgHoverColor(t,t.Accent)))`；未选时仍是 `s.Checked(Background(SurfaceHover))`（`Checked` = active 高亮，逐项状态，不按值匹配）。
- 移除 option 行上旧的 `s.Focused(...)`/`s.Checked(...)` 底色，改由 Dynamic 按优先级只返回一个 Background；保留 `selectOptionColorMotion` 300ms `EaseCSS` Colors、高度/padding/圆角/布局、选中文字 600 字重与 CheckOutlined、键盘/焦点/AccessSelected 与回调。`item` 先声明再 `item.Style`，使 `s.Dynamic` 闭包能调用 `item.Focused()`。

### 69.3 测试、证据

- `ant/uiux_select_option_motion_test.go` 新增 `TestUIUXSelectOptionSelectedActiveColor` 五段（Select / SelectMulti / SelectSearch / Combobox / Autocomplete），复用 `selectOptionAccess` 的纯背景采样与 `containsOtherThan`：
  - Select 已选“上海”打开并停稳：上海 `#bae0ff`、北京白；`MoveTo` 北京停稳后上海 `#e6f4ff`、北京 `#f5f5f5`；再 `MoveTo` 上海：请求帧，首帧 `#e1f2ff`，经中间色，终态 `#bae0ff`，北京回白。
  - SelectMulti 已选“后端”打开：后端 `#bae0ff`、前端白；悬停前端停稳后后端 `#e6f4ff`、前端 `#f5f5f5`；再悬停后端首帧 `#e1f2ff` → … → `#bae0ff`，前端回白。
  - SelectSearch `city="上海"` 打开：过滤后仅上海，未高亮时 `#e6f4ff`；按 ↓ 高亮它后首帧 `#e1f2ff` → 中间色 → `#bae0ff`。
  - Combobox `q="重启网关"` 打开：已选网关 `#e6f4ff`、服务白；↓ 第一次服务 `#ffffff→…→#f5f5f5`、网关仍 `#e6f4ff`；↓ 到网关后 `#e6f4ff→#e1f2ff→…#bae0ff`、服务回白；指针移到服务后网关 `#bae0ff→#bfe2ff→…#e6f4ff`、服务 `#f5f5f5`。
  - Autocomplete `q="北海"`（过滤后仅北海）打开 `#e6f4ff`；按 ↓ 后 `#e6f4ff→#e1f2ff→…#bae0ff`。
- **golden**：5 个示例×4 主题共 20 张变化：`选择控件/下拉选择 (select-06)`、`多选与可搜索 (select-07)`、`下拉尺寸 (select-33)`、`可清除下拉 (select-39)`、`泛型下拉 (select-41)`。逐像素对比新渲染与旧基线：主差异恰为浅色 `#e6f4ff→#bae0ff`（如 select-06-light-standard 13800 像素）、暗色 `#15325b→#15417e`（13800）；其余为文字/图标抗锯齿随新底色的少量混合差异。按提示删除这 20 张旧 PNG 后重跑 `TestControlScreenshots` 自动重生成，全 1556 张通过。
- 临时探针 `ant/r65_select_selected_active_probe_test.go` 与 `samples/r65_titles_test.go` 已删（日志在 `.audit/r65-*`）。`go test ./ant -count=1` 通过；静态门禁/lint/API 兼容/文档覆盖与全量 `go test ./... -count=1` 见收尾日志。

### 69.4 仍保留 / 边界

- 只改 selected+active 的静态底色；active 在键鼠间如何移动不改。MyGo `ComboboxBase` 打开时不会把已有值设为高亮（需要键入/↓/指针），本轮未改这个焦点/高亮语义；SelectBase 的打开即聚焦选中项保持原样。
- 只给选项 `background-color` 300ms 过渡；文字 font-weight 600 仍是离散切换（antd 未声明字体过渡）。Steps `current` 颜色过渡已由 Round 76（§84）补齐、Upload list.js 文件名/图标、Table 表头其余、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost、ReduceMotion 下 Colors 仍平滑等旧 backlog 不变；整体 goal 保持 active。

## 70. Round 62：Alert 关闭图标 hover 200ms 颜色过渡（2026-12-26，goal round 62）

### 70.1 对照与缺口

- antd 6.7.2 `alert/style/index.js:170-175` 的关闭图标 `.ant-alert-close-icon .anticon-close` 声明 `colorIcon` 与 `transition: color 200ms`（未写 timing-function → CSS 默认 ease）；hover 时 `colorIconHover`（本库对应 `s.Palette.Text`）。
- 本库 `ant/feedback.go::Alert` 的关闭 ButtonBase 只有 `TextColor(internal.TextTertiary(t))` + `Hover(TextColor(s.Palette.Text))`，子 `Icon(Close)` 继承按钮文字色，因此 hover 是瞬时跳变；Alert 外层已有的 300ms `alertMotion` 只做关闭退场 Opacity/Collapse，不带颜色过渡，二者在不同元素上。

### 70.2 实现

- `ant/feedback.go::Alert` 的关闭 ButtonBase（仅 `cfg.closable`）Style 追加 `ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseCSS}, Colors: true})`。使用 `EaseCSS` 而不是 `internal.MotionMid()`（后者是 antd easeInOut，antd 此规则缺省 timing-function 是 CSS ease）。
- 只增加文字色补间（关闭图标继承），初始/终态色、32×32 命中区、Label「关闭」、点击回调与 300ms 退场 `alertMotion` 都不改；无新 API。

### 70.3 测试、证据

- `ant/uiux_alert_exit_motion_test.go` 新增 `TestUIUXAlertCloseIconHoverColorTransition`（480×140 Tester；Column padding24；`ant.Alert("即将关闭的提示", ant.AlertClosable())`）。Access 关闭按钮 RoleButton bounds `{X:427,Y:34.23877,W:16,H:16}`；用 `uploadMinRGBSum` 扫矩形内最深像素的 RGB 和。
- 初始 minSum=`434`（`colorIcon`）；`MoveTo` 按钮中心后请求帧：首帧 `377` → `243` → `180` → `158` → `155`（`colorIconHover`）停帧；移出请求帧：`212` → `343` → `409` → `431` → `434` 停帧，精确回到初始。测试断言初始约 434（400–470）、hover 终态约 155（130–190）、去程/回程都有中间值、回程终态等于初始；既有 Alert 退场/描述内边距/ReduceMotion 三条测试仍通过。
- 临时探针 `ant/r66_alert_closeprobe_test.go` 已删（日志 `.audit/r66-alert-close-probe.log`）。`go test ./ant -count=1`、`TestControlScreenshots`（1556 张，无变化）通过；静态门禁/lint/API 兼容/文档覆盖与全量 `go test ./... -count=1` 见收尾日志。

### 70.4 仍保留 / 边界

- 只补 Alert 关闭图标的 hover 文字色过渡；Alert 的 300ms 退场（既有）与其它 Alert 静态色/布局不变。antd close icon 的 disabled 规则本库 Alert 无 Disabled 选项，不适用。
- MyGo ReduceMotion 仅让 moves（Pose/Position/Size）直达，Colors 仍平滑（既有边界）。Steps `current` 颜色过渡已由 Round 76（§84）补齐、Upload list.js 文件名/图标、Table 表头其余、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 71. Round 63：AllowClear 清除图标 300ms 颜色过渡（2026-12-26，goal round 63）

### 71.1 对照与缺口

- antd 6.7.2 `input/style/index.js:307-337 genAllowClearStyle` 给 `.ant-input-clear-icon` 声明 `colorTextQuaternary` 与 `transition: color 300ms`（未写 timing-function → CSS 默认 ease）；hover 转 `colorIcon`、active 转 `colorText`（focus-visible 也转 `colorIcon`）。
- 本库 `ant/input.go::clearIcon()` 用 12px 圆底 Box 的 `Background` 模拟 antd currentColor 的实心圆叉：初始 `internal.TextQuaternary(t)`、Hover `TextTertiary(t)`、Pressed `t.Text`，但 Box 没有 `ui.Animate`，颜色都硬切。`clearControl(t, …)` 是该圆叉的共享按钮，被 TextInput / TextArea / NumberInput / Combobox / SelectSearch 与 native_skins 共 7 处调用，因此一次修复覆盖多个输入类控件。

### 71.2 实现

- `ant/input.go::clearIcon()` 的圆底 Box Style 追加 `ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseCSS}, Colors: true})`（CSS ease 对齐 antd 缺省时序）。本库被过渡的可视属性是圆底 Box 的 Background（等价 antd SVG 的 currentColor 填充），所以 hover / active / 移出都统一补间。
- 不改 16×16 清除 Button 的命中区、Label（清除内容）、圆叉/白 X 造型、点击清空行为与 `Disabled` / `Readonly` 门控；无新 API。

### 71.3 测试、证据

- `ant/uiux_input_focus_motion_test.go` 新增 `TestUIUXAllowClearIconHoverColorTransition`（360×160 Tester；Column padding24 width240；`ant.TextInput(ui.NewSignal("abc"), ant.AllowClear())`）。Access 清除按钮 RoleButton 名“清除内容” bounds `{X:188,Y:32,W:16,H:16}`；用 `uploadMinRGBSum` 扫按钮矩形内最深像素的 RGB 和（圆底越深越小）。
- 初始 minSum=`573`（`colorTextQuaternary`）；`MoveTo` 按钮中心后请求帧：首帧 `558` → `504` → `462` → `438` → `426` → `420`（`colorIcon`）停帧；移出请求帧：`435` → `489` → `531` → `555` → `567` → `573` 停帧，精确回到初始，输入值仍为 "abc"。测试断言初始约 573（550–600）、hover 终态约 420（400–440）、去程/回程都有中间值、回程终态等于初始。
- 既有 `TestUIUXInputFocusMotionCSSEase` / `TestUIUXNumberInputHoverMotionCSSEase` / `TestUIUXNumberInputStepMotionLinear` 仍通过；`go test ./ant -count=1` 通过；`TestControlScreenshots`（1556 张，无变化）通过。临时探针 `ant/r67_allowclear_probe_test.go` 已删（日志 `.audit/r67-allowclear-probe.log`）。

### 71.4 仍保留 / 边界

- 只补 AllowClear 共享圆叉图标的颜色过渡；PasswordInput 的眼睛图标当时未改（antd `input/style/index.js:411-418` 的 `all 300ms` 颜色路径仍硬切）——**Round 64 已修**（§72）：hover `colorIcon`→`colorIconHover` 与 300ms Colors 已补，保留显示态主色+斜线。其他 Input 的其它 transition（如 TextArea `all 300ms`）与旧 backlog 不变。
- MyGo ReduceMotion 仅让 moves（Pose/Position/Size）直达，Colors 仍平滑（既有边界）。Steps `current` 颜色过渡已由 Round 76（§84）补齐、Upload list.js 文件名/图标、Table 表头其余、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 72. Round 64：PasswordInput 眼睛图标 hover 300ms 颜色过渡（2026-12-26，goal round 64）

### 72.1 对照与缺口

- antd 6.7.2 `input/style/index.js:411-418` 的 `.ant-input-password-icon` 声明 `color: colorIcon`、`transition: all 300ms`（未写 timing-function → CSS 默认 ease）、hover `color: colorIconHover`。antd 运行时 alias `colorIconHover: mergedToken.colorText`，即本库 `s.Palette.Text`；`Password.js` 默认二态用 `EyeOutlined` / `EyeInvisibleOutlined`，两枚 outlined 图标都继承这个颜色。
- 本库 `ant/input.go::PasswordInput` 的内置眼睛 Icon 颜色由 `s.TextColor(func())` 在 shown 时 `s.Palette.Accent`、隐藏时 `internal.TextTertiary(t)` 间切换，且没有 hover 颜色和 `ui.Animate`：此前点击显示是硬切，指针悬停眼睛也不变色。保留现有「Eye + 斜线 + 显示态主色」的二态强化，本轮补 antd 的 hover 色和 300ms 补间。

### 72.2 实现

- `PasswordInput` 的 eye 闭包新增 `hover := ui.NewSignal(false)`，`btn.OnHover(func(in bool) { hover.Set(in) })`。
- Icon 的 `s.TextColor(func())` 优先级改为：hover → `s.Palette.Text`（colorIconHover），否则 shown → `s.Palette.Accent`，否则 `internal.TextTertiary(t)`（colorIcon）。同一 Icon Style 追加 `ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseCSS}, Colors: true})`，hover 进出与点击显示态换色都平滑。
- 不改 PasswordShow/PasswordHide 读屏名、`shown` 信号、点击显示/隐藏、斜线 Draw（仍是 Accent）、掩码输入语义或 16×16 眼睛按钮几何；无新 API。

### 72.3 测试、证据

- `ant/uiux_input_focus_motion_test.go` 新增 `TestUIUXPasswordEyeHoverColorTransition`（480×100 Tester；Column padding20 width Fill；`ant.PasswordInput(ui.NewSignal("secret"), ant.AriaLabel("密码"))`）。Access 眼睛按钮 RoleButton 名 PasswordShow，bounds `{X:432,Y:28,W:16,H:16}`；`uploadMinRGBSum` 扫按钮矩形内最深像素的 RGB 和。
- 初始 minSum=`459`；`MoveTo` 按钮中心后请求帧：首帧 `429` → `330` → `249` → `204` → `177` → `168`（colorIconHover=`Palette.Text`）停帧；移出请求帧：`195` → `294` → `375` → `420` → `447` → `456` → `459` 停帧，精确回到初始。测试断言初始约 459（440–480）、hover 终态约 168（150–190）、去程/回程都有中间值、回程终态等于初始。既有 `TestUIUXPasswordToggleRevealsValue` 仍通过；`go test ./ant -count=1`、`TestControlScreenshots`（1556 张，无变化）通过。
- 临时探针 `ant/r68_password_eye_probe_test.go` 已删（日志 `.audit/r68-password-eye-probe.log`）。文档门禁/lint/API 兼容/全量 `go test ./... -count=1` 见收尾日志。

### 72.4 仍保留 / 边界

- 本轮只补眼睛 Icon 的 hover 颜色过渡与二态换色的平滑；斜线 Draw 仍是固定 Accent（不随 hover 变 colorIconHover），显示态静止色也仍是 Accent 而不是 antd 的 colorIcon（保留原有二态强化）。这两点作为既有视觉适配边界保留。
- 其他 Input transition（例如 TextArea `all 300ms`）与 Steps `current` 颜色过渡已由 Round 76（§84）补齐、Upload list.js 文件名/图标、Table 表头其余、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、ReduceMotion 下 Colors 仍平滑等旧 backlog 不变；整体 goal 保持 active。

## 73. Round 65：Table 可排序表头背景 200ms 过渡（2026-12-26，goal round 65）

### 73.1 对照与缺口

- antd 6.7.2 `table/style/index.js:91`（thead `> tr > th, > tr > td`）与 `:142`（tbody `> tr > th`）都声明 `transition: background-color ${motionDurationMid} ease`，即 200ms CSS ease（`motionDurationMid`=200ms）。
- 本库 `tableColorMotion`（200ms `EaseCSS`）此前只挂在数据行（Round 50，§58）：可排序表头的 ButtonBase 有 `When(sorted→FillSecondary)` 与 `Hover(FillContent)` 的背景，但没有 `ui.Animate`，所以 hover / 已排序状态的表头底色硬切。普通非排序列头只继承 header 的 FillAlter、无状态色变化，这条规则在视觉上是空的。

### 73.2 实现

- `tableColorMotion` 注释补记 thead `index.js:91` 同规则；`ant/table.go` 的 `col.Sortable` header cellStyle 在 `style.When(sorted→FillSecondary)` / `Hover(FillContent)` 后追加 `ui.Animate(&ui.Transition{Animation: tableColorMotion, Colors: true})`。同一 cell 只此一个 Transition，不覆盖子级箭头各自的 300ms sorter 颜色 Animate。
- 仅动背景色；表头高度 52.4、列宽、padding、分隔线 DrawOver、排序箭头颜色/排序语义、可排序 cell 的 RoleColumnHeader 与键盘/点击不变；无新 API。

### 73.3 测试、证据

- `ant/uiux_table_hover_motion_test.go` 追加 `TestUIUXTableHeaderHoverColorTransition`（760×260 Tester；`ant.Table` 三列 `部门/人数/备注`，前两列 Sortable，两行数据）。Access RoleColumnHeader 名「部门」bounds `{X:25,Y:25,W:236.66669,H:52.4}`；在 cell 左上内边距处 (X+4,Y+4)=(29,29) 取纯背景（避开标题/箭头/列分隔线），初始 `#fafafa`（FillAlter）。
- `MoveTo` cell 中心后请求帧：首帧 `#f8f8f8` → `#f3f3f3` → `#f1f1f1` → `#f0f0f0`（FillContent）停帧；移出后 `#f2f2f2` → `#f7f7f7` → `#f9f9f9` → `#fafafa` 回初始。测试断言行去程/回程都有中间底色并最终停帧（hover 抽样期间排序箭头的 300ms 颜色过渡仍在跑，所以帧数略多于背景段）。
- 既有 `TestUIUXTableRowHoverColorTransition` 与 `TestUIUXTableSorterCaret`（排序箭头颜色/排序状态）通过；`go test ./ant -count=1`、`TestControlScreenshots`（1556 张，无变化）通过。临时探针 `ant/r69_table_header_probe_test.go` 已删（日志 `.audit/r69-table-header-probe.log`）。

### 73.4 仍保留 / 边界

- 只补可排序表头背景色路径；非排序列头无状态背景变化故未额外挂动画。Table 其余 CSS transition：filter 下拉 `all 300ms`、fixed 阴影、自定义列/行背景等仍未迁移（§58.4）；expand 图标 transform 已由 Round 75（§83）补齐。
- **Round112 §120 更正**：可排序 `th.ant-table-column-has-sorters` 由更具体的 `sorter.js:11-16 transition: all 300ms` 覆盖通用 thead 的 `index.js:91` 200ms，因此本轮当时用 `tableColorMotion`(200ms) 的时长不对；Round112 改为 300ms CSS ease，行 hover/普通表头仍保留 200ms。
- MyGo ReduceMotion 仅让 moves（Pose/Position/Size）直达，Colors 仍平滑（既有边界）。Steps `current` 颜色过渡已由 Round 76（§84）补齐、Upload list.js 文件名/图标、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 74. Round 66：Breadcrumb 链接文字色 200ms 过渡（颜色专用，背景即时）（2026-12-26，goal round 66）

### 74.1 对照与缺口

- antd 6.7.2 `breadcrumb/style/index.js:25-36` 的链接规则：`color: linkColor`、`transition: color 200ms`（未写 timing-function → CSS 默认 ease）、hover `color: linkHoverColor` + `background: colorBgTextHover`。只对 `color` 声明 transition，hover 背景是即时切换的。
- 本库 `ant/nav.go::Breadcrumbs` 的链接此前在 link ButtonBase 上直接 `s.Hover(s.TextColor(s.Palette.Text), s.Background(internal.FillSecondary(t)))`，没有 `ui.Animate`，文字与背景都硬切。简单给 link 加 `Colors` 会把背景也一起补间（antd 没这条），所以本轮把文字色移到 link 内的内容 Row，改用 GroupHover + Colors 单独过渡；link 只保留 Hover(Background)。

### 74.2 实现

- 每个链接先算 `baseColor`（末项可交互 link → `s.Palette.Text`，否则 `internal.TextTertiary(t)`），linkAttrs 的 Hover 改为只有 `s.Background(internal.FillSecondary(t))`；`link := ui.ButtonBase().Style(linkAttrs...).Group()`。
- link.Children 内包一个 `content := ui.Row().Style(s.Align(s.Center), s.Justify(s.Center), s.TextColor(baseColor), s.GroupHover(s.TextColor(s.Palette.Text)), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseCSS}, Colors: true}))`；原 bcItem 与菜单下拉箭头移进 content.Children。bcItem 的 icon 与文字继承 content 的文字色，因此一起补间。
- 不改链接 padding/margin/radius、分隔符、菜单 hover 打开逻辑（link.OnHover 仍只处理菜单）、整行 wrapping、OnClick/Href、末项纯文本行为或无障碍角色；无新 API。

### 74.3 测试、证据

- 新增 `ant/uiux_breadcrumb_motion_test.go::TestUIUXBreadcrumbLinkColorTransition`（480×100 Tester；Column padding24 Fill；Breadcrumbs 首页(OnClick)/组件(OnClick)/按钮）。`tt.Find("首页")` 文本 rect `{X:24,Y:24,W:28,H:18.47754}`；首页链接按钮 bounds `{X:20,Y:24,W:36,H:18.47754}`；文字用 `uploadMinRGBSum(rect)`，纯背景点取 link 左上 +2：(22,26)。
- 初始文字 minSum=`420`（TextTertiary）、背景白；`MoveTo` 文本中心后请求帧：文字首帧 `333` → `186` → `117` → `90` → `87` 停帧；背景**首帧即为 `#f0f0f0` 并在整个文字过渡期间保持**（断言不参与 Colors）。移出：文字 `159` → `315` → `390` → `417` → `420` 停帧；背景首帧回白并保持。测试断言文字去/回程中间值、终态，以及背景即时切换。
- 既有 `TestBreadcrumbAndTabs`、`TestUIUXR3LeadBreadcrumbLastItemInteractive` 通过；`go test ./ant -count=1`、`TestControlScreenshots`（1556 张，无变化）通过。临时探针 `ant/r70_breadcrumb_probe_test.go` 已删（日志 `.audit/r70-breadcrumb-probe.log`）。

### 74.4 仍保留 / 边界

- 只补 Breadcrumb 链接文字色路径；静态色仍沿用原实现（非末项 TextTertiary / 末项可交互 Text）。link 的 hover 背景即时（与 antd 一致），未对其它 Breadcrumb 像素/分隔符做改动。
- MyGo ReduceMotion 仅让 moves（Pose/Position/Size）直达，Colors 仍平滑（既有边界）。Steps `current` 颜色过渡已由 Round 76（§84）补齐、Upload list.js 操作图标/文件图标、Table expand 图标旋转已由 Round 75（§83）补齐、Table 其余 transition、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 75. Round 67：Upload 列表文件名状态色 300ms 过渡（持久行 TextColor 继承）（2026-12-26，goal round 67）

### 75.1 对照与缺口

- antd 6.7.2 `upload/style/list.js:37` 的 `.ant-upload-list-item-name` 声明 `transition: all 300ms`（未写 timing-function → CSS 默认 ease）；`list.js:82-87` 的 error 态把 `list-item-name` 设为 `colorError`。本库的 Upload 列表文件名在 `ui.Dynamic` 中随 Status 重建：Done 是 direct Text，Uploading/Error 在 Column 中的 Text；旧代码给新 Text 直接 `s.TextColor(nameColor)` 硬切，Dynamic 重建后节点身份不保留，无法在该子 Text 上挂 `ui.Animate`。
- 行本身由 `ForStore` 持久保留，已有 300ms `ui.Animate{Animation: uploadHoverColorMotion(300ms EaseCSS), Opacity: true, Size:true, Colors:true}`（hover / Enter / Exit）。本轮把响应式 `TextColor` 移到这个持久的行 Styles 上，让 Dynamic 重建的新 Text 继承正在补间的行文字色。

### 75.2 实现

- `ant/upload.go` 的 Upload 列表行 `rowAttrs` 追加 `s.TextColor(func() s.Color { f := store.Get(); if f.Status == UploadError { return s.Palette.Danger }; if cfg.disabled { return internal.TextDisabled(t) }; return s.Palette.Text })`。
- 删除 `ui.Dynamic` 内的 `nameColor` 变量和三处文件名 `s.TextColor(nameColor)`；Done 分支的 Text 与 Uploading/Error 分支 Column 内的 name Text 都继承行文字色。现有 row `Colors`（300ms）同时补间 hover 背景与状态文字色，未加第二条 Animate。
- 颜色优先级与旧代码一致：Error→Danger；disabled 时→TextDisabled。不改状态结构、布局/宽度、错误文案、进度条/Percent 动画、删除按钮、点击或读屏语义；无新 API。

### 75.3 测试、证据

- 新增 `ant/uiux_upload_filename_motion_test.go::TestUIUXUploadFilenameStatusColorTransition`（600×260 Tester；Column padding20 Fill；`ant.Upload(ui.NewSignalFunc([]UploadFile{{Name:"a.zip",Path:"/a.zip"}}, slices.Equal))`）。
- `tt.Find("a.zip")` 初始 rect `{X:52,Y:159.87842,W:492,H:18.47754}`（Done）；切 Error 后文件名矩形变 `{X:52,Y:150.95947,W:30.65918,H:18.47754}`（上移到上行），测试固定用初始矩形扫同一行区域（它覆盖 name 仍在的像素、避开 Error 文案红字）。初始 `uploadMinRGBSum=93`（colorText）；`files.Set(Error 网络中断)` 后请求帧，首帧 `105` → `197` → `298` → `359` → `391` → `406` → `411`（colorError）停帧；错误文案出现。再 Set 回 Done：请求帧，首帧 `400` → `307` → `208` → `146` → `112` → `99` → `93` 停帧，文件名矩形回到初始；两向测试均断言行去/回程有中间色、终态及停帧。
- 全 Upload 测试（Percent 动画、picture-card 保持行、hover/允许删除、Disable/Reject 等）通过；`go test ./ant -count=1`、`TestControlScreenshots`（1556 张，无变化）通过。临时探针 `ant/r71_upload_filename_probe_test.go` 已删（日志 `.audit/r71-upload-filename-probe*.log`）。

### 75.4 仍保留 / 边界

- 只补 list.js:37 的文件名状态色路径；list.js:51 的 action icon color transition 已由 Round 69（§77）补齐；picture.js:181 的图标 color hover 仍未做（部分在 Dynamic 重建/Draw 路径上），文件图标在 Error 下的颜色过渡也未新增（antd list.js 对其无 transition 声明）。其它 Upload 颜色/布局保持。
- MyGo ReduceMotion 仅让 moves（Pose/Position/Size）直达，Colors 仍平滑（既有边界）。Steps `current` 颜色过渡已由 Round 76（§84）补齐、Upload list.js 操作图标/文件图标、Table expand 图标旋转已由 Round 75（§83）补齐、Table 其余 transition、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 76. Round 68：Image preview 控制按钮 / 工具条 300ms 过渡（2026-12-26，goal round 68）

### 76.1 对照与缺口

- antd 6.7.2 `image/style/index.js:191-224` 的 `singleBtn`（preview 关闭、上一个、下一个按钮）声明 `transition: all 300ms`（未写 timing-function → CSS 默认 ease）：默认 `colorBgMask@.1`，hover `colorBgMask@.2`，active 回 `.1`。`:306-323` 的 preview actions-action（底部工具条按钮）同样 `all 300ms`，图标默认 `previewOperationColor`（white .65）、hover `.85`；disabled 有专属颜色。
- 本库 `ant/media.go::imagePreview` 的 closeBtn/switchBtn 只有 `s.Background(Mask.Alpha(0.1))` + `Hover(Background(.2))`，没有 `ui.Animate`；切换按钮 atEnd 的 `s.Opacity(.25/1)` 也硬切；工具条 Icon 与 Reset Text 的 `Opacity(.65)` + `GroupHover(.85)` 同样硬切。

### 76.2 实现

- `ant/media.go` 新增包级 `imagePreviewMotion = ui.Animation{Duration: 300ms, Ease: internal.EaseCSS}`，对齐 antd `all 300ms` 缺省 ease。
- 关闭按钮 Style 追加 `ui.Animate{Animation: imagePreviewMotion, Colors:true}`；上一个/下一个切换按钮追加 `{imagePreviewMotion, Colors:true, Opacity:true}`（hover 背景与 atEnd opacity 共用同一条 transition）。
- 底部工具条 `tool` 的 Icon Style 追加 `{imagePreviewMotion, Opacity:true}`；Reset（1:1）Text Style 同样追加 `{imagePreviewMotion, Opacity:true}`。未改 `Opacity(.65/.85)`、按钮尺寸/挂接、预览切换/缩放/旋转/Reset 行为、键盘 ←→、标签或无障碍语义；无新 API。

### 76.3 测试、证据

- 新增 `ant/uiux_image_preview_motion_test.go::TestUIUXImagePreviewControlTransitions`，三子测试（helper 先点「放大预览」并等打开动画停稳）：
  - 关闭按钮 RoleButton「关闭」bounds `{X:436,Y:12,W:32,H:32}`，采样 (452,17)：初始 `#858585`；hover 后 `#838383` → `#818181` → `#808080` → `#7f7f7f` 停帧；移出 `#828282` → `#848484` → `#858585` 回初始。
  - 下一个按钮 bounds `{X:428,Y:160,W:40,H:40}`，采样 (433,180)：hover `#858585 → #838383 → #818181 → #808080 → #7f7f7f` 停帧，返程回 `#858585`（与关闭同 300ms 背景路径）。
  - 放大工具 RoleButton「放大」bounds `{X:202.10498,Y:296,W:32,H:32}`，采样中心 (218,312)：初始 `#c7c7c7`；hover `#c9c9c9` → `#d0d0d0` → `#d6d6d6` → `#d9d9d9` → `#dbdbdb` → `#dcdcdc`（opacity .85）停帧；移出 `#d3d3d3` → `#cdcdcd` → `#cacaca` → `#c8c8c8` → `#c7c7c7` 回初始。测试断言三组去/回程有中间值、精确终态及停帧。
- 既有 Image 测试（缩略图 hover/focus 遮罩、preview 工具条、组图切换/键盘、Bitmap preview）通过；`go test ./ant -count=1`、`TestControlScreenshots`（1556 张，无变化）通过。临时探针 `ant/r72_image_preview_probe_test.go` 已删（日志 `.audit/r72-image-preview-probe*.log`）。

### 76.4 仍保留 / 边界

- 只补 preview 关闭/切换按钮 hover 背景、工具条图标/1:1 文字 opacity（另给切换按钮 atEnd opacity 同一 `all 300ms`）；未改 Image preview 背景 backdrop-filter blur、入场/落场 mask 的其它 antd transition（预览层本身走既有 Dialog 动画）。缩略图 hover/focus 遮罩 300ms 已有。
- MyGo ReduceMotion 仅让 moves（Pose/Position/Size）直达，Colors/Opacity 仍平滑（既有边界）。Steps `current` 颜色过渡已由 Round 76（§84）补齐、Upload list.js 文件图标、Table expand 图标旋转已由 Round 75（§83）补齐、Table 其余 transition、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 77. Round 69：Upload 列表操作图标 error 态颜色 300ms 过渡（持久 AnimatedColor）（2026-12-26，goal round 69）

### 77.1 对照与缺口

- antd 6.7.2 `upload/style/list.js:49-51` 的 actions `iconCls` 声明 `color: actionsColor`（colorIcon）与 `transition: all 300ms`（未写 timing-function → CSS 默认 ease）；`list.js:85-89` 的 error 态把 actions 的 icon（含 `:hover`）设为 `colorError`。因此 Error 态移除（Close）Icon 应从灰色转为 Danger，且是 300ms 补间。
- 本库 `ant/upload.go` 列表操作的 Close Icon 位于随 Status 重建的 `ui.Dynamic` 内，此前 `IconColor(s.Palette.TextMuted)` 恒为灰：Error 态静态色不对也没有过渡；在重建子树上直接挂 `ui.Animate` 无法保留节点身份（与 §75 文件名同一问题）。

### 77.2 实现

- 在 Upload 列表行的 ForStore 闭包（`hovered`/`focused` 旁）创建持久的 `actionColor := ui.AnimateColorTo(func() s.Color { if store.Get().Status == UploadError { return s.Palette.Danger }; return s.Palette.TextMuted }, uploadHoverColorMotion)`（300ms EaseCSS）；它位于 Dynamic 之外，重建前后仍保留同一补间。
- 操作按钮的 Close Icon 从 `IconColor(s.Palette.TextMuted)` 改为 `.Style(s.TextColor(func() s.Color { return actionColor.Get() }))`。Done / Uploading 仍用 TextMuted；Error 转 Danger；:hover 下仍走 button hover 背景，icon 颜色在 Error 自然保持 Danger。不改 20px 按钮/Close 12px 尺寸、Label「移除 a.zip」、点击删除/键盘焦点语义；无新 API。

### 77.3 测试、证据

- 新增 `ant/uiux_upload_action_motion_test.go::TestUIUXUploadActionIconStatusColorTransition`（600×260 Tester；Column padding20 Fill；Upload a.zip Done → Error → Done）。先 hover 文件名让 row hover 显示移除按钮并等行背景 300ms 停稳；RoleButton「移除 a.zip」bounds `{X:552,Y:159.11719,W:20,H:20}`；用 `uploadMinRGBSum` 扫按钮矩形最深像素和。
- Hover 行后初始 minSum=`345`（TextMuted）；`files.Set(Error 网络中断)` 请求帧：首帧 `350` → `387` → `428` → `453` → `464` → `471` → `472`（colorError）停帧；回 Done：`432` → `389` → `369` → `351` → `346` → `345` 停帧回初始。测试断言两端约值（330–360 / 460–480）、中间色、回程精确回初始与停帧。
- **golden**：`缺口控件/上传状态 (extra-29)` 4 主题变化（初始文件含 UploadError，移除图标原为 TextMuted，现为 colorError）。逐像素对比 old/new：仅 21–40 像素，bbox 5–8px，灰色变红（如亮色 compact `#606060→#ff5557`、暗色 `#a7a7a7→#d44244`）。删除这 4 张旧 PNG 后重跑 `TestControlScreenshots` 重生成，全 1556 张通过。
- 全 Upload 测试通过；`go test ./ant -count=1` 通过。临时探针 `ant/r73_upload_action_probe_test.go` 已删（日志 `.audit/r73-upload-action-probe*.log`）。

### 77.4 仍保留 / 边界

- 只补 action icon 的 error 色 300ms；picture.js:181 的图标 color hover 未迁移；文件图标 Error 色过渡未新增（antd list.js 对其无 transition 声明）。Upload 列表动作按钮 opacity 仍按 antd 无 transition（瞬时）设计，未改。
- MyGo ReduceMotion 仅让 moves（Pose/Position/Size）直达，Colors 仍平滑（既有边界）。Steps `current` 颜色过渡已由 Round 76（§84）补齐、Upload list.js 文件图标、Table expand 图标旋转已由 Round 75（§83）补齐、Table 其余 transition、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 78. Round 70：Typography 复制按钮 hover 颜色 300ms 过渡（operationUnit）（2026-12-26，goal round 70）

### 78.1 对照与缺口

- antd 6.7.2 `typography/style/index.js:51-76` 把 `typography-expand / collapse / edit / copy` 操作按钮交给 `style/index.js:145-165` 的 `operationUnit(token)`：声明 `transition: all ${motionDurationSlow}`（300ms；未写 timing-function → CSS 默认 ease），`color: colorLink`、`:hover colorLinkHover`、`:active colorLinkActive`。复制成功态按 `typography/style/mixins.js:250` 起保持 `colorSuccess`（含 hover）。
- 本库已实现的 operationUnit 操作只有复制按钮（`ant/typography.go::withCopyAction` 的 Copy / Check）。其 ButtonBase `.Style` 已有 `s.TextColor(base)`、`s.Hover(s.TextColor(hover))`、`s.Pressed(s.TextColor(pressed))`，但没有任何 `ui.Animate`：hover 从 `colorLink` 到 `colorLinkHover` 硬切。

### 78.2 实现

- `ant/typography.go` 新增包级 `typographyActionMotion = ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseCSS}`，对齐 antd operationUnit 的 `all 300ms` 缺省 ease。
- `withCopyAction` 的 `copyBtn` ButtonBase Style 追加 `ui.Animate(&ui.Transition{Animation: typographyActionMotion, Colors: true})`。Copy 与 Check 两个按钮都经同一 `copyBtn` 构造（`ui.Show(copied, …)`），因此两者均带 300ms Colors；Check（复制成功）三态同为 `colorSuccess`，颜色本身不变。
- 不改 `copyActionColors` 的三态色值、按钮 16×16/图标尺寸、Label、点击/剪贴板、3 秒成功计时、`ui.Show` 的节点切换；无新 API。展开/编辑操作本库未实现，不在本轮。

### 78.3 测试、证据

- 新增 `ant/uiux_typography_action_motion_test.go::TestUIUXTypographyCopyHoverColorTransition`：480×120 Tester，`Row` padding20，`Paragraph("订单号 202411260001", TextCopyable())`，locale zh-Hans。RoleButton「复制」bounds `{X:168.66211,Y:23.0005,W:16,H:16}`；用 `uploadMinRGBSum` 扫按钮矩形最深像素和。
- 初始 minSum=`402`（colorLink `#1677ff` 抗锯齿后约值）。`MoveTo` 按钮中心：请求帧，首帧 `417` → `464` → `502` → `524` → `535` → `540`（colorLinkHover `#69b1ff`）停帧。再移出到 (2,2)：请求帧，首帧 `525` → `479` → `440` → `418` → `407` → `402` 精确回初始并停帧。测试断言静止不请求帧、两端约值（395–410 / 530–550）、两级间有中间色、回程精确回初值、预算内停稳。
- 既有 Typography / Copy 测试全部通过（`TestTypographyCopyTimerResets`、`TestCopyActionColorsFollowOperationUnit`、`TestTitleTypographyOptions`、`TestCopyableButtonInlineWithText`、`TestTypographyThemeAndDensity`）；`go test ./ant -count=1` 通过；1556 张 `TestControlScreenshots` 通过且无静态变化；临时探针 `ant/r74_typography_copy_probe_test.go` 已删（日志 `.audit/r74-*`）。

### 78.4 仍保留 / 边界

- 只补 operationUnit 的 hover 颜色 300ms；本库未实现 Typography 展开/折叠/编辑操作按钮，也未改链接下划线、focus 文字色等 operationUnit 其余属性；复制成功后 `ui.Show` 仍直接换 Check 节点（Success 三态一致，无可见颜色补间）。
- MyGo ReduceMotion 仅让 moves（Pose/Position/Size）直达，Colors 仍平滑（既有边界）。Steps `current` 颜色过渡已由 Round 76（§84）补齐、Upload list.js 文件图标/`picture.js:181` 图标 hover、Table expand 图标旋转已由 Round 75（§83）补齐、Table 其余 transition、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

> **后续（Round147 §155）：** 复制成功/3秒恢复的 Copy↔Check 按钮已补旧态→新态300ms颜色补间；展开/编辑/折叠操作按钮仍未实现，颜色起点为固定链接/success 而非实时悬停色。

## 83. Round 75：Table 展开箭头 300ms ease-out 旋转（持久 Animated angle）（2026-12-26，goal round 75）

### 83.1 对照与缺口

- antd 6.7.2 `table/style/expand.js:47-90` 的 `row-expand-icon` 是带边框方框的 +/− 双线图标：`&::before, &::after` 声明 `transition: transform 300ms ease-out`（CSS ease-out，非 antd motionEaseOut）；展开态 `::after transform: rotate(90deg)`，collapsed 时 `::before rotate(-180deg)` / `::after rotate(0deg)`。
- 本库 `ant/table.go::buildCells` 的展开列此前在 `ui.Dynamic` 内按 `expanded := expandSet.Has(idx)` 直接选 `Icon(Down)` 或 `Icon(Right)`。点击 toggle 会让 tbody 随展开集合重建，箭头节点每次都是新的，因而既无 transform 过渡、也没有中间旋转帧（§58.4 旧 backlog）。本库沿用 Tree 的 Right chevron 近似（非 antd 方框 +/− 双线：`expand Icon` 造型未改，展开仍为朝下观感）。

### 83.2 实现

- `internal/motion.go` 新增 `EaseOutCSS = cubicBezier(0, 0, 0.58, 1)`（CSS “ease-out”），并在运动曲线注释中登记。
- `ant/table.go` 新增 `tableExpandArrowMotion = ui.Animation{Duration: 300ms, Ease: internal.EaseOutCSS}`。在 `cfg.expand != nil` 构造 `hasChild` 后（`ui.Dynamic` 外）对每个分支行创建持久 `expandAngles[i] = ui.AnimateTo(func() float32 { if expandSet.Has(idx) { return 90 }; return 0 }, tableExpandArrowMotion)`（`expandAngles []*ui.Animated`）。
- `buildCells` 的 toggle 箭头改为始终 `Icon(Right, …, TextMuted).Style(style.Rotate(func() float32 { return angle.Get() }))`；label 仍按 expanded 变为 TableExpand / TableCollapse，点击仍是 `expandSet.Toggle(idx)`。tbody 重建后新箭头读同一持久 Animated 的角度继续补间；展开/收起语义/子行显示/缩进/列宽不变。无新公开 API。

### 83.3 测试、证据

- 新增 `ant/uiux_table_expand_arrow_motion_test.go::TestUIUXTableExpandArrowRotation`：600×320，Column padding16，表 1 父 2 子（名称/大小），TableExpandable。RoleButton「展开行」bounds `{X:17,Y:77.71631,W:32,H:32}`；扫按钮内 16×16 区块中 RGB 均 <190 的箭头 ink bbox（避开 hover 底/focus ring）。
- 初始 Right 箭头 bbox `5×8`（高>宽）。点击「展开行」后请求帧，首帧 `6×8` → `6×7` → `7×7` → `8×7` → `8×6` → `8×6` 停帧（宽>高），子行出现、按钮读屏名改「收起行」。点击「收起行」后请求帧，首帧 `8×7` → `7×7` → `6×7` → `7×7` → `6×8` → `6×8` 回高>宽，子行隐藏。抗锯齿级 ±1px 波动属正常，方向由高>宽转宽>高再回高>宽。
- 测试断言两个方向都有中间角度样本、终态方向、停帧、展开/收起后子行文本与 label 语义不变。全部 Table 测试（TableExpandable/递归排序/分页/虚拟化/选择/排序/header hover 等）通过；`go test ./ant -count=1` 通过；1556 张 `TestControlScreenshots` 通过且无静态变化；临时探针 `ant/r79_table_expand_probe_test.go` 已删（日志 `.audit/r79-*`）。

### 83.4 仍保留 / 边界

- 只补展开/收起箭头的 300ms ease-out 旋转（用 Right chevron 旋转 90° 近似 antd 方框 +/− 双线，未复刻 `::before/::after` 两条线的独立 transform 与边框几何）；未改展开列宽/行高/缩进/子行出现时机。
- Table filter 下拉 `all 300ms`（本库无 TableFilter API）、fixed 阴影等其余 transition 未迁；`TableExpandable + TablePageSize` 已支持。MyGo ReduceMotion 仅让 moves 直达，Colors 仍平滑（既有边界）；Steps `current` 颜色过渡已由 Round 76（§84）补齐、Upload list.js 文件图标/`picture.js:181` 图标 hover、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

> **后续（Round158 §166）：** Right chevron 近似已关闭：本轮按 `ExpandIcon.js`/`expand.js` 改为16×16空 button 方框 + 两条独立旋转的1px线（300ms ease-out，折叠+/展开−）；原“Right 高宽”与 hover 底色断言已重写。

## 79. Round 71：Modal 关闭按钮图标/背景 200ms 过渡（hover + active）（2026-12-26，goal round 71）

### 79.1 对照与缺口

- antd 6.7.2 `modal/style/index.js:129-166` 的 `.ant-modal-close` 对 `color` 与 `background-color` 各声明 `transition: … 200ms`（motionDurationMid，未写 timing-function → CSS 默认 ease）。`:280-281` 的 `modalCloseIconColor` / `HoverColor` 取 `colorIcon` / `colorIconHover`；hover 背景 `colorBgTextHover`（白底合成约 `#f0f0f0`），active 背景 `colorBgTextActive`（约 `#d9d9d9`，`:active` 只改背景）。
- 本库 `ant/feedback.go::modalElement` 的 Modal 关闭按钮 Style 只有 `Hover(Background(internal.FillSecondary(t)))`，无 `ui.Animate`；Close Icon 显式固定 `IconColor(internal.TextTertiary(t))`，因此 hover 图标不变色、背景硬切，也没有 active 背景。改前探针：hover `FrameRequested=false`、背景 `#ffffff→#f0f0f0`、minSum `423→399`（只是半透明图标叠在灰底上的合成变化）。

### 79.2 实现

- 按钮 Style 增加 `TextColor(internal.TextTertiary(t))`；`Hover(Background(internal.FillSecondary(t)), TextColor(s.Palette.Text))`；`Pressed(Background(internal.Fill(t)))`；并挂 `ui.Animate(&ui.Transition{Animation: 200ms EaseCSS, Colors: true})`。
- Close Icon 去掉固定的 `IconColor(internal.TextTertiary(t))`，改为继承按钮文字色（同 Alert 关闭按钮：TextTertiary ↔ Palette.Text 对应 colorIcon/colorIconHover）。
- 32px 按钮、top/right 12、圆角、居中图标 16px、Label「关闭」与点击关闭语义不变；不新增 API，静态初态不变。`internal.Fill(t)` 即 antd colorBgTextActive（同 pagination 的 pressed 映射）。

### 79.3 测试、证据

- 新增 `ant/uiux_modal_close_motion_test.go::TestUIUXModalCloseHoverColorTransitions`：Modal 以 `open=true` 创建（640×420，locale zh-Hans），等入场停稳；RoleButton「关闭」bounds `{X:536,Y:112,W:32,H:32}`。背景采样按钮左侧中点 `(b.X+3, cy)`（避开 16px 居中图标），图标色用 `uploadMinRGBSum` 扫整个按钮矩形。
- 初始背景 `#ffffff`、最深色 minSum `423`（中心 `#8d8d8d`）。hover：请求帧，首帧 minSum `354` / bg `#fcfcfc` → `192`/`#f5f5f5` → `123`/`#f1f1f1` → `96`/`#f0f0f0` → `93`/`#f0f0f0` 停帧。
- `tt.Press(center,0)`：请求帧，bg 首帧 `#ebebeb` → `#e0e0e0` → `#dbdbdb` → `#d9d9d9` → `#d9d9d9` 停帧。`tt.CancelPress()`（指针仍在按钮上）：首帧 `#e2e2e2` → `#ebebeb` → `#efefef` → `#f0f0f0` 停帧，且「内容」仍在（取消按下不关闭）。
- 移出到 (2,2)：请求帧，首帧 minSum `312` / bg `#fafafa` → `390`/`#fefefe` → `420`/`#ffffff` → `423`/`#ffffff` 精确回初始并停帧。测试断言静止/各段停稳、初始与 hover 终态约值（395–440 / 75–120）、hover/active/release/leave 中间色、终态精确与停帧。
- 既有 Modal / Feedback 测试（含 `TestUIUXMotionModalEnterExit`、窄窗、长文滚动、Esc、OnCancel）全部通过；`go test ./ant -count=1` 通过；1556 张 `TestControlScreenshots` 通过且无静态变化；临时探针 `ant/r75_modal_close_probe_test.go`、`ant/r75b_modal_close_pressed_probe_test.go` 已删（日志 `.audit/r75-*`）。

### 79.4 仍保留 / 边界

- 只补 Modal 自身关闭按钮的 hover/active 颜色与背景 200ms 路径；未改 Confirm 的关闭策略、时间/尺寸/位置。Drawer 关闭按钮已由 Round 72（§80）补齐；Tour 关闭按钮已由 Round 79（§87）补齐。未对 active 单独采样图标色（antd `:active` 也只改背景，图标沿 hover 的 colorIconHover）。
- MyGo ReduceMotion 仅让 moves（Pose/Position/Size）直达，Colors 仍平滑（既有边界）。Steps `current` 颜色过渡已由 Round 76（§84）补齐、Upload list.js 文件图标/`picture.js:181` 图标 hover、Table expand 图标旋转已由 Round 75（§83）补齐、Table 其余 transition、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 80. Round 72：Drawer 关闭按钮图标/背景 200ms 过渡（hover + active）（2026-12-26，goal round 72）

### 80.1 对照与缺口

- antd 6.7.2 `drawer/style/index.js:145-183` 的 `.ant-drawer-close` 与 Modal 关闭按钮同族：`:152` 默认 `colorIcon`，`:163` 声明 `transition: all ${motionDurationMid}`（200ms，未写 timing-function → CSS 默认 ease），`:174-181` hover 为 `colorIconHover` + `colorBgTextHover`、active 为 `colorBgTextActive`（只改背景）。默认尺寸 24×24（fontSizeLG 16 + paddingXS 8）。
- 本库 `ant/drawer.go` 的 36×36 关闭按钮是有意的项目触控口径（项目中已登记的取舍，antd 24），此前只给 `Hover(Background(internal.FillSecondary(t)))`，无 `ui.Animate`；Close Icon 显式固定 `IconColor(internal.TextTertiary(t))`，hover 不变色、背景硬切、无 active。改前探针：hover `FrameRequested=false`、`#ffffff→#f0f0f0`、minSum `423→399`（仅背景合成）。

### 80.2 实现

- `ant/drawer.go` Drawer 标题栏 closeBtn Style 增加 `TextColor(internal.TextTertiary(t))`；`Hover(Background(internal.FillSecondary(t)), TextColor(s.Palette.Text))`；`Pressed(Background(internal.Fill(t)))`；并挂 `ui.Animate(&ui.Transition{Animation: 200ms EaseCSS, Colors: true})`。
- Close Icon 去掉固定的 `IconColor(internal.TextTertiary(t))`，继承按钮文字色（同 Modal / Alert：TextTertiary ↔ Palette.Text 对应 colorIcon/colorIconHover）。
- 项目口径 36px 触控尺寸、圆角、图标 16px、Label「关闭」与点击关闭语义不变；36×36 与 antd 24×24 的既有取舍继续保留；不新增 API，静态初态不变。

### 80.3 测试、证据

- 新增 `ant/uiux_drawer_close_motion_test.go::TestUIUXDrawerCloseHoverColorTransitions`：Drawer `open=false` 创建（720×400，locale zh-Hans），`open.Set(true)` 等入场停稳；RoleButton「关闭」bounds `{X:660,Y:9.5,W:36,H:36}`。背景采样按钮左侧中点 `(b.X+3, cy)`，图标色用 `uploadMinRGBSum` 扫整个按钮矩形。
- 初始背景 `#ffffff`、最深色 minSum `423`（中心 `#8d8d8d`）。hover：请求帧，首帧 minSum `354` / bg `#fcfcfc` → `192`/`#f5f5f5` → `123`/`#f1f1f1` → `96`/`#f0f0f0` → `93`/`#f0f0f0` 停帧。
- `tt.Press(center,0)`：请求帧，bg 首帧 `#ebebeb` → `#e0e0e0` → `#dbdbdb` → `#d9d9d9` → `#d9d9d9` 停帧。`tt.CancelPress()`（指针仍在按钮上）：首帧 `#e2e2e2` → `#ebebeb` → `#efefef` → `#f0f0f0` 停帧，且「抽屉内容」仍在（取消按下不关闭）。
- 移出到 (2,2)：请求帧，首帧 minSum `312` / bg `#fafafa` → `390`/`#fefefe` → `420`/`#ffffff` → `423`/`#ffffff` 精确回初始并停帧。测试断言静止/各段停稳、初始与 hover 终态约值（395–440 / 75–120）、hover/active/release/leave 中间色、终态精确与停帧。
- 既有 Drawer 测试（`TestDrawerOpensAndCloses`、`TestUIUXDrawerWidthFloorAndFlushHeader`、`TestUIUXMotionDrawerSlide`）全部通过；`go test ./ant -count=1` 通过；1556 张 `TestControlScreenshots` 通过且无静态变化；临时探针 `ant/r76_drawer_close_probe_test.go` 已删（日志 `.audit/r76-*`）。

### 80.4 仍保留 / 边界

- 只补 Drawer 自身关闭按钮的 hover/active 颜色与背景 200ms；保留 36×36 项目触控口径（antd 24）。未改 Confirm 等其它关闭按钮、宽度/布局/关闭策略（Tour 关闭按钮已由 Round 79 §87 补齐）；未单独采样 active 图标色（antd `:active` 只改背景，图标沿 hover）。
- MyGo ReduceMotion 仅让 moves（Pose/Position/Size）直达，Colors 仍平滑（既有边界）。Steps `current` 颜色过渡已由 Round 76（§84）补齐、Upload list.js 文件图标/`picture.js:181` 图标 hover、Table expand 图标旋转已由 Round 75（§83）补齐、Table 其余 transition、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 81. Round 73：Anchor 激活标题文字色 300ms 过渡（持久 AnimatedColor）（2026-12-26，goal round 73）

### 81.1 对照与缺口

- antd 6.7.2 `anchor/style/index.js:29-42` 的 `.ant-anchor-link-title` 声明 `transition: all ${motionDurationSlow}`（300ms，未写 timing-function → CSS 默认 ease），常态 `colorText`，`&-active > title` 为 `colorPrimary`。antd 没有 title hover 底色规则（本地既有非激活项 `Hover(Background(FillSecondary))` 是额外交互，未由 antd 声明）。
- 本库 `ant/feedback_more.go::Anchor` 每条目在 `ui.Dynamic` 内随 `active.Get()` 重建，并在每次重建时用静态 `fg := Text / Accent` 设 TextColor：点击后旧选中项立即变 Text、新项立即变 Accent，无中间色。改前探针初始 minSum：概览 396（激活）、设置 93（未激活）；点击「设置」后立即 概览 93 / 设置 396，随后 6 帧仅是已有墨水条补间（标题无颜色中间帧）。

### 81.2 实现

- `ant/feedback_more.go` 新增包级 `anchorTitleMotion = ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseCSS}`。
- Anchor 的 `for _, it := range items` 循环（`ui.Dynamic` 之外、每项持久作用域）创建 `titleColor := ui.AnimateColorTo(func() style.Color { if it.ID == active.Get() { return style.Palette.Accent }; return style.Palette.Text }, anchorTitleMotion)`；Dynamic 内新建的 Text 改用 `style.TextColor(func() style.Color { return titleColor.Get() })`，删除静态 fg 分支。active 切换导致 Dynamic 重建时，新 Text 读取同一持久 AnimatedColor，继续原补间。
- `current` 仍用于 `item.Current(ui.CurrentLocation)`、非激活项 hover 底色与可访问语义；已有墨水条位置 300ms 过渡、条目高度/宽度/文案/点击回调均不变。无新 API，静态初态不变。

### 81.3 测试、证据

- 新增 `ant/uiux_anchor_title_motion_test.go::TestUIUXAnchorTitleColorTransitions`：500×240，Column padding16，`active="a1"`，三项 概览/明细/设置。`tt.Find` rect：概览 `{X:32,Y:21.76123,W:28,H:18.47754}`、设置 `{X:32,Y:81.76123,W:28,H:18.47754}`；`uploadMinRGBSum` 扫文字矩形。
- 初始：激活概览 `396`、未激活设置 `93`；静止不请求帧。点击「设置」后请求帧，首帧 概览 `364` / 设置 `126` → `262`/`227` → `178`/`311` → `130`/`359` → `106`/`384` → `95`/`394` → `93`/`396` 停帧（旧项 Accent→Text，新项 Text→Accent）。
- 再点击「概览」切回：同样请求帧并经过中间色，终态精确回到 概览 `396` / 设置 `93`，停帧后不再请求。测试断言两端约值（385–410 / 85–105）、双向中间色、终态精确与停稳。
- 既有 Anchor 测试（`TestAnchorSelects`、`TestAnchorInkSlidesOver300ms`、`TestAnchorCurrentSemantics`）全部通过；`go test ./ant -count=1` 通过；1556 张 `TestControlScreenshots` 通过且无静态变化；临时探针 `ant/r77_anchor_title_probe_test.go` 已删（日志 `.audit/r77-*`）。

### 81.4 仍保留 / 边界

- 只补 antd 声明的 `.ant-anchor-link-title` 颜色 300ms；本地非激活项 hover 浅底仍按原样硬切（antd 无此 hover 规则，未为额外交互新增过渡）。墨水条 300ms ease-in-out（具体曲线已由 Round 88 §96 精确对齐为 CSS ease-in-out）与条目几何/滚读语义不变。
- MyGo ReduceMotion 仅让 moves（Pose/Position/Size）直达，Colors 仍平滑（既有边界）。Steps `current` 颜色过渡已由 Round 76（§84）补齐、Upload list.js 文件图标/`picture.js:181` 图标 hover、Table expand 图标旋转已由 Round 75（§83）补齐、Table 其余 transition、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 82. Round 74：NumberInput 步进按钮 active 背景 200ms linear（handleActiveBg）（2026-12-26，goal round 74）

### 82.1 对照与缺口

- antd 6.7.2 `input-number/style/index.js:146-166` 的 step action 声明 `transition: all ${motionDurationMid} linear`（200ms linear），`:active`（未越界/未禁用时）背景为 `handleActiveBg`；`input-number/style/token.js:12` 的 `handleActiveBg: colorFillAlter`。同文件 `:160-162` hover 只把 color 转 `handleHoverColor=colorPrimary`，另 `:205` 起有 hover 高度 50%→60% 几何。本库 Round 27 起有意采用“步进按钮常显、hover 用 SurfaceHover 背景 + Text 色”的发现性简化，不含 antd 的 hover 几何/文字主色。Round 107（§115）已补齐初始/hover/disabled 配色目标；Round 108（§116）已补齐 hover 高度几何；常显仍保留。
- 本库 `ant/input.go::NumberInput` 的 battrs 有 `ui.Animate{200ms, Linear, Colors:true}`（覆盖 hover/到达边界禁用），但没有 `Pressed` 背景。改前探针：RoleButton「增加数值」bounds `{X:92,Y:25,W:21,H:15}`；初始背景 `#ffffff`，hover 停稳 `#f5f5f5`；`tt.Press(center,0)` 后虽然有帧请求，背景全程仍 `#f5f5f5`（无 active 底色），值为 12。

### 82.2 实现

- `ant/input.go` 的步进按钮 battrs 在 `s.Hover(...)` 后补 `s.Pressed(s.Background(internal.FillAlter(t)))`（`internal.FillAlter` 即 colorFillAlter）。沿用按钮已有 `ui.Animate{200ms Linear, Colors:true}`，因此 hover `#f5f5f5` ↔ pressed `#fafafa` 走同一 200ms linear 过渡；无需新增动画变量或 API。（Round 107 §115 已撤销 hover 灰底并改 hover 主色文字；press 仍 FillAlter。）
- 不改既有发现性简化（按钮常显、hover SurfaceHover 背景+Text）、到达边界 Disabled（透明/TextMuted）、按钮尺寸/步进值/键盘/点击逻辑与高度几何。（Round 107 §115 已补齐初始/hover/disabled 配色并撤销 hover 灰底；Round 108 §116 已补齐 hover 高度几何；常显仍保留。）

### 82.3 测试、证据

- 新增 `ant/uiux_numberinput_pressed_motion_test.go::TestUIUXNumberInputStepPressedBackgroundTransition`：360×180，Column padding24，NumberInput 值 12、Range 0–99、AriaLabel「数量」，locale zh-Hans。RoleButton「增加数值」bounds `{X:92,Y:25,W:21,H:15}`；采样点 `(b.X+4, b.Y+b.H/2)`（按钮左侧空背景，避开箭头）。
- 初始 bg `#ffffff`；hover 停稳 `#f5f5f5`。`tt.Press(center,0)`：请求帧，首帧 `#f6f6f6` → `#f7f7f7` → `#f8f8f8` → `#f9f9f9` → `#fafafa` 停帧，此时 value 仍 12。`tt.CancelPress()`：请求帧，首帧 `#f9f9f9` → `#f8f8f8` → `#f6f6f6` → `#f5f5f5` 回 hover 并停帧，value 仍 12。测试断言初始/hover 精确色、按下与取消中间色、终态 handleActiveBg `#fafafa`、停帧及值不被取消的按下修改。
- 既有 NumberInput 测试（`TestUIUXNumberInputHoverMotionCSSEase`、`TestUIUXNumberInputStepMotionLinear`、`TestUIUXNumberInputSteppersAlwaysVisibleInsideFrame`（Round150 §158 改名为 `TestUIUXNumberInputSteppersRevealInsideFrame`，改前用例当时属实）、disabled/readonly、步进/键盘、allowClear、非有限值）全部通过；`go test ./ant -count=1` 通过；1556 张 `TestControlScreenshots` 通过且无静态变化；临时探针 `ant/r78_numberinput_pressed_probe_test.go` 已删（日志 `.audit/r78-*`）。

### 82.4 仍保留 / 边界

- 只补 step action 的 active 背景 colorFillAlter；hover 的发现性简化（SurfaceHover 背景+Text，非 antd 的 colorPrimary 文字）与 hover 高度 50%→60% 几何仍保留（§35.4 旧边界）。未改 disabled/exhausted 透明态、尺寸/布局/步进键盘语义。Round 107（§115）已补齐初始/hover/disabled 配色并撤销 hover 灰底；Round 108（§116）已补齐 hover 高度几何；常显仍保留。
- MyGo ReduceMotion 仅让 moves（Pose/Position/Size）直达，Colors 仍平滑（既有边界）。Steps `current` 颜色过渡已由 Round 76（§84）补齐、Upload list.js 文件图标/`picture.js:181` 图标 hover、Table expand 图标旋转已由 Round 75（§83）补齐、Table 其余 transition、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 84. Round 76：Steps current 切换颜色 300ms 过渡（持久 stepMotion）（2026-12-26，goal round 76）

### 84.1 对照与缺口

- antd 6.7.2 `steps/style/index.js:82-85` 的 `item-title / item-subtitle / item-content / item-rail` 与 `style/icon.js:31-35` 的 `item-icon`（`background-color / border / color / inset / transform`）声明 300ms transition（未写 timing-function → CSS 默认 ease）。`current` 从一步切到下一步时，等待步的图标底/描边/编号/标题/详情/rail 从 wait 灰转 process 主色；hover（Round 49）同用到这组状态色。
- 本库 `ant/steps.go` 的整段 Steps 在 `ui.Dynamic` 中按 current 重建：§57.4 已登记图标/连接线/文字状态即时切换；hover 虽然已有 300ms `GroupHover + ui.Animate`，但 current 重建节点、补间丢失。直接用 `ui.AnimateColorTo` 与既有 `ui.Animate` 会双重缓动，因此把 hover 也并入持久颜色 target，移除 GroupHover 过渡。

### 84.2 实现

- `ant/steps.go` 新增 `stepMotion`：每个 StepItem 一个持久 `hovered *ui.Signal[bool]` 与 8 个 `AnimateColorTo`（`bg、border、fg、numFg、title、content、rail、dot`），由 `stepsMotionSet(t, current, items, cfg)` 在 Steps 顶部（Dynamic 外）创建一次；target 的 `status()` 用 `stepsClampCurrent(current.Get(), len(items))` + `stepsStatusOf` 推导，hover 条件保持 `cfg.onChange != nil && !it.Disabled && hovered.Get() && !active()` 并以原色阶（`HoverColor(t,t.Accent)` / `BgHoverColor` / error 的 Danger 对应 helper）返回。
- 提取 `stepsIconPalette`（原 `stepsIcon` 的 state/disabled filled/outlined 配色 switch）供 AnimatedColor target 与动态绑定共用；`stepsDotColor` 产出点状圆点 target。`stepsIcon` 改为 `m *stepMotion`：bg/border/fg 通过 `s.Background/BorderColor/TextColor(func() s.Color)`，dot 色用 `m.dot`；数字用 `m.numFg`（hover 数字色也从此来），Check/Close/自定义图标用 `m.fg`；删除静态颜色 switch 与 `GroupHover/ui.Animate` hover 分支，状态语义/Label/ring 绘制/尺寸不变。
- 标题/详情（`stepsTitle`、`stepsSection`、横向 inline content、竖向 title/content）改用 `m.title/m.content` 绑定；删除 `stepsTextHover`。`stepsRail` 改收 `m.rail` 动态背景（默认横向与竖向 rail 都过渡）；`stepsClickable` 在可点击非禁用步骤挂 `OnHover` 写 `m.hovered`。`stepsWaveColor` 仍按 nextStep 取色（Wave 跨重建保持）。
- 颜色补间使用既有 `stepColorMotion`（300ms EaseCSS）。current 变化触发 Dynamic 重建，但新节点读取同一组持久 AnimatedColor，从旧值继续补间；无新公开 API，初始静态色/布局不变。

### 84.3 测试、证据

- 新增 `ant/uiux_steps_current_motion_test.go::TestUIUXStepsCurrentColorTransitions`：720×240，Column padding24 width680，三步 StepsClickable，current=0。第二步 item bounds `{296,24,256,56.001}`、标题 rect `{336,28.8,48,22.4}`、内容 rect `{296,58,256,22.001}`；图标底采样 `(b2.X+9,b2.Y+16)`、图标 24×24 矩形 `uploadMinRGBSum`、rail 采样 `(b1.X+176,b1.Y+16)=(200,40)`。
- 初始：title/content minSum `420`、icon minSum `258`、图标底 `#f5f5f5`、rail `#bfbfbf`。`cur.Set(1)` 请求帧，title/content `420→408→312→210→147→114→96→93`；icon min `258→262→302→345→373→387→394→396`，图标底 `#f5f5f5→#f4f5f5→#f0f5f8→#ebf4fb→#e8f4fd→#e7f4fe→#e6f4ff`，rail `#bfbfbf→#b9bcc1→#88a8d4→#5290e8→#3283f5→#217bfb→#1878fe→#1677ff` 停帧。`cur.Set(0)` 回程也经中间色并精确回到 `420/420/258/#f5f5f5/#bfbfbf` 停帧。
- 新增 `TestUIUXStepsOutlinedCurrentColorTransition`（同布局 StepsOutlined）：图标 24×24 minSum 自 wait `573` 经 `566→516→458→426→407→398→396` 停到 process Accent 色，验证 border/fg 的持久补间。既有 `TestUIUXStepsHoverColorTransition` 仍完全通过且像素序列与改前一致（title `8c8c8c→898d90→7c8ea4→6292cc→4495f8→4096ff`；icon `f5f5f5→e9f1f7→d4e9fb→bde1fe→bae0ff`）。
- 全部 Steps 测试（布局变体/状态/点击语义/Wave 跨重建/窄屏）/ `go test ./ant -count=1` 通过；1556 张 `TestControlScreenshots` 通过且无静态变化；临时探针 `ant/r80_steps_current_probe_test.go` 已删（日志 `.audit/r80-*`）。

### 84.4 仍保留 / 边界

- 本轮补 `current` 变化下的图标 bg/border/fg、title/content、默认横向与竖向 rail、dot 颜色（既有 hover 合并到同组 AnimatedColor，hover 行为/像素不变）。**未补**：titleBelow/dot 横向用 `overlay.Draw` 画的 rail 当时仍按 current 重建取静态色、即时切换（已由 Round 77（§85）补齐）；subtitle 静态色（不随 current 变化）；glyph 数字↔Check↔Close 仍是离散替换（antd 亦只过渡状态色）。`Progress` 百分比环未包含。**Round 78 更正**：dot active 的 8→10 在 antd 只改未注册的 CSS 变量 `--icon-size`，`steps/style/icon.js:32` 的 transition 列表不含 width/height（故直径在 antd 也是瞬时）；`transform/inset` 仅在 transition 列表声明，`status.js` 无状态改其值。本库保持 dot 直径/几何瞬时且不新增 transform、inset 动画，非漏迁。
- MyGo ReduceMotion 仅让 moves（Pose/Position/Size）直达，Colors 仍平滑（既有边界）。Upload list.js 文件图标/`picture.js:181` 图标 hover、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 85. Round 77：Steps titleBelow/dot 横向 overlay rail 300ms 过渡（Effect 重绘）（2026-12-26，goal round 77）

### 85.1 对照与缺口

- antd 6.7.2 `steps/style/index.js:82-85` 的 `item-rail` 声明 `transition: all ${motionDurationSlow}`（300ms，缺省 CSS ease）；titleBelow/dot 横向的 rail 同样必须随 current 平滑变色。
- 本库 `ant/steps.go::stepsHorizontal` 的 titleBelow/dot 分支因 rail 跨项，用行级 `overlay.Draw` 画（`cfg.dot` 强制 titleBelow=true），颜色取自构建时 `stepsRailColor(t, stepsRailStatus(items,current,…))`。§84 已让默认横/竖 rail 用持久 `stepMotions[i].rail`，但 overlay 的 Draw 闭包不在样式绑定里：`current.Set(1)` 后整块重建时直接取新态色，rail 从 `#bfbfbf` 一帧硬跳 `#1677ff`（改前探针，720×240 StepsTitleVertical）。

### 85.2 实现

- `stepsHorizontal` 的 overlay.Draw 循环中 `color := stepMotions[i].rail.Get()`（不复用构建期 `stepsRailColor`）。Draw 不是响应式样式绑定，因此紧接着用 `ui.Effect(func() { for i := 0; i+1 < len(items); i++ { stepMotions[i].rail.Get() }; overlay.Repaint() })`：Effect 读取全部 rail AnimatedColor 订阅变化，每次补间帧重绘 overlay。Dynamic 重建时新 overlay 读到同一组持久 rail 值，继续补间。
- 默认横/竖 rail 的 `stepsRail` 路径不动；titleBelow 的 dot 模式共用这条 overlay 路径，因此同步修复。布局/rail 起止几何/宽度/垂直坐标不变；无新公开 API，静态外观不变。`stepsRailColor` 仍由 `stepsMotionSet` 使用（另一路 target）。

### 85.3 测试、证据

- 在 `ant/uiux_steps_current_motion_test.go` 新增 `TestUIUXStepsTitleBelowRailColorTransition`：720×240，Column padding24 Fill，steps `StepsTitleVertical` current=0。以 StepProcess 图标的 bounds `{120,24,32,32}` 取中线 y=40，行内最长 `#bfbfbf` 段 x=155 长185（第一步→第二步 rail），采样 `(247,40)`。
- 初始 rail `#bfbfbf`；`cur.Set(1)` 请求帧，`#bfbfbf→#b9bcc1→#88a8d4→#5290e8→#3283f5→#217bfb→#1878fe→#1677ff` 停帧；`cur.Set(0)` 回程同样经过中间色并精确回到 `#bfbfbf`。测试断言静止不请求帧、两个方向的中间色、终态与停帧。
- 既有 Steps current filled/outlined/ hover/布局/Wave 测试全部通过；`go test ./ant -count=1` 通过；1556 张 `TestControlScreenshots` 通过且无静态变化；临时探针 `ant/r81_steps_titlebelow_probe_test.go` 已删（日志 `.audit/r81-*`）。

### 85.4 仍保留 / 边界

- 只补 titleBelow/dot 横向 overlay rail 颜色（默认横/竖 rail、dot 色等在 §84；subtitle 静态、glyph 数字↔Check↔Close 离散切换、Progress 百分比环仍未补；dot 8→10 的 width/height 与 transform/inset 经 Round 78 更正为 antd 本身无状态过渡，不补）。未改 overlay 线起止/宽度/位置。
- MyGo ReduceMotion 仅让 moves（Pose/Position/Size）直达，Colors 仍平滑（既有边界）。Upload list.js 文件图标/`picture.js:181` 图标 hover、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 86. Round 78：Tag 颜色过渡 200ms 改 CSS ease（含 Steps dot 几何边界更正）（2026-12-26，goal round 78）

### 86.1 对照与缺口

- antd 6.7.2 `tag/style/index.js:32` 的 `.ant-tag` 与 `:42-50` 的 `.ant-tag-close-icon` 都声明 `transition: all ${motionDurationMid}`（200ms，未写 timing-function → CSS 默认 ease）。`&:hover` 把关闭图标 `colorIcon` 改为 `colorTextHeading`。
- 本库 `ant/display.go::Tag` 在 Tag 本体和关闭图标各用 `ui.Animate(&ui.Transition{Animation: internal.MotionMid(), Colors:true})`；`internal.MotionMid()` 是 200ms **antd motionEaseInOut**（实为 cubic-bezier(0.645,0.045,0.355,1)，见 internal/motion.go）。旧探针（360×120、`Tag("可关闭", TagClosable())`）最暗像素红通道：初始 156 → 96ms Advance 后 86 → 终态 70，progress 0.814（与 EaseAntdInOut(.64)=0.8205 相符），而非 CSS ease(.64)=0.9103；确认曲线缺失而非硬切。

### 86.2 实现

- `ant/display.go` 新增包级 `tagColorMotion = ui.Animation{Duration: 200ms, Ease: internal.EaseCSS}`，并把 Tag 本体的 `ui.Animate`（Colors+Opacity）与关闭图标的 `ui.Animate`（Colors）从 `internal.MotionMid()` 换为 `tagColorMotion`。
- 不改任何颜色/尺寸/GroupHover 状态、Tag 静态外观、Wave 或回调语义；无新 API。`internal.EaseCSS` 已存在，本轮不改 internal。

### 86.3 测试、证据

- 新增 `ant/uiux_tag_close_motion_test.go::TestUIUXTagCloseHoverColorCSSEase`：360×120，Row padding24，`Tag("可关闭", TagClosable())`，locale zh-Hans；RoleButton「关闭」bounds `{X:71,Y:26.5,W:16,H:16}`，最暗像素 `(76,32)`（`stepsDarkestPixel`）。
- 初始红通道 156；`tt.Hover(关闭)` 后请求帧；`tt.Advance(96ms)` 采样 78（仍在过渡中），`tt.Advance(204ms)` 终态 70 并停帧。按红通道 progress=`(156−78)/(156−70)=0.907`，对齐 CSS ease 理论 `EaseCSS(0.64)=0.910`（旧 easeInOut 约 .814）；测试断言 |progress−0.910|≤0.04、非硬切/终态、停帧。另执行 `Advance(16ms)` 确认 hover 结束后不再请求帧。
- 既有 Tag / Display1 相关测试全部通过（TagPresetFill、TagColorCustomFill、TagVariants、Display1TagGeometry、ClickWaveTag、TagOnClickCloseDoesNotBubble 等）；`go test ./ant -count=1` 通过；1556 张 `TestControlScreenshots` 通过且无静态变化；临时探针 `ant/r82_tag_close_probe_test.go` 已删（日志 `.audit/r82-*`）。

### 86.4 边界与更正

- 只修 Tag 两处 200ms 过渡曲线（Tag 本体同为 CSS ease，但当前 Tag API 没有会改其颜色/透明度的状态切换，故像素测试针对可观察的关闭图标 hover）。不改 Tag 的颜色/几何/尺寸/动作语义；Wave 的 400ms 慢速环（§wave）另属既有已对齐项。
- **Steps dot 几何更正**：`steps/style/progress-dot.js:31-47` 的 dot active 通过 `--icon-size` 变量从 dotSize=8 改 dotCurrentSize=10；`steps/style/icon.js:32` 的 transition-property 只有 `background-color, border, color, inset, transform`，不含 width/height，且 CSS 自定义属性未注册为可动画。`steps/style/status.js` 不改变 transform/inset（全仓仅 `progress-dot.js:42` 的固定 translate 和 `progress.js:28` 的静态 inset）。所以 dot 8→10 直径在 antd 也瞬时，`transform/inset` 无状态值可过渡；本库保持瞬时并不是漏迁，前两节旧边界已按此更正，不新增假动画。
- MyGo ReduceMotion 仅让 moves（Pose/Position/Size）直达，Colors 仍平滑（既有边界）。Upload list.js 文件图标/`picture.js:181` 图标 hover、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 87. Round 79：Tour 关闭按钮对齐 antd（22×22 / colorIcon / #f0f0f0 hover / 200ms CSS ease）（2026-12-26，goal round 79）

### 87.1 对照与缺口

- antd 6.7.2 `tour/style/index.js:65-87` 的 `.ant-tour-close`：`color: colorIcon`、`background: none`、无边框、`width/height: closeBtnSize`、`borderRadiusSM`；`transition: color/background-color ${motionDurationMid}`（200ms，未写 timing-function → CSS 默认 ease）；`&:hover { color: colorIconHover; background-color: colorBgTextHover }`，`&:active { background-color: colorBgTextActive }`，并有 `genFocusStyle`。`tour/style/index.js:197-199` 的 `prepareComponentToken` 定义 `closeBtnSize = token.fontSize * token.lineHeight`（默认 14×1.5715≈22）。
- 本库 `ant/feedback_more.go::Tour` 此前直接复用 `Button("", ButtonText(), ButtonIcon(Close), Size(Small), …)`：Small 按钮 24×24（`internal.ControlHeight`），初始/文字为正文色、BgHover 为 `internal.FillTertiary`（#f5f5f5）、active 为 Fill、过渡来自 ButtonBase 的 `internal.MotionMid()`（200ms antd motionEaseInOut）。旧探针（800×500：背景 App 按钮 + Tour，`open=false→true` 等入场停稳，locale zh-Hans）量得 RoleButton「关闭」bounds `{X:731,Y:338.999,W:24,H:24}`、初始 minSum 123、bg #ffffff；hover 背景 `#fcfcfc→#f7f7f7→#f5f5f5` 停帧、minSum 123→117；按下背景 `#f4f4f4→#ededed→#dedede→#d9d9d9` 停帧。与 antd 的尺寸、初始图标色、hover 色及曲线均不一致。

### 87.2 实现

- `ant/feedback_more.go` 新增包级 `tourCloseColorMotion = ui.Animation{Duration: 200ms, Ease: internal.EaseCSS}`，并放在 `Tour` 的 godoc 之前（不截断其注释）。
- Tour 关闭 Button 改为先建 `closeBtn := Button("", ButtonText(), ButtonIcon(Close), Size(Small), AriaLabel(loc().Close), OnClick(...))`，再后置 `closeBtn.Style(...)` 覆盖分层：`style.Width(t.FontSize*bodyLineHeight)`、`style.Height(...)`、`TextColor(internal.TextTertiary(t))`、`Hover(Background(internal.FillSecondary(t)), TextColor(style.Palette.Text))`、`Pressed(Background(internal.Fill(t)), TextColor(style.Palette.Text))`、`ui.Animate(&ui.Transition{Animation: tourCloseColorMotion, Colors: true})`。
- `internal.TextTertiary`/`Palette.Text`/`FillSecondary`/`Fill` 对应 antd `colorIcon`/`colorIconHover`/`colorBgTextHover`/`colorBgTextActive`；Small 的圆角仍为 `ControlRadius(Small)=4`（=borderRadiusSM），图标仍继承按钮 TextColor（图标字号 = Small ControlFont = t.FontSize = 14）。保留 Button 的 RoleButton、可读 Label、焦点/键盘激活、点击关闭、透明描边与图标尺寸；无新公开 API。后置 `Style` 的同名常量层覆盖 Button 自身的 Width/Height/颜色与 Transition（MyGo 的 style 分层语义，见 `Element.Style`）。

### 87.3 测试、证据

- 新增 `ant/uiux_tour_close_motion_test.go::TestUIUXTourCloseColorAndGeometry`：800×500、背景 App 按钮 + `Tour(open, …)`，`open=false→true` 等入场停稳。关闭 RoleButton bounds `{X:732.999,Y:340.998,W:22.000977,H:22.001007}`（旧 24×24），初始 bg #ffffff、`uploadMinRGBSum` 435（旧 123，TextTertiary/colorIcon）；静止不请求帧。
- hover 请求帧；`tt.Advance(96ms)`（同 Tag 测试的取样时点）背景 R `255→241→240`（#ffffff→#f1f1f1→#f0f0f0），minSum `435→141→117`，96ms 采样时仍请求帧、300ms 停帧且终态精确 #f0f0f0。背景 R progress=`(255−241)/(255−240)=0.933`，对 `EaseCSS(.64)=.910`（8bit 量化；旧 easeInOut 理论约 .821，会偏离 .04 容差）；测试断言 |progress−.910|≤.04。
- `tt.Press(center,0)` 后逐帧：`#ebebeb→#e0e0e0→#dbdbdb→#d9d9d9→#d9d9d9` 停帧；`tt.CancelPress()` 后：`#e2e2e2→#ebebeb→#efefef→#f0f0f0→#f0f0f0` 停帧，精确回 hover 色；各段断中间色/终态/停帧，hover 结束再 Advance(16ms) 不请求帧。全 Tour 测试（`TestTourInternalCurrent`、`TestTourSteps`、`TestTourKeyboardAndModalFocus`、`TestUIUXMotionTourEnterExit`）通过；`go test ./ant -count=1` 通过；临时探针 `ant/r83_tour_close_probe_test.go` 已删（日志 `.audit/r83-*`）。
- `go test ./samples -run '^TestControlScreenshots$' -count=1`：1556 张中仅 4 张 `feedback-12-{light,dark}-{standard,compact}.png`（「引导文案」Tour）变化，系 24→22 的静态尺寸 + TextTertiary 初色导致；已用 Pillow 比对旧/新 bbox（如 light standard 旧白底 179–334 → 新 181–334，底边固定、卡片因 header 行矮 2px；dark compact 仅 73 px 图标区 x431–442、y238–247 变化），确认后重建这 4 张并核对与审过的新图 SHA256 一致，重新跑全套通过。

### 87.4 仍保留 / 边界

- 只对齐 Tour 关闭按钮自身：尺寸 22×22、圆角/图标字号沿用原 Button Small、初始/hover/active 色及 200ms CSS ease。Round 79 时关闭按钮仍在 header Row 的流式布局中（Grow 标题 + Gap 8）；此后 Round 80（§88）已把它改为 antd `.ant-tour-close` 的绝对定位（top/right=padding）并把 header 宽度改为 calc(100%−closeBtnSize)，24→22 的卡片高度问题随之解决。Tour 卡片定位/目标镂空（待公开 target/placement API）、方向键候选/卡片布局等既有边界不变。
- 不改 Confirm 策略，不改 Tour 其它按钮/文案/回调/退出动画/焦点隔离。ReduceMotion 仅让 moves 直达、Colors 仍平滑（既有引擎边界）。
- MyGo ReduceMotion Colors 仍平滑；Upload list.js 文件图标/`picture.js:181` 图标 hover、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 88. Round 80：Tour 关闭按钮绝对定位 + header 宽度 calc(100%−closeBtnSize)（2026-12-26，goal round 80）

### 88.1 对照与缺口

- antd 6.7.2 `tour/style/index.js:65-79` 的 `.ant-tour-close` 是 `position:absolute; top:padding; insetInlineEnd:padding`，不占 header 的流式宽度；`:96-102` 的 `.ant-tour-header` 声明 `width:calc(100% - closeBtnSize)`（并 `wordBreak:break-word`）。Round 79 后本库仍把关闭 Button 放在 header Row 里（Title `Grow(1)` + Close + `Gap(t.Space(2))`）：标题内容宽被减少 closeBtnSize+gap=30。
- 改前探针（800×500，Light standard，RoleDialog panel 520 宽）：短标题 panel `{X:256,Y:319.998,W:520,H:156.00201}`、标题 rect `{X:277,Y:341.43988,W:447.99902,H:21.117188}`；close `{X:732.999,Y:340.998,W:22.000977,H:22.001007}`，距 panel 上/右各 21（1px 边框+20px padding）。长标题（31 字）panel `{256,299.76462,520,176.23538}`、标题 `{277,320.76462,447.99902,42.234375}`；close `{732.999,320.76462,22.000977,22.001007}`，仍距上/右 21。即标题宽 448=panel 内宽478−close22−gap8，antd 的 header 宽度基准应为456=478−close22；关闭按钮仍参与 header Row 的流式布局。

### 88.2 实现

- `ant/feedback_more.go::Tour` 在 `panel.Children` 内先算 `closeSize := t.FontSize * bodyLineHeight`（Light standard 22.000977）。header Row 改为 `Width(Fill), Align(Center), MinHeight(closeSize), Padding(0, closeSize, 0, 0)` 并去掉原 `Gap(t.Space(2))`；title 仍是唯一 flow 子级（Grow(1) 占满 header 内容宽）。`PaddingEnd=closeSize` 等价 antd `header width:calc(100%-closeBtnSize)`；`MinHeight(closeSize)` 保持 antd 14×1.5715 标题行高（约22），避免去掉22px按钮后短标题行缩到21.117、整卡矮 0.885px。
- 关闭 Button 从 header.Children 移出，成为 panel 的直接子级（在 head 之后、Description 之前）。它的 Style 在 Round 79 的尺寸/三态色/`tourCloseColorMotion` 之前新增 `style.Position(style.Absolute), style.Top(t.Space(5)), style.Right(t.Space(5))`。MyGo 绝对定位按父级 border 内沿（padding box）起算：1px panel 边框+20px padding → 距 panel 上/右 21，与旧 flow 位置逐像素一致。保留 Button 的 RoleButton、Label/关闭动作、焦点/键盘与 Wave；圆角/图标/`closeSize` 不变；无新公开 API。像素 raster 与 1556 张 golden 无变化。

### 88.3 测试、证据

- 在 `ant/uiux_tour_close_motion_test.go` 新增 `TestUIUXTourCloseAbsolutePositionAndHeaderWidth`，short「欢迎」/ long 31 字两子测（800×500，open→true 停稳，locale zh-Hans）：RoleDialog panel 520 宽，RoleButton「关闭」距 panel 上/右均 `21.000`（容差 .1）；标题宽 `455.999`（旧 448）且等于 `panel.W−42−closeButton.W`（容差 .25，范围 455–457）；长标题高 42.234>40 确认换行、标题 Y 与关闭按钮 Y（320.765）在 .2 内一致（absolute 不随 header 高度移动）。改后探针确认短/长 panel H 仍 156.00201/176.23538，close bounds 仍 `{732.999,340.998,22.000977,22.001007}` / `{732.999,320.76462,…}`。临时探针 `ant/r84_tour_layout_probe_test.go` 已删（日志 `.audit/r84-*`）。
- 现有 `TestUIUXTourCloseColorAndGeometry` 仍通过（bounds/颜色/96ms CSS-ease 进度 .933/按下序列/停帧）；全 Tour 测试（`TestTourInternalCurrent`、`TestTourSteps`、`TestTourKeyboardAndModalFocus`、`TestUIUXMotionTourEnterExit`）通过；`go test ./ant -count=1` 通过；1556 张 `TestControlScreenshots` 通过且无静态变化。

### 88.4 仍保留 / 边界

- 本轮只把 Tour 关闭按钮移出 header flow、改为 antd 的 absolute top/right=padding，并用 header 右留白补 `calc(100%−closeBtnSize)`；未改关闭按钮自身的尺寸/颜色/200ms CSS ease（Round79），也未改 Tour 的定位（右下浮动、无 target/placement API）、文字样式、统一 panel padding20 与其它 padding/结构拆分（antd 的 inner/header/description/footer 各自 padding 未重写）。
- 不改 Confirm/Tour 其它按钮、文案、回调、入退场动画或焦点隔离；ReduceMotion 仅让 moves 直达、Colors 仍平滑（引擎边界）。Upload list.js 文件图标/`picture.js:181` 图标 hover、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 89. Round 81：CardHoverable 200ms 阴影/边框过渡改 CSS ease（2026-12-26，goal round 81）

### 89.1 对照与缺口

- antd 6.7.2 `card/style/index.js:253-259` 的 `.ant-card-hoverable` 声明 `transition: box-shadow 200ms, border-color 200ms`（`motionDurationMid`，未写 timing-function → CSS 默认 ease）：hover 时 `borderColor:transparent` 并换成 `boxShadow:cardShadow`。本库 `ant/display.go` 的 CardHoverable 已有 `Hover(Transparent border, cardShadow)` + `ui.Animate(&ui.Transition{Animation: internal.MotionMid(), Shadow: true, Colors: true})`，但 `internal.MotionMid()` 是 200ms **antd motionEaseInOut**（EaseAntdInOut，见 `internal/motion.go`），与 antd 的 CSS 默认 ease 不一致。
- 旧探针（300×200，Column padding16，`Card("悬停查看", Paragraph("说明"), CardHoverable())`）：初始底边框为 `colorBorderSecondary` #f0f0f0，静止不请求帧；Hover 后请求帧，96ms 采样底边框 `#fcfcfc`，300ms 终态白色并停帧。边框红通道 progress=`(240−252)/(240−255)=0.80`，对 EaseAntdInOut(.64)=.821（8bit 量化），而非 CSS ease(.64)=.910。阴影下方固定像素轨迹随模糊/透明度非线性（最高差异像素 .745），不用于曲线断言。

### 89.2 实现

- `ant/display.go` 新增包级 `cardHoverMotion = ui.Animation{Duration: 200ms, Ease: internal.EaseCSS}`（对齐上述 card/style 的默认 ease），并把 CardHoverable 的 `ui.Animate` 从 `internal.MotionMid()` 换为 `cardHoverMotion`；仍为同一 `Shadow:true, Colors:true` 过渡(200ms)、同一 hover 目标（透明边框 + cardShadow 三层阴影）、同尺寸/布局/语义，无新 API。`display.go` 中 `MotionMid()` 仅此一处使用，无其它 Card 过渡被改。

### 89.3 测试、证据

- 新增 `ant/uiux_card_hover_motion_test.go::TestUIUXCardHoverBorderCSSEase`（300×200，Light standard，locale zh-Hans）：从初始图底向上扫描一条 ≥120px 的 #f0f0f0 连续底边框横线并取中点（避开圆角）。Hover 后 96ms 采样：`240→254→255`，R progress=`(240−254)/(240−255)=0.933`，对 `EaseCSS(.64)=.910`（旧 EaseAntdInOut 同点为 .80）；测试断言 |progress−.910|≤.04、中间非端点、终态 #ffffff、300ms 停帧及 hover 后 Advance16ms 不再请求帧。
- 全 Card 测试通过（`TestDisplay1CardHoverableShadow`、`TestDisplay1CardStateCombinations`、`TestCardLayout` 等）；`go test ./ant -count=1` 通过；1556 张 `TestControlScreenshots` 通过且无静态变化；临时探针 `ant/r85_card_hover_probe_test.go` 已删（日志 `.audit/r85-*`）。

### 89.4 仍保留 / 边界

- 只修 CardHoverable 的 200ms 阴影/边框过渡曲线（同一时长、目标与阴影不变）；未迁 `card/style/index.js:72` 的 CardGrid `all 200ms`，也未给 `card-actions`/`card-meta` 的 a/icon hover color 200ms 新加相应路径（本地 actions 内容为调用方任意闭包，沿用既有实现）。Card 尺寸/内边距/阴影形状/标题/extra/actions 布局未改。
- MyGo ReduceMotion 仅让 moves 直达，Colors/Shadow 仍平滑（既有边界）。Upload list.js 文件图标/`picture.js:181` 图标 hover、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

> **后续（Round146 §154）：** `CardActionsEach` 已补裸文本/图标的默认描述灰、hover 主色与200ms CSS ease Colors；旧 `CardActions(fn)` 的整体闭包和 `card-meta` 仍保留。

## 90. Round 82：Radio 外环 hover 200ms 过渡改 CSS ease（2026-12-26，goal round 82）

### 90.1 对照与缺口

- antd 6.7.2 `radio/style/index.js:143-158`：`.ant-radio` 外环本体（16px）有 `transition: all ${motionDurationMid}`（200ms，未写 timing-function → CSS 默认 ease）；`:188-189` 的未禁 hover 设 `borderColor: colorPrimary`。内点 `:after`（`:161-174`）另走 `300ms motionEaseInOutCirc`，不在本轮改动。
- 本库 `ant/checkbox.go` 的 Radio 外环 `dot`（16px Box）此前挂 `ui.Animate(&ui.Transition{Animation: internal.MotionMid(), Colors: true, Shadow: true})`——`internal.MotionMid()` 是 200ms antd EaseAntdInOut，注释只记“圆环另走 200ms”。旧探针（360×140，Column padding24，`val="b"`，RadioGroup：甲/乙/丙）RoleRadio「甲」bounds `{24,24,38,18.47754}`；`Hover("甲")` 后 `FrameRequested=true`，96ms 像素 `(31,25)`：`#dadada(218,218,218) → #3c8bf8(60,139,248) → #1a79ff(26,121,255)`，R/G/B progress `.823/.814/.811`，与 EaseAntdInOut(.64)=.821 相符而非 CSS ease(.64)=.910。静止不请求帧，300ms 停帧。

### 90.2 实现

- `ant/checkbox.go` 顶部新增 `radioRingColorMotion = ui.Animation{Duration: 200ms, Ease: internal.EaseCSS}`；把 Radio 外环 `dot` 的 `ui.Animate` 从 `internal.MotionMid()` 换为 `radioRingColorMotion`（仍 `Colors:true, Shadow:true`、200ms）。内点 300ms EaseInOutCirc 路径不动；尺寸/圆角/颜色/disabled/未选 hover 目标（border→Accent）与点击/焦点/波形语义不变，无新 API。

### 90.3 测试、证据

- 新增 `ant/uiux_radio_ring_motion_test.go::TestUIUXRadioRingHoverCSSEase`（360×140，Column padding24，val="b"，RadioGroup 甲/乙/丙）：对未选「甲」`Hover` 后 96ms 在 RoleRadio bounds 内扫描变化最大像素，得 `(31,25)`；R `218→43→26`，progress `.911`，对 `EaseCSS(.64)=.910`（旧 EaseAntdInOut 同点约 .821）。断言中间非端点、终态主色色相、300ms 停帧、之后 Advance16ms 不再请求帧；静止不请求帧。
- 全 Radio/Checkbox 测试通过（`TestRadioGroupSelection`、`TestUIUXSelectionRadioGroupHorizontal`、`TestUIUXClickWaveRadioQuick`、Checkbox 组/重建/禁用等）；`go test ./ant -count=1` 通过；1556 张 `TestControlScreenshots` 通过且无静态变化；临时探针 `ant/r86_radio_hover_probe_test.go` 已删（日志 `.audit/r86-*`）。

### 90.4 仍保留 / 边界

- 只改 Radio 外环的颜色过渡曲线；内点 300ms EaseInOutCirc、200ms 时长、目标色、圆形尺寸、焦点环/点击 Wave/选中逻辑均不动。另记录未改的静态目标差异：antd `radio/style/index.js:191-193` 选中 hover 时背景为 `colorPrimaryHover` 且 border 为 `transparent`，本库选中分支当前 hover 仍把 border 设为 HoverColor(Accent)（`s.Hover(...BorderColor(hover))`）——这属静态 hover 目标，本轮只为曲线改名；该目标差已由 Round 93 §101 补齐。
- MyGo ReduceMotion 仅让 moves 直达，Colors 仍平滑（既有边界）。Upload list.js 文件图标/`picture.js:181` 图标 hover、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 91. Round 83：Segmented 分段 hover/pressed 200ms 过渡改 CSS ease（2026-12-26，goal round 83）

### 91.1 对照与缺口

- antd 6.7.2 `segmented/style/index.js:76-107`：`.ant-segmented-item` 的 `color` 为 200ms transition（:80），`&::after` 的 `opacity` / `background-color` 也是 200ms（:107）；均 `motionDurationMid` 未写 timing-function → CSS 默认 ease。只有 thumb 的 `transform`/`width` 是显式 `300ms motionEaseInOut`（:198-201）。本库 `ant/segmented.go` 的 item 级 `ui.Animate{Animation: internal.MotionMid(), Colors:true}`（原 :97）用 200ms antd EaseAntdInOut，管的是 Hover/pressed 背景（FillSecondary/Fill）等 Colors；thumb 的 `thumbAnim` 已用 300ms EaseAntdInOut，正确。
- 旧探针（420×180，Column padding24，val=1，Segmented 一/二/三）：未选「一」label rect `{37,30.76123,14,18.47754}`，采样点 `(31,40)` 初始 `#f5f5f5`(245)。Hover→96ms=241→300ms=240（query req=true→false），5 个 RGB 阶的 8bit 量化把旧 .821 与 CSS .910 都压到 .8/1.0，不能判曲线。改以 hover 停稳（#f0=240）后 `tt.Press(pt,0)`（自带一次 Frame，不再额外 Frame）→96ms=221→300ms=217（#d9d9d9，colorFill）：旧 progress `(240−221)/(240−217)=.826`，对应 EaseAntdInOut(.64)=.821（新 CSS ease 应 .910）。

### 91.2 实现

- `ant/segmented.go` 新增包级 `segmentedItemColorMotion = ui.Animation{Duration: 200ms, Ease: internal.EaseCSS}`，并把 item base 的 `ui.Animate(&ui.Transition{Animation: internal.MotionMid(), Colors:true})` 换为该 motion（仍 `Colors:true`，200ms）。`thumbAnim` 的 transform/width 300ms EaseAntdInOut 不变；item 高度/内边距/圆角、hover/pressed 目标色、选中 thumb 的几何/滑移、disabled、焦点/键盘、Wave、无障碍语义均不变，无新 API。

### 91.3 测试、证据

- 新增 `ant/uiux_segmented_item_motion_test.go::TestUIUXSegmentedItemPressedCSSEase`（420×180，Light standard，locale zh-Hans）：初始 p=(31,40)；`Hover("一")` 请求帧并等 300ms 停帧；`Press(pt,0)` 后 96ms=219（中途 req=true），300ms=217（#d9d9d9）且 req=false，progress `(240−219)/(240−217)=.913`，对 `EaseCSS(.64)=.910`（旧 EaseAntdInOut 同法 .826）；断言中间非端点、终态精确 #d9d9d9、之后 Advance16ms 不请求、选中值仍为1。改动后 hover 96ms 采样为 240（5 阶量化变 1.0，不用于断言）。
- 全 Segmented 测试通过（`TestRateAndSegmented`、`TestUIUXSelectionSegmentedHoverAndPressed`、`…Disabled`、`…ItemRadius`、`TestUIUXSelectionSegmentedThumbSlides`）；`go test ./ant -count=1` 通过；1556 张 `TestControlScreenshots` 通过且无静态变化；临时探针 `ant/r87_segmented_hover_probe_test.go` 已删（日志 `.audit/r87-*`）。

### 91.4 仍保留 / 边界

- 只改 Segmented item 的 Colors 200ms 曲线；不改 item 文本的独立 hover 颜色目标（antd itemHoverColor 相关未另加路径）、不改选中 thumb 300ms EaseAntdInOut、container 的 `all 200ms`、尺寸/内边距/圆角/选中逻辑/焦点/Wave。`button.go` / `floatbutton` / Collapse/Collapsible 的 MotionMid 经核对是 antd 显式 easeInOut，未动。
- MyGo ReduceMotion 仅让 moves 直达，Colors 仍平滑（既有边界）。Slider 200/300ms 曲线已由 Round 84（§92）补齐；Upload list.js 文件图标/`picture.js:181` 图标 hover、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 92. Round 84：Slider rail/track/handle/dot 过渡改 CSS ease（2026-12-26，goal round 84）

### 92.1 对照与缺口

- antd 6.7.2 `slider/style/index.js:49-57` 的 rail / track `background-color` 是 200ms transition；`:85-133` 的 handle `::after` 对 `inset-inline-start / inset-block-start / width / height / box-shadow / outline` 各声明 200ms；`:162-170` 的 dot `border-color` 为 300ms。均 `motionDuration*` 未写 timing-function → CSS 默认 ease。本库 `ant/slider.go` 的 hoverP/activeP 用 `ui.AnimateTo(..., internal.MotionMid())`（200ms EaseAntdInOut），dotP 用 `internal.MotionSlow()`（300ms EaseAntdInOut），曲线不对。
- 旧探针（480×96，Column padding24/Width Fill，value=50，AriaLabel「音量」，Width360；slider rect `{24,24,360,20}`）：① root hover 25% 处：96ms 最大变化像素 `(201,30)` `(145,202,255)→(112,181,255)→(105,177,255)`，R progress `.825`、G `.840`，对 EaseAntdInOut(.64)=.821（CSS .910）；② MoveTo 50% handle center 后：距中心 (+9,0) 的 halo 点 `(213,34)` `(240,240,240)→(204,220,243)→(196,216,243)`，R progress `.818`（G .833），对 EaseAntdInOut；最大差异像素 `(203,28)` 是值气泡文本出现，未用作曲线采样；③ marks 0/50/100 时非激活 100 的 dot 最大差异 `(378,30)` `241→233→218`，R progress `.348`，对 EaseAntdInOut(128/300=.4267)=.329（CSS .719）。

### 92.2 实现

- `ant/slider.go` 顶部新增 `sliderStateMotion = ui.Animation{Duration:200ms, Ease:internal.EaseCSS}` 与 `sliderDotStateMotion = ui.Animation{Duration:300ms, Ease:internal.EaseCSS}`；把唯一 7 处 AnimateTo 的 animation 换掉：单值 Slider 的 hoverP/activeP→sliderStateMotion、dotP→sliderDotStateMotion；RangeSlider 的 hoverP/act0P/act1P→sliderStateMotion、dotP→sliderDotStateMotion。时长/插值目标/各颜色、尺寸与 halo 公式不变；无新 API。
- 注释补明 rail/track/handle（200ms）与 dot（300ms）均默认 CSS ease。未改 Slider/RangeSlider 的几何、命中、按键、焦点、标尺点击、value bubble、disabled 等。

### 92.3 测试、证据

- 新增 `ant/uiux_slider_state_motion_test.go` 三测：`TestUIUXSliderHoverTrackColorCSSEase`（root hover 96ms 自动取 bounds 内最大差异点 `(201,30)`；改后 mid `(109,179,255)`，progress `.900 / .920`）；`TestUIUXSliderHandleActiveHaloCSSEase`（root hover 停稳→MoveTo handle→96ms：halo `(213,34)` mid `(201,218,243)`，R progress `.886`，旧 .818）；`TestUIUXSliderDotBorderCSSEase`（marks 0/50/100→root hover→96ms：dot `(378,30)` mid 224，progress `.739` vs `EaseCSS(128/300)=.719`，旧 .348）。三测各断言中间色、300ms 停帧、之后 Advance16ms 不请求；误差容差 ±.04。
- 全部 Slider/RangeSlider 测试通过（`TestSliderSetValue`、`TestSliderMarksRenders`、`TestUIUXSliderHoverScope`、`TestUIUXSliderKeyboardFocusVisible`、`TestUIUXRangeSliderKeyboardFocusVisible`、气泡/标尺点击/紧凑覆盖等）；`go test ./ant -count=1` 通过；1556 张 `TestControlScreenshots` 通过且无静态变化；临时探针 `ant/r88_slider_hover_probe_test.go` 已删（日志 `.audit/r88-*`）。

### 92.4 仍保留 / 边界

- 本轮只改 Slider/RangeSlider 的 200/300ms 曲线，不改插值目标或过渡属性。像素曲线断言使用单值 Slider；RangeSlider 同源 4 处 AnimateTo 一并换为同两个 motion，仅由既有 RangeSlider 测试覆盖（未新增 RangeSlider 像素曲线断言）。Slider marks 的文本颜色旁路（`sliderMarkText` 等）与 dot 的 live/idle 颜色目标不变。
- MyGo ReduceMotion 仅让 moves 直达，Colors 仍平滑（既有边界）。Upload list.js 文件图标/`picture.js:181` 图标 hover、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 93. Round 85：Table 排序表头 caret 300ms 颜色过渡改 CSS ease（2026-12-26，goal round 85）

### 93.1 对照与缺口

- antd 6.7.2 `table/style/sorter.js:67-88` 的 `.ant-table-column-sorter`：`color: headerIconColor`、`transition: color ${motionDurationSlow}`（300ms，未写 timing-function → CSS 默认 ease）；`.active` 为 `colorPrimary`，整列表头 `.column-sorters:hover .column-sorter` 为 `headerIconHoverColor`（hover 整格时箭头从 idle 灰→hover 灰；激活方向保持主色）。
- 本库 `ant/table.go` 的两枚实心 CaretUp/CaretDown 各挂 `ui.Animate(&ui.Transition{Animation: internal.MotionSlow(), Colors: true})`——`internal.MotionSlow()` 是 300ms EaseAntdInOut；旧探针（760×260 Table，可排序列 部门/人数，Column padding24，等 400ms 后 Role 区域 idle）MoveTo `部门` 表头 Center→96ms：最深灰 `176→148→103`，progress `.384`（EaseAntdInOut(128/300=.4267)=.329；灰度合成/抗锯齿有量化偏差），CSS ease 应为 .719。

### 93.2 实现

- `ant/table.go` 顶部新增 `tableSorterColorMotion = ui.Animation{Duration: 300ms, Ease: internal.EaseCSS}`（紧跟 tableColorMotion）；把两枚 CaretUp/CaretDown 的 `ui.Animate{Animation: internal.MotionSlow(), Colors:true}` 换为该 motion。仍 `Colors:true`、300ms；idle/hover/active 色阶、sorter 几何、标题排序循环、aria-sort/键盘、表头背景 200ms `tableColorMotion` 均不变，无新 API。

### 93.3 测试、证据

- 新增 `ant/uiux_table_sorter_motion_test.go::TestUIUXTableSorterColorCSSEase`（760×260，Column padding24，Table 部门/人数/备注），沿用 `uiuxCaretStatIn` 的 sorter 几何采样：`MoveTo(header.Center())`→96ms `darkestGray 176→122→103`，progress `.740`，对 `EaseCSS(128/300)=.719`（旧 .384），300ms 停帧；断言中间值/终态约 103、之后 Advance16ms 不请求帧。`MoveTo` 后 `FrameRequested`、96ms 仍在过渡中均由测试锁定。
- 全 Table 测试通过（`TestUIUXTableSorterCaret` 原有三态/移出/三次点击断言、`TestUIUXTableSorterCaret` 原 hover 100ms 仍通过；`TestUIUXTableHeaderHoverColorTransition`、`TestUIUXTableRowHoverColorTransition`、`TestUIUXTableExpandArrowRotation`、排序/分页/展开/无障碍等）；`go test ./ant -count=1` 通过；1556 张 `TestControlScreenshots` 通过且无静态变化；临时探针 `ant/r89_table_sorter_probe_test.go` 已删（日志 `.audit/r89-*`）。

### 93.4 仍保留 / 边界

- 本轮只改排序表头两枚 caret 的 color 300ms 曲线；不改 sorter 位置/大小/实心形状，不改 click 排序方向/aria-sort/键盘，不改表头背景 200ms `tableColorMotion` 或 `sorter.js:16` `.column-has-sorters` 的 `transition: all 300ms` 其它属性/其它 transition。
- MyGo ReduceMotion 仅让 moves 直达，Colors 仍平滑（既有边界）。Upload list.js 文件图标/`picture.js:181` 图标 hover、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 94. Round 86：Tabs 线型页签 hover/激活 300ms 颜色过渡改 CSS ease（2026-12-26，goal round 86）

### 94.1 对照与缺口

- antd 6.7.2 `tabs/style/index.js:544-546` 的线型 `.ant-tabs-tab-btn` 声明 `transition: all 300ms`（`motionDurationSlow`，未写 timing-function → CSS 默认 ease）；hover/激活改变 color，也由该 transition 补间。卡片页签在 :799 处另显式 `motionEaseInOut`，不应混用；竖向 tabs 由独立 `tabsVertical` 实现。
- 本库 `ant/tabs.go` 的 `tabsLineTab` 原在 attrs 中挂 `ui.Animate(&ui.Transition{Animation: internal.MotionSlow(), Colors: true})`（300ms EaseAntdInOut），并把注释误写为“antd Tabs：页签颜色 / 底色 / 边框 300ms easeInOut 过渡”。旧探针（560×120，Column padding24，val=0，Tabs 概览/明细/设置）：`tt.Find("明细")` rect `{X:84,Y:36,W:28,H:18.47754}`，`stepsDarkestPixel` 得 `(92,40)`；初始 `(31,31,31)`，Hover 后 96ms `(42,71,105)`、300ms `(64,150,255)`（HoverColor Accent），B progress `.330`，对 EaseAntdInOut(128/300=.4267)=.329（CSS ease 应 .719）。

### 94.2 实现

- `ant/tabs.go` 顶部新增包级 `tabsLineColorMotion = ui.Animation{Duration: 300ms, Ease: internal.EaseCSS}`；把 `tabsLineTab` 的 Colors `ui.Animate` 从 `internal.MotionSlow()` 换为它，并改正注释为“线型 `.ant-tabs-tab-btn` 300ms 默认 CSS ease”。
- 仅这条线型 tab 的 Colors 动画改动；`tabsCardTab` 的 402/439 两处 `MotionSlow()`（antd 明确 easeInOut）保留；`tabsVertical` 的独立实现/墨条/换行/居中 ink 的 EaseCSS 路径均未改；颜色目标、字号/内边距、选中/禁用/键盘/aria、点击切换与布局不变，无新 API。

### 94.3 测试、证据

- 新增 `ant/uiux_tabs_line_motion_test.go::TestUIUXTabsLineItemHoverCSSEase`（560×120，Column padding24，val=0，Tabs 概览/明细/设置）：取未选「明细」rect 的最暗像素 `(92,40)`，`Hover` 后 96ms 为 `(55,117,192)`、300ms `(64,150,255)`，B progress `.719`，对 `EaseCSS(.4267)=.719`（旧 .330）；断言中间非端点、终态 accent 色相、300ms 停帧、之后 Advance16ms 不再请求帧。初始无帧请求。
- 全 Tabs 测试通过（`TestTabsClampsOutOfRange`、`TestTabsDisabledNotSelectable`、`TestTabsOnChange`、`TestUIUXMotionTabsCardUnderline`、`…WrapUnderline`、`…VerticalIndicator`、`TestUIUXNavigationTabs*`/居中 ink/roving、`ExampleTabs` 等）；`go test ./ant -count=1` 通过；1556 张 `TestControlScreenshots` 通过且无静态变化；临时探针 `ant/r90_tabs_line_probe_test.go` 已删（日志 `.audit/r90-*`）。

### 94.4 仍保留 / 边界

- 本轮只改线型 Tabs 的 Colors 300ms 曲线；不改卡片 tabs 的 easeInOut/MotionSlow、竖向 tabs、墨条几何/opacity、Tabs 的其它 `all 300ms` 属性、颜色目标、选中/键盘/aria/布局。`line188` 下拉菜单项等其它 Tabs transition 未涉及。
- MyGo ReduceMotion 仅让 moves 直达，Colors 仍平滑（既有边界）。Image 缩略图 hover 遮罩已由 Round 87（§95）补齐；Sidebar 箭头等剩余 MotionSlow/MotionMid 用法仍需后续核对；Upload list.js 文件图标/`picture.js:181` 图标 hover、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 95. Round 87：Image 缩略图 hover 遮罩 300ms opacity 过渡改 CSS ease（2026-12-26，goal round 87）

### 95.1 对照与缺口

- antd 6.7.2 `image/style/index.js:18-33` 的 `.ant-image-cover` 是 `transition: opacity ${motionDurationSlow}`（300ms，未写 timing-function → CSS 默认 ease）；根 `:hover, :focus-visible` 把 cover opacity 设 1（初始 0）。本库 `ant/media.go::imageThumb` 的 cover 用 `ui.Animate{Animation: internal.MotionSlow(), Opacity: true}` 驱动 hover GroupHover 与 FocusVisible opacity 1，`MotionSlow()` 是 300ms EaseAntdInOut，曲线不对。
- 旧探针（240×160，白 bitmap，`Image(width=8)`，`display2Rect` 得缩略图 rect `{0,0,32,64}`）：中心 `(16,32)` R 通道初始 255，Hover→96ms 243→300ms 220（mask 略低于纯30%合成；以实际端值为基准），progress `(255−243)/(255−220)=.343`，对 EaseAntdInOut(128/300=.4267)=.329（CSS ease 应 .719）。

### 95.2 实现

- `ant/media.go` 顶部新增 `imageHoverCoverMotion = ui.Animation{Duration: 300ms, Ease: internal.EaseCSS}`（紧跟 imagePreviewMotion）；把 `imageThumb` cover Style 的 `ui.Animate{...Opacity:true}` 从 `internal.MotionSlow()` 换成该 motion。hover/focus-visible 的同一 opacity 过渡都换用 CSS ease；遮罩 30% 黑底、Eye 图标、尺寸/圆角/点击预览与 helper 不变，无新 API。

### 95.3 测试、证据

- 新增 `ant/uiux_image_cover_motion_test.go::TestUIUXImageCoverHoverCSSEase`（240×160，白 bitmap，ImageWidth8，`display2Rect(tt,"放大预览")` 缩略图 `{0,0,32,64}`，采样中心 `(16,32)`）：初始 R255（无帧请求）→Hover 96ms=230、300ms=220，progress `.714`，对 `EaseCSS(128/300)=.719`（旧 .343）；断言中间非端点、终态变暗、300ms 停帧、之后 Advance16ms 不再请求。原 `TestDisplay2ImageHoverAndFocusCover`（hover + focus-visible 遮罩）通过。
- 全 Image 测试通过（`TestImageAndColorPickerRender`、`TestImagePreviewToolbar`、`TestDisplay2ImageGroupSwitch`、`TestUIUXImagePreviewControlTransitions` 三子测等）；`go test ./ant -count=1` 通过；1556 张 `TestControlScreenshots` 通过且无静态变化；临时探针 `ant/r91_image_cover_probe_test.go` 已删（日志 `.audit/r91-*`）。

### 95.4 仍保留 / 边界

- 本轮只改 Image 缩略图 cover 的 opacity 300ms 曲线；不改预览层本身（Dialog 入场/退场、mask backdrop-filter、img transform、preview 控制按钮与工具条已分别走 EaseCSS）。不改遮罩颜色/30% alpha/Eye 图标尺寸/缩略图布局；焦点可见性显示遮罩的行为仍由既有 FocusVisible 绑定。
- MyGo ReduceMotion 仅让 moves 直达，Opacity/Colors 仍平滑（既有边界）。Sidebar 箭头 MotionSlow 与 SidebarSection MotionMid 的 antd 依据已由 Round 88（§96）核对：antd 对应伪元素/折叠规则明确 easeInOut，无需改。Upload list.js 文件图标/`picture.js:181` 图标 hover、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 96. Round 88：Anchor 墨条 top 300ms 过渡改 CSS ease-in-out（2026-12-26，goal round 88）

### 96.1 对照与缺口

- antd 6.7.2 `anchor/style/index.js:59-64` 的垂直 `.ant-anchor-ink` 声明 `transition: top ${motionDurationSlow} ease-in-out`：300ms，**CSS ease-in-out 关键字**（cubic-bezier(0.42, 0, 0.58, 1)，即 `internal.EaseInOutCSS`）；水平 Anchor（:111-117）的 `left, width` 也是 `ease-in-out`。本库只实现垂直 Anchor。
- `ant/feedback_more.go::Anchor` 的 `inkY` 原用 `ui.Animation{Duration: 300ms, Ease: ui.EaseInOut}`——`ui.EaseInOut` 是 MyGo 的三次方 ease-in-out（t<0.5 时 4t³），不是 CSS 贝塞尔 ease-in-out；注释误写“同 antd motionDurationMid”。旧探针（500×240，Column padding16，Anchor 概览/明细/设置，active=a1）：墨条 top 初始 20，点击「设置」→96ms top 39→300ms top 80；progress `(39−20)/(80−20)=.317`，对三次方 `ui.EaseInOut(128/300=.4267)=.311`（CSS ease-in-out 应 .375）。

### 96.2 实现

- `ant/feedback_more.go` 的 `inkY` AnimateTo 改为 `ui.Animation{Duration: 300ms, Ease: internal.EaseInOutCSS}`，并更正注释为 anchor/style/index.js:59-64 的 `top 300ms ease-in-out`。只改墨条 top 位置曲线；激活项下标→目标 y 的算法、墨条 2px 宽 22px 高几何、标题色 300ms EaseCSS、点击/回读/语义不变。
- 本轮同时核对了前几轮 backlog 中悬而未决的 `MotionSlow/MotionMid`：antd `menu/style/index.js:88-96` 的 SubMenu 箭头伪元素 transform 是 300ms `motionEaseInOut`（:79-86 的容器 transform/opacity 无 easing，但 inline ∨→∧ 实际由伪元素旋转完成；本地 ScaleY 近似用 MotionSlow 正确）；`style/motion/collapse.js:10-13` 的 motion-collapse 为 height/opacity 200ms `motionEaseInOut`（本地 SidebarSection MotionMid 正确）；Segmented thumb `segmented/style/index.js:201` 为 300ms 显式 easeInOut；Upload picture-card `upload/style/motion.js:30-31` 为 300ms easeInOutCirc；Progress 线形 :106 为 300ms easeInOutCirc、steps item :240 为 `all 300ms` 默认 ease（本地分别已用 EaseInOutCirc / EaseCSS）。以上均不改。

### 96.3 测试

- 新增 `ant/uiux_anchor_ink_motion_test.go::TestUIUXAnchorInkCSSEaseInOut`（500×240，padding16，active=a1）：点「设置」后 96ms 墨条 top `20→43→80`，progress `.383` vs `EaseInOutCSS(128/300)=.375`（1px 量化≈.017；旧 `.317`/三次方 `.311`），300ms 停帧、之后 16ms 不再请求。锚点/标题色/几何不变。
- 全 Anchor 相关测试、`go test ./ant -count=1`、1556 张 `TestControlScreenshots`（无静态变化）通过；临时探针 `ant/r92_anchor_ink_probe_test.go` 已删，日志 `.audit/r92-*`。门禁与全量测试随后同 §96 提交记录。

### 96.4 仍保留 / 边界

- 本轮只改垂直 Anchor 墨条 top 的 300ms 曲线；标题色仍走 §81 的 `anchorTitleMotion`（300ms EaseCSS），不改水平 Anchor（本地未实现）、条目几何/滚动/点击语义。其它 MyGo 通用缓动（如 Carousel `ui.EaseOut`）未在本次核对范围内，未动。
- MyGo ReduceMotion 仅让 moves 直达，Colors/Opacity 仍平滑（既有边界）。Upload `list.js` 文件图标/`picture.js:181` 图标 hover、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 97. Round 89：Badge processing 脉冲圆环 1.2s 循环 keyframes 改 CSS ease-in-out（2026-12-26，goal round 89）

### 97.1 对照与缺口

- antd 6.7.2 `badge/style/index.js:188-191` 的 `.ant-badge-status-processing::after`：`animationName: antStatusProcessing`、`animationDuration: badgeProcessingDuration`（1.2s）、`animationIterationCount: infinite`、`animationTimingFunction: 'ease-in-out'`（CSS 关键字 cubic-bezier(.42,0,.58,1)，即 `internal.EaseInOutCSS`）；`antStatusProcessing` keyframes（:4-12）为 0% scale(.8)/opacity .5 → 100% scale(2.4)/opacity 0。
- 本库 `ant/display.go::BadgeStatus` 用两个绘制期 `ui.Keyframes` 复刻该脉冲（1200ms、RepeatForever、0.8→2.4 与 .5→0），但 Ease 用 MyGo 三次方 `ui.EaseInOut`（t<.5 → 4t³）：t=.24 时 .0553（CSS .1188），t=.32 时 .1311（CSS .2135）。旧探针（240×40，Row padding8，BadgeStatusProcessing「部署中」，text rect X=22，采样 x<21 的纯 dot/环区域，背景 (255,255,255)，阈值 d>9）：基线 `changed=32, sumDef=10090`；旧 cubic 288ms `changed 32 / sumDef 10264`、384ms `52 / 11568`（maxR² 13→20）。

### 97.2 实现

- `ant/display.go` 中 `BadgeStatusProcessing` 的 scale 与 fade 两个 `ui.Keyframes` 末帧 Ease 改为 `internal.EaseInOutCSS`，并补准注释（badge/style/index.js:188-191 的 `animationTimingFunction: 'ease-in-out'`）。1200ms 时长、RepeatForever、0.8→2.4 / .5→0 端点、1px 环颜色/几何、dot/文字位置、ReduceMotion 时不建动画等均不变，无新 API。

### 97.3 测试与 golden

- 新增 `ant/uiux_badge_ring_motion_test.go::TestUIUXBadgeProcessingRingCSSEaseInOut`（240×40，`ui.Row` padding8）：用与探针相同的三次 96ms Advance（一次 Advance(288ms) 会少算末帧）测 t0 / 288ms / 384ms：`changed/sumDef` 为 `32/10090 → 44/10826 → 60/12336`（旧 cubic `32/10264 → 52/11568`），断言 288ms 色差增量 ≥600、384ms ≥1900 且环像素数增长（旧曲线达不到）。全 Badge 测试（含 `TestDisplay1BadgeProcessingPulse`、`TestDisplay1BadgeCountContrast` 等）通过。
- 4 张 `samples/testdata/golden/controls/display-03-{light,dark}-{standard,compact}.png` 因该示例含 processing Badge，重新生成并通过：以 light-standard 字节对比，旧/新 PNG 仅 12 个像素变化（x16–21、y50–54，即徽标圆环左上区域），其余静态画面完全一致；golden 1556 张随后全过。临时探针 `ant/r93_badge_ring_probe_test.go` 已删，日志 `.audit/r93-*`。

### 97.4 仍保留 / 边界

- 本轮只改 processing 状态脉冲圆环 scale/fade 的 keyframe 曲线；其它 Badge 状态/计数/点、其它动画、data/geometry 均未动。Carousel 的 `ui.EaseOut` 等 MyGo 通用缓动仍未审计。
- MyGo ReduceMotion 仅让 moves 直达，Colors/Opacity 仍平滑（既有边界）。Upload `list.js` 文件图标/`picture.js:181` 图标 hover、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 98. Round 90：Carousel 切页 500ms CSS ease + autoplay 点进度 CSS ease-out（2026-12-26，goal round 90）

### 98.1 对照与缺口

- antd 6.7.2 `carousel/index.js` 把 Carousel 属性透传给 `@ant-design/react-slick`（~2.0.0），只显式传 `autoplaySpeed` 等，不覆盖 `speed` / `cssEase`。该包 `es/default-props.js` 默认 **`speed: 500`、`cssEase: "ease"`**；`es/utils/innerSliderUtils.js::getTrackAnimateCSS` 写 `style.transition = "transform " + spec.speed + "ms " + spec.cssEase` → **`transform 500ms ease`**（CSS 默认 ease）。本库 `ant/carousel.go` 的 slide 原用 `250ms ui.EaseOut`（MyGo 三次方），时长与曲线都不对。
- autoplay 当前点进度：antd `carousel/style/index.js:160-166,243-254` 对 `.slick-active::after` 的 width 0→dotActiveWidth 动画声明 `animationTimingFunction: 'ease-out'`（CSS ease-out 关键字）。本库 `dotProgress` 用 16→24 的宽度进度近似，原先也用 `ui.EaseOut`（三次方）。⇒ 改 `internal.EaseOutCSS`。
- 旧探针（600×300，两页 H3「第一页/第二页」+ 默认 dots）：第一页 rect.X=264。Tester 的 Click 自身结束在 t=16ms（末尾 Frame），`Advance(d)` 末尾再 Frame → `Advance(96)` 后 t=128ms。旧 250ms EaseOut 在 t=128ms 得 X=333.73 → progress `(864−333.73)/600=.884`，精确等于 EaseOut(.512)=1−.488³=.8838；约 256ms 到 X=264，~320ms 停帧。autoplay 2s 下 dot 可见宽度（叠加 dot 自身 300ms Size EaseCSS 过渡）128ms=16.406、548ms=18.521。

### 98.2 实现

- `ant/carousel.go` 顶部新增 `carouselSlideMotion = ui.Animation{Duration: 500ms, Ease: internal.EaseCSS}`，`slide := ui.NewAnimated(0, carouselSlideMotion)`；注释 250ms→500ms CSS ease，并注明 slick default-props / getTrackAnimateCSS 依据。
- `dotProgress` 的 Ease 从 `ui.EaseOut` 换为 `internal.EaseOutCSS`（Duration 仍为 `cfg.autoplay`；antd :243-254 的 ease-out 关键字）。仍然只改当前页内容层的滑入与自动点进度；方向判定、页面/Dynamic、dot Size/Colors 300ms、箭头 300ms、点击/键盘/aria 与 API 不变。§11 旧 backlog 的 “Carousel 250/300ms” 中 250ms slide 至此关闭（300ms dots/arrow 已在 §11 完成）。

### 98.3 测试

- 新增 `ant/uiux_carousel_motion_test.go::TestUIUXCarouselSlide500msCSSEase`：点「第 2 页」后 t16 progress `.018` vs `EaseCSS(.032)=.018`；`Advance(96)` 后 t128 X=610.99 → progress `.422` vs `EaseCSS(.256)=.4217`（旧 .884）；再 `Advance(48)` 后 t192 progress `.659` vs `EaseCSS(.384)=.6591`；FrameRequested 持续到累计 ~512ms（断言 448..600，旧 ~320 停），终态 X=264 后停帧、之后 Advance16 不再请求。
- 新增 `TestUIUXCarouselDotProgressCSSEaseOut`（autoplay 2s）：自开始 t128ms width=16.234、t548ms width=17.600（旧 cubic 16.406 / 18.521；叠加 300ms Size 平滑后观测），断言 CSS ease-out 的较早/较慢区间；现有 `TestCarouselDotsAndProgress`、`TestCarouselAutoplay`、`TestCarouselHoverPausesAutoplay` 等全部通过。
- 全 Carousel/ant、1556 张 golden（无静态变化，autoplay 示例截图未受影响）通过；临时探针 `ant/r94_carousel_slide_probe_test.go`、`ant/r94_carousel_dot_probe_test.go` 已删，日志 `.audit/r94-*`。

### 98.4 仍保留 / 边界

- 本轮只对齐 slide 的 500ms/CSS ease 与 dotProgress 的 CSS ease-out；本地仍用“当前页内容从 ±100% 滑回 0”的近似，并非 antd slick 整条 track 同时移动相邻两页；dotProgress 仍是 16→24 宽度近似而非 antd ::after 的 0→dotActiveWidth 分层进度。未新增 `speed`/`cssEase` 公开选项。
- MyGo ReduceMotion 仅让 moves 直达，Colors/Opacity 仍平滑（既有边界）。Upload `list.js` 文件图标/`picture.js:181` 图标 hover、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 99. Round 91：Pagination 省略号 hover 双箭头/••• 200ms opacity 交叉过渡（2026-12-26，goal round 91）

### 99.1 对照与缺口

- antd 6.7.2 `pagination/style/index.js:264-301` 的 jump-prev/jump-next 省略号按钮为**常驻双层**：`.ant-pagination-item-link-icon`（双箭头）`opacity: 0`、`transition: all 200ms`（`motionDurationMid`，未写 timing-function → CSS 默认 ease）；`.ant-pagination-item-ellipsis`（•••）`opacity: 1`、同样 `transition: all 200ms`，`&:hover` 时图标 1 / 省略号 0。两层同时存在，hover 做 200ms 交叉淡入淡出，不是 DOM 切换。
- 本库 `ant/pagination.go::pagerEllipsis` 原用 `ui.Dynamic`：`hover` 为真渲染两颗 accent 双箭头，否则渲染 `•••`——状态切换硬切。旧探针（800×120，`Pagination(page,42)` 默认 Middle；无障碍树中 label 同 `PaginationNext` 的前一个候选是省略号按钮 rect `{240,0,32,32}`）：初始 accent 蓝墨量 `ink=310`（blue 8）；`MoveTo` 后**立即** `ink=3028`（blue 28），即首帧已满（无过渡）。

### 99.2 实现

- `ant/pagination.go` 顶部新增 `paginationJumpMotion = ui.Animation{Duration: 200ms, Ease: internal.EaseCSS}`。`pagerEllipsis` 把 `ui.Dynamic` 改为两层常驻、绝对 inset 0 居中的叠层：省略号 Box + 双箭头 Row；各挂 `ui.Animate{Opacity:true}`、由同一个 `hover` 信号做 opacity `1↔0` 的 200ms 交叉过渡。`PassThrough(true)` 保持点击落在按钮上；`AccessHidden` 用相反的可见条件，读屏只看到当前显示层（未 hover 省略号、hover 双箭头），disabled 时 hover 不设置、始终省略号。按钮的 label/尺寸/点击跳页语义不变。

### 99.3 测试

- 新增 `ant/uiux_pagination_jump_motion_test.go::TestUIUXPaginationEllipsisHoverCrossfade`：初始 `ink=310`（静止无帧；旧硬切 MoveTo 首帧即 3028）；`MoveTo` 结束仍 `310`（hover 样式下一帧起跳）→ `Frame()` 后 `400` → `Advance(96ms)` 后 `2874` → 再 `Advance(104ms)` `3028` 且停帧；移出 `MoveTo(2,100)` 后 `Advance(240ms)` 淡回 `310`。用按钮 rect 内 accent 蓝墨量做像素验证，不依赖文本节点是否存在。
- 既有 `TestPaginationEllipsisHoverAndJump` 的 `!tt.HasText("•••")`（旧 DOM 移除式断言）改为：hover 后 `Advance(200ms)` 按钮区 accent 像素 ≥20（双箭头已显示），随后点击跳 5 页、窗口/回读等原断言不变。全 Pagination/ant、1556 张 golden（无静态变化）通过；临时探针 `ant/r95_pagination_ellipsis_probe_test.go` 已删，日志 `.audit/r95-*`。
- 本轮另行核实、无缺口不改：Upload `list.js:49-51` 的 icon color 在普通/错误态有 300ms 过渡但 hover 不改色（`:77-79` 的 action opacity 本身无 transition）；`picture.js:181` 图标非 hover 同为 `colorTextLightSolid`；ant-mobile v5.43.0 Calendar 的 CSS/JS 源码本身没有月份切换 transition/animation（16-mobile 的“无过渡”不是偏离）。本地无 Menu 独立控件、无 TableFilter/fixed 列 API，相关 antd transition 不适用。

### 99.4 仍保留 / 边界

- 本轮只改 jump-prev/jump-next 省略号按钮 hover 的双层 opacity 曲线/组织方式；Pagination 其它 200ms 颜色/边框过渡与尺寸/页码窗口/点击逻辑不变。文本节点改常驻 opacity 0 后 `tt.HasText` 语义变化已在旧测试改用像素断言记录。
- MyGo ReduceMotion 仅让 moves 直达，Colors/Opacity 仍平滑（既有边界）。Menu 几何（本地无控件）、Notification 600ms/200ms 容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 100. Round 92：Dropdown 菜单项颜色过渡改 200ms CSS ease（2026-12-26，goal round 92）

### 100.1 对照与缺口

- antd 6.7.2 `dropdown/dropdown.js:191-192` 通过 `OverrideProvider prefixCls = \`${prefixCls}-menu\`` 把内嵌 Menu 的类名前缀换成 `ant-dropdown-menu`；因此菜单项生效的是 `dropdown/style/index.js:201-214`：`.ant-dropdown-menu-item` 的 `transition: all motionDurationMid`（**200ms**，未写 timing-function → CSS 默认 ease），而不是 `menu/style/index.js` 的 300ms。`description` / `item-extra` / group title 也各自是 200ms（:161,183,210）。
- 本库 `ant/nav.go::dropdownMenu`（Dropdown、BreadcrumbItem.Menu、Transfer 表头下拉共用）此前沿用 `menuColorMotion`（300ms），并在注释里误写“Dropdown 的菜单项直接复用 Menu 样式”。旧测试 `TestUIUXDropdownMenuColorMotion` 也按 300ms 断言（96ms want EaseCSS(.32)=.552，288ms 仍 Animating）；实测旧 96ms 普通项 R progress `.600`（白→245 只有 10 级，量化粗）、危险项 G `.551`、按下 G `.565`。

### 100.2 实现

- `ant/nav.go` 新增 `dropdownMenuMotion = ui.Animation{Duration: 200ms, Ease: internal.EaseCSS}`，并把 `dropdownMenu` 菜单项行的 `ui.Animate{Colors:true}` 从 `menuColorMotion` 换成它；更正 `menuColorMotion` 的注释，仍供 Sidebar 的 antd Menu item（`sidebar.go:220,351`，300ms）使用。颜色目标/危险态/按下/禁用/几何/点击/API 均不变。

### 100.3 测试

- 更新 `ant/uiux_menu_motion_test.go::TestUIUXDropdownMenuColorMotion`：96ms 的 want 改为 `EaseCSS(96/200=.48)=.782`；96ms 采样后 6 Frame 到 192ms 仍 Animating、再 1 Frame 208ms 停（普通、危险项 hover 与危险项按下三段均同步）。实测 96ms：普通 R `.800`（色差小、±.09）、危险 G `.781`、按下 G `.783`，均对齐 `.782`；`TestUIUXSidebarMenuColorMotion` 300ms 断言（96ms `.560` vs `.552`）通过，未受牵连。
- 全 Menu/Dropdown/ant、1556 张 golden（无静态变化）通过；本轮只跑旧测试日志 `.audit/r96-*`，无临时探针文件。

### 100.4 仍保留 / 边界

- 本轮只改 Dropdown 共享菜单项（Dropdown/BreadcrumbItem.Menu/Transfer 表头）Colors 过渡的 **200ms** 时长；Sidebar 的 antd Menu 仍是 300ms；菜单几何/子菜单/其他过渡不变。§36 旧记录把 Dropdown 归入 Menu 300ms 属误判，本条更正。
- MyGo ReduceMotion 仅让 moves 直达，Colors/Opacity 仍平滑（既有边界）。Menu 几何（本地无控件）、Notification 600ms/200ms 容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 101. Round 93：Radio 选中项 hover 的 border 目标改 transparent（2026-12-26，goal round 93）

### 101.1 对照与缺口

- antd 6.7.2 `radio/style/index.js:188-193`：未选中项 hover `borderColor: colorPrimary`；`&:hover ${componentCls}-checked:not(disabled)` 为 **`backgroundColor: colorPrimaryHover` + `borderColor: transparent`**。本库 `ant/checkbox.go::Radio` 的选中分支此前 hover / GroupHover 把背景与 border 都设为 `HoverColor(t,t.Accent)`（§90.4 已记为“静态目标差异”），与 antd 的 border transparent 不符。
- 探针（360×140，Column padding24，`val="b"`，RadioGroup 甲/乙/丙）：AccessByRole Radio「乙」bounds `{X:70,Y:24,W:38,H:18.47754}`。`Hover("乙")` 后 96+204ms 稳定，16px 面内蓝像素 215、bbox 不变。旧代码中心行最外缘 `(70,32)` 为 `(64,150,255)`，与填充 `(64,150,255)` 相同；改后最外缘 `(67,152,255)`、填充仍 `(64,150,255)`。差异仅在 1px 外缘抗锯齿（R+3,G+2），肉眼极微，但 hover 目标与 antd 规则一致。

### 101.2 实现

- `ant/checkbox.go` 的 Radio 选中分支中，`s.Hover(s.Background(hover), ...)` 与 `s.GroupHover(...)` 的 BorderColor 从 `hover` 改为 `s.Transparent`，背景仍 `HoverColor(t, t.Accent)`（等于 antd colorPrimaryHover）；并补 antd radio/style/index.js:191-193 注释。未选中项 hover border→Accent、disabled 分支、内点 300ms EaseInOutCirc、外环 200ms 过渡、点击 Wave/焦点/尺寸/点击语义均不变；无新 API。

### 101.3 测试

- 新增 `ant/uiux_radio_checked_hover_test.go::TestUIUXRadioCheckedHoverTransparentBorder`（360×140）：`Hover("乙")` 稳定后扫描面内 accent 像素，断言填充约 `(64,150,255)` 且最外缘 R 严格大于填充 R（旧代码 edge==fill 会失败）；日志 `edge={67,152,255} fill={64,150,255}`。既有 `TestUIUXRadioRingHoverCSSEase`（96ms R progress .911 vs EaseCSS .910）、`TestRadioGroupSelection`、`TestUIUXSelectionRadioGroupHorizontal`、`TestUIUXClickWaveRadioQuick` 全部通过。
- 全 Radio/ant、1556 张 golden（无静态变化）通过；临时探针 `ant/r97_radio_checked_hover_probe_test.go` 已删，日志 `.audit/r97-*`。

### 101.4 仍保留 / 边界

- 本轮只改选中 Radio hover 的 border 目标色；未选中 hover、内点入场、外环 200ms/内点 300ms 过渡、焦点/波形都不改。**如实边界**：border transparent 露出自身 hover 背景，视觉差只在最外缘抗锯齿 1px（R 64→67），不应宣称显著的肉眼观感改善。
- MyGo ReduceMotion 仅让 moves 直达，Colors/Opacity 仍平滑（既有边界）。Menu 几何（本地无控件）、Notification 600ms/200ms 容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 102. Round 94：Select 清除按钮 hover 颜色补 200ms CSS ease 过渡（2026-12-26，goal round 94）

### 102.1 对照与缺口

- antd 6.7.2 `select/style/index.js:48-82` 的 `.ant-select-clear`：`color: colorTextQuaternary`、`transition: color 200ms ease, opacity 200ms ease`（CSS 默认 ease）；`&:hover` / `&:focus-visible` 转 `colorIcon`（本库对应 `TextTertiary`）。本库 `select.go` 的 Select 清除按钮自己设了 `s.TextColor(internal.TextQuaternary(t))` 与 `Hover(TextTertiary)`，但没有 `ui.Animate`；当时触发器自身的 200ms Colors 不覆盖这个另行设置 TextColor 的子按钮，所以 hover 硬切（触发器时长已由 Round 99 §107 更正为 300ms）。
- 旧探针（320×120，Select 值「北京」+AllowClear，`tt.Find("清空选择")` rect `{X:292,Y:8,W:16,H:16}`，`uploadMinRGBSum` 取按钮最暗 RGB 和）：初始 `609` → `Hover` 后**立即** `486`（之后 96/200ms 都是 486 停帧），无过渡。

### 102.2 实现

- `ant/select.go` 顶部新增 `selectClearColorMotion = ui.Animation{Duration: 200ms, Ease: internal.EaseCSS}`；Select core 的清除按钮 Style 追加 `ui.Animate(&ui.Transition{Animation: selectClearColorMotion, Colors: true})`，并补 antd `.ant-select-clear` 依据注释（hover/focus-visible→colorIcon，无 active 色）。只改清除按钮的颜色过渡；`ui.Show` 显隐、`opacity` 显隐过渡、点击清空/OnChange、尺寸/圆角/label、disabled 与其它 Select 样式不变，无新 API。

### 102.3 测试

- 新增 `ant/uiux_select_clear_motion_test.go::TestUIUXSelectClearHoverColorCSSEase`（320×120）：`Hover("清空选择")` 后 `minSum`：`base 609 → early 603 → Advance96 后 mid 498 → Advance104 后 final 486` 且停帧；progress `.902` 对 `EaseCSS(128/200=.64)=.910`（旧硬切 .000/立即到 486）；移出 `MoveTo(2,110)` + Advance240 淡回基线附近。断言 early 仍近基线、mid 严格在中间、终态区间与停帧。
- 全 Select/ant、1556 张 golden（无静态变化）通过；临时探针 `ant/r99_select_clear_probe_test.go` 已删，日志 `.audit/r99-*`。

### 102.4 仍保留 / 边界

- 本轮只补 Select core 清除按钮 hover 的 Colors 200ms；antd clear 的 `opacity` 过渡（显隐）本库当时仍 `ui.Show` 硬切，未复刻（已由 Round 103 §111 以 v2 有值即显适配补齐）。SelectMulti 的清除按钮已由 Round 95 §103 补齐；Cascader / TreeSelect 的清除按钮已由 Round 96 §104 补齐；SelectSearch 的清除按钮已由 Round 97 §105 补齐。
- MyGo ReduceMotion 仅让 moves 直达，Colors/Opacity 仍平滑（既有边界）。Menu 几何（本地无控件）、Notification 600ms/200ms 容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 103. Round 95：SelectMulti 清除按钮 hover 颜色补 200ms CSS ease 过渡（2026-12-26，goal round 95）

### 103.1 对照与缺口

- antd 6.7.2 的 `.ant-select-clear`（`select/style/index.js:48-82`）对 Select `mode="multiple"` 同样生效：初始 `colorTextQuaternary`，`&:hover` / `&:focus-visible` 转 `colorIcon`，声明 `transition: color 200ms ease, opacity 200ms ease`。本库 `ant/select_multi.go` 的主清除按钮此前 Style 只有尺寸/圆角/居中，子 `Icon(Close, ...)` 写死 `IconColor(internal.TextQuaternary(t))`，既无 hover 色也无 `ui.Animate`，所以悬停完全无响应（也不请求帧）。§102 已修单选 Select，但多选另有实现、未覆盖。
- 旧探针（360×140，`tags=[]string{"北京"}` + SelectMulti AllowClear，`tt.Find("清空选择")` rect `{X:335,Y:8,W:16,H:16}`，`uploadMinRGBSum`）：初始 `609`；`Hover` 后仍 `609`、`FrameRequested=false`；96/200ms 后也恒 609，无过渡。

### 103.2 实现

- `ant/select_multi.go` 的主清除按钮 Style 增加 `s.TextColor(internal.TextQuaternary(t))`、`s.Hover(s.TextColor(internal.TextTertiary(t)))` 与 `ui.Animate(&ui.Transition{Animation: selectClearColorMotion, Colors: true})`（复用 §102 的 200ms `EaseCSS` motion）；子 Close 图标去掉常量 `IconColor`，改为继承父按钮的 `TextColor`。仍只改主 allowClear 按钮的 hover 颜色过渡；每个已选标签内的小 × 移除按钮、`ui.Show` 显隐/opacity、点击清空行为、尺寸/圆角/label/disabled 与 API 不变。

### 103.3 测试

- 新增 `ant/uiux_select_multi_clear_motion_test.go::TestUIUXSelectMultiClearHoverColorCSSEase`（360×140）：`Hover("清空选择")` 后 `minSum`：`base 609 → early 603 → Advance96 后 mid 498 → Advance104 后 final 486` 且停帧；progress `.902` 对 `EaseCSS(128/200=.64)=.910`（旧实现恒 609、无帧请求）；移出 `MoveTo(2,130)` + Advance240 淡回基线附近。断言 early 仅略降、mid 严格在中间、终态区间、停帧与移出回落。
- Select 全族 / 全 `ant`、1556 张 golden（无静态变化）通过；临时探针 `ant/r100_select_multi_clear_probe_test.go` 已删，日志 `.audit/r100-*`。

### 103.4 仍保留 / 边界

- 本轮只补 SelectMulti 主清除按钮的 hover Colors 200ms；antd clear 的 `opacity` 显隐过渡本库当时仍 `ui.Show` 硬切，未复刻（已由 Round 103 §111 以 v2 有值即显适配补齐）。Cascader / TreeSelect（`triggerBox`）的清除按钮已由 Round 96 §104 补齐；SelectSearch 的清除按钮已由 Round 97 §105 对齐 Select 线形 clear；SelectMulti 每个标签内的小 × 也未改。
- MyGo ReduceMotion 仅让 moves 直达，Colors/Opacity 仍平滑（既有边界）。Menu 几何（本地无控件）、Notification 600ms/200ms 容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 104. Round 96：Cascader / TreeSelect 清除按钮对齐 Select clear hover 目标与 200ms 过渡（2026-12-26，goal round 96）

### 104.1 对照与缺口

- antd 6.7.2 `cascader/index.js:25,168` 与 `tree-select/index.js:23,125` 都导入并调用 `useSelectStyle(prefixCls, rootCls)`，所以二者共享 Select 的 `.ant-select-clear` 规则（`select/style/index.js:48-82`）：初始 `colorTextQuaternary`、`&:hover` / `&:focus-visible`→`colorIcon`、`transition: color 200ms ease, opacity 200ms ease`，无 hover 背景。
- 本库 `ant/trigger.go::triggerBox` 被 Cascader（`cascader.go:64`）与 TreeSelect（`treeselect.go:111`）共用。其清除按钮此前 Style 设 `s.Hover(s.Background(t.SurfaceHover))`，子 `Close` 图标恒定 `IconColor(t.TextMuted)`、无 `ui.Animate`：默认色比 antd Quaternary 深，hover 只出现灰底，图标色不变且无帧请求。
- 旧探针（360×160，Column padding20，Cascader 值 `["zj","hz"]` / TreeSelect `"hz"` + AllowClear，`tt.Find("清空选择")` rect `{X:192,Y:28,W:16,H:16}`）：双控件初始 `minSum=360`，`Hover` 后 345（仅灰背景），96/200ms 同值，`FrameRequested=false`。

### 104.2 实现

- `ant/trigger.go` 的 triggerBox 清除按钮移除 `Hover(s.Background(t.SurfaceHover))`，改为 `TextColor(internal.TextQuaternary(t))`、`Hover(TextColor(internal.TextTertiary(t)))` 与 `ui.Animate(&ui.Transition{Animation: selectClearColorMotion, Colors: true})`（复用 §102 的 200ms `EaseCSS` motion，即 `colorIcon` 对齐 `TextTertiary`）；子 Close 图标去掉常量 `TextMuted`，改为继承父按钮 TextColor。只改该 clear 的颜色目标/hover 过渡；不改变尺寸/圆角/label、`ui.Show` 显隐、点击清空、占位/下拉箭头和 API。

### 104.3 测试

- 新增 `ant/uiux_trigger_clear_motion_test.go::TestUIUXCascaderTreeSelectClearHoverColorCSSEase`（360×160，Cascader/TreeSelect 两个子测）：rect `{192,28,16,16}`；`minSum` `base 609 → early 603 → Advance96 后 mid 498 → Advance104 后 final 486` 停帧，progress `.902` 对 `EaseCSS(.64)=.910`，且基线 ≥560 锁住旧 TextMuted 360；移出 MoveTo(2,150)+Advance240 回基线。全 `ant`、1556 golden（无变化）通过；探针 r101 已删，日志 `.audit/r101-*`。

### 104.4 仍保留 / 边界

- 本轮只补 triggerBox（Cascader / TreeSelect）清除按钮的 hover 颜色、去除灰底并加 200ms Colors；`opacity` 显隐过渡当时仍 `ui.Show` 硬切（已由 Round 103 §111 以 v2 有值即显适配补齐）。SelectSearch 的清除按钮已由 Round 97 §105 对齐 Select 线形 clear；SelectMulti 标签内小 × 未改。
- MyGo ReduceMotion 仅让 moves 直达，Colors/Opacity 仍平滑（既有边界）。Menu 几何（本地无控件）、Notification 600ms/200ms 容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 105. Round 97：SelectSearch 清除按钮改为 Select 线形 × 并补 200ms CSS ease（2026-12-26，goal round 97）

### 105.1 对照与缺口

- antd 6.7.2 的 SelectSearch 仍是 `Select showSearch`（`select/index.js:74` 接收 showSearch），清除按钮使用 `.ant-select-clear`（`select/style/index.js:48-82`）：`colorTextQuaternary`、`&:hover` / `&:focus-visible`→`colorIcon`、`color/opacity 200ms ease`；不是输入框 `genAllowClearStyle` 的实心圆叉+300ms（`input/style/index.js:307-337`）。本库 `ant/select_search.go` 误用输入类 `clearControl(t, ...)`，渲染成 12px 实心圆叉，颜色 300ms 过渡。
- 旧探针（360×160，Column padding20，`selected="北京"` + SelectSearch AllowClear，`tt.Find("清除内容")` rect `{X:317,Y:28,W:16,H:16}`，rect 内 RGB 和 <700 的暗像素计数）：初始 `dark=120`（实心圆）；`minSum 573 → Hover 567（FrameRequested=true）→ Advance96 462 → Advance200 423（仍请求帧）→ Advance304 420` 才停帧，即 300ms 曲线。

### 105.2 实现

- `ant/select_search.go` 的 overlay 清除按钮替换 `clearControl(...)` 为自绘 `ui.ButtonBase`（16×16，`Radius(Space(2))`）：`TextColor(internal.TextQuaternary(t))`、`Hover(TextColor(internal.TextTertiary(t)))`、`ui.Animate(&ui.Transition{Animation: selectClearColorMotion, Colors: true})`（复用 §102 的 200ms `EaseCSS`），子 `Icon(Close, IconSizeDIP(t.Space(2.5)))` 继承父文字色。只改清除按钮视觉与过渡；保留朗读名 `loc().Clear` 与原有点击（`selected.Set("")`、`query.Set("")`、触发 OnChange）及输入/弹层/箭头/布局/API 不变；共享输入 `clearControl` 未动。

### 105.3 测试

- 新增 `ant/uiux_select_search_clear_motion_test.go::TestUIUXSelectSearchClearHoverColorCSSEase`（360×160，rect `{317,28,16,16}`）：初始 `dark=12`（旧实心圆 120，断言 4..40）；`minSum base 609 → early 603 → Advance96 mid 498 → Advance104 final 486` 停帧；progress `.902` 对 `EaseCSS(.64)=.910`（旧 96ms 进度约 `.725`）；移出 MoveTo(2,150)+Advance240 淡回基线。SelectSearch / AllowClear / Select 全族、全 `ant`、1556 golden（无变化）通过；探针 r102 已删，日志 `.audit/r102-*`。

### 105.4 仍保留 / 边界

- 本轮只改 SelectSearch 清除按钮的线形 ×、颜色目标与 200ms Colors；保留其朗读名 `Clear`（未改成 ClearSelect 以避免跨输入类测试/契约变更），且不改输入、过滤、弹层、箭头、点击逻辑、几何/API。`opacity` 显隐过渡当时仍 `ui.Show` 硬切（已由 Round 103 §111 以 v2 有值即显适配补齐）；SelectMulti 标签内小 × 未改。
- MyGo ReduceMotion 仅让 moves 直达，Colors/Opacity 仍平滑（既有边界）。Menu 几何（本地无控件）、Notification 600ms/200ms 容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 106. Round 98：Combobox / Autocomplete 清除按钮对齐 Select 线形 × 与 200ms CSS ease（2026-12-26，goal round 98）

### 106.1 对照与缺口

- antd 6.7.2 `auto-complete/AutoComplete.js:9,101,152-159` 用 Select 渲染：`prefixCls = getPrefixCls('select', customizePrefixCls)`，`mode: Select.SECRET_COMBOBOX_MODE_DO_NOT_USE`。因此 AutoComplete/Combobox 的清除按钮同样走 `.ant-select-clear`（`select/style/index.js:48-82`）：线形 Close 图标、`colorTextQuaternary`→hover `colorIcon`、`color/opacity 200ms ease`；不是输入类 `genAllowClearStyle` 的 12px 实心圆叉+300ms。本库 `ant/combobox.go::comboboxCore` 被 Combobox 与 Autocomplete 共用（27-29、217-231 行），AllowClear 仍调用 `clearControl(t, ...)`（`input.go:152`）。
- 旧探针（360×160，Column padding20，分别 Combobox / Autocomplete，值「北京」+AllowClear，`tt.Find("清除内容")` rect `{X:312,Y:28,W:16,H:16}`，RGB 和 <700 的暗像素计数）：两者初始 `dark=120`（实心圆）；`minSum 573→Hover567→Advance96 462→Advance200 423`（仍请求帧）→304ms 420 才停，即 300ms。

### 106.2 实现

- `ant/combobox.go::comboboxCore` 的 AllowClear 分支把 `clearControl(t, ...)` 换成自绘 `ui.ButtonBase`（16×16，`Radius(Space(2))`）：`TextColor(internal.TextQuaternary(t))`、`Hover(TextColor(internal.TextTertiary(t)))`、`ui.Animate(&ui.Transition{Animation: selectClearColorMotion, Colors: true})`；子 `Icon(Close, IconSizeDIP(t.Space(2.5)))` 继承父色。保留 Label `loc().Clear` 与原清空逻辑（`selected.Set("")`、committed/notified/dirty 重置、OnChange）；输入、外框、弹层、布局、几何/API 不变，共享输入 `clearControl` 未动。

### 106.3 测试

- 新增 `ant/uiux_combobox_clear_motion_test.go::TestUIUXComboboxAutocompleteClearHoverColorCSSEase`（360×160，Combobox/Autocomplete 双子测，rect `{312,28,16,16}`）：初始 `dark=12`（旧 120，断言 4..40）；`minSum base609→early603→Advance96 mid498→Advance104 final486` 停帧，progress `.902` 对 `EaseCSS(.64)=.910`（旧 96ms 约 `.725`）；移出 MoveTo(2,150)+Advance240 淡回基线。Combobox/Autocomplete/AllowClear/全 `ant` 通过；探针 r103 已删，日志 `.audit/r103-*`。
- Golden 首次报告 4 张 `samples/testdata/golden/controls/select-32-{light,dark}-{standard,compact}.png` 差异：`ControlFile` index+1 → i=31「自定义候选」`ComboboxCustomDemo`，含带值 AllowClear Combobox。重新渲染到 `.audit/r103-golden-new` 后 RGB diff：standard bbox `(438,26)-(450,38)` 124px，compact bbox `(449,20)-(458,29)` 69px，其它像素完全一致；6× 裁剪确认旧为灰圆白叉、新为透明底线形 ×。验证绝对路径后删除这 4 张基线并重跑 `TestControlScreenshots` 重生成，二次重跑通过；无其它 golden 变化。

### 106.4 仍保留 / 边界

- 本轮只改 comboboxCore（Combobox / Autocomplete）主清除按钮的线形 ×、颜色目标与 200ms Colors；保留 `Clear` 朗读名。`opacity` 显隐过渡当时仍 `ui.Show` 硬切（已由 Round 103 §111 以 v2 有值即显适配补齐）；SelectMulti 标签内小 × 未改；其它输入控件 `clearControl` 不变。
- MyGo ReduceMotion 仅让 moves 直达，Colors/Opacity 仍平滑（既有边界）。Menu 几何（本地无控件）、Notification 600ms/200ms 容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 107. Round 99：Select 家族触发器对齐 300ms 边框/光环，修正 focus 目标色并补 SelectMulti 焦点态（2026-12-26，goal round 99）

### 107.1 对照与缺口

- antd 6.7.2 `select/style/select-input.js:104` 的 `.ant-select` 基类为 `transition: all 300ms`（CSS 默认 ease，覆盖 border/color/shadow）；`select/style/token.js:59-61`：`hoverBorderColor=colorPrimaryHover`、`activeBorderColor=colorPrimary`、`activeOutlineColor=controlOutline`；`select-input.js:32` 的聚焦阴影为 `0 0 0 2px <outline>`。
- 本地旧探针（420×140，Column padding24/Width360，7 个控件均带值；边框采样取外框左边中点，高32中点为 (24,40)）：
  - Select core：外框 hover/focus 200ms，但 focus 用 `inputStatusColorWith` 的 primaryHover`(64,150,255)`；93/94 行内联 200ms Animate。
  - SelectSearch / Combobox / Autocomplete 共用 `inputFrame` 的 Input 200ms；焦点目标 primary 正确但时长比 Select 少 100ms。
  - SelectMulti：hover 边框从 `(217,217,217)` 立即跳到 `(64,150,255)`、`FrameRequested=false`；Tab 聚焦后触发器边框仍为 `217`（只有 MyGo 默认焦点外观，未进入 antd focused 边框/光环）。
  - Cascader / TreeSelect 共用 `triggerBox`：hover/focus 全硬切（`FrameRequested=false`），且 focus 最终也用 primaryHover `(64,150,255)` 而非 primary。
  - 旧 200ms 家族 hover 序列：`217→Move后 207,213,220→96ms 78,156,252→200ms 64,150,255` 停；hard-cut 家族 `Move` 后立刻 `64,150,255`。

### 107.2 实现

- `ant/select.go` 新增包级 `selectTriggerMotion = ui.Animation{300ms, internal.EaseCSS}`（对齐 `select-input.js:104`；与只需 200ms 的 `.ant-select-clear` 分开）。Select core 的触发器 `ui.Animate` 换成该 motion + `Colors/Shadow`；`focusCol` 改用 `inputStatusBaseWith`（colorPrimary），`hoverBorder` 改用 `inputStatusColorWith`（colorPrimaryHover），状态 Error/Warning 继续经 helper；Shadow 用 `focusCol.Alpha(.1)`。
- `ant/select_multi.go`：新增 `focus := ui.NewSignal(false)` 并仅在非 disabled 时挂 `trigger.OnFocus`；触发器 Style 加 `selectTriggerMotion` Colors+Shadow；Dynamic 增加 `case focus.Get() || sel.Open()`：`Background(Surface)`、`BorderColor(focusCol)`、`Shadow(BoxShadow{Spread:2, Color:focusCol.Alpha(.1)})`；hover 用 `hoverCol`，disabled/default 保持原样。已有标签换行/删除/几何不变。
- `ant/trigger.go::triggerBox`：基础 Style 加 `selectTriggerMotion` Colors+Shadow；`stateCol` 拆成 `focusCol = inputStatusBaseWith` 与 `hoverCol = inputStatusColorWith`；Hover 用 hoverCol，Focused 与 `When(open)` 用 focusCol + 同一 2px 10% 光环。
- `ant/select_search.go` / `ant/combobox.go`：在 `frame := inputFrame(t,cfg)` 后追加 `frame.Style(ui.Animate(selectTriggerMotion, Colors/Shadow))`，覆盖 Input 的 200ms；不改共享 `inputFrame` 及其它输入控件。无新 API。

### 107.3 测试

- 新增 `ant/uiux_select_trigger_motion_test.go`：`TestUIUXSelectTriggerHoverColorCSSEase`（76 行）与 `TestUIUXSelectTriggerFocusRingCSSEase`（150 行），表驱动覆盖 Select / SelectMulti / SelectSearch / Combobox / Autocomplete / Cascader / TreeSelect；按 Access 的 PopUpButton/ComboBox 找触发器，hover 采样左边框 (24,40)，Tab focus 采样顶边上方 1px (cx,23) 的光环。
- 新值 7 控件一致：hover `217 → 211,215,218 → 96ms 107,169,244 → 约200ms 67,151,254 → 304ms 64,150,255` 停帧，progress `.719` 对 `EaseCSS(128/300=.4267)=.719`；focus 边框 `217 → 210,213,218 → 77,147,244 → 26,121,254 → 22,119,255`（primary）停帧，progress `.718`；光环像素 `mid 238,245,255 → 200ms/final 231,241,255`，且 96/200 仍请求帧。旧实现 200ms 或硬切、focus 目标错误会失败。
- 旧 5 个 clear motion 测试同步：清除按钮自身 200ms 颜色仍按原断言终态，但同一 hover 现在还触发父触发器 300ms（`FrameRequested=true`）；测试 Advance104 后再断言 300ms 停帧、clear 值保持，移出等待由 240 改 320ms 并断言停帧。
- Golden：首次报告 28 张差异 = 7 个聚焦/展开示例 ×4 主题：`select-06/07/33/39/41`、`extra-02/04`（下拉选择、多选与可搜索、下拉尺寸、可清除下拉、泛型下拉、级联选择、树形下拉选择）；`controlInteractions` 均为 combo/popup/click 打开 + wait300。临时重渲染到 `.audit/r104-golden-new` 后 RGB diff：例如 select-06-light-standard bbox `(14,14)-(466,50)`、2892 像素；内缩 4px 后只剩圆角四角 `(18,18),(461,18),(18,45),(461,45)` 4 点，框内文字/背景/选项不变。验证绝对路径后删除这 28 张基线，重跑 `TestControlScreenshots` 重生成，二次重跑通过。

### 107.4 仍保留 / 边界

- 本轮只改 7 个 Select 家族触发器的外框 300ms Colors+Shadow、focus/hover 目标与 SelectMulti 的 Focused/Open 状态；不改选择选项的 300ms 背景过渡、clear 的 200ms 颜色、几何/文案/点击/键盘/弹层/API。SelectSearch/Combobox/Autocomplete 仍用 `inputFrame` 几何与 Hover/Focus helper，仅其 frame 的 Animate 被 300ms Select motion 覆盖；其它 Input 控件的 200ms 不变。当时箭头颜色目标未改（Select/SelectSearch hover/focus 仍变深、triggerBox 默认仍 Tertiary），已由 Round 100 §108 修正。
- SelectMulti 标签内小 ×（已由 Round 102 §110 补齐）、`opacity` 显隐过渡（已由 Round 103 §111 以 v2 有值即显适配补齐）、旧 backlog（Menu 几何、Notification 容器高度、ghost 退场、成功/Steps 渐变等）未改；整体 goal 保持 active。

## 108. Round 100：Select 家族箭头恢复 antd 静态 colorTextQuaternary（去除 hover/focus 变深）（2026-12-26，goal round 100）

### 108.1 对照与缺口

- antd 6.7.2 `select/style/select-input.js:159-164` 的 `.ant-select-suffix` 固定 `color: token.colorTextQuaternary`，`transition: opacity/color 200ms ease` 只是 suffix 显隐/开关用的过渡；select 样式目录没有 suffix 的 `&:hover`/focus 变深规则（`colorTextTertiary` 未出现在 select 样式中；`index.js:81,84` 的 `colorIcon` 属于 `.ant-select-clear`）。因此箭头启用时恒为 Quaternary，不应在 hover/focus 变深。
- 本地旧探针（420×140，Column padding24/Width360，箭头区域取触发框右端 `X=bx+bw-30,Y=by+6,W=24,H=bh-12` 的 `uploadMinRGBSum`）：Select `base 597 → hover 462 → focus 462`；SelectSearch `597 → hover 462 → focus 597`；Cascader/TreeSelect 初始/hover/focus 全 `327`（`t.TextMuted` 即 `TextTertiary`，默认就比 Quaternary 深）；SelectMulti 全 597（已正确）。Combobox/Autocomplete 没有箭头（与 antd AutoComplete 默认无 showArrow 相符）。

### 108.2 实现

- `ant/select.go`：Select core 的 Dynamic focus/hover 分支把箭头继承的 `s.TextColor` 从 `TextTertiary` 改为 `TextQuaternary`（disabled 仍 `TextDisabled`，默认分支本已 Quaternary），并更新箭头注释；value/placeholder 文本各有自己的 `TextColor` 动态，不受影响。
- `ant/select_search.go`：frame 启用分支仅设 `TextColor(TextQuaternary)`，删掉 `Hover(TextColor(Tertiary))`，箭头 hover 不再变深；disabled 分支不变。
- `ant/trigger.go`：triggerBox 启用箭头 `arrowColor` 从 `t.TextMuted` 改为 `internal.TextQuaternary(t)`；disabled 仍 `TextDisabled`。`select_multi.go` 的 Quaternary 箭头保持不动（无改动）；Combobox/Autocomplete 无箭头。
- 只改箭头静态颜色目标；不改几何/尺寸/间距、边框/光环 300ms 过渡、箭头在 AllowClear 显隐切换、clear 200ms、点击/键盘/弹层/API。

### 108.3 测试

- 新增 `ant/uiux_select_arrow_target_test.go::TestUIUXSelectArrowColorNoHoverOrFocusChange`：复用 7 控件表驱动，跳过无箭头的 Combobox/Autocomplete；与外框 test 同布局（420×140，Column padding24/Width360），箭头扫描区域同旧探针。断言初始约 597（590..605）、hover（MoveTo 中心 + Advance350）仍 597±8、focus（移开 -> Tab + Advance350）仍 597±8 且均停帧。旧实现 Select hover/focus 462、SelectSearch hover 462、triggerBox 327 会失败。
- 全 `ant` 通过；golden 首次报告 28 张差异 = `select-06`（下拉选择）/`select-33`（下拉尺寸）/`select-41`（泛型下拉）与 `extra-02`（级联选择）/`extra-04`（树形下拉选择）/`extra-46`（级联选择三档尺寸）/`extra-47`（树形下拉三档尺寸） ×4 主题；`select-07` 未变（打开的是 SelectMulti，箭头本就正确），`select-39` 未变（AllowClear 时箭头被 Clear 替代隐藏）。临时重渲染到 `.audit/r105-golden-new` 后 RGB diff 全部只在箭头字形：如 select-06-light-standard bbox `(441,29)-(451,35)` 26px、compact `(451,22)-(458,27)` 20px；extra-46/47 三档尺寸 bbox standards `(193,25)-(207,111)` 87px、compact `(145,19)-(155,84)` 60px；其余小箭头 extra-02/04 等 20/29px。验证 28 个白名单绝对路径后删除重生成、二次重跑通过。

### 108.4 仍保留 / 边界

- 本轮只改启用态箭头的静态颜色目标（向 Quaternary 对齐）；不做箭头尺寸/位置/几何调整，不改 disabled/clear/text/popup 等其它目标。Select/SelectSearch 的 300ms 外框与 clear 200ms 过渡保持 §107 / §102；SelectMulti 标签内小 ×（已由 Round 102 §110 补齐）、`opacity` 显隐（已由 Round 103 §111 以 v2 有值即显适配补齐）与旧 backlog 未改；整体 goal 保持 active。

## 109. Round 101：Notification 关闭按钮 color/background 200ms 过渡与 hover/active 色目标（2026-12-26，goal round 101）

### 109.1 对照与缺口

- antd 6.7.2 `notification/style/notification.js:178-200` 的 `.ant-notification-notice-close`：`color: colorIcon`、`background: none`、`transition: color/background-color motionDurationMid`（200ms，未写 timing-function → CSS 默认 ease）；`&:hover { color: colorIconHover; backgroundColor: colorBgTextHover }`、`&:active { backgroundColor: colorBgTextActive }`。`theme/util/alias.js:60-63`：`colorBgTextHover=colorFillSecondary`、`colorBgTextActive=colorFill`、`colorIconHover=colorText`。
- 本库 `ant/feedback_more.go` Notification 的关闭 ButtonBase 旧样式只有 `TextColor(TextTertiary)`、`Hover(TextColor(Palette.Text), Background(SurfaceHover))`：无 `ui.Animate`、无 `Pressed`，且 `SurfaceHover` 是 `controlItemBgHover`（亮 #f5f5f5），不是 antd 的 `colorBgTextHover`（`FillSecondary` #f0f0f0）。
- 旧探针（900×600，open=true 的持久 NotificationDuration(0) 通知 + Description，等入场停稳；RoleButton「关闭」bounds `{830,44,22,22}`，背景点 `(b.X+3, cy)`，`uploadMinRGBSum` 扫按钮）：before bg=`ffffff`、min=`435`、`FrameRequested=false`；`MoveTo(center)` 后立刻 bg=`f5f5f5`、min=`117`、`FrameRequested=false`；96/300ms 不变；`Press(center,0)` 后及 240ms 后仍 `f5f5f5`、min117。

### 109.2 实现

- `ant/feedback_more.go` Notification 段新增 `notificationCloseColorMotion = ui.Animation{200ms, internal.EaseCSS}`（注释节引 notification.js:178-200 与 alias）；关闭按钮的 `Hover` 背景从 `t.SurfaceHover` 改为 `internal.FillSecondary(t)`；新增 `Pressed(TextColor(Palette.Text), Background(internal.Fill(t)))`；Style 追加 `ui.Animate(&ui.Transition{Animation: notificationCloseColorMotion, Colors: true})`。默认 TextTertiary、hover Text `Palette.Text`、22×22 几何/Label `Close`/点击关闭与 Notification 的其它行为均不变；无新 API。

### 109.3 测试

- 新增 `ant/uiux_notification_close_motion_test.go::TestUIUXNotificationCloseColorMotion`（21 行）：等待 Notification 入场停稳后测关闭按钮。初始 bg ffffff/min435；`MoveTo(center)` 请求帧；96ms bg=`f1f1f1`、min=`141`、仍请求帧；`Advance204` 后 bg=`f0f0f0`、min=`117` 停帧；红通道 progress `.933` 对 `EaseCSS(.64)=.910`（±.04；旧硬切 1）。`Press` 经中间背景走 200ms 到 `d9d9d9` 停；`CancelPress` 经中间背景回 `f0f0f0` 停，均验证中间色与 stop。旧实现（无 `FrameRequested`、hover f5f5f5、无 Pressed）会失败。
- 全 `ant`、1556 张 golden（无静态变化）通过；临时探针 `ant/r106_notification_close_probe_test.go` 已删，日志 `.audit/r106-*`。

### 109.4 仍保留 / 边界

- 本轮只改 Notification 关闭按钮的 hover 背景目标/active 背景与 200ms Colors 过渡；未改 22×22 尺寸、初始 TextTertiary/hover Text、点击关闭、Notification 的 stack/hover 暂停/timer/progress/动画入场或列表容器 600ms+200ms 高度过渡旧 backlog。其它 Alert/Drawer/Modal/Tour 关闭按钮已各自完成；整体 goal 保持 active。

## 110. Round 102：SelectMulti 标签内小 × 移除图标对齐 antd remove（TextTertiary→hover Text，无灰底/无过渡）（2026-12-26，goal round 102）

### 110.1 对照与缺口

- antd 6.7.2 `select/style/select-input-multiple.js:88-104` 的 `.ant-select-selection-item-remove`：`color: colorIcon`（本库 `TextTertiary`）、`&:hover { color: colorIconHover }`（本库 `Palette.Text`）、无背景、remove 自身没有 `transition`（父 `.selection-item` 的 transition 只列 height/line-height/padding，且不继承）。
- 本库 `ant/select_multi.go` 的标签小 × 旧 ButtonBase：固定 `IconColor(internal.TextQuaternary(t))`，hover 只有 `Background(Palette.Text.Alpha(.08))`，无图标变色；因此初始过淡、hover 只是灰底而非变深色。旧探针（420×140，Column padding24/Width360，SelectMulti 值北京/上海，`tt.Find("移除 北京")` rect `{73,33,14,14}`，bg 点 `(b.X+2,cy)`、`uploadMinRGBSum`）：初始 bg f0f0f0、min594；`MoveTo(center)` 后立即 bg #dfdfdf、min552（父 trigger 300ms 边框仍请求帧，但图标对象未变）；96ms 同；350ms 停帧 min552。

### 110.2 实现

- `ant/select_multi.go` 标签内小 × 的 ButtonBase：删除 hover 灰底；加 `s.TextColor(internal.TextTertiary(t))` 与 `s.Hover(s.TextColor(s.Palette.Text))`；子 `Icon(Close, IconSizeDIP(t.Space(2)))` 删除常量 `IconColor(TextQuaternary)` 改为继承父文字色。按 antd 不给 remove 加 `ui.Animate`（无颜色 transition，hover 应硬切）。14×14 命中框、圆角、Label `移除 <tag>`、点击移除与 disabled guard 均不变；无新 API。

### 110.3 测试

- 新增 `ant/uiux_select_multi_tag_remove_test.go::TestUIUXSelectMultiTagRemoveColorTargets`（第 22 行；布局 420×140 Column padding24/Width360，tags 北京/上海）：`tt.Find` rect `{73,33,14,14}`；初始 bg f0f0f0、min492；MoveTo 后立即 bg 仍 f0f0f0、min276（Palette.Text）；350ms 后 min 仍 276（无颜色 transition）、父框过渡停帧；移出 350ms 后 min492/bg f0f0f0 且停帧。旧实现（初始 594、hover bg #dfdfdf/min552）会失败。
- Golden 首次报告 16 张：`select-07`（多选与可搜索）/`select-22`（多选禁用）/`select-34`（多选尺寸）/`select-37`（多选上限）×4 主题。临时重渲染到 `.audit/r107-golden-new` 后 RGB diff 只在各标签小 × 字形：单个 compact bbox `(57,22)-(61,26)` 16px、standard `(69,29)-(75,35)` 28px；双标签 32/56px；多选尺寸三档 96/168px（=3 倍）。验证白名单绝对路径后删除重生成、二次重跑通过。

### 110.4 仍保留 / 边界

- 本轮只改 SelectMulti 标签 remove 的图标初始/hover 色与去灰底；不改 14×14 几何/圆角/Label/点击/disabled guard，也不给 remove 加过渡（antd 无 transition）。SelectMulti 主 clear 200ms、`opacity` 显隐（已由 Round 103 §111 以 v2 有值即显适配补齐）、Notification 容器高度与其它旧 backlog 未改；整体 goal 保持 active。

## 111. Round 103：Select 家族 clear/arrow 补 200ms opacity 显隐淡化（v2 有值即显适配，沿用 antd 时长与 ease）（2026-12-26，goal round 103）

### 111.1 对照与缺口

- antd 6.7.2 `select/style/index.js:48-88` 的 `.ant-select-clear`：基础 `opacity: 0`，`transition: color 200ms ease, opacity 200ms ease`；`:hover, :focus-within` 与 `@media(hover:none)` 的 `hoverShowClearStyle`（`:15-26`、`:89-90`）把 clear 设为 `opacity: 1`，并把 `.ant-select-suffix:not(:last-child)` 设为 `opacity: 0; pointer-events: none`；`select/style/select-input.js:159-165` 的 `.ant-select-suffix` 也声明 `transition: opacity 200ms ease, color 200ms ease`。但 antd 的 opacity 由 hover/focus 门控，值变化不是触发条件：rc-select 的 `useAllowClear` 在值为空时给 `clearIcon=null`，clear 节点随值存在而挂载、清空即卸载，所以 antd 没有“值切换时 clear 退场淡出/arrow 淡入”的过渡。
- 本库 6 条实现路径（7 个公开入口）此前都用 `ui.Show(clear, arrow)` 切分支：clear 的 `ui.Animate` 只有 `Colors: true`、没有 `Opacity`，arrow 也没有 transition；换分支时新节点直接全量出现、旧节点立即消失。本库 v2 沿用「有值即显 clear、否则 arrow」的既有可发现性取舍，本轮把 antd 的 200ms ease 用到这个值驱动的显隐切换（v2 适配扩展，不是 antd hover/focus 门控原样复刻）。旧探针（320×120 Select 有值）：clear rect `{292,8,16,16}`、minSum 609、`FrameRequested=false`；`Set("")` + Frame 后首帧立即 arrow minSum 597、`FrameRequested=false`，96/200/216ms 仍 597 且不请求帧；再 `Set("北京")` 后首帧 clear 立即 minSum 609、无帧请求。（`minSum` 为 `uploadMinRGBSum`。）

### 111.2 实现

- `ant/select.go:30` 新增 `selectClearVisibilityTransition()`：返回 `&ui.Transition{Animation: selectClearColorMotion, Colors: true, Opacity: true}`（复用 §102 的 200ms `EaseCSS`）。clear 与 arrow 挂 `s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0))`；挂 `ui.Animate(selectClearVisibilityTransition())` 的调用点为：Select core `select.go:206`（arrow）与 `:221`（clear）；SelectMulti `select_multi.go:96`（arrow）与 `:185`（clear）；SelectSearch `select_search.go:120`（arrow）与 `:137`（clear）；Combobox/Autocomplete 共用的 comboboxCore `combobox.go:140`（clear，无 arrow，清空后该栏位淡出为空）；Cascader / TreeSelect 的 triggerBox `trigger.go:99`（clear）与 `:116`（arrow）。
- 依赖 MyGo 的 `ui.Show` 语义：旧分支移除时保留退场 ghost（播 `Exit`，期间不占布局、不接收输入、不向读屏暴露，结束后才移除），新分支从 `Enter` 起播。因此无需改成常驻双层（不需要 Pagination 那种 `PassThrough`），仍由现有 `ui.Show(clear, arrow)` 决定逻辑显隐；`Clear` / `ClearSelect` 朗读名、点击清空/OnChange、宽高/圆角/位置、hover/active 色目标、disabled guard 均不变。arrow 的 `Colors` 同步补上 antd suffix 的 color 200ms（启用/禁用/主题切换颜色也平滑）。同时修正 `triggerBox` godoc 中“有值且悬停/聚焦/触屏才显示”的过期描述为 v2 有值即显。

### 111.3 验证

- 新增 `ant/uiux_select_clear_visibility_motion_test.go:30` 的 `TestUIUXSelectFamilyClearVisibilityOpacityMotion`（360×150，Column padding20）：参数化七入口（Select / SelectMulti / SelectSearch / Combobox / Autocomplete / Cascader / TreeSelect，覆盖 5 条实现路径），初态有值等两帧取 clear rect 与 minSum，再 `set(false)`→Frame、Advance 96ms、Advance 104ms、Advance 16ms 取 0/96/200/216ms 的值；随后 `set(true)` 同法。断言首帧与 96ms 均 `FrameRequested=true`、200ms 后停帧；即时与中间 minSum 不得等于 settled（旧硬切会首帧就终态）；清空终态 `emptyFinal` 为 arrow 597 / 无 arrow 空白 765；重现 clear rect 不变、终态回初始 settled。
  - Select / SelectMulti / Cascader / TreeSelect：clear settled 609；exit 0/96/200 = 609/600/597；enter = 600/612/609。
  - SelectSearch：609；exit 615/609/597；enter 606/618/609。
  - Combobox / Autocomplete：609；exit 618/750/765（无 arrow，淡出至白）；enter 756/624/609；96ms 以白底归一化的 opacity 进度 exit/enter=`0.904/0.904`，对 `EaseCSS(.64)=0.910`（容差 0.04）。
- 全 `ant` 通过；1556 张 golden 通过（settled 终态不变，无 golden 更新）。临时探针 `ant/r108_select_clear_visibility_probe_test.go` 已删，日志 `.audit/r108-*`。

### 111.4 仍保留 / 边界

- 本轮只改 Select 家族主 clear / 下拉箭头在 Show 分支切换时的 opacity 200ms 淡入淡出与 arrow 的 color 200ms；不改 `Clear` vs `ClearSelect` 朗读名、值/点击/过滤/弹层行为、控件几何、静态色目标（Quaternary→hover TextTertiary），也不改输入类 `clearControl` 的实心圆叉、Label、disabled guard。
- 本库 v2 继续采用「有选中值即显示 clear（替代箭头）」的既有可发现性取舍，未复刻 antd `:hover, :focus-within` / `@media(hover:none)` 的 clear 显隐门控、`pointer-events:none` 的 suffix 隐藏，以及 clear 节点随值清空立即卸载的原生时序；本轮值驱动 200ms 淡入/淡出（含清空后 clear ghost 退场）是对 antd 时长/ease 的适配扩展，不是逐帧复刻。Notification 600ms/200ms 列表容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 引擎边界等旧 backlog 不变；整体 goal 保持 active。

## 112. Round 104：ant-mobile Button loading 态并入 disabled 的整体 40% 不透明度（2026-12-26，goal round 104）

### 112.1 对照与缺口

- antd-mobile 5.43.0 `es/components/button/button.js:26`：`const disabled = props.disabled || loading;`；`:54` 给 loading 也加 `adm-button-disabled` class；`button.css:85-87` 的 `.adm-button-disabled { opacity: 0.4 }`。loading 与 disabled 一样，整颗按钮（含 loader/loadingText）40% 不透明度。
- 本库 `ant-mobile/button.go` 的 `guard := cfg.disabled || cfg.loading` 已用于 `el.Disabled(guard)` 与点击拦截，但 `s.Opacity(0.4)` 旧条件只有 `cfg.disabled`；`el.Disabled(guard).DimDisabled(false)` 又关闭了 ButtonBase 自带淡化，因此 loading 主色实底按钮保持全不透明（仅内层 DotLoading 自身 0.6）。旧探针（390×260，Column padding16/gap12，普通/加载/禁用均 primary 实底，采样 `(b.X+4, b.Y+b.H/2)`）：普通 `22,119,255`；loading 也 `22,119,255`（但 Access `Disabled=true`、点击不回调）；disabled 为 40% 合成 `162,201,255`。
- 既有 `Button` godoc 只写 disabled 40%、loading 替换内容并拦截点击，未说明 loading 也要整体 40%。

### 112.2 实现

- `ant-mobile/button.go:186` 把 `if cfg.disabled` 改为 `if cfg.disabled || cfg.loading`，同样追加 `s.Opacity(0.4)`（已有 `150ms EaseCSS` 的 Opacity 过渡复用）。点击 guard、`el.Disabled(guard)`、`DimDisabled(false)`、loader 的 0.6、loadingText/ButtonContent 替换、布局/配色/几何/API 均不变；顶部 godoc 与 `ButtonLoading` godoc 补“整按钮 40% 不透明度”并与 disabled 对齐。

### 112.3 验证

- 新增 `ant-mobile/uiux_button_loading_opacity_test.go:19` 的 `TestUIUXButtonLoadingOpacity`（390×260，普通/加载/禁用 primary 实底）：断言普通像素 `22,119,255`、loading Access 为 Disabled、loading 像素等于 disabled 的 40% 合成 `162,201,255` 且不等于普通（旧实现 loading == 普通，会失败）、差量 ≥50、loading 点击不回调、普通 primary 未被牵连。
- 全 `ant-mobile`（含 `TestMobileScreenshots` 8 示例 ×2 主题）通过；16 张移动 golden 的 button 示例不含 loading，无基线变化。临时探针 `ant-mobile/r110_button_loading_opacity_probe_test.go` 已删，日志 `.audit/r110-*`。`samples/mobile` 的 `BtnLoadDisable` 加载态会按上游从全不透明变为 40%（示例不在 16 张固定截图内）。

### 112.4 仍保留 / 边界

- 本轮只改 ant-mobile Button loading 态的整按钮不透明度（与 disabled 共用 40%）；不改 disabled/loading 的点击语义、loading content 替换、Outer/Inner 配色、尺寸/圆角/描边、press 叠加、过渡时长/曲线或 API，也不改 antd `Button`/其它 ant-mobile 控件。
- antd-mobile 的其它旧 backlog（Picker loading/Popup、ReduceMotion、真实设备验收等）与桌面 Notification 容器高度、Menu 几何、ghost 退场内容子树等不变；整体 goal 保持 active。

## 113. Round 105：Checkbox 选中态 hover 边框对齐 antd transparent（2026-12-26，goal round 105）

### 113.1 对照与缺口

- antd 6.7.2 `checkbox/style/index.js:121-124`（wrapper hover）与 `:142-145`（自身 `:hover`）规定选中项 hover：`backgroundColor: colorPrimaryHover`、`borderColor: transparent`（未选中项 `:116-118` 仍是 border→colorPrimary，mixed/disabled 不变）。
- 本库 `ant/checkbox.go::checkboxFace` 的选中分支此前在两处都是 `s.Hover(s.Background(hover), s.BorderColor(hover))` / `s.GroupHover(..., s.BorderColor(hover))`，与 antd 的透明边框不符。共享 `checkboxFace` 覆盖 Checkbox、CheckboxGroup 子项与全选主框。
- 旧探针（360×140，Column padding24，预勾选 Checkbox「同意协议」）：accent 面 bbox 约 x24–39/y25–40；初始填充 `(22,119,255)`；hover 标签（GroupHover）与 hover 方块（Hover）后填充均 `(64,150,255)`，顶边偏内 `(minX+2,cy0)=(26,25)` 为 `(82,160,255)`；旧、新在直边中心 `(24,32)` 都等于填充，必须看 1px 外缘才区分。新旧 hover 图 RGB 差异仅在 bbox `(24,25)-(40,41)` 的 **28 个边框/圆角像素**；初始图 0 差异。

### 113.2 实现

- `ant/checkbox.go:152-153`：选中分支 `s.Hover` 与 `s.GroupHover` 的 `s.BorderColor(hover)` 改为 `s.BorderColor(s.Transparent)`，背景仍 `HoverColor(t,t.Accent)`（即 colorPrimaryHover），`s.BorderWidth(1)` 不变；未选中/mixed 的 hover→Accent、disabled 分支、300ms Colors 过渡、Wave/焦点/几何/点击语义均不变。无新 API。
- 旧/新 PNG 逐像素比较：hover 后顶边 `(26,25)` 由 `(82,160,255)` 变 `(123,182,255)`（更浅的透明边框抗锯齿），填充仍 `(64,150,255)`；旧→新仅 28 个外缘像素改变。

### 113.3 验证

- 新增 `ant/uiux_checkbox_checked_hover_border_test.go:21::TestUIUXCheckboxCheckedHoverTransparentBorder`：360×140，预勾选 Checkbox，扫描 16px 面求 accent bbox；断言初始填充 `(22,119,255)`；`tt.Hover("同意协议")` 的 GroupHover 与指针落面中心的 Hover 都使填充 `(64,150,255)`、顶边 R≥100 且 `border.R-fill.R≥40`（新 123−64=59；旧 82−64=18 会失败）；移出后填充回初始色。
- 全 `ant` 通过；1556 张 golden 通过（hover-only 改动，无静态基线变化）。临时探针 `ant/r111_checkbox_checked_hover_probe_test.go` 已删，日志 `.audit/r111-*`。

### 113.4 仍保留 / 边界

- 本轮只改 Checkbox 选中态 hover 的 border 目标色；不改变未选中/mixed hover、背景/勾选动画、disabled/焦点/Wave/几何/文字或 API。如实边界：直边中心像素不变，视觉差只在 1px 外缘抗锯齿（28 像素、顶边 R 82→123），不应宣称显著肉眼改善；同 Radio §101 的原则。
- 独立实现的视觉复选框在 Round105 时尚未纳入：`ant/table.go::tableCheckboxFace` 与 `ant/transfer.go::transferSelectAllBox` / `transferCheckbox` 的 checked hover 目标与 300ms Colors 差，已由 Round 106 §114 补齐。
- 其余旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变；整体 goal 保持 active。



## 114. Round 106：Table / Transfer 独立复选框补齐 checked hover 与 300ms Colors 过渡（2026-12-26，goal round 106）

### 114.1 对照与缺口

- antd Checkbox 同一规则：`checkbox/style/index.js:121-124,142-145` 的 checked hover（wrapper hover 与自身 `:hover`）为 `backgroundColor: colorPrimaryHover`、`borderColor: transparent`；`:66` 方块基础 `transition: all 300ms`（默认 CSS ease）。Table 选择列与 Transfer 的复选框在 antd 都直接使用 Checkbox，因此同样适用；Transfer 全选/行框不能例外。
- 本库三个独立视觉复选框仍各有旧差：`ant/table.go::tableCheckboxFace` 的 checked 分支只有 `Background(t.Accent)`+`BorderColor(t.Accent)`+`Hover(Background(t.Accent))`（无 GroupHover、无 Colors Animate；checked hover 完全不改目标）；`ant/transfer.go::transferSelectAllBox` 的 checked hover 已把背景改为 HoverColor，但 border 仍 HoverColor；`transferCheckbox` 的 checked 分支只有 Accent 背景/边框、完全没有 hover 分支，三处均无 300ms Colors。
- 旧探针：Table 420×280、一行「甲」+`TableSelection`，点击行选中全部后移出指针等 320ms：表头「全选」bounds `{1,18.23877,32,16}`、accent box `{minX:9,cy0:18,cy1:33}`，初始 border `(44,131,254)`/fill `(22,119,255)`，hover 标签或方块仍 `(44,131,254)/(22,119,255)`；行「选择第 1 行」bounds `{1,61.71631,32,32}`、box `{minX:9,cy0:70,cy1:85}`，初始 `(42,131,255)/(22,119,255)`，hover 仍 fill22（border 37,129,255 只因行 hover 底变更）。Transfer 600×380、Column padding12、点击「候选 A/B」后：全选「全选 未选」bounds `{25,24.5,16,16}`、box `{minX:25,cy0:25,cy1:40}`，初始 `(44,132,255)/(22,119,255)`，旧 hover `(82,160,255)/(64,150,255)`（背景对、border 非 transparent）；行「候选 A」bounds `{13,53,178,32}`、box `{minX:25,cy0:61,cy1:76}`，初始 `(42,131,255)/(22,119,255)`，旧 label/face hover 均仍 fill22。

### 114.2 实现

- `ant/table.go::tableCheckboxFace`：新建方块挂 `ui.Animate{300ms EaseCSS, Colors:true}`（table.go:978）；checked 分支的 Hover 改为 `Background(HoverColor(t,t.Accent)), BorderColor(style.Transparent)`，并补同值 `GroupHover`（:998-999）。未选中/mixed 的 hover 边框→Accent、disabled 分支/勾/半选图标/几何/点击不变。
- `ant/transfer.go::transferSelectAllBox`：挂 `ui.Animate{transferItemColorMotion, Colors:true}`（:544；已有 `transferItemColorMotion` 为 300ms EaseCSS）；checked Hover 的 `BorderColor` 由 HoverColor 改 `s.Transparent`（:554）。`transferCheckbox`：挂同款 Colors（:626）；checked 分支补 `Hover` 与 `GroupHover` 的 `Background(HoverColor), BorderColor(s.Transparent)`（:639-640）；off/disabled 分支不动。
- Table 两处 ButtonBase（hc/cb）与 Transfer 行已有 `.Group()`，Transfer 全选是自身 Hover；无新导出 API、无状态语义变更。

### 114.3 验证

- 新增 `ant/uiux_table_transfer_checkbox_hover_test.go:57::TestUIUXTableTransferCheckboxCheckedHover`：Table 一行全选后逐项测「全选」与「选择第 1 行」，分别移入 wrapper-only（GroupHover）与方块中心（Hover）；Transfer 点击两行后测「全选 未选」与「候选 A」行框（行标签 GroupHover + 方块中心 Hover）。四路径均断言初始 fill `(22,119,255)`；hover 终态 fill `(64,150,255)`，border R≥90 且 border.R−fill.R≥25（新 R 121/102/123/102；旧 44/37/82/37 会失败）；96ms fill R=52 → progress `.714` 对 `EaseCSS(128/300)=.719`（容差 .04），首帧/96ms `FrameRequested=true`、300ms 后停帧并回初始色。
- 全 `ant` 通过；1556 张 golden 通过（hover-only + mid-frame 改动，无静态变化）。临时探针 `ant/r112_table_transfer_checkbox_hover_probe_test.go` 已删，日志 `.audit/r112-*`。

### 114.4 仍保留 / 边界

- 本轮只补齐 Table/Transfer 三个独立视觉复选框 checked 态的 hover 目标（含 GroupHover）与 300ms Colors 过渡；不改未选中/mixed/disabled、check 图标入场/退场、行/列表项背景过渡、尺寸/圆角/1px 边框、点击/键盘/集合语义或 API。Table 的 `tableColorMotion` 是 200ms（td/th 行底色）与本轮 checkbox 300ms 分开，未混用。
- 其余旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变；整体 goal 保持 active。

## 115. Round 107：InputNumber 步进按钮对齐 antd 初始/hover/disabled 配色（仍保留常显与 hover 高度几何）（2026-12-26，goal round 107）

### 115.1 对照与缺口

- antd 6.7.2 `input-number/style/index.js:146-166` 的 step action：`transition: all ${motionDurationMid} linear`（200ms linear）；`:160-162` hover **只**把文字色转 `handleHoverColor`（`token.js:15` = `colorPrimary`），不改背景；`:163-166` disabled 色 `colorTextDisabled`。`:201-208` 的 input-mode action 初始色 `colorIcon`（`theme/util/alias.js:62` = `colorTextTertiary`），并声明 hover 高度 50%→60%。
- 本库 Round27 起有意保留「步进按钮常显、hover 用 `SurfaceHover` 背景 + `Palette.Text` 色」的发现性简化；`ant/input.go` 旧 battrs 初始 `Palette.TextMuted`（`bridge.go:30` 实为 TextSecondary 0.65）、hover 同时改灰底与 Text、disabled 仍 TextMuted。旧探针（360×180，Column padding24，值12）：初始背景 `ffffff`、arrow 最暗像素 `(101,33)=(142,142,142)`、minSum426；hover 停稳背景 `f5f5f5`、最暗 `(98,98,98)`、minSum294；press 背景 `fafafa`、取消回 f5；移出回初始。

### 115.2 实现

- `ant/input.go:1038` 初始 icon 改 `internal.TextTertiary(t)`（antd colorIcon）；`:1039` hover 改 `s.Hover(s.TextColor(s.Palette.Accent))`（handleHoverColor=colorPrimary，删除 SurfaceHover 背景）；`:1044` disabled 改 `internal.TextDisabled(t)`（colorTextDisabled=TextQuaternary）。沿用已有的 `ui.Animate{200ms, ui.Linear, Colors: true}` 与 `Pressed(Background(FillAlter))`，不改几何/值/键盘/点击逻辑/API。
- **当时未改** hover 高度 50%→60% 与 actions 宽度/opacity 展开（仍沿用本库常显、固定列宽的发现性取舍；其中 hover 高度几何已由 Round 108 §116 补齐）；`TextTertiary` / `TextDisabled` 同步使用高对比度 helper 的既有语义。

### 115.3 验证

- 改写 `ant/uiux_input_focus_motion_test.go:285::TestUIUXNumberInputStepMotionLinear`：以 arrow 固定最暗像素 R 通道验证 200ms linear（初始177→约128ms采样125→终态96，progress `.642` 对 `.640`；旧测试测灰底 255→245）；断言 hover 背景保持 `ffffff`、终态 icon 为 colorPrimary（96,162,255 抗锯齿）、首帧 Animating/FrameRequested 与停帧、值不变。（Round108 加入高度后已改写为 v=99 disabled 固定像素 .559，见 §116.3。）
- 改写 `ant/uiux_numberinput_pressed_motion_test.go:21::TestUIUXNumberInputStepPressedBackgroundTransition`：初始最暗灰177；hover 白底+主色文字；press 背景 `fafafa`（经过中间色），cancel 回 `ffffff`，移出 icon 回177，耗尽 `v=99` 后 icon 变灰 `211,211,211`（colorTextDisabled，比初始更浅）、背景仍白、值不变。旧实现初始142 / hover 灰底 f5 / disabled 与初始同色会失败。（Round108 加入高度后 hover/cancel 改用当前 bounds 内 max(B−R)；见 §116.3。）
- Golden 16 张（`input-03/11/27/45 × light/dark/standard/compact`）只变步进箭头列：compact 单组34、standard32；`input-45` 两组68/64；bbox 宽6–7，无文字/边框/背景差异。验证白名单绝对路径后删除重生成、二次重跑通过。全 `ant` 通过；1556 张 golden 重生成后通过。临时探针 `ant/r113_numberinput_hover_colors_probe_test.go` 已删，日志 `.audit/r113-*`。

### 115.4 仍保留 / 边界

- 本轮只改 NumberInput 步进按钮初始/hover/disabled 的配色目标（及依赖它们的旧测试族）；不改 hover 高度 50%→60%、actions 宽度/opacity 展开、按钮常显、边框/分隔线、步进值/键盘/点击/语义或 API。高度几何当时仍按 §82.4 旧边界保留；Round 108（§116）已补齐 hover 高度几何，actions 展开与常显仍保留（两者后由 Round150 §158 关闭）。
- 其余旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变；整体 goal 保持 active。

## 116. Round 108：InputNumber 步进按钮补齐 hover 高度 50%→60% 的 flex 等效过渡（2026-12-26，goal round 108）

### 116.1 对照与缺口

- antd 6.7.2 `input-number/style/index.js:146-166` 的 action 自己声明 `transition: all ${motionDurationMid} linear`（200ms linear）；`:201-208` 的 input-mode action 常态 `height:50%`，hover 非 disabled `height:60%`；`:171-183` 的 `.actions` 是 `height:100%; display:flex; flex-direction:column; align-items:stretch; overflow:hidden`，`:187-195` 两项 `flex:auto`。Round 107（§115）已补齐初始/hover/disabled 配色，但仍保留 hover 高度几何作为边界。
- **Edge159 实测**（`.audit/r114-flex-edge.html`，100px actions、两项 `flex:auto;height:50%`，去掉 transition 看终态，因为 headless 虚拟时间不推进 CSS transition）：初始 50/50；hover 上项（height60%）→ 上 **54.5469** / 下 **45.4531**；hover 下项反向对称。原因是 flex-shrink 按基础高 60 + 50 = 110 比例分配，最终为 60/110 与 50/110，不是 50%→60% 字面的 60/40。本库对齐这个浏览器计算终态。
- MyGo 直接 `s.Hover(s.Height(contentH*0.6))` 的探针（360×180，padding24，contentH=30）：hover 上项终态 18/12（60/40），hover 下项颜色已变但上项先声明只压后一项、下项高度仍 15/15。故改为两侧 hover 信号同步驱动高度，不依赖 MyGo Column 只压缩最后一项的行为。

### 116.2 实现

- `ant/input.go:1015` 的 handlers Column 加 `s.Overflow(s.Clip)`（对应 `.actions` 的 overflow:hidden；信号高度恒和 contentH，只作裁切保险）。
- `ant/input.go:1018` 创建两个 `*ui.Signal[bool]`；`:1031-1034` 的 `otherExhausted`；`:1035` 取 `selfHover/otherHover`，按钮创建后 `:1094` `btn.OnHover(func(in bool){ selfHover.Set(in) })`。`:1044-1057` 动态 `s.Height`：`selfBasis, otherBasis` 都从 0.5 起，仅 `hover && !exhausted` 时各自升到 0.6，返回 `contentH*selfBasis/(selfBasis+otherBasis)`。于是无有效 hover 15/15；单侧 hover 60/110 与 50/110（16.363636/13.636364，反向对称）；双方有效 hover 60/120 回 15/15。**复核回归**：耗尽项 basis 仍 0.5 参与 shrink——v=99 悬停下项应 13.636364/16.363636（第一版 early `exhausted→half` 错给 15/16.363636、和 31.363636），v=0 悬停上项对称；不能 early return half。
- `:1070` 的 `s.Hover` 仍只把文字色转 `Palette.Accent`；`:1079-1083` 原有 200ms `ui.Linear` + `Colors` transition 追加 `Height: true`，对应 action `:154` 的 `transition: all ... linear`。无新 API；按钮常显、固定列宽、边框/分隔线、步进/键盘/点击语义均不变。

### 116.3 验证

- 新增 `ant/uiux_numberinput_height_motion_test.go:20::TestUIUXNumberInputStepHoverHeightMotion`（360×180，padding24，v=12，Range0–99）：初始 15/15；上项 hover 后 `tt.Frame()`+96ms → 15.872726/14.127274（progress `.640`，和 30）；停稳 → **16.363636/13.636364**；仍悬停中 `v.Set(99)` → 15/15，`v.Set(12)` 恢复 → 16.363636/13.636364；移出 → 15/15；下项 hover 中间帧 → 14.127274/15.872726，停稳 → 13.636364/16.363636；断言首帧请求/Animating、停帧、中间和及值不变。
- 新增 `ant/uiux_numberinput_height_motion_test.go:175::TestUIUXNumberInputStepExhaustedSiblingHeightMotion`：v=99 悬停可用下项 → 13.636364/16.363636；指针不动 `v.Set(12)` 恢复 → 同上；指针仍在下项时 `v.Set(0)` 自身耗尽 → 15/15；直接移到可用上项（v=0）→ 16.363636/13.636364（下项耗尽仍 50/110）；`v.Set(12)` 恢复 → 同上；直接从上项跨到下项 → 13.636364/16.363636；和恒 30。
- 改写 `ant/uiux_input_focus_motion_test.go:284::TestUIUXNumberInputStepMotionLinear`：高度加入后 arrow 会位移，旧固定最暗像素 `(101,33)` 的 hover 终色已变成 201,224,255、progress `-2.167`；改测 **v=99 耗尽 disabled** 的固定像素颜色 177→96ms **196**→终态 **211**，progress **`.559`** 对 200ms linear `.560`（初始/终态精确区间 172–182 / 205–215），并断言 Animating/FrameRequested/停帧。
- 改写 `ant/uiux_numberinput_pressed_motion_test.go:21::TestUIUXNumberInputStepPressedBackgroundTransition` 的 hover/cancel 判断：固定 arrow 像素会跟随高度移动，改为每次按 `AccessByRole` 当前 bounds 量 `max(B−R)`（初始 0 → hover 159；cancel 后 >100），背景仍断言 hover 白底、press fafafa（经过中间色）、cancel 回 ffffff、移出最暗灰 177、v=99 耗尽 211 灰、值不变。
- 全 `ant` 通过；1556 张 golden 通过且**无静态基线变化**（仅 hover 动态几何）。临时探针 `ant/r114_numberinput_height_probe_test.go` 与 `ant/r114_exhaust_hover_probe_test.go` 已删；日志 `.audit/r114-*`。

### 116.4 仍保留 / 边界

- 本轮只补齐 NumberInput input-mode 步进按钮的 hover 高度几何（200ms linear、等效终态 60/110 与 50/110）；**未做** antd `.actions` 的宽度/opacity 展开（常显仍保留；Round150 §158 已关闭：默认隐藏、悬停/聚焦200ms展开）；边框/分隔线、步进值/键盘/点击/语义或 API 不变；不修改 MyGo Column 的全局布局语义。
- 其余旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变；整体 goal 保持 active。

## 117. Round 109：审查台账校准——关闭 ProgressSuccessColor 与移动端初始偏差的过期记录（2026-12-26，goal round 109）

### 117.1 校准内容

- 本轮不改变任何控件行为/API/视觉基线；在核对当前代码、测试与 antd 6.7.2 类型后发现注释与初始台账互相矛盾：
  - `ant/feedback.go::ProgressStrokeColor` godoc 仍写“success.strokeColor 仍未移植”，但 `ProgressSuccessColor` 已由 Round16/17（§25/§26）实现并支持 `success.strokeColor` 实色（`antd progress/progress.d.ts:40-42` 的 `SuccessProps.strokeColor?: string` 只接受 string，没有渐变/对象形式）。godoc 改为指向 `ProgressSuccessColor`，并注明该字段类型仅 string。
  - docs/20 §40.1 及 §38 旧边界仍把 `success.strokeColor` / `strokeColor` 渐变分别写“未移植/仍未做”。加历史注记：`ProgressSuccessColor`（Round16/17 §25/§26）与 `ProgressStrokeGradient`（Round35/36 §43/§44）后续已关闭，避免读者误当当前缺口。
  - [docs/design/16-mobile.md §12.2](16-mobile.md) 的 10 条“已知偏差”是 2026-12-18 建包快照；其中 §12.4 后已关闭的 #4 NumberKeyboard 右侧列、#5 ImageViewer 缩放、#8 Stepper 换肤、#9 WaterMark 旋转、#10 PickerView/CascadePickerView 选中行高亮与上下 1px 线，直接在旧条目上标注已关闭并加状态提示。未确认关闭的 #1/#2/#3/#6/#7 保留原记录。

### 117.2 验证与边界

- 代码仅改 `ant/feedback.go` 注释与文档；`go test ./ant -run Progress -count=1` 与 `go test ./ant-mobile -count=1` 通过（含 `TestUIUXProgressSuccessSegment`、Circle success/渐变测试、`TestMobileScreenshots` 16 张），`gofmt`/`git diff --check` 通过。无 golden、API、语义变化。
- 其余旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变；整体 goal 保持 active。

## 118. Round 110：DateInput / TimeInput / DateRangeInput 对齐 outlined 焦点环与 200ms 过渡，并修复输入框 hover 覆盖 focus 边色（2026-12-26，goal round 110）

### 118.1 对照与缺口

- antd 6.7.2 `date-picker/style/index.js:94`：picker root 声明 `transition: border / box-shadow / background-color 200ms`（默认 CSS ease）；root 经 `variants.js:6` 套用 `input/style/variants.js:25-39` 的 outlined 规则：hover 只换 `hoverBorderColor` 并维持容器白底，`:focus-within` 为 1px `activeBorderColor`（primary）+ 2px `activeShadow`（controlOutline 10%）。本地 `wrapPickerWidth` 旧实现只管宽高/字号/圆角与 Invalid 边，没有 focus 状态样式或过渡。
- **旧探针**（420×180，Column padding24；DateInput/DateRangeInput 宽 224/304）：初始 top 边 217、外 2px 光环带白；hover 后**背景变 245**（MyGo DateInput 继承的 buttonStyle 灰 hover 底）而边仍 217；聚焦瞬间外环直接变 `145,202,255`（原生即时环）、边仍 217、无 `FrameRequested` / `Animating`。TimeInput hover 无变化；点击小时段聚焦边从 217 **硬切** 22,119,255，无光环。
- **额外发现（全局输入框）**：MyGo 状态合并顺序 `… FocusWithin, Hover, Pressed, Focused …`（`style/attr.go:190-199`），Hover 晚于 FocusWithin 会覆盖同属性。实测 TextInput **先 hover 再聚焦** 时 shadow 到 231,241,255，但边框永久停在 hover 的 64,150,255（不到 primary 22,119,255）；DateInput/DateRangeInput 同理。此前的 focus 测试只用无 hover 的 `tt.Focus`，漏掉了指针悬停中聚焦这条常见路径（hover 信号与聚焦状态并存，与真实点击后的样式状态一致）。

### 118.2 实现

- `ant/input.go:227::inputFocusRing` 不再依赖会被 Hover 覆盖的 `s.Hover(BorderColor)`：`ant/input.go:237::inputFocusBorder` 安装 `ui.NewSignal(false)` + `el.OnHover`，边色由互斥动态层 `s.When(hovered && !el.FocusWithin(), hoverCol)`（`:243`）与 `s.When(el.FocusWithin(), activeCol)`（`:244`）决定；`inputFocusRing` 再叠 `s.FocusWithin` 的 2px 10% `Shadow`。TextInput/TextArea/NumberInput/Combobox/SelectSearch/Native 等所有经 `inputFrame` 或 `inputFocusRing` 的路径统一获得“focus 覆盖 hover”。
- 移除 `inputFrame`（`ant/input.go:92` 起）、TextArea、NumberInput 里的 `s.Hover(s.BorderColor(hover))` 状态边色（保留 200ms Colors/Shadow）；picker 的 `s.Hover` 只覆盖 `Background(bg)`，让 DateInput/DateRangeInput hover 保持白底。
- `ant/picker.go:421::wrapPickerWidth` 改用 `inputFrameColors` 的 bg/border/hover + 200ms `EaseCSS` `Colors+Shadow` transition；新增 `focusHalo` 分支：DateInput/DateRangeInput 走 `inputFocusRing`（`:473`，1px active 边 + 2px halo），TimeInput 走 `inputFocusBorder`（`:475`，只有 1px 边过渡，**不叠外框 halo**）。`el.FocusRing(false)`（`:470`）关闭外层原生即时环，但 MyGo 分段节点自己的焦点 pill/环仍在：键盘 Tab 时若再叠外框 halo 会形成双环，因此 TimeInput 保留其原生分段焦点指示，只补 antd outlined 边框的 200ms 过渡。Invalid/Warning 状态色、disabled 灰底/TextDisabled、只读/标签/值回调/键盘/面板行为均不变，无 API 改变。

### 118.3 验证

- 新增 `ant/uiux_picker_focus_motion_test.go:23::TestUIUXPickerHoverFocusRingMotion`（420×180，Light，四路径 TextInput/DateInput/DateRangeInput/TimeInput）：初始边 217/光环白/背景白；hover 96ms 中间态 → 终态边 **64,150,255**、光环白、背景白；随后指针仍悬停时聚焦（TextInput/Date 用 `tt.Focus`，TimeInput 点击 hours 段）：Animating/FrameRequested、96ms 边框为 hover→primary 中间态 → 终态边 **22,119,255**、背景白；前三者 96ms/终态光环为浅蓝→**231,241,255**；TimeInput 的 `focusHalo=false`，96ms 及终态光环均为白（不双环）。指针移出但焦点仍在时边保持 22,119,255、光环按各自方案保持；再点击空白失焦后 200ms 回边 217、光环白。新增 `:201::TestUIUXTimeInputKeyboardFocusRing`：Light 下 `tt.Key(0, Tab)` 后外框 200ms 到 22,119,255、外 2px 带保持白，同时分段仍保留原生焦点环 145,202,255（防止键盘双环回归）。
- 全 `ant` 通过。1556 golden 首次报 **32 张** 变化：`input-05/08/12/29/50 ×4`（日期与时间、自动补全、提及、日期尺寸、表单内日期）与 `select-21/23/32 ×4`（提及候选、自动补全建议、自定义候选）。用 `GOLDEN_ONLY` 重渲染到 `.audit/r118-golden-new` + Pillow RGB diff 确认：autocomplete/Mentions 12 张只变边框/2px 光环（旧 hover 蓝 64,150,255 → primary 22,119,255；dark 60,137,232 → 22,104,220；changed 558/972px）；DateInput 三组 20 张还包含 hover 背景由旧 245→255（dark 39→20），diff 覆盖整个框内但文本/布局无位移。White-list 验证后删除重生成、二次重跑通过。临时探针 `ant/r118_picker_focus_probe_test.go` 已删；日志 `.audit/r118-*`。

### 118.4 仍保留 / 边界

- 本轮只修 outlined 输入/选择器包装层的 hover/focus 边色与光环过渡（含全局 `inputFocusRing` 的 focus-over-hover 优先级）；不改 DatePicker/TimePicker 面板内部其它 transition、面板打开/选择逻辑、尺寸/padding 或其它非 `inputFrame` 控件（如 Checkbox/Radio/Select trigger 的独立状态层）。原 `s.Hover` 边色改为 `OnHover` 信号 + When 后，所有既有 hover/focus/移出测试与静态/交互 golden 均已复核。
- **TimeInput 边界**：不叠外框 halo，保留 MyGo 分段原生焦点 pill/ring（`FocusRing(false)` 只作用于 wrapper 自身，MyGo 无子节点 ring 开关）；鼠标点击可见分段 pill + 1px primary 边过渡，键盘 Tab 为分段原生环 + 外框边，非 antd 完整外环。这是为避免键盘内外双环的取舍，不宣称 TimeInput 与 antd 整套焦点环完全一致。
- **OnHover 回调边界**：MyGo `Element.OnHover` 是单回调赋值（`ui/engine.go:1860-1864`），无 `Hovered()` 状态读取或叠加 API；`GroupHover` 只作用于组内子孙，重构 inputFrame 包裹层会影响既有布局/标签/尺寸。`inputFocusBorder` 因此预留了调用元素自身的 `OnHover`，若调用方在返回的 ant 输入控件上再次 `.OnHover(...)` 会覆盖内部悬停信号（hover 边色可能不更新），与 Button/Checkbox/Select/Slider 等本库其它内部使用 OnHover 的控件模型一致；本轮未新增叠加回调 API。
- **Round111 §119 更正/补齐**：上文“保留 200ms Colors/Shadow”的 TextArea 实际是自建外框而非 `inputFrame`，当时没有 `ui.Animate`（hover/focus 仍硬切），且 `TextAreaBuffer` 还残留状态 `s.Hover(BorderColor)` 使悬停中聚焦停在 64,150,255。两者已由 Round111 按 antd raw textarea 的 `all 300ms` 补齐，并移除 TextAreaBuffer 的隐式状态边色。
- 其余旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变；整体 goal 保持 active。

## 119. Round 111：TextArea / TextAreaBuffer 对齐 antd 300ms 边框与焦点阴影过渡，并修复 buffer 悬停覆盖 focus（2026-12-26，goal round 111）

### 119.1 对照与缺口

- antd 6.7.2 `input/style/index.js:56` 的共享 Input 基础声明 `transition: all ${motionDurationMid}`（200ms）；`input/style/textarea.js:16` 的 raw `textarea` 另声明 `transition: all ${motionDurationSlow}`（300ms，未写 timing-function → **CSS 默认 ease**），覆盖 TextArea 的边框与 `:focus-within` box-shadow 等属性。outlined 目标仍来自 `input/style/variants.js:25-39`：hover `hoverBorderColor`，focus 1px `activeBorderColor`（primary）+ 2px 10% `activeShadow`。
- **旧探针**（420×220，Light，Column padding24/Width420，控件 `.Style(Width360)`；外框 x24..384、topY24、中轴 x204）：TextArea 与 TextAreaBuffer 初始边217/外2px带白 → MoveTo 后**立即**边64,150,255（`FrameRequested=false`、`Animating=false`）→ 聚焦仍无任何过渡。TextArea 聚焦立即22,119,255/光环231,241,255；TextAreaBuffer 因 `ant/native_skins.go:448` 的旧状态 `style.Hover(BorderColor)` 在 MyGo 状态合并中压过 FocusWithin，**悬停中聚焦后边永久停在 64,150,255**（光环已231,241,255）——与 Round110 修复的 `inputFocusRing` 同源，但这条自建外框漏在上一轮清单外。

### 119.2 实现

- `ant/input.go:72` 新增包内 `textAreaMotion = ui.Animation{Duration:300ms, Ease:internal.EaseCSS}`。`ant/input.go:544::TextArea` 的自建 Row 外框在 border 属性后追加 `ui.Animate(&ui.Transition{Animation:textAreaMotion, Colors:true, Shadow:true})`（`:582`）。
- `ant/native_skins.go:412::TextAreaBuffer` 的外框同样追加 300ms Colors+Shadow（`:431`），并删除 `style.Hover(style.BorderColor(...))`；其 hover/focus 边色改由已调用的 `inputFocusRing`（`:514`）互斥 When 动态层处理，因此 focus 可靠覆盖 hover。校验态静态描边、disabled 分支、行高/行数/内边距/清除图标/输入值/回调均不变，无 API 改变。
- 只对 TextArea 家族补动效与边色优先级；TextInput 系仍按共享 outlined `all 200ms`，不把两者时长混用。

### 119.3 验证

- 新增 `ant/uiux_textarea_focus_motion_test.go:19::TestUIUXTextAreaHoverFocusMotion`（TextArea / TextAreaBuffer 两子测试，420×220 Light，外框 topY24、中轴 x204）：初始边217/光环白；MoveTo 后 Animating；96ms 边框 `89,161,249`（217→64 中间态）→ settle 边 **64,150,255**、光环白。悬停中 `tt.Focus("简介")`：FrameRequested/Animating，96ms 边 `29,124,255`（hover→primary 中间态）、光环 `235,243,255`（非白非终态）→ settle 边 **22,119,255**、光环 **231,241,255**。移出但焦点仍在：边/光环保持；点空白失焦：96ms 回落中间态，终态边217/光环白。旧实现同探针下无帧且 TextAreaBuffer 聚焦后停在64（测试会失败）。
- `go test ./ant -count=1` PASS；`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden 无静态/交互基线变化）；临时探针 `ant/r119_textarea_motion_probe_test.go` 已删，日志 `.audit/r119-textarea-motion-probe-{before,after}.log` / `.audit/r119-textarea-focus-formal-test.log` / `.audit/r119-ant-all.log` / `.audit/r119-golden.log`。

### 119.4 仍保留 / 边界

- 本轮只改 TextArea 与 TextAreaBuffer 外框的边框/阴影颜色补间与 TextAreaBuffer 的 hover→focus 优先级（antd 的 raw textarea `all` 中本库能补间的 Colors/Shadow 属性）；不改 typing/caret/IME、rows/尺寸/行高、校验态目标、disabled/readonly 语义、clear 图标或回调，也不动其它控件。TextAreaBuffer 仍为本库无 antd 对应物的高性能变体，仅外观/焦点动效对齐 TextArea。
- Round110 的 TimeInput 无外框 halo、OnHover 单回调等边界不变；Notification 600ms/200ms 容器高度、Menu 几何、MyGo ghost 退场内容子树、ReduceMotion 等旧 backlog 不变；整体 goal 保持 active。

## 120. Round 112：可排序 Table 表头背景过渡改为 antd sorter 覆盖的 300ms CSS ease（2026-12-26，goal round 112）

### 120.1 对照与缺口

- antd 6.7.2 `table/style/index.js:91` 的通用 thead th 是 `transition: background-color motionDurationMid ease`（200ms）；但 `table/style/sorter.js:11-16` 的 `.ant-table-wrapper .ant-table-thead th.ant-table-column-has-sorters` 声明 `transition: all motionDurationSlow, left 0s`（**300ms CSS 默认 ease**）。前者选择器是 thead 下通用 th（0,2,3 级），后者多一个 `.ant-table-column-has-sorters` 类（0,3,1 级）且样式更具体，因此可排序表头 hover/已排序的 background 应走 300ms，而不是通用 200ms。
- Round65（§73）给可排序表头挂 `tableColorMotion`(200ms)，Round85（§93）只把排序 caret 色改成 300ms，把可排序 th 背景 200ms 误当成通用规则保留。**旧探针**（760×260，Light，Column padding24，Table 可排序列 部门/人数/备注，采样 header 左上内 4px 纯底）：初始 `fafafa`；MoveTo 后 `f8f8f8`、`Animating=true`；`Advance(96ms)` 后 `f1f1f1`；再 `Advance(104ms)`（到旧 200ms 窗口）终色 `f0f0f0` 且 **`Animating=false / FrameRequested=false`**。可排序表头实际只跑了 200ms。

### 120.2 实现

- `ant/table.go:22-27` 的 `tableSorterColorMotion` 注释补充 `sorter.js:16` 的 `th.column-has-sorters` `all 300ms` 来源；该变量已是 300ms `internal.EaseCSS`，与 caret 共用同一 sorter 时机（`:705,710` 不变）。
- `ant/table.go:634` 的 `col.Sortable` header cellStyle 由 `tableColorMotion` 换为 `tableSorterColorMotion`（仍 `Colors:true`，只补颜色）。通用表体行 hover/选中（`:876`）及普通表头的 200ms 规则不改；静态色、列宽/对齐、排序方向/aria/键盘/点击回调/API 不变。

### 120.3 验证

- 更新 `ant/uiux_table_hover_motion_test.go:126::TestUIUXTableHeaderHoverColorTransition` 注释/报错为可排序 300ms 口径（既有中间色/终态断言保持通过）。新增 `:213::TestUIUXTableSortableHeaderHoverCSSEase300`：同样 760×260/宽度 Fill/可排序三列、采样点 header 左上 +4；初始 `fafafa`，MoveTo 后 `Animating+FrameRequested`；`Advance(96ms)` 得中间色 `f2f2f2`、仍动画中；再 `Advance(104ms)`（旧 200ms 实现此时已停帧）新实现仍须 `Animating+FrameRequested`；随后 settle 到 `f0f0f0` 且停帧，指针移出也经 300ms 回程到 `fafafa`。探针实测新实现 96ms 为 `f2f2f2`、200ms 时仍 `Animating=true`（颜色因 CSS ease 已量化到 `f0f0f0`，但时钟未停）。
- `go test ./ant -run '^TestUIUXTable(SortableHeaderHoverCSSEase300|HeaderHoverColorTransition|RowHoverColorTransition)$'` PASS；`go test ./ant -count=1` PASS；`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden 无变化）；临时探针 `ant/r120_table_sort_head_probe_test.go` 已删，日志 `.audit/r120-*`。

### 120.4 仍保留 / 边界

- 本轮只改可排序表头背景的过渡时长（hover 与已排序状态共用 300ms CSS ease，只补 Colors）；不改 sorter 位置/形状/300ms caret、通用表体行与普通表头 200ms、排序/点击/aria、尺寸/列宽或 API。`sorter.js:16 transition: all` 的其它属性/其它 Table transition 旧边界不变。
- `tableColorMotion` 仍用于 tbody 行 hover/选中（本轮不混用）；旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变；整体 goal 保持 active。

## 121. Round 113：可排序 Table 表头补齐 focus-visible 文字主色与 300ms 过渡（2026-12-26，goal round 113）

### 121.1 对照与缺口

- antd 6.7.2 `table/style/sorter.js:23-25`：`th.column-has-sorters` 的 `&:focus-visible { color: colorPrimary }`；同一 `th` 在 `:16` 的 `transition: all motionDurationSlow`（300ms CSS 默认 ease）也覆盖 title 的继承颜色，因此只有键盘焦点可见时标题转为 primary 且平滑补间，鼠标点击后的焦点不触发 `:focus-visible`。
- 本库 `ant/table.go` 的可排序表头是 ButtonBase，但标题文字使用 `titleStyle` 的显式 `TextColor(style.Palette.Text)`，父级颜色无法传入；alias 后也没有读取 `cell.FocusVisible()` 的规则。**旧探针**（760×260 Light，可排序列 部门/人数/备注；`tt.Find("部门")` 标题/表头 rect `{X:25,Y:25,W:236.66667,H:52.4}`，用 `uploadMinRGBSum` 取最深文字像素）：初始 RGB 和 90；Tab 后 `tt.Focused("部门")=true` 但 RGB 和仍 90、`FrameRequested=false / Animating=false`，完全没有 focus-visible 变色。

### 121.2 实现

- `ant/table.go:667-681` 的 `titleStyle` 仅对 `col.Sortable` 分支把标题 `TextColor` 改为动态函数：`cell.FocusVisible()` 为真返回 `style.Palette.Accent`（colorPrimary），否则 `style.Palette.Text`；同一标题追加 `ui.Animate(&ui.Transition{Animation:tableSorterColorMotion, Colors:true})`（300ms CSS ease，`:681`）。非排序列标题仍用原静态 TextColor。
- 不改表头背景/caret 的 `tableSorterColorMotion` 路径、列宽/对齐/排序方向/aria-sort/点击与键盘激活、原生焦点环/焦点语义/API；鼠标点击时 `FocusVisible` 为假，标题会平滑回到 Text，不把普通点击误作键盘可见焦点。

### 121.3 验证

- 新增 `ant/uiux_table_hover_motion_test.go:292::TestUIUXTableSorterHeaderFocusVisibleColorTransition`：同样 760×260 Table；`tt.Find("部门")` 扫描正文标题，初始最深 RGB 和 90；`tt.Key(0,Tab)` 后 `tt.Focused("部门")=true`、Animating/FrameRequested、首帧和 102（正文→primary 之间）→`Advance(96ms)` 和 311 →在约 200ms 和 392 且仍 Animating（不是普通 200ms 色变）→再 104ms 停帧、终态和 395（primary 约 396，±16 断言）。鼠标点击同一表头后 `Focused=true` 但 `Animating=true`、和 318 开始回落，settle 到 80–105（正文约 90）。旧实现在 Tab 后无帧且始终 90（该测试会失败）。
- `go test ./ant -run '^TestUIUXTable(SorterHeaderFocusVisibleColorTransition|SortableHeaderHoverCSSEase300|HeaderHoverColorTransition|RowHoverColorTransition)$' -count=1 -v` PASS；`go test ./ant -count=1` PASS；`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden 无变化）；临时探针 `ant/r121_table_sorter_focus_probe_test.go` 已删，日志 `.audit/r121-*`。

### 121.4 仍保留 / 边界

- 只补可排序表头标题的 `:focus-visible` 文字色目标与 300ms Colors 过渡；不改背景 hover/已排序 300ms、caret 300ms、表头几何/字体、排序/点击/键盘行为、原生焦点环或其它 Table transition。鼠标点击不激活该颜色（`FocusVisible=false`），但排序照常进行。
- Round112 的 `/sorter/ 300ms` 与通用表体行/普通表头 200ms 边界不变；Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等旧 backlog 不变；整体 goal 保持 active。

## 122. Round 114：Table 展开图标补齐 operationUnit `all 300ms` 的悬停底色过渡（2026-12-26，goal round 114）

### 122.1 对照与缺口

- antd 6.7.2 `table/style/expand.js:48` 的 `.ant-table-row-expand-icon` 先展开 `operationUnit(token)`（`style/index.js:145-165`）：该 unit 声明 `transition: all motionDurationSlow`（300ms，未写 timing-function → CSS 默认 ease），expand.js 还给它 `&:focus, &:hover, &:active { border-color: currentcolor }`；图标两枚伪元素的 `transform 300ms ease-out` 是另一条规则（Round75 §83 已对齐旋转，本库 TypeScript 近似为 Right 图标）。
- 本库 `ant/table.go` 展开按钮的既有表现是 32×32 ButtonBase 上 `Hover(Background(FillSecondary))`（目标色是本地既有可发现性适配），但该按钮没有 `ui.Animate`：行 hover 的 200ms 底色已停稳后，指针移入按钮会立即 `fafafa→f0f0f0`。**旧探针**（600×320 Light，Column padding16/Width Fill，TableExpandable 父级+子A/子B，展开按钮 bounds `{17,77.71631,32,32}`，采样按钮左上内 4px 即 `(21,81)`）：初始白，行 hover settle `fafafa` 且 frame/anim=false；MoveTo 按钮后立即 `f0f0f0`、`FrameRequested=false / Animating=false`（无过渡）。

### 122.2 实现

- `ant/table.go:41` 新增包内 `tableExpandIconColorMotion = ui.Animation{Duration:300ms, Ease:internal.EaseCSS}`；注释引 `expand.js:48` 经 `operationUnit` 的 `all motionDurationSlow`，与箭头 `tableExpandArrowMotion`（300ms EaseOutCSS）分开。
- `ant/table.go:497` 展开按钮 ButtonBase 的 Style 追加 `ui.Animate(&ui.Transition{Animation:tableExpandIconColorMotion, Colors:true})`。只给既有 `Hover(Background(FillSecondary))` 背景补间；不改变按钮 32×32 命中区/箭头造型/焦点/点击/展开语义或 API，也不把 antd 的 `border-color: currentcolor` 目标另加进来。

### 122.3 验证

- 新增 `ant/uiux_table_expand_arrow_motion_test.go:158::TestUIUXTableExpandIconHoverColorTransition`：同 600×320/16 padding 布局；先移到同一行空白列并 `Advance(400ms)`，确认行 hover 底 `fafafa` 且停帧（隔离行 200ms Colors）；再移入展开按钮：Animating/FrameRequested，首帧 `f9f9f9`→`Advance(96ms)` `f3f3f3`→`Advance(104ms)` 到约 200ms 仍 Animating（不是行 200ms）→`Advance(104ms)` 停帧终态 `f0f0f0`。指针移出按钮但仍留行内：300ms 回程经中间色到 `fafafa`。
- `go test ./ant -run '^TestUIUXTableExpand(ArrowRotation|IconHoverColorTransition)$' -count=1 -v` PASS（箭头旋转回归仍通过）；`go test ./ant -count=1` PASS；`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden 无变化）；临时探针 `ant/r122_table_expand_hover_probe_test.go` 已删，日志 `.audit/r122-*`。

### 122.4 仍保留 / 边界

- 本轮只补展开按钮既有 hover 底色的 300ms Colors 过渡；不改箭头 300ms EaseOutCSS Rotate、按钮几何/命中区/先展开图标近似、焦点/点击/展开状态或 API。antd `operationUnit` 的其它属性/focus/active 边框目标不迁移；Table filter/fixed/自定义列等其它 transition 旧边界不变。
- Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等旧 backlog 不变；整体 goal 保持 active。

> **后续（Round158 §166）：** 此轮的 hover 改 `FillSecondary` 底色是本地偏离，不是 antd 行为；Round158 已改为 `operationUnit` 的 `colorLinkHover`/`colorLinkActive` currentcolor（描边+两线300ms ease）与固定 `Surface` 底色，并关闭 Right chevron 近似。

## 123. Round 115：Table 内嵌 pager 的页码/箭头按钮补齐 hover 200ms Colors 过渡（2026-12-26，goal round 115）

### 123.1 对照与缺口

- antd 6.7.2 `pagination/style/index.js:431-434` 的非当前页 `.ant-pagination-item:not(.ant-pagination-item-active):hover` 声明 `transition: all motionDurationMid`（200ms，缺省 CSS 默认 ease）并 `background: colorBgTextHover`；`:122-135` 的 prev/next `.ant-pagination-item-link` 有 hover/active 底色目标。Table 的 `usePagination`/antd Table 分页直接复用整个 Pagination，所以 Table 内分页没有另一套时长。
- 本库独立 `Pagination` 早已有 200ms EaseCSS Colors（`ant/pagination.go`），但 `ant/table.go::tablePager` 自建的页码按钮与左右箭头 ButtonBase 都没有 `ui.Animate`：通用翻页按钮 hover/按下与已选中的当前页 hover 描边/文字都会硬切。**旧探针**（640×520 Light，5 行×2列，`TablePageSize(2)`，当前默认第1页）：Access 按钮「2」bounds `{528,167.43262,32,32}`、「下一页」`{608,167.43262,32,32}`，采样各自左上内4px；页码2 初始 `ffffff`、无帧/动画 → MoveTo 后立即 `f0f0f0` 且 `FrameRequested=false / Animating=false`；下一页同理。

### 123.2 实现

- `ant/table.go:48` 新增包内 `tablePagerColorMotion = ui.Animation{Duration:200ms, Ease:internal.EaseCSS}`（引 pagination/style 的 200ms motion 依据）。
- `ant/table.go:1122` 的 `tablePager.item` 页码 ButtonBase 与 `:1142` 的 `itemIcon` 左右箭头 ButtonBase 的 Style 各追加 `ui.Animate(&ui.Transition{Animation:tablePagerColorMotion, Colors:true})`。沿用既有 hover/current 目标色（未选中 hover `FillSecondary`、按下 `Fill`、当前页 hover `HoverColor(Accent)`）与点击/页数/省略号逻辑。与独立 Pagination 的 200ms 对齐；为保持组件内一致，当前页的 hover 边/字也统一走 200ms（antd 该过渡只在非当前 hover 选择器上显式声明，属本库既有 Pagination 适配口径）。

### 123.3 验证

- 新增 `ant/uiux_table_pager_motion_test.go:19::TestUIUXTablePagerHoverColorCSSEase`（640×520，同表 5 行×2列，TablePageSize2）：页码2 初始白→MoveTo 后 Animating/FrameRequested、首帧 `fefefe`→Advance(96ms) `f1f1f1` 仍动画中→Advance(104ms) 停帧并到 `f0f0f0`；再移到「下一页」箭头：首帧 `fefefe`→96ms `f1f1f1`→200ms 停帧 `f0f0f0`（两条路径都验）。指针移出 pager 后 200ms 回程经中间色至白并停帧。旧实现 MoveTo 首帧即 `f0f0f0` 且 frame/anim=false（时间/中间色断言会失败）。
- `go test ./ant -run '^TestUIUXTablePagerHoverColorCSSEase$' -count=1 -v` PASS；`go test ./ant -count=1` PASS；`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden 无变化）；临时探针 `ant/r123_table_pager_probe_test.go` 已删，日志 `.audit/r123-*`。

### 123.4 仍保留 / 边界

- 本轮只给 Table 内嵌 pager 的页码/箭头既有 hover/pressed/current-hover 颜色变化补 200ms Colors；不改独立 Pagination、省略号（已有200ms opacity 交叉）、按钮几何/32×32、点击跳页/页数/disabled/aria/动态重建或 API。当前页切换仍由 `ui.Dynamic` 重建页码项，切换本身不因新 Transition 变成跨项补间；本过渡针对稳定节点的 hover/按下颜色。
- Table filter/fixed/其它 transition、Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等旧 backlog 不变；整体 goal 保持 active。

## 124. Round 116：Transfer 中间移动按钮补齐 antd Button 的 200ms 颜色过渡（2026-12-26，goal round 116）

### 124.1 对照与缺口

- antd 6.7.2 `transfer/style/index.js:267-277` 的 `.ant-transfer-actions` 直接放 antd `Button`（small primary，24×24）；`button/style/index.js:34` 对 `color/background-color/border-color/box-shadow/opacity` 声明 `motionDurationMid motionEaseInOut`（200ms，EaseAntdInOut）。本库 `ant/transfer.go` 没有用通用 Button，而是按 antd 目标自绘 24×24 ButtonBase（`:383-399`），active 时 Accent 底 hover `HoverColor(Accent)`、pressed `ActiveColor(Accent)`，但完全没有 `ui.Animate`。
- **旧探针**（560×340 Light，3 个候选，先 Click 候选A 使「移到右侧」从禁用灰变 active，再把指针移到外并 Advance600 等选中行 300ms 过渡停稳；若不等会误把行 hover 回程当成按钮动画）：按钮 `{188,74,24,24}`、采样左内4px `(192,86)`；初始 `1677ff`；MoveTo 后**立即 `4096ff` 且 `FrameRequested=false / Animating=false`**——active hover 硬切。

### 124.2 实现

- `ant/transfer.go:392-397` 的 `arrow` 共用 ButtonBase Style 加 `ui.Animate(&ui.Transition{Animation:internal.MotionMid(), Colors:true})`。`internal.MotionMid()` = 200ms `EaseAntdInOut`，对齐 antd Button 的 motionDurationMid + motionEaseInOut。一个 `arrow` 构造同时用于左右两个方向（移到右侧/移回左侧），均获得过渡。
- 只补既有 active/inactive hover/pressed/disabled 配色的 Colors 插值；button 尺寸/圆角/箭头 Icon/禁用灰底/“有勾选项才 active”的判定/点击移动/Selection/回调/API 不变。本地移动按钮无 box-shadow/opacity 状态，故不用 Shadow/Opacity。`s.Hover` 和 `s.Pressed` 的 active 分支在同一 Button 上，随 Transition 一并补间。

### 124.3 验证

- 新增 `ant/uiux_transfer_action_motion_test.go:21::TestUIUXTransferActionHoverColorTransition`：560×340，Click 候选 A 勾选→MoveTo(4,330)+Advance600 settle→`AccessByRole(RoleButton, TransferMoveRight)` bounds 24×24、采样左内4px `(b.X+4, b.Y+b.H/2)`；active 初始 `1677ff`→MoveTo 按钮中心 Animating/FrameRequested、首帧未到 `4096ff`→Advance(96ms) `3890ff`（中间色）仍 Animating→Advance(104ms) 停帧 `4096ff`。移出至空白后 200ms 回程经中间色精确回 `1677ff`。旧实现 MoveTo 首帧即 `4096ff` 且无帧/动画（会失败）。
- `go test ./ant -run '^TestUIUXTransfer(ActionHoverColorTransition|ListItemColorTransitions)$' -count=1 -v` PASS（行 300ms 既有测试保持）；`go test ./ant -count=1` PASS；`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden 无变化）；临时探针 `ant/r124_transfer_action_probe_test.go` 已删，日志 `.audit/r124-*`。

### 124.4 仍保留 / 边界

- 本轮只给 Transfer 中间左右移动 ButtonBase 的 Colors 补 `internal.MotionMid()` 200ms EaseAntdInOut（hover 路径有像素回归；pressed 共用同一 Transition、未另写按下帧测试）；不改 antd Button 的 box-shadow/opacity 等其它属性、按钮几何/图标/禁用/移动/选择/回调/API。
- 不改 Transfer header-dropdown 箭头、search、checkbox、列表行 300ms、popup 内过渡等其它既有路径；Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等旧 backlog 不变；整体 goal 保持 active。

## 125. Round 117：竖向 Tabs 页签本体补齐共享 `tab-btn` 的 300ms CSS ease Colors 过渡（2026-12-26，goal round 117）

### 125.1 对照与缺口

- antd 6.7.2 `tabs/style/index.js:526-591` 的 `.ant-tabs-tab` 本体声明 `color: itemColor` 与 `&:hover { color: itemHoverColor }`；对应内容层 `.ant-tabs-tab-btn` 在 `:544-546` 统一 `transition: all ${motionDurationSlow}`（300ms，未写 timing-function → CSS 默认 ease）。左侧/右侧仅覆盖 `padding` 等布局（`:315-326`），不覆盖该 transition，因此竖向页签 hover/激活时文字色同样走 300ms。本地 `tabsLineTab` 已使用 `tabsLineColorMotion`(300ms EaseCSS) Colors，但独立实现 `tabsVertical` 只在页签内右侧指示条挂 Animate，页签本体（`:477-500` 旧的 hover FillTertiary/HoverColor、Pressed ActiveColor、Active Accent）没有 Transition。
- **旧探针**（420×180 Light，Column padding24，TabsVertical，两项 概览/明细，当前第一项；未选中的「明细」RoleTab bounds `{24,74.47754,371,34.47754}`，右侧内8px `(387,91)` 是纯悬停底采样、拒绝文字/指示条；`uploadMinRGBSum(bounds)` 取最深文字像素）：初始底 `ffffff`、文字 RGB 和 93、frame/anim=false；MoveTo 后立即底 `f5f5f5`、文字和 468、仍 `FrameRequested=false / Animating=false`。文字与底色均硬切。

### 125.2 实现

- `ant/tabs.go:20` 的 `tabsLineColorMotion` 注释补记：tabs/style/index.js:544-546 的基础 `tab-btn` 也作用于 vertical，垂直只覆写布局；本地 `tabsLineTab` 与 `tabsVertical` 共用该 300ms EaseCSS Colors（`tabsLineColorMotion` 定义在 `:18`）。
- `ant/tabs.go:480-486` 的 `tabsVertical` 页签 `attrs` 追加 `ui.Animate(&ui.Transition{Animation:tabsLineColorMotion, Colors:true})`，在既有 TextColor/hover/pressed/active When 规则之上只加颜色补间。横向/卡片/换行、页签几何/选中切换/方向键/RoleTab/aria/指示条 300ms 路径均不变；无新 API。

### 125.3 验证

- 新增 `ant/uiux_tabs_vertical_motion_test.go:20::TestUIUXTabsVerticalHoverColorCSSEase`：同一 420×180 竖向两项布局；初始底白、文字和最暗约93；MoveTo 后 Animating/FrameRequested，首帧底尚未到 `f5f5f5`（文字约107）；Advance(96ms) 底 `f8f8f8`、文字和约364 且仍整理；Advance(104ms) 到约200ms 仍 Animating（不是200ms），Advance(104ms) 停帧底 `f5f5f5`、文字和约468（±范围断言）。移出 (4,170) 后 300ms 回程经中间色至白底/正文色停帧。旧实现 MoveTo 首帧即 f5f5f5/text468 且无帧（失败）。
- `go test ./ant -run '^TestUIUXTabsVerticalHoverColorCSSEase$' -count=1 -v` PASS；`go test ./ant -count=1` PASS（既有 `TestUIUXMotionTabsVerticalIndicator` 等 Tabs 测试保持）；`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden 无变化）；临时探针 `ant/r125_tabs_vertical_hover_probe_test.go` 已删，日志 `.audit/r125-*`。

### 125.4 仍保留 / 边界

- 本轮只给 `tabsVertical` 页签本体的既有 hover/selected/pressed Colors 补 300ms EaseCSS；不改横向/卡片/换行 Tabs、右侧 2px 指示条逐项交叉淡出几何、antd 单一 ink-bar 的 height/top 过渡、标签几何/字体/点击切换/键盘/aria/API。悬停浅底为本地既有额外交互，沿用既有目标色，仅加颜色过渡。
- 旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变；整体 goal 保持 active。

## 126. Round 118：ant.Link 补齐 Typography.Link / operationUnit 的 300ms 颜色过渡（2026-12-26，goal round 118）

### 126.1 对照与缺口

- antd 6.7.2 `typography/style/mixins.js:40-66` 的 `getLinkStyles` 对 `&.ant-typography-link` 展开 `operationUnit(token)`；operationUnit（`typography/style/index.js:145-165`）声明 `transition: all ${motionDurationSlow}`（300ms，未写 timing-function → CSS 默认 ease）以及 `color: colorLink`、`:hover colorLinkHover`、`:active colorLinkActive`。因此 `Typography.Link` 的 hover/active 文字色由同一 300ms 过渡补间。本库 `typography.go` 的复制操作按钮已在 Round70（§78）复用 `typographyActionMotion` 300ms EaseCSS，但 `native.go::Link`（对应 Typography.Link，不是原生 ui.Link）有 Hover/Pressed 色目标却没有 `ui.Animate`。
- **旧探针**（420×120 Light，Column padding24，`ant.Link("示例链接","https://example.com")`；Access RoleLink bounds `{24,24,372,22.001}`，`uploadMinRGBSum(bounds)` 取最深文字像素）：初始 RGB 和 396（colorLink `#1677ff`）、无帧；MoveTo 后**立即 537 且 `FrameRequested=false / Animating=false`**（HoverColor 硬切）。

### 126.2 实现

- `ant/native.go:34-40` 的 `Link` 基础 `attrs` 追加 `ui.Animate(&ui.Transition{Animation:typographyActionMotion, Colors:true})`；`typographyActionMotion`（`ant/typography.go:297`）= 300ms `internal.EaseCSS`。同一过渡覆盖默认→hover、hover→pressed/active 与移出回程；Disabled 分支只有静态 TextDisabled、没有 hover/pressed，不会被错误着色。
- 不改 `ant.Link` 的主色/`HoverLightColor`/`ActiveColor` 目标、无下划线与 lineHeight、RoleLink/Focusable/键盘、OpenURL/OnClick/Disabled 语义/API；不改原生 `ui.Link`、Breadcrumb/Anchor 的各自颜色路径或 Typography 复制按钮的已有动画。

### 126.3 验证

- 新增 `ant/uiux_link_color_motion_test.go:21::TestUIUXLinkHoverColorTransitionCSSEase`（420×120 Light，Column padding24）：初始最深文字 RGB 和 396（385–410）；MoveTo 后 Animating/FrameRequested、首帧 401（介于 colorLink 与 Hover 之间）→Advance(96ms) 498→Advance(104ms) 到约200ms 仍 Animating（排除 200ms）→Advance(104ms) 停帧终态 537（525–550）。移出 (2,110) 后 300ms 回程经中间色精确回初始 396（385–410）并停帧。旧实现 MoveTo 首帧即 537 且无帧/动画（测试失败）。
- `go test ./ant -run '^TestUIUXLinkHoverColorTransitionCSSEase$' -count=1 -v` PASS；`go test ./ant -count=1` PASS；`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden 无变化）；临时探针 `ant/r126_link_hover_probe_test.go` 已删，日志 `.audit/r126-*`。

### 126.4 仍保留 / 边界

- 本轮只给 ant.Link 既有 hover/pressed 文字色补 operationUnit 300ms CSS ease Colors（hover 与移出有像素回归；pressed 与 hover 共用同一 Transition、未另写按下采样）；不改 antd Typography.Link 的其它 operationUnit 属性（未实现操作按钮）、下划线/焦点环/链接语义/API。Typography 复制按钮的动画/目标仍按 §78；原生 ui.Link 不在本库 ant.Link 的调色范围。
- 旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变；整体 goal 保持 active。

## 127. Round 119：TimeInput 时钟后缀按钮补齐 200ms CSS ease 的悬停底色过渡（2026-12-26，goal round 119）

### 127.1 对照与缺口

- antd 6.7.2 `date-picker/style/index.js:156-171` 的 `.ant-picker-suffix` 声明 `transition: opacity 200ms, color 200ms`（`motionDurationMid`，未写 timing-function → CSS 默认 ease），是 TimePicker/DatePicker 后缀的 200ms 颜色/透明度时序；antd 的 suffix 本身 `pointerEvents:none`（整个 picker 点击打开）。本库 TimeInput 在原生分段输入上另设**显式可点**时钟 ButtonBase（28×28、hover 背景 FillSecondary、用于打开自建 HH/MM 面板），是既有交互适配；但该按钮没有 `ui.Animate`，hover 背景从白硬切 `f0f0f0`。
- **旧探针**（420×180 Light，Column padding24/Width420，`TimeInput(now, AriaLabel("开始时间"))`；Access RoleButton「开始时间」bounds `{216,26,28,28}`，采样顶内2px 中点 `(230,28)` 避开居中16px 时钟图标）：初始 `ffffff`、frame/anim=false；MoveTo 后立即 `f0f0f0` 且仍 `FrameRequested=false / Animating=false`（无任何外层/按钮过渡残留）。

### 127.2 实现

- 复用 `ant/picker.go:18::pickerCellColorMotion`（200ms EaseCSS；原用于时间面板 HH/MM cell）；`:13-18` 注释补记同一 motion 也用于时钟后缀的 picker suffix 200ms 依据。
- `ant/picker.go:84-85` 时钟 ButtonBase Style 在既有 `s.Hover(s.Background(internal.FillSecondary(t)))` 后追加 `ui.Animate(&ui.Transition{Animation:pickerCellColorMotion, Colors:true})`。只给已有 hover 背景补间；不改变按钮 28×28 命中区/Attach 右侧位置/时钟 Icon 色/点击展开/打开态/面板/键盘/aria/Disabled/ReadOnly/API。

### 127.3 验证

- 新增 `ant/uiux_timeinput_clock_motion_test.go:20::TestUIUXTimeInputClockHoverColorTransition`：同 420×180/Column padding24 布局；RoleButton bounds 28×28、采样 `(b.X+b.W/2,b.Y+2)`；初始白→MoveTo 按钮中心 Animating/FrameRequested、首帧 `fefefe`→Advance(96ms) `f1f1f1` 仍动画中→Advance(104ms) 停帧 `f0f0f0`；移出 (2,170) 后 200ms 回程经中间色回白并停帧。旧实现 MoveTo 首帧即 `f0f0f0` 且无帧/动画（失败）。
- `go test ./ant -run '^TestUIUXTimeInputClockHoverColorTransition$' -count=1 -v` PASS；`go test ./ant -count=1` PASS（既有时间面板 cell 200ms 等测试保持）；`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden 无变化）；临时探针 `ant/r127_timeinput_clock_hover_probe_test.go` 已删，日志 `.audit/r127-*`。

### 127.4 仍保留 / 边界

- 本轮只给 TimeInput 时钟按钮既有 hover 背景补 200ms EaseCSS Colors；不改 antd suffix 的 `pointerEvents:none` / clear 互斥显隐（本地 TimeInput 无 clear，显式时钟按钮是既有适配）、Icon 静态色/面板 slide/时间 cell 200ms/外框 outlined 焦点环（Round110）/Disabled/ReadOnly 不出时钟按钮等；不改按钮几何/点击/aria/API。
- mobile 审定：antd-mobile 5.43.0 CSS 中仅 button/collapse/dropdown/floating-bubble/progress-bar/progress-circle/rate/segmented/switch 含 transition，本地对应已各有 Animate（Rate 300ms、Segmented颜色、Progress 300/350ms、Collapse 箭头、Switch、Button 150ms opacity）；Dropdown 的标题箭头在本地简化 `Dropdown(open, anchor, options)` 无独立箭头节点，不另造 API。其余旧 backlog 不变；整体 goal 保持 active。

## 128. Round 120：EditableText 展示态悬停底色补齐 Typography operationUnit 的 300ms Colors 过渡（2026-12-27，goal round 120）

### 128.1 对照与缺口

- antd 6.7.2 `typography/style/index.js:51-63` 把 `.ant-typography-edit` 归入 `operationUnit(token)`；`es/style/index.js:145-169` 的 operationUnit 声明 `transition: all motionDurationSlow`（300ms，未写 timing-function → CSS 默认 ease）。本库 `ant/native.go::EditableText` 的展示态把文字 + 常驻铅笔做成整行 ButtonBase（单击 / Enter / Space 进入编辑的既有适配，铅笔不再单独占命中区），启用态 hover 背景为 `FillTertiary`，但原先没有 `ui.Animate`，背景从白立即硬切 `f5f5f5`。
- **旧探针**（420×180 Light，Column padding24，`EditableText(value)`）：RoleButton bounds `{24,24,372,22.478}`，采样顶部内 2px 的横向中点 `(210,26)` 避开左对齐的文字与铅笔；初始 `ffffff`、frame/anim=false；MoveTo 到按钮中心后立即 `f5f5f5` 且 `FrameRequested=false / Animating=false`，96/200/304ms 均无变化（无残留动画）。

### 128.2 实现

- `ant/native.go:305-313` 启用态展示 ButtonBase 的既有 `s.Hover(s.Background(internal.FillTertiary(t)))` 同组追加 `ui.Animate(&ui.Transition{Animation:typographyActionMotion, Colors:true})`；复用 `ant/typography.go:297` 的 300ms `internal.EaseCSS`（`ant.Link` 的 operationUnit 颜色过渡同用）。只给既有悬停背景补间，不改变文字/铅笔图标/内边距/按钮几何；Disabled 分支没有 hover 也没有该过渡。

### 128.3 验证

- 新增 `ant/uiux_editable_motion_test.go:22::TestUIUXEditableTextHoverColorTransition`：同 420×180 / Column padding24 布局；初始纯白→MoveTo 启动帧→96ms 中间底色且仍 Animating→约 200ms 仍 Animating（排除 200ms `motionDurationMid`）→约 300ms 停帧为 `FillTertiary` `f5f5f5`；移出 96ms 中间色→300ms 停帧回白。旧实现 MoveTo 首帧即 `f5f5f5` 且无帧（失败）。
- `go test ./ant -run '^TestUIUXEditableTextHoverColorTransition$' -count=1 -v` PASS；`go test ./ant -count=1` PASS；`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden 无变化）；临时探针 `ant/r128_editable_hover_probe_test.go` 已删，日志 `.audit/r128-*`。

### 128.4 仍保留 / 边界

- 本轮只给启用态 EditableText 展示按钮既有 hover 背景补 300ms EaseCSS Colors；不改编辑态输入框/焦点环/保存取消、单击/键盘进入编辑、Disabled、文字与铅笔静态色/按钮几何/可访问名/API。operationUnit 的其它属性（无中划线下划线、颜色目标等）不另造；整行可点比 antd 独立铅笔按钮更易发现，是保留的既有适配。
- 旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变；整体 goal 保持 active。

## 129. Round 121：ant-mobile Button 按压叠层补齐 150ms CSS ease Colors 过渡（2026-12-27，goal round 121）

### 129.1 对照与缺口

- antd-mobile 5.43.0 `es/components/button/button.css:23` 给 `.adm-button` 声明 `transition: opacity ease 0.15s`（CSS ease）；`:40-45` 的空 `::before` 常驻 `opacity:0`，`:active` 时叠层 `opacity:.08`。本库 `ant-mobile/button.go:148-169` 用 `Pressed(Background(pressedBg))` 模拟同一按压层（主色实底 `darken(bg,.08)`，透明底叠黑 8%），实际变化的是 Background。原 `ui.Animate` 在 `:171` 只有 `Opacity:true`，未带 `Colors:true`，因此按压背景没有走该 150ms 过渡。
- **旧探针**（390×160 Light，Column padding16，`Button("确定", ButtonColor(ColorPrimary))`；RoleButton bounds `{16,16,60,39.8}`，采样行中点左侧内边距 `(22,35)`）：初始 `1677ff`、frame/anim=false；`Press` 后**立即 `146deb`、`FrameRequested=false / Animating=false`**；`CancelPress` 立即回 `1677ff` 且无帧（无任何残留动画）。

### 129.2 实现

- `ant-mobile/button.go:171-174` 的 150ms `easeCSS` Transition 在同一对象上补 `Colors:true`（保留原 `Opacity:true`）；注释说明 antd-mobile 按压层是 `::before` opacity `.08` 过渡、本地等价的按压层是 Pressed Background，因此需要颜色补间。按压目标色（实底 darken 8% / 透明底黑 8%）、字号/内边距/圆角/描边、点击守卫/回调、loading/disabled 与 API 均不变。

### 129.3 验证

- 新增 `ant-mobile/uiux_button_press_motion_test.go:18::TestUIUXButtonPressColorTransitionCSSEase`：同 390×160 / Column padding16 主色「确定」；初始 `1677ff` 无帧→`Press` 启动 Animating/FrameRequested 且首帧不是终态→逐帧到停稳，终态 `146deb`，中间存在非端点色；`CancelPress` 启动回程且首帧为中间值→停稳回 `1677ff`，全回程有中间色。旧实现 Press 后已是 `146deb` 且无帧（失败）。
- `go test ./ant-mobile -run '^TestUIUXButtonPressColorTransitionCSSEase$' -count=1 -v` PASS；`go test ./ant-mobile -count=1` PASS；`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden 无变化）；临时探针 `ant-mobile/r128_button_press_probe_test.go` 已删，日志 `.audit/r128-mobile-button-*`。

### 129.4 仍保留 / 边界

- 本轮只补移动端 Button 既有按压叠层的 150ms CSS ease Colors（像素回归采样主色实底；透明/描边变体共用同一 Transition/按压分支，未另写像素断言）；不改 Pressed 目标色、蓝色主色、按钮几何/文字/回调/disabled/loading，也不改桌面 Button 或其它 ant-mobile 控件/API。
- 旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变；整体 goal 保持 active。

## 130. Round 122：复核 ant-mobile 状态过渡并固化真实激活回归测试（2026-12-27，goal round 122）

### 130.1 对照与缺口

- Round121 的 Button 案例说明“有 `ui.Animate`”不等于实际变化属性被覆盖。逐项重读 antd-mobile 5.43.0 CSS 与实际变化属性：Collapse `collapse.css:6` 箭头 `transition: all ease 0.3s` 对应本地 `ant-mobile/collapse.go:60,119-125` 的 300ms CSS ease Pose 旋转；Switch `switch.css:45,60,72` 的 200ms 对应 `switch.go:79,83-89,118,133,141,182`（轨道 Colors、内层/把手 Pose、文字偏移）；Segmented `segmented.css:13,33,79` 的 300ms cubic-bezier 对应 `segmented.go:75-77,142`（item Colors、thumb x/width）；ProgressBar `progress-bar.css:16` width .3s / ProgressCircle `progress-circle.css:32` dashoffset .35s 对应 `progress.go:112,215` 的两个 NewAnimated；Rate `rate.css:23` all .3s 对应 `numeric.go:142` 的 star Colors。FloatingBubble `floating-bubble.css:41` 的 150ms opacity 已由 `float.go:298,318,355,388` 的 NewAnimated 驱动；Dropdown 的独立标题箭头在本地简化形态没有对应节点（§127.4）。
- 旧状：这些组件已有功能测试，但未逐项固定“切换后确实请求帧→中间画面变化→停稳终态变化”。临时探针（各状态信号一次 Set，不检查曲线，仅检查 Animating/FrameRequested 与画面）显示五项在 Set 后均 `anim=true/frame=true`，最终 `anim=false/frame=false`；未发现第二个假覆盖。**本轮无生产源码缺陷需要修**，只把探针转为正式回归测试。

### 130.2 实现（测试）

- 新增 `ant-mobile/uiux_motion_activation_test.go:16::runMobileMotionActivation`：两次 Frame 稳定后复制初态像素；trigger 后 `Frame()` 必须 `Animating && FrameRequested`；`Advance(100ms)+Frame()` 后整图像必须已与初态不同且仍过渡中；循环最多 10×`Advance(100ms)+Frame()` 直至停帧，最终 `Animating/FrameRequested` 为 false 且终态像素与初态不同。
- `ant-mobile/uiux_motion_activation_test.go:52::TestUIUXMobileStateMotionActivation` 五个子测：`:53 Collapse`（active -1→0，含内容展开/箭头旋转）、`:66 Switch`（false→true）、`:74 Segmented`（0→1，多标签）、`:84 Progress`（ProgressBar 10→80 与 ProgressCircle 10→80 同时）、`:99 Rate`（0→3 星色）。仅断言真实激活/中间图/停稳/终态差，不固定这五项的精确 Bezier 曲线或逐毫秒时长；它们沿用 Round119 审计对应并在本轮核过来源的同值 motion。

### 130.3 验证

- `go test ./ant-mobile -run '^TestUIUXMobileStateMotionActivation$' -count=1 -v` PASS（5/5 子测）；`go test ./ant-mobile -count=1` PASS；`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden 无变化；本轮无生产源码改动）。临时探针 `ant-mobile/r129_motion_coverage_probe_test.go` 已删，日志 `.audit/r129-mobile-motion-*` 与 `.audit/r129-golden.log`。

### 130.4 仍保留 / 边界

- 本轮仅补测试保护：不声称重新逐像素验证 Collapse/Switch/Segmented/Progress/Rate 的完整 easing/duration（只验证过渡实际启动、100ms 仍中间、最终停稳）；Button 的 150ms 按压已有 Round121 §129 像素测试。FloatingBubble 拖动 opacity、Toast/Popup/Tabs 等其它 MyGo 动画、Dropdown 简化形态、桌面控件不在本轮新增测试范围。

> **后续（Round167 §175）：** FloatingBubble 拖动 opacity 不由本轮覆盖的边界已关闭：Round167 新增正式回归验证3px阈值内不变、越过阈值后多帧过渡到80%叠白终态、松手回1；Toast/Popup/Tabs等其它动画与Dropdown简化形态仍留原范围。
> **后续（Round170 §178）：** Popup/CenterPopup 的 react-spring 入场/退场两拍生命周期已补齐正式动效回归（Bottom滑动、Center缩放/opacity且无回弹、退场ghost与焦点归还）；Tabs、Dropdown等其它动画仍留原范围。
> **后续（Round171 §179）：** Tabs 的墨条x/width及Tabs/CapsuleTabs自动滚动spring也已套用同一clamp语义并固化无过冲回归；Tabs遮罩及其它未列动效仍留原范围。
> **后续（Round172 §180）：** JumboTabs经同一 `use-tab-list-scroll` 的自动滚动也已套clamp并纳入无过冲正式回归；其Mask与其它未列动效仍留原范围。
> **后续（Round173 §181）：** §130.1/Collapse 虽然已有300ms ease旋转，但中途方向与antd相反；本轮把箭头旋转由 +180改为 antd collapse.css 的 -180（逆时针）并加中点像素方向回归。Collapse高度仍沿用原spring（MyGo已把collapsed进度夹在[0,1]）。
- 无生产源码/API/几何/文案改动；旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变；整体 goal 保持 active。

## 131. Round 123：复核并固化桌面 Button 的 antd 3px 焦点环几何（2026-12-27，goal round 123）

### 131.1 对照与缺口

- antd 6.7.2 `button/style/index.js:63` 对 `&:not(:disabled)` 展开 `genFocusStyle(token)`；`style/index.js:60-66` 的焦点外轮廓为 `outline: lineWidthFocus solid colorPrimaryBorder`、`outlineOffset: 1`，`outline/offset` 的 transition 为 0s。`theme/util/alias.js:74` 的 `lineWidthFocus = lineWidth * 3`（1px 基准 → 3px）；Light 的 `colorPrimaryBorder` 为 `#91caff`。本库 `ant/button.go` 不另写焦点外观，依赖 ButtonBase 默认环；`ant/bridge.go:75-79` 已将 MyGo FocusRing 映射为 `Focus=BorderColor(out,t.Primary)`、`FocusRingWidth=3`、`FocusRingOffset=1`。
- **旧探针**（420×180 Light standard，Column padding24，默认按钮与 `Primary()` 各一）：idle bounds 分别 `{24,24,88,32}`、`{24,56,88,32}`，未聚焦上方 offset -5..-2 全白；Tab 聚焦默认按钮后，顶部中线 y20/21/22=`91caff`，y19 白、y23 白（1px 间隔）、y24 为原边框 `d9d9d9`，左侧中线 x20/21/22 同样；再 Tab 到主色按钮，环仍为 `91caff`（y52-54），不是主色 `1677ff`。与 antd 外轮廓一致，**无生产源码缺口**。

### 131.2 实现（测试）

- 新增 `ant/uiux_button_focus_ring_test.go:19::TestUIUXButtonFocusVisibleRing`：同 420×180 / Column padding24 默认按钮与主色按钮；断言 88×32 bounds、未聚焦外侧无环（offset -5..-2 全白）、Tab 后默认按钮顶部与左侧均外侧 -5 白 + `-4..-2` 3px `#91caff` + `-1` 白间隔；第二次 Tab 后主色按钮顶部同样 3px `#91caff`，外 -5 白。像素采样在直边中点，避开圆角。

### 131.3 验证

- `go test ./ant -run '^TestUIUXButtonFocusVisibleRing$' -count=1 -v` PASS；`go test ./ant -count=1` PASS；`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden 无变化；无生产源码改动）。临时探针 `ant/r130_button_focus_probe_test.go` 已删，日志 `.audit/r130-*`。

### 131.4 仍保留 / 边界

- 本轮只固化 Light standard 下默认/主色 Button 的键盘 `:focus-visible` 环像素几何；不重新验证鼠标点击是否无环、disabled 不聚焦、HighContrast（bridge 有意将焦点改为主色/正文色以保证 3:1 可读，非 antd 的 #91caff）、Dark、其它 Button 变体或 API；无生产源码改动。
- 旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变；整体 goal 保持 active。

## 132. Round 124：Card Tabs 键盘焦点环改为 antd `genFocusOutline(-3)` 内缩几何（2026-12-27，goal round 124）

### 132.1 对照与缺口

- antd 6.7.2 `tabs/style/index.js:6-32` 的 `genCardStyle` 在 `:29` 给卡片页签外层 `.ant-tabs-tab-focus:has(.ant-tabs-tab-btn:focus-visible)` 应用 `genFocusOutline(token, -3)`（`style/index.js:60-66`：3px solid `colorPrimaryBorder`，offset **-3**）；`:30-32` 再关掉内部 tab-btn 的 outline。普通线型页签在 `:595` 使用默认 `genFocusOutline(token)`（offset 1，外扩）。本地 `ant/tabs.go::tabsCardTab` 的 ButtonBase 原先未设 offset，沿用 `bridge.go:78-79` 的主题外扩 `FocusRingOffset=1`，于是卡片页签也画成外环，与 antd 的卡片内缩规则不符；线型 Tabs 本来正确。
- **旧探针**（560×180 Light standard，Column padding24，`Tabs(signal0,[概览,明细])` 与 `Tabs(...,TabsCard())`，Tab 聚焦「概览」）：线型 bounds `{24,24,28,30.478}`，顶部环在 y20-22（外4px），未动；卡片 bounds `{24,24,62,40}`，修复前顶部环 y20-22、左侧 x20-22、底部 y65-67，都是外扩，不是 antd 的内缩。

### 132.2 实现

- `ant/tabs.go:432-437` 仅给 `tabsCardTab` 的 ButtonBase 链追加 `FocusRingOffset(-3)`（`AccessSelected(active)` 之后），注释引用 `tabs/style/index.js:29 genCardStyle` 与普通页签 `:595` 的差异。MyGo `FocusRingOffset` 采用 CSS outline-offset 语义：负值把 3px 环沿页签原圆角向内画；颜色仍由主题 Focus=`BorderColor(Primary)`（Light #91caff）决定。只改卡片页签焦点环位置，不改形状/边框/背景/文字/选中/点击/键盘逻辑/API。

### 132.3 验证

- 新增 `ant/uiux_tabs_focus_ring_test.go:18::TestUIUXTabsFocusRingGeometry`：`:45 line-outside` 验线型 Tab（28×约30.48）环仍在外 top/left offsets -4..-2=`91caff`、-5/-1白；`:71 card-inside` 验 Card Tab（62×40）外部 offsets -4..-1 全白、内沿 top/left offsets0..2 与底部 offsets -3..-1 均 `91caff`、+3 为白。旧实现卡片仍画外环（失败）。
- `go test ./ant -run '^TestUIUXTabsFocusRingGeometry$' -count=1 -v` PASS；`go test ./ant -count=1` PASS；`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden 无变化）。临时探针 `ant/r131_tabs_focus_probe_test.go` 已删，日志 `.audit/r131-*`。

### 132.4 仍保留 / 边界

- 本轮只改 Card Tabs（含 `TabsCard`）的键盘焦点环内缩位置；未改普通/换行/竖向 Tabs 的焦点环（线型回归断言确认不误伤），未改颜色目标/尺寸/几何/点击/aria/API。像素断言覆盖 Light standard 的未选中卡片页签；其它尺寸、暗色、HighContrast、disabled/selected 的组合沿用同一 ButtonBase 链/主题，未各写像素测试。
- 旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变；整体 goal 保持 active。

> **后续更正（Round127 §135）：** 本轮曾把线型 Tabs 的“整枚 ButtonBase 外环”当作正确结论（`line-outside` 子测）；Round127 查 `@rc-component/tabs` TabNode 后确认 antd `:595` 的 `genFocusOutline(token)` 作用在内部 `.ant-tabs-tab-btn` 内容 div（不含外层 tab padding），已改为线型/换行内容区自绘环并把子测更新为 `line-content`。Card Tabs 的 `-3` 内缩规则与结论不变；竖向 Tabs 本轮未改、Round127 亦未改。

## 133. Round 125：可排序 Table 表头分隔线补齐 hover 200ms 淡出（2026-12-27，goal round 125）

### 133.1 对照与缺口

- antd 6.7.2 `table/style/index.js:95-104` 给表头 `th::before` 短竖分隔线声明 `background-color motionDurationMid`（200ms，缺省 CSS 默认 ease）；`table/style/sorter.js:17-21` 的 `th.column-has-sorters:hover::before { background-color: transparent !important }` 让可排序表头 hover 时把这条线变为透明（过渡仍由 ::before 自己的 200ms transition 执行）。本地 `ant/table.go` 的 DrawOver 原先始终用静态 `internal.BorderSecondary(t)` 画 1px 线，只有父表头背景在 300ms 内跑到同色后“看似消失”，线本身没有淡出。
- **旧探针**（760×260 Light standard，Column padding24，可排序列 部门/人数 + 备注；表头「部门」bounds 中 y=51；线在 x=261）：idle 线 `f0f0f0`、底 `fafafa`；hover 首帧线仍 `f0f0f0`（底 `f9f9f9`），16ms 仍 `f0f0f0`（底 `f5f5f5`）；到 96ms 父底 `f0f0f0` 后线与底同色。**暗色 golden** `table-05`（示例「排序变化回调」，点击「姓名」后等 200ms，指针仍悬停）更直接：旧线 `RGB(46,46,46)` 与 hover 底 `RGB(39,39,39)` 不同，线保持可见。

### 133.2 实现

- `ant/table.go:663-693`：可排序表头每格新增 `sortHover = ui.NewSignal(false)`（`:669`），`cell.OnHover` 写入（`:671`）；表头分隔线 `sepColor()` 在可排序格用 `ui.AnimateColorTo`（`:682-688`，200ms `internal.EaseCSS`）在 `sortHover` 为真时目标 `style.Transparent`、否则 `internal.BorderSecondary(t)`；非排序列仍静态色。`cell.DrawOver`（`:690-692`）改画 `sepColor()`，因此线自身随 hover 在 200ms 内淡出/移出淡回；宽度/位置/1.6em 长度/末列不画/排序背景 Arrow 等均不改。

### 133.3 验证

- 新增 `ant/uiux_table_sorter_separator_motion_test.go:21::TestUIUXTableSortableSeparatorHoverFade`：同 760×260 fixture，找线 x=261；idle 线 f0/底 fafafa；hover 首帧线已非 f0 且非邻居底，随后停稳线=底=f0；移出首帧线仍与底同色（旧静态线会留下 f0 差），移出停稳回线 f0/底 fafafa。旧实现会在 hover 首帧 `firstLine == lineRest` 处失败。
- **Golden 审核**：`go test ./samples -run '^TestControlScreenshots$'` 首次只差 `table-05-dark-standard/compact`。用 `GOLDEN_OUT=.audit/r132-golden-new` 渲染并 Pillow 比对：light 两张逐字节相同；dark standard 仅 bbox `(239,46,240,54)` 的 8 像素、compact 仅 bbox `(239,39,240,45)` 的 6 像素，全部 `(46,46,46)→(39,39,39)`，新像素等于相邻 hover 表头底；旧图备份 `.audit/r132-golden-old`，两文件与新候选 SHA256 相等。备份后仅删除这 2 个白名单基线、重跑完整 1556 张截图通过，二次比对通过。
- 其余：`go test ./ant -run '^TestUIUXTableSortableSeparatorHoverFade$' -count=1 -v` PASS；`go test ./ant -count=1` PASS；`TestControlScreenshots` PASS（1556，2 张预期暗色表头更新）。临时探针 `ant/r132_table_separator_probe_test.go` 已删，日志 `.audit/r132-*`。

### 133.4 仍保留 / 边界

- 本轮只给可排序 Table 表头的既有短竖分隔线补 hover/移出 200ms CSS ease 颜色淡出；非排序表头、bordered 表头（用 border-inline-end，无这条伪线）、线宽/位置/长度、表头背景 300ms、排序箭头/排序状态、焦点、点击/aria/API 均不改。只像素采样 Light standard 的可排序表头 hover，暗色通过 `table-05` golden 覆盖了最终透明态；未另测其余主题/尺寸中间帧。
- 旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变；整体 goal 保持 active。

## 134. Round 126：已排序 Table 表头分隔线在未 hover 时也保持透明（2026-12-27，goal round 126）

### 134.1 对照与缺口

- antd 6.7.2 `table/style/sorter.js:34-39` 的 `.ant-table-thead th.ant-table-column-sort` 把表头底切为 `tableHeaderSortBg`，并同时声明其 `::before { background-color: transparent !important }`；这是与 `:17-21` 的 hover 透明**独立**的条件。Round125 本地 `ant/table.go` 的 `sepAnim` 只在 `sortHover` 时目标 Transparent，排序状态本身未参与：点击排序后把指针移开，线会淡回 `colorBorderSecondary`，与 antd 不符。
- **旧探针**（760×260 Dark standard，Column padding24，可排序列 部门/人数 + 备注；表头 y=51，线 x=261）：idle 线 `2e2e2e` / 底 `1d1d1d`；点击「部门」后已排序且指针仍 hover 时线/底停稳均 `272727`（hover 条件本来透明，正常）；再移开指针、停稳后**底为排序表头色 `303030`，但线回到 `2e2e2e`**（旧实现）；Light 下底与线都量化到 `f0f0f0`，故光看 Light 或原 golden 无法发现。

### 134.2 实现

- `ant/table.go:680-688` 的同一 `AnimateColorTo` 目标条件由 `sortHover.Get()` 扩为 `sortHover.Get() || sortOrder.Get().Column == id`：可排序表头在 hover 或该列正是当前排序激活列时都走向 `style.Transparent`，否则回到 `internal.BorderSecondary(t)`。读取 `sortOrder.Get` 使点击/键盘排序切换会驱动同一 200ms `EaseCSS` 颜色过渡；取消排序后无 hover 时线自动淡回分隔线色。只改该目标条件，不改线宽/位置/长度、排序表头底 300ms、排序箭头、排序循环、焦点/点击/aria/API。

### 134.3 验证

- 新增 `ant/uiux_table_sorted_separator_motion_test.go:19::TestUIUXTableSortedSeparatorStaysTransparent`：Dark standard 同 760×260 fixture，先确认 idle 线 `2e2e2e`/底 `1d1d1d`；`Click("部门")` 进入排序→`MoveTo(4,4)` 移出并等停稳→底须 `303030`、线须等于底 `303030`（旧实现线为 `2e2e2e`，失败）；再点同一表头两次（升序→降序→取消）并移开等停稳→底回 `1d1d1d`、线回 `2e2e2e`。
- `go test ./ant -run '^TestUIUXTableSortedSeparatorStaysTransparent$' -count=1 -v` PASS；`go test ./ant -count=1` PASS；`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden 无变化）。临时探针 `ant/r133_table_sorted_separator_probe_test.go` 已删，日志 `.audit/r133-*`。

### 134.4 仍保留 / 边界

- 本轮只补齐 `column-sort` 条件下（不 hover）的分隔线透明持久态与取消排序后的回线色；不再改 hover 淡出本身（Round125 §133 的测试仍覆盖），不改非排序列、bordered 表头、表头/数据格底色、排序算法/箭头/焦点/点击/aria/API。像素仅 Dark standard 未选中已排序表头与取消后终态；未逐帧采样「排序切换本身」的颜色曲线，排序状态由鼠标点击建立（未另测键盘激活排序）。
- 旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变；整体 goal 保持 active。

## 135. Round 127：线型/换行 Tabs 焦点环改为围 `.tab-btn` 内容区（2026-12-27，goal round 127）

### 135.1 对照与缺口

- antd 6.7.2 `tabs/style/index.js:595` 的 `genFocusOutline(token)` 目标是 `.ant-tabs-tab-btn`；`tabs/style/index.js:526-533` 的 `.ant-tabs-tab` 外层另有上下 `horizontalItemPadding` 12px。`@rc-component/tabs@2.0.0 es/TabNavList/TabNode.js` 证明 `.tab-btn` 是只包 icon/label 的 flex item，外层 tab 的 padding 不在 outline 内。本地 Round124 用 ButtonBase 默认环围了整个 tab 盒子（含顶部 padY），探针 Light standard 560×180：线型 `Tabs([概览,明细])` 的「概览」bounds `{24,24,28,30.478}`，焦点环在顶部 b.Y-4..-2 = y20-22，包围顶部12px padding 并延伸到墨条下方；antd 对应内容区只应是 y32-34（相对 b.Y +8..+10）。
- **旧探针**（同上，Tab 后）：顶部环 y20-22、左侧环 x20-22、底部环 y55-57。**Round124 的 `line-outside` 断言把整盒环视为正确，属误判**；Card Tabs 的 `genFocusOutline(token,-3)`（§132）不受影响。

### 135.2 实现

- `ant/tabs.go:363-370` 的 `tabsLineTab` ButtonBase 链追加 `FocusRing(false)` 关闭整盒自动环；`:394-398` 新增 `DrawOver`：`tab.FocusVisible()` 时用 `p.FocusRing(ui.Rect{X:r.X,Y:r.Y+padY,W:r.W,H:r.H-padY},0)` 画内容区环，沿用主题 3px `colorPrimaryBorder`、offset1。该 builder 同时被普通横向线型与 `TabsWrap` 复用（换行亦受影响）；Card 用独立 `tabsCardTab` 的内缩环，竖向 `tabsVertical` 仍走各自 ButtonBase，未改。

### 135.3 验证

- 更新 `ant/uiux_tabs_focus_ring_test.go:19::TestUIUXTabsFocusRingGeometry`：`:46 line-content` 现在断言顶部旧 `-5..-1` 全白（无 padding 区整盒环）、`+8..+10` 为 `91caff`、`+7/+11` 白；左侧因横向 padding=0 仍 `-4..-2` 为 `91caff`、`-5/-1` 白；`:83 card-inside` 的 62×40 卡片内缩环断言保持通过。新探针读数：顶部新环 y32-34，旧 y20-22 已白；底部 y55-57 保持不变（本地无底部 padding 的紧凑布局）。
- `go test ./ant -run '^TestUIUXTabsFocusRingGeometry$' -count=1 -v` PASS；`go test ./ant -count=1` PASS；`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden 无变化）。临时探针 `ant/r135_tabs_line_content_probe_test.go` 已删，日志 `.audit/r135-*`。

### 135.4 仍保留 / 边界

- 本轮只把横向线型/换行 Tabs（共用 `tabsLineTab`）的键盘焦点环从整枚 ButtonBase 改围内容区；不改 Card Tabs 外层 -3 内缩、竖向 Tabs 的整项环（仍为旧几何，未在本地复刻内容区内环）、Tabs 高度/墨条/文字色/点击/键盘/aria/API。像素断言仅 Light standard 的「概览」未选中/已聚焦页签；其它尺寸/暗色/HighContrast/disabled/选中态未另测；底部环因本地顶部 Padding-only 结构仍在墨条下方，未强行改墨条几何。
- 旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变；整体 goal 保持 active。

> **后续更正（Round128 §136）：** 本条称“竖向 Tabs 仍为旧整项环”已在下一轮关闭：antd 同一 `:595` 内容 `.tab-btn` 规则也适用于竖向页签，Round128 已将竖向 ButtonBase 的整列宽环改为围居中 `tabsLabel.Bounds()` 的内容区环并新增 `vertical-content` 像素子测。

## 136. Round 128：竖向 Tabs 焦点环由整列收窄到居中 label 内容（2026-12-27，goal round 128）

### 136.1 对照与缺口

- antd 6.7.2 `tabs/style/index.js:595` 的 `genFocusOutline(token)`（`.ant-tabs-tab-focus .ant-tabs-tab-btn:focus-visible`）同样作用于竖向 Tabs；rc-tabs `TabNode.js` 的 `.tab-btn` 只包 icon/label。**旧探针**（420×220 Light standard，Column padding24，`Tabs(..., TabsVertical())`，Tab 聚焦「概览」）：本地 ButtonBase bounds `{24,24,371,34.478}`（整列全宽），默认环在整个外沿——顶部 y20-22、左 x20-22、右 x396-398、底 y59-61（探针旧记录）；而 `tt.Find("概览")` label bounds `{195.5,32,28,18.478}`，antd 的环应只围这块文字内容。旧 Auto 环横跨 371px，明显过宽且碰到竖向右侧指示条附近，属真实视觉偏差。

### 136.2 实现

- `ant/tabs.go:522-528` 的竖向 `tab` ButtonBase 链追加 `FocusRing(false)` 关闭整列自动环；`tabsLabel` 改为返回其 `ui.Row`（仍是私有 helper），`:530-532` 在子构建中保存 `label = tabsLabel(it,font)`；`:547-556` 对每个竖向 tab 挂 `DrawOver`：`tab.FocusVisible()` 时取已布局的 `lr := label.Bounds()`（Size().Get 在 Draw 内取不到有效值时改用 Bounds），`p.FocusRing(lr,0)` 用同一主题 offset1 / 3px `colorPrimaryBorder` 环围内容区。Card/横向线型未动；不改竖向列宽/几何/墨条/文字/点击/键盘/aria/API。

### 136.3 验证

- 更新 `ant/uiux_tabs_focus_ring_test.go:20::TestUIUXTabsFocusRingGeometry` 新增 `:118 vertical-content`（沿用 560×180/Column24 helper，`TabsVertical()`）：竖向 tab bounds 仍全列宽 `>300`/高约34.48，label 宽28/高约18.48；在 label 四向外侧 5px 窄带各恰有3个 `91caff` 像素（顶部实际 y28-30、左侧 x192-194、右侧 x225-227、底部 y51-53）；旧整列边缘左/右/顶不再有 `91caff` 环。探针实测新环相对 label 外扩 1px gap 的3px环，修复后通过。
- `go test ./ant -run '^TestUIUXTabsFocusRingGeometry$' -count=1 -v` PASS（3 子测：line-content/card-inside/vertical-content）；`go test ./ant -count=1` PASS；`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden 无变化）。临时探针 `ant/r136_tabs_vertical_focus_probe_test.go` 已删，日志 `.audit/r136-*`。

### 136.4 仍保留 / 边界

- 本轮只收窄竖向 Tabs 的键盘焦点环到居中 label 内容区；不改竖向列宽/布局（本地仍全列宽大于 antd 的内容列）、Card Tabs 外层 -3 环、横向线型/换行内容环、Tabs 高度/墨条/文字色/点击/键盘导航/aria/API。像素仅 Light standard 的已聚焦选中「概览」；其它尺寸/暗色/HighContrast/未选中/禁用未另测；tabsLabel 返回值是私有实现细节，无导出 API 变化。
- 旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变；整体 goal 保持 active。

## 137. Round 129：Tree 状态底色收窄到标题胶囊，键盘焦点环改围 active 节点内容（2026-12-27，goal round 129）

### 137.1 对照与缺口

- antd 6.7.2 `tree/style/index.js:79-85` 的 `.ant-tree-list:focus-visible` 先 `outline:none`，只对 `.ant-tree-treenode-active .ant-tree-node-content-wrapper` 用 `genFocusOutline(token)`（默认 3px solid `colorPrimaryBorder` #91caff、offset 1）。`@rc-component/tree@1.5.3 es/Tree.js:824-844` 的 onFocus 把 `activeKey` 设为“可见的已选行，否则第一可见行”，方向键移动时随之更新。内容 `.ant-tree-node-content-wrapper` 是标题胶囊（`:285-301`：minHeight 24、paddingInline 8、圆角6，hover/selected 背景也只在这块上；`:170-172` active 另给 `controlItemBgHover`），**不含缩进和独立 24px switcher**。
- **旧焦点探针**（440×260 Light standard，Column padding24 width380，`TreeDefaultExpand` + 两子一兄弟）：Tree 可访问 bounds `{24,24,332,112}`；Tab 聚焦后本地 List 自动把 3px 环画到**整棵树**外沿，`91caff` 包围盒 `x20..359 / y20..139`（2724 像素）。这与 antd 仅围 active 胶囊不符，视觉上像整块列表被圈住。
- **旧状态底色**：本地 `ui.TreeBase(...).Select(listSel)` 由 MyGo List 的 chosen 样式给整行涂色——聚焦时 `Accent`（#1677ff），失焦时 `SurfacePressed`（Light #f0f0f0 / Dark #303030）；旧探针两次 ↓ 选中子行后截图中整行 332px 变亮蓝，只有胶囊内被本地 `SelectionBg` 覆成 #e6f4ff。外层 row 的 `s.Hover(t.SurfaceHover)` 也把 hover 涂到整行。antd 的 hover、selected、active 三种底色均只落在标题胶囊（hover/active `controlItemBgHover`，selected `nodeSelectedBg=colorPrimaryBg`）。静态 golden `extra-25`（`TreeDefaultDemo` 初始 `TreeSelected("fe")`）旧图正因此把整行涂成 #f0f0f0（Dark #303030），胶囊仍是 #e6f4ff。

### 137.2 实现

- `ant/tree.go:225-259`：记录每个可见行的 `titleWrap` 到 `titleWraps`，`keyVisible` 用 `expanded.Has(nk)` 递归判断 selected 是否当前可见；`activeTreeKey` 优先 `listSel.Get()`（可见 selected），否则复用 rc-tree onFocus 的“第一可见行”即首 root 的 key。`expanded.Has`/`listSel.Get` 保持按 key 的响应式订阅。`@rc-tree` 的首行 active 语义因此在未选时也能显示。
- `ant/tree.go:263,266-278,342-367`：每行新增 `hovered` 信号，移除外层 row 的整行 `s.Hover`；`titleWrap` 的 `s.Background(func() s.Color)` 按优先级返回：`selected.Get()==k → SelectionBg(t)`；否则 `host.Element.FocusVisible() && activeTreeKey()==k → t.SurfaceHover`；否则 `hovered.Get() → t.SurfaceHover`；否则透明。`titleWrap.OnHover` 更新 `hovered`；仍用原有 `treeNodeColorMotion`（200ms EaseCSS `Colors:true`）对胶囊作颜色过渡。选中仍优先于 hover/active。
- `ant/tree.go:379`：`host.SelectionColor(s.Transparent)` 关闭 MyGo List 对 selected 整行的 Accent/SurfacePressed 填充（该调用返回底层 List 类型，故独立调用），文字仍由本地 `s.TextColor(t.Text)` 明确控制；胶囊自己的 `SelectionBg` 负责 #e6f4ff。
- `ant/tree.go:380-393`：`host.Element.FocusRing(false).DrawOver(...)` 关闭整树默认自动环；仅 `FocusVisible()` 时取 `titleWraps[activeTreeKey()].Bounds()`（已布局的标题胶囊；不用 Draw 内可能为 0 的 Size），调用 `p.FocusRing(b, t.Radius)` 画同一主题 3px `#91caff`、offset1、圆角6 的环。`TreeSelect` 在 `ant/treeselect.go:176` 复用 `Tree`，弹层树同样继承该修复；无导出 API 变化。

### 137.3 验证

- 新增 `ant/uiux_tree_focus_ring_test.go:55::TestUIUXTreeFocusRingOnActiveCapsule`（440×260 Light，根胶囊 `{52,26,72,24}`、缩进子胶囊 `{76,54,58,24}`）：`:132 tab-first-then-arrow` 验 Tab 后 Tree 角色 Focused、树 bounds `{24,24,332,112}`，根胶囊四边各3px `#91caff`（顶部 y22-24、左 x48-50、右 x125-127、底 y51-53）、间隔/环外白、胶囊内 active `#f5f5f5`、整行其他位置白，旧整树环位置 12 点均不再出现；第一次 ↓ 根行 Selected 且胶囊变 `#e6f4ff`、环保留、胶囊外白；第二次 ↓ 仅前端组 Selected，环移到子胶囊（`x72..137 / y50..81`），根旧环/旧胶囊位置全白、子胶囊内 `#e6f4ff`、胶囊外白。`:192 visible-selected-child` 验初始已选可见 fe 时 Tab 直接 active 子胶囊并是选中底；`:210 hidden-selected-falls-back` 验 fe 被折叠隐藏时 active 回退首 root、灰底只染 root 胶囊。3 子测全 PASS。
- 更新 `ant/uiux_tree_motion_test.go:34::TestUIUXTreeHighlightColorTransitions`：旧测试在行最右端采样整行 hover；现改为在胶囊内 `rowPt` MoveTo，仍验 hover 首帧已离开白、中间色、200ms 稳定到 #f5f5f5，并新增 `:83 farPt`（行右侧胶囊外）终态必须白。该测试与 `TestUIUXTreeSwitcherHoverColorTransition`/`TestUIUXTreeSwitcherArrowRotation`/新焦点测试定向全 PASS。
- **golden**：完整 golden 初跑只报 `extra-25-{light,dark}-{standard,compact}.png` 4 张不同（1552 张无变化）。隔离重渲染并逐像素对比：旧图外胶囊整行 #f0f0f0→新白（Light）/#303030→#141414（Dark），胶囊 e6f4ff 不变；标准 11208 diff px（bbox x16..463/y44..71）、紧凑 8690 diff px（bbox x12..467/y33..53），其余为零散抗锯齿像素。旧图备份 `.audit/r137-golden-old`、候选 `.audit/r137-golden-new`，仅删除白名单 4 张后重跑完整 `go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden）。探针 `ant/r137_tree_focus_probe_test.go` 已删，日志 `.audit/r137-*`。

### 137.4 仍保留 / 边界

- 本轮只改 Tree 节点的状态底色归属与键盘焦点区域（+ 关闭 MyGo 默认 selected 整行填充）；不改行高/缩进/switcher 尺寸、开关分支/选中的事件语义、MyGo TreeBase 既有键盘语义（例如第一次 ↓ 在本地是选中首行，rc-tree 聚焦后的第一下 ↓ 移动 active 到下一行）及 aria/API。active 灰底仅在 `FocusVisible` 时由本控件自绘；指针悬停走 hover 信号，已覆盖相同灰底。未单独为 Dark/Compact/HighContrast 的焦点环另写像素测试，其底色/文字走主题令牌；Dark/Compact 选中态 goldens 已更新审核。旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变，整体 goal 保持 active。

## 138. Round 130：Upload Dragger 焦点环贴合 `.ant-upload-btn` 边框（2026-12-27，goal round 130）

### 138.1 对照与缺口

- antd 6.7.2 `upload/style/dragger.js:22-31` 的 `:focus-visible` 规则挂在**内层** `.ant-upload-btn`：它本来 `outline:none`，聚焦时只设 `outline: 3px solid colorPrimaryBorder`，**没有**使用 `genFocusOutline`（该 helper 在 `style/index.js:60-63` 明确写 `outlineOffset: offset ?? 1`）。原生 CSS outline 的初始 `outline-offset` 为 0，所以 3px 环贴住 `.ant-upload-btn` 的 border box 向外画。`antd/es/upload/Upload.js:392-404` 把 `RcUpload` 嵌套在外层 `.ant-upload-drag`（`dragger.js:15` 的 1px border）内；`@rc-component/upload@1.1.1 es/AjaxUploader.js:342-363` 的 `cls = clsx(prefixCls, {[className]: className})` 合并传入的 `ant-upload-btn` 并渲染 `role=button`、`tabIndex=0`。内层按钮 width/height 100%、border-radius borderRadiusLG，因此其 border box 相对外层 drag 四边各内缩1px，聚焦 outline 的 3px 带实际位于外层 bounds 外 2px 到 bounds 自身，而不是外 4px。
- **旧探针**（800×420 Light standard，Column padding24 width700，默认 `ant.Upload(空文件信号)`）：Access role=Button 的拖放区 bounds `{24,24,652,127.117}`，Tab 后 Focused=true。本地 `ui.ButtonBase` 的主题自动环用默认 offset1，`91caff` 纯色带在顶部 y20–22、左 x20–22、右 x677–679、底 y152–154，总 bbox `x20..679 / y20..154`；上方填充区从 y24 的 `#d9d9d9` 虚线边框开始，中间 y23 留 1px 白缝（左 x23 同样白缝）。因此本地环比 antd 贴边环整体向外多 2px，视觉上“浮”在外框之外。

### 138.2 实现

- `ant/upload.go:315-336` 提取 `zoneRadius := internal.ControlRadius(t, Large)`（同一半径继续用于 `s.Radius(zoneRadius)`），拖放区仍是 `ui.ButtonBase` 负责点击/键盘/拖放。`:337-347` 在 zone 上链 `FocusRing(false).FocusRingOffset(0).DrawOver(...)`：关闭默认 offset1 自动外环；`zone.FocusVisible()` 时用 `ui.Rect{X:r.X+1,Y:r.Y+1,W:r.W-2,H:r.H-2}`（内层 `.ant-upload-btn` 的 border box）与 zoneRadius 调用 `p.FocusRing(...)`。因 element offset 设 0，主题 `ringWidth=3` 的环从内层框向外画到外层 bounds 边界，顶部/左侧覆盖最外1px边框像素、底部止于 `bottom+1`，与 antd CSS outline 的贴边语义一致，颜色仍是 `colorPrimaryBorder` #91caff。未改 hover/drag-over 的 300ms 边框/底色过渡、padding、圆角、点击或拖放行为。

### 138.3 验证

- 新增 `ant/uiux_upload_dragger_focus_ring_test.go:22::TestUIUXUploadDraggerFocusRingFlushToBorder`（800×420 Light，Column24 width700，默认 Upload；name `dl.UploadHint`）：Tab 前无环，Tab 后 role=Button Focused=true、bounds `{24,24,652,约127.117}`；四边中点断言顶部 y22-24、左 x22-24、右 x675-677、底 y150-152 是三像素纯 `#91caff`；旧外扩位置顶 y20-21、左 x20-21、右 x678-679、底 y153-154 白；环内顶 y25、左 x25 是 `#fafafa` 上传区底；全图 `91caff` bbox 必须为 `x22..677 / y22..152`。修复后探针逐项通过，证明原 1px 白缝消失且环不再外扩。formal PASS。
- `go test ./ant -count=1` PASS；`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden 无变化，静态截图不含键盘焦点环）。临时探针 `ant/r138_upload_dragger_focus_probe_test.go` 已删，日志 `.audit/r138-*`；`@rc-component/upload@1.1.1` 解包于 `.audit/rc-upload-1.1.1`。

### 138.4 仍保留 / 边界

- 本轮只改默认 Upload Dragger 拖放区由 Tab 聚焦时的焦点环几何；不改普通 Upload 按钮/picture/picture-card 的模式、列表操作/删除按钮的 focus-visible opacity、禁用/已满态、拖放或点击行为。像素断言仅 Light standard 默认高度（127.117）与 `#fafafa` 空文件状态；Dark/Compact/HighContrast、已有文件列表/上传进度、drag-over 同时出现时的环颜色或叠画未另写像素测，环色/半径仍走主题令牌。旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变，整体 goal 保持 active。

## 139. Round 131：Pagination 省略号键盘聚焦时切换双箭头（2026-12-27，goal round 131）

### 139.1 对照与缺口

- antd 6.7.2 `pagination/style/index.js:555-564`：`jump-prev/jump-next` 在 `&:focus-visible, &:has(> :focus-visible)` 时把 `.ant-pagination-item-link-icon` 双箭头 `opacity:1`、`.ant-pagination-item-ellipsis` `opacity:0`，并对该 jump 项应用 `genFocusOutline(token)`（3px `colorPrimaryBorder` #91caff、offset1）。相邻 `:566-568` 另给 prev/next 链接焦点环。也就是说键盘聚焦省略号时既要出现标准焦点环，也要把 `•••` 换成可操作的双箭头（原 200ms 交叉过渡继续生效），不能只亮环。
- **旧探针**（800×120 Light，直接 `ant.Pagination(signal1, 42)`）：200ms 内第6次 Tab 聚焦到首个同名「下一页」按钮（jump-next 省略号），bounds `{240,0,32,32}`；ButtonBase 默认焦点环已在左侧 x236–238、右侧 x273–275、底部 y33–35（相对 bounds 外4..2 / +1..+3，顶部因画布 y0 被裁）。但焦点后立即与等待260ms 的蓝色箭头墨量都是 1286、`FrameRequested=false`；即 `•••` 从未切到双箭头，缺的是 `:focus-visible` 视觉状态而不是焦点环。

### 139.2 实现

- `ant/pagination.go:428-433` 在 `pagerEllipsis` 定义 `showIcons := func() bool { return !disabled && (hover.Get() || btn.FocusVisible()) }`，把原仅 hover 的显示条件扩展为 hover 或 ButtonBase 的键盘 FocusVisible；用其查询而非一次性状态，Tab 进入/离开与焦点环重绘同步。
- `ant/pagination.go:437-447,451-461`：省略号层 `s.Opacity` 在 showIcons 时→0、否则1，`AccessHidden(showIcons)` 隐藏不可见层；双箭头层 opacity 在 showIcons 时→1、否则0，`AccessHidden(disabled || !showIcons())`。两层仍各自由现有 `paginationJumpMotion`（200ms、`internal.EaseCSS`、`Opacity:true`）做交叉淡出；未改布局、字号、图标颜色、hover/click/jump 或禁用行为，也未改 prev/next 箭头或数字页按钮。

### 139.3 验证

- 新增 `ant/uiux_pagination_focus_icons_test.go:21::TestUIUXPaginationEllipsisFocusVisibleCrossfade`（800×160 Light，Column padding24 width700，Pagination(signal1,42)）：静止省略号基线蓝墨310、不请求帧；前5次 Tab 到页码1..5后，第6次到 jump-next（按钮32×32、FocusVisible=true）。聚焦首帧 `FrameRequested=true`、墨量1445（旧实现此刻并之后都停1286）；96ms 中途3853、260ms 终态4004、之后停帧；逐项断言增长/中途/终态。焦点环四边为默认 offset1 的3px `#91caff`（顶/左 -4..-2、右/下 +1..+3；顶部内间隔 y-1 白），与 antd genFocusOutline 目标一致。
- 同一测试 Tab 移到下一页42 后：立即请求帧，逐16ms 回程采样 `[1123,537,308,308,310,310]`，至少出现严格介于双箭头终值4004与基线310之间的中间墨量，最终回基线310且停帧，证明 focus-visible 双向过渡经同一200ms EaseCSS而非硬切/仅 hover。`go test ./ant -run 'Pagination' -count=1 -v` 15 项 PASS（含 `TestUIUXPaginationEllipsisHoverCrossfade`：hover 基线310→首帧400→96ms2874→终态3028；尺寸 Small/Middle/Large 等）；`go test ./ant -count=1` PASS；`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden 无变化，静态图无焦点）。临时探针 `ant/r139_pagination_focus_probe_test.go` 已删，日志 `.audit/r139-*`。

### 139.4 仍保留 / 边界

- 本轮只补 `jump-prev/jump-next` 省略号在键盘 FocusVisible 下的双箭头显示与隐藏层 Accessibility，保留原 hover 淡出与环；不改 prev/next、页码项、快跳输入、每页条数选择器的焦点行为，不改禁用/点击跳页时长/布局/API。像素测试只覆盖 Light standard 默认尺寸（32px）及其动画/焦点环；Dark/Compact/HighContrast、Small/Large 的聚焦状态、鼠标 hover 与键盘焦点同时存在的组合未另写聚焦像素断言（既有尺寸和 hover 功能测试均通过）。旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变，整体 goal 保持 active。

## 140. Round 132：Image preview 边界切换按钮禁用语义与焦点环（2026-12-27，goal round 132）

### 140.1 对照与缺口

- antd 预览由 `@rc-component/image@1.10.0 es/Preview/PrevNext.js:19-32` 渲染切换按钮：`disabled: prevDisabled`（`current===0`）与 `disabled: nextDisabled`（`current===count-1`）是原生 `<button disabled>`，不可进入 Tab。antd `image/style/index.js:269-274` 的 `&-disabled` 仅对 `&, &:hover, &:active` 设 `color: previewOperationColorDisabled`（#fff 25%）、`background: transparent`、`cursor: not-allowed`；**不是**整个按钮 `opacity`。`:191-209` 的 `singleBtn` 给普通按钮 `&:focus-visible { genFocusOutline(token) }`（3px #91caff、offset1，颜色不在 color 继承下淡化）。`rc-image es/Preview/index.js:194-212` 把方向键监听在 `window`，所以切到边界后键盘仍可继续 ←/→。
- **旧探针**（480×360 Light，`ImageGroup(红,蓝)` 打开预览；初始焦点关闭 buttons 后）：本地 `switchBtn` 只以 `s.Opacity(atEnd ? 0.25 : 1)` 淡化整个 ButtonBase，且未 `.Disabled(atEnd)`。因此首张时第一次 Tab 聚焦的是“上一个” `bounds {12,160,40,40}`（它不应可聚焦），焦点环顶部 y156–158 被整盒0.25 opacity混成 `#8d9ba9/#8d9ca9` 而不是主题 `#91caff`；`下一个` 位于 `{428,160,40,40}`。Tab 序列为 关闭→上一个→下一个→工具条…，边界禁用不阻挡键盘。切到末张后“下一个”同样仍可聚焦。功能上旧 `step` 已会把索引钳制在首/末，但视觉/语义/焦点顺序都不齐。

### 140.2 实现

- `ant/media.go:251-285` 的 `switchBtn`：保留按钮尺寸/圆角、图标与300ms `imagePreviewMotion` 过渡；把整盒 `s.Opacity` 移除，改为 `Background(func() atEnd ? s.Transparent : Mask@.1)`，hover 底色 `.2` 仅由 `s.When(!atEnd, s.Hover(...))` 在非边界生效（禁用 hover 仍透明）；透明度移到图标 `s.Opacity(atEnd ? 0.25 : 1)` 上并用同300ms `Opacity:true` 动画；最后 `btn.Disabled(atEnd).DimDisabled(false)`，由 MyGo 禁用阻止 Tab/焦点/点击且不自动再淡整盒。这样 antd 的 25% 图标、透明底、无色化焦点环和 disabled 语义一起对齐。
- `ant/media.go:180,192-197`：`imagePreview` 的 `step` 在切到 `next==0 || next==count-1` 时调用 `closeBtn.Focus()`。本地按键挂在 backdrop/panel（`media.go:214-217`）而不是 window；刚点击或键盘聚焦的切换按钮到达边界后会变 disabled 并自然失焦，导致后续 ←/→ 收不到。将焦点交给预览内始终可用的关闭按钮，既保持焦点留在 Dialog 内，也让 ←/→ 经 backdrop.OnKey 继续工作；若焦点本就在关闭按钮则无感。未改方向键切图规则/缩放重置/边界钳制。

### 140.3 验证

- 新增 `ant/uiux_image_preview_disabled_focus_test.go:22::TestUIUXImagePreviewBoundarySwitchDisabledFocus`（480×360 Light，两图红/蓝，沿用 `newImagePreviewMotionTester` 打开稳定预览）：`:113 first-skips-disabled-prev` 初始 prev.Disabled=true、next.Disabled=false、bounds 40×40 在 x12/x428/y160；禁用“上一个”底色内外同为 `#8c8c8c`（透明），图标峰值亮度168（25%白），启用“下一个”底色 `#858585`、峰值254；指针悬停在禁用“上一个”上仍保持同样透明底与淡化图标。第一次 Tab 聚焦 `下一个`（`上一个`被跳过），其顶部焦点环 y156–158 为主题 `#91caff` bluish（旧盒 opacity 的 `#8d9ca9` 不通过）。`:145 last-skips-disabled-next` 关闭按钮聚焦时按→到末张、等300ms稳定：prev.Disabled=false/next.Disabled=true（镜像透明度/底色）；焦点仍在关闭，Tab 落到启用“上一个”并显示完整主题环。`:177 focused-arrow-boundary-keeps-keyboard` 先 Tab 到启用“下一个”，按→到末张后焦点转移到关闭按钮并停稳，再按←回第一张，断言边界 disabled 状态反转且焦点仍在预览内。
- 该修复中途曾使既有 `TestDisplay2ImageGroupSwitch` 失败（点击“下一个”到末张后禁用致焦点丢失，随后←无效）；加入 `closeBtn.Focus()` 后既有测试与上述3子测均 PASS，覆盖“点击/键盘到达边界后键盘仍可继续”。`go test ./ant -run 'Image|Display' -count=1 -v` 相关全 PASS；完整 `go test ./ant -count=1` PASS；`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden 无变化，静态图无预览）。3 个临时探针（Steps、preview focus、disabled bounds）已删，日志 `.audit/r140-*`；`@rc-component/image@1.10.0` 解包 `.audit/rc-image-1.10.0`。

### 140.4 仍保留 / 边界

- 本轮只改 Image preview 两侧切换按钮的边界 disabled 语义、禁用外观与焦点连续性；未改其尺寸/位置/图标/300ms hover 背景回程、点击/方向键切图结果。**未改**底部缩放/旋转工具条的 disabled 边界：`rc-image Footer.js:105-116` 的 zoomOut/zoomIn 在 scale<=minScale/===maxScale 时原生禁用，默认 minScale1/maxScale50、指数步进；本地仍是线性 .25..4 步进且 +/-在边界仍可聚焦点击（旧探测确认四个工具条环正常）。这是仍存的交互差异，后续单独处理。像素断言仅 Light standard、两图状态，Dark/Compact/HighContrast、多图中间态/缩放后重置/拖拽预览的 disabled 或焦点未另测。旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变，整体 goal 保持 active。

## 141. Round 133：Image preview 缩放范围、工具禁用态与图片 transform 300ms Pose（2026-12-27，goal round 133）

### 141.1 对照与缺口

- antd rc-image 1.10.0 `es/Preview/index.js:56-58,155-159`：`scaleStep=0.5`、`minScale=1`、`maxScale=50`；zoomIn `dispatchZoomChange(1+scaleStep)`、zoomOut `dispatchZoomChange(1/(1+scaleStep))`。`es/hooks/useImageTransform.js:55-73` 以 `transform.scale * ratio` 并夹到 [1,50]（大于max取max、小于min取min），即 1→1.5→2.25…，到第10次 1×1.5^10=57.665 时夹成50。`es/Preview/Footer.js:105-116`：scale<=minScale 时禁用 zoomOut，scale===maxScale 时禁用 zoomIn，传原生 `disabled`（`:62-70`）。antd `image/style/index.js:315-321` 的 actions-action-disabled 只把 color 设 `previewOperationColorDisabled`（#fff 25%），不禁用环/不淡化底板。`:244-250` `.ant-image-preview-img` `transition: transform 300ms motionEaseOut 0s`（motionEaseOut=cubic-bezier(0,0,.58,1)）。
- **旧实现**：`ant/media.go` 的 zoom 为线性 ±0.25、范围 `.25..4`；`tool` 没有 disabled 分支，初始 scale=1 的“缩小”仍启用/可聚焦，金色旧基线 `display-13/25` 中减号为较亮65%白；`ui.Image.Style(s.Scale(st.zoom), s.Rotate(st.rotate))` 没有 Pose/Animate，点击缩放或旋转会瞬间跳到终态。旧缩放步进范围也不符 antd 的1倍起、上限50倍。Round132 已登记此 backlog，本轮落实。

### 141.2 实现

- `ant/media.go:18-40`：新增 `imagePreviewTransformMotion = 300ms + internal.EaseOutCSS`（对应 motionEaseOut），以及 `imagePreviewNextZoom(scale, zoomIn)`：乘/除 `1.5` 后夹到 [1,50]（`>50→50`、`<1→1`）。`ant/media.go:399-403` 给预览 `ui.Image` 的 `s.Scale(st.zoom), s.Rotate(st.rotate)` 加 `ui.Animate(... imagePreviewTransformMotion, Pose:true)`；缩放、旋转、重置及切组图重置 zoom/rotate 都走300ms ease-out transform，而不是瞬切。
- `ant/media.go:329-373`：`tool` 构造器新增可选 `disabled func() bool`。非nil 时 `btn.Disabled(disabled).DimDisabled(false)`；图标 `Opacity` 在 disabled 时返回0.25（否则0.65），`s.GroupHover(.85)` 仅在 `s.When(!disabled)` 时生效，仍共用原 `imagePreviewMotion`300ms Opacity 过渡。zoomOut disabled=`zoom<=1`，zoomIn disabled=`zoom>=50`；点击分别 `st.zoom.Set(imagePreviewNextZoom(...,false/true))`，旋转工具仍始终启用。按钮到边界执行 fn 后若自身 disabled→`closeBtn.Focus()`（`:359`），与 Round132 的焦点交接一致：antd 在 window 监听键盘，本地不能让被禁用的聚焦工具把焦点丢出 Dialog。Reset 仍置 zoom1/rotate0；保留其本地按钮与1:1。

### 141.3 验证

- 新增 `ant/uiux_image_zoom_motion_test.go:19::TestUIUXImagePreviewZoomControlsAndTransformMotion`（480×360 Light，两图红/蓝64×64，沿用 `newImagePreviewMotionTester`）：`:75 zoom-range-focused-opacity-and-pose` 初始 zoomOut.Disabled=true、zoomIn=false、32×32；禁用 zoomOut 峰值蓝151 vs 启用 zoomIn 199（25%/65%白）；第一次 Tab 到“下一个”，第二次 Tab 直接到“放大”（禁用“缩小”不进焦点）。初始红方块64×64共4096px；点放大后 `FrameRequested=true`，首帧4356、逐16ms面积 `5476→6400→7396→8464→8836→9216` 停帧，终态96×96/9216=4096×1.5²（至少3个严格中间帧），zoomOut解除禁用且图标峰值蓝151→180；点缩小回1经中间面积回4096、zoomOut禁用且焦点交给关闭按钮。`:179 ten-times-reaches-max-50` 连点放大第1–9次仍启用、第10次到 max 禁用（1×1.5^10夹取），zoomOut启用；max 禁用的 zoomIn 焦点交接到关闭按钮；点 Reset 动画回64×64、zoomOut重新禁用/zoomIn启用。`:228 rotate-and-reset-pose` 点旋转/重置均请求帧，旋转中段红方块包围盒宽度由64短暂增至最大>66（探针峰值约90）、300ms停稳回64×64；重置同样经中段展开后停稳。3子测全 PASS。
- 现有 `TestImagePreviewToolbar`、`TestUIUXImagePreviewControlTransitions`、`TestDisplay2ImageGroupSwitch` 及 Round132 的3个边界焦点子测全 PASS；完整 `go test ./ant -count=1` PASS。初跑完整 golden 仅 `display-13`（图片）与 `display-25`（图片预览开关）Light/Dark×Standard/Compact 共8张不同，其余1548不变。隔离候选 `.audit/r141-golden-new` vs 旧备份 `.audit/r141-golden-old`：diff 标准 24px（bbox x172..183/y311..312）、紧凑20px（bbox x187..196/y323..324），只在底部最左“缩小”减号；Light 图标纯像素 `#b4b4b4→#979797`（紧凑168→147），Dark `#686868→#2e2e2e`（紧凑81→37）以及抗锯齿4px，其他图片/文字/+/旋转/1:1/底板完全不变。仅删除白名单8张重跑完整 `TestControlScreenshots` PASS（1556）。探针 `ant/r141_image_zoom_probe_test.go` 已删，日志 `.audit/r141-*`。

### 141.4 仍保留 / 边界

- 本轮只改 Image preview 缩放范围/步进、zoomOut/zoomIn 禁用及焦点交接、预览图片 transform Pose300ms；不改切换/关闭背景 hover、工具栏布局/尺寸/图标图形、Reset 本地扩展、图片加载/源切换、pan/flip（本地未实现的 antd 其它操作）等。像素断言只是 Light standard 两图/纯色方块与标准初始/缩放帧；Dark/Compact 只在 golden 初始禁用图标上审核，HighContrast、旋转非方形图片/连续重叠点击、缩放中心不同等未另写大量像素测试。最大50由10次×1.5的离散规则验证（到顶后图片充满画布，不另以面积反推）；旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）仍保留，整体 goal 保持 active。

## 142. Round 134：普通 Modal 键盘打开聚焦面板并显示整面板焦点环（2026-12-27，goal round 134）

### 142.1 对照与缺口

- antd Modal 的键盘焦点目标不是关闭按钮：`@rc-component/dialog@1.10.0 es/Dialog/index.js:58-60,87-90` 在 visible 打开时调用 `focusDialogContent()`→`contentRef.current.focus()`；`es/Dialog/Content/Panel.js:111-127` 的该 DOM 节点是 `role=dialog`、`className` 含 `ant-modal`、`tabIndex=-1`。键盘打开后命中 antd `modal/style/index.js:107-110`：`.ant-modal:focus-visible { borderRadius: token.borderRadiusLG; ...genFocusOutline(token) }`（`style/index.js:60-63`：3px solid `colorPrimaryBorder` #91caff、offset1），即围**整个 520px 宽面板**（圆角8 LG）的一圈3px环。antd Confirm 不同：`ConfirmDialog.js:73-76` 默认 `autoFocusButton:'ok'`，`components/ConfirmOkBtn.js:28` 设 `autoFocus` 聚焦确定按钮；所以只应改普通 Modal。
- **旧探针**（520×420 Light，Column padding24 gap12；Button“打开对话框”Primary → Modal“确认操作”+一段正文）：Tab 聚焦触发按钮后 Enter 打开并等入场停稳，`role=dialog` 面板 bounds `{16,100,488,138.001}` 但 Focused=false；Focused 是 `role=button name="关闭"` bounds `{460,112,32,32}`，`91caff` 环 bbox `x456..495 / y108..147` 只围关闭按钮，整面板外沿 x36 的顶部 y96–98 只是背板灰 `#8b8b8b/#8a8a8a`，没有面板环。视觉上键盘打开只亮右上角32px小框，未对齐 antd 的整对话框环。

### 142.2 实现

- `ant/feedback.go:431-441` 在普通（`!cfg.confirm`）`modalElement` 的 `panel.Style(attrs...)` 后追加 `panel.TabStop(false).AutoFocus()`。MyGo `TabStop(false)` 是 HTML tabindex=-1 语义：Tab 会略过它、直接进内部控件；`AutoFocus` 在该层首次显示布局前调用 `panel.Focus()`，承接上次输入模态的 focus-visible 标志（键盘 Enter 打开则显示环，鼠标点击打开则不显示）。panel 沿用本地原有 `t.Radius+t.Space(.5)`=8 的圆角、主题 Focus 3px、默认 offset1 自动焦点环，因此无需另画伪环，正好得到 `.ant-modal:focus-visible` 的整面板外扩 offset1 几何。Confirm 分支不加 AutoFocus，保持其既有焦点行为（antd Confirm 默认 autoFocusButton ok 属独立范围，本轮未改也未另测）。

### 142.3 验证

- 新增 `ant/uiux_modal_focus_ring_test.go:23::TestUIUXModalPanelFocusRing`（520×420 Light，沿用旧探针 view）：`:91 keyboard-open-panel-focus` Tab 聚焦“打开对话框”后 Enter，等入场60帧内停稳；断言 `role=dialog` 的 AccessInfo Focused=true、bounds `{16,100,488,约138.001}`、无其他按钮同时 Focused；四边中点顶部 y96–98/底部 y239–241（bottom约238.001）/左 x12–14/右 x505–507 均纯 `#91caff`，环内间隔/外溢点不为环；全图 `91caff` bbox 必须 `x12..507 / y96..241`（面板 bounds 四周 -4..-2 与 +1..+3）。之后 Tab 三次依次聚焦 `关闭→取消→确定`（证明 panel 不进 Tab 顺序、不抢焦点），移走后旧面板环位置不再为 `#91caff`。`:146 mouse-open-no-focus-visible-ring` 鼠标点击打开：panel 仍按 rc-dialog 等价接收 Focused，但 focus-visible=false，在面板四边6个采样点均不出现 bluish 环（不误显键盘环）。2 子测全 PASS。
- 完整 `go test ./ant -count=1` PASS（既有 Modal 窄窗、长正文滚动、关闭动效等）；`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden 无变化：鼠标打开 Modal 的 golden 不出现焦点环）。临时探针 `ant/r142_modal_focus_probe_test.go` 已删，日志 `.audit/r142-*`；`@rc-component/dialog@1.10.0` 解包于 `.audit/rc-dialog-1.10.0`。

### 142.4 仍保留 / 边界

- 本轮只改普通非 confirm Modal 打开时的初始焦点目标/整面板 focus-visible 环（本地 Confirm 分支未动；Drawer、Image preview 等其它 DialogBase 调用方不走 Modal，也未动）。不改 Modal 的尺寸/标题/关闭按钮本身焦点环/入场缩放退场/业务按钮/键盘 Esc/遮罩关闭/API。像素断言仅 Light standard 默认宽520/窗口520×420、静态无关闭/自定义 footer 的普通 Modal；Dark/Compact/HighContrast、Confirm 的默认焦点、加载中/长正文/拖拽/多层 Modal 的初始焦点未另写像素测。旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变，整体 goal 保持 active。

## 143. Round 135：Confirm 键盘打开默认聚焦确定按钮（2026-12-27，goal round 135）

### 143.1 对照与缺口

- antd 6.7.2 `modal/ConfirmDialog.js:73-76`：`mergedAutoFocusButton = focusable?.autoFocusButton || autoFocusButton`，未指定时默认 **`'ok'`**；`modal/components/ConfirmOkBtn.js:28` 传 `autoFocus: autoFocusButton === 'ok'`（CancelBtn 同理只对 cancel 生效）。这与 Round134 的普通 Modal 面板初始焦点不同：`Modal.confirm` 默认把初始焦点交给确定按钮，打开后 Enter 即确认。本地 `ModalOption` 暂无 autoFocusButton 面，但应至少对齐默认。
- **旧探针**（520×420 Light，Column padding24 gap12；Button“打开确认”Primary → `ant.Confirm(open,"确定删除？",ConfirmContent("此操作不可撤销"))`；Confirm 默认宽416、无关闭按钮）：Tab 聚焦触发后 Enter 打开、等入场停稳；`role=dialog` panel bounds `{52,100,416,134.47754}` Focused=false；Focused= `role=button name="取消"` bounds `{306.47998,182.47754,64.76001,32}`（`91caff` 环 bbox `x302..374 / y178..217`）；“确定” bounds `{379.24,182.47754,64.76001,32}` Focused=false。原因是 footer 先创建取消，DialogBase 默认聚焦首个可聚焦控件；键盘打开后的 Enter 会触发取消而非确定，与 antd 默认相反。

### 143.2 实现

- `ant/feedback.go:535-544`：把原先匿名 `Button(cfg.okText, okOpts...)` 保存为 `okBtn`，仅 `if cfg.confirm { okBtn.AutoFocus() }`。它让 Confirm 层首次显示布局前聚焦确定按钮（优先级超过 DialogBase 默认聚焦的取消），主题自动焦点环随 FocusVisible 落在确定按钮的8px半径按钮上；普通 Modal 的 `!cfg.confirm` panel TabStop(false).AutoFocus（Round134）保持原样，因此两种对话框各按 antd 默认的初始焦点。点击/Enter 的 onOk 回调、关闭、危险色、宽度和 footer 顺序/布局均未改。

### 143.3 验证

- 新增 `ant/uiux_confirm_focus_test.go:24::TestUIUXConfirmDefaultOkFocus`（520×420 Light，Confirm 默认宽416；`ModalOnOk/OnCancel` 计数）：`:84 keyboard-opens-with-ok-focused` Tab 聚焦触发后 Enter 打开并停稳，断言 dialog.Focused=false、取消.Focused=false、确定.Focused=true、确定 bounds `{约379.24,182.478,约64.76,32}`；全图 `91caff` 焦点环 bbox 从旧取消侧 `x302..374` 移到 `x375..447 / y178..217`（确定按钮周围）；随后直接按 Enter，断言 onOk=1、onCancel=0、open 信号变 false（默认键盘确认语义落实）。`:115 mouse-open-focus-without-visible-ring` 鼠标点击打开后确定仍 Focused=true，但 focus-visible 不可见：确定按钮四边5个采样点均不出现 bluish 键盘环。2 子测全 PASS。
- 完整 `go test ./ant -count=1` PASS（含 Round134 普通 Modal 面板焦点/鼠标无环回归、既有 Confirm/Modal 功能测试）；`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden 无变化：鼠标打开 Confirm 不显键盘环）。临时探针 `ant/r143_confirm_focus_probe_test.go` 已删，日志 `.audit/r143-*`。

### 143.4 仍保留 / 边界

- 本轮只对齐本地 `ant.Confirm` 默认初始焦点/焦点环为 antd `autoFocusButton:'ok'`；未新增 autoFocusButton 选项（antd 可指定 'cancel'/null 的配置面仍是后续 API 扩展，不属本次默认对齐），未改 ConfirmDanger 以外各自定义 footer/无取消/仅确定、普通 Modal、Drawer、Image preview 或 Modal 入场退场/关闭/回调/API。像素断言只覆盖 Light standard、520×420 下默认 Confirm；Dark/Compact/HighContrast、ConfirmDanger、仅确定、长文/加载/多层对话框未另写像素测（默认 OK AutoFocus 同样作用于 Danger/无取消路径，但只功能回归）。旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变，整体 goal 保持 active。

> **后续更正（Round138 §146）：** 本条“未新增 autoFocusButton 选项”的缺口已关闭：新增 `ConfirmAutoFocusButton(ConfirmAutoFocusKind)`，支持 `ConfirmAutoFocusOk`（默认）/`Cancel`/`None`（对应 antd `'ok' / 'cancel' / null`）；实现与回归见 §146。

## 144. Round 136：Drawer 键盘打开先聚焦外层容器，Tab 后才显示关闭按钮焦点环（2026-12-27，goal round 136）

### 144.1 对照与缺口

- antd 6.7.2 Drawer 依赖 `@rc-component/drawer ~1.4.3`（audit 包 `package.json`）。`es/Drawer.js:12` 默认 `autoFocus = true`；`es/hooks/useFocusable.js:9-16` 的 effect 在 `open && autoFocus === true` 时执行 `getContainer()?.focus({preventScroll:true})`。`es/DrawerPopup.js:249-257` 的 `panelRef` 是 `tabIndex: -1` 的最外层 `.ant-drawer .ant-drawer-{placement}` div（`position: fixed; inset: 0; pointerEvents: none` 来自 antd `drawer/style/index.js:38-65`），**不是**关闭按钮，也不是 `role=dialog` 内容面板。所以 antd Drawer 的初始键盘焦点目标是覆盖视口的外层 tabindex=-1 容器；第一次 Tab 才进入内容中的可聚焦控件（默认关闭按钮）。
- antd `drawer/style/index.js` 全文件只有 import `genFocusStyle`（:2）及 `.ant-drawer-close` 的 `...genFocusStyle(token)`（:182，规则在 :145-183）；没有给外层 `.ant-drawer` 定义 `:focus-visible` 环。`style/index.js:9-20` 的 `resetComponent` 也未设 outline。可确认的是 antd 库内样式只给关闭按钮画自定义焦点环；**真实浏览器 UA 是否会给 fixed inset0 的外层画默认 outline 未在本轮实测**，不能据此断言浏览器中完全没有默认轮廓。本地明确不画外层自动环，是以 antd 库内样式证据为准的键盘视觉选择。
- **旧探针**（520×420 Light，Column padding24 gap12；Button“打开抽屉”Primary → `ant.Drawer(open,"抽屉标题",Paragraph("抽屉里的正文"))`，默认宽378）：Tab 聚焦触发后 Enter 打开并等入场停稳；`role=dialog` 内容面板 bounds `{142,0,378,420}` Focused=false；Focused 是 `role=button name="关闭"` bounds `{460,9.5,36,36}`，`#91caff` 环 bbox `x456..499 / y6..49` 立即亮起。随后 Tab 1–4 每次都仍聚焦关闭按钮。本地旧行为来自 `ui.DialogBase` 默认聚焦首个可聚焦控件，与 rc-drawer 先聚焦外层不同，且初始即把3px环画在关闭按钮上。

### 144.2 实现

- `ant/drawer.go:68-75`：在 `backdrop.Style(...)`（:61-67）之后追加 `backdrop.TabStop(false).FocusRing(false).AutoFocus()`（:75）。本地 backdrop 撑满视口，对应 rc-drawer 的最外层 fixed inset0 `.ant-drawer` 根：`TabStop(false)` 是 HTML tabindex=-1 语义，可接收 Focus/AutoFocus 但不进 Tab 顺序；`AutoFocus` 在该 Drawer 层首次显示布局前接走初始焦点（继承上次输入模态：键盘 Enter 打开显示可见性，鼠标点击打开 focus-visible=false），覆盖 DialogBase 原先对关闭按钮的默认聚焦；`FocusRing(false)` 让这层没有自动主题环，避免出现 antd 库内样式没有的外层环。
- 关闭按钮本身（`drawer.go:115-141` 的 ButtonBase、36×36 项目触达目标、圆角4、图标16、hover/active 配色和 200ms Colors）没有任何修改：它仍不在打开瞬间获焦，第一次 Tab 获焦时由 ButtonBase 原有主题 Focus 3px、offset1 自动环显示在按钮四周。Drawer 的宽378/宽度下限、贴右贴顶、300ms 遮罩与面板滑入/退场、标题/滚动正文、Escape/焦点陷阱、关闭后触发按钮焦点归还、公开 API 均不改。

### 144.3 验证

- 新增 `ant/uiux_drawer_focus_test.go:22::TestUIUXDrawerInitialContainerFocus`（520×420 Light，默认 Drawer 宽378；沿用旧探针 view），2 子测：
  - `:105 keyboard-open-container-focus-then-tab-close`：Tab 聚焦“打开抽屉”后 Enter、最多80帧等入场停稳；无障碍 Focused 节点为 `name=""`、bounds 恰 `{0,0,520,420}` 的外层，`role=dialog` 面板 `{142,0,378,420}` 与关闭按钮 `{460,9.5,36,36}` 均非焦点；扫描全图没有 `#91caff` 像素（初始无焦点环）。第一次 Tab 后关闭按钮 Focused=true、bounds 不变，全图 `#91caff` 环 bbox 为 `x456..499 / y6..49`（其3px主题环）；第二次 Tab 焦点仍留在关闭按钮（不再跑到页面后方）。随后 Escape 立即令 `open.Peek()==false`，等退场停稳后 `Focused("打开抽屉")==true`（焦点归还原触发按钮）。
  - `:144 mouse-open-no-visible-ring-then-tab-shows-close-ring`：`tt.Click("打开抽屉")` 打开等停稳后，同样由外层 `{0,0,520,420}` 接收焦点，dialog/关闭按钮均非焦点，全图无 `#91caff` 环；再按 Tab 后关闭按钮获焦并出现同一 `x456..499 / y6..49` 环。说明初始无环不仅因指针焦点不可见（外层本身也不自动画环），而关闭按钮的键盘环仍在 Tab 后出现。
- 完整 `go test ./ant -count=1` PASS（含 Round134 普通 Modal 面板焦点/Round135 Confirm 默认 OK 焦点、既有 Drawer 宽度下限/贴边/关闭按钮动效/300ms 滑入等）；`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden 无变化：静态打开路径与旧鼠标焦点视觉不冲突）。临时探针 `ant/r144_drawer_focus_probe_test.go` 已删，日志 `.audit/r144-*`，rc-drawer 解包 `.audit/rc-drawer-1.4.3`。

### 144.4 仍保留 / 边界

- 本轮只改默认 Drawer 打开时的初始焦点目标与外层不显示自动环；不改关闭按钮尺寸（项目 36×36 vs antd24 的既有可点性取舍仍保留）、标题内边距/图标图形/悬停/按下颜色、遮罩和面板动画、无关闭按钮/自定义正文控件/可调宽度/多层的完整键盘行为、Esc 关闭规则与回调、公开 API。像素断言只覆盖 Light standard 520×420、默认 Drawer 的初始帧/第一次 Tab 后关闭按钮环/Escape 归还；Dark/Compact/HighContrast、`DrawerClosable(false)`、窄宽/宽抽屉、正文内首尾可聚焦控件等未另写像素测（不改变既有布局/样式代码，整包与 golden 回归通过）。旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变，整体 goal 保持 active。

## 145. Round 137：Image preview 初始关闭焦点、键盘环与关闭归还缩略图焦点回归验证（2026-12-27，goal round 137）

### 145.1 对照与结论：现有实现一致，无生产缺口

- antd Image preview 依赖 `@rc-image 1.10.0`。`es/Preview/index.js:242-256` 在打开前记下 `triggerRef.current = document.activeElement`，并调用 `useLockFocus(focusTrap && open && portalRender, () => wrapperRef.current)`（:256）；它没有另写显式 `AutoFocus`。antd 6.7.2 使用的 `@rc-component/util 1.14.1` 中，`es/Dom/focus.js:105-124 syncFocus()` 若焦点位于被锁容器外，就取 `getFocusNodeList(lastElement)` 的 `focusableList[0]`（或上次焦点若还在列表里）；`getFocusNodeList`（:35-42）只收可聚焦后代/容器，wrapper 自身 `tabIndex:-1` 不入列。`Preview/index.js:313-325` 的 DOM 顺序先渲染 `CloseBtn`、再 PrevNext/Footer，`CloseBtn.js` 返回原生 `<button>`，因此打开时锁焦点会把焦点交给右上关闭按钮。**本地 DialogBase 默认聚焦首个可聚焦控件正好也是这个关闭按钮，无需改。**
- antd `image/style/index.js:191-210` 的 `singleBtn`（关闭、上一个、下一个）声明 `outline:0`、`border-radius:50%`、`transition all 300ms`，并在 `:209` `&:focus-visible: genFocusOutline(token)` 自绘主题3px offset1环；本地 `media.go:256-270` 关闭按钮是 32×32、radius16 ButtonBase，自动主题焦点环方向一致。rc-image 的关闭归还也已与本地 DialogBase 一致：`Preview/index.js:224-233 onVisibleChanged(!nextVisible)` 执行 `triggerRef.current?.focus?.()`，本地关闭退场后焦点回到打开它的缩略图。
- **本轮临时探针**（480×360 Light，`ant.ImageGroup(两张纯色图, ImageWidth(8))`，不传任何 size/theme 自定义）：Tab 聚焦 `PreviewLabel` 缩略图（`Focused=true`），Enter 打开并等停稳；`role=dialog` 内容面板 bounds `{208,148,64,64}` Focused=false；`role=button name="关闭"` bounds `{436,12,32,32}` Focused=true；全图 `#91caff` 环 bbox `x433..470 / y9..46`；Escape 后退场结束 `Focused("放大预览")==true`。未见需要改源码的偏差；本轮不再重改已对齐的 DialogBase/Image preview。

### 145.2 改动：仅补回归（无生产源码）

- 新增 `ant/uiux_image_preview_focus_return_test.go:22::TestUIUXImagePreviewFocusAndReturn`，沿用同一探针 view，专门锁定此前 TestUIUXImagePreviewBoundarySwitchDisabledFocus / ZoomMotion 没有覆盖的两条路径：初始焦点环几何，以及关闭退场后焦点归还。生产文件 `ant/media.go`、`ant/drawer.go`、`ant/feedback.go` 等本轮零改动，不改 API/布局/颜色/动画。

### 145.3 验证

- `:81 keyboard-open-close-ring-and-escape-return`：Tab 聚焦缩略图后 Enter、最多80帧入场停稳；关闭按钮 Focused=true、bounds `{436,12,32,32}`，dialog `{208,148,64,64}` 非焦点；全图 `#91caff` 环 bbox 恰为 `x433..470 / y9..46`。按 Escape 后退场停稳，`role=dialog` 不再存在且 `Focused("放大预览")==true`（归还打开它的缩略图）。
- `:105 mouse-open-no-keyboard-ring-and-close-return`：`tt.Click("放大预览")` 鼠标打开并停稳，关闭按钮仍 Focused=true、bounds 同前，但全图没有 `#91caff` 像素（指针打开不显示键盘焦点环）；再点击关闭、退场停稳，dialog 消失且焦点同样回到缩略图。2 子测 PASS。
- 完整 `go test ./ant -count=1` PASS；`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden 无变化，本轮无生产视觉改动）。临时探针 `ant/r145_image_focus_probe_test.go` 已删，日志 `.audit/r145-*`，对照包 `.audit/rc-image-1.10.0`、`.audit/rc-util-1.14.1`。

### 145.4 仍保留 / 边界

- 本轮只新增 Image preview 焦点/环/归还的回归保护，没有改变生产行为；像素断言仅 Light standard 480×360、默认两图组图与关闭按钮/初始帧，Dark/Compact/HighContrast、单图、纯键盘左/右切图到边界的焦点交接等由既有边界测试覆盖但未在本文件重复。关闭按钮的默认无环归还在真实浏览器 UA 层未实测，本题按本地 FocusVisible 语义与 antd `genFocusOutline` 规则对照。
- 同轮还审了 `@rc-component/drawer` 之后的 Notification 关闭按钮：antd `notification/style/notification.js:178-200` 给 22px 关闭按钮 `genFocusStyle`，半径/offset 与本地 ButtonBase 自动环一致，无需改；Image preview 无新增缺口。**Notification 列表 content 高度 `600ms + delay200ms` 容器过渡仍未做**：rc-notification `NotificationList/Content.js:16-32` 在共享 content 上设 height 并由 `NotificationList/index.js:160-167` 量测 totalHeight；本地 Notification 仍是每卡独立 `ui.Overlay` + absolute 定位，没有共享 list/content 节点，且 content 高度不直接决定可见卡位置（卡片 absolute + 300ms Position）。要补齐需跨层重构整个列表容器，本轮不冒险，仍保留在旧 backlog 中；Menu 几何、ghost 退场内容子树、ReduceMotion 等旧项也不变，整体 goal 保持 active。

## 146. Round 138：Confirm `autoFocusButton` 三态配置（2026-12-27，goal round 138）

### 146.1 对照与缺口

- antd 6.7.2 `modal/ConfirmDialog.js:73-76`：`mergedAutoFocusButton = base || base === null ? base : 'ok'`，所以未传等价 `'ok'`；显式 `null` 保留而不是回退 `'ok'`。`modal/components/ConfirmOkBtn.js:28` 设 `autoFocus: autoFocusButton === 'ok'`，`ConfirmCancelBtn.js:26-42` 仅在 `'cancel'` 时给取消按钮 `autoFocus`，取消按钮不显示时返回 null。`_util/ActionButton.js:31-45` 用 effect+setTimeout 对按钮 `focus({preventScroll:true})`。因此 'cancel' 聚焦取消按钮；null 两按钮都不跑 autoFocus，随后 `@rc-component/dialog@1.10.0 es/Dialog/index.js:58-61,87-90` 的 `focusDialogContent()` 在初次可见且活动元素在 wrapper 外时，把焦点放到 `tabIndex:-1` 的`.ant-modal`/role=dialog 面板（`es/Dialog/Content/Panel.js:124`）。**所以 null 的本地等价不是“什么也不做”，而是取消/确定都不抢焦、回到整块 Confirm 面板。**
- **旧实现（Round135 遗留）**：`ant/feedback.go` 的 Confirm footer 只有 `okBtn.AutoFocus()` 一条路；`ModalOption` 没有 antd `autoFocusButton` 的配置面，调用方无法让危险确认框默认聚焦“取消”（回车/空格先到取消），也无法选择 null 的面板初始焦点。Round137 补 Image preview 回归时仍保留这个 API 扩展缺口；本轮关闭。**不影响默认**：未传选项的 Confirm 仍默认聚焦确定（Round135 行为）。

### 146.2 实现

- `ant/feedback.go:262-273` 的 `modalConfig` 增 `autoFocusButton ConfirmAutoFocusKind`（零值同 Ok）。`:308-315` 新增导出枚举 `ConfirmAutoFocusKind`（`ConfirmAutoFocusOk = "ok"`、`ConfirmAutoFocusCancel = "cancel"`、`ConfirmAutoFocusNone = "none"`，None 对应 antd 的 null）；`:322-332` 新增 `ConfirmAutoFocusButton(kind ConfirmAutoFocusKind) ModalOption`，把 Cancel/None 写入 cfg，其余（零值、Ok、未知值）归一为 Ok。`:460` 的 panel 初始焦点条件扩大为 `!cfg.confirm || cfg.autoFocusButton == ConfirmAutoFocusNone`，让 Confirm+None 也走与普通 Modal 相同的 `panel.TabStop(false).AutoFocus()`（整面板 ring）。`:549-553` 仅在 Confirm 且 Cancel 时对 `cancelBtn.AutoFocus()`；`:579-581` 仅 Confirm 且未指定或 Ok 时对 `okBtn.AutoFocus()`。**普通 ant.Modal 忽略本选项**：非 confirm 始终走 panel 分支，footer 无按钮 AutoFocus；不改变其原有整面板初始焦点。
- 布局、按钮顺序（取消在前）、颜色、危险色、Confirm 无 closeBtn/宽度104、入场退场、Esc/遮罩、回调与默认行为均不改。`samples/feedback/demo.go:671-674` 的破坏性“删除项目”Confirm 现在传 `ConfirmAutoFocusButton(ConfirmAutoFocusCancel)`，演示用安全默认焦点；只影响运行时打开后的初始焦点，静态截图无变化。`api/ant.txt` 已用固定版本 apidiff 重新生成，仅新增导出符号（459246→459423 bytes），旧 API 签名无改动；docsite 新导出覆盖检查通过。

### 146.3 验证

- 新增 `ant/uiux_confirm_autofocus_button_test.go:22::TestUIUXConfirmAutoFocusButton`（520×420 Light，Confirm 默认宽416，ModalOnOk/OnCancel 计数，数据同 Round135）。5 个父/子场景全部 PASS：
  - `:96 cancel-focuses-cancel-and-enter-cancels`：`ConfirmAutoFocusCancel` 键盘打开停稳后唯一焦点是“取消”（Focused=true、bounds `{约306.48,182.478,约64.76,32}`），`#91caff` 环 bbox `x302..374 / y178..217`（在取消按钮上，不是确定）；直接 Enter 后 onCancel=1、onOk=0、open=false。
  - `:114 none-focuses-panel-then-tab-buttons`：`ConfirmAutoFocusNone` 打开后唯一焦点是 `role=dialog` 面板，bounds `{52,100,416,134.47754}`，取消/确定均非焦点；整面板主题环 bbox `x48..471 / y96..237`。第一次 Tab 聚焦取消按钮，环 bbox 移到 `302..374/178..217`；第二次 Tab 聚焦确定按钮，环 bbox `375..447/178..217`。对应 rc-dialog 面板 tabIndex=-1 接收初始焦点、不占 Tab 顺序，Tab 再走 footer 按钮的语义。
  - `:141 explicit-ok-keeps-enter-confirm`：显式 `ConfirmAutoFocusOk` 仍只聚焦确定，环 bbox `375..447/178..217`，Enter→onOk=1、onCancel=0、open=false。
  - `:156 ordinary-modal-ignores-confirm-option`：普通 `ant.Modal` 即使传 `ConfirmAutoFocusButton(ConfirmAutoFocusCancel)`，打开后仍是 `role=dialog` 面板 `{16,100,488,138.001}` 唯一焦点，整面板环 bbox `12..507/96..241`（与 Round134 一致），没有被“取消”夺焦。
  - `:184 mouse-open-keeps-focus-without-visible-ring`（cancel/none 两子例）：鼠标点击打开后 Cancel 仍聚焦取消按钮、None 仍聚焦面板，但全图无 `#91caff` 像素（指针触发不显示键盘焦点环）。
- 完整 `go test ./ant -count=1` PASS；`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden 无变化：示例改的是打开后的键盘焦点，静态截图看不出）。`go test ./tools/docsite -run '^TestSamplesCoverExportedAPI$' -count=1` PASS。临时探针 `ant/r147_confirm_autofocus_probe_test.go` 已删（另有 `ant/r146_drawer_closable_probe_test.go` 也已删），日志 `.audit/r147-*`。

### 146.4 仍保留 / 边界

- 本轮新增三态选项与 Confirm 分支，不改普通 Modal 的 API 语义，不增加 antd 其余 Modal.confirm 配置（okType/okButtonProps/cancelButtonProps、完整自定义 footer 等仍未移植）；`ConfirmAutoFocusCancel` 与无取消按钮（`ModalShowCancel(false)`）同传时取消按钮不存在，不注册其 AutoFocus，当时实现仅剩的确定会由 DialogBase 默认接收焦点（**该边界推断有误：Round139 §147 已更正为应按 antd 回退整面板并修复**）。零值/未知值按默认 Ok 处理，属宽容归一而非新增 API 枚举扩展。
- 像素与环断言仅 Light standard、520×420、默认 Confirm 宽度/内容、两按钮；Dark/Compact/HighContrast、ConfirmDanger 与 none/cancel 的组合、长文/多层等未另写像素断言（Danger/宽度布局未改）。API 基线是固定版本 apidiff 生成，README/docsite API 页由随后全仓/门禁校验。旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变，整体 goal 保持 active。

## 147. Round 139：Confirm 指定 Cancel 但取消按钮被隐藏时的初始焦点修正（2026-12-27，goal round 139）

### 147.1 对照与更正

- antd 6.7.2 `modal/ConfirmDialog.js:72`：`mergedOkCancel = okCancel ?? type === 'confirm'`。`modal/components/ConfirmCancelBtn.js:19,27,30` 在 `mergedOkCancel` 为假时整枚按钮返回 `null`（只有存在时才看 `autoFocusButton === 'cancel'`）；`ConfirmOkBtn.js:28` 的 `autoFocus` 只在 `autoFocusButton === 'ok'` 时为 true。所以 `autoFocusButton:'cancel'` 但 `okCancel:false` 隐藏取消按钮时，**两个按钮都没有 autoFocus**；`@rc-component/dialog@1.10.0 es/Dialog/index.js:58-61,87-90` 的 `focusDialogContent()` 此时仍看到活动焦点在 wrapper 外，会把初始焦点放到 `tabIndex:-1` 的 `.ant-modal`/role=dialog 面板，而不是把“确定”当后备按钮。
- Round138 §146.4 曾推断“仅剩的确定会由 DialogBase 默认接收焦点（antd 同样以是否存在该按钮为准）”，这个边界判断有误：本地 Round138 的条件只有 `!confirm || autoFocusButton==None` 才让 panel AutoFocus，`Cancel + ModalShowCancel(false)` 因而 skipped cancelBtn.AutoFocus、skipped okBtn.AutoFocus，最后被 DialogBase 默认聚焦“确定”。本轮对其修正。`ConfirmAutoFocusButton` 的 godoc 也补上“Cancel 同时隐藏取消按钮时回退整块面板”，不改 Round138 已新增的公开符号/API 基线。

### 147.2 实现

- `ant/feedback.go:462-464` 把 panel 初始焦点条件扩为：

  ```go
  focusPanel := !cfg.confirm || cfg.autoFocusButton == ConfirmAutoFocusNone ||
      (cfg.autoFocusButton == ConfirmAutoFocusCancel && !cfg.showCancel)
  ```

  同文件 `:473-480` 在条件内说明：`ConfirmCancelBtn.js:26-30` 当 `showCancel=false` 返回 null、`ConfirmOkBtn` 仅在 Ok 时 autoFocus，故同样由 rc-dialog 聚焦整块面板。`ant/feedback.go:317-324` 的 `ConfirmAutoFocusButton` godoc 同步声明隐藏取消按钮的回退；没有新导出、无需重生 API 基线。除这个分支外：取消可见时 Cancel 仍聚焦取消；Ok/默认仍聚焦确定；None/普通 Modal 路径不变；布局/回调/动画均未改。

### 147.3 验证

- `ant/uiux_confirm_autofocus_button_test.go:22::TestUIUXConfirmAutoFocusButton` 扩展为 6 个子测组（mouse 组另有 cancel/none 两个子测），全部 PASS。新增 `:184 cancel-target-missing-falls-back-to-panel`：520×420 Light，`Confirm("确定删除？", ConfirmContent("此操作不可撤销"), ModalShowCancel(false), ConfirmAutoFocusButton(ConfirmAutoFocusCancel))`；键盘 Tab 到触发按钮后 Enter，入场停稳，唯一焦点为 `role=dialog` 面板 `{52,100,416,134.47754}`（非候选按钮）；整面板 `#91caff` 环 bbox `x48..471 / y96..237`；“取消”按钮不存在。下一次 Tab 直接聚焦唯一“确定” `{379.24,182.478,64.76,32}`，环 bbox `x375..447 / y178..217`；Enter 后 onOk=1、onCancel=0、open=false。原先 Round138 的 cancel/none/explicit-ok/ordinary-modal/mouse 回归均仍通过。
- **修复前临时探针**（同一 view）：打开后 dialog `{52,100,416,134.47754}` Focused=false、“确定” `{379.24,182.478,64.76,32}` Focused=true，`#91caff` 环 bbox `x375..447 / y178..217`；Tab 后仍只聚焦确定（用户无法通过初始焦点看到取消按钮已隐藏的面板语义）。修复后见上段。完整 `go test ./ant -count=1` PASS；`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden 无变化）。临时探针 `ant/r148_confirm_nocancel_probe_test.go` 已删，日志 `.audit/r148-*`。

### 147.4 仍保留 / 边界

- 本轮只修 `ConfirmAutoFocusCancel + ModalShowCancel(false)` 的初始焦点回退，不改变其它三态结果、默认 Confirm 的 OK 焦点、普通 Modal 的整面板焦点、公开 API/示例/API 基线、宽度/布局/颜色/动效/回调。像素与环断言只覆盖 Light standard 520×420 默认 Confirm 内容；Dark/Compact/HighContrast、ConfirmDanger、ConfirmAutoFocusNone+隐藏取消、长文/多层、鼠标打开此隐藏取消组合未另写像素测。旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变，整体 goal 保持 active。

## 148. Round 140：Confirm 类型图标 `ConfirmType`（info / success / error / warning）（2026-12-27，goal round 140）

### 148.1 对照与缺口

- antd 6.7.2 `modal/ConfirmDialog.js:53-69` 按 `type` 选默认 Filled 图标：`'info'`→InfoCircleFilled、`'success'`→CheckCircleFilled、`'error'`→CloseCircleFilled，其余（`'warning'`/`'confirm'`）→ExclamationCircleFilled；`modal/confirm.js:129-153` 的 warning/info/success/error/confirm 静态封装分别传对应 type。`modal/style/confirm.js:84-94` 给 `body > icon` 按语义上色：error→colorError、warning/confirm→colorWarning、info→colorInfo、success→colorSuccess（默认 theme colorInfo 与 primary/Accent 同值）。antd 图标 22px（fontHeight），有标题时与24px标题行居中对齐。
- **旧本地缺口**：`ant.Confirm` 固定 `alertGlyph(StatusWarning, alertColor(t, StatusWarning), t.Space(5.5))`（warning 色感叹号圆），没有选择类型的 API；因此 Modal.info/success/error 那三种常见确认框的语义图标和颜色全部缺失，调用方即使写“发布成功”“确认删除结果”也只能用 warning。现有 `alertGlyph` 已支持 StatusInfo/Success/Error/Warning 四种 Filled 圆图标（Alert 在用），故本轮复用，不另画图标/不引入新资源。

### 148.2 实现

- `ant/feedback.go:272` 的 `modalConfig` 增 `confirmType Status`（零值同 Warning）。`:310-314` 新增导出选项：

  ```go
  func ConfirmType(typ Status) ModalOption { ... c.confirmType = typ }
  ```

  godoc 明确只作用于 `ant.Confirm`，普通 Modal 忽略。`:317-325` 私有 `confirmGlyphType` 把 StatusInfo/Success/Warning/Error 保留、零值/未知值回退 `StatusWarning`，避免落入 `alertGlyph` 的 default（info）分支。`:515-516` 的 Confirm badge 改为 `glyphType := confirmGlyphType(cfg.confirmType); alertGlyph(glyphType, alertColor(t, glyphType), t.Space(5.5))`：Info 用 Accent/Primary（antd colorInfo 同向）、Success/Warning/Error 分别主题 Success/Warning/Error。22px 图标、24px 标题行对齐、布局/间距/按钮/危险色/焦点/动效/回调均未改。
- `samples/feedback/demo.go:671-674` 的破坏性“删除项目”示例在 ConfirmDanger + Cancel 焦点基础上改用 `ConfirmType(ant.StatusError)`，演示红叉 Error 语义图标（只影响打开态；其 golden 确实如预期变化，见 §148.3）。`api/ant.txt` 固定版本 apidiff 重生成：459423→459481 bytes，对比上轮基线只新增 `ConfirmType` 一个导出、无 Incompatible；docsite 新导出覆盖检查通过（示例已调用）。

### 148.3 验证

- 新增 `ant/uiux_confirm_type_test.go:22::TestUIUXConfirmType`（900×600 Light，`ant.Confirm("删除项目", ConfirmContent("此操作不可撤销，是否继续？"), ConfirmType(...))`，等300ms+停稳）：info/success/error/warning 四子测 PASS。沿用 FB-03 图标左缘采样点 `(title.X-29, title.Y+title.H/2)`，四种类型分别为对应主题语义色（Info/Success/Error/Warning）±14内；非 Warning 截图均与默认不同，显式 Warning 与默认逐字节相同；四类标题位置仍≈(300,120)，未移动布局。`:80 zero-and-unknown-fall-back-to-warning`：零值 `Status("")` 与未知 `Status("bogus")` 截图也都与默认逐字节相同。`TestUIUXConfirmDefaults`、`TestConfirmContentAndDanger` 等既有 Confirm 测试仍 PASS。
- **golden 预期变化**：首次完整 `TestControlScreenshots` 只报 `feedback-19-{light,dark}-{standard,compact}.png` 4张（“确认对话”示例打开态含 Confirm 图标）。隔离重渲染到 `.audit/r149-golden-new`，旧图备份 `.audit/r149-golden-old`，Pillow 对比：标准档 4套 diff 仅408像素、bbox `(136,121,158,143)`（22×22图标）；紧凑档232像素、bbox `(182,91,199,107)`；旧 Warning 金主色 Light(250,173,20)/Dark(216,150,20)，新 Error 红主色(255,77,79)/(220,68,70)，布局/文字/按钮均无变化。确认后仅白名单删除这4张旧基线并重跑完整 `go test ./samples -run '^TestControlScreenshots$' -count=1`，1556张全部 PASS。完整 `go test ./ant -count=1` 亦 PASS；临时误写 samples\.audit 目录已清理、最终 `.audit/r149-*` 留证。

### 148.4 仍保留 / 边界

- 本轮只新增 Confirm 左侧图标类型选项及示例/基线；未新增 antd Modal.info/success/error/warning 的独立构造函数，不实现自定义 `icon` 节点（隐藏默认图标已由 Round141 §149 的 `ConfirmShowIcon(false)` 补齐），也不改普通 Modal 的 header/close 图标、其他 Modal.confirm 配置（okType/okButtonProps/cancelButtonProps/完整自定义 footer 仍未移植）。普通 Modal 传入 ConfirmType 被忽略。像素颜色断言仅 Light standard 900×600 的四种类型；4套 golden 只覆盖示例使用的 Error 类型，Dark/Compact/HighContrast 的 Info/Success/Warning 组合未逐类型像素测（颜色来自已主题化的同一 alertGlyph/alertColor 路径）。旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变，整体 goal 保持 active。

## 149. Round 141：Confirm 隐藏图标选项 `ConfirmShowIcon`（2026-12-27，goal round 141）

### 149.1 对照与缺口

- antd 6.7.2 `modal/ConfirmDialog.js:53-70` 在 `icon === undefined` 时按 ConfirmType 选默认 Filled 图标；`:55` 明确支持 `icon: null/false` 隐藏该默认图标，`:101-110` 用 `hasIcon=isReactRenderable(mergedIcon)` 决定 body 的 `-no-icon` 类。`modal/style/confirm.js:56-58` 无图标时 `paragraph` 的 maxWidth 从“扣除图标+间距”改为100%，父 flex 只剩 paragraph（flex:auto）占满；图标22px与 margin 12px 一起消失，标题/正文回到内容左缘，footer 按钮不变。本地 `ant.Confirm` 原先无条件创建22px badge，`title.X` 默认约300（900宽）；没有隐藏图标的选项，无法做 antd 支持的无图标确认框。

### 149.2 实现

- `ant/feedback.go:273` 的 `modalConfig` 增 `confirmShowIcon bool`（Confirm 构造器 `:1765` 初始化 true）；`:316-322` 新增导出 `ConfirmShowIcon(b bool) ModalOption`。`:518-530` 用 `if cfg.confirmShowIcon` 包住原22px badge（类型 glyph/颜色/22px位置不变）；隐藏时 Row 不再有 badge 前子项，`Gap(t.Space(3))`=12 随之不占、`para` 仍 `Grow(1)`，标题/正文从内容左缘起。没有新增自定义图标/其它控件/颜色/间距常量；普通 ant.Modal 忽略该选项（非 confirm 分支不读它）。默认 true（未传）保持原图，`ConfirmType` 与 `ConfirmAutoFocusButton` 仍作用于 title/按钮路径。
- `samples/feedback/demo.go:672` 的删除 Confirm 显式传 `ConfirmShowIcon(true)`（保留 Error 图标、无截图变化、覆盖 docsite 新导出调用）。`api/ant.txt` 固定版本 apidiff 重生成：459481→459545 bytes，对比上轮基线只新增 `ConfirmShowIcon` 导出、无 Incompatible；docsite 覆盖检查通过。

### 149.3 验证

- 新增 `ant/uiux_confirm_show_icon_test.go:19::TestUIUXConfirmShowIcon`（900×600 Light，Confirm 标题“删除项目”+正文，300ms 等停稳），2子测 PASS：
  - `:44 explicit-true-equals-default`：`ConfirmShowIcon(true)` 的全图 Pix 与不传默认逐字节一致，证明默认/显式显示路径零变化。
  - `:52 false-removes-icon-and-reclaims-icon-gap`：`ConfirmShowIcon(false)` 后标题 rect x=266，默认 x=300，实测左移34px（清晰等于22px图标+12px gap），y 不变；正文仍与标题左对齐；默认旧 badge 采样点不再出现 Warning 金色；确定按钮文本 rect 与默认完全相同、默认仍 Focused 在“确定”；整图与默认不同。`TestUIUXConfirmType`、`TestUIUXConfirmDefaults` 等既有测试仍 PASS。
- 完整 `go test ./ant -count=1` PASS；`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden 无变化：默认图标仍显示，示例显式传 true 只用于覆盖）。`go test ./tools/docsite -run '^TestSamplesCoverExportedAPI$' -count=1` PASS。旧→新基线对比只出现 `ConfirmShowIcon: added`。无临时探针文件；日志 `.audit/r150-*`。

### 149.4 仍保留 / 边界

- 本轮只新增隐藏默认 Confirm 图标的开关；不改默认 `ConfirmShowIcon(true)`、`ConfirmType` 四类 glyph/颜色、自定义 `icon` ReactNode/任意元素节点（本地未支持）、antd `Modal.info/success/error/warning` 独立构造函数、普通 Modal 图标/关闭按钮、其他 confirm 配置、宽度/按钮/焦点/回调/动效。`ConfirmShowIcon(false)` 只改变正文布局（预期左移34px），按钮/危险色仍保留。像素断言只覆盖 Light standard 900×600 的一行标题+正文+两按钮；Dark/Compact/HighContrast、无正文/无取消按钮/长文/ConfirmDanger+隐藏图标组合未逐像素测；golden 静态图仍显示图标，不覆盖隐藏态。旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变，整体 goal 保持 active。

## 150. Round 142：Slider/RangeSlider 值气泡贴窗口顶部时自动翻转到手柄下方（2026-12-27，goal round 142）

### 150.1 对照与缺口

- antd 6.7.2 `slider/index.js:72-80,171-182,195-204` 把值气泡交给 `slider/SliderTooltip.js`，后者 `:32-37` 直接渲染 antd `Tooltip`；`tooltip/index.js:39-43` 默认 `placement='top'` 且 **`autoAdjustOverflow = true`**，Tooltip/rc-trigger 在目标上方空间不足时会自动翻到另一侧。本地值气泡由 `ant/slider.go::sliderValueBubble` 在 DrawOver 中固定画在手柄上方 `attachTop-gap-bh`（无边界检测）；旧台账(§9 P2)已把它记为“贴顶可能裁剪”的接受边界。
- **旧探针**（480×140 Light，Column 无 padding，单 Slider Width360/值30，RangeSlider Width400/值20..60）：窗口根部 rect 都是 `{Y:0,H:20}`。Tab 后单 Slider `音量` Focused=true，`btnUXDarkPixels` 上方区域0、下方区域0，仅手柄光环区有80个暗像素——反色气泡完全越过窗口顶部被裁掉，当前值不可见。RangeSlider Tab 聚焦子柄 `范围 minimum` bounds `{76,0,20,20}`，其上/下方深色气泡像素同样均为0。说明这是一个真实可见的键盘反馈缺口，而不是仅“可能”的猜测。

### 150.2 实现

- `ant/slider.go:104-114` 的 `sliderValueBubble` 增加 `attachBottom` 参数（与 `attachTop` 均为窗口坐标）：先按原公式画在手柄上方，若计算出的 `b.Y < 0` 就改为 `b.Y = attachBottom + gap`，即翻到手柄下方并保持相同8px gap。`ant/slider.go:266` 单选 Slider 传 `cy-size/2, cy+size/2`，`:641`（低柄）和 `:644`（高柄）的 RangeSlider 传 `cy-szAt(a)/2, cy+szAt(a)/2`，因此悬停/拖动/键盘聚焦的现有触发条件完全不变，只有窗口顶部空间不足时位置翻转。气泡尺寸/反色底/反色文字/8px间距/圆角/无箭头均不改，无新 API，无新增颜色/间距常量。

### 150.3 验证

- 新增 `ant/uiux_slider_bubble_flip_test.go:20::TestUIUXSliderValueBubbleFlipsAtWindowTop`（480×140 Light，Column 无 padding，窗口顶部，等过渡停稳），2子测 PASS：
  - `:52 single-slider-at-window-top`：聚焦前 below=0；Tab 聚焦 `音量` 后 `btnUXDarkPixels` 在手柄下方区域得到877个暗像素（>阈值300），探针实测气泡暗部 bbox `x94..125 / y30..54`（旧态下方0=被裁掉）。翻到下方后气泡在手柄下方可见，未再顶到窗口。
  - `:69 range-slider-at-window-top`：Tab 聚焦 RangeSlider 的低值子柄，以该 Focused 子柄中心为 x；下方深色像素881（>300），探针 bbox `x67..98 / y30..54`（旧态0）。单、双滑块均走相同的 `sliderValueBubble` 翻转路径。
- 既有 `TestUIUXSliderValueBubbleHoverFocus`（padding10，在上方有空间时仍断言上方气泡出现）、`TestUIUXRangeSliderValueBubbleAndActiveKnob`、`TestUIUXSliderKeyboardFocusVisible`、`TestUIUXRangeSliderKeyboardFocusVisible`、`TestUIUXSliderHandleActiveHaloCSSEase` 全部 PASS。完整 `go test ./ant -count=1` PASS；`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden 无变化：静态截图不显示悬停/聚焦气泡）。临时探针 `ant/r151_slider_bubble_probe_test.go` 已删，日志 `.audit/r151-*`。

### 150.4 仍保留 / 边界

- 本轮只处理值气泡在**窗口顶部**空间不足时的垂直翻转；不处理横向窗口左右溢出、同时顶/底都溢出的最优选择、父级 ScrollView/裁切容器的局部溢出，也不实现 antd 的整枚 Tooltip/箭头/自适应边距或自定义 tipFormatter。气泡尺寸/颜色/文字、显示触发条件（手柄 hover/按下/FocusVisible）、标注/滑轨/手柄/焦点环、键盘/鼠标语义/API 均不变。像素断言只覆盖 Light standard 的两个贴顶场景（单 Slider 值30、RangeSlider 低柄值20）；Dark/Compact/HighContrast、高柄贴顶翻转、拖动中由上方变下方、横向贴边等未逐像素测；旧台账的贴顶边界已更新为“窗口顶部已补，其它裁剪仍保留”。旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变，整体 goal 保持 active。

> **后续（Round143 §151）：** 本条“不处理横向窗口左右溢出”的边界已在下一轮补齐：`sliderValueBubble` 以窗口内容宽度把气泡 X 夹入 `[0, width]`，单/双柄与运行时缩窗均有回归；其它未列出的边界（父容器局部裁切、同时顶/底溢出等）仍保留。

## 151. Round 143：Slider/RangeSlider 值气泡左右边界的水平夹取（2026-12-27，goal round 143）

### 151.1 对照与缺口

- antd Tooltip 默认 `autoAdjustOverflow=true`（`tooltip/index.js:39-43`），`_util/placements.js:13-35` 对 top placement 给的是数值 `shiftX`（= arrowOffset*2+arrowWidth）与 `adjustY=true`；`@rc-component/trigger@3.10.1 es/hooks/useAlign.js:414-428` 在弹层左/右缘超出 `visibleRegionArea` 时调整 `nextOffsetX`，把弹层夹回可视区。SliderTooltip 复用 antd Tooltip。Round142 已解决窗口顶部垂直翻转，但 `sliderValueBubble` 仍以 `b.X=cx-bw/2` 无约束定位，在窗口左右边缘会被裁掉。
- **旧探针**（480×140 Light，Column `Padding(40,0,0,0)` 留足以让气泡在上方，Slider Width Fill=480，root rect `{X:0,Y:40,W:480,H:20}`）：键盘聚焦后值0气泡深色 bbox `x0..16`（17px，触左缘被裁）、值50居中 `x224..255`（32px）、值100 `x456..479`（24px，触右缘被裁）。**修复后同一探针**：值0 `x0..23`（24px完整）、值50 保持 `224..255`、值100 `x441..479`（39px完整）。左右气泡从贴边变窄恢复为完整宽度。

### 151.2 实现

- `ant/slider.go:106-120` 的 `sliderValueBubble(p,t,text,cx,attachTop,attachBottom,viewportWidth)` 在垂直翻转之后增加水平夹取：`if b.X+bw > viewportWidth { b.X = viewportWidth - bw }`，再 `if b.X < 0 { b.X = 0 }`（窗口比气泡还窄时贴左，不产生负 X）。普通居中位置不变，不改气泡尺寸/圆角/颜色/文字/间距或垂直逻辑。
- 窗口宽度取自 MyGo `Context.Size()` 的当前内容尺寸（DIP，resize/zoom 会更新）：`antSlider` 在 `:133` 捕获 `win := c.Size()`，单柄调用 `:275` 传 `win.Peek().Width`；`rangeSliderTrack` 在 `:506` 捕获 `ui.Current().Size()`，Range 低/高柄调用 `:651/:654` 各自传当前宽度。每帧绘制读 `Peek` 当前值，不改窗口尺寸/DPI 语义；Tester.Resize 回归验证缩窗后会重画并按新宽度重新夹取。

### 151.3 验证

- 新增 `ant/uiux_slider_bubble_horizontal_clamp_test.go:21::TestUIUXSliderValueBubbleClampsHorizontally`（480×140 Light，顶部留白40，Slider Width Fill=480，数值范围10..99 的两位数同宽主题），全部 PASS：
  - `:73 left-edge-value-10` / `:73 right-edge-value-99`：以中间值54为完整宽度基准（暗部宽31，bbox `222..252`）；值10与99修复后暗部宽都为31（bbox `0..30`、`449..479`），与基准差≤2，且不越出0..479。旧实现会因边缘裁切比基准窄约10px（见旧探针0/100）。
  - `:85 range-slider-both-handles-inside-window`：RangeSlider 值10..99、Tab聚焦低柄与再次Tab到高柄，两柄气泡宽度都与单滑块完整基准31一致（±2），左右均完整收进窗口。
  - `:111 resize-reclamps-bubble-to-new-window`：值99在480宽气泡完整；`tt.Resize(420,140)` 后重新布局并绘制，气泡仍完整宽31且全部落在 `0..419` 内（未用旧宽度留下越界）。
- 既有 `TestUIUXSliderValueBubbleFlipsAtWindowTop`（顶部翻转）、`…HoverFocus`（上方气泡）、`…RangeSliderValueBubbleAndActiveKnob`、Slider/RangeSlider 键盘焦点测试全 PASS。完整 `go test ./ant -count=1` PASS；`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden 无变化：静态无悬停/焦点）。临时探针 `ant/r152_slider_bubble_x_probe_test.go` 已删，日志 `.audit/r152-*`。

### 151.4 仍保留 / 边界

- 本轮只补 Slider/RangeSlider 值气泡相对**窗口内容边界**的水平夹取；不处理父级 ScrollView/裁切容器的局部溢出、顶/底同时溢出的最优选择、Tooltip的箭头/边距/完整 DOM 传感器与自定义 tipFormatter，也不改变气泡内容或显示触发条件。窗口宽度用 `win.Peek().Width` 在绘制时读取；Tester.Resize 已覆盖480→420，但多显示器缩放/zoom 变更等未另测。若窗口本身比气泡更窄，当前策略是贴左（右侧仍可能超出）。像素断言仅 Light standard、两位数区间10..99的单/双 Slider，不逐测 Dark/Compact/HighContrast、负值/长数字/三位的极端文本或拖动中跨越边界的动画；旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变，整体 goal 保持 active。

> **后续（Round144 §152）：** 值气泡现已补反色三角箭头；仍不复刻 antd 完整圆角箭头/整枚 Tooltip 的边距与 DOM 传感器。

## 152. Round 144：Slider/RangeSlider 值气泡补 Tooltip 箭头（2026-12-27，goal round 144）

### 152.1 对照与缺口

- antd 6.7.2 `tooltip/index.js:78-79,178` 把 `useMergedArrow` 的结果传给 `showArrow`；`tooltip/hook/useMergedArrow.js:2-13` 的 `show` 在 `arrow`/context arrow 都未指定时默认 **true**。`slider/SliderTooltip.js:32-37` 直接渲染 Tooltip 且未传 `arrow:false`，Slider 的 `tooltipProps` 默认也不含该关闭项；因此 antd Slider 值气泡默认有箭头。仓库既有 `Tooltip` 已在 `ant/overlay.go:84-120` 用 DrawOver 画 12×5 的三角箭头，但 `sliderValueBubble` 此前只有反色圆角矩形和文字，Round143 §151.4 也把箭头列为未做边界。
- **旧探针**（480×140 Light；Column `Padding(40,0,0,0)`，Slider Width Fill=480，NumberRange(10,99)，值54；Tab 聚焦后 root `{X:0,Y:40,W:480,H:20}`）：活动手柄 x=237，气泡暗色本体到 y35，手柄从 y44 起，**y36..43 完全为空**，没有指向手柄的箭头。查看 `.audit/r153-slider-arrow-probe-before.log`。

### 152.2 实现

- `ant/slider.go:107` 的 `sliderValueBubble` 保留全部既有定位/配色/文字；`:113` 记下 `flipped := b.Y < 0`。水平夹取完成、气泡本体绘制后，`:127` 按仓库 Tooltip 同口径取 `half=6, arrow=5`，`:128` 以 `clampF(cx, b.X+half+2, b.X+bw-half-2)` 取箭头中心，避免边缘夹取后的箭头伸出气泡或被窗口裁掉。
- `:131-135` 用反色 fill 画三角：正常在上方时底边在气泡下缘内侧、尖端向下 5px；顶部翻转到下方时底边在气泡上缘内侧、尖端向上指向手柄。箭头先于文字绘制、无命中/布局占位、不改变气泡尺寸、圆角、颜色、文字、显示条件或公开 API；所有单 Slider 与 RangeSlider 低/高柄调用共用同一实现。
- **同一探针修复后**：正常态 y36..39 出现暗部，逐行宽度 `8→6→3→1`，中心均 x=237，尖端到手柄上缘仍留 4px；贴顶翻转态（无 padding，root y0..20）在气泡 y24 之前出现 y19..23 的 `1→3→5→7→9`，从指向手柄的尖端向气泡底边张开。查看 `.audit/r153-slider-arrow-probe-after.log`。

### 152.3 验证

- 新增 `ant/uiux_slider_bubble_arrow_test.go:77::TestUIUXSliderValueBubbleArrow`，叶子子测全 PASS：
  - `:107 single-slider-arrow-points-down-at-handle`：居中值54正常态下方箭头3–6行、向手柄收窄、中心对齐 x=237。
  - `:128 range-slider-clamped-edges-keep-down-arrows-inside-bubble`（`:141` 低端10 / 高端99）：两个被窗口左右夹取的气泡都有朝下箭头，暗像素全部留在气泡 bbox 内，未越窗或伸出圆角矩形。
  - `:163 flipped-bubble-at-window-top-arrow-points-up`：窗口顶部翻转后箭头上指，宽度向下递增且中心对齐手柄。
  - `sliderArrowDarkRows`/`checkSliderArrowTail`/`checkSliderArrowCentered` 用既有 RGB<120 反色阈值与逐行宽度/中心断言；旧实现箭头尾部无暗像素，必失败。
- 既有 `TestUIUXRangeSliderKeyboardFocusVisible` 的 y+3 旧注释称“气泡只在上方”：该视图顶留白只有 `Space(6)=24px`，Round142 后低柄气泡本已翻到下方（顶端 y48），新箭头从下方气泡顶伸入 y+3 间隙。现将 `ant/uiux_button_test.go:263-272` 的断言改为允许背景或反色暗像素，仍拒绝原生浅蓝焦点环；没有放宽到任意非背景色。
- 新箭头4个叶子子测、既有 Slider/RangeSlider 顶部翻转、水平夹取、气泡显隐/活动柄、键盘焦点、halo 过渡均 PASS；完整 `go test ./ant -count=1` PASS，`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden 无变化：静态图不显示悬停/聚焦气泡）。临时探针 `ant/r153_slider_arrow_probe_test.go` 已删，日志 `.audit/r153-*`。

### 152.4 仍保留 / 边界

- 本轮只给 Slider/RangeSlider 值气泡补了箭头且沿用本地 Tooltip 的 **12×5 等腰三角形**与反色填充；antd `theme/themes/seed.js:56` 的 `sizePopupArrow=16` 是带圆角的箭头，本地未复刻其圆角/描边/阴影，也不实现完整 Tooltip 的边距/DOM 传感器/自定义 tipFormatter 或其它浮层箭头。无箭头淡入/独立过渡；像素断言仅 Light standard、两位数 10..99、键盘聚焦的居中/贴顶翻转/左右夹取场景，Dark/Compact/HighContrast、多字符长数、拖动中跨边界及多显示器 zoom 未另测。

> **后续（Round163 §171）：** 本条“其它浮层箭头”里的默认 Popover / Popconfirm 面板本体箭头已关闭；Tooltip 与 Slider 已在 Round160/161 对齐，其它浮层箭头仍保留为各自范围。
- 审查时复核旧 Menu 待办：inline SubMenu 的高度/透明度/箭头动画在本轮之前已落地，当前 Sidebar 是固定 inline 展开，没有 antd 的 inlineCollapsed/横向几何变化目标，未新增无触发对象的 padding/图标过渡。Notification content 容器 600ms+200ms delay、ghost 退场内容子树、ReduceMotion 引擎限制等旧 backlog 仍保留；整体 goal 保持 active。

> **后续（Round145 §153）：** 值气泡整体（含箭头、圆角、文字）已补 Tooltip `zoom-big-fast` 100ms 显隐；不再是无过渡硬切。

> **后续（Round160 §168）：** Tooltip 气泡本体的箭头现已单独改为 antd 圆角16px楔形；Slider/RangeSlider 值气泡是独立绘制，仍沿用旧的12×5尖三角（本轮不改，保留边界）。

> **后续（Round161 §169）：** Slider/RangeSlider 值气泡箭头现已同步改用同一个 `tooltipRoundedArrowPath` 圆角16px楔形；旧12×5三角边界关闭。

## 153. Round 145：Slider/RangeSlider 值气泡补 Tooltip zoom-big-fast 显隐动效（2026-12-27，goal round 145）

### 153.1 对照与缺口

- antd 6.7.2 `tooltip/index.js:206-208` 给 Tooltip 的 CSS Motion 指定 `zoom-big-fast`；`style/motion/zoom.js:22-40` 的 `zoomBigIn` 为 `scale(.8),opacity:0 → scale(1),opacity:1`，`zoomBigOut` 反向；`:168-182` 取 `motionDurationFast`（seed 100ms），入场 `motionEaseOutCirc`、退场 `motionEaseInOutCirc`。`SliderTooltip` 直接渲染 Tooltip，所以值气泡应随浮层100ms缩放+淡入/淡出，而不是出现条件成立的同一帧硬显隐。
- **旧探针**（480×190 Light；Column Padding `Space(10)`，Slider Width360、值30；手柄中心 x=150，采样区 `x±30 / y(r.Y-40..r.Y-10)` 只包含气泡本体，排除手柄/箭头）：悬停前背景255、暗像素0；旧实现悬停首个采样帧立即有669个暗像素，稳态701；指针移出后的首帧立即0。没有 opacity/scale 中间态（`.audit/r154-slider-bubble-motion-probe-before.log`）。

### 153.2 实现

- `ant/slider.go:27-32` 定义独立气泡动效：入场 `internal.MotionZoomFastIn()`（100ms EaseOutCirc），退场 `sliderBubbleMotionOut`（同100ms、EaseInOutCirc）。`:111-121 sliderBubbleProgress` 用 `Animated(0)`+`Watch(shown)`：显示→`Animate(1, in)`，隐藏且当前进度>0→`Animate(0, out)`；中途反向从当前值接着走，退场期间目标已假但进度仍>0，因此继续绘制且不会跳回端点。
- `ant/slider.go:133-182 sliderValueBubble` 新增末尾 `reveal` 进度（0..1）：`:155` 用 `scale=.8+.2*reveal`，上方气泡绕底边中点、翻到下方后绕顶边中点，对矩形、圆角、箭头顶点与文字做同一缩放；填充/文字/箭头用 `.Alpha(reveal)` 同步淡入淡出，文字按缩放后字号重新排版。进度≤0 不画，>1 夹到1；几何仍先做既有顶部翻转/左右夹取，所以动效不改变终态位置。
- 单 Slider `:263-272` 用独立 `bubbleP`：`press` 或 `el.FocusVisible()` 直接为真，否则读 `hover`/`ptr`/当前值与 `el.Bounds().W`，经同一 `sliderHandleHot` 判定手柄命中；DrawOver `:330` 只要 `bubbleP.Peek()>0.001` 就以该进度画气泡，`ui.Effect` `:343` 读取 `bubbleP.Get()` 驱动每帧重绘。RangeSlider 在 `:629-636` 为低/高柄各建 `bubble0P`/`bubble1P`，目标沿用 `hot0/hot1 || pressed+activeKnob || keyboardFocus+activeKnob`；DrawOver `:713/:716` 分别绘制，Effect `:755-756` 订阅进度。活动柄切换时旧柄气泡退场与新柄气泡入场可同时进行，各自独立夹取/翻转。
- 不改公开 API、文本、颜色 token、气泡尺寸终态、箭头几何或触发规则；手柄自身200ms颜色/尺寸过渡仍是原 `activeP/act0P/act1P`。MyGo `Animated` 在 `Preferences.ReduceMotion` 下直接到目标（Animation 未标 NonMotion），所以降动效设置下无补间。

### 153.3 验证

- 新增 `ant/uiux_slider_bubble_motion_test.go:50::TestUIUXSliderValueBubbleZoomFastMotion`，3个子测全 PASS；`:17 sliderBubbleSample` 读取采样区最暗 R、暗部 bbox 与暗像素数，`:32 checkSliderBubbleCurve` 以 ±.06 对照 antd 缓动：
  - `:51 single-enter-scales-and-fades-then-leave-reverses`：Light 背景255/稳态填充31；悬停 `MoveTo` 自带+16ms帧与再 `Frame` +32ms帧。+16ms 换算进度对齐 `EaseOutCirc(.16)=.728`，+32ms 对齐 `.889`；首帧暗部 bbox 30px 小于稳态32px（证明 scale 同时收缩）。退场首帧+16ms 的灰度余量对齐 `1−EaseInOutCirc(.16)=.956`；后续逐帧回升 41→63→149→222→243→253→255（灰度为采样值），到纯背景后无残留；600ms 停稳 `Animating=false`。
  - `:130 range-low-enters-then-crossfades-to-high-knob`：Tab 聚焦低柄后 +16ms 灰92、+32ms灰56，分别对齐 EaseOutCirc(.16/.32)；两次 Tab 到高柄再 Right（60→61）切活动柄的首帧，低柄退场余量对齐 `1−EaseInOutCirc(.16)`，新中心的高柄入场对齐 `EaseOutCirc(.16)`；停稳后低柄恢复背景、仅高柄保持稳态气泡。
  - `:191 reduce-motion-shows-and-hides-bubble-immediately`：`SetReduceMotion(true)` 后悬停首帧直接稳态（灰31、非零暗部），下一帧不再补间；移出首帧直接回到背景255。
- 旧实现的“悬停第一帧即满暗部/移出第一帧即0”无法通过这些中间进度断言。既有全部 `Slider` 命名回归、完整 `go test ./ant -count=1` 与 `go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden 无变化，静态截图不显示气泡）。临时探针 `ant/r154_slider_bubble_motion_probe_test.go` 已删，日志 `.audit/r154-*`；静态门禁/API 比对见收尾记录。

### 153.4 仍保留 / 边界

- 本轮只补值气泡整体显隐；箭头没有独立动效，随整个气泡一起缩放淡入/淡出。本地缩放是随 reveal 重算矩形/圆角/箭头顶点并按缩放字号重排文字（不是浏览器对矢量层做连续 transform）；原点取气泡朝手柄的底/顶边中点，未复刻 antd 按箭头坐标/不同 placement 的完整 transform-origin 计算。像素断言仅 Light standard 单柄与 Range 低/高柄切换，Dark/Compact/HighContrast、长数、拖动中快速反向/窗口 resize 同时发生、多显示器缩放未另测；未新增公开选项或改触发条件。
- Notification content 容器600ms+200ms delay、Menu当前固定inline模式下不适用的几何过渡、ghost退场内容子树、ReduceMotion引擎其它属性边界等旧backlog仍保留；整体 goal 保持 active。

## 154. Round 146：CardActionsEach 裸文本/图标动作补 hover 主色与 200ms 颜色过渡（2026-12-27，goal round 146）

### 154.1 对照与缺口

- antd 6.7.2 `card/style/index.js:81-123`：Card actions 的 `li` 默认 `colorTextDescription`；`li > span` 声明 `color 200ms`（`motionDurationMid`，未写 timing-function → CSS 默认 ease），hover 改 `colorPrimary`；`a:not(.ant-btn)` 与直接 `> icon` 子项同样 color200ms、hover primary。本地 `ant/display.go` 的 `CardActionsEach` 原先给每格只设 Grow/居中，裸 `ui.Text` 与未显式着色的 `Icon` 没有 hover 主色；默认文本色也不是 antd 的描述灰。
- **旧探针**（480×240 Light，Column padding24，Card Width360；`Card("操作", ui.Text("内容"), CardActionsEach(ui.Text("编辑"), ant.Icon(ant.Setting,16)))`）：悬停纯文本动作前/悬停后/96ms/停稳的扫描结果逐值相同，`Animating=false`，没有颜色变化或帧请求（`.audit/r155-card-action-hover-probe-before.log`）。

### 154.2 实现

- `ant/display.go:641-650`：给 `CardActionsEach` 的每个等宽 `cell` 增加 `style.TextColor(internal.TextTertiary(t))`（`colorTextDescription`）、`style.Hover(style.TextColor(style.Palette.Accent))`（`colorPrimary`）以及 `ui.Animate(&ui.Transition{Animation: cardHoverMotion, Colors:true})`。`cardHoverMotion` 是本文件既有的 200ms `internal.EaseCSS`，正合 antd 的 color200ms 缺省 ease；`ui.Text` 与默认 Icon（SVG 跟随父级文本色）都继承该格状态色，显式传色的 Button/Icon 保持自身规则。
- 每格独立包裹，所以只会点亮指针所在的动作；未改几何/布局、字体、文本内容、点击/键盘语义、旧 `CardActions(fn)` 或公开 API。旧单个闭包无法枚举子项，仍是兼容边界。

### 154.3 验证

- 新增 `ant/uiux_card_action_hover_motion_test.go:40::TestUIUXCardActionsEachHoverColorCSSEase`，`:16 cardActionCoreRGB` 取区域 R+G+B 最小的笔画核心像素，避开 Light subpixel 抗锯齿边缘；全 PASS。
  - 基础色：纯文本动作核心 RGB `(140,140,140)`，中性描述灰（旧实现悬停无变化）；图标动作初始核心 R=145，同样为描述灰。
  - 悬停文本：+16ms 核心 R=132，probe停稳主色 `(22,119,255)`；换算进度对齐 `EaseCSS(.08)=.066`，+32ms 对齐 `EaseCSS(.16)`（±.06）；96ms 仍为中间蓝 `(33,121,245)` 且 `Animating=true`，停稳 `Animating=false`。图标在文本 hover 期间仍保持描述灰，证明每格独立。
  - 移出文本：首帧 R=29（主色→灰的已走量 `(29−22)/(140−22)=.059`，对齐 `EaseCSS(.08)`），停稳回到基础灰 `(140,140,140)`、无帧请求。
  - 悬停图标：首帧 `(137,144,152)`、B 通道进度对齐 `EaseCSS(.08)`，停稳 `(32,125,255)`、B≥230/R≤60，文本格仍为基础灰；参与验证的图标/文本互不串色。
- 全 `ant`、全 `Card` 命名回归与1556 golden PASS（静态图仍显示显式着色的 Button 示例，无基线变化）。临时探针 `ant/r155_card_action_hover_probe_test.go` 已删，日志 `.audit/r155-*`；静态门禁见收尾记录。

### 154.4 仍保留 / 边界

- 本轮只覆盖能逐格包裹的 `CardActionsEach` 的裸文本/默认继承色图标动作；旧 `CardActions(fn)`（整个底栏一个闭包，不能逐项识 hover）不整体变色；显式提供自身颜色的 Button/Icon 仍走各自 hover 规则；`card-meta`、CardGrid 仍未迁移。像素断言仅 Light standard 480×240 的纯文本与内置 Setting 图标，Dark/Compact/HighContrast、disabled/自定义颜色/长文案/混合 Button 未逐像素测；无新导出。
- 旧 backlog（Notification content 容器600ms+200ms delay、Menu当前固定inline模式无适用几何、ghost退场内容子树、ReduceMotion引擎其它属性）不变；整体 goal 保持 active。

## 155. Round 147：Typography 复制成功/3秒恢复补300ms颜色过渡（2026-12-27，goal round 147）

### 155.1 对照与缺口

- antd 6.7.2 `typography/CopyBtn.js:37-45` 在 copied 时给**同一** `operationUnit` 按钮加 `copy-success` 类并把 CopyOutlined 换成 CheckOutlined；`typography/style/index.js:59-76` / `mixins.js:250-...` 的 copy-success 态及 hover 都用 `colorSuccess`，而 Round118 已核对的 `operationUnit` 声明 `transition: all 300ms`（`motionDurationSlow`，缺省 CSS ease）。所以点击成功时颜色应从 colorLink（实际悬停时 colorLinkHover）沿300ms补间到 colorSuccess；3秒到期去类再从 success 补间回链接色。
- **旧探针**（480×120 Light，Row padding20，`ant.Paragraph("订单号 202411260001", ant.TextCopyable())`，初始按钮 bounds `{X168.66,Y23,W16,H16}`）：初始按钮笔画主轴 minSum=402；点击后 Check 按钮首帧立刻变成功绿 **304、Animating=false**，之后一直304，没有蓝色/中间色。旧 `ui.Show` 直接替换分支，既无成功方向的 colorLink→success，也无恢复方向的 success→link。

### 155.2 实现

- `ant/typography.go:308` 增 `returning` 信号，只在3秒成功态到期且未被新点击顺延时置真（`:371-374` 先 `returning.Set(true)` 再 `copied.Set(false)`）。它让普通分支只在恢复时以成功绿为起点；首屏挂载 `returning=false`，仍直接链接色，不误播回程。
- `:321-354` 的 `copyBtn` 增一个可选 `from *s.Color`：nil 时保持原 `TextColor(base)/Hover(hover)/Pressed(pressed)`与 `typographyActionMotion` Colors；非 nil 时建本地 `arrived` 信号，先以 `from` 作为三态颜色，`s.When(arrived.Get,s.Of(目标 base/hover/pressed))` 在稍后目标切换，沿用300ms EaseCSS Colors 过渡；`c.After(32ms, arrived.Set(true))` 并登记清理取消。
- `:379-383` 成功分支传 `from=t.Accent`；图标、文案/朗读名、3秒计时和 hover/pressed 目标仍走既有逻辑。`:385-392` 恢复的普通分支若 `returning.Peek()` 为真传 `from=t.Success`，并用 `c.Post` 复位 `returning`；其它情况传 nil。按钮几何/尺寸/圆角/无下划线、裁剪板与提示文案、3秒重置/顺延规则、API 均未改。

### 155.3 验证

- 新增 `ant/uiux_typography_copy_success_motion_test.go:21::TestUIUXTypographyCopySuccessColorTransition`，全 PASS：
  - 初始普通按钮 minSum=402（colorLink蓝），`FrameRequested=false`，没有误播；点击后成功按钮已出现，首帧仍为链接蓝396（允许390..410），随后 `Animating=true` 并经过中间值 `393→386→377→366→355→345→337→329…`，停稳成功绿在295..315。
  - 指针留在按钮上等3秒到期：Copy 标签重现的首帧仍处成功绿区间295..330；之后颜色逐帧经中间值升高，停稳回到悬停链接色 minSum 530..550。正式断言包含成功/恢复两向各至少一个非端点中间色。
  - 既有 `TestUIUXTypographyCopyHoverColorTransition` 仍 PASS（初始 colorLink→hover→移出回程与300ms曲线未回归）。全部 Typography/Paragraph 命名测试、完整 `go test ./ant -count=1`、1556 golden PASS（静态无变化）；临时探针 `ant/r156_typography_copy_success_probe_test.go` 已删，日志 `.audit/r156-*`；静态门禁见收尾记录。

### 155.4 仍保留 / 边界

- 这是本地对 `ui.Show` 分支替换的两阶段适配：新旧色起点先画32ms再切换目标，因此比 antd 同按钮立即开始的曲线多一小段旧色驻留；起点用固定的 colorLink/success，不取点击瞬间真实 hover/pressed 色。恢复分支置于指针仍在按钮上的悬停场景；指针在成功态期间移开、键盘触发、快速重入等未逐像素测。颜色过渡不改变 Check/Copy 图标替换时点或其它操作单元；Dark/Compact/HighContrast 未另测，展开/折叠/编辑操作按钮仍未实现。无新 API，3秒时长不变。
- 旧 backlog（Notification content 容器600ms+200ms delay、Menu当前固定inline无适用几何、ghost退场内容子树、ReduceMotion引擎其它属性）仍保留；整体 goal 保持 active。

## 160. Round 152：NumberInput 输入区随动作列收展 72↔51；Grow+测量传导替代固定槽/Pose（2026-12-27，goal round 152）

### 160.1 剩余缺口与根因

- antd `handleVisible="auto"` 下，隐藏 actions 时输入区用满控件可用宽；悬停/聚焦 actions 宽0→22时输入区同步让位收缩。Round150 §158 因 MyGo 单行 TextInput 不随父级 flex 收缩，把输入区固定在51px；Round151 §159 又用固定槽+延迟 Pose 对齐右锚定。§158.4/§159.4 登记的剩余边界是“隐藏时输入区不扩宽”。本轮同时找到了更自然的右锚定与输入区扩宽路径。
- 根因探针：给 wrapper 自己静态 `Width` + `ui.Animate Width`、内层 TextInput `Fill` 时，宽度能逐帧跟随；给 TextInput 直接 `Width(func…)` 被其基础宽度忽略。进一步独立探针（Row90/动作宽0→22，中间 `Box.Width = outer.Size().Width`、最内 TextInput Fill）得到内层宽 `86→84.5389→81.4600→…→64.0192→64`（停帧）再回 `65.4611→…→86`，证明可以把外层 flex 的逐帧可用宽通过“测量 Box”传下去。真正 NumberInput 中隐藏宽72、展开51（变化21=22动作宽−隐藏列1px分隔占位），正好与 antd 可用宽变化一致。

### 160.2 实现

- `ant/input.go:944` 起，在原有 `numWrap`（仍是 `Grow(1)/MinWidth(0)`，继续自适应前缀/后缀/AllowClear 对可用空间的动态变化）与 `ui.TextInput` 之间加一层 `fit := ui.Box().Style(s.Width(func() float32 { return numWrap.Size().Get().Width }), s.Height(contentH), s.Overflow(s.Clip))`；TextInput 保持 `Width(Fill)/MinWidth(0)`。中间 Box 的 Width 属性每帧随外层测量值变化，内层 TextInput 逐帧重排；`Overflow(Clip)` 防止一帧调度差时文字越界。`inp = ti.Style(attrs...)` 仍是对外返回的文本输入元素。
- `ant/input.go:1073` 起，移除 Round151 的 `numberInputActionsAnchorMotion`、固定22px槽与 anchor/Pose 包装；动作列 `handlers` 直接作为 `frame` Row 的子项：`Height(contentH)/Shrink(0)/Width(0)/Opacity(0)/Align(Start)`，`s.When(actionsHover.Get)` 与 `s.GroupFocusWithin` 设为 `Width(handlerW=22)/Opacity(1)`，`ui.Animate{Width:true,Opacity:true}` 200ms EaseCSS，左1px分隔线、Overflow Clip、禁用/只读不渲染、Tab/Enter/点击与按钮自身200ms linear Colors/Height 均保留。Row 总宽不变，动作列 width0→22时 `numWrap Grow` 自动缩21、右缘固定在x113，左缘向左；离开反向恢复，天然对齐 antd `.actions` 的右锚定，不再需要 Pose 或16ms延迟。

### 160.3 验证

- 更新 PASS `ant/uiux_numberinput_actions_reveal_test.go:42::TestUIUXNumberInputActionRevealMotion`（360×180 Light Column padding24 v12 Range0–99）：初始 `input x36/w72`、`inc x113/w0/right113`、gap5、动作区白、无帧；悬停 `MoveTo` 首帧仍宽0，+16ms 逐帧 `input w67.666405→57.666649→52.883930→51.174191→51`；同帧 `inc x104.889/w8.111473 →96.583/16.417175 →93.066/19.933670 →92.018/20.981628 →92/21`，右缘恒113，`input.right` 分别103.666/93.666/88.884/87.174/87，与动作列间隙1.222/2.916/4.182/4.844/5.0全部为正、无重叠；墨色最深和636→564→537→531→531，停稳 Animating=false/FrameRequested=false。
- 离开：`MoveTo` 后首帧仍 x92/w21 并开始淡出(ink546)，之后 `input w55.333595/65.333351/70.116074/71.825813/72`、`inc x100.111/w12.888527 →108.417/4.582825 →111.934/1.066330 →112.982/0.018372 →113/0`，右缘恒113，最小gap5.156，墨色最深和660→735→765，终态停帧；外槽右 x115–144 全白无溢出。聚焦输入框/展开停稳后 input51/inc x92 w21，点击增加12→13。
- 四档几何回归 `TestUIUXNumberInputSteppersRevealInsideFrame` 增补“隐藏输入区更宽→悬停收缩且不重叠、动作仍完整在内框”；临时变体探针（已删）确认 Light 小/中/大/紧凑 input76/72/72/53.5→55/51/51/38（compact动作15.5），prefix97.79→76.79、suffix92→71、both79.79→58.79、AllowClear52→31，各自间隙保持5/23/25等且动作右缘不动；旧 Number tests 与完整 `ant` 通过。临时探针 `ant/r161_*` 已删，日志 `.audit/r161-*`。
- Golden：静止态输入区扩宽，只有 `input-45` × light/dark × standard/compact 4张因带 `%`/`ms` 后缀的示例像素变化；验路径删除重生成，`TestControlScreenshots` PASS 且仍1556张。其它12张 byte-identical；API 无变化。

### 160.4 仍保留 / 边界

- §158.4 的“隐藏时输入区不扩宽”已关闭；§159 的固定槽+延迟Pose内部实现由本节 Grow+Width flex 方案取代（右锚定结论保留且更直接）。仍未新增 `handleVisible` 配置面（当前固定 auto）；逐帧数值断言在 Light standard（本轮临时探针额外覆盖四档/前后缀/AllowClear 终态几何），未做 Dark/HighContrast 逐帧像素。TextInput 本身的长值编辑横向滚动仍是 MyGo 上游行为，本轮不改。
- 旧 backlog（Notification content 容器600ms+200ms delay、Menu当前固定inline无适用几何、ghost退场内容子树、ReduceMotion引擎其它属性、Tooltip mouseLeaveDelay100ms）仍保留；整体 goal 保持 active。

## 159. Round 151：NumberInput 动作列收展改为右锚定（延迟16ms的外层 Pose.X 配对 Width）（2026-12-27，goal round 151）

### 159.1 对照与由 Round150 留下的方向差

- antd 6.7.2 `.actions` 是 absolute right / top / bottom 的右锚定盒（`input-number/style/index.js:171-200`）：width 从0→22时右缘固定在外框右内缘，左缘向左移动；离开时左缘向右收回。Round150 §158 已对齐默认隐藏、宽度/透明度200ms和输入区稳定，但固定槽内的列左对齐，宽度增长时是**左缘x92固定、右缘向右**；§158.4 当时把方向差登记为边界。
- 尝试直接在同一内层列同时补 `Width` 与 `Pose.X`（base X=+22→active0）：探针发现 MyGo 的 Pose 比子列 Width 早一帧起跑，右缘在进入前段出现约3px回弹（112.539→109.976→111.589→112.470→…→113），不是恒右锚定，因此不采用为最终方案。

### 159.2 实现

- `ant/input.go:825` 新增 `numberInputActionsAnchorMotion = ui.Animation{Duration:200ms, Ease:internal.EaseCSS, Delay:16ms}`。
- `ant/input.go:1074` 起在固定槽与内层 Width/Opacity 列之间新增外层 `anchor := ui.Box()`：宽/高跟随槽（Fill/contentH），base `Pose.X=handlerW(22)`；`s.When(actionsHover.Get)` 与 `s.GroupFocusWithin` 将 Pose.X 设为0；`ui.Animate{Animation: numberInputActionsAnchorMotion, Pose:true}`。内层 `handlers` 撤去 Pose，只保留原有的 Width=0→handlerW、Opacity=0→1（200ms EaseCSS）；按钮200ms linear Colors/Height、Tab/点击/语义均未动。外层16ms调度延迟使 Pose 与内层 Width 的逐帧相位对齐，X+Width = handlerW 恒定，右缘固定在槽右界。
- 固定22px槽位与 `Overflow(Clip)` 保留，避免列收回瞬间子按钮画到外框外；输入区仍固定51px，不入动画字（Round150 的输入区边界不变）。

### 159.3 验证

- 更新并 PASS `ant/uiux_numberinput_actions_reveal_test.go:42::TestUIUXNumberInputActionRevealMotion`（360×180 Light Column padding24 v12 Range0–99）：进入 `hover` 首帧宽0/x114（右缘114仅为零宽几何），之后每16ms 帧：`x=105.502,w=7.497734,right=113,ink=663` → `x=96.801,w=16.198944,right=113,ink=600` → `x=93.117,w=19.882889,right=113,ink=561` → `x=92.019,w=20.980759,right=113,ink=534` → `x=92,w=21,right=113,ink=531` 停帧；右缘始终113，左缘单向113附近向左，墨色/width渐显仍在。离开：`x=92,w=21,right=113,ink=546`（MoveTo后首帧）→ `x=100.498,w=12.502266,right=113,ink=681` → `x=109.199,w=3.801056,right=113,ink=753` → `x=112.883,w=.117111,right=113,ink=765` →零宽停稳，外槽右侧 x115–144全白无溢出。聚焦同样右锚定，展开停稳 x92/w21/right113，点击增加 v12→13仍通过。
- 正式测试现断言悬停中间帧/离开中间帧的 `X+W=113`、进入时 X递减且大于92、离开时右缘固定且 X递增；不再声称槽内左对齐。既有 Number tests、完整 `ant`、`TestControlScreenshots`（1556张）均 PASS；本轮只改中间帧动画，静止终态/golden无变化，无 API 变更。临时探针 `ant/r160_*` 已删，日志 `.audit/r160-*`。

### 159.4 仍保留 / 边界

- 关闭的是动作列的右锚定方向；Round150 §158.4 其它边界仍在：`handleVisible` 配置面未新增、隐藏时输入区不扩宽到 antd 动态72px（后由 Round152 §160 关闭：Grow+测量传导，隐藏72↔展开51）、仅 Light standard 有逐帧像素断言、槽外右缘空白的静态回归仍由 screenshot/测试保护。**下一边界线索**：本轮独立 `TextInput` 探针确认“wrapper 自己静态 Width + `ui.Animate Width`、子 TextInput 用 Fill”能使内层宽度逐帧跟随（51→52.394→…→72→…→51，200ms Easing并停帧）；但 NumberInput 前缀/后缀/AllowClear 会使可用宽动态变化，直接固化双目标会冻结清除按钮显隐后的布局，未纳入本轮；仅登记为后续可行方向，不宣称已实现输入区扩宽。**Round152 §160 已采用中间 Box 把 numWrap.Size 传到 Fill TextInput 关闭该边界；动态 affix/clear 由外层 Grow 继续自适应。**
- 旧 backlog（Notification content 容器600ms+200ms delay、Menu当前固定inline无适用几何、ghost退场内容子树、ReduceMotion引擎其它属性、Tooltip mouseLeaveDelay100ms）仍保留；整体 goal 保持 active。

## 158. Round 150：NumberInput 动作列 handleVisible="auto" 的悬停/聚焦200ms宽与透明度展开（2026-12-27，goal round 150）

### 158.1 antd 对照与旧缺口

- antd 6.7.2 `input-number/style/token.js:4-18`：`handleVisible = token.handleVisible ?? 'auto'`；只有 `handleVisible===true` 才取 opacity1、可见宽 handleWidth；默认 auto 为 **opacity 0、可见宽 0**。`handleWidth = controlHeightSM - lineWidth*2 = 24 - 2 = 22px`。`input-number/style/index.js:171-200` 的 input-mode `.actions` 绝对定位右上，`transition: all motionDurationMid`（200ms，缺省 CSS ease）；根 `:hover` 或 `.focused` 时 actions width 22 / opacity1。action 自身另有 `transition: all 200ms linear`（颜色/高度）。
- 旧本地 `ant/input.go::NumberInput` 在 enabled 时始终渲染宽22的动作列，输入区固定约51px，无展开。旧探针（360×180，Light，Column padding24，值12）：initial/hover/focus 的 inc={x92,w21,h15}、dec={x92,y40,w21,h15}、input={x36,w51} 全程不变，只有既有边框/按钮颜色与 hover 高度过渡。这是旧 Round3/35.3/115.4/116.4 登记的“有意发现性简化”，本轮关闭。

### 158.2 实现与关键取舍

- `ant/input.go:815-820` 新增 `numberInputActionsMotion`（200ms、`internal.EaseCSS`）；`:914` 建 `actionsHover := ui.NewSignal(false)`，`frame.Group()` 仅借 FocusWithin，边框与动作列共用这一个 OnHover 信号。新增内部 `inputFocusRingWithHover` / `inputFocusBorderWithHover`（`:240`、`:254`）以免第二次 `Element.OnHover` 覆盖边框绑定（MyGo 是单回调）；旧 `inputFocusRing` / `inputFocusBorder` 包装及它控件行为未变。
- `ant/input.go:1060` 起，启用态外层为固定宽22×contentH 的 `slot`（`Align(Start)` + `Overflow(Clip)`），内层 `handlers` 默认 `Width(0)/Opacity(0)`；`s.When(actionsHover.Get)` 与 `s.GroupFocusWithin` 施加 `Width(handlerW)/Opacity(1)`，由 `ui.Animate{Width:true,Opacity:true}` 走200ms EaseCSS。禁用/只读仍不建动作列。按钮自身原有200ms linear 的 Colors/Height、Pressed 背景、朗读名与焦点/Tab/Enter 语义保留；隐藏时按钮仍在可访问树，FocusWithin（聚焦输入框或按钮）会展开；`:1189` 用共享 hover 信号调用重构后的边框/焦点环装配。
- **输入区不参与动画**：曾尝试让列从0→22参与布局、输入区随之从72→51（Width过渡 + Size/Effect/Watch 传宽）；外层实测宽度确实变化、固定 Width(51) 也被 TextInput 接受，但 MyGo 单行 TextInput 不随包装层动态宽度逐帧重排，造成长值/光标被动作列覆盖的风险。最终保留固定22px槽位，输入区稳定在旧展开态51px，槽内列用固定槽 Clip 防离开首帧子按钮瞬时溢出到外框右缘。长值“123456789”目检与右缘像素回归覆盖该取舍。
- 方向取舍：槽内列左对齐，hover 从槽左缘向右展开/离开从右向左收回；antd actions 右锚定，宽度增长时左缘向左移动。两者都是200ms宽+透明度渐显/渐隐，不宣称逐像素同方向。（**后续 Round151 §159 已关闭该方向边界**：延迟16ms的外层 Pose.X 让右缘恒定、左缘向左展开；Round152 §160 改为 Grow/Width flex 自然右锚定，方向结论不变。）

### 158.3 验证

- 新 `ant/uiux_numberinput_actions_reveal_test.go:42::TestUIUXNumberInputActionRevealMotion`（360×180，Light，Column padding24，v=12，Range0–99）：初始 input={x36,w51}、inc/dec x92 w0，动作槽内容白底且不请求帧；悬停输入框 `MoveTo` 后 Animating/FrameRequested=true、首帧仍w0，+16ms `tt.Frame()`后 inc/dec w8.111473（同宽，在0与21间），墨色最深和636（悬停终态528、白765，>终态证明 Opacity 也在过渡）；再+16ms w16.417175、最深564；后续经19.933670/20.981628→21停稳(Animating=false/FrameRequested=false)，终态 x92、minRGBSum528；输入区始终w51、input right=87<动作列x92 不重叠。
- 离开：首帧仍显示（minRGBSum537，边框已处于 hover→base 回程），+16ms w12.888527/最深660，+32ms w4.582825/最深732，随后1.066330→0停稳；全程外框右侧 `x115–144,y24–56` minRGBSum765，无溢出（未加外槽 Clip 且右对齐的中间实验曾把箭头绘制到 x>114，最终方案已修复）。聚焦输入框也触发展开（200ms 后 w21/x92、可见、停帧），点击展开后的增加按钮 v 12→13。
- 16ms量化：动作列样式由 hover/焦点依赖更新，和边框同起跑但子列晚一个调度的末帧；原 hover/focus 边界测试按200ms帧量化允许多等一帧，保留“下一帧必须停”的硬断言，未放宽动画时长或曲线。原“常显”测试改名为 `TestUIUXNumberInputSteppersRevealInsideFrame`（四档：先验证可访问/聚焦且w0，再悬停展开240ms检查框内、上下顺序、贴边高、四边框、框外无墨）与 `TestUIUXNumberInputSteppersRevealAndClickSteps`（输入区不跳位、仅动作列展开；聚焦不二次跳位；点击增减）；颜色/高度/按压测试先悬停输入区揭示，初始图标扫描内缩2px排除状态色边框。
- Golden：仅 `input-03/11/27/45` × light/dark × standard/compact 共16张因默认隐藏动作列变化；目检亮标准与暗紧凑无游离箭头、外框完整、数字仍可见。按白名单验路径删除16张重生成，`TestControlScreenshots` 再跑 PASS，仍1556张。API 无改动；`samples/pages.go` 的页面描述改为“悬停或聚焦时展开…”。

### 158.4 仍保留 / 边界

- `handleVisible` 配置面未新增（没有 `NumberInputHandleVisible(true/false)` 选项，当前固定 antd 默认 auto）；Round152 §160 已关闭“隐藏时输入区不扩宽”：外层 Grow+测量传导使输入区随 actions 隐藏72↔展开51同步补间并保持右锚定；Round151 §159 的固定槽+Pose 方案已由该 flex 方案替代。仅 Light standard 有逐帧像素断言（四档几何含 Light × Compact，Dark 仅静态 golden 隐藏态）。未改动作列静止/禁用/越界配色目标、200ms linear 高度/颜色、边框/分隔线/步进值/键盘/点击/API。
- 旧 backlog（Notification content 容器600ms+200ms delay、Menu当前固定inline无适用几何、ghost退场内容子树、ReduceMotion引擎其它属性、Tooltip mouseLeaveDelay100ms）仍保留；整体 goal 保持 active。

## 157. Round 149：Tooltip 悬停 100ms 入场延迟复核、逐帧回归与 mouseLeaveDelay 上游边界（2026-12-27，goal round 149）

### 157.1 对照与已对齐部分

- antd 6.7.2 `es/tooltip/index.js:76-77`：`mergedMouseEnterDelay = mouseEnterDelay ?? contextMouseEnterDelay ?? 0.1`，`mergedMouseLeaveDelay` 同样默认 0.1s；`rc-trigger` 的进入/离开保持都是 100ms。本地 `ant/bridge.go:43-47` 已把原本 MyGo 默认600ms 的 `Theme.TooltipDelay` 调成100ms；因此 Tooltip / Popover 包装的鼠标进入延迟已对齐，**不需要再改生产行为**。
- 旧测试 `ant/uiux_type_test.go:275` 只 `Advance(700ms)` 后确认提示出现，不能阻止600ms默认回归，也没有逐帧窗口。新回归补的是这个缺口，而非重复旧检查。

### 157.2 观察与新增回归

- 探针（480×220，Light，Column Padding40，`ant.Tooltip("提示内容", ant.Button("操作", AriaLabel("操作目标")))`，locale zh-Hans；临时 probe 已删）：`tt.MoveTo(r.Center())` 自带第一帧 +16ms；前6帧（+16…+96ms）`tt.Texts()` 不含提示，第7帧 +112ms 首次有提示文本，满足100ms延迟加16ms帧量化；全窗暗像素计数在+128ms开始出现提示（1516），停稳1802。悬停 `Advance(500ms)` 后文本与视觉都仍在。
- 新增 `ant/uiux_tooltip_hover_delay_test.go:19::TestUIUXTooltipHoverDelay100ms`。悬停前断言无提示；`MoveTo` 后逐帧（最多256ms）记录首次 `tt.Texts()` 含“提示内容”的帧，断言 `seenAt ∈ [96ms,144ms]`；再 `Advance(500ms)` 确认仍在。实测首次112ms，旧600ms默认会落到约600ms而失败；通过逐帧只测可观察的显示时机，不依赖包内 `themeOf` helper。

### 157.3 未对齐的上游边界与验证

- antd 默认 `mouseLeaveDelay=0.1s` 尚未对齐：MyGo beta.14 的 `ui/theme.go:93-103` 只有进入延迟 `TooltipDelay` / `TooltipWarm`，`ui/tooltip.go:410-416` 在指针离开且 want 改变时立即 `t.hide()`，没有离开保持字段。`ant.Tooltip` 经 `ui.TooltipBase` 显示，而这轮禁止修改 MyGo，也不能靠本地包装覆写该状态机，故如实登记为 **upstream boundary**，不把当前立即离场冒充100ms保持对齐。探针 `MoveTo` 离开座标自带首帧+16ms 时文本已从 `tt.Texts()` 消失（`false`）；全窗暗像素随后回落（停稳后回到基线59），与源码的立即 hide 一致。
- 本轮只新增正式回归与注释/审计文档，无控件生产行为或公开 API 改动；新回归、`go test ./ant -run 'Tooltip|Popover'` 已验证 PASS。旧 backlog（Notification content 容器600ms+200ms delay、Menu当前固定inline无适用几何、ghost退场内容子树、ReduceMotion引擎其它属性、Tooltip mouseLeaveDelay100ms）仍保留；整体 goal 保持 active。

## 156. Round 148：ant-mobile Dropdown 标题按压缩放 .7 透明度（2026-12-27，goal round 148）

### 156.1 对照与缺口

- antd-mobile v5.43.0 `components/dropdown/dropdown.css:41-43`：`.adm-dropdown-item .adm-dropdown-item-title:active { opacity: 0.7 }`，没有 opacity transition（按下即变、松开即回）；`.adm-dropdown-item-title` 是包含文字与箭头的标题内容块。本地 `antmobile.Dropdown(open, anchor, ...)` 把调用方 anchor 直接塞进透明 `anchorHost`，没有按下变浅；`anchorHost` 常用可交互 Button 作为标题。
- 旧实现/探针：静态 `ui.Text` 锚点不是 MyGo 可交互控件，PressButton 不会形成 Pressed（核心色一直51）；对真实交互 Button，旧包装不增加任何页位透明——独立主色 Button 与 Dropdown 锚点按下第二帧同为自身按压色 `(21,116,248)`（或默认 Button 同为248），没有 `.7 + 白底 .3` 的变浅。`GroupPressed` 写在 .Group() 自身也不生效（MyGo 只把 groupPressed 借给组内的依赖元素）。

### 156.2 实现

- `ant-mobile/float.go:503-510`：把 anchorHost 设为 `Group()`，组内新增一层 `pressed := ui.Box().Style(s.GroupPressed(s.Opacity(0.7)))`，并让 `pressed.Children(anchor)`。MyGo 在任一组内后代按下时向依赖元素借出 groupPressed，内层整块（文字、图标、Button 自带外观）一起乘 .7；松开即回。没有给 opacity 加 Transition，保持上游 CSS 的即时行为。
- 只改 Dropdown 触发标题的按压外观：anchorHost 仍是 AttachTo 的锚点与弹层几何基准，弹层 Mask/slide、选项背景、onSelect/关闭、anchor 点击/焦点/键盘语义及公开 API 均不变。普通非交互 Text 锚点因 MyGo 不产生 Pressed 状态而不会变浅；用 Button（本地文档示例）等可交互锚点才触发。

### 156.3 验证

- 新增 `ant-mobile/uiux_dropdown_pressed_opacity_test.go:21::TestUIUXMobileDropdownAnchorPressedOpacity`，全 PASS：
  - 390×200 Light（`Apply(Light())`），Column padding24/Gap12；Dropdown 锚点为 `Button("筛选", ButtonColor(ColorPrimary))`，同屏放独立 `Button("独立", ButtonColor(ColorPrimary))`，采样按钮内部纯底色（`rect.X+8, centerY`）。
  - 初始两者均 `(22,119,255)` 且 `Animating=false`。按下锚点第2帧为 `(91,158,250)` 且 Button 过渡 `Animating=true`；松开移开并 Advance500ms 后精确恢复 `(22,119,255)`。
  - 独立 Button 单独按到第2帧得自身 Pressed 色 `(21,116,248)`。锚点逐通道等于 `round(.7×独立Pressed + .3×255)`：R=91、G=158、B=250（允许1级取整误差），证明父层 .7 透明度确实叠加；只有自身 Pressed 的248会失败。
- 完整 `ant-mobile`（含既有 DropdownSelect/NilSignal/BelowAnchor）、完整 `ant` 与1556 golden PASS（静态没按下，无变化）。临时探针 `ant-mobile/r157_mobile_dropdown_pressed_probe_test.go` 已删，日志 `.audit/r157-*`；静态门禁见收尾记录。

### 156.4 仍保留 / 边界

- 只补触发标题的 active opacity；上游 Dropdown.Item 的固定导航条/箭头旋转（dropdown.css:33-39）和 Dropdown 子菜单 API 未移植，本地保留受控弹层 + 任意 anchor 的简化签名，未新增或改变控件 API。纯静态 Text anchor 没有 MyGo pressed 状态，不适用；显式禁用/长按拖动其它行为未改。像素断言仅 Light standard 主色实底 Button，Dark/Compact/HighContrast、其它 anchor 类型/内容未逐像素测；.7 是上游 CSS 固定值，按样式铁律仅作用于 opacity（颜色仍全部来自主题）。
- 旧 backlog（Notification content 容器600ms+200ms delay、Menu当前固定inline无适用几何、ghost退场内容子树、ReduceMotion引擎其它属性）仍保留；整体 goal 保持 active。

## 161. Round 153：Spinner 默认指示器改为 antd 6.7.2 四圆点 Looper（20px/9px，1.2s 旋转 + 1s alternate 相位脉冲）（2026-12-27，goal round 153）

### 161.1 差距与 antd 依据

- 本地 `ant/feedback.go::Spinner` 原直接调用 `ui.Spinner()`。MyGo 原生 `ui/indicators.go:458-503` 是 **17.5px 十二辐条**（`FontSize*1.25`、`spokes=12`、`turn=900ms`，每75ms进一格），仅 RoleProgress 与文字提示换色；动画由 `Draw` 里的 `c.After` + `Repaint()` 驱动，不向引擎请求帧。基线探针 `.audit/r162-spinner-probe-before.log`（200×120 Light、Column padding24、`ant.Spinner()`）：RoleProgress bounds `{X:91.25,Y:24,W:17.5,H:17.5}`，`Animating=false`、`FrameRequested=false`，RGB 和<740的墨像素约148–153、最深和396，t0…t160只有辐条脉冲变化。
- antd 6.7.2 默认 Spin **不是辐条**，而是四点脉冲 Looper：`.audit/antd-6.7.2/package/es/spin/Indicator/Looper.js` 的 holder 内四个 `.ant-spin-dot-item`；`spin/style/index.js:113-187` 规定整体 `antRotate` **1.2s linear infinite**（45°→405°），每点 `antSpinMove` **1s linear infinite alternate**（opacity `.3→1`），四角延迟依次 **0/.4/.8/1.2s**，点绝对定位四角、`background: currentColor`、圆、`scale(.75)`，holder 是 `1em`、`fontSize: dotSize`。`style/index.js:234-236`：`dotSize=controlHeightLG/2`（本地标准40/2=**20**，紧凑15），点径 `(dotSize - marginXXS/2)/2`（标准 `(20-4/2)/2=9`，紧凑6.75）。既有纵向 Tip、gap 12px、主色提示文字、Center 居中保留；形态、尺寸、节奏及帧驱动全部不同，不是可接受的同义替代。

### 161.2 实现

- `ant/feedback.go:1832` 新增包内 `spinnerIndicator(t *ui.Theme) ui.Element`，`Spinner` 的列构造不变但以它替换原生 `ui.Spinner`。根是 `ui.Box`，`Width/Height = internal.ControlHeight(t, internal.SizeLarge)/2`（20/紧凑15），`NoShrink(true)`、`Role(ui.RoleProgress)`，`ui.LivePose(ui.AnimatedPose{Rotate: rotate})`；rotate 为 `ui.Keyframes` 的 `45°→405°`、1200ms、`ui.Linear`、`RepeatForever`。
- 四角各一个 `ui.Box` 绝对定位圆点：`Width=Height=item=(holder - t.Space(1)/2)/2`（9/6.75），`Radius(item/2)`，`Background(style.Palette.Accent)`，静态 `Scale(.75)`，TL/TR/BR/BL 用 `Top/Left` 或 `Right/Bottom` 0 定位。透明度 `Keyframes {0:.3,1s:1, ui.Linear}`，`RepeatForever + Alternate:true + Delay 0/.4/.8/1.2s`，`NonMotion:true`，由 `ui.LiveOpacity(pulse)` 接入绘制。全部颜色/尺寸来自主题 token，无新增裸颜色/裸间距、无 API/类型变化。
- ReduceMotion：整体旋转并未标 NonMotion，引擎让它直接到 405°（≡45°）并定格；四点的 opacity 脉冲因 NonMotion 继续播放。这是本地沿用 `BadgeStatusProcessing` §97 的可及性取舍，不是对 antd 浏览器 CSS 额外 `prefers-reduced-motion` 行为的声称。`SpinnerTip`、`SpinnerCenter` 仍按旧签名和行为工作；antd dot-holder 的300ms transform/opacity 过渡属于 percent/显隐切换态，本地没有 percent/包裹内容 API，本轮不新增该配置面。

### 161.3 验证（探针日志 `.audit/r162-*`）

- 旧→新探针：`.audit/r162-spinner-probe-after.log` 得 `Animating=true`、`FrameRequested=true`；20px 根在旋转中的可访问 AABB 约27.888px、四域墨色开始按相位变深（646→…→522）。`r162-spinner-detail-probe-4.log` 完整时钟：四点16ms起即为四个独立圆点，面积约40，质心半径约7.1–8.25，四角角距约78–98°；随旋转每216ms，最亮点质心相对中心 `(1,-8)→(7,-3)→(5,5)→(-4,7)`，顺时针约60–75°。`r162-spinner-rm-probe.log` 得 RM 的 AABB 恒宽28.284、四点在 `(0,-8)/(7,0)/(0,7)/(-8,0)`、深色和646→591→534且仍请求帧。
- 正式 `ant/uiux_spinner_dot_motion_test.go:128::TestUIUXSpinnerFourDotMotion`（200×120 Light、Column padding24）：先按白底RGB和<740的8邻域连通域确认四点（不是旧辐条的散点）；初态四面积40、蓝调主色、角距/半径合格；t16/232/448/664最亮圆点质心如上行，最亮点顺时针转角50–82°、每步最深色和下降45–65（实际646→591→534→478，≈1s linear的.3→1）。t880从最亮点顺时针四点 darkest **423→526→629→654** 严格递增，证明0/.4/.8/1.2s延迟依次接力（首点<450、末点≈基线654，前两点差>60）。t1216旋转一圈后四质心与初态同角位置、bounds宽回到27.888、中心(100,34)不变，但各点透明度相位已换（456/646/439/543），不是脉冲被重置。稳态（全部延迟已开始）1216ms与间隔6000ms的7216ms **逐字节RGBA相同**（5圈旋转、各点3个脉冲周期）；`Animating/FrameRequested` 全程为真。注：从首帧16ms直接比较6016ms会有270字节差，是后三点首次 Delay 前停.3的启动瞬态，故正式闭环选已全部启动的1216→7216。
- 正式 `ant/uiux_spinner_dot_motion_test.go:290::TestUIUXSpinnerFourDotReduceMotion`：首帧前 `SetReduceMotion(true)`；四点在上下左右轴向位置且中心固定，216ms步进位置不转、最点亮点的深色和646→591→534（每步降45–65），同时 `Animating=true`、`FrameRequested=true`，证明旋转定格但 NonMotion 脉冲继续。
- 旧 `ant/feedback_test.go::TestFeedbackFollowsThemeAndDensity` 原在 Modal 开场结束后断言 `FrameRequested=false`（因为旧辐条不请求帧）；现改为断言四圆点无限循环应仍请求帧并保持 Animating，保留四种主题/密度的构造回归。完整 `ant` 与目标测试 PASS。
- 旧样本收敛假设：`samples/animated_test.go::endlessAnimations` 与 `samples/typography/typography_test.go::infiniteMotion` 增录 `反馈/加载中`、`反馈/居中加载`（`Feedback/…`），原因均为 Spinner 四圆点1.2s旋转+1s相位脉冲；`samples/golden_test.go::animated` 原已收录这两页（固定时钟截图）。只登记这两页，不放宽其它示例的收敛检查；`TestAnimatedSamplesSmoke` 与 `TestDemoViewsRenderAllThemes` 复跑通过。
- 截图：初始 `go test ./samples -run '^TestControlScreenshots$'` 只报 `feedback-14`（SpinDemo）与 `feedback-24`（SpinCenterDemo）各 light/dark×standard/compact 共 **8张**变化，其余1548张不变。验绝对路径后删8张重生成，screenshot复跑PASS仍1556张；目检亮标准、暗紧凑与居中页正常（四蓝圆点、两支Demo的主色Tip、紧凑小点）。Gallery 整页 `TestGalleryBaselines` PASS无变化。`.audit/r162-golden-before.log`、`r162-golden-regenerate.log`。
- 静态门禁：gofmt、`git diff --check`、`go vet ./...`、`go run ./internal/check`（样式铁律）、`golangci-lint run ./...` 0 issues、ant/ant-mobile apidiff、docsite samples覆盖测试均通过；最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（含更新后的 samples、samples/typography、gallery、docsite）。正式测试文件保留；临时 `ant/r162_spinner_probe_test.go` 已删除，不计入提交。

### 161.4 仍保留 / 边界

- 本轮仅对齐默认（未带 children/percent 的）Spin 指示器，未新增 size/indicator/percent/spin-container 自定义 API；Tip/Center/纵向12px间距/主色文字沿用原行为。逐帧像素断言是 Light standard；Dark/Compact 用8张逐示例基线＋目检覆盖，未做暗色/紧凑逐帧断言。原生 `ui.Spinner` 保持原样（ant 层未改 MyGo）；ant-mobile 的独立 SpinLoading 不属于本轮。
- 旧 backlog（Notification content 容器600ms+200ms delay、Menu当前固定inline无适用几何、ghost退场内容子树、ReduceMotion引擎其它属性、Tooltip mouseLeaveDelay100ms、NumberInput 无 handleVisible 配置面、TextInput 长值编辑横向滚动仍 MyGo 上游、ant-mobile 未移植 API 等）仍保留；整体 goal 保持 active。

## 162. Round 154：Button / Switch loading 图标对齐 antd LoadingOutlined（单弧 `.anticon-spin` 1s 旋转；Switch 9px/紧凑8.25px）（2026-12-27，goal round 154）

### 162.1 差距与 antd 依据

- Round153 只把 `ant.Spinner` 自身的默认指示器换成四点 Looper；随后发现 `ant.Button` 的 loading 图标（`ant/button.go:299`）与 `Switch` 的 loading 图标（`ant/switch.go:118`）仍直接调用 MyGo 原生 `ui.Spinner()`，即 **17.5px 十二辐条**，不是 antd 默认图标。基线探针（200×120 Light，`Loading(true)`，日志 `.audit/r163-loading-before.log`/截图 `.audit/r163-loading-before.png`）显示 Button/Switch 均 `Animating=false`、`FrameRequested=false`（原生辐条仅靠 `c.After` 重绘），Button 默认/主要加载按钮 bounds 均96×32、Switch off/on 44×22；截图目检两处都是十二辐条。
- antd 6.7.2 `es/button/DefaultLoadingIcon.js` 默认渲染 `@ant-design/icons` 的 `LoadingOutlined`；`dist/antd-with-locales.js:9959` 的 `.anticon-spin { animation: loadingCircle 1s infinite linear }` 是0→360°旋转。`es/switch/index.js:66` 同样用 `LoadingOutlined`；`switch/style/index.js:313-314` 定义 `switchLoadingIconSize = fontSizeIcon * 0.75`、默认 `switchLoadingIconColor = rgba(0,0,0,.65)`，`:93-101` 规定 checked 时颜色取 `switchColor`。本地 `IconLoading` 的路径与 antd bundle 中 `LoadingOutlined` 的 `M988 548…` **完全一致**（单条粗圆弧；四段弧并非正确目标）；TimelinePending 先前已用该常量旋转，Button/Switch 此前漏掉。

### 162.2 实现

- `ant/button.go:179` 在 `cfg.loading && !ReduceMotion` 时建一个 `ui.Loop(time.Second, ui.Linear)`（记为 `loadingSpin`）；`:308` loading 分支以 `Icon(IconLoading, IconSizeDIP(font))` 取代 `ui.Spinner().Style(...)`，`font` 仍为 `internal.ControlFont(t,cfg.size)`（标准/小号14、大号16），不显式设色以继承按钮当前文字色（antd `color: inherit`），有动画时附加 `style.Rotate(func() float32 { return loadingSpin.Get()*360 })`。loading 的65%整按钮不透明度、拦点击但可聚焦、无 Wave、默认图标位置与图标/文字间距都由既有逻辑保留。
- `ant/switch.go:36` 同样按 loading 与 ReduceMotion 条件建1s `ui.Loop`；`:125` 以 `Icon(IconLoading, IconSizeDIP(internal.Rem(t,0.86)*0.75))` 取代 `ui.Spinner().Style(TextColor(icon), Scale(.62))`。尺寸对应 antd `fontSizeIcon×.75`：本地标准 `fontSizeSM=12→9px`、紧凑 `11→8.25px`（本地无独立 fontSizeIcon token，按现有 fontSizeSM 映射派生）；开态主色、关态 `black.Alpha(.65)` 保留，图标由圆角滑块中心对齐。两者都无新增/修改导出 API。
- ReduceMotion：沿用 TimelinePending 的取舍——不建旋转循环，仍显示静态 LoadingOutlined（旧原生辐条在 RM 下仍会转；现改为不请求帧）。antd 的 Button CSSMotion（`DefaultLoadingIcon.js` 的 width/opacity/scale 0→实宽、margin 取消）与按钮 loading-icon 的300ms过渡没有实现，因为本地 `ant.Loading(bool)` 是静态构建选项、没有运行时 signal 切换；登记为后续边界，不宣称关闭。

### 162.3 验证（日志 `.audit/r163-*`）

- 旧→新对比：`.audit/r163-loading-after.png` 目检 Button/Switch 均为细弧 LoadingOutlined；新探针首帧开动画 `Animating/FrameRequested=true`。同阈值（白底通道差>5）下旧 Button 默认加载图标在前景盒内 **110px、bbox14×14**，旧 Switch 滑块中心半径6内约 **75px**；新 Button 稀疏弧 **30px、bbox8×10**，Switch off/on 各 **17px**。旧十二辐条的像素面积/bbox 会被新回归拒绝。
- 正式 `ant/uiux_loading_outlined_test.go:95::TestUIUXButtonLoadingOutlinedMotion`：首帧 ButtonText 加载按钮 bounds46×32，前景墨点30、bbox(47,33)-(54,42)=8×10，位于14px图标盒的上右象限（LoadingOutlined 单弧，而不是旧满圆辐条）；`+500ms` 中段图标区变化 **72px**（仍在转），精确 `+1000ms` 后三个加载按钮的整幅窗口逐字节回到首帧（1s linear一圈），全程 `Animating/FrameRequested=true`。`ant/uiux_loading_outlined_test.go:160::TestUIUXSwitchLoadingOutlinedMotion`：off/on 中心(35,35)/(57,65)、半径6内各17px（旧约75）；`+266ms` on 滑块内变化 **42px**，`+1000ms` 后整图逐字节等于初态，全程请求帧。既有 `TestUIUXSelectionSwitchLoadingIconColor` 的开态主色/关态无蓝像素、`TestButtonLoadingBlocksClick`、`TestUIUXButtonLoadingStaysFocusableButBlocksClick`、`TestSwitchLoading` 均复跑通过。
- `TestUIUXClickWaveButtonExcludedCases/loading` 原用“不请求帧”证明 loading 无 Wave；现允许并期望 LoadingOutlined 持续请求帧，仍保留“点击前后环区域0变化”的真正无 Wave 断言（text/link/disabled 其它子例仍不请求帧）。`uiux_selection_test.go` 的 Spinner 措辞改为 LoadingOutlined，颜色阈值/断言不变。
- 正式 `ant/uiux_loading_outlined_test.go:217::TestUIUXLoadingOutlinedReduceMotion`：`SetReduceMotion(true)` 后首帧 button ink21、switch off ink9（静态 LoadingOutlined 可见），`Animating=false`、`FrameRequested=false`，`+500ms` 整图逐字节相同且仍不请求帧。
- 旧样本收敛假设：`samples/animated_test.go::endlessAnimations` 增 `Button/加载中状态`、`选择控件/开关加载中`；`samples/button/button_test.go::TestDemoViewsRender` 的 `infiniteMotion` 增“加载中状态”；`samples/typography/typography_test.go::infiniteMotion` 增 `Select/开关加载中`，均注明 LoadingOutlined 的1s linear旋转。`samples/golden_test.go::animated` 原已收录这两页（固定时钟基线）。仅登记这两页、其它示例仍要求收敛；`TestAnimatedSamplesSmoke`、`samples/button` 与 `TestDemoViewsRenderAllThemes` 复跑 PASS。
- 截图：首轮 `TestControlScreenshots` 仅 `button-08`（加载中状态）和 `select-15`（开关加载中）各 light/dark×standard/compact 共 **8张**变化，其余1548张不变；验路径后删8张重生成，screenshot复跑 PASS仍1556张。目检亮标准/暗紧凑 Button 与 Select（实际 Switch）页面：主色/白字/灰字、大中小档的细弧加载图标正常。Gallery 整页 `TestGalleryBaselines` PASS无变化。完整 `ant` PASS；gofmt、`git diff --check`、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...`（0 issues）、ant/ant-mobile apidiff、docsite 覆盖测试均通过，最终全仓 `go test ./... -count=1 -timeout 300s` 全绿。

### 162.4 仍保留 / 边界

- 本轮只换 Button/Switch 的 loading 指示器形态、颜色继承/尺寸与1s旋转；不改 loading 语义（拦点击仍可聚焦、disabled 区别）、其它图标/普通态/状态色、尺寸/布局、Wave、回调、API。未新增自定义 loading icon/delay（antd loading 对象 delay）配置面；Button CSSMotion 入场/离场过渡未实现（无动态 loading signal）。逐帧/面积断言仅 Light standard 的 ButtonText/标准 Switch；Dark/Compact 靠8张基线+目检覆盖，未做暗色/紧凑逐帧像素断言；Switch 小号/SwitchWithLabel未单独逐帧断言。
- 旧 backlog（Notification content 容器600ms+200ms delay、Menu当前固定inline无适用几何、ghost退场内容子树、ReduceMotion引擎其它属性、Tooltip mouseLeaveDelay100ms、NumberInput 无 handleVisible 配置面、TextInput 长值编辑横向滚动仍 MyGo 上游、ant-mobile 未移植 API 等）仍保留；整体 goal 保持 active。

## 163. Round 155：QRCode loading 覆盖层对齐 antd 默认 Spin 四圆点（替换静态 LoadingOutlined；20px 居中旋转+相位脉冲）（2026-12-27，goal round 155）

### 163.1 差距与 antd 依据

- 本地 `ant/qrcode.go:196-197` 的 `QRCodeLoading` 覆盖层原画**静态** `Icon(IconLoading, IconSizeDIP(t.Space(8)), Accent)`（32px LoadingOutlined 单弧、无动画）。antd 6.7.2 `es/qr-code/QrcodeStatus.js:6-7,27`：`import Spin from '../spin'`，`const defaultSpin = <Spin />`，`defaultNodes.loading = defaultSpin`；`qr-code/index.js:117-125` 在 `status !== 'active'` 时把 `QRcodeStatus` 放进 100% 覆盖层。也就是说 QRCode loading 用的是 **Spin 的默认四圆点 Looper**，不是 Button/Toast 的 LoadingOutlined，也不是本地原来的静态单弧；`qr-code/style/index.js:24-37` 的 cover 居中布局本地已有。
- 旧探针（360×300 Light、默认160px码面板、`QRCodeStatus(QRCodeLoading)`，`.audit/r164-qrcode-before.log`/`.audit/r164-qrcode-before.png`）：`Animating=false`、`FrameRequested=false`（继续 Advance 100/100/700ms 仍为假），`AccessAll` 没有 RoleProgress（旧图仅是 Image 图标）；截图确认旧态是偏居右上的蓝色 LoadingOutlined 单弧，而非四点。Round153 的 `Spinner()` 已是主题驱动四圆点，可直接复用。

### 163.2 实现

- `ant/qrcode.go:200`：`case QRCodeLoading` 改调用包内 `Spinner()`，删除静态 `Icon(IconLoading, ..., t.Space(8), ...)`。该分支仍位于既有 `cover` 的 `Align(Center)+Justify(Center)` 内；cover 仍是 `Surface.Alpha(.96)`、覆盖真实码图（淡QR背景仍可见）、圆角/内边距不变。`Spinner()` 不带 Tip/Center，用它默认的 `Column` 与 `Gap` 单子项不改变居中；内部为 Round153 的 20px（紧凑15px）holder、四角9px（紧凑6.75px）圆点、Accent、整体45→405° 1.2s linear无限旋转 + 每点 `.3→1` 1s alternate、延迟0/.4/.8/1.2s。
- 无新增/修改导出 API；`QRCodeStatusKind`、选项、覆盖层文案/刷新按钮、active/expired/scanned、空内容/编码失败占位、QRCodeColor/BgColor/Bordered/ErrorLevel/Icon 等全部不改。ReduceMotion 继承 `ant.Spinner` §161：旋转停在405°≡45°，NonMotion透明度脉冲继续请求帧；本轮未另写 QRCode 的 RM 逐帧断言。

### 163.3 验证（日志 `.audit/r164-*`）

- 新探针（`.audit/r164-qrcode-after.log`/`.audit/r164-qrcode-after.png`）：`Animating=true`、`FrameRequested=true`，RoleProgress bounds `{X:166.30217,Y:79.302155,W:27.395676,H:27.395676}`（旋转包围盒），中心(180,93)，截图已是居中的四点蓝点。替换前同条件 `anim/req=false` 且无 RoleProgress，旧图可见单弧。
- 正式 `ant/uiux_qrcode_loading_spinner_test.go:82::TestUIUXQRCodeLoadingSpinLooper`（360×300 Light，默认QRCode内容+QRCodeLoading）：首帧 RoleProgress bounds `{X:166.05591,Y:79.05591,W:27.888184,H:27.888184}`、中心(180,93)，四连通蓝调圆点（覆盖层专用阈值：RGB和<700且B>R+20；淡QR灰最低245/RGB和735被排除）。四点质心半径7–8.6（20px holder四角），首帧最深墨色和630–649（delay0约646，基线654）。`Advance(200ms)`→age232ms：仍四点、最亮646→**591**、至少3点质心移动>2px、继续请求帧。`Advance(968ms)`→age1216ms四点仍在且整图与初始不同（脉冲相位不同，旋转已回到同角）；`Advance(5984ms)`→age7216ms，1216与7216（相隔整6s=旋转5圈+各点3个2s脉冲周期）**整图逐字节相同**，全程`Animating/FrameRequested=true`。各次 Advance 的 refresh16ms 与 Round153 同账（16→232→1216→7216）。
- 既有 `go test ./ant -run QRCode -count=1`（含 `TestQRCodeStatusOverlay`、`TestUIUXQRCodeErrorLevel`、`TestUIUXQRCodeIcon`）与完整 `ant` PASS；旧 loading 测试只验无过期/扫描文案，本轮新增四圆点/居中/动画帧回归。临时 `ant/r164_qrcode_spinner_probe_test.go` 已删。
- 截图：首轮 `TestControlScreenshots` 仅 `extra-43`（`samples/extrademo::QRCodeOptionsDemo`，标题“二维码状态与配色”）light/dark×standard/compact 共 **4张**变化，其余1552张不变；验绝对路径删4张重生成，screenshot复跑 PASS仍1556张。目检亮标准/暗紧凑：loading 卡片是居中的四个蓝点（暗/紧凑按 Spinner 主题缩放），其他过期/扫描/红码/纠错/图标页正常。Gallery 整页 `TestGalleryBaselines` PASS无变化。
- 该页旧静态图标不在 `samples/golden_test.go::animated`；现已在 `samples/golden_test.go::animated` 与 `samples/animated_test.go::endlessAnimations` 增 `缺口控件/二维码状态与配色`（原因：QRCode loading 的 Spin 四圆点旋转+相位脉冲持续请求帧）。`TestAnimatedSamplesSmoke -v` 实际运行该子测且 PASS；其它示例仍要求收敛。`samples/extrademo` 无单独测试文件。
- 静态门禁：gofmt、`git diff --check`、`go vet ./...`、`go run ./internal/check`（样式铁律）、`golangci-lint run ./...`（0 issues）、ant/ant-mobile apidiff、docsite覆盖测试均通过；最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（含 QRCode、新建`uiux_qrcode_loading_spinner_test.go`、samples/typography/gallery等）。

### 163.4 仍保留 / 边界

- 本轮只改 `QRCodeLoading` 默认覆盖图标为 Spin 四点；未新增 antd `statusRender` 自定义覆盖层 API、QRCode 传入自定义 Spin indicator/tip/size 的配置或 `type` 等未移植项；expired/scanned/active 的文案、刷新 Button、码图颜色/边框/图标/纠错均不变。逐帧/像素断言仅 Light standard 默认尺寸；Dark/Compact 由4张基线+目检覆盖，RM 由 `ant.Spinner` §161覆盖而非 QRCode 专用断言。旧 backlog（Notification content 容器600ms+200ms delay、Menu当前固定inline无适用几何、ghost退场内容子树、ReduceMotion引擎其它属性、Tooltip mouseLeaveDelay100ms、NumberInput 无 handleVisible 配置面、TextInput 长值编辑横向滚动仍 MyGo 上游、ant-mobile 未移植 API 等）仍保留；整体 goal 保持 active。

## 164. Round 156：ant-mobile 旧 Loading 别名纠正为 DotLoading（三点跳动），不再误返 SpinLoading（2026-12-27，goal round 156）

### 164.1 差距与 antd-mobile 依据

- antd-mobile v5.43.0 的旧入口在 `.audit/antd-mobile-5.43.0/package/es/components/loading/index.js`：首行 `// Deprecated`，导入 `../dot-loading/dot-loading.css` 与 `{DotLoading}`，**默认导出 DotLoading**；`loading/index.d.ts` 也写 `LoadingProps = DotLoadingProps`。`dot-loading/dot-loading.js` 是三个 `rect`（20/46/72，y16，宽高8，rx2）的 SMIL y 关键值 `16;6;26;16;16`、2s、begin0/.2/.4s，即三点跳动。也就是说旧 `Loading` 不是 SpinLoading 的环弧别名。
- 但本地 `ant-mobile/loading.go:74` 原 `func Loading(...) { return SpinLoading(...) }`，顶部注释与 godoc 都误称 Loading 是 SpinLoading 别名；而 docs/16 `:103,:114` 自己一直写 `Loading` 即 `DotLoading` 别名、两者同一实现。这个文档/实现矛盾造成旧入口的可见形态、尺寸与角色全部错误。旧探针 `.audit/r165-loading-alias-before.log`（Light、Column padding24/Gap12、同参数）：`Loading==DotLoading:false`、`Loading==SpinLoading:true`、`Animating=false`、`FrameRequested=false`；旧 Loading 暴露 RoleProgress bounds `{X:24,Y:24,W:32,H:32}`，`.audit/r165-loading-alias-before.png` 目检为环弧，而同页旁路 Dot 才是三点。`LoadingSizeDIP` 旧注释“Spin/Loading 默认32，Dot跟随主字号”也随错误别名字义错位。

### 164.2 实现

- `ant-mobile/loading.go:74-79`：`Loading(opts ...LoadingOption)` 改为 `return DotLoading(opts...)`，并更新 godoc：它是 antd-mobile 旧 loading 入口的兼容别名、等同 DotLoading、不是 SpinLoading；按上游标 `Deprecated`，需要环弧请显式 `SpinLoading`。顶部文件注释与 `LoadingSizeDIP` 的默认尺寸说明同步更正（Spin 默认32；Dot/Loading 跟随主字号）。
- 导出签名与 `LoadingOption` 体系不变，旧 `LoadingSizeDIP` / LoadingColor / LoadingText / LoadingAriaLabel 继续作用于 DotLoading：默认或自定义尺寸、颜色、文案、AriaLabel 的旧调用都改走既有三点实现。`SpinLoading`（环弧0.8s旋转+1.2s呼吸）与 `DotLoading`（三点SMIL等效2s跳动）本体未改；`Loading` 不再暴露 Spin 的 RoleProgress（DotLoading 本是无 role 的绘制元素，上游 Dot 也无显式 role；未额外加，避免自造语义）。
- `ant-mobile/inventory_test.go:91` 注释改为“DotLoading 旧别名”；`ant-mobile/coverage_test.go` 的误称“DotLoading/SpinLoading同一实现的两名”改为各自构建冒烟 `TestLoadingKindsRender`，旧 Loading 等价由新正式回归保护。没有新增/删除/改签导出 API，samples 的 LoadingDemo 仍用旧名以展示兼容入口，未改示例元数据。为保留标准 `Deprecated:` 标记并保持静态门禁0 issue，`gallery-mobile/states.go:255` 与 `samples/mobile/demos_extra.go` 的 `LoadingDemo` 中4个有意展示旧别名的调用各自加带原因的 `//nolint:staticcheck`（`nolintlint` 确认确有对应告警）；不是全局关闭 SA1019。

### 164.3 验证（日志 `.audit/r165-*`）

- 改后同探针 `.audit/r165-loading-alias-after.log`：`Loading==DotLoading:true`、`Loading==SpinLoading:false`，不再有 RoleProgress；`.audit/r165-loading-alias-after.png` 目检旧 Loading 为三个圆角块、旁路 SpinLoading 仍环弧，符合上游。
- 正式 `ant-mobile/uiux_loading_alias_test.go:23::TestUIUXMobileLoadingAliasDot`：同一220×160 Light窗口渲染 `Loading`/`DotLoading`/`SpinLoading`（前缀 Column padding24 gap12），四组 default、SizeDIP20、Color+SizeDIP28、Text(“正在加载…”) + AriaLabel。断言首帧 `Loading` 与 `DotLoading` **逐字节一致**，与 `SpinLoading` 不相同；`Loading` 无 RoleProgress、对照 Spin 有；`tt.Advance(300ms)`（再加 refresh16ms）后 Loading 与 Dot 仍逐像素一致，覆盖三点跳动推进。四子测 PASS。旧实现 `Loading==Spin` 会在首组立刻失败。
- 原有 `ant-mobile` 完整套件（含 inventory/coverage/complete 与16张 mobile golden）通过；`samples/mobile` 与 `gallery-mobile` 通过，未出现需重拍基线（移动 golden 组与现有截图未包含 LoadingDemo 的四主题静态图）。旧 `LoadingDemo` 页面在运行时随别名纠正而变为三点；正式逐字节保障在上测。临时 `ant-mobile/r165_loading_alias_probe_test.go` 已删。
- 静态门禁：gofmt、`git diff --check`、`go vet ./...`、`go run ./internal/check`（样式铁律）、`golangci-lint run ./...`（0 issues，含 nolintlint）、ant/ant-mobile apidiff、docsite覆盖测试均通过；最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（含 ant-mobile、samples/mobile、gallery-mobile、16张 mobile golden与1556张桌面截图）。无 golden/API签名基线变化。

### 164.4 仍保留 / 边界

- 本轮只纠正旧 `Loading` 别名的目标控件、相关注释/文档，并加等价回归；不改 SpinLoading/DotLoading 的绘制、动画、颜色/尺寸 token、任何其它 ant-mobile 导出或示例元数据。`Loading` 被按上游标为 Deprecated 但保留为导出兼容入口；原先把它当环弧用的调用方需改用 `SpinLoading`（这是上游本来就如此）。未给 DotLoading 加 RoleProgress、没有新增自定义别名/延迟/加载内容 API。
- 本轮逐字节/动态像素断言在本地标准Light、同布局同参数下；Dark/Compact、不同 DPI/尺寸的非默认组合仍由既有移动 golden/目检覆盖，本轮未另写。旧 backlog（Notification content 容器600ms+200ms delay、Menu当前固定inline无适用几何、ghost退场内容子树、ReduceMotion引擎其它属性、Tooltip mouseLeaveDelay100ms、NumberInput 无 handleVisible 配置面、TextInput 长值编辑横向滚动仍 MyGo 上游、ant-mobile 未移植 API 等）仍保留；整体 goal 保持 active。

## 165. Round 157：ant-mobile SpinLoading / DotLoading 动效逐帧回归（2400ms / 2000ms整周期逐字节闭环；ReduceMotion静止）（2026-12-27，goal round 157）

### 165.1 对账与测试缺口

- docs/16 §12.6.1/§12.7 已记录 `SpinLoading` 补0.8s匀速旋转 + dashoffset 80↔30/1.2s + square端点，`DotLoading` 2s三点跳动复核一致；本轮对照上游源码确认实现参数没有新偏差：
  - `.audit/antd-mobile-5.43.0/package/es/components/spin-loading/spin-loading.css`：`.adm-spin-loading-svg` `animation: adm-spin-loading-rotate 0.8s infinite linear`（0→360°）、外框32×32；`spin-loading.js`：circle r15/strokeWidth2/strokeLinecap square，`useSpring({from:{percent:80},to:{percent:30},loop:{reverse:true},config:{duration:1200}})`，`strokeDashoffset: percent`。本地 `ant-mobile/loading.go:82::spinIndicator` 的 `now%800` 旋转、`now%2400` 三角呼吸、30↔80 dashoffset、r15、stroke=size*2/32、SquareCap 与之一致；`Painter.Fill` 的第三参已核实是圆角半径。
  - `dot-loading.js`：`svg height=1em viewBox='0 0 100 40'`，三个 rect x20/46/72 y16 宽高8 rx2，`<animate attributeName=y dur=2s begin=i*.2s repeatCount=indefinite values='16;6;26;16;16' keyTimes='0;.1;.3;.4;1'>`。本地 `ant-mobile/loading.go:202::dotLoading` 的 y关键段/相位取模/`2*1em/40`缩放/`rect.radius2`与之一致（`mathFloor`只用于相位模2s）。
- 但此前只有构造/静态尺寸颜色测试与 Round156 的别名逐字节比较，没有正式验证它是否真的按这两个周期动。`.audit/r166-loading-motion-probe.log` 记录实际：Light token `FontSizeMain=13`、`Weak=(153,153,153)`；Tester 下推进后像素有变，但 `Animating=false`、`FrameRequested=false`（两者由 `Draw` 中 `Painter.RepaintAfter(16ms)` 定时重绘驱动，不走 `ui.Loop`，属既有架构不是缺口）。周期探针 `.audit/r166-loading-cycle-probe.log`：Spin 2400ms、Dot 2000ms 后 `diffBytes=0`。

### 165.2 新增回归（仅测试；无生产代码变更）

- 新 `ant-mobile/uiux_loading_motion_test.go:24::TestUIUXMobileLoadingMotionCycles`：复用 `renderLoading`（Light、220×160、Column padding24 gap12），分 SpinLoading/DotLoading 两子测；首帧拷贝 RGBA，推进中段后再校验。
  - SpinLoading：首帧 age16ms → `Advance(784ms)` 后 elapsed800ms；因0.8s旋转相位相同但1.2s呼吸仍在变（offset79.33→46），整窗 **375字节变化**（阈值≥20），证明并非只靠整体转动。再 `Advance(1584ms)`（+refresh16）到 elapsed2400ms（0.8s转3圈、1.2s呼吸2个往返）整图逐字节等于初态。
  - DotLoading：`Advance(484ms)` 后 elapsed500ms，三个块在 pulling 不同相位（y16→约21.8/11.8/10.2）， **96字节变化**；再 `Advance(1484ms)` 到 elapsed2000ms（SMIL三块各完成一整周期）整图逐字节等于初态。两子测PASS；不把运行时 `Animating/FrameRequested=false` 当失败，因为测试断言的是 `Advance` 后图像与重绘驱动结果。
- 新 `ant-mobile/uiux_loading_motion_test.go:64::TestUIUXMobileLoadingMotionReduceMotion`：`SetReduceMotion(true)` 下 SpinLoading/DotLoading 首帧后 `Advance(484ms)`（+500ms）整图逐字节不变，且 `Animating=false`、`FrameRequested=false`。沿用文档既有「系统减弱动态时静止」目标，不改变原 Draw 判断。
- 测试辅助 `uiux_loading_motion_test.go:12::uiuxCopyLoadingImage` 只是拷贝 `image.RGBA.Pix/Rect`，不改任何库行为。临时 `ant-mobile/r166_loading_motion_probe_test.go` 已删除，日志 `.audit/r166-*`。

### 165.3 验证与仍保留边界

- 完整 `ant-mobile` PASS（含新两测、旧 loading alias/颜色/尺寸/构建测试与16张 mobile golden）。本轮无生产行为改动、无公开 API/类型变更、无截图基线变化（桌面1556与移动 golden 均不变）。静态门禁（gofmt、diff-check、go vet、internal/check、golangci-lint 0 issues、ant/ant-mobile apidiff、docsite覆盖测试）全过；最终全仓 `go test ./... -count=1 -timeout 300s` 全绿。
- 本轮仅固化「默认 Light standard 同布局下，SpinLoading/DotLoading按整周期像素回位、中段确实变化、RM静止」这几个可观察不变量；没有断言每条弧的逐帧角度/每点y的亚像素值、Dark/Compact/HighContrast、自定义尺寸/颜色的逐帧曲线，也未改变 `Painter.RepaintAfter` 驱动架构或降低运行时帧代价。旧 backlog（Notification content 容器600ms+200ms delay、Menu当前固定inline无适用几何、ghost退场内容子树、ReduceMotion引擎其它属性、Tooltip mouseLeaveDelay100ms、NumberInput 无 handleVisible 配置面、TextInput 长值编辑横向滚动仍 MyGo 上游、ant-mobile 未移植 API 等）仍保留；整体 goal 保持 active。

## 166. Round 158：Table 展开图标改为 antd 空按钮方框 + 两线独立旋转，纠正 Right chevron 近似与错误 hover 底色（2026-12-27，goal round 158）

### 166.1 对照：真实默认展开图标不是 SVG 图标

- antd 6.7.2 `es/table/ExpandIcon.js:6-33` 的 `InternalExpandIcon` 只渲染空 `<button>`（`ant-table-row-expand-icon`，按状态加 `-expanded`/`-collapsed`，`aria-expanded`、展开/收起读屏名）；没有在默认分支渲染 `PlusSquareOutlined`/`MinusSquareOutlined`。bundle 里存在这些图标定义不代表 Table 默认使用。`es/table/style/expand.js:47-87` 的规则才是真图形：
  - 空 button 先套 `operationUnit(token)`，再设宽/高 `expandIconSize`、`color: inherit`、`lineHeight`、`background: tableExpandIconBg`、`border: tableBorder`、`borderRadius`、`transform: scale(expandIconScale)`；`:focus/:hover/:active` 只把 `borderColor` 设为 `currentcolor`。
  - `&::before, &::after` 绝对定位、`background: currentcolor`、`transition: transform 300ms ease-out`。`::before` 水平线：`top=expandIconHalfInner`、左右各让 `expandIconLineOffset`、高 `lineWidth`；`::after` 竖线：上下各让 `expandIconLineOffset`、左 `expandIconHalfInner`、宽 `lineWidth`、基础 `rotate(90deg)`。折叠态 `::before rotate(-180deg)`、`::after rotate(0deg)` 合成方框「+」；展开态 before 0°、after 90° 两线都水平合成「−」。
- `es/table/style/index.js:195-196,234`：`expandIconHalfInner = controlInteractiveSize/2 - lineWidth`（标准8-1=7）；`expandIconSize = 2*halfInner + lineWidth*3`（17）；`expandIconScale = controlInteractiveSize/expandIconSize`（16/17，视觉16×16）；`:26` 的 lineOffset 为 `paddingXXS-lineWidth`（4-1=3）。`expandIconBg: colorBgContainer`（`:225`，Surface）；`borderColor: colorBorderSecondary`（`:213`）→`tableBorderColor`（`:286`）。
- `es/style/index.js:145-165` 的 `operationUnit`：`transition: all motionDurationSlow`（300ms CSS 默认 ease），hover/focus `colorLinkHover`、active `colorLinkActive`，背景是 `none`。被 expand 的 base `color: inherit` 覆盖 idle 文本色，但 hover/focus/active 伪类保持；因此三态是“描边+两线一起由 currentcolor 变色”，**不改背景**。
- 本轮前本地偏差：Round75/§83 用32×32按钮上12px `Right` chevron 旋转0°→90°近似（无方框、无两条独立线）；Round114/§122 又把 hover 改成 `FillSecondary` 底色。两者都已在 §83.4/§122.4 加注关闭；本轮以真源替换，不改历史记录。

### 166.2 实现

- `ant/table.go:47` 新增私有 `tableExpandLines{before, after *ui.Animated}`；`:322-334` 在 `ui.Dynamic` 外为每个分支行预建持久 `AnimateTo`：before 折叠−180°/展开0°，after 折叠0°/展开90°，都走既有 `tableExpandArrowMotion`（`:35` 300ms `EaseOutCSS`）。tbody 随展开集合重建后仍读同一对 Animated，不丢补间。
- `ant/table.go:513-587`：用 `lw=internal.LineWidth`、`interactive=t.Space(4)` 算 `halfInner=interactive/2-lw`、`iconSize=halfInner*2+lw*3`、`lineOffset=t.Space(1)-lw`。ButtonBase 逻辑宽高 `iconSize`、padding0、圆角 `t.Radius`、`Background(Surface)`、`BorderWidth(lw)`、`BorderColor(edgeAnim.Get())`、整体 `Scale(interactive/iconSize)`；标准逻辑17→视觉16，紧凑12逻辑→视觉12；Role/Label/焦点/点击/`expandSet.Toggle` 语义不变，命中 bounds 随视觉变16（紧凑12），与 antd 的缩放盒一致。无 API/行高/列宽/缩进/子行出现时机变更。
- 颜色：新增 hover/press/focus 信号（OnHover/OnPress/OnFocus），两份300ms `EaseCSS` 的 `AnimateColorTo`。线目标 `inkTarget`：press→`ActiveColor(t, t.Accent)`（colorLinkActive），hover或focus→`HoverLightColor(t, t.Accent)`（colorLinkHover），否则 `style.Palette.Text`；描边 idle→`internal.BorderSecondary(t)`，三态→同一个 `inkTarget()`。两线 `Background(inkAnim.Get())`、描边 `edgeAnim.Get()`，border 与两线同步补间；按钮底色固定 `Surface`，无 hover 底色。
- 两条线是 button 的真实绝对定位子 `ui.Box`（对应 ::before/::after）：before `Left(lineOffset),Top(halfInner),Width(inner-2*lineOffset),Height(lw)`；after `Left(halfInner),Top(lineOffset),Width(lw),Height(inner-2*lineOffset)`，其中 `inner=iconSize-2*lw`。各挂 `style.Rotate(func(){lines.before/after.Get()})`：与 CSS 一样绕线自身中心旋转，且该样式绑定让 MyGo 的 `Animated` 持续请求帧（DrawOver 里直接读 `Animated.Get` 不会驱动样式帧，最终实现未用 DrawOver）。两线1px、底色 currentcolor，原生 border 画方框。

### 166.3 验证、像素证据与截图

- 临时探针（已删，日志 `.audit/r167-expand-weights-probe.log` 等）：旧实现按钮 bounds `{X:17,Y:77.71631,W:32,H:32}`，内区深色仅 `5×8/8×7` 的 Right 竖向 chevron。新实现标准 Light/Dark bounds均16×16、Light compact 12×12；idle RGB：Light 线`{17,17,17}`/边`{248,248,248}`/底`{255,255,255}`，Dark 线`{235,235,235}`/边`{33,33,33}`/底`{20,20,20}`，紧凑 Light 线17/边248/底255。
- 新正式 `ant/uiux_table_expand_plus_minus_test.go:60::TestUIUXTableExpandArrowRotation`（保留原名，文件从旧 arrow_motion 改为 plus_minus）：600×320 Light standard、Column padding16、1父2子。断言视觉16×16、上下边框非白/外角白/内部白；内缩3px按`255-R`权重：idle 行1078/列1932（列>行=方框「+」）。点击「展开行」FrameRequested真，逐`Advance(16ms)`共9轮，样本含 `(455,742)`→`(420,1260)`→`(451,682)`→`(519,402)`→`(698,339)`→`(822,281)`→`(1056,258)`→终态`(1288,262)`，中间帧既非+/−且≥6帧，终态行>列=「−」，子行出现、读屏名变「收起行」。点击后焦点/hover使中心线为链接蓝；鼠标移出仍聚焦，400ms后保持蓝。点击「收起行」逐帧回程，终态`(712,1274)`列>行回「+」，子行隐藏、多帧中间态，反向断言完整。
- 新正式 `:199::TestUIUXTableExpandIconHoverColorTransition`：idle 线`{17,17,17}`、描边中性、底白；移入按钮后 FrameRequested/Animating真，首帧线`{27,35,44}`已非硬切，随后`{57,90,127}`→`{98,164,235}`→终态`{105,177,255}`，描边`{248}`→`{241,244,249}`→`{217,233,251}`→`{185,218,254}`→终态`{179,215,254}`（抗锯齿后的链接蓝），多帧中间色存在；按钮内部 `(x+4,y+4)` 全程 Surface 白（不再 FillSecondary）。移出按钮仍在行内时线精确回`{17}`、描边非蓝（行 hover 底下抗锯齿为247）；指针移出整行退掉行 hover 后线/边逐RGB精确等 idle。`Tester.Focus` 发起300ms至链接蓝并经过中间色，验证 `:focus` 路径。临时探针 `ant/r167_expand_geom_probe_test.go` 已删、日志/前后图 `.audit/r167-*`（ignored）。
- 截图：1556 张 `TestControlScreenshots` 中仅 `extra-38` 四主题（Light/Dark × standard/compact）变化，确认绝对路径后删旧并重生成，尺寸依次 Light-std 6077→6460、Dark-std 6190→6633、Light-compact 5662→6005、Dark-compact 5742→6140 字节；目检四图为浅灰圆角方框+深色「+」，原 `>` 消失，Dark为深底白线灰边、紧凑缩小；余1552张不变。`go test ./ant -count=1`、`TestControlScreenshots` 重跑、`go test ./gallery -run '^TestGalleryBaselines$'`均 PASS（Gallery页面基线不变）。

### 166.4 验证收尾与仍保留边界

- 静态门禁全过：gofmt clean、git diff --check、`go vet ./...`、`go run ./internal/check`（样式铁律）、`golangci-lint run ./...`（0 issues；首轮提示的 S1021 `var toggle` 已合并声明修复）、ant/ant-mobile apidiff、`go test ./tools/docsite -run '^TestSamplesCoverExportedAPI$'`。新正式两测 `-count=3` 稳定 PASS；最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（含 ant、samples、gallery、docs/tutorial、tools 与 mobile 各包）。无 API/公开签名变化，无除上述四张之外截图变化。
- 新一轮正式像素形状/颜色回归固定默认 Light standard 同布局；Light compact、Dark standard/compact 由临时探针与四张新 golden 目检覆盖，不逐像素断言每个主题。`pressed→ActiveColor` 的信号与目标色已实现，但 `Tester.Press` 只有一次性 press+release，无 held-down 中间帧正式回归；focus 已测（Tester.Focus 及点击移出持久蓝）。
- 本轮不改 antd 自定义 `expandIcon` 渲染、表头展开全部行、Table filter/fixed/其它 transition、行高/列宽/缩进或展开子行出现动画；不改 MyGo ReduceMotion 边界（moves直达、Colors仍平滑）。旧 backlog（Notification content 容器600+200ms、Menu当前固定inline无适用几何、ghost退场内容子树、ReduceMotion引擎其它属性、Tooltip mouseLeaveDelay100ms、NumberInput无 handleVisible配置面、TextInput长值编辑横向滚动仍MyGo上游、ant-mobile未移植API等）继续保留；整体 goal 保持 active。

## 167. Round 159：NumberInput 补齐 antd `controls` 布尔开关（controls=false 无步进列、输入恒宽，键盘↑↓仍步进）（2026-12-27，goal round 159）

### 167.1 对照与缺口

- antd 6.7.2 `es/input-number/index.js:43,71-76`：公开 prop `controls` 默认 true；`mergedControls = !controls || mergedDisabled || readOnly ? false : controls`。布尔 false（以及 disabled/readonly）时 `:120` 给 root 加 `without-controls`；`:84-87` 还支持对象 `{upIcon,downIcon}` 自定义图标。`style/index.js:289-297` 对 `:not(-without-controls)` 才给 suffix 加 `marginInlineEnd: handleVisibleWidth`（hover/focus 时变 `handleWidth`）；无控件时输入区按普通左右内边距使用。
- 本地已有 `handleVisible="auto"`（动作列隐藏0→hover/focus 22px，200ms）及 disabled/readonly 不渲染，但没有 antd 公开 `controls=false` 的配置面，调用方无法永久隐藏步进按钮。`NumberInputControls(bool)` 是兼容新增 `ControlOption`，默认不传仍为 true（既有 auto 收展不变）；`NumberInputControls(false)` 对应 antd controls=false。组件 token `handleVisible:true` 的全局配置仍没有入口，自定义 up/down 图标对象也不在本轮。

### 167.2 实现

- `ant/control.go:66-67` 私有 `controlConfig.numControlsOff`；`:116-121` 新增 `NumberInputControls(b bool) ControlOption`，写 `numControlsOff=!b`（nil 仍由统一 applyOptions 跳过）。导出的 godoc 标明默认 true、false 只隐藏步进列而保持范围/步长/键盘/OnChange，以及对象图标暂不支持。
- `ant/input.go:870`：`framePadR` 仅当 `!disabled && !readonly && !numControlsOff` 时为0；controls=false 恢复普通右内边距（标准11px）。`:1074`：只有同一条件才构建动作列与 Up/Down 按钮。其余输入框/Track/边框/焦点环、`stepBy` 的 clamp/step/OnChange 与 `:980-993` 的 `OnTextKey` ↑/↓ 完全不动。没有步进列时也不再有那两个 `RoleButton` 节点，而不是仅透明度0。

### 167.3 验证与截图

- 临时探针 `.audit/r168-numberinput-controls-probe.log`（已删 `ant/r168_numberinput_controls_probe_test.go`）：360×180 Light、Column padding24、值3、Range0–10/Step1；默认与显式 true 初始/移入/hover停稳/聚焦停稳输入区宽 `72→72→51→51`，inc/dec各1；controls=false 为 `66→66→66→66`（恢复左右内边距后的恒宽）、inc/dec始终0，hover/focus 仅剩边框色过渡并停帧。controls=false 聚焦后 `tt.Key(0,ui.KeyUp)` 3→4，两次 `KeyDown` 4→2，值/信号照常变化。
- 新正式 `ant/uiux_numberinput_controls_test.go:20::TestUIUXNumberInputControlsOption` 三子测 default / controls-false / controls-true：断言输入区宽、步进按钮存在性（成对且同宽）、hover 当帧未提前收展、hover停稳停帧；false 还断言移出/聚焦仍无按钮、输入区恒宽66、停帧及键盘↑→4、↓↓→2。既有全套 NumberInput 自动显隐/悬停高度/聚焦/颜色/点击回归仍通过。
- 示例 `samples/input/demo.go:91` 描述更新、`:943::NumberStepperDemo` 增加第二只 `NumberInputControls(false)` 输入（`:954`，AriaLabel「无步进按钮的数字输入」）。1556 screenshot 仅 `input-11`（数字步进示例）四主题变化：Light-std 3539→4058、Dark-std 3586→4039、Light-compact 3468→3973、Dark-compact 3506→3807 字节；核对绝对路径后删除重生成、目检通过（两只自然宽输入3与7，上下排列无裁切，第二只无步进列），余1552张不变。`go test ./samples -run '^TestControlScreenshots$'` 重跑 PASS；`go test ./tools/docsite -run '^TestSamplesCoverExportedAPI$'` 已覆盖新 Option。

### 167.4 边界与收尾

- 只新增 controls 的布尔公共形态；不实现 antd `controls={{upIcon,downIcon}}` 对象、不新增组件 token `handleVisible:true` 配置、不改变默认 auto/disabled/readonly 行为或数字框宽度90/布局。正式回归为 Light standard 360×180 同布局；暗/紧凑截图由 input-11 四张 golden 覆盖。按钮点击/悬停高度等既有回归不变。旧 backlog（Notification 容器600+200ms、Menu固定inline、ghost、ReduceMotion其它属性、Tooltip离场100ms、NumberInput handleVisible token、TextInput长值滚动、ant-mobile未移植API等）保留；整体 goal active。静态门禁全过：gofmt clean、git diff --check、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues、ant apidiff 仅报告 `Compatible changes: NumberInputControls: added`（ant-mobile无变化）、docsite `TestSamplesCoverExportedAPI`；最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant 19.744s、samples 37.599s、gallery、docs/tutorial、tools 与 mobile 各包均 ok）。

> **后续（Round162 §170）：** 本条 controls 对象图标边界已关闭：通过 `NumberInputUpIcon` / `NumberInputDownIcon` 分别覆盖默认 Up/Down（空串回落）；controls=false 仍不显示。组件 token `handleVisible:true` 配置面仍保留。

> **后续（Round164 §172）：** `handleVisible:true` 的常显行为现已通过无参 `ControlOption` `NumberInputHandleVisible()` 提供（不新增组件级 Theme token API）；默认 auto、controls=false 与 disabled/readonly 的隐藏规则不变。

## 168. Round 160：Tooltip 箭头由12×5尖三角改为 antd 圆角楔形（16px宽、外弧4/尖弧2、三段圆弧）（2026-12-27，goal round 160）

### 168.1 对照与缺口

- antd 6.7.2 `tooltip/style/index.js:105-107` 的 `getArrowStyle(token, varRef('arrow-background-color'), {arrowShadow:false})` 决定 Tooltip 箭头无独立阴影；几何在 `style/roundedArrow.js:2-30` 的 `getArrowToken` 与 `:31-78` 的 `genRoundedArrow`：`sizePopupArrow=16`、`unitWidth=8`、`borderRadiusOuter=min(token.borderRadiusOuter,4)=4`、`borderRadiusXS=2`。路径由外角两段 radius4 弧 + 尖端 radius2 弧组成，基线宽16、基线到尖端顶高约5.515；`tooltip/index.js:105-107` 的 `arrowShadow:false` 让它是纯背景填充的圆角楔形。`style/placementArrow.js:10-14` 的 arrowOffset 为12，本地夹取采用同一最小边距。
- 本地 `ant/overlay.go::Tooltip` 旧 `drawTri` 画12×5等腰尖三角（half6/arrow5，基线伸入气泡1px、尖端探出5px），与 antd 的宽圆角楔形显著不同。Slider/RangeSlider 的值气泡 `ant/slider.go::sliderValueBubble` 使用另一套 drawTri，本轮明确不动（§152.4后续已标注）。

### 168.2 实现

- `ant/overlay.go:105-118`：Tooltip 的 DrawOver 改为 `offset=12`（对应 antd arrowOffsetHorizontal/Vertical）、`top=1` 与 `drawArrow(cx,baseY,rotation)`；四方向继续取 `AttachedPlacement().Side`，经 `p.Transform(ui.Rotation(rotation).Around(cx,baseY))` 后 `p.FillPath`：SideBottom（气泡下、箭头向上）rotation0、baseline=r.Y+1；SideTop（气泡上、朝下）180、baseline=r.Y+r.H-1；SideLeft（气泡左、右指）90、baseline=r.X+r.W-1；SideRight（气泡右、左指）−90、baseline=r.X+1。气泡内基线仍重叠1px，颜色统一取既有 `bg`（自定义 TooltipColor 跟随）。
- `ant/overlay.go:134-158` 新增私有 `tooltipRoundedArrowPath(cx,baseY)`：from `(cx-8,baseY)`，左外弧 center(cx-8,baseY-4) r4 角度90→45、直线到尖弧起点、尖弧 center(cx,baseY-3.515) r2 225→315（经过上方270）、直线到右外弧起点、右外弧 center(cx+8,baseY-4) r4 135→90、Close。MyGo `ui.Path` 无 ArcTo，用每弧12段 LineTo 平滑（半径2/4px级别足够），最终包络尖端顶 baseY-5.515。helper 生成向上楔形，四方向由旋转矩阵复用，不改变气泡布局/文本/命中/无障碍/定位逻辑/API。

### 168.3 验证与截图

- 临时探针 `.audit/r169-tooltip-arrow-probe.log` / `probe2.log` 与 PNG `.audit/r169-tooltip-arrow-{top,bottom}.png`（`ant/r169_tooltip_arrow_probe_test.go` 已删）：420×300 Light，锚点顶部时 button={24,24,64.76,32}、tipTop=62、cx56.38；气泡上方5行暗(RGB和<450)宽由顶尖依次 `1,4,6,8,10`（逐行严格增宽、中心偏差≤1.5px），第58行宽4而非旧尖三角的约3；锚点靠底时气泡底约238、按钮顶244，箭头下方4行 `9,7,5,3` 严格递减，y244按钮顶行无暗像素（不与锚点相碰）。旧12×5三角在气泡外最宽约9，不满足新圆角宽楔剖面。
- 新正式 `ant/uiux_tooltip_rounded_arrow_test.go:21::TestUIUXTooltipRoundedArrow` 两子测 `bubble-below-anchor-points-up` / `bubble-above-anchor-points-down`：逐行期望宽、居中、方向、不碰按钮 top，全 PASS；旧 `TestUIUXTooltipArrow` 保留并改“宽16后外侧10px为空”的过时注释、`TestUIUXTooltipHoverDelay100ms` 与 Slider 三角4子测全 PASS；完整 `go test ./ant -count=1` PASS。
- 1556 screenshot 静态受影响16张：`theme-06`、`feedback-15`、`feedback-23`、`feedback-27` 各 Light/Dark×standard/compact；先核对绝对路径删除、重生成，`TestControlScreenshots` 重跑 PASS、目检新图（黑色/蓝色/反色 Tooltip 均为圆角宽楔形且位置正确），其余1540张逐字节不变；总数仍1556。临时探针已删，日志/前后PNG `.audit/r169-*` ignored。

### 168.4 边界与收尾

- 本轮只改 ant.Tooltip 的箭头形状/宽度/夹取边距与圆弧；不实现 antd 整枚 Tooltip 的 dropShadow filter、DOM 传感器/自适应边距/箭头偏移变量或新自定义 tipFormatter API；Slider/RangeSlider 值气泡仍用独立旧12×5三角，其 zoom-big-fast、位置夹取与边界不变。无新 API/布局尺寸/截图数量变化。旧 backlog（Notification 容器600+200ms、Menu固定inline、ghost、ReduceMotion其它属性、Tooltip离开100ms、NumberInput handleVisible token、TextInput长值滚动、ant-mobile未移植API等）保留；整体 goal active。静态门禁全过：gofmt clean、git diff --check、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues、ant/ant-mobile apidiff（ant仍只报上一轮已兼容的 NumberInputControls: added，ant-mobile无变化）、docsite `TestSamplesCoverExportedAPI`；最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant 35.184s、samples 62.937s、gallery 13.474s、docs/tutorial、tools 与 mobile 各包均 ok）。

## 169. Round 161：Slider/RangeSlider 值气泡箭头同步改用 antd 圆角16px楔形（与 Tooltip 共用圆弧几何；旧12×5尖三角关闭）（2026-12-27，goal round 161）

### 169.1 对照与缺口

- antd 6.7.2 `slider/SliderTooltip.js:32-37` 直接渲染 Tooltip 且 `tooltip/hook/useMergedArrow.js` 默认 show=true，因此 Slider/RangeSlider 值气泡的箭头就是 Round160 对齐的 `roundedArrow` 圆角16px楔形（`sizePopupArrow=16`、外弧 r4、尖弧 r2、纯 bg 填充、arrowOffset12），不是旧本地独立尖三角。Round160 §168 只改了 ant.Tooltip 本体，§152.4 明确留下 Slider 自有 drawTri 边界；本轮关闭这个不一致，使两处箭头视觉统一。
- 本地 `ant/slider.go::sliderValueBubble` 因自带 reveal/翻转/水平夹取，不能直接复用 Tooltip overlay，但可在同一 package 复用 Round160 的私有 `tooltipRoundedArrowPath(cx,baseY)`。旧12×5三角的 `half6/arrow5` 与 `clampF(cx,b.X+half+2,...)` 同步淘汰。

### 169.2 实现

- `ant/slider.go:159-177`：arrowOffset/top=12/1；`ax=clampF(cx,b.X+arrowOffset,b.X+bw-arrowOffset)`。正常气泡在上方时 baseY=b.Y+bh-top、rotation180（箭头向下），flipped气泡在下方时 baseY=b.Y+top、rotation0（箭头向上）；baseline 仍伸入气泡1px，颜色仍取 `internal.InverseFill(t).Alpha(reveal)`。
- `:176-181` 用同一 `arrowPath:=tooltipRoundedArrowPath(ax,baseY)`；`p.Transform(ui.Scaling(scale,scale).Around(ox,oy), ...)` 内再 `p.Transform(ui.Rotation(rotation).Around(ax,baseY), ...)` 后 `p.FillPath(arrowPath,inverse)`，使 zoom-big-fast 的 0.8→1 缩放仍绕气泡底/顶中点作用于箭头和文字一起，退场反走亦然。旧 `tri.MoveTo/LineTo` 删除；不改气泡位置、尺寸、padding/text、颜色、翻转规则、水平夹取窗口边界、hover/focus 显隐、ReduceMotion 或 API。

### 169.3 验证

- 临时探针 `.audit/r170-slider-arrow-probe5.log`（已删 `ant/r170_slider_arrow_probe_test.go`）与目检 PNG `.audit/r170-slider-arrow-{single,flipped,range10}.png`：480 Light 标准、range10–99。single值54气泡下方可见尾行 y36..39 暗宽 `9,7,5,3`；range低端10与高端99均为 `10,8,6,4`（水平亚像素略异）；窗口顶部 flipped 的向上箭头 y20..23为 `3,5,7,9`（顶部抗锯齿未过RGB<120暗阈值）。四行剖面均逐行等差2、中心对齐手柄、仍留在夹取后的气泡横向 bbox 内，明显比旧三角更宽更圆。
- 升级 `ant/uiux_slider_bubble_arrow_test.go:35::checkSliderArrowTail`：从旧的“3–6行宽单调、首尾差≥4”改为严格4行、相邻宽差恰2、朝下首行9/10→末行3/4、朝上首行3/4→末行9/10；`:88::TestUIUXSliderValueBubbleArrow` 4个子测（single向下、range低/高端夹取向下、flipped向上）全 PASS，旧12×5三角（如向下8,6,3,1非等差、向上5行）不能满足。全部 Slider 相关测试（翻转、水平夹取/重夹、zoom-big-fast、ReduceMotion、hover/focus、轨道/手柄/点颜色）通过；完整 `go test ./ant -count=1` PASS。
- `TestControlScreenshots` 1556张 PASS且0变化（值气泡只在悬停/聚焦时出现，全静态基线未显示它）；总数/截图不更新。

### 169.4 边界与收尾

- 本轮只替换 Slider/RangeSlider 值气泡箭头形状/宽度与夹取边距并复用既有圆角路径；不改 Tooltip 本体、Slider marks/handles/track、值格式、位置/zoom动效、自定义 tipFormatter 或其它浮层/DOM 传感器；无新 API/签名/公共结构。旧 backlog（Notification 容器600+200ms、Menu固定inline、ghost、ReduceMotion其它属性、Tooltip离开100ms、NumberInput handleVisible token、TextInput长值滚动、ant-mobile未移植API等）保留；整体 goal active。静态门禁全过：gofmt clean、git diff --check、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues、ant/ant-mobile apidiff（ant仍只报上一轮已兼容的 NumberInputControls: added，ant-mobile无变化）、docsite `TestSamplesCoverExportedAPI`；最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant 25.502s、samples 59.170s、gallery 9.910s、docs/tutorial、tools 与 mobile 各包均 ok）。

## 170. Round 162：NumberInput controls 自定义步进图标（NumberInputUpIcon / NumberInputDownIcon；默认 Up/Down，空串回落）（2026-12-27，goal round 162）

### 170.1 对照与缺口

- antd 6.7.2 `es/input-number/index.js:82-83` 在 input 模式默认 `upIcon=UpOutlined`、`downIcon=DownOutlined`；`:85-87` 当 controls 是普通对象时执行 `upIcon=mergedControls.upIcon || upIcon`、`downIcon=mergedControls.downIcon || downIcon`（只给一侧也可，空/未给一侧保持默认）。`:72-76` 仍保证 `!controls || disabled || readonly` 时 mergedControls=false，图标根本不出。对象里图标在 antd 是 ReactNode，本地图标参数统一用 ant SVG 常量字符串（同 ButtonIcon/`Icon(svg)`，如 ant.Plus/ant.Minus）。
- Round159 只加 `NumberInputControls(bool)`，§167.4 明确将 `{{upIcon,downIcon}}` 对象图标留为边界；本轮以两个单属性兼容 Option 表达同一独立覆盖能力，关闭此边界。不是新增泛型对象参数，旧 bool 调用/默认行为不变。

### 170.2 实现

- `ant/control.go:70` 私有 `numUpIcon,numDownIcon string`；`:128-140` 新增
  `NumberInputUpIcon(svg string) ControlOption` / `NumberInputDownIcon(svg string) ControlOption`，分别写对应字段；空串保持默认。godoc注明默认 ant.Up/ant.Down、只替换字形，不改 `NumberIncrease`/`NumberDecrease` 可访问名、尺寸/颜色跟随/步进。
- `ant/input.go:1181-1186` 每个步进按钮 `glyph:=ar.icon`（默认循环的 Up/Down），仅当本方向配置非空且方向匹配时换为 `numUpIcon`/`numDownIcon`，随后仍以既有的 `Icon(glyph, IconSizeDIP(internal.Rem(t,0.55)))` 绘制；Hover/active/disabled色、高度分配200ms、点击/键盘、clamp/step/OnChange、按钮 bounds均不动。`controls=false` 本来就不构建 handlers（`:1074` 条件），传图标也会被忽略，与 antd mergedControls一致。

### 170.3 验证

- 临时探针 `.audit/r171-icon-probe.log`（`ant/r171_icon_probe_test.go` 已删）：360×180 Light、Column pad24、值12、hover 240ms停稳；上下按钮区域各315像素（1260 RGBA字节，bounds相同）。默认 Up/Down 的最小R=102，非白(<230)像素18/35；Plus/Minus的最小R=102，<230像素28/37。只改上时上侧28、下侧仍为默认35且像素逐字节同默认；只改下时下侧37、上侧保持默认18。初版正式测试用<200阈值对Minus得0而误报，探针确认只是抗锯齿较浅，调为<230后全部正确；图标确实绘制非空。
- 新正式 `ant/uiux_numberinput_control_icons_test.go:64::TestUIUXNumberInputControlIcons`：`:14` snapshot 在 hover 稳定后抓上下按钮RGBA，四子测全 PASS——`custom-plus-minus`两侧都相对默认变化、`only-up-plus`只上变、`only-down-minus`只下变、`empty-falls-back`两侧与默认逐字节相同；每组合上下均有深色墨迹>0。既有 NumberInput 自动显隐/高度/焦点/点击/键盘全套通过。`go test ./tools/docsite -run '^TestSamplesCoverExportedAPI$'` PASS（已覆盖两个新导出）。
- 示例 `samples/input/demo.go:91` 描述更新，`:943::NumberStepperDemo`第一只默认输入调用 `ant.NumberInputUpIcon(ant.Plus)` / `ant.NumberInputDownIcon(ant.Minus)`（`:953-954`），第二只仍是 Round159 `controls(false)`。`TestControlScreenshots` 1556张 PASS且0变化（idle动作列隐藏，自定义字形只在hover展开可见）；无golden更新、无截图数量变化。

### 170.4 边界与收尾

- 只新增两个 SVG 字符串字段的公共 Option；不支持任意 ReactNode/`ui.Element` 或 antd `controls={{...}}` 字面对象，不增加组件 token `handleVisible:true` 配置、不改 `NumberInputControls(bool)`/尺寸/布局/其它NumberInput行为或公开旧签名。逐字节验证仅 Light standard 360×180 同参数；暗/紧凑静态不变由原1556基线保证，自定义图标在该主题下仍取既有文字颜色跟随（未另逐帧）。
- 旧 backlog（Notification 容器600+200ms、Menu固定inline、ghost、ReduceMotion其它属性、Tooltip离开100ms、NumberInput handleVisible token、TextInput长值滚动、ant-mobile未移植API等）保留；整体 goal active。静态门禁全过：gofmt clean、git diff --check、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues、ant apidiff 为 `Compatible changes: NumberInputControls / NumberInputDownIcon / NumberInputUpIcon added`（ant-mobile无变化）、docsite `TestSamplesCoverExportedAPI`；最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant 21.643s、samples 50.386s、gallery 9.079s、docs/tutorial、tools 与 mobile 各包均 ok）。

> **后续（Round164 §172）：** 本条“不增加组件 token handleVisible:true 配置”在本轮以冲突项关闭：本地不新增组件级 Theme token API，而新增等价的无参 ControlOption `NumberInputHandleVisible()` 提供常显行为；默认 auto、controls=false 与 disabled/readonly 规则不变。

## 171. Round 163：Popover / Popconfirm 补齐 antd 默认圆角16px楔形箭头（共享 drawPanelArrow；面板同色1px外轮廓适配）（2026-12-27，goal round 163）

### 171.1 对照与缺口

- antd 6.7.2 `es/popover/index.js:11,32,41,51,82-84`：Popover 渲染 Tooltip，`mergedArrow` 由 `useMergedArrow(popoverArrow, contextArrow)` 得到，默认 true；`es/popover/style/index.js:51,84-85` 箭头背景为 `colorBgElevated`，`getArrowStyle(..., {arrowShadow:false})` 仅给箭头本体，`:44` 另在 Popover 根上设 `filter: dropShadowPopover`。`es/popconfirm/index.js:11,28,41,47,96` 同样把默认开启的 `mergedArrow` 传给 Popover。因此两者的默认面板都应有 antd 圆角16px楔形箭头（与 Round160/161 的 Tooltip/Slider 同一 `sizePopupArrow=16`、外弧 r4、尖弧 r2、基线高出约5.515 的 `roundedArrow` 几何）。
- 本地 `ant/overlay.go` 的 Popover 与 Popconfirm 共用 `internal.PopupPanel`（`internal/popup.go:27`：Padding0、Radius t.Radius+t.Space(.5)、BgElevated、1px t.Border、矩形 box-shadow、zoom200ms），原先把返回值直接作为面板，没有 DrawOver 箭头。因此二者在默认放置时都缺少箭头，与 antd 默认视觉不一致。

### 171.2 实现

- `ant/overlay.go:104` 抽出共享私有 `drawPanelArrow(p, panel, anchor, r, bg, border)`：方向读取 `panel.AttachedPlacement().Side`（side 0 时沿用 Tooltip 原逻辑按锚点下缘比较判定），在 SideBottom/SideTop/SideLeft/SideRight 四向分别用 rotation 0/180/90/-90；离气泡边 `top=1` 基线向内重叠，`arrowOffset=12`，锚点中心按 `clampF` 夹在面板边缘内。仍用 DrawOver 画在面板外侧，不占内容布局、不改气泡宽高与位置。
- `ant/overlay.go:146` 的 `tooltipRoundedArrowOutline` 为三段圆弧（每弧12段折线）的**开放路径**，不含闭合基线；`:173 tooltipRoundedArrowPath` 是它 `Close()` 后的填充路径。`drawPanelArrow` 在同一个旋转 transform 内填 `bg`；`border.A>0` 时再以 1px 描这条开放外轮廓，避免横线穿过面板内部。
- `ant/overlay.go:90-91` 的 Tooltip 改调 `drawPanelArrow(..., bg, style.Transparent)`，无描边的深色 Tooltip 行为不变。`:331-333` Popconfirm 与 `:429-431` Popover 在 `panel = internal.PopupPanel(t, panel)` 后挂 DrawOver，统一用 `internal.BgElevated(t)` 填充及 `t.Border` 1px 开放轮廓。
- 适配原因：antd 白箭头由 Popover 根的 `dropShadowPopover` 轮廓光显形（箭头自身 `arrowShadow:false`）；本地 PopupPanel 只有矩形 box-shadow，无路径/轮廓模糊 filter。探针中纯白箭头起初只把锚点按钮下边线“切开”，在白底上几乎不可辨；以面板同色1px开放轮廓近似 antd 轮廓光，让楔形与面板边框自然衔接。这不等于复刻 antd 多层 `filter: drop-shadow(...)`，其近似边界登记在 §171.4。

### 171.3 证据与验证

- 正式回归 `ant/uiux_popover_panel_arrows_test.go:23::TestUIUXPopoverPanelArrows`，`popover` 与 `popconfirm` 两个子测，480×260 Light standard、Column padding24：
  - Popover：点「显示气泡」打开，标题「气泡标题」、正文「这是 Popover 的气泡内容。」；Popconfirm：点「删除记录」打开，title「确认删除？」、description「删除后不可恢复」、按钮「删除/取消」。二者实测 anchor bounds 均 `{X:24,Y:24,W:88,H:32}`，title.Y=69，panelTop=title.Y-12=57。
  - 在 `panelTop-6 .. panelTop-3` 四行、以 `cx=int(anchor.X+anchor.W/2)` 为中心的 `cx-12..cx+12` 25字节，各通道>=250记 `.` 否则 `#`，严格期望 `..........####...........` / `.........######..........` / `........##....##.........` / `.......##......##........`；并断言 `(cx, panelTop-4)` 中心为白色 BgElevated 填充（不是实心深三角）。旧无箭头实现四行全白必失败。正式子测均 PASS（`.audit/r172-popup-arrows-formal.log`）。
- 探针 `.audit/r172-popover-arrow-probe{,2,3}.log` 与 PNG crop 目检（`ant/r172_popover_arrow_probe_test.go` 已删；截图/日志均 gitignored）：无描边版中心仅露白缺口难辨；描边后两面板顶部逐行像素严格为上述四行，panelTop-5 起面板已有横边与按钮底影相接，基线没有穿入面板。裁剪图看到浅灰轮廓拱起的圆角楔形，中心白填充、两腰渐收、尖端朝向锚点按钮。
- 既有 Popover/Popconfirm/Tooltip/Motion 全套回归 PASS（`.audit/r172-popup-tests-border.log`）；完整 `go test ./ant -count=1 -timeout 300s` PASS（`.audit/r172-ant-all.log`，16.326s）。
- 截图回归：`TestControlScreenshots` 首跑20张变化，已用 `Resolve-Path` 核对绝对路径并精确删除后重生成 PASS（`.audit/r172-control-after.log`）。变化 key 为 `theme-05`、`feedback-13`、`feedback-15`、`feedback-16`、`feedback-33` 各 Light/Dark × standard/compact（共20张）；其余1536张不变、总数仍1556。新文件尺寸例如 feedback-15 light-standard 11075B、light-compact 10538B、dark-standard 10763B、dark-compact 10171B（旧分别为10902/10387/10586/10012B），feedback-13/16/33与theme-05均只增数十至约250B。目检五张新 Light-standard 全图：新增楔形贴在各Popconfirm/Popover锚点下缘，标题/正文/按钮位置正常，无其他布局变化；暗色/紧凑由同机制四套基线与原1556不变集保证。

### 171.4 边界与收尾

- 本轮只补默认 Popover/Popconfirm 的本体箭头：不增加自定义箭头内容、关闭箭头/自定义偏移的 API，不改 Trigger、点击外部/Esc、自动 flip/夹取、Panel 的 padding/radius/zoom、标题与按钮布局；不改变 Tooltip/Slider/RangeSlider 的既有箭头、外观或动效；无新导出 API/公共签名/结构变化。
- 不实现 antd Popover 根的多层 `dropShadowPopover`/箭头路径模糊 filter，本地以面板同色 `t.Border` 1px 开放外轮廓作可辨性近似（并非antd原样阴影）；不实现 DOM 传感器、自适应边距/箭头偏移变量或新 tipFormatter；Dropdown/Select 等其它浮层箭头和旧 backlog（Notification 容器600+200ms、Menu固定inline、ghost、ReduceMotion其它属性、Tooltip离开100ms、NumberInput handleVisible token、TextInput长值滚动、ant-mobile未移植API等）保留；整体 goal active。静态门禁全过：gofmt clean、git diff --check、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues、ant apidiff 仅既有兼容项 `NumberInputControls / NumberInputDownIcon / NumberInputUpIcon added`（本轮无新导出，ant-mobile无变化）、docsite `TestSamplesCoverExportedAPI`；最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant 31.444s、samples 97.208s、gallery 14.545s、docs/tutorial 146.448s、tools 与 mobile 各包均 ok）。

## 172. Round 164：NumberInput 补齐 antd 组件 token handleVisible=true（NumberInputHandleVisible() 动作列常显）（2026-12-27，goal round 164）

### 172.1 对照与缺口

- antd 6.7.2 `input-number/style/token.js:4`：`handleVisible = token.handleVisible ?? 'auto'`；`:17-18`：`handleOpacity = handleVisible === true ? 1 : 0`、`handleVisibleWidth = handleVisible === true ? handleWidth : 0`，而 `handleWidth = controlHeightSM - lineWidth*2 = 24px - 2px = 22px`。`style/token.d.ts:24` 的类型只有 `'auto' | true`（没有 false，“默认 auto，true 时始终显示操作按钮”）。
- `input-number/style/index.js:171-200`：input 模式 `.actions` 初始 `width: handleVisibleWidth; opacity: handleOpacity`，`:197-200` 的 `&:hover .actions, &-focused .actions` 把宽/不透明度推到 `handleWidth/1`；`:210-213` disabled/readonly 下 `display:none`。因此 `true` 时动作列从初始即为 `handleWidth=22 / opacity1`，不会先隐藏再 hover 展开；auto 时才走 0/0→22/1 的200ms展开。
- 本地默认 auto（Round150 §158、Round152 §160）已是隐藏0→悬停/聚焦展开22；`NumberInputControls(false)` 与 Disabled/InputReadOnly 也已有隐藏路径。缺少的是调用方选择 antd `handleVisible:true` 的等价入口，之前 §167/§170 都将其登记为组件 token 配置面边界。

### 172.2 实现

- `ant/control.go:68-70` 增加私有 `numHandleVisible bool`；`:131-138` 兼容新增无参 `NumberInputHandleVisible() ControlOption`，将 `numHandleVisible` 置 true。它没有布尔参数：按本地 Option 约定“默认关→无参 `Xxx()`”，也与 antd token 只支持 `auto|true` 的类型一致；`false` 不在 antd 配置面，因此未造出语义含糊的 `HandleVisible(false)`。
- `ant/input.go:1089` 将动作列基础可见条件从 `actionsHover.Get()` 改为 `cfg.numHandleVisible || actionsHover.Get()`；满足时沿用同一 `s.Width(handlerW)`（`t.Space(5.5)=22` 槽位）与 `s.Opacity(1)`，所以 token=true 时初始静态即为最终展开态，不触发展开动画帧。`s.GroupFocusWithin(...)`、200ms `numberInputActionsMotion`、200ms linear 图标颜色/高度、Pressed 背景、disabled/readonly/controls=false 的外层排除条件全部不变。`input.go:827-833,1070-1076` godoc/注释更新说明 auto、true 与隐藏优先级。
- **取舍**：本地仍不新增组件级 Theme token API（`AntToken` 没有 per-component token 表面）；该行为通过等效的控制选项提供，不冒充 antd 的 ConfigProvider `components.InputNumber.handleVisible` 配置。默认不传时行为与 Round163 完全一致。常显时标准档输入区从初始51px、槽位宽22（按钮可访问 bounds 宽21、x92..113），不新增布局尺寸类别。
- 示例 `samples/input/demo.go:91` 描述更新；`NumberStepperDemo` 的第一只 NumberInput 同时传既有 `NumberInputUpIcon(ant.Plus)` / `NumberInputDownIcon(ant.Minus)` 与新增 `NumberInputHandleVisible()`（`:955`），使默认静态示例即展示常显自定义步进图标；第二只仍 `NumberInputControls(false)`。

### 172.3 证据与验证

- 正式回归 `ant/uiux_numberinput_handle_visible_test.go:21::TestUIUXNumberInputHandleVisibleOption`，Light standard 360×180、Column padding24、NumberRange(0,10)/NumberStep(1)/AriaLabel("数量")、初值3；全部子测 PASS（`.audit/r173-handle-visible-formal.log`）：
  - `default-auto-unchanged`：不传选项初始输入区宽72、inc/dec bounds 宽0、无动画请求；悬停240ms停稳→输入51/动作列按钮bounds宽21右锚x92；移出→恢复72/0，证明默认 auto 未被改变。
  - `always-visible`：选择后初始输入即51、inc/dec 可用 bounds 宽21、x92、图标墨迹均非全白（minRGBSum<765）、`Animating/FrameRequested=false`（token为静态常显，无展开入场）；悬停停稳仍51/21/x92；移出后仍51/21/x92且两图标仍可见；输入区聚焦（指针在外）后仍保持；键盘↑3→4；指针移至增加按钮并点击后4→5。悬停/聚焦/按压的颜色与高度动效由既有 NumberInput 回归继续覆盖。
  - `controls-false-wins`：同时传 `NumberInputHandleVisible()` 与 `NumberInputControls(false)` 初始输入区66、无 inc/dec 无障碍按钮，悬停后仍66/无按钮。
  - `disabled-readonly-win/disabled` 与 `.../readonly`：同时传常显后输入区恒66、无 inc/dec 按钮，悬停后仍不出现。
- 完整 `go test ./ant -count=1 -timeout 300s` PASS（`.audit/r173-ant-all.log`，24.535s）。docsite `TestSamplesCoverExportedAPI` PASS（`.audit/r173-docsite-coverage.log`），确认示例引用覆盖新导出。
- 截图回归：`TestControlScreenshots` 首跑只失败 `input-11` 四套（Light/Dark × standard/compact，`.audit/r173-control-before.log`）；核对绝对路径删除后重生成 PASS（`.audit/r173-control-after.log`，56.689s）。新旧尺寸：light-standard 4058→4237B、dark-standard 4039→4281B、light-compact 3973→4084B、dark-compact 3807→3867B；其余1552张不变、总数仍1556。
- 目检四张新 `input-11-*`：第一只输入初值3现在静止即显示右侧常显的 Plus/Minus 自定义图标（上下两个小图标，分隔线与外框完整，数值3未被遮挡）；第二只初值7的 controls=false 输入仍无按钮，两只外框宽高/间距与原来一致。暗色/紧凑下图标颜色、边框与布局同样正常。

### 172.4 边界与收尾

- 本轮只新增 `NumberInputHandleVisible()` 无参兼容 Option 并让该 true 分支初始常显；不提供 `handleVisible=false`（antd类型无此值；隐藏由 `NumberInputControls(false)` / Disabled / InputReadOnly 既有路径负责），不新增组件级 Theme token 配置 API，不改 `NumberInputControls(bool)`/UpIcon/DownIcon 的签名或语义，不改默认 auto 的72↔51收展/200ms/颜色/高度/按压/步进/键盘/输入宽度常量或其它控件。
- 逐帧尺寸/像素断言为 Light standard 360×180 同布局；Dark/Compact 由 `input-11` 四张新基线目检覆盖其静态常显外观，未另做暗/紧凑逐帧像素测量。旧 backlog（Notification 容器600+200ms、Menu固定inline、ghost、ReduceMotion其它属性、Tooltip离开100ms、TextInput长值滚动、ant-mobile未移植API等）保留，其中 NumberInput handleVisible 配置面已关闭；整体 goal active。静态门禁全过：gofmt clean、git diff --check、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues、ant apidiff 仅报兼容新增 `NumberInputHandleVisible: added` 及既有3项兼容项（`NumberInputControls / NumberInputDownIcon / NumberInputUpIcon added`）、ant-mobile无变化、docsite `TestSamplesCoverExportedAPI`；最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant 35.363s、samples 83.382s、gallery 11.003s、docs/tutorial 147.120s、tools 与 mobile 各包均 ok）。

## 173. Round 165：ant-mobile 补齐 Popover.Menu 菜单气泡（PopoverMenu / PopoverMenuItem / 全局 OnAction / maxCount 滚动）（2026-12-27，goal round 165）

### 173.1 对照与缺口

- antd-mobile v5.43.0 的 `es/components/popover/index.d.ts` 把 `Menu` 作为 Popover 的静态子导出，并导出 `PopoverMenuProps` / `Action`；`popover-menu.d.ts`：Action 含 `text/icon/disabled/key/onClick`，PopoverMenuProps 继承 Popover 的 placement/visible/trigger/mode/dark等（Omit content），另有 `actions: Action[]`、`maxCount?`、`onAction?(item)`。
- `popover-menu.js:9-18,20-24,31-56`：渲染来自 `actions` 的菜单项；`onClick` 先调用全局 `onAction(item)` 并隐藏 Popover，然后才调用 `action.onClick`；disabled 项直接 return（不回调、不关闭）。maxCount>0 时 list-inner 固定高 `maxCount*48`，仅 `actions.length>maxCount` 时加 scroll class。
- `popover-menu.css` / `popover-menu.patch.css`：菜单 Popover `--content-padding:0`，list `min-width:120px;overflow:hidden`；item `display:flex;padding-left:20;align center;position:relative`；icon `flex:none;padding-right:8;font-size:20`；text `flex:auto;padding:14px 20px 14px 0;border-top:1px solid border`；disabled 子项 `opacity:.4;cursor:not-allowed`；可用项 `:active` 背景=`border-color`（light patch #eee=238、dark #333=51），无过渡；dark 覆盖 `--border-color:var(--adm-color-text)`、patch 暗底 `rgba(0,0,0,.9)`，文字padding border/active 用 #333。旧本地 `ant-mobile/popover.go` 只有 Popover 内容气泡，没有菜单项/全局动作/限高滚动的实现或导出。

### 173.2 API 与实现

- 新 `ant-mobile/popovermenu.go:12`：`PopoverMenuItem{Text string; Icon string; Disabled bool; Key string; OnClick func()}`；`:22 PopoverMenuOnAction(fn func(PopoverMenuItem)) PopoverOption`；`:28 PopoverMenuMaxCount(n int) PopoverOption`（仅 n>0 生效）；`:48 PopoverMenu(anchor ui.Element, open *ui.Signal[bool], actions []PopoverMenuItem, opts ...PopoverOption) ui.Element`。复用 `PopoverPlacementOf/PopoverDark/PopoverArrow/PopoverOnClose`；`open==nil` panic与Popover相同。菜单选择先 `OnAction(item)`，再 `closePop()`（open false 且调用 PopoverOnClose），最后 `item.OnClick()`；禁用项只显Disabled，不触发任何回调、不关闭。
- `ant-mobile/popover.go:36` 增菜单私有字段；`:122-136` 建立菜单面板：Padding0、MinWidth120、保留Popover圆角/箭头/Esc/点外部关闭；浅色保留原30px柔光阴影，`PopoverDark(true)` 的菜单分支背景从普通Popover的75%黑覆为90%黑（`:126`），`:166-170` 依据主题派生暗色 #333（默认Dark下 `darken(tok.Text,.78)`=51）并交渲染器。
- `popovermenu.go:66 renderPopoverMenu`：list MinWidth120+Overflow Clip；每项 ButtonBase 整行 `padding-left:20`、文本 `Grow/Shrink`、padding `14/20/14/0`，自第二项起 `border-top:1px`（首项按上游 inner margin-top:-1+overflow hidden 的效果省去顶线）；Icon 为20px SVG盒+右距8；可用行 `Pressed(Background(border))`，disabled 整行Opacity.4 + ButtonBase.Disabled + 回调guard；`maxCount>0` 固定高 `n*48`（与上游一致，即使项数不足也保留高度），项数超限时用 `ui.ScrollView` 纵向滚动、高固定、右padding2，否则普通Column Overflow Clip。
- **近似边界**：本次只表达 Text string 与内置SVG字符串 Icon；不接受任意 ReactNode/自定义 ui.Element 图标；Key 为 string；无命令式 ref hide 接口（沿用受控 open 信号）。按压用整行同色背景，未额外伪造 antd `::after` 在按压行底部补的一条整宽1px线；maxCount 滚动用 MyGo 原生 ScrollView，未仿写 WebKit 4px #ddd 滚动条外观，仅保留2px右留白。明暗Border/按压色走主题token（默认Light/Dark像素匹配 #eee/#333；自定义主题随token派生），无裸色。
- 示例 `samples/mobile/demos_more.go:673` 描述更新；`PopoverDemo` 原「更多」气泡和关闭/重开行为不变，新增「操作菜单」按钮+ `PopoverMenu`（编辑图标、分享、删除图标禁用三动作，`PopoverMenuMaxCount(2)`、`PopoverMenuOnAction`），并显示已打开/已选择状态（`:766-782`）。

### 173.3 证据与验证

- 正式 `ant-mobile/uiux_popovermenu_test.go:37::TestUIUXMobilePopoverMenu` 三子测全部 PASS（`.audit/r174-popovermenu-formal.log`，2.47s）；固定 Light/Dark 390×320/240、Column padding24 gap12：
  - `light-interaction-and-press`：初始 Open=true，浅色三项 accessible buttons 编辑/删除/分享 均x24 W120，首项Y=anchor.Y+anchor.H+12（24+39.8+12=75.8），第二/三项与上一项底边紧接（首项H47.797、其后含1px顶线48.797）；仅删除.Disabled=true。编辑项左侧 icon 区 [x+20,x+40) 有深墨像素≥8（图标确实绘制）；分享项顶部文字区 x+100 为分隔线RGB(238,238,238)，x+8左padding为白255；普通背景与hover均255；PressButton 后整行背景238，Release后open=false。禁用项 pointer click 不改变open且events为空。事件精确顺序 `[action:share, close, click:share]`；关闭后编辑/删除/分享文本消失。
  - `dark-menu-colors`：Apply(Dark()) + PopoverDark，普通菜单项空白背景 RGB(3,3,3)（0.9黑叠Dark底），第二项顶线 x+100/+119 为(51,51,51)（#333）、x+8仍panel(3,3,3)；按下背景(51,51,51)，松开恢复。
  - `max-count-scroll`：Light 三项 + PopoverMenuMaxCount(2)：前两项可见宽118（Panel120减滚动区右2），第二项底边=first.Y+96；第三项初始accessible bounds W=0/H=0被裁；在列表内 tt.Scroll(0,120) 后第三项 W/H>0 且 bottom 不越界，证明确实可滚轮滚动，不只是隐藏。
- 临时探针 `.audit/r174-popovermenu-probe{,2}.log` 与PNG（light/dark/maxcount）目检，探针 `ant-mobile/r174_popovermenu_probe_test.go` 已删除：浅色菜单白底/圆角柔光、图标+文字对齐、分隔线/禁用灰40%、按压整行#eee；暗色近黑3/3/3、文字白、分隔/按压51；maxCount图仅露前两项与分隔线，面板高96。无探针残留。
- `go test ./ant-mobile -count=1 -timeout 300s` PASS（`.audit/r174-mobile-all.log`，6.221s），`go test ./samples/mobile -count=1 -timeout 300s` PASS（`.audit/r174-samples-mobile.log`，2.039s，现有 PopoverDemo 回归、库存与16张移动golden无变化）；docsite `TestSamplesCoverExportedAPI` PASS（`.audit/r174-docsite-coverage.log`，4.089s）。本轮无桌面控件/原有Popover视觉变化，桌面1556张与移动16张golden均保持不变（由最终全仓测试验证）。

### 173.4 边界与收尾

- 本轮新增的是 antd-mobile Popover 的静态菜单子导出等价物与基础样式/交互；不改原 `Popover(anchor, open, ...)` 的默认路径、几何、颜色、箭头形状或回调顺序，不改其它 ant-mobile 控件/桌面控件。未移植的其它 ant-mobile API仍保留为旧backlog；本次亦不实现任意ReactNode/元素图标、命令式ref、旧全量属性。
- 近似如§173.2：按压行底部 ::after 线未单独绘制；滚动条外观为MyGo原生而非WebKit 4px；颜色走主题token。未做 HighContrast/自定义主题逐字节、暗色逐帧测试（暗色只有静态像素断言）。旧 backlog（Notification 容器600+200ms、Menu固定inline、ghost、ReduceMotion其它属性、Tooltip离开100ms、TextInput长值滚动、其它ant-mobile未移植API等）保留；整体 goal active。静态门禁全过：gofmt clean、git diff --check、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues、ant apidiff 无本轮新导出变化（既有兼容新增仍为 NumberInputControls / NumberInputDownIcon / NumberInputHandleVisible / NumberInputUpIcon）、ant-mobile apidiff 仅兼容新增 `PopoverMenu / PopoverMenuItem / PopoverMenuMaxCount / PopoverMenuOnAction: added`、docsite `TestSamplesCoverExportedAPI`；最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant 24.487s、ant-mobile 8.104s、samples 45.349s、gallery 10.940s、gallery-mobile 6.076s、docs/tutorial 49.403s、tools/mobile各包均 ok）。桌面1556张与移动16张golden均无变化。

> **后续（Round166 §174）：** 本条记录的“默认Bottom左对齐（菜单x24）”是当轮语义；本轮已按antd改为未指定placement默认Top、无后缀方位沿锚点居中，并补齐-start/-end与旧别名。Round165的菜单几何/x24证据保留为历史，当前断言与语义见§174。

## 174. Round 166：ant-mobile Popover 12方位对齐 + antd 15×8圆角楔形箭头随锚点定位（默认Top居中）（2026-12-27，goal round 166）

### 174.1 对照与缺口

- antd-mobile v5.43.0 `es/components/popover/index.d.ts` 的 `Placement` 是12项：`top|top-start|top-end|right|right-start|right-end|bottom|bottom-start|bottom-end|left|left-start|left-end`；另有8个 `DeprecatedPlacement`：`topLeft/topRight/bottomLeft/bottomRight/leftTop/leftBottom/rightTop/rightBottom`。`normalize-placement.js` 把后8个映射到现代值：topLeft→top-start、topRight→top-end、bottomLeft→bottom-start、bottomRight→bottom-end、leftTop→left-start、leftBottom→left-end、rightTop→right-start、rightBottom→right-end。
- `popover.js:19` 默认 `placement:'top'`；`:78-87 computePosition` 用 `offset(12)`、`shift({padding:4,crossAxis:false})`、`flip()`、`arrow({padding:12})`。floating-ui的top/right/bottom/left沿锚点中心对齐；-start贴锚点起边，-end贴锚点终边。本地旧 `PopoverPlacement` 只有4个常量，使用默认`ui.Placement`的Start对齐（于是bottom左对齐）、且未指定默认bottom；这是本轮前与antd不一致的地方。
- `popover.js:54-63,93-118` + `arrow.js` + `popover.css`：箭头不是方块，而是SVG `viewBox="0 0 30 16"` 的圆角楔形 path（平底宽30，向下圆尖端；本地取0.5倍即15×8），CSS wrapper 8×8、icon宽15高8，按 top0°/bottom180°/left270°/right90° 放在面板朝向锚点一侧并向外伸8px；arrow middleware将其沿锚点中心定位，padding12夹在面板边内。旧本地箭头是固定left/top=16px的8×8旋转45°方块，既不贴antd形状，也不会随宽锚点/方位移动。

### 174.2 API 与实现

- `ant-mobile/popover.go:22-35` 兼容新增8个现代常量：`PopoverBottomStart/End`、`PopoverTopStart/End`、`PopoverLeftStart/End`、`PopoverRightStart/End`（加上既有4个共12）；旧8别名不新增常量，经 `:180 normalizePopoverPlacement` 接受 `PopoverPlacement("topLeft")` 等并归一。`:204 popoverSideAlign` 映射为 `ui.Side` + `style.Alignment`：无后缀 `s.Center`、-start `s.Start`、-end `s.End`；未知/空值fallback bottom+center（不传时配置在`:81`已默认 `PopoverTop`，对齐antd默认Top）。
- `:147 ui.AttachTo` 现传 `ui.Placement{Side:side, Align:align, Offset:12}`：面板沿锚点居中/起/终对齐，空间不足仍由MyGo flip翻面并夹在窗口内（默认EdgeMargin4，对应floating-ui shift padding4）。`PopoverMenu` 共用这条路径，菜单宽120时默认Top在空间足够的锚点上方居中；顶部锚点如390×320的y24仍翻到下方居中并被窗口夹到x4。
- `:156 panel.DrawOver` + `:252 drawMobilePopoverArrow`：用实际 `panel.AttachedPlacement().Side`（含翻转）选方向，取锚点中心 x/y，`clampFinite(..., r边缘+12, r边缘-12)`夹在面板内12px，跨向基线放面板边，四向旋转与popover.js同等价。`:236 mobilePopoverArrowShape` 按antd arrow.js path缩小并转成朝上的本地路径（0.5倍：底宽15，两段CubeTo圆尖端，约高8.119）。旧的绝对定位方块箭头代码删除，不再写死left/top16；暗/亮、菜单/普通Popover共用最终bg绘制。
- 示例 `samples/mobile/demos_more.go:673` 描述更新；`:757` 原「更多」Popover显式 `PopoverBottomStart`，`:776` 操作菜单显式 `PopoverBottomEnd`，保留Round165菜单示例行为；两者均只在打开时呈现。

### 174.3 证据与验证

- 临时探针 `.audit/r175-popover-alignment-probe{,2}.log` + PNG（bottom/bottom-start/bottom-end/top/left/right 6张）目检（`ant-mobile/r175_popover_alignment_probe_test.go` 已删）：460×360、Light、锚点 x150..210/y140..179.8、PopoverMenu面板120×47.797；20种placement(12现代+8旧别名)全部几何匹配：bottom中心x120、start x150、end x90；top同x且y80.20264；left x18、right x222；left/right中心y136.00131、start y140、end y132.00264。彩色#93c5fd背景下白箭头形状平底、两腰圆滑、指向前景锚点；bottom-start/end面板变了但箭头中心都仍为锚点x180，证明是锚点跟随而非面板固定偏移。
- 正式 `ant-mobile/uiux_popover_placement_test.go:58::TestUIUXMobilePopoverPlacements`：上表12现代值逐个 + 8旧别名逐个（别名与对应现代同几何），加 `default-is-antd-top`（未传placement在窗口中屏→面板 y=anchor.Y-12-menu.H 且在锚点水平居中x120）；共25个几何子测全部PASS（`.audit/r175-popover-formal.log`）。
- 正式 `uiux_popover_placement_test.go:188::TestUIUXMobilePopoverArrow` 7个子测全部PASS：蓝色背景清点白箭头像素。bottom的3个对齐(top-8..top-2)行白宽均 `[1,4,4,6,8,10,12]` 且中心约锚点x180（start/end也一样，不是面板x+16）；top(bottom..bottom+6)行 `[12,12,10,8,6,4,2]`；left(right..right+6)列高 `[12,10,9,7,6,4,2]` 中心约锚点y159.9；right(left-7..left-1)列高 `[2,4,6,7,9,10,12]`；`flipped-uses-actual-side` 请求Top但顶部空间不足时翻到下方，箭头仍按actual bottom向上呈1→12递增。
- Round165 `uiux_popovermenu_test.go:37` 回归更新唯一有意变化：默认Bottom→Top且居中后，在390×320顶部锚点的菜单因默认Top无空间翻到下方；宽120居中理想x=-6被EdgeMargin4夹到x4（原左对齐x24）。浅色交互/深色像素/maxCount滚动其余断言全部仍PASS（`.audit/r175-popover-final.log`）。
- 完整 `go test ./ant-mobile -count=1 -timeout 300s` PASS（`.audit/r175-mobile-all.log`，13.601s）；`samples/mobile` 与全仓见收尾。无桌面控件改动，预期桌面1556/移动16 golden不变（见收尾）。

### 174.4 边界与收尾

- 本轮实现的是默认/12现代placement+8旧别名的**面板与箭头**对齐：依赖MyGo `AttachTo` 的flip/窗口EdgeMargin4；不新增DOM传感器/滚动容器局部测量/完整floating-ui回退链；未知placement值fallback Bottom居中。箭头path为antd源码0.5缩放后的15×8圆角楔形，未做浏览器SVG视口裁切，尖端最高约8.119px（相对CSS8px多0.119亚像素）；沿锚点中心算法对应Arrow middleware默认居中+padding12，不是动态追踪指针位置。
- 有意改变默认：未传 `PopoverPlacementOf` 现为Top（旧Bottom）；4个无后缀方位现沿锚点居中（旧Start左/上对齐）。`-start/-end` 与旧别名兼容新增；`PopoverPlacementOf(PopoverBottom)` 行为改变属于对齐antd语义，不算API签名破坏。上一轮 PopoverMenu 的按压::after底线/原生滚动条外观与其它未移植 ant-mobile API 边界仍保留；旧backlog（Notification容器600+200ms、Menu、ghost、ReduceMotion、Tooltip离开100ms、TextInput长值滚动、其它ant-mobile未移植API等）保留；整体 goal active。静态门禁全过：gofmt clean、git diff --check、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues（修掉新测1处多余`tc:=tc`）、ant apidiff 无本轮变化（既有兼容新增仍为 NumberInputControls / NumberInputDownIcon / NumberInputHandleVisible / NumberInputUpIcon）、ant-mobile apidiff 兼容新增8个方位常量（PopoverBottomStart/End、PopoverTopStart/End、PopoverLeftStart/End、PopoverRightStart/End；既有PopoverMenu等4项仍在列表）、docsite `TestSamplesCoverExportedAPI`；最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant 30.143s、ant-mobile 35.789s、samples 58.268s、samples/mobile 4.529s、gallery 11.374s、gallery-mobile 3.028s、docs/tutorial 70.034s、tools/mobile各包均 ok）。桌面1556张与移动16张golden均无变化（全仓截图/基线测试均通过）。

## 175. Round 167：ant-mobile FloatingBubble 拖动透明度补正式逐帧回归（0.8 CSS ease→松手回1；3px阈值/点击保持）（2026-12-27，goal round 167）

### 175.1 对照与范围

- antd-mobile v5.43.0 `floating-bubble.css:41` 给 `.adm-floating-bubble-button` 声明 `transition: opacity ease 0.15s`；`floating-bubble.js:35-39` 的 react-spring初值 opacity1，`:81-84` 每次拖动状态处理时 `api.start({opacity: state.active ? 0.8 : 1})`；`:90-92` `filterTaps:true` 让纯点击不进入拖动。即：按下但未拖动不变浅；进入拖动 active 时150ms CSS ease到0.8；松手/取消回1。
- 本地生产实现早已存在：`ant-mobile/float.go:298` opacity=`ui.NewAnimated(1, ui.Animation{Duration:150ms,Ease:easeCSS})`，`:318 LiveOpacity(opacity)`；pointer `:348-356` 用同一3px阈值（dx/dy都<3 return，越过才 `moved=true; opacity.Set(0.8)`），`:383-389` release/cancel `opacity.Set(1)` 并沿用 `dragged=moved` 抑制松手点击；偏移/磁吸/边界esle逻辑未改。
- 但 Round122 §130.4 明确记录“FloatingBubble 拖动 opacity 不在本轮新增测试范围”，此前只有click/offset/magnetic测试；本轮只补正式回归，不改生产行为/API/几何/颜色。这也是对§130“有Animate不等于真实变化被覆盖”的持续审计。
### 175.2 回归与证据

- 新 `ant-mobile/uiux_floating_bubble_opacity_test.go:34::TestUIUXMobileFloatingBubbleDragOpacity`（辅助RGBA/白底合成见`:11-24`）。Light、220×140、默认48×48主色FloatingBubble；在气泡左内侧 `(b.X+8,b.Y+b.H/2)` 采样避开中心图标，初始纯主色RGB(22,119,255)=#1677ff，页面背景白色。预期拖动终态 opacity0.8叠白=RGB(69,146,255)=#4592ff（按每通道四舍五入计算）。
- 手势/像素断言全部PASS（`.audit/r176-floating-opacity.log`）：
- `FingerDown`未移动：仍#1677ff且`Animating/FrameRequested=false`（不启动opacity动画）。`FingerMove` +2px（dx,dy都<3）：像素仍#1677ff、bounds不变、offset回调0、无动画/点击。
- 同手势继续移到+6px越过3px阈值：`FrameRequested/Animating=true`、onOffsetChange=1；拖动首帧颜色低于终态且不等于初始（不是硬切），随后16ms步进多帧出现中间RGB（诊断见#2580ff→#3d8eff→#4492ff），停止帧精确到#4592ff；终态G=146位于主色119和白底255之间，主色实块未变透明/变黑。循环上限30帧保护并确认停稳无心跳。
- `FingerUp`松手：立即启动回程`Animating/FrameRequested=true`，首帧及多帧为中间色→停稳精确回#1677ff；`clicked=0`（拖动不触发OnClick），200ms级回程后像素/帧稳定。
- 诊断过程：初版测试手动累加仅`Advance`的16ms漏算Tester.Frame自动推进（输入/Frame每个都+16ms），误报48ms；复核MyGo Tester文档后删除错误的手算时钟断言，保留“多中间帧+颜色终态+停稳”断言，未改生产。外观/终态由像素精确定义，过度细的墙钟duration不做脆弱假设。
- 完整`go test ./ant-mobile -count=1 -timeout 300s` PASS（`.audit/r176-mobile-all.log`，11.478s）；静态门禁见收尾；只新增测试不改静态渲染，桌面1556/移动16 golden数量不变（全仓见收尾）。其它包最终状态见下。
### 175.3 边界与收尾

- 本轮仅补测试/证据，无生产源码、公共API、样式、布局或截图变化。正式像素断言只覆盖Light默认主色/bubble48/白底/单点采样；未逐帧量化Dark/Compact/自定义Primary/高对比、不同主题密度或其它采样点（圆边/图标），也未重测拖动偏移/spring/磁吸/边界（既有测试覆盖）。它验证opacity过渡真实有多中间帧且到精确0.8终态、松手回1，但不独立测量150ms墙钟时长或逐点easing曲线。
- §130列出的Toast/Popup/Tabs等其它MyGo动画、Dropdown简化形态、桌面控件仍不在本轮范围；旧backlog（Notification容器600+200ms、Menu固定inline、ghost退场内容子树、ReduceMotion其它属性、Tooltip离开100ms、TextInput长值滚动、其它ant-mobile未移植API等）保留；整体 goal active。静态门禁全过：gofmt clean、git diff --check、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues、ant apidiff 无本轮变化、ant-mobile apidiff 无本轮变化、docsite `TestSamplesCoverExportedAPI`；最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant 33.383s、ant-mobile 36.178s、samples 110.479s、samples/mobile 5.935s、docs/tutorial 142.182s、gallery 12.534s、gallery-mobile 4.487s、tools/mobile各包均 ok）。仅新增测试，桌面1556张与移动16张golden均无变化。

> **后续（Round168 §176）：** §173/§174 保留的 PopoverMenu maxCount 滚动条“原生外观”边界已部分关闭：超限滚动区改用antd 4px圆角#ddd拇指（仅悬停/拖动时由MyGo显示）；按压::after整宽底线及其它滚动区、其它未移植API仍保留。

## 176. Round 168：ant-mobile PopoverMenu 限高滚动条对齐 antd 4px圆角 #ddd 拇指（MyGo悬停时绘制）（2026-12-27，goal round 168）

### 176.1 对照与范围

- antd-mobile v5.43.0 `es/components/popover/popover-menu.css`：`.adm-popover-menu-list-scroll { padding-right:2px; overflow-y:scroll; -webkit-overflow-scrolling:auto }`；`::-webkit-scrollbar { -webkit-appearance:none; width:4px }`；`::-webkit-scrollbar-thumb { border-radius:4px; background-color:#ddd }`。未声明轨道颜色/hover/active thumb 变色；#ddd=RGB(221,221,221)。
- 本地 Round165 §173.2 已做 maxCount 超限时可纵向滚动的 `ui.ScrollView`（height=n×48、右padding2），但沿用MyGo默认滚动条（6px主题色）并登记“未仿写WebKit 4px #ddd外观”。Round168 只改菜单这个限高滚动区的滚动条样式，不动滚动/裁剪/项宽/悬停阈值；不改其它ScrollView或全局滚动条主题。

### 176.2 实现

- `ant-mobile/popovermenu.go:133-156`：仅当 `maxCount>0 && len(actions)>maxCount` 的超限 ScrollView 上链 `.ScrollbarStyle(ui.ScrollbarStyle{...})`；`TrackWidth:dip4, ThumbWidth:dip4, Radius:dip4, Flush:true`（4px整宽拇指、圆角4=半宽胶囊、Flush取消MyGo默认轨道两端2px留白），`Thumb/Hover/Active`同为`thumb`（antd未定义变色，保持常色）；`Track`未设=透明。`:139`颜色从主题token派生符合样式铁律：Light `darken(tok.Border,.07)`由#eee得#ddd；Dark用`darken(tok.Text,.039)`由#e6e6e6得#ddd（与antd dark未改thumb #ddd外观一致，未写裸Hex）。
- 保留既有 `.Style(Height, Overflow(Scroll), PaddingRight(dip2))` 与 `.Children(renderRows)`；菜单宽120、可见行宽118、项高/滚动范围均不变。Scrollbar只影响MyGo滚动条自身绘制，不参与列宽布局。

### 176.3 证据与验证

- 临时探针 `.audit/r177-scrollbar-probe.log` + PNG（before-hover/hover-content/hover-right；`ant-mobile/r177_scrollbar_probe_test.go` 已删）：390×300 Light、默认Top顶部锚点翻到下方、x4，菜单行第一/二项 bounds仍 W118，maxCount2高度96。空闲时右缘 x120..123无#ddd；MoveTo进入列表第一项内容区后，连续4列 x120..123 为纯#ddd（正式断言另确认更外侧x118/119与x124/125无221），纯RGB221像素数按列`59,61,61,59`（两端圆角使外列略短且对称）；移动到右侧padding仍同。截图目检4px浅灰胶囊沿滚动区右缘、从顶到底可见、不遮文字/边框，整体更贴antd薄滚动条。
- 正式 `ant-mobile/uiux_popovermenu_test.go:222-257` 在既有 `max-count-scroll` 子测补断言：hover前x118..125无221；MoveTo第一项→Frame后4列纯221且各≥45、外面两列/边外=0（恰4px）、外列长度<内列且左右对称（圆角端）、第一项bounds仍W118/H不变；随后原 `tt.Scroll(...,0,120)` 仍让第三项进入可见区。`go test ./ant-mobile -run '^TestUIUXMobilePopoverMenu$' -count=1 -v` PASS（`.audit/r177-popovermenu-formal.log`，三个子测，含新像素断言）。
- 完整 `go test ./ant-mobile -count=1 -timeout 300s` PASS（`.audit/r177-mobile-all.log`，28.301s）；无新增API/生产其它改动；静态门禁见收尾。
- 截图：PopoverMenu 关闭态静态截图不包含展开菜单，本轮仅hover时显示的滚动条不影响静态基线；桌面1556与移动16 golden不变（全仓见收尾）。

### 176.4 边界与收尾

- 本轮仅覆盖 PopoverMenu 的 `maxCount` 超限滚动区（Light像素实测）；其它ScrollView保持MyGo主题滚动条；未对Dark maxCount的派生色做独立像素断言（仅代码路径同字段同token算法），未测自定义/HighContrast主题。MyGo滚动条只在指针悬停或拖动时绘制，而WebKit `overflow-y:scroll`通常常显——可见时机差异仍保留；未实现Chrome的滚动条最小长度/原生惯性叠加，`MinLength`沿用MyGo默认24。Thumb Hover/Active同色仅按antd CSS未定义变色对齐，轨迹未画。
- 按压行 ::after 整宽底线边界仍保留（§173.2/§174.4）；旧backlog（Notification容器600+200ms、Menu固定inline、ghost退场内容子树、ReduceMotion其它属性、Tooltip离开100ms、TextInput长值滚动、其它ant-mobile未移植API等）保留；整体 goal active。静态门禁全过：gofmt clean、git diff --check、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues、ant apidiff 无本轮变化、ant-mobile apidiff 无本轮变化、docsite `TestSamplesCoverExportedAPI`；最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant 31.444s、ant-mobile 42.394s、samples 59.381s、samples/mobile 5.891s、docs/tutorial 66.080s、gallery 11.096s、gallery-mobile 3.825s、tools/mobile各包均 ok）。PopoverMenu滚动条只hover时绘制，桌面1556张与移动16张golden均无变化。

> **后续（Round169 §177）：** §173.2/§174.4/§176.4保留的“按压行 ::after 整宽底线未绘”边界已关闭：Row成为Group，并在可用项的Row内加绝对定位1px overlay，由GroupPressed按按下态显示border色；不占布局，末项超出1px由列表Clip裁掉，Disabled不显示。其它PopoverMenu边界保留。

## 177. Round 169：ant-mobile PopoverMenu 按压项 ::after 底部1px整宽补线（GroupPressed 绝对overlay；末项按CSS裁剪）（2026-12-27，goal round 169）

### 177.1 对照与范围

- antd-mobile v5.43.0 `popover-menu.css:50-57`：`.adm-popover-menu-item:active:not(.adm-popover-menu-item-disabled){background-color:var(--border-color)}` 且 `::after {content:' ';display:block;position:absolute;width:100%;bottom:-1px;left:0;border-bottom:solid 1px var(--border-color)}`。即按下可用项时，整行背景为border色（浅色#eee/暗色#333，Round165已有），并在行底向下越界1px画整宽（含左padding20px）的1px border色线；`.adm-popover-menu-list{overflow:hidden}` 会把末项/列表底的越界部分裁掉。Disabled项不匹配`:not(...disabled)`，不画线也不改背景。
- 之前本地只在Row上 `Pressed(Background(border))`；空闲时下一项 text 的 top border 只从 x+20 开始，于是按下非末项时下一项边界左侧20px padding仍白，且末项没有额外向下outside行线。Round168所留“按压底补线未绘”即此细节，其余按压背景/禁用/回调/滚动/尺寸均已对齐。

### 177.2 实现

- `ant-mobile/popovermenu.go:84` 在行attrs加 `s.Position(s.Relative)`；`:94` 在Row链加 `.Group()`。`:115-125` 在该行Children末尾（文本之后）仅当 `!a.Disabled` 添加一个绝对定位 `ui.Box`：`Left(0), Right(0), Bottom(-tok.Space(0.25)), Height(1), Background(s.Transparent), GroupPressed(Background(border))`。它默认透明，按下该行时GroupPressed把它整宽填成border色；`tok.Space(0.25)=1px`（默认Spacing4），暗色沿用已派生的border #333，未写裸颜色/间距。
- overlay绝对定位不占布局、不改变原有文本top边框/padding/行高/宽/滚动范围；父list的 `Overflow(s.Clip)` 沿用Round165，会把末项向下1px的overlay裁掉，视觉与CSS `overflow:hidden`一致。Row自己的Pressed背景/禁用Opacity.4/disabled guard/OnAction顺序均不变；禁用项不加overlay。
- 自测花絮：首版写 `Bottom(-1)` 被 `go run ./internal/check` 样式铁律判裸间距，改为 `Bottom(-tok.Space(0.25))` 后通过、像素结果不变；保留主题单位而非把1px写成硬编码。无新API/类型/签名/样例修改。

### 177.3 证据与验证

- 临时探针 `.audit/r178-pressedline-probe.log`（`ant-mobile/r178_pressedline_probe_test.go` 已删）：390×320 Light、open=true，三项编辑/删除/分享，行x4..124；idle边界y124在x4..23白255（text顶线仅在x24..123为#eee238）。PressButton(编辑)并Frame后：行内y122..123及边界y124在x4..123全部纯#eee238（整行底部补线，含左padding）；`CancelPress()+Frame` 后y124 x4..23恢复白255、events为空/open仍true。Press分享（末项）时row内y220为238，但row底外的y222 x+8=244（并非纯238），证明父Clip裁掉末项下越1px。
- 正式 `ant-mobile/uiux_popovermenu_test.go:118-164` 在 `light-interaction-and-press` 子测加入：未按时空闲下一项左padding白；Press编辑后边界y124相对offsets `0,4,19,20,60,100,119` 全部238；CancelPress后+4/+19恢复255且open=true/events空；原禁点、按压背景、回调顺序保持；按压最后分享时belowLast `int(share.Y+share.H+.5)+1` 的 x+8 不得为纯#eee238（实际Probe244）。子测+dark-menu-colors+max-count-scroll 全部PASS（`.audit/r178-popovermenu-formal.log`）。
- 完整 `go test ./ant-mobile -count=1 -timeout 300s` PASS（`.audit/r178-mobile-all.log`，37.470s）。静态门禁见收尾；只改按压瞬态overlay，默认静态渲染不触发GroupPressed，预期desktop1556+mobile16 golden不变（全仓见收尾）。
- 探针未另保存截图，像素数值来自上述探针日志；Round168 hover scrollbar截图不变（该子测重跑通过）。尺寸断言沿用现有tests：行高/宽/位置无变化。

### 177.4 边界与收尾

- 本轮仅对齐可用menu item按压时底部outside1px整宽border线及末项Clip；仅Light实测新增像素，Dark沿用同一border token路径/disabled不叠加但未另加逐像素断言；不实现其它CSS伪元素动画（antd该rule无transition）。Disabled项不显示overlay（按CSS :not disabled），其他菜单点击/滑动/disabled/滚动条/旧样式不变。
- 其它PopoverMenu未移植边界（任意ReactNode/元素icon/ref/自动overflow scrollbar常显等）、旧backlog（Notification容器600+200ms、Menu固定inline、ghost退场内容子树、ReduceMotion其它属性、Tooltip离开100ms、TextInput长值滚动、其它ant-mobile未移植API等）保留；整体 goal active。静态门禁全过（gofmt clean、git diff --check、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues、ant apidiff 无本轮变化、ant-mobile apidiff 无本轮变化、docsite `TestSamplesCoverExportedAPI`）；最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant 28.985s、ant-mobile 40.045s、samples 54.491s、samples/mobile 7.094s、docs/tutorial 60.719s、gallery 12.264s、gallery-mobile 4.581s、tools/mobile各包均 ok）。仅按压体感补线，不触发静态画面，桌面1556张与移动16张golden均无变化。

> **后续（Round170 §178）：** §130.4的“Popup等MyGo动画未测”由此轮的部分关闭：Popup/CenterPopup的react-spring入场/退场此前被`ui.Show`一帧分支吞掉，现有两拍生命周期的真实滑入/缩放/淡出与ghost、焦点/关闭回归。Toast早已有独立逐帧回归（Round26；`ant-mobile/toast_motion_test.go`）；Tabs及其它动画仍未在本轮范围。

## 178. Round 170：ant-mobile Popup/CenterPopup 恢复 react-spring 入退场动画（两拍生命周期+ghost、clamp 无回弹、Modal/Dialog 焦点）（2026-12-27，goal round 170）

### 178.1 对照、真实发现

- antd-mobile 5.43.0：`popup.js:37-57` `percent: visible ? 0 : 100`，config `mass:.4,tension:300,friction:30,precision:.1`，`popup.js:93-112` 用transform把percent映射为四向平移；`mask.js:46-56` opacity spring `mass:1,tension:250,friction:30,precision:.01,clamp:true`；`center-popup.js:25-33` scale/opacity spring `mass:1.2,tension:200,friction:25,clamp:true`。即Bottom/Top/Left/Right滑入滑出、Center从scale.8/opacity0放大淡入并回落；Mask仅opacity；panel无额外CSS transition。
- 旧实现已写`popupSlideSpring`、`centerSpring`、`maskSpring`和`s.Enter/s.Exit`，但外层是`ui.Show(open, func(){ ui.Overlay(...) })`。Round170用真实按钮点击（`r179-*`临时探针，已删）实测：打开后首帧Bottom/Center皆`anim=false/frame=false`且内容直接在终态；关闭后下一帧全部消失、前后bitmap相等。根因是MyGo的Enter只在元素出现时其父已laid/层根才触发，新Overlay里带Animate的子元素父级同帧新建；Show关闭又立即dispose分支，Exit ghost不保留。仅把Show换成For仍因父未laid而不会Enter。
- Round167 §175 只把 FloatingBubble 旧单点升级为正式逐帧；§130.4仍把Popup等列未测，本轮把Popup/CenterPopup及其Dialog/Modal入口实际动画与生命周期补齐。

### 178.2 实现

- `ant-mobile/popup.go:124-170` 两拍生命周期：`alive/shown/rows`三信号。`ui.Watch(open.Get)`在on时alive=true；off时shown=false，若`rows.Peek()==0`立即alive=false（避免内容尚未建出就关闭时留下无ghost可等的空Modal层）。`ui.Show(alive)`内`ui.Overlay`+`layer`先只建空模态层并布局一帧；`ui.AfterFrame`在帧末若open且未shown则`shown.Set(true)`；内层单行`ui.For(shown)`才在已布局层内建mask/body，使Enter真正启动。行建立时`rows+1`，`ui.OnCleanup`在Exit ghost结束后`rows-1`，若此时open=false且归零才`alive=false`关层/解除模态/归还焦点。行计数覆盖退场中重开等竞态（重开时旧ghost cleanup不把仍在打开的新内容关掉）。
- `popup.go:171-248`：mask沿用旧语义——无Enter（进入态直接可点，避免旧Center回归挂掉），保留`maskSpring`的`Exit(Opacity0)`；Bottom/Top/Left/Right的body仍用`popupSlideSpring`四向Pose（`:193-216`）且在For顶层，Enter/Exit均执行。Center：`buildCenterPopup`把opacity+scale的Animate/Enter/Exit从内层surface上移到顶层全屏透明card（`:330`附近），card居中包surface，整体0.8→1等价绕屏心缩放surface且不缩遮罩；`s.Enter/s.Exit(Opacity0,Pose(Scale.8))`真正运行。
- 焦点：层第一次真正建好内容时在`popup.go:240-247`才调用`layer.Modal()`一次（空层时调用会找不到控件），并显式`layer.Focus()`兜底，使普通Popup焦点进入层、按一次Tab落到首个可操作控件；`dialog.go:122`、`modal.go:129` 给带标题的`RoleDialog`根加`.AutoFocus()`，使Dialog/Modal在动画首帧仍聚焦标题对话框容器，Tab再进按钮。退场ghost结束层关闭后焦点回触发元素。
- Center无回弹：实测原spring峰值`W=160.432`（终态160）才回落到1，是上游`clamp:true`不该有的过冲。MyGo SpringOptions无Clamp字段，故`popup.go:78-101`新增`clampedSpringAnimation`：对原`SpringOptions{Mass:1.2,Stiffness:200,Damping:25}`用同一`Progress(t)`逐毫秒找首次>=1的t，生成同前段轨迹的`Duration+Easing`并把返回钳在[0,1]；最终稳在1、不越过。仅用于Center，Popup滑动和Mask仍用原spring（Mask本轮未另套clamp）。静态画面/导出API/签名未改。

### 178.3 验证

- 新增正式 `ant-mobile/uiux_popup_motion_test.go:37` `TestUIUXMobilePopupSpringMotion` 两子测：
  - Bottom：打开首帧anim/frame真，白色body top从终态约180向上进入（50ms中间位置更近终态）；终态前焦点Tab到“关闭弹层”；点击关闭后open=false但anim/frame真，退场white body下移（探针日志`settled=180 close0=203 close50=262`），遮罩色shade `close0 < close50 < baseMask` 单调淡出；停稳后文案卸载、底部背景像素回基准、遮罩像素回基准、焦点归还“打开弹层”。
  - Center：首帧矩形W≈128.6<140、H≈64.3<70（scale.8附近），50ms介于首帧与终态之间；逐帧收集宽度，旧spring曾峰值160.432，本轮clamp后**峰值=160.000**、不回落并终态恰160×80；content点shade在入场由暗→亮。关闭首帧anim/frame真、50ms像素有变化、遮罩渐淡；停稳ghost卸载、背景回基准、焦点归还。
- `uiux_popup_motion_test.go:291` `TestUIUXMobilePopupReopenDuringExit`：退场50ms时重开，最终有内容/停稳，再关闭后彻底卸载且焦点归还，验证rows/alive/shown状态机复用。`:353` `TestUIUXMobileModalDialogRootAutofocus`：Modal打开的RoleDialog标题取得焦点，Esc后焦点归还。
- 既有 `popup_modal_test.go:86` 的焦点陷阱测试仅更新期待：Esc立即把open置false，但焦点在真实退场ghost结束后才归还（最多等1.5s），不放松打开后立即在弹层内/焦点环路断言。
- 首次最终全仓暴露 `habit-mobile` 的 `TestHabitOrphanLastFiredPrunedAndNewReminderFires` 只推进2帧就点“保存提醒”：真实Bottom滑入尚未进入窗口，按钮物理上还在屏幕外，点击自然失败（不是禁用状态）。该测试在点击前复用既有 `settleHabit(tt)` 等入场后继续原保存/触发断言；`habit-mobile` 全包3.625s通过，无生产业务改动。
- 探针/正式日志：`.audit/r179-popup-motion-probe.log`、`.audit/r179-center-overshoot-probe.log`、`.audit/r179-lifecycle-probe.log`、`.audit/r179-popup-motion-formal.log`（正式三项PASS5.22s，Bottom耗时主要来自约1.5s虚拟spring多帧软件绘制）；Popup/Swipe/Dialog/Modal相关通过后再跑完整 `go test ./ant-mobile -count=1 -timeout 300s` PASS30.853s。临时`r179_popup_motion_probe_test.go`已删，无r179生产探针文件。
- 静态门禁通过：gofmt clean、git diff --check、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues（首次仅3条QF1001已修）、ant/ant-mobile apidiff无本轮变化、docsite `TestSamplesCoverExportedAPI`。未改示例/静态画面，桌面1556张与移动16张golden预期/实际不变。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant24.423s、ant-mobile40.909s、samples48.101s、samples/mobile5.013s、docs/tutorial56.062s、gallery7.534s、gallery-mobile1.760s、habit-mobile12.169s，其它包均ok）；第二次最终全仓全绿（ant27.619s、ant-mobile47.749s、samples53.068s、samples/mobile6.831s、docs/tutorial57.886s、gallery9.691s、gallery-mobile2.887s、habit-mobile10.839s，其它包均ok）。

### 178.4 边界

- 本轮生产只动ant-mobile的Popup/CenterPopup及其共用入口的动画/焦点生命线；habit-mobile仅为一处测试补等真实滑入的时序，不改业务断言。不改变选项、视觉尺寸/颜色/文案、遮罩点关闭/关闭图标/滑动关闭阈值、Dialog/Modal内容与按钮。Toast/Notification及Tabs等其它控件不在范围；旧backlog（Notification容器600+200ms、Menu固定inline、ghost退场内容子树、ReduceMotion其它属性、Tooltip离开100ms、TextInput长值滚动、其它ant-mobile未移植API等）保留，整体goal active。
- 两拍是为绕过MyGo“新父节点同帧不Enter”的约束：从open到入场动画首帧多了约一帧布局等待；`mask`仍不播进入opacity（保留旧可交互语义），仅退场淡出。静态/逐帧证据为Light standard；Dark/Compact/HighContrast、自定义主题、ReduceMotion、不同DPI未另做逐帧断言（由既有静态golden与MyGo Transition规则覆盖）。
- Center的clamped helper用Duration+Easing采样原spring首次到1的轨迹，非直接spring Clamp；若在退场中途打断/重开，采用MyGo Duration过渡而非保留react-spring原弹簧速度。`clamp helper仅Center`；Mask的spring未套用，未声称mask逐帧数值与react-spring相等。
- 通用无自定义AutoFocus的Popup：打开时焦点进入模态层容器（无可访问名称），按Tab到首个可操作控件；由原先立即聚焦首个可聚焦子控件改为这一层焦点兜底。Dialog/Modal以RoleDialog标题容器为初焦点；若自定义内容依赖Tab顺序/特殊首焦点，应自行`.AutoFocus()`。首帧open=true的旧不播入场语义保持不变。

> **后续（Round171 §179）：** `clampedSpringAnimation` 已从 Center 扩展到 Tabs/CapsuleTabs 的墨条x/width与自动滚动；Center仍使用同一helper，Mask未改。§178“clamp helper仅Center”是Round170当时范围，本轮起不再仅限Center。

## 179. Round 171：ant-mobile Tabs/CapsuleTabs 墨条与自动滚动补齐 react-spring clamp（无过冲）（2026-12-27，goal round 171）

### 179.1 对照、真实发现

- antd-mobile 5.43.0 `tabs.js:57-64` 墨条 `x,width` useSpring config `{tension:300, clamp:true}`（其余默认 mass1/friction26）；`:67-73` 自动滚动 `scrollLeft` 同config；`:77-83` 两个 `maskOpacity` 仅 `{clamp:true}`（默认 tension170/friction26）。Round170已发现 MyGo SpringOptions无Clamp，Center弹簧会越过target后回弹。
- 本地 `ant-mobile/tabs.go:77`把墨条x/width做成 `ui.NewAnimated(0, {Mass1,Stiffness300,Damping26})`，`:287`自动滚动复用同一`inkSpring`；CapsuleTabs的`:361 scrollSpring`同参。参数正确但欠阻尼ζ≈0.75且无clamp。Round171探针：
  - Tabs三页签切到“我的”：终态墨条纯色行底范围`x129..160,w32`（`px64`）；旧spring全行扫描时中途`maxX=163,w35`越过终态（回弹），其中主色文字也会被全行扫描计入，后改用页签底部8行验证纯墨条。
  - Tabs十项自动滚动到第7项：终态未被选中的“选项九”屏幕X=`307.5`；旧spring frame6先到`299.451`（滚动多走约8px）→`301.948`→`307.714`回摆→终态307.5。选末项时目标在MaxX边界把内部过冲遮住，故正式/探针用第7项的中部目标，不能只测边界。
- CapsuleTabs同用欠阻尼自动滚动；本轮改后探针确认第7项时“选项九”X从788平滑降到352.5并停住（改动前未另取Capsule旧数值，不冒称测得旧峰值）。

### 179.2 实现

- `ant-mobile/tabs.go:77` 的`inkSpring`改为复用 `clampedSpringAnimation(ui.SpringOptions{Mass:1,Stiffness:300,Damping:26})`（helper在popup.go:78-101，Round170已导出包内使用）：沿原spring.Progress首次到1前采样为Duration+Easing并钳在[0,1]。`lineX/lineW`（`:79-80`）及 `scrollState.ScrollTo(target,0,inkSpring)`（`:287`）自动获得无过冲曲线。
- `ant-mobile/tabs.go:361` CapsuleTabs `scrollSpring`同样改为该helper；`:539` ScrollTo走clamped。
- 未改`maskSpring`（`:78,362`仍是原Spring参数）与任何静态样式/布局/API；无新公开符号，不增加选项。`JumboTabs`在misc.go独立实现未在本轮范围。

### 179.3 验证

- 新增 `ant-mobile/uiux_tabs_motion_test.go:14::uiuxMobileTabsInk` 只扫页签头部底部8行，避开同样主色的选中文字；`:42 TestUIUXMobileTabsInkClamped` Light390×120三页签：初始墨条32px宽，点击“我的”后逐帧收集左缘/右缘/宽度；clamp后数据`13→26→67→102→122→129`、宽恒32、右缘最大160，至少1个真实中间位置、单调逼近并停稳；断言任何帧宽度/右缘不越过终态、终帧稳定129..160。旧spring曾max163/w35；
- `uiux_tabs_motion_test.go:124 TestUIUXMobileTabScrollClamped` 表驱动Tabs/CapsuleTabs十项390宽：选第7项触发居中滚动，逐帧记录“选项九”X；断言至少3帧、有中间位置、单调减小（不向回走）、始终`>=finalX-0.02`（不越过目标；旧Tabs最低299.451<终态307.5）、终帧稳定且再推进一帧无滞后回弹。Capsule和Tabs均PASS。
- 探针日志：`.audit/r180-tabs-ink-probe.log`（旧spring全行含文字过冲163/35）、`.audit/r180-tabs-ink-probe-clamp-bottom.log`（clamp后纯墨条单调到129..160）、`.audit/r180-tabs-scroll-probe.log`（旧Tabs滚动299.451→回弹）、`.audit/r180-tabs-probes-after-clamp.log`（clamp后墨条/滚动不越界）、`.audit/r180-capsule-scroll-probe.log`（clamp后Capsule平滑到352.5）。临时`r180_tabs_motion_probe_test.go`已删。
- 新正式回归 `.audit/r180-tabs-formal-new.log` 两测（含两子测）PASS；既有Tabs/TabBar/Jumbo/键盘等测试PASS；完整`go test ./ant-mobile -count=1 -timeout 300s` PASS27.334s。
- 静态门禁全过：gofmt clean、git diff --check、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues、ant/ant-mobile apidiff无本轮变化、docsite `TestSamplesCoverExportedAPI`。无示例/静态布局变化，桌面1556张与移动16张golden预期不变。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant23.025s、ant-mobile39.176s、samples47.761s、samples/mobile4.618s、docs/tutorial57.486s、habit-mobile17.549s、gallery10.795s、gallery-mobile5.204s，其它包均ok）；第二次最终全仓全绿（ant24.989s、ant-mobile46.886s、samples55.409s、samples/mobile5.512s、docs/tutorial68.348s、habit-mobile17.252s、gallery7.670s、gallery-mobile3.665s，其它包均ok）。

### 179.4 边界

- 本轮仅改 Tabs/CapsuleTabs 的墨条x/width与自动横向滚动动效；不改选中/禁用/键盘焦点/滚轮用户拖动/内容面板/遮罩渐变绘制、Capsule布局、JumboTabs/TabBar，无API变化。Mask仍是原spring（antd mask也clamp:true，本轮未改未逐帧验证；其原参数近临界，未声称与react-spring数值逐帧相等）。
- 复用Duration+Easing clamp采样，不是react-spring内部Clamp实现；动画中途再次切换选中/再次滚动会按MyGo Duration过渡从当前值改道，不保留原弹簧速度。实证仅Light standard390宽默认字体的Tabs/Capsule；Dark/Compact/HighContrast、自定义主题/字体尺寸、ReduceMotion、RTL/自动滚动关闭等未另逐帧。旧backlog（Notification容器、Menu固定inline、ghost退场内容子树、Tooltip离开延迟、TextInput长值滚动、其他未移植API等）保留，整体goal active。

> **后续（Round172 §180）：** §179.4中“JumboTabs未改”的边界已关闭：JumboTabs经 `use-tab-list-scroll.js` 的自动滚动同样改为clamped并加入`TestUIUXMobileTabScrollClamped`表驱动。其Mask与其它未列范围仍保留。

## 180. Round 172：ant-mobile JumboTabs 自动横向滚动补齐 use-tab-list-scroll 的 clamp（无过冲）（2026-12-27，goal round 172）

### 180.1 对照、真实发现

- antd-mobile 5.43.0 `jumbo-tabs/jumbo-tabs.js:41-47`与`capsule-tabs/capsule-tabs.js:40-42`都调用 `utils/use-tab-list-scroll.js`；该工具`:7-15`的 scrollLeft `useSpring`为 `config:{tension:300, clamp:true}`（默认 mass1/friction26），`:28-35`仅在`maxScrollDistance>0`且activeIndex有效时滚到居中并夹取[0,max]。JumboTabs没有墨条，仅header的ScrollMask与自动scroll。
- Round171曾把Tabs墨条/滚动与Capsule滚动套用clamped，但明确保留JumboTabs未改。Round172探针（Light390×180十项`JumboTab{Title,Description:"说明"}`，初始选项一选中，`cur.Set(6)`切第7项，跟踪“选项九”的屏幕X）确认旧 `misc.go:220` raw spring同样过冲：初始x9=548，终态x9=307.5；旧帧6最低300.882（滚动比目标多走约6.618px）→302.935→307.676回摆→307.500停稳（frame21）。即缺口真实，不只是“未验证”。

### 180.2 实现

- `ant-mobile/misc.go:220-223`：JumboTabs的两个spring仍是原参数；只将 `scrollSpring`（`misc.go:222`）从raw `{Mass1,Stiffness300,Damping26}` 改为复用 `clampedSpringAnimation(ui.SpringOptions{Mass:1,Stiffness300,Damping26})`（helper在popup.go:78-101，Round170/171同源）。`misc.go:420 scrollState.ScrollTo(target,0,scrollSpring)`自动改为无过冲曲线。
- 未改 `maskSpring`（`misc.go:223`仍是raw near-critical spring）、`JumboTab`外观/布局/文案/禁用/键盘/内容面板/API；无新符号。与Tabs/Capsule的clamp语义一致，不新增第三套算法。

### 180.3 验证

- 复用并把既有正式 `ant-mobile/uiux_tabs_motion_test.go:125 TestUIUXMobileTabScrollClamped` 扩展为三入口表驱动：`:137`新增`{"jumbo", JumboTabs(...)}`（十项Title+Description"说明"，视口统一390×180）；原断言完全沿用：逐帧记录“选项九”X，至少3帧、有中间位置、单调不向回走、全程`>=finalX-0.02`、终帧稳定且再推一帧无滞后回弹。既有Tabs/Capsule两子测仍PASS。
- clamp后Jumbo探针：frame0=548 → frame1=493.821 → frame2=408.737 → frame3=346.532 → frame4=314.109 → frame5=307.500，之后恒307.500直至anim=false；不再低于307.5/无回摆。旧/新日志 `.audit/r181-jumbo-scroll-before.log`（旧最低300.882/回弹307.676）、`.audit/r181-jumbo-scroll-after.log`（clamp后到307.5即平）。临时`r181_jumbo_scroll_probe_test.go`已删。
- 新表驱动与既有Jumbo测试日志`.audit/r181-tabs-jumbo-formal.log`：TestUIUXMobileTabScrollClamped含tabs/capsule/jumbo三子测PASS，JumboTabs/Arrow/DisabledContentKeyboard全PASS；完整`go test ./ant-mobile -count=1 -timeout 300s` PASS21.283s。
- 静态门禁全过：gofmt clean、git diff --check、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues、ant/ant-mobile apidiff无本轮变化、docsite `TestSamplesCoverExportedAPI`。无示例/API/静态画面变化，桌面1556张与移动16张golden预期不变。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant30.845s、ant-mobile49.409s、samples71.550s、samples/mobile6.652s、docs/tutorial87.406s、habit-mobile11.566s、gallery12.112s、gallery-mobile4.357s，其它包均ok）；第二次最终全仓全绿（ant28.580s、ant-mobile46.339s、samples51.729s、samples/mobile5.484s、docs/tutorial60.795s、habit-mobile16.839s、gallery10.613s、gallery-mobile4.065s，其它包均ok）。

### 180.4 边界

- 本轮只改JumboTabs自动横向滚动spring（同一clamp采样）；不改Tabs/Capsule墨条与scroll（沿用Round171）、不改任何Mask、JumboTab静态外观/内容/交互、滚动用户拖动/边界目标夹取、TabBar或其它控件。无新API。
- 仍为Duration+Easing clamp采样，不是react-spring内部Clamp；中途再次选中/滚动会从当前值按Duration过渡，不保留原弹簧速度；停稳后再推进一帧不再移动的既有正式断言保留。实证仅Light390×180默认字体JumboTabs（Tabs/Capsule同表）；Dark/Compact/HighContrast/自定义主题/RTL/ReduceMotion/自动滚动关闭等未另逐帧。
- 旧backlog（Notification容器、Menu固定inline、ghost退场内容子树、Tooltip离开延迟、TextInput长值滚动、其它未移植API等）保留，整体goal active。

## 181. Round 173：ant-mobile Collapse 箭头旋转方向对齐 antd `rotate(-180deg)`（由 +180 改逆时针；300ms ease中点方向回归）（2026-12-27，goal round 173）

### 181.1 对照、真实发现

- antd-mobile 5.43.0 `collapse.css:2-10`：`.adm-collapse-arrow { transform:rotate(0deg); transition:all ease .3s }`；active `.adm-collapse-arrow-active { transform:rotate(-180deg) }`。即向下箭头展开时逆时针转180°，收起反向；终态都朝上/下，但中间帧路径方向不同。
- MyGo `style.Transform` godoc明确：“Rotate degrees, clockwise”。本地 `collapse.go`旧值是 `s.Transform{Rotate: 180}`——初始朝下箭头顺时针转，展开中途与antd镜像；终态因±180重合，静态截图发现不了。Round173用边框外像素探针（Light390×200，一项标题“高级”；只扫右端箭头Light色像素、排除#eee底线）逐帧测：
  - 初始向下箭头左右对称（bbox361..375×21..29，tipDelta0，tipDelta定义见181.3）。
  - 旧+180在近90°横置帧：bbox365..375×17..29 `tipDelta=-3.27`、365..374×20..33 `tipDelta=-3.56`，为左尖“<”（顺时针）；与antd逆时针右尖相反。
  - 改-180后镜像帧：bbox361..371×17..29 `tipDelta=+3.03`、362..371×20..33 `tipDelta=+3.56`，为右尖“>”；收起过程近90°帧 `tipDelta=+4.02/+3.11/+2.90`，最终回到向下对称箭头（tipDelta0）。
- 同时核实Collapse高度并非新缺口：antd `collapse.js:25-38`高度spring `precision.01/mass1/tension200/friction25/clamp:true`，本地 `collapse.go:167-171`参数相同但未套clamp。MyGo `transition.go:590`对`propCollapse`进度已 `min(max(v,0),1)`夹取；Round173红底盒探针（120px高）可见高度 展开`0→22→60→90→109→120`、收起`120→96→58→28→9→0`，没有越过120/0或回摆。因此本轮不改高度spring（不声称改了clamp）。
- 另勘察到antd `image-viewer/slides.js:10-27` 用 `tension:250, clamp:true` 做翻页位移；本地 `overlay.go:191`用 `mobile.PageView`，其 `ui.Snappy`（Duration+Bounce.15）settle并非该spring，且MyGo未暴露可替换transition，本轮不重做PageView，登记为剩余边界。

### 181.2 实现

- `ant-mobile/collapse.go:122`：`s.Transform{Rotate: 180}` 改为 `s.Transform{Rotate: -180}`。同步更新`:113-114`注释，标明antd `rotate(-180deg)`与MyGo正角顺时针，负号才逆时针。未改动画Duration300ms/easeCSS、颜色/尺寸/布局、终态、交互、API。

### 181.3 验证

- 新增 `ant-mobile/uiux_collapse_arrow_motion_test.go`：`:22 uiuxCollapseArrowScan`仅扫右端箭头像素，按行重心定义 `tipDelta = 中行平均X - 上下开口行平均X`；`:77 TestUIUXMobileCollapseArrowDirection`：Light390×200一项Collapse，展开与收起各循环逐帧扫箭头，取“高>宽且高-宽最大”的近90°帧，断言不是细长帧则失败、tipDelta>1（右尖逆时针）；还断言中间active值0/-1、终态收起回tipDelta≈0的对称下箭头。
- 正式 `.audit/r182-collapse-arrow-formal.log`：新测试0.02sPASS、既有`TestCollapseToggle`PASS、`TestUIUXMobileStateMotionActivation`五子测仍PASS。前后探针日志`.audit/r182-collapse-arrow-before.log`/`-after.log`；高度探针`.audit/r182-collapse-motion-probe.log`；临时`r182_collapse_motion_probe_test.go`、`r182_collapse_arrow_probe_test.go`已删。
- 完整 `go test ./ant-mobile -count=1 -timeout 300s` PASS20.314s。静态门禁全过：gofmt clean、git diff --check、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues、ant/ant-mobile apidiff无本轮变化、docsite `TestSamplesCoverExportedAPI`。未改示例/静态布局，桌面1556张与移动16张golden预期不变。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant24.818s、ant-mobile38.977s、samples48.892s、samples/mobile7.744s、docs/tutorial50.977s、habit-mobile13.240s、gallery10.638s、gallery-mobile3.652s，其它包均ok）；第二次最终全仓全绿（ant29.375s、ant-mobile51.866s、samples55.739s、samples/mobile3.941s、docs/tutorial66.573s、habit-mobile16.836s、gallery8.688s、gallery-mobile3.584s，其它包均ok）。

### 181.4 边界

- 本轮只改Collapse箭头旋转路径方向（及注释）；不改旋转时长/缓动、终态、尺寸/颜色/字重、高度展开收起（已验证无可见clamp偏差）、禁用/键盘/内容/API。实证仅Light standard390宽、标题“高级”、默认字体与300ms；Dark/Compact/高对比、自定义主题、ReduceMotion、不同DPI未另逐帧，也不声称逐帧角度/整条曲线与浏览器像素一致（只测中点方向）。
- 仍开放的勘察项：ImageViewer的mobile.PageView使用MyGo `ui.Snappy`（非antd slides tension250 clamp），本轮未改；Collapse原spring未套clamp但MyGo对collapse进度已夹取；Mask/ScrollMask clamp、其它旧backlog（Notification容器、Menu inline、ghost退场内容子树、Tooltip离开延迟、TextInput长值滚动、其它未移植API等）保留，整体goal active。

## 182. Round 174：ant-mobile PasscodeInput 错误抖动逐段对齐 CSS ease-in-out（旧MyGo关键帧默认Linear；3×100ms不变）（2026-12-27，goal round 174）

### 182.1 对照、真实发现

- antd-mobile 5.43.0 `passcode-input/passcode-input.css:44`（错误态，另一处`:73`同）`animation: 100ms ease-in-out 0s 3 normal none running adm-shake-horizontal`；`:103-107` 关键帧按时间百分比给X位移，本地已正确映射为0..100ms的序列 `0,-4,5,-1,8,0,-8,1,-5,4,0`（每10ms一个，共100ms），`Repeat:2`在MyGo是“首次后再重复2次”=共3次300ms，与CSS iteration-count3一致。
- 本地 `misc.go:83-103` 用 `ui.Animated.Play([]ui.Keyframe...)`，旧的关键帧只有At/Value、没有Ease。MyGo `Keyframe`文档明确“Ease is the curve of the segment arriving at this frame, Linear when nil”；所以每个10ms段是线性折线，而CSS `animation-timing-function:ease-in-out`（`cubic-bezier(0.42,0,0.58,1)`）应用于每两帧之间。问题在**曲线**，不在位移值、关键帧时间或循环次数。
- 用Tester虚拟时钟`c.Now()`与 `outer.Bounds().X` 实测（Light、`PasscodeInput(code, PasscodeLength(6), PasscodeError(true))`、300×120）：旧Linear的同帧位移是直线插值折线，逐帧模型最大偏差 `1.065px`；尤其开头几帧相对位移与CSS ease-in-out不同。`NewTester`已有首个16ms帧，正式测试以view构建时的虚拟时刻为origin，采样至 `stop=304ms`（18个anim帧，最后一次Frame到304ms才停）。

### 182.2 实现

- `ant-mobile/motion.go:56`新增包内 `easeInOutCSS = cubicBezier(0.42, 0, 0.58, 1)`（注释列到常用动效曲线；不新增导出API）；保留既有easeCSS/easeMdBaz。
- `ant-mobile/misc.go:85-103`：保留原 `frames` 的At/Value与 `Repeat:2`，从i=1起给每个到达帧`frames[i].Ease=easeInOutCSS`（0ms首帧无需到达曲线），再`shake.Play(frames, ui.KeyframeOptions{Repeat:2})`。仅错误抖动的段插值改变；无位移/时长/样式/布局/回调/API变化。

### 182.3 验证

- 新增 `ant-mobile/uiux_passcode_shake_motion_test.go`：`:12-13`原序列常量；`:15 uiuxPasscodeShakeOffset(t,ease)`按CSS cubic-bezier逐段算期望（ease=false为旧Linear对照）；`:38 TestUIUXMobilePasscodeShakeEasing`在Light300×120记录每Frame的虚拟时刻与outer真实Pose X，待动画停止后以终态X24为基准，逐样比对ease-in-out期望与旧Linear期望。
- 正式日志`.audit/r183-passcode-shake-formal.log`：`stop=304ms samples=18 baseX=24.00 maxErrEase=0.000px oldLinearErr=1.065px`，断言`maxErrEase<=0.12px`且旧线性误差`>=0.5px`（确保回归能区分）；并断言最后`tt.Animating=false`、300ms附近停稳、至少15个采样帧覆盖三次循环。
- 旧/新探针日志（以NewTester后首次采样为相对t0）：`.audit/r183-passcode-shake-before.log` 旧Linear前3帧outer X=`25.4→24.8→25.6`；`.audit/r183-passcode-shake-after.log` 新ease-in-out同帧=`26.013→23.735→24.653`（基准终态X24）；临时`r183_passcode_shake_probe_test.go`已删。另临时测了Dropdown开/关（`.audit/r183-dropdown-motion-before.log`）：打开已真滑入、关闭也有约14帧退场/遮罩淡出，不是旧Popup缺陷；对应`r183_dropdown_motion_probe_test.go`已删、未改Dropdown。
- 既有PasscodeInput/Password/Nil/NoStrayCaret/PasscodeErrorState测试全PASS；完整`go test ./ant-mobile -count=1 -timeout 300s` PASS16.062s。静态门禁全过：gofmt clean、git diff --check、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues、ant/ant-mobile apidiff无本轮变化、docsite `TestSamplesCoverExportedAPI`。无示例/静态布局变化，桌面1556张与移动16张golden预期不变。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant23.751s、ant-mobile38.516s、samples45.459s、samples/mobile8.098s、docs/tutorial50.759s、habit-mobile13.956s、gallery13.066s、gallery-mobile4.176s，其它包均ok）；第二次最终全仓全绿（ant27.918s、ant-mobile45.160s、samples53.355s、samples/mobile5.940s、docs/tutorial62.988s、habit-mobile14.455s、gallery10.522s、gallery-mobile4.935s，其它包均ok）。

### 182.4 边界

- 本轮只改PasscodeInput错误抖动的关键帧段曲线与新增内部常量；不改错误抖动序列值/100ms×3/Repeat语义、PasscodeInput其它外观/焦点/输入/禁用/密码掩码/API，也不改OneTimeCodeInput自身caret blink/其它CSS动画（仍沿用MyGo实现）。`PasscodeError(true)`静态选项的行为不变。
- 实证仅Light300×120默认字体、初始已error的构建时抖动；Dark/Compact/HighContrast、自定义主题、ReduceMotion、不同DPI、运行中动态触发错误（若将来支持）未另逐帧。MyGo关键帧曲线按CSS cubic-bezier(.42,0,.58,1)匹配，不声称带浏览器反锯齿逐像素相等。旧backlog（Notification容器、Menu inline、ghost退场内容子树、Tooltip离开延迟、TextInput长值滚动、其它未移植API等）与ImageViewer/PageView等未做项保留，整体goal active。

## 183. Round 175：ant-mobile Skeleton 扫光逐周期对齐 CSS ease（1.4s infinite；旧为线性相位；像素重心回归）（2026-12-27，goal round 175）

### 183.1 对照、真实发现

- antd-mobile 5.43.0 `skeleton.css:11-14`：animated 背景 `linear-gradient(90deg, rgba(190,190,190,.2) 25%, rgba(129,129,129,.24) 37%, rgba(190,190,190,.2) 63%)`，`background-size:400% 100%`，`animation:adm-skeleton-loading 1.4s ease infinite`；`:32-39` 0% `background-position:100% 50%` → 100% `background-position:0 50%`。CSS `ease`=cubic-bezier(.25,.1,.25,1)，作用于每个1.4s周期，不是线性相位。
- 本地 `skeleton.go:48-70` `skeletonBlock` 用 `phase=float32(p.Now().UnixMilli()%1400)/1400` 线性推进高光带：旧版1.4s总时长/周期、颜色、bandW=.8W、RepaintAfter16与ReduceMotion都正确，唯独相位缺少ease。Tester虚拟时钟Light300×100，在`ui.Box().Style(s.Width(260), s.Padding(12))`内放`skeletonBlock(100,18,true)`，块框`{12,12,236,18}`；在中行y=21扫描比底色242更暗的像素，以暗度加权求高亮重心X。
- 同一raw相位（UnixMilli()%1400/1400）旧线性实测→新ease实测X：raw .0729: 24.13→21.79；.1886:42.49→59.42；.2464:53.52→106.00；.3043:69.90→162.32；.3621:89.85→197.85；.4200:115.00→216.18；.4779:143.00→227.19。新轨迹把高光更快推入/穿过块内，随后长时间在块外保留静态底色，符合ease前快后慢。
- 为独立判定曲线而非只看“有像素变化”，测试按本地同一渐变几何构造预期重心（bandW=.8W、中心-0.4W→1.6W、alpha三角裁剪到块内）。旧线性实测与预测最大偏差0.36px（仅取可见帧）；改ease后实测对ease预测最大0.30px，对旧线性预测最大107.98px。正式log `.audit/r184-skeleton-motion-formal.log`: `samples ease=12 linear=12 maxErrEase=0.30px oldLinearErr=107.98px`。旧/新probe `.audit/r184-skeleton-motion-before.log`/after，临时`r184_skeleton_motion_probe_test.go`已删。

### 183.2 实现

- `ant-mobile/skeleton.go:54-57`：注释标skeleton.css:14 animation/ease；计算改 `phase := easeCSS(float32(p.Now().UnixMilli()%1400)/1400)`，复用既有包内`easeCSS=cubicBezier(.25,.1,.25,1)`（motion.go:55）。不改1400ms周期、Draw重绘16ms、颜色/渐变stop、band宽.8W、位置映射、ReduceMotion静态返回、占位度量/间距/API。

### 183.3 回归与验证

- 新增`ant-mobile/uiux_skeleton_motion_test.go`：`:16 uiuxSkeletonCentroid`实际像素暗度重心；`:40 uiuxSkeletonCentroidAt`几何模型；`:83 TestUIUXMobileSkeletonMotionEasing`采25帧（步进65ms，覆盖两个周期段），断言ease误差≤.6px且旧线性误差≥50px（防止恒真）。`:117 TestUIUXMobileSkeletonMotionPeriod`在1384ms Advance后虚拟时钟恰1400ms、整图逐字节回到首帧；`SetReduceMotion(true)`后350ms像素不变。
- 既有`uiux_picker_family_loading_test.go:249-260`原固定“+200ms应变化”在ease后失败：该时刻可能正处高光扫出块外的静态底色区段（这是新曲线的正常行为，不是动画消失）。改为从before起最多18次65ms采样、任一像素变化即证明Skeleton仍在动，仍要求CascadeView loading是4行动画Skeleton；非放宽为恒通过。`TestSkeleton`、`TestCascadeViewLoadingSkeleton`、`TestCascaderLoadingSkeleton`及新2测全PASS（`.audit/r184-skeleton-motion-formal.log` 包1.035s）。
- 完整`go test ./ant-mobile -count=1 -timeout 300s` PASS17.129s。gofmt clean、git diff --check、go vet、go run ./internal/check、golangci-lint 0 issues、ant/ant-mobile apidiff无本轮变化、docsite覆盖通过；未改示例/静态布局，golden桌面1556/移动16不变。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant29.790s、ant-mobile46.425s、samples61.523s、samples/mobile7.191s、docs/tutorial91.610s、habit-mobile13.903s、gallery13.395s、gallery-mobile3.795s，其它包均ok）；第二次最终全仓全绿（ant28.139s、ant-mobile43.178s、samples45.514s、samples/mobile7.514s、docs/tutorial63.769s、habit-mobile20.109s、gallery9.475s、gallery-mobile3.494s，其它包均ok）。

### 183.4 边界

- 本轮仅改Skeleton扫光（含Cascader/CascaderView loading共用的`skeletonBlock`）的逐周期ease相位；不改时长/颜色/几何/ReduceMotion；不改SpinLoading/DotLoading/Switch loading-rotate（已核对分别为linear/既定逻辑，不动）。未改其它CSS动画或API。
- 实证仅Light300×100默认字体、直接单个titleless块，25个离散步采样（不声称逐浏览器像素/曲线每点）。Dark/Compact/HighContrast/自定义主题/RTL/自定义DPI、头像组合/长列表、动态主题切换未另逐帧；ReduceMotion仅测此块静止。旧backlog（Notification容器、Menu inline、ghost退场内容子树、Tooltip离开延迟、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、Mask/ScrollMask、其它未移植API等）保留，整体goal active。

## 184. Round 176：ant-mobile NoticeBar 每段跑马灯时长取整到整秒对齐 notice-bar.js（旧精确线速小数秒；定时器回归）（2026-12-27，goal round 176）

### 184.1 对照、真实发现

- antd-mobile 5.43.0 `notice-bar.js:13-14` 默认 `delay:2000`、`speed:50`；`start()` 中 `initial` 首轮瞬移到 `translateX(0)`、后续瞬移到 `translateX(container.offsetWidth)`（`:46-52`），`distance = initial ? text.offsetWidth : container.offsetWidth + text.offsetWidth`（`:53`），`:55` 设置 `transitionDuration = Math.round(distance / speed) + 's'`，再滚到 `translateX(-text.offsetWidth)`（`:56`）；`notice-bar.css:61` 保持 linear。即每段时长**四舍五入到整秒**，不是按精确小数秒匀速；首轮 distance 只算文本宽，后续才加容器宽。
- 本地 `noticebar.go` 原先默认2s延迟、线速50px/s、首轮/后续距离、方向、linear与循环都已对齐，但 `dur = dist / marqueeSpeedPxPerMs * ms` 保留分数秒。Tester.NextTimer 探针（Light390×120默认字体，读取帧步剩余的下一轮定时器）：`strings.Repeat("很长的活动公告内容",12)` 首轮32.368s、后续39.168s，上游整秒应32s/39s；另一条368字左右的长公告首轮13.768s、后续20.584s，上游应14s/21s。偏差约−0.368s～+0.416s，属于每段动画时长偏差，不是速度曲线或循环中断。

### 184.2 实现

- `ant-mobile/noticebar.go:24-31` 新增内部 `marqueeDuration(distancePx float64) time.Duration`：`time.Duration(math.Round(distancePx/(marqueeSpeedPxPerMs*1000)))*time.Second`，直接对应 `notice-bar.js:55` 的 `Math.round(distance/speed)` 秒；新增 `math` import。`:173-177` 仍以首轮 `tw`、后续 `float64(bw)+float64(tw)` 为distance，再 `dur := marqueeDuration(dist)`。不改默认2s延迟、50px/s基准、瞬移动画起点/终点、linear、循环调度、关闭定时器清理、ReduceMotion、wrap/颜色/图标/API。

### 184.3 回归与验证

- 新增 `ant-mobile/uiux_noticebar_motion_test.go:21 TestUIUXMobileNoticeBarScrollDurations`，表驱动两条长公告，读取 `tt.NextTimer()`：首轮应约32s/14s，后续两轮各约39s/21s；因 Tester 帧步进后读到的是剩余量，断言给±100ms时钟余量（旧值偏368/232ms仍红，非恒真）。修复前红灯日志 `.audit/r186-noticebar-formal-before.log`: `首轮 transitionDuration=32.368s want上游整秒32s`、`13.768s want14s`；修复后同测PASS（31.984s/13.984s等16ms帧步余量内）。既有 `TestNoticeBar`、`TestNoticeBarCloseStopsMarqueeTimer`、`TestNoticeBarCloseButton` 全PASS；`.audit/r186-noticebar-formal.log`。临时 `r186_noticebar_motion_probe_test.go` 与 `r185_mask_spring_probe_test.go` 已删。
- 完整 `go test ./ant-mobile -count=1 -timeout 300s` PASS26.649s。gofmt clean、git diff --check、go vet、go run ./internal/check、golangci-lint 0 issues、ant/ant-mobile apidiff无本轮变化、docsite覆盖通过；未改示例/静态布局，golden桌面1556/移动16不变。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant27.835s、ant-mobile50.902s、samples64.969s、samples/mobile9.123s、docs/tutorial83.762s、habit-mobile21.331s、gallery9.240s、gallery-mobile7.718s，其它包均ok）；第二次最终全仓全绿（ant31.910s、ant-mobile49.526s、samples64.343s、samples/mobile3.673s、docs/tutorial88.135s、habit-mobile14.481s、gallery9.074s、gallery-mobile3.396s，其它包均ok）。

### 184.4 边界

- 本轮仅改滚动 NoticeBar 每段 transition 时长的秒级取整；不改文本测量/子像素宽度处理（上游 offsetWidth 为整数DOM测量，本地保留自身实测浮点宽作为distance输入）、不新增上游 delay/speed自定义。实证仅Light390×120默认字体两条长中文公告的定时器读数，未逐帧测滚动像素位置/速度；Dark/Compact/HighContrast/自定义主题/RTL/ReduceMotion/极窄容器下四舍五入为0s等未另测。`scroll=false`、wrap、关闭行为及API不变。（后续 Round177 §185：已关闭“仅挂载时一次决定”的边界——Resize后按当前尺寸重算、可容纳立即停滚并复位、恢复窄窗立即重播；独立文本DOM mutation observer 仍未做。）
- 本轮另行复核但未改：Passcode caret-blink是MyGo文本编辑器原生530ms切换/30s后常亮，不可在本地不改上游下替换；Mask `clamp:true` 的裸spring最大数值过冲约0.000081（Popup/Toast等250/30）或近无过冲（Tabs默认170/26），且Popup遮罩像素在约384ms已量化到背景静态，可见收益不足未改（`.audit/r185-mask-spring-probe.log`、`.audit/r185-popup-mask-pixels.log`）；桌面Notification list-content 600ms+200ms delay需要共享容器架构，本地每卡独立自算绝对位置，未做。上述与旧backlog（Notification容器、Menu inline、ghost退场内容子树、Tooltip离开延迟、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体goal active。

## 185. Round 177：ant-mobile NoticeBar 跑马灯 Resize 跟随对齐 notice-bar.js ResizeEffect（宽窗停滚复位、恢复窄窗立即重播、动画中变宽即停）（2026-12-27，goal round 177）

### 185.1 对照、真实发现

- antd-mobile 5.43.0 `notice-bar.js:32-70` 状态：`delayLockRef` 初始true，首个 `delay` timeout 后才置false并调用 `start()`（`:58-61`）；`start()` 在 `delayLock||wrap` 时早退（`:35`），随后 **先**检查 `container.offsetWidth >= text.offsetWidth`（`:39-43`）——命中则 `animatingRef=false`、移除 transition-duration 与 transform 并停止，这个判断在 `if(animatingRef.current) return`（`:45`）之前；未停且仍在动画时早退；否则用当前尺寸决定 `initial` / `distance=initial?textWidth:containerWidth+textWidth` 并启动新一段。`transitionend` 会 `animatingRef=false; start()` 重算下一轮（`:86-89`）。`useResizeEffect` 在 containerRef 尺寸变化后调用 `start()`（`:62-64`），`useMutationEffect` 在文本子树变化后调用（`:65-71`）。因此 delay锁期间Resize须等 timeout 后按新尺寸决定滚/不滚；解锁后已静止且变宽可容纳时，恢复窄窗应**立即**重启（不重新等2s）；动画中变宽到可容纳要立即停滚并清位移。
- 本地原实现 `started` 布尔+闭包捕获 `tw/bw`+只在最初 `ui.Effect` 启动一次，尺寸信号虽能重跑 Effect但被 `started` 挡住，且后续 cycle 用时旧尺寸。探针 Light390×120→Resize800×120（默认字体一条690px左右长公告）：旧 delay前变宽后，delay结束仍 `next=13.968s ok=true timers=1 anim=true`；动画中1s后变宽到可容纳仍 `next=13.404s ok=true timers=1 anim=true`。修复后同探针：宽窗delay结束 `next=0s ok=false timers=0 anim=false`；回窄窗立即 `next=13.968s timers=1 anim=true`；动画中变宽立即 `next=0s ok=false timers=0 anim=false`。旧/新log `.audit/r187-noticebar-resize-before.log`/after；临时 `r187_noticebar_resize_probe_test.go` 已删。

### 185.2 实现

- `ant-mobile/noticebar.go:149-203` 把跑马灯改成与上游等价的状态机：`timer`、`delayDone`、`running`、`hasTransform`。`stopMarquee`（:151）用于关闭清理：取消活动 timer 并 `slide.Jump(0)` 停止动画复位。`start()`（:158）：每次读取当前 `txt.Size().Get().Width` / `box.Size().Get().Width`；无效或 `!delayDone` 返回；若 `tw<=bw`（:165，先于running判断）取消timer、`running/hasTransform=false`、`slide.Jump(0)`返回；`running` 或 ReduceMotion 时早退；初始 `!hasTransform` → `Jump(0)`、distance=tw，后续 → `Jump(bw)`、distance=bw+tw；沿用Round176 `marqueeDuration(dist)` 整秒时长与linear，`slide.Animate(-tw,dur)` 并排 dur 后回调；回调 `timer=nil; running=false; start()` 模拟 transitionend。首个 `c.After(2s)`（:198）只置 `delayDone=true` 后 `start()`；`ui.Effect(func(){ start() })`（:203）读取 txt/box 尺寸信号，随 Resize 重跑。默认2s延迟、50px/s、首轮/后续距离、方向、循环、关闭清理、RM、颜色/布局/API不变；删除旧的“仅挂载时决定”注释。

### 185.3 正式回归与验证

- 在同 `ant-mobile/uiux_noticebar_motion_test.go` 增加：`:86 uiuxNoticeBarTextX`（取真实文本 X）；`:106 TestUIUXMobileNoticeBarResizeFollow`——`窄窗2s`→`Resize800`→delay结束断言 `Timers=0/!Animating`、X回宽窗布局原位、再推2s无残留；`Resize390`后断言 timer/Animating恢复，再推1s文本X左移>10px（真实恢复滚动）。`:162 TestUIUXMobileNoticeBarResizeDuringAnimationStops`——delay后滚动1s文本已左移>10px，Resize800后立即 `Timers=0/!Animating`、X回到delay前静态基线±1px、再推2s无残留。Round176 `:21 Test...ScrollDurations`与既有 `TestNoticeBar`/`CloseStopsMarqueeTimer`/`CloseButton`全PASS（`.audit/r187-noticebar-formal.log` 包1.004s）。中途一次失败因新测拿动画启动后X(36.42)当基线，正确静态X为38.00；已改测静态基线后通过。
- 完整 `go test ./ant-mobile -count=1 -timeout 300s` PASS24.924s。gofmt clean、git diff --check、go vet、go run ./internal/check、golangci-lint 0 issues、ant/ant-mobile apidiff无本轮变化、docsite覆盖通过；未改示例/静态布局，golden桌面1556/移动16不变。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant30.083s、ant-mobile43.273s、samples48.501s、samples/mobile5.775s、docs/tutorial56.412s、habit-mobile12.458s、gallery10.694s、gallery-mobile3.605s，其它包均ok）；第二次最终全仓全绿（ant21.735s、ant-mobile33.797s、samples37.644s、samples/mobile3.208s、docs/tutorial44.222s、habit-mobile12.635s、gallery7.548s、gallery-mobile2.979s，其它包均ok）。

### 185.4 边界

- 本轮只让滚动 NoticeBar（`scroll && !wrap`）通过 `txt/box` Size Effect 响应运行时尺寸变化（Resize/布局宽度变化），未新增独立DOM subtree MutationObserver（NoticeBar字符串重建已有整组件重建路径）；不改文本测量/速度基准/时长整秒取整/linear/颜色图标。宽度变化而仍溢出时，动画中不中途重启而是等本轮 timer/transitionend 后再用新尺寸（与上游 `if(animatingRef.current) return` 一致）；变宽到可容纳则立即停；恢复窄窗在delay已解锁时立即启动第一轮（初始 translateX0→-text）。（后续 Round178 §186：已新增 `NoticeBarDelay` / `NoticeBarSpeedDIP` 两选项，关闭“不新增 delay/speed”的边界；MutationObserver仍未做。）
- 实证仅Light390×120与800×120默认字体一条长中文公告的定时器/X读数（正式还含两条时长样例）；未测Dark/Compact/HighContrast/自定义主题/RTL/ReduceMotion下Resize、极窄/多行/hover嵌套/动态文本替换、动画中途连续多次Resize的亚帧时间。旧backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体goal active。

## 186. Round 178：ant-mobile NoticeBar 补齐 delay/speed 上游 props（NoticeBarDelay / NoticeBarSpeedDIP；默认2s/50不变；0延迟与非法速度回退回归）（2026-12-27，goal round 178）

### 186.1 对照、真实发现

- antd-mobile 5.43.0 `notice-bar.js:13-14` defaultProps `delay:2000, speed:50`；组件实际使用 `mergedProps.delay/speed`（`:24-31`），`useTimeout(..., mergedProps.delay)`（`:58-61`），`transitionDuration = Math.round(distance / speed)s`（`:53-55`）。到Round177为止，本地 NoticeBar 的默认2s、50px/s、首轮/后续距离、Resize状态机与整秒时长都已对齐，但这两个上游动画prop未暴露：delay写死`c.After(2*time.Second)`，speed写死`marqueeDuration(distance)`内部50。这是动画配置面/交互能力差异，不是默认值差异。
- 本轮用现有选项命名惯例补齐：时间用 `time.Duration`（同 `ToastDuration`），裸像素速度带DIP后缀（同`*DIP`尺寸族）。语义：`NoticeBarDelay(d)` 设置首个2s等待/解锁时机（`<=0`立即）；`NoticeBarSpeedDIP(speed)` 设置px/s速度（裸DIP/秒，默认50；非正/非有限值回退50）。每段仍按上游 `Math.round(distance/speed)` 取整到秒；若极端小distance/极快speed四舍五入为0，则本地用1s下限，避免 `c.After(0)` 循环空转（上游CSS `0s` transition不触发transitionend，属异常边界）。

### 186.2 实现

- `ant-mobile/noticebar.go:20-24` 内部默认值 `marqueeDefaultDelay=2s`、`marqueeDefaultSpeedDIP=50`；`:30 marqueeDuration(distancePx, speedDIP float64)` 改为使用传入speed做`math.Round(distancePx/speedDIP)`，取整<1时钳到1s；`:218` 调用 `marqueeDuration(dist, float64(cfg.speedDIP))`；`:227` 初始timer用 `c.After(cfg.delay)`。Round177状态机（delayDone/running/hasTransform、Size Effect、停滚复位、恢复立即重播）保持不变。
- `noticeBarConfig` 增 `delay time.Duration`、`speedDIP float32` 字段；`:74 NoticeBarDelay(d time.Duration)`、`:81 NoticeBarSpeedDIP(speed float32)` 两个新公开 Option。`:92-...` 构造默认仍 `IconSoundOutline, scroll:true, delay:2s, speedDIP:50`；构造后sanitize：负delay→0，speed非正/NaN/Inf→默认50。没有改默认视觉/布局/颜色/图标/wrap/`scroll=false`/关闭清理/API既有签名；新增导出为兼容added（apidiff0，仅列Compatible changes）。
- 示例 [samples/mobile/demos_more.go:276](<E:/Project2026/mygo-antdesign/samples/mobile/demos_more.go#L276>) NoticeDemo 使用 `NoticeBarDelay(2*time.Second)` 与 `NoticeBarSpeedDIP(50)`（取默认值，静态与动画基线不变，同时保证 docs覆盖新导出）；docsite `TestSamplesCoverExportedAPI` 通过。

### 186.3 正式回归与验证

- 新增 `ant-mobile/uiux_noticebar_motion_test.go:216 TestUIUXMobileNoticeBarDelaySpeedOptions`，`:203 uiuxNoticeBarTimerNear` ±100ms Tester帧步余量。主例 Light390×120长公告 `NoticeBarDelay(500ms), NoticeBarSpeedDIP(100)`：初始 `NextTimer` 0<d<600ms且未Animating；advance后首轮应约7s（690px/100=6.9→7s）并Animating；推进1s文本真实X较静态基线左移>60px（理论≈99px）；本轮结束下一轮应约10s（容器+文本约1029px/100→10s）。子测 `invalid-speed-falls-back-50`：Delay300ms、Speed0→初始delay<400ms，随后首轮约32s（默认50基线）；`zero-delay-immediate`：Delay0、Speed100→首帧进入约7s首轮且Animating。全部PASS；同文件Round176整秒:21、Round177 Resize:106/:162与既有NoticeBar三测仍PASS。`.audit/r188-noticebar-options-formal.log` 包1.431s。
- 完整 `go test ./ant-mobile -count=1 -timeout 300s` PASS33.167s；`go test ./samples/mobile -count=1 -timeout 300s` PASS2.008s。gofmt clean、git diff --check、go vet、go run ./internal/check、golangci-lint 0 issues、ant apidiff0、ant-mobile apidiff0（Compatible changes含新 Export NoticeBarDelay/NoticeBarSpeedDIP）、docsite覆盖PASS5.747s。未改静态示例截图，golden桌面1556/移动16不变；第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant29.031s、ant-mobile46.838s、samples53.897s、samples/mobile3.486s、docs/tutorial69.688s、habit-mobile18.278s、gallery11.247s、gallery-mobile4.764s，其它包均ok）；第二次最终全仓全绿（ant32.970s、ant-mobile57.990s、samples66.594s、samples/mobile3.835s、docs/tutorial82.042s、habit-mobile18.928s、gallery8.003s、gallery-mobile3.669s，其它包均ok）。

### 186.4 边界

- 本轮只新增 NoticeBar delay/speed两个动画配置选项并让计时/时长使用它们；默认2s/50结果逐字节不变，未改文本测量/Resize状态机/整秒round/linear/关闭清理/wrap/颜色图标。delay用time.Duration（不是上游毫秒原始数）、speed用裸DIP/秒float32（不是React number）；非法负delay与非法speed按本地文档回退。极快speed导致round≤0时1s下限是本地安全偏差，高速度极端用例未另做像素/定时器正式测试。
- 实证仅Light390×120默认字体两条长公告的定时器/文本X读数，speed只测100及回退50，delay测500ms/300ms/0；未测Dark/Compact/HighContrast/自定义主题/RTL/ReduceMotion/DPR、非默认主题字号下width换算、自定义极大speed像素行程、运行中Option动态变化（选项本来就构建期静态）。独立DOM MutationObserver仍未实现；旧backlog保留，整体goal active。

## 187. Round 179：ant-mobile Swiper 自动播放补齐 autoplayInterval 并修复非loop末页永久停表（对齐 swiper.js runTimeSwiper；reverse评估后未发布）（2026-12-27，goal round 179）

### 187.1 对照、真实发现

- antd-mobile 5.43.0 `swiper.js:22-26` defaultProps `autoplay:false, autoplayInterval:3000`；`swiper.d.ts:20-22` 的公开 props 为 `autoplay?: boolean | 'reverse'`、`autoplayInterval?: number`、`loop?: boolean`。`runTimeSwiper`（`:231-239`）每 `setTimeout(autoplayInterval)` 后按 autoplay 调用 `swipePrev('auto')` 或 `swipeNext('auto')`，随后**无条件** `runTimeSwiper()` 续排；`swipeNext/swipePrev`（`:210-215`）把当前索引±1交给 `swipeTo`，loop用modulus回绕、非loop用bound夹到 `[0,total-1]`（`:188-197`），因此非loop到边界只是页不变，timer仍存活，手动改页后下一轮仍自动播放。
- 本地旧 `swiper.go` 只有 `autoplay bool`，间隔写死 `swiperAutoplayInterval=3s`；且 tick 到 `next>=count && !loop` 时直接 `return` 不再 `schedule()`，到末页 timer 消失且之后手动回页也不会恢复。旧探针 Light390×200 page初值1/count3/`SwiperAutoplay(true)`默认间隔：初始 `next=2.936s`；第一tick page2 `next=2.968s ok=true timers1 anim=true`；再推进到末页边界后 `page=2 next=0s ok=false timers=0`；`page.Set(0)`后仍 `next=0s ok=false timers=0`；再等旧interval仍 `page=0 timers=0`（上游应继续自动前进）。旧log `.audit/r189-swiper-autoplay-before.log`，r189探针已删。

### 187.2 实现

- `ant-mobile/swipe.go:102` `swiperConfig` 增 `autoplayInterval time.Duration`；`:115 SwiperAutoplayInterval(d time.Duration)` 新公开Option，默认仍 `swiperAutoplayInterval=3s`，`:149` 构造默认、`:155` 非正值回退默认3s。`:204` timer用 `cfg.autoplayInterval`；`:210-221` tick：`next=cur+1`，loop时 `((next%count)+count)%count` 回绕；非loop越界则 `next=cur` 停在边界但**继续** `schedule()`；`next!=cur` 才 `page.Set`。仍保留 ReduceMotion 不自动翻页、loop=false语义、PageView手滑/PageIndicator/OnChange与默认3s属性，不改既有公开API。
- 示例 [samples/mobile/demos_extra.go:639](<E:/Project2026/mygo-antdesign/samples/mobile/demos_extra.go#L639>) 添加 `SwiperAutoplayInterval(3*time.Second)`（默认值、基线不变，docs覆盖新导出）。apidiff0，唯一本轮新增导出 `SwiperAutoplayInterval: added`（Compatible）。
- 审慎未发布 reverse：上游 `autoplay='reverse'` 在 loop=true 的0页用 `swipePrev` 经 `getSwipeToPosition` 向后回绕到末页；本地 `mobile.PageView`（MyGo `ui/mobile/pager.go:34-39`）只有 `count` 页的有限线性track，`X`按`at/count`百分比移动，0→2会沿正向滑过两页且仅建相邻页，不能表达向后一页的回绕。试做期间若以`page.Set(2)`实现reverse会在0→2产生错误方向可见动画，故在提交前撤回所有reverse字段/Option/示例/测试，未发布半成品API；该能力留为边界。

### 187.3 正式回归与验证

- 新增 `ant-mobile/uiux_swiper_autoplay_test.go`：`:10 uiuxSwiperTimerNear` ±100ms Tester余量；`:23 TestUIUXMobileSwiperAutoplayInterval` 以 Light390×200 `SwiperAutoplay(true), SwiperAutoplayInterval(1.2s), SwiperLoop(true)` 验证初始NextTimer约1.2s，三次tick真实page信号/`OnChange`依次 `1→2→0→1`，每tick后仍排下一轮；子测 interval=0 回退默认3s。`:89 TestUIUXMobileSwiperAutoplayNonLoopKeepsTimer` 用500ms/loop=false从page1验证600ms后变2且timer存在，再600ms仍停2且timer仍在，手动`page.Set(0)`后NextTimer仍存在，再600ms自动到1。既有 `TestSwiper`、`TestSwiperNilSignal`、`TestSwiperAutoplay`全PASS；目标log `.audit/r189-swiper-autoplay-formal.log`（包1.148s）。
- 完整 `go test ./ant-mobile -count=1 -timeout 300s` PASS28.062s、`go test ./samples/mobile -count=1 -timeout 300s` PASS2.343s。gofmt clean、git diff --check、go vet、go run ./internal/check、golangci-lint 0 issues、ant/ant-mobile apidiff0、docsite覆盖PASS4.450s。未改静态示例截图，golden桌面1556/移动16不变；第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant25.820s、ant-mobile41.479s、samples53.442s、samples/mobile4.411s、docs/tutorial61.694s、habit-mobile16.131s、gallery12.288s、gallery-mobile10.450s，其它包均ok）；第二次最终全仓全绿（ant31.686s、ant-mobile46.529s、samples67.995s、samples/mobile3.415s、docs/tutorial83.604s、habit-mobile14.464s、gallery9.226s、gallery-mobile3.193s，其它包均ok）。

### 187.4 边界

- 本轮只新增 autoplayInterval（time.Duration）并修非loop边界续排；autoplay='reverse'未发布，reverse loop视觉回绕不自称完成。上游autoplay还依赖dragging状态暂停timer并在松手重启（swiper.js:242-247）；本地未接PageView拖动状态，手动滑动的暂停/重置节奏未做。未改loop有限页PageView架构/动画库、页指示器、手动翻页、SwiperOnChange初值语义或其它Swiper选项。
- 实证仅Light390×200默认字体3页、正向loop自定义1.2s与默认回退3s、非loop500ms边界；未逐帧测页面实际位移曲线/速度，仅page/OnChange与timer；未测Dark/Compact/HighContrast/RTL/ReduceMotion、count0/1/大数量、动态interval/autoplay选项（构建期静态）、拖动中暂停与重启。旧backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体goal active。

## 188. Round 180：ant-mobile PullToRefresh 补齐完成态与 completeDelay（默认500ms「刷新成功」→收起；新增 PullToRefreshCompleteDelay；旧false立即回弹无完成态）（2026-12-27，goal round 180）

### 188.1 对照、真实发现

- antd-mobile 5.43.0 `pull-to-refresh.js:13-18` defaultProps `completeDelay:500`、locale `completeText`（默认「刷新成功」）；`doRefresh()`（`:67-84`）：进入 `refreshing` 调 `await props.onRefresh()`，resolve后 `setStatus('complete')`，若 `completeDelay>0` 则 `await sleep(completeDelay)`，最后 `reset()`（`:54-65` 高度spring回0，onResolve才 status='pulling'）。因此刷新完成到收起之间应有可见完成态，默认停留500ms。
- 本地旧 `PullToRefresh` 直接把外部 `refreshing` 交给 MyGo `ScrollView.PullToRefresh`；true时覆盖层显示 `Locale.PullLoading`，但 false 时 MyGo立刻开始回弹、覆盖层也立刻消失，从不显示已预留的 `Locale.PullDone`（刷新成功），也没有完成态时长可调。MyGo手势只暴露一个刷新布尔，不提供 complete阶段，所以需要本地桥接。

### 188.2 实现

- `ant-mobile/swipe.go:477-496` `ptrConfig` 增 `completeDelay time.Duration`；默认常量 `pullRefreshDefaultCompleteDelay=500ms`（:482-484）；新公开Option `PullToRefreshCompleteDelay(d time.Duration)`（:494，antd completeDelay；默认500ms，`<=0`立即收起）。`:507` 构造默认500ms。
- `:523-565` 建立内部 `shown`（传给 MyGo原生手势/回弹）与 `completed`（完成态文案）信号；`beginComplete`：delay<=0直接清completed/shown，否则置completed=true并排 `c.After(cfg.completeDelay)`，到时清completed并置shown=false让原生指示器收起；完成期间再次刷新取消旧timer（stopComplete）。`ui.Watch(refreshing.Get, ...)`：外部true→false且shown仍true启动完成态；再次true取消timer/清完成态恢复shown=true。`ui.OnCleanup`取消timer。
- `:574-584` MyGo `PullToRefresh`改接内部 `shown`；回调保留旧语义——先确保外部refreshing=true再调用 `cfg.onRefresh()`，若回调同步把外部置回false则立刻 `beginComplete()`（异步完成由Watch处理）。`:590-604` 覆盖层由 shown驱动：`completed`时显示 `loc().PullDone`，否则 `loc().PullLoading`，尺寸/位置/颜色/文案Locale不变。外部 `refreshing` 仍是应用可读写的完成信号，API签名不变；只有展示寿命与完成态改变（旧false立即消失，现默认先显示「刷新成功」500ms再收起，与上游一致）。
- 示例 [samples/mobile/demos_extra.go:1118](<E:/Project2026/mygo-antdesign/samples/mobile/demos_extra.go#L1118>) 使用 `PullToRefreshCompleteDelay(500*time.Millisecond)` 默认值（基线不变、明确展示新Option，docs覆盖通过）；`ant-mobile/locale.go:44-52` 注释更新：PullDone完成态已接入，PullDown/PullRelease仍为原生手势预留兼容字段。

### 188.3 正式回归与验证

- 新增 `ant-mobile/uiux_pull_refresh_complete_test.go`：`:11 uiuxPullRefreshTester` Light390×300；`:34 TestUIUXMobilePullToRefreshCompleteDelay` 子测：
  1. `default-500ms`：外部Set(true)→仅PullLoading；Set(false)→仅PullDone，NextTimer在(300ms,500ms]内（Tester帧步余量）；Advance300ms仍PullDone，再推进到timer到期后两种文案均消失。
  2. `custom-delay-and-rerefresh-cancels`：Option1200ms，Set(false)后800ms仍完成态；此时Set(true)立即回PullLoading/PullDone消失，advance1500ms后仍Loading且 `Timers()==0`（旧完成timer已取消）。
  3. `non-positive-delay-hides-immediately`：Option0，Set(false)后无PullDone/Loading。
  既有 `TestPullToRefresh`/`TestPullToRefreshNilSignal` PASS；目标log `.audit/r190-pull-refresh-formal.log` 包1.365s。一次`demos_extra.go`未gofmt被门禁拦截，已gofmt并重跑静态门禁通过（不涉逻辑）。
- 完整 `go test ./ant-mobile -count=1 -timeout 300s` PASS36.898s、`go test ./samples/mobile -count=1 -timeout 300s` PASS2.648s；gofmt clean、git diff --check、go vet、go run ./internal/check、golangci-lint 0 issues、ant-mobile apidiff0（Compatible新增`PullToRefreshCompleteDelay`）、docsite覆盖PASS6.860s。未改静态截图，golden桌面1556/移动16不变；第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant23.863s、ant-mobile37.829s、samples46.134s、samples/mobile6.240s、docs/tutorial81.342s、habit-mobile9.175s、gallery8.888s、gallery-mobile10.269s，其它包均ok）；第二次最终全仓全绿（ant27.553s、ant-mobile48.852s、samples57.066s、samples/mobile7.497s、docs/tutorial66.185s、habit-mobile12.970s、gallery10.584s、gallery-mobile3.973s，其它包均ok）。

### 188.4 边界

- 本轮只补完成态显示时长与文案并让原生指示器延时收起；PullDown/PullRelease仍不生效（MyGo仅暴露on/off，没有pulling/canRelease阶段），上游pullingText/canReleaseText仍无对应选项（MyGo未暴露下拉/松手阶段）；后续 Round181 §189 已新增 `PullToRefreshRefreshingText` 与 `PullToRefreshCompleteText`，关闭“refreshingText/completeText自定义props未新增”的边界。上游基于Promise的onRefresh resolve/reject与completeDelay只对成功路径等待、异常reset的契约未移植（本地是同步回调+外部refreshing信号）；本库没有Promise约定，不声称错误流已对齐。
- 实证仅Light390×300默认字体通过直接驱动外部refreshing信号（与既有TestPullToRefresh一致），未用真实触摸下拉重测MyGo原生手势→回调→external true桥接（MyGo测试的overscroll设置非公开）；未测Dark/Compact/HighContrast/自定义主题/RTL/ReduceMotion/原生spinner在完成态是否仍旋转（MyGo原生指示器代码未改，只延后shown=false）、不同DPR/多行内容。旧backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体goal active。

## 189. Round 181：ant-mobile PullToRefresh 补齐 refreshingText / completeText 文本props（新 Option：默认回落 Locale；自定义加载中与刷新成功文案）（2026-12-27，goal round 181）

### 189.1 对照、真实发现

- antd-mobile 5.43.0 `pull-to-refresh.d.ts:5-8` 公开 `pullingText/canReleaseText/refreshingText/completeText`（ReactNode）；`pull-to-refresh.js:13-31` 合并 defaultProps/locale 与调用方props，`:145-153 renderStatusText` 按 status `pulling/canRelease/refreshing/complete` 返回对应文案（默认 `加载中...`/`刷新成功`）。上轮本地已补完成态与completeDelay并让默认加载/完成文案走 `Locale.PullLoading`/`PullDone`，但没有按组件覆盖 `refreshingText`/`completeText` 的入口——自定义同一界面的不同刷新任务文案只能改全局Locale，影响所有实例。这是可见文案/配置面差异。

### 189.2 实现

- `ant-mobile/swipe.go:480-481` `ptrConfig` 增 `refreshingText string`、`completeText string`；`:502 PullToRefreshRefreshingText(text string)`、`:508 PullToRefreshCompleteText(text string)` 两个新公开Option（antd refreshingText/completeText语义；空串回落Locale）。`:607-613` 覆盖层文案选择：刷新中 `cfg.refreshingText`，空则 `loc().PullLoading`；completed时 `cfg.completeText`，空则 `loc().PullDone`。沿用上轮 `shown/completed/completeDelay` 状态机、几何/位置/颜色/文字字号与原生手势；不改默认文案、完成态时长、API既有签名。静态字符串而非ReactNode；未新增renderText回调及pulling/canRelease text。
- 示例 [samples/mobile/demos_extra.go:1119-1120](<E:/Project2026/mygo-antdesign/samples/mobile/demos_extra.go#L1119-L1120>) 显式传 `PullToRefreshRefreshingText("加载中...")`、`PullToRefreshCompleteText("刷新成功")`（与默认Locale一致，基线/截图不变，供docs覆盖新导出）。

### 189.3 正式回归与验证

- 同 `ant-mobile/uiux_pull_refresh_complete_test.go:122 TestUIUXMobilePullToRefreshTextOptions`：外部refreshing true→显式「正在同步」，原默认「加载中...」与完成「同步完成」均不出现；false→显式「同步完成」，默认「刷新成功」与加载「正在同步」均不出现；`刷新内容`始终保留。既有 `TestUIUXMobilePullToRefreshCompleteDelay`（default500/custom1200+rerefresh取消timer/0立即）与 `TestPullToRefresh`/`TestPullToRefreshNilSignal`均PASS；`.audit/r191-pull-refresh-text-formal.log` 包1.299s。空字符串回落Locale由实现空判断保证，既有默认测试覆盖。
- 完整 `go test ./ant-mobile -count=1 -timeout 300s` PASS37.752s、`go test ./samples/mobile -count=1 -timeout 300s` PASS2.701s。gofmt clean、git diff --check、go vet、go run ./internal/check、golangci-lint 0 issues、ant-mobile apidiff0（本轮Compatible新增`PullToRefreshRefreshingText`/`PullToRefreshCompleteText`；日志另含更早累计added）、docsite覆盖PASS7.884s。未改静态截图，golden桌面1556/移动16不变；第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant28.082s、ant-mobile38.370s、samples48.208s、samples/mobile4.335s、docs/tutorial69.715s、habit-mobile11.966s、gallery11.026s、gallery-mobile5.070s，其它包均ok）；第二次最终全仓全绿（ant30.485s、ant-mobile50.738s、samples71.573s、samples/mobile8.407s、docs/tutorial91.568s、habit-mobile13.752s、gallery11.638s、gallery-mobile3.835s，其它包均ok）。

### 189.4 边界与上轮补充核实

- 本轮仅新增两处字符串文案覆盖；不实现上游 `pullingText`/`canReleaseText`（MyGo原生手势未暴露pulling/canRelease阶段，PullDown/PullRelease仍预留），不实现ReactNode任意元素/自定义 `renderText(status)` 渲染回调；不新增 `headHeight`/`threshold` 等上游几何props。完成态期间原生spinner：本轮r191探针结果——直接信号进入completed态，比较相隔100ms的像素 `diffPixels=0, anim=false, frameReq=false, timers=1`（`.audit/r191-pull-refresh-spinner-before.log`），但该路径没有触发MyGo真实overscroll绘制；尝试本地直接Finger下拉因Tester没有公开overscroll设置而 `fired=0`（`.audit/r191-pull-refresh-gesture-probe.log`），故真实手势+原生spinner在完成态是否仍转仍未验证，MyGo源码未改；r191临时探针已删。
- 本轮未重新测Dark/Compact/HighContrast/自定义主题/RTL/ReduceMotion/长文案换行或截断、空串/空白串区别（仅空串回落）、不同DPR。Promise resolve/reject错误流、completeText等ReactNode和pulling/canRelease文案、原生手势spinner视觉边界继续保留；旧backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体goal active。

## 190. Round 182：ant-mobile ResultPage 新增完整形态 ResultPageWith（状态图标/标题/描述/详情折叠/主次按钮；保留旧简版）（2026-12-27，goal round 182）

### 190.1 对照、真实发现

- antd-mobile 5.43.0 `components/result-page/result-page.js` 与 `result-page.css` 渲染的是完整整页结果：主色大圆背景、头部状态图标、标题、描述、最多3条默认可见的 `details`（更多可折叠）、白色内容区和底部主/次按钮；`result-page.d.ts:1-23` 提供 `status/title/description/icon/details/children/primaryButtonText/secondaryButtonText/onPrimaryButtonClick/onSecondaryButtonClick`，并有 `--background-color` 覆盖。
- 本地旧 [ant-mobile/result.go:297](<E:/Project2026/mygo-antdesign/ant-mobile/result.go#L297>) `ResultPage(content func())` 只是 SafeArea + 居中内容包装。示例只能手工用 `Result`/`Button` 仿造局部；没有状态图标、主色圆背景、描述/详情折叠与内置底部按钮区，也没有对应 API。这是肉眼可见的整页控制项缺项，而非再调一条文案或间距。

### 190.2 实现（兼容新增，不改旧入口）

- 新文件 `ant-mobile/resultpage.go` 保留旧 `ResultPage` 原样，新增 `ResultPageWith(content func(), opts ...ResultPageOption) ui.Element`（:100）。导出：`ResultPageDetail{Label,Value,Bold}`（:9）、`ResultPageOption`（:16）、`ResultPageStatus(ErrorBlockStatus)`（:33）、`ResultPageTitle`（:38）、`ResultPageDescription`（:43）、`ResultPageIcon`（:48）、`ResultPageDetails`（:51）、`ResultPagePrimaryButton(text string, onClick func())`（:57）、`ResultPageSecondaryButton`（:63）、`ResultPageBackgroundColor(s.Color)`（:69）。nil Option 跳过；全部颜色/字号/间距取 `MobileToken`/既有 `dip` 基准，按钮复用既有 `Button`，无新依赖、未改 MyGo。
- 状态图标默认 info；`ResultSuccess`/`ErrorBlockDefault`→CheckCircleFill，`ResultError`/`ErrorBlockDisconnected`→CloseCircleFill，`ResultWaiting`/`ErrorBlockBusy`→ClockCircleFill，`ErrorBlockStatus("warning")`→ExclamationCircleFill，其余→InformationCircleFill（`resultPageStatusIcon` :73-86）；`ResultPageIcon` 显式覆盖优先。
- 根 `Column` Stretch/Grow/Shrink、Relative/OverflowClip、灰底 `tok.Box`（:121-125）。`root.Draw` 读取 header 实测 bounds（:129-141）：以头部实宽 440vw 比例画同比例下弧（直径=4.4×头部宽，半径 `hb.W*2.2`），圆心水平偏移 `-dip20`，底边落在 header 底；默认 `tok.Primary`，可由 `ResultPageBackgroundColor` 覆盖。只露圆底弧、不是独立 DOM 层。
- Header `Padding(dip20)`/`PaddingBottom(dip100)`、居中（:145-148）；32px 白色状态图标（:150-156）；标题 `tok.FontSize10`/白/行高1.4/居中（:157-165）；描述 `tok.FontSize6`/白 `TextLightSolid.Alpha(0.6)`/行高1.4/上8下24（:166-175）；空 title/description 不渲染。正文 `Column` Stretch/Grow/Shrink Relative `MarginTop(-dip100)` `Padding(dip12)`（:221-229），`content` 非 nil 才调用，白色内容卡由调用方给出。
- details 行 `Row` `Width Fill`/`Justify SpaceBetween`/下间距5，Label/Value `tok.FontSize6` 白色，`Bold` 时整行 `FontWeight(600)`（:176-200）。超过3条用内部 `ui.NewSignal(false)` 的 `expanded`：初始只渲染前3条；折叠按钮为 `ButtonBase`（RoleButton、`Label(loc().CollapseExpand)`），下/上箭头由 `ui.Dynamic` 切换、60% 白（:201-215），点击在展开全部/折回前3条之间切换（:214）。该入口按详情行结构收 `[]ResultPageDetail`，不是任意节点。
- Footer 仅任一按钮文案非空才建（:231-255）：`Row` Stretch/AlignCenter/Gap12/Padding12/Bottom24；次按钮在前、主按钮在后，各外包 `Box` Grow1/Basis0，内部既有 `Button(..., ButtonFill(FillSolid), ButtonSize(SizeLarge), ButtonBlock(), ...)`；主按钮另带 `ButtonColor(ColorPrimary)`。回调闭包同步执行，文案空则对应按钮不建。
- `samples/mobile/demos_extra.go` 的 `ResultPageDemo`（不在16张移动golden内）从280px旧 `Result` 仿造升级为620px 完整 `ResultPageWith`：等待支付（4条详情、强调色圆背景、`ResultPageIcon`）、模拟支付成功（成功状态、3条详情），底部次/主按钮更新信号文案；两态涵盖所有新导出、详情展开和按钮切换。末尾保留一个200px旧 `antmobile.ResultPage(` 简化示例并说明仅兼容，满足 inventory 对旧导出的直接调用且不丢失旧版回归展示。

### 190.3 正式回归、目检与验证

- 新 `ant-mobile/uiux_result_page_test.go:9 TestUIUXMobileResultPageFull`：Light390×620，`ResultWaiting`、标题、描述、4条 details（含 `Bold`）、正文 `ui.Text` 与两按钮；断言头部/详情/正文/按钮文案存在，超过3条时的第4条初始不出现；顶部像素 `B` 明显高于 `R/G`（默认主题蓝圆背景）；点 `loc().CollapseExpand` 展开第4条再点折回；点「稍后查看」「完成」后 secondary/primary 各1。`:71 TestUIUXMobileResultPageStatusIcon` 表测 5 种状态→图标。最后lint去Morgan修复后重跑两测 PASS `.audit/r192-resultpage-formal.log`（包0.597s）；此前既有 `TestResult`/`TestResultPage`/`TestResultStatusSemanticsAndDocs` 同轮 PASS（0.424s）。
- 离屏临时探针渲染 Light390×620 PNG（`.audit/r192-resultpage-light.png`，gitignored、探针已删）：目检主色圆顶弧、白图标/标题/60%白描述、前3条详情与折叠箭头、白色 Card 内容上移覆盖弧底、底部次/主按钮与灰底均可见；随后删 `r192_resultpage_probe_test.go`，`ant-mobile` 无 r192 文件。未纳入 screenshot baseline，不替换 golden。
- 完整 `go test ./ant-mobile -count=1 -timeout 300s` PASS27.233s、`go test ./samples/mobile -count=1 -timeout 300s` PASS3.013s（后者先因旧 ResultPage 导出无直接调用失败，补旧版小示例后通过）；`go test ./tools/docsite -run '^TestSamplesCoverExportedAPI$' -count=1` PASS6.250s。`gofmt` clean、`git diff --check`、`go vet ./...`、`go run ./internal/check` 通过；golangci-lint 首次报测试条件 QF1001（De Morgan），改成等价条件后复跑 0 issues；`api/ant-mobile.txt` apidiff 仅列 11 个 Compatible added（ResultPageWith、ResultPageOption/Detail、9 个 Option/类型），无 Incompatible。golden 桌面1556/移动16不变。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant30.812s、ant-mobile52.659s、samples75.036s、samples/mobile8.561s、docs/tutorial106.009s、habit-mobile36.474s、gallery12.214s、gallery-mobile6.687s、tools/docsite29.046s，其它包均ok）；第二次最终全仓全绿（ant33.474s、ant-mobile56.628s、samples79.186s、samples/mobile5.353s、docs/tutorial103.336s、habit-mobile22.901s、gallery10.574s、gallery-mobile5.287s、tools/docsite40.850s，其它包均ok）。

### 190.4 边界

- 本轮只新增 `ResultPageWith` 完整形态，不改旧 `ResultPage(content)` 的签名/样式/居中行为；旧调用不会自动变成新布局，调用方需迁移到 With。没有强制校验 title，只按空字符串省略标题/描述/按钮；未加默认按钮或默认正文卡片，正文仍由调用方传入。
- 只收字符串（title/description/details Label/Value/按钮文案）与同步 `func()` 回调；不收 ReactNode/自定义元素进入 details/标题、不接受 Promise/异步错误流或事件对象、不实现 `renderText` 等额外扩展。`--background-color` 在本实现为 `s.Color`，不支持图片等其他 CSS background；大圆底弧是按头部实宽与上游440vw比例近似并用 `Painter.Fill` 绘制，不是上游 CSS/DOM 原生层，极端宽度/缩放/折行未验证。
- 仅回归/目检 Light390×620 默认字体（以及既有全包移动测试的 Light+Dark 16 golden，未动相关控件），未逐一看 Dark/Compact/HighContrast/自定义主色/`ResultPageBackgroundColor` 自定义图、RTL/ReduceMotion/长文案换行/截断/不同 DPR/窄屏；未验证滚动或键盘焦点顺序、动效/过渡（上游结果页本身以静态布局为主）。未新增独立 golden。旧backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体goal active。

## 191. Round 183：ant-mobile Selector 补齐 showCheckMark（新 Option 控制选中项右下角勾选三角；默认true；false仅隐藏勾仍保留选中态/点击）（2026-12-27，goal round 183）

### 191.1 对照、真实发现

- antd-mobile 5.43.0 `components/selector/selector.js:12-16` defaultProps 含 `showCheckMark: true`；`:63-65` 仅在 `active && props.showCheckMark` 时创建 `.adm-selector-check-mark-wrapper`（右下角20×16主色三角与白色小勾，`selector.css:50-67`）；未选中项从不显示。因此这是选中项可见的勾选标记配置，不只是装饰常量。
- 本地 [ant-mobile/selector.go:341-359](<E:/Project2026/mygo-antdesign/ant-mobile/selector.go#L341-L359>) 的 `item.Draw` 只要 `isActive(idx)` 就无条件画主色右下三角+白勾，没有 `showCheckMark` 入口；调用方想隐藏勾选标记但保留 Wathet 底/主色字的选中反馈时只能放弃控件或自行改样式。这是配置面与视觉状态缺项，范围独立。

### 191.2 实现

- `ant-mobile/selector.go:188-194` `selectorConfig` 增 `showCheckMark bool`；`:248` `selectorOf` 默认初始化为 `true`（Selector、SelectorMulti 及其单选/多选路径共用）；新公开 Option `SelectorShowCheckMark(b bool)`（:218，antd showCheckMark，默认true；false关闭）。nil Option 仍跳过；无新依赖、未改 MyGo。
- `:351` `item.Draw` 条件改为 `if !isActive(idx) || !cfg.showCheckMark { return }`：false 只跳过右下20×16三角和白色对勾，选中项 `Background(tok.Wathet)`、主色字、`AccessSelected`/RoleListItem、禁用40%、`OnClick`/键盘 Enter/Space、单选取消/多选切换与 `SelectorOnChange` 全部保留。SelectorShowCheckMark(true) 与不传 Option 逐像素相同。SelectorColumns 网格与流式换行均走同一 makeItem，两形态都生效。
- 示例 [samples/mobile/demos_official.go:470-471](<E:/Project2026/mygo-antdesign/samples/mobile/demos_official.go#L470-L471>) 给既有三列单选 Selector 显式追加 `SelectorShowCheckMark(true)`（与默认一致，静态/截图不变，供 docs 导出覆盖）。

### 191.3 正式回归与验证

- 新 `ant-mobile/uiux_selector_check_mark_test.go:10 TestUIUXMobileSelectorShowCheckMark`：Light300×120；同时建默认（不传）、`SelectorShowCheckMark(true)`、`SelectorShowCheckMark(false)` 三个 tester，初始均选中第一项；默认与显式 true 的整张 `Image().Pix` 用 `bytes.Equal` 逐字节一致；按 AccessByRole(RoleListItem,"选项甲") 的 `Bounds` 在右下最后15×16像素区精确统计 `tok.Primary`：默认/true各≥20个，false为0；三者选中项左上内部采样仍为 `tok.Wathet`；false 的甲仍 `Selected` 且 `Focusable`，两项文案仍在；`Click("选项乙")` 后信号变1、甲 Selected false/乙 true、乙右下主色像素也为0（排除只是状态未迁移的假绿）。既有 `TestSelectorSelect`/`TestSelectorNilSignal`/`TestSelectorDeselect`/`TestSelectorMultiGrid`/`TestSelectorMultiDefaultsMultiple`/`TestSelectorMultiSingleCancelReportsMinusOne`/`TestA11ySelectorSelectedState` PASS；目标回归包1.205s `.audit/r193-selector-checkmark-formal.log`。
- 完整 `go test ./ant-mobile -count=1 -timeout 300s` PASS35.044s、`go test ./samples/mobile -count=1 -timeout 300s` PASS2.108s；`go test ./tools/docsite -run '^TestSamplesCoverExportedAPI$' -count=1` PASS5.868s。gofmt clean、`git diff --check`、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues 全过；`ant-mobile` apidiff 0 仅列兼容新增 `SelectorShowCheckMark: added`、无 Incompatible；桌面1556/移动16 golden不变、无 r193 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant33.878s、ant-mobile54.516s、samples92.078s、samples/mobile5.368s、docs/tutorial101.416s、habit-mobile15.727s、gallery9.644s、gallery-mobile3.772s、tools/docsite20.820s，其它包均ok）；第二次最终全仓全绿（ant39.025s、ant-mobile51.110s、samples62.738s、samples/mobile10.447s、docs/tutorial73.037s、habit-mobile18.364s、gallery12.904s、gallery-mobile8.334s、tools/docsite22.819s，其它包均ok）。

### 191.4 边界

- 本轮只补 `showCheckMark` 布尔开关；不改 Selector/SelectorMulti 的既有签名、默认 true、37px 几何/底色/文字色/禁用、点击与取消/多选逻辑、可访问语义、网格/换行布局。仅隐藏右下角图形，不新增动画（上游该项为条件渲染，无 CSS transition）；选项名按上游 camelCase 转 Go 导出，无 `With`/Opt 后缀。
- 仍不收上游 ReactNode label/description（Round186 §194 后续已支持字符串副文案 `SelectorDescriptions([]string)`，仍非任意节点）、`fieldNames` 自定义、任意 V 泛型值或自定义 CheckMark 图形/`icon` 渲染回调；仅支持本地既有 []string 字符串项。无独立 golden/截图；像素实证仅 Light300×120 默认字体单选（多选同一 makeItem 代码路径仅由既有功能测试覆盖，未另测像素）；未测 Dark/Compact/HighContrast/自定义主题或 Wathet/主色、RTL、ReduceMotion、禁用选中+隐藏组合、长文案换行/窄屏、不同 DPR 或 hover/focus 与隐藏的组合。
- 旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 192. Round 184：ant-mobile Tabs 补齐 activeLineMode 墨条宽度模式（TabsActiveLineMode / Kind / Auto·Full·Fixed；默认auto不变；fixed固定30px居中）（2026-12-27，goal round 184）

### 192.1 对照、真实发现

- antd-mobile 5.43.0 `components/tabs/tabs.js:19` defaultProps `activeLineMode:'auto'`（同处 `stretch:true` / `direction:'ltr'`）；`:107-118` 按模式算墨条：`auto` 用当前内部 tab 的 `offsetLeft/offsetWidth`（宽度只含文字），`full` 用外层 wrapper 的 `offsetLeft/offsetWidth`（含左右12px），`fixed` 以 tab 中心对齐固定宽30px（`:261` `var(--fixed-active-line-width, 30px)`），再沿 `inkApi` 动画。`tabs.css:27-39,50-55` wrapper左右各12px、内部tab水平padding为0，故 local 的“整页签宽”就是文字宽+24。
- 本地旧 `tabs.go` 始终按 `start=前项总宽`，`tx=start+12`, `tw=选中项宽-24` 算墨条——等于上游默认 `auto`（文字宽），但没有 `activeLineMode` 入口，无法让墨条铺满整页签或用固定30px短横；这是底部指示器的可见几何配置差。`stretch/direction/autoScroll` 也仍无对应本地 Option，本轮只补 activeLineMode。

### 192.2 实现

- `ant-mobile/tabs.go:20` 新公开类型 `TabsActiveLineModeKind`（对齐 activeLineMode）；`:23-25` 常量 `TabsActiveLineAuto="auto"`、`TabsActiveLineFull="full"`、`TabsActiveLineFixed="fixed"`（零值即 auto）；`:36` `tabsConfig` 增 `activeLineMode`；`:59 TabsActiveLineMode(mode TabsActiveLineModeKind) TabsOption`（nil Option 仍跳过）。命名按既有 `FillKind`/`SizeKind` 的 Kind 约定，不引入 `With*`/Opt。
- `tabs.go:282-286` 原墨条 Effect 的测量改为：auto 保持 `tx=start+12`, `tw=width-24`；Full 用 `tx=start`, `tw=选中页签整宽`；Fixed 用 `tw=dip30`, `tx=start+(整宽-30)/2` 居中；未知 Kind 走默认 auto。宽度小于0仍夹0，初帧 Jump/后续 Set 仍复用既有 clamped inkSpring（clampedSpringAnimation）与滚动居中；页签文字/颜色/布局/基线/点击/键盘/禁用/内容面板/滚动均未变，默认不传 Option 与显式 Auto 逐像素相同。
- 示例 `samples/mobile/demos_extra.go:567` `TabsDemo` 保留原内容面板/禁用示例，外层改为 Column 并追加“底部墨条模式”三页签选择器（auto/full/fixed），下方 `ui.Dynamic` 按索引以 `TabsActiveLineModeKind` 常量数组重建第二个 Tabs 演示墨条；实际覆盖类型、三常量与 Option（非新注册示例，不改变示例总数；不影响 golden）。

### 192.3 正式回归与验证

- 新 `ant-mobile/uiux_tabs_active_line_mode_test.go:15 TestUIUXMobileTabsActiveLineModes`：Light390×140，默认字体，标签 `["首页","订单详情","我的"]`（2/4/2字）。不传 Option 与显式 `TabsActiveLineAuto` 整张 `Image().Pix` 逐字节相同；四个子测 auto/full/fixed/`TabsActiveLineModeKind("unknown")`（回落 auto）。按 AccessByRole(RoleTab) 的 `Bounds` 计算：auto 几何=x+12/宽=W−24；full=x/宽=W；fixed 宽30/x+(W−30)/2；量 `uiuxMobileTabsInk` 纯主色扫描头底：2px高墨条的圆角/抗锯齿边不入阈值，故实心宽=几何宽−2px、左缘约内收1px，用±1px容差。首页初始实心宽 auto32/full56/fixed28（bounds宽58）；点「订单详情」并等 clamped ink 动效停稳后，auto/full 随更长标题变宽（66/90），fixed 保持28且位置移到新页签中心；同时断言 `selected==1`。既有 `TestUIUXMobileTabsInkClamped`、`TestUIUXMobileTabScrollClamped`（Tabs/Capsule/Jumbo 3子测）、`TestTabsSelect/NilSignal/ContentPanels/Keyboard` 与 Jumbo/Capsule、焦点起点测试均 PASS；最终目标包1.119s `.audit/r194-tabs-line-mode-formal.log`。
- 首次测试跑出的差全部是上述测量口径（实宽比几何宽小2），改为纯色内芯口径后复跑全PASS；无生产行为改动以迁就测试。完整 `go test ./ant-mobile -count=1 -timeout 300s` PASS44.816s、`go test ./samples/mobile -count=1 -timeout 300s` PASS3.295s。gofmt clean、`git diff --check`、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues 全过；`ant-mobile` apidiff 0 仅列兼容新增 `TabsActiveLineAuto`/`TabsActiveLineFixed`/`TabsActiveLineFull`/`TabsActiveLineMode`/`TabsActiveLineModeKind`（全 added）、无 Incompatible；`TestSamplesCoverExportedAPI` 更新示例后 PASS7.314s、加 unknown 子测后的最终复跑 PASS5.481s；golden 桌面1556/移动16不变、无 r194 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant35.254s、ant-mobile52.868s、samples78.121s、samples/mobile6.870s、docs/tutorial109.151s、habit-mobile24.803s、gallery13.011s、gallery-mobile6.599s、tools/docsite26.176s，其它包均ok）；第二次最终全仓全绿（ant33.708s、ant-mobile49.649s、samples56.012s、samples/mobile5.984s、docs/tutorial79.977s、habit-mobile23.468s、gallery8.992s、gallery-mobile4.069s、tools/docsite23.152s，其它包均ok）。

### 192.4 边界

- 本轮只补 Tabs 的 activeLineMode（默认 auto）；不改默认值/既有 API 签名/页签尺寸与 padding/文字颜色/点击回传/禁用透明/方向键/内容面板/滚动渐隐/自动滚动算法，不把配置做成运行中可变信号（构建期 Option）。Tabs 的 `direction`/RTL、`autoScroll` 和 antd 的 `--fixed-active-line-width`/其它 CSS 变量仍未移植（`stretch` 已由 Round185 §193 补齐并默认 true，新增 `TabsStretch(false)` 可还原本轮紧凑布局），capsule/jumbo/ant.Tabs 不在本轮范围；未知 Kind 本地回落 auto 属于容错，不声称上游支持非法值。
- 无新截图/golden；像素与动画终态实证仅 Light390×140 默认字体的中文2/4字标签与 auto/full/fixed/unknown 四路径，不含 Dark/Compact/HighContrast/自定义主题/主色/RTL/ReduceMotion/不同 DPR/极窄或溢出滚动场景、更短/英文/单字标签、禁用选中、连续快速切换时的亚帧轨迹（沿用既有 clamped 动效测试）；也不验证 fixed 自定义宽度。
- 旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 193. Round 185：ant-mobile Tabs 补齐 stretch（上游默认true；页签按文字基数等分剩余宽度，TabsStretch(false)还原紧凑；墨条随拉伸居中/铺满；Resize重算）（2026-12-27，goal round 185）

### 193.1 对照、真实发现

- antd-mobile 5.43.0 `components/tabs/tabs.js:20` defaultProps `stretch:true`；`:267` 给每个 tab-wrapper 加 `.adm-tabs-tab-wrapper-stretch`，`tabs.css:27-32` `flex:auto`（grow1/shrink1/basis auto，基础宽为文字+左右各12px）。因此默认在容器有剩余宽度时各 wrapper 等分剩余空间：字多者基础更宽、但增量相同；溢出时无自由空间、保持内容宽可横滑。本地旧 Tabs 页签是 `Shrink(0)` 的内容宽（58/92/58总208@390），从不撑满，默认布局与上游不一致。
- 实现勘察发现 MyGo `ScrollView` 的横向内容主轴无界（`layout_fast.go:684` 对无界 Column 不 grow/shrink），`Grow(1)` 直接放 ButtonBase、改 `ui.Row()+Overflow(ScrollX)` 或嵌套 ScrollView+Width Fill Row 都不能得到390分配（临时 r195 探针实测仍58/92/58或13×3）；最终保留原 `ui.ScrollView()+Overflow(ScrollX)+TrackScroll`，在布局用 Size/Bounds 测得容器宽之后按上游 `flex:auto` 结果显式设宽。已删全部 r195 探针。

### 193.2 实现

- `ant-mobile/tabs.go:58 TabsStretch(b bool) TabsOption`（antd stretch；默认true；false保留旧紧凑宽并可横滑）；`tabsConfig` 增 `stretch bool`，`:79` 默认 `tabsConfig{contentPadding:true, stretch:true}`。这是有意校正默认视觉，所有既有 `Tabs` 调用方无 Option 时现在默认等分撑满容器；需要原紧凑外观可显式 `TabsStretch(false)`。其它 API 签名不变。
- 手动等分：`:109` `stretchExtra := ui.NewSignal[float32](0)`；构建页签时保留每项 `labels`/`labelWidths`（:140等）；`:153-163` 仅 stretch=true 给 tab 挂 `s.Dynamic` 宽度，extra>0 时 `Width(labelWidths[idx]+2*padX+extra)`，extra<=0 返回空 Attr（沿用原内容宽）。`:298-309` 在既有 ui.Effect 中取得容器宽：读 `win := c.Size()`（builder 顶部）、`row.Size().Get().Width` 订阅重算，Size<=0 时用 `row.Bounds().W`；再以窗口内容宽夹取（`windowWidth>0 && viewW>windowWidth`），首帧 Size=0/Bounds=390 时也可初始化。`:310-325` `baseTotal=Σ(labelWidths+24)`；`extra=max(0,(viewW-baseTotal)/len(items))`；extra 与 `stretchExtra.Peek()` 不同就 Set 并 return 等下一轮重新布局后再初始化/动画墨条。溢出（extra0）不覆盖宽度，原横滑与clamped滚动保持。
- auto 墨条同步适配拉伸：`:334-339` `textW=labelWidths[idx]`（≤0时回退widths−24），`tx=start+(widths[idx]-textW)/2`, `tw=textW`；full用拉伸后的`widths[idx]`整宽，fixed固定30px按拉伸后页签居中。上一轮 `uiux_tabs_active_line_mode_test.go` 改为显式 `TabsStretch(false)` 隔离墨条模式几何（该文件注释同步说明）。
- 示例 `samples/mobile/demos_extra.go:574` 原内容Tabs显式 `TabsStretch(true)`；`:590` 文案说明下方为紧凑示例；`:600` 动态墨条演示Tabs传 `TabsStretch(false)`，让auto/full/fixed在紧凑页签宽度上切换，同时上方默认拉伸与模式选择器可见；实际覆盖 Option 的true/false，未改示例注册数。

### 193.3 正式回归与验证

- 新 `ant-mobile/uiux_tabs_stretch_test.go:15 TestUIUXMobileTabsStretch`：Light390×140，标签 `["首页","订单详情","我的"]`（2/4/2字）。不传 Option 与显式 `TabsStretch(true)` 整张 Image.Pix 逐字节相同；`TabsStretch(false)` 图像不同且仍紧凑。RoleTab bounds实测：紧凑58/92/58合计208；默认拉伸118.667/152.667/118.667合计390，各页签总增量60.667（`(390−208)/3`）一致、首尾相接；误差阈值0.25px。拉伸后 auto 墨条纯主色内芯宽32（文字几何宽34，沿用抗锯齿−2口径）且中心与拉伸页签中心差≤2px；full 墨条铺满整页签（实心117px，起止距页签边≤2px）；fixed 固定实心28px并在拉伸页签中居中。`Resize(200,140)` 等待重算后第1页签宽回到紧凑58，`Resize(390,140)` 后恢复118.667。测试 build 用6帧让 Size 信号传播；首帧 Size为0时以 Bounds 初始化，后续 Size/窗口信号更新会重算。
- 新测试 PASS0.05s `.audit/r195-tabs-stretch-test.log`；Tabs 相关既有/上轮回归（ActiveLineModes四子测、InkClamped、ScrollClamped三形态、TabsSelect/NilSignal/ContentPanels/Keyboard、Jumbo/Capsule/焦点起点）PASS0.448s `.audit/r195-tabs-stretch-formal.log`。完整 `go test ./ant-mobile -count=1 -timeout 300s` PASS20.989s、`go test ./samples/mobile -count=1 -timeout 300s` PASS2.063s；gofmt clean、`git diff --check`、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues 全过；`ant-mobile` apidiff 0 本轮新增仅 `TabsStretch: added`（Compatible；日志另含前轮未入基线项）、无 Incompatible；`TestSamplesCoverExportedAPI` PASS5.416s；golden 桌面1556/移动16不变、无 r195 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant24.115s、ant-mobile38.415s、samples50.337s、samples/mobile4.212s、docs/tutorial59.041s、habit-mobile12.930s、gallery9.359s、gallery-mobile8.419s、tools/docsite16.976s，其它包均ok）；第二次最终全仓全绿（ant22.949s、ant-mobile39.882s、samples45.672s、samples/mobile4.394s、docs/tutorial56.837s、habit-mobile13.848s、gallery9.581s、gallery-mobile3.793s、tools/docsite18.334s，其它包均ok）。

### 193.4 边界

- 本轮只处理 Tabs 的 stretch；因为上游默认true，本地默认从紧凑变为等分撑满，属于有意的默认外观变更，`TabsStretch(false)` 提供兼容退路。未做 `direction`/RTL、`autoScroll`、CSS 变量/custom `--fixed-active-line-width`，也不改 CapsuleTabs/JumboTabs/ant.Tabs。未改页签颜色/字号/padding/点击/禁用/键盘/内容面板/滚动算法。手动等分以文字测量+24为基准并四舍五入由 MyGo 布局决定，不声称逐像素等同浏览器 flex 子像素；Size/Bounds 与窗口宽夹取的 Resize 逻辑在初次布局及 Tester.Resize 下验证，未覆盖嵌套父容器动态变宽等所有重排路径。
- 无新截图/golden；实测仅 Light390×140 默认字体、2/4/2字中文标签、auto/full/fixed、紧凑/默认/显式true及 390→200→390 Resize。未测 Dark/Compact/HighContrast/自定义主题/RTL/ReduceMotion/DPR、窄屏溢出点击横滑像素、英文/超长/单字/禁用选中/动态 items 数量、多级嵌套容器、连续快速Resize亚帧、`TabsStretch(false)` 下 full/fixed其它组合（旧模式回归已覆盖false四模式）。
- 旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 194. Round 186：ant-mobile Selector 补齐 description 副文案（新 Option SelectorDescriptions([]string)；空/越界不显示；有描述卡片37→55.2px；FontSizeMain/Weak 居中第二行）（2026-12-27，goal round 186）

### 194.1 对照、真实发现

- antd-mobile 5.43.0 `components/selector/selector.js:61-63`：每个 `options` 项除 label 外可在选中/未选中时都渲染 `<div class="adm-selector-item-description">{option.description}</div>`；`selector.css:40-43` 指定 `font-size: var(--adm-font-size-main)`、`color: var(--adm-color-weak)`，位于标签下。`.adm-selector-item` padding 8px 16px/line-height1.4，单标签15px自然37px高；加主字号13px描述后为两行自然高55.2px。它是普通选择卡片的可见副说明，不是选中项独有提示。
- 本地 Round183 只补了 showCheckMark；`Selector`/`SelectorMulti` 的 items 只有 []string 标签，卡片固定 `Height(dip37)` 且只渲染一个 ui.Text，没有副文案入口；调用方无法在选项中同时展示“小杯/容量”等主副两层信息。属于可见信息层级/配置面缺项。

### 194.2 实现

- `ant-mobile/selector.go:194` `selectorConfig` 增 `descriptions []string`；`:226` 新公开 Option `SelectorDescriptions(descriptions []string)`（对应上游 per-option `description`；按 items 索引对齐，nil Option 仍跳过）。单/多选共用 selectorOf/makeItem，因此 Selector 与 SelectorMulti 都生效。
- `:320-337` makeItem 按索引取 description：`idx >= len` 或空串→不渲染副文案，沿用原 `Height(dip37), Padding(0,dip16)`，默认外观逐像素不变；非空→`Padding(dip8,dip16)`、不设固定高度，由两行内容自然撑高（上游 padding 8px 16px）。
- `:367-380` 无描述时仍只建原单 `ui.Text(label)`；有描述时用 `ui.Column` Align/Justify Center 依次 render label 与 description。标签保留 FontSize7/LineHeight1.4/选中 Primary 否则 Text/SingleLine；描述新增 `FontSize(tok.FontSizeMain)`、`LineHeight(1.4)`、`TextColor(tok.Weak)`、`SingleLine(true)`。选中时 Wathet 底、主色标签、右下20×16勾选三角、禁用40%、点击/取消/多选、OnChange、RoleListItem/AccessSelected 全不变；描述在选中态仍保持弱色（上游 desc CSS 优先）。副文案进入控件可访问名称（实测 RoleListItem 名如「小杯 约 240ml」）。
- 示例 [samples/mobile/demos_official.go:472](<E:/Project2026/mygo-antdesign/samples/mobile/demos_official.go#L472>) 给原有三列杯型 Selector 加 `SelectorDescriptions([]string{"约 240ml","约 360ml","约 480ml"})`：副文案真实可见并供 docs 覆盖，不改变示例注册数。

### 194.3 正式回归、目检与验证

- 新 `ant-mobile/uiux_selector_descriptions_test.go:13 TestUIUXMobileSelectorDescriptions`（Light390×120）。无描述对照：RoleListItem「小杯」Bounds.H=37（±0.05）；带三描述：可访问名「小杯 约 240ml」「中杯 约 360ml」「大杯 约 480ml」均为 RoleListItem、高55.2px（±0.15）、三列等宽124.667px并向右排列，仅首项Selected，三项标签/副文案存在。`Find` 位置：标签 y8/h21、描述 y29/h18.2，描述紧接标签底边（±0.1px），标签/描述中心与首项中心差≤0.1px；点击「中杯」后 signal=1、中杯项Selected=true、小杯项Selected=false。
- 空/越界：`SelectorDescriptions([]string{"", "仅中杯有说明", "", "越界副文案"})` 三列时越界文本不出现、只有中杯显示描述且高55.2，小杯/大杯均保持37（±0.15）。SelectorMulti（SelectorColumns(2)）带全部描述时副文案显示、带描述项高≥55、点击中杯后 set.Has(1) 且 RoleListItem.Selected=true。既有 Selector/showCheckMark/a11y 8测＋新测共9测PASS，包1.216s `.audit/r196-selector-desc-formal.log`。
- 临时 r196 探针保存 Light390×140 图 `.audit/r196-selector-descriptions.png`（gitignored）并目检：三列等宽，首项 Wathet 蓝底+主色标签、右下三角白勾，三项副文案为弱色第二行且水平居中；无文字重叠/裁切，探针已删、无r196文件。`.audit/r196-selector-desc-probe.log`记录 plain37/desc55.2/mixed37-55.2及文字 Rect。
- 完整 `go test ./ant-mobile -count=1 -timeout 300s` PASS21.956s、`go test ./samples/mobile -count=1 -timeout 300s` PASS1.604s；gofmt clean、`git diff --check`、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues 全过；ant-mobile apidiff 本轮新增仅兼容 `SelectorDescriptions: added`、无 Incompatible；`TestSamplesCoverExportedAPI` PASS5.566s；golden 桌面1556/移动16不变。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant36.484s、ant-mobile43.507s、samples53.671s、samples/mobile4.365s、docs/tutorial67.727s、habit-mobile18.252s、gallery8.403s、gallery-mobile3.525s、tools/docsite23.270s，其它包均ok）；第二次最终全仓全绿（ant30.588s、ant-mobile49.443s、samples62.328s、samples/mobile6.481s、docs/tutorial80.577s、habit-mobile17.926s、gallery8.070s、gallery-mobile3.447s、tools/docsite22.802s，其它包均ok）。

### 194.4 边界

- 本轮只新增按索引的字符串副文案；仍兼容原 Selector/SelectorMulti 构造签名和默认外观（无描述一律37px）。仅支持 string，不收上游 ReactNode label/description、任意元素/富文本、`fieldNames`、泛型值、自定义 CheckMark/icon 渲染；空串无法保留空占位行，越界不显示。描述 `SingleLine(true)`，超长内容的截断/换行表现未单独验证，也不支持多行描述；不是独立可选 option item 结构体 API。未新增动画/交互，上游该项也是条件渲染静态文本。
- 无新截图/golden/基线图；像素与Rect实证仅 Light390×120 默认字体中文标签/三列网格/同一至三字描述、空串/越界与带描述单选点击，另有多选带描述的基本功能/高度/点击（未逐值测量其颜色/中心）。未测 Dark/Compact/HighContrast/自定义主题/RTL/ReduceMotion/DPR、窄屏/多行/极长中英文副文案、无列数流式换行的长短混排、禁用选中+描述、动态更新 descriptions/items、全部取消等组合；颜色由 tok.Weak/FontSizeMain 路径保证但未逐主题像素断言。
- 旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 195. Round 187：ant-mobile Input 补齐 onlyShowClearWhenFocus 与 onClear（默认true不变；false未聚焦也显示清除且不抢焦点；新 InputOnClear 在清空/onChange后触发）（2026-12-27，goal round 187）

### 195.1 对照、真实发现

- antd-mobile 5.43.0 `components/input/input.js:12-16` defaultProps `onlyShowClearWhenFocus:true`（`clearIcon` 默认 CloseCircleFill）；`:60-67 shouldShowClear`：`clearable && value非空 && !readOnly`，若 onlyShowClearWhenFocus 为 true 再要求 `hasFocus`，false 则有值即显示。清除按钮 `:127-143`：mousedown preventDefault、click 后 `setValue('')`→`onClear`；未给未聚焦输入框额外补 focus。`textarea.d.ts` 只有 onEnterPress，没有同族 clear props，故只涉及 Input。
- 本地 `InputAllowClear(true)` 的 Dynamic 一直写死 `value=="" || !focus || readonly`，即等价于 onlyShowClearWhenFocus=true，但没有 false 入口；点击清除只触发现有 onChange，没有独立 onClear 回调；且无条件 `field.Focus()`，若未来允许未聚焦显示会抢焦点。SearchBar 在本轮之前已有 `SearchBarOnlyShowClearWhenFocus` 与上下文焦点，而 Input 缺失，形成同组件族内的不一致。

### 195.2 实现

- `ant-mobile/input.go:27-28` inputConfig 增 `onlyShowClearWhenFocus bool`、`onClear func()`；`:84` 默认 `inputConfig{onlyShowClearWhenFocus:true}`，所以不传 Option 的旧外观/行为不变。`:54 InputOnlyShowClearWhenFocus(b bool)`（对应 antd onlyShowClearWhenFocus：默认仅在聚焦时显示；false 时有值且非只读就显示）；`:60 InputOnClear(fn func())`（对应 antd onClear；nil 跳过）。仍然需 `InputAllowClear(true)` 才建清除按钮；Input 默认关闭 clearable 不变。
- `:163` 清除显示条件改为 `value=="" || cfg.readonly || (cfg.onlyShowClearWhenFocus && !focus.Get())`，与上游 shouldShowClear 等价。`:181-190` 点击清除记录 `wasFocused := focus.Peek()`；先 `value.Set("")`，再既有 `cfg.onChange()`（若设），再新 `cfg.onClear()`（若设），最后仅在 wasFocused 时 `field.Focus()`。已聚焦仍通过既有 KeepFocus 保持焦点并继续输入；`onlyShowClearWhenFocus=false` 下未聚焦点击清除不会把焦点抢回输入框。程序 `value.Set("")` 不触发 onClear；图标/颜色/按压/只读/OnChange 语义/文本输入和解码均未改。
- 示例 [samples/mobile/demos_more.go:78-83](<E:/Project2026/mygo-antdesign/samples/mobile/demos_more.go#L78-L83>) `InputBasicDemo` 显式传 `InputOnlyShowClearWhenFocus(true)` 与 `InputOnClear(func(){ cleared.Set(true) })`，下方文案由“聚焦输入框后点击清除按钮”切换为“已清除（InputOnClear 已触发）”；可见展示新回调，实际覆盖两导出，未改示例注册数。

### 195.3 正式回归与验证

- 新 `ant-mobile/uiux_input_clear_options_test.go:9 TestUIUXMobileInputOnlyShowClearWhenFocus`（Light300×100）：默认与显式 true 两子测都验有值 abc 未聚焦时 `Find(loc().Clear)` 不可见、Focus「输入」后可见。false 子路径：初始未聚焦仍可见清除、`Focused("输入")==false`；`holdClick(loc().Clear)` 后 value=""、按钮消失、Focused 仍 false；`value.Set("xy")` 无需聚焦按钮再次可见；Focus 后 holdClick 清空，Focused 仍 true 并 Type("ok") 得 "ok"；只读 abc + AllowClear + onlyShowClearWhenFocus(false) 仍无清除按钮。
- `uiux_input_clear_options_test.go:105 TestUIUXMobileInputOnClear`：初始 changes=0/clears=0；未聚焦点击清除后 value=""、changes=1、clears=1、onClear 内读 value.Peek() 已为 ""；程序 Set("xyz")→Set("") 后 clears 仍1；重新 Focus/Type("d") 后 value="d"、changes=2、clears=1；再次聚焦点击清除后 value=""、changes=3、clears=2（既有 onChange 与新 onClear 均只按点击触发）。新旧 Input/SearchBar/TextArea/A11y 共12测（含新2测）PASS，最终目标包1.005s `.audit/r197-input-clear-formal.log`。
- 完整 `go test ./ant-mobile -count=1 -timeout 300s` PASS31.744s、`go test ./samples/mobile -count=1 -timeout 300s` PASS3.379s；gofmt clean、`git diff --check`、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues 全过；ant-mobile apidiff 0 本轮新增 `InputOnClear: added`、`InputOnlyShowClearWhenFocus: added`（Compatible，日志另含前轮未入基线项）、无 Incompatible；`TestSamplesCoverExportedAPI` PASS8.116s；golden 桌面1556/移动16不变、无 r197 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant23.428s、ant-mobile37.481s、samples45.997s、samples/mobile5.109s、docs/tutorial61.860s、habit-mobile14.552s、gallery8.376s、gallery-mobile6.915s、tools/docsite18.822s，其它包均ok）；第二次最终全仓全绿（ant25.532s、ant-mobile38.578s、samples44.255s、samples/mobile4.904s、docs/tutorial56.180s、habit-mobile10.765s、gallery7.325s、gallery-mobile2.371s、tools/docsite22.709s，其它包均ok）。

### 195.4 边界

- 本轮只新增 Input 的 onlyShowClearWhenFocus/onClear 两 Option；`clearIcon` 自定义图标已由 Round188 §196 补为 `InputClearIcon(SVG字符串)`；仍未新增 `enterKeyHint`、`onEnterPress` 事件对象参数（Enter 核心回调已由既有 `InputOnSubmit` 覆盖 MyGo OnSubmit）、`min/max` 数字约束、`clearable` 新别名或 InputRef `clear/focus/blur` 命令式 API；`InputAllowClear`/`InputOnChange`/`InputOnSubmit` 既有名称与语义保留，TextArea/SearchBar 原有清除实现未改（注：Round221 §229 已新增 `SearchBarOnClear(func())`；SearchBar 原有清除实现未改仅指 Round187 当轮）。disabled 下清除按钮可见性/可点击性未单独核验；onlyShowClearWhenFocus=false 时点击清除保持/不抢焦点用 Tester 的 holdClick（按下50ms再释放）实证，不声称覆盖真实浏览器/移动端所有焦点路径。（注：Round231 §239 已新增 `InputAutoFocus(bool)`/`TextAreaAutoFocus(bool)`。）
- 无独立截图/golden；实证仅 Light300×100 默认字体的 UNICODE/中文占位「输入」，未测 Dark/Compact/HighContrast/自定义主题/RTL/ReduceMotion/DPR、密码/禁用/只读聚焦组合、长文本滚动、onClear 内修改 value/异常回调、onChange 与 onClear 同设时外部顺序再断言（只测计数与 onClear 值已空）、`InputOnlyShowClearWhenFocus(false)` 无 AllowClear 的显式组合；颜色/焦点环外观本项不改。
- 旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 196. Round 188：ant-mobile Input 补齐 clearIcon（新 Option InputClearIcon(svg string)；空串回落 CloseCircleFill；自定义 SVG 同 Token 颜色/尺寸；像素差异仅图标盒内）（2026-12-27，goal round 188）

### 196.1 对照、真实发现

- antd-mobile 5.43.0 `input.d.ts` 公开 `clearIcon?: ReactNode`；`input.js:14` defaultProps 默认 `clearIcon: CloseCircleFill`；`:127-143` 在清除按钮内渲染 `mergedProps.clearIcon`（aria-label locale.Input.clear）。即 clearIcon 是清除按钮的可见图形自定义项，不改清除行为。
- 本地上轮补了清除显示条件/onClear，但旧实现清除按钮内写死 `Icon(IconCloseCircleFill, IconSizeDIP(tok.FontSize(7)))`，没有传入自定义图形的入口；调用方无法换成 antd-mobile 生态常用的 Outline 或其他 SVG 图标。属于可见配置缺项。

### 196.2 实现

- `ant-mobile/input.go:29` inputConfig 增 `clearIcon string`；`:68 InputClearIcon(svg string) InputOption`（对应 antd clearIcon 概念；本地只收 SVG源码字符串）。`:186-190` 清除按钮内 `icon := cfg.clearIcon`，空串回落 `IconCloseCircleFill`，再以既有 `Icon(icon, IconSizeDIP(tok.FontSize(7)))` 绘制；不消费额外颜色/尺寸参数，沿用清除按钮盒本身的 `tok.Light`（Pressed→tok.Weak）、MarginStart8/Padding4、RoleButton/KeepFocus、定位与读出名 loc().Clear。
- 只替换图标，不改 `InputAllowClear`/`InputOnlyShowClearWhenFocus`/`InputOnClear` 条件或回调；默认不传与 `InputClearIcon("")` 逐像素相同。示例 [samples/mobile/demos_more.go:81](<E:/Project2026/mygo-antdesign/samples/mobile/demos_more.go#L81>) `InputBasicDemo` 显式传默认 `IconCloseCircleFill` 覆盖新导出，视觉不变。

### 196.3 正式回归与验证

- 新 `ant-mobile/uiux_input_clear_icon_test.go:11 TestUIUXMobileInputClearIcon`（Light300×100，value=abc、AllowClear、onlyShowClearWhenFocus=false）：plain 对照、`InputClearIcon("")` 与 `InputClearIcon(IconCheckOutline)`。plain 与空串整图 `bytes.Equal` 为真（回落默认）；plain 与自定义不等。两者 `Find(loc().Clear)` 的 X/Y/W/H 差≤0.05px，证明盒尺寸不变；遍历完整 300×100 像素，changed>0 且落在 clearRect floor/ceil 范围内的 outside=0（图标变化不引起文字/输入域位移）。自定义图标 `holdClick(loc().Clear)` 可按住触发，value 变空、清除按钮消失。与既有 Input 清除/输入测试合计7顶层测试 PASS，最终目标包0.930s `.audit/r198-input-clear-icon-formal.log`。
- 完整 `go test ./ant-mobile -count=1 -timeout 300s` PASS13.009s、`go test ./samples/mobile -count=1 -timeout 300s` PASS1.444s；gofmt clean、`git diff --check`、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues 全过；`ant-mobile` apidiff 0 本轮新增仅 `InputClearIcon: added`（Compatible，日志另含前轮未入基线项）、无 Incompatible；`TestSamplesCoverExportedAPI` PASS4.921s；golden 桌面1556/移动16不变、无 r198 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant20.468s、ant-mobile38.265s、samples45.498s、samples/mobile4.734s、docs/tutorial61.981s、habit-mobile18.761s、gallery6.914s、gallery-mobile3.092s、tools/docsite17.633s，其它包均ok）；第二次最终全仓全绿（ant24.883s、ant-mobile37.937s、samples45.762s、samples/mobile4.982s、docs/tutorial58.535s、habit-mobile12.304s、gallery8.640s、gallery-mobile2.591s、tools/docsite19.695s，其它包均ok）。

### 196.4 边界

- 只支持以 SVG源码字符串替换清除图形（constant 如 Icon 系列）；不接收任意 ReactNode、*ui.Bitmap、自定义颜色/尺寸或独立按压效果。SVG 需使用 currentColor 才能继承清除按钮 token 文字色；自带固定 fill 的 SVG 可能不随主题/按压态变化。空串/未传才回落默认；传入无效 SVG 的绘制结果未验证。无新 API 别名，`clearIcon` 在本地未暴露为 other控件共享 Option。
- 不改原有清除/焦点/onChange/onClear/清零；不新增截图或 golden。像素实证仅 Light300×100 默认字体、一个 outline/check 自定义 SVG 与默认 CloseCircleFill 的对比；未测 Dark/Compact/HighContrast/自定义主题/RTL/ReduceMotion/DPR、其他复杂/有色/带渐变/尺寸异常 SVG、密码/禁用/只读组合、长文本或窄屏、拖动/键盘/多点触控。目标包与全仓之外的旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 197. Round 189：ant-mobile CheckboxGroup 补齐 disabled 整组禁用（新 Option CheckboxGroupDisabledAll(bool)；默认 false；与逐项 []bool 取或；已选保留但点击不切换/不回调）（2026-12-27，goal round 189）

### 197.1 对照、真实发现

- antd-mobile 5.43.0 `checkbox/group.d.ts` `CheckboxGroupProps.disabled?: boolean`；`group.js:5-18` defaultProps `disabled:false` 并把 `props.disabled` 放入 GroupContext；`checkbox.js:25,48` 每个子项的有效 disabled = `props.disabled || groupContext.disabled`（另 `:76,83` 加禁用样式/原生 disabled）。即组的布尔开关统一禁用全部子项，且与单项禁用取或；与组内勾选值是否保留无关。
- 本地 `CheckboxGroup` 仅有 `CheckboxGroupDisabled([]bool)` 逐项禁用，没有整个组的单一开关；要一组全禁用必须针对 items 构造全 true 切片，items 动态变化时调用方还需同步长度，属于配置面缺项。RadioGroup 已有 `RadioDisabled(true)` 可统一传给各 Radio，不受影响；本轮只针对 CheckboxGroup。

### 197.2 实现

- `ant-mobile/checkbox.go:193` `checkboxGroupConfig` 增 `disabledAll bool`（零值 false 默认不变）；`:211 CheckboxGroupDisabledAll(b bool) CheckboxGroupOption`（对应 Checkbox.Group disabled；同时保留逐项切片）。`:256` 有效条件改为 `cfg.disabledAll || (idx<len(cfg.disabled) && cfg.disabled[idx])`，与上游 `props.disabled || group.disabled` 的取或一致。
- 当整组 true，makeItem/checkRow 原禁用路径生效：标签文字 Opacity0.4、图标禁用态、行 Access Disabled=true，并不挂钩 OnClick/OnKey（Enter/Space）所以不会切换 set；原 `AccessSelected/Checked` 已选值保留，颜色/图标/排版/GroupOnChange 只在可切换时原样。false 时仍按切片工作；不改变禁用样式、Checkbox 单项/CheckboxMulti/Stats 等。无新依赖。
- 示例 [samples/mobile/demos_official.go:433](<E:/Project2026/mygo-antdesign/samples/mobile/demos_official.go#L433>) 在原“通知方式”CheckboxGroup 上显式传 `CheckboxGroupDisabledAll(false)`（与默认一致、视觉不变，供 docs 覆盖），未新增示例数。

### 197.3 正式回归与验证

- 新 `ant-mobile/uiux_checkbox_group_disabled_test.go:10 TestUIUXMobileCheckboxGroupDisabledAll`（Light420×120，items 选项甲/乙/丙，初始 set={0}，用 RoleCheckBox Bounds 中心 ClickAt 点击，OnChange 计数）：
  - 不传 Option 与显式 `CheckboxGroupDisabledAll(false)` 整张 Image.Pix `bytes.Equal`（默认逐像素不变）；各项 Access Disabled=false；点乙后 set.Has(1) 且 changes=1。
  - `CheckboxGroupDisabledAll(true)` 同时给逐项切片全 false：三项 Access Disabled 全 true、仅甲 Checked=true；点乙再点甲后 set 仍 {0}、changes 仍0（已选保留、点击不切换也不回调）。
  - `CheckboxGroupDisabledAll(false)` + 逐项切片 `{false,true,false}`：只有乙 Disabled=true；点乙 set 不变/changes0；点甲→取消0，点丙→选中2；最终 set={2}, changes=2，证明 false 不覆盖逐项切片且其余项仍可操作。
  - 新测与既有 `TestCheckboxGroup`/`TestCheckboxToggle`/`TestCheckboxIndeterminateExposesMixed`/`TestRadioGroup`/`TestRadioGroupNilSignalEvenWhenEmpty` PASS，目标包1.117s `.audit/r199-checkbox-group-disabled-formal.log`。
- 完整 `go test ./ant-mobile -count=1 -timeout 300s` PASS23.578s、`go test ./samples/mobile -count=1 -timeout 300s` PASS1.996s；gofmt clean、`git diff --check`、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues 全过；`ant-mobile` apidiff 0 本轮新增仅 `CheckboxGroupDisabledAll: added`（Compatible，日志另含前轮未入基线项）、无 Incompatible；`TestSamplesCoverExportedAPI` PASS5.888s；golden 桌面1556/移动16不变、无 r199 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant43.867s、ant-mobile72.241s、samples77.322s、samples/mobile5.998s、docs/tutorial88.077s、habit-mobile19.260s、gallery9.684s、gallery-mobile3.263s、tools/docsite30.591s，其它包均ok）；第二次最终全仓全绿（ant24.989s、ant-mobile39.468s、samples61.516s、samples/mobile9.451s、docs/tutorial81.744s、habit-mobile23.667s、gallery6.982s、gallery-mobile6.951s、tools/docsite30.090s，其它包均ok）。

### 197.4 边界

- 本轮只新增 CheckboxGroup 的布尔整组禁用；不改 CheckboxGroup 构造签名/逐项切片/CheckboxGroupVertical/OnChange/AriaLabel，也不把 disabled 传播到组外任意 Checkbox 子项（本地是数据驱动的 []string items，不是上游 context 子节点组合）。未新增 maxCheckbox/allCheckbox/fieldNames 等（上游 group.d.ts 无 maxCheckbox）；RadioGroup 的构造/禁用逻辑不改（后续 Round190 §198 为支持组内 `RadioBlock` 仅将纵向组根 AlignSelf 改为 Stretch），其统一禁用仍用已有 `RadioDisabled(true)`。
- 无新截图/golden；断言的是 Access Disabled/Checked、点击不改 set、OnChange 不触发与图像默认等价；未逐像素验证禁用后的40%淡化颜色/图标、键盘 Enter/Space（禁用行不挂钩，代码保证，但本轮未另发键）、聚焦/读屏遍历、Dark/Compact/HighContrast/自定义主题/RTL/ReduceMotion/DPR、动态 items/切片长度变化或混合禁用组外观。
- 旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 198. Round 190：ant-mobile Radio 补齐 block 块级显示（新 Option RadioBlock(bool)；默认 false；纵向 RadioGroup 根改 Stretch 让组内块级行撑满；仅布局/可点区变化，图标文字与选中语义不变）（2026-12-27，goal round 190）

### 198.1 对照、真实发现

- antd-mobile 5.43.0 `radio/radio.d.ts` 的 `RadioProps` 有 `block?: boolean`；`radio.js:60-63` 仅在根加 `${classPrefix}-block` 类；`radio.css:5-8` `.adm-radio` 为 `display:inline-flex;align-items:center`，`:28-30` `.adm-radio-block{display:flex}` 把它改为块级 flex 行。上游没有为 block 额外加背景/内边距/文字或图标样式，图标/内容宽度/对齐/checked/disabled/onChange 均保持。`radio/group.js:20-32` 的 Group 只返回 Context Provider，不额外包 div，因此组内 block Radio 直接占父容器行宽。
- 本地 `Radio` 只有 `RadioDisabled`/`RadioOnChange`/`RadioAriaLabel`，`Radio()` 调用既有 `checkRow` 时把 block 参数写死为 false；`Checkbox` 已有 `CheckboxBlock`，`checkRow` 也已接收 block 并加 `AlignSelf(Stretch)`，所以 Radio 缺的是同族可见配置入口。另本地纵向 `RadioGroup` 根为 `Column` 的 `AlignSelf(Start)`（内容宽），即使子行 Stretch 也只能撑到组的内容宽，组内 block 无法真正撑满外层可用宽，需配套调整。

### 198.2 实现

- `ant-mobile/radio.go:31` 新增 `RadioBlock(b bool) RadioOption { ... c.block = b }`，复用既有 `checkConfig.block`（零值 false 默认不变，无新 config 字段）。`:53-54` `Radio()` 把 `cfg.block` 传给 `checkRow`；原有 block 分支在 base `AlignSelf(Start)` 后改为 `AlignSelf(Stretch)`，不改行高、图标 22px、8px 文字间距、文字 17px、Checked/Disabled 着色、RoleRadio/Checked、OnClick/OnKey/OnChange 或 aria label。`:99` 纵向 `RadioGroup` 根由 `AlignSelf(Start)` 改为 `AlignSelf(Stretch)`，让块级子行有父宽可撑满；未传 block 的行仍保持 `AlignSelf(Start)` 内容宽，所以默认组视觉不变。`:95` 横向 `RadioGroupHorizontal` 根保持 Start/横向紧凑排布，不对横向组内 block 承诺整行撑满。
- 示例 [samples/mobile/demos_more.go:525](<E:/Project2026/mygo-antdesign/samples/mobile/demos_more.go#L525>) `SwitchCheck` 的纵向 RadioGroup 显式传 `RadioBlock(true)`，覆盖新导出并展示块级整行可点（仅命中区变化、无新增绘制）。不得忽略：纵向 RadioGroup 根由内容宽变父宽是本轮唯一默认布局属性变化，默认非 block 子行宽度/像素不变由回归与全仓 golden 核对。

### 198.3 正式回归与验证

- 新 `ant-mobile/uiux_radio_block_test.go:12 TestUIUXMobileRadioBlock`（Light300×100 默认字体；standalone 用 `Column(Width Fill, Gap4)` 放甲/乙两个 Radio）：
  - 不传 `RadioBlock` 与 `RadioBlock(false)` 整张 Image.Pix `bytes.Equal`；默认甲行 `Bounds.W < 280`（内容宽非撑满）。
  - `RadioBlock(true)` 的甲行 `Bounds.X≈0` 且 `W≈300`（容差1），行高与默认相等（差≤0.05）；未传 block 的第二行 X/W/Y 与默认差≤0.05，证明只撑当前块级行、不串到邻行/文字位置。初始 sel=1（甲未选），点击甲行右侧 `X+W-6`、Y 中心后 sel=0、OnChange=1，Access 仅甲 Checked=true、乙=false（图标/文字之外的整行可点）。临时 r190 命中探针（已删）另扫 x=10..294 均命中，仅日志留存。
  - 纵向 RadioGroup：默认三项 `Bounds.W < 280`；传 `RadioBlock(true)` 后甲/乙/丙三项 `X≈0`、`W≈300`（容差1）；初始 sel=0，点击乙行右侧 `X+W-6`、Y 中心后 sel=1、OnChange=1、Access 乙 Checked=true。
  - 新测与既有 `TestA11yRadioStateAndKeyboard`/`TestRadioGroup`/`TestRadioGroupNilSignalEvenWhenEmpty`/`TestCheckboxGroup`/`TestUIUXMobileCheckboxGroupDisabledAll` PASS，目标包 `1.446s` `.audit/r190-radio-block-formal.log`。
- 完整 `go test ./ant-mobile -count=1 -timeout 300s` PASS25.653s、`go test ./samples/mobile -count=1 -timeout 300s` PASS2.519s；gofmt clean、`git diff --check`、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues 全过；`ant-mobile` apidiff 0 本轮新增仅 `RadioBlock: added`（Compatible，日志另含前轮未入基线项）、无 Incompatible；`TestSamplesCoverExportedAPI` PASS6.180s；golden 桌面1556/移动16不变、无 r190 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant25.116s、ant-mobile38.978s、samples51.079s、samples/mobile5.389s、docs/tutorial82.095s、habit-mobile19.752s、gallery12.068s、gallery-mobile5.739s、tools/docsite25.699s，其它包均ok）；第二次最终全仓全绿（ant28.796s、ant-mobile48.195s、samples60.548s、samples/mobile14.772s、docs/tutorial81.481s、habit-mobile17.894s、gallery12.019s、gallery-mobile4.717s、tools/docsite26.957s，其它包均ok）。

### 198.4 边界

- 只新增 Radio 的 `RadioBlock(bool)`，并调整纵向 RadioGroup 根宽度；不改横向 RadioGroup、RadioGroup 构造签名/禁用/OnChange/禁用逻辑，不传播到组外 Radio，不改 CheckboxBlock/CheckboxGroup。block 仅承诺在 standalone 纵向 Column 或纵向 RadioGroup 中撑满父宽并扩整行命中/焦点框；横向 RadioGroup 内的 block 排布、在 Row 父容器中的行为、tall/固定高度父容器、百分比宽度、padding/scroll 容器、嵌套/动态切换 block 未验证；不新增 RadioGroupBlock 之类的组级 API（上游 RadioGroupProps 只有 value/defaultValue/disabled/onChange，没有组级 block）。
- 无新截图/golden；block 无新增绘制样式。像素只比较 Light300×100 默认字体 standalone 的默认 vs 显式 false；未测 Dark/Compact/HighContrast/自定义主题/RTL/ReduceMotion/DPR、禁用+block、长文案/溢出/窄屏、键盘 Enter/Space 在块级行的命中（沿用既有 OnKey 未改但本轮未按键）、焦点环外观/读屏遍历与精确命中面积以外的整行交互；纵向组根 Stretch 只靠默认子行宽度断言与全仓回归保护，未新增其整图与旧版逐像素对比。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 199. Round 191：ant-mobile Radio/Checkbox 补齐自定义图标（新 Option RadioIcon(func(bool) ui.Element) / CheckboxIcon(func(bool,bool) ui.Element)；nil 回落默认；随 checked/indeterminate 动态更新；仅替换图标槽）（2026-12-27，goal round 191）

### 199.1 对照、真实发现

- antd-mobile 5.43.0 `radio/radio.d.ts` 的 `RadioProps` 有 `icon?: (checked: boolean) => ReactNode`；`radio.js:49-52` 在 props.icon 存在时渲染 `div.adm-radio-custom-icon` 并调用 `props.icon(checked)`，否则走默认 Icon/CheckIcon；`radio.css:46-48` `.adm-radio-custom-icon` 只设 `font-size:var(--icon-size)`（基准22px）。checked 的圆底/勾与 disabled 的 Light+FillContent 规则匹配 `.adm-radio-icon`，不套到 custom-icon；禁用时文字 40% 仍由外层样式处理。
- antd-mobile 5.43.0 `checkbox/checkbox.d.ts` 的 `icon?: (checked: boolean, indeterminate: boolean) => ReactNode`；`checkbox.js:61-65` 在 props.icon 存在时渲染 `div.adm-checkbox-custom-icon` 并调用 `props.icon(checked, props.indeterminate)`，否则按 indeterminate/checked 画默认图标；`checkbox.css:46-48` 自定义容器同样只设 `font-size:var(--icon-size)`。本地 Radio/Checkbox 的 `checkRow` 虽已接受 iconFn，但两者一直直接调用 `checkIconBox`，没有传入自定义图形/状态的公开入口，属于同族可见配置缺项（RadioGroup/CheckboxGroup 共用该组件的选项）。

### 199.2 实现

- [checkbox.go:77](<E:/Project2026/mygo-antdesign/ant-mobile/checkbox.go#L77>) 新增内部 `checkIcon(tok,state,disabled,custom)`：custom 为 nil 时原样调用既有 `checkIconBox`（默认 22px 圆框/勾/半选与全部颜色逻辑不变）；非 nil 时返回仅设 `s.FontSize(checkboxSize)`（22px）的 Box，在 `box.Children` 的 `ui.Dynamic` 中读取 state 并调用 custom。动态 effect 读到 checked 信号，所以 builder 随 checked/indeterminate 状态重跑；Box 不加背景/内边距/颜色/禁用灰化，匹配上游 custom-icon 仅给 font-size、不套 `.adm-*-icon` 状态规则。
- `checkConfig` 增共享字段 `icon func(checked, indeterminate bool) ui.Element`（`ant-mobile/checkbox.go:149`）。`CheckboxIcon(fn func(checked, indeterminate bool) ui.Element)`（`:171`）直接写入；[checkbox.go:199](<E:/Project2026/mygo-antdesign/ant-mobile/checkbox.go#L199>) 的 Checkbox 图标槽改调 `checkIcon(...,cfg.icon)`。`RadioIcon(fn func(checked bool) ui.Element)`（[radio.go:38](<E:/Project2026/mygo-antdesign/ant-mobile/radio.go#L38>)）把单参数 builder 适配成共享两参数回调并忽略 indeterminate；nil builder 清回 nil。`Radio()`（[radio.go:70](<E:/Project2026/mygo-antdesign/ant-mobile/radio.go#L70>)）同样改调 `checkIcon`。
- nil builder 回落默认图标（两 Option 均支持）；自定义 builder 只替换图标槽，label 左间距、行高/宽、文字17px、禁用文字40%、Role/Checked/AccessMixed、OnClick/OnKey、OnChange/RadioGroup 单选语义与 CheckboxGroup 构造均不改。示例 [demos_more.go:524–525](<E:/Project2026/mygo-antdesign/samples/mobile/demos_more.go#L524-L525>) 在原 SwitchCheck 的 Checkbox 与 RadioGroup 上分别显式传 `CheckboxIcon(nil)`/`RadioIcon(nil)`，供导出覆盖、视觉不变（无新示例/绘制）。

### 199.3 正式回归与验证

- [uiux_check_icon_test.go:11](<E:/Project2026/mygo-antdesign/ant-mobile/uiux_check_icon_test.go#L11>) `TestUIUXMobileRadioIcon`（Light320×80，两 Radio 行）：不传图标与 `RadioIcon(nil)` 整图 `bytes.Equal`；非 nil builder（checked 时 `Icon(IconCheckCircleFill)`，未选时 `Icon(IconCloseOutline)`）图像与默认不同。初始 sel=1 时甲未选、builder 被调用且收到 checked=false、Access RoleRadio 甲 Checked=false；点甲行中心后 sel=0、OnChange=1、builder 再次被调用且收到 checked=true、Access 甲 Checked=true。RadioGroup 初始同时观察到 builder 的 checked=true/false；点击乙中心后 sel=1、Access 乙 Checked=true 且重渲染后 builder 至少再收到一次 checked=true，证明同一 Option 在组内按各自 checked 更新。
- [uiux_check_icon_test.go:110](<E:/Project2026/mygo-antdesign/ant-mobile/uiux_check_icon_test.go#L110>) `TestUIUXMobileCheckboxIcon`（Light320×80）：不传与 `CheckboxIcon(nil)` 整图 `bytes.Equal`；自定义 builder 图与默认不同，初始 checked=false/indeterminate=false，Access Checked=false/Mixed=false；点中心后信号 true、OnChange=1、builder 再被调用并收到 checked=true/indeterminate=false，Access Checked=true。另设 indeterminate=true + 信号初始 false：builder 收到 checked=false/indeterminate=true，Access Mixed=true/Checked=false；点后信号 true，builder 收到 checked=true/indeterminate=true，证明 indeterminate 参数未被 checked 覆盖。
- 新两测与既有 `TestA11yRadioStateAndKeyboard`/`TestRadioGroup`/`TestRadioGroupNilSignalEvenWhenEmpty`/`TestCheckboxGroup`/`TestCheckboxToggle`/`TestCheckboxIndeterminateExposesMixed`/`TestUIUXMobileCheckboxGroupDisabledAll`/`TestUIUXMobileRadioBlock` PASS，目标包 `1.209s` `.audit/r191-check-icon-formal.log`。
- 完整 `go test ./ant-mobile -count=1 -timeout 300s` PASS20.759s、`go test ./samples/mobile -count=1 -timeout 300s` PASS2.094s；gofmt clean、`git diff --check`、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues 全过；`ant-mobile` apidiff 0 本轮新增仅 `CheckboxIcon: added`/`RadioIcon: added`（Compatible，日志另含前轮未入基线项）、无 Incompatible；`TestSamplesCoverExportedAPI` PASS6.000s；golden 桌面1556/移动16不变、无 r191 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant23.052s、ant-mobile37.121s、samples48.577s、samples/mobile7.169s、docs/tutorial66.025s、habit-mobile22.479s、gallery12.952s、gallery-mobile3.402s、tools/docsite21.678s，其它包均ok）；第二次最终全仓全绿（ant24.494s、ant-mobile39.230s、samples50.524s、samples/mobile8.984s、docs/tutorial68.076s、habit-mobile13.087s、gallery7.566s、gallery-mobile3.960s、tools/docsite26.974s，其它包均ok）。

### 199.4 边界

- 只新增 RadioIcon/CheckboxIcon 图标 builder Option，不改默认图标、构造签名/组布局/checked/indeterminate 信号契约/禁用/OnChange/AriaLabel/键盘；未加 RadioGroupIcon/CheckboxGroupIcon（组仍复用每个组件 Option）或 CheckMark/Selector icon；builder 只返回 `ui.Element`，不收 ReactNode/字符串；nil 仅回落默认图标。builder 在 `ui.Dynamic` 内被调用，状态变化时可多次重跑，调用方应保持纯构造/无一次性副作用；未测 builder 返回 nil、builder panic、返回与默认等大的图或文本字形（22px font-size 容器由代码与上游依据对齐但未单独像素测量文本继承）、带自身颜色/disabled 的自定义图、动态替换 icon Option、nil builder 后再传非 nil 的切换、Dark/Compact/HighContrast/自定义主题/RTL/ReduceMotion/DPR、禁用+自定义图标、长文案/窄屏、键盘/读屏遍历自定义图标、CheckboxGroup 内每项不同自定义图（Option 组共享）与 Horizontal RadioGroup 自定义图外观。
- 像素实证仅 Light320×80 默认字体、IconCheckCircleFill/IconCloseOutline 与默认对比及 nil 回落；无新截图/golden；自定义图不自动继承默认图标的选中主色/描边/禁用底色，builder 可按参数自行决定，文字禁用 40% 仍保留但未逐像素验证；旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 200. Round 192：ant-mobile Card 补齐标题前 icon（新 Option CardIcon(svg string)；默认18 DIP、主题文本色、沿用 header 8px gap；空串/无标题行不显示）（2026-12-27，goal round 192）

### 200.1 对照、真实发现

- antd-mobile 5.43.0 `card/card.d.ts` 的 `CardProps` 有 `icon?: ReactNode`；`card.js:7-20` renderHeader 只在 `title||extra` 时渲染，`:14-16` 在 `props.icon` 存在时于 `.adm-card-header-title` 之前插入 `div.adm-card-header-icon`，然后才是 title 和 extra；若仅传 icon 而无 title/extra，header 整个为 null。`card.css:6-13` header 是 `display:flex;justify-content:space-between;align-items:center;gap:8px`；主 `card.css` 对 `.adm-card-header-icon` 没有固定尺寸/颜色/外边距规则，`card.patch.css:15-17` 虽另有 `margin-right:8px`，但该 patch 文件在包内无任何 JS/package 引用且主 CSS 已用 gap8，不能叠加成16。上游 icon 尺寸/颜色由传入 ReactNode 自行决定。
- 本地 Card 的标题行此前只有标题/副标题列 + extra 两段，没有图标槽，也没有 `CardIcon` 入口；上游 Card 的 icon 是可配置的标题前可见元素，属于明确缺项（CardOnClick/OnBodyClick/onHeaderClick 的独立点击语义更复杂，本轮不选）。（注：Round218 §226 已新增 `CardOnHeaderClick`/`CardOnBodyClick`；此处“不选”仅指 Round205 当轮。）

### 200.2 实现

- `ant-mobile/card.go:23` `cardConfig` 增 `icon string`；[card.go:50](<E:/Project2026/mygo-antdesign/ant-mobile/card.go#L50>) 新增 `CardIcon(svg string) CardOption`（对应 antd-mobile Card icon，但本地只收 SVG 源码常量，不收 ReactNode/Element）。`:133` 在既有 `header.Children` 最前、标题列 `col` 之前按 `cfg.icon != ""` 调 `Icon(cfg.icon, IconSizeDIP(18))`（既有 Icon 的默认 currentColor 跟随主题文本色；18 DIP 是本地 NoticeBarIcon/close 等图标基准）。header 原 Row 的 `Align(Center)`、`Gap(dip8)`、标题/副标题列 Grow/Shrink、extra 与边框/页脚/Flush/背景/圆角逻辑均不改。
- 空串不显示图标；仅 `CardIcon` 不创建标题行（仍沿用本地 header 条件 `title/subtitle/extra 任一非空`，覆盖上游 `title||extra`；本地 subtitle 是既有扩展）。`CardIcon` 只插入标题前图标槽，不新增整卡点击/独立按压/键盘/分隔线逻辑，CardOnClick 仍在整卡。示例 [demos_more.go:307](<E:/Project2026/mygo-antdesign/samples/mobile/demos_more.go#L307>) `CardDemo` 显式传入 `CardIcon("")`，供 docs 覆盖且视觉不变（无新示例/golden）。

### 200.3 正式回归与验证

- [uiux_card_icon_test.go:11](<E:/Project2026/mygo-antdesign/ant-mobile/uiux_card_icon_test.go#L11>) `TestUIUXMobileCardIcon`（Light360×220默认字体，Card body“卡片正文”，标题/副标题/extra 完整态）：
  - 不传图标与 `CardIcon("")` 整图 `bytes.Equal`；`CardIcon(IconHeartOutline)` 图像与默认不同（实际绘制标题前图标）。
  - 标题 Rect：X 从12→38（+26=18px图标+8px gap）、W 从302→276（同列可用宽缩26）、Y=12/H=21不变；副标题 X 同样+26且 Y 不变；extra 的 X/Y/W/H 与正文 X/Y 不变。`CardOnClick` 存在时 `Find("订单卡片")` 会命中自动 Label 的整卡（这是既有可访问命名），因此几何对照卡不带 OnClick，另建带图标+OnClick 的卡点标题验证 clicks=1。
  - 仅 extra 的标题行：加 `CardIcon(IconHeartOutline)` 后，扫描 extra 左侧且图标 y 带内（`x<extraRect.X-8`、`y<extraRect.Y+20`）有新增像素，bbox 实测 ≤19×19，证明图形在18px图标槽内；不把被图标抬高后下移的 extra/正文或分隔线算进槽断言。
  - 仅 `CardIcon(IconHeartOutline)`、无 title/subtitle/extra 时（仅有正文）整图与不传一致：不创建 header、不绘图标。
  - 新测与既有 `TestCard`/`TestCardExtensions`/`TestCardFlushKeepsHeaderFooterPadding`/`TestCardFlushClipsFullBleedChild`/`TestCardCustomBackgroundPressedDoesNotFlashGray` PASS，目标包 `1.277s` `.audit/r192-card-icon-formal.log`。
- 完整 `go test ./ant-mobile -count=1 -timeout 300s` PASS22.971s、`go test ./samples/mobile -count=1 -timeout 300s` PASS2.375s；gofmt clean、`git diff --check`、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues 全过；`ant-mobile` apidiff 0 本轮新增仅 `CardIcon: added`（Compatible，日志另含前轮未入基线项）、无 Incompatible；`TestSamplesCoverExportedAPI` PASS5.354s；golden 桌面1556/移动16不变、无 r192 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant30.703s、ant-mobile41.013s、samples49.909s、samples/mobile10.801s、docs/tutorial80.737s、habit-mobile15.311s、gallery14.125s、gallery-mobile7.371s、tools/docsite22.206s，其它包均ok）；第二次最终全仓全绿（ant23.853s、ant-mobile39.111s、samples50.127s、samples/mobile6.618s、docs/tutorial76.312s、habit-mobile18.223s、gallery10.763s、gallery-mobile5.116s、tools/docsite24.038s，其它包均ok）。

### 200.4 边界

- 只新增 `CardIcon(svg string)` 标题前图标槽，不改 Card 构造/标题/副标题/extra/footer/Flush/背景/圆角/描边/整卡点击按压/键盘/AriaLabel，也不加 `CardIconColor`/尺寸/独立 Card 自定义 builder，不改其他组件的图标。本地固定18 DIP、单一 currentColor SVG 字符串；上游是任意 ReactNode 且 header-icon 无固定尺寸，这里是有意简化：无法传自定义 Element、文字图标、颜色覆盖、动态 checked 图标、任意尺寸或图标前/后的点击回调；无效 SVG 沿用 Icon 的 fallback（未测）。
- header 仍只在 title/subtitle/extra 任一非空时存在：仅 CardIcon 不创建 header；CardFlush/背景/圆角/描边与 CardIcon 组合、extra-only 时图标18px高于 extra文本（约17.16px）导致 header 增高约0.84px、extra 垂直居中下移约0.42px、正文下移约0.84px，属图标占高的预期布局（探针观察、日志留存，临时探针已删）；带 title+subtitle 的对照 header 高度不变。未测 Dark/Compact/HighContrast/自定义主题/RTL/ReduceMotion/DPR、extra-only 整图与旧版对比、长标题/无 title 但有 subtitle、超长 extra/窄屏/换行、多图标/图标颜色随自定义 CardBackground、点击图标本体/键盘/读屏遍历、动态改 CardIcon、浅色/彩色 SVG 固定 fill。无新截图/golden；像素只 Light360×220 默认字体、IconHeartOutline 一项、空串与仅 icon 无 header 整图对比。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 201. Round 193：ant-mobile NoticeBar 补齐 closeIcon（新 Option NoticeBarCloseIcon(svg string)；空串回落 CloseOutline；自定义 SVG 继承关闭按钮前景色/字号；像素差异仅按钮盒内）（2026-12-27，goal round 193）

### 201.1 对照、真实发现

- antd-mobile 5.43.0 `notice-bar/notice-bar.d.ts:15-16` 公开 `closeIcon?: ReactNode`（Custom close icon）；`notice-bar.js:25-27` 默认渲染 `CloseOutline` 并合并 componentConfig/props 的 closeIcon，`:94-102` 关闭 div 的 onClick 阻止冒泡、隐藏整条并调用 onClose。`notice-bar.css:73-81` `.adm-notice-bar-close` 固定24×24、margin-right -3、居中、`font-size:var(--adm-font-size-10)`。即 closeIcon 只替换关闭按钮里的图形，不需要用户自备按钮盒/点击行为/颜色尺寸（通常由现有关闭按钮字号与前景色控制）。
- 本地 NoticeBar 已有 `closable`、`OnClose`、左侧 `NoticeBarIcon(svg)`，但关闭按钮内 [当时写死] `Icon(IconCloseOutline, IconColor(fg), IconSizeDIP(tok.FontSize10))`，调用方无法替换成 antd-mobile 常用的 outline/check/其它 SVG；属于同源、可见配置缺口（`extra`/shape/bordered 等其它未移植项本轮不选）。

### 201.2 实现

- `ant-mobile/noticebar.go:45` `noticeBarConfig` 增 `closeIcon string`；[noticebar.go:61](<E:/Project2026/mygo-antdesign/ant-mobile/noticebar.go#L61>) 新增 `NoticeBarCloseIcon(svg string) NoticeBarOption`（对应 antd-mobile closeIcon，但本地只收 SVG 源码字符串）。[noticebar.go:272–274](<E:/Project2026/mygo-antdesign/ant-mobile/noticebar.go#L272-L274>) 关闭按钮内取 `cfg.closeIcon`，空串回落既有 `IconCloseOutline`，随后仍用 `Icon(icon, IconColor(fg), IconSizeDIP(tok.FontSize10))`。
- 不改变关闭按钮24×24、MarginEnd -3、PaddingStart 12、透明底/居中、KeepFocus/按压、Label `loc().Close`、点击隐藏整条、停跑马灯、OnClose（及未设置时回退 OnClick）语义；不改变 `NoticeBarIcon` 左侧图标、颜色 fg、字体大小、关闭条件或其它 NoticeBar 选项。仅多了一个图标配置字段/替换图形，无新增绘制样式。示例 [demos_more.go:288](<E:/Project2026/mygo-antdesign/samples/mobile/demos_more.go#L288>) `NoticeDemo` 显式传 `NoticeBarCloseIcon("")` 供导出覆盖且视觉不变。

### 201.3 正式回归与验证

- [uiux_noticebar_close_icon_test.go:11](<E:/Project2026/mygo-antdesign/ant-mobile/uiux_noticebar_close_icon_test.go#L11>) `TestUIUXMobileNoticeBarCloseIcon`（Light360×120，closable=true，带 OnClose/OnClick 计数）：
  - 不传 vs `NoticeBarCloseIcon("")` 整张 Image.Pix `bytes.Equal`（默认关闭图逐像素不变），`Find(loc().Close)` 能定位默认关闭按钮。
  - `NoticeBarCloseIcon(IconCheckOutline)` 图与默认不同；关闭按钮 `Find(loc().Close)` 的 X/Y/W/H 差 ≤0.05px；全图 diff 中 `changed>0` 且按钮 Rect 外 `outside=0`，证明只换图标、不改其它文字/布局/尺寸。
  - 点击该自定义关闭按钮后 OnClose=1、整条 OnClick=0；Close 按钮与公告文字均不再可定位（整条隐藏）。不把点击图标本身作为独立目标（按钮由 loc.Close 语义点击）。
  - 新测与既有 `TestNoticeBar`/`TestNoticeBarCloseStopsMarqueeTimer`/`TestNoticeBarCloseButton`/`TestUIUXMobileNoticeBarScrollDurations`/`TestUIUXMobileNoticeBarResizeFollow`/`TestUIUXMobileNoticeBarResizeDuringAnimationStops`/`TestUIUXMobileNoticeBarDelaySpeedOptions` PASS，目标包 `1.208s` `.audit/r193-noticebar-close-icon-formal.log`。
- 完整 `go test ./ant-mobile -count=1 -timeout 300s` PASS18.849s、`go test ./samples/mobile -count=1 -timeout 300s` PASS1.754s；gofmt clean、`git diff --check`、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues 全过；`ant-mobile` apidiff 0 本轮新增仅 `NoticeBarCloseIcon: added`（Compatible，日志另含前轮未入基线项）、无 Incompatible；`TestSamplesCoverExportedAPI` PASS3.811s；golden 桌面1556/移动16不变、无 r193 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant30.168s、ant-mobile42.818s、samples49.317s、samples/mobile4.899s、docs/tutorial64.874s、habit-mobile24.131s、gallery11.983s、gallery-mobile6.034s、tools/docsite24.514s，其它包均ok）；第二次最终全仓全绿（ant27.039s、ant-mobile40.473s、samples40.475s、samples/mobile5.422s、docs/tutorial60.652s、habit-mobile16.345s、gallery11.643s、gallery-mobile6.122s、tools/docsite20.764s，其它包均ok）。

### 201.4 边界

- 只新增 `NoticeBarCloseIcon(svg string)` 右侧关闭图标入口；不收 ReactNode/任意 Element/二进制图片、不改关闭按钮尺寸/背景/按压/边距/颜色/字号或位置，不加颜色/尺寸覆盖/独立关闭按钮 builder；`NoticeBarIcon` 左侧图标、`NoticeBarColor`、closable、OnClose/OnClick、scroll/wrap/delay/speed、其它未移植的 `extra`/shape/bordered/icon ReactNode 均不改（`extra` 已由后续 Round194 §202 补为字符串 `NoticeBarExtra(string)`；shape/bordered 已由后续 Round195 §203 补为 `NoticeBarShape(ShapeKind)`/`NoticeBarBordered(bool)`；icon ReactNode 仍未移植）。空串回落默认；无效 SVG 沿用 Icon fallback（未测）；自定义 SVG 需 currentColor 才继承 fg，固定 fill 不随主题/颜色变化。
- 无新截图/golden；实证仅 Light360×120 默认字体、closable=true、一个 IconCheckOutline 与默认对比及空串回落；未测 Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR、NoticeBarColor 组合、disabled/无 closable 传 closeIcon、wrap/scroll/长文本/窄屏、鼠标按住/键盘/读屏关闭、连续点击/隐藏后重开、无效 SVG、非24px图标溢出、图标本体点击区域与按钮命中差异、跑马灯关闭重启等。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 202. Round 194：ant-mobile NoticeBar 补齐 extra（新 Option NoticeBarExtra(text string)；显示在关闭按钮左侧；无 closable 也可单独显示；空串不显示；点击仍归整条 OnClick）（2026-12-27，goal round 194）

### 202.1 对照、真实发现

- antd-mobile 5.43.0 `notice-bar/notice-bar.d.ts:21-22` 公开 `extra?: ReactNode`（Additional operating area, displayed to the left of the close button）；`notice-bar.js:92-94` 右区 `<span class=adm-notice-bar-right>` 的出现条件是 `closeable || extra`，内容顺序为 extra 后接可关闭的 close div。`notice-bar.css:67-72` 右区 `display:flex;align-items:center;flex-shrink:0;margin-left:12px`；`:10-21` 根继承 font-size var(--font-size)=FontSize7(15px)/当前前景色。CSS 未给 extra 单独 gap/margin/颜色/尺寸规则，extra 由内容自身决定；即使没有关闭按钮，非空 extra 也会创建右区。
- 本地 NoticeBar 此前只在 `cfg.closable` 时创建右侧 Row 并放关闭按钮，没有 extra 入口；调用方无法在公告内容右侧放「详情/更多」等可见附加文案，也不能在未开启关闭时仅显示右区。属于明确可见配置缺口（上游 extra 可为任意 ReactNode/自己绑定 Link 点击，这里只做本地字符串简化，shape/bordered/icon ReactNode 等仍不选）。

### 202.2 实现

- `ant-mobile/noticebar.go:46` `noticeBarConfig` 增 `extra string`；[noticebar.go:76](<E:/Project2026/mygo-antdesign/ant-mobile/noticebar.go#L76>) 新增 `NoticeBarExtra(text string) NoticeBarOption`（对应 antd-mobile extra，但本地只收字符串）。[noticebar.go:268](<E:/Project2026/mygo-antdesign/ant-mobile/noticebar.go#L268>) 右区条件改为 `cfg.extra != "" || cfg.closable`；`:271-278` 在关闭按钮之前，当 extra 非空时渲染 `ui.Text(cfg.extra).Style(TextColor(fg), FontSize(tok.FontSize7), Shrink(0), SingleLine(true))`，之后复用关闭按钮分支。
- 右区既有 `Shrink(0)`、`PaddingStart(12)`、`Align(Center)` 不变（上游 margin-left12）；没有额外 `gap`（上游 CSS 也没有）。extra 用公告栏当前前景色 `fg`（含默认/NoticeBarColor 自定义色）与公告内容相同的15px字号，单行不收缩。空串不显示；仅 extra 无 closable 也会创建右区、但不显示关闭按钮；合并 closable 时关闭按钮仍位于最右、原24×24/边距/自定义 closeIcon/点击关闭/停止跑马灯/OnClose 回退 OnClick 全沿用。
- extra 只是文案，不提供独立 OnClick/按键/角色/自绘节点；点击该文案仍由整条 NoticeBar 的 OnClick 接收（不会触发 OnClose）。不改变 NoticeBar 构造签名/剩余选项/内容布局/图标/颜色/滚动测量。示例 [demos_more.go:289](<E:/Project2026/mygo-antdesign/samples/mobile/demos_more.go#L289>) NoticeDemo 显式传 `NoticeBarExtra("")` 供导出覆盖且视觉不变。

### 202.3 正式回归与验证

- [uiux_noticebar_extra_test.go:11](<E:/Project2026/mygo-antdesign/ant-mobile/uiux_noticebar_extra_test.go#L11>) `TestUIUXMobileNoticeBarExtra`（Light360×120，NoticeBarScroll(false) 固定文本；公告内容“公告内容”）：
  - 不传 vs `NoticeBarExtra("")` 整图 `bytes.Equal`；plain 可定位“公告内容”、不可定位“详情”。
  - 仅 `NoticeBarExtra("详情")`、未 Closable：图像与 plain 不同；`Find("详情")` 存在且 X 在公告内容 Rect 右侧，`Find(loc().Close)` 不存在（右区单独因 extra 出现）。
  - 与 Closable 合并：extra 非空时关闭按钮 `Find(loc().Close)` 的 X/Y/W/H 与仅 closable 的对照差 ≤0.05px；`Find("详情").X+W ≤ close.X+0.05`（位于关闭按钮左侧）。
  - 带 OnClose/OnClick 计数时点击 extra 文案：`Click("详情")` 后整条 OnClick=1、OnClose=0，文案仍可定位（未关闭）。未把 extra 视为独立按钮（上游无默认角色/样式）。
  - 新测与既有 `TestNoticeBar`/`TestNoticeBarCloseStopsMarqueeTimer`/`TestNoticeBarCloseButton`/`TestUIUXMobileNoticeBarCloseIcon`/`TestUIUXMobileNoticeBarScrollDurations`/`TestUIUXMobileNoticeBarResizeFollow`/`TestUIUXMobileNoticeBarResizeDuringAnimationStops`/`TestUIUXMobileNoticeBarDelaySpeedOptions` PASS，目标包 `1.253s` `.audit/r194-noticebar-extra-formal.log`。
- 完整 `go test ./ant-mobile -count=1 -timeout 300s` PASS15.958s、`go test ./samples/mobile -count=1 -timeout 300s` PASS1.831s；gofmt clean、`git diff --check`、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues 全过；`ant-mobile` apidiff 0 本轮新增仅 `NoticeBarExtra: added`（Compatible，日志另含前轮未入基线项）、无 Incompatible；`TestSamplesCoverExportedAPI` PASS5.181s；golden 桌面1556/移动16不变、无 r194 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant28.741s、ant-mobile40.781s、samples53.730s、samples/mobile5.341s、docs/tutorial68.313s、habit-mobile21.201s、gallery10.940s、gallery-mobile3.822s、tools/docsite30.217s，其它包均ok）；第二次最终全仓全绿（ant29.517s、ant-mobile42.193s、samples50.045s、samples/mobile10.691s、docs/tutorial67.197s、habit-mobile10.366s、gallery10.583s、gallery-mobile4.377s、tools/docsite28.494s，其它包均ok）。

### 202.4 边界

- 只新增 `NoticeBarExtra(text string)` 右侧字符串附加文案；不收 ReactNode/任意 Element/自定义 Link/Icon/按钮、不给 extra 独立 OnClick/OnClose/键盘激活/角色/边距/颜色/字号/尺寸/builder；不能自己阻止整条 OnClick（点击仅回退到整条），最多做纯展示。上游 extra 是任意 ReactNode 并可自带交互；本地单行15px、Shrink0、fg 文字色是有意简化。空串隐藏；无 closable 仍显示 extra；shape/bordered 已由后续 Round195 §203 补；icon ReactNode、独立的 extra 操作区等仍未移植。没有新增 gap，extra 与关闭按钮之间按上游 CSS 紧邻；关闭按钮自身有 MarginEnd -3。
- 未测 Dark/Compact/HighContrast/自定义主题/RTL/ReduceMotion/DPR、NoticeBarColor 组合、wrap=true/窄屏/长 extra 超宽截断或挤压内容、隐藏后重开、动态切换 extra/空串、跑马灯滚动与 extra 同开时的尺寸重算/动画、disabled/键盘/读屏遍历 extra、图标颜色固定 fill、同时关闭按钮与额外文案的完整整图像素对比（只比对 Rect/存在性和图像 diff）、触发整条 OnClick 后关闭回调顺序、与 NoticeBarIcon 自定义共同使用等。无新截图/golden；像素仅 Light360×120 默认字体、scroll=false、字符串“详情”与空串/不传；未新增 full-run 截图。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 203. Round 195：ant-mobile NoticeBar 补齐 shape 与 bordered（新 Option NoticeBarShape(ShapeKind) / NoticeBarBordered(bool) 与新常量 ShapeNeutral；neutral=4px、rounded=1000px；三态边框 block默认/true四边/false无边框；Bordered(true)内容右移1px）（2026-12-27，goal round 195）

### 203.1 对照、真实发现

- antd-mobile 5.43.0 `notice-bar/notice-bar.d.ts` 公开 `shape?: 'rectangular' | 'neutral' | 'rounded'` 与 `bordered?: 'block' | boolean`；`notice-bar.js:11-18` defaultProps `shape:'rectangular'`、`bordered:'block'`，`:74-77` 按 shape 加类，bordered===true 加 `adm-notice-bar-bordered`，bordered===false 加 `adm-notice-bar-without-border`。`notice-bar.css:10-21` 基础 border 上/下1px、左右0；`:89-93` neutral 为 `border-radius:4px`、rounded 为1000px；`:95-101` bordered 类把左右宽度设为1px，without-border 把上/下宽度设为0。
- 本地 NoticeBar 之前固定 `BorderWidth(1,0,1,0)`（即上游默认 rectangular + block 的上下边框）且没有形状/边框 Option；`ShapeKind` 也只有 default/rounded/rectangular，没有 NoticeBar 所需 neutral。因此调用方不能得到4px圆角、胶囊、四边边框或无边框样式，属明确可见配置缺口（icon ReactNode 等其它未移植项保留）。

### 203.2 实现

- [control.go:39](<E:/Project2026/mygo-antdesign/ant-mobile/control.go#L39>) 新增共享常量 `ShapeNeutral ShapeKind = "neutral"` 并更新 ShapeKind 注释；`normalizeShapeKind` 仍只识别 rounded/rectangular，其它控件传 neutral 会归一为 ShapeDefault，因此 neutral 仅由 NoticeBar 用于4px圆角（不会让 Button 误用）。
- `ant-mobile/noticebar.go:51-53` `noticeBarConfig` 增 `shape ShapeKind`、`bordered bool`、`borderedSet bool`（零值 borderedSet=false 即默认 block）。[noticebar.go:110](<E:/Project2026/mygo-antdesign/ant-mobile/noticebar.go#L110>) `NoticeBarShape(k ShapeKind)` 只写 cfg.shape；[noticebar.go:115](<E:/Project2026/mygo-antdesign/ant-mobile/noticebar.go#L115>) `NoticeBarBordered(b bool)` 写 cfg.bordered 与 borderedSet=true。
- `:163-170` 边框宽度按语义选择：未设（默认 block）/其它情况用上1右0下1左0；borderedSet 且 true 用 `BorderWidth(1)` 四边1；borderedSet 且 false 用 `BorderWidth(0)` 全0（上下也去掉）。`:182-185` 圆角：ShapeNeutral→`Radius(dip4)`，ShapeRounded→`Radius(1000)`；ShapeRectangular/ShapeDefault/零值/未知值不设圆角（保持直角矩形）。不改原背景/边框色/内边距/高度/wrap/滚动/图标/文字/关闭/extra/颜色逻辑；默认路径仍是原 `BorderWidth(1,0,1,0)` 与无圆角。
- 示例 [demos_more.go:290](<E:/Project2026/mygo-antdesign/samples/mobile/demos_more.go#L290>) NoticeDemo 显式传 `NoticeBarShape(ShapeRectangular)`（默认外观，不改 golden）；NoticeBarBordered 不加入可见示例以免改变现有 golden 画面，由正式回归覆盖。

### 203.3 正式回归与验证

- [uiux_noticebar_shape_border_test.go:14](<E:/Project2026/mygo-antdesign/ant-mobile/uiux_noticebar_shape_border_test.go#L14>) `TestUIUXMobileNoticeBarShapeBordered`（Light360×120，NoticeBarScroll(false)，NoticeBarColor(s.Hex("#1677ff")) 以区分12%背景/20%边框；测试色字面量允许）：
  - 不传 vs `NoticeBarShape(ShapeRectangular)` vs `NoticeBarShape(ShapeDefault)` 整图 `bytes.Equal`；default/rectangular 左上角6×6非白像素实测36，neutral35，rounded0（`plain > neutral > rounded`，rounded全白）；neutral 在(0,0)为白、在(3,3)着色（4px圆角），rounded在6×6角区全白；neutral/rounded 的内容 Rect X/Y 与默认不变。
  - 边框三态：不传 block、`NoticeBarBordered(true)`、`NoticeBarBordered(false)` 图像两两不同。取内部(180,20)为背景色、(180,0)为 block 边框色：plain 左(0,20)＝背景、top＝border；true 左/右(0,20)/(359,20)＝border、top/bottom＝border；false 左/top(180,0)/bottom(180,39)＝背景（证明无四边）。所有状态的内部像素为背景；内容 Y 不变。
  - `Bordered(true)` 新增左右1px边框，在 border-box 下内容 X 从38→39（右移1px，属预期边界占位，非回归）；`Bordered(false)` 内容 X/Y 与默认相同。未把形状+边框组合作为单独断言。
  - 新测与既有 `TestNoticeBar`/`TestNoticeBarCloseStopsMarqueeTimer`/`TestNoticeBarCloseButton`/`TestUIUXMobileNoticeBarCloseIcon`/`TestUIUXMobileNoticeBarExtra`/`TestUIUXMobileNoticeBarScrollDurations`/`TestUIUXMobileNoticeBarResizeFollow`/`TestUIUXMobileNoticeBarResizeDuringAnimationStops`/`TestUIUXMobileNoticeBarDelaySpeedOptions` PASS，目标包 `1.947s` `.audit/r195-noticebar-shape-formal.log`。
- 完整 `go test ./ant-mobile -count=1 -timeout 300s` PASS27.807s、`go test ./samples/mobile -count=1 -timeout 300s` PASS4.521s；gofmt clean、`git diff --check`、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues 全过；`ant-mobile` apidiff 0 本轮新增仅 `NoticeBarBordered: added`/`NoticeBarShape: added`/`ShapeNeutral: added`（Compatible，日志另含前轮未入基线项）、无 Incompatible；`TestSamplesCoverExportedAPI` PASS7.933s；golden 桌面1556/移动16不变、无 r195 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant28.604s、ant-mobile48.303s、samples66.486s、samples/mobile3.881s、docs/tutorial84.896s、habit-mobile23.422s、gallery15.090s、gallery-mobile9.187s、tools/docsite28.911s，其它包均ok）；第二次最终全仓全绿（ant46.911s、ant-mobile68.343s、samples85.454s、samples/mobile10.823s、docs/tutorial109.293s、habit-mobile41.820s、gallery10.377s、gallery-mobile5.707s、tools/docsite48.029s，其它包均ok）。

### 203.4 边界

- 只新增 NoticeBar 的 shape/bordered Option 与共享 ShapeKind 常量 ShapeNeutral；其它控件/Border/NoticeBarColor 等不新增 neutral 能力（Button 的 normalize 会把 ShapeNeutral 归 Default）。NoticeBarShape 不设颜色/尺寸/其它圆角数值覆盖，只支持4px/1000px/直角；未知 ShapeKind 值无告警并落直角（本地容忍）。NoticeBarBordered 零值默认 block；布尔 true/false 不能表达「显式 block」字符串（省略该 Option 即默认 block；若先用 false 之后想恢复 block 只能重建/省略）。`Bordered(true)` 会使内容起点右移1px且左右边框依赖现有边框色填充；默认 color 下背景与边框同 Weak，左右边框可能同色不可见（用 NoticeBarColor 才能如测试明显区分），也不为某些颜色新增对比度。
- 无新截图/golden；实证仅 Light360×120、自定义蓝底、无 extra/closable/icon 改变、默认字体、scroll=false；未测 Dark/Compact/HighContrast/自定义主题/RTL/ReduceMotion/DPR、wrap 多行/大圆角、窄屏/长文/滚动/宽度变化、形状+bordered 同时开启、extra/closable/自定义 icon 与四边/无边框组合、未知 ShapeKind、连续 Option 覆盖、disabled/键盘/读屏、默认色下四边像素可见性（只以自定义色测边框）、focus/按压态、动态改 shape/bordered、与 NoticeBarExtra/NoticeBarClosable 同时的整图。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 204. Round 196：ant-mobile Button 补齐 loadingIcon（新 Option ButtonLoadingIcon(func() ui.Element)；nil 回落 DotLoading；builder 仅 loading 时调用、在 loadingText 前、不自动加0.6/颜色尺寸；保留40%与点击拦截）（2026-12-27，goal round 196）

### 204.1 对照、真实发现

- antd-mobile 5.43.0 `button/button.d.ts` 的 `ButtonProps` 有 `loadingIcon?: ReactNode`；`button.js:13-15` 默认 `loadingIcon` 是 DotLoading，`:67-69` loading-wrapper 内渲染 `props.loadingIcon, props.loadingText`（icon先于文字）。`button.css:120-128` wrapper为单位1.4em高的居中flex，`wrapper > .adm-loading` 才加 `opacity:0.6`；即自定义 ReactNode 不被强制套默认 DotLoading 的0.6/颜色/尺寸；`button.js:26,54` 的 loading 仍并入 disabled（整按钮40%）。上游还支持 `loading:'auto'`（异步 onClick 自动切换），该部分本轮不实现。
- 本地 Button 已有 `ButtonLoading`、`ButtonLoadingText`，loading 行里此前写死 `dotLoading(textCol,font)` 并包在 `Opacity(0.6)` 的 loader Box，没有 `loadingIcon` 入口；调用方无法换用其它静态图标或 `SpinLoading` 等动画元素，属于可见配置缺口。

### 204.2 实现

- `ant-mobile/control.go:70-71` `controlConfig` 增 `loadingIcon func() ui.Element`（用延迟 builder 而非直接 `ui.Element`：`ui.Element` 参数在调用 Option 时即会挂到外层父节点，延迟调用可避免非 loading 状态出现游离节点/不显示）。[button.go:67](<E:/Project2026/mygo-antdesign/ant-mobile/button.go#L67>) 新增 `ButtonLoadingIcon(fn func() ui.Element) ButtonOption`，nil 表示默认。
- [button.go:226–227](<E:/Project2026/mygo-antdesign/ant-mobile/button.go#L226-L227>) loading 分支：`cfg.loadingIcon != nil` 时直接调用 builder，把返回元素放进 loading Row（在既有 loadingText 之前）；否则保持原 `loader := Box(Opacity(0.6), Shrink(0)); dotLoading(textCol,font)` 路径。自定义元素不改色、不加默认0.6、不套默认字体/尺寸、不自动包额外 Box；调用方可用 `SpinLoading(...)`/`Icon(..., IconColor/IconSizeDIP)` 自定。Button 根 loading 的 `Opacity(0.4)`、Disabled、点击 guard、可访问 Label、loadingText、Row height(font*1.4)/居中/字体大小均保留；非 loading 时不调用 builder，普通/loadingText 路径不受影响。
- 示例 [samples/mobile/demos.go:131](<E:/Project2026/mygo-antdesign/samples/mobile/demos.go#L131>) `BtnLoadDisable` 的既 loading Button 显式传 `ButtonLoadingIcon(nil)` 供覆盖、逐像素不变（不新增可见示例）。

### 204.3 正式回归与验证

- [uiux_button_loading_icon_test.go:11](<E:/Project2026/mygo-antdesign/ant-mobile/uiux_button_loading_icon_test.go#L11>) `TestUIUXMobileButtonLoadingIcon`（Light320×100，primary 按钮“加载按钮”）：
  - loading=true：不传 vs `ButtonLoadingIcon(nil)` 整图 `bytes.Equal`（默认 DotLoading+0.6逐像素不变）。
  - loading=false：不传 vs 带 builder 整图 `bytes.Equal`；builder 调用数0、且 builder 的内容不出现（延迟构建/非 loading 不挂载）。
  - loading=true + `ButtonLoadingText("处理中")` + 自定义 builder 返回红色18×18带Label“自定义加载图”的 Box + OnClick 计数：builder 被调用>0；图与默认 loading 不同；`Find("自定义加载图")` 存在且 Rect W/H=18×18；`Find("处理中")` 存在；自定义图 X+W ≤ loadingText X+0.05（位于文本左侧）；`AccessByRole(RoleButton,"加载按钮")` 仍存在且 Disabled=true；`ClickAt` 中心后 OnClick仍0（loading 拦截未被绕过）。
  - 新测与既有 `TestA11yButtonLoadingKeepsName`/`TestButtonStateMatrix`/`TestButtonContent*`/`TestButtonColorOutlineAndPressed`/`TestUIUXButtonLoadingOpacity` PASS，目标包 `1.422s` `.audit/r196-button-loading-icon-formal.log`。
- 完整 `go test ./ant-mobile -count=1 -timeout 300s` PASS26.729s、`go test ./samples/mobile -count=1 -timeout 300s` PASS2.965s；gofmt clean、`git diff --check`、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues 全过；`ant-mobile` apidiff 0 本轮新增仅 `ButtonLoadingIcon: added`（Compatible，日志另含前轮未入基线项）、无 Incompatible；`TestSamplesCoverExportedAPI` PASS9.671s；golden 桌面1556/移动16不变、无 r196 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant30.768s、ant-mobile44.166s、samples52.879s、samples/mobile6.809s、docs/tutorial77.127s、habit-mobile22.408s、gallery13.255s、gallery-mobile6.163s、tools/docsite27.598s，其它包均ok）；第二次最终全仓全绿（ant28.729s、ant-mobile46.253s、samples49.352s、samples/mobile5.330s、docs/tutorial80.765s、habit-mobile25.494s、gallery6.992s、gallery-mobile4.660s、tools/docsite23.435s，其它包均ok）。

### 204.4 边界

- 只新增 Button 的 `ButtonLoadingIcon(func() ui.Element)`；不收字符串/ReactNode/图片 URL，不改变 `ButtonContent` 与默认 loading 图、loadingText、颜色/位置/尺寸/Row高度、Button 40%与点击拦截、aria。builder 只有 loading=true 才调用；返回任意元素时不自动颜色/尺寸/0.6不透明度/居中误差，也不强制是单个元素或非 nil/非 panic；不含 `loading:'auto'` 异步自动状态（本地 ButtonLoading 仍只收静态 bool，上游 auto 未移植）。无独立视觉示例（sample只传 nil 保留默认）。
- 无新截图/golden；像素/几何仅 Light320×100、primary、默认字体、一个红18×18 Box 与 loadingText；未测 Dark/Compact/HighContrast/自定义主题/RTL/ReduceMotion/DPR、SpinLoading 动画/定时器/循环帧、SVG Icon/其它元素/多元素/返回零值/panic、loading=false→true 动态切换与重建、disabled+loading、各 size/color/fill/shape/block/无 loadingText、文本宽度变化/窄屏、输入/键盘/读屏对自定义 label 暴露、builder 调用次数恰一次/重入、hover/pressed 过渡、LoadingText为空时布局、异步 onClick。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 205. Round 197：ant-mobile ProgressBar 补齐自定义文字格式化（新 Option ProgressBarTextFormat(func(percent float32) string)；与 ProgressBarText(bool) 后传者生效；随信号更新；接收钳制后的显示值 0–100）（2026-12-27，goal round 197）

### 205.1 对照、真实发现

- antd-mobile 5.43.0 `progress-bar/progress-bar.d.ts` 的 `ProgressBarProps.text` 为 `boolean | ReactNode | ((percent:number)=>ReactNode)`；`progress-bar.js:7-10` defaultProps percent0/text false；`:17-25` text===true 返回 `${props.percent}%`，typeof text==='function' 返回 `props.text(props.percent)`，否则原样返回 text；`:33-35` 用 isNodeWithContent(textElement) 决定渲染 `.adm-progress-bar-text`。即 text 不只是开关，还能按当前百分比生成自定义文案。
- 本地 `ProgressBar` 只有 `ProgressBarText(b bool)`，显示时固定 `ui.Textf("%.0f%%", shown)`，不能显示「72 分」等自定义等级/单位文案，属于可见配置缺口。`ProgressCircle` 上游没有 text/textFormat，本项只针对 ProgressBar；本地 `ProgressBarText(true)` 原有默认文本仍保留。

### 205.2 实现

- `ant-mobile/progress.go:74-77` `progressBarConfig` 增 `textFormat *func(percent float32) string`（**指针保持配置结构 comparable**）。`ProgressBarText(b bool)` 改为同时清空 `textFormat`，即后传的布尔选项恢复默认显示/关闭；[progress.go:95](<E:/Project2026/mygo-antdesign/ant-mobile/progress.go#L95>) 新增 `ProgressBarTextFormat(fn func(percent float32) string) ProgressBarOption`：fn 为 nil 时清空 formatter 并关闭文本；非 nil 时对局部 f 取地址存入并令 text=true。
- [progress.go:181–184](<E:/Project2026/mygo-antdesign/ant-mobile/progress.go#L181-L184>) 文本渲染在有 formatter 时解引用 fn，在 `ui.Dynamic` 中用 `shown.Get()` 调 fn 并 `ui.Text(...)`；无 formatter 时仍走原 `ui.Textf("%.0f%%", shown)` 路径（默认像素不变）。文本盒仍为56px宽/PaddingStart8/对齐、TextColor(tok.Weak)/FontSizeMain/LineHeight1.5；进度绘制、颜色、8px track、圆角、0.3s动画、信号钳制均不改。`shown` 是本地显示用、已归到0–100的有限值（与默认文本相同），不是宽度动画中间值；custom 回调在 Dynamic 里随信号重跑。
- 关键 API 修复：首次直接加 `textFormat func(...)` 字段使旧 `progressBarConfig` 从 comparable 变 non-comparable，apidiff 报 `Incompatible changes: progressBarConfig: old is comparable, new is not`（即使进程 exit0 仍属不兼容，必须修）。改为指向函数的指针后配置保持 comparable，最终 apidiff 只有 Compatible changes 的 `ProgressBarTextFormat: added`，无 Incompatible。示例 [samples/mobile/demos.go:293](<E:/Project2026/mygo-antdesign/samples/mobile/demos.go#L293>) ProgressDemo 先传 `ProgressBarTextFormat(nil)` 再传 `ProgressBarText(true)`，覆盖新导出且最终默认文本不变。

### 205.3 正式回归与验证

- [uiux_progress_text_format_test.go:11](<E:/Project2026/mygo-antdesign/ant-mobile/uiux_progress_text_format_test.go#L11>) `TestUIUXMobileProgressBarTextFormat`（Light390×60，p=72）：
  - 无文本默认 `Find("72%")` 不存在；`ProgressBarText(true)` 存在“72%”；`ProgressBarTextFormat(nil)` 后接 `ProgressBarText(true)` 整图 `bytes.Equal` 默认文本（示例路径）；仅 `ProgressBarTextFormat(nil)` 整图 `bytes.Equal` 无文本。
  - `ProgressBarTextFormat(func(v) fmt.Sprintf("%.0f 分",v))` 仅传 formatter 即显示“72 分”且不再显示“72%”；先 `ProgressBarText(true)` 再 format 得到相同自定义整图；先 format 再 `ProgressBarText(true)` 整图与默认“72%”一致且 Find72%存在；再 `ProgressBarText(false)` 整图与无文本一致。
  - 动态信号：初值72 自定义 `%.0f` 找“72”、回调 got=72；Set40→找“40”/got40；Set150→找“100”/got100；Set-25→找“0”/got0（与默认文本相同的钳制显示值，非原始150/-25）。
  - 与既有 `TestProgressBar`/`TestProgressCircle` PASS，最终 formal `0.481s` `.audit/r197-progress-text-formal.log`（此前同测1.232s，修指针后重跑0.481s）。
- 修正可比性后的最终门禁：完整 `go test ./ant-mobile -count=1 -timeout 300s` PASS22.107s、`go test ./samples/mobile -count=1 -timeout 300s` PASS2.203s；gofmt clean、`git diff --check`、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues 全过；`ant-mobile` apidiff 最终只有 Compatible changes，新增 `ProgressBarTextFormat: added`（日志另含前轮未入基线项）、**无 Incompatible**（初版 raw func 字段的不兼容已由指针修复）；`TestSamplesCoverExportedAPI` PASS6.119s；golden 桌面1556/移动16不变、无 r197 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant21.876s、ant-mobile37.953s、samples47.483s、samples/mobile5.510s、docs/tutorial69.526s、habit-mobile15.790s、gallery8.861s、gallery-mobile4.123s、tools/docsite21.518s，其它包均ok）；第二次最终全仓全绿（ant26.022s、ant-mobile40.106s、samples48.451s、samples/mobile6.948s、docs/tutorial65.777s、habit-mobile11.648s、gallery10.846s、gallery-mobile4.277s、tools/docsite21.353s，其它包均ok）。

### 205.4 边界

- 只新增 `ProgressBarTextFormat(func(percent float32) string)`，不收 bool 之外的任意 ReactNode/Element/样式化富文本；返回 string，空串仍保留既有56px宽文本槽（未按上游 isNodeWithContent 折叠槽位），无独立文字颜色/宽度/字号选项；回调在 `ui.Dynamic` 中每次状态变化可重跑，应保持纯格式化/无一次性副作用；nil 关闭文本，`ProgressBarText(true)` 后恢复默认，与前序 format 协同时后传者生效。传给 fn 的是本地 shown 的有限0–100显示值（非上游原始 props.percent），非整数/浮点/超界值以格式化函数自身规则处理。`ProgressCircle` 无 text/textFormat，不受影响。
- 未测 Dark/Compact/HighContrast/自定义主题/RTL/ReduceMotion/DPR、ProgressBarColor/圆角组合（rounded 已由后续 Round198 §206 补为 `ProgressBarRounded(bool)`）等组合、空串/空格/超长文案溢出、字号/文本盒挤压/窄屏、文本格式化与动画中间帧同步（读取的是 shown 非 anim）、非有限输入 NaN/+Inf/-Inf 回调值细节（只测150/-25）、formatter 调用次数/是否每次恰好一次、nil/panic、动态改为 nil/重新恢复、多个 text/format Option 交错之外组合、键盘/读屏（ProgressBar 本来无文字 role）。无新截图/golden；像素/字节实证仅 Light390×60 默认字体 p=72 及动态40/100/0文本定位。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 206. Round 198：ant-mobile ProgressBar 补齐 rounded 圆角开关（新 Option ProgressBarRounded(bool)，默认 true；false 时轨道与填充均直角；不改高度/颜色/文字/动画）（2026-12-27，goal round 198）

### 206.1 对照、真实发现

- antd-mobile 5.43.0 `progress-bar/progress-bar.d.ts` 公开 `rounded?: boolean`；`progress-bar.js:9` defaultProps `rounded:true`，`:27` 仅 `props.rounded` 为真才加 `adm-progress-bar-rounded` 类；`progress-bar.css:26-28` 该类给 trail 和 fill 同时 `border-radius:var(--track-width)`（track-width=8px，两端饱和为半圆）；false 时不设圆角，两者都是直角。即 rounded 是轨道和填充的整体形状开关，不改高度8px/颜色/文字/动画。
- 本地 ProgressBar 之前固定 `s.Radius(barH)` 且 `p.Fill(..., barH)`，没有 rounded 入口，无法得到上游的直角进度条；`ProgressCircle` 上游无 rounded 属性，本项只针对 ProgressBar。

### 206.2 实现

- `ant-mobile/progress.go:78` `progressBarConfig` 增 `rounded bool`（仍保持可比，无需指针）；ProgressBar 构造 `:121` 初始化 `progressBarConfig{rounded: true}` 保留默认开档。`:109` 新增 `ProgressBarRounded(b bool) ProgressBarOption`，只写 cfg.rounded。`:149-152` 计算 `radius := barH`，仅 `!cfg.rounded` 时 `radius=0`；`:157` track Box `s.Radius(radius)`、`:177` `p.Fill(..., radius)` 使用同一 radius，因此 false 同时让轨道两端和填充右端都直角，true/默认仍完全圆角。
- 不改高度8px、track/填充颜色、0.3s宽度动画、信号钳制、文字 Text/TextFormat、56px文本盒、圆角以外的绘制/布局。示例 [demos.go:293](<E:/Project2026/mygo-antdesign/samples/mobile/demos.go#L293>) ProgressDemo 在 TextFormat/Text 后显式传 `ProgressBarRounded(true)` 供覆盖、默认视觉不变（未新增可见示例）。

### 206.3 正式回归与验证

- [uiux_progress_rounded_test.go:10](<E:/Project2026/mygo-antdesign/ant-mobile/uiux_progress_rounded_test.go#L10>) `TestUIUXMobileProgressBarRounded`（Light390×60，无文本 shape 对照用 p=100 与 p=50；默认色主色/轨道色由像素取）：
  - p=100：不传 vs `ProgressBarRounded(true)` 整图 `bytes.Equal`；`ProgressBarRounded(false)` 图不同。直角 `(0,0)/(0,7)/(389,0)/(389,7)` 均等于主色（实测22,119,255；由 fullSquare(4,4) 取色），默认圆角对应四角均不等于主色，中心 `(4,4)` 等于主色。
  - p=50：不传 vs true 整图 `bytes.Equal`；false 图不同。直角填充左上 `(0,0)` 等于主色；直角轨道右端 `(389,0)/(389,7)` 等于轨道色（从(200,4)取，实测238,238,238），默认圆角对应右端不等于轨道色、默认左上不等于主色（圆角在轨道/填充端点生效）。
  - `ProgressBarRounded(false)` + `ProgressBarText(true)` 时 `Find("100%")` 仍可定位（文字路径不被形状开关破坏）。
  - 新测与既有 `TestProgressBar`/`TestProgressCircle`/`TestUIUXMobileProgressBarTextFormat` PASS，目标包 `1.241s` `.audit/r198-progress-rounded-formal.log`。
- 完整 `go test ./ant-mobile -count=1 -timeout 300s` PASS25.552s、`go test ./samples/mobile -count=1 -timeout 300s` PASS2.308s；gofmt clean、`git diff --check`、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues 全过；`ant-mobile` apidiff 0 且完整日志无 `Incompatible`，本轮新增仅 `ProgressBarRounded: added`（Compatible，日志另含前轮未入基线项）；`TestSamplesCoverExportedAPI` PASS4.902s；golden 桌面1556/移动16不变、无 r198 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant24.855s、ant-mobile37.294s、samples48.576s、samples/mobile3.979s、docs/tutorial60.257s、habit-mobile16.193s、gallery14.335s、gallery-mobile6.995s、tools/docsite24.040s，其它包均ok）；第二次最终全仓全绿（ant30.618s、ant-mobile40.541s、samples49.224s、samples/mobile4.224s、docs/tutorial71.881s、habit-mobile13.346s、gallery10.570s、gallery-mobile2.597s、tools/docsite24.869s，其它包均ok）。

### 206.4 边界

- 只新增 ProgressBar 的 `ProgressBarRounded(bool)`，默认 true；仅二值全圆角(radius=8px饱和)/直角(radius=0)，不收任意 radius、不改变 track-width/高度/颜色/文字/动画/信号；ProgressCircle 无 rounded；上游 rounded 默认 true 与本地构造初始化一致。`ProgressBarRounded(false)` 与 `ProgressBarTextFormat` 自定义 formatter 同用未单独测（仅测默认 Text true），颜色/暗色/紧凑/高对比/自定义主题等与圆角组合未测。
- 无新截图/golden；实证仅 Light390×60 默认字体默认色、p=100/p=50 的4个角/端像素与整图 bytes.Equal/不等；未测 p=0/极小进度、动画中间帧（300ms 宽度动画时圆角边界是否始终一致）、非整数/NaN 百分比的圆角边界、深色/暗色/紧凑/高对比/自定义主题/自定义 ProgressBarColor/RTL/ReduceMotion/DPR、窄屏/长文本/文字格式与圆角交互、动态重建切换 rounded、连续 Option 覆盖、disabled/键盘/读屏（ProgressBar 本来无文字 role）、focus/pressed。纯 boolean 开关在配置重建前不会自动响应运行时切换。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 207. Round 199：ant-mobile Collapse 补齐自定义箭头图标（新 Option CollapseArrowIcon(svg string)；空串回落 DownOutline；保留19×19/Light/禁用40%/0.3s ease −180°旋转）（2026-12-27，goal round 199）

### 207.1 对照、真实发现

- antd-mobile 5.43.0 `collapse/collapse.d.ts` 的 Collapse 与 CollapsePanel 均公开 `arrow?: ReactNode | ((active:boolean)=>ReactNode)` 与同型的 `arrowIcon`；`collapse.js:162` 用 mergeProp 在默认 `DownOutline`、全局 arrow/arrowIcon、面板自身 arrow/arrowIcon 间合并；`:163-167` 若结果为函数则直接渲染 `arrow(active)`（不套 active 旋转 wrapper），否则放入 `adm-collapse-arrow` div，active 时加 `adm-collapse-arrow-active`。`collapse.css:2-10` 的 arrow 为 `rotate(0)`/`transition:all ease .3s`，active 为 `rotate(-180deg)`（方向已由 Round173 §181 对齐）。
- 本轮前本地 `ant-mobile/collapse.go` 的箭头槽固定 `Icon(IconDownOutline, IconColor(tok.Light), IconSizeDIP(19))`，CollapseOption 仅有 OnChange，无法替换箭头图形，属于可见配置缺口。固定19px/Light 色/300ms ease Pose/展开 -180°与禁用0.4 是本地已验收外观，本轮保持不变。

### 207.2 实现

- `ant-mobile/collapse.go:31` `collapseConfig` 增 `arrowIcon string`；`:43` 新 Option `CollapseArrowIcon(svg string)` 仅写该字段（同设时后传生效）；`:141-145` 箭头构造时 `icon := cfg.arrowIcon` 为空回落 `IconDownOutline`，否则把该 SVG 源码传给既有 `Icon(..., IconColor(tok.Light), IconSizeDIP(19))`。
- 只替换固定槽里的图形：19×19盒/边距/Shrink0、Light 色、禁用40%、展开 -180° Rotate 与300ms ease Pose、其它布局/内容高度/点击/OnChange/读屏全沿现有路径。本地“字符串 SVG”映射上游非函数 ReactNode 的图标形态，保留自动旋转 wrapper；函数形态/每项独立箭头不在本轮范围（项级箭头已由后续 Round204 §212 以 CollapseItem.ArrowIcon 字符串补齐；函数形态仍未移植）。示例 `samples/mobile/demos_more.go:267` CollapseDemo 显式加 `CollapseArrowIcon("")`，覆盖新导出且视觉不变。

### 207.3 验证

- 新增 `ant-mobile/uiux_collapse_arrow_icon_test.go:12 TestUIUXMobileCollapseArrowIcon`：Light390×200、Column Width Fill、一项标题「高级」/内容「内容」、active=-1。不传与 `CollapseArrowIcon("")` 整图 bytes.Equal；`CollapseArrowIcon(IconUpOutline)` 与默认整图不同、标题 Rect 相等，全图扫描所有改动都在右端箭头区 x>=330,y<43（临时探针实测93像素，bbox360,20–376,29）。先自定义再空串恢复默认整图，先空串再自定义与直接自定义整图一致，后传 Option 生效。
- 同测试用不对称的 `IconRightOutline` 验证自定义图仍旋转：静止 `uiuxCollapseArrowScan` 为 w8/h15/tipDelta+4/middleRows10；Click「高级」后 active=0，逐16ms Frame 共8帧 Animating 结束，终态 w8/h14/tipDelta−3.5/middleRows12，且 Find「内容」可见。证明自定义图标沿用 -180°旋转而非只换静图。
- 新测与既有 `TestCollapseToggle`/`TestCollapseNilSignal`/`TestCollapseExpandCollapseLocaleDescription`/`TestUIUXMobileCollapseArrowDirection` PASS，formal `1.430s`（`.audit/r199-collapse-arrow-formal.log`）。完整 `go test ./ant-mobile -count=1 -timeout 300s` PASS22.984s；`go test ./samples/mobile -count=1 -timeout 300s` PASS2.232s；gofmt、`git diff --check`、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues 全过；`ant-mobile` apidiff 完整日志只有 Compatible changes（本轮 `CollapseArrowIcon: added`，日志另含前轮未入基线项）、无 Incompatible；`TestSamplesCoverExportedAPI` PASS5.919s。golden 桌面1556/移动16不变，无 r199 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant23.454s、ant-mobile38.948s、samples45.784s、samples/mobile4.104s、docs/tutorial65.060s、habit-mobile16.503s、gallery11.314s、gallery-mobile12.891s、tools/docsite19.567s，其它包均ok）；第二次最终全仓全绿（ant32.009s、ant-mobile46.046s、samples50.932s、samples/mobile6.835s、docs/tutorial66.560s、habit-mobile15.993s、gallery7.950s、gallery-mobile2.715s、tools/docsite28.857s，其它包均ok）。

### 207.4 边界

- 只新增全局 Collapse 的 `CollapseArrowIcon(svg string)`，仅收 SVG 源码字符串，不收 `func(active bool) ui.Element`/任意 Element/ReactNode/图片 URL；本轮不提供每项独立 arrow/arrowIcon（CollapseItem 不变）或上游全局与项级选项的合并优先级（项级 arrowIcon 已由后续 Round204 §212 以 CollapseItem.ArrowIcon 字符串补齐，非空覆盖组级，仍非任意节点/函数）；空串回落默认 DownOutline。自定义图仍强制19×19槽、Light 色、禁用0.4、自动 −180°/300ms，不提供颜色/尺寸/淡化/旋转/动画开关；不改变高度 spring、内容、点击、OnChange、键盘/读屏。
- 未测 Dark/Compact/HighContrast/自定义主题/RTL/ReduceMotion/DPR、disabled+自定义图标与淡化的逐像素、多面板/长标题/窄屏、非图标或畸形SVG的解析失败/回退（需用 Icon 常量或有效 SVG）、自定义图标展开后的收起及中间帧方向（默认图中间帧由 §181 既有回归覆盖）、动态重建换 Option、键盘/读屏对自定义箭头的表现。无新截图/golden；像素/几何/旋转仅 Light390×200 默认字体、IconUpOutline 与 IconRightOutline 一项普通面板。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 208. Round 200：ant-mobile Ellipsis 补齐 defaultExpanded 与 onExpand（新 Option EllipsisDefaultExpanded(bool) / EllipsisOnExpand(func(expanded bool))；默认 false/nil 不改视觉；初始化不回调）（2026-12-27，goal round 200）

### 208.1 对照、真实发现

- antd-mobile 5.43.0 `ellipsis/ellipsis.d.ts` 公开 `defaultExpanded?: boolean` 与 `onExpand?: (expanded:boolean, info:{event:MouseEvent<HTMLAnchorElement>})=>void`；`ellipsis.js:8-17` defaultExpanded 默认 false，`:33` 用 `useState(defaultExpanded)` 初始化 expanded；`:34-51` 点展开/收起节点时先 setExpanded(true/false)，再调用 `onExpand(true/false,{event})`。`useMeasure.js:79-82` 见 `expanded` 为真直接返回全文（`status===NO_ELLIPSIS` 也全文），故 defaultExpanded 可独立于按钮显示全文。
- 本轮前本地 `ant-mobile/ellipsis.go` 固定 `expanded := ui.NewSignal(false)`；rows 的全文分支还受 `cfg.expandable` 门控，切换处理器只 `expanded.Set(!expanded.Get())`，不能初始展开或观察展开状态变化，属于交互配置缺口。默认收起、单按钮/文案/Locale、OnClick/AriaLabel 与省略布局已是本地验收外观。

### 208.2 实现

- `ant-mobile/ellipsis.go:24,26` `ellipsisConfig` 增 `onExpand func(expanded bool)`、`defaultExpanded bool`；`:38` 新 Option `EllipsisDefaultExpanded(bool)`；`:58` 新 Option `EllipsisOnExpand(fn func(expanded bool))`（nil 无操作）。`:94` 内部 `expanded` 信号改由 `cfg.defaultExpanded` 初始化；`:105` 全文分支仅看 `expanded.Get()`，去掉 expandable 门控，对齐上游 expanded 状态不受按钮存在影响的语义，默认 false 时原行为不变。
- `:148-154` 点击切换先取反、Set 新状态，再在 `cfg.onExpand != nil` 时以新 bool 调用；defaultExpanded 初始化不回调。仅补 bool，不携带上游事件对象。行的 MaxLines/SingleLine、根 Gap/Overflow/LineHeight、按钮 Show 逻辑与展开/收起 Locale 文本、文本 OnClick/AriaLabel 均不改。示例 `samples/mobile/demos_more.go:325` EllipsisDemo 显式传 `EllipsisDefaultExpanded(false)`、`EllipsisOnExpand(nil)`，覆盖新导出且默认视觉不变。

### 208.3 验证

- 新增 `ant-mobile/uiux_ellipsis_expand_options_test.go:11 TestUIUXMobileEllipsisDefaultExpandedAndOnExpand`：Light390×160、Rows2、Expandable(true)、默认字体的长中文内容。默认只有“展开”按钮；显式 `DefaultExpanded(false)+OnExpand(nil)` 与未传新项整图 bytes.Equal。
- `DefaultExpanded(true)+onExpand` 初始回调为空、显示“收起”且不显示“展开”，初始图与默认收起整图不同（为全文）；Click「收起」后 Frame：回调恰为 `[false]`，恢复“展开”按钮，整图与默认收起整图 bytes.Equal；再 Click「展开」：回调 `[false true]`，整图回到初始全文图的保存副本。
- 连续 `DefaultExpanded(true)→false` 整图等于默认收起图、`false→true` 等于全文图；`OnExpand` 两次传参时前一个回调未被调用、后一个收到 `[true]`。无 Expandable 时 false 与默认整图一致，true 与收起整图不同且无“展开/收起”按钮，证明全文分支独立于按钮。新测与既有 `TestEllipsisExpand` PASS，formal `1.399s`（`.audit/r200-ellipsis-expand-formal.log`）。
- 完整 `go test ./ant-mobile -count=1 -timeout 300s` PASS24.358s；`go test ./samples/mobile -count=1 -timeout 300s` PASS2.192s；gofmt、`git diff --check`、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues 全过；`ant-mobile` apidiff 完整日志只有 Compatible changes（本轮 `EllipsisDefaultExpanded: added`、`EllipsisOnExpand: added`，另含前轮未入基线项）、无 Incompatible；`TestSamplesCoverExportedAPI` PASS5.965s。golden 桌面1556/移动16不变，无 r200 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant21.458s、ant-mobile38.858s、samples48.366s、samples/mobile7.617s、docs/tutorial69.441s、habit-mobile19.822s、gallery8.291s、gallery-mobile2.875s、tools/docsite21.697s，其它包均ok）；第二次最终全仓全绿（ant24.963s、ant-mobile40.250s、samples49.558s、samples/mobile4.432s、docs/tutorial75.036s、habit-mobile14.540s、gallery6.298s、gallery-mobile2.508s、tools/docsite23.383s，其它包均ok）。

### 208.4 边界

- 只新增 `EllipsisDefaultExpanded(bool)` 与 `EllipsisOnExpand(func(expanded bool))`；不收上游事件 info、不实现 stopPropagationForActionButtons、direction=start/middle、onContentClick 事件参数或上游 expandText/collapseText 独立显隐规则。保持本地单切换按钮+Locale 文案；onExpand 仅在用户点该按钮后同步调用一次，初始化、点正文或内部信号变化不触发。展开态仍是内部信号，不接受外部受控状态，只提供初始值与回调；运行时改默认值需重建。
- `DefaultExpanded(true)` 且 `Expandable(false)` 会全文且无收起入口（对应上游 expanded 状态独立于按钮）；是否应提供限制由调用方决定。未测短文本无省略、Rows1/其它行数/0、其它长中英文/表情/空白/窄屏、按钮快速连点与回调内重入/panic、回调内改 UI 信号、Dark/Compact/HighContrast/自定义主题/RTL/ReduceMotion/DPR、键盘/读屏或动态主题切换。无新截图/golden；像素/文案实证仅 Light390×160 默认字体长中文一项、Rows2+Expandable、Locales 默认中文。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 209. Round 201：ant-mobile Image 补齐 fit=none（新常量 ImageFitNone 映射 MyGo ui.NaturalSize；固有尺寸居中裁切；默认 Fill 与其它 fit 不改）（2026-12-27，goal round 201）

### 209.1 对照、真实发现

- antd-mobile 5.43.0 `image/image.d.ts` 的 `fit?: 'contain'|'cover'|'fill'|'none'|'scale-down'`；`image.js:12` 默认 `fit:'fill'`，`:66` 透传 `objectFit:props.fit`；`image.css:1-12` 外层 `.adm-image` overflow hidden，内层 img width/height 100%。CSS `object-fit:none` 即不缩放、按固有尺寸在内容盒居中并裁切超出部分。
- 本轮前本地 `ant-mobile/image.go` 的 `ImageFitKind` 只有 contain/fill/cover/scale-down 四值，switch 没有 none 入口。MyGo beta.14 `ui/image.go:285-286` 已提供 `NaturalSize`（“shows the image at its own size, centered and cropped”），`fitIn` 对它保持 scale1 后居中；故可在本地直接映射，无需改 MyGo 或自绘/重算尺寸。

### 209.2 实现

- `ant-mobile/image.go:27-28` 新增导出常量 `ImageFitNone ImageFitKind = "none"`；`:93-94` 在 `Image` 的 fit switch 中新增 `case ImageFitNone: fit = ui.NaturalSize`。既有 Fill/Contain/Cover/ScaleDown 分支、默认空值回落 FillBox、宽/高/圆角/占位/点击/aria/内联 SVG 与 netimage 路径均不改；此常量只用于既有 `ImageFit(ImageFitNone)`，不新增独立 Option。
- 示例 `samples/mobile/demos_more.go:340-341` ImageDemo 的240×120内联SVG/160×80容器在 Cover 前多传 `ImageFit(ImageFitNone)`，后传 Cover 生效，覆盖新常量且保留原示例像素。

### 209.3 验证

- 新增 `ant-mobile/uiux_image_fit_none_test.go:11 TestUIUXMobileImageFitNone`：Light、40×100盒、`ImageAriaLabel("裁切图")`、80×40四色带内联SVG（每条10px 红/绿/蓝/黄）。None 图 Rect 仍40×100；x20像素 y35 红、y45 绿、y55 蓝、y65 黄；横向 x0..39 同色铺满，固有80宽居中裁切；上下 y15/y85 与空背景逐点一致，固有40高居中（上下各30留白），未放大到100高。
- None 整图与直接 `ui.ParseSVG` 后 `ui.Image(parsed).Fit(ui.NaturalSize).Style(Width40,Height100)` 期望逐字节相等；`string(ImageFitNone)="none"`。同盒对照 Fill/Contain/Cover/ScaleDown 四张图均与 None bytes 不等，确认不是沿用旧模式；先 ImageFitNone 后 ImageFitCover 的整图等于 Cover（示例后传路径）。
- 新测与既有 `TestImage`、`TestImageInlineSVGOffline` PASS，formal `0.984s`（`.audit/r201-image-fit-none-formal.log`）；也跑既有 Image/ImageViewer/ImageUploader 全组 PASS1.053s（`.audit/r201-image-existing.log`）。完整 `go test ./ant-mobile -count=1 -timeout 300s` PASS20.405s；`go test ./samples/mobile -count=1 -timeout 300s` PASS2.496s；gofmt、`git diff --check`、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues 全过；`ant-mobile` apidiff 完整日志只有 Compatible changes（本轮 `ImageFitNone: added`，另含前轮未入基线项）、无 Incompatible；`TestSamplesCoverExportedAPI` PASS5.736s。golden 桌面1556/移动16不变，无 r201 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant26.079s、ant-mobile41.307s、samples51.000s、samples/mobile5.354s、docs/tutorial72.821s、habit-mobile22.546s、gallery11.155s、gallery-mobile4.864s、tools/docsite24.394s，其它包均ok）；第二次最终全仓全绿（ant27.854s、ant-mobile48.382s、samples55.105s、samples/mobile4.110s、docs/tutorial77.734s、habit-mobile16.968s、gallery7.511s、gallery-mobile3.852s、tools/docsite25.167s，其它包均ok）。

### 209.4 边界

- 只补 `ImageFitNone` 枚举与到现有 `ui.NaturalSize` 的映射；不等同于实现任意 CSS object-position/object-fit 属性或新尺寸/裁剪选项，也不改 MyGo。未补 Image 的 lazy/draggable/onError/onLoad/onContainerClick、自行解析失败处理或 placeholder 节点定制。
- 像素实证只覆盖 Light、默认主题字体的离线内联SVG 80×40→40×100盒、无圆角/无占位/无点击，一图四色带；未测固有尺寸小于盒（两侧留白）、两轴都超出、非整数/DPR、位图/PNG/远端 netimage 异步加载、placeholder/加载失败、动态改src/尺寸、ImageFit(未知值)、与 Radius/OnClick/Aria 组合、Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR、动态重建。无新截图/golden；旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 210. Round 202：ant-mobile Switch 补齐 onChange(checked) 回调值形态（新 Option SwitchOnChangeValue(func(checked bool))；与无参 SwitchOnChange(func()) 后传者生效；初始/程序化/守卫不回调）（2026-12-27，goal round 202）

### 210.1 对照、真实发现

- antd-mobile 5.43.0 `switch/switch.d.ts` 的 `onChange?: (checked:boolean)=>void|Promise<void>`、`beforeChange?: (val:boolean)=>Promise<void>`；`switch.js:21-25` 将 value checked/defaultChecked 与 `onChange:props.onChange` 交 `usePropsValue`，`:28` 对 disabled/loading/changing 提前返回，`:31-52` 取反 nextChecked、可选 await beforeChange、setChecked(nextChecked) 并处理 Promise 结果。`onChange` 因而直接拿到新 bool。
- 本轮前本地 `ant-mobile/switch.go` 只有 `SwitchOnChange(func())`；点击先 `on.Set(!on.Get())`，回调无参数，调用方只能事后读 `*ui.Signal[bool]`。信号虽然持有新值，但回调不能直接取得 checked，缺少与上游一致的值回调形态；旧无参回调不可直接改签名，需新增 Option。

### 210.2 实现

- `ant-mobile/switch.go:25` `switchConfig` 增 `onChangeValue func(checked bool)`；`:39-40` 旧 `SwitchOnChange(fn func())` 写 onChange 并清空 onChangeValue；`:47-48` 新 `SwitchOnChangeValue(fn func(checked bool))` 写 onChangeValue 并清空 onChange。两者是同一回调槽的两种值形态，同设时后传者生效；后传 nil 清除此前回调，但不改切换。
- `:244-248` 点击先 `next := !on.Get()`、`on.Set(next)`，再在 onChangeValue 非 nil 时以 next 调用，否则走旧无参回调。仍由原有 disabled/loading guard 前置拦截；初始状态、程序化信号赋值不调用。视觉规格、200ms 动画、disabled/loading 40%与转圈、check 语义、读屏文案、Locale、原 SwitchOnChange 签名均不改。示例 `samples/mobile/demos_more.go:529` SwitchCheck 的 Switch 显式传 `SwitchOnChangeValue(nil)`，覆盖新导出且默认画面不变。

### 210.3 验证

- 新增 `ant-mobile/uiux_switch_change_value_test.go:12 TestUIUXMobileSwitchOnChangeValue`：Light100×60、默认 false/中文 Locale。`SwitchOnChangeValue(nil)` 初始整图与未传回调 bytes.Equal；初始 false 与程序化 `on.Set(true)`→`on.Set(false)` 均无回调。
- 新回调首次 Click 后信号 true、收到 `[true]`；Advance250ms/Frame 后第二次 Click 信号 false、收到 `[true,false]`；回调内读到的 `on.Get()` 序列同为 `[true,false]`，证明先 Set 后回调。disabled 与 loading 两个守卫点击后信号仍 false、回调为空。旧 SwitchOnChange 后传新 Value：仅新回调收到 `[true,false]`、旧计数0；新 Value 后传旧无参回调：旧计数2、新回调空；旧回调后传 `SwitchOnChangeValue(nil)`：仍切换 true、旧计数0（nil 清除）。
- 新测与既有 `TestSwitchCheckedText`/`TestSwitchToggle`/`TestSwitchLoading`/`TestSwitchNilSignal` PASS，formal `1.292s`（`.audit/r202-switch-change-value-formal.log`）；既有 Switch 名称全组 PASS1.272s（`.audit/r202-switch-existing.log`）。完整 `go test ./ant-mobile -count=1 -timeout 300s` PASS24.244s；`go test ./samples/mobile -count=1 -timeout 300s` PASS2.668s；gofmt、`git diff --check`、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues 全过；`ant-mobile` apidiff 完整日志只有 Compatible changes（本轮 `SwitchOnChangeValue: added`，另含前轮未入基线项）、无 Incompatible；`TestSamplesCoverExportedAPI` PASS7.264s。golden 桌面1556/移动16不变，无 r202 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant23.044s、ant-mobile38.853s、samples56.468s、samples/mobile7.016s、docs/tutorial77.382s、habit-mobile13.325s、gallery12.854s、gallery-mobile8.810s、tools/docsite32.541s，其它包均ok）；第二次最终全仓全绿（ant31.568s、ant-mobile46.629s、samples58.150s、samples/mobile7.453s、docs/tutorial86.246s、habit-mobile31.209s、gallery8.673s、gallery-mobile3.023s、tools/docsite49.322s，其它包均ok）。

### 210.4 边界

- 只新增同步 bool 值回调 Option，不改旧 `SwitchOnChange(func())`，不收上游事件对象、不等待/接受 Promise 返回值，不实现 `beforeChange(nextChecked)` 异步门禁及 changing 互斥、受控 checked/defaultChecked props（仍用必填 *ui.Signal[bool]）或 loading 延迟。新旧回调同槽，不并存；后传覆盖规则与 nil 清除前回调是新值形态的明确语义，依赖旧回调的现有调用不传新项则完全不变。
- 回调仅用户点击后同步一次，在信号 Set 之后；初始、程序化 Set、disabled/loading guard 不触发。未测初始 true、回调内再次 Set/触发点击的重入与 panic、正在200ms动画中快速连点、回调返回/异步行为、nil 与两回调更多交错、Locale 切英文、Dark/Compact/HighContrast/自定义主题/RTL/ReduceMotion/DPR、键盘/Space 与读屏、动态重建换回调。无新截图/golden；像素只验证 nil 新项初始与默认整图相同，Light100×60初始false默认中文。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 211. Round 203：ant-mobile NavBar 补齐自定义返回图标（新 Option NavBarBackIcon(svg string)；空串回落 IconLeftOutline；保留24×24/Text色/返回文字与 OnBack）（2026-12-27，goal round 203）

### 211.1 对照、真实发现

- antd-mobile 5.43.0 `nav-bar/nav-bar.d.ts` 的 `backIcon?: boolean|ReactNode`、`backArrow?: boolean|ReactNode`；`nav-bar.js:8` 默认返回图标为 `LeftOutline`，`:19` 取组件配置或默认，`:20` 用 mergeProp 合并默认/配置/backArrow/backIcon，`:29-32` 真值时以 `.adm-nav-bar-back-arrow` span 渲染再放 aria-hidden 的返回文字；`nav-bar.css:28-31` 该图标字号24、margin-right4。
- 本轮前本地 `ant-mobile/navbar.go:111-115` 的24×24返回槽固定 `Icon(IconLeftOutline, IconColor(tok.Text), IconSizeDIP(24))`，NavBarOption 只能切 Back(bool)、BackText、Left/Right/OnBack/SafeAreaTop，不能替换图标，属于可见配置缺口。默认24px/Text色/槽位与返回文字/点击路径已验收，不本轮改动。

### 211.2 实现

- `ant-mobile/navbar.go:19` `navBarConfig` 增 `backIcon string`；`:37` 新 Option `NavBarBackIcon(svg string)` 仅写该字段、后传生效；`:111-115` 渲染取 `icon := cfg.backIcon`，空串回落 `IconLeftOutline`，否则传给既有 `Icon(icon, IconColor(tok.Text), IconSizeDIP(24))`。
- 只替换固定槽图形：24×24盒/Align Center/MarginEnd4、Text 色、IconSizeDIP(24)、返回按钮 Padding/点击/OnBack/默认朗读名、可选 BackText 与间距、标题/左右区/SafeArea 均不改；未开 `NavBarBack(true)` 时不渲染返回按钮或图标。不收 bool/任意 Element/函数，不提供独立隐藏箭头开关。示例 `samples/mobile/demos_more.go:394` NavBarDemo 在 Back(true) 后显式传 `NavBarBackIcon("")`，覆盖新导出且默认视觉不变。

### 211.3 验证

- 新增 `ant-mobile/uiux_navbar_back_icon_test.go:10 TestUIUXMobileNavBarBackIcon`：Light390×60、默认字体、标题「订单详情」、`NavBarBack(true)`+`NavBarBackText("返回")`。不传与 `NavBarBackIcon("")` 整图 bytes.Equal。
- `NavBarBackIcon(IconRightOutline)` 与默认整图不同、标题 Rect 与“返回” Rect 完全相等；全图扫描所有差异 x12..39、y<45（临时探针140像素，bbox18,13–29,32），只动左返回箭头槽。Click「返回」后 OnBack 恰触发1次；先自定义再空串恢复默认整图，先空串再自定义与直接自定义整图一致；只传自定义项、不开 Back 时与无返回栏整图相同且 Find 不到返回按钮。
- 新测与既有 `TestA11yNavBarBackKeyboard`/`TestA11yNavBarBackDefaultName`/`TestNavBarContent`/`TestNavBarBack` PASS，formal `1.235s`（`.audit/r203-navbar-back-icon-formal.log`）。完整 `go test ./ant-mobile -count=1 -timeout 300s` PASS27.868s；`go test ./samples/mobile -count=1 -timeout 300s` PASS2.367s；gofmt、`git diff --check`、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues 全过；`ant-mobile` apidiff 完整日志只有 Compatible changes（本轮 `NavBarBackIcon: added`，另含前轮未入基线项）、无 Incompatible；`TestSamplesCoverExportedAPI` PASS5.451s。golden 桌面1556/移动16不变，无 r203 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant25.518s、ant-mobile41.308s、samples52.195s、samples/mobile3.578s、docs/tutorial70.016s、habit-mobile19.337s、gallery13.568s、gallery-mobile5.481s、tools/docsite25.980s，其它包均ok）；第二次最终全仓全绿（ant28.012s、ant-mobile44.790s、samples54.356s、samples/mobile4.837s、docs/tutorial71.220s、habit-mobile19.633s、gallery9.452s、gallery-mobile3.599s、tools/docsite26.010s，其它包均ok）。

### 211.4 边界

- 只新增全局 NavBar 的 `NavBarBackIcon(svg string)`，只收 SVG 源码字符串；不收 boolean/ReactNode/任意 Element，不实现隐藏箭头（空串是回落默认不是隐藏）、独立 backArrow/backIcon 两种 prop 优先级、全局 ConfigProvider/每项合并；不加入函数形态。自定义仍强制24×24槽、Text色、IconSizeDIP(24)、MarginEnd4与既有返回文案/点击/aria，不提供颜色/尺寸/间距/图标动画开关；不改标题/左右区/SafeArea。
- 未测 Dark/Compact/HighContrast/自定义主题/RTL/ReduceMotion/DPR、窄屏/长标题/长BackText、无BackText时自定义图标与默认朗读名组合、不同 Left/Right 内容/SafeArea、自定义图标键盘激活（默认图已有既有A11y）、无 disabled 属性、动态重建换 Option、任意/畸形SVG解析、其它图标/函数。无新截图/golden；像素/几何/点击仅 Light390×60 默认字体、标题订单详情、返回文案「返回」、IconRightOutline 一项。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 212. Round 204：ant-mobile Collapse 补齐每项自定义箭头（CollapseItem.ArrowIcon string；非空覆盖组级 CollapseArrowIcon，空串沿用组级/默认；保留槽/色/旋转/禁用淡化）（2026-12-27，goal round 204）

### 212.1 对照、真实发现

- antd-mobile 5.43.0 `collapse/collapse.d.ts` 的 CollapsePanelProps 有 `arrow?: ReactNode|((active:boolean)=>ReactNode)` 与同型 `arrowIcon`（CollapseProps 组级也有）；`collapse.js:162` 调用 `mergeProp(DownOutline, mergedProps.arrow, mergedProps.arrowIcon, panel.props.arrow, panel.props.arrowIcon)`。`utils/with-default-props.js:19-25` 的 mergeProp 从参数末尾向前找第一个非 undefined：项级 arrowIcon 最高，其次项级 arrow、组级 arrowIcon、组级 arrow，最后默认 DownOutline。
- Round199 只补了组级 `CollapseArrowIcon(svg string)`，本地 CollapseItem 仍只有 Title/Content/Disabled；不能给不同面板设置不同箭头，属于项级配置缺口。该项级字符串形态与上游 ReactNode/函数仍有类型边界，不能冒充函数形态已移植。

### 212.2 实现

- `ant-mobile/collapse.go:24-26` `CollapseItem` 末尾新增导出字段 `ArrowIcon string`（零值空串表示未设）；`:144-151` 箭头选择顺序改为 `item.ArrowIcon` 非空优先，否则 `cfg.arrowIcon`，仍为空则 `IconDownOutline`。即项级非空字符串覆盖组级字符串，空串沿用组级，再回落默认；未新增函数 Option。
- 仍只替换既有箭头槽里的图形：19×19盒、Shrink0/MarginStart4、Light 色、IconSizeDIP(19)、禁用0.4、-180° Rotate/300ms ease Pose、标题/正文/高度/点击/OnChange/aria 全沿用。示例 `samples/mobile/demos_more.go:265` CollapseDemo 初始 active=0 的第一项显式 `ArrowIcon: IconDownOutline`（与默认同图）覆盖新字段且视觉不变。

### 212.3 验证

- 新增 `ant-mobile/uiux_collapse_item_arrow_icon_test.go:12 TestUIUXMobileCollapseItemArrowIcon`：Light390×200、Column Width Fill、标题「高级」等、active=-1。单项 `ArrowIcon:IconUpOutline` 与默认图不同、标题 Rect 相等，像素改动仅右端箭头区 x>=330,y<43（探针93像素，bbox360,20–376,29）。
- 项级空串+组级 Up 整图等于项级 Up 无组级图；项级 Right+组级 Up 整图等于纯项级 Right 图，证明空串继承组级、非空覆盖组级。两项组级 Up 时仅第二项 ArrowIcon Right：第二项标题 Rect 不变，差异只落第二项标题行垂直范围与右端 x>=330（探针81像素，bbox360,68–376,84），第一项保持不变。
- 项级 Right 单项静止 `uiuxCollapseArrowScan` tipDelta>1；Click「高级」active=0，逐16ms Frame 旋转动画启动并停稳，终态 tipDelta<-1，证明项级自定义图仍套既有 -180°/300ms 路径。新测与既有 Collapse 五测 PASS，formal `1.383s`（`.audit/r204-collapse-item-arrow-formal.log`）。
- 完整 `go test ./ant-mobile -count=1 -timeout 300s` PASS14.077s；`go test ./samples/mobile -count=1 -timeout 300s` PASS1.863s；gofmt、`git diff --check`、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues 全过；`ant-mobile` apidiff 完整日志只有 Compatible changes（本轮 `CollapseItem.ArrowIcon: added`，另含前轮未入基线项）、无 Incompatible；`TestSamplesCoverExportedAPI` PASS5.722s。golden 桌面1556/移动16不变，无 r204 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant24.060s、ant-mobile36.510s、samples48.187s、samples/mobile3.125s、docs/tutorial70.037s、habit-mobile12.226s、gallery15.297s、gallery-mobile4.608s、tools/docsite24.760s，其它包均ok）；第二次最终全仓全绿（ant29.336s、ant-mobile44.337s、samples50.649s、samples/mobile7.244s、docs/tutorial72.013s、habit-mobile11.766s、gallery12.013s、gallery-mobile3.321s、tools/docsite30.589s，其它包均ok）。

### 212.4 边界

- 只给 CollapseItem 新增 `ArrowIcon string` 字段，不收 `func(active bool) ui.Element`/任意 Element/ReactNode/图片 URL，不提供每项独立 `arrow` 与 `arrowIcon` 两种 prop，不接收 nil/undefined 区分；空串作为未设，因此不能用空串覆盖掉组级箭头为隐藏/默认。项级字符串非空覆盖组级字符串，不实现上游 ReactNode/函数形态，也不新增颜色/尺寸/禁用淡化/旋转/动画开关；仍固定19×19/Light/禁用0.4/自动 -180°300ms。
- 该新增导出字段被 apidiff 判 Compatible（原结构仍可比）；本仓所有 CollapseItem 字面量均 keyed。Go 源兼容上外部若有未命名/位置字面量需补上新字段，建议 keyed。未测 Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR、disabled+自定义箭头的淡化像素、多于2项/长标题/窄屏、组级与项级边界更多交错、初始 active=0 展开态自定义箭头（仅测 -1→点击展开）、收起过程自定义图中间帧方向（组级已在§207）、运行时变更 ArrowIcon 需重建、畸形/任意SVG、键盘/读屏对自定义图、动态 Option。无新截图/golden；像素/几何仅 Light390×200 默认字体、UpOutline/RightOutline 父子组合与两项。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 213. Round 205：ant-mobile Steps 补齐每步自定义节点图标（新字段 Step.Icon string；空串保留8px圆点；非空18×18沿用 wait/process/finish/error 状态色与水平/纵向布局）（2026-12-27，goal round 205）

### 213.1 对照、真实发现

- antd-mobile 5.43.0 `steps/step.d.ts` 的 StepProps 有 `icon?: ReactNode`（另有 title/description/status）；`steps/steps.js` 定义 defaultIcon 为 `span.adm-step-icon-dot`，并按 index/current 与子项 status 决定默认 wait/finish/process；`icon = childProps.icon ?? defaultIcon` 后传入 Step，所以自定义 icon 直接替换圆点。`step.js` 把 icon 放进 indicator 的 `adm-step-icon-container`。
- `steps/steps.css`：icon-container 颜色 `var(--icon-color)`，wait Border、process/finish Primary、error Danger（`:27-49`）；`.adm-steps` 默认 `--icon-size:18px`（`:55`），水平容器图标居中（`:78-82`），纵向上距为 `title-font-size*1.5/2` 居中对齐（`:114-118`）。本轮前本地 Step 只有 Title/Description/Status，横向/纵向 indicator 均固定8px圆点，不能设置每步图标，属于可见配置缺口。

### 213.2 实现

- `ant-mobile/steps.go:23-25` `Step` 末尾新增导出字段 `Icon string`（零值空串未设）。横向 `:120-129` 非空时在 indicator 中心放绝对定位18×18图标盒（Left50%、Top3、TranslatePercent(-50,0)、Align/Justify Center），内绘 `Icon(items[idx].Icon, IconColor(dotColor), IconSizeDIP(18))`；空串保留原 `:131-141` 的8px圆点（Top8/Radius4）。
- 纵向 `:257-266` 非空时用相同18×18盒（Left dip12、Top `dip9_75-dip18/2`=0.75、TranslatePercent(-50,0)）替换原顶部5.75px的8px圆点。`dotColor` 仍由既有状态计算（wait Border、process/finish Primary、error Danger），故自定义图标沿用状态色；状态线/标题色、Steps 的 current 信号/OnChange/读屏/水平纵向间距/圆点/描述均不改。示例 `samples/mobile/demos_official.go:318` StepsOfficial 第一步显式 `Icon:""` 覆盖新字段、默认圆点视觉不变。

### 213.3 验证

- 新增 `ant-mobile/uiux_steps_icon_test.go:11 TestUIUXMobileStepIcon`：Light390×240、current=1、四步「已完成/进行中/待处理/出错了」（末项 Status error）。默认零值 Step.Icon 与显式空串两方向整图 bytes.Equal；全设 `IconCheckCircleFill` 后两方向整图均不同，各步标题 Rect 相等。
- 所有差异像素仅落各自 indicator 区域：水平在各标题中心 x±12 且 y<标题顶部，四步差异223/222/203/231（实心 probe）；纵向 x16..39 且各标题行 y±12，四步差异223/225/206/231。探针总体水平879像素 bbox40,11–349,28、纵向885像素 bbox19,9–36,156（`.audit/r205-steps-icon-probe.log`）。
- 区域精确色断言：finish/process 含 Primary 像素、wait 含 Border 像素、error 含 Danger 像素且无 Primary；非 error indicator 不含 Danger。整个截图的精确主题色像素计数也从默认圆点增加（水平 primary227→459、border219→331、danger111→227；纵向 primary175→403、border111→220、danger112→228），证明图标替换且继承既有状态色。
- 新测与既有 `TestA11yStepsOnChange`/`TestSteps`/`TestStepsNilSignal` PASS，formal `1.083s`（`.audit/r205-steps-icon-formal.log`）。完整 `go test ./ant-mobile -count=1 -timeout 300s` PASS19.949s；`go test ./samples/mobile -count=1 -timeout 300s` PASS2.077s；gofmt、`git diff --check`、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues 全过；`ant-mobile` apidiff 完整日志只有 Compatible changes（本轮 `Step.Icon: added`，另含前轮未入基线项）、无 Incompatible；`TestSamplesCoverExportedAPI` PASS5.734s。golden 桌面1556/移动16不变，无 r205 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant21.890s、ant-mobile40.331s、samples50.104s、samples/mobile4.889s、docs/tutorial71.220s、habit-mobile14.301s、gallery9.082s、gallery-mobile5.291s、tools/docsite16.741s，其它包均ok）；第二次最终全仓全绿（ant30.843s、ant-mobile45.537s、samples55.826s、samples/mobile6.213s、docs/tutorial70.723s、habit-mobile14.521s、gallery9.338s、gallery-mobile2.805s、tools/docsite25.577s，其它包均ok）。

### 213.4 边界

- 只新增 `Step.Icon string`（不是 Option/函数），只收 SVG 源码常量/可解析字符串，不收任意 ReactNode/Element/函数/图片 URL；非空替换圆点，空串是回落默认8px圆点，不能隐藏节点。仍固定18×18槽、水平Top3/纵向Top0.75、IconSizeDIP(18)、颜色沿现有状态 dotColor，不提供 icon-size/indicator-margin-right/CSS 变量、颜色/尺寸/形状/动画开关；不改变状态线/标题/描述/current 信号/OnChange/读屏/布局；`Icon` 对无效 SVG 的现有回退文本不属上游 ReactNode 语义。
- 新增导出字段被 apidiff 判 Compatible（Step 仍可比）；本仓 Steps 字面量均 keyed。Go 源兼容上外部未命名/位置字面量需补新字段，建议 keyed。未测 Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR、混合部分步骤有图标部分默认、显式 Status wait/finish/process 与自定义图标组合（本轮只测 index 推导的 finish/process/wait + 显式 error）、超过4步/长标题/描述/窄屏、运行时 current 改变后自定义图标颜色更新、click/OnChange 与自定义图标、键盘/读屏/自定义无效 SVG/其它图标/垂直有描述时的对齐。无新截图/golden；像素/颜色仅 Light390×240 默认字体、cur=1、四步、IconCheckCircleFill 与空串两方向。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 214. Round 206：ant-mobile Mask 补齐自定义遮罩颜色（新 Option MaskColor(s.Color)；默认黑；颜色 alpha×MaskOpacity；保留覆盖/点击/回调）（2026-12-27，goal round 206）

### 214.1 对照、真实发现

- antd-mobile 5.43.0 `mask/mask.d.ts` 的 `color?: 'white'|'black'|(string & {})`、`opacity?: 'default'|'thin'|'thick'|number`；`mask.js:12-16` opacityRecord default .55、thin .35、thick .75；`:17-20` colorRecord black `0,0,0`、white `255,255,255`；`:21-30` defaultProps color black/opacity default；`:38-43` background useMemo 用 opacityRecord[p.opacity]??p.opacity，colorRecord 命中则 `rgba(rgb, opacity)`，否则原样 props.color。
- 本轮前本地 `ant-mobile/mask.go` 仅 MaskOpacity/MaskOnClick，Draw 固定 `p.Fill(r, overlayBlack(op), 0)`，无法做白/品牌/语义色遮罩。数值 `MaskOpacity` 已能表达 default/thin/thick（.55/.35/.75），缺的是颜色入口。默认黑55%与点击拦截是既有验收外观，本轮不改。

### 214.2 实现

- `ant-mobile/mask.go:19` `maskConfig` 增 `color s.Color`（零值未设=默认黑）；`:31` 新 Option `MaskColor(color s.Color)` 只写字段、后传生效。`:61-63` 绘制仍先取 `overlayBlack(op)`，若 cfg.color 非零值则改 `cfg.color.Alpha(op)`；MyGo `Color.Alpha` 为乘现有 alpha，故颜色自身 alpha 会与 MaskOpacity（默认 .55）相乘，显式 MaskOpacity(0) 仍全透明。
- 默认未传色/传零值仍走原黑遮罩；覆盖范围、点击拦截、MaskOnClick、opacitySet/默认值逻辑、其它组件使用的 Mask 均不改。示例 `samples/mobile/demos_extra.go:1053` MaskDemo 显式传 `MaskColor(s.RGB(0,0,0))`，与默认黑同图。

### 214.3 验证

- 新增 `ant-mobile/uiux_mask_color_test.go:11 TestUIUXMobileMaskColor`：200×200、默认白底 ui.Overlay + Mask。默认、显式 `MaskColor(s.RGB(0,0,0))`、`MaskColor(s.Color{})` 整图 bytes.Equal；先红后黑整图等于显式黑（后传生效）。
- `MaskColor(s.RGB(255,0,0))` 中心 R≥240 且高于默认黑 R+100，同时 G/B 与默认黑遮罩逐通道差≤1，证明同透明度下确实换色。`MaskColor(s.RGBA(255,0,0,.5))` 中心 R≥240、G 高于默认黑 G+40，G/B 与 `MaskOpacity(0.275)` 黑参考差≤1：自带 alpha .5 × 默认 opacity .55 的衰减等效 .275。
- `MaskColor(红)+MaskOpacity(0.2)` 的 R≥240、高于0.2黑遮罩 R+30、G 与0.2黑差≤1；红+MaskOpacity(0) 整图与无色 MaskOpacity(0) bytes.Equal（仍全透明）。红遮罩+MaskOnClick 在(50,50) Press/Release 后 clicked=1，点击回调保留。
- 新测与既有 `TestMaskOpacityRoute`/`TestMaskOpacityZeroIsTransparent`/`TestMaskClick` PASS，formal `1.290s`（`.audit/r206-mask-color-formal.log`）；既有 Mask/Overlay 相关全组 PASS1.022s（`.audit/r206-mask-existing.log`）。完整 `go test ./ant-mobile -count=1 -timeout 300s` PASS23.048s；`go test ./samples/mobile -count=1 -timeout 300s` PASS1.915s；gofmt、`git diff --check`、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues 全过；`ant-mobile` apidiff 完整日志只有 Compatible changes（本轮 `MaskColor: added`，另含前轮未入基线项）、无 Incompatible；`TestSamplesCoverExportedAPI` PASS4.022s。golden 桌面1556/移动16不变，无 r206 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant26.320s、ant-mobile40.395s、samples47.126s、samples/mobile3.132s、docs/tutorial63.504s、habit-mobile17.551s、gallery13.511s、gallery-mobile2.377s、tools/docsite22.563s，其它包均ok）；第二次最终全仓全绿（ant25.417s、ant-mobile39.505s、samples52.223s、samples/mobile6.610s、docs/tutorial71.546s、habit-mobile19.469s、gallery10.393s、gallery-mobile8.097s、tools/docsite28.262s，其它包均ok）。

### 214.4 边界

- 只新增 `MaskColor(s.Color)`；不收任意 CSS 颜色字符串/渐变/滤镜（可用 s.Color 表示主题/固定色，白遮罩可传 s.RGB(255,255,255)，颜色 alpha 会乘 MaskOpacity），不新增 default/thin/thick 命名枚举 API（已有 MaskOpacity 数值可表达 .55/.35/.75），不改默认黑/覆盖范围/点击拦截/MaskOnClick/opacitySet 语义。Mask 仍是静态铺层；Mask 的 visible/入场退场/afterShow/afterClose/children/destroyOnClose 与 Popup/Dialog 的遮罩颜色集成均未在本轮新增。
- 未测 Dark/Compact/HighContrast/自定义主题 token/Palette 未解析色、RTL/RM/DPR、不同底色/图片背景上的混合色、白遮罩单独视觉、非整数透明度/极值 alpha、连续多色中间覆盖之外的组合、多个遮罩叠加、Popup/Dialog 内 MaskColor 使用、键盘/读屏（Mask 原本非按钮）。无新截图/golden；像素只覆盖默认白底200×200中心(50,50)的红/黑/半透明色与0.2/0.275/0参考、整图相等和一次指针点击。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 215. Round 207：ant-mobile Rate 补齐自定义 character 图形（新 Option RateIcon(svg string)；空串/无效SVG回落默认星；24×24居中、保留半星/颜色/300ms动效/交互）（2026-12-27，goal round 207）

### 215.1 对照、真实发现

- antd-mobile 5.43.0 `rate/rate.d.ts` 有 `character?: ReactNode`；`rate.js:11-14` 默认 count5、allowHalf false、`character:<Star/>`、defaultValue0；`:22-33` 每颗渲染 props.character；`rate.css` `.adm-rate-star` padding .125em、line-height/font-size24、inactive 色、transition all .3s，active 为黄色，`.adm-rate-star-half` width50% absolute left/top并padding-right0。也就是说 character 是独立于默认星形的可见自定义图形入口。
- 本轮前本地 `ant-mobile/numeric.go` 固定 `rateStarSVG`（42×40 原形星）、`rateStarSize=24`、`rateStarPad=3`、内容宽25.2、星盒31.2、半星layer宽15.6；选项只有 Count/AllowHalf/Clearable/Disabled/OnChange/AriaLabel，不能换图形，属于可见配置缺口。默认星形、颜色动画与半星管线已验收，不改。

### 215.2 实现

- `ant-mobile/numeric.go:38` `rateConfig` 增 `icon string`；`:63` 新 Option `RateIcon(svg string)`（对应 antd-mobile Rate character，本地只收SVG源码字符串）。`:116-122` opts后先取默认 `starSVG=parseSVG(rateStarSVG)`、`starImgW=rateStarImgW(25.2)`、`starPadX=3`；若 cfg.icon 非空且 `parseSVG(cfg.icon)` 成功则换为该SVG，并令内容宽 `rateStarSize=24`、水平pad `(rateStarBoxW-rateStarSize)/2=3.6`；空串或解析失败保留默认星。
- `:281-295` 半星layer仍宽15.6并左侧裁剪，用 `Padding(top3,right0,bottom3,left starPadX)`；整星layer `Padding(3, starPadX)`；`ui.Image(starSVG)`样式改 `Width(starImgW) × Height(24)`。默认 starPadX=3、starImgW=25.2，和原默认一致；自定义方形图标24×24水平居中于既有31.2星盒（左右各3.6、上下各3），半星裁剪在15.6处可见左侧3.6..15.6=12px，正好半图标。仍用选中 Yellow/未选 Border、Colors 300ms动画、原计数/半星裁剪/根156×30布局/点击/键盘/读屏；未加 inactiveIcon 或颜色/尺寸选项。示例 `samples/mobile/demos_official.go:560` 整星 Rate 加 `RateIcon("")` 覆盖且默认整图不变。

### 215.3 验证

- 新增 `ant-mobile/uiux_rate_icon_test.go:11 TestUIUXMobileRateIcon`：Light、200×60、Count5。默认 vs `RateIcon("")` 整图 bytes.Equal；`RateIcon("not svg")` 也整图等于默认（解析失败回落）。`RateIcon(IconHeartFill)` 与默认不同，临时探针差异1124像素 bbox3,3–152,26，全部落在既有5星156×30区（未扩布局）。
- int3 自定义图 exact Yellow 与 Border 像素均>0；int0 Yellow=0、Border=1230；int5 Yellow=1230、Border=0（探针精确色计数），证明选中/未选状态色沿用。RateFloat(2.5, AllowHalf, IconHeartFill) 第三颗左区 x66..78/y3..27 有 Yellow像素、右区 x79..90 有 Border且 Yellow=0（探针左Yellow123、右Border107）；证明半星裁剪与颜色层仍生效。
- 自定义 int0 Rate 在(7,15) ClickAt 后信号0→1，交互命中仍有效。新测+既有 `TestRateA11yKeyboard`/`TestRateIntAllowHalfNoPhantomOnChange`/`TestRateDefaultAriaLabelFromLocale`/`TestRate`/`TestRateHalf`/`TestUIUXMobileStateMotionActivation`（含Rate 300ms颜色动效）PASS，formal `0.384s`（`.audit/r207-rate-icon-formal.log`）。
- 完整 `go test ./ant-mobile -count=1 -timeout 300s` PASS24.883s；`go test ./samples/mobile -count=1 -timeout 300s` PASS2.283s；gofmt、`git diff --check`、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues 全过；`ant-mobile` apidiff 完整日志只有 Compatible changes（本轮 `RateIcon: added`，另含前轮未入基线项）、无 Incompatible；`TestSamplesCoverExportedAPI` PASS5.840s。golden 桌面1556/移动16不变，无 r207 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant29.399s、ant-mobile39.812s、samples54.004s、samples/mobile4.024s、docs/tutorial71.983s、habit-mobile19.409s、gallery13.545s、gallery-mobile8.180s、tools/docsite26.466s，其它包均ok）；第二次最终全仓全绿（ant24.929s、ant-mobile40.882s、samples45.118s、samples/mobile6.335s、docs/tutorial56.261s、habit-mobile12.491s、gallery9.073s、gallery-mobile3.064s、tools/docsite22.751s，其它包均ok）。

### 215.4 边界

- 只新增 `RateIcon(svg string)`；仅收SVG源码字符串（智能图标常量/方形图），不收任意 ReactNode/Element/文字/emoji/多元素 character，不提供 inactiveIcon 或单独颜色/尺寸/间距/CSS变量选项，也不补 readOnly 等其它上游 props（注：Round223 §231 已新增 `RateReadOnly(bool)`；此处 readOnly 边界仅指当轮）。空串/解析失败回落默认星；自定义图固定24×24内容、水平居中于既有31.2星盒，仍用状态色/半星裁剪/动画/点击/键盘与固定5星布局；非方形SVG的缩放未验证，不声称任意character宽高比。
- 未测 Dark/Compact/HighContrast/自定义主题/Yellow或Border token变化、RTL/RM/DPR、Count非5/0、整星与半星的更多分值组合、自定义图标动态切换（Option静态）、AllowHalf下自定义图点击/键盘/clearable以外的交互、自定义 disabled 像素、中间帧颜色、其它图标/多元素/非方形SVG/无效源码之外的解析异常。无新截图/golden；像素/颜色仅 Light200×60默认字体、5颗、IconHeartFill的0/3/5分与2.5半星、一次点击。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 216. Round 208：ant-mobile ProgressCircle 补齐 track-color 与 track-width（新 Option ProgressCircleTrackColor(s.Color) / ProgressCircleTrackWidthDIP(float32)；默认 Border/3；同一线宽调半径/弧；不改颜色动画信号）（2026-12-27，goal round 208）

### 216.1 对照、真实发现

- antd-mobile 5.43.0 `progress-circle/progress-circle.d.ts` 通过 NativeProps 公开 `--size`/`--track-width`/`--track-color`/`--fill-color`；`progress-circle.css:3-6` track-width 默认3px、size 50px、track-color 默认 `--adm-color-border`、fill-color 默认 primary；`:9` `--radius: calc(size/2 - track-width/2)`；`:19-21` track/fill stroke-width 都用 `--track-width`；`:28-33` track stroke=track-color、fill stroke=fill-color并保留 `.35s stroke-dashoffset`/圆头端点。
- 本轮前本地 ProgressCircle 只有 `ProgressCircleSizeDIP` 与 `ProgressCircleColor`；绘制固定 `stroke=3`、轨道固定 `tok.Border`，无法配置轨道色/线宽。轨道半径与 fill 弧本来就按 stroke 计算（`r.W/2-stroke/2`、`arcPath(inset stroke/2)`），缺的是公开入口。

### 216.2 实现

- `ant-mobile/progress.go:220-221` progressCircleConfig 增 `trackColor s.Color`、`trackWidthDIP float32`；`:234-236` 新 Option `ProgressCircleTrackColor(s.Color)`；`:239-242` 新 Option `ProgressCircleTrackWidthDIP(float32)`（裸 DIP，默认3）。`:253` 构造默认 `trackWidthDIP:3`；`:264` `stroke := cfg.trackWidthDIP` 替换常量3；`:284-288` 轨道色若零值回落 `tok.Border`，否则用 cfg.trackColor 画 `p.StrokePath(&track, stroke, trackColor)`。
- 同一个 stroke 同时用于 Circle 半径 `r.W/2-stroke/2`、fill 的 `arcPath(..., stroke/2, ...)` 与 `StrokePath` 宽度，所以线宽变化同步改变轨道与进度弧内外半径；选中色 cfg.color/默认 Primary、350ms ease 弧长动画、sanitizePercent、圆头端点、尺寸/线帽/信号语义/其它 ProgressBar 分支均不改。示例 `samples/mobile/demos.go:294` ProgressDemo 显式传 `ProgressCircleTrackColor(Light().Border)` 与 `ProgressCircleTrackWidthDIP(3)`，默认整图不变。

### 216.3 验证

- 新增 `ant-mobile/uiux_progress_circle_track_test.go:11 TestUIUXMobileProgressCircleTrackOptions`：Light、60×60、默认直径50。未传 vs 显式 `TrackColor(Light().Border)+TrackWidthDIP(3)` 整图 bytes.Equal；`TrackColor(s.Color{})` 也等于默认整图。默认图精确 Border 像素>0、无Red；红轨宽3则 Border=0、Red>0（探针 Border300/Red276）。
- 红色轨道线宽3→5：精确 Red 像素276→548，大于1.5倍；两宽度红像素 bbox 同为(1,1)-(48,48)，落在50×50环范围内。即外边界未扩，线宽通过半径调整向内加厚。50%时红轨+宽5+`ProgressCircleColor(blue)`：Red252/Blue310均>0且无 Border，轨道/填充两色与线宽共存。
- 新测与既有 `TestProgressCircle`/`TestProgressBar`/`TestUIUXMobileProgressBarRounded`/`TestUIUXMobileProgressBarTextFormat`/`TestUIUXMobileStateMotionActivation`（含 Progress 动效）PASS，formal `1.299s`（`.audit/r208-progresscircle-track-formal.log`）。完整 `go test ./ant-mobile -count=1 -timeout 300s` PASS23.781s；`go test ./samples/mobile -count=1 -timeout 300s` PASS3.431s；gofmt、`git diff --check`、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues 全过；`ant-mobile` apidiff 完整日志只有 Compatible changes（本轮 `ProgressCircleTrackColor: added`、`ProgressCircleTrackWidthDIP: added`，另含前轮未入基线项）、无 Incompatible；`TestSamplesCoverExportedAPI` PASS7.594s。golden 桌面1556/移动16不变，无 r208 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant21.176s、ant-mobile42.375s、samples43.844s、samples/mobile4.040s、docs/tutorial55.959s、habit-mobile11.342s、gallery9.196s、gallery-mobile4.154s、tools/docsite15.908s，其它包均ok）；第二次最终全仓全绿（ant26.307s、ant-mobile38.629s、samples45.485s、samples/mobile4.633s、docs/tutorial55.528s、habit-mobile16.031s、gallery9.891s、gallery-mobile4.293s、tools/docsite19.094s，其它包均ok）。

### 216.4 边界

- 只新增 `ProgressCircleTrackColor(s.Color)` 与 `ProgressCircleTrackWidthDIP(float32)`（不是任意 CSS 变量/字符串/百分比/响应式单位）；不加 `--fill-color` 新入口（已有 ProgressCircleColor）、不改变 SizeDIP/颜色/动画/信号或 3px 默认；传零色回落 Border。线宽为裸浮点 DIP，未对0/负值/大于半径/超过尺寸的线宽作保护或夹取；不提供虚线/条纹/渐变/额外进度文字。自定义线宽与尺寸组合的半径边界未验。
- 未测 Dark/Compact/HighContrast/自定义主题 token 变化、RTL/RM/DPR、透明轨道色、其它百分比/尺寸/线宽组合、350ms 动画中间帧在自定义线宽下的半径、动态重建、zero/negative/极大线宽、p100 圆头端点或 p0↔100 完整过渡；只测 Light60×60直径50、p0与p50、宽3/5、固定红/蓝、s.Color 零值、整图 equal与精确像素/bbox。无新截图/golden；旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 217. Round 209：ant-mobile Slider 补齐 ticks 刻度点（新 Option SliderTicks(bool)；默认 false 不变；7px 圆点按步长含端点、≤当前值 Primary 其余 FillContent；禁用淡化/交互不变）（2026-12-27，goal round 209）

### 217.1 对照、真实发现

- antd-mobile 5.43.0 `slider/slider.d.ts` 有 `ticks?: boolean`；`slider.js:14-19` 默认 min0/max100/step1/ticks false/range false/disabled false。`:77-89` pointList：有 marks 时取 marks 的键，否则 ticks 时从 min 开始每次加 step 直到 ≤max（含端点）；`:91-93` 注释并实现“显示了刻度点就只能移动到点上”；Ticks 收到 `lowerBound: sliderValue[0]`、`upperBound: sliderValue[1]`（`:178-183`），单值 Slider 的 sliderValue 为 `[min,value]`，所以激活点即 ≤当前值。`ticks.js` 位置 `abs(point-min)/range*100%`，激活判断 `point <= upperBound && point >= lowerBound`。
- `slider.css` `.adm-slider-ticks` 宽100%/高3px透明绝对定位；`.adm-slider-tick` top -2、宽高7px、margin-left -3px、FillContent、圆角50%，`.adm-slider-tick-active` 用 fill-color；禁用时 `.adm-slider-disabled .adm-slider-tick-active::after` 叠 rgba(255,255,255,0.6)。轨道/填充高3px、thumb 在上层。本轮前本地 `ant-mobile/numeric.go` Slider 只有 Range/Step/Disabled/OnChange/AriaLabel，自绘轨道/填充/手柄/阴影，没有刻度点入口。

### 217.2 实现

- `ant-mobile/numeric.go:329` sliderConfig 增 `ticks bool`；`:352` 新 Option `SliderTicks(b bool)`，默认 false（未传/显式 false 整图不变）。`:377-386` 构建期预计算 tick（value 原值 + pos 归一化位置）：仅当 cfg.ticks、hi>lo、step>0、lo/hi 有限时才生成；count=floor((hi-lo)/step+1e-9)，0≤count≤1000 时取 lo+i*step 共至多1001点；不满足条件不显示刻度，避免 step≤0 死循环与极大点数。局部计数的 +1e-9 容忍浮点步长误差。
- `ant-mobile/numeric.go:422-435` 在轨道/填充（含禁用白叠层）之后、thumb 之前绘制每个7×7圆点（圆角3.5），中心 x=x0+w*pos，y=trackY+trackH/2（对应 top:-2 的7px点与3px轨道中线对齐）。未激活 FillContent，`t.value <= value.Peek()` 激活为 Primary；disabled 且激活再叠 `pureWhite.Alpha(0.6)`，与既有 fill 禁用层一致。不改轨道/填充/手柄直径或阴影、12×12 thumb icon、`ui.SliderBase` 的 Step 吸附/拖动/键盘/读屏/信号；本地本来按正 Step 吸附，所以 ticks 只增加可见点，交互语义不变。示例 `samples/mobile/demos_official.go:511` SliderOfficial 显式加 `SliderTicks(false)` 覆盖导出且默认画面不变。

### 217.3 实测与验证

- `ant-mobile/uiux_slider_ticks_test.go:11 TestUIUXMobileSliderTicks`（Light、300×60、SliderRange(0,20)、SliderStep(5)、AriaLabel("刻度滑块")）：未传与 `SliderTicks(false)` 整图 `bytes.Equal`；`SliderTicks(true)` 与默认不同（探针差异121像素，非白bbox (14,1)-(285,32) 仍为原手柄范围）。
- 刻度中心 x=14/82/150/218/286、y=12 位于3px轨道之外。值10：刻度0/5（14,12）/（82,12）为精确 Primary(22,119,255)，刻度15/20（218,12）/（286,12）为精确 FillContent(245,245,245)；值0仅刻度0 Primary且刻度5 FillContent；值20刻度5/15/20均 Primary。值10的刻度10在thumb之下（thumb x136..164）未单独断言。
- 禁用值10：全图精确 Primary 像素数0；激活刻度中心（82,12）实测 `{162,201,255}` 提亮，未激活刻度（218,12）仍 FillContent。
- 交互：ClickAt(250,18) 后信号10→15，刻度15中心变 Primary、刻度20仍 FillContent；Focus("刻度滑块") 后 KeyHome →0，刻度5回 FillContent；KeyRight →5，刻度5变 Primary、刻度15仍 FillContent，说明刻度随值更新且点击/键盘/信号未改。
- 新测与既有 `TestSliderA11yKeyboard`/`TestSliderStepper`/`TestSliderNilSignal` PASS `1.222s`（`.audit/r209-slider-ticks-formal.log`）；完整 ant-mobile `18.135s` PASS、samples/mobile `2.864s` PASS；gofmt、diff-check、vet、internal check、lint **0 issues**；apidiff 完整日志只有 Compatible changes（本轮 `SliderTicks: added`，另含前轮未入基线项）、**无 Incompatible**；docsite 覆盖 `4.638s` PASS。golden 桌面1556/移动16不变，无 r209 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant27.660s、ant-mobile42.285s、samples50.262s、samples/mobile3.663s、docs/tutorial63.740s、habit-mobile15.573s、gallery11.941s、gallery-mobile6.963s、tools/docsite21.812s，其它包均ok）；第二次最终全仓全绿（ant29.372s、ant-mobile45.141s、samples58.125s、samples/mobile6.503s、docs/tutorial69.224s、habit-mobile16.454s、gallery9.214s、gallery-mobile4.833s、tools/docsite23.880s，其它包均ok）。

### 217.4 边界

- 只新增 `SliderTicks(bool)`；不新增 marks/文字标签、popover/residentPopover、icon、fill-color、onAfterChange，也不提供双柄 range 选择（本地 Slider 为单值信号）。ticks 只视觉显示，不改变本地既有 Step 吸附；step≤0、非有限/无效区间或超过1000段时静默不显示刻度。未对极密点数绘制性能、动态 Option 变化等做额外优化或测试。（注：Round210 §218 已新增 `SliderFillColor(s.Color)`，激活刻度改用 fill 色；Round251 §259 已新增 `SliderOnAfterChange(func())` 主按钮按压→释放回调。此处 fill-color/icon 边界仅指 Round209 当轮；onAfterChange 边界仅指该轮。）
- 未测 Dark/Compact/HighContrast/自定义主题 token 变化、RTL/RM/DPR、其它区间/步长/小数步长/非有限或越界信号值、>1000段或不显示守卫分支、禁用后的点击键盘、连续拖动/键盘更多键、众多刻度重叠 thumb 的所有位置、其它宽度/字号/背景。测试仅 Light 300×60、Range(0,20)、Step5、值0/10/20 与一次禁用、一次点击及 Home/Right；无新截图/golden。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 218. Round 210：ant-mobile Slider 补齐 fill-color（新 Option SliderFillColor(s.Color)；默认 Primary；同步填充/激活刻度/thumb 图标；零色回落；禁用叠层/几何/交互不变）（2026-12-27，goal round 210）

### 218.1 对照、真实发现

- antd-mobile 5.43.0 `slider/slider.css:2` 根级 `--fill-color: var(--adm-color-primary)`；`:23` `.adm-slider-fill` 背景 fill-color；`:41` `.adm-slider-tick-active` 背景 fill-color；`:52` `.adm-slider-thumb` 的 `color: var(--fill-color)`，而 `thumb-icon.js` 的 `<g fill="currentColor">` 使用当前色（`thumb.js:48-53` 默认 ThumbIcon），因此 fill、激活刻度与默认 thumb 图标三处均随 `--fill-color`。`:45-55` 的填充/图标几何、禁用白叠层（fill/active tick 的 ::after rgba(255,255,255,0.6)、thumb-icon opacity .4）与 7×7 刻度等均已有本地基准。
- 本轮前本地 `ant-mobile/numeric.go` 的 fill（`:426` 旧行）、激活刻度（`:438` 旧行）、thumb icon（`:455-457` 旧行）三处均用 `tok.Primary`，没有颜色入口；上一轮 §217 补了 ticks 并把 fill-color 记为待补。本轮只补这个独立颜色缺口。

### 218.2 实现

- `ant-mobile/numeric.go:330` sliderConfig 增 `fillColor s.Color`；`:355-357` 新 Option `SliderFillColor(c s.Color)`（对应 antd-mobile Slider `--fill-color`；零值/未传回落主题 Primary）。`:378-381` 在 tok 回退后计算 `fillColor := cfg.fillColor`，等于零值时用 `tok.Primary`；最后一次传入生效。
- `ant-mobile/numeric.go:426` 填充用 fillColor；`:438` 激活刻度用 fillColor；`:455-457` thumb 12×12 图标用 fillColor，禁用时 `fillColor.Alpha(0.4)`。轨道与未激活刻度仍 `tok.FillContent`；disabled 的既有白 .6 叠层（填充/激活刻度）与其后的 thumb 阴影/图标 alpha 计算保持不变。几何、3px轨道、7×7刻度、thumb 28px、ticks 生成守卫、Step 吸附/拖动/键盘/读屏/信号均不改。示例 `samples/mobile/demos_official.go:511` SliderOfficial 显式加 `SliderFillColor(antmobile.Light().Primary)`（下一行仍 SliderTicks(false)），覆盖导出且默认整图不变。

### 218.3 实测与验证

- `ant-mobile/uiux_slider_fill_color_test.go:11 TestUIUXMobileSliderFillColor`（Light、300×60、Range(0,20)、Step5、Ticks(true)、值10）：未传、`SliderFillColor(Light().Primary)`、`SliderFillColor(s.Color{})` 三者整图 `bytes.Equal`；默认精确 Primary 像素426。
- 红色 `s.RGB(255,0,0)`：全图精确 Primary=0，精确 red=426（与默认 Primary 数相同，等量替换）；填充中心(30,14)、激活刻度(82,12)、thumb 图标(150,10) 均为精确红；未激活刻度(218,12)/(286,12) 仍 FillContent。探针另记 (150,12) 红，部分抗锯齿边 (150,9)/(150,20) 为 {255,53,53}。
- 无 ticks 仅红填充：精确 Primary=0、red=393；fill(30,14)/icon(150,10) 红，(82,12) 无红刻度（probe 为白）。
- 红后蓝：精确 red=0、blue=426，fill(30,14)/tick(82,12)/icon(150,10) 均精确蓝，后传生效。
- 红色+禁用+Ticks：精确 red=0、Primary=0；fill(30,14)、激活刻度(82,12)、icon(150,10) 均为白叠层/alpha 后的精确 `(255,153,153)`，未激活刻度(218,12) 仍 FillContent。
- 交互：红色值10 ClickAt(250,18) 后信号15，刻度15中心(218,12) 变精确红、刻度20(286,12) 仍 FillContent，说明自定义 fill 随值/交互更新。
- 新测与既有 `TestUIUXMobileSliderTicks`/`TestSliderA11yKeyboard`/`TestSliderStepper`/`TestSliderNilSignal` PASS `1.951s`（`.audit/r210-slider-fill-color-formal.log`）；完整 ant-mobile `38.267s` PASS、samples/mobile `3.957s` PASS；gofmt、diff-check、vet、internal check、lint **0 issues**；apidiff 完整日志只有 Compatible changes（本轮 `SliderFillColor: added`，另含前轮未入基线项）、**无 Incompatible**；docsite 覆盖 `7.790s` PASS。golden 桌面1556/移动16不变，无 r210 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant29.165s、ant-mobile50.768s、samples77.131s、samples/mobile4.484s、docs/tutorial88.459s、habit-mobile19.065s、gallery13.907s、gallery-mobile7.660s、tools/docsite28.725s，其它包均ok）；第二次最终全仓全绿（ant30.726s、ant-mobile45.461s、samples49.168s、samples/mobile4.662s、docs/tutorial75.969s、habit-mobile18.742s、gallery9.335s、gallery-mobile2.834s、tools/docsite29.390s，其它包均ok）。

### 218.4 边界

- 只新增 `SliderFillColor(s.Color)`，只替换本地固有的 `tok.Primary`：填充、激活刻度、thumb 图标。不新增 `icon` 自定义 thumb 图形、popover/residentPopover、marks/文字、onAfterChange、双柄 range，也不改轨道/未激活刻度/禁用叠层。零值回落 Primary、后传生效；不收 CSS 字符串/渐变、不单独校验颜色 alpha（带 alpha 的 color 与禁用 Alpha(.4)/白叠层叠加效果未测）。（注：Round251 §259 已新增 `SliderOnAfterChange(func())` 主按钮按压→释放回调；此处 onAfterChange 边界仅指该轮。）
- 未测 Dark/Compact/HighContrast/自定义主题 token/Palette 未解析色、RTL/RM/DPR、其他颜色/带 alpha 色、其它宽度/区间/步长/值、无 ticks 的点击键盘、禁用后的输入、连续拖动/更多键盘、动态主题切换。测试仅 Light 300×60、Range(0,20)、Step5、值10、红/蓝/主题 Primary/零色、一次禁用红、一次点击。无新截图/golden。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 219. Round 211：ant-mobile SearchBar 补齐自定义搜索图标（新 Option SearchBarSearchIcon(svg string)；空串/解析失败回落 IconSearchOutline；仍 Light 色/FontSize(8) 尺寸与左侧位置；清除/取消/输入不变）（2026-12-27，goal round 211）

### 219.1 对照、真实发现

- antd-mobile 5.43.0 `search-bar/search-bar.d.ts` 有 `searchIcon?: ReactNode`（`icon` 为已弃用别名）；`search-bar.js:1` import SearchOutline，`:14-16` 默认 showCancelButton false/clearOnCancel true，`:24` cancelText 默认 locale.common.cancel，`:26` `mergeProp(React.createElement(SearchOutline,null), componentConfig.searchIcon, props.icon, props.searchIcon)`；`:79-81` 用 `.adm-search-bar-input-box-icon` 包裹 searchIcon，`:84` 无图标时加 input-without-icon。`search-bar.css:23-26` 图标容器 `flex:none; color: var(--adm-color-light); font-size: var(--adm-font-size-8)`，即自定义搜索图标仍在输入框左侧并继承 Light 色与字号8尺寸。
- 本轮前本地 `ant-mobile/input.go` SearchBar 固定 `Icon(IconSearchOutline, IconColor(tok.Light), IconSizeDIP(tok.FontSize(8)))`（旧行448），选项仅 Placeholder/OnChange/OnSubmit/OnCancel/ShowCancel/Clearable/OnlyShowClearWhenFocus，无自定义搜索图标入口。

### 219.2 实现

- `ant-mobile/input.go:354` searchBarConfig 增 `searchIcon string`；`:394-399` 新 Option `SearchBarSearchIcon(svg string)`（对应 antd-mobile searchIcon，本地只收 SVG 源码字符串）。`:456-460` 绘制前取 cfg.searchIcon，用 `parseSVG` 校验：空串或解析失败回落内置 `IconSearchOutline`，成功则替换；随后仍调用 `Icon(searchIcon, IconColor(tok.Light), IconSizeDIP(tok.FontSize(8)))`，沿用原 Light 色、FontSize(8) 尺寸及输入框左侧位置。
- 未改 SearchBar 的 32px 高度、圆角/边框/焦点色、内边距、输入 field、清除按钮、取消按钮、焦点/延迟隐藏逻辑、query/onChange/onSubmit/onCancel/clear 回调或读屏；本地在空串时仍显示内置搜索图标（不实现上游 input-without-icon 隐藏分支）。示例 `samples/mobile/demos_more.go:96-97` SearchBarDemo 显式加 `SearchBarSearchIcon("")`，覆盖导出且默认整图不变。（注：Round230 §238 已新增 `SearchBarShowSearchIcon(bool)`；此处 input-without-icon 隐藏分支边界仅指 Round211 当轮。）

### 219.3 实测与验证

- `ant-mobile/uiux_searchbar_search_icon_test.go:11 TestUIUXMobileSearchBarSearchIcon`（Light、300×60、查询 "hello"、Placeholder("搜索商品")）：未传、`SearchBarSearchIcon("")`、`SearchBarSearchIcon("not svg")` 三者整图 `bytes.Equal`；`SearchBarSearchIcon(IconHeartFill)` 与默认不同。
- 自定义 HeartFill 与默认差异161像素，bbox `(10,9)-(23,22)`；测试断言全部差异限于左侧图标区（x≤32、y≤31），未移动输入文字/清除按钮；(50,16)/(250,16) 两图均仍 FillContent。
- 图标区 x0..35/y0..32 的精确 Light 像素：默认1、自定义94（探针 `(16,12)` 默认 FillContent `{245,245,245}`，自定义 Light `{204,204,204}`）；测试断言自定义比默认多>60 且 `(16,12)` 为 Light，继续使用主题 Light 色。
- 自定义图标下 `Click(loc().Clear)` 成功，查询 "hello"→空且整图改变，清除按钮仍可点击；既有取消/焦点/清除可见测试另验。
- 新测与既有 `TestSearchBarClearAndCancelTriggerOnChange`/`TestSearchBar`/`TestSearchBarHoldClearAndCancel`/`TestSearchBarClearVisible` PASS `1.264s`（`.audit/r211-searchbar-search-icon-formal.log`）；完整 ant-mobile `26.257s` PASS、samples/mobile `2.194s` PASS；gofmt、diff-check、vet、internal check、lint **0 issues**；apidiff 完整日志只有 Compatible changes（本轮 `SearchBarSearchIcon: added`，另含前轮未入基线项）、**无 Incompatible**；docsite 覆盖 `5.947s` PASS。golden 桌面1556/移动16不变，无 r211 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant25.931s、ant-mobile43.458s、samples48.444s、samples/mobile6.340s、docs/tutorial73.040s、habit-mobile17.079s、gallery10.297s、gallery-mobile4.667s、tools/docsite25.671s，其它包均ok）；第二次最终全仓全绿（ant29.031s、ant-mobile42.929s、samples51.731s、samples/mobile7.168s、docs/tutorial73.637s、habit-mobile19.514s、gallery10.338s、gallery-mobile4.607s、tools/docsite29.122s，其它包均ok）。

### 219.4 边界

- 只新增 `SearchBarSearchIcon(svg string)` 替换左侧搜索图标；只收 SVG 源码字符串，不收任意 ReactNode/组件/函数，不提供隐藏图标（空串仍回落默认）或输入框无图标左内边距分支；不新增图标颜色/尺寸覆盖、cancelText、clearOnCancel、showCancelButton 函数、maxLength、onSearch 等其它 SearchBar props，也未接入 InputClearIcon 以外的其它控件。（注：Round212 §220 已新增 `SearchBarClearOnCancel(bool)`；Round213 §221 已新增 `SearchBarCancelText(string)`；Round225 §233 已新增 `SearchBarMaxLength(int)`；此处 clearOnCancel/cancelText/maxLength 边界仅指 Round211 当轮）。（注：Round228 §236 已新增 `SearchBarOnSearch(func(string))`；此处 onSearch 边界仅指 Round211 当轮）。（注：Round229 §237 已新增 `SearchBarShowCancelWhen(func(focus bool, value string) bool)`；此处 showCancelButton 函数边界仅指 Round211 当轮。）（注：Round230 §238 已新增 `SearchBarShowSearchIcon(bool)`；此处 input-without-icon 隐藏图标/内边距边界仅指 Round211 当轮。）
- 未测 Dark/Compact/HighContrast/自定义主题 token/Palette 未解析色、RTL/RM/DPR、不同 placeholder/查询宽度、显示取消按钮/聚焦/失焦/禁用等状态、长文本裁切、其它图标/动画 SVG/解析异常、隐藏图标场景。测试仅 Light 300×60、查询 "hello"、无取消按钮、HeartFill 与两类回退、一次清除点击。无新截图/golden。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 220. Round 212：ant-mobile SearchBar 补齐 clearOnCancel（新 Option SearchBarClearOnCancel(bool)；默认 true 保持取消清空；false 保留 query/不触发清空 OnChange，仍失焦并回调 OnCancel；清除按钮等其它路径不变）（2026-12-27，goal round 212）

### 220.1 对照、真实发现

- antd-mobile 5.43.0 `search-bar/search-bar.d.ts` 有 `clearOnCancel?: boolean`；`search-bar.js:11-17` 默认 clearable true、onlyShowClearWhenFocus false、showCancelButton false、defaultValue ""、clearOnCancel true；`:60-66` 取消按钮 onClick：若 mergedProps.clearOnCancel 则 `inputRef.clear()`，随后 `inputRef.blur()`，最后 `onCancel?.()`；`:68-70` onMouseDown `preventDefault` 防止失焦。本轮前本地 `input.go` 取消 OnClick 无条件 `query.Set("")`、若有内容触发 onChange、`focus.Set(false)` 再 onCancel——与上游默认 true 一致（既有 TestSearchBar/ClearAndCancelTriggerOnChange 已断言清空与回调），但没有任何开关可关闭清空，属于缺失的交互配置入口。

### 220.2 实现

- `ant-mobile/input.go:355` searchBarConfig 增 `clearOnCancel bool`；`:383-388` 新 Option `SearchBarClearOnCancel(b bool)`（对应 antd-mobile clearOnCancel，默认 true）；`:420` SearchBar 配置改为 `searchBarConfig{clearable: true, clearOnCancel: true}`，保持默认清空行为。`:373` 同步修正 SearchBarOnCancel godoc 为“点击后先失焦并按 clearOnCancel 清空，随后调用”。
- `ant-mobile/input.go:584-596` 取消 OnClick：仅当 cfg.clearOnCancel 为 true 时执行 `cleared := query.Peek() != ""`、`query.Set("")`及 cleared 时 onChange；之后无论如何都 `focus.Set(false)` 并调用 cfg.onCancel。false 时保留 query、不触发由清空引发的 OnChange，但仍失焦并调用 OnCancel。清除按钮路径（query 清空/onChange/focus 保留/KeepFocus）与输入、提交、焦点延迟、图标均不改。示例 `samples/mobile/demos_more.go:97` SearchBarDemo 在 SearchBarSearchIcon("") 后显式加 `SearchBarClearOnCancel(true)`，覆盖导出且默认画面/行为不变。

### 220.3 实测与验证

- `ant-mobile/uiux_searchbar_clear_on_cancel_test.go:9 TestUIUXMobileSearchBarClearOnCancel`（390×80、Light、Placeholder("搜")、ShowCancel(true)、q "abc"）：显式 `SearchBarClearOnCancel(true)`，Focus("搜") 后 Click(loc().CancelSearch)：query ""、changes=1、cancels=1。
- `SearchBarClearOnCancel(false)` 同场景：Click 取消后 query 仍 "abc"、changes=0、cancels=1（保留查询且不清空 OnChange，仍调用 OnCancel/失焦）。之后再次 Focus("搜")，Click(loc().Clear)：query ""、changes=1、cancels=1，清除按钮路径仍有效并触发一次 onChange。
- 新测与既有 `TestSearchBarClearAndCancelTriggerOnChange`/`TestSearchBar`/`TestSearchBarHoldClearAndCancel`/`TestSearchBarClearVisible`/`TestUIUXMobileSearchBarSearchIcon` PASS `1.543s`（`.audit/r212-searchbar-clear-on-cancel-formal.log`）；完整 ant-mobile `24.495s` PASS、samples/mobile `3.247s` PASS；gofmt、diff-check、vet、internal check、lint **0 issues**；apidiff 完整日志只有 Compatible changes（本轮 `SearchBarClearOnCancel: added`，另含前轮未入基线项）、**无 Incompatible**；docsite 覆盖 `5.454s` PASS。golden 桌面1556/移动16不变，无 r212 探针。本轮不改绘制，无像素穿越断言；第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant26.830s、ant-mobile44.402s、samples56.891s、samples/mobile6.458s、docs/tutorial76.936s、habit-mobile24.203s、gallery15.198s、gallery-mobile4.470s、tools/docsite27.689s，其它包均ok）；第二次最终全仓全绿（ant30.647s、ant-mobile47.560s、samples55.342s、samples/mobile10.063s、docs/tutorial72.021s、habit-mobile14.642s、gallery10.298s、gallery-mobile2.483s、tools/docsite28.209s，其它包均ok）。

### 220.4 边界

- 只新增 `SearchBarClearOnCancel(bool)`，默认 true 与上游一致；不改 clearable/onlyShowClearWhenFocus/清除按钮逻辑、输入提交、焦点延迟、图标和样式。false 时取消只保留 query、失焦并调用 OnCancel，不触发由清空引发的 OnChange（其它用户输入/外部 set 的回调不受影响）；不新增 cancelText、maxLength、onSearch、showCancelButton 函数等其它 SearchBar props，也未接入其它控件。（注：Round213 §221 已新增 `SearchBarCancelText(string)`；Round225 §233 已新增 `SearchBarMaxLength(int)`；此处 cancelText/maxLength 边界仅指 Round212 当轮）。（注：Round228 §236 已新增 `SearchBarOnSearch(func(string))`；此处 onSearch 边界仅指 Round212 当轮）。（注：Round229 §237 已新增 `SearchBarShowCancelWhen(func(focus bool, value string) bool)`；此处 showCancelButton 函数边界仅指 Round212 当轮。）
- 未测 Dark/Compact/HighContrast/自定义主题 token 变化、RTL/RM/DPR、不同查询/空查询下 false、按住取消（holdClick）在 false 下、focus/blur 后再设置取消、clearable false 或 onlyShowClearWhenFocus 组合、禁用、OnCancel 内修改信号、连续多次取消、其它宽度/语言。测试仅 390×80、Light、q "abc"、ShowCancel(true)、Focus("搜")、显式 true/false 各一次取消与 false 后一次清除点击。无新截图/golden。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 221. Round 213：ant-mobile SearchBar 补齐 cancelText（新 Option SearchBarCancelText(string)；空串回落当前 Locale 的 CancelSearch；只换取消按钮文案；布局/清空/回调/图标不变）（2026-12-27，goal round 213）

### 221.1 对照、真实发现

- antd-mobile 5.43.0 `search-bar/search-bar.d.ts` 有 `cancelText?: string`；`search-bar.js:23-25` 用 `{ cancelText: locale.common.cancel }` 作为默认再合并 props，`:55-71` 取消按钮（`.adm-search-bar-suffix` 内 Button）渲染 `mergedProps.cancelText`，点击仍按 clearOnCancel→blur→onCancel。`search-bar.css:48-50` 取消按钮为 `.adm-search-bar-cancel-button.adm-button` padding 3px 12px；本地既有取消按钮已用 ButtonBase padding dip3/dip12。本轮前本地 `input.go` 的取消按钮 Children 固定 `ui.Text(loc().CancelSearch)`（旧行577），选项没有文案入口；与上游默认（本地 Locale 默认 "取消"）一致，但不可自定义可见文案。

### 221.2 实现

- `ant-mobile/input.go:356` searchBarConfig 增 `cancelText string`；`:384-388` 新 Option `SearchBarCancelText(text string)`（对应 antd-mobile cancelText），空串回落当前 Locale 的 `CancelSearch`。`:584-588` 取消按钮 Children 取 `cancelText := cfg.cancelText`，为空则 `loc().CancelSearch`，再 `ui.Text(cancelText).Style(...)`。
- 只替换文字内容：仍沿用原 TextColor(tok.Text)、FontSize(tok.FontSize9)、LineHeight(1.4)、SingleLine(true)、ButtonBase padding/按压背景、KeepFocus、焦点延迟、clearOnCancel/query 清空/OnChange/OnCancel 顺序与搜索图标均不改。示例 `samples/mobile/demos_more.go:97` SearchBarDemo 显式加 `SearchBarCancelText(antmobile.DefaultLocale().CancelSearch)`（默认 "取消"），覆盖导出且默认画面/行为不变。

### 221.3 实测与验证

- `ant-mobile/uiux_searchbar_cancel_text_test.go:10 TestUIUXMobileSearchBarCancelText`（Light、390×80、q "abc"、Placeholder "搜"、ShowCancel(true)、Focus("搜") 后渲染取消按钮）：`DefaultLocale().CancelSearch` 默认值 "取消"。
- `SearchBarCancelText("")` 与默认聚焦整图 `bytes.Equal`；`SearchBarCancelText(DefaultLocale().CancelSearch)` 与默认整图 `bytes.Equal`；`SearchBarCancelText("返回")` 与默认不同。
- 探针（临时已删）："返回" 与默认差异401像素，bbox `(344,9)-(377,24)`；测试断言全部差异位于右侧取消按钮区（x≥300 且 ≤389、y在0..31内），未改输入区/清除按钮/左侧图标。
- 自定义文案下 `Click("返回")` 成功定位点击，之后 query "abc"→空、OnCancel 计数1（沿用默认 clearOnCancel=true 清空与回调）；既有 SearchBar 测试另验默认 "取消"、按住取消/清除与 clearOnCancel 分支。
- 新测与既有 `TestSearchBarClearAndCancelTriggerOnChange`/`TestSearchBar`/`TestSearchBarHoldClearAndCancel`/`TestSearchBarClearVisible`/`TestUIUXMobileSearchBarSearchIcon`/`TestUIUXMobileSearchBarClearOnCancel` PASS `1.479s`（`.audit/r213-searchbar-cancel-text-formal.log`）；完整 ant-mobile `22.612s` PASS、samples/mobile `2.290s` PASS；gofmt、diff-check、vet、internal check、lint **0 issues**；apidiff 完整日志只有 Compatible changes（本轮 `SearchBarCancelText: added`，另含前轮未入基线项）、**无 Incompatible**；docsite 覆盖 `5.776s` PASS。golden 桌面1556/移动16不变，无 r213 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant25.907s、ant-mobile43.456s、samples51.847s、samples/mobile11.034s、docs/tutorial72.152s、habit-mobile25.400s、gallery10.760s、gallery-mobile7.570s、tools/docsite29.715s，其它包均ok）；第二次最终全仓全绿（ant23.772s、ant-mobile39.035s、samples47.131s、samples/mobile5.706s、docs/tutorial59.828s、habit-mobile12.519s、gallery8.081s、gallery-mobile2.696s、tools/docsite21.186s，其它包均ok）。

### 221.4 边界

- 只新增 `SearchBarCancelText(string)` 可见文案入口；空串回落当前 Locale 的 CancelSearch，不能强制真正空白文案；不改按钮颜色/字号/内边距/单行、清空/失焦/回调时机、clearOnCancel/清除按钮/搜索图标的行为。不新增 cancelText 之外的 maxLength、onSearch、showCancelButton 函数等其它 SearchBar props，也未接入其它控件；自定义文案不随运行中 Locale 切换自动更新（构建时取值）。（注：Round225 §233 已新增 `SearchBarMaxLength(int)`；此处 maxLength 边界仅指 Round213 当轮）。（注：Round228 §236 已新增 `SearchBarOnSearch(func(string))`；此处 onSearch 边界仅指 Round213 当轮）。（注：Round229 §237 已新增 `SearchBarShowCancelWhen(func(focus bool, value string) bool)`；此处 showCancelButton 函数边界仅指 Round213 当轮。）
- 未测 Dark/Compact/HighContrast/自定义主题 token 变化、RTL/RM/DPR、自定义 Locale（非默认文案）、长文案/窄宽下的裁切或换行、空空白文案、自定义文案下 clearOnCancel=false/禁用/焦点失焦/按住取消、多次点击、不同宽度或语言。测试仅 Light 390×80、q "abc"、ShowCancel(true)、Focus("搜")、默认/空串/默认值整图相等、"返回" 差异与一次清除点击。无新截图/golden。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 222. Round 214：ant-mobile ImageUploader 补齐 imageFit（新 Option ImageUploaderImageFit(ImageFitKind)；默认 Cover 保持不变；空串回落 Cover；只改缩略图填充；上传/移除/计数/遮罩不变）（2026-12-27，goal round 214）

### 222.1 对照、真实发现

- antd-mobile 5.43.0 `image-uploader/image-uploader.d.ts` 有 `imageFit?: ImageProps['fit']`；`image-uploader.js:23-28` 默认 maxCount 0/defaultValue []/accept 'image/*'/preview true/showFailed true/`imageFit:'cover'`；`:170-177` 每个 PreviewItem 传 `imageFit: props.imageFit`；`preview-item.js:55` 把 fit:imageFit 传给 Image。本轮前本地 `uploader.go` 的 `uploaderCellBox` 固定 `Image(item.URL, ImageFit(ImageFitCover))`（旧行165），`uploaderConfig` 只有 maxCount/columns/source/onRemove/onChange，无 imageFit 入口；本地已具备 ImageFitKind 的五种值（含 Round201 ImageFitNone）。

### 222.2 实现

- `ant-mobile/uploader.go:40` uploaderConfig 增 `imageFit ImageFitKind`；`:68-72` 新 Option `ImageUploaderImageFit(k ImageFitKind)`（对应 antd-mobile imageFit，默认 ImageFitCover）。`:87` 初始化 `uploaderConfig{maxCount: 9, columns: 3, imageFit: ImageFitCover}`；`:96-98` 若为空串回落 Cover。`:175` 缩略图由 `Image(item.URL, ImageFit(cfg.imageFit))` 绘制（原来是常量 ImageFitCover）。只改缩略图填充方式；80×80 单元格、圆角/背景/裁切、移除角标与关闭图标、上传中遮罩/SpinLoading/文案、maxCount/columns/延迟选图守卫/source/onRemove/onChange 均不改。示例 `samples/mobile/demos_extra.go:934` ImageUploaderDemo 在 OnChange 后显式加 `ImageUploaderImageFit(antmobile.ImageFitCover)`，覆盖导出且默认整图不变。

### 222.3 实测与验证

- `ant-mobile/uiux_imageuploader_image_fit_test.go:11 TestUIUXMobileImageUploaderImageFit`（Light、100×100、一个 ImageUploadItem，内联 SVG 80×40：上半 #ff0000 红、下半 #0000ff 蓝）：未传、`ImageUploaderImageFit("")`、`ImageUploaderImageFit(ImageFitCover)` 三者整图 `bytes.Equal`。
- 默认/Cover：精确红像素 3019、蓝像素 3184，红蓝铺满 80×80 缩略图；采样 `(40,5)/(40,35)` 红，`(40,45)/(40,75)` 蓝（探针值；测试已断言这四处）。
- `ImageUploaderImageFit(ImageFitContain)`：与默认整图不同；精确红 1600、蓝 1600；y0..19 与 y60..79 的 `(40,5)/(40,15)/(40,65)/(40,75)` 为精确 `light.FillContent`（245,245,245），不是红/蓝；(40,20)/(40,25)/(40,35) 红、(40,45)/(40,55) 蓝，完整 80×40 图垂直居中于 80×80。测试断言计数差大于1000且全部采样。此半红半蓝的对称 SVG 下 Fill 与 Cover 像素相同，未另行区分 Fill；无新截图。
- 新测与既有 `TestImageUploader`/`TestImageUploaderNilSignal`/`TestImageUploaderButtonAccessibleNames`/`TestImageUploaderLatePickCannotExceedMaxCount` PASS `1.361s`（`.audit/r214-imageuploader-image-fit-formal.log`）；完整 ant-mobile `22.144s` PASS、samples/mobile `1.998s` PASS；gofmt、diff-check、vet、internal check、lint **0 issues**；apidiff 完整日志只有 Compatible changes（本轮 `ImageUploaderImageFit: added`，另含前轮未入基线项）、**无 Incompatible**；docsite 覆盖 `5.193s` PASS。golden 桌面1556/移动16不变，无 r214 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant22.195s、ant-mobile41.466s、samples49.907s、samples/mobile6.014s、docs/tutorial65.329s、habit-mobile19.362s、gallery8.560s、gallery-mobile3.832s、tools/docsite22.982s，其它包均ok）；第二次最终全仓全绿（ant23.114s、ant-mobile38.520s、samples44.677s、samples/mobile5.519s、docs/tutorial59.378s、habit-mobile13.700s、gallery8.626s、gallery-mobile3.955s、tools/docsite18.738s，其它包均ok）。

### 222.4 边界

- 只新增 `ImageUploaderImageFit(ImageFitKind)` 设置所选格缩略图的 fit；默认 Cover、空串回落 Cover，未知枚举依赖 Image 既有 fallback（未测）。不新增 preview/showUpload/deletable/deleteIcon/multiple/accept/capture/beforeUpload/onDelete/onUploadQueueChange/renderItem/showFailed 等其它 image-uploader props；不改上传/移除/计数/遮罩/读屏/单元格尺寸或布局。（注：Round215 §223 已新增 `ImageUploaderDeletable(bool)`；Round216 §224 已新增 `ImageUploaderShowUpload(bool)`；Round217 §225 已新增 `ImageUploaderDeleteIcon(string)`；此处 deletable/showUpload/deleteIcon 边界仅指 Round214 当轮。）
- 未测 Dark/Compact/HighContrast/自定义主题 token 变化、RTL/RM/DPR、其它宽高比图片与全部 fit 值的像素差异、上传中/失败/移除角标下的 Contain 叠加、多列/多行/不同格子尺寸/maxCount、远程图片/缓存加载与异步 fade、其它内联 SVG/无颜色图、pixel compare beyond inline fixture。测试仅 Light 100×100、单个 80×40 内联红蓝 SVG、默认/空串/Cover/Contain 与像素采样。无新截图/golden。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 223. Round 215：ant-mobile ImageUploader 补齐 deletable（新 Option ImageUploaderDeletable(bool)；默认 true；false 不渲染/不可点右上移除角标；onRemove/上传/计数/其它不变）（2026-12-27，goal round 215）

### 223.1 对照、真实发现

- antd-mobile 5.43.0 `image-uploader/image-uploader.d.ts` 有 `deletable?: boolean`；`image-uploader.js:15-21` 默认 deletable true、deleteIcon CloseOutline、showUpload true、multiple false 等；`:172-177` 每个 PreviewItem 接 `deletable: props.deletable`、`deleteIcon: props.deleteIcon`；`preview-item.js:45-48` `return deletable && React.createElement("span",{className:"...cell-delete",onClick:onDelete},deleteIcon)`——false 时不渲染移除角标。本轮前本地 `uploader.go:179` 起（旧行）在 `uploaderCellBox` 总会渲染 rm ButtonBase（无 cfg 门控），uploaderConfig 只有 maxCount/columns/source/onRemove/onChange/imageFit，无 deletable 入口；行为等于始终 true。

### 223.2 实现

- `ant-mobile/uploader.go:41` uploaderConfig 增 `deletable bool`；`:75-79` 新 Option `ImageUploaderDeletable(b bool)`（对应 antd-mobile deletable，默认 true）；`:94` 默认初始化改为 `uploaderConfig{maxCount: 9, columns: 3, imageFit: ImageFitCover, deletable: true}`。`:185-204` 将右上 14×14 移除角标整块（rm ButtonBase、Label、IconCloseOutline、OnClick→onRemove）包进 `if cfg.deletable { … }`。
- false 时不创建移除按钮/图标/读屏节点，也无点击移除路径；true（默认）保持原角标、可在有 onRemove 时回调、无障碍名 ImageUploaderDelete。缩略图/ImageFit、80×80 格、add 加号格、上传中遮罩/失败描边、maxCount/columns/延迟选图守卫/source/onRemove/onChange 均不改。示例 `samples/mobile/demos_extra.go:935` ImageUploaderDemo 在 ImageFitCover 后显式加 `ImageUploaderDeletable(true)`，覆盖导出且默认画面/行为不变。

### 223.3 实测与验证

- `ant-mobile/uiux_imageuploader_deletable_test.go:10 TestUIUXMobileImageUploaderDeletable`（Light、100×100、一个 Item，内联 SVG 80×40 上半红下半蓝）：未传与 `ImageUploaderDeletable(true)` 整图 `bytes.Equal`；`ImageUploaderDeletable(false)` 与默认不同。
- false 与默认差异172像素，bbox `(66,0)-(79,13)`，恰为 80×80 缩略图右上角 14×14 角标区（x66..79、y0..13）；测试断言全部差异限于该区域。探针：默认 (68,2) 为黑70%压暗红后的 `{76,0,0}`、false 为纯红 `{255,0,0}`；`(40,5)` 两者红、`(50,50)` 两者蓝、`(90,90)` 两者白，角标区外像素不变。
- 无障碍：`AccessByRole(ui.RoleButton, loc().ImageUploaderDelete)` 默认有、false 无；`loc().ImageUploaderAdd` 两者均有。默认 `Click(loc().ImageUploaderDelete)` 触发 OnRemove 一次（removed=1）；false 下同点击返回错误（探针：no element labeled "删除图片" among ["添加图片"]），removed=0、items 仍为1。
- 新测与既有 `TestImageUploader`/`TestImageUploaderNilSignal`/`TestImageUploaderButtonAccessibleNames`/`TestImageUploaderLatePickCannotExceedMaxCount` PASS `1.261s`（`.audit/r215-imageuploader-deletable-formal.log`）；完整 ant-mobile `25.664s` PASS、samples/mobile `2.294s` PASS；gofmt、diff-check、vet、internal check、lint **0 issues**；apidiff 完整日志只有 Compatible changes（本轮 `ImageUploaderDeletable: added`，另含前轮未入基线项）、**无 Incompatible**；docsite 覆盖 `6.170s` PASS。golden 桌面1556/移动16不变，无 r215 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant22.299s、ant-mobile38.666s、samples47.550s、samples/mobile3.576s、docs/tutorial58.194s、habit-mobile15.529s、gallery10.258s、gallery-mobile4.992s、tools/docsite23.499s，其它包均ok）；第二次最终全仓全绿（ant25.741s、ant-mobile40.795s、samples45.849s、samples/mobile4.467s、docs/tutorial61.301s、habit-mobile12.426s、gallery8.101s、gallery-mobile3.175s、tools/docsite16.714s，其它包均ok）。

### 223.4 边界

- 只新增 `ImageUploaderDeletable(bool)`（默认 true）；false 仅隐藏右上移除角标及其点击/读屏节点，不会自动删除 item、不触发 onRemove/onChange；不改上传/计数/遮罩/添加按钮/ImageFit/块几何。不新增 showUpload、preview、deleteIcon、multiple、accept、capture、beforeUpload、onDelete、onUploadQueueChange、renderItem、showFailed 等其它 image-uploader props。（注：Round216 §224 已新增 `ImageUploaderShowUpload(bool)`；Round217 §225 已新增 `ImageUploaderDeleteIcon(string)`；此处 showUpload/deleteIcon 边界仅指 Round215 当轮。）
- 未测 Dark/Compact/HighContrast/自定义主题 token 变化、RTL/RM/DPR、上传中/失败格在 false 下叠加遮罩、多个 item 逐个隐藏、false 下 add 流程/maxCount/source、onRemove 修改信号、角标其他状态、禁用态、网络图加载。测试仅 Light 100×100、单个普通 Item 的80×40内联红蓝 SVG、默认/true整图相等、false 差异 bbox/像素、无障碍和一次删除点击。无新截图/golden。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 224. Round 216：ant-mobile ImageUploader 补齐 showUpload（新 Option ImageUploaderShowUpload(bool)；默认 true；false 隐藏未满 maxCount 的添加格/Add 读屏按钮；已选图/删除/遮罩不变）（2026-12-27，goal round 216）

### 224.1 对照、真实发现

- antd-mobile 5.43.0 `image-uploader/image-uploader.d.ts` 有 `showUpload?: boolean`；`image-uploader.js:15-29` 默认 showUpload true 等；`:168` `const showUpload = props.showUpload && (maxCount === 0 || value.length + finalTasks.length < maxCount)`；`:209-214` upload-button-wrap 在 `showUpload` 为 false 时 `style:{display:'none'}`，其内是 `role:"button"`、`aria-label: locale.ImageUploader.upload` 的 span 与 AddOutline。本轮前本地 `uploader.go` 循环固定 `for r:=0; r*columns < len(list)+1; r++`（旧117行）并在旧128行 `i == len(list) && len(list) < cfg.maxCount` 画添加格，没有 showUpload 入口。

### 224.2 实现

- `ant-mobile/uploader.go:42` uploaderConfig 增 `showUpload bool`；`:82-86` 新 Option `ImageUploaderShowUpload(b bool)`（对应 antd-mobile showUpload，默认 true）；`:101` 默认初始化增 `showUpload: true`。`:124-128` 在 Dynamic 中计算 `slots := len(list)`，仅 `cfg.showUpload && len(list) < cfg.maxCount` 时 `slots++`，循环改为 `r*columns < slots`（旧的 len+1 与 maxCount break 由 slots 统一表达，避免 false 时空行/gap）；`:136` 添加格分支增 `cfg.showUpload &&` 门禁。
- false 且未满 maxCount 时不生成添加 ButtonBase/IconAddOutline/Add 读屏 Label/点击 Source 路径；已满 maxCount 时与默认整图一致。已选图缩略图/ImageFit、移除角标/Deletable、上传中遮罩/失败描边、计数/删除/延迟选图守卫/source/onRemove/onChange 均不改。示例 `samples/mobile/demos_extra.go:936` ImageUploaderDemo 在 ImageUploaderDeletable(true) 后显式加 `ImageUploaderShowUpload(true)`，覆盖导出且默认画面/行为不变。

### 224.3 实测与验证

- `ant-mobile/uiux_imageuploader_show_upload_test.go:10 TestUIUXMobileImageUploaderShowUpload`（Light、100×100 空列表；220×100 一图；300×100 满 maxCount3；内联 SVG 80×40 上红下蓝、每格80×80、列 gap12）：
  - 空列表：默认与 `ImageUploaderShowUpload(true)` 整图 `bytes.Equal`；false 与默认不同；默认添加格中心 (40,40) 非白（探针 `{153,153,153}`），false `(40,40)` 纯白 `{255,255,255}`；`AccessByRole(RoleButton, ImageUploaderAdd)` 默认有、false 无；默认 Click(Add) 调用 Source 一次（sourceCalls=1），false Click 报无按钮（probe: no element labeled "添加图片" among []）且 sourceCalls=0。
  - 一个 Item：false 与默认不同，探针差异6396像素、bbox `(92,0)-(171,79)` 恰为第二格 80×80 添加格（第一格 x0..79 + gap12）；测试断言全部差异限于 x92..171/y0..79。默认添加格中心 (136,40) 非白（探针 `{153,153,153}`），false 白；首图像素 (40,5)/(40,40)/(40,50)、gap (90,40)/(80,40)、空白 (200,40) 两图相等；Add 角色默认有/false无；false 下 ImageUploaderDelete 角色仍在。
  - 满 maxCount3：默认与 `ImageUploaderShowUpload(false)` 整图 `bytes.Equal`（两者均无添加格/Add 角色），说明 false 不破坏满额状态。
  - 新测与既有 `TestImageUploader`/`TestImageUploaderNilSignal`/`TestImageUploaderButtonAccessibleNames`/`TestImageUploaderLatePickCannotExceedMaxCount`/`TestUIUXMobileImageUploaderDeletable`/`TestUIUXMobileImageUploaderImageFit` PASS `1.241s`（`.audit/r216-imageuploader-show-upload-formal.log`）；完整 ant-mobile `22.108s` PASS、samples/mobile `2.129s` PASS；gofmt、diff-check、vet、internal check、lint **0 issues**；apidiff 完整日志只有 Compatible changes（本轮 `ImageUploaderShowUpload: added`，另含前轮未入基线项）、**无 Incompatible**；docsite 覆盖 `5.484s` PASS。golden 桌面1556/移动16不变，无 r216 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant20.703s、ant-mobile38.006s、samples44.718s、samples/mobile4.053s、docs/tutorial68.134s、habit-mobile11.915s、gallery6.801s、gallery-mobile2.715s、tools/docsite16.620s，其它包均ok）；第二次最终全仓全绿（ant27.673s、ant-mobile42.391s、samples47.197s、samples/mobile4.051s、docs/tutorial65.064s、habit-mobile17.978s、gallery7.679s、gallery-mobile2.515s、tools/docsite23.878s，其它包均ok）。

### 224.4 边界

- 只新增 `ImageUploaderShowUpload(bool)`（默认 true）：false 仅隐藏未满 maxCount 时的添加格及其读屏/点击路径，不删除已选图、不改 maxCount/columns/删除/上传/遮罩/ImageFit；已满额与默认一致。不新增 preview、deleteIcon、multiple、accept、capture、beforeUpload、onDelete、onUploadQueueChange、renderItem、showFailed、disableUpload 等 props，也不提供 upload 函数式自定义内容。（注：Round217 §225 已新增 `ImageUploaderDeleteIcon(string)`；此处 deleteIcon 边界仅指 Round216 当轮。）
- 未测 Dark/Compact/HighContrast/自定义主题 token 变化、RTL/RM/DPR、上传中/失败格与 false 叠加、多行超一行的 slots 计算（仅空列表/单行一图/满3图）、动态修改 Option、false 下 Source 回调经由其它入口、禁用/其他列数/不同格子尺寸、Source 点选后追加的完整流程、网络图加载。测试仅 Light 100/220/300 宽、同一内联红蓝 SVG、空列表/一图/满 maxCount、默认/显式 true 相等、false 差异与角色/Source 计数。无新截图/golden。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 225. Round 217：ant-mobile ImageUploader 补齐 deleteIcon（新 Option ImageUploaderDeleteIcon(svg string)；空串/解析失败回落 IconCloseOutline；仍 TextLightSolid 8DIP 在14×14角标；删除/其它不变）（2026-12-27，goal round 217）

### 225.1 对照、真实发现

- antd-mobile 5.43.0 `image-uploader/image-uploader.d.ts` 有 `deleteIcon?: ReactNode`；`image-uploader.js:18-20` 默认 `deleteIcon: React.createElement(CloseOutline,{className:"adm-image-uploader-cell-delete-icon"})`；`:176/:202` 将 `props.deleteIcon` 传给 PreviewItem；`preview-item.js:45-48` delete span 的子节点即 `deleteIcon`。CSS：`.adm-image-uploader-cell-delete` 为 14×14、rgba(0,0,0,.7)、左下 12px 圆角、font-size8、白色；`.cell-delete-icon` 绝对定位 left4/top3。本轮前本地 `uploader.go` rm.Children 固定 `Icon(IconCloseOutline, IconColor(tok.TextLightSolid), IconSizeDIP(8))`（旧行205），uploaderConfig 没有 deleteIcon 入口。

### 225.2 实现

- `ant-mobile/uploader.go:43` uploaderConfig 增 `deleteIcon string`；`:89-94` 新 Option `ImageUploaderDeleteIcon(svg string)`（对应 antd-mobile deleteIcon，本地只收 SVG 字符串）。`:212-218` rm.Children 先取 `deleteIcon := cfg.deleteIcon`，用 `parseSVG` 校验：空串或解析失败回落内置 `IconCloseOutline`，成功则替换；随后仍 `Icon(deleteIcon, IconColor(tok.TextLightSolid), IconSizeDIP(8))`，沿用 TextLightSolid 色、8 DIP尺寸和14×14角标内位置。
- 只替换角标内图形；不改 14×14 角标底/黑70%/左下12px圆角、Label/ImageUploaderDelete无障碍名、OnClick→onRemove、deletable 门禁、ImageFit/ShowUpload/上传遮罩/计数。示例 `samples/mobile/demos_extra.go:937` ImageUploaderDemo 在 ImageUploaderShowUpload(true) 后显式加 `ImageUploaderDeleteIcon("")`，覆盖导出且默认画面/行为不变。

### 225.3 实测与验证

- `ant-mobile/uiux_imageuploader_delete_icon_test.go:10 TestUIUXMobileImageUploaderDeleteIcon`（Light、100×100、一个 Item、内联 SVG 80×40 上红下蓝）：未传、`ImageUploaderDeleteIcon("")`、`ImageUploaderDeleteIcon("not svg")` 三者整图 `bytes.Equal`；`ImageUploaderDeleteIcon(IconHeartFill)` 与默认不同。
- 自定义 HeartFill 差异52像素，bbox `(69,3)-(76,10)`，恰为14×14角标内的8×8图标区；测试断言全部差异限于 x69..76/y3..10。探针：默认 `(73,6)` 为抗锯齿 `{180,148,148}`，自定义为纯白 `{255,255,255}`；角标底/缩略图 `(68,2)/(74,2)/(70,10)/(78,12)/(40,5)/(40,50)` 两图相等。
- 自定义图标下 `AccessByRole(RoleButton, loc().ImageUploaderDelete)` 仍为真；`Click(loc().ImageUploaderDelete)` 成功且 OnRemove 计数1（removed=1），移除按钮 Label 与点击路径不变。
- 新测与既有 `TestImageUploader`/`TestImageUploaderNilSignal`/`TestImageUploaderButtonAccessibleNames`/`TestImageUploaderLatePickCannotExceedMaxCount`/`TestUIUXMobileImageUploaderDeletable`/`TestUIUXMobileImageUploaderImageFit`/`TestUIUXMobileImageUploaderShowUpload` PASS `1.201s`（`.audit/r217-imageuploader-delete-icon-formal.log`）；完整 ant-mobile `18.286s` PASS、samples/mobile `1.540s` PASS；gofmt、diff-check、vet、internal check、lint **0 issues**；apidiff 完整日志只有 Compatible changes（本轮 `ImageUploaderDeleteIcon: added`，另含前轮未入基线项）、**无 Incompatible**；docsite 覆盖 `4.316s` PASS。golden 桌面1556/移动16不变，无 r217 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant27.601s、ant-mobile42.512s、samples49.013s、samples/mobile2.931s、docs/tutorial67.190s、habit-mobile19.938s、gallery10.994s、gallery-mobile5.673s、tools/docsite21.447s，其它包均ok）；第二次最终全仓全绿（ant28.125s、ant-mobile39.886s、samples48.250s、samples/mobile5.160s、docs/tutorial66.264s、habit-mobile19.051s、gallery8.140s、gallery-mobile2.212s、tools/docsite35.970s，其它包均ok）。

### 225.4 边界

- 只新增 `ImageUploaderDeleteIcon(svg string)` 替换角标内的移除图标；只收 SVG 源码字符串，不收任意 ReactNode/组件/元素/函数；空串或解析失败回落 IconCloseOutline；固定 TextLightSolid 色与8 DIP尺寸并限定既有角标内，不提供自定义颜色/尺寸/位置、不改角标底/圆角/大小或删除按钮显隐（deletable 在 Round215 §223 已有）。不改 OnRemove/Delatable/ImageFit/ShowUpload/上传/计数/遮罩。
- 未测 Dark/Compact/HighContrast/自定义主题 token 变化、RTL/RM/DPR、其它图标/多元素/非方形SVG/更多解析异常、上传中/失败/空图与自定义图标叠加、不同角标/尺寸、禁用、多个 item、删除后信号更新、网络图加载。测试仅 Light 100×100、一个普通 Item 的80×40内联红蓝 SVG、默认/空串/无效/HeartFill 与一次删除点击。无新截图/golden。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 226. Round 218：ant-mobile Card 补齐 onHeaderClick 与 onBodyClick（新 Option CardOnHeaderClick/CardOnBodyClick；区域回调+手动根回调对齐上游冒泡；footer 只根；旧根行为不变）（2026-12-27，goal round 218）

### 226.1 对照、真实发现

- antd-mobile 5.43.0 `card/card.d.ts` 有 `onHeaderClick?: (event)=>void`、`onBodyClick?: (event)=>void`（另有 onHeaderStyle/bodyStyle 等）；`card.js` renderHeader 返回 `div onClick:props.onHeaderClick`（仅 `props.title || props.extra` 时；本地 header 还包括 subtitle），renderBody 返回 `div onClick:props.onBodyClick`（仅 `props.children`），根 div `onClick: props.onClick`。React 事件冒泡，所以点击 header/body 时区域回调与根 onClick 都触发。本轮前本地 `card.go` 只支持 `CardOnClick`，header 与 section 没有 OnClick，也无区域回调入口。
- 实测 MyGo `OnClick` 不向父级冒泡：临时 probe（已删）中，带 OnClick 的子 Box 与父 Box；点子 Box 后 child=1、root=0。因此实现区域回调时必须显式模拟根回调，否则同时设置根回调会丢失点击。

### 226.2 实现

- `ant-mobile/card.go:25-26` cardConfig 增 `onHeader func()`、`onBody func()`；`:58-65` 新 Option `CardOnHeaderClick(fn func())`/`CardOnBodyClick(fn func())`（对应 antd-mobile onHeaderClick/onBodyClick；本地回调无 React event 参数）。`:173-180` 在 header.Children 后按 `cfg.onHeader != nil` 挂 `header.OnClick(func(){ cfg.onHeader(); if cfg.onClick != nil { cfg.onClick() } })`；`:191-198` 在 section.Children(body) 后按 `cfg.onBody != nil` 挂同样调用 `cfg.onBody()` 再根 `cfg.onClick()` 的 `section.OnClick`。区域 handler 和根 handler 各调用一次（手动模拟上游冒泡）。
- 根 `CardOnClick` 的 Focusable/RoleButton/OnKey/OnClick/按压态逻辑保持原样；仅区域回调非 nil 时挂区域点击，nil/未传不挂。header 区域为标题行（title/subtitle/extra 任一非空，保持本地既有 header 条件），body 仅 `body != nil`；footer 无区域回调，点 footer 仅走根 `CardOnClick`。未改绘制/布局/圆角按压样式，未新增区域专属焦点/键盘/role/按压态；不改变既有 CardIcon/CardFlush/CardBackground/CardAriaLabel 等。示例 `samples/mobile/demos_more.go:314-315` CardDemo 显式加 `CardOnHeaderClick(nil)`、`CardOnBodyClick(nil)`，nil 不挂 handler，默认画面/交互不变。

### 226.3 实测与验证

- `ant-mobile/uiux_card_region_clicks_test.go:9 TestUIUXMobileCardRegionClicks`（Light、300×180；CardTitle("卡片标题")、CardFooter("页脚文字")、body `ui.Text("卡片正文")`、CardAriaLabel("测试卡")）。通过 `Find(可见文字)` 的 Rect 中心 ClickAt，分别点标题/正文/页脚：
  - 区域回调 + 根 CardOnClick：标题 → `{header:1, root:1}`；正文 → `{header:1, body:1, root:2}`；页脚 → `{header:1, body:1, root:3}`（页脚只根）。
  - 仅区域回调：标题 → header1；正文 → body1；页脚 → 计数不变（无根回调）。
  - 仅根 CardOnClick（旧行为）：标题/正文/页脚依次只使 root 1/2/3，header/body 始终0。
  - 探针显示标题可见文本 Rect 为 (12,12)–(288,33) 区域中心可命中，正文/页脚在各自区域；没有 CardOnClick 时 Find("卡片标题") 直接返回可见文本 Rect，有根回调且 root 自动标签取标题时 Find 返回整卡 button（测试通过 CardAriaLabel 区分）。
- 新测与既有 `TestA11yCardKeyboard`/`TestCard`/`TestCardExtensions`/`TestCardFlushKeepsHeaderFooterPadding`/`TestCardFlushClipsFullBleedChild`/`TestCardCustomBackgroundPressedDoesNotFlashGray`/`TestUIUXMobileCardIcon` PASS `1.320s`（`.audit/r218-card-region-clicks-formal.log`）；完整 ant-mobile `14.794s` PASS、samples/mobile `1.647s` PASS；gofmt、diff-check、vet、internal check、lint **0 issues**；apidiff 完整日志只有 Compatible changes（本轮 `CardOnBodyClick`/`CardOnHeaderClick` both added，另含前轮未入基线项）、**无 Incompatible**；docsite 覆盖 `3.558s` PASS。golden 桌面1556/移动16不变，无 r218 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant25.461s、ant-mobile43.042s、samples51.450s、samples/mobile3.990s、docs/tutorial66.988s、habit-mobile18.002s、gallery9.997s、gallery-mobile4.618s、tools/docsite16.497s，其它包均ok）；第二次最终全仓全绿（ant29.362s、ant-mobile45.916s、samples51.369s、samples/mobile6.716s、docs/tutorial60.561s、habit-mobile16.073s、gallery9.908s、gallery-mobile2.601s、tools/docsite21.628s，其它包均ok）。

### 226.4 边界

- 只新增 `CardOnHeaderClick(func())`/`CardOnBodyClick(func())` 两个指针点击回调，回调不带 React 事件对象；不新增 headerStyle/bodyStyle/className 等其它 Card props；不改变根 CardOnClick 的键盘/role/按压态，也未给区域回调新增焦点/Role/按压态。MyGo OnClick 命中最近 handler 且不冒泡，区域 handler 内手动调用根一次仅为模拟上游 root 冒泡；body 内若含自有 OnClick 的按钮等子节点，其点击仍只命中最内层 handler，不会调用 onBodyClick 或根（本模型限制）；footer 不触发区域回调。
- 未测 Dark/Compact/HighContrast/自定义主题 token 变化、RTL/RM/DPR、键盘/读屏对区域回调的支持、subtitle-only/extra-only/无 body/空 body/flush/自定义背景/圆角/描边组合、长标题/多行换行、连续多次点击、嵌套交互子控件、事件阻止/多次回调、pointer 按下/抬起状态。测试仅 Light 300×180、标准 Card（title/footer/body/aria），三组回调场景与标题/正文/页脚各一次点击。无新截图/golden。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 227. Round 219：ant-mobile Popup 补齐 mask/showMask（新 Option PopupShowMask(bool)，默认 true；false 不渲染 Mask/遮罩淡入与遮罩点击；本体/位置/圆角/关闭图标/焦点链路不变）（2026-12-28，goal round 219）

### 227.1 对照、真实发现

- antd-mobile 5.43.0 `popup/popup-base-props.d.ts` 的 `PopupBaseProps` 有 `mask?: boolean`；`popup-base-props.js:3` 的 `defaultPopupBaseProps` 在 `:10` 定义 `mask: true`。`popup.js:78` 用 `props.mask && React.createElement(Mask, {...})` 条件渲染遮罩。本轮前本地 `ant-mobile/popup.go` 在 `ui.For` 的每行无条件 `mask := Mask()`，只在其内部按 `cfg.closeOnMask` 决定是否挂点击；没有配置字段/选项关闭遮罩或其淡入淡出。
- `CenterPopup` 经 `Popup(..., PopupPositionOf(PopupCenter))` 共用同一 Mask 分支，所以本轮一个 `PopupShowMask` 同时覆盖普通位置与居中入口；不新增 CenterPopup 专属选项。上游尚有 afterClose/afterShow/bodyStyle/bodyClassName/destroyOnClose/disableBodyScroll/forceRender/getContainer/maskStyle/maskClassName/onMaskClick/stopPropagation/closeIcon/onClick 等其它 PopupBase props，本轮不补。（注：Round239 §247 已新增 PopupOnMaskClick；此处 onMaskClick 边界仅指 Round219 当轮。）

### 227.2 实现

- `ant-mobile/popup.go:41` `popupConfig` 增 `showMask bool`；`:50-52` 在 `PopupCloseOnMaskClick` 后新增 `PopupShowMask(b bool) PopupOption { return func(c *popupConfig) { c.showMask = b } }`（默认开的开关型 bool 选项，对应上游 mask）。`:117` 初始化为 `popupConfig{position: PopupBottom, showMask: true}`；`:176-196` 把既有 `mask := Mask()`、`mask.Style(Animate(maskSpring, Opacity)/Exit(Opacity 0))` 与 `cfg.closeOnMask` 的 OnClick 整块包入 `if cfg.showMask {}`。false 时不创建 Mask（无遮罩绘制、无遮罩淡入/淡出、无遮罩点击命中）。
- 不改 body 的位置/滑入滑出/圆角、关闭图标（PopupShowCloseIcon 与 CenterPopup 右上角）、OnClose/closeOnMaskFn/CloseOnSwipe、hover/按压等其它逻辑；不改共享 Mask/MaskColor/MaskOpacity API。`samples/mobile/demos.go:333-335` PopupDemo 的底部 Popup 在既有 ShowCloseIcon/CloseOnMaskClick 后显式加 `antmobile.PopupShowMask(true)`，默认画面/交互不变，并覆盖新导出。

### 227.3 实测与验证

- `ant-mobile/uiux_popup_show_mask_test.go:11 TestUIUXMobilePopupShowMask`（Light、390×240、PopupBottom；正文为宽 Fill/高80、居中的 `ui.Text("弹层内容")`；三组均带 `PopupCloseOnMaskClick(true)` 与 OnClose 计数）：
  - 未传（默认）、`PopupShowMask(true)`、`PopupShowMask(false)` 图像均为 390×240；默认与显式 true 整图 `bytes.Equal`，默认与 false 不同。三者 `Find("弹层内容")` 的 Rect 全等（probe 日志 `{X:169 Y:191.42114 W:52 H:17.157715}`），正文位置不变。
  - 默认 vs false 逐像素差异恰为 `n=62400`、bbox `(0,0)–(389,159)`，即正文上方 390×160 的遮罩区；正文 y160..239 的采样 `(10,160)/(195,160)/(195,200)/(389,239)` 均相等。遮罩点 `(10,10)` 默认 `{115,115,115,255}`（55% 黑叠白底），false 为 `{255,255,255,255}`（露白底）。
  - closeOnMask=true 时默认与显式 true 点 `(20,20)` 后 open=false、OnClose=1；false 点同一原遮罩区后 open=true、OnClose=0（不关闭、不触发回调）。
  - false 且 `PopupShowCloseIcon(true)`：`AccessByRole(ui.RoleButton, loc().Close)` 仍找到关闭按钮；点击后 open=false、OnClose=1。false 下正文放 `ButtonBase`（Label/Text "弹层按钮"，宽 Fill 高80，OnClick 计数）：点击成功次数1、open 仍 true。
  - CenterPopup 带 `PopupShowMask(false)`、closeOnMask=true、OnClose：正文 "居中弹层内容" 仍显示；`(10,10)` 为白底；点 `(20,20)` 后 open=true、closed=0，确认共用路径的 false 同样无遮罩/无遮罩点击。
- 新测 PASS `0.05s`，新测加既有 Popup 相关测试 PASS `5.917s`（`.audit/r219-popup-show-mask-formal.log`；含 TestPopup/TestPopupMaskClose/TestCenterPopup/TestCenterPopupCloseIcon/TestPopupCloseIconAboveContent/TestPopupModalFocusTrapAndRestore/TestUIUXMobilePopupSpringMotion/ReopenDuringExit/测试 CloseOnSwipe 等，均无回归）。完整 ant-mobile `21.873s` PASS、samples/mobile `2.198s` PASS；gofmt、`git diff --check`、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues 全过；apidiff 完整日志只有 Compatible changes（本轮 `PopupShowMask: added`，另含前轮未入基线项）、**无 Incompatible**；`TestSamplesCoverExportedAPI` PASS `5.440s`。golden 桌面1556/移动16不变，无 r219 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant24.477s、ant-mobile40.077s、samples53.142s、samples/mobile3.374s、docs/tutorial64.401s、habit-mobile13.199s、gallery11.363s、gallery-mobile5.387s、tools/docsite27.061s，其它包均ok）；第二次最终全仓全绿（ant23.986s、ant-mobile37.376s、samples45.587s、samples/mobile3.776s、docs/tutorial61.062s、habit-mobile14.199s、gallery6.414s、gallery-mobile7.038s、tools/docsite23.483s，其它包均ok）。

### 227.4 边界

- 只新增 `PopupShowMask(b bool)` 遮罩显隐开关（默认 true）；false 不创建 Mask，去掉遮罩绘制/淡入淡出/遮罩点击，保留弹层本体、位置、圆角、进场/退场、关闭图标、OnClose/closeOnMaskFn/CloseOnSwipe 与既有实现；不改共享 Mask/MaskColor/MaskOpacity。不新增 afterClose/afterShow/bodyStyle/bodyClassName/destroyOnClose/disableBodyScroll/forceRender/getContainer/maskStyle/maskClassName/onMaskClick/stopPropagation/closeIcon/onClick 等其它 PopupBase props（注：Round220 §228 已新增 PopupCloseIcon(svg string)；此处 closeIcon 边界仅指 Round219 当轮）。（注：Round239 §247 已新增 PopupOnMaskClick；此处 onMaskClick 边界仅指 Round219 当轮）。false 不是关闭弹层，也不是切换到非模态：Overlay/Modal/焦点管线未改，但本轮未复测 false 下的焦点陷阱、背景阻断或读屏顺序；只验证原遮罩区点击不关闭、关闭图标与正文按钮可用。
- 未测 Dark/Compact/HighContrast/自定义主题 token、RTL/RM/DPR、Top/Left/Right 方向和不同窗口尺寸、不同内容高度/滚动/安全区；CenterPopup 仅验证 false 的内容/左上白底/点击不关闭，未测其默认与 true 的整图相等、关闭图标或 false+图标组合；未测遮罩/弹层动画中间帧、退场中重开/快速反复开关、closeOnSwipe 与 showMask 组合、多弹层、MaskColor/MaskOpacity 与 false 组合、键盘/Esc/读屏焦点、背景控件点击阻断、动态 Option 修改。测试仅 Light 390×240、底部80高文字正文与一次内容按钮点击、false 下关闭图标一次、CenterPopup false 一组。无新截图/golden。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 228. Round 220：ant-mobile Popup 补齐 closeIcon（新 Option PopupCloseIcon(svg string)；空串/解析失败回落 IconCloseOutline；18DIP Weak、26×26命中区/定位/关闭不变；底部与 Center 生效）（2026-12-28，goal round 220）

### 228.1 对照、真实发现

- antd-mobile 5.43.0 `popup/popup-base-props.d.ts:11` 有 `closeIcon?: ReactNode`、`:22` `showCloseButton?: boolean`；`popup-base-props.js:2` 引入 `CloseOutline`，`:5` 默认 `closeIcon: React.createElement(CloseOutline, null)`、`:11` `showCloseButton: false`。`popup.js:114-122` 在 `props.showCloseButton` 为真时渲染带 `adm-popup-close-icon` 类的 anchor，其子节点就是 `props.closeIcon`。所以 closeIcon 只控制关闭按钮内的图形，且仅在显示关闭按钮时出现。
- 本轮前本地已有 `PopupShowCloseIcon(bool)`，但 `popupCloseIcon` 内固定 `Icon(IconCloseOutline, IconColor(tok.Weak), IconSizeDIP(18))`，没有自定义入口。该共享 helper 被 Bottom/Top/Left/Right 与 CenterPopup 两处调用；Round219 §227.4 边界列出 closeIcon 尚未新增，本轮补上并在该旧边界加指针。

### 228.2 实现

- `ant-mobile/popup.go:37` `popupConfig` 增 `closeIcon string`；`:67-71` 在 `PopupShowCloseIcon` 后新增 `PopupCloseIcon(svg string) PopupOption { return func(c *popupConfig) { c.closeIcon = svg } }`（对应上游 closeIcon，本地只收 SVG 源码字符串）。`:392-396` 在共享 `popupCloseIcon` 的 icon.Children 内取 `closeIcon := cfg.closeIcon`，经 `parseSVG` 校验，空串/解析失败回落 `IconCloseOutline`，仍用 `Icon(closeIcon, IconColor(tok.Weak), IconSizeDIP(18))`。
- 只替换关闭按钮的内部图形：既有 26×26 命中区（18DIP 图标 + sp4 padding）、距角 8 DIP（Bottom/Top 右下/右上，Left 内侧右上，Right 内侧左上，Center 右上）、Weak 前景色、Label `loc().Close`、点击令 open=false 并调用 OnClose 都不变。`popupCloseIcon` 只在 `cfg.showCloseIcon` 为真时调用，故单独设 `PopupCloseIcon` 不会显示图标；CenterPopup 共用 helper，`PopupCloseIcon` 经其 PopupOption 透传即生效。不改 PopupShowMask/Mask 等其它逻辑。
- `samples/mobile/demos.go:334` PopupDemo 底部 Popup 在 `PopupShowCloseIcon(true)` 后显式加 `antmobile.PopupCloseIcon("")`，覆盖新导出、空串回落，默认画面/交互不变。

### 228.3 实测与验证

- `ant-mobile/uiux_popup_close_icon_test.go:11 TestUIUXMobilePopupCloseIcon`（Light、390×240；PopupBottom 内容为 Width Fill/Height80 居中 `ui.Text("弹层内容")`；均开 PopupShowCloseIcon(true)，OnClose 计数）：
  - 未传、`PopupCloseIcon("")`、`PopupCloseIcon("not svg")` 三者整图 `bytes.Equal`（回落 CloseOutline）；`PopupCloseIcon(IconHeartFill)` 与默认不同。默认与自定义 `Find(loc().Close)` 都为 `{X:356,Y:168,W:26,H:26}`（390-8-26=356、底部正文 y=160 时 160+8=168）。
  - 默认 vs HeartFill 逐像素差异 `n=193`、bbox `(361,173)–(376,188)`，在26×26命中区扣4px padding的内容区 `(360..377,172..189)` 内，仅图标笔画变化，不碰按钮底/其它内容。自定义 HeartFill 中心 `(370,184)` 为 `{153,153,153,255}`（Light Weak），默认 CloseOutline 同点是空心白 `{255,255,255,255}`；按钮/外边采样 `(356,168)/(360,172)/(381,193)/(389,193)/(370,239)` 两图相等。
  - 自定义图标仍有 `AccessByRole(ui.RoleButton, loc().Close)`，`Click(loc().Close)` 成功，Frame 后 open=false、OnClose=1。
  - 未显示关闭图标（默认 false）时，未传与 `PopupCloseIcon(IconHeartFill)` 整图 `bytes.Equal`；两者 `AccessByRole(RoleButton, Close)` 都不存在，证明该 Option 不自行显示按钮。
  - CenterPopup 共用 helper：默认与 HeartFill 的关闭按钮 Rect 都是 `{X:301,Y:88,W:26,H:26}`；差异 `n=193`、bbox `(306,93)–(321,108)` 仅在图标内部；点击自定义图标后 open=false、OnClose=1。
- 新测 PASS `0.03s`，新测加既有 Popup 相关测试 PASS `4.871s`（`.audit/r220-popup-close-icon-formal.log`）；完整 ant-mobile `21.266s` PASS、samples/mobile `2.422s` PASS；gofmt、`git diff --check`、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues 全过；apidiff 完整日志只有 Compatible changes（本轮 `PopupCloseIcon: added`，另含前轮未入基线项）、**无 Incompatible**；`TestSamplesCoverExportedAPI` PASS `5.693s`。golden 桌面1556/移动16不变，无 r220 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant26.130s、ant-mobile42.936s、samples53.605s、samples/mobile8.308s、docs/tutorial71.841s、habit-mobile17.876s、gallery9.714s、gallery-mobile5.177s、tools/docsite27.273s，其它包均ok）；第二次最终全仓全绿（ant28.418s、ant-mobile44.007s、samples62.298s、samples/mobile9.084s、docs/tutorial89.286s、habit-mobile25.733s、gallery6.262s、gallery-mobile9.005s、tools/docsite41.517s，其它包均ok）。

### 228.4 边界

- 只新增 `PopupCloseIcon(svg string)` 替换关闭按钮内的图形；只收 SVG 源码字符串，不收任意 ReactNode/组件/元素/函数；空串或解析失败回落 IconCloseOutline；固定 Weak 色与 18DIP、沿用既有26×26命中区与位置，不提供颜色/尺寸/位置覆盖或自定义点击/关闭回调；不新增 afterClose/afterShow/bodyStyle/bodyClassName/destroyOnClose/disableBodyScroll/forceRender/getContainer/maskStyle/maskClassName/onMaskClick/stopPropagation/onClick 等其它 PopupBase props。（注：Round239 §247 已新增 PopupOnMaskClick；此处 onMaskClick 边界仅指 Round220 当轮。）仅 `PopupShowCloseIcon(true)` 时渲染，不改显隐默认/false语义；不改变 PopupShowMask/Mask、圆角、位置、进场退场、正文、关闭回调或 CenterPopup 共享路径。
- 未测 Dark/Compact/HighContrast/自定义主题 token、RTL/RM/DPR、Top/Left/Right 方向与不同窗口尺寸/内容高度/滚动/安全区/关闭图标与内容重叠；未测与 PopupShowMask(false)、closeOnSwipe、Dialog/Modal、动画中间帧/退场重开/多弹层/连续点击组合，键盘/读屏焦点激活，以及空串/无效SVG/非方形/多元素/更多解析异常之外的自定义图形。测试仅 Light 390×240 的 Bottom 与 CenterPopup 默认/HeartFill（193像素差异、Weak 色、命中区、点击关闭）及未显示时整图一致。无新截图/golden。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 229. Round 221：ant-mobile SearchBar 补齐 onClear（新 Option SearchBarOnClear(func())；仅清除按钮点击按 query清空→OnChange→OnClear 触发，取消 clearOnCancel 清空不误触发；默认画面不变）（2026-12-28，goal round 221）

### 229.1 对照、真实发现

- antd-mobile 5.43.0 `search-bar/search-bar.d.ts` 的 `SearchBarProps` 通过 `Pick<InputProps, ... | onClear ...>` 继承 `onClear`；`search-bar.js:103` 把 `onClear: mergedProps.onClear` 直传内部 Input。`input/input.js:127-143` 的清除按钮 onClick 先 `setValue('')` 再调用 `mergedProps.onClear`（`setValue` 会经 SearchBar 的 `onChange: setValue` 触发 OnChange），即清除按钮路径是清空→OnChange→OnClear。
- `search-bar.js:60-66` 取消按钮在 `clearOnCancel` 为真时调用 `inputRef.current.clear()`，再 blur/onCancel；`input/input.js:31-34` 的 imperative `clear` 只 `setValue('')`，不调用 onClear。因此取消清空只触发 OnChange（如有）与 OnCancel，不触发 OnClear。本轮前本地 SearchBar 配置只有 onChange/onSubmit/onCancel，没有 onClear；Input 已在 Round187 §195 补 `InputOnClear`，SearchBar 的继承入口是明确遗漏。清除按钮本身已有，本轮只补回调。

### 229.2 实现

- `ant-mobile/input.go:351` `searchBarConfig` 增 `onClear func()`；`:370-376` 在 SearchBarOnChange 后新增 `SearchBarOnClear(fn func()) SearchBarOption`（无参回调，对应上游 onClear）。`:567-578` SearchBar 清除按钮的 OnClick：先 `query.Set("")`、再既有 `cfg.onChange()`，然后新增 `if cfg.onClear != nil { cfg.onClear() }`，最后保持既有 `if wasFocused { field.Focus() }`。因此 OnClear 内 `query.Peek()` 已是空串，OnChange 先于 OnClear；未改清除按钮显示条件/图标/焦点/只读等既有逻辑。
- 仅此清除按钮点击路径调用 `cfg.onClear`：取消按钮的 clearOnCancel 分支（`:596-607`）不调用；程序 `query.Set("")` 不调用；clearable=false 无按钮也不是其它触发入口。取消按钮仍按 clearOnCancel 清空/保留 + OnChange/OnCancel，默认 nil 无回调，视觉不变。示例 `samples/mobile/demos_more.go:98-99` SearchBarDemo 显式加 `antmobile.SearchBarOnClear(nil)`，覆盖新导出且默认画面/交互不变。

### 229.3 实测与验证

- `ant-mobile/uiux_searchbar_onclear_test.go:9 TestUIUXMobileSearchBarOnClear`（Light、390×80、query "abc"、占位 "搜"、ShowCancel(true)、OnChange/OnClear/OnCancel 计数与事件顺序；OnClear 记录 `query.Peek()`）：
  - Focus("搜")、Click(loc().Clear)、Frame：query=""、changes=1、clears=1、cancels=0、OnClear 所见 query=""、事件顺序 `[change clear]`；仍 `Focused("搜")==true`；清除按钮已消失。
  - `q.Set("xy")` 后 clears 仍1（程序设置不触发）；再次 Click 清除：query=""、changes=2、clears=2、cancels=0；顺序长度4且再次 `change→clear`。
  - 取消 clearOnCancel=true（再从 "abc" 起步）：Click(loc().CancelSearch) 后 query=""、changes=1、clears=0、cancels=1（清空与 OnChange/OnCancel 照旧，但 OnClear 不误触发）。
  - 取消 clearOnCancel=false：Click 后 query 仍 "abc"、clears=0、cancels=1。
  - clearable=false：`Find(loc().Clear)` 不存在；Click 返回错误；程序 `Set("")` 再 `Set("xyz")` 后 clears=0。
- 新测 PASS `0.01s`，新测加既有 SearchBar/Input 相关测试 PASS `2.479s`（`.audit/r221-searchbar-onclear-formal.log`；含 TestSearchBar/TestSearchBarClearAndCancelTriggerOnChange/TestSearchBarHoldClearAndCancel/TestSearchBarClearVisible/TestInputClearTriggersOnChange/TestInputOnClear/TestUIUXMobileInputClearIcon/InputOnlyShowClearWhenFocus/InputOnClear/SearchBarCancelText/SearchBarClearOnCancel/SearchBarSearchIcon 等，均无回归）。完整 ant-mobile `28.138s` PASS、samples/mobile `4.072s` PASS；gofmt、`git diff --check`、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues 全过；apidiff 完整日志只有 Compatible changes（本轮 `SearchBarOnClear: added`，另含前轮未入基线项）、**无 Incompatible**；`TestSamplesCoverExportedAPI` PASS `5.620s`。golden 桌面1556/移动16不变，无 r221 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant24.152s、ant-mobile35.642s、samples48.614s、samples/mobile4.330s、docs/tutorial65.714s、habit-mobile18.824s、gallery10.683s、gallery-mobile3.849s、tools/docsite23.784s，其它包均ok）；第二次最终全仓全绿（ant25.827s、ant-mobile42.311s、samples58.525s、samples/mobile11.162s、docs/tutorial72.086s、habit-mobile18.828s、gallery7.214s、gallery-mobile2.836s、tools/docsite27.850s，其它包均ok）。

### 229.4 边界

- 只新增 `SearchBarOnClear(func())` 无参点击回调（对应上游 onClear）；只在清除按钮的清除点击中且 OnChange 之后触发，此时 query 已空；不触发于程序 Set、取消按钮的 clearOnCancel 清空（上游 Input ref.clear 不调用 onClear）、clearable=false 或清除按钮不存在。既有 SearchBarOnChange/OnSubmit/OnCancel、clearOnCancel/clearable/onlyShowClearWhenFocus/搜索图标/取消文案/焦点延迟/视觉不变；不新增 onSearch/onFocus/onBlur/onCompositionStart/onCompositionEnd/autoFocus/maxLength/showCancelButton 函数/input-without-icon 分支等其它 SearchBar props，也不改 InputOnClear/Input 清除或 TextArea（注：Round225 §233 已新增 `SearchBarMaxLength(int)`；此处 maxLength 边界仅指 Round221 当轮）。（注：Round226 §234 已新增 `SearchBarOnFocus`/`SearchBarOnBlur`；此处 onFocus/onBlur 边界仅指 Round221 当轮）。（注：Round227 §235 已新增 `SearchBarAutoFocus(bool)`；此处 autoFocus 边界仅指 Round221 当轮）。（注：Round228 §236 已新增 `SearchBarOnSearch(func(string))`；此处 onSearch 边界仅指 Round221 当轮）。（注：Round229 §237 已新增 `SearchBarShowCancelWhen(func(focus bool, value string) bool)`；此处 showCancelButton 函数边界仅指 Round221 当轮。）（注：Round230 §238 已新增 `SearchBarShowSearchIcon(bool)`；此处 input-without-icon 隐藏图标/内边距边界仅指 Round221 当轮。）
- 未测 Dark/Compact/HighContrast/自定义主题 token、RTL/RM/DPR、未聚焦时清除按钮点击的 OnClear/焦点、onlyShowClearWhenFocus 两态/ShowCancel(false)/禁用/长文本/窄宽/输入法组合、按住清除时的 OnClear 时机、连续快速点击、OnClear 内修改 query/异常/重入、OnChange 为 nil 时单独的 OnClear、不同语言/图标与查询宽度或清除按钮动画。测试仅 Light 390×80、默认字体、query "abc"、Focus("搜") 后的清除/取消/无按钮/程序 Set 路径。无新截图/golden。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 230. Round 222：ant-mobile Stepper 补齐 inputReadOnly（新 Option StepperInputReadOnly(bool)；只读时阻止键入并停用本地键盘步进，+/- 按钮/范围/OnChange/禁用语义保持，静态图不变）（2026-12-28，goal round 222）

### 230.1 对照、真实发现

- antd-mobile 5.43.0 `stepper/stepper.d.ts` 的 `BaseStepperProps` 含 `inputReadOnly?: boolean`；`stepper.js:197` 把它作为 `readOnly: inputReadOnly` 传给内部输入框。上游 Stepper 未绑定方向键步进；本地额外提供 OnKey ↑/↓/Home/End 步进（且修饰键不步进），所以在 inputReadOnly=true 时既要真正只读输入框，也要停用这段本地键盘步进，否则键盘仍可改值。
- 实现时实测到一个关键点：`ui.TextInput(text)` 返回 `*ui.TextInputElement`（其 `ReadOnly` 真正设编辑只读并同步辅助技术），但先 `.Style(...)` 后变量静态类型成为 `ui.Element`，此时 `ReadOnly` 只是辅助技术标注、不拦截 Type。初版在 field 上调用时 probe 显示 Access.ReadOnly=false 且 Type("9") 令文本 "3"→"39"、值→10；改为保留 TextInputElement 指针并在 `.Style` 前调用后，Access.ReadOnly=true、Type 无效（值仍3）。最终实现使用后者；不依赖只标无障碍的 Element.ReadOnly。

### 230.2 实现

- `ant-mobile/numeric.go:489` `stepperConfig` 增 `inputReadOnly bool`；`:505-510` 新 `StepperInputReadOnly(b bool) StepperOption`（对应 antd-mobile inputReadOnly，默认 false）。`:672-678` 先 `textInput := ui.TextInput(text)`，仅当 cfg.inputReadOnly 时调用 `textInput.ReadOnly(true)`（此时仍是 *ui.TextInputElement，真正阻止编辑且供读屏），随后 `field := textInput.Style(...)`；`:718` 的 OnKey 门禁增 `cfg.inputReadOnly`，true 时不再响应 ↑/↓/Home/End。
- 只改输入编辑与本地键盘步进语义：`+/-` 按钮仍按既有范围/步长归一并 `commit` 值、触发 StepperOnChange、同步展示文本；边界按钮 Disabled、整组 StepperDisabled 的淡化/不可聚焦、焦点下拉格式化文本、既有 OnFocus/OnChange 读取逻辑均保持。静态画面/尺寸/颜色不因只读改变（默认/false/true 整图一致）；只读仍可聚焦、可读屏（ReadOnly=true），与 StepperDisabled 不同。示例 `samples/mobile/demos_official.go:537` StepperOfficial 在 StepperStep 后显式加 `StepperInputReadOnly(false)`，覆盖导出且默认画面/交互不变。

### 230.3 实测与验证

- `ant-mobile/uiux_stepper_input_readonly_test.go:10 TestUIUXMobileStepperInputReadOnly`（Light、320×120、StepperRange(0,10)、StepperStep(1)、StepperAriaLabel("数量")、初值3、StepperOnChange 计数）：
  - 未传、`StepperInputReadOnly(false)`、`StepperInputReadOnly(true)` 三者 Image.Pix `bytes.Equal`（静态整图不变）。默认 AccessByRole(textfield,"数量").ReadOnly=false；true 时 ReadOnly=true、Focusable=true、Disabled=false、Value="3"。
  - 只读下 Focus("数量") 仍成功；依次按 Up/Down/Home/End 各次后 value 仍3、changes=0、Access/fieldValue 仍 "3"。再 Type("9")：value 仍3、changes=0、fieldValue 仍 "3"，Access 仍 ReadOnly=true、Value="3"（真正拦截键入）。
  - Click("增加")：3→4、changes=1、fieldValue "4"；Click("减少")：4→3、changes=2。`value.Set(10)` 后 Access 加/减按钮为 Disabled=true/false；再点击增加仍 value=10、changes=2（边界守卫保留）。
  - StepperInputReadOnly(true) + StepperDisabled(true)：AccessByRole 仍找到，ReadOnly=true、Disabled=true、Focusable=false（两种状态并存）。
- 新测 PASS `0.01s`，新测加既有 Stepper 相关测试 PASS `1.221s`（`.audit/r222-stepper-readonly-formal.log`；含 TestStepperA11yKeyboard/TestStepperStep/TestStepperRejectsNonFiniteInput/TestStepperLargeFiniteValueFormat/TestStepperNormalizeKeepsExtremeFiniteValue/TestSliderStepper/TestStepperNilSignal/TestStepperModifiedKeysDoNotStep，默认键盘步进/无边值/格式等均无回归）。完整 ant-mobile `22.427s` PASS、samples/mobile `2.169s` PASS；gofmt、`git diff --check`、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues 全过；apidiff 完整日志只有 Compatible changes（本轮 `StepperInputReadOnly: added`，另含前轮未入基线项）、**无 Incompatible**；`TestSamplesCoverExportedAPI` PASS `5.619s`。golden 桌面1556/移动16不变，无 r222 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant25.588s、ant-mobile38.869s、samples52.127s、samples/mobile10.686s、docs/tutorial73.978s、habit-mobile24.370s、gallery11.051s、gallery-mobile7.203s、tools/docsite29.655s，其它包均ok）；第二次最终全仓全绿（ant29.108s、ant-mobile42.307s、samples50.762s、samples/mobile4.855s、docs/tutorial69.443s、habit-mobile17.528s、gallery7.701s、gallery-mobile2.010s、tools/docsite24.825s，其它包均ok）。

### 230.4 边界

- 只新增 `StepperInputReadOnly(bool)` 编辑只读开关；true 真正阻止键入/粘贴类文本修改并停用本地 ↑/↓/Home/End 步进，但保留 `+/-` 按钮步进、OnChange、范围/步长归一、焦点、读屏 ReadOnly 语义与静态视觉；不是整组禁用（禁用仍用 StepperDisabled 的淡化/不可聚焦）。不新增 digits、formatter/parser、allowEmpty/stringMode、onFocus/onBlur、inputReadOnly 别名等其它 Stepper props；不改默认 false 的键盘步进、Slider/NumberInput/Rate 等其它数值控件。（注：Round242 §250 已新增 StepperDigits(int)，Round243 §251 已新增 StepperFormatter/StepperParser，Round244 §252 已新增 StepperOnFocus/StepperOnBlur；allowEmpty/stringMode 等仍未新增，此处边界其余项仅指 Round222 当轮。）
- 未测 Dark/Compact/HighContrast/自定义主题 token、RTL/RM/DPR、不同尺寸/宽度/小数/负数/极大值/非有限值/自定义 step 下的只读、Set 程序值后聚焦中显示、只读下粘贴/剪切/选择复制/输入法/长文本滚动、OnFocus/OnBlur 下多次切换焦点、readOnly+disabled 的按钮点击（仅验 Access 语义）、动态 Option 切换、连续快速点击、窄宽布局。测试仅 Light 320×120、整数范围0..10、step1、初值3、一次 Type、四个键、+/- 各一次、上限Disabled检查与一次 disabled 组合。无新截图/golden。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 231. Round 223：ant-mobile Rate 补齐 readOnly（新 Option RateReadOnly(bool)；只读时不可点击/拖动/键盘改值但保留 Focusable、ReadOnly 读屏、Range/Value 与正常颜色；disabled 语义不变）（2026-12-28，goal round 223）

### 231.1 对照、真实发现

- antd-mobile 5.43.0 `rate/rate.js:15-17` defaultProps `readOnly: false`、`allowClear: true` 等；`rate.js:31-32` useDrag 回调开头 `if (props.readOnly) return;`，命中后不拖动/点击改值；`:66` 根节点 `aria-readonly: props.readOnly`（根 role=radiogroup、每星 role=radio）；`:28-31` 每星加 `adm-rate-star-readonly` 类，而 `rate.css` 该规则仅 `cursor: unset`，不改颜色/尺寸/透明。因此 readOnly 不是颜色/布局变化，也不是 disabled。
- 本地 Rate 是已有 `RoleSlider` + Range/Value/Step（与上游 DOM radio 组不同），并扩展了 OnKey 方向键/Home/End/Backspace（clearable）与 OnPointer 点击/拖动改值；此前只有 `RateDisabled(bool)`，没有 `readOnly` 入口（Round207 §215 RateIcon 边界明确未补 readOnly）。本轮按本地既有 RoleSlider 语义实现只读：保留可聚焦与读屏范围/值，不实现星标 radio 组键盘模型；静态外观不变。

### 231.2 实现

- `ant-mobile/numeric.go:36` `rateConfig` 增 `readOnly bool`；`:57` 新 `RateReadOnly(b bool) RateOption { return func(c *rateConfig) { c.readOnly = b } }`（对应上游 readOnly，默认 false）。`:198-199` 仅 cfg.readOnly 时 `root.ReadOnly(true)`（RoleSlider 的 ReadOnly 辅助技术语义）；`:201-203` 非 disabled 时仍 `root.Focusable()`（只读也可聚焦读值）；`:204` 把原交互门禁改为 `if !cfg.disabled && !cfg.readOnly` 才挂 OnKey 与 OnPointer（点击/拖动/键盘步进/Backspace清零全部不挂载）；`:271` 原 else 改为 `else if cfg.disabled` 才 `root.Disabled(true).DimDisabled(false)`。默认 false 路径完全同旧行为；disabled+readOnly 同时保留 ReadOnly/Disabled 状态且不可聚焦。
- 只改变用户交互及读屏 ReadOnly 语义：不改颜色/星尺寸/半星几何/图标/Count/AllowHalf/Clearable 配置/OnChange/受控信号（程序 Set 仍更新显示）；`Rate` 与 `RateFloat` 共用 `rateOf`。示例 `samples/mobile/demos_official.go:563` RateOfficial 的整星 Rate 调用加 `antmobile.RateReadOnly(false)` 覆盖新导出，默认画面/交互不变。

### 231.3 实测与验证

- `ant-mobile/uiux_rate_readonly_test.go:10 TestUIUXMobileRateReadOnly`（Light、320×120、RateCount(5)、AriaLabel "评分"、整星初值3、Range0..5 Step1、OnChange 计数）：
  - 未传、`RateReadOnly(false)`、`RateReadOnly(true)` 三者 Image.Pix `bytes.Equal`（静态外观不变）。默认 Access ReadOnly=false/Focusable=true/Disabled=false/Value="3"；true 时 AccessByRole(RoleSlider,"评分") ReadOnly=true、Focusable=true、Disabled=false、Value="3"、Now=3、Max=5、Step=1。
  - 只读 Focus("评分") 成功；依次按 Right/Up/Left/Down/Home/End/Backspace 后 value 仍3、changes=0，且每键后 Access Value/Now 仍 "3"/3。
  - 只读点击 `(7,15)` 首星、`(51,15)` 第二星均不改值（value3、changes0）；FingerDown(7,15)→FingerMove(95,15)→FingerUp(95,15) Frame 后仍3、changes0。相同拖动在默认 Rate 上 value 变4、changes=1，证明同一手势路径正常可命中而只读被拦。
  - 只读时程序 `roValue.Set(4)` 后 Access Value="4"、Now=4、changes=0（程序更新仍生效）。RateFloat 3.5 + RateAllowHalf(true)+RateReadOnly(true)：Access ReadOnly=true/Focusable=true/Disabled=false/Value="3.5"/Step=0.5；Focus 成功，按 Right 与点击 `(7,15)` 后仍3.5、changes=0。
  - RateDisabled(true)（未设 readOnly）：Access ReadOnly=false、Disabled=true、Focusable=false；RateDisabled(true)+RateReadOnly(true)：Access ReadOnly=true、Disabled=true、Focusable=false。
- 新测 PASS `0.01s`，新测加既有 Rate 相关测试 PASS `1.319s`（`.audit/r223-rate-readonly-formal.log`；含 TestRateA11yKeyboard/TestRateIntAllowHalfNoPhantomOnChange/TestRateDefaultAriaLabelFromLocale/TestRate/TestRateHalf/TestUIUXMobileRateIcon，如默认键盘步进、半星点击清零、图标均无回归）。完整 ant-mobile `22.851s` PASS、samples/mobile `2.302s` PASS；gofmt、`git diff --check`、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues 全过；apidiff 完整日志只有 Compatible changes（本轮 `RateReadOnly: added`，另含前轮未入基线项）、**无 Incompatible**；`TestSamplesCoverExportedAPI` PASS `5.470s`。golden 桌面1556/移动16不变，无 r223 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant26.256s、ant-mobile43.862s、samples54.041s、samples/mobile3.975s、docs/tutorial72.197s、habit-mobile20.279s、gallery10.163s、gallery-mobile4.875s、tools/docsite31.094s，其它包均ok）；第二次最终全仓全绿（ant27.589s、ant-mobile45.450s、samples49.829s、samples/mobile3.769s、docs/tutorial71.401s、habit-mobile14.941s、gallery8.560s、gallery-mobile3.347s、tools/docsite20.987s，其它包均ok）。

### 231.4 边界

- 只新增 `RateReadOnly(bool)` 只读交互/读屏开关；true 不挂键盘或指针改值（含 clearable 的 Backspace/再点清零与拖动），保留 ReadOnly 语义、Focusable、Range/Value/Step/Now、当前分值、正常颜色与布局、程序 Set 更新；不是 RateDisabled，不设 Disabled/不可聚焦。不改既有 RateDisabled 路径、RateIcon 图形/半星/Count/AllowHalf/Clearable/OnChange/选中色动画；不新增 defaultValue、allowClear 别名、inactiveColor/starSize 等其它 props。上游 Rate 根 role=radiogroup、星 role=radio，本地既有 RoleSlider+Focusable/键盘扩展未重构，不声称与 radio DOM 键盘模型逐项一致。
- 未测 Dark/Compact/HighContrast/自定义主题 token、RTL/RM/DPR、Count 非5/0、只读下 AllowHalf 的更多值/拖动/Backspace/重复点击、clearable=false 与只读、RateIcon 自定义图只读、焦点/悬停颜色过渡、disabled+readOnly 的点击（仅 Access）、动态 Option、多个 Rate 并排/窄宽、中间帧动画。测试仅 Light 320×120、Rate(初值3)/RateFloat(3.5 AllowHalf)、点击两处、一次拖动、七个按键、一次程序 Set 与 disabled 两态 Access。无新截图/golden。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 232. Round 224：ant-mobile List 补齐项级 arrowIcon（新字段 ListItem.ArrowIcon string；非空显示并替换 RightOutline 为自定义 SVG，空串沿用 Arrow/OnClick/默认；无效回落；19DIP Light/槽/禁用不变）（2026-12-28，goal round 224）

### 232.1 对照、真实发现

- antd-mobile 5.43.0 `list/list-item.d.ts` 的 `ListItemProps` 有 `arrowIcon?: boolean | ReactNode`（`arrow` 为已弃用同型 prop）、`clickable?: boolean`；`list-item.js:18-23` 计算 `clickable = props.clickable ?? !!props.onClick`、`showArrow = arrow ?? arrowIcon ?? clickable`，并用 `mergeProp(componentConfig.arrowIcon, arrow !== true ? arrow : undefined, arrowIcon !== true ? arrowIcon : undefined)` 合并图形，`showArrow` 时渲染 `content-arrow` 包裹 `mergedArrowIcon || RightOutline`。因此 arrowIcon 既控制箭头显隐也可替换图形；默认 RightOutline。
- 本轮前本地 `ListItem` 已有 Title/Description/Extra/Prefix/Arrow/Disabled/OnClick；`Arrow || OnClick != nil` 显示固定 `IconRightOutline`（19DIP、Light、PaddingStart4、禁用0.4），没有自定义箭头入口。List 容器已有 ListCard，无列表级全局箭头配置；本轮只补项级自定义图形，不新增独立 `clickable` prop（本地仍由 OnClick 设置推断可点击）。

### 232.2 实现

- `ant-mobile/list.go:30-34` 在 `Arrow bool` 后新增导出字段 `ListItem.ArrowIcon string`（零值空串=未设）；`:189` 显示条件改为 `item.Arrow || item.OnClick != nil || item.ArrowIcon != ""`（非空 ArrowIcon 本身也可显示箭头，对应上游 arrowIcon 参与 showArrow；无效源码同样算非空）。`:194-199` 渲染时取 `arrowIcon := item.ArrowIcon`，`parseSVG` 校验失败则回落 `IconRightOutline`，成功则替换，仍用 `Icon(arrowIcon, IconColor(tok.Light), IconSizeDIP(19))`；既有 `Shrink(0)`、`PaddingStart(dip4)`、禁用 0.4 透明均不改。
- 仅替换既有箭头槽内图形/让非空 ArrowIcon 显形：不改列表 header/footer/card、行主/描述/extra/prefix 几何与颜色、行高/分隔线、按压背景、RoleButton/Focusable/Label/OnClick/Enter/Space/Disabled 路径；不新增 `ListItem.Clickable` 或全局 arrowIcon Option。示例 `samples/mobile/demos_more.go:242` ListDemo 首条（Arrow:true、OnClick）显式加 `ArrowIcon: ""` 覆盖新字段且默认右箭头/交互不变。

### 232.3 实测与验证

- `ant-mobile/uiux_list_arrow_icon_test.go:10 TestUIUXMobileListArrowIcon`（Light、360×120、单行 Title "订单详情"、Extra "查看"、Arrow:true、OnClick 计数）：未传 ArrowIcon、`ArrowIcon:""`、`ArrowIcon:"not svg"` 三者整图 `bytes.Equal`（均默认 RightOutline）；`ArrowIcon:IconHeartFill` 与默认不同。
  - 默认 vs HeartFill 逐像素差异 `n=200`、bbox `(330,17)–(346,33)`，仅落在右侧既有19DIP箭头槽内。自定义中心 `(338,25)` 为 Light `{204,204,204,255}`，默认 RightOutline 同点为空心白 `{255,255,255,255}`；槽外采样 `(350,20)/(330,50)/(10,5)/(10,20)` 两图相等。
  - 自定义图以下 `AccessByRole(ui.RoleButton,"订单详情")` 仍存在；Click("订单详情") 成功，Frame 后 OnClick 次数=1。
  - 仅设非空 ArrowIcon、Arrow:false、OnClick:nil 时：与无 ArrowIcon 的 bare 行比较整图不同（箭头显形）；`Find("订单详情")` 仍找到标题；`AccessByRole(ui.RoleButton,"订单详情")` 在 bare 与 onlyIcon 两行都为 false，证明非空 ArrowIcon 只显示箭头/占既有箭头槽，不会把行自动变成可点击 RoleButton。
- 新测 PASS `0.03s`，新测加既有 List 相关测试 PASS `1.450s`（`.audit/r224-list-arrowicon-formal.log`；含 TestA11yCheckListStateAndKeyboard/TestA11yListRowKeyboard/TestCascaderViewHeaderAboveList/TestListItems/TestCheckListToggle/TestCheckListDefaultSingleAndMultiple/TestCheckListNilSignal，对行点击、键盘/禁用、CheckList 无回归）。完整 ant-mobile `23.009s` PASS、samples/mobile `2.573s` PASS；gofmt、`git diff --check`、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues 全过；apidiff 完整日志只有 Compatible changes（本轮 `ListItem.ArrowIcon: added`，另含前轮未入基线项）、**无 Incompatible**；`TestSamplesCoverExportedAPI` PASS `6.729s`。golden 桌面1556/移动16不变，无 r224 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant23.003s、ant-mobile35.657s、samples43.955s、samples/mobile5.408s、docs/tutorial56.836s、habit-mobile9.667s、gallery10.638s、gallery-mobile4.083s、tools/docsite23.418s，其它包均ok）；第二次最终全仓全绿（ant24.327s、ant-mobile39.865s、samples49.724s、samples/mobile5.524s、docs/tutorial81.160s、habit-mobile26.407s、gallery6.298s、gallery-mobile2.116s、tools/docsite21.954s，其它包均ok）。

### 232.4 边界

- 只新增导出字段 `ListItem.ArrowIcon string`（SVG 源码字符串，不收 bool/ReactNode/函数/Element/图片URL）；非空表示使用该图形并显示箭头，空串/解析失败不显示自定义而回落既有 Arrow/OnClick/默认 RightOutline。非空 ArrowIcon 即使 Arrow:false、OnClick:nil 也会占箭头槽显示（与 Arrow:true 一样会挤压/布局 Extra），但不会让行成为可点击 RoleButton；它不能作为 `arrowIcon=true` 的开关，也不能隐藏已有默认箭头（空串仍可能因 Arrow/OnClick 显示默认）。不新增 `ListItem.Clickable`、`arrow` 双别名、全局 List arrowIcon 配置或箭头颜色/尺寸/位置选项；不改 ListItem 其它字段、点击/禁用/按压/keyboard/a11y 及 CheckList/List 容器。
- 未测 Dark/Compact/HighContrast/自定义主题 token、RTL/RM/DPR、多行列表/header/footer/card 组合、禁用行自定义图的像素（探针只看到不同，未作正式断言）、ArrowIcon:invalid 且 Arrow:false/OnClick:nil、长标题/Extra 截断/窄宽/换行、多个/不同自定义图或非方形 SVG、动态字段/宽高、Click 后状态变化/键盘激活自定义图/焦点样式、中间帧动画。测试仅 Light360×120 单行常规 List、Arrow:true+OnClick 的默认/空串/无效/HeartFill 四种，另有 bare 与 onlyIcon 的显形/非按钮检查。无新截图/golden。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 233. Round 225：ant-mobile SearchBar 补齐 maxLength（新 Option SearchBarMaxLength(n int)；n>0 按字符限制键入/粘贴，<=0 不限制；外部预填不截断；清除/取消/OnChange/OnClear/视觉不变）（2026-12-28，goal round 225）

### 233.1 对照、真实发现

- antd-mobile 5.43.0 `search-bar/search-bar.d.ts` 的 `SearchBarProps` 有 `maxLength?: number`；`search-bar.js:88` 将它 `maxLength: mergedProps.maxLength` 直传内部 Input。本地 `InputMaxLength` 与 `TextAreaMaxLength` 已用 `field.MaxLength(n)` 限制输入，而 SearchBar 的 `searchBarConfig` 此前没有 maxLength 入口（Round211 §219、Round212 §220、Round213 §221、Round221 §229 的边界都列了未补 maxLength）。本轮复用既有 TextInputElement.MaxLength 补上。

### 233.2 实现

- `ant-mobile/input.go:358` `searchBarConfig` 增 `maxLen int`；`:366-371` 新增 `SearchBarMaxLength(n int) SearchBarOption { return func(c *searchBarConfig) { c.maxLen = n } }`（对应上游 maxLength）。`:493-500` 在 `field := ui.TextInputBase(query)` 的 placeholder 设置后，`if cfg.maxLen > 0 { field.MaxLength(cfg.maxLen) }`；n<=0 不调用（不限制，与既有 Input/TextArea 的 >0 约定一致）。不改 field.Style/清除/取消/焦点/OnChange/OnSubmit/输入框图形与布局。
- 只影响输入编辑上限：已有外部/受控 query 不被构建时或键入时截断；超过或正好达到上限后继续键入不改值/不触发 OnChange；清除按钮仍可清空、之后可再输入。默认未传与 0/负值同样不限制、静态画面不变；不改 SearchBarOnClear/OnChange/OnCancel/ClearOnCancel/Clearable/焦点延迟等逻辑。示例 `samples/mobile/demos_more.go:99` SearchBarDemo 在 SearchBarOnClear(nil) 后显式加 `SearchBarMaxLength(0)` 覆盖新导出且默认画面/交互不变。

### 233.3 实测与验证

- `ant-mobile/uiux_searchbar_max_length_test.go:10 TestUIUXMobileSearchBarMaxLength`（Light、390×80、Placeholder "搜"、ShowCancel(true)、OnChange/OnClear 计数）：
  - 空初始值下未传、`SearchBarMaxLength(0)`、`SearchBarMaxLength(-2)`、`SearchBarMaxLength(3)` 整图 `bytes.Equal`（静态无变化）。
  - max=3：Focus("搜") 后 Type("abcd") → query "abc"、changes=1、clears=0（超限截断并只回调一次）；再 Type("ef") → query 仍 "abc"、changes=1、clears=0。清除按钮存在，Click(loc().Clear) → query ""、changes=2、clears=1（OnClear 在限制下仍正常）；再 Type("de") → query "de"、changes=3、clears=1。
  - Unicode max=3：Type("搜a中文") → query "搜a中"（3字符，len([]rune)=3、changes=1），确认中文/ASCII 混合按字符截断。
  - max=0 Type("abcde") → query "abcde"、changes=1、clears=0；max=-2 Type "abcde" → query "abcde"（不限制）。
  - 外部预填 max=3：初值 "abcdef" 不被截断，Focus 后 Type("x") 仍 "abcdef"、changes=0；初值 "abc"（已达上限）后 Type("d") 仍 "abc"、changes=0。
- 新测 PASS `0.10s`，新测加既有 SearchBar/Input 相关测试 PASS `1.680s`（`.audit/r225-searchbar-maxlength-formal.log`；含 TestSearchBar/TestSearchBarClearAndCancelTriggerOnChange/TestSearchBarHoldClearAndCancel/TestSearchBarClearVisible/TestInputClearTriggersOnChange/TestInputOnClear/TestUIUXMobileInputClearIcon/InputOnlyShowClearWhenFocus/InputOnClear/SearchBarCancelText/ClearOnCancel/SearchBarOnClear/SearchBarSearchIcon/StepperInputReadOnly 等，默认输入/清除/取消无回归）。完整 ant-mobile `25.704s` PASS、samples/mobile `2.599s` PASS；gofmt、`git diff --check`、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues 全过；apidiff 完整日志只有 Compatible changes（本轮 `SearchBarMaxLength: added`，另含前轮未入基线项）、**无 Incompatible**；`TestSamplesCoverExportedAPI` PASS `6.435s`。golden 桌面1556/移动16不变，无 r225 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant25.236s、ant-mobile42.318s、samples53.831s、samples/mobile5.731s、docs/tutorial67.616s、habit-mobile18.404s、gallery12.877s、gallery-mobile7.849s、tools/docsite27.055s，其它包均ok）；第二次最终全仓全绿（ant24.106s、ant-mobile38.835s、samples46.641s、samples/mobile6.533s、docs/tutorial61.494s、habit-mobile10.873s、gallery10.218s、gallery-mobile3.786s、tools/docsite19.529s，其它包均ok）。

### 233.4 边界

- 只新增 `SearchBarMaxLength(n int)`：n>0 时对 SearchBar 内部 TextInputBase 调用既有 MaxLength；<=0 不限制。只限制编辑（键入/粘贴类文本变更），不截断程序 Set/外部预填值，超限后继续键入被拦（需清空/回到上限以下才能编辑）；清除按钮/取消/OnChange/OnClear/OnSubmit/焦点/搜索图标/静态视觉均不改。不新增 autoFocus/onFocus/onBlur/onCompositionStart/onCompositionEnd/onSearch/showCancelButton 函数/input-without-icon 分支等其它 SearchBar props，不改 Input/TextArea 的 MaxLength（注：Round226 §234 已新增 `SearchBarOnFocus`/`SearchBarOnBlur`；此处 onFocus/onBlur 边界仅指 Round225 当轮）。（注：Round227 §235 已新增 `SearchBarAutoFocus(bool)`；此处 autoFocus 边界仅指 Round225 当轮）。（注：Round228 §236 已新增 `SearchBarOnSearch(func(string))`；此处 onSearch 边界仅指 Round225 当轮）。（注：Round229 §237 已新增 `SearchBarShowCancelWhen(func(focus bool, value string) bool)`；此处 showCancelButton 函数边界仅指 Round225 当轮。）（注：Round230 §238 已新增 `SearchBarShowSearchIcon(bool)`；此处 input-without-icon 隐藏图标/内边距边界仅指 Round225 当轮。）
- 未测 Dark/Compact/HighContrast/自定义主题 token、RTL/RM/DPR、n=1/更大值、emoji/组合字素/全角/零宽字符的计数、粘贴/剪切/输入法组合、清除/取消/失焦后多轮边界、外部值超限后删到上限以下再输入、动态 Option、长度限制与密码/其他表单集成、长文本布局/窄屏、动画。测试仅 Light390×80 默认字体、空初始值与外部预填 ASCII、一次 Unicode 4字混合 Type、0/-2 边界、一次清除后重输。无新截图/golden。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 234. Round 226：ant-mobile SearchBar 补齐 onFocus/onBlur（新 Option SearchBarOnFocus/SearchBarOnBlur(func())；FocusBind 让取消真正失焦并触发 OnBlur；清除 KeepFocus 不额外回调；无事件对象；autoFocus 未补）（2026-12-28，goal round 226）

### 234.1 对照、真实发现

- antd-mobile 5.43.0 `search-bar/search-bar.d.ts` 的 `SearchBarProps` 通过 `Pick<InputProps, onFocus | onBlur | onClear | onCompositionStart | onCompositionEnd | autoFocus>` 继承焦点回调；`search-bar.js:93-103` 的 Input onFocus 先 `setHasFocus(true)` 再调用 `mergedProps.onFocus`，onBlur 先 `setHasFocus(false)` 再调用 `mergedProps.onBlur`。`search-bar.js:60-66` 取消按钮在 clearOnCancel 时 `inputRef.current.clear()`，随后 `inputRef.current.blur()` 再 onCancel（按钮 onMouseDown 还 preventDefault）；所以取消点击会真实失焦并应触发 onBlur。清除按钮也阻止默认焦点转移，不额外 blur。
- 本轮前本地 SearchBar 的 `field.OnFocus` 只在内部 `focus` 信号上做 `Set(true)`/延迟 `Set(false)`，没有用户回调；取消按钮 OnClick 只有内部 `focus.Set(false)`。只加回调的初版 probe 显示：点取消后 cancels=1、blurs 不增加、`tt.Focused("搜")` 仍 true；再 Focus 外部才触发 OnBlur（即取消路径与上游真实 blur 不一致）。根因是内部 `focus` 信号未绑定实际 field 焦点。修正：在 field 上 `FocusBind(focus, true)`，MyGo 绑定的零值 false 会 `setFocus(0,false)` 真正清焦点；修正后取消后 blurs 增加且 Focused=false，随后 Focus 外部不再重复 OnBlur。

### 234.2 实现

- `ant-mobile/input.go:352-353` `searchBarConfig` 增 `onFocus func()`、`onBlur func()`；`:383` 新 `SearchBarOnFocus(fn func()) SearchBarOption`、`:390` 新 `SearchBarOnBlur(fn func()) SearchBarOption`（对应上游继承 Input 的 onFocus/onBlur，本地无事件对象/参数）。`:512` 在 `field := ui.TextInputBase(query)` 后加 `field.FocusBind(focus, true)`，把内部 focus 信号与实际焦点双向绑定。`:535-551` field.OnFocus：in=true 时完成取消 focusOff 定时器、`focus.Set(true)` 后调用 `cfg.onFocus()`；in=false 时先调用 `cfg.onBlur()`，再保留原有 1ms 延迟把视觉 focus 信号清 false 的计时器（KeepFocus 按住清除/取消路径仍原样）。
- 取消按钮 clearOnCancel 路径仍先清空/OnChange/OnCancel，并把原 `focus.Set(false)` 通过绑定变成真正失焦，现在会触发一次 OnBlur；清除按钮的 KeepFocus 不额外触发 OnBlur/OnFocus；外部焦点切换触发一次 OnBlur；取消后已失焦再 Focus 外部不重复触发。既有 OnChange/OnClear/OnCancel/OnSubmit/clearOnCancel/clearable/onlyShowClearWhenFocus/图标/聚焦边框/取消显示延迟不变。未实现 autoFocus/onCompositionStart/onCompositionEnd/onSearch/showCancelButton 函数等其它 SearchBar props（注：Round227 §235 已新增 `SearchBarAutoFocus(bool)`；此处 autoFocus 未实现仅指 Round226 当轮）。（注：Round228 §236 已新增 `SearchBarOnSearch(func(string))`；此处 onSearch 边界仅指 Round226 当轮）。（注：Round229 §237 已新增 `SearchBarShowCancelWhen(func(focus bool, value string) bool)`；此处 showCancelButton 函数边界仅指 Round226 当轮）。示例 `samples/mobile/demos_more.go:100` SearchBarDemo 显式加 `SearchBarOnFocus(nil)`、`SearchBarOnBlur(nil)`，覆盖导出且默认无回调/视觉不变。

### 234.3 实测与验证

- `ant-mobile/uiux_searchbar_focus_callbacks_test.go:10 TestUIUXMobileSearchBarFocusCallbacks`（Light、390×140、Column 内 SearchBar（query 初 "abc"、Placeholder "搜"、ShowCancel(true)、Clearable(true)、OnChange/OnClear/OnCancel/OnFocus/OnBlur 计数）与 Button "外部"）：
  - Frame 两次初始：foci=0、blurs=0、`tt.Focused("搜")==false`。
  - Focus("搜")、Frame：foci=1、blurs=0、Focused("搜")=true。
  - Click(loc().Clear)、Frame：query=""、changes=1、clears=1、cancels=0；foci=1、blurs=0、Focused("搜") 仍 true（KeepFocus 不额外失焦）。
  - Click("外部")、Frame：foci=1、blurs=1、Focused("搜")=false、Focused("外部")=true。再 Focus("搜")：foci=2、blurs=1、Focused("搜")=true。
  - `q.Set("xy")`、Frame 后 Click(loc().CancelSearch)、Frame：query=""、changes=前值+1、cancels=1；foci=2、blurs=2、Focused("搜")=false（取消真实失焦并只触发一次 OnBlur）。`Advance(2ms)`+Frame 后 foci/blurs 仍2/2、未聚焦。
  - 取消后显式 Focus("外部")：foci=2、blurs=2（不重复 OnBlur）、Focused("外部")=true；再 Focus("搜")：foci=3、blurs=2、Focused("搜")=true。
- 新测 PASS `0.00s`，新测加既有 SearchBar/Input 相关测试 PASS `1.049s`（`.audit/r226-searchbar-focus-formal.log`；含 TestSearchBar/TestSearchBarHoldClearAndCancel/TestSearchBarClearAndCancelTriggerOnChange/TestSearchBarClearVisible/TestInputClearHold 等，按住50ms清除/取消、清除/取消数据回调、焦点延迟与输入均无回归）。完整 ant-mobile `14.999s` PASS、samples/mobile `1.508s` PASS；gofmt、`git diff --check`、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues 全过；apidiff 完整日志只有 Compatible changes（本轮 `SearchBarOnFocus: added`、`SearchBarOnBlur: added`，另含前轮未入基线项）、**无 Incompatible**；`TestSamplesCoverExportedAPI` PASS `6.800s`。golden 桌面1556/移动16不变，无 r226 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant25.828s、ant-mobile41.219s、samples44.663s、samples/mobile6.186s、docs/tutorial54.998s、habit-mobile17.144s、gallery10.498s、gallery-mobile6.596s、tools/docsite22.683s，其它包均ok）；第二次最终全仓全绿（ant23.691s、ant-mobile37.625s、samples39.837s、samples/mobile3.466s、docs/tutorial49.994s、habit-mobile12.503s、gallery7.748s、gallery-mobile2.226s、tools/docsite18.438s，其它包均ok）。

### 234.4 边界

- 只新增 `SearchBarOnFocus(func())`/`SearchBarOnBlur(func())` 两个无参回调（无事件对象）；OnFocus 在内部 focus.Set(true) 后触发，OnBlur 在 field 真实失焦事件触发（视觉取消隐藏仍走既有延迟计时器）。为使取消按钮的 `focus.Set(false)` 真失焦，新增 `field.FocusBind(focus,true)`：这是本轮行为修正（此前取消后字段仍 Focused），保留 KeepFocus 按住路径/清除不 blur/外部失焦一次/取消一次且不重复。未补 autoFocus、onCompositionStart、onCompositionEnd、onSearch( value )/showCancelButton 函数、input-without-icon 等其它 SearchBar props；不改 OnChange/OnClear/OnCancel/OnSubmit/clearOnCancel/clearable/onlyShowClearWhenFocus/图标/搜样式/MaxLength（注：Round227 §235 已新增 `SearchBarAutoFocus(bool)`；此处 autoFocus 未补边界仅指 Round226 当轮）。（注：Round228 §236 已新增 `SearchBarOnSearch(func(string))`；此处 onSearch 边界仅指 Round226 当轮）。（注：Round229 §237 已新增 `SearchBarShowCancelWhen(func(focus bool, value string) bool)`；此处 showCancelButton 函数边界仅指 Round226 当轮）。（注：Round230 §238 已新增 `SearchBarShowSearchIcon(bool)`；此处 input-without-icon 隐藏图标/内边距边界仅指 Round226 当轮）。
- 未测 Dark/Compact/HighContrast/自定义主题 token、RTL/RM/DPR、多个 SearchBar 间直接 Focus 切换/重复 Focus 同一字段、clearOnCancel=false 下是否触发 OnBlur（只验证 clearOnCancel 默认 true 的取消）、clearable=false/onlyShowClearWhenFocus/showCancel(false) 组合、disabled（SearchBar 无该 Option）、按住取消50ms 时计数回调（既有 hold 测试未开 OnFocus/OnBlur）、输入法/窗口级失焦/Overlay/Form 中焦点、OnFocus/OnBlur 内修改信号或抛错重入、autoFocus、动态 Option、键盘/读屏焦点语义、动画中间帧。测试仅 Light390×140、一个 SearchBar 与外部 Button 的 Focus/清除/取消/外部焦点与 2ms Advance。无新截图/golden。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 235. Round 227：ant-mobile SearchBar 补齐 autoFocus（新 Option SearchBarAutoFocus(bool)；true 初始布局即聚焦并触发 OnFocus/取消按钮显示；false/默认不聚焦；可立即输入与外部失焦；沿用 FocusBind）（2026-12-28，goal round 227）

### 235.1 对照、真实发现

- antd-mobile 5.43.0 `search-bar/search-bar.d.ts` 的 `SearchBarProps` 通过 `Pick<InputProps, onFocus | onBlur | onClear | onCompositionStart | onCompositionEnd | autoFocus>` 继承 `autoFocus`；`search-bar.js:89` 把 `autoFocus: mergedProps.autoFocus` 直传内部 Input。本轮前本地 SearchBar 配置没有 autoFocus（Round221 §229、Round225 §233、Round226 §234 的边界均列出未补）。上一轮已给 field 加 `FocusBind(focus,true)` 并接通 OnFocus/OnBlur，本轮可直接复用 MyGo `Element.AutoFocus()`（beforeLayout 中在元素已显示、可聚焦时调用 Focus）实现。

### 235.2 实现

- `ant-mobile/input.go:354` `searchBarConfig` 增 `autoFocus bool`；`:395-400` 新 `SearchBarAutoFocus(b bool) SearchBarOption { return func(c *searchBarConfig) { c.autoFocus = b } }`（对应上游继承 Input 的 autoFocus，默认 false）。`:520-523` 在 `field := ui.TextInputBase(query)` 与 `field.FocusBind(focus,true)` 之后，仅 `cfg.autoFocus` 为真时调用 `field.AutoFocus()`；随后仍设置 Placeholder/OnFocus/OnBlur/OnChange/OnSubmit/Style 等既有逻辑。
- 仅当 autoFocus=true 时请求初始焦点；由既有 FocusBind/focus 信号驱动取消按钮显隐（ShowCancel(true) 时可见）与聚焦边框，并触发已有 OnFocus 一次；不需要手动 Focus 即可输入，外部失焦仍走既有 OnBlur/FocusBind 路径。false/未传不聚焦、无新增视觉；不改 OnChange/OnClear/OnCancel/OnSubmit/clearOnCancel/clearable/onlyShowClearWhenFocus/图标/取消文案/MaxLength/清除或取消按钮行为。示例 `samples/mobile/demos_more.go:101` SearchBarDemo 显式加 `SearchBarAutoFocus(false)` 覆盖新导出且默认画面/交互不变。

### 235.3 实测与验证

- `ant-mobile/uiux_searchbar_autofocus_test.go:10 TestUIUXMobileSearchBarAutoFocus`（Light、390×80，Placeholder "搜"、ShowCancel(true)、OnFocus/OnBlur 计数）：
  - 未传与 `SearchBarAutoFocus(false)` 的 Frame 后整图 `bytes.Equal`；两者 `Focused("搜")==false`、foci=0/blurs=0；默认未聚焦时 `Find(loc().CancelSearch)` 不存在。
  - `SearchBarAutoFocus(true)`：NewTester 初始布局后未手调 Frame 即 `Focused("搜")==true`（probe 同时显示 foci 已=1）；Frame 后 foci=1、blurs=0、Focused=true；`Find(loc().CancelSearch)` 存在（focus 信号为真）；再 Frame 后 foci/blurs 仍1/0不重复。无需手动 Focus 直接 `Type("abc")` → query "abc"、foci=1/blurs=0。
  - 带 Button "外部" 的 AutoFocus 视图：初始 auto2.Focused("搜")=true、f2=1/b2=0；Frame 后点击外部并 Frame：f2=1、b2=1、Focused("搜")=false、Focused("外部")=true（沿用 FocusBind 的 OnBlur）。
- 新测 PASS `0.01s`，新测加既有 SearchBar/Input 相关测试 PASS `1.429s`（`.audit/r227-searchbar-autofocus-formal.log`；含 TestSearchBar/TestSearchBarHoldClearAndCancel/TestSearchBarClearAndCancelTriggerOnChange/TestSearchBarClearVisible/TestInputClearHold/TestUIUXMobileSearchBarFocusCallbacks/MaxLength/OnClear/SearchIcon 等，全部无回归）。完整 ant-mobile `14.454s` PASS、samples/mobile `1.818s` PASS；gofmt、`git diff --check`、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues 全过；apidiff 完整日志只有 Compatible changes（本轮 `SearchBarAutoFocus: added`，另含前轮未入基线项）、**无 Incompatible**；`TestSamplesCoverExportedAPI` PASS `3.437s`。golden 桌面1556/移动16不变，无 r227 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant20.921s、ant-mobile35.439s、samples39.583s、samples/mobile4.870s、docs/tutorial51.824s、habit-mobile13.270s、gallery9.283s、gallery-mobile2.904s、tools/docsite15.289s，其它包均ok）；第二次最终全仓全绿（ant26.875s、ant-mobile43.405s、samples49.601s、samples/mobile5.448s、docs/tutorial62.116s、habit-mobile15.219s、gallery7.654s、gallery-mobile3.381s、tools/docsite20.646s，其它包均ok）。

### 235.4 边界

- 只新增 `SearchBarAutoFocus(bool)`：true 仅对当前 SearchBar 的 TextInputBase 调 MyGo AutoFocus（初始布局前请求焦点），默认/false 不聚焦；依赖上一轮 FocusBind 与现有 OnFocus/OnBlur。true 时初始 OnFocus 一次、ShowCancel(true) 的取消按钮随 focus 信号显示、无需手动 Focus 可键入、外部点击失焦仍一次 OnBlur；不改变 OnChange/OnClear/OnCancel/OnSubmit/clearOnCancel/clearable/onlyShowClearWhenFocus/图标/取消文案/MaxLength/清除取消逻辑；不新增 onCompositionStart/onCompositionEnd/onSearch(value)/showCancelButton 函数/input-without-icon 等其它 SearchBar props，不新增 `SearchBarAutoFocus` 的 false 之外模式。（注：Round228 §236 已新增 `SearchBarOnSearch(func(string))`；此处 onSearch 边界仅指 Round227 当轮）。（注：Round229 §237 已新增 `SearchBarShowCancelWhen(func(focus bool, value string) bool)`；此处 showCancelButton 函数边界仅指 Round227 当轮。）（注：Round230 §238 已新增 `SearchBarShowSearchIcon(bool)`；此处 input-without-icon 隐藏图标/内边距边界仅指 Round227 当轮。）
- 未测 Dark/Compact/HighContrast/自定义主题 token、RTL/RM/DPR、多个 SearchBar 同时 AutoFocus 竞争、初始隐藏后再显示的 AutoFocus 行为、AutoFocus+clearable(false)/showCancel(false)/clearOnCancel(false)/onlyShowClearWhenFocus 组合、disabled（无该 Option）、Dialog/Modal/Overlay/Form/窗口级失焦中的自动焦点、按住取消/清除时回调计数、OnFocus 内修改信号/抛错、输入法、动态 Option、键盘/读屏与动画中间帧。测试仅 Light390×80 初始可见的空 query SearchBar、ShowCancel(true) 与一个外部 Button，不覆盖像素焦点边框颜色。无新截图/golden。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 236. Round 228：ant-mobile SearchBar 补齐 onSearch(value)（新 Option SearchBarOnSearch(func(string))；Enter 经既有 FocusBind 真实失焦/OnBlur 后回调原始 query；空值/空白不裁剪；组合输入 Enter 不提交；旧 OnSubmit 保持不失焦；同槽后传者生效）（2026-12-28，goal round 228）

### 236.1 对照、真实发现

- antd-mobile 5.43.0 `search-bar/search-bar.d.ts:21` 有 `onSearch?: (val: string) => void`；`search-bar.js:106-114` 的 `onEnterPress` 在 `!e.nativeEvent.isComposing` 时先 `inputRef.current?.blur()`，再 `mergedProps.onSearch?.(value)`。上游不清空/裁剪值、不等待 Promise、不切 loading；本地此前只有 `SearchBarOnSubmit(func())` 无参入口（直接挂 MyGo `TextInputElement.OnSubmit`），没有带值搜索回调。
- 基线 probe（`.audit/r228-searchbar-submit-probe.log`）：只传旧 `SearchBarOnSubmit`，Focus 后 `Type("abc")`、Key Enter → submits=1、q="abc"，但 `Focused("搜")==true`、foci=1/blurs=0，Frame 后仍聚焦；即旧入口触发一次但不失焦。MyGo `ui/textedit_input.go:600-604` 的 submit 只在非组合 Enter 触发（MyGo 的自有组合测试覆盖）；Round226 的 `field.FocusBind(focus,true)` 使 `focus.Set(false)` 真正失焦并进入 `field.OnFocus(false)`。
- 首版把 `focus.Set(false)` 后立即依次调用 `cfg.onSearch(query.Peek())`，probe 实测事件顺序是 `[search:abc blur]`（失焦回调稍后派发），与上游“先 blur 再 onSearch”不一致。改为 Enter 时先记下提交值再 `focus.Set(false)`，在既有 `field.OnFocus(false)` 调完 `cfg.onBlur()` 后再消费待提交值调用 `onSearch`；复测事件顺序 `[blur search:abc]`，且只失焦/OnBlur 一次。

### 236.2 实现

- `ant-mobile/input.go:350` `searchBarConfig` 在 `onSubmit` 后增 `onSearch func(string)`。`:411-415` `SearchBarOnSubmit(func())` 仍是本地旧无参提交（不使输入框失焦），但设值时会清 `onSearch`；`:417-424` 新 `SearchBarOnSearch(fn func(value string)) SearchBarOption` 设置 `onSubmit=nil, onSearch=fn`。两者同一提交回调槽，后传者生效；后传 `SearchBarOnSearch(nil)` 关闭提交回调且不回退旧槽。
- `ant-mobile/input.go:554-566` `field.OnSubmit`：若 `cfg.onSearch != nil`，先 `searchValue = query.Peek()`、`searchAfterBlur = true`、`focus.Set(false)`；否则才走旧 `cfg.onSubmit()`。`:580-586` 既有 `field.OnFocus(false)` 分支先调用 `cfg.onBlur()`，若 `searchAfterBlur` 则清标志并 `cfg.onSearch(searchValue)`，之后才进入原有 1ms 延迟隐藏取消按钮计时器。因此带值回调只发生在非组合 Enter，先真实失焦/触发 OnBlur，再收到提交时的原始 query；回调快照不受失焦影响，query 不被清空/改写，也不额外触发 OnChange。静态样式、清除/取消/输入路径不变。示例 `samples/mobile/demos_more.go:101` SearchBarDemo 追加 `SearchBarOnSearch(nil)`，覆盖导出且默认行为/画面不变。

### 236.3 实测与验证

- `ant-mobile/uiux_searchbar_onsearch_test.go:12 TestUIUXMobileSearchBarOnSearch`（Light390×80，Placeholder "搜" 等四个子测试）：
  - `initial option has no visual change`：未传 vs `SearchBarOnSearch(nil)` 的 Frame 后整图 `bytes.Equal`，两者都不自动聚焦。
  - `legacy OnSubmit stays focused`：Focus→`Type("abc")`→Enter 后 submits=1、q="abc"、Focused=true、blurs=0；Frame 后 submits=1、仍 Focused、blurs=0（旧无参回调不改变焦点）。
  - `value callback after blur`：初始 Focus 后 foci=1/blurs=0/Focused=true，ShowCancel(true) 取消按钮存在；`Type("abc")` 后 q="abc"、changes=1。Enter：searches=1、got="abc"、blurs=1、foci=1、Focused=true→false、q 仍 "abc"、changes 仍1，事件顺序精确为 `blur|search:abc`；Frame 后取消按钮随 focus 信号消失、计数不重复；`Advance(2ms)`+Frame 仍 searches=1/blurs=1/Focused=false。再次 Focus 后把 query 设 `"  a b  "` 提交：got 保留原值（不裁剪）、searches=2/blurs=2/Focused=false、q 原值不变，事件 `blur|search:  a b  `。设空串提交：got=""、searches=3/blurs=3/Focused=false、q=""。失焦后再按 Enter：searches/blurs/事件数不增加。重新 Focus 后 `Compose("ご",1)`+Enter：searches 仍3/blurs仍3、Focused=true、q=""、无事件；`Type("ご")`+Enter：searches=4/got="ご"/blurs=4/Focused=false/q="ご"，事件 `blur|search:ご`。
  - `later option wins and nil clears`：`OnSubmit(old)` 后 `OnSearch(new)` → old=0/new=1/got="x"/blurs=1/Focused=false/q="x"；`OnSearch(new)` 后 `OnSubmit(old)` → old=1/new=0/blurs=0/Focused=true/q="x"（旧无参语义保持不失焦）；`OnSubmit(old)`+`OnSearch(new)`+`OnSearch(nil)` → old=0/new=0/blurs=0/Focused=true/q="y"（nil 关闭且不回退）。
- 新测 PASS `0.01s`，新测加既有 SearchBar/Input 相关测试 PASS `0.464s`（`.audit/r228-searchbar-onsearch-formal.log`；含 SearchBar 既有与 AutoFocus/FocusCallbacks/MaxLength/OnClear/SearchIcon 等，无回归）。完整 ant-mobile `20.055s` PASS、samples/mobile `1.404s` PASS；gofmt、`git diff --check`、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues 全过；apidiff 完整日志 88 行只有 Compatible changes（本轮 `SearchBarOnSearch: added`，另含前轮未入基线项）、**无 Incompatible**；`TestSamplesCoverExportedAPI` PASS `5.307s`。golden 桌面1556/移动16不变，无 r228 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant23.094s、ant-mobile40.452s、samples48.616s、samples/mobile5.414s、docs/tutorial64.354s、habit-mobile23.257s、gallery13.760s、gallery-mobile6.448s、tools/docsite25.398s，其它包均ok）；第二次最终全仓全绿（ant31.157s、ant-mobile47.098s、samples58.397s、samples/mobile8.019s、docs/tutorial80.625s、habit-mobile22.801s、gallery9.820s、gallery-mobile2.791s、tools/docsite28.452s，其它包均ok）。

### 236.4 边界

- 只新增 `SearchBarOnSearch(func(value string))` 对应上游 onSearch；与旧 `SearchBarOnSubmit(func())` 同槽、后传者生效，后传 nil 清槽不回退。仅非组合 Enter 提交；先用既有 FocusBind 真实失焦并触发 OnBlur 一次，再把 Enter 时快照的原始 query 传入 onSearch（不裁剪空白、空串也可提交、不清空/改写 query、不额外 OnChange）；先前单测“仅 OnSearch”触发的取消按钮隐藏与 1ms 视觉延迟保持不变。旧 OnSubmit 单独使用时不失焦的旧语义保持；新回调不接事件对象、不接收 Promise 返回值、不新增 loading；不改 InputOnSubmit/SearchBar OnChange/OnClear/OnCancel/clearOnCancel/clearable/onlyShowClearWhenFocus/MaxLength/图标/样式；不新增 onCompositionStart/onCompositionEnd/showCancelButton 函数/input-without-icon 等其它 SearchBar props，也不改 Input 的 onSearch 形态。（注：Round229 §237 已新增 `SearchBarShowCancelWhen(func(focus bool, value string) bool)`；此处 showCancelButton 函数边界仅指 Round228 当轮。）（注：Round230 §238 已新增 `SearchBarShowSearchIcon(bool)`；此处 input-without-icon 隐藏图标/内边距边界仅指 Round228 当轮。）
- 未测 Dark/Compact/HighContrast/自定义主题 token、RTL/RM/DPR、AutoFocus(true)+OnSearch 组合、初始隐藏/动态 Option、ShowCancel(false)/clearable(false)/clearOnCancel(false)/onlyShowClearWhenFocus 组合、disabled（无该 Option）、Dialog/Overlay/Form/真实窗口焦点、真实平台输入法、多 SearchBar 同时存在、提交过程中按住取消/清除、OnSearch/OnBlur 回调内改信号/重新 Focus/抛错重入、回调内清空 query、Promise/异步 loading、键盘/读屏及动画中间帧。测试仅 Light390×80 ShowCancel(true)，值来自 Type/信号 Set/Tester Compose，不含真实浏览器事件；仅比较初始默认 vs nil 整图，未做失焦后像素断言。无新截图/golden。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 237. Round 229：ant-mobile SearchBar 补齐 showCancelButton 函数重载（新 Option SearchBarShowCancelWhen(func(focus bool, value string) bool)；按当前焦点/query 显隐、可未聚焦有值显示；旧 SearchBarShowCancel(bool) 保持且同槽后传者生效；nil 关闭不回退）（2026-12-28，goal round 229）

### 237.1 对照、真实发现

- antd-mobile 5.43.0 `search-bar/search-bar.d.ts:13` 的 `showCancelButton?: boolean | ((focus: boolean, value: string) => boolean)`；`search-bar.js:48-54` 的 `renderCancelButton` 当它是函数时以 `mergedProps.showCancelButton(hasFocus, value)` 的结果直接决定是否渲染，否则才用 `showCancelButton && hasFocus`。函数返回 true 时即使未聚焦也会显示取消按钮；默认 false。本地此前只有 `SearchBarShowCancel(bool)`，Dynamic 条件为 `cfg.showCancel && focus.Get()`，没有函数重载入口。
- 本地焦点与 query 都是响应式信号，且取消按钮的 `ui.Dynamic` 在 focus 变化时会重新求值；把谓词放在该 Dynamic 内即可随当前 focus/query 更新显隐，复用既有取消按钮样式、KeepFocus、取消后清空/失焦/回调逻辑。`SearchBarShowCancel(bool)` 与上游布尔分支语义保持一致（true 且聚焦才显示）。

### 237.2 实现

- `ant-mobile/input.go:357` `searchBarConfig` 在 `showCancel` 后增 `showCancelWhen func(focus bool, value string) bool`。`:432-436` 旧 `SearchBarShowCancel(bool)` 仍聚焦时显示，但设值时清除 `showCancelWhen`；`:438-445` 新 `SearchBarShowCancelWhen(fn func(focus bool, value string) bool) SearchBarOption` 设 `showCancel=false, showCancelWhen=fn`。两者同槽，后传者生效；后传 `ShowCancelWhen(nil)` 关闭显示并回到默认隐藏，不回退旧槽。
- `ant-mobile/input.go:662-669` 取消按钮 Dynamic：先 `showCancel := cfg.showCancel && focus.Get()`；若 `cfg.showCancelWhen != nil` 则用 `cfg.showCancelWhen(focus.Get(), query.Get())` 的结果覆盖（不额外要求 focus 为真）；结果 false 不渲染。之后的 suffix 布局、取消按钮样式/文案/KeepFocus、点击的 clearOnCancel/OnChange/失焦/OnCancel 原样保留。仅决定显隐，不改静态页面或其它 SearchBar 选项。示例 `samples/mobile/demos_more.go:96` 在既有 `SearchBarShowCancel(true)` 前显式加入 `SearchBarShowCancelWhen(nil)`，后传的 bool true 覆盖函数并保持示例默认画面/交互不变。

### 237.3 实测与验证

- `ant-mobile/uiux_searchbar_show_cancel_when_test.go:10 TestUIUXMobileSearchBarShowCancelWhen`（Light390×80/主流程390×140，三个子测试）：
  - `initial option has no visual change`：未显式关闭取消的 ShowCancel(true) 对照 vs `SearchBarShowCancelWhen(nil)` 的初始整图 `bytes.Equal`，两者都不聚焦且无取消按钮。
  - `predicate follows focus and query`（Column 内 SearchBar + Button "外部"，谓词 `value != ""`，记录最后收到的 focus/value 与 OnChange/OnCancel 计数）：初始求值 `(false,"")`，不聚焦并隐藏；Focus("搜") 后仍空值时 `(true,"")` 隐藏、Focused=true、changes=0；`Type("abc")` 后 `(true,"abc")` 显示、q="abc"、changes=1；Click("外部") 后 `(false,"abc")` 且取消按钮**仍显示**（未聚焦但值非空），搜索框失焦、外部聚焦、changes仍1；此时 Click(loc().CancelSearch) 成功→q=""、changes=2、cancels=1、Focused("搜")=false，Frame 后隐藏且求值回到 `(false,"")`。重新 Focus 后空值隐藏 `(true,"")`；`Type("xy")` 后显示且 lastValue="xy"、changes=3；Click(loc().Clear) 后 q=""、changes=4、cancels=1、Focused("搜")=true（清除保持焦点），Frame 后取消按钮隐藏且求值 `(true,"")`。
  - `later option wins and nil closes`：`ShowCancel(true)` 后传 `ShowCancelWhen(func(...)bool{return false})` → Focus 后仍隐藏、谓词 calls>0；`ShowCancelWhen(falseFunc)` 后传 `ShowCancel(true)` → 初始隐藏且 calls2=0，Focus 后显示且被覆盖谓词 calls2仍0；`ShowCancel(true)`+`ShowCancelWhen(trueFunc)`+`ShowCancelWhen(nil)` → 初始隐藏、Focus/Type("x") 后仍隐藏、旧谓词 calls3=0（nil 清槽不回退）。
- 新测在组合回归中显示 PASS `0.01s`，新测加既有 SearchBar/Input 相关测试 PASS `0.513s`（`.audit/r229-searchbar-showcancel-formal.log`；含既有 SearchBar/AutoFocus/FocusCallbacks/MaxLength/OnSearch/OnSearch slot 等，无回归）。完整 ant-mobile `14.510s` PASS、samples/mobile `1.721s` PASS；gofmt、`git diff --check`、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues 全过；apidiff 完整日志 89 行只有 Compatible changes（本轮 `SearchBarShowCancelWhen: added`，另含前轮未入基线项）、**无 Incompatible**；`TestSamplesCoverExportedAPI` PASS `3.864s`。golden 桌面1556/移动16不变，无 r229 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant25.629s、ant-mobile42.678s、samples59.994s、samples/mobile5.026s、docs/tutorial77.234s、habit-mobile10.205s、gallery9.935s、gallery-mobile3.652s、tools/docsite20.423s，其它包均ok）；第二次最终全仓全绿（ant29.303s、ant-mobile48.496s、samples57.680s、samples/mobile4.577s、docs/tutorial71.978s、habit-mobile13.548s、gallery9.642s、gallery-mobile3.340s、tools/docsite19.130s，其它包均ok）。

### 237.4 边界

- 只新增 `SearchBarShowCancelWhen(func(focus bool, value string) bool)`，对应上游 `showCancelButton` 的函数重载；旧 `SearchBarShowCancel(bool)` 保持原布尔规则。两者同槽、后传者生效，后传 nil 关闭显示不回退；函数返回 true 时未聚焦也可显示取消，false 时即使聚焦也不显示；谓词在当前 focus/query 的 Dynamic 显隐求值中调用，不承诺调用次数，应视为只读谓词。未聚焦但函数为真时显示的是既有取消按钮，点击仍走既有 clearOnCancel/OnChange/失焦/OnCancel，不改取消按钮样式/文案/KeepFocus/1ms 视觉延迟。不改 clearable/onlyShowClearWhenFocus/清除按钮、maxLength、图标、搜索/焦点回调、query 或 style；不新增 input-without-icon 隐藏搜索图标分支、onCompositionStart/onCompositionEnd、onSearch 以外的其它 props；不改 Input/TextArea，也不改旧 ShowCancel 的 bool 签名。（注：Round230 §238 已新增 `SearchBarShowSearchIcon(bool)`；此处 input-without-icon 隐藏图标/内边距边界仅指 Round229 当轮。）
- 未测 Dark/Compact/HighContrast/自定义主题 token、RTL/RM/DPR、谓词在空值且未聚焦仍恒 true 的持续显示、ShowCancel(false)/clearable(false)/onlyShowClearWhenFocus/clearOnCancel(false) 组合、ShowCancelWhen 与 AutoFocus/OnSearch 组合、动态 Option、disabled（无该 Option）、Dialog/Overlay/Form/窗口级真实焦点、真实 IME、多 SearchBar、谓词内改信号/抛错/重入、异步/副作用、键盘读屏与动画中间帧。测试仅 Light、ShowCancelWhen 谓词 `value != ""`、后传 false/true/nil 覆盖、390×80 初始图；主流程覆盖 Focus/Type/外部失焦/未聚焦取消/Clear，面板为390×140。无新截图/golden。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 238. Round 230：ant-mobile SearchBar 补齐 input-without-icon 无图标布局（新 Option SearchBarShowSearchIcon(bool)，默认 true；false 隐藏左侧搜索/自定义图标并切换输入框左内边距 4→8，输入域左移16/宽+16；无图标下 Focus/Type/Clear 正常；不改 SearchBarSearchIcon 回落）（2026-12-28，goal round 230）

### 238.1 对照、真实发现

- antd-mobile 5.43.0 `search-bar/search-bar.d.ts:15` `searchIcon?: ReactNode`；`search-bar.js:79-85` 有图标时渲染 `.adm-search-bar-input-box-icon`，无图标时给 Input 加 `adm-search-bar-input-without-icon`。`search-bar.css:13-22` input-box 固定 `padding-left:8px`；`:28-32` 输入框 `padding:4px 8px 4px 4px`；`:41-43` without-icon 将输入框 `padding-left` 改8。故上游无图标分支=不渲染图标节点+输入框左内边距4→8（外层8不变）。本地 Round211 约定 `SearchBarSearchIcon("")`/无效 SVG 回落默认图标（不能改用空串隐藏而破坏旧语义）；此前 `input.go:534-538` 无条件渲染图标且输入框恒 `Padding(dip4,dip8,dip4,dip4)`，无隐藏入口。本轮以默认 true 的布尔 Option 补布局分支，`SearchBarSearchIcon` 旧约定不改。
- probe（`.audit/r230-searchbar-show-icon-probe.log`，Light390×80）实测默认 vs 显式 true 整图相等；default vs false 差异 n=311、bbox `(10,9)-(44,22)`；`Find("搜")` 矩形默认 `{X:25,Y:1,W:364,H:30}`、false `{X:9,Y:1,W:380,H:30}`。无图标下 Focus/Type abc q="abc"/Focused=true，清除按钮存在，Click Clear 后 q=""/Focused=true。

### 238.2 实现

- `ant-mobile/input.go:361` searchBarConfig 增 `showSearchIcon bool`；`:499` 初始化 `clearable:true, clearOnCancel:true, showSearchIcon:true`，默认与原样一致。`:480-486` 新 `SearchBarShowSearchIcon(b bool) SearchBarOption` 只设该开关；true 与未传整图一致，false 隐藏图标并采用无图标内边距。
- `input.go:543-549` 仅在 showSearchIcon 为真时执行原 searchIcon 校验/回落与 `Icon(searchIcon, IconColor(tok.Light), IconSizeDIP(tok.FontSize(8)))`；false 不创建图标。`:617-624` 新增 `fieldLeftPad := dip4`，false 改 `dip8` 后传入 `s.Padding(dip4, dip8, dip4, fieldLeftPad)`；box 原 `PaddingLeft(dip8)` 及高度/间距/字体/焦点色/清除取消/输入/选择与回调路径均不改；false 连自定义 SVG 也隐藏。示例 `samples/mobile/demos_more.go:101` SearchBarDemo 追加 `SearchBarShowSearchIcon(true)`，覆盖导出且默认画面不变。

### 238.3 实测与验证

- `ant-mobile/uiux_searchbar_show_icon_test.go:10 TestUIUXMobileSearchBarShowSearchIcon`（Light390×80，两个子测试）：
  - `default and explicit true match`：未传 vs ShowSearchIcon(true) 整图 `bytes.Equal`，`Find("搜")` 矩形相同。
  - `false hides icon with without-icon padding`：default vs false 整图不同；false + `SearchBarSearchIcon(IconHeartFill)` 与 false 无自定义图标整图 `bytes.Equal`（false 连自定义图标也隐藏）。逐像素 default vs false：n=311、差异 bbox `(10,9)-(44,22)`（仅左端图标/占位文字区域）；`Find("搜")` 输入域 default `{X:25,Y:1,W:364,H:30}`、false `{X:9,Y:1,W:380,H:30}`（X提前16、W+16、Y/H/右缘389不变）。false 下 `Focus("搜")` 可聚焦、`Type("abc")` 得 q="abc"/Focused=true、`Find(loc().Clear)` 存在、`Click(loc().Clear)` 后 q=""/Focused=true（清除保持焦点）。
- 新测在组合回归中显示 PASS `0.01s`，新测加既有 SearchBar/Input 相关测试 PASS `0.507s`（`.audit/r230-searchbar-show-icon-formal.log`；含 SearchBar/AutoFocus/FocusCallbacks/MaxLength/OnSearch/OnSearchSlot/SearchIcon/ShowCancelWhen 等，无回归）。完整 ant-mobile `21.560s` PASS、samples/mobile `2.061s` PASS；gofmt、`git diff --check`、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues 全过；apidiff 完整日志 90 行只有 Compatible changes（本轮 `SearchBarShowSearchIcon: added`，另含前轮未入基线项）、**无 Incompatible**；`TestSamplesCoverExportedAPI` PASS `6.058s`。golden 桌面1556/移动16不变，无 r230 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant28.442s、ant-mobile43.619s、samples49.052s、samples/mobile7.069s、docs/tutorial61.970s、habit-mobile15.373s、gallery12.070s、gallery-mobile6.463s、tools/docsite22.435s，其它包均ok）；第二次最终全仓全绿（ant25.939s、ant-mobile38.520s、samples46.243s、samples/mobile6.971s、docs/tutorial56.659s、habit-mobile14.103s、gallery6.611s、gallery-mobile2.844s、tools/docsite20.976s，其它包均ok）。

### 238.4 边界

- 只新增 `SearchBarShowSearchIcon(bool)`，默认 true；false 隐藏左侧搜索图标（含自定义 SVG），输入框左内边距4→8，输入域左移16/宽+16；box左侧8、外层高度圆角、字号/颜色、输入/清除/取消/焦点/回调/搜索提交不变；`SearchBarSearchIcon("")`/无效 SVG 的默认回落仍保留（仅在图标显示开启时渲染）；false 时自定义源码不显示。未新增任意 ReactNode 图标/自定义颜色尺寸/定位，不改其它 SearchBar props（onCompositionStart/onCompositionEnd 等仍未补）；不改变旧 SearchBarSearchIcon 签名或空串回落。无新增截图/golden（仅初始图与交互断言）。
- 未测 Dark/Compact/HighContrast/自定义主题 token、RTL/RM/DPR、长/空 placeholder、不同宽度语言、show=false 与 ShowCancel(true)/ShowCancelWhen/AutoFocus/OnSearch/clearable(false)/onlyShowClearWhenFocus/clearOnCancel(false) 组合、动态 Option、disabled（无该 Option）、Dialog/Overlay/Form/真实窗口焦点、真实 IME、按住清除/取消、焦点/输入后像素、键盘读屏、动画/中间帧、更多自定义 SVG/解析失败。测试仅 Light390×80 初始图、默认/显式true、false/custom false 对照、一次 Focus/Type/清除及矩形/像素差。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 239. Round 231：ant-mobile Input/TextArea 补齐 autoFocus（新 Option InputAutoFocus(bool) / TextAreaAutoFocus(bool)，默认 false；true 复用 MyGo 布局前 AutoFocus，未手动 Focus 可直接 Type；禁用时不聚焦；Input 聚焦驱动既有清除显隐；不改旧行为）（2026-12-28，goal round 231）

### 239.1 对照、真实发现

- antd-mobile 5.43.0 `input/input.d.ts:7` 的 `InputProps` 从原生 InputHTMLAttributes `Pick` 继承 `autoFocus`；`text-area/text-area.d.ts:4` 的 `TextAreaProps` 同样继承 `autoFocus`（均为原生默认 false）。本地此前 `inputConfig`/`textAreaConfig` 均无该字段，`Input`/`TextArea` 构造 field 后也未请求初始焦点；同族 `SearchBarAutoFocus` 已在 Round227 以 MyGo `Element.AutoFocus()` 落地，基础单行/多行仍缺入口。
- MyGo `ui/focus.go:18-32` 的 `AutoFocus()` 把 beforeLayout 回调登记到当前元素，布局前检查 `node==0/!shown/disabled/inert` 后调用 Focus。因此可复用同机制：true 在初始布局聚焦并可立即输入，禁用时由 MyGo 跳过，不新建焦点状态机。

### 239.2 实现

- `ant-mobile/input.go:32` `inputConfig` 增 `autoFocus bool`；`:79-82` 新 `InputAutoFocus(b bool) InputOption`（默认 false）。`:120-121` 在 `field := ui.TextInputBase(value)` 后仅 `cfg.autoFocus` 为真调用 `field.AutoFocus()`，其余 Placeholder/Password/ReadOnly/MaxLength/OnChange/OnSubmit/Style/清除/Disabled/Form 路径原样。
- `ant-mobile/input.go:231` `textAreaConfig` 增 `autoFocus bool`；`:249-252` 新 `TextAreaAutoFocus(b bool) TextAreaOption`（默认 false）。`:298-299` 在 `field := ui.TextAreaBase(value)` 后仅 true 调用 `field.AutoFocus()`，其余 Rows/ShowCount/MaxLength/Style/Disabled/Form 路径原样。
- 两个 Option 只设自身配置、互不联动；默认 false 维持原有不聚焦/静态画面。示例 `samples/mobile/demos_more.go:81` InputBasicDemo 追加 `InputAutoFocus(false)`，`samples/mobile/demos_official.go:397` TextAreaOfficial 追加 `TextAreaAutoFocus(false)`，均覆盖新导出且不改默认。

### 239.3 实测与验证

- `ant-mobile/uiux_input_textarea_autofocus_test.go:10 TestUIUXMobileInputAutoFocus`（Light300×100，单个 Input，Placeholder "输入"）：未传 vs `InputAutoFocus(false)` Frame 后整图 `bytes.Equal`，两者 `Focused("输入")==false`、q=""；`InputAutoFocus(true)` 在 NewTester 初始布局后未手动 Frame 即 `Focused("输入")==true`，Frame 后仍聚焦，`Type("abc")`→q="abc"/Focused=true，再 Frame 焦点/值不变。预填 "abc"+`InputAllowClear(true)`（默认 onlyShowClearWhenFocus=true）：未 AutoFocus 对照未聚焦且无 Clear；AutoFocus true 后聚焦、`Find(loc().Clear)` 存在且 q 仍 "abc"（真实焦点驱动既有清除显隐）。`InputDisabled(true)+InputAutoFocus(true)` Frame 后不聚焦（`Focused("输入")==false`、q=""）。
- `ant-mobile/uiux_input_textarea_autofocus_test.go:71 TestUIUXMobileTextAreaAutoFocus`（Light300×140，单个 TextArea，Placeholder "描述"）：未传 vs `TextAreaAutoFocus(false)` 整图 `bytes.Equal`，两者不聚焦；true 初始布局后即 `Focused("描述")==true`，Frame 后保持，`Type("abc")`→q="abc"/Focused=true，再 Frame 稳定；`TextAreaDisabled(true)+TextAreaAutoFocus(true)` 不聚焦（q=""）。
- 两条新测在组合回归中各显示 PASS `0.01s`（单独运行分别 0.04s/0.00s；包1.266s），新测加既有 SearchBar/Input/TextArea 相关测试 PASS `0.499s`（`.audit/r231-input-textarea-autofocus-formal.log`；含 TestInput/TestTextArea/TestInputClearHold/TestInputClearTriggersOnChange/SearchBarAutoFocus/ShowSearchIcon 等，无回归）。完整 ant-mobile `22.035s` PASS、samples/mobile `2.052s` PASS；gofmt、`git diff --check`、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues 全过；apidiff 完整日志 92 行只有 Compatible changes（本轮 `InputAutoFocus: added`、`TextAreaAutoFocus: added`，另含前轮未入基线项）、**无 Incompatible**；`TestSamplesCoverExportedAPI` PASS `6.116s`。golden 桌面1556/移动16不变，无 r231 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant27.504s、ant-mobile46.473s、samples57.007s、samples/mobile4.902s、docs/tutorial70.005s、habit-mobile17.073s、gallery12.032s、gallery-mobile5.264s、tools/docsite25.588s，其它包均ok）；第二次最终全仓全绿（ant31.948s、ant-mobile43.718s、samples55.400s、samples/mobile4.245s、docs/tutorial72.042s、habit-mobile18.414s、gallery9.581s、gallery-mobile1.980s、tools/docsite23.168s，其它包均ok）。

### 239.4 边界

- 只新增 `InputAutoFocus(bool)` 与 `TextAreaAutoFocus(bool)`（均默认 false）；true 在构建时调用一次 MyGo AutoFocus，由 beforeLayout 在元素已显示/可聚焦/非禁用时请求初始焦点；不实现持续抢焦/每次更新重聚焦。与 Round227 `SearchBarAutoFocus` 的机制相同但互不影响；Input 聚焦后可驱动既有 OnlyShowClearWhenFocus/清除显隐与 KeepFocus，未改 OnChange/OnSubmit/OnClear/ReadOnly/MaxLength/Password/ShowCount/Disabled/Form/样式/颜色/边框/布局；TextArea 不改 rows/count/maxLength 等。未新增原生 Input 的 onFocus/onBlur/onCompositionStart/onCompositionEnd/min/max/enterKeyHint/onEnterPress 等其它属性，也不改 SearchBar 的其它 props。（注：Round233 §241 已新增 InputOnFocus/InputOnBlur/TextAreaOnFocus/TextAreaOnBlur；Round250 §258 已新增 InputOnEnterPress（无事件对象观察）；此处 onFocus/onBlur/onEnterPress 边界仅指 Round231 当轮。）
- 未测 Dark/Compact/HighContrast/自定义主题 token、RTL/RM/DPR、初始隐藏后条件显示/AutoFocus 重来、多个 Input/TextArea/SearchBar 同时 AutoFocus 竞争、ReadOnly+AutoFocus、Password+AutoFocus、MaxLength/ShowCount/rows 与 AutoFocus 组合、Form/Dialog/Overlay/真实窗口焦点、真实 IME、外部按钮失焦/再次聚焦、按住清除时的焦点/回调计数、动态 Option、disabled 下 Type 尝试、键盘读屏及动画中间帧。测试仅 Light300×100 Input 与 Light300×140 TextArea（空值初始、一次 Type/Frame，Input 预填 abc+AllowClear 的清除显隐，Input/TextArea Disabled 不聚焦）；无新截图/golden。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 240. Round 232：ant-mobile Empty 补齐自定义 image（新 Option EmptyImage(ui.Element)；有效节点替换内置插图并居中保留描述布局，零值/无效回落默认；不改 description/OnClick）（2026-12-28，goal round 232）

### 240.1 对照、真实发现

- antd-mobile 5.43.0 的 `empty/empty.d.ts:3-6` 中 `EmptyProps` 有 `image?: ReactNode`、`imageStyle?: CSSProperties`、`description?: ReactNode`（虽标 deprecated，仍是公开导出）；`empty/empty.js:8-27` 的 renderImageNode：image 为 undefined 渲染内置 EmptyIcon（应用 imageStyle），为 string 渲染带 `adm-empty-image` class/alt="empty" 的 img，否则直接把任意 ReactNode 作为图像返回。`empty/empty.css:8-15` 的 image-container 为 flex 居中，默认图宽64/intrinsic高；description margin-top8、弱色/字号6。本地 Empty 此前只有 EmptyDescription/EmptyOnClick，imgRow 无条件绘制内置 `emptyIconSVG`（64×41），无自定义 image 入口。
- probe（`.audit/r232-empty-image-probe.log`，Light300×160）实测默认 vs `EmptyImage(ui.Element{})` 整图相等；`EmptyImage(ui.Box().Style(s.Width(dip64), s.Height(dip41), s.Background(s.Hex("#ff0000"))))` 整图与默认不同；三者描述矩形同为 `{X:122,Y:73,W:56,H:18.47754}`；自定义红块在 x150 的 y24/44/64 为纯红，y65 与默认一致（白），即替换原64×41图且保持居中与描述布局。

### 240.2 实现

- `ant-mobile/progress.go:17-21` emptyConfig 增 `image ui.Element`；`:26-29` 新 `EmptyImage(img ui.Element) EmptyOption`（对应上游 Empty 的自定义节点形态；本地只收 MyGo 元素），保存 `cfg.image`。`:59-60` Empty 的 imgRow.Children 中若 `cfg.image.Valid()` 则 `cfg.image.ReparentTo(imgRow)` 后 return；零值/无效元素走原 parseSVG(emptyIconSVG) 回落和 `ui.Image(svg).Style(Width64,Height41)`。有效自定义图不强制宽高/样式（同上游 ReactNode 直接替换，由调用方构造 ui.Element 决定），description 的 margin-top8/颜色/字号及 EmptyOnClick/对齐/内边距路径均不改。示例 `samples/mobile/demos_official.go:636` EmptyOfficial 追加 `EmptyImage(ui.Element{})`，覆盖导出且默认空图/布局不变。

### 240.3 实测与验证

- `ant-mobile/uiux_empty_image_test.go:11 TestUIUXMobileEmptyImage`（Light300×160，EmptyDescription "没有数据"）：未传 vs `EmptyImage(ui.Element{})` 整图 `bytes.Equal`（零值回落内置空图）；`EmptyImage(自定义64×41红Box)` 整图与默认不同；三者描述矩形完全相同 `{X:122,Y:73,W:56,H:18.47754}`；自定义图上 x150 的 y=24/44/64 像素为纯红 `{255,0,0,255}`，默认同点非纯红，x150,y65 的自定义像素与默认相等（红块只占41高并以中心列居中）。自定义元素在 view 内构造并用 `ui.Box().Style(s.Width(dip64),s.Height(dip41),s.Background(s.Hex("#ff0000")))`，验证 ReparentTo 后正常显示。
- 新测单独运行 PASS `0.23s`（包1.630s），组合回归中显示 PASS `0.01s`；新测加 `-run Empty` 命中的既有 TestEmpty/TestRadioGroupNilSignalEvenWhenEmpty/TestLineChartEmptyPoints PASS `0.354s`（`.audit/r232-empty-image-formal.log`）。完整 ant-mobile `17.139s` PASS、samples/mobile `2.060s` PASS；gofmt、`git diff --check`、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues 全过；apidiff 完整日志 93 行只有 Compatible changes（本轮 `EmptyImage: added`，另含前轮未入基线项）、**无 Incompatible**；`TestSamplesCoverExportedAPI` PASS `6.188s`。golden 桌面1556/移动16不变，无 r232 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant22.226s、ant-mobile39.865s、samples48.354s、samples/mobile8.913s、docs/tutorial66.953s、habit-mobile7.878s、gallery9.917s、gallery-mobile4.658s、tools/docsite28.302s，其它包均ok）；第二次最终全仓全绿（ant24.146s、ant-mobile48.298s、samples64.509s、samples/mobile7.231s、docs/tutorial90.575s、habit-mobile27.451s、gallery9.585s、gallery-mobile4.871s、tools/docsite30.338s，其它包均ok）。

### 240.4 边界

- 只新增 `EmptyImage(ui.Element)`，有效元素替换内置空图并居中占位；零值（`ui.Element{}`；值类型不能传 nil）/无效元素回落默认。自定义图由调用方决定尺寸/内容/样式，不强制64×41；同尺寸时 description 位置不变，尺寸不同则按列布局自然变化（与上游直接节点相同）。不改 EmptyDescription（空串仍不显示）/EmptyOnClick/默认对齐/内边距24/默认图/颜色字号；未新增 imageStyle、string URL img、alt/lazy/onError 等其它上游 image 形态；上游 Empty 的 deprecated 状态不作更改。示例用 `ui.Element{}` 而非 nil（nil 不能作为 ui.Element 实参；本轮早期示例误写已改为零值）。
- 未测 Dark/Compact/HighContrast/自定义主题 token、RTL/RM/DPR、自定义图不同宽高比/大图/远程URL字符串/损坏图/emoji/任意复杂节点、长/空/无 description、Empty在窄宽/不同对齐容器、EmptyOnClick 点击自定义图、多次重建 ReparentTo、动态 Option、多个 Empty 并存、读屏语义/键盘/动画。测试仅 Light300×160 与64×41纯红Box、一次初始图比较和像素采样。无新截图/golden。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 241. Round 233：ant-mobile Input/TextArea 补齐 onFocus/onBlur（新 Option InputOnFocus/InputOnBlur/TextAreaOnFocus/TextAreaOnBlur(func())；无事件对象；Input 先更新内部 focus 再回调、与清除显隐/AutoFocus 兼容；TextArea 透传；默认 nil 不改行为）（2026-12-28，goal round 233）

### 241.1 对照、真实发现

- antd-mobile 5.43.0 `input/input.d.ts:7` 的 `InputProps` 原生 Pick 包含 `onFocus`/`onBlur`；`input/input.js:77-86` 的 onFocus 先 `setHasFocus(true)` 再调用 `mergedProps.onFocus(e)`，onBlur 先 `setHasFocus(false)`、`checkValue()` 再 `mergedProps.onBlur(e)`。`text-area/text-area.d.ts:4` 同样 Pick `onFocus`/`onBlur`；`text-area/text-area.js:129-130` 直接透传 `props.onFocus`/`props.onBlur`。本地此前 Input 的 `field.OnFocus` 只在 `cfg.clear` 内创建内部 focus 信号，无用户回调 Option；TextArea 完全没有焦点回调入口。
- MyGo `Element.OnFocus`（`ui/engine.go:1973-1980`）是单槽回调 `func(bool)`，所以 Input 必须把原有清除显隐的内部 focus 信号与用户 OnFocus/OnBlur 合并进同一个 field.OnFocus：先更新内部 focus，再按 in 调用用户回调，对齐上游 setHasFocus→用户回调的顺序。TextArea 只有用户回调，可直接挂接。

### 241.2 实现

- `ant-mobile/input.go:33-34` inputConfig 增 `onFocus`/`onBlur func()`；`:48-55` 新 `InputOnFocus(fn func())`/`InputOnBlur(fn func()) InputOption`（对应上游继承原生 onFocus/onBlur，本地无事件对象/参数）。`:184-200` 仅在 cfg.clear 时创建内部 `focus`；只要 cfg.clear 或任一用户回调非 nil，就设置单一 `field.OnFocus(func(in bool){...})`：先 `focus.Set(in)`（focus 非 nil 时），in=true 调 `cfg.onFocus()`，否则调 `cfg.onBlur()`。无回调/无 clear 的旧 Input 不挂任何 handler；清除 Dynamic 继续读同一 focus 信号，OnChange/OnClear/KeepFocus/ReadOnly/Password/MaxLength/Disabled/Form 路径不改。
- `ant-mobile/input.go:257-258` textAreaConfig 增 onFocus/onBlur；`:276-282` 新 `TextAreaOnFocus(fn func())`/`TextAreaOnBlur(fn func()) TextAreaOption`；`:336-346` 任一回调非 nil 时 `field.OnFocus`：in=true 调 TextAreaOnFocus，in=false 调 TextAreaOnBlur。AutoFocus/ShowCount/MaxLength/rows/Style/Disabled/Form 不变。示例 `samples/mobile/demos_more.go:81` InputBasicDemo 追加 `InputOnFocus(nil)`/`InputOnBlur(nil)`，`samples/mobile/demos_official.go:397` TextAreaOfficial 追加 `TextAreaOnFocus(nil)`/`TextAreaOnBlur(nil)`，覆盖导出且默认无回调/画面不变。

### 241.3 实测与验证

- `ant-mobile/uiux_input_textarea_focus_callbacks_test.go:10 TestUIUXMobileInputFocusCallbacks`（Light300×100/140）：
  - 未传 vs `InputOnFocus(nil)`+`InputOnBlur(nil)` Frame 后整图 `bytes.Equal`。
  - q="abc"、InputAllowClear(true)、Column 内 Input+Button "外部"：初始 foci=0/blurs=0、不聚焦、Clear 隐藏；Focus("输入")→Frame 后 foci=1/blurs=0/Focused=true、Clear 可见；Click(loc().Clear) 后 q=""、foci仍1/blurs0/Focused=true、Clear 消失；Type("ab") 后 q="ab"、foci/blurs仍1/0/Focused=true；Click("外部")→Frame 后 foci=1/blurs=1/Focused=false/外部聚焦/q仍"ab"、Clear 隐藏；再次 Focus("输入")→foci=2/blurs=1/Focused=true。
  - `InputAutoFocus(true)`+OnFocus/OnBlur+q="xyz"+AllowClear：NewTester 初始布局即 Focused("自动")=true、af=1/ab=0；Frame 后不变且 Clear 可见、q="xyz"；Click("外部自动") 后 af=1/ab=1、Focused=false（AutoFocus 也走同一用户 OnFocus 桥接）。
  - 不启用 AllowClear 的 Input（focus 为 nil 但回调存在）：Focus("普通") 后 pf=1/pb=0/Focused=true；Click("外部普通") 后 pf=1/pb=1/Focused=false（用户回调独立工作）。
- `ant-mobile/uiux_input_textarea_focus_callbacks_test.go:146 TestUIUXMobileTextAreaFocusCallbacks`（Light300×140/160）：
  - 未传 vs `TextAreaOnFocus(nil)`+`TextAreaOnBlur(nil)` 整图 `bytes.Equal`。
  - q=""、Column 内 TextArea+Button "外部区域"：初始 tf=0/tb=0、不聚焦；Focus("描述")→tf=1/tb=0/Focused=true；Type("xy")→q="xy"、计数仍1/0；Click("外部区域")→tf=1/tb=1/Focused=false/外部聚焦/q仍"xy"；再 Focus("描述")→tf=2/tb=1。
  - `TextAreaAutoFocus(true)`+独立 af/ab 计数：初始布局即 Focused("自动描述")=true、af=1/ab=0；Frame 后不变；Click("外部自动区域") 后 af=1/ab=1、Focused=false。
- 两条新测单独运行 PASS `0.03s`/`0.01s`（包1.158s），组合回归中显示 `0.01s`/`0.00s`；新测加既有 SearchBar/Input/TextArea 相关测试 PASS `0.597s`（`.audit/r233-input-textarea-focus-callbacks-formal.log`；含既有 Input/TextArea/清除/AutoFocus/InputOnClear 等，无回归）。完整 ant-mobile `19.639s` PASS、samples/mobile `2.213s` PASS；gofmt、`git diff --check`、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues 全过；apidiff 完整日志 97 行只有 Compatible changes（本轮 `InputOnFocus: added`、`InputOnBlur: added`、`TextAreaOnFocus: added`、`TextAreaOnBlur: added`，另含前轮未入基线项）、**无 Incompatible**；`TestSamplesCoverExportedAPI` PASS `5.609s`。golden 桌面1556/移动16不变，无 r233 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant25.926s、ant-mobile38.368s、samples45.563s、samples/mobile5.903s、docs/tutorial61.443s、habit-mobile18.451s、gallery11.202s、gallery-mobile3.833s、tools/docsite22.974s，其它包均ok）；第二次最终全仓全绿（ant23.277s、ant-mobile39.332s、samples45.206s、samples/mobile4.376s、docs/tutorial60.559s、habit-mobile14.641s、gallery7.998s、gallery-mobile2.253s、tools/docsite19.715s，其它包均ok）。

### 241.4 边界

- 只新增 `InputOnFocus/InputOnBlur/TextAreaOnFocus/TextAreaOnBlur(func())` 四个无参无事件对象回调（默认 nil 不改行为）。Input 内部 focus 信号仅 cfg.clear 时创建；有 clear 或任一回调时只挂一个合并 handler，先更新内部 focus 再调用户回调（对齐上游顺序）。清除 KeepFocus 不清焦点，不重复 OnBlur/OnFocus；AutoFocus 初始聚焦经同一路径触发一次用户 OnFocus；外部失焦/再次 Focus 各触发一次对应回调；无 clear 时用户回调独立工作。TextArea 直接转发 in=true/false 到两回调，无内部状态。未改 OnChange/OnClear/OnSubmit/clearable/onlyShowClearWhenFocus/ReadOnly/Password/MaxLength/ShowCount/Disabled/样式/布局；未新增原生 Input/TextArea 的 onCompositionStart/onCompositionEnd、onPaste、onClick、onKeyDown/onKeyUp、InputRef focus/blur 等接口，也不改 SearchBar 的焦点回调。
- 未测 Dark/Compact/HighContrast/自定义主题 token、RTL/RM/DPR、disabled/ReadOnly/Password+回调组合、回调内改信号/重新 Focus/清空/抛错重入、按住清除/取消时回调计数、Form/Dialog/Overlay/真实窗口焦点、真实平台 IME 组合、多个字段间 Tab 切换/动态 Option、键盘读屏及动画中间帧。测试仅 Light300×100 Input、Light300×140/160 TextArea；Input 涵盖 q=abc+AllowClear 的 Focus→Clear→Type→外点→再 Focus、AutoFocus+q=xyz、无 AllowClear 回调；TextArea 涵盖空值 Focus→Type→外点→再 Focus、AutoFocus 初始焦点/外点。无新截图/golden。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 242. Round 234：ant-mobile Checkbox/Radio 补齐有效激活 onClick（新 Option CheckboxOnClick/RadioOnClick(func())；无事件对象；点击与键盘 Enter/Space 激活中最先回调，再执行既有切换/OnChange；Radio 重复点已选项只触发 onClick 不触发 OnChange；disabled 不回调；默认 nil 视觉不变）（2026-12-28，goal round 234）

### 242.1 对照、真实发现

- antd-mobile 5.43.0 `checkbox/checkbox.d.ts:16` 与 `radio/radio.d.ts:15` 均有独立于 onChange 的 `onClick?: (event) => void`；`checkbox/checkbox.js:71-72` 把 `props.onClick` 直接挂到 `<label>`，`:82` 的 NativeInput `onChange` 走 `setChecked`（切换并调用 `props.onChange`）；`radio/radio.js:58-59` 同样把 `props.onClick` 挂到 label，`:68` 的 NativeInput onChange 走 `setChecked`。两者 onClick 是标签点击通知，不表示“选中值变化”，所以重复点击已选 Radio 时仍应触发 onClick，而 OnChange 保持不触发。本地此前只有内部 checkRow 的 onClick handler 负责切换/OnChange，公开入口只有 CheckboxOnChange / RadioOnChange，没有独立 onClick Option。
- 本地 `checkRow`（`ant-mobile/checkbox.go:94-138`）对未 disabled 的行挂 `row.OnClick(onClick)` 与 Enter/Space 的 `OnKey` 到同一个激活闭包（`:126-137` 的 `!disabled` 守卫）；disabled 行完全不挂 handler。所以本轮将用户 onClick 合并进该激活闭包最前，Checkbox/Radio 复用同一 `checkConfig.onClick` 字段。未修改 Role/Checked/Disabled/标签间距/图标/焦点或选中信号归属。

### 242.2 实现

- `ant-mobile/checkbox.go:143-151` 共享 `checkConfig` 增 `onClick func()`（Radio 复用）；`:159-162` 新增 `CheckboxOnClick(fn func()) CheckboxOption`。`:210-218` 在既有切换闭包最前调用 `cfg.onClick()`（非 nil 时），随后 `checked.Set(!checked.Get())`、再 `cfg.onChange()`；nil 时路径与旧版一致。该闭包正是 checkRow 的点击与 Enter/Space 共用入口，键盘激活同样先回调用户，禁用仍由 checkRow 不挂 handler 拦截。
- `ant-mobile/radio.go:24-27` 新增 `RadioOnClick(fn func()) RadioOption`，复用 `checkConfig.onClick`；`:80-91` 闭包最前调用 `cfg.onClick()`，然后保留原 `if selected.Get()==value { return }` 早退：已选中项 onClick 仍触发、OnChange 仍不触发；切换到新值才 `selected.Set(value)` 并调 `cfg.onChange()`。RadioGroup/RadioGroupHorizontal 的 opts 原本传给每项 Radio，RadioOnClick 经组共享到每个有效行，组结构/布局不改。
- 示例 `samples/mobile/demos_more.go:537` 在既有 Checkbox 示例追加 `antmobile.CheckboxOnClick(nil)`，`:538` 在既有 RadioGroup 示例追加 `antmobile.RadioOnClick(nil)`；两者原行尾追加、无新增示例或行号漂移，覆盖导出并保持默认视觉/行为。
- 不新增事件对象（antd React.MouseEvent），回调为无参 `func()`，对应本地既有 OnChange/OnClick 选项风格；不改 OnChange 参数/语义、单选互斥、CheckboxGroupDisabledAll/RadioDisabled 禁用逻辑或任何颜色/间距/图标/动画。

### 242.3 实测与验证

- 新增 `ant-mobile/uiux_checkbox_radio_click_test.go:12 TestUIUXMobileCheckboxOnClick`（Light 240×120/150）：默认 vs `CheckboxOnClick(nil)` 整图 `bytes.Equal`；Column 内普通 Checkbox + disabled Checkbox。两态显示首点 trace click:false→change:true、checked=false→true、clicks1/changes1；次点 trace click:true→change:false、checked=true→false、clicks2/changes2；Focus("复选项") 后 Enter 与 Space 各触发 click:旧值→change:新值并翻转 checked（counts3、4）；Click("禁复选") 无回调、checked=false、counts 不变。
- 同文件 `:83 TestUIUXMobileRadioOnClick`（Light 240×120/180）：默认 vs `RadioOnClick(nil)` 整图 `bytes.Equal`；Column 内甲/乙及禁用单选。初始 sel=0，Click("甲")（已选中）trace click:0、clicks1/changes0、sel0；Click("乙") trace click:0→change:1、sel1、clicks2/changes1；再 Click("乙") trace click:1、clicks3/changes1；Focus("乙") 后 Enter/Space 各只增 onClick（clicks4、5，changes1、sel1）；Click("禁单") 无回调、sel1、计数不变。
- 同文件 `:166 TestUIUXMobileRadioGroupOnClick`（Light 240×150，RadioGroup 共用 RadioOnClick/RadioOnChange）：Click 已选甲 clicks1/changes0/sel0；Click 乙 clicks2/changes1/sel1；再 Click 乙 clicks3/changes1/sel1，证明 OnClick 与 OnChange 分离且组共享选项生效。
- 新测单独 PASS `0.03s`/`0.01s`/`0.00s`（包1.343s），组合回归（目标三测+Checkbox/Radio/A11y）PASS `0.639s`（`.audit/r234-checkbox-radio-click-formal.log`）；samples/mobile PASS `2.804s`、完整 ant-mobile PASS `21.930s`；gofmt、`git diff --check`、`go vet ./...`、`go run ./internal/check`、`golangci-lint run ./...` 0 issues 全过；apidiff 完整日志 99 行仅 Compatible changes（本轮 `CheckboxOnClick: added`、`RadioOnClick: added`，另含前轮未入基线项）、无 Incompatible；`TestSamplesCoverExportedAPI` PASS `5.848s`；golden 桌面1556/移动16不变、无 r234 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant25.278s、ant-mobile41.567s、samples48.453s、samples/mobile5.920s、docs/tutorial63.106s、habit-mobile16.765s、gallery11.828s、gallery-mobile5.579s、tools/docsite20.111s，其它包均ok）；第二次最终全仓全绿（ant23.558s、ant-mobile42.093s、samples47.308s、samples/mobile4.907s、docs/tutorial62.692s、habit-mobile14.580s、gallery8.442s、gallery-mobile2.098s、tools/docsite20.005s，其它包均ok）。

### 242.4 边界

- 只新增 `CheckboxOnClick(func())` 与 `RadioOnClick(func())` 两个无参无事件对象回调（默认 nil 不改视觉/行为）。本地确定顺序：在有效点击或键盘 Enter/Space 的激活中最先调用用户回调（此时信号仍是旧值），随后 Checkbox 切换/OnChange 或 Radio 判等后切换/OnChange；可在回调中观察到旧值，但未测回调内改信号/二次点击/panic 重入。Radio 重复点已选项与 keyboard Enter/Space 已选项只触发 OnClick 不触发 OnChange；Checkbox 每次有效激活都同时增 OnClick 与 OnChange。disabled 行 `checkbox.go:126-137` 不挂 handler，点击/键盘都不回调、状态不变；上游 label 透传 onClick 在浏览器 disabled 下的 click 细节未实测，不宣称该禁用态与上游完全一致。上游 label 的 onClick 与 native input change 的浏览器先后顺序未做实测，不宣称事件顺序完全等同于 React；本地顺序以本段与测试为准。
- 未新增 Event 对象/鼠标按钮/坐标/源元素信息，不新增 controlled `visible`/`checked` 属性的其它模型，不改 CheckboxGroup/RadioGroup 独立选项、OnChange、OnMouseDown/Up、键盘其它按键、读屏 Checked/Mixed、禁用穿插、动画、焦点环/主题 token/颜色/布局；不新增 onClick 到 CheckboxGroup/RadioGroup 根层（只通过 RadioOnClick 逐项共享）。未测 Dark/Compact/HighContrast/自定义主题、RTL/RM/DPR、长标签/窄宽换行、Block/Indeterminate/RadioBlock+RadioOnClick 组合、CheckboxGroupDisabledAll/Group disabled/动态 Option/动态 items、Form/Dialog/Overlay、按住/拖出取消、双键同按、真实键盘读屏、真实指针坐标/触控、动画中间帧与多实例互扰；测试仅 Light 上述三块。无新截图/golden。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 243. Round 235：ant-mobile Toast 补齐 maskClickable（新 Option ToastMaskClickable(bool)，默认 true 保持穿透；false 用透明全屏拦截层阻止背后点击，保留卡片外观/位置/动画/读屏 RoleStatus，随 Toast 到期/消失恢复；无事件对象）（2026-12-28，goal round 235）

### 243.1 对照、真实发现

- antd-mobile 5.43.0 `toast/toast.d.ts:9,14` 的 ToastProps 有 `maskClickable?: boolean`；`toast/toast.js:9-12` 默认 true；`:51-62` 始终渲染 Mask（opacity 0），其 style `pointerEvents: maskClickable ? 'none' : 'auto'`，并在 `disableBodyScroll: !maskClickable` 时锁定滚动；`toast/toast.css:9-23` 的 toast main 自带 `pointer-events: all`。默认 true 表示点击穿透到背后页面；false 则全屏遮罩拦截点击。本地 `ant-mobile/toast.go` 之前把所有 Toast 卡片硬写 `IgnoreInput(true)`（注释也写默认 maskClickable=true），无公开开关，用户无法选择阻挡交互反馈。
- MyGo `ui.ToastViewportBase` 的视口自身 `.PassThrough(true)` 只让视口容器穿透，子节点仍按命中规则接收（MyGo `ui/inputmore.go:114-148`）。Toaster 在视口列的内建 OnHover 用 `ts.hover` 暂停 Toast 计时（MyGo `ui/toast.go:127-129,354-373`）；本地 Toast 无 ActionButton/CloseButton 且默认卡片 `IgnoreInput(true)`，原本不会触发暂停；新增全屏可命中层会让 hover 出现并暂停 duration。为对齐上游 Toast 固定 `setTimeout`（`toast/methods.js:34-40`）且保证 false 能按期自动关闭，本轮把该视口暂停回调替换为无操作。

### 243.2 实现

- `ant-mobile/toast.go:44-54` toastConfig 增 `maskClickable bool`（bool 仍可比，编译期守卫/既有可比测试保留）；`:77-83` 新增 `ToastMaskClickable(b bool) ToastOption`（默认 true）。`:301` `Toast()` 初始化明确设 `maskClickable: true`，避免零值 bool 把默认 Toast 误变为阻断。
- 传输：`toast.go:94-125` 保持 `toastTypeEncode` 的「position|kind」不变，新增 `toastTypeEncodeWithMask`：true 原编码、false 追加 `|block`；`toastMaskClickableFromType` 按后缀读出开关；`toastTypeDecode` 先 TrimSuffix 再按原规则拆 position/kind，旧「只写 kind」路径仍为 center+kind+可穿透；`:328` `Toast()` 写 Type。
- viewport：`:155-171` 在既有 `.PassThrough(true)` 后 `viewport.OnHover(func(bool) {})` 覆盖 MyGo 的暂停回调（代码注释写明理由）。`:181` 解码 maskClickable；`:260-267` true 走原路径 root card+`IgnoreInput(true)`；`:269-288` false 时把原 `msg.Root` 变透明全屏 wrapper：`RoleNone`/空 Label/空 OnClick（MyGo 需要交互属性才参与命中），`Width(Fill)+Height(Fill)+Align(Center)+Justify(Center)`，原 animAttrs 放外层承接淡入淡出；内层新建 `Column().Role(RoleStatus).Label(msg.Title)`，复用原 `cardAttrs`（黑底70%、radius8、maxWidth204、padding/icon、Dynamic Top 位置偏移）与 content 子树。全屏层是 Toast 自身根，没有额外全局状态，随 ghost/卸载消失；视觉卡片与 RoleStatus 边界保持原样。

### 243.3 实测与验证

- 新增 `ant-mobile/uiux_toast_mask_clickable_test.go:12 TestUIUXMobileToastMaskClickableTruePassesPointer` Light390×300：`ToastMaskClickable(true)` 显式 true，默认 duration0 位于中心的 Toast 盖住背后按钮中心，仍 Click 背后成功 clicks=1，HasText 保留。既有无 Option 的 `TestToastMaskClickablePassesPointer` 也保持 PASS。
- `:64 TestUIUXMobileToastMaskClickableFalseBlocksPointer` Light390×300，`ToastMaskClickable(false)+ToastDuration(2s)+ToastOnClose`：稳定后 `Find("阻隔提示")` 是卡片 84×46.5（<390×300），`AccessByRole(RoleStatus,"阻隔提示").Bounds` 与卡片矩形差<0.01；背后按钮中心在卡片内；基线(5,5) 与开启后相同（全屏层不染色），卡片左内边距采样点与基线不同（内层深色卡片仍画）；Click 背后被挡 err≠nil、clicks0；Advance 2s 等待动画结束后 ToastOnClose=1，再 Click 背后成功 clicks1（遮罩随 Toast 消失恢复；该路径也验证 hover 下 2s duration 仍会到期）。
- `:154 TestUIUXMobileToastMaskClickableFalsePositions` Light390×300，maskClickable=false 的纯文字 Toast 在 top/center/bottom 的 Find 矩形中心Y=60/150/240（tol1.5）且矩形仍非全屏，证明 wrapper 把原 Top 动态偏移正确放到内层卡片。
- `:199 TestUIUXMobileToastMaskTypeEncoding`：mask=true 编码与原 `toastTypeEncode` 完全一致；false 为 `plain+"|block"`；两者 decode 得到同一 position/kind 且 mask flag 正确；无分隔符旧 kind Type 按 true 兼容。
- 新测单独 PASS `0.02s`/`0.02s`/`0.01s`/`0.00s`（包1.269s）；组合回归（新测+既有 Toast/A11y）PASS `1.493s`；samples/mobile `2.609s`、完整 ant-mobile `22.344s` PASS；gofmt、diff-check、vet、internal check、lint0 全过；apidiff 完整日志100行仅 Compatible 新增 ToastMaskClickable，无 Incompatible；docs 覆盖 `5.431s`；golden1556/16不变、无r235探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant26.059s、ant-mobile44.281s、samples55.581s、samples/mobile6.234s、docs/tutorial73.432s、habit-mobile17.288s、gallery10.761s、gallery-mobile4.514s、tools/docsite25.748s，其它包均ok）；第二次最终全仓全绿（ant26.576s、ant-mobile43.700s、samples48.151s、samples/mobile3.394s、docs/tutorial67.908s、habit-mobile9.595s、gallery7.549s、gallery-mobile2.775s、tools/docsite24.875s，其它包均ok）。

### 243.4 边界

- 仅新增 `ToastMaskClickable(bool)` 默认 true（无事件对象/坐标）；true 路径行为/视觉/透传/读屏保持；false 仅加透明全屏命中层拦截背后指针点击，保留原 Toast 卡片外观/位置/动画/RoleStatus/文案与固定 duration（不受 hover 暂停）。未改变 ToastIcon/ToastPositionOf/ToastDuration/ToastOnClose 或默认 Toast 透传。false 的更大选择范围是在 `toast.go` 的 Toast 自身根，随到期或被清除的 ghost 生命周期出现消失；未新增 ToastClear 按钮/键盘关闭/点击遮罩关闭等交互。
- 上游 maskClickable=false 的 Mask 还 `disableBodyScroll:true`，MyGo 无 DOM body scroll 概念；本轮只实现并验证指针点击拦截，未验证/不声称完整滚动锁定（嵌套 ScrollView/wheel/touch 滚动另属引擎边界）；也未实现 maskStyle、maskClassName、stopPropagation 配置。
- 为避免全屏命中层导致 MyGo 内建“指针在视口内暂停 Toast 时间”的新暂停，viewport 的 OnHover 暂停回调改为无操作（只影响 antmobile 安装的自绘 Toast 宿主；该宿主无 ActionButton/CloseButton，默认卡片 IgnoreInput=true 旧路径本就不能 hover 暂停）；未提供 ActionButton/CloseButton 或通用 ui.ToastViewportBase 的其它能力。
- 未测 Dark/Compact/HighContrast/自定义主题 token、RTL/RM/DPR、带 Icon/Loading/description 的 false Toast（测试仅纯文字）、窄宽/长文案/换行/maxHeight overflow、top/bottom 位置下多文本、ToastClear 强制关闭 false、多个 Toast 并存/不同 key/覆盖同一 key、嵌套 ScrollView/wheel/touch 滚动锁定、真实窗口/多窗口/真实指针与触摸、键盘 Tab/Escape/读屏遍历、ReduceMotion、入场退场中间帧/ghost 移除时序、连续重建/多实例。测试仅 Light390×300，无新截图/golden。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 244. Round 236：ant-mobile CheckList 补齐 readOnly（新 Option CheckListReadOnly(bool)，默认 false；true 整组不可点击/不可聚焦/不触发 OnChange、不改集合；只读不改视觉/选中 Check 图标，disabled 仍独立；无事件对象）（2026-12-28，goal round 236）

### 244.1 对照、真实发现

- antd-mobile 5.43.0 `check-list/check-list.d.ts:5,13` 的 CheckListProps 有 `readOnly?: boolean`（同类型还有 multiple、activeIcon、extra、disabled 等）。`check-list/check-list.js:31-45` 把 readOnly 下发 context；`check-list-item.js:15,26-38` 的 item `readOnly = props.readOnly || context.readOnly`，onClick 最前 `if (readOnly) return;`（不 uncheck/check、不调用 props.onClick），并给 List.Item `clickable: !readOnly`；disabled 则独立传给 List.Item。`check-list.css:6-8` 对只读只设 `cursor: unset`，不淡化、不换色；Check 图标仍按 active 显示。本地 CheckList 只有 multiple/disabled/onChange/header，没有组级 readOnly 入口；disabled 有 40% 淡化，不适合表达“保持原样但不响应”。
- 本地 `selector.go` 每个 CheckList 行在未 disabled 时挂 OnClick/OnKey（Enter/Space）并套 Pressed 底色；所有行都 `.Focusable().Role(RoleCheckBox).Checked(...)`。组级 readOnly 需关闭这些交互但保留 Checked/Check 图标/文字样式/选中集合，且 disabled+readOnly 仍按逐项 disabled 显示。MyGo `Element.ReadOnly(bool)` 是独立读屏状态，可与 RoleCheckBox/Checked 合用，不改视觉。

### 244.2 实现

- `ant-mobile/selector.go:18-24` checkListConfig 加 `readOnly bool`；`:51-57` 新增 `CheckListReadOnly(b bool) CheckListOption`，默认 false。`:110-113` 所有行仍 `Role(RoleCheckBox).Checked(...).ReadOnly(cfg.readOnly)`；只读时不调用 `Focusable()`，普通/false 仍可聚焦。`:153-159` 只读时不挂按压缩放样式；`:161` 保留 `row.Disabled(disabled).DimDisabled(false)`；`:162-190` 只读时不进入既有 toggle/OnClick/OnKey 块（原 if !disabled 改为 `!disabled && !cfg.readOnly`）。选中的 Check 图标、文字颜色、默认/disabled 淡化不变，disabled 逐项逻辑仍独立判断；禁用+只读行同时暴露 Disabled/ReadOnly。
- 示例 `samples/mobile/demos_more.go:550` 在既有单选 CheckList 原行尾追加 `antmobile.CheckListReadOnly(false)`（默认等价、无新增行/视觉变化，覆盖导出）。未新增 per-item readOnly（本地 items 为 []string + []bool disabled 的数据模型），未改 Selector/Checkbox/Radio/List 等，也未改 CheckListMultiple/Single/Disabled/OnChange/Header 构造签名或 UI 结构。

### 244.3 实测与验证

- `ant-mobile/uiux_checklist_readonly_test.go:10 TestUIUXMobileCheckListReadOnly` Light390×200：默认 vs `CheckListReadOnly(false)` 整图 `bytes.Equal`；默认 vs `CheckListReadOnly(true)`（同 sel {0}）也 `bytes.Equal`（只读不淡化/不换色，Check 保留）。只读行 AccessByRole(RoleCheckBox,"甲") Checked=true、ReadOnly=true、Focusable=false；乙 Checked=false、ReadOnly=true、Focusable=false。Click("乙") 与 Click("甲") 均命中但不改集合（仍仅 {0}）、changed=0；Focus("甲") 返回不可聚焦错误；随后 Key Space/Enter 仍不改集合、changed=0。
- 同文件 `:67 TestUIUXMobileCheckListReadOnlyModesAndDisabled`：只读 single（multiple=false）与只读 multiple（true）各自单击乙/甲后集合仍 {0}、OnChange=0；显式 false 时甲 ReadOnly=false/Focusable=true，Focus 后 Enter 选中甲 changed=1，Click 乙单选切到 {1} changed=2；只读+CheckListDisabled 的禁乙行 info.Disabled=true、ReadOnly=true、Focusable=false（disabled 与 readOnly 可叠加且各自可读）。
- 新测单独 PASS `0.05s`/`0.02s`（包1.416s），组合回归中显示 `0.01s`/`0.00s`、目标相关回归 PASS `0.706s`；samples/mobile PASS `2.312s`、完整 ant-mobile PASS `20.666s`；gofmt、diff-check、vet、internal check、lint0 全过；apidiff 完整日志101行仅 Compatible 新增 CheckListReadOnly（另含前轮未入基线项）、无 Incompatible；docs 覆盖 `4.374s`；golden1556/16不变、无r236探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant26.889s、ant-mobile41.268s、samples51.757s、samples/mobile14.731s、docs/tutorial70.064s、habit-mobile21.305s、gallery11.027s、gallery-mobile7.884s、tools/docsite28.852s，其它包均ok）；第二次最终全仓全绿（ant22.775s、ant-mobile39.132s、samples45.064s、samples/mobile6.764s、docs/tutorial60.775s、habit-mobile12.896s、gallery10.195s、gallery-mobile3.089s、tools/docsite20.249s，其它包均ok）。

### 244.4 边界

- 只新增整组 `CheckListReadOnly(bool)` 无事件对象；readOnly 不写/不重置信号、不改 OnChange/集合、Check 图标、文字/背景/边框/淡化、行高/布局、禁用淡化；只读行不挂指针/键盘切换和 Pressed，且不 Focusable（对齐上游 clickable:false 的 div）；读屏通过 Checked+ReadOnly 暴露状态（上游 CheckList 项本身无 native checkbox role，此处沿用本地已有 RoleCheckBox 可访问模型）。未新增 item 级 readOnly、activeIcon、extra、defaultValue/value（本地信号绑定同名语义）、mode；未改 disabled 的逐项语义和行按压色/回调。未测 Pressed/Hover/Focus 中间帧（只验证静态图与操作结果）、Dark/Compact/HighContrast/自定义主题、RTL/RM/DPR、长文案/窄宽、0/负 count、空 items、动态 items/动态切换 readOnly、混合 disabled/readOnly 多行、Form/Dialog/Overlay、真实指针触摸、键盘 Tab 顺序/读屏、ReduceMotion、动画/重建/多实例；测试仅 Light390×200。无新截图/golden。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 245. Round 237：ant-mobile Space 补齐 wrap（新 Option SpaceWrap(bool)，默认 false；仅横向 Space 在受限宽度折行，复用 SpaceGap 间距；纵向/默认/视觉不变；无事件对象）（2026-12-28，goal round 237）

### 245.1 对照、真实发现

- antd-mobile 5.43.0 `space/space.d.ts:8` SpaceProps 有 `wrap?: boolean`；`space/space.js:16-22` 在 `props.wrap` 时加 `adm-space-wrap`，仍按 `direction` 加 horizontal/vertical 类；`space/space.css:28-34` 仅 `.adm-space-horizontal.adm-space-wrap` 设 `flex-wrap:wrap; margin-bottom:calc(var(--gap-vertical)*-1)` 和 item `padding-bottom:var(--gap-vertical)`，即水平 Space 才换行，换行后的行间距取垂直 gap、列间距取水平 gap；`:19-27` 默认不换行。本地 Space 只暴露 SpaceVertical/Gap/Block/Justify/Align/OnClick/AriaLabel，Row 用 `s.Gap(tok.Space(gapMul))`（横纵同值），无 Wrap 入口；其匹配上游 wrap 属缺失的可见布局能力。
- MyGo style 有 `s.Wrap(true)` 可设置 flex-wrap；本地 Row 默认不换行，`SpaceBlock(true)` 让横向 Row `AlignSelf(Stretch)` 填满父宽。于是把 `cfg.wrap` 映射为横向分支的 `s.Wrap(true)`，并复用 Row 的 `s.Gap(gap)` 作为列/行间距。上游 wrap 的负 margin 用于抵消最后一行额外 padding-bottom，本地 `gap` 只在行间生效且不产生尾随底部，因此无需负 margin。

### 245.2 实现

- `ant-mobile/layout.go:15-24` spaceConfig 增 `wrap bool`；`:35-39` 新增 `SpaceWrap(b bool) SpaceOption`（默认 false）。`:69-112` Space 的横向分支在既有 `s.Gap(tok.Space(cfg.gapMul))`、`SpaceJustify`/`SpaceAlign`/`SpaceBlock` 之后，`:103-105` 仅当 `cfg.wrap` 为真时追加 `s.Wrap(true)`；纵向分支（`:76-96`）不应用 wrap。其它 layout/onClick/AriaLabel/Row/Column 构造与间距不变。
- 示例 `samples/mobile/demos_extra.go:378` 在既有 SpaceGap(1) 示例原行尾追加 `antmobile.SpaceWrap(false)`（与默认等价、无新增行/视觉变化，覆盖导出）。未新增 Space 的 direction 枚举等其它旧边界，不改 Grid/AutoCenter/其它控件。

### 245.3 实测与验证

- 新增 `ant-mobile/uiux_space_wrap_test.go:12 TestUIUXMobileSpaceWrap` Light300×180：一个宽190外层 Box 内 SpaceBlock(true)+SpaceGap(2)，3 个80×24色块各带 Text 项甲/项乙/项丙。默认 vs `SpaceWrap(false)` 整图 `bytes.Equal`；默认三块 X=0/88/176、Y同=0（同排，不换）；`SpaceWrap(true)` 整图与默认不同，甲/乙同第一行，丙 X=0、Y=32（24高+8gap），乙甲 X 差=88（80宽+8gap），验证左右列间距与换行行间距。
- 同测试纵向（SpaceVertical(true)+SpaceGap(1.5)）在宽190高180 Box 内，`SpaceWrap(false)` vs `SpaceWrap(true)` 整图 `bytes.Equal`，证明纵向忽略 wrap 及默认布局不变。
- 新测单独 PASS `0.03s`（包1.073s），组合回归中 `0.01s`、目标相关回归 PASS `0.338s`；samples/mobile PASS `2.066s`、完整 ant-mobile PASS `14.482s`；gofmt、diff-check、vet、internal check、lint0 全过；apidiff 完整日志102行仅 Compatible 新增 SpaceWrap（另含前轮未入基线项）、无 Incompatible；docs 覆盖 `4.501s`；golden1556/16不变、无r237探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant20.845s、ant-mobile36.257s、samples41.900s、samples/mobile5.380s、docs/tutorial50.544s、habit-mobile12.206s、gallery9.415s、gallery-mobile4.100s、tools/docsite15.565s，其它包均ok）；第二次原轮全仓因环境级挂起超时（ant-mobile/samples/docs/tutorial 的 Go 子进程卡 syscall，无断言失败）；顺序重跑三包全绿（ant-mobile36.939s、samples38.544s、docs/tutorial33.552s），随后重试完整全仓全绿（ant19.316s、ant-mobile34.141s、samples43.353s、samples/mobile5.741s、docs/tutorial78.031s、habit-mobile24.186s、gallery8.369s、gallery-mobile3.736s、tools/docsite29.156s，其它包均ok）。

### 245.4 边界

- 只新增 `SpaceWrap(bool)` 无事件对象；仅横向 Space 加 flex-wrap，行/列间距仍为现有 SpaceGap token 的同一倍率（无独立 horizontal/vertical gap 选项），`SpaceVertical(true)` 与 `SpaceWrap(true)` 组合不生效（与上游 CSS selector 相同）；默认/显式 false 完全不改旧布局/方向/Justify/Align/Block/OnClick/AriaLabel。需要可用宽度：本轮只验证 `SpaceBlock(true)`+有界父宽（190）场景；未验证 Block(false) 在窄容器、无父宽、恰好边界/不同DPI/缩放下的换行。
- 未测 `SpaceJustify` 在每行上的分配、`SpaceAlign` 多行基线、`SpaceGap` 多值/0/负数、横纵独立 gap 变量、垂直 wrap、Tag/Button 等可变宽子项、文字换行、长内容超宽、RTL、Dark/Compact/HighContrast/自定义主题/RM/DPR、动态 items/Option、Form/Dialog/Overlay/真实指针触摸/键盘读屏/ReduceMotion/动画中间帧/重建多实例；测试仅 Light300×180、三固定80×24色块与纵向文本。无新截图/golden。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 246. Round 238：ant-mobile PageIndicator 补齐 direction=vertical 与 color=white（新 Option PageIndicatorVertical(bool)/PageIndicatorWhite(bool)，默认 false；纵向切换排列与激活点尺寸轴，白色用 TextLightSolid 实心+α0.5；保留 RoleStatus/动态页码；PageIndicatorColor 优先；无事件对象）（2026-12-28，goal round 238）

### 246.1 对照、真实发现

- antd-mobile 5.43.0 `page-indicator/page-indicator.d.ts:6-7` 有 `direction?: 'horizontal'|'vertical'` 与 `color?: 'primary'|'white'`，`:8` 还有 CSS 变量面；`page-indicator.js:6-9` 默认 color primary/direction horizontal，`:21-23` 根 class 按两者切换；`page-indicator.css:30-47` 横向 row + active width=13、纵向 column + active height=13、非激活仍3×3，gap 3；`color-white`（`:26-29`）dot-color=rgba(255,255,255,.5)、active-dot-color=text-light-solid。本地 `PageIndicator` 只有 PageIndicatorColor(s.Color) 与 PageIndicatorDIP(total,current)，`swipe.go` 用 Row/固定 active Width=currentDIP、Height=totalDIP；无方向/白色 preset 入口，自定义 color 虽可手填白，但非上游语义名且并列组合无公开表达。
- 本地默认：active color=tok.Primary、inactive=tok.Light；有自定义 PageIndicatorColor 时 inactive=activeColor.Alpha(.5)。MyGo 有 `s.Direction(s.Vertical)` 可把 Row 转纵向。`PageIndicatorDIP(total,current)` 原来只按“圆点直径”应用到宽高；纵向时按上游 CSS 应让 current 作用于高度、total 作用于宽（默认3/13 -> 3×13 与3×3），故需在激活点 Dynamic 内按 cfg.vertical 交换尺寸轴。

### 246.2 实现

- `ant-mobile/swipe.go:18-24` pageIndicatorConfig 增 `white`/`vertical` bool；`:31-37` 新增 `PageIndicatorWhite(b bool) PageIndicatorOption`；`:39-45` 新增 `PageIndicatorVertical(b bool) PageIndicatorOption`。`:71-82` 颜色分支：无自定义色且 white true 时 activeColor=tok.TextLightSolid、inactiveColor=activeColor.Alpha(0.5)；否则保持旧 primary/tok.Primary + tok.Light；有 cfg.color 时仍自定义色分支且 Alpha(.5)（自定义色优先于 white）。
- `swipe.go:85-94` 保持 Row 及其 Gap3/Align(Center)/AlignSelf(Start)/Shrink(0)，仅 cfg.vertical 追加 `s.Direction(s.Vertical)`；RoleStatus.Label 与动态页码字符串不变。`:105-122` 激活点 Dynamic 中按 cfg.vertical 选择 width/height（横=currentDIP×totalDIP，竖=totalDIP×currentDIP），非激活仍 totalDIP 见方；Radius1、颜色、gap3 不变。PageIndicatorDIP 仍控制 total/current，仅尺寸轴随方向。
- 示例 `samples/mobile/demos_extra.go:614` 在默认 PageIndicator 示例原行尾追加 PageIndicatorVertical(false)+PageIndicatorWhite(false)（默认等价、无新增行/视觉变化，覆盖导出）。未改 Swiper 的 indicator 传入（仍无选项默认横/primary）、A11y Label、DIP/Color 旧语义或任何其它控件。（注：Round241 §249 已新增 SwiperIndicatorColor/SwiperIndicatorWhite；此处“未改 Swiper 的 indicator 传入”仅指 Round238 当轮。）

### 246.3 实测与验证

- `ant-mobile/uiux_pageindicator_vertical_white_test.go:13 TestUIUXMobilePageIndicatorVerticalWhite` Light100×100 深底 #204060 80×80盒、count=5、page0：默认 vs 两个 false 整图 `bytes.Equal`；默认 bounds=37×3、vertical bounds=3×37，整图与默认不同；white 整图不同；vertical+white bounds=3×37。
- 默认 active 中心(6,1)为 tok.Primary 非白；white 激活中心(6,1) 纯白(255,255,255,255)，非激活中心(18,1) 为底上 α0.5 白（比底色亮、非纯白；probe 144,160,176 叠 #204060）；vertical+white active(1,6)纯白、inactive(1,18)半透明白。RoleStatus 名“第1/5页”仍可读。`PageIndicatorDIP(4,16)` 纵向 bounds=4×44（宽=totalDIP4；高=激活16+4个未激活×4+4段gap×3=44）确认尺寸轴交换；`PageIndicatorColor(red)+PageIndicatorWhite(true)` active 纯红、inactive红α0.5，自定义优先。
- 动态：vertical+white page0→2→4 后 Label 正确变为“第3/5页”/“第5/5页”，bounds保持3×37；page2时顶部(1,6)不再是纯白、激活白段位于第三段中心 y=18；page4时中心 y=30为纯白（扫描确认激活白段长13、其余每段3为半透明白）。
- 新测单独 PASS `0.03s`（包1.389s），组合回归中 `0.01s`；目标相关回归 PASS `1.103s`；samples/mobile PASS `2.180s`、完整 ant-mobile PASS `44.093s`；gofmt、diff-check、vet、internal check、lint0 全过；apidiff 完整日志104行仅 Compatible 新增 PageIndicatorVertical/PageIndicatorWhite（另含前轮未入基线项）、无 Incompatible；docs覆盖 `7.616s`；golden1556/16不变、无r238探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant36.619s、ant-mobile91.455s、samples105.568s、samples/mobile10.947s、docs/tutorial134.957s、habit-mobile27.719s、gallery18.019s、gallery-mobile5.353s、tools/docsite54.568s，其它包均ok）；第二次最终全仓全绿（ant28.634s、ant-mobile53.478s、samples78.497s、samples/mobile7.317s、docs/tutorial120.449s、habit-mobile44.041s、gallery19.796s、gallery-mobile3.381s、tools/docsite53.941s，其它包均ok）。

### 246.4 边界

- 只新增两个 bool Option 无事件对象、无 `direction`/`color` 字符串枚举/kind 类型；默认 false=false 仍横向/primary 与原 PageIndicatorColor/DIP 兼容；`PageIndicatorColor` 非零时覆盖 `PageIndicatorWhite(true)` 的 preset（按文档优先级）。白色采用 `tok.TextLightSolid` 及其 α0.5，未支持 `--dot-color`/`--active-dot-color`/`--dot-border-radius`/`--dot-spacing` 等 CSS 变量或圆角/间距自定义；`PageIndicatorDIP` 在纵向仅交换激活点尺寸轴（当前/总数到高/宽）。未改总数/越界 clamp、负/0 count、Swiper 自动指示器选项、读屏 RoleStatus 格式或颜色自定义的旧行为。
- 未测 Dark/Compact/HighContrast/自定义主题 token、RTL/RM/DPR、white 在普通浅色底上的可见性（本轮在深底 #204060 上测）、不同 count/0/负/越界/长页数、DIP 其他值/0/负数、PageIndicatorWhite+PageIndicatorColor+Vertical 各种顺序、动态 count 变更、绑多控件共享 page、Swiper 内 vertical 的实际滑动布局、动画、Form/Dialog/Overlay、真实指针/触摸/键盘/读屏遍历、ReduceMotion/缩放、重建/多实例；测试仅 Light100×100、深底、count5、page0/2/4。无新截图/golden。旧backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 247. Round 239：ant-mobile Popup/ActionSheet 补齐 onMaskClick 与 ActionSheet closeOnMaskClick（新 Option PopupOnMaskClick(func())/ActionSheetOnMaskClick(func()) 与 ActionSheetCloseOnMaskClick(bool，默认 true)；无事件对象；closeOnMaskClick=false 仍触发 onMaskClick 不关闭；先 mask 后 OnClose；Popup 图标/隐藏遮罩不触发）（2026-12-28，goal round 239）

### 247.1 对照、真实发现

- antd-mobile 5.43.0 `popup/popup-base-props.d.ts:20-21` 有 `onMaskClick?: (event) => void` 与 `closeOnMaskClick?: boolean`；`popup-base-props.js:4` 默认 `closeOnMaskClick:false`；`popup.js:82-88` 在 Mask 点击时**总是**先 `props.onMaskClick?.()`，再 `if (props.closeOnMaskClick) props.onClose?.()`。本地 Popup 之前只有 PopupOnClose 与内部 `closeOnMaskFn`，而 `popup.go` 仅在 `cfg.closeOnMask` 为真时挂 mask.OnClick，因此没有公开 onMaskClick，也无法在 closeOnMask=false 时接收遮罩点击通知。
- ActionSheet `action-sheet.d.ts:20-22` 有 `onMaskClick` 和 `closeOnMaskClick`；`action-sheet.js:9-17` 默认 `closeOnMaskClick:true`；`:24-32` 把自建的 onMaskClick wrapper 交给 Popup：wrapper 先调用用户 `props.onMaskClick`，然后仅在 ActionSheet 自己的 closeOnMaskClick 为真时调用 `props.onClose`。Popup 自身默认 closeOnMaskClick=false，所以 ActionSheet 的关闭由 wrapper 控制，且无论 closeOnMaskClick 正反，用户 onMaskClick 都会收到遮罩点击。本地 ActionSheet 之前硬写 `PopupCloseOnMaskClick(true)` + `PopupOnClose(cfg.onClose)`，没有这两个 ActionSheet 选项，也不能禁用遮罩自动关闭而保留回调。
- 本地 ActionSheet 的 `ActionSheetOnClose` 同时关闭 open 信号并调用用户回调；动作/取消/Esc 共用 `close()`，`ActionSheetCloseOnAction` 独立控制动作后是否自动关闭。新增遮罩选项应只影响遮罩路径，不改变其它入口；Popup 别名/CenterPopup 共用同一遮挡处理。

### 247.2 实现

- `ant-mobile/popup.go:33-44` popupConfig 增 `onMaskClick func()`（:39）；`:78-84` 新增 `PopupOnMaskClick(fn func()) PopupOption`（无事件对象）。`:201-217` 遮罩点击挂载条件改为 `cfg.closeOnMask || cfg.onMaskClick != nil`；回调顺序为：若 onMaskClick 非 nil 先调用；若 !closeOnMask 立即返回（只通知不关闭）；否则保留内部 `closeOnMaskFn` → `onClose` → `open.Set(false)`。原有 `PopupCloseOnMaskClick(true)` 关闭顺序、`PopupOnClose`、关闭图标/轻扫/closeOnMaskFn 不变；`PopupShowMask(false)` 不建遮罩故不会回调。
- `ant-mobile/actionsheet.go:37-45` actionSheetConfig 增 `onMaskClick`/`closeOnMaskClick`；`:72-77` 新增 `ActionSheetCloseOnMaskClick(b bool) ActionSheetOption`；`:79-85` 新增 `ActionSheetOnMaskClick(fn func()) ActionSheetOption`。`:99` 默认 `{safeArea:true, closeOnMaskClick:true}`（防止零值 false 改变上游默认）；`:130-139` popupOpts 用 `PopupCloseOnMaskClick(cfg.closeOnMaskClick)`，保留 `PopupOnClose(cfg.onClose)`，仅当 cfg.onMaskClick 非 nil 追加 `PopupOnMaskClick(cfg.onMaskClick)`。因此默认 true 时遮罩点击先 ActionSheetOnMaskClick 再 ActionSheetOnClose；false 时只有 onMaskClick、open 不关、OnClose 不触发；false 且无 onMaskClick 时保持不关闭。动作/取消/Esc 的 close 与 closeOnAction 不经过这两个新开关。
- 示例 `samples/mobile/demos.go:266` ActionSheetDemo 原行尾追加 `ActionSheetOnMaskClick(nil)`、`ActionSheetCloseOnMaskClick(true)`；`:341` CenterPopup 原行尾追加 `PopupOnMaskClick(nil)`（原行、默认等价、无新增行/视觉变化，覆盖导出）。

### 247.3 实测与验证

- 新增 `ant-mobile/uiux_popup_actionsheet_mask_click_test.go:16 TestUIUXMobilePopupOnMaskClick`（Light，390×400，遮罩点击在(20,20)）四个子场景：`callback only keeps popup open`（未传 PopupCloseOnMaskClick，默认 false）-> open=true、trace=`mask`；`callback before close`（PopupCloseOnMaskClick(true)+两回调）-> open=false、trace=`mask,close`；`close icon does not call mask callback`（CenterPopup+PopupShowCloseIcon(true) 点 loc().Close）-> open=false、trace=`close`；`hidden mask has no callback`（PopupShowMask(false)+closeOnMask true+onMaskClick）-> open=true、trace 空。
- 同文件 `:88 TestUIUXMobileActionSheetMaskClickOptions` 三个子场景：`default mask callback before close` -> open=false、trace=`mask,close`；`false still calls mask callback but does not close`（CloseOnMaskClick(false)+CloseOnAction(true)+OnMaskClick/OnClose）-> 点遮罩两次均 open=true、trace=`mask,mask`；再 Click("动作") -> picked=`ok`、open=false、trace=`mask,mask,close`（动作关闭路径不受 false 影响，OnClose 只一次）；`false with nil callback stays open` -> open=true、closed=0。
- 新测单独 PASS `0.04s`/`0.01s`（包2.324s），组合回归（新测+既有 ActionSheet/Popup/Cascade/A11y）PASS `3.799s`；samples/mobile PASS `2.149s`、完整 ant-mobile PASS `67.954s`；gofmt、diff-check、vet、internal check、lint0 全过；apidiff 完整日志107行仅 Compatible 新增 `ActionSheetCloseOnMaskClick`、`ActionSheetOnMaskClick`、`PopupOnMaskClick`（另含前轮未入基线项）、无 Incompatible；docs 覆盖 `14.936s`；golden1556/16不变、无r239探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant50.909s、ant-mobile102.970s、samples112.075s、samples/mobile4.227s、docs/tutorial124.031s、habit-mobile61.620s、gallery5.962s、gallery-mobile3.262s、tools/docsite61.207s，其它包均ok）；第二次最终全仓全绿（ant49.494s、ant-mobile98.474s、samples110.170s、samples/mobile16.795s、docs/tutorial110.977s、habit-mobile38.818s、gallery15.265s、gallery-mobile2.951s、tools/docsite51.113s，其它包均ok）。

### 247.4 边界

- 只新增三个 bool/func Option 无事件对象（上游 onMaskClick 的事件/源元素/坐标未携带），不改已有 Option 默认或签名。PopupOnMaskClick 每次点击可见遮罩都会触发：若 PopupCloseOnMaskClick=false 只回调不关闭；若 true 先于 PopupOnClose 与 open.Set(false)，并在内部 closeOnMaskFn 之前（该顺序仅代码实现，未测与 Cascader 等内部 hook 同时使用）；不改关闭图标/轻扫/PopupOnClose 自身、门槛、PopupShowMask(false) 无遮罩时不回调。CenterPopup 共享遮罩路径，本轮仅以 CenterPopup 关闭图标场景验证不触发 onMaskClick，未单独逐项测 CenterPopup onMaskClick 自身。
- ActionSheetCloseOnMaskClick(false) 只关闭遮罩点击关闭/OnClose 路径，仍调用 ActionSheetOnMaskClick；动作/取消/Esc/关闭动作后的 OnClose 不受影响。ActionSheet 无“未遮罩”选项；其 onMaskClick 不会在 PopupShowMask 之外触发（ActionSheet 不暴露遮罩开关）。不改 ActionSheetOnClose 的现有双职责（关闭信号+用户回调）；未加 onAction 独立回调、onMaskClick 事件参数、遮罩样式/Animation；未把 mask 回调扩展到 Popup 关闭图标/轻扫/程序化 Set(false)（已验证关闭图标不触发及 hidden mask 不触发）。
- 未测 Dark/Compact/HighContrast/自定义主题 token、RTL/RM/DPR、Top/Left/Right/CenterPopup 各方向正常遮罩点击、CloseOnMaskClick false 在 Popup 自身和与 PopupOnClose/CloseOnMaskFn 组合的调用顺序、PopupShowMask(false)+PopupOnMaskClick 点原遮罩区对背后控件、快速多次点遮罩/动画中间帧/退场重开/多弹层、ActionSheet Esc/取消/动作 disabled 与 onMaskClick 组合、动态 Option/共享 open 信号、Form/Dialog/Overlay、真实窗口/触屏/键盘读屏、ReduceMotion/缩放、重建多实例；测试仅 Light390×400 Popup/CenterPopup 与 ActionSheet 的遮罩(20,20)点击及弹层关闭图标一次。无新截图/golden。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 248. Round 240：ant-mobile SwipeAction 补齐 closeOnAction 与 onActionsReveal（新 Option SwipeActionCloseOnAction(bool，默认 true)/SwipeActionOnActionsReveal(func(left bool))；false 动作只 OnTap 保持展开不 OnClose；拖拽吸附到左/右动作通知，取消/收拢不回调；无事件对象）（2026-12-28，goal round 240）

### 248.1 对照、真实发现

- antd-mobile 5.43.0 `swipe-action/swipe-action.d.ts:21-22,25` 提供 `closeOnAction?: boolean`、`closeOnTouchOutside?: boolean`、`onActionsReveal?: (side: 'left'|'right') => void`；`swipe-action.js:10-16` 默认 `closeOnTouchOutside:true`、`closeOnAction:true`；`:161-168` 动作点击先 `if(closeOnAction) close()`，再 `action.onClick`/`props.onAction`；`:79-88` 拖拽结束 `targetX !== 0` 时调用 `onActionsReveal(targetX>0?'left':'right')`（`:49-61` 的 open(side)/`:123-128` ref.show 也调用，focus 打开也走 open）。本地 SwipeAction 仅有 Right/Left/OnClose/CloseOnTouchOutside：动作点击无条件 `closeSwipe()`，无 closeOnAction 开关；拖拽吸附后有 settled 但未通知，缺滑开方向回调。
- 本地 `swipe.go` 的 `cfg.left` 是 `SwipeActionLeft`（向右滑露出的一侧），`cfg.right` 是 `SwipeActionRight`（向左滑露出的一侧）；拖拽 target 越零为正即 left。`closeSwipe()` 共用：动作点击、点内容遮罩、点行外均走它并调 OnClose；它本身没有 closeOnAction 条件。因此新增 `cfg.closeOnAction` 只能收窄动作点击分支：false 时点击动作仍调用该 action 的 OnTap，但不 closeSwipe、不调 OnClose，保持展开；内容/行外关闭路径保持原样。`onActionsReveal` 的本地通知接在释放后的 `anim.Set(target)+settled.Set(target!=0)` 后，仅 target!=0 时按 target>0 传 bool。

### 248.2 实现

- `ant-mobile/swipe.go:276-283` swipeActionConfig 增 `closeOnAction bool`、`onActionsReveal func(left bool)`；`:307-312` 新增 `SwipeActionCloseOnAction(b bool) SwipeActionOption`；`:314-321` 新增 `SwipeActionOnActionsReveal(fn func(left bool)) SwipeActionOption`（本地无事件对象；left=true=左侧动作 SwipeActionLeft/向右滑，false=右侧动作 SwipeActionRight/向左滑）。`:329` SwipeAction 默认 `{closeOnTouchOutside:true, closeOnAction:true}`。`:295-299` 更新 SwipeActionOnClose 注释（false 时动作点击不触发；点内容/行外仍触发）。
- `swipe.go:400-418` PointerRelease 既保留取消的 anim.Set(0)/settled.Set(false) early return，吸附到 target 后新增 `if target != 0 && cfg.onActionsReveal != nil { cfg.onActionsReveal(target > 0) }`；取消、未越过阈值收拢到0、程序化/内容点击收拢均不调用。`:478-486` 动作按钮 guard 改为 `a.OnTap != nil || (cfg.closeOnAction && cfg.onClose != nil)`，点击时仅在 `cfg.closeOnAction` 为 true 调 `closeSwipe()`，随后照旧 `a.OnTap()`；false 时只触发 OnTap 不收起。未改按压/底色/图标/文本/动画/行外 & 内容遮罩收起/CloseOnTouchOutside。
- 示例 `samples/mobile/demos_extra.go:1202` 在 SwipeAction 示例原调用尾追加 `SwipeActionCloseOnAction(true)`、`SwipeActionOnActionsReveal(nil)`（默认等价、无新增行/视觉变化，覆盖导出）。

### 248.3 实测与验证

- 新增 `ant-mobile/uiux_swipeaction_reveal_closeonaction_test.go:12 TestUIUXMobileSwipeActionRevealAndCloseOnAction` Light390×120，内容 Row(60高、右对齐内容按钮) + Right("右动作")/Left("左动作") + CloseOnAction(false)+OnClose+OnActionsReveal(append bool)：取消手势(120→60 后 FingerCancel) reveals=0；左滑(320→250→180 松手) reveals=`[false]`，Click("右动作") 两次均成功 → taps2/closes0（保持展开）；点行外(195,100) → closes1；右滑(70→150→330) reveals=`[false,true]`，Click("左动作") → taps3/closes1；再次左滑 reveals=`[false,true,false]`；contentClicks=0。
- 同测试默认（无 CloseOnAction 选项，应为 true）另一 Tester：取消 reveals=0；左滑 reveals=1；Click("默认删") → taps1/closes1，随后再次 Click("默认删") 报不可点击（已收起）。证实默认 true 的旧关闭行为保留、false 仅影响动作点击路径。
- 新测单独 PASS `0.03s`（包2.214s），组合回归中 `0.01s`、相关回归 PASS `0.721s`；samples/mobile PASS `3.595s`、完整 ant-mobile PASS `76.060s`；gofmt、diff-check、vet、internal check、lint0 全过；apidiff 完整日志109行仅 Compatible 新增 SwipeActionCloseOnAction/SwipeActionOnActionsReveal（另含前轮未入基线项）、无 Incompatible；docs 覆盖 `7.425s`；golden1556/16不变、无r240探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant53.214s、ant-mobile84.223s、samples90.887s、samples/mobile3.339s、docs/tutorial124.575s、habit-mobile37.309s、gallery21.494s、gallery-mobile11.220s、tools/docsite57.511s，其它包均ok）；第二次最终全仓全绿（ant32.959s、ant-mobile53.994s、samples66.896s、samples/mobile6.523s、docs/tutorial92.104s、habit-mobile26.400s、gallery10.832s、gallery-mobile6.141s、tools/docsite27.972s，其它包均ok）。

### 248.4 边界

- 只新增两个 Option 无事件对象、无 onAction 全局回调/ref.show/ref.close API；SwipeActionOnActionsReveal 只有 bool 方向、无 side 字符串类型，且只在拖拽松手的最终吸附 target!=0 时调用（不含上游 ref.show/open/focus 触发的 reveal；同侧再次吸附仍回调，取消/未越阈值/点内容/点行外均不回调）。SwipeActionCloseOnAction 默认 true 保持原动作点击“先 close 再 OnTap”顺序；false 时动作点击只 OnTap 不 close、不 OnClose、保持展开，后续点内容/行外仍关闭；不改 `a.OnTap` 字段类型、无 onAction 统一回调、action 颜色/图标/禁用等。`a.OnTap==nil && onClose!=nil && closeOnAction=false` 时动作按钮无 handler（按无行为处理，未单测可访问/焦点差异）。动作按钮在 false 下再次点击是否可点的结果已在测试通过两次成功覆盖。
- 未测 Dark/Compact/HighContrast/自定义主题 token、RTL/RM/DPR、仅左/仅右/无 actions、空 actions、双动作超宽/多行内容、OnTap nil 与 OnClose/CloseOnAction 组合、非常小/大宽高/滚动嵌套、慢拖/速度抛掷/多指/触摸与鼠标混用、水平 scroll capture 冲突、PopOver/Dialog 内、真实窗口/焦点读屏、ReduceMotion/DPI 缩放、连续打开关闭/动画中间帧、重建多实例；测试仅 Light390×120、60高 Row/双动作、固定三段手势取消/左右滑、一次行外点击与默认关闭。无新截图/golden。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 249. Round 241：ant-mobile Swiper 补齐 indicatorProps.color（新 Option SwiperIndicatorColor(s.Color)/SwiperIndicatorWhite(bool)，默认主题主色/不白；透传内部 PageIndicator，非零 Color 优先于 White；不改指示器几何、翻页、自动播放或 OnChange）（2026-12-28，goal round 241）

### 249.1 对照、真实发现

- antd-mobile 5.43.0 `swiper/swiper.d.ts` 的 `SwiperProps` 有 `indicatorProps?: Pick<PageIndicatorProps,'color'|'style'|'className'>`；`swiper/swiper.js:329-340` 在 `indicator !== false` 时渲染 `PageIndicator`，先展开 `props.indicatorProps` 再覆盖 `total/current/direction`，所以 `indicatorProps.color` 真实作用于圆点；`page-indicator/page-indicator.d.ts:6-7` 的 `color?: 'primary'|'white'`。本地 Round238 已给独立 `PageIndicator` 增加 `PageIndicatorColor(s.Color)`/`PageIndicatorWhite(bool)`，但 `Swiper` 仍调用 `PageIndicator(page, count)` 默认主色且无颜色入口；旧 §246 边界已声明“未改 Swiper 的 indicator 传入（仍无选项默认横/primary）”。本轮按本地 PageIndicator 的两入口补齐 Swiper 转发，不改 PageIndicator 自身。

### 249.2 实现

- `ant-mobile/swipe.go:131-138` swiperConfig 增 `indicatorColor s.Color`（:136）与 `indicatorWhite bool`（:137），默认零值仍沿用 PageIndicator 的 Primary。
- `:158-164` 新 `SwiperIndicatorColor(c s.Color) SwiperOption`（对应上游 indicatorProps.color 的自定义色；零色回落默认；非零色覆盖 `SwiperIndicatorWhite(true)` 的白色预设，并同时作用激活点/同色 α0.5 非激活点）；`:166-172` 新 `SwiperIndicatorWhite(b bool) SwiperOption`（对应白色预设；true 时激活点 TextLightSolid、非激活点同色 α0.5）。两者仅写入 config，不改其它字段。
- `:227` Swiper 内部第 1 页页数>1 的指示器调用改为 `PageIndicator(page, count, PageIndicatorColor(cfg.indicatorColor), PageIndicatorWhite(cfg.indicatorWhite))`；颜色/白色仍走现有 PageIndicator 分支，`PageIndicatorColor` 非零优先于 White（无论选项传入顺序）。SwiperIndicator(false) 或 count<=1 时不渲染指示器，颜色选项不可见；不改 PageIndicator 的 DIP/方向/Label/RoleStatus、不新增 Swiper 的 direction/allowTouchMove 等其它上游 props。
- 示例 `samples/mobile/demos_extra.go:659` 原行尾追加 `SwiperIndicatorColor(s.Color{})`、`SwiperIndicatorWhite(false)`（默认等价、覆盖导出，无新增行/画面变化）。

### 249.3 实测与验证

- 新正式测试 `ant-mobile/uiux_swiper_indicator_color_test.go:13 TestUIUXMobileSwiperIndicatorColorOptions`：Light 390×120、SwiperHeightDIP(120)+SwiperLoop(true)、3 页各以 #204060 铺满。默认与显式 `SwiperIndicatorColor(s.Color{})+SwiperIndicatorWhite(false)` 整图像素逐字节相等，RoleStatus 名为「第 1 / 3 页」、Bounds 25×3；默认激活点非白非红。
- White(true)：仍 25×3；首激活点纯白 (255,255,255,255)，首非激活点比深底亮、非纯白；将 white 自身 page 设为 1，Frame 后 RoleStatus 变「第 2 / 3 页」，第二圆点中心 x+17 纯白、原第一圆点位置不再纯白。
- 自定义红 (`s.Hex("#ff0000")`)：仍 25×3；激活点 (255,0,0)，非激活点红分量大于绿/蓝；`SwiperIndicatorWhite(true)+SwiperIndicatorColor(red)` 激活点为红，证非零 Color 优先 White。测试只覆盖以上颜色组合。
- 新测单独 PASS `0.08s`（包 `1.871s`）；组合回归（新测+Swiper/PageIndicator/A11y）中 `0.02s`、包 `0.779s`；samples/mobile `2.548s`、完整 ant-mobile `37.624s` 全过；gofmt、`git diff --check`、vet、internal check、golangci-lint 0 issues；apidiff 完整日志 111 行仅 Compatible changes（本轮新增 `SwiperIndicatorColor`、`SwiperIndicatorWhite`，另含前轮未入基线项）、无 Incompatible；docsite `9.570s` PASS；golden1556/16不变、无 r241 探针。
- 第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant23.164s、ant-mobile39.520s、samples47.615s、samples/mobile3.693s、docs/tutorial56.810s、habit-mobile16.914s、gallery12.069s、gallery-mobile4.713s、tools/docsite21.583s，其它包均ok）；第二次最终全仓全绿（ant24.707s、ant-mobile42.442s、samples48.375s、samples/mobile5.680s、docs/tutorial59.520s、habit-mobile17.438s、gallery10.016s、gallery-mobile3.322s、tools/docsite24.291s，其它包均ok）。

### 249.4 边界

- 只新增两 Option 无事件对象、无 `direction` 字符串/`indicatorProps` 结构体；`SwiperIndicatorColor` 接受任意 `s.Color` 是本地 PageIndicatorColor 映射（上游 color 类型仅 'primary'|'white'）；`SwiperIndicatorWhite` 选白色预设。未支持 `indicator=false|function(total,current)` 自定义渲染（本地仍是 bool SwiperIndicator）、`indicatorProps.style/className`、`--dot-color`/`--active-dot-color` 等 CSS 变量、圆点 DIP/方向；未新增 Swiper direction=vertical、allowTouchMove、autoplay='reverse'、slideSize/trackOffset/stuckAtBoundary/rubberband/total/render props/ref；不改 PageIndicator 自身、翻页手势、自动播放、Loop、OnChange、页码信号、无障碍名或指示器位置。
- 颜色选项仅在 SwiperIndicator(true) 且 count>1 时渲染；SwiperIndicatorColor 非零时覆盖 White（由现有 PageIndicator 判定，不依赖 Option 顺序）；White 在浅色页面上与上游一样可能不可见，未改 Swiper/Page 背景。未测 Dark/Compact/HighContrast/自定义主题 token、RTL/RM/DPR、count 0/1/2/大量、动态页数/签名/重建实例、Loop 边界/非循环、自动播放中的颜色过渡/动画中间帧、indicator=false 与色选项组合、PageIndicatorColor+White 其它顺序、颜色 alpha/透明/自定义主题 token、真实指针触摸/键盘读屏/窗口、Popover/Dialog/Form/Overlay、ReduceMotion/缩放；测试仅 Light390×120、3页深底、固定页0/1、默认/White/红/白+红。无新截图/golden。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 250. Round 242：ant-mobile Stepper 补齐 digits（新 Option StepperDigits(int)，默认 -1 未设置；n>=0 固定小数显示、聚焦原始值、失焦/步进格式化、提交与步进按 n 位取整且范围优先；不改几何/步进/只读/禁用）（2026-12-28，goal round 242）

### 250.1 对照、真实发现

- antd-mobile 5.43.0 `stepper/stepper.d.ts:20-35` 的 Stepper Props 有 `digits?: number`（与 formatter/parser/allowEmpty/stringMode 等并列）；`stepper/stepper.js:53` 用 `toFixed(..., digits)` 定义 fixedValue，`:59-68` 的 parseValue/formatValue 用其作为默认展示格式，`:94-97` 在 setValueWithCheck 中把已钳制值再按 fixedValue 取整后写回，`:117-135` 聚焦时展示原始 `String(mergedValue)`、非聚焦依赖格式化并随 digits 更新。本地 Round222 §230 只新增 StepperInputReadOnly，旧边界明确不新增 digits/formatter/parser 等；当前 Stepper 只有 formatStepper（整数省略小数位、超 int64 的整数用紧凑指数、非整数用最短小数），无固定小数位数能力。

### 250.2 实现

- `ant-mobile/numeric.go:494-503` stepperConfig 增 `digits int`（:499，-1 = 未设置）；`:514-519` 新 `StepperDigits(n int) StepperOption`：n>=0 固定 n 位小数，n<0 等价未设置；`:548` 构造默认 `digits:-1`，无 Option 时的旧显示/数值完全不变。
- `:809-825` 新包内 helper `formatStepperDigits(v,digits)`（`strconv.FormatFloat(v,'f',digits,64)`）与 `roundStepperDigits(v,digits)`（同格式字符串 `strconv.ParseFloat` 回读；无法解析/非有限保留原值）。`:559-565` display 闭包：digits>=0 用固定小数显示，否则沿用 formatStepper。
- `:586-596` normalize 在既有 range/clamp 与 step 归一化之后、digits>=0 时取整到 n 位，并再次 min/max 钳制（范围优先）；`:618-621` 初始 text 与 value Watch 改走 display（未聚焦时）；`:696` 加减按钮步进后 display；`:732-742` OnFocus：digits>=0 聚焦时回原始数值（`formatStepper`），失焦时 display 固定小数；未设 digits 时聚焦不写文本、失焦仍旧格式。`:765` 既有键盘 Up/Down/Home/End 步进后同样 display。不改输入解析、焦点、只读拦截、步长/范围、OnChange、按钮/图标/颜色/尺寸/布局。
- 示例 `samples/mobile/demos_official.go:537` 在原 Stepper 调用行尾追加 `StepperDigits(-1)`（默认未设置、无新增行/画面变化，覆盖导出）。

### 250.3 实测与验证

- 新正式测试 `ant-mobile/uiux_stepper_digits_test.go:11 TestUIUXMobileStepperDigits`：Light 320×120、Range(0,10)、Step(0.01)、AriaLabel「数量」、OnChange 计数。默认与显式 `StepperDigits(-1)` 初值1.2 整图像素逐字节相等，文本均「1.2」。
- digits=2 初值1.2：未聚焦文本「1.20」，信号仍1.2；Click 增加 → 1.21、文本「1.21」、changes=1；Click 减少 → 1.2、文本「1.20」、changes=2。
- 聚焦后文本为原始「1.2」；Ctrl+A 输入3.456（step0.01 先归一为3.46，再 digits2 取整）→ 信号3.46、聚焦文本保留输入「3.456」、changes=3；ClickAt(300,100) 失焦 → 文本「3.46」、信号/changes 不变。非聚焦程序 `v.Set(2.346)` → 文本「2.35」、信号仍2.346、changes仍3（只格式化显示）。
- digits=0 初值2.6：未聚焦文本「3」，信号仍2.6；聚焦文本原始「2.6」；Ctrl+A 输入2.7 → 信号取整为3、changes=1、聚焦文本保留「2.7」；失焦文本「3」、changes仍1。仅测试以上值/路径。
- 新测单独 PASS `0.04s`（包 `1.680s`）；Stepper 组合回归（新测+全部 Stepper 相关）中 `0.01s`、包 `0.460s`；samples/mobile `2.957s`、完整 ant-mobile `31.058s` 全过；gofmt、`git diff --check`、vet、internal check、golangci-lint 0 issues；apidiff 完整日志 112 行仅 Compatible changes（本轮 `StepperDigits: added`，另含前轮未入基线项）、无 Incompatible；docsite `10.304s` PASS；golden1556/16不变、无 r242 探针。
- 第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant29.445s、ant-mobile65.793s、samples77.500s、samples/mobile9.341s、docs/tutorial75.368s、habit-mobile21.814s、gallery18.914s、gallery-mobile5.633s、tools/docsite25.679s，其它包均ok）；第二次最终全仓全绿（ant37.864s、ant-mobile74.550s、samples80.610s、samples/mobile8.098s、docs/tutorial76.945s、habit-mobile30.266s、gallery11.734s、gallery-mobile3.804s、tools/docsite43.830s，其它包均ok）。

### 250.4 边界

- 只新增 `StepperDigits(int)` 一个 Option，无 formatter/parser/allowEmpty/stringMode/onFocus/onBlur、长按/动态 ref 等其它 Stepper props；n<0（含 -1）仅作本地“未设置”哨兵，不提供负小数位语义。固定格式采用 Go `strconv` 的十进制格式化/回读取整；未测半值平局（如 x.xx5）、浮点极端值/极大 digits、负数/小数逗号 locale。取整在本地既有 step 归一之后并再按 min/max 钳制（范围优先，可能比 n 位小数更精以确保不越界）；未改变本地既有 step 归一逻辑，与上游 setValueWithCheck 的精确小数运算不逐位等同。
- digits 只影响 Stepper 的显示与提交/步进取整，不反写初始或程序 Set 的信号（仅更新非聚焦显示）；聚焦只在获得焦点时显示原始值，聚焦中按钮/键盘步进仍主动写回格式化文本（本地既有行为，键盘步进本身为本地扩展）。未测 digits 与 OnChange 同值是否重复触发、Disabled/InputReadOnly 组合、上下键/Home/End 下的取整显示、聚焦中程序 Set、粘贴/剪切/IME/长文本滚动、连续快速点击、动态 Option、重建实例；未测 Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR、真实窗口/读屏/触摸、窄宽布局、动画中间帧。测试仅 Light320×120、Range0..10、Step0.01、初值1.2/2.6、digits(-1)/2/0、一次 Ctrl+A Type 与失焦/按钮/程序 Set。无新截图/golden。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。（注：Round243 §251 已新增 StepperFormatter/StepperParser，Round244 §252 已新增 StepperOnFocus/StepperOnBlur；此处“无 formatter/parser/onFocus/onBlur”仅指 Round242 当轮。）

## 251. Round 243：ant-mobile Stepper 补齐 formatter/parser（新 Option StepperFormatter(func(float64) string)/StepperParser(func(string) float64)；formatter 优先 digits 显示并控制非聚焦/失焦/步进格式，parser 替代默认输入解析，仍走范围/步长/digits/OnChange；nil 恢复默认）（2026-12-28，goal round 243）

### 251.1 对照、真实发现

- antd-mobile 5.43.0 `stepper/stepper.d.ts:23-24` 的 Stepper Props 有 `parser?: (text) => ValueType` 与 `formatter?: (value?) => string`；`stepper/stepper.js:57-64` 的 parseValue 在 parser 存在时返回 `String(parser(text))`、否则 getMiniDecimal；`:65-68` 的 formatValue 在 formatter 存在时返回 `formatter(value)`、否则 fixedValue(value)。前者仍先走 setValueWithCheck（范围/钳制、digits 取整，`:94-97`）；`:117-135` 聚焦时 inputValue 为原始 String(mergedValue)，非聚焦时按 formatValue 格式化。本地 Round242 §250 新增 StepperDigits；`StepperFormatter`/`StepperParser` 此前全仓无符号、无实现，旧 §230/§250 边界记录了 formatter/parser 未新增。

### 251.2 实现

- `ant-mobile/numeric.go:494-506` stepperConfig 增 `formatter func(float64) string`（:500）与 `parser func(string) float64`（:501）；`:523-538` 新增 `StepperFormatter(fn func(value float64) string)` 与 `StepperParser(fn func(text string) float64)`，均只收本地单参函数（不传 nil 值参数/事件对象），`nil` 恢复默认显示/解析。
- `:578-586` display 闭包改为：formatter 非 nil 时直接 `formatter(v)`（优先于 digits/旧格式）；否则 digits>=0 固定小数；否则 formatStepper。初始 text、value Watch（未聚焦）、按钮/键盘步进后、失焦后的显示仍统一调用 display。digits 的取整仍留在 `normalize`（`:588-621`），不受 formatter 影响。
- `:754-765` OnFocus：进入聚焦时若 `cfg.digits >= 0 || cfg.formatter != nil` 则文本回到 formatStepper 的原始数值（不调 formatter），失焦调用 display 回写 formatter/digits/旧格式；否则沿用旧行为。
- `:766-785` OnChange：仍先 `strings.TrimSpace(text.Get())`，空串不解析；parser 非 nil 时用 `cfg.parser(raw)` 替代 `strconv.ParseFloat`，否则保持默认 ParseFloat；之后统一拒绝 NaN/Inf，再 `commit(f)`（既有 scope/step/digits 归一、范围钳制、同值短路与 OnChange 均保持）。解析结果不直接写信号/文本，聚焦中键入原文不覆盖；按钮/键盘步进与 parser 无关。
- 示例 `samples/mobile/demos_official.go:537` 原行尾追加 `StepperFormatter(nil)`、`StepperParser(nil)`（nil 默认、无新增行/画面变化，覆盖导出）。

### 251.3 实测与验证

- 新正式测试 `ant-mobile/uiux_stepper_formatter_parser_test.go:14 TestUIUXMobileStepperFormatterParser`：Light320×120、Range(0,10)、Step(0.01)、AriaLabel「数量」、OnChange 计数。
- 默认与显式 `StepperFormatter(nil)+StepperParser(nil)` 初值1.2整图像素逐字节相等、文本「1.2」。formatter `￥%.2f`：初值显示「￥1.20」；Focus 文本原始「1.2」；失焦回「￥1.20」、值1.2/changes0；Click 增加→1.21/「￥1.21」/changes1。
- digits2+formatter「%.1f」：初值1.2 显示 formatter 的「1.2」而非 digits 的「1.20」；聚焦「1.2」；Ctrl+A Type3.456→信号经 digits/step 取整为3.46、changes1、聚焦保留「3.456」；失焦显示 formatter「3.5」、changes仍1（formatter 优先显示，digits 仍作用于值）。
- digits2+parser（剥离前缀 `v=`，失败返回 NaN）：初值仍显示 digits「1.20」；聚焦「1.2」；Ctrl+A Type「v=7.346」→parser 后经 step/digits 归一为7.35、changes1、聚焦保留原文「v=7.346」；失焦显示「7.35」、值/changes不变。再次 Focus 后 Ctrl+A Type「bad」→parser 返回 NaN 不提交，信号仍7.35、changes仍1、聚焦保留「bad」；失焦回显「7.35」。测试只覆盖这些函数/文本组合。
- 新测单独 PASS `0.05s`（包 `1.369s`）；Stepper 组合回归（新测+全部 Stepper 相关）中 `0.02s`、包 `0.526s`；samples/mobile `2.362s`、完整 ant-mobile `43.528s` 全过；gofmt、`git diff --check`、vet、internal check、golangci-lint 0 issues；apidiff 完整日志 114 行仅 Compatible changes（本轮新增 `StepperFormatter: added`、`StepperParser: added`，另含前轮未入基线项）、无 Incompatible；docsite `10.447s` PASS；golden1556/16不变、无 r243 探针。
- 第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant31.683s、ant-mobile64.007s、samples63.298s、samples/mobile3.662s、docs/tutorial69.704s、habit-mobile22.400s、gallery4.133s、gallery-mobile9.665s、tools/docsite25.710s，其它包均ok）；第二次最终全仓全绿（ant29.332s、ant-mobile58.507s、samples62.031s、samples/mobile3.731s、docs/tutorial60.779s、habit-mobile9.701s、gallery8.175s、gallery-mobile1.376s、tools/docsite26.793s，其它包均ok）。

### 251.4 边界

- 只新增两个函数 Option，无 allowEmpty/stringMode/onFocus/onBlur/长按/ref/动态默认值等其它 Stepper props；formatter 只收 float64（没有上游可选的 undefined/nil 参数），返回值可为空串（显示为空）；不提供错误分发/格式字符串模板。parser 只在非空、已 TrimSpace 的文本上调用，收到的是本地既有 trim 后文本而非原始输入，返回值仅 float64（无效用 NaN/Inf 表达，无法与非法输入原因区分），不提供 stringMode/自定义值类型；nil 回落原实现。parser 有效结果仍经本地既有 ParseFloat→commit 的非有限校验、范围/步长/digits 归一/同值短路/OnChange；formatter 只改显示，不改信号/解析/步长/范围/OnChange/键盘步进。
- formatter 不用于聚焦时显示（聚焦统一显示本地 formatStepper 原始值，与上游 JS String 在极端数/locale 上可能不逐字相同）；聚焦中按钮/键盘步进仍会主动调用 display 写回格式化文本（本地既有行为），再次失焦也调用。未测 formatter+parser 同时设置、返回空串后的再次编辑、parser 返回 ±Inf/极大值/小数逗号/千分位、parser 化数字与 digits/step 的半值平局、Disabled/InputReadOnly 组合、聚焦中程序 Set、键盘 Up/Down/Home/End、粘贴/剪切/IME/长文本滚动、连续快速点击/动态 Option/重建实例；未测 Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR、真实窗口/读屏/触摸、窄宽布局、动画中间帧。测试仅 Light320×120、Range0..10、Step0.01、初值1.2、digits2 与 formatter/parser 的上述固定文本。无新截图/golden。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。（注：Round244 §252 已新增 StepperOnFocus/StepperOnBlur；此处“无 ... onFocus/onBlur”仅指 Round243 当轮。）

## 252. Round 244：ant-mobile Stepper 补齐 onFocus/onBlur（新 Option StepperOnFocus/StepperOnBlur(func())；本地无事件对象；内部先更新聚焦状态/显示再回调，仅真实焦点变化触发，nil 无行为；不改值/范围/步长/digits/formatter/parser/OnChange）（2026-12-28，goal round 244）

### 252.1 对照、真实发现

- antd-mobile 5.43.0 `stepper/stepper.d.ts:16` 的 BaseStepperProps 通过 `Pick<InputProps, 'onFocus' | 'onBlur'>` 继承 onFocus/onBlur（带 FocusEvent，默认未设置）；`stepper/stepper.js:181-199` 的 Input 在 onFocus 里先 `triggerFocus(true)`（:117-123 显示原始值）再调用 `props.onFocus(e)`（:184-188），onBlur 里先 `triggerFocus(false)` 再调用 `props.onBlur(e)`（:194-198）。本地 Stepper 的 `field.OnFocus` 只做内部聚焦/显示逻辑，没有公开回调 Option；旧 §230/§250/§251 边界记录了 onFocus/onBlur 未新增。

### 252.2 实现

- `ant-mobile/numeric.go:494-508` stepperConfig 增 `onFocus func()`、`onBlur func()`（:502-503）。`:542-552` 新 `StepperOnFocus(fn func())`（:546）与 `StepperOnBlur(fn func())`（:552）：对应上游继承的焦点/失焦回调，本地无事件对象/参数；nil 不触发任何行为，不改其它 Option。
- `:768-786` 既有 `field.OnFocus` 保持内部顺序：进入时先 `focused=true`，digits>=0 或 formatter 非 nil 时把文本切回 formatStepper 原始值（既有），随后 `if cfg.onFocus != nil { cfg.onFocus() }`（:775-777）；离开时先 `focused=false`、`text.Set(display(value.Peek()))` 回写 formatter/digits/默认格式，随后 `if cfg.onBlur != nil { cfg.onBlur() }`（:782-784）。未挂额外焦点 handler，初建/值 Set/OnChange 不触发；不改数值、digits/formatter/parser、范围/步长、只读、视觉或 OnChange。
- 示例 `samples/mobile/demos_official.go:537` 原行尾追加 `StepperOnFocus(nil)`、`StepperOnBlur(nil)`（默认无回调、无新增行/画面变化，覆盖导出）。

### 252.3 实测与验证

- 新正式测试 `ant-mobile/uiux_stepper_focus_callbacks_test.go:11 TestUIUXMobileStepperFocusCallbacks`：Light320×120、初值1.2、Range0..10、Step0.01、AriaLabel「数量」；formatter `%.2f` 计调用次数（并记录进入 OnFocus/OnBlur 时的次数），OnFocus/OnBlur/OnChange 计数。初建后 Frame×2：文本「1.20」、formatter 已调用、foci=0/blurs=0/v=1.2/changes=0。
- Focus：foci=1/blurs=0/Focused=true/文本原始「1.2」；formatter 次数不变、进入 OnFocus 时记录值等于该次数（聚焦切原始值不调用 formatter）；值/changes 不变。已聚焦时再次 Focus：foci 仍1/blurs0/仍 Focused/文本仍「1.2」（引擎按真实焦点切换过滤，未重复回调）。ClickAt(300,100) 失焦：blurs=1/foci=1/失焦、文本回「1.20」；formatter 次数增加且进入 OnBlur 时记录值等于增加后的次数（display 先于 OnBlur 回调）；值/changes 不变。已失焦后重复 ClickAt(300,100) 不再增加任何计数。
- 再次 Focus：foci=2/blurs=1/文本「1.2」；Ctrl+A Type「2.5」→值2.5/changes=1/foci=2/blurs=1/聚焦文本「2.5」；失焦→blurs=2/文本「2.50」/值2.5/changes=1。非聚焦 `v.Set(3.0)`→文本「3.00」、foci仍2/blurs仍2/changes仍1（程序赋值不触发焦点回调）。
- 另一 Tester 传 `StepperOnFocus(nil)+StepperOnBlur(nil)`：仍可真实 Focus/Focused=true，再点外部失焦（无 panic/无附加行为）。测试只覆盖上述路径。
- 新测单独 PASS `0.01s`（包 `1.295s`）；Stepper 组合回归（新测+全部 Stepper 相关）包 `0.535s` 全过；samples/mobile `2.098s`、完整 ant-mobile `38.618s` 全过；gofmt、`git diff --check`、vet、internal check、golangci-lint 0 issues；apidiff 完整日志 116 行仅 Compatible changes（本轮新增 `StepperOnFocus: added`、`StepperOnBlur: added`，另含前轮未入基线项）、无 Incompatible；docsite `11.962s` PASS；golden1556/16不变、无 r244 探针。
- 第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant30.864s、ant-mobile57.151s、samples61.477s、samples/mobile6.419s、docs/tutorial55.249s、habit-mobile17.702s、gallery9.810s、gallery-mobile4.978s、tools/docsite26.456s，其它包均ok）；第二次最终全仓全绿（ant24.431s、ant-mobile57.168s、samples61.503s、samples/mobile4.782s、docs/tutorial59.264s、habit-mobile26.047s、gallery8.712s、gallery-mobile1.923s、tools/docsite28.214s，其它包均ok）。

### 252.4 边界

- 只新增两个无参回调 Option，无事件对象/FocusEvent/坐标/源元素；不新增 AutoFocus/onEnterPress 等其它 Stepper/Input props。回调只在真实焦点进入/离开时按既有 `field.OnFocus` 调用：聚焦进入时先切原始显示再 OnFocus，失焦先回写格式化文本再 OnBlur；重复 Focus 同字段在 Tester 下未重复回调（由真实焦点切换驱动，无额外去重代码）；不提供程序化焦点管理。初建不自动聚焦；程序 Set 不触发；不修改值/范围/步长/digits/formatter/parser/只读/禁用/OnChange 或视觉布局。没有专门测试点击输入框聚焦（用 Tester.Focus 真实聚焦）、Tab 键聚焦、两个 Stepper 间直接切换焦点、点击加减按钮/键盘步进造成焦点变化时回调次数、Disabled/InputReadOnly 组合、digits-only+焦点回调（本测试用 formatter 计数验证顺序）、parser+回调、回调内修改信号/回调内再次 Focus/重入/抛错、nil 与默认整图相等（仅验 nil 可聚焦/失焦）、动态 Option/重建实例。
- 未测 Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR、真实窗口/读屏/触摸/键盘、窄宽布局、动画中间帧；测试仅 Light320×120、初值1.2、formatter `%.2f`+OnFocus/OnBlur/OnChange 计数、一次 Focus/外部 ClickAt 两次失焦幂等/再 Focus+Ctrl+A Type2.5/程序 Set3/nil 回调 Tester。无新截图/golden。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 253. Round 245：ant-mobile Footer 补齐 content 与 chips/onChipClick（新 Option FooterContent(string)、FooterChip{Text,Link}、FooterChips([]FooterChip)、FooterOnChipClick(func(index int))；说明行浅色居中，胶囊12px FillContent/Weak 与 link Wathet/Primary，仅 Link 可点并按索引回调；空值不改旧默认）（2026-12-28，goal round 245）

### 253.1 对照、真实发现

- antd-mobile 5.43.0 `footer/footer.d.ts:7-10` 有 ChipItem `{text: ReactNode; type?: 'plain'|'link'}`，`:14-16` FooterProps 有 `content?: ReactNode`、`chips?: ChipItem[]`、`onChipClick?: (item,index)=>void`；`footer/footer.js:10-11` 默认 content ''、chips []，`:23-27` clickChipItem 仅当 chips.length 且 item.type==='link' 才调可选 onChipClick(item,index)，`:49-58` 在 links 后渲染 content div 和 chips 行（每项 chip 带 link class）。
- `footer/footer.css:23-27` `.adm-footer-content` flex/align-items:center、margin 8px 0、color light；`:29-49` chips 行 align-items:center/white-space:nowrap/margin 8px 0；chip 右距20px、font-size12px、背景 FillContent、字 Weak、padding 4px 12px、圆角100px，link 项背景 Wathet/字 Primary，末项无右距。本地 Footer 此前仅 FooterLinks/FooterOnLink/FooterLabel（label 为本地无障碍名、不画 Divider），没有 content、chips 或 onChipClick；审计旧边界未涉及此缺口。

### 253.2 实现

- `ant-mobile/misc.go:621-628` footerConfig 增 `content string`、`chips []FooterChip`、`onChip func(index int)`；`:630-638` 新 `FooterChip{Text string; Link bool}`（Text 只收 string，Link=true 对应上游 type="link"，false 即普通/plain 标签）；`:649-652` 新 `FooterContent(text string)`；`:654-660` 新 `FooterChips(items []FooterChip)`；`:662-667` 新 `FooterOnChipClick(fn func(index int))`（本地只传 index、无 item/事件对象）。均 nil/空值不改旧行为。
- `:731-743` 承接原 links 之后，content 非空才渲染 Row（Align Center/Justify Center/Margin 8px 0），内为 Text(content)，TextColor `tok.Light`、FontSize `font13`（tok.FontSizeMain）；空串不渲染任何节点。`:744-791` chips 长度>0 才渲染同 margin 的居中 Row，`font12:=tok.FontSize(4)`（默认主题 12px）；每项 Link 用 ui.ButtonBase、普通用 ui.Box；普通标签 bg `tok.FillContent`/fg `tok.Weak`，Link bg `tok.Wathet`/fg `tok.Primary`；统一 Shrink(0)/Padding(dip4,dip12)/Radius(100)/Align Center/Justify Center；除末项外 `MarginEnd(dip20)`；内层 ui.Text 用 fg/font12/SingleLine(true)。仅 Link 项挂 OnClick 并 `if cfg.onChip != nil { cfg.onChip(idx) }`；普通标签无 handler。
- 行顺序沿原 col.Children：links → content → chips。不改 FooterLinks/FooterOnLink/FooterLabel 语义、背景/链接样式或 label 无障碍处理；新增不触发布局其它控件。
- 示例 `samples/mobile/demos_more.go:722` 原 Footer 调用行尾追加 `FooterContent("")`、`FooterChips([]antmobile.FooterChip{})`、`FooterOnChipClick(nil)`（空默认、无新增行/视觉不变，覆盖导出）。

### 253.3 实测与验证

- 新正式测试 `ant-mobile/uiux_footer_content_chips_test.go:11 TestUIUXMobileFooterContent` 与 `:48 TestUIUXMobileFooterChips`（辅助 `mathNear` :139）；Light390×180、Apply(Light())，Frame×2。
- Content：FooterLinks{"官网"} 与再传 FooterContent("") 整图像素逐字节相等。FooterLinks{"官网"}+FooterContent("版权所有 © 2026")：两文案均可 Find；content.Y > link.Y+link.H/2（在链接行下方）；与默认 FooterLinks 整图不同。
- Chips：FooterLinks{"官网"}+FooterContent("版权说明")+FooterChips{{"帮助"(普通)}, {"反馈",Link:true}}+FooterOnChipClick 记录索引+FooterOnLink 计数。四文案可 Find；纵向 links < content < chips，两 chip 同行（plain.Y==link.Y）；`link.X-plain.X ≈ plain.W+12+20+12`（±0.01，右内边距+项间距20+下个左内边距）。在文字左侧6px、垂直中心采样像素：普通 chip 背景 (245,245,245)=FillContent，link chip (231,241,255)=Wathet。普通「帮助」不暴露 RoleButton，link「反馈」暴露 RoleButton；Click("帮助") 后 fired/linkClicks 均0；Click("反馈") 成功且 fired=[1]/linkClicks=0；再 Click("官网") 后 linkClicks=1/fired 仍[1]。另 FooterLinks{"官网"}+FooterChips(nil)+（若触发则 t.Fatal 的）FooterOnChipClick：整图与仅 FooterLinks 相等且未触发。
- 新两测同跑 PASS（`0.04s`/`0.01s`，包 `1.371s`）；Footer 组合回归（两新测+既有 Footer 测试）`0.01s`/`0.00s`、包 `0.388s` 全过；samples/mobile `1.687s`、完整 ant-mobile `32.722s` 全过；gofmt、`git diff --check`、vet、internal check、golangci-lint 0 issues；apidiff 完整日志 120 行仅 Compatible changes（本轮新增 `FooterChip`、`FooterChips`、`FooterContent`、`FooterOnChipClick`，另含前轮未入基线项）、无 Incompatible；docsite `14.506s` PASS；golden1556/16不变、无 r245 探针。
- 第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant27.963s、ant-mobile55.524s、samples58.629s、samples/mobile4.844s、docs/tutorial64.571s、habit-mobile17.339s、gallery6.121s、gallery-mobile3.319s、tools/docsite24.081s，其它包均ok）；第二次最终全仓全绿（ant28.393s、ant-mobile55.643s、samples59.421s、samples/mobile6.601s、docs/tutorial54.696s、habit-mobile22.648s、gallery9.302s、gallery-mobile1.567s、tools/docsite27.476s，其它包均ok）。

### 253.4 边界

- 只新增 FooterContent/FooterChip/FooterChips/FooterOnChipClick，不改 FooterLabel（仍是本地无障碍名、不渲染上游 Divider）、FooterLinks（仍 []string、无 href/rel/LinkItem 结构）、FooterOnLink（仍只 index）等旧 API；content/chip 文本只收 string 不带 ReactNode/自定义节点，Chip 用 Link bool 表达 plain|link，不支持其它 type 或逐项样式/回调/disabled。onChipClick 仅传索引，不传 item/事件对象；仅 Link 项挂点击并按索引调用，普通项无 handler（Tester.Click 仍可对文字派发但无回调）；内容/胶囊不做右键/键盘自定义 handler，Link 用 ButtonBase 提供可见语义但本轮只指针 Click 验证，未测键盘 Enter/Space/焦点环。
- 样式用主题 token tok.Light/FillContent/Weak/Wathet/Primary 与 FontSize(4)=12，沿用本地链接行的 FontSizeMain(13) 作为 content 字号（未独立对照真实浏览器继承行高）；未支持 --background-color 等 CSS 变量覆盖/自定义主题。未测空/纯空白 content（仅空串与正常文本）、长文本换行/窄屏溢出、chips 不换行超宽/重复文案/空 Text、Link 但回调 nil、OnChipClick 与 OnLink 同时触发的其它顺序、动态 Option/重建、多个 Footer、Dark/Compact/HighContrast/自定义主题 token、RTL/RM/DPR、真实窗口/读屏/触摸/键盘、动画中间帧。测试仅 Light390×180、FooterLinks{"官网"}、content 两文本、chips 普通/链接两枚、固定像素采样/顺序/回调隔离。无新截图/golden。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留，整体 goal active。

## 254. Round 246：ant-mobile Dialog 补齐 header（新 Option DialogHeader(string)；非空时在标题上方渲染居中浅色-主题文本头部，14px/左右12/下8，空串不渲染；不改 title/content/按钮/无障碍名/回调，image 在 Round246 仍未支持，Round247 §255 已补 DialogImage）（2026-12-28，goal round 246）

### 254.1 对照、真实发现

- antd-mobile 5.43.0 `dialog/dialog.d.ts:6-9` 的 DialogProps 有 `image?: string`、`header?: ReactNode`、`title/content?: ReactNode`（以及 actions/onAction/closeOnAction 等本地未覆盖项；注：Round252 §260 已新增 DialogAction/DialogActions/DialogOnAction/DialogCloseOnAction）。`dialog/dialog.js:23-25` 在 `!!props.header` 时于 title 前渲染 `.adm-dialog-header` 包裹 AutoCenter(props.header)；`dialog.css:8-15` body 基础 `font-size: var(--adm-font-size-6)`（默认主题 14px），`:22-23` 非 image 形态 padding-top:20px，`:29-32` `.adm-dialog-header { margin-bottom:8px; padding:0 12px }`。本地 Dialog 此前只有 title（位置参数）、content/body、固定确认/取消 footer，配置无 header；旧审计未见 Dialog header 边界登记。

### 254.2 实现

- `ant-mobile/dialog.go:20-34` dialogConfig 增 `header string`（:23）；`:36-40` 新 `DialogHeader(text string) DialogOption`：对应上游 Dialog header，本地只收字符串/不带 ReactNode，空串默认无节点；不改其它配置或回调。
- `:141-151` `body.Children` 开头、既有多行 title 之前：`if cfg.header != ""` 渲染 `ui.Text(cfg.header)`，样式主题 Text 色、`tok.FontSize(6)`（默认14px，对应上游 body font-size-6 继承）、左右 `dip12` 内边距、`MarginBottom(dip8)`、`AlignSelf(Stretch)`、`TextAlign(Center)`（对应 dialog.css header 的 margin-bottom8/padding 0 12 与 AutoCenter 居中）。未改现有 body PaddingTop20（本轮不支持 image 的 with-image 去 padding 形态）、title/content/DialogBody/footer/焦点/Esc/回调/无障碍名（title 仍是 RoleDialog label）。
- 示例 `samples/mobile/demos.go:244` 在 DialogDemo 的 DialogContent 原行尾追加 `DialogHeader("")`（空默认、无新增行/画面变化，覆盖导出）。

### 254.3 实测与验证

- 新正式测试 `ant-mobile/uiux_dialog_header_test.go:10 TestUIUXMobileDialogHeader`：Apply(Light()) 390×500、open=true、Dialog(open,"弹窗标题",DialogContent("正文说明"),DialogOkText("继续"),DialogCancelText("返回"),OnConfirm/OnCancel 计数)，header 通过 helper 可选 `*string`（nil 完全不传 Option，避免空串=默认的循环）。
- 默认（不传 DialogHeader）与显式 `DialogHeader("")` 整图像素逐字节相等。`DialogHeader("头部提示")`：头部文案与「正文说明」均可 Find，`header.Y < content.Y`（在正文/标题上方），整图与默认不同；`AccessByRole(RoleDialog,"弹窗标题")` 仍可找到，`RoleDialog` 名不是「头部提示」（无障碍名未被 header 替换）。
- 加 header 后 Click("继续") → open=false、confirmed=1/canceled=0；另一 Tester `DialogHeader("另一头部")` Click("返回") → open=false、confirmed=0/canceled=1（确认/取消/关闭回调保持）。
- 新测单独 PASS `0.04s`（包 `1.162s`）；Dialog/Modal 组合回归中 `0.02s`、包 `0.472s`；samples/mobile `1.843s`、完整 ant-mobile `31.850s` 全过；gofmt、`git diff --check`、vet、internal check、golangci-lint 0 issues；apidiff 完整日志 121 行仅 Compatible changes（本轮新增 `DialogHeader: added`，另含前轮未入基线项）、无 Incompatible；docsite `8.877s` PASS；golden1556/16不变、无 r246 探针。
- 第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant28.802s、ant-mobile58.152s、samples62.263s、samples/mobile7.005s、docs/tutorial72.405s、habit-mobile43.285s、gallery14.150s、gallery-mobile7.338s、tools/docsite46.716s，其它包均ok）；第二次最终全仓全绿（ant24.664s、ant-mobile52.333s、samples61.348s、samples/mobile14.654s、docs/tutorial84.101s、habit-mobile29.132s、gallery9.417s、gallery-mobile3.901s、tools/docsite38.097s，其它包均ok）。

### 254.4 边界

- 只新增 `DialogHeader(text string)` 一个 Option，无 `DialogImage`/image/header ReactNode/Rich text；上游 `image` 仍未支持（本轮不改变 body 始终 PaddingTop20）；未新增 actions/onAction/closeOnAction/header Style/ClassName/自定义 ARIA 等其它 Dialog props。（注：Round247 §255 已新增 `DialogImage(func() ui.Element)` builder 映射与 with-image 顶 padding 处理；此处“无 DialogImage/image”仅指 Round246 当轮；Round252 §260 已新增 DialogAction/DialogActions/DialogOnAction/DialogCloseOnAction；此处 actions/onAction/closeOnAction 边界仅指 Round246 当轮。）header 只作文本显示，不参与 RoleDialog 无障碍名（仍 title）、不改变 Description/正文/Locale/按钮/焦点/关闭路径。空串忽略（仅测空串）；未测纯空白/多行/超长头部换行、空 title+header、无 content/无 title/仅 header、DialogAlert/DialogConfirm 带 header、DialogBody+header、header 含特殊 Unicode/emoji、动态 Option/重建实例、多个 Dialog/嵌套层、Dark/Compact/HighContrast/自定义主题 token、RTL/RM/DPR、真实窗口/读屏/触摸/键盘、动画中间帧。测试仅 Light390×500、title「弹窗标题」、content「正文说明」、header「头部提示」/「另一头部」、OkText继续/CancelText返回、一次确认与一次取消。无新截图/golden。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等；Dialog actions 已由 Round252 §260 补齐）保留，整体 goal active。

## 255. Round 247：ant-mobile Dialog 补齐 image（新 Option DialogImage(func() ui.Element) builder 映射；有效元素置于 header/title 前、强制 Width Fill/底12，此时 body 顶 padding 0，否则保持20；零值/无效回落未传；不新增 actions）（2026-12-28，goal round 247）

### 255.1 对照、真实发现

- antd-mobile 5.43.0 `dialog/dialog.d.ts:6` 有 `image?: string`；`dialog/dialog.js:17-22` 在 Fragment 最前 `!!props.image && <div class="image-container"><Image src={props.image} width="100%" alt="dialog header image"/></div>`（渲染在 header/title 之前），`:60` bodyClassName 在有 image 时加 with-image。`dialog.css:22-23` `.adm-dialog-body:not(.adm-dialog-with-image){ padding-top:20px }`，`:25-28` `.adm-dialog-image-container { margin-bottom:12px; max-height:40vh }`（后段另见 overflow-y:auto）。本地 Round246 §254 只新增 DialogHeader，旧边界明确 image 未支持；本轮按本地机制映射 `ui.Element` builder。

### 255.2 实现

- `ant-mobile/dialog.go:22-35` dialogConfig 增 `image func() ui.Element`（:24）；`:43-52` 新 `DialogImage(build func() ui.Element) DialogOption`。采用 builder 而非已挂载 ui.Element/URL string：Dialog 内容位于 Popup 的 For 生命周期边界内，实测跨边界 `ReparentTo` 无法把外部元素移入；builder 在 body 子构建期直接生成元素，无需迁移。nil builder 或返回零值/无效元素回落未传形态。
- `:137-139` Popup 内容闭包以 `hasImage := false` 开头，body 先只设 AlignSelf Stretch（不再无条件 PaddingTop20）；`:151-162` body.Children 开头（header :163 / title 之前）：`if cfg.image != nil { if img := cfg.image(); img.Valid() { hasImage = true; img.Style(Width Fill, AlignSelf Stretch, MarginBottom dip12, Shrink0) } }`，全部在 body 的子上下文内直接构建；`:224-226` body.Children 完成后 `if !hasImage { body.Style(s.PaddingTop(dip20)) }`。因此有效 image → 顶部贴 body、无20顶 padding（with-image）+底部12px；nil/零值 → 不渲染、保留顶 padding20。未改 header/title/content/body/footer/焦点/Esc/回调/无障碍名或其它 Dialog 行为。
- 示例 `samples/mobile/demos.go:244` 原行尾（DialogHeader 之后）追加 `DialogImage(func() ui.Element { return ui.Element{} })`（无效 builder 回落未传、无新增行/画面变化，覆盖导出）。

### 255.3 实测与验证

- 新正式测试 `ant-mobile/uiux_dialog_image_test.go:11 TestUIUXMobileDialogImage`：Light390×500、open=true、Dialog(open,"弹窗标题", Content"正文说明", Header"头部提示", OkText继续, CancelText返回, OnConfirm计数)，helper 按 mode 不传/DialogImage(builder 返回零值)/有效 image。
- 默认（不传 image）与 `DialogImage(func() ui.Element { return ui.Element{} })` 整图像素逐字节相等。有效 builder 返回 `ui.Box().Style(Width dip64, Height dip60, Background #ff0000).Role(RoleImage).Label("头部图")`：整图与默认不同；AccessByRole(RoleImage,"头部图") 与 AccessByRole(RoleDialog,"弹窗标题") 均可找到。
- image Bounds：Y 与 body.Y 差 ≤0.1（with-image 顶 padding 0、贴顶）；W 与 body.W 差 ≤0.1（虽传入宽64，被强制 Width Fill）；H 与60差 ≤0.1。Find 头部提示/正文说明 均存在；header.Y-(image.Y+image.H) ≈12（±1.0）；header.Y<content.Y。图片中心像素 (255,0,0)（调用方红色内容确实在对话框内）。Click("继续") 后 open=false/confirmed=1。测试只覆盖该红块/这些选项。
- 新测单独 PASS `0.06s`（包 `1.279s`）；Dialog/Modal 组合回归中 `0.02s`、包 `0.602s`；samples/mobile `1.961s`、完整 ant-mobile `18.052s` 全过；gofmt、`git diff --check`、vet、internal check、golangci-lint 0 issues；apidiff 完整日志 122 行仅 Compatible changes（本轮 `DialogImage: added`，另含前轮未入基线项）、无 Incompatible；docsite `11.304s` PASS；golden1556/16不变、无 r247 探针。
- 第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant44.456s、ant-mobile97.892s、samples115.217s、samples/mobile6.942s、docs/tutorial147.994s、habit-mobile40.537s、gallery11.900s、gallery-mobile3.709s、tools/docsite67.952s，其它包均ok）；第二次最终全仓全绿（ant42.213s、ant-mobile76.106s、samples78.630s、samples/mobile7.153s、docs/tutorial191.731s、habit-mobile36.333s、gallery22.714s、gallery-mobile3.048s、tools/docsite36.248s，其它包均ok）。

### 255.4 边界

- 只新增 `DialogImage(func() ui.Element)` 一个 builder Option；无 `image string` URL 便捷重载或 ReactNode/JSX；已挂载 ui.Element 不可跨 Popup For 生命周期 Reparent（因此不是 EmptyImage 的 element 直传签名）。builder 在 body 子构建期调用（不是应用组装视图时），无效返回时以未传处理；库只强制图片 Width Fill、AlignSelf Stretch、底12、Shrink0，**不自动设高度/填充/role/alt/无障碍名**（由 builder 返回元素配置）；未实现 max-height:40vh / overflow-y:auto 滚动；未内置网络图片占位/加载/失败回退（可直接在 builder 内用 antmobile.Image 自行配置，但本轮未测 URL 异步）。无其它 Dialog actions/onAction/closeOnAction/header ReactNode 等（Round252 §260 已新增 DialogAction/DialogActions/DialogOnAction/DialogCloseOnAction；此处该边界仅指 Round247 当轮）；不改 header/title/content/footer/回调/焦点/读屏。
- 未测 builder 多次调用/重建、动态有效→无效切换、无效但返回部分已挂节点、nil builder 显式传、空 title/header+image、无 content/仅 image、DialogAlert/DialogConfirm/命令式宿主带 image、DialogBody+image、多个 image、图片高度超过 40vh/长图滚动/窄屏溢出、真实 antmobile.Image 的 URL/inline SVG/占位淡入、alt/读屏语义、点击图片、Dark/Compact/HighContrast/自定义主题 token、RTL/RM/DPR、真实窗口/键盘/触摸、动画中间帧、多 Dialog 嵌套。测试仅 Light390×500 open=true、title弹窗标题/content正文说明/header头部提示、一个 builder 返回 64×60 红块 RoleImage Label头部图、一次确认。无新截图/golden。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等；Dialog actions 已由 Round252 §260 补齐）保留，整体 goal active。

## 256. Round 248：ant-mobile TextArea 补齐 onEnterPress（新 Option TextAreaOnEnterPress(func())；本地无事件对象/preventDefault；字段聚焦时每次按 Enter（含 Shift/Ctrl）先调回调再让 MyGo 默认换行/编辑继续；返回 false 不拦键；nil 不挂 OnKey）（2026-12-28，goal round 248）

### 256.1 对照、真实发现

- antd-mobile 5.43.0 `text-area/text-area.d.ts:17` 有 `onEnterPress?: (e: React.KeyboardEvent<HTMLTextAreaElement>) => void`；`text-area/text-area.js:34-36` 把 `props.onEnterPress` 传给 `useInputHandleKeyDown`，`:132` 挂 `onKeyDown: handleKeydown`；`input/useInputHandleKeyDown.js:5-9` 在 `onEnterPress` 存在且 `e.code === 'Enter' || e.keyCode === 13` 时调用 `onEnterPress(e)`，再调 `onKeyDown`（无修饰键/组合态过滤，自身不 preventDefault）。本地 TextArea 此前无 Enter 回调（Input 已有 InputOnSubmit 映射 MyGo OnSubmit）；旧 §231 `onEnterPress` 边界只指原生 Input，Round233 边界未列 TextArea onEnterPress。

### 256.2 实现

- `ant-mobile/input.go:252-264` textAreaConfig 增 `onEnter func()`（:259）；`:285-292` 新 `TextAreaOnEnterPress(fn func()) TextAreaOption`：对应上游 TextArea onEnterPress，本地无事件对象/无 preventDefault；nil 不挂任何 handler。
- `:367-374` 仅在 cfg.onEnter 非 nil 时挂 `field.OnKey(func(k ui.KeyEvent) bool { if k.Key == ui.KeyEnter { cfg.onEnter() }; return false })`：MyGo OnKey 在元素自身按键处理之前运行，观察所有 Enter（不区分 Shift/Ctrl 修饰键），始终返回 false 把按键交回 MyGo TextArea 默认换行/编辑逻辑。因此回调先于换行插入（回调读取 q 仍为插入前文本），不消费按键、不阻止换行/提交、不改信号/OnChange/光标/行数/字数/焦点/禁用或其它 Option；未设置时完全不额外挂 OnKey。
- 示例 `samples/mobile/demos_official.go:397` 原 TextArea 调用行尾追加 `TextAreaOnEnterPress(nil)`（默认无回调、无新增行/画面变化，覆盖导出）。

### 256.3 实测与验证

- 新正式测试 `ant-mobile/uiux_textarea_enterpress_test.go:12 TestUIUXMobileTextAreaOnEnterPress`：Light300×180、Column 内 TextArea(placeholder「描述」、OnChange/OnEnterPress 计数、回调记录 `during` 值) + Button「外部区域」。
- 初始 enters=0/changes=0/不聚焦/q=""。Focus("描述")，Type("ab") → q="ab"、enters=0、changes>0。按 Enter（mods=0）→ enters=1、during=[\"ab\"]（回调早于换行）、q=\"ab\\n\"。继续 Type(\"c\") → q=\"ab\\nc\"。Shift+Enter → enters=2、during[1]=\"ab\\nc\"、q=\"ab\\nc\\n\"。Ctrl+Enter → enters=3、during[2]=\"ab\\nc\\n\"（Enter 观察回调均触发，默认行为不被消费）。
- Click(\"外部区域\") → TextArea 失焦；记录 beforeVal/enters 后按 Enter → enters/q 均不变。TextAreaOnEnterPress(nil) 与未传整图 bytes.Equal；独立 nil Tester Focus(\"描述\")+Enter → 值变 \"\\n\"（nil 不拦默认换行、无 panic）。
- 新测单独 PASS `0.11s`（包 `2.009s`）；TextArea/Input 组合回归中 `0.01s`、包 `0.983s`；samples/mobile `7.480s`、完整 ant-mobile `46.811s` 全过；gofmt、`git diff --check`、vet、internal check、golangci-lint 0 issues；apidiff 完整日志 123 行仅 Compatible changes（本轮新增 `TextAreaOnEnterPress: added`，另含前轮未入基线项）、无 Incompatible；docsite `13.599s` PASS；golden1556/16不变、无 r248 探针。
- 第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant33.676s、ant-mobile62.068s、samples100.505s、samples/mobile5.646s、docs/tutorial234.878s、habit-mobile62.247s、gallery12.755s、gallery-mobile3.091s、tools/docsite60.705s，其它包均ok）；第二次首次全仓因 docs/tutorial TestCodeBlocksCompile 的 exec.Cmd.WaitForSingleObject 环境级挂起达 300s 超时（.audit/r248-final-all-tests-2.log；其它包均ok、无断言失败）；顺序单跑 `go test ./docs/tutorial -count=1 -timeout 300s` PASS `136.800s`，再次完整重跑 `go test ./... -count=1 -timeout 300s` 全绿（ant49.534s、ant-mobile92.941s、samples116.205s、samples/mobile3.750s、docs/tutorial163.176s、habit-mobile58.348s、gallery11.897s、gallery-mobile16.436s、tools/docsite87.878s，其它包均ok）。

### 256.4 边界

- 只新增 `TextAreaOnEnterPress(func())` 一个 Option；无 KeyboardEvent/按键码/修饰键参数、无 preventDefault/stopPropagation，回调不能取消默认换行或触发/阻止其它提交；只适用 TextArea（不改 Input/InputOnSubmit/SearchBar）；不暴露 onKeyDown/onKeyUp 通用键盘事件、onCompositionStart/End、TextAreaRef/clear/focus/blur 等。本地用既有 Element.OnKey 观察（挂在 field 上），不改变 MD 组件默认编辑行为；回调在默认编辑前运行，若回调自身改信号/使禁用等与后续默认编辑的交互未测。未覆盖按键 repeat/长按、IME 组合态下 Enter、Shift/Ctrl/Alt/Super 全部组合（仅测无修饰、Shift、Ctrl）、自动换行/普通换行提交区别（MyGo 没有独立提交，Ctrl+Enter 后实际值未作断言）、onEnter 与 OnChange/OnSubmit 同设、Disabled/ReadOnly 组合（只读字段能否聚焦按 Enter 未测）、AutoFocus+Enter、Form/Dialog/Overlay/窗口级键盘、读屏播报/焦点环/动画、动态 Option/重建。未测 Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR、真实窗口/触摸/键盘、窄宽/多行滚动/ShowCount/MaxLength 组合。测试仅 Light300×180、初始空值、输 ab→Enter→c→Shift+Enter→Ctrl+Enter→外部点失焦→再 Enter、nil 整图与换行。无新截图/golden。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等；Dialog actions 已由 Round252 §260 补齐）保留，整体 goal active。

## 257. Round 249：ant-mobile Segmented 补齐逐项禁用（新 Option SegmentedDisabledItems([]bool)；与全局 SegmentedDisabled 取 OR；短列表 false/超长忽略；禁用项 Weak 色/Disabled(true)/DimDisabled(false)/无点击与键盘 handler；←/→ 循环、Home/End 跳过）（2026-12-28，goal round 249）

### 257.1 对照、真实发现

- antd-mobile 5.43.0 `segmented/segmented.d.ts:1,5-15` 复用 rc-segmented 的 `SegmentedLabeledOption`/`SegmentedProps`，`options: (SegmentedRawOption | SegmentedLabeledOption)[]`；`segmented.js` 对带 icon 的 option 保留 `restOption`（去掉 icon/label）并最终交 `RcSegmented` 的 `options: extendedOptions`；package.json 固定 `rc-segmented ~2.4.1`，labeled option 的 `disabled` 由此进入（本审计仅核对 antd-mobile 声明/转发，未拉 rc-segmented 源码或实跑浏览器）。本地 `segmented.go:10-16` 的既有视觉规格注释已声明「禁用项 Weak 色、不响应点击」，但 Round249 前 `segmentedConfig` 只有全局 `disabled bool` 与 `SegmentedDisabled(bool)`，无法指定 items[].disabled；点击/键盘只判整体，`[]string` items 也没有携带逐项 disabled 的入口。相邻 Tabs/CapsuleTabs 已有 `Disabled([]bool)` 与 nextEnabled 跳过禁用项先例。旧审计未检索到 Segmented 逐项禁用边界指针，无需更新旧条目。

### 257.2 实现

- `ant-mobile/segmented.go:24-30` `segmentedConfig` 增 `disabledItems []bool`（:26），保留原全局 `disabled bool`；`:35-42` 新增 `SegmentedDisabledItems(disabled []bool) SegmentedOption`：对应 antd-mobile Segmented options[].disabled，保存传入切片引用（不复制），默认 nil 保持旧行为。`:32-33` 原 `SegmentedDisabled` 不变。
- `:99-104` `disabledAt(i)` 先判 cfg.disabled，再判 `0 <= i < len(cfg.disabledItems) && cfg.disabledItems[i]`（逻辑 OR）：长度不足按 false，超出项忽略，nil 数组无禁用项。`:107-116` `nextEnabled(from,dir)` 取 `n=len(items)`，沿 dir 从 from 以 `((from+dir*k)%n+n)%n` 循环 k=1..n 找首个 !disabledAt 项，全禁用/找不到时回 from；`from=-1`/`n` 用于找首/末可用项。
- `:162-164` 各项犹保留 RoleTab/Label/AccessSelected（按 selected 值）；`:171-180` 动态文字色先判 `disabledAt(item)` → `tok.Weak`，其次选中 `tok.Text`、否则 `tok.TextSecondary`，沿用原 300ms 颜色过渡。`:183-184` 禁用项 `btn.Disabled(true).DimDisabled(false)`（不淡化），不挂 OnClick/OnKey；`:186-194` 可用项保留原点击选择/OnChange，`:199-228` 可用项保留原无修饰键键盘 OnKey。`:206-217` ←/→ 调 nextEnabled(cur,±1)，Home 调 nextEnabled(-1,1)，End 调 nextEnabled(n,-1)，循环跳过禁用项；`:218-226` 选中/OnChange 只在选中值变化时触发，并把焦点移到目标项（next != cur）。未改角色/ARIA Selected、thumb 测量/300ms 滑动、block 布局、焦点环或主题/颜色结构。
- 示例 `samples/mobile/demos_more.go:427` 原 Segmented 调用行尾追加 `SegmentedDisabledItems(nil)`（无新增行/画面变化，覆盖导出）。

### 257.3 实测与验证

- 新正式测试 `ant-mobile/uiux_segmented_disabled_items_test.go:11 TestUIUXMobileSegmentedDisabledItems`。helper `mk`：Light390×140、`SegmentedAriaLabel("周期")`、OnChange 追加索引，Frame×2。
- 主 Tester：selected=0，items `日/周/月/年`，`SegmentedDisabledItems([]bool{false,true})`（短列表）。`AccessByRole(RoleTab,"日")` 可用且 Selected；`"周"` Disabled；`"月"/"年"`（未给出）可用。Click("周") → selected/OnChange 均不变；Click("月") → 选中2、changes=[2]；Click("日") → 选中0、changes=[2,0]。Focus("日")：Right→跳过周选月2（changes追加2）；Left→回日0；End→年3；年在末尾 Right→循环回日0；完整 changes=[2,0,2,0,3,0]。
- 边界 Tester：selected=1，items 甲乙丙丁，disabled `{true,false,false,true}`。Focus("乙")；End→跳过末项丁到丙2、changes=[2]；Home→跳过首项甲到乙1、changes=[2,1]；乙 Left 循环跳过禁用甲/丁到丙2、changes=[2,1,2]；丙 Right 跳过丁/甲回乙1、changes=[2,1,2,1]（首次测试误写乙 Left 留在乙，已改为既有循环语义断言）。
- 整图对比：`SegmentedDisabledItems(nil)` 与未传 bytes.Equal；`SegmentedDisabledItems([]bool{true,true,true,true})` 与 `SegmentedDisabled(true)` bytes.Equal。
- 新测单独 PASS `0.11s`（包 `12.502s`）；Segmented|Tabs 组合回归中新测 `0.01s`、包 `0.864s` 全过；samples/mobile `2.334s`、完整 ant-mobile `85.606s` 全过；gofmt、`git diff --check`、vet、internal check、golangci-lint 0 issues；apidiff 完整日志 124 行仅 Compatible changes（本轮新增 `SegmentedDisabledItems: added`，另含前轮未入基线项）、无 Incompatible；docsite `23.839s` PASS；golden 桌面1556/移动16 不变、无 r249 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant24.679s、ant-mobile46.034s、samples69.823s、samples/mobile4.928s、docs/tutorial91.278s、habit-mobile16.971s、gallery9.726s、gallery-mobile11.418s、tools/docsite22.598s，其它包均ok）；第二次最终全仓全绿（ant38.716s、ant-mobile57.304s、samples65.220s、samples/mobile11.413s、docs/tutorial91.341s、habit-mobile34.583s、gallery14.495s、gallery-mobile7.265s、tools/docsite49.725s，其它包均ok）。

### 257.4 边界

- 只新增一个逐项数组 Option `SegmentedDisabledItems([]bool)`，仍用 `Segmented(selected *ui.Signal[int], items []string, opts ...SegmentedOption)`；未新增 options 对象的 disabled 函数/原因字符串、label/icon/SegmentedLabeledOption 类型或字符串/对象混合 items；未新增名称相同重载（Go 不能以 params 区分，沿用本库 DisabledItems 命名）。与全局 `SegmentedDisabled(true)` 逻辑 OR，但只测了全局全体禁用与逐项全禁用的整图等价，未单独测全局 true + 混合数组、后传 Option 覆盖次序、显式传空切片等组合；切片不复制，调用方后续原地改数组/重建行为未测。
- 禁用项实现为 Weak 文字、ButtonBase Disabled(true)/DimDisabled(false)、无点击与键盘 handler，不增加禁用原因提示、tooltip、aria-describedby 或自定义禁用样式；未测 Weak 色对比度、hover/pressed/focus 中间态、动画中间帧、方向键按住 repeat/长按/其他键、空 items、单个可用项、全禁用时 Access/键盘/动画（全禁用只比对整图）。
- selected 受控信号未被校验或迁移：若 selected 指向禁用项、或运行中把已选项改为禁用，其 thumb/文字/ARIA Selected/Disabled 组合未测，也未实现强制改选。只测从可用项起始的点击和键盘；未测仅键盘能否聚焦禁用项、Tab 顺序、读屏播报、disabled 项能否被 programmatic Focus。
- 动态修改 disabledItems/selected（未重建）/Option 复用/多实例、深窄宽度与溢出、block 模式、未选中的按压/拖动/滑动、触摸/鼠标真实窗口、键盘全局快捷键/Overlay/Form、RTL/ReduceMotion/DPR、Dark/Compact/HighContrast/自定义主题 token 均未测；未改 Segmented 的其它上游 props（icon、block 之外的自定义样式、禁用的上游 DOM/类名、rc-segmented 行为细节）。测试仅 Light390×140 两个 Tester、Light 全图两两对比，无新截图/golden。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等；Dialog actions 已由 Round252 §260 补齐）保留，整体 goal active。

## 258. Round 250：ant-mobile Input 补齐 onEnterPress（新 Option InputOnEnterPress(func())；本地无事件对象/preventDefault；字段聚焦时每次按 Enter（含 Shift/Ctrl）先观察回调，再继续 MyGo 默认编辑/既有 InputOnSubmit；返回 false 不拦键；nil 不挂 OnKey；不改值）（2026-12-28，goal round 250）

### 258.1 对照、真实发现

- antd-mobile 5.43.0 `input/input.d.ts:7,16` 的 InputProps 有 `onEnterPress?: (e: React.KeyboardEvent<HTMLInputElement>) => void`；`input/input.js:10,27-29,108` import `useInputHandleKeyDown`，用 `mergedProps.onEnterPress`/`onKeyDown` 生成 handleKeydown 并挂 `onKeyDown`；`input/useInputHandleKeyDown.js:5-9` 在 onEnterPress 存在且 `e.code === 'Enter' || e.keyCode === 13` 时调用 `onEnterPress(e)` 再调 `onKeyDown`（无修饰键/组合态过滤，自身不 preventDefault）。本地 Input 此前只有 `InputOnSubmit`（`input.go:58-59`，挂 MyGo TextInput OnSubmit），无独立 Enter 观察入口；Round248 §256 已补 TextAreaOnEnterPress，Round231 §239 旧边界列过 Input `onEnterPress` 未新增，本轮补 Input。

### 258.2 实现

- `ant-mobile/input.go:21-38` inputConfig 增 `onEnter func()`（:26），保留既有 onSubmit 等字段；`:61-68` 新 `InputOnEnterPress(fn func()) InputOption`：对应 antd-mobile Input onEnterPress，本地无 KeyboardEvent/事件对象、无 preventDefault，nil 不挂任何 handler。
- `:157-167` 在既有 `field.OnSubmit(cfg.onSubmit)`（:157-159）之后，仅 cfg.onEnter 非 nil 时挂 `field.OnKey(func(k ui.KeyEvent) bool { if k.Key == ui.KeyEnter { cfg.onEnter() }; return false })`。MyGo Element.OnKey 在元素自身按键处理之前运行，所以聚焦时每次 Enter（含 Shift/Ctrl 修饰、连按）先调用观察回调，随后交回 MyGo TextInput 的默认编辑与既有 InputOnSubmit 回调；始终返回 false，不消费按键、不阻止/替代提交、不改信号/OnChange/InputOnSubmit/清除/焦点/只读/禁用或其它 Option。未设置时不额外挂 OnKey；仅改 Input，不改 TextArea/SearchBar。
- 示例 `samples/mobile/demos_more.go:81` 原 Input 的清除图标/AutoFocus/OnFocus/OnBlur 选项行尾追加 `InputOnEnterPress(nil)`，无新增行/画面变化，覆盖导出。

### 258.3 实测与验证

- 新正式测试 `ant-mobile/uiux_input_enterpress_test.go:11 TestUIUXMobileInputOnEnterPress`：Light300×180、Column 内 Input(q、placeholder「输入」、OnChange 计数、OnEnterPress 计数并 append 当前 q 到 during、InputOnSubmit 计数) + Button「外部区域」。
- 初始 enters=0/changes=0/submits=0、不聚焦、q=""。Focus("输入")，Type("ab") → q="ab"、changes>0、enters=0/submits=0。Enter（mods=0）→ enters=1、during=["ab"]（观察时值仍为提交前文本）、submits=1（既有 InputOnSubmit 仍触发一次）、q 保持 "ab"。再 Type("c") → q="abc"。Shift+Enter → enters=2、during[1]="abc"、q 保持 "abc"；Ctrl+Enter → enters=3、during[2]="abc"、q 保持 "abc"（单行值未被更改；未单独断言修饰键 Enter 的 submit 次数）。
- Click("外部区域") → Input 失焦；记录 beforeVal/beforeEnter/beforeSubmit 后按 Enter → enters/submits/q 均不变。`InputOnEnterPress(nil)` 与未传整图 bytes.Equal；独立 nil Tester 配 InputOnSubmit：Focus("输入")、Type("z")、Enter → q="z"、nilSubmits=1（nil 不拦默认提交、无 panic）。
- 新测单独 PASS `0.08s`（包 `2.161s`）；Input/TextArea/SearchBar 组合回归中新测 `0.02s`、包 `0.940s` 全过；samples/mobile `1.911s`、完整 ant-mobile `18.016s` 全过；gofmt、`git diff --check`、vet、internal check、golangci-lint 0 issues；apidiff 完整日志 125 行仅 Compatible changes（本轮新增 `InputOnEnterPress: added`，另含前轮未入基线项）、无 Incompatible；docsite `11.336s` PASS；golden 桌面1556/移动16 不变、无 r250 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant23.712s、ant-mobile37.253s、samples40.842s、samples/mobile4.974s、docs/tutorial55.708s、habit-mobile15.311s、gallery10.727s、gallery-mobile7.217s、tools/docsite16.380s，其它包均ok）；第二次最终全仓全绿（ant23.300s、ant-mobile39.629s、samples41.689s、samples/mobile5.343s、docs/tutorial54.017s、habit-mobile16.869s、gallery8.411s、gallery-mobile2.906s、tools/docsite21.263s，其它包均ok）。

### 258.4 边界

- 只新增 `InputOnEnterPress(func())` 一个 Option；无 KeyboardEvent/按键码/修饰键参数、无 `preventDefault`/`stopPropagation`，回调不能取消默认提交或其它行为，不能阻止既有 InputOnSubmit；只适用单行 Input，不改 TextArea/SearchBar 或其它组件，不暴露通用 onKeyDown/onKeyUp、onCompositionStart/End、InputRef focus/blur 等。`InputOnSubmit` 继续映射 MyGo TextInput OnSubmit，与本 Option 同槽独立可并存；只测纯 Enter 同时有 OnEnterPress 与 OnSubmit 时两者均触发，未测 OnSubmit 内改信号/禁用/重入与后续默认编辑的交互。
- 未覆盖按键 repeat/长按、IME 组合态 Enter、Alt/Super 等其余修饰、修饰键 Enter 的 submit 计数断言、Disabled/ReadOnly 组合（只读字段是否可聚焦并按 Enter 未测）、AutoFocus+Enter、Clear/OnlyShowClearWhenFocus/密码/最大长度组合、Form/Dialog/Overlay/窗口级键盘、回调内改信号/重入/抛错、回调先后覆盖多个 OnKey、读屏播报/焦点环/动画中间帧。
- 未测动态 Option/重建、一次传多个 OnEnterPress（后传覆盖）/nil 清空后再设、Dark/Compact/HighContrast/自定义主题、RTL/ReduceMotion/DPR、真实窗口触摸/鼠标/键盘、窄宽溢出/边框/布局/可清除图标视觉、其它上游 Input props 与 DOM 细节。测试仅 Light300×180、初始空值、输 ab→Enter→c→Shift+Enter→Ctrl+Enter→外部点失焦→再 Enter、nil 整图与默认提交。无新截图/golden；旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等；Dialog actions 已由 Round252 §260 补齐）保留，整体 goal active。

## 259. Round 251：ant-mobile Slider 补齐 onAfterChange（新 Option SliderOnAfterChange(func())；无参数/事件对象；主按钮按下后的 PointerRelease 回调一次，覆盖轨道点击与拖动松手（含触摸），值未变也回调；PointerCancel 不回调；键盘/程序 Set/辅助技术不触发；不改拖动/值/OnChange）（2026-12-28，goal round 251）

### 259.1 对照、真实发现

- antd-mobile 5.43.0 `slider/slider.d.ts:18-19` 有 `onChange?: (value: SliderValue) => void` 与 `onAfterChange?: (value: SliderValue) => void`；`slider/slider.js:53-56` onAfterChange 包装调用 `props.onAfterChange(reverseValue(value))`，`:104-127` 轨道点击计算 nextSliderValue 后 setSliderValue 再 onAfterChange(nextSliderValue)（disabled/dragLock 时提前 return），`:140-156` Thumb 的 onDrag 收到 first/last，last 时调用 onAfterChange(next) 并 100ms 后减 dragLock；`slider/thumb.js:28-39` useDrag 调 onDrag(prevValue.current+diff, state.first, state.last)。slider.js 无键盘 handler，键盘/程序值变更不走 afterChange。本地 Slider 此前只有 SliderOnChange，没有 afterChange；旧审计 §214（SliderTicks）与 §218（SliderFillColor）两处边界都写明未新增 onAfterChange。

### 259.2 实现

- `ant-mobile/numeric.go:332-343` sliderConfig 增 `onAfter func()`（:339），保留 onChange 等字段；`:359-366` 新增 `SliderOnAfterChange(fn func()) SliderOption`（对应 antd-mobile Slider onAfterChange；本地无参数/事件对象，值读信号；nil 不挂 OnPointer）。`:364-366` 将 fn 存入 cfg.onAfter。
- `:493-514` 保留既有 `el.OnChange(cfg.onChange)`；仅 cfg.onAfter 非 nil 时挂 `el.OnPointer(func(ev ui.PointerEvent){...})`。`active` 初始 false；`ui.PointerPress` 时 `active = ev.Button == 0`（只记主键）；`ui.PointerRelease` 时若 active 则先清 false 再调用 cfg.onAfter() 一次；`ui.PointerCancel` 清 false 不回调；其它事件不改状态；cfg.disabled 为 true 时 handler 提前 return。handler 不消费事件，MyGo SliderBase 默认拖动/值设置/OnChange 继续工作；回调在 release 时可读到该次 press/move 已设置的信号值，即使拖动前后值相同或轨道点击命中当前值仍回调；程序 Set、键盘步进、辅助技术步进不会触发。未新增值参数重载（Go 不能重载，沿用本地 SliderOnChange 无参风格）。
- 示例 `samples/mobile/demos_official.go:512` 原 `SliderTicks(false)` 后同调用行追加 `SliderOnAfterChange(nil)`，默认无回调、无新增行/画面变化，覆盖导出。

### 259.3 实测与验证

- 新正式测试 `ant-mobile/uiux_slider_afterchange_test.go:10 TestUIUXMobileSliderOnAfterChange`：Light390×140、单 Slider（值信号50、Range 0–100、Step 5、AriaLabel「滑块」、OnChange计数、OnAfterChange 记录 after++ 与回调时 sig 到 during）。`tt.Find("滑块")` 取控件矩形，坐标 `x=r.X+14+(r.W-28)*f, y=r.Y+r.H/2`。
- 初始 after=0/changes=0/sig=50。`Click("滑块")`（中心，值仍50）→ after=1、during=[50]、sig=50（值未变仍回调）。`Drag(at(.2), at(.8))` → sig=80、after=2、during[1]=80、changes>0（原有 OnChange 不被替代/破坏）。
- `Focus("滑块")` 后 `Key(0, Right)` → sig=85、after 仍为2；`sig.Set(35)` + Frame → sig=35、after 仍为2（键盘/程序 Set 不触发 afterChange）。
- 触摸：`FingerDown(at(.3))` 后 after 仍为2；`FingerMove(at(.7))` + Frame、`FingerUp(at(.7))` → sig=70、after=3、during[2]=70（触摸拖拽松手回调一次）。再 `FingerDown(at(.4))`、`FingerMove(at(.6))` + Frame、`FingerCancel()` → after 仍为3（取消不回调）。
- 禁用：独立 Tester 信号50 + SliderDisabled(true) + after计数，`Drag(.2→.8)` → after=0、sig=50。nil：独立 plain 与 `SliderOnAfterChange(nil)` 整图 bytes.Equal；nil Tester 拖 .2→.4 → sig=40（不破坏默认拖动、无 panic）。
- 新测单独 PASS `0.01s`（包 `1.088s`）；Slider 回归中新测 `0.00s`、包 `0.373s` 全过；samples/mobile `1.804s`、完整 ant-mobile `24.678s` 全过；gofmt、`git diff --check`、vet、internal check、golangci-lint 0 issues；apidiff 完整日志 126 行仅 Compatible changes（本轮新增 `SliderOnAfterChange: added`，另含前轮未入基线项）、无 Incompatible；docsite `5.930s` PASS；golden 桌面1556/移动16 不变、无 r251 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant24.680s、ant-mobile37.933s、samples39.136s、samples/mobile4.044s、docs/tutorial55.835s、habit-mobile12.560s、gallery8.637s、gallery-mobile3.251s、tools/docsite15.333s，其它包均ok）；第二次最终全仓全绿（ant23.998s、ant-mobile38.096s、samples43.162s、samples/mobile4.620s、docs/tutorial54.456s、habit-mobile17.718s、gallery7.574s、gallery-mobile1.931s、tools/docsite22.606s，其它包均ok）。

### 259.4 边界

- 只新增 `SliderOnAfterChange(func())` 一个 Option；无 value/事件对象/坐标/指针类型/手势参数，值从信号读；无独立 afterChange 事件或 Promise。用本地布尔 active 状态机只覆盖主键按下→同一手势 PointerRelease；不区分轨道点击（本地 SliderBase 在 PointerPress 立即赋值，没有单独 onClick）与拖拽松手，两者都在 release 时回调；按在非滑块外/未按下直接 release 无回调。PointerCancel 明确不调用并清除 active；未测试连续多 pointer、第二按键/中键单击或按住另一键、指针离开元素后 release、双击等边界。
- 未复刻上游 `dragLockRef` 的 100ms 抑制窗口/对轨道 click 的专门处理：本地无独立轨道 click；松手后立刻再次 press/release 仍会回调。上游传入经过 reverseValue/align 的 value；本地不从回调传值。未测回调中修改信号/重入/抛错、多个 `SliderOnAfterChange` 后传覆盖、再传 nil 清空、Option 动态变更/组件重建/共享信号多 Slider。未测步进为0/非5步长/小数/负范围/非法范围、ticks 组合、fillColor 组合、disabled 同时 OnChange 计数、Aria 读屏/程序化 step/Access 触发是否不回调（代码未挂 Access handler，未实测）。
- 未测键盘任何键/辅助技术增长的 after 计数、滑块聚焦后的 Space/Home/End/PageUp；本地键盘确实改信号并触发 OnChange，但按上游源码没有给键盘加 afterChange。未测 RTL/ReduceMotion/DPR、Dark/Compact/HighContrast/自定义主题、真实窗口鼠标/触摸/键盘、窄宽/超高/垂直方向、Overlay/Form/滚动容器、动画中间帧/读屏焦点环、拖动中禁用/快速连拖/触摸取消后的下一次手势等；测试仅 Light390×140 单个水平 Slider 0–100 step5（另禁用与 nil Tester），用 Tester Click/Drag/Finger 定点，无新截图/golden。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等；Dialog actions 已由 Round252 §260 补齐）保留，整体 goal active。

## 260. Round 252：ant-mobile Dialog 补齐 actions/onAction/closeOnAction（新增 DialogAction 结构与 DialogActions(rows ...[]DialogAction)/DialogOnAction(func(DialogAction,int))/DialogCloseOnAction(bool)；有效 actions 行替代旧 confirm/cancel footer，2/2/1 等分行+行内 index；OnClick→OnAction→（若 true）close；默认 false；disabled 40%不回调；不调 OnCancel/OnConfirm；旧 footer 无有效行保持）（2026-12-28，goal round 252）

### 260.1 对照、真实发现

- antd-mobile 5.43.0 `dialog/dialog.d.ts:10-13` 有 `actions?: (Action | Action[])[]`、`onAction?: (action: Action, index: number) => void | Promise<void>`、`onClose?: () => void`、`closeOnAction?: boolean`；`dialog/dialog.js:9-14` 默认 `actions: []`、`closeOnAction: false`；`:31-46` 每个 row 为单 Action 或数组，逐项渲染 DialogActionButton，点击先 `Promise.all([action.onClick?.(), props.onAction?.(action, index)])`，之后若 `closeOnAction` 为真调用 `props.onClose`（内层 index 是行内索引）。`dialog/dialog-action-button.d.ts:3-10` Action 有 `key: string|number`、`text: ReactNode`、`disabled?`、`danger?`、`bold?`、`onClick?`；实现用 Button `fill:'none'`、`shape:'rectangular'`、`block:true`、`color:danger|primary`、`disabled:action.disabled`，bold 加 `adm-dialog-button-bold`。`dialog/dialog.css:54-77` action-row flex/stretch、上边 0.5px border；按钮 flex:1、padding 10px、font-size --adm-font-size-10（18px）、line-height 25px、radius 0、右边 0.5px border（last-child 无）、bold 700。此前本地 Dialog 只有固定取消/确认 footer，无 actions。
- 旧审计的直接边界 §252（`actions/onAction/closeOnAction` 等未覆盖）、§254（未新增 actions/onAction/closeOnAction）、§255（无 Dialog actions/onAction/closeOnAction）及后续多轮 “旧 backlog … Dialog actions” 均在本轮更新/清理。

### 260.2 实现

- `ant-mobile/dialog.go:27-34` 新增导出 `DialogAction` 结构：`Key string`、`Text string`、`Disabled bool`、`Danger bool`、`Bold bool`、`OnClick func()`；Key/Text 仅对应 string（不是上游 string|number / ReactNode），Key 只随回调值传递、不要求唯一、不用于读屏名，OnClick 可 nil、无参数无事件对象/Promise。
- `dialog.go:36-47` dialogConfig 增 `actions [][]DialogAction`、`onAction func(action DialogAction, index int)`、`closeAction bool`（默认零值 false），既有 confirm/cancel/header/image 等字段不变。`:93-111` 新 `DialogActions(rows ...[]DialogAction) DialogOption`：每行切片、跳过 nil/空行、非空行浅拷贝；无有效行时 config.actions 为空并继续走旧 footer；再次调用覆盖前值，nil/无参数等价清空。`:113-119` 新 `DialogOnAction(func(action DialogAction,index int))`；`:121-127` 新 `DialogCloseOnAction(bool)`（上游默认 false）。
- `dialog.go:260-304` footer 分支：`len(cfg.actions)>0` 时渲染 Column footer，每行 Row `AlignSelf Stretch/Align Stretch` + 顶部 0.5px tok.Border；逐项 `dialogActionBtn`，非末项带 0.5px 右 border；按钮等分宽（Grow/Shrink1、Basis0）。`:272-282` 点击回调顺序：动作 OnClick（非 nil 时）→ cfg.onAction(action, 行内 i)（非 nil 时）→ cfg.closeAction 为 true 时 `dismiss(false,nil)`（open.Set(false)→afterClose→OnClose；不调 OnCancel/OnConfirm）。invalid actions 无有效行时 `:287-304` 保留旧 footer 的 dialogBtn 取消/确认路径，OkText/CancelText/OnConfirm/OnCancel 行为不变；存在 actions 行时不渲染旧确认/取消按钮也不调用它们的回调。
- `dialog.go:356-397` 新 `dialogActionBtn`：text 默认 tok.Primary，Danger 用 tok.Danger；Padding dip10、Radius0、Background tok.Background、Pressed darken(Background,.08)、右 0.5px border（last 除外）、FontSize font18、LineHeight25/18、SingleLine、Bold 700；Disabled 整体 `s.Opacity(0.4)` 且 `ButtonBase.Disabled(true).DimDisabled(false)`，不挂 OnClick。`DialogAction` 为空 Text 仍渲染空按钮；Key 不参与渲染。
- 示例 `samples/mobile/demos.go:246` 原 DialogOnCancel 行尾追加 `DialogActions([]antmobile.DialogAction(nil)), DialogOnAction(nil), DialogCloseOnAction(false)`：空行被忽略/回调 nil/默认 false，等价旧形态、无新增行/画面改变，覆盖四个新导出。

### 260.3 实测与验证

- 新正式测试 `ant-mobile/uiux_dialog_actions_test.go:11 TestUIUXMobileDialogActions`（Light390×500）。
- 默认等价 Tester：普通 Dialog（title、content、OkText原确认/CancelText原取消）vs 同构造追加 `DialogActions()`、`DialogActions([]DialogAction(nil))`、`DialogOnAction(nil)`、`DialogCloseOnAction(false)`，整图像素 bytes.Equal；noop 的 RoleButton「原确认」「原取消」仍可定位。
- 多行动作 Tester：open=true、title操作标题/content请选择操作、旧 OkText/CancelText原确认/原取消、旧 OnConfirm/OnCancel/OnClose 计数；actions 三行 2/2/1：row1 `later` 稍后(OnClick)/`go` 处理(Bold,OnClick)、row2 `del` 删除(Danger,OnClick)/`blocked` 禁用动作(Disabled,OnClick)、row3 `only` 仅全局(无 OnClick)；DialogOnAction 记录 key/行内 index。初始无回调、旧确认/取消按钮均不可定位。Access RoleButton 存在五个动作且仅 blocked 的 Disabled=true。Bounds 实测 row1 两按钮等宽且约 bodyW/2、row2 同、row3 单按钮约 bodyW，row1 同 Y、row2/row3 依次在上一行下方。Click 稍后→hits=[later0]、trace=[later-click,global:later]；Click 处理→index1且 trace 加 [go-click,global:go]；Click 删除→第二行 index 从0、hits 加 del0；Click 禁用动作→hits/trace 不变、open 仍 true；Click 仅全局→无 OnClick 仍调用 global:only（hits 加 only0）。五次流程后 open=true、旧 confirms/cancels/closes 均0。
- CloseOnAction=true Tester：actions 一行 `run` 执行(OnClick trace=click) + `blocked` 禁用动作(OnClick blocked-click)、DialogOnClose trace=close、DialogOnAction trace=global:Key 并记录 action/index、旧 OnConfirm/OnCancel 计数。Click 禁用动作→open=true、trace空、closes0；Click 执行→open=false、trace=[click,global:run,close]、closes=1、收到 action.Key=run/Text=执行/index=0、旧 confirms/cancels 均0。
- 新测单独 PASS `0.03s`（包 `1.170s`）；Dialog/Modal 组合回归包 `0.400s` 全过；samples/mobile（最终代码）`1.768s`、完整 ant-mobile `15.366s` 全过；gofmt、`git diff --check`、vet、internal check 全过。初版闭包内 `action,index := action,i` 被 golangci-lint `copyloopvar` 判冗余，删除后依赖 Go1.27 逐轮 range 变量重测；golangci-lint `0 issues`。apidiff 完整日志 130 行仅 Compatible changes（新增 `DialogAction`、`DialogActions`、`DialogOnAction`、`DialogCloseOnAction`），另含前轮未入基线项，无 Incompatible；docsite `7.417s` PASS；golden 桌面1556/移动16 不变、无 r252 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant22.551s、ant-mobile35.333s、samples40.514s、samples/mobile3.151s、docs/tutorial50.740s、habit-mobile17.560s、gallery9.821s、gallery-mobile4.560s、tools/docsite21.751s，其它包均ok）；第二次最终全仓全绿（ant24.512s、ant-mobile37.646s、samples40.339s、samples/mobile6.756s、docs/tutorial49.159s、habit-mobile15.628s、gallery8.364s、gallery-mobile1.997s、tools/docsite18.382s，其它包均ok）。

### 260.4 边界

- 只新增一个导出结构加三个 Option：`DialogAction` 的 Key/Text 仅 string（无上游 string|number、ReactNode/Rich content、className/style 等 NativeProps、自定义渲染子节点或任意 Button 配置），OnClick 仅 func() 无事件对象/Promise，无 loading 状态/异步等待；`DialogOnAction` 收 action 值副本与**行内** index（不是跨行总序号），无 Promise/取消/异步重试；`DialogCloseOnAction` 仅 bool，默认 false。没有 actions 时旧 confirm/cancel 行为不变；有有效 actions 时整体替代旧 footer，不能在同一形态混用旧确认/取消与 actions；对 DialogAlert/DialogConfirm/命令式宿主/DialogBody+actions/image 与 actions 的组合未测（代码路径共用同一分支）。
- `DialogActions` 在构造 Option 时对每行做浅拷贝并忽略空行/无行；动作 OnClick 函数/结构内的后续外部可变状态未测；重复调用后传覆盖/显式清空后回退旧 footer/再设回 actions、多个 Dialog、共享 actions 切片、运行中改结构未测。Key 不要求唯一、不校验空 Key、不用于渲染/读屏；空 Text 仍渲染空按钮未测可访问性。
- 测试只证明 Light390×500 下五个 actions 的语义、回调次数/顺序、行内 index、disabled Access 和 simple bounds 布局；未做 danger/bold/disabled opacity/边框 border-right/按压的背景像素断言、未对比 antd-mobile 截图像素、未测超长文本折行/截断（SingleLine）、一行过多/超宽溢出、极小/极宽窗口、无 title/content 或仅 actions、header/image/body 组合后的高度/滚动/视觉、空片段、自动高度与间距、多行内容、RTL/DPR/ReduceMotion、Dark/Compact/HighContrast/自定义主题、真实窗口鼠标触摸键盘。
- 未测键盘 Enter/Space、Tab 顺序/初始焦点/焦点环、读屏名称自定义（仅 AccessByRole 用 text）、disabled 点击返回错误行为（测试忽略 Click error 只断言无回调/不关闭）、点击 disabled 之外未点击回调顺序之外的事件（hover/press/animation中间帧）、多次快速点击、点击中 open 外部变更/重入、回调内改 open/重入/panic、OnAction nil 时 CloseOnAction=true 是否仍关闭、OnClick nil + CloseOnAction true（仅测 OnClick 非 nil + global + close）、旧 OnCancel/OnConfirm 在 actions 下的跳过验证（本测试确认计数0）、afterClose 的具体顺序（仅 DialogOnClose trace）。未改 DialogHeader/Image/Content/Title/RoleDialog/Description/焦点/Esc/遮罩/旧 footer 布局与样式。无新截图/golden；旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView、其它未移植API等）保留（Dialog actions 已在本轮补齐），整体 goal active。

## 261. Round 253：ant-mobile ImageViewer 补齐 onIndexChange（新 Option ImageViewerOnIndexChange(func(index int))；对应上游 MultiImageViewer onIndexChange；观察受控 page 信号并按 0..count-1 钳制，仅有效索引变化时回调一次；初始/同值/钳制同值不调；用户触摸翻页与外部 page.Set 均触发；无事件/Promise；count<=0 或 nil 不挂 Effect；不改翻页/关闭/页码）（2026-12-28，goal round 253）

### 261.1 对照、真实发现

- antd-mobile 5.43.0 `image-viewer/image-viewer.d.ts:30` 的 `MultiImageViewerProps` 有 `onIndexChange?: (index: number) => void`（`ImageViewer` 单图 props 无该字段）；`image-viewer/image-viewer.js:43-60` MultiImageViewer 内部维护 index，`onSlideChange(newIndex)` 在 `newIndex === index` 时 return，否则 setIndex 并调用 `props.onIndexChange(newIndex)`；`:71-75` 把该回调交给 Slides。`image-viewer/slides.js:20-27` 的 `swipeTo(index, immediate)` 先 bound(index,0,count-1)，再调用 `props.onIndexChange(i)`，`api.start` 翻页；`:33-40` useDrag 松手 swipeTo，同时 ref 的 `swipeTo`（image-viewer.js:48-53）也经它，因此手势与命令式切页都会走 onIndexChange，初始 mount 与同索引不会。本地 ImageViewer 为受控多图查看层（open/page 信号 + mobile.PageView + count/build），此前 viewerConfig 只有 onClose，没有索引变化回调；旧审计未单独登记 onIndexChange 边界（泛 ImageViewer/PageView backlog 仍有缩放/动画等其它未做项，保留）。
- 本地 `mobile.PageView`（MyGo pager.go）手指拖放松手时 `page.Set(max(0,min(p,count-1)))`，外部也可直接 Set 同一 page 信号；所以本地把 MultiImageViewer 的“手势 or ref.swipeTo 改页 → onIndexChange”映射为“观察 page 信号的有效索引变化 → 调 Option”，包括受控外部 Set；初始与相同有效索引不调。

### 261.2 实现

- `ant-mobile/overlay.go:125-128` viewerConfig 增 `onIndexChange func(index int)`（:127），保留 onClose；`:133-140` 新 `ImageViewerOnIndexChange(fn func(index int)) ImageViewerOption`：对应 MultiImageViewer onIndexChange，本地无 info/事件、无 Promise/异步等待；nil 不挂任何观察。`:138-140` 把 fn 存入 cfg.onIndexChange。
- `:281-300` 仅 `cfg.onIndexChange != nil && count > 0` 时注册：`clamp(i)` 把负值钳到 0、>=count 钳到 count-1；`last := clamp(page.Peek())` 记录构建时有效索引；`ui.Effect` 内 `idx := clamp(page.Get())`，若 idx==last 则 return，否则先 last=idx 再 `cfg.onIndexChange(idx)`。Effect 只读 page.Get，因此在有效索引变化时调用一次；初始 Effect 首跑、同值 Set、越界值钳制后等于当前有效索引均不调用。未改 page 信号值/翻页动作/PageView/关闭逻辑/onClose/Open 状态/页码文本/缩放；nil 或 count<=0 不消费额外观察，nil 时默认翻页完全不变。
- 示例 `samples/mobile/demos_official.go:381` 原 `ImageViewerOnClose(func(){...})` 之后的调用行尾追加 `ImageViewerOnIndexChange(nil)`（同一调用，无新增行/画面变化，覆盖导出）。

### 261.3 实测与验证

- 新正式测试 `ant-mobile/uiux_imageviewer_index_change_test.go:11 TestUIUXMobileImageViewerOnIndexChange`：Light390×400、open=true、page0、count3、build 文本「图片 N」、OnClose closed++、OnIndexChange append index 到 seen；另 nil Tester 为 count2。
- 初始 Frame×2：seen 空、closed=0、HasText("1/3")、open=true。page.Set(0)+Frame×2 → seen 仍空（同值不调）。page.Set(1)+Frame×2 → seen=[1]、HasText("2/3")；再次 page.Set(1)+Frame → seen 仍 [1]（不重复）。page.Set(5)+Frame×2 → seen=[1,2]（按有效页钳成2）；page.Set(2)+Frame → seen 仍 [1,2]（钳后同有效页不调）；page.Set(-3)+Frame×2 → seen=[1,2,0]（钳成0）。
- Advance(400ms)+Frame 后触摸横滑：`FingerDown(330,200)→FingerMove(60,200)→FingerUp(60,200)` → page.Get()=1、seen=[1,2,0,1]、HasText("2/3")；再 Advance(400ms)，`FingerDown(60,200)→FingerMove(330,200)→FingerUp(330,200)` → page=0、seen=[1,2,0,1,0]、HasText("1/3")。全程 closed=0、open=true（翻页不关闭）。
- nil Tester：初始 HasText("1/2")；nilPage.Set(1)+Frame×2 → HasText("2/2")、open 仍 true（ImageViewerOnIndexChange(nil) 不阻断默认受控翻页、无 panic；未做 nil 与未传整图的像素相等断言）。
- 新测单独 PASS `0.02s`（包 `1.611s`）；ImageViewer/Image 回归中新测 `0.01s`、包 `0.529s` 全过；samples/mobile `4.923s`、完整 ant-mobile `42.555s` 全过；gofmt、`git diff --check`、vet、internal check、golangci-lint 0 issues；apidiff 完整日志 131 行仅 Compatible changes（本轮新增 `ImageViewerOnIndexChange: added`，另含前轮未入基线项）、无 Incompatible；docsite `11.403s` PASS；golden 桌面1556/移动16 不变、无 r253 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant26.908s、ant-mobile43.271s、samples60.175s、samples/mobile7.717s、docs/tutorial65.944s、habit-mobile17.699s、gallery14.980s、gallery-mobile8.859s、tools/docsite29.210s，其它包均ok）；第二次最终全仓全绿（ant30.170s、ant-mobile49.777s、samples53.606s、samples/mobile3.732s、docs/tutorial76.597s、habit-mobile20.867s、gallery8.064s、gallery-mobile3.678s、tools/docsite30.286s，其它包均ok）。

### 261.4 边界

- 只新增 `ImageViewerOnIndexChange(func(int))` 一个 Option；无上游单独的 MultiImageViewer 类型/导出、无 ref/swipeTo/show 命令式 API、无 info/事件对象、无 Promise/异步等待/取消。不新增 `maxZoom`、`renderFooter`、`imageRender`、`mask.onClick`、afterClose、classNames 等 ImageViewer props。本地将此 Option 加在受控 ImageViewer 上，映射 MultiImageViewer 的 callback；单图语义/自动多图单图差异未做拆解。
- 只观察有效索引（clamp 后）变化：初始构建不调；同值 Set 不调；越界 Set 按 0/count-1 调；原始 page 信号仍保持越界值，本地既有 pageText（overlay.go:180-182）仍用 page.Get()+1 未钳制，因此越界时回调的索引与显示页码可能不一致（本轮未修页码越界，也未测越界期间的其他交互）；count<=0 或 nil 不挂 Effect；count=1、负 count 未测。
- 实现不依赖 open：查看层关闭时外部 page.Set 仍会触发观察（Effect 常驻，未专测关闭态 Set）；page.Set 后同步回调在下一帧 Effect 评估，快速连续多次 Set 是否合并/漏中间索引未测；回调内再次改 page（重入/链式）、抛错、回调中改 open 未测。多个 ImageViewerOnIndexChange 后传覆盖、清空/恢复、动态 Option/重建/共享 page 多 viewer 未测。
- 手势只测 Light390×400、初始 page0、从330滑到60与反向的两次触摸翻页（PageView 半宽规则），未测慢拖/高速抛掷/取消/边界回弹/loop、多指、缩放后翻页、双击缩放与索引组合、真实鼠标/触屏；未测 RTL（方向翻转）与 ReduceMotion/DPR、Dark/Compact/HighContrast/自定义主题、真实窗口/读屏/键盘 Esc/焦点、动画中间帧、视觉/像素差异（Option 不改样式；nil 仅功能验证，未整图对照）。原有 closed 回调、打开/关闭手势、缩放与页码已有测试/全仓回归覆盖，但本轮未逐个重测全部手势。无新截图/golden；旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView其它项、其它未移植API等）保留，整体 goal active。

## 262. Round 254：ant-mobile Popover 补齐 onVisibleChange（新 Option PopoverOnVisibleChange(func(visible bool))；对应上游 Popover onVisibleChange；观察受控 open 的布尔跃迁，初始/同值不调；锚点切换/外部 Set/点击外部或 Esc 都触发；Effect 在后续布局帧评估，点击外部/Esc 先同步 OnClose 再回调 false；外部 Set 不触发 OnClose；nil 不挂观察；不改开关/PopoverMenu）（2026-12-28，goal round 254）

### 262.1 对照、真实发现

- antd-mobile 5.43.0 `popover/popover.d.ts` 的 PopoverProps 有 `defaultVisible?: boolean`、`visible?: boolean`、`onVisibleChange?: (visible: boolean) => void`（scanner 行10；当前包声明）；`popover/popover.js:28-31` 用 `usePropsValue({value: props.visible, defaultValue: props.defaultVisible, onChange: props.onVisibleChange})`，`setVisible` 会触发 `onVisibleChange`；`:41-43` ref show/hide 调 setVisible true/false，`:127` 锚点点击 setVisible(v=>!v)，`:140-144` click-away setVisible(false)——这些内部可见性切换都经 onChange；受控 props 的外部变更本身不走该回调。本地 Popover 为受控 open 信号（锚点按钮由应用切换 open，自身只处理点击外部/Esc 的 closePop），此前只有 PopoverOnClose 且不覆盖锚点切换/外部 Set；旧审计未单独登记 onVisibleChange 边界。
- 本地 open 是所有可见性路径共同信号：锚点/外部 Set 直接写它，点击外部/Esc 的 closePop 也写它。因此可用 Effect 观察其布尔跃迁，统一覆盖这些路径（并涵盖受控外部 Set，映射为本地信号变化）。

### 262.2 实现

- `ant-mobile/popover.go:40-52` popoverConfig 增 `onVisible func(visible bool)`（:46），保留 onClose。`:73-81` 新 `PopoverOnVisibleChange(fn func(visible bool)) PopoverOption`：对应 Popover onVisibleChange，本地只收 bool，无事件/info/ref/触发源；nil 不挂观察。
- `:186-196` 仅 cfg.onVisible 非 nil 时：`last := open.Peek()` 记构建时值；`ui.Effect` 读取 `visible := open.Get()`，若 `visible == last` return，否则先 `last = visible` 再调用 `cfg.onVisible(visible)`。Effect 只依赖 open.Get，因此初始构建首跑不调、同值 Set 不调、true→false 与 false→true 均只调一次；锚点、外部 open.Set、点击外部/Esc 的 closePop 都经同一布尔跃迁。未改 open.Set 路径/closePop/PopoverOnClose/PopoverMenu/气泡内容/位置/箭头/深色样式；nil 无 Effect、默认开合与整图不变。
- 外部点击/Esc 的 closePop 同步执行 open.Set(false)→OnClose；Effect 在后续布局帧评估，所以本地的实际顺序为同步 PopoverOnClose 再回调 `visible=false`。外部 open.Set 不经过 closePop，不会额外调用 PopoverOnClose。PopoverMenu 共用 PopoverOption/Popover 构建，因此同样可传本 Option（未单独测菜单回调）。
- 示例 `samples/mobile/demos_more.go:787` 原 PopoverOnClose 选项后追加 `PopoverOnVisibleChange(nil)`（无回调/无视觉变化，覆盖导出）。

### 262.3 实测与验证

- 新正式测试 `ant-mobile/uiux_popover_visible_change_test.go:11 TestUIUXMobilePopoverOnVisibleChange`：Light390×300、Column、锚点 Button「更多」OnClick toggle open、Popover content「气泡内容」、PopoverBottom；PopoverOnClose 记 closed/追加 close 到 events，PopoverOnVisibleChange append seen bool 并追加 visible:true/false；另有初始 open=true 的 Esc Tester 和 nil Tester。
- 初始 open=false/Framex2：seen 空、closed=0、无「气泡内容」。Click 更多→open=true、seen=[true]、events=[visible:true]、HasText气泡内容。Click 更多→open=false、seen=[true,false]、closed仍0（锚点关闭不走 OnClose）、events=[visible:true,visible:false]。第三次 Click 更多→open=true、seen=[true,false,true]。
- Click 外部区域→open=false、closed=1、seen=[true,false,true,false]、events=[visible:true,visible:false,visible:true,close,visible:false]（确认 OnClose 先、visible:false 后）。随后外部 `open.Set(true)`+Frame×2 → seen 追加 true、closed 仍1；外部 `open.Set(false)` → 追加 false、closed 仍1；同值 false Set 不追加。
- 初始 open=true Tester Framex2：got2 空、closed2=0、HasText初始气泡。`tt.Key(0, ui.KeyEscape)`+Frame×2 → open=false、closed2=1、got2=[false]；外部 `open2.Set(true)`→got2=[false,true]。
- nil Tester：plain 与 PopoverOnVisibleChange(nil) 初始整图像素 bytes.Equal；Click 更多→nilOpen=true 且 HasText气泡内容；Click 外部区域→nilOpen=false 且气泡内容消失（不阻断默认开合、无 panic）。
- 新测单独 PASS `0.02s`（包 `1.002s`）；Popover 回归中新测 `0.01s`、包 `20.417s` 全过；samples/mobile `2.565s`、完整 ant-mobile `18.670s` 全过；gofmt、`git diff --check`、vet、internal check、golangci-lint 0 issues；apidiff 完整日志 132 行仅 Compatible changes（本轮新增 `PopoverOnVisibleChange: added`，另含前轮未入基线项）、无 Incompatible；docsite `7.953s` PASS；golden 桌面1556/移动16 不变、无 r254 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant25.757s、ant-mobile44.435s、samples54.974s、samples/mobile6.154s、docs/tutorial60.423s、habit-mobile10.852s、gallery16.419s、gallery-mobile2.961s、tools/docsite20.847s，其它包均ok）；第二次最终全仓全绿（ant26.140s、ant-mobile47.864s、samples52.118s、samples/mobile7.125s、docs/tutorial56.793s、habit-mobile10.474s、gallery9.543s、gallery-mobile5.668s、tools/docsite19.816s，其它包均ok）。

### 262.4 边界

- 只新增 `PopoverOnVisibleChange(func(visible bool))` 一个 Option；无事件对象/可见性变化 info/触发来源字符串/DOM 焦点等；未新增上游 defaultVisible/uncontrolled、visible 受控 prop 语义（本地仍以 open 信号受控）、destroyOnHide、trigger、ref.show/hide/visible、getContainer、stopPropagation 等 props；无 Promise/异步等待。Option 通过既有 PopoverOption 共用给 PopoverMenu，但本轮仅测普通 Popover，未单独测菜单可见性回调（既有 PopoverMenu 测试在全仓回归中）。
- 观察受控 open 信号：初始值不调；同值 Set 不调；所有布尔跃迁都调，包括外部 Set 与锚点 toggle。Effect 在后续布局帧评估，非同步：外部 Set 后需 Frame 才见回调；多次 Set 在一帧内可能只看到最终值/漏中间跃迁（未专测）；回调内再次 Set open 的重入/链式/抛错未测；多个 Option 后传覆盖/显式 nil 后恢复、动态 Option/重建/多个 Popover 共享 open 未测。Effect 常驻，不依赖 open 当前值或菜单；未测 open nil 契约以外的异常。
- 点击外部/Esc 时 closePop 同步 open.Set(false)→PopoverOnClose 再下帧 onVisibleChange(false)（本测试用事件序列验证）；锚点切换/外部 Set 不调用 PopoverOnClose（已验证锚点与外部 Set）；点击气泡内容/内部按钮不关闭的旧行为、PopoverMenu 选择动作/外部关闭的顺序未在本轮重测。未测与 PopoverOnClose、PopoverMenuOnAction、Esc、点击外部同时组合的所有顺序；未测快速连点、动画中间帧、focus/键盘继续交互、读屏。
- 未测 Dark/Compact/HighContrast/自定义主题、RTL/ReduceMotion/DPR、真实窗口/触摸/键盘、不同 placement/箭头/深色/内容/空内容、窄宽/溢出、多 Popover 重叠、打开时滚动/其它遮挡、移动端键盘与焦点。测试仅 Light390×300、open初始false（普通）与true（Esc）、placement Bottom、箭头默认、锚点「更多」/外部区域、nil 初始整图对照；无新截图/golden。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView其它项、其它未移植API等）保留，整体 goal active。

## 263. Round 255：ant-mobile Dropdown 补齐 onVisibleChange（新 Option DropdownOnVisibleChange(func(visible bool))；对应上游 Dropdown onVisibleChange 的 visible 部分，本地无 info{key}/事件；观察受控 open 的布尔跃迁，初始/同值不调；锚点打开、外部 Set、遮罩关闭、选项选中关闭触发；选项选中先同步 OnSelect 再 Effect 回调 false；nil 不挂观察；不改 open/选择/遮罩/动画）（2026-12-28，goal round 255）

### 263.1 对照、真实发现

- antd-mobile 5.43.0 `dropdown/dropdown.d.ts:11` 的 `onVisibleChange?: (visible: boolean, info: { key: string | null }) => void`（另有 activeKey/defaultActiveKey/closeOnMaskClick/closeOnClickAway/onChange 等）；`dropdown/dropdown.js:108-133` 把可见性交给 Popup：`afterShow` 调 `onVisibleChange(true,{key:cacheKeyRef.current})`，`afterClose` 调 `onVisibleChange(false,{key:cacheKeyRef.current})`，即上游在 show/close 动画结束生命周期回调并带 active key；`:93-97` ref.close→setValue(null)，`:119-120` mask click→changeActive(null)。本地 Dropdown 是简化受控单菜单（options []string、按索引 OnSelect、无 activeKey/key 模型、无 ref/子菜单），此前没有 onVisibleChange。旧审计未单独登记 Dropdown onVisibleChange 边界。
- 因此本轮映射上游 `onVisibleChange` 的 visible 布尔通知：观察本地受控 open 信号跃迁，而非复刻 Popup afterShow/afterClose 的动画完成时机；本地 callback 在后续布局帧评估，无 info.key/事件，也不提供 activeKey/cacheKey。

### 263.2 实现

- `ant-mobile/float.go:464-468` dropdownConfig 增 `onVisible func(visible bool)`（:467），保留 options/onSelect。`:480-488` 新 `DropdownOnVisibleChange(fn func(visible bool)) DropdownOption`：本地只收 bool，无 info{key}/事件对象；nil 不挂观察。
- `:568-578` 仅 cfg.onVisible 非 nil 时：`last := open.Peek()` 记构建时值；`ui.Effect` 读取 `visible := open.Get()`，若同值 return，否则先 `last = visible` 再调用 `cfg.onVisible(visible)`。初始首跑/同值 Set 不调，true↔false 每次只调一次；锚点切换、外部 open.Set、遮罩点击、选项选中关闭都经同一 open 布尔变化触发。未改 open.Set/遮罩/面板/选项渲染/选择/动画/CSS；nil 无 Effect、默认开合/整图不变。
- 选项点击路径原为 `open.Set(false)` 后同步 `cfg.onSelect(idx)`（`float.go:556-560`）；Effect 在后续布局帧评估，因此本地的实际顺序为同步 DropdownOnSelect → 下帧 visible:false（本测试事件序列验证）。遮罩点击路径 `MaskOnClick(func(){open.Set(false)})`（`float.go:525`）仅改 open，不调用 OnSelect；外部 Set 亦不调 OnSelect。Popover 的 OnClose 不适用于 Dropdown 此路径。
- 示例 `samples/mobile/demos_extra.go:1302` 原 DropdownOnSelect 闭包结束行尾追加 `DropdownOnVisibleChange(nil)`（同一调用，无新增默认行为/视觉变化）。

### 263.3 实测与验证

- 新正式测试 `ant-mobile/uiux_dropdown_visible_change_test.go:11 TestUIUXMobileDropdownOnVisibleChange`：Light390×300、Column 内 Dropdown open初始false、锚点 Button「筛选」(OnClick toggle open)、Options「全部」「进行中」、OnSelect 记 chosen/events、OnVisibleChange append seen bool/events；另有初始 open=true 的选中关闭 Tester 与 nil Tester。
- 初始关闭 Framex2：seen/events 空、chosen=-1、无「进行中」。Click 筛选→open=true、seen=[true]、events=[visible:true]、HasText 进行中。外部 `open.Set(false)`+Frame×2→open=false、seen=[true,false]、events=[visible:true,visible:false]、chosen=-1（未选择）。再次 Click 筛选（已关闭）→open=true、seen=[true,false,true]。
- Click 进行中→open=false、chosen=1、seen=[true,false,true,false]、events=[visible:true,visible:false,visible:true,select:1,visible:false]（确认 OnSelect 先、visible:false 后）。再 Click 筛选→open=true、seen追加true；`tt.ClickAt(Point{360,280})` 点遮罩外区→open=false、chosen仍1、seen=[true,false,true,false,true,false]（遮罩关闭回调 false，不改选择）。
- 外部 `open.Set(true)`+Frame×2→seen 追加true、chosen仍1；外部 `Set(false)`→追加false、chosen仍1；同值 false Set 不追加。
- 初始 open=true Tester Framex2：seen2 空、chosen2=-1、HasText 进行中；Click 进行中→open=false、chosen2=1、seen2=[false]、events2=[select,visible]。
- nil Tester：plain 与 DropdownOnVisibleChange(nil) 初始整图像素 bytes.Equal；Click 筛选→nilOpen=true、HasText 进行中；Click 全部→nilOpen=false、nilChosen=0、菜单消失（默认开合/选择正常、无 panic）。
- 测试调整记录：Dropdown 打开时全屏遮罩会挡住按标签 `Click("筛选")` 与 `Click("外部区域")`（Tester 报 other element covers）；因此关闭路径改用外部 `open.Set(false)` 与坐标 `ClickAt` 遮罩，不表示实现 bug。新测单独 PASS `0.04s`（包 `1.113s`）；Dropdown 回归中新测 `0.01s`、包 `0.384s` 全过；samples/mobile `2.167s`、完整 ant-mobile `23.542s` 全过；gofmt、`git diff --check`、vet、internal check、golangci-lint 0 issues；apidiff 完整日志 133 行仅 Compatible changes（本轮新增 `DropdownOnVisibleChange: added`，另含前轮未入基线项）、无 Incompatible；docsite `9.070s` PASS；golden 桌面1556/移动16 不变、无 r255 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant26.712s、ant-mobile47.555s、samples53.533s、samples/mobile5.823s、docs/tutorial62.826s、habit-mobile12.845s、gallery8.987s、gallery-mobile3.339s、tools/docsite17.972s，其它包均ok）；第二次最终全仓全绿（ant27.438s、ant-mobile46.216s、samples48.549s、samples/mobile5.164s、docs/tutorial60.716s、habit-mobile17.247s、gallery8.939s、gallery-mobile3.065s、tools/docsite22.728s，其它包均ok）。

### 263.4 边界

- 只新增 `DropdownOnVisibleChange(func(visible bool))` 一个 Option：无 info{key}/activeKey/defaultActiveKey/触发来源/事件对象/DOM 焦点，无 ref.close/show、closeOnMaskClick/closeOnClickAway/onChange 等上游 Dropdown props；本地仍是简化单菜单，无 key 缓存、多 Dropdown.Item 导航/子菜单。上游是在 Popup afterShow/afterClose（动画后）触发且带 cacheKey；本地是 open 信号布尔跃迁后的后续布局帧触发，不等待 slide 入场/退场动画结束、无 key。nil 不挂 Effect。本 Option 仅对 Dropdown 有效，不改变 Popover/PopoverMenu。
- 观察 open：初始值不调、同值不调、所有布尔跃迁含锚点打开/外部 Set/遮罩/选中关闭都调；Effect 非同步，外部 Set 后需 Frame；一帧内多次 Set 可能只见最终值/漏中间跃迁（未专测）；回调内再次 Set 重入/链式/抛错、多个 Option 后传覆盖/nil 后恢复、动态 Option/重建/多 Dropdown 共享 open 未测。打开状态下按标签点击锚点/外部区域会被遮罩覆盖而 Tester 不可达（已改用外部 Set 与 ClickAt 遮罩测试）；实际点击锚点 toggle 关闭（被遮罩挡住）未作为独立路径测；遮罩关闭走坐标外区，不测其它坐标/边缘/遮罩外组件命中。
- 未单独测 Dropdown 打开/关闭滑入滑出动画中间帧、关闭动画完成后的回调时机（本地回调早于 after 动画）、Esc/键盘关闭/焦点/Tab/读屏、点击菜单项 disabled/标签重复/空 options/单 options/长列表滚动/多列/子菜单、锚点本身 disabled/加载、点击菜单内空白不关闭、快速连点和取消。
- 未测 Dark/Compact/HighContrast/自定义主题、RTL/RM/DPR、真实窗口/触摸/键盘、不同窗口/窄宽/超高/多 Dropdown 重叠、Form/Dialog/Overlay/滚动容器。测试仅 Light390×300、初始 false（普通）+ 初始 true（选中关闭）、Options 全部/进行中、锚点筛选/遮罩坐标(360,280)、nil 初始整图对照；无新截图/golden。旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView其它项、其它未移植API等）保留，整体 goal active。

## 264. Round 256：ant-mobile Cascader 补齐 onTabsChange（新 Option CascadeOnTabsChange(func(index int))；对应上游 Cascader/CascaderView onTabsChange；本地只收零起索引、无事件对象；观察 Cascader/CascaderViewWith 的 activeTab，初始/同值不调；点击页签、选中/取消后自动跳至最深可见层、首层外部变化引发索引变化时触发；OnChange 同步先于下帧 tabsChange；滚轮形态 CascadePicker/CascadePickerViewWith 无页签不触发；nil 不挂 Effect）（2026-12-28，goal round 256）

### 264.1 对照、真实发现

- antd-mobile 5.43.0 `cascader/cascader.d.ts:27` 与 `cascader-view/cascader-view.d.ts:27` 都有 `onTabsChange?: (index: number) => void`（零起页签 index）；`cascader-view/cascader-view.js:34` 以 `useState(0)` 建 tabActiveIndex，`:59-62` 用 `useUpdateEffect(...,[tabActiveIndex])` 调 `props.onTabsChange(tabActiveIndex)`（跳过初次 mount），`:63-65` 在 value/levels 变化后 `setTabActiveIndex(levels.length - 1)` 自动跳到最深可见层，`:66-71` 在 index 超出 levels 最大时钳回最大，`:83-88` Tabs onChange `setTabActiveIndex(parseInt(key))`（用户点页签也变 index 并触发回调）；`:72-78` 选项选择截断/改写 value 后由上述 effect 自动跳转。因此上游 onTabsChange 在有效 tabActiveIndex 变化后调用，初始不调、同值不调，用户点 Tab 与选择/清空导致自动跳层都覆盖，动画/渲染后触发。
- 本地 Cascader/CascaderViewWith 列表视图有内部 activeTab 信号（`cascade.go:448` 初始 `lenOfLevels(st)-1`；`:472` 顶层改变重置更深层后设最深；`:545` 点击页签设 depth；`:633` 选中/取消后设最深；`:635` 同步 onChange），此前没有 onTabsChange；旧审计未单独登记该边界。滚轮形态 CascadePicker/CascadePickerViewWith 没有 Tabs，不走该 activeTab。

### 264.2 实现

- `ant-mobile/cascade.go:33-43` cascadeConfig 增 `onTabsChange func(index int)`（:36），保留 onSelect/onChange 等。`:56-65` 新 `CascadeOnTabsChange(fn func(index int)) CascadeOption`：对应 Cascader/CascaderView onTabsChange，本地只收零起 int、无事件对象；nil 不挂观察；不改选择/Tab/回调或其它 Option。
- `:448-459` 在创建 activeTab 后，仅 `cfg != nil && cfg.onTabsChange != nil` 时：`last := activeTab.Peek()` 记初始有效索引；`ui.Effect` 读取 `idx := activeTab.Get()`，若 idx==last return，否则先 last=idx 再 `cfg.onTabsChange(idx)`。Effect 首跑初始索引不调、同值 Set 不调、true 索引变化每次只调一次；点击页签（:545）同步改 activeTab；选项选中/取消（selectAt）后 :633 改 activeTab 由下帧 Effect 回调；首层 Watch（:461 起）重设更深层并 activeTab.Set（:472）也可触发。未改 activeTab 信号写入/渲染/Tab/列表/选择/CascadeOnChange/CascadeOnSelect/滚轮形态。
- 选项点击路径先 selectAt → activeTab.Set(len-1) (:633) → 同步 cfg.onChange(st.path()) (:635)；Effect 后续布局帧评估，因此实际顺序为同步 OnChange → 下帧 tabsChange（本测试事件序列验证）。点页签只改 activeTab、不调用 OnChange。滚轮形态的 View/Picker 不经过列表视图 activeTab 的 Effect，故传本 Option 也不触发（测试验证 CascadePickerViewWith 顶层 Set 无回调）。
- 示例 `samples/mobile/demos_extra.go:760` 原 Cascader 的 CascadeOnSelect 闭包结束行尾追加 `CascadeOnTabsChange(nil)`（同一调用，无默认行为/视觉变化，覆盖导出）。

### 264.3 实测与验证

- 新正式测试 `ant-mobile/uiux_cascade_tabs_change_test.go:12 TestUIUXMobileCascadeOnTabsChange`：Light390×300、三列地区数据（浙江→杭州→西湖/滨江、宁波→海曙；江苏→南京→玄武/鼓楼、苏州→姑苏）、top 初始0、CascadeAriaLabels 省份/城市/区县、CascadeOnChange record events `change:path`、CascadeOnTabsChange record seen index及events `tabs:N`；另 nil Tester与滚轮 CascadePickerViewWith Tester。
- 初始 Framex2：seen/events 空，RoleTab「城市 请选择」Selected（初始最深可见层 index1）。Click「杭州」（active1 选项）→下一帧 seen=[2]、events=[change:浙江/杭州,tabs:2]（OnChange 先、自动跳到区县页签），RoleTab「区县 请选择」Selected。
- Click「城市 杭州」页签→seen=[2,1]、events 追加 tabs:1（无 change）；RoleTab「城市 杭州」Selected。Click「宁波」→seen=[2,1,2]、events=[change:浙江/杭州,tabs:2,tabs:1,change:浙江/宁波,tabs:2]（OnChange 先、自动跳区县）。Click「省份 浙江」页签→seen=[2,1,2,0]；Click「江苏」→seen=[2,1,2,0,1]、events 末尾 change:江苏,tabs:1（自动跳回城市）。
- 再 Click「省份 江苏」→调用一次（seen 加0）；再次 Click 已激活同值「省份 江苏」→seen 不增（同值不重复）。
- nil Tester：Click「杭州」后默认自动跳到「区县 请选择」Selected（nil 不阻断默认页签自动切换、无 panic）。滚轮 Tester：初始与 wheelTop.Set(1)+Frame×2 后 wheelCalls 仍0（CascadePickerViewWith 无页签不触发）。
- 新测单独 PASS `0.02s`（包 `0.957s`）；Cascade 回归中新测 `0.01s`、包 `0.576s` 全过；samples/mobile `1.895s`、完整 ant-mobile `23.690s` 全过；gofmt、`git diff --check`、vet、internal check、golangci-lint 0 issues；apidiff 完整日志 134 行仅 Compatible changes（本轮新增 `CascadeOnTabsChange: added`，另含前轮未入基线项）、无 Incompatible；docsite `10.496s` PASS；golden 桌面1556/移动16 不变、无 r256 探针。第一次最终全仓 `go test ./... -count=1 -timeout 300s` 全绿（ant23.541s、ant-mobile46.602s、samples56.478s、samples/mobile5.121s、docs/tutorial68.583s、habit-mobile13.774s、gallery7.811s、gallery-mobile2.727s、tools/docsite20.814s，其它包均ok）；第二次最终全仓全绿（ant26.924s、ant-mobile46.635s、samples50.622s、samples/mobile9.600s、docs/tutorial57.188s、habit-mobile14.912s、gallery9.412s、gallery-mobile2.594s、tools/docsite18.967s，其它包均ok）。

### 264.4 边界

- 只新增 `CascadeOnTabsChange(func(index int))` 一个 Option：无事件对象/info/触发源/动画回调，无 activeKey/defaultActiveKey 外部受控 Tabs/独立 Tab 配置或其它上游 Cascader props；本地只映射内部 activeTab 零起数字索引。没有新增 tab 可点击性/键盘/读屏或布局样式；不改变已存在的 Tab 选择/自动跳转行为。
- 仅观察 activeTab 信号有效索引变化，初始与同值不调；选项选择/取消后自动跳转只有在最深可见层索引真的变化时才回调（若 activeTab 仍是同一数值，即使 OnChange 已触发也不调用；本测试中选中已处于最深层的状态未单独测）；清空/取消选择后的自动跳层未单独测试；首层外部 signal.Set 由既有 Watch 重置 deeper/activeTab (:461-472) 后也应观察，但本轮未专测；CascadeOnChange/CascadeOnSelect 的其余路径与顺序仅测试 OnChange 先于 tabsChange（一次/自动跳），OnSelect 与 tabsChange 的同帧/all 顺序未测。
- Effect 在后续布局帧评估，非同步；连续多次 activeTab 改动在一帧内是否合并/漏中间索引未测；回调内再改信号/重入/链式/抛错、多个 Option 后传覆盖/清空恢复、动态 Option/重建/多 view 共享 activeTab 未测。nil 仅验证默认自动跳转不受阻，未做整图像素对照。
- 仅测 `CascaderViewWith`（非弹层 `Cascader`，虽然公用列表 view）；滚轮 `CascadePickerViewWith` 测顶层 Set 不触发，未单独测 `CascadePicker` 弹层/`CascadePickerView`/loading 等形态传 Option 的行为（预期无页签不触发，仅代码推断/部分测试）；未测 CascadeLoading(true) 时 Tabs 点击、加载骨架与回调组合，及 disabled option 路径。
- 测试仅 Light390×300、三列地区树 data、top初始0、AriaLabels 省份/城市/区县、点击页签/选项、top Set(1) 滚轮；未测 Dark/Compact/HighContrast/自定义主题、RTL/ReduceMotion/DPR、真实窗口/触摸/键盘 Tab 键/焦点/读屏、窄宽/溢出、long labels/空 children/动态数据、不同 top初始值、CascadeOnSelect 存在时顺序。无新截图/golden；旧 backlog（Tooltip离开延迟、Notification共享容器600+200ms、TextInput长值滚动、caret blink/其它动画、ImageViewer/PageView其它项、其它未移植API等）保留，整体 goal active。

## 265. Round 257：ant-mobile TextArea 行数真正生效、AutoSize 与 ReadOnly（2026-12-28，goal round 257）

### 265.1 触发、对照与真实发现

- 本轮并行只读审查 `audit-mobile-props`（报告 `.audit/r257/audit-mobile-props.md`）逐项对照 antd-mobile 5.43.0 d.ts/JS 时发现：现有 `TextAreaRows` **实际没有生效**。上游 `es/components/text-area/text-area.js:10-15` 的 defaultProps 为 `rows: 2, autoSize: false, showCount: false`；`:54-74` 的 autoSize 将隐藏 textarea 的 scrollHeight 写回高度并按 `minRows/maxRows` 夹取；`:114-117` 把 `rows` 传给原生 textarea；`text-area.css:20-37` 为 `line-height:1.5; min-height:1.5em; padding:0`（字号 `--adm-font-size-9`=17px，故一行 25.5px）。
- 本地 `ant-mobile/input.go:319-320,376-378` 原来把 `TextAreaRows(n)` 存为“最小行数”，再调用 `field.Lines(cfg.rows, 0)`。MyGo beta.14 `ui/textarea.go:72-89` 明确：**max<=0 会把 min/max 一并清成 0**；`ui/textedit.go:610-638` 在 `ed.lines[1] <= 0` 时按“至少三个段落”的高返回 `lh * max(段落数, 3)`。因此默认、`TextAreaRows(2/3/4)` 实测全为 76.5px（3 行）；空值、预填 5 行或键入后都是 76.5px，`rows` 选项没有可观察效果。同时 `textAreaConfig` 没有 autoSize 与 readOnly 入口；空值占位/计数器布局虽正常，默认高度却比上游 51px 多 25.5px，长备注固定 2 行/上限 4 行都做不到。
- 修正口径：`TextAreaRows(n)` 与上游 `rows` 对齐为**固定行数**（默认 2，超出内容在输入区内部滚动）；新增 `TextAreaAutoSize(minRows, maxRows)` 对应上游 `autoSize` 的 `{minRows,maxRows}`/布尔形态（`minRows<=0` 回落 `TextAreaRows`，`maxRows<=0` 不设行高上限，`maxRows<minRows` 按 minRows）；新增 `TextAreaReadOnly(b)` 映射 MyGo 已有的 `TextAreaElement.ReadOnly`，只读仍可聚焦/选择/复制/滚动、不淡化不换色。

### 265.2 实现

- `ant-mobile/input.go:270-282` 的 `textAreaConfig` 增 `autoSize/minRows/maxRows/readOnly`；`:373-375` 在任何 option 之后把 `rows<=0` 归一为 2（默认构造已为 2）。
- `:405-427`：AutoSize 计算 `lo/hi`（`lo`: minRows→rows→2；`hi`: maxRows→`textAreaAutoMaxRows=10000` 安全上界，MyGo 的 `Lines(max<=0)` 是关闭自动增高、不是不限高度，故不能直接传 0 表示上游的无上限；`hi<lo` 取 lo），调用 `field.Lines(lo, hi)`；普通路径改为 `field.Lines(cfg.rows, cfg.rows)`，把固定行数同时给上下界，避免再次落入“至少 3 段”的无界分支。达到 hi 后 MyGo 在输入区内部滚动。
- `:428-430`：仅 `readOnly=true` 时 `field.ReadOnly(true)`；disabled 仍沿用原分支（`Disabled(true).DimDisabled(false)` + `text Weak`），ReadOnly+Disabled 可共存；不改 maxLen/showCount/placeholder/OnChange/OnFocus/OnBlur/OnEnter/Form 作用域/样式。
- 示例 `samples/mobile/demos_official.go::TextAreaOfficial` 在同一调用追加 `TextAreaAutoSize(4, 4)` 与 `TextAreaReadOnly(false)` 以覆盖导出 API 且不增加示例数；原 `TextAreaRows(4)` 现真实渲染为 4 行（旧实现误渲染 3 行）。该页不在移动端 16 张固定 golden 中；桌面 1556 张不受影响。
- 新增导出（兼容新增，`api/ant-mobile.txt` 已用固定 apidiff 重生）：`TextAreaAutoSize(minRows, maxRows int) TextAreaOption`、`TextAreaReadOnly(b bool) TextAreaOption`；`TextAreaRows` godoc 改为固定行数并说明与 AutoSize 的优先级。

### 265.3 测试与验证

- 新增 `ant-mobile/uiux_textarea_rows_autosize_test.go`：
  - `TestUIUXMobileTextAreaRowsFixed`：Light300×240，`AccessByRole(ui.RoleTextField,"描述")` 量输入区本体；默认/显式 rows2=51、rows3=76.5、rows4=102、rows0 回落=51；预填 5 行+rows2 仍 51；rows4 聚焦后键入“附加”仍 102。
  - `TestUIUXMobileTextAreaAutoSize`：`AutoSize(2,4)` 初值1行=51 → 信号 Set 3行=76.5 → 5行=102（上限）→ 回1行=51；`AutoSize(2,0)` 5行=127.5；`Rows(3)+AutoSize(0,4)`=76.5；`AutoSize(3,2)`=76.5；未启 AutoSize 的固定 rows2 遇5行仍51。
  - `TestUIUXMobileTextAreaReadOnly`：`ReadOnly(false)` 与未传整图逐字节一致；`ReadOnly(true)` 与普通静态整图逐字节一致（不淡化/不换色）；Access 为 ReadOnly/Focusable/非Disabled/Value=abc；Focus→Type("x") 后信号仍 abc、OnChange=0、焦点保持；外部 Set("reset") 后 Value 跟随；ReadOnly+Disabled 为 Disabled/ReadOnly/不可聚焦。
- 定向 `go test ./ant-mobile -run 'TestUIUXMobileTextArea|TestTextArea' -count=1` PASS；`go test ./ant-mobile ./samples/mobile -count=1 -timeout 180s` PASS（ant-mobile 48.869s、samples/mobile 7.307s）；`go test ./tools/docsite -run 'TestDocsStatsUpToDate|TestSamplesCoverExportedAPI'` PASS（14.990s）；重新生成 `api/ant-mobile.txt` 后不带 `-w` 的 apidiff 无输出（无 Incompatible，仅两条兼容新增）。静态门禁见本轮收尾提交记录。

### 265.4 边界

- 只新增 `TextAreaAutoSize` 与 `TextAreaReadOnly` 两个 Option；未新增自定义 `showCount` 渲染函数、`rows`/`autoSize` 的 DOM 属性、原生 `autoComplete/enterKeyHint/inputMode/autoCapitalize/autoCorrect/onPaste`、`onCompositionStart/End` 或 TextAreaRef；未移植 antd-mobile 的 `autoSize` 中“隐藏 textarea 测量”实现，改用 MyGo `Lines(min,max)` 的布局高度，首个布局帧即按信号当前内容量高，测试只验证稳定帧后的高度。
- 固定行数现在是“内容超出内部滚动”，不再像旧实现误渲染 3 行不滚动；`AutoSize` 上限为 10000 行的内部安全上界（MyGo `Lines` 以 max<=0 表示关闭自动增高）；ReadOnly 仅控件语义/外观，不声称验证真实剪贴板复制/选择高亮，也未测 IME/窄宽/长值横向滚动、Dark/HighContrast/自定义主题、RTL/ReduceMotion/DPR、真实窗口/触摸/读屏；测试均 Light 标准档、300 宽，未做新截图/golden。旧 backlog（Notification 共享容器 600ms+200ms、Menu inlineCollapsed、ghost 退场内容子树、ReduceMotion 其它属性、ImageViewer/PageView 翻页、其它 ant-mobile 未移植 API 等）保留，整体 goal 保持 active。

## 266. Round 257 续 1：桌面 Dropdown 悬停进入/离开延迟对齐（2026-12-28，goal round 257）

### 266.1 对照与真实发现

- 桌面动效只读审查 `.audit/r257/audit-desktop-motion.md` §1（antd 6.7.2 `es/dropdown/dropdown.js:40-41` 默认 `mouseEnterDelay=0.15`、`mouseLeaveDelay=0.1`；`@rc-component/trigger@3.10.1 es/index.js:388-423` 的 `hoverToShow/hoverToHide` 分别用进入/离开延迟；进入弹层 `onPopupMouseEnter` 取消待关闭）。
- 本地 `ant/nav.go` 旧实现只有 `leaveDelay=150ms`、没有 enter delay：`onHoverChange` 在 `anchorHover || panelHover` 时直接 `open.Set(true)`，两处都离开后 `c.After(150ms)` 才关。实测（`TestUIUXDropdownHoverDelays` 旧行为探针）：`MoveTo` 后首帧即 `HasText("编辑")==true`（0ms 立即开），离开后约 144ms 才消失；两个默认值都与 antd 相反，且 `DropdownDelay` godoc 把默认写成了 150ms。

### 266.2 实现

- `ant/nav.go:228-235` `dropdownConfig` 分开保存 `enterDelay`/`leaveDelay`，构造默认 `150ms`/`100ms`；`DropdownDelay` 仍只改离开延迟，godoc 改为默认 100ms 并说明进入固定 150ms（未新增 Option/API）。
- `:290-340` 状态机：
  - 进入锚点且菜单未开：`c.After(150ms)` 到点仍 hover 才 `open.Set(true)`；已开或已排程时只取消待关闭/不重复排程；
  - 进入延迟期间离开：`cancelEnter()` 撤销待开，之后不会闪出“幽灵菜单”；
  - 两处都离开且 menu open：保持到 `c.After(100ms)` 后关闭；
  - 进入 panel / 重新进入锚点：取消待关闭；`ui.Watch(open.Get)` 关闭时清 enter/close 两枚定时器与 `panelHover`；`ui.OnCleanup` 清理两枚定时器；
  - 不动 `TriggerClick`（点击立即开合，无 150ms 延迟）、禁用路径、`PopupPanelSlide`、菜单项 hover/颜色 200ms 与键盘/ARIA。
- 示例/API 无改动；静态终态不变，仅截图中 hover 打开类示例因延迟时序同步更新。

### 266.3 测试与基线

- 新增 `ant/uiux_dropdown_hover_delay_test.go`：`TestUIUXDropdownHoverDelays`（Light 440×360，MoveTo 后首次从 0→144ms 才出现，离开后 96ms 才消失）、`TestUIUXDropdownHoverNoGhostOpen`、`TestUIUXDropdownHoverPanelBridge`（100ms 窗口内移入 panel 取消关闭，离开 panel 后 100ms 关闭）、`TestUIUXDropdownHoverCustomDelay`（300ms 保留、0ms 很快关闭、点击触发无进入延迟）全部 PASS。
- `go test ./ant -run 'TestDropdown|TestNav|...Dropdown...'` PASS；`go test ./ant -count=1` PASS（40.222s）。
- 逐示例基线：`samples/testdata/golden/controls/nav-14-*` 4 张（下拉菜单示例；hover 打开截图在新延迟下重拍）按预期更新；其余 1552 张不变。`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（62.793s）。
- 边界：本轮只对齐默认悬停进入/离开时序与 `DropdownDelay` 默认值；未新增可配置进入延迟的 Option，未实现 `mouseLeaveDelay` 对 popup 关闭后指针悬停空隙的更多边界；测试为 Light standard、虚拟时钟帧量化（16ms），未逐帧验证 Dark/Compact/高对比/真实指针抖动/慢速跨缝；`DropdownDelay` 显式 `0` 走 `c.After(0)` 而非同步关闭，64ms 断言内通过。整体 goal 保持 active。

## 267. Round 257 续 2：Tooltip 深色反色与 34px 气泡几何对齐（2026-12-28，goal round 257）

### 267.1 对照与真实发现

- 桌面视觉只读审查 `.audit/r257/audit-desktop-visual.md` §1/§4。antd 6.7.2：Light `colorBgSpotlight = colorTextBase(黑) 85%`（白底合成 #262626=38），Dark `colorBgSpotlight = 黑色提亮 26% = #424242(66)`（暗色仍是暗底，不是亮底）；`colorTextLightSolid` 恒白（`theme/util/alias.js:58`、`tooltip/style/index.js:153-159`）。旧 golden `feedback-15-dark-standard` 实测气泡底 `(220,220,220)`、深字；根因是 `ant/bridge.go` 只写 `TextInverse`→`InverseText`，从未写 `Theme.Inverse`，`internal/popup.go:101-114` 回退到 `t.Text`（暗色 85% 白）与 `t.Background`；同 helper 的 Slider/RangeSlider 值气泡也受影响。
- antd `tooltip/style/index.js:32-43`：`minWidth = radius*2+arrow(16) = 28`、`minHeight = controlHeight = 32`、padding 6px 8px、行高 1.5715（14→22）；旧实现未设 min 且文本行高走 MyGo 默认约 18，单行气泡约 30px 高、短文案不足 28px 宽。

### 267.2 实现

- `ant/preset.go` 增内部 `antdDarkSpotlight=s.Hex("#424242")` 与 `spotlightBg(t)`（Light 返回 `black.Alpha(0.85)`，Dark 返回 `#424242`；颜色真源仍集中 preset/palette，不新增公开 AntToken 字段/API）。
- `ant/bridge.go:31-40`：`th.Inverse = spotlightBg(t)`、`th.InverseText = white`（恒白，`WithTextInverse` 仍可覆盖）；修正注释。
- `ant/overlay.go` Tooltip 气泡 attrs 增 `MinWidth(t.Space(7))`、`MinHeight(t.Space(8))`；文本增 `LineHeight(1.5715)`。未动箭头、maxWidth、zoom-big-fast、反色自定义 `TooltipColor` 亮/暗亮度回退。
- `ant/token.go` TextInverse godoc 更正为 colorTextLightSolid/spotlight 语义；`ant/theme_test.go::TestTextInverseBridge` 更新为验证 Light `Inverse=black.Alpha(0.85)`/Dark `#424242`、零值 InverseText 白、自定义覆盖仍生效。

### 267.3 测试与基线

- 新增 `ant/uiux_tooltip_dark_inverse_test.go`：
  - `TestUIUXTooltipSpotlightInverseColors`（Light/Dark 480×220）：扫描 Tooltip 底色像素数 ≥800（实测 Light 38/Dark 66，旧 31/220 必失败）、气泡内纯白文字 ≥15 px、旧底色像素 ≤20；当前 Light bg 1787、Dark bg 1802，Dark 白字 44 像素。
  - `TestUIUXSliderValueBubbleSpotlightDark`：Dark 悬停前无 #424242，悬停后 ≥150、气泡内白字 ≥5；证实 Slider/RangeSlider 共用 helper 已修复。
  - `TestUIUXTooltipMinSizeAndLineHeight`：极短文案“i”气泡本体（排除窄箭头行）实测宽 28、高 33（34±1，抗锯齿圆角行量化；旧 30 必失败；日志 `bodyRows=33 bodyCols=28`）。
- 静态基线：`feedback-15-*`、`feedback-23-*`、`feedback-27-*`、`theme-06-*` 共 16 张 ×4 主题组合按预期重拍（反色/行高/气泡几何变化）；`TestControlScreenshots` 全 1556 张 PASS（62.793s）。`go test ./ant -count=1` PASS（40.222s）。
- 边界：本轮未对齐 antd `mouseLeaveDelay=100ms`（MyGo `tipState` 离开即 hide，属上游边界，见 §157/§269）；未移植 tooltip 的 dropShadow filter/DOM 传感器自适应边距；`MinHeight/MinWidth` 用 `t.Space` 随紧凑密度缩放（标准 32/28，紧凑 24/21），而行高 1.5715 随字体缩放，故紧凑档非 antd 固定 34；实测为 Light/Dark 标准档、16ms 帧量化，未覆盖 HighContrast/自定义 TooltipColor/多行换行高度逐像素；`TooltipColor` 自定义浅底仍按亮度切深字，不进本轮 scope。整体 goal 保持 active（Slider/RangeSlider 值气泡 Dark 由新测覆盖；未测 HighContrast 等）。

## 268. Round 257 续 3：ant-mobile ImageViewer 入退场整层淡入淡出（2026-12-28，goal round 257）

### 268.1 对照、根因与实现

- 移动端动效只读审查 `.audit/r257/audit-mobile-motion.md` §1 发现并实测：旧 `ui.Show(open, func(){ ui.Overlay(...) })` 同帧建层/内容，MyGo `enters()` 要求父节点上一帧已 laid，Enter 被跳过；退场 `leaveLayer` 只对 layer 根的直接子节点调 Exit，无 Exit 的 Column 被整棵 remove，遮罩 Box 的 Exit 是死代码。旧实测打开首帧 shade=192/终态、`Animating=false`；关闭首帧 shade=765。
- 上游 antd-mobile 5.43.0：`image-viewer/image-viewer.js:18-32,61-68` 整块内容在 `<Mask visible opacity="thick">` 内；`mask/mask.js:46-70` opacity `{precision:.01,mass:1,tension:250,friction:30,clamp:true}`，onRest 后按 destroyOnClose 卸载。
- `ant-mobile/overlay.go` ImageViewer（实现子智能体，记录 `.audit/r257/imageviewer-fix.md`）：照 `popup.go` 两拍生命周期（`alive` 开 Overlay+Modal 层、`shown` 单行 `ui.For` 行、`rows` ghost 计数；`ui.AfterFrame` 在层已 laid 后置 shown）；整层视觉根 `viewer` 带 `overlayBlack(0.75)` + `maskSpring` opacity + `Enter(Opacity 0)`/`Exit(Opacity 0)`，把图片 PageView+Zoomable、页码 RoleStatus、关闭按钮都包在里面；退场 ghost 到 rest 后 OnCleanup 行计数归零再 alive=false 关层/归还焦点。初始 `open=true` 直接终态（对齐 Mask 初值/Popup）；`closeViewer` 增加 `!open.Peek()` 守卫防退场 ghost 重复 OnClose；退场中重开经 AfterFrame+needFocus 重聚焦关闭按钮。保留单击 250ms 延迟、双击缩放、Esc、关闭按钮、翻页/缩放、OnIndexChange、焦点循环/读屏语义。
- Lead 集成修正：`samples/mobile/official_pages_test.go` 的轻点关闭场景在断言 OnClose 后再 `settle(tt)` 等待 spring ghost 卸载，再验证页面按钮可重新点击（旧实现首帧即卸载，新实现正确淡出需要等待；不改变关闭回调/延迟语义）。

### 268.2 测试与验证

- 新增 `ant-mobile/uiux_imageviewer_motion_test.go`：`TestUIUXMobileImageViewerMotion`（Light390×300 白底 base=765；打开 shade first=750→mid=270→final=192，13 帧单调变暗，首帧 Animating/FrameRequested=true；关闭 246→50ms=462→100ms=624，ghost 文本像素 133/133/123，重复 Esc 仍 OnClose=1，rest 后 shade=765、无残留、焦点回打开按钮）；`TestUIUXMobileImageViewerReopenDuringExit`（退场 50ms 重开稳定、关闭计数不增、再次关闭完整卸载）。旧实现独立 worktree 跑新测试两处失败（无入场/无退场）。
- 定向 `go test ./ant-mobile -run 'ImageViewer|Image'` PASS；新测 `-count=5` PASS；完整 `go test ./ant-mobile -count=1` 由子智能体/Lead 多次通过；`samples/mobile` ImageViewer 官方示例交互补齐 `settle` 后 PASS。
- 无公共 API/移动端 16 张 golden 变化；`docs/design/16-mobile.md` 旧“ImageViewer 75% 遮罩从 0 淡入”一句更正为“整层（遮罩+图片/页码/关闭）一起淡入淡出（Round257 两拍生命周期生效）”。
- 边界：初始 open=true 不播入场（上游同语义）；首帧 Enter opacity=0 时整层不可命中（真实 16ms 内不会点击，新测按帧推进）；`maskSpring` 未 clamp（8bit 过冲不可见）；单击空白/图片仍走 250ms 延迟关闭，未另加 Mask OnClick；不测 Dark/Compact/HighContrast/RTL/ReduceMotion/真实触摸、翻页过冲/PageView spring 与 40vh 图高以外的其它项；整体 goal 保持 active。

## 269. Round 257 续 4：ant-mobile 视觉审查 P1/P2（Dialog/Toast 限高滚动、Checkbox 半选边框）与集成修正（2026-12-28，goal round 257）

### 269.1 对照与实现

- 移动端视觉只读审查 `.audit/r257/audit-mobile-visual.md` 前三项：
  1. **Dialog 长正文/图片限高滚动（P1）**：上游 `dialog.css:8-20,41-45` body/content `max-height:70vh; overflow-y:auto`、图片容器 `40vh`。`ant-mobile/dialog.go`：正文/body 区 `MaxHeight(windowHeight*0.7)`（reactive，fallback 600）+ `Overflow(Clip)`，实际正文滚动区 `Grow(1)/Shrink(1)/MinHeight(0)/Overflow(Scroll)`，标题/header/图片/footer `Shrink(0)`；图片高宽限 `40vh`（fallback 240）；按钮保持在窗口内可点。实测 390×500 body `Y=75 H=350`、按钮 `Y=390 H=25` 底 415≤500、滚动前正文 bottom 1010→滚到底 359.5；390×844 body H=590.8；600 高图可见区 H=200。
  2. **Checkbox checked+indeterminate（P2）**：上游 `checkbox.js:74` checked 类名仅 `checked && !indeterminate`，css 指示半选时外框保持 Light。`ant-mobile/checkbox.go` 半选分支固定 `BorderColor(tok.Light)`（不再随 checked 用 Primary）；实测混合态边框与纯 indeterminate 均 `{205,205,205}`（Light 204 的 1px 抗锯齿），内部半选圆仍 Primary `{22,119,255}`；checked-only 仍 Primary，unchecked 仍 Light。
  3. **Toast 长内容 70% 限高 + 滚动 + 多行左对齐（P2）**：上游 `toast.css:15-17,26` 卡片 `max-height:70%; overflow:auto`、块居中行内左对齐。`ant-mobile/toast.go` 卡片 `MaxHeight(sizeReader*0.7)`（fallback 420），长内容可滚动；去掉 Title/Description `TextAlign(Center)` 保留块居中。实测 390×500 卡片 `X=93 Y=75 W=204 H=350`（像素 75..424），滚到底文本 bottom 413、墨迹底 409、卡片底 425；390×844 H=590.8；短提示仍 X160.5 Y226.75 W69 H46.5 居中；多行左右墨迹首 x=105/106（差1）对齐。
- **Lead 集成修正（关键）**：去掉卡片 `IgnoreInput(true)` 后，短 Toast 即使没溢出也因 `Overflow(Scroll)` 吞掉页面滚轮，导致 `habit-mobile` 排序后 `scrollHabitTop` 滚不回顶部、「新建主题」离开视口（全仓首跑暴露）。修复为 `toastMaxHeight` 计算 + `overflow` 信号：默认 `maskClickable=true` 卡片先 `IgnoreInput(func() bool { return !overflow.Get() })`；`ui.Watch` 以实测 `root.Size().Get().Height >= 70%上限-0.5` 判定溢出，仅溢出时动态切 `Overflow(Scroll)` 并接管输入。短提示保持穿透（点击/滚轮都透传，读屏仍 RoleStatus），长文案仍可滚动。
- 新增 `TestUIUXMobileRound257ToastShortDoesNotStealWheel` 锁定上述回归（390×500 滚动页 + 居中短 Toast；`tt.Scroll` at (195,250) 后 scrollY 增加、Toast 仍在文本树）。`TestToastMaskClickablePassesPointer`、`TestToastSpringFade`、长 Toast 几何/滚动测试全部保持 PASS；`TestHabitCustomThemeEditAndSortUI` 恢复 PASS。
- 无新增公共 API，移动端 16 张 golden 不变（短 Dialog/Checkbox golden 逐字节通过）。新增回归文件 `ant-mobile/uiux_mobile_visual_round257_test.go`（`TestUIUXMobileRound257*`，含 DialogLongContentBounds、DialogTallImageBounds、CheckboxMixedBorder、ToastLongContentBounds、ToastShortStaysCentered、ToastMultilineLeftAligned，及 Lead 的 ToastShortDoesNotStealWheel）。

### 269.2 验证与边界

- 子智能体：7 个 Round257 测试 PASS；`go test ./ant-mobile -run 'Round257|Dialog|Checkbox|Toast|Modal'` PASS；完整 `go test ./ant-mobile` PASS（54.189s）；`go run ./internal/check` 通过；`go vet ./ant-mobile` 无输出。
- Lead 集成后复测：`TestHabitCustomThemeEditAndSortUI` PASS、`samples/mobile` ImageViewer 子测 PASS、Toast 相关测试 PASS；最终全仓结果见 §271。
- 边界：Dialog 只纵向滚动（上游 `overflow-y:auto`），未处理横向超宽；fallback 高度为 Dialog 600 / 图片 240 / Toast 420，正常窗口用 reactive 高度；Toast 溢出判定以 `root.Size().Get().Height` 达到 70% 上限-0.5 近似（内容恰好贴近上限的情况，短文案可能临界；以单测 Light 390/500、844 覆盖，未测极端缩放/旋转）；短 Toast 可穿透点击/滚轮（沿用既有本地取舍，上游 DOM 卡片实际会拦指针，但 habit/旧回归要求穿透）；图片/长文/多行只测 Light 标准档，未测 Dark/Compact/HighContrast/RTL/ReduceMotion/真实读屏/触摸/键盘。整体 goal 保持 active。

## 270. Round 257 并行只读审查索引与下一轮候选

- 本轮 5 个只读审查子智能体报告（均 `.audit/r257/`，gitignored）：
  - `audit-desktop-motion.md`：已关闭 Dropdown 延迟（§266）；保留 Button 动态 loading 过渡（需信号 API）、Tree 子树展开高度（需 MyGo TreeBase 能力）、Tooltip 离开 100ms（上游 tipState）、Popover hover 生命周期、ContextMenu 面板 slide/条目过渡；**更正旧 backlog：TextInput 长值横向滚动实测已可用（Home→End 墨迹 0→187、caret x 36→263），旧“长值滚动未做”记录过期，撤销该边界，仅保留 caret blink 530ms/30s 为 MyGo 既有行为；Notification 共享容器 600ms+200ms 只影响列表总高、卡片 300ms 位移已对齐，收益低不立项**。
  - `audit-desktop-visual.md`：已关闭 Tooltip 深色反色与几何（§267）；保留 P2 Steps 480 窄宽副标题被下一步图标遮挡/截断（`ant/steps.go:572-581,748` 的 NoShrink/子容器无 MinWidth）；P2 浮层面板仅 antd `boxShadowSecondary` 三层之一且多 1px 边（`internal/popup.go:35-37,60-62`、FloatButton 同款；Go `style.Shadow` 支持多层、亮色可补，Dark 全透明为已登记方角阴影取舍）；未发现新 P0/P1（除已修 P1）。
  - `audit-mobile-motion.md`：已关闭 ImageViewer 入退场（§268）；保留 P2 Popup 家族遮罩打开不淡入（`popup.go:192-200` 只有 Exit；补 Enter 需改“打开即点遮罩”测试时序）、Toast 同 key 替换 ghost 与新卡重叠（需自建 Toast 宿主）、VirtualInput 长值光标画到框外/空值聚焦无光标（`experimental.go:496-613`）、ImageViewer/Swiper PageView 用 `ui.Snappy` 过冲 2.44px、Swiper 自动播放在拖动时不暂停。
  - `audit-mobile-visual.md`：已关闭三项（§269）；保留 P3 Gallery Swiper 首屏活跃点与 Accent 背景同色（示例显式 `SwiperIndicatorWhite(false)`）、Toast 多行左对齐已随 §269 修复（旧仅记录，现关闭）；未发现其它新 P0/P1。
  - `audit-mobile-props.md`：top 未移植 API 为 Form 字段体系/rules/validate、DatePicker min/max/precision/filter/tillNow/renderLabel、List.Item 富内容（children/description/extra 节点化、clickable、arrow=false）、Picker 实时 onSelect/独立 onConfirm/onCancel/按钮文案、Tabs 面板保活 forceRender/destroyOnClose 与富标题、TextArea autoSize/readOnly/rows（§265 已关闭大部分、仍留 showCount 函数式等）、Input/TextArea 软键盘属性、Switch 异步 beforeChange/onChange loading；报告确认 antd-mobile 5.43.0 无 Tooltip 导出（最接近 Popover）。
- 上述未关闭项留作下一轮（按用户“每个控件”的完整目标继续，整体 goal 仍 active，不提前标 complete）。

## 271. Round 257 最终验证（2026-12-28）

- `go test ./... -count=1 -timeout 360s`：**全部通过**。关键耗时：ant 34.629s、ant-mobile 60.484s、samples 57.458s、docs/tutorial 54.059s、tools/docsite 24.600s、gallery 5.664s、gallery-mobile 3.193s、habit-mobile 11.506s、samples/mobile 5.014s；其余包均 ok。
- 桌面逐示例截图 1556 张：`samples` 全过；本轮预期更新 20 张（Tooltip 反色/几何 16 张：feedback-15/23/27、theme-06 ×4 主题；Dropdown 悬停延迟 4 张：nav-14 ×4 主题），其余 1536 张不变。移动端 16 张固定 golden 未变（ant-mobile 全过）。
- `gofmt -l ant ant-mobile internal samples gallery tools`：空；`go vet ./...`：无输出；`go run ./internal/check`：通过（样式铁律/Locale/模块路径/MyGo 版本）；`git diff --check`：无输出；`golangci-lint run ./...`：**0 issues**（修掉 `uiux_textarea_rows_autosize_test.go` 一处未检查 `tt.Focus` errcheck）。
- `go test ./tools/docsite -run 'TestDocsStatsUpToDate|TestSamplesCoverExportedAPI'`：通过（全量 tools/docsite 亦通过）；构造数/控件页/示例/基线总数不变，仅新增 2 个 ant-mobile Option：`TextAreaAutoSize`、`TextAreaReadOnly`，`api/ant-mobile.txt` 已重生且不带 `-w` 的 apidiff 无输出；`api/ant.txt` 无本轮导出变更（apidiff 仅报历史已兼容的 4 个 NumberInput 选项新增项，无 Incompatible）；`api/internal.txt` 未动。
- 集成期间修复的两处回归（均已保留为正式回归）：(1) Toast 取消 IgnoreInput 后短提示截获滚轮，`TestHabitCustomThemeEditAndSortUI` 失败 → `toast.go` 按 70% 溢出动态接管输入，新增 `TestUIUXMobileRound257ToastShortDoesNotStealWheel`；(2) ImageViewer 淡出 ghost 仍在屏时旧测试 320ms 后就点击背景按钮 → `official_pages_test.go` 增加 `settle(tt)` 等待退场完成后再验证页面按钮可点。
- 子智能体与 Lead 分工：`audit-{desktop-motion,desktop-visual,mobile-motion,mobile-visual,mobile-props}` 只读报告；`fix-mobile-imageviewer-motion`（§268）、`fix-mobile-visual-audit`（§269）在互不重叠文件实现；Lead 完成 TextArea（§265）、Dropdown（§266）、Tooltip（§267）、Toast 溢出穿透修正、文档/基线与最终门禁。所有子智能体已 inactive，无临时测试/探针残留（`.audit/r257/` 报告与旧 nav 对照图仅本地 gitignored）。

## 272. Round 258 续 1：桌面 Steps 窄宽副标题折行与不遮挡（2026-12-28，goal round 2）

### 272.1 对照、根因与实现

- 承接 `.audit/r257/audit-desktop-visual.md` §2：480 宽「基本用法」中第 2 步副标题「剩余 00:00:08」`NoShrink(true)` 撑出自身列，被第 3 步图标压住/截断（旧实测副标题文字框右缘 355.1，第3步图标左缘 326，重叠 29.1；墨迹最右 325 距图标 1px）。antd 6.7.2 `steps/style/index.js:55-69` 的 title/subtitle `wordBreak: break-word`、`horizontal.js` 的 item `flex:1 1 auto`、`label-placement.js:60-75` 的 section flex1/minWidth0。
- `ant/steps.go` 横向布局按 antd wrapper/section 重构：非末项 `Grow(1)+Basis(Auto)`（末项内容宽）、item 行 = 图标 + section；section `Grow(1)+MinWidth(0)`；header `MinHeight(iconSize)+Align(Center)`；标题/副标题/详情 `MinWidth(0)+BreakAll(true)` 且去掉 `NoShrink`；标题+副标题放 `Wrap(true)` 的 textRow，空间不足时副标题折到下一行；rail `AlignSelf(Start)+MarginTop(iconSize/2-LineWidth/2)` 固定图标中线，head gap 8 + rail margin start 8 保持 antd 16。`titleBelow`/dot/vertical 路径、状态色/字体/点击/ARIA/键盘/300ms 动效未动。
- 旧行为反证：480 default 旧文字框 x=267..355.1、图标左缘 326（重叠 29.1）；新文字框 x=192.57..280.71、墨迹最右 280、图标3左缘 343.43（留白 62.7px），副标题完整单行折到标题下一行；新 480 outlined-small 留白 72.6px；480 第3步前 16px 项间距 0 非背景像素（旧 98 像素）。
- 900 宽：新文字框 x=445.93..534.07、图标3左缘 746（留白 211.9px），标题 y=20.8/副标题 y=21.0 同行单行；图标2 x=349.93、图标3 x=746.0；rail y=32 x=550..729（180px，距 icon3 16px）；outlined-small 同样留白 223.9px。因按内容分配弹性，900 宽下第 2 步图标由旧 x≈381 移至 x≈349.9，末项/rail 终点不变，单行与对齐保持。

### 272.2 测试、基线与边界

- 新增 `ant/uiux_steps_narrow_test.go`（480×360/900×360，default + outlined-small 的 Light 回归，以及 480 折行后的点击/键盘/ARIA）；旧实现临时恢复后新测试失败（文字框 355.1 vs 图标 326 等），修复版 `go test ./ant -run 'Step'` PASS、`TestUIUXStepsNarrow*` PASS；全 `go test ./ant` 通过（见 §277）。
- 逐示例 golden：实际仅 `nav-10-*` 4 张变化（Steps 默认水平 3 步示例）；`nav-23` vertical、`nav-27` dot、`nav-29` StepsTitleVertical 等保持。480 下第1/3步详情因列变窄折成两行（完整可读），900 宽不变；`BreakAll(true)` 对应 antd `word-break: break-word`，极窄/超长不可断词按字符折行。未改 vertical/titleBelow/dot 代码；未测 Dark/紧凑之外的自定义字号/RTL/真实读屏。整体 goal active。

## 273. Round 258 续 2：浮层面板三层阴影与边框精致度（2026-12-28，goal round 2）

### 273.1 对照与实现

- 承接 `.audit/r257/audit-desktop-visual.md` §3：antd 6.7.2 `boxShadowSecondary` 三层 `0 6px 16px 0 rgba(0,0,0,.08), 0 3px 6px -4px rgba(0,0,0,.12), 0 9px 28px 8px rgba(0,0,0,.05)`；Select/Dropdown/Popover/Popconfirm 面板无 border。旧实现单层 `0 6px 16px rgba(0,0,0,.08)` + 1px `#d9d9d9` 边框，底边约 20px 回白。
- `internal/metrics.go` 新增 `PanelShadows(t) []style.BoxShadow`：亮色（含 HighContrast）用 `Ink(t)` + alpha `.08/.12/.05`，offset/blur/spread 与 antd 一致（不随密度缩放）；暗色三层颜色透明（保留 MyGo 方角阴影上游取舍）；保留旧 `PanelShadow` 供未迁消费者。
- `internal/popup.go` 新增 `popupPanelChrome(t)` 供 `PopupPanel`/`PopupPanelSlide` 共用：亮色 `BorderWidth(1)` + `BorderColor(Transparent)` 透明占位（MyGo 边框参与布局，直接删会使 Select 面板 106→104px、内容移 1px），保留原尺寸/位置但不画灰线；暗色仍 `BorderColor(t.Border)` + 透明阴影补偿；两层共用三层阴影。`ant/feedback_more.go` FloatButton 阴影替换为 `PanelShadows`（保留原 1px 描边/40×40）；ContextMenu（`ant/overlay.go`）同步三层阴影并接入 §276 的 slide-up 动效。Modal/Drawer/Notification/Tour/ColorPanel 常驻面板等未改。
- 实测 Light 480×360：Select 面板几何 `{16,52,448,106}`、首项 `{21,57,438,32}` 与暗色一致，四边内缘白(255) 不再 #d9d9d9；底边下 +22=251 +24=251 +26=252 +28=252 +30=253 +34=254 +40=254 +42=255（旧约 20–21px 回白）；FloatButton 底边下 +21=251…+39=255（延伸约 38px，旧约 19px）；Dark Select 内缘 (66,66,66) 边框保留，底外 +0/+1/+4/+12/+24 均 (20,20,20) 无方角阴影。Popover RolePopup `{24,56,178,74.48}` 四边无灰线。
- 箭头边界：`ant/overlay.go::drawPanelArrow` 仍用 `t.Border` 1px 描边亮色箭头；`ant/uiux_popover_panel_arrows_test.go` 按三层阴影适配基线为“相对行首阴影底暗 >10 才算轮廓”，top-6..top-3 期望改为 `#### / ##..## / ##....## / ##......##`。后续若要完全去箭头描边需同步改箭头测试/像素（未做）。

### 273.2 测试、基线与边界

- 新增 `ant/uiux_panel_shadow_test.go`：helper 参数断言 + Select/Popover/FloatButton/暗色像素回归；`go test ./internal ./ant -run 'Shadow|Popup|FloatButton|Panel'` PASS；全 `go test ./internal ./ant` 通过。
- 逐示例 golden：共 **60 张非 Steps 图** 变化：亮色 28 页 ×2（standard+compact）=56 张（Select/Combobox/Mentions、Popover/Popconfirm/FloatButton/Dropdown、ColorPicker/Autocomplete、BackTop、PreviewCard 等，与 `audit-desktop-visual` 估算 56 一致）+ ContextMenu `feedback-37-light-*` 2 张 + Dropdown `nav-14-light-*` 2 张；另 `input-10-dark-*`、`extra-14-dark-*` 4 张仅画布高度 +8（三层透明阴影留白），对齐后像素逐字节不变。合计 64 张与 Steps `nav-10` 4 张在 §277 统一更新；其余 1492 张不变。
- 未做：暗色 antd 三层白色 0.2 基色阴影（保留透明+边框上游取舍）；未改箭头轮廓；未单独验证 HighContrast 像素（helper 归亮色路径）；未测非默认字号/缩放/DPR；无 API 变化。整体 goal active。

## 274. Round 258 续 3：ant-mobile Popup 家族遮罩打开淡入（2026-12-28，goal round 2）

### 274.1 对照与实现

- 承接 `.audit/r257/audit-mobile-motion.md` §2：旧 `ant-mobile/popup.go` 遮罩只有 `s.Exit(s.Opacity(0))`，打开首帧 shade=345=终态（`Animating=true` 仅 body 滑动）。antd-mobile 5.43.0 `popup.js:70-93` 经 `useInnerVisible` 让 Mask 随 `maskSpring` 入退场，`mask.js:46-56` 从 opacity 0 到 1。
- `ant-mobile/popup.go` 遮罩样式补 `s.Enter(s.Opacity(0))`，保留 `s.Exit(s.Opacity(0))`、`maskSpring` 参数、body 四向/Center 动效、遮罩点击/onMaskClick/关闭图标/滑动关闭/焦点/读屏；注释记录 Round170 因首帧 opacity0 不可命中而未做的历史与现在按帧推进的测试口径。Popup/CenterPopup/Dialog/ActionSheet/Modal/Picker/Cascader 等所有共用路径获益。
- 实测（Light390×300，白底=765，55% 黑终态=345，采样 (195,30)）：Bottom Popup 挂载帧 765 → 推进1帧首帧 753 → 50ms=567 → 稳 345；body Y 294.7→250.7→220.0；退场点遮罩后首帧 357 → 50ms 543 → 765，body Y 225→269，结束 ghost 卸载、焦点回「打开弹层」。CenterPopup 753/567/345，关闭 357→543；Dialog 同 753/567/345、关闭 357→543 且点遮罩 OnCancel=1/OnClose=1；初始 `open=true` 首帧 345、`Animating=false` 且可立即关闭（保留既有语义）。
- 防退化：临时去掉 Enter 后 3 个淡入测试均在首帧以 345 失败；恢复后通过。

### 274.2 测试、基线与边界

- 新增 `ant-mobile/uiux_popup_mask_enter_test.go`（440 行，含 bottom/Center/Dialog 逐帧、入场中点击关闭、初始 open=true 不播 Enter 等）；`go test ./ant-mobile -run 'Popup|Dialog|ActionSheet|Modal|Picker|Cascade|Toast|Checkbox'` PASS；完整 `go test ./ant-mobile -count=1` PASS（集成后 119.963s 全量一次通过）；`go test ./habit-mobile -count=1` PASS。
- 既有测试无需适配（遮罩/关闭测试用初始 open=true，不播 Enter；其它打开后点击均先等稳定或走键盘/Esc）；移动端 16 张固定 golden 未变（静态/停稳画面不变）。新增测试经 staticcheck QF1001 清理（De Morgan 条件写法 3 批共 9 条），最终 lint 0。
- 边界：挂载帧 opacity=0 至下一帧前不可命中遮罩/关闭图标（约 16ms，真实用户不会点；测试按帧推进）；`maskSpring` 仍未 clamp；ReduceMotion 下 opacity 仍淡入淡出（MyGo 语义）；未测 Dark/紧凑/RTL/真实触摸/完全动画时长（虚拟时钟测得入场约 120ms、退场约 140ms 后 Animating=false，遮罩与 body 同 spring 驱动）；未新增 API。整体 goal active。

## 275. Round 258 续 4：ant-mobile VirtualInput 长值横向滚动、空值光标与聚焦起算闪烁（2026-12-28，goal round 2）

### 275.1 对照、根因与实现

- 承接 `.audit/r257/audit-mobile-motion.md` §4：旧 `VirtualInput` 用 `SingleLine` 省略号，`DrawOver` 按完整字符串宽度定位光标，390×140/框宽200 下光标 Primary 像素 x=295–296（root 右缘 216，inside=0）；空值 `if v=="" return` 无光标；闪烁用绝对时钟相位（聚焦瞬间可能隐身）。
- 上游 `virtual-input.css:22-35,57-100`：内容 `white-space:nowrap; overflow-x:scroll; padding-right: caret-width`；内联光标 2px；1s 线性闪烁从聚焦起算；`virtual-input.js:36-42,208-244` 值/聚焦时 scrollToEnd，空值聚焦也渲染光标。
- `ant-mobile/experimental.go` 重写内部：文本/占位进横向 `ui.ScrollView()`（`Direction(Horizontal)`、`Overflow(ScrollX)`、Grow/Shrink、MinWidth(0)、`Scrollbars(false)`、`TrackScroll(ui.NewScrollState())`）；文本 `Shrink(0)+NoWrap`（不再省略号）；内容行 `Shrink(0)+PaddingRight(2)` 对应 caret-width；清除按钮仍在滚动区外。值/聚焦变化 `Dynamic` 重跑时 `scroll.ScrollTo(MaxFloat32,0)` 到末尾（空值到 0），手动横向滚轮仍可回滚。光标仍 `DrawOver`（2px 宽、颜色 `tok.Primary.Alpha(alpha)`、`FontSize9*1.3*.95` 高），锚点改为已计入滚动偏移的文本元素右缘、空值为视口左缘，并夹在 `[view.X, view.X+view.W-2]`；锚点被滚出视口则不画。聚焦时刻记录 `focusAt=c.Now()`，相位 `p.Now()-focusAt`：0–60% 亮、60–80% 淡出、80–100% 熄灭；失焦不画、ReduceMotion 常亮、`RepaintAfter(16ms)` 驱动。未加 letter-spacing 1px（避免全样例基线/字宽变化，记录边界）。
- 实测（Light390×140，box 200，root `{16,16,200,25.5}` 右缘 216）：28 位长值聚焦后文本 W=279.14、X=-65.14、右缘 214.0，主色光标 x=[214,215]、y=[19,37]，共 38px、inside=38、outside=0（旧 x295–296 必失败），末端 40px 内仍有深色字形；空值聚焦主色 38px x=[16,17] 全在 root 内，占位 Light 像素仍 121，失焦 0；clearable 长值按钮 `{196,20}` 在 root 内，视口右缘188，光标 x186–187 不压按钮，清除后 value=""、clicks=1、焦点保留、光标回 x16–17；短值 "1234" 宽300 文本右缘55.88、光标 x56–57；横向滚回 `DX=-100` 文本 X -93.14→6.86、锚点出视口光标隐藏，追加值后回末尾（右缘186）。闪烁：先 Advance900ms 再聚焦首帧仍有 38 主色像素，+700ms 精确色=0、+350ms 回 38；ReduceMotion 1.2s 整图不变；`Light(WithPrimary(red))` 光标为自定义红无蓝残留。

### 275.2 测试、基线与边界

- 新增 `ant-mobile/uiux_virtualinput_scroll_test.go`（7 个测试含短值）：`go test ./ant-mobile -run 'VirtualInput|Virtual'` 全部 PASS（4 旧 + 7 新）；完整 `go test ./ant-mobile` 通过（119.963s 全量）；`go run ./internal/check`/`go vet ./ant-mobile` 通过。
- 静态/初始样例（空值未聚焦）视觉不变；未改 API/未新增导出；未改样例或 golden。未实现游标可拖动改位置（仅末尾/空值开头）、未加 1px letter-spacing、未做 RTL 横向滚动/真实触摸/IME、超长手动滚回时若末尾出视口光标隐藏（与行内光标随内容滚出视口一致）。未测 Dark/Compact/HighContrast 逐像素（无新颜色，仍走 token）；整体 goal active。

## 276. Round 258 续 5：桌面 ContextMenu slide-up 入退场与条目 hover 200ms（2026-12-28，goal round 2）

### 276.1 对照与实现

- 承接 `.audit/r257/audit-desktop-motion.md` §6：antd Dropdown (`trigger="contextMenu"`) 复用 dropdown slide-up 200ms（enter EaseOutQuint / exit EaseInQuint，scaleY .8→1）与 `.ant-dropdown-menu-item` `transition: all 200ms` CSS ease；旧 `ant/overlay.go::ContextMenu` 面板无 Animate、右键首帧静止，条目 hover 硬切。
- `ant/overlay.go::ContextMenu` 面板加 `internal.MotionSlideIn` + `ExitEase(internal.EaseInQuint)` + `Pose+Opacity`，`s.Enter(Opacity(0), Pose(ScaleY .8))`/`s.Exit(...)`；条目加 `ui.Animate(&ui.Transition{Animation: dropdownMenuMotion, Colors: true})`（复用 `ant/nav.go` 的 200ms CSS ease 与 Dropdown 一致）；面板阴影同步 `internal.PanelShadows(t)` 三层（§273）。未改菜单项高度/颜色/危险项逻辑/点击/Esc/键盘。
- 实测 Light480×320：`RightClick` 后 `Animating=true`，首帧菜单项高 27.686（<31.9，旧实现 32/静止），随后 64ms（含 Tester.RightClick 自带 3–4 帧）收拢到 32.000、Animating=false；Esc 关闭后仍有 ghost 中间帧（首帧/80ms 均不同于打开态与最终），380ms 停稳恢复打开前。条目从干净白底 hover：首帧 R=254、96ms=246（old 终态 245）、最终 R=G=B=245（#f5f5f5），约 200ms 配置时长内过渡后停止（像素量化在 96ms 后再 48ms 采样停止；`TestUIUXDropdownMenuColorMotion` 已锁定同一 motion 200ms）；鼠标离开/关闭退场不回归。
- 既有 `ant/uiux_feedback_test.go::TestUIUXContextMenuMetrics` 原在 RightClick+Frame 后立即量稳定高，新动画首帧 29.3 会误报；改为 `for tt.Animating() { Advance(16ms) }` 等收拢稳定后再量，行高/文字内边距断言不变（不放松）。

### 276.2 测试与边界

- 新增 `ant/uiux_contextmenu_motion_test.go`：`TestUIUXContextMenuMotion`（入场中间态/稳定高/条目 200ms 颜色/终态）与 `TestUIUXContextMenuMotionExit`（Esc 退场 ghost/中间帧/恢复基线）PASS；全 `go test ./ant -count=1` 通过。逐示例 golden：`feedback-37-light-standard/compact` 2 张（三层阴影；静态菜单已停稳，动画不改终态）；ContextMenu 静态终态无几何变化。
- 边界：Tester.RightClick 自身推进多帧，无法在公开测试中从 t=0 捕获完整 200ms 面板入场曲线，只锁定首次可见状态、方向、中间态与稳定；未改右键菜单项 hover 的危险项实心红（沿用当前危险项仅浅底红字，antd dropdown status 样式差异另议）；未测 Dark/HighContrast/RTL/ReduceMotion/真实右键位置/嵌套滚动；无 API 变化。整体 goal active。

## 277. Round 258 最终验证、基线与后续（2026-12-28）

- 全量 `go test ./... -count=1 -timeout 360s`：**全部通过**（ant 66.227s、ant-mobile 119.963s、samples 137.675s、docs/tutorial 213.390s、tools/docsite 70.277s、habit-mobile 33.749s、gallery 32.085s、gallery-mobile 8.917s、samples/mobile 19.427s，其余包均 ok）。之后仅修改 `uiux_popup_mask_enter_test.go` 的 9 处 De Morgan 条件（逻辑等价）并通过 `go test ./ant-mobile -run '^TestUIUXMobilePopupMask'`；重新 `golangci-lint run ./...` 0 issues。
- 静态：`gofmt -l ant ant-mobile internal samples gallery tools` 空；`go vet ./...` 无输出；`go run ./internal/check` 通过；`git diff --check` 无输出；`go run ./tools/tokens -out tokens -check` 最新；`apidiff`：`api/ant.txt` 无本轮导出变化（仍只报历史兼容的 4 个 NumberInput options），`api/ant-mobile.txt` 无输出，无 Incompatible；本轮无新增导出/无 API 基线变更。
- 逐示例基线：**64 张更新**，`samples` 全 1556 张 `TestControlScreenshots` PASS（48.298s 复跑）：nav-10×4（Steps）；其余 60 张为三层阴影/去边框/ContextMenu/FloatButton/取色面板（含 input-10、extra-14 暗色仅画布 +8px、内容像素不变）。移动端 16 张固定 golden 不变。`gallery`/`gallery-mobile` 全过（反映 gallery 基线也稳定）。
- 本轮子智能体：`fix-steps-subtitle`（§272）、`fix-panel-shadow`（§273）、`fix-popup-mask-enter`（§274）、`fix-virtualinput-caret`（§275），全部 inactive、临时 probe 已清（`ant/uiux_steps_probe_test.go`、`ant-mobile/zz_virtualinput_probe_test.go` 等已删除）；Lead 完成 ContextMenu 动效（§276）、ContextMenu 阴影/旧测试适配、基线、文档、门禁。`.audit/r258-old/`、`.audit/r258-new/` 为临时对照图（gitignored，可删）。
- 仍保留 backlog（整体 goal active）：Button 动态 loading 过渡（需动态信号/API）、Tree 展开高度 200ms（需 MyGo TreeBase 能力）、Tooltip 离开 100ms（上游 tipState 边界）、Popover 默认/可选 hover 生命周期（需产品/API 决策）、Notification 共享容器 600ms+200ms、ContextMenu 箭头去描边（§273 边界）、移动端 Toast 同 key 替换 ghost 重叠、ImageViewer/Swiper PageView 过冲与 Swiper 拖动暂停 autoplay、ant-mobile 未映射 API（Form rules、DatePicker min/max/precision、List.Item 富内容、Tabs 保活/富标题、Picker 回调/按钮文案、Switch 异步等）；未完成真实读屏/触屏/高对比/RTL 全量人工验收。

## 278. Round 259 续 1：桌面 Button 运行时 loading 过渡（2026-12-28，goal round 3）

### 278.1 对照与实现

- 承接 `.audit/r257/audit-desktop-motion.md` §2（P2）：antd 6.7.2 `es/button/DefaultLoadingIcon.js` + `es/button/style/index.js` 在非 existIcon 分支以 CSSMotion 300ms 展开/收起加载图标槽（width、opacity、scale、图标间距），`Button.js` 根节点 opacity 200ms `motionEaseInOut` 到 0.65；旧本地 `Loading(bool)` 是静态构建选项，运行时只能靠 `ui.Dynamic` 整颗重建，无过渡。
- `ant/button.go` 新增 `ButtonLoadingSignal(sig *ui.Signal[bool]) ControlOption`（`ant/control.go` 的 `controlConfig` 加 `loadingSignal`）：非 nil 时优先于静态 `Loading(bool)`（后续以信号为准），nil 等同未传并保留旧静态路径；仅 Button 读取本信号。根 `opacity` 用 `ui.NewAnimated`(200ms、`internal.EaseAntdInOut`) + `ui.LiveOpacity`；默认加载图标槽 `ui.Row` 宽 `p*(font+gap)`（icon-only 时 gap=0，根不再另加 Gap，收起不残留 8px），1em 字形经 `LiveOpacity(loadProgress)` + `LivePose(Scale/X)` 落在 `[0,p*font]` 或 end 位置 `[p*gap,p*(font+gap)]`；图标与槽均为 300ms 同曲线。`ui.Watch(sig.Get)` 写三组 Animated 目标、旋转 `ui.Animated` 的 Play/Stop（取消后重开从 0° 开始，静止不请求帧）。
- 动态加载图标走 `ui.Show(loadingNow, LoadingOutlined, 自定义图标)`：`ButtonIcon` 存在时按 antd existIcon 保持 1em 槽宽只切换字形，不展开槽；`IconPlacementEnd` 镜像让位，标签 X 不动、槽在尾部展开。点击守卫 `guardNow()` 在点击时实时读信号（loading 期间拦截 OnClick 与 Wave，不置 Disabled，仍可聚焦）；动态路径保留 hover/pressed 样式与（非 disabled）Wave。`buttonLabel` 动态时 loading 中移除双汉字 0.34em 字距、收起恢复。ReduceMotion 下 `ui.Animated` 立即到位、不建旋转循环、无残帧；静态旧路径仍保持 1s 旋转与 RM 静态图标。
- 示例 `samples/button/demo.go::Loading` 去掉 `ui.Dynamic` 重建，改用 `ButtonLoadingSignal(loading)`；静态首帧（三枚 Loading(true) 按钮 + 未加载态点击按钮）不变，描述同步更新。

### 278.2 实测、测试与边界

- Light 480（Primary 默认）实测：未加载 `{24,24,88,32}`、稳定加载 `{24,24,110,32}`（+22=1em 14 + iconGap 8）。展开 32/96/192ms：标签位移 0.39/3.38/18.05（终态 22.00）；宽 88.39/91.38/106.05→110.00；按钮底色 R 25/60/103→104（基线 22），opacity 进度 0.037/0.463/0.988，96ms 图标进度 0.153=`easeAntdInOut(0.32)`；图标墨量 0→0→882→1604（加载稳定 1602）。收起 32/96/192/368ms：标签位移 21.61/18.62/3.95→0；墨量 1545/1209/4→0；底色 R 101/66/22→22，96ms 剩余进度 0.537≈`1-easeAntdInOut(0.48)`；368ms 与基线按钮区域逐像素差 0。
- ReduceMotion：静态 `Loading(true)` 与 `ButtonLoadingSignal` 初始 true 的按钮/标签几何一致、整图差 0、均 `FrameRequested()==false`；信号关→开立即收回/满宽、不请求帧，再次开启整图与静态一致；普通动效下旧 `Loading(true)` 仍请求旋转帧。
- 新增 `ant/uiux_button_loading_motion_test.go` 4 个测试（展开/收起逐帧与基线复位、静态 parity+RM、点击实时拦截+焦点、已有图标与尾部图标）；既有 `TestButtonLoadingBlocksClick`/`TestButtonLoadingStaysFocusableButBlocksClick`/`TestUIUXButtonLoadingOutlinedMotion` PASS。`go test ./ant -count=1` PASS；逐示例 1556 张 golden 无变化。`tools/docsite` 的示例覆盖与统计检查 PASS。
- 边界：共享 `ControlOption` 仅 Button 读取该信号，其余控件仍静态 `Loading(bool)`；未测圆形/自定义 shape/暗色/紧凑的逐帧动效（静态 golden 全量通过）；仅用槽宽+位移等价实现 antd 的 width/负 margin，不改变已有 `InnerLoading`/Wave 守卫语义；整体 goal active。

## 279. Round 259 续 2：ant-mobile Tabs / CapsuleTabs 面板保活与构造选项（2026-12-28，goal round 3）

### 279.1 对照与实现

- 承接 `.audit/r257/audit-mobile-props.md` 第 5 项：旧 `TabsContent`/`CapsuleTabsContent` 用 `ui.Dynamic` 只重建选中页，切页时页内局部状态/焦点所在控件/滚动丢失。上游 antd-mobile 5.43.0 `es/components/tabs/tabs.js` + `utils/should-render.js` 的 ShouldRender 默认懒挂载（首次激活构建一次、切走后保留）、`forceRender` 预构建、`destroyOnClose` 切走销毁，且 forceRender 优先。
- `ant-mobile/tabs.go` 新增内部 `tabsContentPanels`，为每页建一个常驻 `RoleTabPanel` 容器：`visited` 信号由 `ui.Watch(selected)` 首次访问置真（只增不减）；`ui.Show(forceRender[i] || active || (!destroyOnClose[i] && visited[i]))` 在首次访问/ForceRender 时调用一次 `content(i)`，DestroyOnClose 页切走即销毁、切回重建；`panel.Hidden(!active)` + `AccessHidden(!active)` 使非当前页不占布局、不绘制、不参与输入/焦点、移出读屏树（子节点焦点随隐藏移走）；Tabs 保留原 `cfg.contentPadding`，CapsuleTabs 仍固定 12px 内边距。选中索引/点击/左右键/禁用/墨条/滚动/OnChange 逻辑未动。
- 新导出加法式 API（均以**逐页** `[]bool` 表达；nil/缺省全 false，长度不足的项按 false）：`TabsForceRender([]bool) TabsOption`、`TabsDestroyOnClose([]bool) TabsOption`、`CapsuleTabsForceRender([]bool) CapsuleTabsOption`、`CapsuleTabsDestroyOnClose([]bool) CapsuleTabsOption`；ForceRender 与 DestroyOnClose 同时 true 时 ForceRender 优先（上游 ShouldRender 先判 forceRender）。godoc 与 Tabs/CapsuleTabs 包级说明已更新。
- 示例覆盖：`samples/mobile/demos_more.go::SideTabsDemo` 追加 `TabsForceRender(nil)`/`TabsDestroyOnClose(nil)`，`samples/mobile/demos_official.go::CapsuleTabsOfficial` 追加 `CapsuleTabsForceRender(nil)`/`CapsuleTabsDestroyOnClose(nil)`，用于 `TestSamplesCoverExportedAPI` 且默认行为不变。

### 279.2 实测、测试与边界

- Light 390×520 默认懒构建：初始 `built=[1 0 0]`，切到乙页后 `[1 1 0]`，再切回甲页仍各构建一次（`[1 1 1]`）；读屏树 `RoleTabPanel` 始终仅当前 1 个；非当前页文字 `Find` 不到、不可聚焦；页脚 Y 随当前页内容高度变化（Tabs 甲/乙/切回甲 102.32/136.63/102.32；CapsuleTabs 119.11/153.43/119.11），隐藏页不改布局；点击与右方向键切换后保活页计数状态保留。
- ForceRender：首帧 `built=[1 1 0]`（第 2 页预构建、未访问第 3 页不建），预构建隐藏页仍不占布局/不进读屏树、与不传 ForceRender 的初始布局一致；切入不重建、切走切回计数保留；`force+destroy` 同 true 仍保留。DestroyOnClose：`destroy=[true false]` 时切走甲页节点销毁、再切回 `built` 递增并回到状态 0；乙页仍保活。Tabs/CapsuleTabs 共用同一组回归。
- 新增 `ant-mobile/uiux_tabs_persist_test.go` 3 个测试 × 2 变体；`go test ./ant-mobile -run 'Tabs|Capsule'` PASS，完整 `go test ./ant-mobile -count=1` PASS；既有 Tabs/Capsule 交互与截图回归通过，移动端 16 张固定 golden 不变，桌面 1556 张不变。
- 边界：JumboTabs（`misc.go`）未改，仍保持原实现；未做富标题自定义渲染；`content` 每页仅在首次显示/切回重建时调用，`ForceRender` 页首帧构建；未测真实触摸/读屏；新增 4 个 Option，API 基线见 §283。

## 280. Round 259 续 3：ant-mobile Toast 同 key 原地替换（2026-12-28，goal round 3）

### 280.1 对照、根因与实现

- 承接 `.audit/r257/audit-mobile-motion.md` §3：旧实现同 key 再调用 `Toast` 会 `AddToast` 换新 `*toastEntry`，MyGo `For` 按指针键把旧行走 Exit ghost、新行播 Enter，造成两卡叠影与背景中转亮；上游 antd-mobile 5.43.0 `toast/methods.js:23-32` + `render-imperatively.js:28-42` 对 `currentHandler.replace` 是**原地瞬时换内容**，不重播入场/退场。
- `ant-mobile/toast.go` 改为在 MyGo `ToastViewportBase` 上自管每窗口每 key 的 `toastHost`/`toastState`（信号驱动 title/desc/kind/pos/maskClickable）：同 key 仍存活时不再调用 `AddToast`，仅 `replace` 写信号、清旧自动关闭 timer 并按新 duration 重排、更新 `OnClose`、更新 `RoleStatus.Label` 并 `c.Announce`；行根（带 `Animate` + Enter/Exit + `maskSpring`）不重建，卡片样式/图标/位置/内容经 `ui.Dynamic` 信号更新，所以没有旧 ghost/叠影/重播入场。首次出现仍 `AddToast`（`Timeout:-1`，计时由 `st.arm` 自管，到点走 `c.CloseToast(key)`），不同 key 并存/3 条上限/退场 ghost 仍沿用 MyGo 视口；条目关闭回调 `entryClosed` 清理状态、取消计时并触发当前 OnClose；非 ant-mobile 的直接 `AddToast` 条目降级为按 msg 静态构建。
- 兼容 Round257 的穿透/滚动语义：`maskClickable=true` 时短卡片 `IgnoreInput` 穿透、实测高度达到 70% 限高时 `overflow` 信号切为滚动容器并接管输入；`maskClickable=false` 时由行根铺满并与 `ui.Show` 的透明全屏拦截层吃指针，卡片仍保留 `RoleStatus` 与视觉尺寸。未新增公共 API（同 key 走默认 key；`ToastIcon/PositionOf/MaskClickable/Duration/OnClose` 仍原样）。

### 280.2 实测、测试与边界

- Light 390×300 实测：A「AAAAAA」稳定 rect `{151.34,126.75,87.33,46.5}`、采样背景 shade 228；替换为 B「BBBBBB」后 rect `{154.77,126.75,80.47,46.5}`，采样 (160,150) 的 shade 基线白 765→A 228→替换首帧 228→中帧 228→终态 228（旧实现 228→261→297→228 的叠影亮带消失），`Animating=false`，旧文案消失/新文案出现，替换不触发 OnClose。
- loading→success：顶部位置/尺寸由 `{120,75.75,150,148.5}` 变为 `{120,81.75,150,136.5}`，shade 首帧/中帧=228；center/top/bottom 替换后 rect 分别为 `{145.5,126.75,99,46.5}`/`{138,36.75,114,46.5}`/`{100.5,216.75,189,46.5}`，shade 228；maskClickable true→false→true 几何保持 84×46.5、背后按钮点击次数按要求变化（clicks=2）；duration 替换后旧计时不提前关闭、按新 duration/常驻重排；不同 key 两张卡片并存于 Y=126.75/150.0 且互不串改。
- 新增 `ant-mobile/uiux_toast_replace_test.go` 6 个测试（原地替换+Esc/清空退场 ghost、loading→success、位置几何、maskClickable、时长重置、多 key 并存）；`go test ./ant-mobile -run 'Toast|Round257Toast'` 与完整 `go test ./ant-mobile -count=1` PASS；移动端 16 张固定 golden 不变。
- 边界：退场 ghost 尚未结束期间同 key 再次 Toast 仍按新条目重新入场（本轮未改退场 ghost 生命周期）；`maskClickable=false` 多 key 各自有全屏拦截层；未新增 `ToastDescription`/`ToastKey` 公共 API；未测真实读屏/多窗口人工验收；整体 goal active。

## 281. Round 259 续 4：ant-mobile Swiper 拖动/按压期间暂停自动播放（2026-12-28，goal round 3）

### 281.1 对照与实现

- 承接 `.audit/r257/audit-mobile-motion.md` §6：上游 antd-mobile 5.43.0 `swiper.js:132-160,231-247` 在 `dragging=true` 时清 autoplay timeout，松手回 false 后从完整 `autoplayInterval` 重排；旧 `ant-mobile/swipe.go` 的 `schedule` 不读按压/拖动状态，800ms interval 下按住 900ms 仍自动 0→1。
- `ant-mobile/swipe.go::Swiper` 的 autoplay 分支新增 `pressing`/`cleaned` 状态：root `ObserveInput`（capture、不消费输入）见 `InputPointerDown`（主键）即 `stop()` 取消待触发 timer，`InputPointerUp` 走 `endPress` 从完整 interval 重排；`schedule()` 先 `stop()` 且仅在未清理、未按压、非 ReduceMotion 时排程，保证单 timer；`ui.Watch(page.Get)` 在拖动换页时补结束按压态，`root.OnPressOutside(endPress)` 兜底控件外下一次按压；`ui.OnCleanup` 置 `cleaned` 并取消 timer；ReduceMotion 运行中切换时立即停表/非按压时恢复完整 interval；`autoplay=false`/`count<=1` 不排程，`SwiperOnChange`/循环/惯性与 PageView 拖动逻辑未改。
- 示例修复（`.audit/r257/audit-mobile-visual.md` §4）：`samples/mobile/demos_extra.go::SwiperDemo` 将 `SwiperIndicatorWhite(false)` 改为 `true`，Gallery 首屏活跃指示点不再与主色 slide 同色而不可见；不影响静态 golden。

### 281.2 实测、测试与边界

- Light 390×140（3 页、900ms/800ms 场景）：按住左拖 100px 并推进 900ms，page 仍 0、OnChange 未触发（旧实现会到 1）；松手后 `NextTimer` 约 800ms，+700ms 仍 0、再 +150ms 到 1，OnChange 仅回调一次；拖动换页后同样从松手起完整等一个 interval 才下一步；按住不动 900ms 也不翻页、松手 700ms 仍 0 再 +150ms 到 1；未按压正常 820ms 自动前进；轻触也重置完整 interval（本地保守取舍）；取消（PointerCancel）同样重排；`autoplay=false`、`count=1`、ReduceMotion 初始/运行时切换均不排程，且无残留帧请求。
- 新增 `ant-mobile/uiux_swiper_autoplay_drag_test.go` 7 个测试；`go test ./ant-mobile -run 'Swiper|Swipe|PageView'` 与完整 `go test ./ant-mobile -count=1` PASS；移动端 16 张固定 golden 不变；既有 `TestSwiperAutoplay`/`TestUIUXMobileSwiperAutoplayInterval`/`NonLoopKeepsTimer` PASS。
- 边界：MyGo `ObserveInput` 只在控件内收事件，看不到控件外松手；`OnPressOutside` 在下一次按压（控件外）时补结束，拖出 Swiper 后未换页且不再操作时会保持暂停到下一次按压/换页（代码注释已记录）；未改 PageView 过冲/惯性；未做真实触摸屏手势；整体 goal active。

## 282. Round 259 续 5：桌面 Popover 可选悬停生命周期（2026-12-28，goal round 3）

### 282.1 对照与实现

- 承接 `.audit/r257/audit-desktop-motion.md` §5：antd 6.7.2 `popover/index.js:46-52` 默认 `trigger='hover'`、`mouseEnterDelay=mouseLeaveDelay=0.1`，`tooltip/index.js:76-77` 以 100ms 进入/离开并支持锚点↔面板互移；本地 `Popover` 原为完全受控、无 hover 触发。为不破坏现有受控点击开合的调用，本轮采用**加法式 opt-in**：新导出 `PopoverHover() PopoverOption`（`ant/overlay.go`），不传时保持原纯受控行为。
- `popoverConfig.hover` 开启后：anchor host 与弹出 panel 都挂 `OnHover`（`anchorHover/panelHover` 双布尔）；进入任一区域后若 `open=false` 且无 pending timer，则 `c.After(100ms)` 到点置 `open.Set(true)` 并记 `hoverOwned=true`；进入延迟中离开则取消 Enter，不出现幽灵气泡；离开后仅在仍 `hoverOwned` 时等 100ms 关闭，锚点↔面板移动互相取消关闭；`ui.Watch(open.Get)` 在外部 Set(false)/关闭时取消两枚 timer、清 `panelHover` 与 `hoverOwned`；`ui.OnCleanup` 清 timer。外部 `open.Set(true)` 的受控打开不会因指针离开被误关；hover 打开后外部 `Set(false)` 不会被重开；Esc/外部点击仍由 `PopoverBase` 立即关回 false；锚点原有 `OnClick` 不受影响（调用方可自行点开）。
- 示例 `samples/feedback/demo.go::PopoverDemo` 增加 `ant.PopoverHover()`，描述更新为「悬停（100ms 进入/离开）或点击触发」；默认不传 Option 的示例/调用保持原样，静态 golden 无变化。

### 282.2 实测、测试与边界

- Light 480×300，`MoveTo` 锚点后按 16ms 帧循环观测：`PopoverHover` 首次显示在第 6 个 loop=96ms（0ms 不显示、64–160ms 窗口），离开锚点/面板后首次消失 96ms（64–176ms 窗口），信号 true/false 与显示一致；锚点进入面板后保持打开；进入延迟内离开不打开；悬停打开后 Esc 立即关闭。外部 `Set(true)` 后移出指针不自动关闭；hover 打开后外部 `Set(false)` 关闭且不被重开；不传 `PopoverHover` 悬停 400ms 也不打开，但外部 Set(true) 仍正常显示。
- 新增 `ant/uiux_popover_hover_test.go` 2 个测试（生命周期 + 3 个受控子测试）PASS；`go test ./ant -run 'PopoverHover|Popover'`、完整 `go test ./ant -count=1` PASS；1556 张逐示例 golden 无变化；`tools/docsite` 示例覆盖检查 PASS（新增 Option 由 PopoverDemo 覆盖）。
- 边界：默认仍为纯受控（与 antd 默认 hover 的差异在 godoc 说明，本轮选择兼容优先）；`PopoverHover` 固定 100/100ms，未提供自定义 delay Option；`Popconfirm` 未加 hover Trigger（antd Popconfirm 默认 click，现状已归档于 §270）；未测真实屏幕 DPI/触摸/嵌套滚动；整体 goal active。

## 283. Round 259 最终验证、基线与后续（2026-12-28）

- 全量 `go test ./... -count=1 -timeout 480s`：**全部通过**（ant 28.463s、ant-mobile 50.336s、samples 60.422s、samples/mobile 7.845s、gallery 11.689s、gallery-mobile 2.882s、habit-mobile 22.187s、docs/tutorial 76.516s、tools/docsite 32.587s、tools/pages 15.452s，其余包均 ok）。最终修复 `ant/uiux_button_loading_motion_test.go` 的 3 处未检查 `Click` 错误与 2 处 De Morgan 风格条件后复跑：`go test ./ant -run 'ButtonLoading|PopoverHover'` PASS；完整 ant/ant-mobile 包测试在全量中再次通过。
- 静态与门禁：`gofmt -l ant ant-mobile internal samples gallery tools` 空；`go vet ./...` 无输出；`go run ./internal/check` 通过；`git diff --check` 无输出；`golangci-lint run ./...` **0 issues**；`go run ./tools/tokens -out tokens -check` 6 个文件最新；`go test ./tools/docsite -run 'TestSamplesCoverExportedAPI|TestDocsStatsUpToDate'` PASS。构造数/控件页/示例片段数不变（147 / 105 / 389）。
- API 基线：`api/ant.txt` 新增兼容导出 `ButtonLoadingSignal`、`PopoverHover`；`api/ant-mobile.txt` 新增兼容导出 `TabsForceRender`、`TabsDestroyOnClose`、`CapsuleTabsForceRender`、`CapsuleTabsDestroyOnClose`；重新生成后不带 `-w` 的 apidiff 对两包均**无输出**（无 Incompatible）；`api/internal.txt` 未动。没有删除/改签名/破坏既有默认行为。
- 视觉基线：逐示例 `TestControlScreenshots` 1556 张保持通过，本轮 **0 张 golden 变化**；移动端 16 张固定 golden 不变；`gallery`/`gallery-mobile` 测试通过。Gallery Swiper 指示点修复仅在运行时交互态，不改变静态截图；Button loading 示例改用运行时信号但静态首帧与基线一致；Popover 示例增加 opt-in hover 但静态/点击截图一致；Tabs 示例仅补 nil Option 覆盖，默认行为/布局不变。
- 子智能体与 Lead 分工：`fix-button-loading-motion`（§278）、`fix-mobile-tabs-persist`（§279）、`fix-toast-replace`（§280）、`fix-swiper-drag-autoplay`（§281）在互不重叠文件实现并各自补回归；Lead 完成桌面 `PopoverHover`（§282）、示例/API 覆盖、基线重生、golden/全仓集成、门禁与文档。全部子智能体已 inactive，临时 probe 文件已清理（工作区仅保留 5 个正式新测试文件）；无未跟踪临时文件。
- 拆分提交（每任务一提交，最终推送 `origin/main`）：Button 运行时 loading；Tabs 面板保活/构造选项；Toast 同 key 原地替换；Swiper 拖动暂停与示例指示点；Popover 可选悬停；API 基线；本台账文档。
- 仍保留 backlog（整体 goal active）：Tree 展开/收起子树高度 200ms（需 MyGo TreeBase/List 支持）、Tooltip 离开 100ms（上游 tipState 边界）、Notification 共享容器 600ms+200ms（需重构列表容器）、ContextMenu 箭头去描边（§273 边界）、Popconfirm 可选 hover trigger、PageView/Swiper 过冲与真实触摸手势、Tabs 富标题与 JumboTabs 保活、ant-mobile 未映射 API（Form rules、DatePicker min/max/precision、List.Item 富内容、Picker 回调/按钮文案、Switch 异步等）；未完成真实读屏/触屏/高对比/RTL 全量人工验收。整体目标继续保持 active。

## 284. Round 260 续 1：ant-mobile List.Item 富内容槽位、显式 Clickable 与箭头控制（2026-12-28，goal round 4）

### 284.1 对照与实现

- 承接 `.audit/r257/audit-mobile-props.md` 第 3 节：上游 `list/list-item.js:18-20` 定义 `clickable = props.clickable ?? !!onClick`、`showArrow = props.arrow ?? props.arrowIcon ?? clickable`，`:21-35` 的 DOM 顺序为 prefix → title → children → description → extra → arrow；`list-item.d.ts:4-18` 的 title/children/description/prefix/extra 均为 ReactNode，`extra` 可放 Switch/Badge/Button/Icon，`arrow`/`arrowIcon` 也支持节点（arrow 已废弃仍工作）。旧本地 `ListItem` 的 Title/Description/Extra 只能是字符串，任意内容只能改写 Card/手排布局，且 `OnClick` 行无法隐藏箭头。
- `ant-mobile/list.go` 的 `ListItem` 增加法字段（旧字段全部保留）：`Children func()`（Title 下、Description 上自定义块）、`DescriptionContent func()`、`ExtraContent func()`（右侧任意节点，沿用 12px 左内边距、弱色/15px/行高1.5、最大宽 70%、不伸缩；非 nil 优先于对应字符串）、`ArrowContent func()`（自定义箭头节点，优先于 `ArrowIcon`/默认箭头）、`Clickable bool`（可点 = Clickable || OnClick != nil）、`HideArrow bool`（显式隐藏箭头，对应上游 `arrow=false`）。`Arrow:true` 单独仍只显示箭头不变成可点；`Clickable=true` 无 OnClick 时仍显示箭头/按压态/可聚焦/Enter-Space（激活为空操作）。`HideArrow` 隐藏时 `Arrow`/`ArrowIcon`/`ArrowContent`/可点默认箭头都不画。
- 可访问性/事件细节：探针确认 MyGo 点击只派发给命中最内层元素，`ExtraContent` 内 Switch/Button/图标按钮点击不会触发父行 OnClick；同时发现 `RoleButton` 会把子树按 presentational 从读屏树抹掉（但内层仍可 Tab 聚焦），因此**旧字段可点行保持 `RoleButton` 不变**，使用新富内容槽位的可点行改用 `RoleLink`（与上游可点行渲染 `<a>` 一致）并保留 Label/Focusable/Enter-Space；隐藏/禁用时读屏仍可读到 Disabled，Focus/Tab/点击被拦截。Disabled 时 Extra/Arrow 整槽 40% 不透明（实测合成精度，非 0.5/0.16）。

### 284.2 测试、基线与边界

- 新增 `ant-mobile/uiux_list_rich_test.go` 7 个测试：富槽位顺序与布局（Title < Children < Description）、字符串回退/闭包优先级、ExtraContent 内 Switch/Button/小图标按钮各自只触发自身、可点行默认箭头与 HideArrow、Clickable 无 OnClick 语义、ArrowContent 自定义节点、Disabled 40%/拦截/焦点、旧字符串槽位整图像素基线、富内容改变行高时只按内容自然撑高。`go test ./ant-mobile -run 'List' -count=1` 与完整 `go test ./ant-mobile -count=1` PASS；移动端固定 golden 不变，旧字段/旧样例像素不变。
- 边界：`Clickable bool` 零值无法区分未设置与显式 false，不能用 `Clickable:false` 关闭已有 OnClick（要不可点请不传 OnClick）；非 nil 空闭包仍启用槽位（空槽请传 nil）；Title 仍只支持 string（节点标题可留空 Title 用 Children）；Prefix 内交互控件沿用旧 RoleButton 行为（未改既有语义）；未测真实读屏/触摸/嵌套滚动；整体 goal active。

## 285. Round 260 续 2：ant-mobile Picker / DatePicker 回调拆分与按钮文案（2026-12-28，goal round 4）

### 285.1 对照与实现

- 承接 `.audit/r257/audit-mobile-props.md` 第 4 节：上游 `picker.js:52-58,71-77,82-100,33-39` 区分实时 `onSelect`、确认 `onConfirm`、取消 `onCancel`、关闭 `onClose`，`confirmText/cancelText`（`:26-29`）覆盖默认 Locale；`date-picker.js:42-50,56-64` 同理。旧本地只有确认时触发的 `PickerOnSelect`/`DatePickerOnSelect` 与混合时机的 `OnClose`，按钮文案固定 Locale。
- `ant-mobile/picker.go` 新增 10 个 options（`PickerOption` / `DatePickerOption` 共用形态）：`PickerOnConfirm(func([]int))`、`PickerOnCancel(func())`、`PickerOnChange(func([]int))`、`PickerConfirmText(string)`、`PickerCancelText(string)`；`DatePickerOnConfirm(func(time.Time))`、`DatePickerOnCancel(func())`、`DatePickerOnChange(func(time.Time))`、`DatePickerConfirmText(string)`、`DatePickerCancelText(string)`。旧 `PickerOnSelect` / `DatePickerOnSelect` 保持原确认时机作为兼容别名；新确认回调与旧回调同设时都调用。空字符串/nil Options 回退 Locale 默认「取消」「确定」；Change/PickerView 形态无按钮时忽略文案/取消确认类 Option。
- 时序（已写入 godoc 与测试）：Picker 确定 = 写回 `selected`（仅变化时）→ 旧 OnSelect → OnConfirm → OnClose，各一次；取消 = 复位草稿（不写回、不改 Change）→ OnCancel → OnClose；Picker 实时 OnChange 仅在任一列草稿有效变化时调用一次，初始挂载/取消复位/确认/外部同步不调。PickerView 有效值变化（滚轮或外部写信号）→ 旧 OnSelect → OnChange，初始不调。DatePicker 确认/取消顺序同构（确认参数为提交日期，旧无参 OnSelect 先于 OnConfirm）；DatePickerView 有效日期变化用 `time.Equal` 去重后旧 OnSelect → OnChange。回调收到独立切片副本，防互相污染。
- 按钮长文案最小适配：`pickerHeader` 两按钮由 `Shrink(0)` 改 `Shrink(1)`（与上游 flex-shrink 默认一致），`title != ""` 时标题盒加 `MinWidth(20%)`。实测 390 宽超长文案旧实现确认文字 x=246 w=240 被挤出到 486 裁切；新实现自动换行（头部约 55.6 高），按钮文字均在按钮与窗口内，标题仍可见；默认文案/常规短文几何不变（CascadePicker 共用 header，只影响超长溢出场景）。

### 285.2 测试、基线与边界

- 新增 `ant-mobile/uiux_picker_actions_test.go`（约 981 行）覆盖中文/英文自定义文案、Locale 回退、超长换行与可见性、取消仅 OnCancel+OnClose 不改信号、确认 OnSelect+OnConfirm+OnClose、实时 OnChange 去重与取消复位、DatePicker 全流程、PickerView/DatePickerView 实时回调、多列草稿、loading 路径、nil 回调。`go test ./ant-mobile -run 'Picker|DatePicker'` 与完整 `go test ./ant-mobile -count=1` PASS；移动端固定 golden 不变。
- 边界：未做 `renderLabel`、`mouseWheel`、`min/max/precision/filter/tillNow`（后续轮次）；滚轮弹簧未稳定时快速点选可能产生两次真实值变化（各触发一次 OnChange，既有 wheel 行为）；Picker 仍仅第一列绑 `selected`（既有模型）；未测真实滚轮触摸/读屏；整体 goal active。

## 286. Round 260 续 3：ant-mobile Switch 异步确认与自动 changing/loading（2026-12-28，goal round 4）

### 286.1 对照与实现

- 承接 `.audit/r257/audit-mobile-props.md` 第 8 节：上游 `switch.js:26-53` 点击先查 `disabled/loading/changing`；`beforeChange` 成功后才 `setChecked(next)`，reject 则不切换；`onChange` 返回 Promise 时期间 `changing=true`、显示 SpinIcon、应用 `adm-switch-disabled` 类；`aria-disabled` 仍只跟 `disabled/loading`（`:16,64,69`）；Promise reject 仅结束 changing，不回滚 checked。
- `ant-mobile/switch.go` 新增 `SwitchBeforeChange(fn func(next bool, done func(ok bool))) SwitchOption`、`SwitchOnChangeAsync(fn func(checked bool, done func(err error))) SwitchOption`；旧 `SwitchOnChange`/`SwitchOnChangeValue` 与 `SwitchLoading`/`SwitchDisabled` 全部保留。异步阶段内部 `changing` 信号与静态 loading 合流：任一为真时转圈（复用既有 SpinIcon 16ms 重绘）、整颗 Switch 40% 淡化、点击/键盘切换拦截；`aria-disabled` 不因 changing 置 true，changing 中仍 Focusable。
- 语义：beforeChange 点击即 changing（信号仍旧值），`done(true)` 才写 next 并运行同步/异步回调，`done(false)` 保持原值、无回调；成功路径模拟上游先结束旧 changing 再切换，若还有异步 onChange 则再进入 changing 直到异步 done。异步 onChange 顺序固定：先更新信号 → 旧同步回调（onChangeValue 优先，否则 onChange）→ changing=true → 异步回调；`done(nil)`/`done(err≠nil)` 都只结束 changing、不回滚；`done` 幂等（sync.Once）。`done` 可在任意 goroutine 调用：内部检查 `atomic.Bool disposed` 后 `c.Post` 回主线程，再检查 disposed 才写信号；组件卸载/窗口关闭后迟到 done 直接忽略。beforeChange 等待中信号若已被程序化写成 next，则按上游 usePropsValue 不重复切换/不触发 onChange。

### 286.2 实测、测试与边界

- 实测：转圈旋钮 14×14 主色弧像素 idle=0 → changing/loading >0 → 恢复后 0；changing 期间 `tt.Timers()>0`，完成后 `Timers()==0`、`FrameRequested()==false`；40% 淡化使轨道亮度在 changing 时明显上升、done 后恢复；挂起中重复点击与 Space 不改值、不再进 beforeChange/不重复异步回调；`done(err)` 后 checked 保持切换后的 true、转圈结束且可继续点击；beforeChange 真→异步回调期间转圈/拦截持续；access `Disabled=false && Focusable=true`（changing），静态 disabled/loading 为 true。
- 新增 `ant-mobile/uiux_switch_async_test.go`（4 个测试函数、18 个子测，含像素/定时器、跨 goroutine done、卸载与关窗后迟到 done、beforeChange→async 串联、aria）。`go test ./ant-mobile -run 'Switch'` 与完整 `go test ./ant-mobile -count=1` PASS；`go test ./ant-mobile -run TestMobileScreenshots` PASS，golden 未改。`-race` 因本机 runtime/cgo stddef.h 缺失未能构建（环境限制，跨线程路径用 goroutine 测试覆盖）。
- 边界：`SwitchLoading` 仍是构建期静态 bool（无运行时 loading 信号；静态 loading 点击本就拦截）；changing 由异步流程驱动；done(err) 错误对象仅用于完成，不打印/不回滚（与上游一致）；未测真实网络异步时序/读屏人工验收；整体 goal active。

## 287. Round 260 续 4：Tabs 富标题与 JumboTabs 面板保活（2026-12-28，goal round 4）

### 287.1 对照与实现

- 承接 `.audit/r257/audit-mobile-props.md` 第 5 节与 §279 边界：上游 `tabs.d.ts:3-10` 的 `title: ReactNode`、`forceRender`、`destroyOnClose` 及 `utils/should-render.js` 默认 visited 保活；上一轮 Tabs/CapsuleTabs 已保活，但 JumboTabs（`misc.go`）仍用 `ui.Dynamic` 重建内容，Tabs 家族标题仍只接受字符串。
- `ant-mobile/tabs.go` 将内部 `tabsContentPanels` 从 `items []string` 泛化为 `count int`，Tabs/CapsuleTabs/JumboTabs 共用：每页常驻 `RoleTabPanel`、visited 懒构建、默认切走保活、ForceRender 首帧预构建仍隐藏、DestroyOnClose 切走销毁/切回重建、ForceRender 优先、Hidden+AccessHidden（不占布局/不绘制/不可聚焦/不读屏）。`ant-mobile/misc.go` 新增 `JumboTabsForceRender([]bool) JumboTabsOption`、`JumboTabsDestroyOnClose([]bool) JumboTabsOption`（逐页 `[]bool`，缺省 false）并接入 helper。
- 新增富标题 Option：`TabsTitleContent(fn func(index int) ui.Element) TabsOption`、`CapsuleTabsTitleContent(...) CapsuleTabsOption`、`JumboTabsTitleContent(...) JumboTabsOption`。未传/nil 回退原 `ui.Text` 像素路径；自定义标题槽施加可继承样式（Tabs 17px/行高25px 选中主色/非选中正文色；Capsule `tok.FontSize7` 选中白字/非选中正文色；Jumbo 17px/行高24px/左右4px padding，Description 保留），节点自身显式样式优先；`items[i]`/`JumboTab.Title` 始终保留为 `RoleTab.Label` 与可访问名。Tabs 的 `labelWidths` 改为自定义槽实际宽度，stretch 等分与 auto 墨条宽度/居中按实际测量；回调返回零值 `ui.Element{}` 时槽内回退原文本。

### 287.2 测试、基线与边界

- 新增 `ant-mobile/uiux_tabs_rich_jumbo_test.go`：`TestUIUXMobileJumboTabsContentPersists`、`...ForceRender`、`...DestroyOnClose`（默认保活/预构建隐藏/销毁重建/force 优先/隐藏页不布局不可聚焦不读屏/点击键盘保留状态），`TestUIUXMobileTabsRichTitle`（Tabs/CapsuleTabs/JumboTabs 自定义 Badge/图标/文字节点、选中主色、禁用、RoleTab Label 保持、点击/方向键），`...StretchAndInk`（stretch/墨条测量），`...Fallback`（nil/零值返回回退逐像素）。`go test ./ant-mobile -run 'Tabs|Capsule|Jumbo'` 与完整 `go test ./ant-mobile -count=1` PASS；既有 persist 测试无需改断言；移动端 golden 不变。
- 边界：标题槽只继承字体/行高/颜色，`SingleLine` 不继承（长标题需 builder 自行设或内部截断）；`Tabs` 的 `autoScroll=false` 与 `direction` 仍未映射；未为 Capsule/Jumbo 富标题单独新增横向滚动回归（复用实际 wrap 宽度测量，现有 motion 测试通过）；未做 TitleContent 标题内交互子控件的键盘事件接管（沿用按钮整体点击）；未测真实触摸/读屏；整体 goal active。

## 288. Round 260 续 5：Input / TextArea / SearchBar 软键盘 Traits 映射（2026-12-28，goal round 4）

### 288.1 对照与实现

- 承接 `.audit/r257/audit-mobile-props.md` 第 7 节：上游 `input.js:88,99-107` 有 `enterKeyHint/inputMode/autoCapitalize/autoCorrect/autoComplete/onPaste`；`text-area.d.ts:4-19` 有 `enterKeyHint` 等；`search-bar.js:81-124` 内部固定 `enterKeyHint:'search'`（`:105`）。MyGo beta.14 的 `TextInputElement`/`TextAreaElement` 已有 `Keyboard`、`ReturnKey`、`Capitalize`、`Autocorrect`、`Autofill`、`OnPaste`（`ui/keyboard.go:73-135`、`ui/textlimit.go:27,36`），只缺 ant-mobile 的公开选项。
- `ant-mobile/input.go` 新增 13 个 Options：
  - Input：`InputKeyboard(ui.KeyboardKind)`、`InputReturnKey(ui.ReturnKeyKind)`、`InputCapitalize(ui.CapitalizeKind)`、`InputAutocorrect(bool)`、`InputAutofill(ui.AutofillKind)`、`InputOnPaste(func(text string) bool)`。
  - TextArea：`TextAreaKeyboard`、`TextAreaReturnKey`、`TextAreaCapitalize`、`TextAreaAutocorrect`、`TextAreaAutofill`、`TextAreaOnPaste`（参数/语义同上，透传 MyGo TextArea 能力）。
  - SearchBar：`SearchBarReturnKey(ui.ReturnKeyKind)`；`searchBarConfig` 默认 `returnKey=ui.ReturnSearch`，构建时固定 `.ReturnKey(cfg.returnKey)` 对齐上游搜索键，可显式覆盖（`ReturnDefault` 还原 MyGo 默认）。
- 所有 Input/TextArea traits 采用 `*Set` 标记：未传不调用 MyGo setter，保持默认（KeyboardDefault/ReturnDefault/CapitalizeDefault/AutocorrectDefault/AutofillNone）；不触碰现有密码/只读/禁用/行数/清除/焦点/视觉。`OnPaste` 返回 bool：true 表示接管（不改文本/选区/撤销），false 正常插入；nil/未传不挂载；非 nil 后 MyGo 在空剪贴板也启用 Paste 并调用 `fn("")`（godoc 说明，上游事件形态与本地 bool 返回差异已登记）。

### 288.2 实测、测试与边界

- Tester `tt.TextInputState().Traits` 实测（Light390 宽 focus 后）：Input 默认 `Keyboard=0 ReturnKey=0 Capitalize=0 Autocorrect=0 Autofill=0 Secure=false Multiline=false Active=true`；全选项组合 `Keyboard=3(Decimal) ReturnKey=5(Send) Capitalize=3(Sentences) Autocorrect=2(Off) Autofill=4(OneTimeCode)`；TextArea 默认同零值且 `Multiline=true`，组合 `Keyboard=1(Email) ReturnKey=4(Search) Capitalize=2(Words) Autocorrect=1(On) Autofill=8(Address)`；SearchBar 默认 `ReturnKey=4(ReturnSearch)`，6 种 ReturnKey 值均可覆盖（含 ReturnDefault=0）；`InputPassword` 仍 `Secure=true` 且密码值不进输入法 Text。遍历验证 8 个 KeyboardKind/6 ReturnKey/5 Capitalize/2 Autocorrect/11 Autofill。默认与全选项组合在初始/聚焦后的整图像素一致（无视觉变化）。
- 编辑回退：Input 组合下 `"ab"+Left+"X"→"aXb"`，Enter 仍触发 OnEnterPress/OnSubmit 各一次并保持焦点；TextArea 组合下 Enter 仍换行、`TextAreaOnEnterPress` 一次、Left/X 编辑正常（ReturnKey 只改 Traits）；Input/TextArea OnPaste：空剪贴板注册后调 `fn("")` 且不插入；true 接管（值保持 `"hi"`）不插入；false 正常插入（`"hithere"`）；nil 与未传整图一致。
- 新增 `ant-mobile/uiux_input_keyboard_test.go`（5 个测试函数：Input/TextArea KeyboardTraits、SearchBarReturnKeyTraits、InputOnPaste、TextAreaOnPaste）；`go test ./ant-mobile -run 'Input|TextArea|SearchBar'` 与完整 `go test ./ant-mobile -count=1` PASS；移动端 golden 不变。
- 边界：MyGo 无 `previous`/`enter` ReturnKey 常量与 `inputMode:none` 对应语义，分别用 ReturnDefault/KeyboardDefault 回落并注明；HTML `autoComplete` token 不按字符串透传，改为明确 `AutofillKind`；`onCompositionStart/End`、`onKeyDown/Up` 事件对象未映射；TextArea 的 keyboard/capitalize/autocorrect/onPaste 为本地加法透传（上游未声明）；未做真实手机软键盘验收；整体 goal active。

## 289. Round 260 续 6：Popover / Popconfirm 箭头去除 1px 描边（2026-12-28，goal round 4）

### 289.1 对照与实现

- 承接 §273 遗留“箭头边界”：Round 258 面板已去描边并切三层阴影，但 `ant/overlay.go::drawPanelArrow` 仍对 Popover/Popconfirm 传 `t.Border` 并 `StrokePath` 1px 灰线（Tooltip 原先已传 Transparent）。上游 `tooltip/style/index.js:105-107` 与 `popover/style/index.js:84-85` 均显式 `arrowShadow:false`，`style/roundedArrow.js` 的箭头本体只有 bg 填充 + clip-path，无 1px 描边；柔和轮廓来自根节点 `dropShadowPopover`（`popover/style/index.js:44`）。本地三层阴影在箭头后方已提供 247–249 阴影底，无需硬灰轮廓。
- `ant/overlay.go::drawPanelArrow` 去掉 `border` 参数与 `p.StrokePath`，三个调用点（Tooltip、Popconfirm、Popover）同步只 `FillPath(arrowPath, bg)`；亮/暗色都不再单独描箭头灰线（面板暗色 1px 边框仍保留）。保留方向、位置、12px 偏移夹取、圆角轮廓（外弧4/尖弧2）、基线内 1px 叠合与面板 bg 填充。ContextMenu 不使用箭头，未改。未额外叠伪阴影（上游 `arrowShadow:false`，避免重新引入硬轮廓）。

### 289.2 实测、测试与基线

- 实测 Light 480×260（Popover 与 Popconfirm 一致）：箭头四行行首阴影底 R=249/248/247/247，白色箭头填充 255 的亮核为 2/4/6/8 宽，全行最大“比行首阴影更暗”仅 1；旧实现四行各有 4 个暗轮廓像素且亮核为轮廓形。暗色：底 20、箭头填充 31、面板边框 66；箭头区最高像素 31，无 66/55/52 旧描边/抗锯齿像素，交接行中心为 31，边框 66 仅留在两侧；暗/亮交接均无灰线/裂缝。
- `ant/uiux_popover_panel_arrows_test.go` 适配新规范（亮核 `##/####/######/########` + 每行禁止比阴影底暗 >2、旧实现必失败），新增 `ant/uiux_popover_arrow_clean_test.go::TestUIUXPopoverArrowNoHardStroke`（Popover/Popconfirm × Light/Dark 四子测）；RED 用 `git stash push -- ant/overlay.go` 回退旧实现后两个测试均 FAIL，恢复后 PASS。`go test ./ant -run 'Popover|Popconfirm|Tooltip|PanelArrow|Arrow'`、完整 `go test ./ant -count=1`、`golangci-lint run ./ant/...` 均通过；`ant/uiux_panel_shadow_test.go` 过期注释同步更新。
- 逐示例 golden：**恰好 20 张变化**（5 组 × 4 主题组合）：`feedback-13-*`（确认文案/Popconfirm）、`feedback-15-*`（文字提示与气泡确认，仅 Popconfirm 箭头变、Tooltip 箭头不变）、`feedback-16-*`、`feedback-33-*`（Popover）、`theme-05-*`（Locale 文案替换/Popconfirm）；每张 diff bbox 仅 17×7 或 18×7（42–54 像素），均为箭头局部；其余 1536 张逐字节不变。移动端 16 张固定 golden 不变。基线已按 `.audit/r259-new` 重渲染并核对更新；`TestControlScreenshots` 全过见 §290。
- 边界：未额外绘制箭头 drop shadow（依赖面板阴影底）；Dark 无独立箭头描边（面板边框保留）；未测 HighContrast 逐像素与四方向新像素断言（方向/旋转/夹取未动，既有 Tooltip/PanelArrow 测试全过）；未测紧凑档自定义像素（间距不影响 DIP 箭头几何）；整体 goal active。

## 290. Round 260 最终验证、基线与后续（2026-12-28）

- 全量 `go test ./... -count=1 -timeout 480s`：**全部通过**（ant 44.172s、ant-mobile 70.294s、samples 71.872s、samples/mobile 2.729s、docs/tutorial 65.399s、gallery 11.374s、gallery-mobile 4.022s、habit-mobile 23.424s、tools/docsite 44.984s、tools/pages 11.588s，其余包均 ok）。各子智能体完成后先各自跑过目标回归与完整 ant/ant-mobile；Lead 在集成工作区复跑 `go test ./ant`(23.537s)、`go test ./ant-mobile`(53.596s) 与完整全仓。
- 静态/门禁：`gofmt -l ant ant-mobile internal samples gallery tools` 空；`go vet ./...` 无输出；`go run ./internal/check` 通过；`git diff --check` 无输出；`golangci-lint run ./...` **0 issues**；`go run ./tools/tokens -out tokens -check` 最新；`tools/docsite` 统计与覆盖检查全过（构造数 147 / 控件页 105 / 示例片段 389 不变）。
- API 基线：`api/ant.txt` 本轮无变化（箭头函数未导出）；`api/ant-mobile.txt` 已重生，新增兼容导出 **30 个**：Input 6 + TextArea 6 + SearchBarReturnKey、JumboTabsForceRender/JumboTabsDestroyOnClose/JumboTabsTitleContent、TabsTitleContent、CapsuleTabsTitleContent、Picker 5、DatePicker 5、SwitchBeforeChange/SwitchOnChangeAsync；另含 `ListItem` 的 6 个新字段（Children/DescriptionContent/ExtraContent/ArrowContent/Clickable/HideArrow）。重生后不带 `-w` 的 apidiff 对 ant 与 ant-mobile 均无输出（无 Incompatible），`api/internal.txt` 未动。
- 视觉基线：逐示例 1556 张中仅 §289 的 20 张箭头局部更新，其余 1536 张不变；移动端 16 张固定 golden 不变；`gallery`/`gallery-mobile`/`samples/mobile` 全过。示例更新（`samples/mobile/demos.go`/`demos_extra.go`/`demos_more.go`/`demos_official.go`）：ListDemo 增加 Children/ExtraContent 行（消息通知 Switch 行、HideArrow 可点行）、InputBasicDemo 增加邮箱键盘示例、SearchBar 加 ReturnSearch、TextAreaOfficial 加 Traits 选项、SwitchCheck 加异步 Options（nil 回退）、PickerDemo/DatePickerDemo 显式默认按钮文案与回调（保持既有「取消」「确定」示例测试通过）、Tabs/JumboTabs/CapsuleTabs 加富标题与生命周期 nil Options（默认外观不变）。
- 子智能体与 Lead 分工：`fix-mobile-list-rich`（§284）、`fix-mobile-picker-actions`（§285）、`fix-mobile-switch-async`（§286）、`fix-mobile-tabs-rich-jumbo`（§287）、`fix-mobile-input-keyboard`（§288）、`fix-desktop-arrow-stroke`（§289）在互不重叠文件实现并各自补回归；Lead 完成示例接线、API 基线、golden 重渲染核对、全仓集成、静态门禁与台账。全部子智能体已 inactive，临时 probe 已清理（工作区仅保留 6 个新测试文件，无未跟踪临时文件）。
- 拆分提交（每任务一提交并推送 `origin/main`）：List.Item 富内容；Picker/DatePicker 回调与文案；Switch 异步；Tabs 富标题/JumboTabs 保活；Input 软键盘；桌面箭头去描边；移动端示例展示；API 基线；本台账文档。
- 仍保留 backlog（整体 goal active）：Tree 子树展开高度 200ms / Tooltip 离开 100ms（均受 MyGo 上游能力边界）、Notification 共享容器过渡（低收益）、ContextMenu 无箭头（已核实，原 backlog 项实际为 Popover/Popconfirm 箭头并已于 §289 关闭）、Popconfirm 可选 hover trigger、DatePicker `min/max/precision/filter/tillNow/renderLabel`、Picker `renderLabel/mouseWheel`、List Item 节点化 Title、Tabs `autoScroll=false`/`direction`、Popup `afterShow/afterClose/destroyOnClose`、PullToRefresh 阶段文案/headHeight、Stepper allowEmpty/stringMode、NavBar 自定义 back 节点、Card/Checkbox/Radio 富槽位、Form 校验引擎与 rules、PageView/Swiper 过冲与真实触摸；以及真实读屏/触屏/高对比/RTL 人工验收。整体目标继续保持 active。

## 291. Round 261 续 1：ant-mobile DatePicker 最小值/最大值/精度（2026-12-28，goal round 5）

### 291.1 对照与实现

- 承接 `.audit/r257/audit-mobile-props.md` 第 2 节：上游 `date-picker.js:12-17` 默认 `min=今年-10`、`max=今年+10`、`precision='day'`，`:34-41` 把选中值夹到范围，`date-picker-date-utils.js:50-52` 按 precision 过滤候选列，`date-picker.d.ts:9-21` / `date-picker-view.d.ts:9-19` 暴露 min/max/precision。旧本地固定年/月/日三列、年列当前年±10，超界外部值只扩展年份列。
- `ant-mobile/picker.go` 新增：`type DatePickerPrecisionKind string` + `DatePickerPrecisionYear("year")`/`DatePickerPrecisionMonth("month")`/`DatePickerPrecisionDay("day")`；`DatePickerPrecision(DatePickerPrecisionKind) DatePickerOption`、`DatePickerMin(time.Time) DatePickerOption`、`DatePickerMax(time.Time) DatePickerOption`。零值/未知精度（含未实现的 hour/minute/second/week/quarter 字符串）归一为 Day；zero-time 的 Min/Max 视为未设置该项；多次传取最后一次，传零值清除。
- **默认兼容 vs 显式严格（重要设计决定）**：既有 `TestDatePickerExternalYearOutsideInitialRange` 锁定默认无 Min/Max 时外部写 2060/1990 必须保留原值并扩展年份列；因此未显式设置有效 Min/Max 时保留旧默认（年列当前年±10、月日完整，超界只扩展年列、不夹断不写回），与上游默认严格夹取存在明确兼容差异并写入 godoc。显式设置 Min 或 Max 任一项进入严格模式：缺省一侧回退当前年-10（1/1）/当前年+10（12/31）；按 precision 比较闭区间（Year 比较年、Month 比较年月、Day 比较日历年月日并忽略时分秒；边界均含）；`min==max` 或 `min>max` 收敛为单点（显式 Min 优先取 min，仅显式 Max 时取 max），不 panic。
- 候选联动：年列 `min.Year..max.Year`；最小/最大年份月列收紧（中间年份 1..12）；最小/最大年月日列收紧并按当月天数收缩；切年/切月把已选月/日夹入新范围。Year 只显示年列、输出所选年 1/1 00:00:00；Month 两列、输出当月 1 日 00:00:00；Day 三列并保留输入/草稿的时分秒与 location（兼容旧行为）。`DatePicker` 仅在草稿层夹取，确认时写回、取消不改 value；`DatePickerView` 零值初始不写回，显式范围下初始非零超界构建期静默夹取写回（不回调），后续外部 Set 超界夹取写回并按旧 OnSelect→OnChange 各一次，范围内原值保留。既有 OnConfirm/OnCancel/OnChange/OnSelect、按钮文案/loading/滚轮/键盘/ARIA 未动。

### 291.2 测试、基线与边界

- 实测（Light390 宽，新测试 `ant-mobile/uiux_datepicker_range_test.go`）：`min=2026-03-15,max=2026-04-10` 初始 `2026-03-20` → 年 `[2026]`、月 `[3,4]`、三月日 `[15..31]`、四月日 `[1..10]`；点 21 日→`2026-03-21`、End→`03-31`、切 4 月→`04-10`、Home→`04-01`、切回 3 月→`03-15`。跨年 `2025-11-20..2026-02-10` 初始 `2025-12-15`：切 2026→`2026-02-10`、切回 2025→`2025-11-20`、切 12 月→`2025-12-20`。Precision：Year 选 2026→`2026-01-01 00:00:00`；Month 选 4 月→`2025-04-01`、切 2024 年→`2024-05-01`；Day 保留 `09:15:30`。DatePickerView 外部 Set `2027-01-02 05:06:07`→`2026-04-10 05:06:07`、`2025-12-31 23:59:59`→`2026-03-15 23:59:59`，回调各一次且看到夹取结果，`2026-04-05 01:02:03` 原值保留。滚轮拖 17→16 日、重复下拖停在 15 日不越界。
- 默认几何/像素：取消按钮 `{4,4,48.3077,37.5411}`、标题 `{162.6923,12,64.6154,21.5411}`、确定 `{337.6923,4,48.3077,37.5411}`、三列各 `{Y46.5411,H253.4589,W130}`；默认与零值/未知精度、显式完整年份范围整图逐像素一致。`go test ./ant-mobile -run 'Picker|DatePicker' -count=1` 与完整 `go test ./ant-mobile -count=1` PASS；既有 DatePicker 外部年范围测试保持继续通过；golden 默认渲染预期/实测不变（本轮最终验证 1556 张通过）。
- 边界：未实现 hour/minute/second、week、quarter 列与常量，传入按 Day 回退；未实现 filter/tillNow/renderLabel；默认不显式给 Min/Max 的兼容模式偏离上游严格默认（为保留既有外部大年份行为）；Day 保留时分秒而 Year/Month 归零；比较按各自 time.Time 的日历字段，不做跨时区瞬时换算；未测真实滚轮触摸/读屏；整体 goal active。

## 292. Round 261 续 2：ant-mobile NavBar 自定义返回区（2026-12-28，goal round 5）

### 292.1 对照与实现

- 承接 `.audit/r257/audit-mobile-props.md` 入榜外第 5 条：上游 `nav-bar.d.ts` 的 `back?: ReactNode`、`backIcon?: boolean | ReactNode`；`nav-bar.js` 在 `mergedBackIcon` 为真时画 `.adm-nav-bar-back-arrow`，`backIcon={false}` 整个 arrow span 不渲染；`nav-bar.css` back 为 `padding:6px 0;margin-right:16px` 的弹性行，arrow 24px + 4px 右距。旧本地只有 `NavBarBackIcon(svg string)`，不能隐藏箭头或整体替换返回节点。
- `ant-mobile/navbar.go` 新增 3 个 `NavBarOption`：`NavBarBackContent(func())`（`NavBarBack(true)` 时完全替换返回按钮内部默认箭头+文案，任意图标/头像/Badge/文字；外层 padding/margin、OnBack、键盘、RoleButton、读屏名保持）；`NavBarBackIconContent(func())`（仅替换箭头槽节点，可与返回文案并存，槽保留 4px 右距、节点按自身尺寸布局）；`NavBarBackArrow(bool)`（默认 true；false 对应 `backIcon={false}`，整槽省略 24px 箭头+4px 右距，只保留文字返回/点击/读屏名）。优先级：BackContent > BackIconContent > BackIcon(svg) > 默认 IconLeftOutline；BackContent 生效时不渲染箭头槽，BackArrow(false) 时不渲染/不调用任何箭头内容；`back=false` 时三个新 Option 均不生效、闭包不调用。默认 `cfg.backArrow=true`，旧路径代码/视觉逐像素不变。
- 交互/可访问性：外层返回按钮保留 `RoleButton`/Focusable/Label（backText 或 Locale NavBarBack）；BackContent 下 backText 只作可访问名、不再画成可见文字（对应上游 `back` 内容在 aria-hidden span，外层提供标签）。MyGo 最内层命中：内嵌按钮点击/Enter 只触发自身、不触发 OnBack；外层 padding 区域点击或外层 Enter/Space 只触发 OnBack 一次。未测量/未新增的异常：BackArrow(false) 且无文案、无 BackContent 时上游为空宽 0，本地为保住 NavBarBack(true) 的可点击性补 24×24 透明最小命中区（唯一有意偏离，godoc 说明）。

### 292.2 实测、测试与边界

- 实测（Light390×60）：旧默认（箭头+「返回」）按钮 `{12,4.5,58,36}`、标题 `{159,10.62,72,23.76}`——与测试内复刻旧实现整图/`AccessAll`/几何完全一致（无返回/箭头+文案/箭头无文案/自定义 SVG 四种）。`BackArrow(false)+「返回」`：标题位置不变；按钮 `{12,6.60,30,31.80}`，宽 = 旧宽−28（24+4 槽省略），点击/Enter/Space 均触发 OnBack 一次。`BackArrow(false)` 且无文案：整图与「无返回」一致，但按钮仍为可聚焦 RoleButton、读屏名 Locale NavBarBack、`{12,10.5,24,24}`、点击/Enter/Space 有效。`BackContent`（20px 图标+Badge「3」+「我的」）：按钮 `{12,6.5,71.28,32}`、标题位置不变、像素差异只在左区；BackText 改名只改读屏名。`BackIconContent` 放 24px 默认箭头整图与旧默认相同；20px 图标使按钮比旧少 4px、标题不动。
- 新增 `ant-mobile/uiux_navbar_back_test.go`（默认四种回退、BackContent/BackIconContent/BackArrow、空返回区、嵌套控件、back=false 不生效、标题/读屏布局）；`go test ./ant-mobile -run 'NavBar' -count=1` 与完整 `go test ./ant-mobile -count=1` PASS；默认 golden 不变（新 Options 未在示例使用/示例用默认回退）。
- 边界：空返回区 24×24 命中区为本地有意的可访问性补丁；外层 RoleButton 带 Label 时 MyGo 可访问树只暴露外层（与上游 aria-hidden 对应），内层控件可 Find/Focus 但不能单独进读屏树；BackContent 极大宽度仍受既有左区 flex:1 约束；未测真实触摸/读屏/高对比；整体 goal active。

## 293. Round 261 续 3：ant-mobile Card 标题/图标/额外区节点化（2026-12-28，goal round 5）

### 293.1 对照与实现

- 承接 `.audit/r257/audit-mobile-props.md` 入榜外第 7 条：上游 `card.d.ts:4-16` 的 `title/icon/extra: ReactNode`（还有 headerStyle/bodyStyle/className 等）；旧本地只能 `CardTitle/CardSubtitle/CardExtra/CardFooter/CardIcon(svg)`。`ant-mobile/card.go` 新增 5 个闭包 `CardOption`：`CardTitleContent(func())`、`CardSubtitleContent(func())`、`CardExtraContent(func())`、`CardFooterContent(func())`、`CardIconContent(func())`；非 nil 优先于对应字符串/旧 SVG，并以其存在启用 header/footer；nil 回退旧字符串路径（旧 `CardIcon("...")` 单独仍不创建 header）。空闭包视为已提供槽位，空槽请传 nil（godoc 已注明）。
- 样式：标题槽继承 `15px/700/行高1.4/tok.Text`，副标题/页脚 13px/15px Weak，extra 保持本地旧实际样式 `13px tok.Text`（旧实现非 List 的弱色 15px），自定义 extra 槽另有 `MaxWidth(50%)/MinWidth(0)/Wrap(true)/Justify(End)` 右对齐换行；旧 `CardExtra` 字符串仍走原 SingleLine；标题/副标题/页脚自定义槽不套 SingleLine，可由内容自行折行。图标槽 `MinWidth(dip18)/Shrink(0)` 居中、文本色继承，18 DIP 图标与旧 18DIP `CardIcon` 的 gap 8/垂直中心 0 完全一致，>18 按内容撑开。`CardOnClick/OnHeaderClick/OnBodyClick/CardAriaLabel/Flush/Bordered/Background/RadiusDIP` 与阴影全保留。
- 点击：MyGo 最内层命中——ExtraContent 中 Button 只触发自身（header/root=0），Switch 只触发自身（不误触 header/root），无自身处理器的 Badge 按各层命中触发 header+root；点标题/header、点 body 的原语义不变。可点 Card 仍为 RoleButton（未改为 RoleLink），因此嵌套 Button/Switch 读屏树仍受 MyGo presentational 边界限制（指针可达、不冒泡，读屏不单独暴露）；仅自定义槽且无旧字符串时可点 Card 自动名只回退旧 title/subtitle/footer，需用 CardAriaLabel。

### 293.2 实测、测试与边界

- 实测 Light390：18 DIP 自定义 icon `{12,13.5,18,18}`、title X=38 → deltaX 26/gap 8/垂直中心差 0，整图与 `CardIcon(IconHeartOutline)` 一致；22 DIP icon X=12→title X=42（delta 30、gap8）；Badge icon `{14.36,15.5,13.28,14}`、title X=38（slotW18）。长标题 `{12,12,366,42}` 两行；长 extra `{195,12,183,34.32}`；两者共存 title `{12,12,175,84}`、extra `{195,36.84,183,34.32}`、gap8、无重叠/越界。旧字符串 vs 同内容自定义 `ui.Text`（title/subtitle/extra/footer 各自/合并）整图逐像素一致；节点显式 24px/Primary/Weight400 生效。Flush 下自定义标题/页脚仍有 12px 内边距。
- 新增 `ant-mobile/uiux_card_slots_test.go`（7 个顶层/6 个子测：节点、回退、icon 槽、换行、点击、本地扩展组合、旧基线）；`go test ./ant-mobile -run 'Card' -count=1` 与完整 `go test ./ant-mobile -count=1` PASS；旧 Card 测试与 golden 不变。
- 边界：未加 headerStyle/bodyStyle/className、未加 `func() ui.Element` 返回值槽位（其余 Content 槽位沿用 `func()` 惯例，无零值 Element 回退）；旧字符串路径仍有 SingleLine；可点 Card 嵌套控件读屏不可单独暴露；未测真实触摸/读屏；整体 goal active。

## 294. Round 261 续 4：ant-mobile Checkbox / Radio 富标签节点（2026-12-28，goal round 5）

### 294.1 对照与实现

- 承接 `.audit/r257/audit-mobile-props.md` 入榜外第 6 条：上游 `checkbox.d.ts:14-16` / `radio.d.ts:13-15` 的 `children?: ReactNode`；旧本地 Checkbox/Radio 标签只能字符串。`ant-mobile/checkbox.go` 的共享 `checkConfig` 加 `labelContent`，新增 `CheckboxLabelContent(func() ui.Element) CheckboxOption` 与 `RadioLabelContent(func() ui.Element) RadioOption`（共享 `checkRow` 标签槽）；非 nil 优先于 `label` 字符串，nil 回退旧 `ui.Text(label)` 路径；回调返回零值 Element 时移除空槽并回退旧文本（整图逐像素一致）；`CheckboxGroup`/`RadioGroup` 的 `checkRow` 参数补 nil，组行为完全不变。
- 标签槽：仍在原标签位置，保留 8px 前间距、17px 字号、25px 行高、普通文字色（选中不改色，显式样式优先），不设 SingleLine，内容自然撑开/换行；row 参与 Shrink、MaxWidth(Fill) 限宽，窄宽可折行；CheckboxBlock(true) 富标签行仍撑满；Disabled 时标签槽 40% 淡化、整行点击/键盘/内嵌控件被拦截（disabled 级联）。读屏：保持既有 RoleCheckBox/RoleRadio，`label` 非空时 Label 严格等于 label 字符串（不被富节点可见文字/Badge 数字替换）；空 label 按 MyGo 取子文本，只有图标/Badge 时用 `CheckboxAriaLabel`/`RadioAriaLabel`；Checkbox 半选 Mixed 保留。
- 嵌套控件：探针确认标签内 Button 点击只触发自身（btnClicks=1），不切换外层 Checkbox/Radio、不触发外层回调；点外层富文字仍切换。MyGo 按 ARIA 将 RoleCheckBox/RoleRadio 子树视为 presentational，嵌套 Button 不会单独出现在读屏树（未改用 List 的 RoleLink 方案以免破坏复选框/单选语义；godoc 已说明不要把嵌套交互作为唯一入口）。

### 294.2 测试、基线与边界

- 实测/新增 `ant-mobile/uiux_check_radio_rich_test.go` 8 个测试：Checkbox/Radio 富标签（Icon+Text+Badge）可见与标签点击切换、键盘 Space/Enter、Disabled 淡化/拦截、nil/零值回退整图一致、空 label 可访问名、长文本折行/Block、组仍正常、内层 Button 不误触且读屏 presentational 行为；`go test ./ant-mobile -run 'Checkbox|Radio|Check' -count=1` 与完整 `go test ./ant-mobile -count=1` PASS；旧 Checkbox/Radio/A11y/pixel 测试与 golden 不变。
- 边界：未新增组级逐项富标签 API（CheckboxGroup/RadioGroup 仍 []string）；`RadioLabelContent` 直接传给 RadioGroup 时同一闭包应用到每个条目（逐项不同需直接组合 Radio，godoc 写明）；无 ReadOnly Option 未测；嵌套交互读屏不可单独暴露；未新增方向键导航；未测真实触摸/读屏；整体 goal active。

## 295. Round 261 续 5：ant-mobile Tabs `autoScroll`（仅 header 变动禁用）（2026-12-28，goal round 5）

### 295.1 对照与实现

- 承接 `.audit/r257/audit-mobile-props.md` 第 5 节与 §287 边界：上游 `tabs.d.ts:19-24` 的 `autoScroll?: boolean` 是 experimental，注释为 “Support disabled auto scroll when Tabs header content change”；`tabs.js:84-153` 的 `animate(immediate, fromMutation)` 仅在 `fromMutation=true`（MutationObserver 回调）时受 `props.autoScroll !== false` 限制，`:154-169` 初始 mount、activeKey 变化、resize 三处均为 `fromMutation=false`。CapsuleTabs/JumboTabs 上游 props 无 autoScroll（其 `use-tab-list-scroll.js` 无此参数），本地不为它们添加。
- `ant-mobile/tabs.go` 新增 `TabsAutoScroll(b bool) TabsOption`，`tabsConfig.autoScroll` 默认 true（未传/true 与原代码路径等价）。Effect 中记录 `autoScrollInited`、上次 selected、视口宽/窗口宽签名；首帧初始定位、selected/键盘变化、resize（视口签名变化）允许 `ScrollTo`；初始化后 selected 未变且视口未变（header 宽度/富标题文字变化 → 本地等价 MutationObserver 的 fromMutation=true）在 autoScroll=false 时跳过 `ScrollTo`，仅更新布局/墨条/遮罩；手动拖动/滚轮横向滚动、点击可见页签始终正常。`autoScroll=true` 时条件恒真，与旧实现逐字等价。

### 295.2 实测、测试与边界

- 实测（Light390，宽页签溢出）：默认与 `TabsAutoScroll(true)` 选 idx6：参考页签 X `300→7.5`、scroll X `292.5`、选中项居中 `157.5..232.5`、墨条中心 `195.5`，两者整图逐像素一致；`TabsAutoScroll(false)` 选 idx6 首/选中仍滚到 X=292.5（对齐上游 fromMutation=false）；键盘 6→7/7→8 每步滚 75px、选中/焦点/内容/墨条/OnChange 正常；手动滚轮 +60/−120、触摸拖动 217.5→137.5（scroll X +80）正常。header 标题变长：false 下选中项 X 保持 274（不滚），true 下 274→166 并居中 195；选中项自身标题变长：false 下 scroll X 保持 274，墨条宽 32→103 随新测量更新；resize 390→300：false 下选中项 X 240→150 仍自动定位；静止后 `Animating=false`、`FrameRequested=false`、`Timers=0`。
- 新增 `ant-mobile/uiux_tabs_autoscroll_test.go` 5 个测试；`go test ./ant-mobile -run 'Tabs|Capsule|Jumbo' -count=1` 与完整 `go test ./ant-mobile -count=1` PASS；既有 Tabs/persist/rich/motion 全过，默认像素与 golden 不变。
- 边界：未做 `direction`（仍 LTR）；只给 Tabs 加 Option（Capsule/Jumbo 上游无此 prop）；resize 与 header 宽度同时变化时按 resize 允许滚动（对齐上游 resize fromMutation=false）；未测真实滚轮/触摸；整体 goal active。

## 296. Round 261 续 6：桌面 Popconfirm 可选 hover 生命周期（2026-12-28，goal round 5）

### 296.1 对照与实现

- 承接 `.audit/r257/audit-desktop-motion.md` §5 与 §290 边界：antd 6.7.2 `popconfirm/index.js:48-50` 默认 `trigger='click'` 并透传 trigger；`@rc-component/trigger@3.10.1 es/index.js:368-423` 仅 action 含 hover 才挂 hover 分支（`useAction.js:11-16` 只补 touch），antd 的 `trigger='hover'` 是纯 hover（click/focus 不打开）。本地原有 Popconfirm 只有 click/空格等；`ant/overlay.go` 新增 `PopconfirmHover() PopconfirmOption`（无参数，固定 100ms 进入/离开）。
- 重构共用 `hoverLifecycle` 双区悬停状态机（`PopoverHover` 改为复用同一 helper，`cancelOnOpen=false` 保持原语义；`PopconfirmHover` 用 `cancelOnOpen=true`）：anchorHover/panelHover、hoverOwned、enterTimer/closeTimer；进入锚点/面板延迟 100ms 打开并记 hoverOwned；离开双区延迟 100ms 关闭；锚点↔面板互移取消 close；进入延迟内离开撤销 enter；leave 期回到任一区域取消 close；只有 hoverOwned（悬停打开）会被离开关闭，click/Enter/Space/OnTriggerClick/自定义 click 打开不被 hover 误关；Esc 与点击外部由 `PopoverBase` 立即关闭；打开/关闭/卸载/cleanup 清 pending timer。
- 本地兼容差异（godoc 与 `PopconfirmHover` 注释明写）：保留原 pointer-release、Enter/Space、`PopconfirmOnTriggerClick` 与触发器 OnClick 路径，所以 hover 模式下点击/键盘仍可开合（悬停打开后点锚点按本地 toggle 收起），这是为了保留触发器可聚焦/键盘可操作；不是严格上游纯 hover。未新增 `PopconfirmOnCancel`/`OnClose`（原本无此 API，留作后续）；未加自定义 delay；面板视觉/箭头/阴影/危险色/最大宽度不变。

### 296.2 实测、测试与基线

- 实测（Light480×300）：`PopconfirmHover` 首次出现 loop=96ms（0ms 不开，窗口64–160ms）；离开锚点+面板首次消失 96ms（窗口64–176ms）；锚点→面板后 300ms 仍开；进入延迟内离开不幽灵开；leave 期回锚点/回面板取消关闭；Esc 立即关。`confirmOnce` → onConfirm=1；`cancelOnce` → onConfirm=0；面板按钮点击不触发触发器自身 OnClick；悬停开不调 OnTriggerClick；click/Enter 路径下 OnTriggerClick 计数 1→2→3、Esc 不再回调。定时器：初始0、enter pending1≤100ms、打开0、leave pending1、自动关后0、进入延迟内点击打开后0、`ui.Show(false)` 卸载后 pending enter/close 均0、重新挂载回到关且 hover 可开。默认不传 Option：hover 300ms 不开/timers=0；click 开、移出 300ms 仍开；click 外部关、取消不回调、确认仅一次、Esc/Enter/Space 旧行为全过。
- 新增 `ant/uiux_popconfirm_hover_test.go`；`go test ./ant -run 'Popconfirm|Popover|Tooltip' -count=1` 与完整 `go test ./ant -count=1` PASS；`golangci-lint run ./ant/...` 0 issues。示例 `samples/feedback/demo.go::OverlayDemo` 的 Popconfirm 加 `ant.PopconfirmHover()`（click 步骤仍通过），静态/交互后 1556 张 golden 全部保持通过（0 变化）。
- 边界：hover 模式保留本地 click/键盘（非上游严格 hover-only），已明示；固定 100ms 无自定义 delay；未新增 OnCancel/OnClose；未专门测辅助技术 AccessPress（既有路径未改，click/Enter 同槽覆盖）；未测真实 DPI/触摸/嵌套滚动；整体 goal active。

## 297. Round 261 最终验证、基线与后续（2026-12-28）

- 全量 `go test ./... -count=1 -timeout 480s`：**全部通过**（ant 26.611s、ant-mobile 43.886s、samples 41.501s、samples/mobile 4.019s、docs/tutorial 48.781s、gallery 7.948s、gallery-mobile 3.123s、habit-mobile 10.346s、tools/docsite 16.497s、tools/pages 6.136s，其余包均 ok）。集成期先复跑 `go test ./ant`(9.318s)、`go test ./ant-mobile`(21.178s)；最终全仓再次全绿。
- 静态/门禁：`gofmt -l ant ant-mobile internal samples gallery tools` 空；`go vet ./...` 无输出；`go run ./internal/check` 通过；`git diff --check` 无输出；`golangci-lint run ./...` **0 issues**；`go run ./tools/tokens -out tokens -check` 最新；`tools/docsite` 统计/覆盖检查通过（构造数 147 / 控件页 105 / 示例片段 389 不变）。
- API 基线：`api/ant.txt` 新增兼容 `PopconfirmHover`；`api/ant-mobile.txt` 已重生，新增 14 个兼容 Option/函数（Card 5、NavBar 3、DatePicker 3、CheckboxLabelContent、RadioLabelContent、TabsAutoScroll）+ `DatePickerPrecisionKind` 类型与 3 个常量（Year/Month/Day）；`api/internal.txt` 未动。重生后不带 `-w` 的 apidiff 对两包均无输出（无 Incompatible）。
- 视觉基线：本轮 **0 张 golden 变化**；桌面 1556 张 `TestControlScreenshots` 通过；移动端 16 张固定 golden 不变；`gallery`/`gallery-mobile`/`samples/mobile` 全过。移动端示例接线（默认/旧画面保持）：`samples/mobile/demos_more.go` CardDemo 加 5 个 nil 槽位、NavBarDemo 加 BackArrow(true)/BackIconContent(nil)/BackContent(nil)、SideTabsDemo Tabs 加 TabsAutoScroll(true)；`demos_extra.go` TabsDemo 加 TabsAutoScroll(true)、RadioList 加 RadioLabelContent(nil)、DatePickerViewDemo 实际启用 `DatePickerMin(now-1年)/DatePickerMax(now+1年)/DatePickerPrecisionDay`；`demos_official.go` CheckboxOfficial 加 CheckboxLabelContent(nil)；桌面 `samples/feedback/demo.go::OverlayDemo` 加 PopconfirmHover()。
- 子智能体与 Lead 分工：`fix-mobile-datepicker-range`（§291）、`fix-mobile-navbar-back`（§292）、`fix-mobile-card-slots`（§293）、`fix-mobile-check-radio-rich`（§294）、`fix-mobile-tabs-autoscroll`（§295）、`fix-desktop-popconfirm-hover`（§296）在互不重叠文件实现并各自补回归；Lead 完成示例接线、API 基线、golden 核对、全仓集成、静态门禁与台账。全部子智能体 inactive；临时 probe（如 `zz_probe_test.go`）已清理，工作区仅保留 6 个正式新测试文件，无未跟踪临时文件。
- 拆分提交（每任务一提交并推送 `origin/main`）：DatePicker 范围/精度；NavBar 自定义返回区；Card 节点槽位；Checkbox/Radio 富标签；Tabs autoScroll；Popconfirm hover；示例接线；API 基线；本台账文档。
- 仍保留 backlog（整体 goal active）：Tree 子树展开高度 200ms / Tooltip 离开 100ms（受 MyGo 上游能力边界）、Notification 共享容器过渡（低收益）、Popup `afterShow/afterClose/destroyOnClose`、DatePicker `hour/minute/second` 精度、week/quarter、`filter`/`tillNow`/`renderLabel`、Picker `renderLabel/mouseWheel`、Form 校验引擎与 rules、Tabs `direction`、List Item 节点化 Title、PullToRefresh 阶段文案/headHeight、Stepper allowEmpty/stringMode、Popconfirm `OnCancel/OnClose` 回调、Card `headerStyle/bodyStyle/className`、组级 Checkbox/Radio 富标签与嵌套控件读屏可达性、PageView/Swiper 过冲与真实触摸；以及真实读屏/触屏/高对比/RTL 人工验收。整体目标继续保持 active。

## 298. Round 262 续 1：ant-mobile Picker / DatePicker 自定义标签渲染（2026-12-28，goal round 6）

### 298.1 对照与实现

- 承接 `.audit/r257/audit-mobile-props.md` 第 2/4 节 `renderLabel` 边界：上游 `picker/picker.d.ts:28` 的 `renderLabel?: (item: PickerColumnItem) => ReactNode`（PickerView 共用）、`picker-view/picker-view.d.ts:10-24` 的 `PickerColumnItem`；`date-picker-view/date-picker-view.d.ts:6` 的 `RenderLabel = (type, data, {selected}) => ReactNode` 及 `date-picker.d.ts:18`、`date-picker-view.d.ts:16` 的 `renderLabel`。旧本地滚轮只画 `ui.Text(items[idx])`，不能展示“1 月/周一/+86”等自定义文本/图标。
- `ant-mobile/wheel.go` 增加可选标签 builder 槽位，保留旧 `pickerWheelFillLabeled`/`pickerWheelWith` 签名（Cascade 旧路径不变）；`ant-mobile/picker.go` 新增两个 Option：`PickerRenderLabel(fn func(column int, option string) ui.Element) PickerOption`（Picker 与 PickerView 共用；column 0 起始列索引，option 为原始选项字符串，也是值与 ARIA 当前值）、`DatePickerRenderLabel(fn func(kind DatePickerPrecisionKind, value int) ui.Element) DatePickerOption`（DatePicker 与 DatePickerView 共用；kind 为 Year/Month/Day，value 为数值年/月/日）。未传/nil/回调返回零值 `ui.Element{}` 均逐项回退旧 `ui.Text` 路径；builder 初始构建每项调用一次，选中/拖动不重建标签。
- 标签槽替代原文本：继承 `tok.Text`、`tok.FontSize8`（16）与行高；固定 34 DIP 行高、列宽内裁剪，短标签居中、长标签单行裁切；自定义槽用可继承的 `NoWrap(true)`（子 Text 可显式 `NoWrap(false)` 覆盖，自定义 `SingleLine(true)` 仍可省略），旧字符串路径仍 SingleLine 像素不变。加载态不调用 builder；ARIA 仍用原始数字/选项值，范围/精度/回调/按钮文案不变。上游差异已写入 godoc：本地 Picker 选项只有字符串（无 label/value/key 模型），故传 `(column, raw option)` 而非完整 PickerColumnItem；日期只传 `(kind, value)`，不传 `selected`/`'now'`，不因选中态重建。

### 298.2 实测、测试与边界

- 实测：Picker 多列 builder 初始共调用 8 次（含图标/前缀/后缀/不同列），点击自定义标签/整行/拖动/Home-End 后草稿与确认值正确，ARIA 当前值仍为原始 option；PickerView 两列调用 4 次不随选中重建。DatePicker 严格范围 `2026-03-15..2026-04-10` 初值 `2026-03-17 09:15:30`：builder 年 `[2026]`、月 `[3,4]`、日 `[15..31]`；点「4 月」日夹到 10，点「8 日」确认输出 `2026-04-08 09:15:30`；只改选中日不重建标签。Year 精度只调用年列，Month 年+月，未知 `hour` 仍回退 Day 三列。Picker/PickerView/DatePicker/DatePickerView 的未传 vs nil vs 零值 Element 四组整图逐像素一致；逐项混合回退通过；行距 34 DIP、超高节点被裁剪、超长标签不侵入邻列；无样式节点继承字号/文字色/行高，显式主色+18px 生效。
- 新增 `ant-mobile/uiux_picker_render_label_test.go`；`go test ./ant-mobile -run 'TestUIUXMobile(Picker|DatePicker).*RenderLabel' -count=1`、`-run 'Picker|DatePicker|Cascade'` 与完整 `go test ./ant-mobile -count=1` PASS；默认旧路径/像素/golden 不变。
- 边界：未做 `mouseWheel`、Cascade/CascadePicker `renderLabel`、hour/minute/second/week/quarter 精度、`tillNow`/`'now'` 标签、`selected` 回调参数、Picker 独立 label/value/key 数据模型；未测真实滚轮触摸/读屏；整体 goal active。

## 299. Round 262 续 2：ant-mobile Popup / Dialog afterShow 与 afterClose 生命周期（2026-12-28，goal round 6）

### 299.1 对照与实现

- 承接 `.audit/r257/audit-mobile-props.md` 入榜外第 2 条与 §290 边界：上游 `popup-base-props.d.ts` 有 `afterShow/afterClose/bodyStyle/destroyOnClose/forceRender/...`；`popup.js:40-55` 的 `onRest` 在 react-spring 结束、未 unmount 时按 visible 调 `afterShow`/`afterClose`（`unmountedRef` 守卫）。旧本地 Popup 只有手动 alive/shown/rows 状态机，无生命周期回调；Dialog 仅有内部回收钩子。
- `ant-mobile/popup.go` 新增 `PopupAfterShow(func()) PopupOption`、`PopupAfterClose(func()) PopupOption`；`ant-mobile/dialog.go` 新增 `DialogAfterShow(func()) DialogOption`、`DialogAfterClose(func()) DialogOption`。均默认 nil、无参运行期回调，nil 时不注册 Watch/AfterFrame、不请求帧。
- 时机：afterShow 只在 `open` false→true 真实跃迁后，等**遮罩 + 弹层体/居中卡片**的 `Element.Transitioning()` 均静止再调用（AfterFrame 提供 ReduceMotion/首帧无 Enter 的“连续两帧无动效”兜底）；实测 Bottom `open→afterShow = 626ms`、CenterPopup `402ms`，回调时 `Animating()==false`、`open==true`、`Timers()==0`、`FrameRequested()==false`。afterClose 在 `open` true→false 且内容行已建出时置 pending，退场 ghost 的 `OnCleanup`（rows==0、`alive=false`）用 `c.After(0)` 投递一次；实测 Bottom 626ms、Center 386ms。初始 `open=true` 不播放入场（本地原语义）故**不调用 afterShow**（与上游 spring 初值=目标、onRest 不启动一致）；初始 false 两者均不调。`PopupOnClose` 仍是交互动作立即触发、外部 Set(false) 不触发，但 afterClose 覆盖所有关闭来源。
- 快速/重入：open 在 shown/rows 前又关（从未显示）两回调均不调；入场未停稳就关闭会取消 afterShow、退场停稳后 afterClose 仍恰一次；关闭后 50ms 重开取消旧 afterClose、afterShow 再调一次；afterShow 内 Set(false)、afterClose 内 Set(true) 重入测试通过；打开中/入场中/退场中卸载不迟到调用、不 panic、无残留 timer/帧。Dialog 受控路径复用 CenterPopup afterShow/退场 ghost afterClose，与 DialogOnClose/DialogOnCancel/内部回收链互不覆盖（内部字段改名 `reclaim`）；命令式 DialogAlert/DialogConfirm 保持既有立即回收（afterClose 在 close 后下一拍补投：`confirm → close → afterClose`），DialogClear 对命令式弹窗仍直接移除且不调 afterClose（godoc 写明）。

### 299.2 测试与边界

- 新增 `ant-mobile/uiux_popup_lifecycle_test.go`（11 个顶层测试 + 子测）：afterShow 帧中间不调/停稳后恰一次、afterClose 退场中间不调/ghost 结束恰一次，外部 Set(false)/遮罩/关闭图标/Esc/轻扫/Dialog 确认与取消/DialogClear 路径，初始 open true/false，快速开关/重开/回调重入/卸载清理，Bottom 与 CenterPopup，Dialog 透传与命令式顺序。`go test ./ant-mobile -run 'Popup|Dialog|ActionSheet|Modal|Picker|Cascade' -count=1` 与完整 `go test ./ant-mobile -count=1` PASS；旧 mask/motion/close/dialog 测试与 golden 不变。
- 边界：未新增 `destroyOnClose`、`forceRender`、`bodyStyle/bodyClassName/maskStyle/maskClassName`、`disableBodyScroll/getContainer/stopPropagation/onClick`；Modal 未加 afterShow/afterClose，ActionSheet/Picker/Cascade 未额外暴露（内部仍共用 Popup 状态机）；命令式 Dialog 不播退场动画、其 afterClose 是回收后下一拍；未测真实触摸/读屏；整体 goal active。

## 300. Round 262 续 3：ant-mobile FormItem 右侧 Extra 与 Arrow 槽位（2026-12-28，goal round 6）

### 300.1 对照与实现

- 承接 `.audit/r257/audit-mobile-props.md` 第 1 节：上游 `form-item.d.ts:11-24`/`form-item.js:96-114` 把 FormItem 映射到 List.Item 的 `extra`/`description`/`arrow`/`clickable` 等；旧本地 FormItemConfig 只有 Label/Required/Invalid/InvalidSignal/InvalidText/Help/Child。
- `ant-mobile/form.go` 的 `FormItemConfig` 追加 5 个零值安全字段：`Extra string`（右附加文案，弱色 15px、行高 1.5、左 padding 12px、Shrink(0)、最大宽度为右槽区 70%、SingleLine 截断）、`ExtraContent func()`（任意节点，非 nil 优先于 Extra、忽略字符串；同槽位但不强制截断；非 nil 空闭包仍占槽位）、`Arrow bool`（单独 true 显示默认箭头，不使整行可点击/不赋按钮语义）、`ArrowIcon string`（SVG 源码，非空即显示并替换默认 IconRightOutline，无效回落默认）、`ArrowContent func()`（自定义箭头节点，非 nil 即显示并优先于 ArrowIcon/默认；左 padding 4px、不强制尺寸颜色）。优先级：ExtraContent > Extra；ArrowContent > 有效 ArrowIcon > 默认；显示条件 `Arrow || ArrowIcon != "" || ArrowContent != nil`。未新增 Clickable/OnClick/HideArrow/全局 Disabled，保持 FormItem 不可整行点击，避免与 Child 输入交互冲突。
- 布局：零值旧路径不新增任何包裹层；有槽位时在 label 后建立右槽区（Grow/Shrink/MinWidth0），内部 `main`（Grow/Shrink/MinWidth0，上下 12px）+ extra + arrow；水平/垂直布局均适用，垂直 label/Child/Help 仍 X=16；extra 70% 上限相对“label 之后的右槽区”，避免横向固定 label 宽 127.6px 时窄宽溢出。旧 Label/Required/Invalid/InvalidSignal/InvalidText/Help/Child、作用域/ARIA、FormVertical、FormFooter/FormFooterSubmit 提交全部保持；错误/帮助仍位于 Child 下方主列内左对齐。

### 300.2 实测、测试与边界

- 实测 Light390：水平 label X=16、输入列 X=143.6、无槽右缘 378；`Extra:"查看"` 无箭头右缘 378，带 Arrow 时 extra 右缘 355（差 23=4px padding + 19px icon）；extra+arrow 下输入右缘 313 与 extra 左缘相接不重叠。垂直 Switch 富 extra 右缘 378、带 Arrow 355；320 窄宽+长 extra/长 label/长 ExtraContent/缺 label 均不溢出；长 Extra 单行截断、长 ExtraContent 可换行、长 Label 按列/主列换行。Arrow base→true 差异 bbox `(364,17)-(373,33)` 含精确 Light #cccccc；默认箭头与 `ArrowIcon: IconRightOutline`/`ArrowContent` 同图标逐像素一致；无效 SVG 回落默认。旧 FormDemo/FormSubmit/错误/帮助/禁用/只读/InvalidSignal/旧式 FormFooter 与测试内旧实现整图逐像素一致。
- 交互：ExtraContent 内 Switch/Button 点击只触发自身、不提交/不聚焦 Child；输入可聚焦键入并更新信号；Child 禁用不影响 ExtraContent；旧式 FormFooter 无 OnClick 提交按钮不被 ExtraContent 内无回调按钮误触；ExtraContent 内 RoleSwitch/RoleButton 可聚焦；行本体不包成 RoleButton/RoleLink，Label/Help/Invalid 读屏关联不变。InvalidSignal false→true 动态切换正常。
- 新增 `ant-mobile/uiux_form_extras_test.go` 7 个顶层测试；`go test ./ant-mobile -run 'Form' -count=1` 与完整 `go test ./ant-mobile -count=1` PASS；旧 Form/golden 零变化。
- 边界：未做 rules/校验引擎、Name/initialValues、Dependencies、HelpIcon/Popover、HasFeedback、Description 节点、RequiredMarkStyle、Layout/childElementPosition、Form 级 Disabled/Hidden、行 Clickable/OnClick/HideArrow；ArrowIcon 只收 SVG；ArrowContent 非 nil 空闭包仍占 4px 槽位；整体 goal active。

## 301. Round 262 续 4：ant-mobile CheckboxGroup / RadioGroup 逐项富标签（2026-12-28，goal round 6）

### 301.1 对照与实现

- 承接 §294 边界与上游 `checkbox/group.d.ts`/`radio/group.d.ts`（group children 为 ReactNode；本地组以 []string 驱动、可用组选项桥接）：`ant-mobile/checkbox.go` 新增 `CheckboxGroupLabelContent(fn func(index int, label string) ui.Element) CheckboxGroupOption`；`ant-mobile/radio.go` 新增 `RadioGroupLabelContent(fn func(index int, label string) ui.Element) RadioGroupOption` 与 `type RadioGroupOption = RadioOption`（保持既有 `RadioDisabled/OnChange/OnClick/Block/Icon/LabelContent` 等可直接传组）。回调带索引与对应 items 字符串；每项生成 `func() ui.Element { return cfg.labelContent(idx, items[idx]) }` 复用上轮 `checkRow` labelContent 路径；初始每项只调用一次（3 项=3 次），点击/选中不重建。
- 未传/nil/回调返回零值 `ui.Element{}` 回退旧 `ui.Text(items[idx])` 整图逐像素一致；`RadioGroupLabelContent` 仅对 RadioGroup/RadioGroupHorizontal 生效，对独立 Radio 忽略（godoc 写明；单 Radio 用 RadioLabelContent）；其非 nil 优先于共享 `RadioLabelContent`，返回零值则回退旧文本。`items[i]` 仍是 `RoleCheckBox`/`RoleRadio` 的 AccessNamed 名，不被富节点文字/Badge 数字替换；组 AriaLabel/RoleGroup/RoleRadioGroup 保持。横向 RadioGroup 仅在组富标签 Option 非 nil 时启用根 `Width(Fill)+Wrap(true)`，修复“一长一短”富标签时短项被 flex 收缩到接近零宽（Badge W=0）的问题；默认旧文本横排布局不变。禁用（逐项/DisabledAll/Shared RadioDisabled）仍 40% 淡化、拦截点击/键盘/焦点/Tab/禁用行内控件；嵌套 Button 点击只触发自身不切组、不触发 OnChange/OnClick，但 MyGo RoleCheckBox/RoleRadio 子树 presentational，嵌套 Button 不单独进读屏树（godoc/测试锁定）。

### 301.2 测试与边界

- 新增 `ant-mobile/uiux_check_group_rich_test.go`（7 个顶层测试、15 个子测）：Checkbox/Radio 组横/纵逐项不同 Icon+Text+Badge、点击标签/Badge 切换与 OnChange 一次、Space/Enter/Tab/禁用、零值/nil 回退旧文本整图与 Bounds 一致、AccessNamed 原名、AriaLabel 组名、长标签/Block/横向 Wrap 不裁切、嵌套 Button 不误触与读屏边界。`go test ./ant-mobile -run 'CheckboxGroup|RadioGroup|Checkbox|Radio|Check' -count=1` 与完整 `go test ./ant-mobile -count=1` PASS；既有组/A11y/golden 不变。
- 边界：Checkbox/Radio/Group 没有 ReadOnly；RadioGroup 只有共享 RadioDisabled(bool)，无逐项禁用切片；组方向键导航仍未做（既有行为：方向键不改选中）；RadioGroupOption 为类型别名（新增导出）；嵌套读屏 presentational 限制同 §294；未测真实触摸/读屏；整体 goal active。

## 302. Round 262 续 5：桌面 Popconfirm `OnCancel` 与 `OnOpenChange` 回调（2026-12-28，goal round 6）

### 302.1 对照与实现

- 上游 `.audit/antd-6.7.2/package/es/popconfirm/index.d.ts` 暴露 `onCancel`/`onOpenChange`（无 `onClose`）；`index.js:53-69` 的 `settingOpen(nextOpen)` 同步 `setOpen` + `onOpenChange(nextOpen)`；取消 wrapper 是 `settingOpen(false)` 后再 `onCancelProp`；确认经 Overlay ActionButton 先 `onConfirmProp` 再 `close`（`settingOpen(false)`）。本地旧 Popconfirm 只有 OnConfirm/OnTriggerClick/Danger/Title/OkText/CancelText。
- `ant/overlay.go` 新增 `PopconfirmOnCancel(func()) PopconfirmOption` 与 `PopconfirmOnOpenChange(func(open bool)) PopconfirmOption`（默认 nil；nil 不注册 Watch、不改变既有行为；未加非上游 OnClose）。顺序：取消按钮 `open.Set(false)`（触发 OnOpenChange(false)）→ OnCancel；因 MyGo OnClick 在 reactive.Handle 批处理，onCancel 非 nil 时调用 `ui.Flush()` 确保关闭 Watch（含 hover 定时器/所有权清理、浮层关闭）先执行再 OnCancel；OnCancel 为 nil 时维持原路径不额外 Flush。确认：OnConfirm → open.Set(false) → OnOpenChange(false)。打开（点击/指针 release/Enter/Space/OnTriggerClick/PopconfirmHover 100ms 悬停）→ OnOpenChange(true) 一次；Esc/点击外部/hover 离开自动关闭 → OnOpenChange(false) 一次；初始化 false→false 不调用；Signal 等值写入不唤醒，重复 Set(false) 不重复；点击确认/取消只产生一次 close，不叠加外部关闭。组件卸载不伪造 OnOpenChange(false)，pending enter/close timer 由 OnCleanup 清理；回调内写应用信号、visible.Set(false) 卸载容器均不递归/不 panic。

### 302.2 实测、测试与边界

- 新增 `ant/uiux_popconfirm_callbacks_test.go`（约 1131 行、6 个测试函数）：nil 默认旧行为、打开/关闭多路径（stop/toggle 抑制、pointer 按下不开而释放开、Enter/Space、OnTriggerClick）、取消/确认事件顺序（`["open","cancel","close"]` 改为上游 `["open","close","cancel"]`；确认 `["open","confirm","close"]`）、hover 多路径、回调内写信号重入、关闭回调卸载容器与 timer 清理。`go test ./ant -run 'TestUIUXPopconfirmCallbacks' -count=5`、`-run 'Popconfirm|Popover|Tooltip'`、完整 `go test ./ant -count=1` PASS；`golangci-lint ./ant/...` 0 issues；golden/示例零变化（OverlayDemo Popconfirm 加 `PopconfirmOnCancel(nil)`/`PopconfirmOnOpenChange(nil)` 覆盖 API，未设非 nil）。
- 边界：固定 hover 100ms 无自定义 delay；未做 `PopconfirmShowCancel`/`PopconfirmIcon`/`PopconfirmDisabled`/完整 `OkType`/`onPopupClick`/ok-cancelButtonProps（见 `.audit/r262/audit-residual.md` 第 4 项，下一轮小改）；无 OnClose；`ui.Flush()` 仅 OnCancel 非 nil 路径引入（需保持当前行为回归）；未测 Dark/Compact/RTL；整体 goal active。

## 303. Round 262 续 6：桌面 Wave quick 缓动修正与多环叠加（2026-12-28，goal round 6）

### 303.1 审查依据与实现

- 来自 `.audit/r262/audit-residual.md` §1/§2（只读复查当前 HEAD 时发现的 P1/P2；直接命中用户“点击一下周围一圈边框动画”的精致感要求）：(1) 上游 `_util/wave/style.js:29-31` 的 `wave-quick` 是 `motionDurationSlow motionEaseInOut`（`theme/themes/seed.js:46` = cubic-bezier(0.645,0.045,0.355,1)）；旧 `ant/wave.go` quick 分支用 `internal.EaseInOutCSS`（cubic-bezier(0.42,0,0.58,1)），300ms 前段偏快/后段偏慢；现有测试只测 96ms 有环/300ms 无环端点未覆盖曲线。(2) 上游 `useWave.js:31-43` 仅同帧 rAF 去抖；跨帧每次有效点击新建独立 `.ant-wave`（`WaveEffect.js:117-135`），旧环继续淡出；旧本地 `clickWave` 只有单份 `pending/active/since/color`，二次点击覆盖旧环重播。
- `ant/wave.go`：quick 分支改 `internal.EaseAntdInOut`（普通 400ms/2s 仍 `EaseOutCirc`，半径 6px、opacity 0.2、只画环外、ReduceMotion、键盘等不变）；`clickWave` 改多环模型 `rings []waveRing{since,color,box,radii}`：每次跨帧有效点击在下一帧追加一条独立环，起点/状态色/目标盒/圆角固定在该环上（避免 Steps 重建或再次点击时旧环跳盒）；同帧多次 `start()` 仍由 `pending` 合并为一环（对应 rAF 去抖，颜色按该帧最后一次状态色）；上限 `waveMaxRings=8` 超限丢最旧（FIFO）；每帧按各自 `now-since` 过滤到期环（普通 400ms 扩散+2s 淡出，quick 两段 300ms），旧环按第一次点击期限、新环按第二次；逐环 `ShadowRadii` 独立源 alpha 混合；无环立即返回、不请求 `AnimationFrame`；ReduceMotion 消费 pending、清空 rings、不绘制/不请求帧。`ant/checkbox.go` 陈旧注释同步改 `EaseAntdInOut`；`ant/uiux_wave_test.go` 注释同步。

### 303.2 实测、测试与基线

- Quick 逐帧实测（Checkbox Light，环色 HoverColor(Accent)=64,150,255，环外 1px 反推 alphaByte）：128/160/176/192/208/240ms 外扩 2/4/4/5/5/6px，实测 alphaByte **33.52/19.89/13.63/9.43/5.23/1.59**，与 antd 理论 34.21/20.06/13.77/9.15/5.90/2.06 在 ±1.5 内；旧实现实测 31.93/22.50(外扩3)/17.27/13.63(外扩4)/9.43/4.20，6 个采样帧全失败（旧测试端点掩盖差异）；修复后新测 128/176/208/240ms 外扩±1px、alpha±1.5 且更接近 antd 理论，旧实现 RED。
- 多环实测：Button 双环（第二击当帧）`single=5px, double=5px, 整图 diff=0`（旧第二击当帧外扩变 0、差 1010px）；160ms 外扩 single=6/double=6，外圈 d=3..6 两者均 `-18`（旧环原位保留）、内圈 d=1,2 `single=-18 → double=-50`（新环叠加）；第一击 +2000ms single 不请求帧而 double 仍请求，+2144ms 两者均停且整图与 hover 基线 diff=0。Radio quick 第二击当帧外扩 3px、160ms 4px、224ms 6px（diff364），304ms 第一环到期后第二环仍 4px 并请求帧，第二环+300ms 后恢复无帧。三连 quick（环龄 224/112/0ms）第三击当帧 6px、240ms diff376，全部到期后恢复无帧。旧实现三组均 RED（二击外扩 0 等）。
- 新增 `ant/uiux_wave_polish_test.go` 4 个测试（QuickEasing、StackButton、StackQuickRadio、StackTripleQuick）；`go test ./ant -run 'UIUXClickWave|Wave' -count=1` 与完整 `go test ./ant -count=1` PASS；`golangci-lint ./ant/...` 0 issues。逐示例 golden：**4 张 `feedback-34-{light,dark}-{standard,compact}.png` 更新**——该示例 golden 步骤连续两次点击「推进上传状态」再等 300ms，旧单环被第二击重置、新多环两环并存，差异仅第一按钮区域 bbox `(10,10,138,54)`/紧凑 `(6,6,120,42)`（1608/1860 像素），属对齐 antd 的预期变化；其余 1552 张不变。移动端 16 张不变。
- 边界：同帧多次触发仍合并一环（无自动化白盒测试，Tester 每次推进帧）；`waveMaxRings=8` 通过多击到期无泄漏验证而非暴露长度断言；未做自定义 `triggerType`/ConfigProvider.wave.disabled/showEffect/isVisible 过滤（无全局 Config 体系）；Wave 覆盖核对无遗漏（Button/Checkbox/Radio/Switch/Steps/Tag/FloatButton；Segmented 上游本无 Wave；Checkbox 只勾选后播、Radio.Button 400ms/2s、3px focus ring/offset1 等均非缺口）；整体 goal active。

## 304. Round 262 最终验证、审查结论与后续（2026-12-28）

- 全量 `go test ./... -count=1 -timeout 480s`：**全部通过**（ant 28.306s、ant-mobile 49.547s、samples 46.668s、samples/mobile 7.285s、docs/tutorial 60.009s、gallery 9.382s、gallery-mobile 10.289s、habit-mobile 12.826s、tools/docsite 21.312s、tools/pages 11.077s，其余包均 ok）。全量前曾跑 `TestControlScreenshots`：先暴露 feedback-34 4 张预期 Wave 叠加变化，更新后复跑 16.436s PASS；集成清理掉 2 个未使用的旧 wheel 包装函数（`pickerWheelsRow`/`datePickerWheels`，已由 labeled 版本统一调用）与 1 处测试 De Morgan 条件后 lint 0，目标回归再通过。
- 静态/门禁：`gofmt -l` 空；`go vet ./...` 无输出；`internal/check` 通过；`git diff --check` 无输出；`golangci-lint run ./...` **0 issues**；`tools/tokens` 最新；`tools/docsite` 统计/覆盖检查通过（147 构造 / 105 页 / 389 示例不变）。
- API 基线：`api/ant.txt` 新增 `PopconfirmOnCancel`、`PopconfirmOnOpenChange`；`api/ant-mobile.txt` 已重生，新增 8 个兼容 Option/函数（`PickerRenderLabel`、`DatePickerRenderLabel`、`PopupAfterShow`、`PopupAfterClose`、`DialogAfterShow`、`DialogAfterClose`、`CheckboxGroupLabelContent`、`RadioGroupLabelContent`）+ 类型别名 `RadioGroupOption` + `FormItemConfig` 的 5 个新字段（Extra/ExtraContent/Arrow/ArrowIcon/ArrowContent）；`api/internal.txt` 未动。重生后不带 `-w` 的 apidiff 对两包无输出（无 Incompatible）。`ant/wave.go` 仅内部模型/曲线，无导出变化。
- 视觉基线：**4 张更新 + 1552 张不变**（全部为 §303 Wave 叠加 feedback-34）；移动端 16 张固定 golden 不变；gallery/gallery-mobile/samples/mobile 全过。示例接线（nil/默认回退不改旧画面）：桌面 `samples/feedback/demo.go` OverlayDemo Popconfirm 增加 `PopconfirmOnCancel(nil)`、`PopconfirmOnOpenChange(nil)`；移动端 `demos.go` DialogDemo 加 `DialogAfterShow(nil)`/`DialogAfterClose(nil)`、DatePickerDemo 加 `DatePickerRenderLabel(nil)`、PopupDemo 加 `PopupAfterShow(nil)`/`PopupAfterClose(nil)`；`demos_more.go` SwitchCheck RadioGroup 加 `RadioGroupLabelContent(nil)`、PickerViewDemo/PickerDemo 加 `PickerRenderLabel(nil)`；`demos_official.go` CheckboxOfficial 加 `CheckboxGroupLabelContent(nil)`。
- 子智能体与 Lead 分工：`fix-mobile-picker-render-label`（§298）、`fix-mobile-popup-lifecycle`（§299）、`fix-mobile-form-extras`（§300）、`fix-mobile-check-group-rich`（§301）、`fix-desktop-popconfirm-callbacks`（§302）、`fix-desktop-wave-polish`（§303）为 6 个实现子智能体；`audit-round6-residual` 只读复查产出 `.audit/r262/audit-residual.md`（gitignored，Wave P1/P2 与后续清单来源）；Lead 完成示例接线、API 基线、golden 重渲染/核对、全仓集成、静态门禁与台账。全部子智能体 inactive；无临时 probe 残留（工作区仅 6 个正式新测试文件）。
- 只读复查结论（`.audit/r262/audit-residual.md` top）：P1 Wave quick 曲线与 P2 Wave 叠加已于 §303 关闭；**下一批最高价值**：①桌面 Collapse 项级 `Extra/ShowArrow/Collapsible` 与 `expandIconPlacement/Bordered/DestroyOnHidden`（默认 destroyOnHidden=false 内容保活，约 200 行，视觉/交互收益中高）；②桌面 Popconfirm 剩余 props（showCancel/icon/disabled/完整 okType/onPopupClick，小-中改，等 overlay.go 本轮合并后可做）；③ant-mobile Form 校验引擎/rules/FormInstance（大改，独立轮次，先 API 设计）；④DatePicker hour/minute/second 时间精度（中等，可复用现列模型；week/quarter/filter/tillNow 另开）；⑤Popup `destroyOnClose/forceRender` 与默认内容保活（中偏大）；⑥Stepper `allowEmpty`/`stringMode`（API 形状需决策，P3）；⑦Tabs direction、ListItem Title 节点、Sidebar inlineCollapsed/Tree checkable（大改另立项）。另确认 Wave 覆盖/Checkbox 仅勾选播/Radio.Button/3px 焦点环 offset1/ReduceMotion 等均非缺口，Tooltip leave 100ms、Tree 高度、PullToRefresh 阶段、PageView/Swiper 过冲、Notification 共享容器仍为上游/低收益边界；Notification、Shadow、箭头、Tabs 等已关闭项不重复。
- 拆分提交（每任务一提交并推送 `origin/main`）：Picker 自定义标签；Popup 生命周期；FormItem Extra/Arrow；Checkbox/Radio 组富标签；Popconfirm 回调；Wave quick+叠加（含 4 张 golden）；示例接线；API 基线；本台账文档。整体目标继续保持 active。
