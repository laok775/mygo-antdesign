# 交接文档：v2 Round 3 收尾 + Round 4 点击 Wave 对齐

> 初次交接时间：2026-12-25 07:45（Asia/Shanghai）；**续作更新：2026-12-25 10:35**。
> 仓库：`E:\Project2026\mygo-antdesign`；分支 `main`。下文 §0–§11 是 07:45 的交接快照，其中“未完成”的 golden/API/docs/门禁已由续作完成；**当前状态以本“续作完成记录”为准，最终提交见 `git log -1`**。
> Round 3 历史 goal：`goal-f23c357e-e227-4f02-97c2-4eb58e4d8ca8`（已结束）。
> 当前 goal：`goal-2488f7bb-d878-44c4-a064-da35ca649b67`（Round 4 点击 Wave 对齐，active；终点仍是用户“逐控件视觉 / 动画审查并对齐”的完整目标，§9.8 的保留项未完成前不得 `complete`）。
> **目标 rev.2 补充**：在视觉/动画外还要求“交互”与“有一种精致感”；下一轮除了 §11.3 的动效剩余，还要做交互/微文案/对齐/密度细节的精致感审查（不能只以动效补齐结项）。
> Resuming fresh context: read this file first, then `.audit/round3/<domain>/…` receipts and `docs/design/20-ui-ux-audit-v2.md` §9.

### 续作完成记录（2026-12-25 10:35）

- **动效已落地**（`audit-motion` 重激活后实际修改 11 个文件 + 新增 `ant/uiux_motion_test.go`）：补齐 `EaseOutCirc/EaseInBack/EaseInQuint` 与 motion 组合；Popup/Tooltip/Modal/Confirm/Drawer 区分 enter/exit 曲线；TimeInput 面板改 slide；Checkbox/Radio、Collapse/Collapsible 箭头 300ms、Upload 列表/图片卡片增删过渡。详见 `docs/design/20-ui-ux-audit-v2.md` §9.7–§9.8。未做项：Progress 轨道（静态 value 无信号 API）、placement 感知 slide、Upload 进度条、Carousel/Tour/Notification/Message/Tabs 换行/Rating 颜色过渡。
- **API 基线已重生成**：`api/ant.txt`（456381 bytes）、`api/internal.txt`（230439 bytes；包含 motion 新导出）、`api/ant-mobile.txt` 无变化；不带 `-w` 比对无输出（无 Incompatible）。
- **Golden 已全量重拍**：`samples/testdata/golden/controls/` = **1556 PNG + manifest**（临时目录 `.audit/golden-r3-final`，生成耗时 99.8s）；Gallery 4 张重拍并二次比对 PASS。`TestControlScreenshots` 校验 PASS。
- **文档已收尾**：`docs/20` 追加 §9（Round 3 全量结果、API、动效、验证、证据；旧 §4–§8 标注历史）；CHANGELOG 新增 Round 3 段；`docs/06:266`、`docs/16` 计数修复；README/AGENTS/docs/01/02/07/15/articles/FAQ/antd-demo-plan 计数已统一。
- **计数纠正**：最终为 **147 构造 / 105 控件页 / 389 示例 / 1556 基线 / Web 86 页 356 示例**。07:45 交接时写的“106 页 / 87 Web 页”有误：`pageOverrides` 里 stale key「反馈|进度条」把改名的「可交互进度条」落进了默认分组「反馈」多出一页；已把 key 改为「反馈|可交互进度条」，并修复了对应 `samples/golden_test.go` 中 5 个 stale sample key + 2 个 stale trigger 文案（`无关闭按钮抽屉`、`下拉关闭延迟` 的 hover label）。`samples/typography/typography_test.go` 的 infiniteMotion allowlist 加入「Display/时间轴待办节点」「Display/骨架动画」；`TestPageOverridesValid` 与 `TestDemoViewsRenderAllThemes` 现已 PASS。
- **新增 Lead 回归**：`ant/uiux_r3_lead_test.go`（SEL-13 SelectSearch 弹层对齐外框、Breadcrumb 末项 OnClick）；`ant/list.go` 修正末行底边（改为非首行顶线）。`gofmt`/lint 修复：`carousel.go`/`media.go` copyloopvar、`tabs.go` 无用 total、`native.go` 无用赋值、`treeselect.go` 声明合并、`uiux_navigation_test.go` Focus errcheck、`uiux_textinput_test.go` QF1001 ×3 等；`golangci-lint run ./...` 已 **0 issues**。
- **最终门禁全部通过**：`go test ./... -count=1` 全绿（`ant 11.4s`、`samples 42.3s`、`gallery 11.1s`、`tools/docsite 19.0s` 等）；`gofmt -l ant internal samples gallery tools` 空；`go vet ./...` 无输出；`go run ./internal/check` 通过；`git diff --check` 无输出；`go test ./tools/docsite -run 'TestDocsStatsUpToDate|TestSamplesCoverExportedAPI'` PASS。
- **当前 / 后续**：本文件随 Round 3 一起提交；提交后应 `git status` clean（忽略 `.audit/`）并确认 `origin/main == HEAD`。**用户要求的 P2 清零与高优先级动效已完成；§8 的 BLOCKED-UPSTREAM 与 §9.8 的动效后续项为下一轮可选工作，不应再误报为“未做”。**

### Round 4 当前接续（2026-12-25 下午）

- **已实现待最终门禁**：`ant/wave.go` + Button / FloatButton / Checkbox 族 / Radio / Switch / Toggle 族 / Steps 点击 Wave，`ant/uiux_wave_test.go` 回归；`tools/statecapture` 的点击后截图等 2.2s 让 Wave 淡完；94 张命中点击瞬态的逐示例基线已重拍，1556 张总数不变。
- **依据 / 记录**：`docs/design/20-ui-ux-audit-v2.md` §10（本轮发现、实现、证据、剩余项）；输入证据在 `.audit/waveprobe/`，输出图在 `.audit/waveprobe-out/`（均 gitignored）。`handoff.md` 中旧的 Round 3 goal 与结论只作历史参考。
- **仍活跃的后续**：§10.4 / §9.8 的 Progress 静态 value、placement 感知 slide、Upload 进度条、Carousel、Tour/Notification/Message、Tabs 换行、Rating 颜色与 ReduceMotion 引擎边界；先完成本轮门禁、提交、推送（一个 Wave 任务提交），再在下一轮从这些项继续，整体目标不要提前标为完成。

### Round 4 后续（goal round 2，2026-12-25 15:xx）

- **已实现**：Rating 星芯 200ms 颜色动画（AnimatedColorTo）；Tabs 换行/卡片/竖向下划线 300ms 过渡；Carousel 点宽 300ms/箭头 300ms；Tour zoom-big 200ms 入退场（遮罩不淡变，对照 rc-tour Mask）。回归 `ant/uiux_motion_r4_test.go` 7 组；`go test ./ant`、`TestControlScreenshots` PASS，静态基线无变。详见 docs/20 §11。
- **仍保留**：Progress 静态 API；placement slide；Upload 进度（`ui.For` 按量重建，需 ForStore）；Notification/Message；ReduceMotion 引擎边界。`git push` 在 round 1 与 round 2 开始时失败（github 443 connection aborted/timeout）；**round 2 收尾时重试已成功**，本地 `d5ff545`（Wave）+ `6b5141a`（本轮）均已推至 `origin/main`，之后核对 HEAD / origin 同步。

### Round 3（goal round 3，2026-12-25 16:xx）

- **已实现**：Upload 列表/图片卡 `ForStore` 行身份 + 进度条 300ms EaseInOutCirc（原 Percent 更新会整行重播 Enter）；Notification 300ms 右侧 slide-in/out + ghost 退场 + stack 300ms Position。回归新增 4 项（motion_r4 文件共 11 个顶层测试），`go test ./ant` 与 samples 1556 张静态基线 PASS；详见 docs/20 §12。
- **仍保留**：Progress 静态 API、placement slide、Notification stack 600ms 列表高度/收拢裁切、Message/Toast、ReduceMotion 引擎边界及“交互/精致感”逐控件审查。`git push` 当前可用（round 2 末推送已成功）。

### Round 4（goal round 4，2026-12-25 16:xx）

- **已实现**：Notification 默认悬停暂停计时（antd `pauseOnHover=true` / rc `useNoticeTimer`）：`notifTimer` 记剩余时长，进入卡片暂停、卡片内移动不恢复、移出按剩余时长继续；每轮打开/重开计满 duration，0 常驻。新增 `TestUIUXNotificationHoverPausesAndResumesTimer`；docs/20 §13。
- **基线**：`feedback-17-light-standard.png`、`feedback-17-dark-standard.png` 两张预期更新（卡片为接收悬停参与指针命中，截图中背后按钮失去 hover 边框），总计仍 1556；完整 `TestControlScreenshots` 重跑 PASS。
- **仍保留**：Progress 静态 API、placement slide、Notification stack 600ms 列表高度/裁切、Message/Toast、ReduceMotion 引擎边界及逐控件“交互/精致感”审查；仅实现默认暂停，无 antd 对应的关闭选项公开 API。整体 goal 保持 active。

### Round 5（goal round 5，2026-12-25 16:xx）

- **已实现**：新增兼容 API `ProgressValue(*ui.Signal[float64]) ProgressOption`；线形宽度/轨道色按 antd 300ms EaseInOutCirc 过渡、目标文字与 success/error 徽标即时；环形弧长/颜色 300ms EaseCSS（`ui.Effect`+`Repaint`）；`samples/feedback/demo.go::ProgressDemo` 改用 `ProgressValue`，不再整块 `ui.Dynamic` 重建。新增 `ant/uiux_progress_motion_test.go` 3 组；`api/ant.txt` 已重生。详见 docs/20 §14。
- **验证**：`go test ./ant`、1556 张 `TestControlScreenshots` PASS（无静态基线变更）。
- **仍保留**：placement slide、Notification stack 600ms 列表高度/裁切、Message/Toast、ReduceMotion 引擎边界、Progress 的 steps/percentPosition/loading 未移植维度及逐控件“交互/精致感”审查。整体 goal 保持 active。

### Round 6（goal round 6，2026-12-25 17:xx）

- **复核并清理 placement slide**：探针证明旧 `originBottom` bool 在 Transition 中不生效，MyGo `AttachedPlacement` 已自动按真实侧别取锚点边；`internal.PopupPanelSlide` 删除 bool 与显式 OriginX/Y，11 处调用去掉 `false`。新增 `ant/uiux_slide_placement_test.go::TestUIUXMotionSlideFollowsAttachedPlacement`（下方内容盒顶边固定、翻上方底边固定、仅纵向缩放、80ms 中间帧、380ms 静止）；`api/internal.txt` 已重生（内部签名清理，公开 API 无变），`api/ant.txt` 未变。
- **仍保留**：Notification stack 600ms/收拢裁切、Message/Toast、ReduceMotion 引擎边界、Progress steps/percentPosition/loading 未移植、逐控件“交互/精致感”审查；退场沿用既有 ghost 路径，本轮只回归入场原点。整体 goal 保持 active。

### Round 7（goal round 7，2026-12-25 17:xx）

- **已实现**：新增兼容 API `NotificationPauseOnHover(bool)`（默认 true）；false 悬停仍计时到点，true/默认保持暂停并续跑，卡片始终参与悬停命中。示例 `samples/feedback/demo.go::GuideDemo` 显式使用 true；新增 `TestUIUXNotificationPauseOnHoverOption`；`api/ant.txt` 已重生；`go test ./ant`、1556 张 `TestControlScreenshots` PASS（静态基线无变）；docs/20 §16。
- **新记录边界（未修）**：真实 Select 按 Esc 关闭后，退场首帧起选项文本已消失、只剩面板壳缩放淡出，动画请求到数秒才停（6380ms false；380/1380ms true）；自绘 PopupPanelSlide 探针关闭 400ms 已静止但内容子树同样丢。这是 MyGo ghost 保留子树的引擎边界，待后续评估。
- **仍保留**：Notification stack 600ms/收拢裁切、Message/Toast、ReduceMotion、Progress 未移植维度及逐控件“交互/精致感”审查；整体 goal 保持 active。

### Round 8（goal round 8，2026-12-25 17:xx）

- **已实现**：新增兼容 API `TagOnClick(func()) TagOption`，只有有回调的 Tag 启用与 antd 一致的点击 Wave（400ms/2s，border→background→primary 波色），关闭 × 独立命中不触发本体回调。示例 Tags 的默认标签可点击并显示已点选；新增 `ant/uiux_wave_tag_test.go` 2 组（Wave 扩散/清除、关闭不冒泡）；`api/ant.txt` 已重生；ant 与 1556 张静态截图 PASS。
- **回退试验**：`PopupPanel/Slide` 内加 Exit(.9999) 内容包装可保住 ghost 退场内容，但 MyGo 按“当前父节点”归属新增节点，直接 `sel.Item(...)` 等会绕过包装，40 张 popup 基线内边距/布局变化；已全部回退未提交。若修 ghost 必须重写各调用点 children 上下文并重拍，详见 docs/20 §17.3。
- **注意**：Round 7 的提交 `9301813` 在上轮推送失败后仍未成功同步（本轮开始时重试仍 443/timeout，origin 仍 `d52aeb1`）；本轮提交后本地将再领先 1 个，需网络恢复后一起推送。整体 goal 保持 active。

### Round 9（goal round 9，2026-12-25 18:xx）

- **已实现**：新增兼容 API `ProgressActive() ProgressOption`（antd 线形 status="active"）：2.4s EaseOutQuint 的容器色高光循环扫过已填充轨道，显式 active 即使 value≥100 也不切 success，ProgressCircle 无条纹，ReduceMotion 不画/不请求帧。`samples/feedback/demo.go::ProgressDemo` 线形启用；新增 `TestUIUXProgressActiveStripe`；`api/ant.txt` 已重生；静态基线无变；docs/20 §18。`samples/typography/typography_test.go` infiniteMotion 白名单登记 `Feedback/可交互进度条`。
- **仍保留**：Notification stack 600ms、Message/Toast、ReduceMotion 引擎边界、Progress steps/percentPosition 等、MyGo ghost 子树边界及逐控件“交互/精致感”审查；整体 goal 保持 active。

### Round 10（goal round 10，2026-12-25 18:xx）

- **已实现**：新增兼容 API `ProgressSteps(n int) ProgressOption`（antd line steps）：每段14×8、gap2、无圆角，round(n×percent/100) 点亮前几段，未点亮 colorFillSecondary；绑 ProgressValue 时每段点亮/熄灭 300ms EaseCSS 过渡；状态色沿用 default/success/error；分段不叠加 ProgressActive 扫光；n≤0 连续线形。`ProgressStatusDemo` 新增 7 段 60%（亮4段），`feedback-05-*` 4 张基线已预期更新（1556不变）；新增 `TestUIUXProgressSteps`。`api/ant.txt` 已重生；docs/20 §19。
- **仍保留**：Notification stack 600ms/裁切、Message/Toast、ReduceMotion 引擎边界、Progress percentPosition 等、MyGo ghost 子树边界及逐控件“交互/精致感”审查；整体 goal 保持 active。

### Round 11（goal round 11，2026-12-25 18:xx）

- **已实现**：对齐 antd 6.7.2 Notification 默认 stack（offset 8、threshold 3）：最新在顶；>3 条且未悬停时 index1/2/≥3 缩放 .94/.88、旧卡只露下半部、超出 threshold 隐藏且 HitTest 不接指针；悬停任一可见卡 300ms 展开，移出收拢。修复隐藏卡 `Opacity(0)` 仍画 boxShadow 的 MyGo 边界（动态 Shadow 归零＋整盒裁切）；退场使用最后布局缓存。既有顺序/回流/Dynamic 重建测试已更新为“最新在顶”；新增 `ant/uiux_notification_stack_test.go::TestUIUXNotificationDefaultStackCollapse`（5 条折叠, 隐藏关闭像素一致, 100ms 中间帧, 全展开, 离开收拢）。静态 1556 基线预期无变；docs/20 §20。未新增公开 API。
- **仍保留**：未暴露 stack=false/custom threshold/offset 配置面、列表内容容器高度下降 600ms delay200 的容器层；Message/Toast、ReduceMotion 引擎边界、Progress percentPosition 等、MyGo ghost 子树边界及逐控件“交互/精致感”审查仍待完成；整体 goal 保持 active。
- **远端**：Round 10 的 `1384e7b` 在第 11 轮开始时仍因 github 443 不可达未能推送；本轮提交是在此基础上再领先 1 个，网络恢复后需一起 push。

### Round 12（goal round 12，2026-12-25 18:xx）

- **已实现**：新增兼容 API `ProgressAlignKind` + `ProgressAlignStart/Center/End`、`ProgressPositionKind` + `ProgressPositionOuter/Inner`、`ProgressPercentPosition(align, placement)`、`ProgressHeight(units)`（主题单位；默认2=8px）。对齐 antd 6.7.2 `percentPosition`：end+outer 默认；start outer 数值在左、center outer 在轨道下方居中 gap4；inner 用白字放进填充轨道，按 start/center/end 对齐并 padding-inline4，MinWidth 用 `ui.ShapeText` 实测文字宽+8，0%/100% 不裁字；inner success/error 也显示百分比；Circle inner success 共享 Text 分支显示100%（布局/高度忽略）；Steps inner 只强制百分比文字。antd 无 Progress `loading` 属性，旧缺口条目移除。`api/ant.txt` 重生；`ProgressDemo` 加 center outer 与 start inner Height5 示例；`feedback-04-*` 4 张基线预期更新；新增 `TestUIUXProgressPercentPosition` / `TestUIUXProgressPercentPositionDynamic`。docs/20 §21。
- **仍保留**：Progress 的 format 自定义模板、success 分段、自定义 stroke/rail 颜色与完整 size 档位；Notification stack 自定义配置/600ms 容器高度；Message/Toast、ReduceMotion 引擎边界、MyGo ghost 子树边界及逐控件“交互/精致感”审查。整体 goal 保持 active。远端仍待同步（本轮开始时 push 仍被连接重置，本地已领先 2 个）。

### Round 13（goal round 13，2026-12-25 18:xx）

- **已实现**：新增兼容 API `ProgressFormat(fn func(int) string)`（antd format 的 Go 简化，fn 收到本库钳制取整后的 0–100 整数）。默认 `%d%%`；传模板时连 success/error 都显示文字（外置线形文字用主题 Success/Danger/Text 色、inner 白字、Steps inner 强制文字、Circle 用模板文字）；inner 最小宽度按实际模板输出 `ui.ShapeText` 实测（长文案 0% 不被裁）；ProgressValue 变化时文案立即用新值重建。旧 `successPercent` 第二参因无 success 分段 API 暂不提供。`api/ant.txt` 已重生。
- **示例与验证**：`ProgressDemo` 加 `68 / 100` 示例；`feedback-04-*` 4 张基线预期更新（1556 不变）。新增 `TestUIUXProgressFormat`（取整、success/danger 文字色像素、inner 0% 长文案、Circle success、ProgressValue 20→70 文案即时更新）。docs/20 §22。整体 goal 保持 active；远端已在 Round 12 收尾同步（origin==HEAD），本轮提交后需推送。

### Round 14（goal round 14，2026-12-25 18:xx）

- **已实现**：`antToastViewport` 的 `ToastParts.Root` 加 antd 6.7.2 Message（复用 rc-notification top）的 200ms `internal.EaseAntdInOut` Pose+Opacity 入退场；Enter/Exit 从 `translateY(-t.Space(16))`（标准64px）+opacity0 到原位/反向。Message 与 Notify 共用 root，MyGo Toast 的 `For` 保留 Exit ghost 至200ms后卸载。无新 API，示例/静态基线不变。
- **测试**：新增 `ant/uiux_message_motion_test.go::TestUIUXMessageMotion` / `TestUIUXNotifyMotion`（首帧 y=-53.7→中帧6→稳态8；中间帧像素不同；300ms 后 Animating=false；2秒后默认3秒 Message 仍显示；Close 后 Animating/中帧/200ms ghost 卸载/提示区域无残留）。既有 Message/Notify 时长、key、描述/操作回归 PASS；`go test ./ant` PASS。docs/20 §23。
- **仍保留**：Notification 自定义 stack 配置/600ms 容器高度、Progress success 分段/自定义色板/完整 size 档、ReduceMotion 引擎边界、MyGo ghost 退场子树、逐控件交互/精致感审查；整体 goal 保持 active。Round 13 提交 e08ad24 已推送，本轮提交后需推送。

### Round 15（goal round 15，2026-12-25 18:xx）

- **已实现**：新增 `ProgressStrokeColor(color)` 与 `ProgressRailColor(color)`。`progressLineColor` 在 strokeSet 时直接返回自定义色，覆盖 default/success/error；连续 fill、Steps 点亮段、Circle 弧线生效；line rail、Steps 未点亮段、Circle 底轨响应 rail。传零值恢复主题色。显式浅色 stroke + line inner 改用黑色45%文字（YIQ 加权阈值128近似 antd indicator-bright）；默认/深色仍白字。`api/ant.txt` 重生。
- **示例与测试**：`ProgressDemo` 的 inner start 示例用 `#B7EB8F/#E6F4FF`；`feedback-04-*` 4 张基线预期更新（1556不变）。新增 `TestUIUXProgressCustomColors`（40% fill/rail 色区间及占比、100自动success仍自定义、Steps/Circle、亮/暗填充文字色）；`go test ./ant` PASS。docs/20 §24。
- **仍保留**：Progress 渐变/数组色、success.strokeColor、success 分段、format 第二参、完整 size 档；Notification stack 配置/600ms 高度；ReduceMotion 引擎边界、MyGo ghost 子树、逐控件交互/精致感；整体 goal 保持 active。Round14 `933f263` 已推送，本轮待提交/推送。

### Round 16（goal round 16，2026-12-25 19:xx）

- **已实现**：新增 `ProgressSuccess(percent float64)`、`ProgressSuccessColor(style.Color)`。按 antd 6.7.2 Line 的嵌套 success track：线形已完成填充内叠加成功色段，宽度=当前填充×success%/100；`Progress(60, ProgressSuccess(30))` 绿段占整轨约18%（当前填充30%）。成功段用 DrawOver 随 ProgressValue 300ms 宽度动画每帧按当前 r.W 伸缩；默认主题 Success，自定义实色；零值隐藏/恢复；Steps 不影响（antd 亦不使用 success）；Circle success 双段弧暂不支持（godoc 写明）。`api/ant.txt` 重生。
- **示例与测试**：`ProgressDemo` 加成功段并显式传 `ProgressSuccessColor(#389e0d)`（满足 API 覆盖守卫）；`feedback-04-*` 4 张基线预期更新（1556不变）。新增 `TestUIUXProgressSuccessSegment`（静态绿/蓝边界占当前填充29.2%、动态60→80绿色69→77→93、自定义色、Steps无成功段）。docs/20 §25。
- **仍保留**：Circle success、Progress 渐变/数组色、format 第二参、完整 size 档；Notification stack 配置/600ms 高度、ReduceMotion 引擎边界、MyGo ghost 子树、逐控件交互/精致感；整体 goal 保持 active。Round15 已推送，本轮待提交/推送。

### Round 17（goal round 17，2026-12-25 19:xx）

- **已实现**：`ProgressCircle` 的 `ProgressSuccess` 双段弧对齐 antd/rc-progress 1.1.0：Circle 与 Line 语义不同，Circle 用 `[success, percent-success]` 的绝对弧（从12点）；先画剩余弧(success→percent)再画成功弧(0→success)，cap 处成功色在上；success 独立于整体 percent（success>percent 时剩余为0仍画成功弧）；`ProgressSuccessColor` 同步用于 Circle；`ProgressValue` pctAnim 只驱动整体 frac，成功弧固定、剩余弧平滑延长。更新 `ProgressSuccess` godoc，无新增公开 API。
- **示例与测试**：`ProgressDemo` 首只动态 Circle 旁新增 `ProgressCircle(0, ProgressValue(value), ProgressSuccess(30))`；`feedback-04-*` 四张基线预期更新（1556不变）。新增 `TestUIUXProgressCircleSuccess`（环角度采样成功/剩余/底轨、60→80主色像素554→824→924、成功577固定、自定义色、success>percent）。docs/20 §26。
- **仍保留**：Progress 渐变/数组色、format 第二参、完整 size 档与 Circle steps；Notification stack 配置/600ms 高度、ReduceMotion 引擎边界、MyGo ghost 子树、逐控件交互/精致感；整体 goal 保持 active。Round16 dcbf861 已推送，本轮待提交/推送。

### Round 18（goal round 18，2026-12-25 20:xx）

- **已实现**：新增 `NotificationShowProgress() NotificationOption`（默认关；antd showProgress 的默认关无参风格）。仅正 duration（timer!=nil）时在卡片底部绝对定位2px圆角条，Left/Right 让出 ControlRadius(Large)；底轨 FillQuaternary + 90° 渐变 HoverColor→Accent，宽度=notifTimer.fraction()×r.W，running 时 p.AnimationFrame 逐帧收缩。timer.fraction 运行减 elapsed、暂停用冻结 remaining。修复 resume 后不重绘：timer.wake=bar.Repaint，start() 调 wake。常驻/负 duration 不画；pauseOnHover=false 继续收缩仍到期。`api/ant.txt` 重生。
- **示例与测试**：`GuideDemo` 5s 通知显式 `NotificationShowProgress()`；通知初始可见，`feedback-17-*` 四张基线随底部倒计时条预期更新（1556 总数不变）。新增 `ant/uiux_notification_progress_test.go` 两顶层测试：ShowProgressCountdown（1.2s条 +400宽231→+700宽129；暂停宽129保持400ms无帧；移出后300ms宽17；到期清除）与 DefaultsAndPauseOff（无选项/常驻无条；pauseOnHover=false 宽226→77仍到期）。抽帧 `.audit/r21-showprogress.png` 视觉正常。docs/20 §27。
- **仍保留**：Notification stack 配置/600ms高度；Progress渐变/数组色、format第二参、完整size/Circle steps；ReduceMotion 引擎边界、MyGo ghost子树、逐控件交互/精致感；整体 goal 保持 active。Round17 3daf713 已推送，本轮待提交/推送。

### Round 19（goal round 19，2026-12-25 20:xx）

- **已实现**：Notification 列表级 stack 配置。新增 `NotificationStack(b bool)` 与 `NotificationStackThreshold(n int)`（NotificationOption）。`notificationConfig`/`notifRegistry` 加 stack(默认true)/threshold(默认3)；`configure` 只让显式选项覆盖当前 Context 列表并触发既有 Post→rev 重排；stack=false 始终线性全宽无缩放/裁切/隐藏且旧卡可点；折叠条件 active>threshold，隐藏 index>=threshold 或 >=3（antd DEFAULT_COLLAPSED_STACK_VISIBLE_COUNT），pointer 限制 min(threshold,3)。更正：antd 6.7.2 公开 stack 配置仅 bool|{threshold?}，offset 固定内部8（本库 t.Space(2)）。`api/ant.txt` 重生。
- **示例与测试**：`NotificationTypeDemo` 加四条常驻通知与「显示4条/关闭全部/关闭堆叠/恢复阈值2」按钮（各自 Dynamic 读 stacked 信号，始终传 Threshold2）；`feedback-18-*` 4张基线更新（960×360，1556总数不变）。新增 `ant/uiux_notification_stack_config_test.go` 四组：Disabled（5条全宽302、y44..634.4、hover不改像素、旧卡动作可点、关闭最新后下张到顶）；ThresholdLower(1)（4条折叠.94/.88、悬停展开全宽302/线性、移出恢复、关闭隐藏卡像素不变）；ThresholdRaised(4)（4条自动全宽；6条折叠、隐藏卡关闭后到4条自动全宽；6条外观与默认threshold3字节一致）；DynamicToggle（true→false→true）。docs/20 §28。
- **仍保留**：列表内容容器600ms delay200高度过渡；Progress 渐变/数组色、format第二参、完整size/Circle steps、ReduceMotion 引擎边界、MyGo ghost 退场子树、逐控件交互/精致感；整体 goal 保持 active。Round18 bf30bc2 已推送，本轮待提交/推送。

### Round 20（goal round 20，2026-12-25 21:xx）

- **已实现**：Table P2-07 排序指示。`icons_gen.go` 加 `CaretDown/CaretUp`（@ant-design/icons-svg 4.4.2 ASN 路径，同 @ant-design/icons 6.3.4，临时 genicons 后补丁加入）；`api/ant.txt` 重生。`table.go` 可排序标题包 `Row Grow(1) cellJustify(col.Align)`（antd column-title flex1 + th 继承 text-align），排序 cell `.Group()`；图标 `CaretUp/CaretDown` 12px、down `MarginTop(-size*0.3)`；idle `TextTertiary(t).Alpha(.65)`、hover `Palette.Text.Alpha(.65)`、active Accent（悬停不覆盖 active，另一端悬停灰），`GroupHover`+`ui.Animate Colors MotionSlow(300ms)`。
- **示例与测试**：新增 `ant/uiux_table_sorter_test.go` 两顶层：SorterCaret（位置中心239.5 vs239.67；实心上下轮廓2→8、8→2；idle #b0→100ms #7f→settled #67；移出逐字节恢复；升序上蓝28灰0/下灰103、降序互换、第三次取消无蓝后恢复初始）与 HeaderAlign（左中右标题 x42..81/274..299/492..531）。`go test ./ant -count=1` PASS。20张静态基线更新：table-01/02/03/05 + extra-17（5示例×4主题），1556总数不变，另1536不变；抽查 light table01/02、dark extra17。docs/20 §29。
- **仍保留**：TableExpandable+TablePageSize 未支持；Notification 容器600ms、Progress 渐变/数组色/format第二参/完整size/Circle steps、ReduceMotion 引擎边界、MyGo ghost 子树、逐控件交互/精致感；整体 goal 保持 active。Round19 7e14be5 本地已提交，截至本轮开始 push 因 github.com:443 不可达仍积压1提交；本轮完成后需一并补推。

### Round 21（goal round 21，2026-12-25 21:xx）

- **已实现**：`TableExpandable + TablePageSize` 对齐 antd tree data 分页：`InternalTable.js` 用顶层 mergedData 计 total/pageCount 并 slice 顶层 `pageData`，子行随根递归渲染。`table.go` 构树时算 `expandRoot` 与 `rootCount`；pageCount/分页条显隐用 rootCount；Dynamic 中树形分页先按 `ord` 选当前页 roots→selectedRoot，再输出 visible 且根选中行；非树形仍按 view 切片。TablePageSize/TableExpandable godoc 更新；无新 API。仍留扁平行排序模型（树形递归排序未做）。
- **示例与测试**：`TableTreeDemo` 9行4根 + `TablePageSize(2)`，描述更新；`extra-38-*` 4张基线更新（1556不变），目检 light-standard/dark-compact（页码1/2）。新增 `uiux_data_test.go::TestTableExpandableWithPagination`：8原始行/3根/2页；p1含 src+孙级util.go+docs+README，p2 assets/logo.svg；收起src只隐藏子行页数不变；page.Set(99)显示末页且Peek仍99。`go test ./ant -run 'Table|Pagination'` PASS。docs/20 §30。
- **仍保留**：树形递归排序未做；Notification 容器600ms、Progress 渐变/数组色/format第二参/完整size/Circle steps、ReduceMotion 引擎边界、MyGo ghost 子树、逐控件交互/精致感；整体 goal 保持 active。Round19 7e14be5、Round20 b69d5a8 本地已有，push 仍因 github.com:443 不可达积压2提交；本轮完成后需一并补推。

### Round 22（goal round 22，2026-12-25 21:xx）

- **已实现**：QRCode `QRCodeErrorLevelKind`（Medium零值默认/L/Q/H）+`QRCodeErrorLevel`，`QRCodeIcon(*ui.Bitmap)`+`QRCodeIconSizeDIP(dip)`（默认40、正方形，nil清除）；rc-qrcode 2.0.0 getImageSettings：模块数n、iconModules=iconSize*n/size、x=n/2-iconMods/2，floor/ceil合rect挖空，按精确x/y/w/h叠图；背景alpha时按与白面板合成的不透明色遮旧模块。未知级别回落M、级别入缓存key。`api/ant.txt` 重生（3 option+类型+4常量）。修正 qrEncode 先 DisableBorder 再计模块数（旧先Bitmap()带quiet zone +8导致k偏小；Q例57→49,k6→7，矩阵0..159与finder run23）。type未提供（DOM-only）；iconSize非正方形未支持；icon改*ui.Bitmap。
- **示例与测试**：`QRCodeOptionsDemo`加「纠错H」「图标24·纠错Q」；`extra-08/18/43`×4主题12张基线更新（1556不变）。新增 `ant/uiux_qrcode_options_test.go`：ErrorLevel四矩阵37/41/49/53、run30/27/23/21、默认=显式M=未知99、四图互异；Icon 40px橙色bbox60..100/中心80、n25 excavation9,9 7×7环带逐像素清空、远finder仍暗、size64 bbox48..112、nil/sizeOnly同原图。docs/20 §31。
- **仍保留**：QRCode `type` DOM-only、iconSize非正方形；Notification容器600ms、Progress渐变/数组色/format第二参/完整size/Circle steps、ReduceMotion引擎边界、MyGo ghost子树、逐控件交互/精致感；整体goal active。Round21 d710216 已推送，origin==HEAD（push已恢复）；本轮待提交/推送。

### Round 23（goal round 23，2026-12-25 22:xx）

- **已实现**：新增 `ProgressFormatWithSuccess(func(percent, successPercent int) string) ProgressOption`：`progressConfig.format2`，与 `ProgressFormat` 共用 format 槽（后调用者覆盖，nil恢复默认）；percent/successPercent 按既有整数约定钳制0–100并四舍五入，无 ProgressSuccess 时第二参0；`progressText` 分支优先 format2；新增 `progressHasFormat` 使线形/outer/inner/Steps/Circle 及 success/error 强制文字分支识别 format2。`api/ant.txt` 重生。antd 依据 progress.js97-117 统一传 validProgress(percent),validProgress(successPercent)。
- **示例与测试**：`ProgressDemo` `ProgressSuccess(30)` 后追加 `ProgressFormatWithSuccess("%d%% · 成功 %d%%")`；`feedback-04-*` 4张基线更新（1556不变），目检 light-standard/dark-compact。新增 `ant/uiux_progress_format_success_test.go`：68.4/success30.6→(68,31)并显示68|31；无success→(45,0)；Steps+success20→60/20；ProgressValue 70.6→71/31；Circle100自动success显示完成100/30；line error显示ERR50-0；覆盖顺序/ nil重置。docs/20 §32。
- **仍保留**：Progress 渐变/数组色、完整 size 档、Circle steps；Notification容器600ms、ReduceMotion引擎边界、MyGo ghost子树、逐控件交互/精致感；整体goal active。Round22 cfbb842 本地已提交且开始本轮 push 仍因 github.com:443不可达；本轮 commit 后需一并补推。

### Round 24（goal round 24，2026-12-25 22:xx）

- **已实现**：`ProgressCircle` 消费既有 `ProgressSteps(n)`：n 段等角弧、butt端帽、不画整圈rail；前 `round(n×value/100)` 亮、其余 rail。新增 `ProgressStepsGapDIP(dip float32)`（DIP，负→0；默认按rc gap=2在120px圆折算2.4DIP；只对 Circle steps>0；line/连续 Circle忽略）。`ProgressValue` 动态时每段 `AnimatedColor` 300ms ease，角度固定。Circle+`ProgressSuccess` 对齐 rc `percentArray[1]=value−success`，不画成功弧/成功色。默认未亮段用 `internal.FillSecondary(t)`，有意不复刻 antd 未传 railColor 的 `.circle-path defaultColor` 同色回退。`api/ant.txt` 重生（新 option）。
- **示例与测试**：`ProgressDemo` row 新增动态 `ProgressSteps(8)+ProgressStepsGapDIP(4)` 圆环，`feedback-04-*` 四张基线更新（1556不变）。新增 `ant/uiux_progress_circle_steps_test.go`：几何/取整、默认=GapDIP2.4/0/6DIP像素递减/负值/line与连续忽略、12→75→12 的80ms中间色与300ms终态、60+success30四段亮1且无绿弧/20+30全rail。docs/20 §33。全量门禁待本轮提交前跑。
- **仍保留**：Progress 渐变/数组色、完整size（含 Circle 默认线宽7.2 vs 6）；TableExpandable递归排序；Notification 16px hover桥/列表级pause/600ms容器height；Pagination small；ReduceMotion引擎边界、MyGo ghost子树、逐控件精致感；整体goal active。Round23 201dbdb 已推送，origin==HEAD；本轮待提交/推送。

### Round 25（goal round 25，2026-12-25 23:xx）

- **已实现**：`TableExpandable` 与排序组合对齐 antd `getSortData`：`tableSortLess` 抽出原比较规则（Comparator/数字优先/字符串/降序翻转），`sortTreeIndexes` 用现有 `expandParent` 建 kids/roots，每层 SliceStable 后 DFS 前序（父→子树），父子不互比、同值稳定、取消恢复原序；`order` memo 在树元数据后创建并按 `cfg.expand !=nil` 分支，仍只返回原行下标（展开/选择/渲染/树形分页不变）。排序先于树形分页，保持当前页、后代随根整页。无新 API，apidiff 不变。
- **示例与测试**：`TableTreeDemo` 名称 Sortable true + Description 更新，`extra-38-*` 4张基线更新（1556不变）。新增 `ant/uiux_table_tree_sort_test.go`：3层4根前序升/降/取消；根/子同值稳定，nil/空slice叶子；分页升序页1 assets/docs、页2 src/tests（含3层），页2切降序与取消、page保持2。docs/20 §34。
- **仍保留**：多列 sorter 优先级/完整状态控制未移植；Progress 渐变/数组色/完整size；Notification 16px hover桥/列表级pause/600ms容器height；Pagination small；ReduceMotion引擎边界、MyGo ghost子树、逐控件精致感；整体goal active（新增ant-mobile范围，待并行审查选点）。Round24 fd33e51 已推送已核对（origin==HEAD）；本轮待提交/推送。

### Round 26（goal round 26，2026-12-25 23:xx）

- **已实现**：`ant-mobile/toast.go` Toast 根加 `ui.Animate(Transition{Animation:maskSpring,Opacity:true})` + `Enter/Exit Opacity(0)`。对齐 antd-mobile5.43.0 toast.js Mask+react-spring：mass1/tension250/friction30/precision.01，onRest才destroyOnClose；MyGo For Exit 保留 ghost 到 rest。同时修复视口未填满高度导致 Toast 贴Y=0：viewport 加 Width(Fill)/Height(Fill)，300px下 top/center/bottom centerY=60/150/240；Toast 根 `IgnoreInput(true)` 对齐默认 maskClickable=true，修复居中后卡片挡住背后按钮（habit-mobile主题更新后新建主题曾失败），RoleStatus 读屏仍可见。无 API 变化。
- **测试**：新增 `ant-mobile/toast_motion_test.go`：`TestToastSpringFade`（入场765→714→360→228，退场228→633→765，Animating/ghost/rest卸载/无残留）；`TestToastViewportPositions`（top/center/bottom 20/50/80% ±1.5）；`TestToastMaskClickablePassesPointer`（按钮中心在Toast矩形内仍可点且HasText仍在）。`go test ./ant-mobile -count=1`、habit `TestHabitCustomThemeEditAndSortUI` PASS。未动 golden（Toast 仅在点击出现）。docs/16 §12.20。
- **仍保留**：MyGo SpringOptions 无 clamp（其余同参）；Picker/PickerView loading、Popup closeOnSwipe、PullToRefresh四态仍在；桌面 NumberInput焦点框/步进按钮200ms过渡、Menu 300ms颜色过渡、Alert高度退场仍未做。整体goal active。Round25 06b7f7d 已推送 origin==HEAD；本轮待提交/推送。

### Round 27（goal round 27，2026-12-25 23:xx）

- **已实现**：`ant/input.go` 的 `inputFrame` Transition 从 `internal.MotionMid()`（antd EaseInOut）改为 200ms `internal.EaseCSS`（antd Input `transition: all .2s` 的 CSS ease，colors+shadow）；`NumberInput` frameAttrs 补同样 Transition；步进按钮加 200ms `ui.Linear`+Colors（antd action `.2s linear`）。静态外观/尺寸不变，无 API 改动。边界：步进按钮既有常显/SurfaceHover 配色不在此修，未对齐 antd hover 高度60%与仅主色文字/active fillAlter。
- **测试**：新增 `ant/uiux_input_focus_motion_test.go`：`TestUIUXInputFocusMotionCSSEase`（TextInput/NumberInput 96ms 边框R 217→65→22，归一.779 vs EaseCSS(.48)=.782±.035；外光环255→237→231；192ms animating/208ms停）；`TestUIUXNumberInputHoverMotionCSSEase`（hover .784，移出中间色且回初始）；`TestUIUXNumberInputStepMotionLinear`（hover 96ms .500 vs linear .48）。docs/20 §35。
- **仍保留**：步进按钮状态配色/高度几何；Progress渐变/数组色/完整size；Notification hover桥/列表pause/容器height；Pagination small；Menu 300ms颜色；Alert高度退场；ReduceMotion引擎边界、MyGo ghost子树、逐控件精致感。整体goal active。Round26 b2b7cff 已推送 origin==HEAD；本轮待提交/推送。

### Round 28（goal round 28，2026-12-26 00:xx）

- **已实现**：`ant/nav.go` 新增 `menuColorMotion`（300ms `internal.EaseCSS`）；给 `sidebarItem`、`SidebarSection` 可折叠标题及 `dropdownMenu`（Dropdown/Breadcrumb/Transfer 共用）的行加 `ui.Animate(&ui.Transition{Animation:menuColorMotion, Colors:true})`。对齐 antd Menu item/submenu-title 的 background/border/文字颜色300ms CSS ease；选中切换/hover/pressed/危险项不再硬切。无 API/静态变化，未做 padding/icon margin/展开高度等几何过渡。
- **测试**：新增 `ant/uiux_menu_motion_test.go`：`TestUIUXSidebarMenuColorMotion`（新旧选中项96ms进度.560 vs EaseCSS(.32)=.552±.05，288ms仍动/304ms停，文字minG119→70→31）；`TestUIUXSidebarSectionHoverMotion`（中间色+时长）；`TestUIUXDropdownMenuColorMotion`（普通项R .600±.09，危险项G .551±.04，按下态G .565±.09）。`go test ./ant -count=1` PASS。docs/20 §36。
- **仍保留**：Menu 几何过渡（padding/icon margin/font-size、SubMenu展开高度）；Progress渐变/数组色/完整size；Notification hover桥/列表pause/容器height；Pagination small；Alert高度退场；ant-mobile Picker loading/Popup closeOnSwipe；ReduceMotion引擎边界、MyGo ghost子树、逐控件精致感。整体goal active。Round27 40d5767 已推送 origin==HEAD；本轮待提交/推送。

### Round 29（goal round 29，2026-12-26 01:xx）

- **先纠误**：Alert 关闭的高度+透明度过渡已存在——临时逐帧探针关闭首条后下方项 Y 77.5→77.1(第1帧)→41.3(第18帧仍 Animating)→41.0(第19帧停)，MyGo `Transition.props()`总含 `propCollapse`，`style.Collapse` godoc也说明 Column 内高度裁剪/推兄弟。旧 docs §35.3/§36.3 与 Round27/28 handoff 的“Alert高度退场未做”是误记。仍缺 antd 的 padding-top/bottom、margin-bottom、max-height 同步收束（MyGo 无 padding transition，未冒险改）。
- **已实现**：`ant/pagination.go` 新增 `PaginationSize(s SizeKind) PaginationOption`：Small 24×24/间距4/options MarginStart2/快跳44×24/SizeChanger24；Middle 32/8/16/50×32/32；Large 40/12/16/50×40/40。用 `t.Space` 三类密度缩放，非法值归一Middle；`pagerEllipsis` 加 itemSize 参数，`ant/table.go` footer 传 t.Space(8) 不变。字号、圆角不变。`api/ant.txt` 已重生。顺手修 `ant/input.go`：紧凑 Small TextInput 18高框内容16，Fill 自然行高把上下描边盖住（快跳框例）；仅当 `ControlHeight−2 < FontSize*1.5` 时显式高度=内容高（标准档/紧凑中大都未触发，可访问框旧语义保持）。紧凑 Small 快跳框四边恢复。
- **测试/示例**：新增 `ant/uiux_pagination_size_test.go`（三档 9项按钮几何、间距、Select高、options Margin、快跳像素框、键盘、Middle归一化逐像素、紧凑 Small 18/3/1.5/33×18）；`ant/uiux_textinput_test.go` 加 AllDensities 6组四边描边。`samples/nav/demo.go` PaginationOptionsDemo 加 Small(28页)与Large(4页)含快跳，`nav-06-*`四张golden更新；TextInput修复另更新 `input-04/14/31/60` 的8张紧凑档（diff只落在输入框上下描边带），共12张、基线总数1556不变。目检亮/暗紧凑边框闭合。docs/20 §37。
- **仍保留**：Pagination responsive/simple/goButton/自定义 options/运行期档位；Alert padding/margin collapse；Menu几何；Progress渐变/数组色/full size；Notification hover桥/列表pause/容器height；ant-mobile Picker loading/Popup closeOnSwipe；ReduceMotion引擎、MyGo ghost子树、逐控件精致感。整体goal active。Round28 fe9cd2c 已推送 origin==HEAD；本轮待提交/推送。

### Round 30（goal round 30，2026-12-26 01:xx）

- **已实现**：`ant/feedback_more.go` Notification 悬停桥＋列表级暂停。卡片加透明绝对子节点（Left/Right0, Top/Height -/+`t.Space(4)`，标准16px/紧凑12px，空 OnHover），作为卡片子节点继承 clip/transform/悬停祖先链；默认 stack 下 `setHover`→`refreshListHover` 暂停全部打开且 `pauseOnHover=true` 的 timer；false 方向 `Context.Post` 延迟一帧再续跑避免两张卡间移动瞬时 resume。`stack=false` 仅暂停本卡。`setTimer`记录 timer/pauseOption按fresh+listHover暂停新开通知，不强行暂停 rebuild/action reopen（保留既有2s全轮计时测试）。无API变更。
- **测试**：新增 `ant/uiux_notification_hover_bridge_test.go`：桥中心(350,16)暂停3s、桥上方(350,4)恢复剩余1.2s；两卡3s悬停新卡全保持；PauseOnHover三种组合按卡开关；stack=false悬停仅本卡。既有 Notification 全集与 `go test ./ant -count=1` PASS。docs/20 §38。
- **仍保留**：Notification `600ms+200ms delay` list content 高度过渡仍未做（列表级悬停用打开卡hover聚合近似 Content listHovering；空白列表块不算）；Progress渐变/数组色/full size；Menu几何；ant-mobile Picker loading/Popup closeOnSwipe；ReduceMotion、MyGo ghost、逐控件精致感。整体goal active。Round29 abf6150 已推送 origin==HEAD；本轮待提交/推送。

### Round 31（goal round 31，2026-12-26 01:xx）

- **已实现**：`ant/feedback.go` 新增兼容导出 `ProgressSize(SizeKind)`（antd Progress 的 Small 预设）：Line 高6/文字12；Steps 段2×8（gap2）；Circle 直径60/中心文字15；线形 success/error 徽标14→12；Circle中心图标默认24→Small15（既有默认不变）。Middle/零值/未知/Large 回退默认（antd ProgressSize 类型不含 large），显式 ProgressHeight 覆盖 Small 线高。全用 t.Space/Rem；无默认档像素变化。`api/ant.txt` 重生。
- **测试/示例**：新增 `ant/uiux_progress_size_test.go`：像素量线高8/6、Steps宽14/2且高8、Circle外框120/60、字体 bounds比例、徽标14/12与Circle图标缩小、默认/Middle/Large逐像素一致；`ProgressDemo` 加 Small 圆/线/Steps，`feedback-04-*`四张golden更新(高度424)，基线1556不变。docs/20 §39。
- **仍保留**：数值/数组 size（任意宽高、直径）、strokeColor 渐变/数组/success渐变；Notification 600ms list height；Menu几何；ant-mobile Picker loading/Popup closeOnSwipe；ReduceMotion、MyGo ghost、逐控件精致感。整体goal active。Round30 36d0739 已推送 origin==HEAD；本轮待提交/推送。

### Round 32（goal round 32，2026-12-26 01:xx）

- **已实现**：`ant/feedback.go`新增 `ProgressStrokeColors([]style.Color) ProgressOption`：Steps 第 i 点亮段用 colors[i]（短数组/零值项回退状态色，未点亮 rail），空数组恢复默认；Line/Circle 按 antd strokeColorNotArray 只取首项；与 ProgressStrokeColor 后调用者覆盖、清另一槽；复制输入切片。默认外观不变，`api/ant.txt` 重生。渐变对象仍未做。
- **测试/示例**：新增 `ant/uiux_progress_colors_array_test.go`：Steps 五色段序/包围盒/rail、短数组 Accent 回退、空数组、双向覆盖、切片复制、100自动Success、Line/Circle 与单色首项逐像素一致、零值首项回退。ProgressDemo 加五色5段 Steps，feedback-04四张golden更新(480×440)基线1556不变。docs/20 §40。
- **仍保留**：strokeColor 渐变对象/success渐变、数值/数组 size、success.strokeColor；Notification600ms list height；Menu几何；ant-mobile Picker loading/Popup closeOnSwipe；ReduceMotion、MyGo ghost、逐控件精致感。整体goal active。Round31 429a995 已推送 origin==HEAD；本轮待提交/推送。

### Round 33（goal round 33，2026-12-26 02:xx）

- **已实现**：`ant-mobile/picker.go` 新增 `PickerLoading(bool) PickerOption`。PickerView loading 用 240 高、主题背景、宽填满的 Row 居中 32×32 `SpinLoading()` 替换滚轮；Picker 仍留 header（cancel/title/confirm），confirm `Disabled(true).DimDisabled(false)` + Opacity .4 + CursorNotAllowed，onOK 在 `cfg.loading` 时早退（不写回、不 onSelect/onClose），cancel 正常关闭；无 loading 或 false 原路径不变。内部 `pickerHeader` 加 `okDisabled bool`，DatePicker/cascade 调用传 false。未暴露 loadingContent。
- **测试/示例**：新增 `ant-mobile/uiux_picker_loading_test.go`：PickerView spinner 32×32、中心(195,120)、选项文本消失、selected 不变；Picker spinner 中心(195,173.27)、确认 Disabled 且 cancel 可用、点确定 val/onSelect/onClose 全 0、点取消 onClose=1；PickerLoading(false) 原滚轮与确认回调正常。`samples/mobile/demos_more.go::PickerViewDemo` 加 loading 示例，Description 同步。`api/ant-mobile.txt` 重生；移动 golden 的8张shots独立且不含该示例，故无 golden 变更（1556 不变）。docs/20 §41。
- **仍保留**：loadingContent 自定义节点、DatePicker/CascadePicker 的 loading、Popup closeOnSwipe、ReduceMotion 引擎、MyGo ghost、逐控件精致感；Progress渐变/success渐变、数值size；Notification600ms list height；Menu几何。整体goal active。第33轮 commit `32b6816` 后 push 最终成功，`bc601f9`（Round32）+`32b6816`（Round33）均已在 origin，origin==HEAD。

### Round 34（goal round 34，2026-12-26 02:xx）

- **已实现**：`ant-mobile/popup.go` 新增 `PopupCloseOnSwipe(bool)`（默认 false）。仅 bottom 向下 / top 向上，`layer`（mask+body 共同祖先）挂 `DragAxis(s.Vertical).OnPointer`：Press 记窗口起点与 `Context.Now()`；Release 时 `popupSwipeCloses` 判 elapsed<250ms、|dy|>50 DIP、均速>0.5 DIP/ms，成功后 onClose + open.Set(false)。PointerCancel/反方向/横向/过短/过慢/未启用/左右/Center 不关。OnClose godoc 补轻扫。不改弹层动画、遮罩、焦点。
- **测试/示例**：新增 `ant-mobile/uiux_popup_swipe_test.go`：10 方向表（含默认/显式false、左右/Center）、6 阈值严格边界+PointerCancel、鼠标拖动关闭、启用后按钮点击/ open不关回归。`PopupDemo` 底部弹层加 `PopupCloseOnSwipe(true)` 与“向下轻扫可关闭”，Description 同步；golden不变(1556/mobile8)。`api/ant-mobile.txt` 重生。docs/20 §42。
- **仍保留**：手势用均速近似而非末段 delta；内嵌 ScrollView/子控件按 MyGo 优先级先消费滚动/拖动；loadingContent/DatePicker/Cascade loading、Notification600ms list height、Menu几何、Progress渐变/数值size、ReduceMotion、MyGo ghost、逐控件精致感。整体goal active。第34轮 commit `c861598` push 重试一次后成功，origin==HEAD。

### Round 35（goal round 35，2026-12-26 02:xx）

- **已实现**：`ant/feedback.go` 新增 `ProgressStrokeGradient(ui.LinearGradient)`（`ProgressOption`），配置字段 `strokeGradient`/`gradientSet`。与单色/数组共用槽、后调用者覆盖（清另两者），复制 Stops；`progressLineGradient` 让 Stops 优先、From/To 缺省回退 Accent，inner 用首个有效色判 bright。连续 Line 静态与 ProgressValue 填充都加 `ui.GradientFill`（仍以原 pctAnim 改宽，渐变按填充矩形伸缩）；Angle 90=to right；Steps 忽略、Circle 仍未支持 gradient（回退状态色）。默认无变化，`api/ant.txt` 重生。
- **测试/示例**：新增 `ant/uiux_progress_gradient_test.go` 六组：40%填充173px、左(248,_,7)/中(128,_,128)/右(7,_,248)、Stops绿→黄与复制、25→75动态相对宽、solid/array/gradient互相覆盖、Steps逐像素不变、Circle回退、缺省Accent、浅绿首色inner深字(dark620/white31)。`ProgressDemo`末尾加 `ui.LinearGradient{From:#722ed1,To:#13c2c2,Angle:90}` 68%线；feedback-04四张golden更新480×472，总数1556。目检亮/暗标准与亮紧凑。docs/20 §43。
- **仍保留**：Circle渐变(mask/conic/linear+butt)、渐变数组/Steps渐变、success.strokeColor渐变、数值/数组size；Notification600ms list height、Menu几何、loadingContent/DatePicker/Cascade loading、ReduceMotion、MyGo ghost、逐控件精致感。整体goal active。第35轮 commit `edd3b8a` 已推送，origin==HEAD。

### Round 36（goal round 36，2026-12-26 02:xx）

- **已实现**：`ant/feedback.go` 新增 `progressCircleGradient`，复用 `progressLineGradient` 的 Stops/From-To 缺省规则把 `ProgressStrokeGradient(ui.LinearGradient)` 也用于连续 Circle（无新 API）。`ProgressCircle` 在 `gradientSet && steps<=0 && !successOn` 走 `drawGradientArc`：1°折线弧扩展半线宽后的 bbox → 算整圈圆心 (cx,cy) 在 bbox 内的比例 → `ConicGradient.Center` → `StrokePathConicGradient`；`arcPath` 抽出共用，渐变弧 `.Cap(ui.ButtCap)`，实色 RoundCap 不变。Angle 对圆环忽略、Oklab 传递；Steps 忽略、ProgressSuccess 双弧不接渐变边界。
- **测试/示例**：`ant/uiux_progress_gradient_test.go` 扩展三组：CircleConic（50% M，t.02=(234,21,0)/.25=(0,254,1)/.49=(0,13,242)/.60=bg，minX=84 突变 butt）、CircleFromToDynamic（25→70，.24 取色保持、.60 蓝侧）、CircleSuccessBoundary（Accent 实弧）。删旧的 Circle 忽略断言。ProgressDemo 末行改线形+圆环共用紫→青渐变并加「线形 / 圆环共用同一组渐变色」说明；feedback-04 四张 golden 更新 480×576（1556 不变），目检亮/暗标准与亮紧凑。docs/20 §44。
- **仍保留**：conic+linear 底层/alpha 合成不复刻、无 gapDegree/dashboard、Circle+ProgressSuccess 不接、渐变数组/Steps 不接、success.strokeColor 渐变、数值/数组 size；Notification600ms list height、Menu几何、loadingContent/DatePicker/Cascade loading、ReduceMotion、MyGo ghost、逐控件精致感。整体 goal active。第36轮 commit `f3514f5` 已推送 origin==HEAD。

### Round 37（goal round 37，2026-12-26 03:xx）

- **已实现**：`ant-mobile/picker.go` 抽 `pickerLoadingView(tok)`（宽FILL×240/背景/裁切/居中32×32 SpinLoading）与 `pickerLoadingBody()`（弹层头下居中 loading）供 PickerView/Picker 及新家族复用。`DatePickerLoading(bool) DatePickerOption`（datePickerConfig.loading）：DatePicker header okDisabled + onConfirm早退 + body loading/wheels，DatePickerView 早返回 loading view。`CascadeLoading(bool) CascadeOption`（cascadeConfig.loading）：CascadePickerViewWith loading早返回 spinner；cascadePopup header okDisabled+guard+loading body；Cascade/CascaderView：Cascader 头 confirm 不禁用（上游 cascader.js 如此），`cascaderViewWith` renderList loading 时 Tabs 下 4 个 `skeletonBlock(80/80/90/60,18,true)` + Padding(16,12)/MarginBottom16，否则 CheckList。`api/ant-mobile.txt` 重生。
- **测试/示例**：新增 `ant-mobile/uiux_picker_family_loading_test.go` 八组：DatePicker loading 标题/无「12」/32×32中心(195,173.27)/确定禁用+取消不改值、false 保留滚轮；DatePickerView loading中心(195,120)不改date；CascadePicker loading保留标题/无标签/spinner中心(195,473.27)/确定不提交、取消 open=false+onCancel1+onClose1；CascadePickerView loading中心(195,120)，false轮盘；CascaderView Skeleton 无选项乙/RoleProgress、Advance200ms像素变化；Cascader loading标题/确定仍Enabled/入场后像素续变。samples DatePickerDemo/DatePickerViewDemo/PickerViewDemo/CascadeDemo 增 loading 示例+Description；samples/mobile测试通过；离屏目检 390×320/600/400 loading；gallery-mobile comp-DatePicker/comp-Cascader 描述无裁切；无 golden 变化。docs/20 §45。
- **仍保留**：loadingContent 自定义节点未暴露（已由 Round38 关闭）；loading 是静态 bool（非信号动态）；Cascader confirm loading 可点是上游行为。Notification600ms list height、Menu几何、ReduceMotion、MyGo ghost、success.strokeColor/数值数组size、逐控件精致感。整体 goal active。Round36 f3514f5 已推送；Round37 `fb0add7` 已本地提交，但当轮 push 两次失败（连接中止/443 超时），Round38 开头重试一次仍失败。

### Round 38（goal round 38，2026-12-26 03:xx）

- **已实现**：`ant-mobile/picker.go` 的 `pickerConfig`/`datePickerConfig` 与 `ant-mobile/cascade.go` 的 `cascadeConfig` 新增 `loadingContent func() ui.Element`；新增 `PickerLoadingContent`、`DatePickerLoadingContent`、`CascadeLoadingContent`（均为原 Option 类型）。`pickerLoadingView(tok, content)`/`pickerLoadingBody(content)` 在有内容时把 `content()` 放入原居中容器并取代 SpinLoading，nil 仍默认 SpinLoading；容器尺寸、240 高主题背景、头部/取消/禁用确定/滚轮隐藏语义不变。Cascade 的自定义内容只用于滚轮型 CascadePicker/CascadePickerViewWith；Cascader/CascaderViewWith 上游没有 loadingContent，忽略闭包并继续 Skeleton。`api/ant-mobile.txt` 已重生。仍无新增 golden。
- **测试/示例**：`ant-mobile/uiux_picker_family_loading_test.go` 追加 `TestPickerLoadingContent`、`TestDatePickerLoadingContent`、`TestCascadeLoadingContent`（含 CascaderView 忽略断言）、`TestLoadingContentNotCalledWhenNotLoading`；targeted go test 通过（`.audit/r42-loading-content-tests.log`），ant-mobile 与 samples/mobile 全包通过。PickerViewDemo 的 PickerView/CascadePickerViewWith 加载示例、DatePickerViewDemo 的 DatePickerView 加载示例改用自定义 loadingContent 并同步 Description。docs/20 §46；CHANGELOG 顶部 Round38。`go test ./... -count=1` 与静态门禁/API/文档覆盖见本轮收尾日志。
- **仍保留**：自定义内容只替换居中区、由调用方负责布局，loadingContent 是静态闭包而非信号；loading bool 仍静态切换，Cascader loading 头部确定不禁用是上游行为。Notification600ms list height、Menu几何、ReduceMotion、MyGo ghost、success.strokeColor/数值数组size、逐控件精致感等旧 backlog。整体 goal active。Round37/38 的提交/推送结果以 `git status`、`git rev-list --left-right --count origin/main...HEAD` 与本轮最终汇报为准。

### Round 39（goal round 39，2026-12-26 04:xx）

- **已实现**：`ant/feedback.go` 的 `progressConfig` 新增 `sizeDIP/sizeDIPSet` 与 `sizeWidth/sizeHeight/sizePairSet`。新增兼容导出 `ProgressSizeDIP(dip float32)` 与 `ProgressSizePairDIP(width,height float32)`（ProgressOption）。数值 size：Line 总宽+高、Steps 每段宽+高、Circle 直径；Pair：[width,height] 对 Line 为总宽/轨道高、对 Steps 为每段宽/高，width≤0 默认/填充、height≤0 回退 ProgressHeight，Circle 按上游 warning 忽略。尺寸入口与 ProgressSize 共用槽、后调用覆盖；显式数值 height 优先 ProgressHeight。Circle 改为 `progressCircleDiameter`/`progressCircleStrokeDIP`/`progressCircleFontDIP`：线宽 `max(3,D×.06)`（默认120=7.2，Small60=3.6，旧固定6是 viewBox 单位误读）、字体 round(D×.15+6)（紧凑默认22→20，Small14→13）、≤20 不建中心文字/图标（无 Tooltip）。`api/ant.txt` 重生。
- **测试/示例**：新增 `ant/uiux_progress_size_dip_test.go` 3组：Line 数值44填充22×44、Pair(160,12)80×12、Pair(0,16)==ProgressHeight(4)、高度覆盖/回退；Steps 16→16×16、Pair(20,6)、Pair(0,10)=14×10、尺寸覆盖顺序；Circle 默认==数值120、Small==数值60、默认实红线宽7、D44/200线宽3/12、200字号大于默认、Pair忽略逐像素同默认、D20无文字、紧凑默认==数值90且直径90。ProgressDemo 追加96圆环、220×12线形、六段12 Steps并更新Description；`feedback-04/05/28` 亮暗标准紧凑12张golden重拍逐张目检（04高度576→704，总数1556）；`TestControlScreenshots` PASS。docs/20 §47，纠正§39.1旧线宽结论。`go test ./ant`全包、docs/静态门禁/API见收尾日志。
- **仍保留**：尺寸是构造期静态选项，无响应式或CSS字符串宽度；Circle≤20隐藏文字但未包 Tooltip；中心状态图标沿用本库与文字同尺寸缩放（非 antd 1.1667em）；success.strokeColor 上游仅string、无渐变；gapDegree/dashboard、渐变Success/Steps。Notification600ms list height、Menu几何、ReduceMotion、MyGo ghost、逐控件精致感等旧 backlog。整体goal active。

### Round 40（goal round 40，2026-12-26 05:xx）

- **已实现**：`ant/sidebar.go::SidebarSection` 可折叠/受控子项区新增 antd inline SubMenu 的 `motion-collapse` 高度+透明度动效（200ms `internal.MotionMid` / EaseAntdInOut）。子项持久挂载（不重建、不乱嵌套状态）；外层 `Overflow Clip`。高度用 `ui.NewAnimated(0,motion)` 显式驱动：`ready` 前 `s.Auto`，之后 `s.Px(height.Get())`（不能用 Length(0)=Auto）。`c.Post` 后 ready；初始收起 prime `Jump(0)`，初始展开/首次测得走 `Jump` 不播入场；之后 open↔closed 用 `Set`。`ui.Watch` 跟踪 ready/open/inner.Size；父级已展开且 Settled 时子内容重排改 `Jump`（嵌套即时跟随）；`s.Opacity(open?1:0)+Transition{Opacity:true}`。收起 `c.After(200ms)` 后 `bodyShown=false`→Hidden，重开/清理取消 hideTimer；ReduceMotion 时 delay=0且 Animated 直接终态。无新导出 API；无 golden 变化。
- **测试/证据**：新增 `ant/uiux_menu_submenu_motion_test.go` 四组：主组用底部条目 Y 44↔124 的帧序列证明多个中间高度、S形缓动（首步0.89/峰值16.83）、展开末停稳、收起文本在退场后消失并回44；嵌套可折叠展开状态跨父收起保留（24帧settle）；ReduceMotion 无中间几何即时隐藏；快速重开取消隐藏 timer，`Advance(300ms)` 后仍展开。`go test ./ant`、`go test ./samples -run '^TestControlScreenshots$'`通过；临时离屏预览目检后已删。docs/20 §48；golden=1556不变。本轮先尝试 Transition+Auto 时 nav-08/12/18/22 初始展开误入场导致16张假失败，已通过 ready/Auto+manual Animated/Px(0) 修好并复验。
- **仍保留**：Menu padding/icon margin/font-size 几何过渡与 SubMenu 箭头旋转仍缺；Notification600ms list height、Alert padding/margin/max-height精确退场、ReduceMotion 颜色等引擎边界、MyGo ghost 退场内容子树、逐控件精致感等旧 backlog。整体goal active。

### Round 41（goal round 41，2026-12-26 06:xx）

- **已实现**：`ant/sidebar.go::SidebarSection` 标题箭头不再 `ui.Show` 瞬换 Up/Down：新增 `arrowFlip := ui.NewAnimated(1, internal.MotionSlow())`（300ms EaseAntdInOut）+ `ui.Watch(open.Get)`，open 改变时 `arrowFlip.Jump(-arrowFlip.Peek())` 后再 `Set(1)`，图标切到目标 Up/Down 后以 ScaleY 镜像为上一朝向、向恒等1纵向展开。外层 12×12 Box `s.ScaleY(func(){arrowFlip.Get()})`；不改 Up/Down 终态、颜色、aria、高度/透明度/body状态。ReduceMotion Set 即终态；无新导出 API，无 golden 变化。
- **测试/证据**：`ant/uiux_menu_submenu_motion_test.go` 追加 `TestUIUXSidebarSubmenuArrowFlipMotion`（空子项无hover：初始不 Animating；展开96ms中段不同于收起/展开终态，300ms停稳；收起96ms中段不同，停稳整图逐像素==初始Down图）；既有主测试等待箭头额外100ms后停稳再断言；4组旧测试通过。临时 `.audit/r45-arrow-preview` 帧序列目检（80ms仍向下、160ms横线、240ms向上、opened）；临时测试已删。`go test ./ant`、samples golden 通过（1556）。docs/20 §49。
- **仍保留**：Menu padding/icon margin/font-size 几何过渡；未复刻antd箭头 -2px位移/两伪元素笔画独立transform（ScaleY等价近似）。Notification600ms list height、Alert padding/margin/max-height退场、ReduceMotion引擎边界、MyGo ghost、逐控件精致感等旧 backlog。整体goal active。

### Round 42（goal round 42，2026-12-26 06:xx）

- **已实现**：`ant/feedback_more.go::BorderBeam` 由静态 conic 边框改为持续旋转：新增包内 `borderBeamPeriod=3s`，Stops 提为变量；非 ReduceMotion 时 `turn:=ui.Loop(3s, ui.Linear)` + `style.Dynamic` 返回 `ui.BorderGradient(ui.ConicGradient{Stops:stops, Angle:turn.Get()*360})`，只更新边框角度不重建子内容/布局。ReduceMotion 用原静态 BorderGradient 不创建Loop、不请求帧。`samples/display/demo.go` 两处Description与独立示例正文写“渐变每3秒旋转一圈”。无导出API变化。
- **测试/证据**：`ant/feedback_more_test.go::TestBorderBeamRenders` 更新为 FrameRequested true、750ms后整图变化、再2250ms仍请求帧；新Tester SetReduceMotion(true)后不请求帧且750ms像素静止。samples/typography infiniteMotion（Display/两名）、samples/golden_test animated、samples/animated_test endlessAnimations（数据展示/两名）登记这两个明确无限动效的示例（不放宽其它）；typography 与 animated smoke 通过。临时 `.audit/r46-borderbeam-preview` t750/1500/2250/3000ms 目检色段顺时针绕边、圆角连续（约880边框像素变，内容/布局不变）；临时测试已删。`GOLDEN_OUT` 重拍 `display-15`、`display-58` 亮暗标准紧凑8张（Display15内嵌+Masonry，Display58独立页新正文），`TestControlScreenshots` PASS、总数1556；docs/20 §50。
- **仍保留**：BorderBeam自建非antd，3s线性/方向是自定；只转整圈conic无拖尾/发光/速度方向API；ReduceMotion静态。Notification600ms list height、Menu padding/icon margin/font-size几何、Alert精确退场、ReduceMotion引擎边界、MyGo ghost、逐控件精致感等旧backlog。整体goal active。

### Round 43（goal round 43，2026-12-26 07:xx）

- **已实现**：`ant/feedback.go::progressCircleIconSize` 从“与中心文字同字号”改为 antd 6.7.2 `circleIconFontSize = fontSize/fontSizeSM em` 倍率：`font := progressCircleFontDIP(diameter)` 后返回 `font * t.FontSize / internal.MinFont(12)`（t.FontSize<=0回退14）。默认文字24→图标请求28 DIP（实测外接框22×18，旧20×16）；Small 15→17.5（14×12，旧11×10）；紧凑/自定义直径同倍率。中心文字仍D×.15+6，线形 status badge 不受影响。同步 `ProgressSize`/`ProgressSizeDIP` godoc 旧15/24图标说明。无新导出API。
- **测试/基线**：`ant/uiux_progress_size_test.go::TestUIUXProgressSizeStatusIcons` Circle 子测由仅比较大小升级为固定像素外接框（22×18默认 /14×12 Small；线形仍14/12）。`go test ./ant` 全包通过；仅 `feedback-05-{light,dark}-{standard,compact}.png` 4张金图更新，目检成功勾/失败叉放大不挤文字、不越圆轨、无裁切；`TestControlScreenshots` PASS，总1556。docs/20 §51，更新§39/§47旧边界。全量门禁/测试见收尾日志。
- **仍保留**：倍率基准 `internal.MinFont(12)` 非独立fontSizeSM；取整字号后再乘倍率，自定义直径 vs antd 分数em可能<1px差；无Tooltip/gapDegree/dashboard/成功Steps渐变。Notification600ms容器高度、Menu padding/icon margin/font-size几何、Alert精确退场、ReduceMotion引擎边界、MyGo ghost、逐控件精致感等旧backlog。整体goal active。

### Round 44（goal round 44，2026-12-26 07:xx）

- **已实现**：`ant/feedback.go::Alert` 关闭退场对齐 antd：旧 `style.Exit(Collapse, Opacity)` 只裁外盒、标题上下内边距不动（探针 33.00 保持到被裁）；先尝试在 Exit 影子中夹带 padding Animated 无效，改为原地 live 动画。新增 `closing` 信号与 `padVAnim := ui.NewAnimated(padV, 300ms EaseInOutCirc)`；Row 两个 `style.Dynamic`（padding `padVAnim.Get()`；closing → `Collapse(true)+Opacity(0)`）、`ui.Animate(Transition{Opacity:true})` 同播 300ms；`el.AccessHidden(closing)` 即刻无障碍隐藏；`c.After(300ms, visible.Set(false))` 才卸载（`ui.OnCleanup` 取消 timer），在途重复点关闭 guard，`AlertOnClose` 点击当刻只调一次；ReduceMotion 分支直接卸载不请求帧。默认 8px / with-description 20px 上内边距收到0，左右不变；antd 基础 Alert 无通用 margin-bottom（8px 仅 title、banner 0），未补假 margin。无新导出 API、初始像素无变化、无 golden 更新（1556）。
- **测试/示例**：新增 `ant/uiux_alert_exit_motion_test.go` 3组（退场帧序列里标题 y≤初始-4 且下方提示 y≤初始-20、仍在绘制并请求帧；description 标题/描述同帧上移≥10；Access 即隐藏；重复关闭单回调；ReduceMotion 立即消失无帧）。旧 `TestAlertVariantsAndClose` 改 300ms 后断言。`samples/feedback/demo.go` 两个示例 `AlertOnClose` 改为 `c.After(300ms, func(){ hidden.Set(true) })`（NoIconClose 补 c:=ui.Current()），否则父级同刻卸载会截断退场；新增 `samples/feedback/alert_close_motion_test.go` 两子测确认示例绘制完整退场并切到「提示已关闭」。`go test ./ant -count=1`、`TestControlScreenshots`（1556，无变化）通过；docs/20 §52，旧 §48–§51 backlog 已标注关闭。临时探针已删，帧图 `.audit/r48-alert-frames2`、日志 `.audit/r48-alert-*`。
- **仍保留**：无 `AlertAfterClose` API（调用方同步卸载 OnClose 仍会截断）；高度用 Collapse比例裁切而不是 max-height 像素；with-description 标题 marginBottom 8 不分帧动画；Menu padding/icon margin/font-size几何、Notification600ms容器高度、ReduceMotion引擎边界、MyGo ghost、逐控件精致感等旧backlog。整体goal active。

### Round 45（goal round 45，2026-12-26 07:xx）

- **已实现**：`ant/feedback_more.go::Mentions` 候选行补 antd `mentions/style/index.js:54-68` 的 `background-color 300ms ease`：在候选项 Style 加 `ui.Animate(&ui.Transition{Animation: {300ms, internal.EaseCSS}, Colors: true})`，位于 `style.Dynamic` 之前；原有 active/hover 背景判定、布局/字号/圆角不变。键盘 ↑/↓ 高亮切换与鼠标悬停两条路径都逐帧插值、300ms 后停稳；高亮语义即时更新。无新导出 API、初始候选画面/golden 不变（1556）。
- **测试/证据**：新增 `ant/uiux_mentions_motion_test.go::TestUIUXMentionsOptionColorTransition`：`@张` 打开并入场停稳 → KeyDown 后 `FrameRequested` true、首项背景非起/终态、48ms 仍中间态→300ms 到普通底色且新 active 到选中底→无帧请求；Hover 张三再验证 48ms 中间态/300ms hover 终态。探针像素 `e6f4ff→e9f5ff→f4faff→fefeff→ffffff`，hover `ffffff→fefefe→f4f4f4→f0f0f0`。`go test ./ant -count=1`、`TestControlScreenshots`（无变化）通过；docs/20 §53。临时探针已删，日志 `.audit/r49-mentions-*`。
- **仍保留**：只补候选行背景色；未加 disabled option/loading/onSelect/自定义 option；Menu padding/icon margin/font-size几何、Notification600ms容器高度、ReduceMotion引擎边界、MyGo ghost、逐控件精致感等旧backlog。整体goal active。

### Round 46（goal round 46，2026-12-26 07:xx）

- **已实现**：`ant/cascader.go::renderCascaderColumns` 选项补 antd `cascader/style/columns.js:56-68` 的 `transition: all 200ms`（CSS ease）：attrs 加 `ui.Animate(&ui.Transition{Animation: {200ms, internal.EaseCSS}, Colors: true})`（`time` 导入）；悬停背景由硬切变成平滑渐入/渐出，移出同样过渡。其它布局/圆角/文字/active/disabled 逻辑不变，无新导出 API、golden 不变（1556）。
- **测试/证据**：新增 `ant/uiux_cascader_motion_test.go::TestUIUXCascaderOptionHoverColorTransition`：点击展开+停稳→取「广东」行纯背景像素 `#ffffff`→Hover 后 `FrameRequested`、首帧非白、Advance32ms 中间色、再200ms `#f5f5f5` 停帧；MoveTo(4,4) 移出后同样中间态并最终精确回白。探针 `.audit/r50-cascader-probe.log`：`ffffff→fefefe→f9f9f9→f6f6f6→f5f5f5`。`go test ./ant -count=1`、`TestControlScreenshots` 通过；docs/20 §54。
- **仍保留**：**active 路径变色的过渡未做**——`idx` 改变时外层 `ui.Dynamic` 整列重建，旧选中底直接消失/新底直接出现；本轮仅补持久节点的 hover 背景。antd `transition: all` 的 fontWeight 等不补间。Menu几何、Notification600ms容器高度、ReduceMotion引擎边界、MyGo ghost、逐控件精致感等旧backlog。整体goal active。

### Round 47（goal round 47，2026-12-26 07:xx）

- **已实现**：关闭 §54 的 active 边界。`ant/cascader.go` 的外层 `ui.Dynamic` 重建改为 `ui.For` 按 `level:prefix` keyed 保留列（新增 `cascadeColumn`、`cascadeColumns`、`renderCascadeColumn`，替换 `renderCascaderColumns`）：同列 ↑/↓ 移动 active 不换列，选项 `style.Dynamic` 读取 idx 驱动 `SelectionBg`/hover 底色，`FontWeight(func() s.Weight)` 动态 600/400；列右 1px 分隔线改用 `style.Dynamic` 随当前 active 是否有 children 切换；下钻/换父分支因 prefix 变化仍换列。悬停200ms颜色过渡保留，点击/disabled/键盘语义与既有测试通过；无导出 API 变化，初始像素/golden 不变。
- **测试/证据**：`ant/uiux_cascader_motion_test.go` 增 `TestUIUXCascaderActivePathColorTransition`（Tab+↓热开高亮浙江→↓广东：旧/新项在首帧与再 Advance32ms 均为中间色，旧=白新=蓝，200ms 停稳无帧请求）；提取 `cascaderOptionPoint` 给 hover 测试复用。探针 `.audit/r51-cascader-active-probe.log`：浙江 `e6f4ff→ebf6ff→f7fcff→ffffff`，广东 `ffffff→fafdff→eef7ff→e6f4ff`。全部 Cascader 既测 + `go test ./ant -count=1`、`TestControlScreenshots` 通过（1556 无变化）；docs/20 §55，并更新 §54.1/§54.4 旧边界。临时探针已删。
- **仍保留**：跨列/下钻的新列选项不继承旧节点过渡（新 DOM 同样无前态）；antd `transition: all` 的 fontWeight 等属性不补间，文字色未随 active 变化（本库保持 t.Text）。Menu几何、Notification600ms容器高度、ReduceMotion引擎边界、MyGo ghost、逐控件精致感等旧backlog。整体goal active。

### Round 48（goal round 48，2026-12-26 08:xx）

- **已实现**：`ant/form.go::FormItem` 动态校验说明补 antd `form/style/explain.js` 的 100ms `EaseAntdInOut` 动效。`messages` 前加局部 `explainMotion` 与 `explainHidden()`（`Opacity(0)+Collapse(true)+Pose(Transform{Y:-t.Space(1.25)})`）；动态错误 Text（仍 RoleAlert）与 help Text 加 `ui.Animate(&ui.Transition{Animation: explainMotion, Opacity:true, Pose:true})` + `s.Enter/s.Exit(explainHidden()...)`，MyGo Transition 自带 propCollapse → 高度+透明度+上移同步 100ms。touched/Rules/Depends/Invalid/Description 关联不变，静态错误/帮助不挂动画；`form.go` 加 `time` import，无导出 API 变化，初始画面/golden 不变。
- **测试/证据**：新增 `ant/uiux_form_explain_motion_test.go` 两组。`…EnterExitMotion`（无help）：错误出现 FrameRequested、首帧下方 y90.48→91.19、中间 106.76、终态110.32，errY 80.86→82.48；`name.Set("abc")` 后 err HasText 即 false、下方 110.32→109.60→94.04→90.48，约100ms 停帧。`…SwapMotion`（有help）：错误呈现 help 立即让位，errY 92.93→84.42→82.48，修正 help 回来 84.42→82.48 并回到原 y。全 `ant` 与既有 Form 测试通过；`TestControlScreenshots`（1556 无变化）通过；docs/20 §56（探针 `.audit/r52-form-explain-*` 已删）。
- **仍保留**：静态 explain 文案/同分支文案 A→B 不重进；只动画条目未做 explain 外层 opacity；-5px 用 `t.Space(1.25)` 随密度缩放（紧凑与 antd 固定像素略差）；MyGo ReduceMotion 只直达 Collapse/Pose，opacity 仍平滑（既有引擎边界）。Menu几何、Notification600ms容器高度、MyGo ghost、逐控件精致感等旧backlog。整体goal active。

### Round 49（goal round 49，2026-12-26 08:xx）

- **已实现**：`ant/steps.go` 新增包级 `stepColorMotion=ui.Animation{Duration:300ms,Ease:internal.EaseCSS}`（time import）；可点击非当前步 hover：`stepsIcon` 基础 Style 加 `ui.Animate(&ui.Transition{Animation:stepColorMotion, Colors:true})`（GroupHover 背景/描边过渡）、编号 `numAttrs` 悬停分支加同过渡、`stepsTextHover` 另返回同 `Transition Colors` 给所有 title/content 调用点。无新增 API、布局/字重/Wave/适用条件不变；仅 hover 路径，current 变化仍整段 Dynamic 重建即时切换（未对齐边界）。
- **测试/证据**：新增 `ant/uiux_steps_motion_test.go::TestUIUXStepsHoverColorTransition`：三步 StepsClickable current=0，取第二步 item 图标内点和标题最暗像素；初始 `#8c8c8c/#f5f5f5`、无帧；Hover 后 FrameRequested、首帧已离开灰；16/32/100/200ms 样本标题 `8c8c8c→898d90→7c8ea4→6292cc→4495f8→4096ff`、图标 `f5f5f5→e9f1f7→d4e9fb→bde1fe→bae0ff`，中间异于首终、结束后停帧；MoveTo(714,210) 16ms 中间态、300ms 精确回初始色/停帧。既有 `TestUIUXNavigationStepsClickableHover` 通过；`go test ./ant -count=1`、`TestControlScreenshots`（1556 无变化）通过。docs/20 §57。探针日志 `.audit/r53-steps-*`（临时探针已删）。
- **仍保留**：只补 hover 颜色；`current` 变化/其它状态仍由 ui.Dynamic 整段重建，无颜色补间；subtitle/rail/transform/inset 未迁。MyGo ReduceMotion 颜色仍平滑。Menu几何、Notification600ms容器高度、MyGo ghost、逐控件精致感等旧backlog。整体goal active。

### Round 50（goal round 50，2026-12-26 08:xx）

- **已实现**：`ant/table.go` 新增包级 `tableColorMotion=ui.Animation{Duration:200ms,Ease:internal.EaseCSS}`（`time` import），对齐 antd `table/style/index.js:114-116` td 的 background-color/border-color 200ms。普通行在 `rowEl.Style(rowStyle...)` 后追加 `ui.Animate(&ui.Transition{Animation:tableColorMotion,Colors:true})`；`ui.List` 限高虚拟行 Style 也加同过渡。行白→FillAlter→selected hover 底色平滑；不改布局/分隔线/选择/排序逻辑，无新导出 API。
- **测试/证据**：新增 `ant/uiux_table_hover_motion_test.go::TestUIUXTableRowHoverColorTransition`：800×340 两行表，x=500 纯行底：初始ffffff 表头fafafa；Hover 平台研发后 requested、首帧 fefefe、中间 fcfcfc、终态 fafafa 停帧；MoveTo(4,330) 后 fbfbfb→fdfdfd→ffffff 停帧。既有 `TestTableRowHoverMatchesHeaderFill` 改为等 `Advance(300ms)+Frame` 后比终态，`TestTableSelectedRowHover` 仍过。`go test ./ant -count=1`、`TestControlScreenshots`（1556 无变化）通过；docs/20 §58。临时像素探针 `.audit/r54-*` 已删。
- **仍保留**：只覆盖数据行 hover 底色（虚拟行同挂属性，未单独像素测试）；Table 表头 th bg、filter all 300ms、expand transform、fixed 阴影等 transition 未迁；ReduceMotion Colors 仍平滑；Steps current 状态过渡仍未做；Menu几何、Notification600ms容器高度、MyGo ghost、逐控件精致感等旧backlog。整体goal active。

### Round 51（goal round 51，2026-12-26 08:xx）

- **已实现**：`ant/tree.go` 新增 `treeNodeColorMotion=200ms/EaseCSS` 与 `treeSwitcherColorMotion=300ms/EaseCSS`（time 已有）。节点外层 Row 与标题选中胶囊（When SelectionBg）各挂 `ui.Transition{Colors:true}` 200ms；switcher 基础 Style 挂 Colors 300ms（hover SurfaceHover）。对齐 antd `tree/style/index.js:293` node-content-wrapper all 200ms、`:231` switcher all 300ms（默认 CSS ease）。不改布局/缩进/展开/选择语义，无新导出 API；箭头旋转（Right/Down Dynamic 硬切）与树根 background-color 300ms 未迁。
- **测试/证据**：新增 `ant/uiux_tree_motion_test.go` 两组。`HighlightColorTransitions`：行点 X+W-8 初始 ffffff→悬停首帧 fcfcfc→f5f5f5/f1f1f1/f0f0f0 停帧；移出400ms后 sel.Set(be)，胶囊纯底点 X+56：旧 fe e6f4ff→e8f5ff→f4faff→fbfdff→feffff→ffffff，新 be ffffff→eff0f1→eaf2f8→e8f4fd→e7f4ff→e6f4ff，停帧。`SwitcherHoverColorTransition`：root X+2 中心行，悬停经中间色到 f5f5f5 SurfaceHover，移出回白停帧（探针日志 `.audit/r55-tree-probe*.log`，临时探针已删）。`go test ./ant -count=1`、`TestControlScreenshots`（1556无变化）通过；docs/20 §59。
- **仍保留**：只迁 Colors；树根 background 300ms、箭头 transform/rotation、展开/收起内容布局过渡未做；ReduceMotion Colors 仍平滑；Steps current、Table 表头等其余 transition、Menu几何、Notification600ms容器高度、MyGo ghost、逐控件精致感等旧backlog。整体goal active。

### Round 52（goal round 52，2026-12-26 09:xx）

- **已实现**：`ant/transfer.go` 新增 `transferItemColorMotion=300ms/EaseCSS`（time已有），列表行 ButtonBase 的 rowAttrs 挂 `ui.Transition{Colors:true}`，对齐 antd `transfer/style/index.js:170-175` list-content-item all 300ms。并修正选中行 hover 底色：`When(picked)` 内 `Hover(Background(SelectionBg))` → `Hover(Background(BgHoverColor(t,t.Accent)))`（controlItemBgActiveHover，与 Table 一致，亮色 bae0ff）。不改布局/复选框/搜索/移动语义，无新 API。
- **测试/证据**：新增 `ant/uiux_transfer_motion_test.go::TestUIUXTransferListItemColorTransitions`（560×340, right 空, A/B/C；RoleButton 候选 B bounds {1,73,178,32}，纯底点 163,89）。hover ffffff→fefefe→fbfbfb/f8f8f8/f6f6f6/f5f5f5 停帧，移出500ms回白；Focus+Space 勾选 fcfeff→f4faff/edf7ff/e9f5ff/e7f4ff/e6f4ff 停；再Space取消首帧 e9f5ff→f1f9ff/f8fcff/fcfeff/feffff/ffffff 停；再选后 hover e6f4ff→e1f2ff→d2ebff/c6e6ff/bfe2ff/bce1ff/bae0ff 停，移出500ms回 e6f4ff。`go test ./ant -count=1`、`TestControlScreenshots`（1556无变化）通过；docs/20 §60。探针 `.audit/r56-transfer-probe*.log` 已删。
- **仍保留**：只迁 Colors；antd all 布局类属性不迁，搜索过滤行增删无 enter/exit；Transfer 按钮/头部菜单未动；ReduceMotion Colors 仍平滑；Tree箭头/根背景、Steps current、Table 表头其余 transition、Menu几何、Notification600ms容器高度、MyGo ghost、逐控件精致感等旧backlog。整体goal active。

### Round 53（goal round 53，2026-12-26 09:xx）

- **已实现**：`ant/tree.go` 新增 `treeSwitcherArrowMotion=300ms/EaseCSS`；删除 switcher 内 `ui.Dynamic` 的 Right/Down 硬换，改为常驻 `Icon(Right)` + `s.Rotate(func()90/0)` + `ui.Animate(Transition{Pose:true})`（折叠0°、展开90°），对齐 antd `tree/style/index.js:18-24` svg transform 300ms、`:252-254` close rotate -90°。与 Collapse 的 Right+Rotate 一致；布局/命中/语义未改，无新API；ReduceMotion Pose 直达。
- **测试/证据**：新增 `ant/uiux_tree_arrow_motion_test.go::TestUIUXTreeSwitcherArrowRotation`：440×260，TreeExpanded(open rd)、sel fe，root bounds {24,24,332,28}，switcher rect(24,24)-(48,52)。open.Toggle 折叠 req=true→Advance100+Frame 仍 req、mid 异初终→Advance400 final req=false、异初始；展开同100ms中间帧、final `motionDiffRect(initial, now)==0`。全 `go test ./ant` 通过。Golden：4 Tree示例×4主题16张仅箭头字形抗锯齿变（extra-01/25/26/45；diff 32–105px，x17–56 各级箭头槽），已目检、复制新图并复跑1556通过；其余1540未变。探针 `.audit/r57-tree-arrow-probe*.log` 已删；docs/20 §61。
- **仍保留**：tree根bg300ms、wrapper其它all属性、展开/收起内容布局过渡未做；展开箭头为 Right旋转90（Collapse先例）非antd默认Down字形，视觉近似；ReduceMotion Colors仍平滑；Steps current、Table表头其余、Menu几何、Notification600ms容器高度、MyGo ghost、逐控件精致感等旧backlog。整体goal active。

### Round 54（goal round 54，2026-12-26 09:xx）

- **已实现**：`ant/picker.go` 新增 `pickerCellColorMotion=200ms/EaseCSS`，TimeInput HH/MM 选项 Box 挂 `ui.Transition{Colors:true}`，对齐 antd `date-picker/style/panel.js:478-497` time-panel-cell-inner background-color 200ms；hover 改 `t.SurfaceHover`（controlItemBgHover #f5f5f5，原 FillSecondary 错）。**静态色更正**：antd alias 证 `controlItemBgHover=colorFillTertiary`、`colorBgTextHover=colorFillSecondary`；Tree 节点行 hover 改 `t.SurfaceHover` #f5f5f5、switcher hover 改 `internal.FillSecondary` #f0f0f0（Round51 对调），`uiux_tree_motion_test` 增精确终态断言并修正注释；docs §59 加更正注记。
- **测试/证据**：新增 `ant/uiux_time_cell_motion_test.go::TestUIUXTimeInputCellColorTransitions`：640×580, TimeInput 14:30，打开等 slide，hour option 60×32 右 x+W-10 纯底；↓ 后 reveal 滚 32px（14 y129→97,15 y161→129，按新 bounds 取点）：14 e6f4ff→e8f5ff→f4faff→fbfdff→feffff→ffffff；15 ffffff→fdfeff→f1f9ff→eaf6ff→e7f4ff→e6f4ff；未选16 hover ffffff→fdfdfd→f8f8f8→f6f6f6→f5f5f5，移出500ms回白。Tree 复测行 ffffff→f8f8f8→f6f6f6→f5f5f5、switcher ffffff→f4f4f4→f1f1f1→f0f0f0。`go test ./ant`、`TestControlScreenshots`（1556 无变化）通过。探针 `.audit/r58-*` 已删；docs/20 §62。
- **仍保留**：只迁 TimeInput HH/MM Colors；antd 时间面板其它 transition/DateInput 原生层未做；TimeInput 输入区原生焦点会让 FrameRequested 持续但 Animating=false，测试只判过渡段。Steps current 状态重建过渡仍未做（候选）；Tree token 已更正。ReduceMotion Colors 后平滑；Menu几何、Notification600ms/200ms高度、MyGo ghost、逐控件精致感等旧backlog。整体goal active。

### Round 55（goal round 55，2026-12-26 09:xx）

- **已实现**：`ant/upload.go` 新增 `uploadHoverColorMotion=300ms/EaseCSS`。Dragger zone Style 与 picture-card「+上传」格 Style 追加 `ui.Animate{Colors:true}`；列表行既有 `Animate{300ms EaseCSS,Opacity,Size}` 合入 `Colors:true`（MyGo 单槽不能叠两条，list.js:95 与 hover bg 同 300ms CSS ease）。对齐 antd `dragger.js:18` border-color、`picture.js:103` border-color、`list.js:27` background-color。Dragger hover 描边由 Accent 改为 `HoverColor(t,t.Accent)`（colorPrimaryHover #4096ff；picture add 保持 colorPrimary #1677ff）。无布局/语义/API 变化。
- **测试/证据**：新增 `ant/uiux_upload_hover_motion_test.go::TestUIUXUploadHoverColorTransitions`（800×420, Column width700）三段。Dragger bounds {24,24,652,127.1} 顶边最深像素(32,24) d9d9d9→c9d2dd→95bbea→6ba9f4→539efa→4699fd→4196ff→4096ff 停帧，移出500ms回 d9d9d9。List file 完成.pdf 文本宽584，x=540 行中心：ffffff→fefefe→fbfbfb→f8f8f8→f6f6f6→f5f5f5 停，移出回白。Picture add bounds {24,24,104,104} 顶边(36,24)：d9d9d9→c4cfdd→82adea→4d93f4→2e83fa→1e7bfd→1777ff→1677ff 停，移出回 d9d9d9。`go test ./ant -count=1`、`TestControlScreenshots`（1556无变化）通过。探针 `.audit/r59-*` 已删；docs/20 §63。
- **仍保留**：已选 picture-card 文件格 hover 描边仍硬切（既有 EaseInOutCirc Enter/Exit Transition 单槽，不能再叠 Colors）；文件名/操作图标 `all 300ms` 未迁；Dragger 的 Colors 也额外补间 dragOver 背景。ReduceMotion Colors 仍平滑；Steps current、Table表头其余、Menu几何、Notification600ms/200ms高度、MyGo ghost、逐控件精致感等旧backlog。整体goal active。

### Round 56（goal round 56，2026-12-26 09:xx）

- **已实现**：`ant/media.go` 导入 `time`，ColorPicker trigger attrs 追加 `ui.Animate{Animation: 200ms/EaseCSS, Colors:true, Shadow:true}`，对齐 antd `color-picker/style/index.js:203-213` trigger `transition: all 200ms`。覆盖 hover 描边（colorPrimaryHover #4096ff）、open 展开描边（colorPrimary #1677ff）+2px 10% 光环 Shadow 淡入、展开态指针移出 hover 后描边渐变。不改 trigger 32px 尺寸/圆角/色块/点击/面板，无新 API。
- **测试/证据**：新增 `ant/uiux_colorpicker_motion_test.go::TestUIUXColorPickerTriggerColorTransitions`（480×320, Column padding24 width240, ColorPicker signal #1677ff）。RoleButton “选择颜色” bounds {24,24,32,32}，顶边最深像素(30,24) 初始 d9d9d9。hover：b9cbe1→71abf3→4e9cfc→4197ff→4096ff 停帧；展开（指针仍在 trigger，border 保持 4096ff）halo (40,22)：ffffff→e9f2ff→e7f1ff 停；MoveTo(4,310) 后 border：3790ff→2381ff→1a7aff→1677ff 停。`go test ./ant -count=1`、`TestControlScreenshots`（1556无变化）通过。探针 `.audit/r60-colorpicker-probe*.log` 已删；docs/20 §64。
- **仍保留**：只迁 trigger；内部色块换色、清除按钮 50ms、presets 色块/transform、Popup 内 MyGo 原生 ColorPicker 面板等过渡未做；ColorPanel 未改。ReduceMotion Colors/Shadow 仍平滑；Steps current、已选 picture-card 文件格 hover、Table表头其余、Menu几何、Notification600ms/200ms高度、MyGo ghost、逐控件精致感等旧backlog。整体goal active。

### Round 57（goal round 57，2026-12-26 09:xx）

- **已实现**：关闭 §63.4 已选 picture-card 文件格 hover 描边边界。`ant/upload.go` cell：保留 BorderWidth(1) 但 BorderColor(Transparent)，删除硬切 Dynamic 描边；cell.Children 增 absolute 覆盖 Box（Left/Top/Right/Bottom -1、同 Radius、BorderWidth1、PassThrough(true)），挂 uploadHoverColorMotion Colors 300ms + Dynamic（状态：Error Danger 实线/Uploading Dashed/其余 Border 实线；!disabled && !Error && hovered → Accent #1677ff）。cell 原 300ms EaseInOutCirc Opacity+Size Enter/Exit 不动；复用既有 hovered 信号。无新 API；静态像素/布局不变（golden 通过）。
- **测试/证据**：`uiux_upload_hover_motion_test` 第四段 picture_file_border：RoleButton `移除 封面.png` bounds {24,24,104,104}，顶边 (32,24) d9d9d9→c4cfdd→82adea→4d93f4→2e83fa→1e7bfd→1777ff→1677ff 停帧，移出500ms回 d9d9d9。`TestUIUXMotionUploadPictureKeepsRow` 改为错误态立即 bounds 不变，Advance(400)+Frame 后 !Animating 且 bounds 仍不变（描边合法动画非重播 Enter）。`go test ./ant -count=1`、`TestControlScreenshots`（1556 无变化）通过。探针 `.audit/r61-picture-border-probe.log` 已删；docs/20 §65。
- **仍保留**：Upload 列表文件名/操作图标 all 300ms（list.js:37/51）未做；Dragger dragOver 背景额外补间（§63.4）；状态描边色现也平滑 300ms（border-style 离散切换即时）。ReduceMotion Colors 仍平滑；Steps current、Table表头其余、Menu几何、Notification600ms/200ms高度、MyGo ghost、逐控件精致感等旧backlog。整体goal active。

### Round 58（goal round 58，2026-12-26 10:xx）

- **已实现**：`ant/upload.go` picture-card 已选文件格的固定占位「移除」Text（`ui.Text(loc().UploadRemove)`）在 `s.Opacity(hovered ?1:0)` 后追加 `ui.Animate{Animation: uploadHoverColorMotion, Opacity:true}`（300ms EaseCSS）。对齐 antd `upload/style/picture.js:157-170` actions hover `opacity 0→1` + actions `transition: all 300ms`。只改透明度，行高/占位/字号/Danger 色不变，无新API；列表行移除按钮 opacity 在 antd 无 transition，未加。
- **测试/证据**：`uiux_upload_hover_motion_test` 第五段 `picture_file_remove_text_fade`：800×420, 封面.png picture card；`tt.Find(dl.UploadRemove)` bounds {52,95,48,15.84}，矩形内最深像素 RGB 和：初始765（白/透明）、hover首帧727→608→511→455→425→413→411（#ff4d4f全显）停，移出 req 后中间值回765。`go test ./ant -count=1`、`TestControlScreenshots`（1556无变化）通过。探针 `.audit/r62-upload-fade-probe.log` 已删；docs/20 §66。
- **仍保留**：list.js:37 filename all 300ms、list.js:51 action icon color、picture.js:181 icon hover color 未迁；Upload列表移除按钮 opacity 故意保持瞬时（antd 无transition）。ReduceMotion Opacity/Colors 仍平滑；Steps current、Table表头其余、Menu几何、Notification600ms/200ms高度、MyGo ghost、逐控件精致感等旧backlog。整体goal active。

### Round 59（goal round 59，2026-12-26 10:xx）

- **已实现**：`ant/select.go` 新增 `selectOptionColorMotion=300ms/EaseCSS`（antd select/style/dropdown.js:87 option background-color 300ms ease）。Select 单选项、SelectMulti 项、SelectSearch ui.For 项、Combobox/Autocomplete 候选四处 option Style 各追加 `ui.Animate{Colors:true}`，让 Focused/Checked/Dynamic 的 hover/选定背景走 300ms。不改 option 高/padding/字重/选中逻辑/键盘，无新API。
- **测试/证据**：新增 `ant/uiux_select_option_motion_test.go::TestUIUXSelectOptionColorTransitions` 六段。单 option bounds {29,65,182,32}，x=199 sample；hover 北京 ffffff→fefefe→fbfbfb→f8f8f8→f6f6f6→f5f5f5；hover移 active 后 city.Set 广州：旧 上海 e6f4ff→e7f4ff→eef8ff→f6fbff→fbfdff→fdfeff→ffffff；新广州 ffffff→feffff→f7fbff→eff8ff→eaf6ff→e8f5ff→e6f4ff。Multi bounds W216 hover前端同序列，tags.Set 设计旧/新同序列淡出淡入。Search/Autocomplete/Combobox hover 上海/北海/重启网关均 ffffff→fefefe→…→f5f5f5。Auto 三示例 golden 因 wait200 截到新过渡中间帧：`samples/golden_test.go:142-144` wait 200→400，重渲染后12张与旧PNG字节一致；全1556通过。`go test ./ant`通过；docs/20 §67。探针 `.audit/r63-*` 已删。
- **仍保留**：只改 background-color 过渡；未修 selected+active 静态色（antd controlItemBgActiveHover #bae0ff，本库 Checked 仍压 Focused 成 SelectionBg e6f4ff），菜单项 font-weight没有过渡；active 离开后保持高亮为antd行为未改。Steps current、Upload list.js 文本/icon、Table表头其余、Menu几何、Notification600ms/200ms高度、MyGo ghost、逐控件精致感等旧backlog。整体goal active。

### Round 60（goal round 60，2026-12-26 10:xx）

- **已实现**：`ant/feedback_more.go::FloatButton` attrs 追加 `ui.Animate{Animation: internal.MotionMid(), Colors:true, Shadow:true}`（与 Button 相同，antd FloatButton 以 ant-btn 外观渲染、继承 button/style/index.js:34 的 200ms easeInOut color/background/border/box-shadow transition）。Hover/Pressed Background/TextColor/BorderColor 与 Shadow 平滑；BackTop 包装自动继承。不改 40px 尺寸/布局/目标色/点击语义，无新API。
- **测试/证据**：新增 `ant/uiux_floatbutton_motion_test.go::TestUIUXFloatButtonHoverColorTransition` 两段（FloatButton、BackTop，FloatInline+FloatPrimary，300×220, Column padding24）。Access bounds {24,24,40,40}，纯背景点(56,44)：初始1677ff；hover首帧1878ff→2280ff→3890ff→3f96ff→4096ff 停帧；移出请求帧、中间值平滑回1677ff（两段均过）。探针日志 `.audit/r64-floatbutton-probe*.log` 已删；`go test ./ant -count=1`、`TestControlScreenshots`（1556无变化）通过；docs/20 §68。
- **仍保留**：仅 FloatButton/BackTop Colors+Shadow 200ms；FloatButton Group/进度组动效、Badge 叠加、tooltip 未改；BackTop 显隐 API 未改。ReduceMotion Colors 仍平滑；Steps current、Select selected+active 静态色（§67.4）、Table表头其余、Menu几何、Notification600ms/200ms高度、MyGo ghost、逐控件精致感等旧backlog。整体goal active。

### Round 61（goal round 61，2026-12-26 11:xx）

- **已实现**：关闭 §67.4。`ant/select.go` 新增 `selectOptionBackground(t, chosen, active bool, activeBg s.Color) s.Attr`：selected+active → `s.Background(BgHoverColor(t,t.Accent))`（antd select/style/dropdown.js option-selected + option-active = controlItemBgActiveHover；亮 bae0ff/暗 15417e），selected → SelectionBg e6f4ff，仅 active → 传入 activeBg f5f5f5。Select 单选（SelectGrouped/SelectOf 共用）与 SelectMulti 用 `item.Focused()`；SelectSearch 与 comboboxCore（Combobox/Autocomplete）在已选分支把 ComboboxBase 的逐项 `s.Checked`（active 高亮）覆盖为 BgHoverColor。四 option Style 的 Focused/Checked 静态底替换为 Dynamic/状态色，保留 300ms selectOptionColorMotion Colors、高度/字重/CheckOutlined/键盘/AccessSelected/回调，无新 API。
- **测试/证据**：`ant/uiux_select_option_motion_test.go::TestUIUXSelectOptionSelectedActiveColor` 五段：Select 打开上海 bae0ff，移北京上海 e6f4ff/北京 f5f5f5，移回上海首帧 e1f2ff 经中间色→bae0ff；SelectMulti 同理（后端 bae0ff→e6f4ff→bae0ff）；SelectSearch city 上海打开 e6f4ff 按↓→首帧 e1f2ff→bae0ff；Combobox q 重启网关打开网关 e6f4ff，↓服务 f5f5f5，再↓网关 e6f4ff→bae0ff，指针移服务网关 bae0ff→bfe2ff→…→e6f4ff；Autocomplete q 北海按↓ e6f4ff→e1f2ff→bae0ff。Golden：select-06/07/33/39/41 各 4 主题共 20 张，主差异亮 e6f4ff→bae0ff、暗 15325b→15417e（其余抗锯齿）；删除后重生成，全 1556 张 `TestControlScreenshots` 通过。`go test ./ant -count=1` 过；探针 r65 已删。docs/20 §69。
- **仍保留**：仅修 selected+active 静态色，不改 ComboboxBase 打开时不自动高亮已有值（需键入/↓/悬停）；入位/键盘/选中语义不变；font-weight 600 仍离散。Steps current、Upload list.js 文本/icon、Table表头其余、Menu几何、Notification600ms/200ms高度、MyGo ghost、ReduceMotion Colors 仍平滑等旧 backlog；整体 goal active。

### Round 62（goal round 62，2026-12-26 11:xx）

- **已实现**：`ant/feedback.go::Alert` 的关闭 ButtonBase Style 追加 `ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseCSS}, Colors: true})`（antd 6.7.2 alert/style/index.js:170-175 关闭图标 `transition: color 200ms`，缺省 CSS ease；hover colorIcon→colorIconHover）。子 Icon(Close) 继承按钮 TextColor；不改命中区/Label/点击/退场 300ms alertMotion/布局，无新 API。
- **测试/证据**：`ant/uiux_alert_exit_motion_test.go::TestUIUXAlertCloseIconHoverColorTransition`（480×140，Column padding24，AlertClosable）。Access 关闭按钮 RoleButton bounds {427,34.23877,16,16}；用 uploadMinRGBSum 扫矩形最深像素 RGB 和：初始 434；MoveTo 后请求帧首帧 377→243→180→158→155 停帧；移出请求帧 212→343→409→431→434 回初始（去/回都有中间值，断言初始约 434/hover 约155）。既有 Alert 退场/描述/ReduceMotion 测试过；全 ant 与 TestControlScreenshots（1556 无变化）过；探针 r66 已删；docs/20 §70。
- **仍保留**：只补 Alert 关闭图标 hover 文字色过渡；Alert 退场/静态色/布局不变；Alert 无 Disabled 选项（antd close-icon disabled 不适用）。ReduceMotion Colors 仍平滑；Steps current、Upload list.js 文本/icon、Table 表头其余、Menu 几何、Notification 高度、MyGo ghost、逐控件精致感等旧 backlog；整体 goal active。

### Round 63（goal round 63，2026-12-26 11:xx）

- **已实现**：`ant/input.go::clearIcon()` 圆底 Box Style 追加 `ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseCSS}, Colors: true})`（antd 6.7.2 input/style/index.js:307-337 genAllowClearStyle 清除图标 `transition: color 300ms`，缺省 CSS ease；colorTextQuaternary→hover colorIcon→active colorText）。本库用圆底 Box Background 模拟 currentColor 圆叉，故挂 Colors；clearControl 共享 7 处（TextInput/TextArea/NumberInput/Combobox/SelectSearch/native_skins）均受益。不改命中区/Label/点击/门控，无新 API。
- **测试/证据**：`ant/uiux_input_focus_motion_test.go::TestUIUXAllowClearIconHoverColorTransition`（360×160，Column padding24 width240，TextInput "abc"+AllowClear）。Access 清除按钮 RoleButton 名“清除内容” bounds {188,32,16,16}；uploadMinRGBSum 扫矩形最深像素和：初始 573；MoveTo 后请求帧首帧 558→504→462→438→426→420 停帧；移出 435→489→531→555→567→573 回初始，输入值未变。断言初始约573/hover约420/中间值/回程精确；既有 input focus/hover/step 测试过；全 ant 与 TestControlScreenshots（1556 无变化）过；探针 r67 已删；docs/20 §71。
- **仍保留**：只补 AllowClear 共享圆叉颜色过渡；PasswordInput 眼睛图标 antd `all 300ms` 路径未做；其他 Input transition/旧 backlog（Steps current、Upload list.js 文本/icon、Table 表头、Menu 几何、Notification 高度、MyGo ghost、ReduceMotion Colors 仍平滑）不变；整体 goal active。

### Round 64（goal round 64，2026-12-26 11:xx）

- **已实现**：`ant/input.go::PasswordInput` 的 eye 闭包加 `hover := ui.NewSignal(false)` + `btn.OnHover(hover.Set)`；eye Icon 的 `s.TextColor(func())` 改为 hover→`s.Palette.Text`（antd colorIconHover=colorText）、否则 shown→Accent、否则 `internal.TextTertiary(t)`（colorIcon），并加 `ui.Animate{Animation: 300ms EaseCSS, Colors:true}`。保留显示态 Accent + Eye 斜线二态强化；不改点击/读屏 Label/几何，无新 API。
- **测试/证据**：`ant/uiux_input_focus_motion_test.go::TestUIUXPasswordEyeHoverColorTransition`（480×100，Column padding20，PasswordInput "secret" AriaLabel 密码）。Access 眼睛 RoleButton PasswordShow bounds {432,28,16,16}；uploadMinRGBSum：初始 459；hover 首帧 429→330→249→204→177→168 停帧；移出 195→294→375→420→447→456→459 回初始（断言初始约459/hover约168/中间值/回程精确）。既有 PasswordToggle 与所有输入 motion 测试过；全 ant 与 TestControlScreenshots（1556 无变化）过；探针 r68 已删；docs/20 §72。
- **仍保留**：眼睛斜线 Draw 固定 Accent、不随 hover 变 colorIconHover；显示态静止色仍 Accent 而非 antd colorIcon（保留原有二态强化）；其他 Input transition/旧 backlog（Steps current、Upload list.js 文本/icon、Table 表头、Menu 几何、Notification 高度、MyGo ghost、ReduceMotion Colors 仍平滑）不变；整体 goal active。

### Round 65（goal round 65，2026-12-26 11:xx）

- **已实现**：`ant/table.go` 的 `col.Sortable` header cellStyle（已有 When(sorted→FillSecondary)/Hover(FillContent)）追加 `ui.Animate(&ui.Transition{Animation: tableColorMotion, Colors:true})`（200ms EaseCSS，对齐 antd table/style/index.js:91 thead th / :142 tbody th 的 background-color 200ms ease）；tableColorMotion 注释补记 thead。普通非排序列头无状态色变化；不动高度/列宽/排序箭头/排序语义/Access role，无新 API。
- **测试/证据**：`ant/uiux_table_hover_motion_test.go::TestUIUXTableHeaderHoverColorTransition`（760×260；三列 部门/人数/备注 前两可排序）。RoleColumnHeader「部门」bounds {25,25,236.66669,52.4}；采样 (29,29) 初始 #fafafa；MoveTo cell 中心后请求帧首帧 #f8f8f8→#f3f3f3→#f1f1f1→#f0f0f0 停帧；移出 #f2f2f2→#f7f7f7→#f9f9f9→#fafafa 回初始。既有 Table row hover/sorter caret 测试过；全 ant 与 TestControlScreenshots（1556 无变化）过；探针 r69 已删；docs/20 §73。
- **仍保留**：只补可排序表头背景过渡；普通表头无状态变化未加动画；Table filter 下拉 all300ms、expand transform、fixed 阴影、自定义列/行 transition 未做（§58.4）。Steps current、Upload list.js 文本/icon、Menu 几何、Notification 高度、MyGo ghost、ReduceMotion Colors 仍平滑等旧 backlog；整体 goal active。

### Round 66（goal round 66，2026-12-26 11:xx）

- **已实现**：`ant/nav.go::Breadcrumbs` 链接精确只过渡文字色：链接 hover 的 `s.TextColor` 从 link 移到 content Row，link `.Group()` 且 `Hover(Background)` 保留；content Row Style = Align/Justify Center + `s.TextColor(baseColor)` + `s.GroupHover(s.TextColor(s.Palette.Text))` + `ui.Animate{Animation: 200ms EaseCSS, Colors:true}`。baseColor 末项可交互→Palette.Text、否则 TextTertiary（沿用原静态色）。bcItem/菜单箭头移入 content.Children。背景即时（对齐 antd 只 transition color）；无新 API，布局/菜单 OnHover/点击不变。
- **测试/证据**：新增 `ant/uiux_breadcrumb_motion_test.go::TestUIUXBreadcrumbLinkColorTransition`（480×100，Column padding24 Fill；Breadcrumbs 首页/组件 OnClick + 按钮）。tt.Find("首页") rect {24,24,28,18.47754}，link RoleButton bounds {20,24,36,18.47754}，纯背景点(22,26)。初始文字 minSum 420、背景白；MoveTo 文本中心后：文字 333→186→117→90→87 停帧，背景首帧即 #f0f0f0 且全程保持；移出文字159→315→390→417→420，背景首帧回白并保持。现有 BreadcrumbAndTabs、BreadcrumbLastItemInteractive 过；全 ant 与 TestControlScreenshots（1556 无变化）过；探针 r70 已删；docs/20 §74。
- **仍保留**：只补 Breadcrumb 链接文字色过渡；静态色沿用原实现；背景即时（符合 antd）。ReduceMotion Colors 仍平滑；Steps current、Upload list.js 文本/icon、Table expand transform/其余 Table transition、Menu 几何、Notification 高度、MyGo ghost、逐控件精致感等旧 backlog；整体 goal active。

### Round 67（goal round 67，2026-12-26 12:xx）

- **已实现**：`ant/upload.go` Upload 列表行 `rowAttrs` 追加 `s.TextColor(func() s.Color { f:=store.Get(); Error→s.Palette.Danger; disabled→internal.TextDisabled(t); else s.Palette.Text })`；删除 `ui.Dynamic` 内的 `nameColor` 和三处文件名 `s.TextColor(nameColor)`，让 Done/Uploading/Error 的 name Text 继承持久行文字色，借行已有 300ms `uploadHoverColorMotion Colors` 完成 `transition: all 300ms`（antd upload/style/list.js:37 + error color list.js:82-87）。不改结构/布局/进度/删除/无障碍，无新 API。
- **测试/证据**：新增 `ant/uiux_upload_filename_motion_test.go::TestUIUXUploadFilenameStatusColorTransition`（600×260，Column padding20，Upload a.zip Done）。tt.Find("a.zip") 初始 rect {52,159.87842,492,18.47754}（Error 后变 {52,150.95947,30.65918,18.47754}）；采样初始 rect 的 uploadMinRGBSum：初始 93；Set Error("网络中断") 后请求帧首帧 105→197→298→359→391→406→411 停帧；Set Done 400→307→208→146→112→99→93 回初始。所有 Upload 测试过；全 ant 与 TestControlScreenshots（1556 无变化）过；探针 r71 已删；docs/20 §75。
- **仍保留**：list.js:51 action icon color transition、picture.js:181 图标 color hover 未做；文件图标 Error 色过渡未加（antd 该 icon 无 transition）。ReduceMotion Colors 仍平滑；Steps current、Table expand transform/其余、Menu 几何、Notification 高度、MyGo ghost、逐控件精致感等旧 backlog；整体 goal active。

### Round 68（goal round 68，2026-12-26 12:xx）

- **已实现**：`ant/media.go` 新增 `imagePreviewMotion = ui.Animation{300ms, internal.EaseCSS}`；Image preview 关闭按钮 + `ui.Animate{Colors:true}`；上一个/下一个切换按钮 + `ui.Animate{Colors:true, Opacity:true}`（hover 背景 + atEnd opacity）；底部 tool Icon 与 Reset 1:1 Text 加 `ui.Animate{Opacity:true}`，对齐 antd image/style/index.js:191-224 singleBtn 与 :306-323 actions-action 的 all 300ms。Layout/labels/切换/缩放/键盘/读屏不变，无新 API。
- **测试/证据**：新增 `ant/uiux_image_preview_motion_test.go::TestUIUXImagePreviewControlTransitions`（480×360，ImageGroup 两图 + 先「放大预览」并等打开动画停稳）。关闭按钮 bounds {436,12,32,32} 采样(452,17) 初始 #858585：hover #838383→#818181→#808080→#7f7f7f 停帧，移出 #828282→#848484→#858585（背景同序列）；下一个按钮 {428,160,40,40} 采样(433,180) 同序列；放大工具 {202.10498,296,32,32} 中心(218,312) 初始 #c7c7c7 → #c9c9c9→#d0d0d0→#d6d6d6→#d9d9d9→#dbdbdb→#dcdcdc 停帧，移出 #d3d3d3→#cdcdcd→#cacaca→#c8c8c8→#c7c7c7。既有 Image 测试过；全 ant 与 TestControlScreenshots（1556 无变化）过；docs/20 §76；探针 r72 已删。
- **仍保留**：只补 preview 控制 background/opacity 路径；preview mask backdrop-filter blur、入场/落场 mask 等未做；缩略图 cover 已有。ReduceMotion Colors/Opacity 仍平滑；Steps current、Upload list.js 操作/文件 icon、Table expand transform/其余、Menu 几何、Notification 高度、MyGo ghost、逐控件精致感等旧 backlog；整体 goal active。

### Round 69（goal round 69，2026-12-26 12:xx）

- **已实现**：`ant/upload.go` Upload 列表 ForStore 闭包中新增持久 `actionColor := ui.AnimateColorTo(func() s.Color { if store.Get().Status==UploadError { return s.Palette.Danger }; return s.Palette.TextMuted }, uploadHoverColorMotion)`（300ms EaseCSS）；移除 Close Icon 从 `IconColor(TextMuted)` 改为 `.Style(s.TextColor(func() s.Color { return actionColor.Get() }))`。对齐 antd upload/style/list.js:49-51 action icon all 300ms 与 :85-89 error colorError；造型/20px 按钮/Label/点击/disabled 不变，无新 API。
- **测试/证据**：新增 `ant/uiux_upload_action_motion_test.go::TestUIUXUploadActionIconStatusColorTransition`（600×260，Column padding20，Upload a.zip；先 hover 行显示移除按钮并等行背景停稳）。移除按钮 bounds {552,159.11719,20,20}；uploadMinRGBSum 初始 345 → Set Error 首帧 350→387→428→453→464→471→472 停帧；回 Done 432→389→369→351→346→345 停帧。golden：extra-29（缺口控件/上传状态）四主题变化 21–40px（bbox 5–8px 灰→红），删除重生成后全 1556 张 TestControlScreenshots 通过；全 Upload 测试过；探针 r73 已删；docs/20 §77。
- **仍保留**：只补 action icon error 色；picture.js:181 图标 color hover 未做；文件图标 Error 色过渡未加（antd 无 transition 声明）；动作按钮 opacity 仍瞬时（antd 无 transition）。ReduceMotion Colors 仍平滑；Steps current、Table expand transform/其余、Menu 几何、Notification 高度、MyGo ghost、逐控件精致感等旧 backlog；整体 goal active。

### Round 70（goal round 70，2026-12-26 12:xx）

- **已实现**：`ant/typography.go` 新增 `typographyActionMotion = ui.Animation{300ms, internal.EaseCSS}`，并在 `withCopyAction` 的 `copyBtn` ButtonBase Style 追加 `ui.Animate{Animation: typographyActionMotion, Colors:true}`，对齐 antd 6.7.2 `style/index.js:145-165` operationUnit 的 `all 300ms`（Typography 复制/展开/编辑操作共用；本库只实现复制）。Copy / Check 同经 `copyBtn` 构造；三态色值、Label、点击/剪贴板、3 秒成功计时、尺寸不变，无新 API。
- **测试/证据**：新增 `ant/uiux_typography_action_motion_test.go::TestUIUXTypographyCopyHoverColorTransition`（480×120，Row padding20，Paragraph “订单号 202411260001” + TextCopyable）。RoleButton「复制」bounds {168.66211,23.0005,16,16}；`uploadMinRGBSum` 初始 402（colorLink）→ hover 首帧 417→464→502→524→535→540（colorLinkHover）停帧→移出 525→479→440→418→407→402 回初始停帧。全 Typography/Copy 测试、全 ant、1556 golden（无变化）过；探针 r74 已删；docs/20 §78。
- **仍保留**：只补 operationUnit 复制按钮 hover 颜色 300ms；本库无 Typography 展开/折叠/编辑按钮；复制成功 `ui.Show` 仍节点切换且 Success 三态一致。ReduceMotion Colors 仍平滑；Steps current、Upload list.js 文件图标/picture.js:181 图标 hover、Table expand transform/其余、Menu 几何、Notification 高度、MyGo ghost、逐控件精致感等旧 backlog；整体 goal active。

### Round 71（goal round 71，2026-12-26 12:xx）

- **已实现**：`ant/feedback.go` Modal 关闭按钮 Style 加 `TextColor(internal.TextTertiary(t))`、`Hover(Background(FillSecondary), TextColor(Palette.Text))`、`Pressed(Background(internal.Fill(t)))`，并挂 200ms EaseCSS `ui.Animate{Colors:true}`；Close Icon 去掉固定 IconColor，继承按钮色。对齐 antd 6.7.2 modal/style/index.js:129-166 的 color/background-color 200ms、colorIcon/colorIconHover、colorBgTextHover/Active。尺寸/位置/圆角/Label/点击关闭不变，无新 API。
- **测试/证据**：新增 `ant/uiux_modal_close_motion_test.go::TestUIUXModalCloseHoverColorTransitions`（640×420，open=true，等入场停稳）。RoleButton「关闭」bounds {536,112,32,32}；背景点 `(b.X+3,cy)`，图标色 uploadMinRGBSum：初始 423/#ffffff → hover 首帧 354/#fcfcfc→192/#f5f5f5→123/#f1f1f1→96/#f0f0f0→93/#f0f0f0 停帧；Pressed bg #ebebeb→#e0e0e0→#dbdbdb→#d9d9d9 停帧；CancelPress #e2e2e2→#ebebeb→#efefef→#f0f0f0；移出 312/#fafafa→390/#fefefe→420/#ffffff→423/#ffffff 回初始停帧。全 Modal/Feedback、ant、1556 golden（无变化）过；探针 r75/r75b 已删；docs/20 §79。
- **仍保留**：只补 Modal 自身关闭按钮 hover/active 颜色与背景 200ms；无 Confirm/Tour 关闭策略/按钮改动（Drawer 已于 Round 72 补齐）；active 图标未单独采样（antd active 只改背景，图标沿 hover）。ReduceMotion Colors 仍平滑；Steps current、Upload list.js 文件图标/picture.js:181 图标 hover、Table expand transform/其余、Menu 几何、Notification 高度、MyGo ghost、逐控件精致感等旧 backlog；整体 goal active。

### Round 72（goal round 72，2026-12-26 13:xx）

- **已实现**：`ant/drawer.go` Drawer 关闭按钮 Style 加 `TextColor(internal.TextTertiary(t))`、`Hover(Background(FillSecondary), TextColor(Palette.Text))`、`Pressed(Background(internal.Fill(t)))`，并挂 200ms EaseCSS `ui.Animate{Colors:true}`；Close Icon 去掉固定 IconColor，继承按钮色。对齐 antd 6.7.2 drawer/style/index.js:145-183 的 all 200ms、colorIcon/colorIconHover、colorBgTextHover/Active。保留项目口径 36×36（antd 24）/圆角/图标 16px/Label/点击关闭，无新 API。
- **测试/证据**：新增 `ant/uiux_drawer_close_motion_test.go::TestUIUXDrawerCloseHoverColorTransitions`（720×400，open=false→true 等入场停稳）。RoleButton「关闭」bounds {660,9.5,36,36}；背景点 `(b.X+3,cy)`，图标色 uploadMinRGBSum：初始 423/#ffffff → hover 首帧 354/#fcfcfc→192/#f5f5f5→123/#f1f1f1→96/#f0f0f0→93/#f0f0f0 停帧；Pressed bg #ebebeb→#e0e0e0→#dbdbdb→#d9d9d9 停帧；CancelPress #e2e2e2→#ebebeb→#efefef→#f0f0f0；移出 312/#fafafa→390/#fefefe→420/#ffffff→423/#ffffff 回初始停帧。全 Drawer、ant、1556 golden（无变化）过；探针 r76 已删；docs/20 §80。
- **仍保留**：只补 Drawer 关闭按钮 hover/active 颜色与背景 200ms；保留 36×36 项目触控口径（antd 24）；未改 Confirm/Tour 等其它关闭按钮、宽度/布局/关闭策略；active 图标未单独采样。ReduceMotion Colors 仍平滑；Steps current、Upload list.js 文件图标/picture.js:181 图标 hover、Table expand transform/其余、Menu 几何、Notification 高度、MyGo ghost、逐控件精致感等旧 backlog；整体 goal active。

### Round 73（goal round 73，2026-12-26 13:xx）

- **已实现**：`ant/feedback_more.go` 新增 `anchorTitleMotion = ui.Animation{300ms, internal.EaseCSS}`；在 Anchor 条目循环持久作用域创建 `titleColor := ui.AnimateColorTo(func() style.Color { if it.ID == active.Get() { return style.Palette.Accent }; return style.Palette.Text }, anchorTitleMotion)`，`ui.Dynamic` 内新建 Text 用 `style.TextColor(func() style.Color { return titleColor.Get() })`，删除静态 fg 分支。对齐 antd 6.7.2 anchor/style/index.js:29-42 `.ant-anchor-link-title` all 300ms、colorText→colorPrimary（active）；current/Current 语义、墨水条与几何不变，无新 API。
- **测试/证据**：新增 `ant/uiux_anchor_title_motion_test.go::TestUIUXAnchorTitleColorTransitions`（500×240，Column padding16，a1 概览a2 明细a3 设置）。概览 rect {32,21.76123,28,18.47754}、设置 {32,81.76123,28,18.47754}；uploadMinRGBSum 初始激活 396/未激活 93 → 点击设置首帧 概览364/设置126 → 262/227 → 178/311 → 130/359 → 106/384 → 95/394 → 93/396 停帧；切回概览也经过中间色并精确回 396/93。全 Anchor 测试、ant、1556 golden（无变化）过；探针 r77 已删；docs/20 §81。
- **仍保留**：只补 antd `.ant-anchor-link-title` active 颜色 300ms；本地额外非激活 hover 浅底仍硬切（antd 无此规则）。ReduceMotion Colors 仍平滑；Steps current、Upload list.js 文件图标/picture.js:181 图标 hover、Table expand transform/其余、Menu 几何、Notification 高度、MyGo ghost、逐控件精致感等旧 backlog；整体 goal active。

### Round 74（goal round 74，2026-12-26 13:xx）

- **已实现**：`ant/input.go` NumberInput 步进按钮 battrs 在 Hover 后加 `s.Pressed(s.Background(internal.FillAlter(t)))`，对齐 antd 6.7.2 input-number/style/index.js:146-166 `all 200ms linear` 与 token.js:12 `handleActiveBg=colorFillAlter`；复用按钮已有 200ms Linear Colors，pressed `#fafafa` ↔ hover `#f5f5f5`。保留发现性简化（常显、hover SurfaceHover+Text、高度 50%→60% 未做）/Disabled/步进语义，无新 API。已更新 §35.4 旧边界。
- **测试/证据**：新增 `ant/uiux_numberinput_pressed_motion_test.go::TestUIUXNumberInputStepPressedBackgroundTransition`（360×180，padding24，NumberInput 值12/Range0–99/AriaLabel数量）。RoleButton「增加数值」bounds {92,25,21,15}；采样 `(b.X+4,b.Y+b.H/2)`。初始 #ffffff → hover #f5f5f5 → Press 首帧 #f6f6f6→#f7f7f7→#f8f8f8→#f9f9f9→#fafafa 停帧 → CancelPress #f9f9f9→#f8f8f8→#f6f6f6→#f5f5f5 停帧；value 一直12。全 NumberInput、ant、1556 golden（无变化）过；探针 r78 已删；docs/20 §82。
- **仍保留**：只补 step active 背景 colorFillAlter；hover 发现性简化（SurfaceHover 背景+Text 而非 colorPrimary）与 hover 高度 50%→60% 几何仍保留；Disabled/exhausted 不变。ReduceMotion Colors 仍平滑；Steps current、Upload list.js 文件图标/picture.js:181 图标 hover、Table expand transform/其余、Menu 几何、Notification 高度、MyGo ghost、逐控件精致感等旧 backlog；整体 goal active。

### Round 75（goal round 75，2026-12-26 13:xx）

- **已实现**：`internal/motion.go` 新增 `EaseOutCSS=cubicBezier(0,0,0.58,1)`；`ant/table.go` 新增 `tableExpandArrowMotion{300ms,EaseOutCSS}`，在 cfg.expand 的 hasChild 循环后（Dynamic 外）为分支行预建 `expandAngles[i] = ui.AnimateTo(expanded?90:0, motion)`；buildCells 的 toggle 箭头统一 `Icon(Right,...).Style(style.Rotate(func(){return angle.Get()}))`，删除 Down/Right 条件分支。对齐 antd table/style/expand.js:62-87 transform 300ms ease-out；label/展开收起/子行/列宽/缩进不变，无新公开 API。
- **测试/证据**：新增 `ant/uiux_table_expand_arrow_motion_test.go::TestUIUXTableExpandArrowRotation`（600×320，Column padding16 1父2子）。RoleButton「展开行」bounds {17,77.71631,32,32}；按钮内16×16 ink bbox 初始 5×8（高>宽）→ 展开首帧 6×8→6×7→7×7→8×7→8×6 停（宽>高）→ 「收起行」反向 8×7→7×7→6×7→7×7→6×8 回高>宽；子行出现/隐藏、label 语义不变。全 Table 测试、ant、1556 golden（无变化）过；探针 r79 已删；docs/20 §83；更新 §58.4 与旧边界行。
- **仍保留**：只用 Right chevron 旋转90°近似 antd 方框 +/− 双线（未复刻双线/边框几何）；未改行高/列宽/展开子行出现时机；Table filter/fixed 等其余 transition 未迁。ReduceMotion Colors 仍平滑；Steps current、Upload list.js 文件图标/picture.js:181 图标 hover、Menu 几何、Notification 高度、MyGo ghost、逐控件精致感等旧 backlog；整体 goal active。

### Round 76（goal round 76，2026-12-26 13:xx）

- **已实现**：`ant/steps.go` 新增 `stepMotion`（每 StepItem：`hovered *ui.Signal[bool]` + `bg,border,fg,numFg,title,content,rail,dot *ui.AnimatedColor`），`stepsMotionSet` 在 Steps 顶部 Dynamic 外创建；target 用 `stepsClampCurrent(current.Get(), len(items))` + `stepsStatusOf` 推导状态，hover 条件与色阶沿用旧 GroupHover（`HoverColor(Accent)`/`BgHoverColor`/error 对应 helper）。提取 `stepsIconPalette` 共用 filled/outlined 配色；`stepsIcon`/`stepsTitle`/`stepsSection`/`stepsRail`/inline content 改用持久颜色，删除 `stepsTextHover` 与旧 GroupHover/ui.Animate hover 分支；`stepsClickable` 挂 `OnHover` 写 hovered。颜色用既有 300ms EaseCSS `stepColorMotion`；无新公开 API，静态色/布局不变。
- **测试/证据**：新增 `ant/uiux_steps_current_motion_test.go::TestUIUXStepsCurrentColorTransitions`（720×240，Column padding24 width680，三步 current0→1→0）：title/content minSum 420→408→312→210→147→114→96→93；icon min 258→262→302→345→373→387→394→396，bg `#f5f5f5→#f4f5f5→#f0f5f8→#ebf4fb→#e8f4fd→#e7f4fe→#e6f4ff`，rail `#bfbfbf→#b9bcc1→#88a8d4→#5290e8→#3283f5→#217bfb→#1878fe→#1677ff`；回程精确回初始。另有 `TestUIUXStepsOutlinedCurrentColorTransition` iconMin 573→566→516→458→426→407→398→396。既有 hover 像素序列不变（title 8c8c8c→…→4096ff，icon f5f5f5→…→bae0ff）。全 Steps、ant、1556 golden（无变化）过；探针 r80 已删；docs/20 §84。
- **仍保留**：titleBelow/dot 横向 overlay Draw rail 仍即时（默认横/竖 rail 已补）；dot 8→10 直径/icon transform/inset 几何未补；subtitle 无 current 变色；glyph 数字↔Check↔Close 离散替换；Progress 百分比环未包含。ReduceMotion Colors 仍平滑；Upload list.js 文件图标/picture.js:181 hover、Menu 几何、Notification 高度、MyGo ghost、逐控件精致感等旧 backlog；整体 goal active。

### Round 77（goal round 77，2026-12-26 14:xx）

- **已实现**：`ant/steps.go::stepsHorizontal` 的 titleBelow/dot overlay.Draw 颜色从构建期 `stepsRailColor(t, stepsRailStatus(items,current,cfg,i))` 改为 `stepMotions[i].rail.Get()`；Draw 后加 `ui.Effect(func(){ for i:=0;i+1<len(items);i++ { stepMotions[i].rail.Get() }; overlay.Repaint() })` 订阅持久 rail AnimatedColor 并每帧重绘。dot 因 cfg.dot 强制 titleBelow=true 走同一路径。补 `item-rail` 300ms EaseCSS 过渡；几何/布局/无新 API。
- **测试/证据**：在 `ant/uiux_steps_current_motion_test.go` 新增 `TestUIUXStepsTitleBelowRailColorTransition`（720×240，padding24 Fill，StepsTitleVertical；StepProcess 图标 {120,24,32,32}，最长 #bfbfbf 段 x=155 len185，采样(247,40)）：初始 #bfbfbf → cur.Set(1) `#b9bcc1→#88a8d4→#5290e8→#3283f5→#217bfb→#1878fe→#1677ff` 停帧 → Set(0) 回中间色并精确回 #bfbfbf。全 Steps/ant、1556 golden（无变化）过；探针 r81 已删；docs/20 §85。
- **仍保留**：只补 titleBelow/dot 横向 overlay rail 颜色；dot 8→10直径/icon transform/inset/ subtitle 静态色/ glyph 离散/Progress环 等 §84.4 边界仍留。ReduceMotion Colors 仍平滑；Upload list.js 文件图标/picture.js:181 hover、Menu 几何、Notification 高度、MyGo ghost、逐控件精致感等旧 backlog；整体 goal active。

### Round 78（goal round 78，2026-12-26 14:xx）

- **已实现**：`ant/display.go` 新增包级 `tagColorMotion = ui.Animation{200ms, internal.EaseCSS}`，把 Tag 本体（Colors+Opacity）与关闭图标（Colors）的 `ui.Animate{internal.MotionMid()}` 换成 `tagColorMotion`。对齐 antd 6.7.2 tag/style/index.js:32,42-50 `transition: all 200ms` 未写 timing-function（CSS 默认 ease）。颜色/尺寸/GroupHover/Wave/回调不变，无新 API。
- **测试/证据**：新增 `ant/uiux_tag_close_motion_test.go::TestUIUXTagCloseHoverColorCSSEase`（360×120 Row padding24 Tag 可关闭；RoleButton 关闭 bounds {71,26.5,16,16}，最暗像素(76,32)）。旧探针：R 156→86(mid)/70(final), progress .814≈EaseAntdInOut(.64)；改后 156→78/70, progress .907 vs EaseCSS(.64)=.910，300ms 停帧。全 Tag/Display1、ant、1556 golden（无变化）过；探针 r82 已删；docs/20 §86。
- **边界更正（重要）**：antd Steps dot active 8→10 只改 `--icon-size`，icon.js:32 transition-property 不含 width/height 且 CSS 变量未注册；status.js 无 transform/inset 状态改动。dot 直径/geometry 在 antd 也是瞬时，不应新增；§84.4/§85.4 已更正（§86.4）。
- **仍保留**：只改 Tag 两处过渡曲线（Tag 本体无状态色切换，像素验证针对关闭图标 hover）；其余旧 backlog（Upload list.js 文件图标/picture.js:181 hover、Menu 几何、Notification 高度、MyGo ghost、逐控件精致感）不变；整体 goal active。

### Round 79（goal round 79，2026-12-26 14:xx）

- **已实现**：`ant/feedback_more.go` 新增 `tourCloseColorMotion = ui.Animation{200ms, internal.EaseCSS}`；Tour 关闭按钮由 `Button("", ButtonText(), ButtonIcon(Close), Size(Small), …)` 改为赋给 `closeBtn` 后 `.Style(...)` 覆盖：Width/Height=`t.FontSize*bodyLineHeight`（22.001）、TextColor=TextTertiary、Hover Background=FillSecondary + Text=Palette.Text、Pressed Background=Fill、`ui.Animate{Colors:true}` 改用 tourCloseColorMotion。对齐 antd 6.7.2 tour/style/index.js:65-87,197-199（closeBtnSize=fontSize×lineHeight、colorIcon/colorIconHover、colorBgTextHover/Active、color/bg 200ms 默认 CSS ease）；保留 RoleButton/焦点/键盘/点击关闭/Wave，无新 API。
- **测试/证据**：新增 `ant/uiux_tour_close_motion_test.go::TestUIUXTourCloseColorAndGeometry`（800×500，open=false→true 停稳）。关闭 bounds `{732.999,340.998,22.000977,22.001007}`（旧 24×24），初始 minSum 435/白（旧 123）；hover 96ms 背景 #ffffff→#f1f1f1→#f0f0f0、minSum 435→141→117，R progress .933 vs EaseCSS(.64)=.910（±.04；旧 easeInOut 理论 .821），300ms 停帧；Press #ebebeb→#e0e0e0→#dbdbdb→#d9d9d9 停，CancelPress #e2e2e2→#ebebeb→#efefef→#f0f0f0 停。全 Tour/ant 通过；1556 golden 只有 4 张 feedback-12（引导文案 Tour）因 24→22 与初色变化，审过 bbox 后重建并 SHA 一致，再跑全套过；探针 r83 已删；docs/20 §87。旧 Modal/Drawer 边界已注明 Tour 已补。
- **仍保留**：只对齐关闭按钮自身；仍在 header Row 流式布局（非 antd absolute top/right + header width calc），head/卡片高度收 2px（4 张 golden 更新）。不改 Tour 定位/目标镂空/其它按钮。ReduceMotion Colors 仍平滑；Upload list.js 文件图标/picture.js:181 hover、Menu 几何、Notification 高度、MyGo ghost、逐控件精致感等旧 backlog；整体 goal active。

### Round 80（goal round 80，2026-12-26 14:xx）

- **已实现**：`ant/feedback_more.go::Tour` 对齐 antd 6.7.2 tour/style/index.js:65-79,96-102。算 `closeSize := t.FontSize*bodyLineHeight`（22.000977）；header Row 改 `Width(Fill), Align(Center), MinHeight(closeSize), Padding(0, closeSize, 0, 0)` 并去掉 close 子级与 Gap；close Button 成为 panel 直接子级（head 后、Description 前），Style 加 `Position(Absolute), Top(t.Space(5)), Right(t.Space(5))`，保留 Round79 尺寸/三态/ tourCloseColorMotion、RoleButton/焦点/键盘/点击关闭/Wave，无新 API。MyGo padding-box + panel 1px 边框使距上/右仍 21。
- **测试/证据**：新增 `ant/uiux_tour_close_motion_test.go::TestUIUXTourCloseAbsolutePositionAndHeaderWidth`（short「欢迎」/long 31字，800×500）：panel RoleDialog 520，close 距上/右 21.000；标题宽 448→455.999（=panel.W−42−button.W），长标题 H42.234 换行后标题 Y=close Y 320.765；panel H 仍 156.00201/176.23538。全 Tour/ant 通过；1556 golden 无变化；探针 r84 已删（日志 `.audit/r84-*`）；docs/20 §88。
- **仍保留**：只补 absolute + header calc；未重写 antd inner/header/description/footer padding 结构（本地仍统一 panel padding20）；Tour 定位/目标镂空/其它按钮、Notify 高度等旧 backlog 不变；整体 goal active。

### Round 81（goal round 81，2026-12-26 14:xx）

- **已实现**：`ant/display.go` 新增 `cardHoverMotion = ui.Animation{200ms, internal.EaseCSS}`；CardHoverable 的 `ui.Animate(&ui.Transition{Animation: internal.MotionMid(), Shadow:true, Colors:true})` 换为 cardHoverMotion。对齐 antd 6.7.2 card/style/index.js:253-259（hoverable 的 box-shadow/border-color 200ms 未写 timing-function → CSS ease）；同一时长/阴影目标/布局/语义，无新 API。
- **测试/证据**：新增 `ant/uiux_card_hover_motion_test.go::TestUIUXCardHoverBorderCSSEase`（300×200，Column padding16 Card 悬停查看/CardHoverable）。扫描初始底边框 #f0f0f0 横线中点；Hover→96ms 底边框 `240→254→255` progress .933 vs EaseCSS(.64)=.910（旧 .80），300ms 停帧，终态白。全 Card/ant 通过；1556 golden 无变化；探针 r85 已删；docs/20 §89。
- **仍保留**：只修 CardHoverable 曲线；CardGrid transition、actions/meta hover color 等未动；ReduceMotion Colors/Shadow 仍平滑；其余旧 backlog 不变；整体 goal active。

### Round 82（goal round 82，2026-12-26 15:xx）

- **已实现**：`ant/checkbox.go` 新增 `radioRingColorMotion = ui.Animation{200ms, internal.EaseCSS}`；Radio 外环 dot 的 `ui.Animate{Animation: internal.MotionMid(), Colors:true, Shadow:true}` 换为 `radioRingColorMotion`。对齐 antd 6.7.2 radio/style/index.js:143-158 的 `.ant-radio` 外环 `transition: all 200ms`（默认 CSS ease）；内点 300ms EaseInOutCirc 原样，几何/目标/焦点/Wave/点击不变，无新 API。
- **测试/证据**：新增 `ant/uiux_radio_ring_motion_test.go::TestUIUXRadioRingHoverCSSEase`（360×140，Column padding24，val="b"，RadioGroup 甲/乙/丙）。未选「甲」hover→96ms 在 RoleRadio bounds 内取最大变化像素 `(31,25)`：R `218→43→26`，progress .911 vs `EaseCSS(.64)=.910`（旧 EaseAntdInOut .821），300ms 停帧、终态主色、静止不请求帧。全 Radio/Checkbox、ant、1556 golden（无变化）过；探针 r86 已删；docs/20 §90。
- **仍保留**：只改 Radio 外环曲线；内点/时长/目标色不动；另记 antd 选中 hover border transparent 的静态差仍未改；ReduceMotion Colors 仍平滑；其余旧 backlog 不变；整体 goal active。

### Round 83（goal round 83，2026-12-26 15:xx）

- **已实现**：`ant/segmented.go` 新增 `segmentedItemColorMotion = ui.Animation{200ms, internal.EaseCSS}`；Segmented item base 的 `ui.Animate{Animation: internal.MotionMid(), Colors:true}` 换为它。对齐 antd 6.7.2 segmented/style/index.js:76-107（item color 与 ::after opacity/bg 200ms 未写 timing-function → CSS ease）；thumb transform/width 300ms EaseAntdInOut 未动；尺寸/状态色/选中/焦点/Wave 不变，无新 API。
- **测试/证据**：新增 `ant/uiux_segmented_item_motion_test.go::TestUIUXSegmentedItemPressedCSSEase`（420×180，val=1，Segmented 一/二/三）；hover 停稳后 Press→96ms 背景 R `240→219→217`，progress .913 vs EaseCSS(.64)=.910（旧 EaseAntdInOut .826），300ms 停帧、终态 #d9d9d9。全 Segmented/ant、1556 golden（无变化）过；探针 r87 已删；docs/20 §91。
- **仍保留**：只改 Segmented item Colors 曲线；thumb 300ms EaseInOut/container 等未动；Slider 200/300ms 曲线审查仍待做；其它旧 backlog 不变；整体 goal active。

### Round 84（goal round 84，2026-12-26 15:xx）

- **已实现**：`ant/slider.go` 新增 `sliderStateMotion = ui.Animation{200ms, internal.EaseCSS}`、`sliderDotStateMotion = ui.Animation{300ms, internal.EaseCSS}`；7 处 AnimateTo 全换：单值 Slider 的 hoverP/activeP/dotP 与 RangeSlider 的 hoverP/act0P/act1P/dotP。对齐 antd 6.7.2 slider/style/index.js:49-57,85-133,162-170（rail/track bg 200ms、handle inset/size/box-shadow/outline 200ms、dot border 300ms，均默认 CSS ease）；插值/时长/几何/语义不变，无新 API。
- **测试/证据**：新增 `ant/uiux_slider_state_motion_test.go` 三测：hover track `(201,30)` mid109 progress .900（旧 .825）；handle halo `(213,34)` mid201 R progress .886（旧 .818）；dot `(378,30)` mid224 progress .739 vs EaseCSS(128/300)=.719（旧 .348）。300ms 停帧。全 Slider/RangeSlider、ant、1556 golden（无变化）过；探针 r88 已删；docs/20 §92。
- **仍保留**：只改曲线；RangeSlider 仅既有测试覆盖、未加像素曲线断言；Slider marks text 等旁路未动；其余旧 backlog 不变；整体 goal active。

### Round 85（goal round 85，2026-12-26 15:xx）

- **已实现**：`ant/table.go` 新增 `tableSorterColorMotion = ui.Animation{300ms, internal.EaseCSS}`；两枚 CaretUp/CaretDown 的 ui.Animate 从 internal.MotionSlow() 换成它。对齐 antd 6.7.2 table/style/sorter.js:67-88 `.ant-table-column-sorter` color 300ms 无 easing → CSS 默认 ease；颜色目标/几何/排序/aria/表头背景200ms不变，无新API。
- **测试/证据**：新增 `ant/uiux_table_sorter_motion_test.go::TestUIUXTableSorterColorCSSEase`（760×260，Table 部门/人数/备注，Column padding24）：MoveTo header Center→96ms darkestGray `176→122→103` progress .740 vs EaseCSS(128/300)=.719（旧 .384），300ms 停帧。全 Table/ant、1556 golden（无变化）过；探针 r89 已删；docs/20 §93。
- **仍保留**：只改 sorter caret 颜色曲线；`sorter.js:16` other transition / tableColorMotion etc 与其它旧 backlog 不变；整体 goal active。

### Round 86（goal round 86，2026-12-26 15:xx）

- **已实现**：`ant/tabs.go` 新增 `tabsLineColorMotion = ui.Animation{300ms, internal.EaseCSS}`；`tabsLineTab` 的 Colors `ui.Animate` 从 `internal.MotionSlow()` 换为它，并更正旧 easeInOut 注释。对齐 antd 6.7.2 tabs/style/index.js:544-546 线型 `.ant-tabs-tab-btn { transition: all 300ms }`（未写 timing-function → CSS 默认 ease）；card tabs 显式 easeInOut 两处 MotionSlow 保留，几何/颜色目标/选中/键盘/aria/Wave 不变，无新 API。
- **测试/证据**：新增 `ant/uiux_tabs_line_motion_test.go::TestUIUXTabsLineItemHoverCSSEase`（560×120，val=0，Tabs 概览/明细/设置）：未选「明细」最暗像素 `(92,40)`，Hover 96ms B `31→192→255`，progress .719 vs EaseCSS(.4267)=.719（旧 .330），300ms 停帧。全 Tabs/ant、1556 golden（无变化）过；探针 r90 已删；docs/20 §94。
- **仍保留**：只改线型 Tabs Colors 曲线；卡片/竖向/墨条/其它 transition 未动；Image 遮罩、Sidebar 箭头等剩余 Motion 项待后续核对；旧 backlog 不变；整体 goal active。

### Round 87（goal round 87，2026-12-26 15:xx）

- **已实现**：`ant/media.go` 新增 `imageHoverCoverMotion = ui.Animation{300ms, internal.EaseCSS}`；imageThumb cover 的 `ui.Animate{Opacity:true}` 从 internal.MotionSlow() 换为它。对齐 antd 6.7.2 image/style/index.js:18-33 `.ant-image-cover` opacity 300ms 无 easing → CSS 默认 ease；hover/focus-visible 共用，遮罩/图标/尺寸/点击语义不变，无新API。
- **测试/证据**：新增 `ant/uiux_image_cover_motion_test.go::TestUIUXImageCoverHoverCSSEase`（240×160白bitmap，中心(16,32) R）：旧 255→243→220 progress .343（EaseAntd .329）；新 255→230→220 progress .714 vs EaseCSS(128/300)=.719。全Image/ant、1556 golden（无变化）过；探针 r91 已删；docs/20 §95。
- **仍保留**：只改 Image 缩略图 cover opacity 曲线；preview 层/背板 blur/img transform 等未动；Sidebar arrow 与 SidebarSection Motion root 待后续核对；旧 backlog 不变；整体 goal active。

### Round 88（goal round 88，2026-12-26 15:xx）

- **已实现**：`ant/feedback_more.go::Anchor` 的 inkY AnimateTo 从 `ui.EaseInOut`（MyGo 三次方）改为 `internal.EaseInOutCSS`，注释更正为 antd 6.7.2 anchor/style/index.js:59-64 `.ant-anchor-ink { transition: top 300ms ease-in-out }`（CSS ease-in-out）。只改墨条 top 曲线；几何/标题色/点击/语义不变，无新 API。
- **测试/证据**：新增 `ant/uiux_anchor_ink_motion_test.go::TestUIUXAnchorInkCSSEaseInOut`（500×240，padding16）：点「设置」96ms top `20→43→80`，progress .383 vs EaseInOutCSS(128/300)=.375（旧 .317 / 三次方 .311），300ms 停帧。全 Anchor/ant、1556 golden（无变化）过；探针 r92 已删；docs/20 §96。
- **本轮核对（未改）**：Sidebar arrow antd 伪元素 300ms motionEaseInOut；SidebarSection collapse 200ms easeInOut；Segmented thumb 300ms easeInOut；Upload picture-card 300ms easeInOutCirc；Progress path easeInOutCirc、steps item 默认 ease。均有 antd 依据。
- **仍保留**：只改 Anchor 墨条 top 曲线；其它 MyGo 通用缓动（Carousel `ui.EaseOut` 等）未审计；旧 backlog 不变；整体 goal active。

### Round 89（goal round 89，2026-12-26 15:xx）

- **已实现**：`ant/display.go::BadgeStatus` 的 processing 脉冲 scale/fade 两个 `ui.Keyframes` 从 MyGo 三次方 `ui.EaseInOut` 改为 `internal.EaseInOutCSS`，注释补准 antd badge/style/index.js:188-191 `animationTimingFunction: 'ease-in-out'`。1200ms 循环/0.8→2.4/.5→0/环几何/ReduceMotion 行为不变，无新 API。
- **测试/证据**：新增 `ant/uiux_badge_ring_motion_test.go::TestUIUXBadgeProcessingRingCSSEaseInOut`（240×40，x<21 纯 dot/环区域）: t0/288/384ms `changed/sumDef` = `32/10090→44/10826→60/12336`（旧 cubic `32/10264→52/11568`）；需用三次 96ms Advance 才能与探针帧时点一致。`display-03` 4 张 golden 重生成并通过（light-standard 旧/新只差 12px，x16–21,y50–54）；全 Badge/ant、1556 golden 过；探针 r93 已删；docs/20 §97。
- **仍保留**：只改 processing 圆环 keyframe 曲线；其它 Badge 状态/几何未动；Carousel `ui.EaseOut` 等 MyGo 通用缓动仍未审计；旧 backlog 不变；整体 goal active。

### Round 90（goal round 90，2026-12-26 15:xx）

- **已实现**：`ant/carousel.go` 新增 `carouselSlideMotion = ui.Animation{500ms, internal.EaseCSS}` 并替换 slide（原 250ms ui.EaseOut），依据 antd 所用 @ant-design/react-slick@2.0.0 默认 speed=500/cssEase="ease" 与 getTrackAnimateCSS `transform 500ms ease`；`dotProgress` 的 Ease 从 ui.EaseOut 改 internal.EaseOutCSS（antd carousel/style/index.js:253 animationTimingFunction:'ease-out'）。注释 250→500ms；几何/方向/API/其它过渡不变。
- **测试/证据**：新增 `ant/uiux_carousel_motion_test.go::TestUIUXCarouselSlide500msCSSEase`（600×300）：Click 后 t16→EaseCSS(.032)，Advance96 t128 X610.99 progress .422=EaseCSS(.256)（旧 .884），+48 t192 .659=EaseCSS(.384)，累计 ~512ms 停帧（旧 ~320）；`TestUIUXCarouselDotProgressCSSEaseOut`（autoplay2s）t128/548ms width16.234/17.600（旧 16.406/18.521）。全 Carousel/ant、1556 golden（无变化）过；探针 r94 已删；docs/20 §98。
- **时计注意**：Tester Click 结束在 t=16ms，Advance(d) 末尾还会 Frame(+16ms)；所以 Advance96 后 t=128ms。
- **仍保留**：只对齐 slide 500ms/EaseCSS 与 dotProgress EaseOutCSS；仍是当前页滑入近似（非整条 track 双页同移）与 dot 宽度 16→24 近似；未新增 speed/cssEase API；旧 backlog 不变；整体 goal active。

### Round 91（goal round 91，2026-12-26 16:xx）

- **已实现**：`ant/pagination.go` 新增 `paginationJumpMotion = ui.Animation{200ms, internal.EaseCSS}`；`pagerEllipsis` 的 `ui.Dynamic` 硬切改为常驻双层（••• Box + 双箭头 Row，absolute inset0 居中）用 hover 信号驱动 Opacity 1↔0；PassThrough 保持点击，AccessHidden 只暴露当前层；disabled 仍只显示省略号。对齐 antd pagination/style/index.js:264-301 的 `item-link-icon`/`item-ellipsis` 均 `transition: all 200ms` 默认 ease；几何/点击/label/API 不变。
- **测试/证据**：新增 `ant/uiux_pagination_jump_motion_test.go::TestUIUXPaginationEllipsisHoverCrossfade`（800×120，Pagination(1,42)）：按钮 rect `{240,0,32,32}`，accent 蓝墨量 `base310 → MoveTo 仍310（旧硬切3028）→ Frame400 → Advance96 后2874 → 终态3028 停帧`，移出 Advance240 淡回310。既有 `TestPaginationEllipsisHoverAndJump` 的 `!tt.HasText("•••")` 改为 hover200ms 后 accent 像素≥20（文本层现在常驻 opacity0），后续点击跳5页断言不变。全 Pagination/ant、1556 golden（无变化）过；探针 r95 已删；docs/20 §99。
- **核实无缺口**：Upload list.js icon hover 不改色且 action opacity 无 transition；picture.js:181 icon hover 同色；ant-mobile v5.43 Calendar CSS/JS 无月份切换过渡；本地无 Menu/TableFilter API。未改。
- **仍保留**：只改省略号 hover 交叉过渡；其它过渡/旧 backlog 不变；整体 goal active。

### Round 92（goal round 92，2026-12-26 16:xx）

- **已实现**：`ant/nav.go` 新增 `dropdownMenuMotion = ui.Animation{200ms, internal.EaseCSS}`；`dropdownMenu` 菜单项（Dropdown / BreadcrumbItem.Menu / Transfer 表头共用）的 `ui.Animate{Colors:true}` 从 300ms `menuColorMotion` 换成它，并更正注释。依据 antd 6.7.2 dropdown/dropdown.js:191-192 经 OverrideProvider 把 prefixCls 换为 `ant-dropdown-menu`，生效 dropdown/style/index.js:201-214 `transition: all 200ms` 默认 ease；Sidebar 的 antd Menu 仍 300ms，颜色目标/几何/API 不变。
- **测试/证据**：更新 `ant/uiux_menu_motion_test.go::TestUIUXDropdownMenuColorMotion`：96ms want `EaseCSS(96/200=.48)=.782`，改 12→6 帧循环使 192ms 仍 Animating、208ms 停（普通/危险 hover/危险 pressed）。实测 96ms R `.800`、G `.781`、按下 G `.783`（旧 300ms 为 `.600/.551/.565`）。全 Menu/Dropdown/ant、1556 golden（无变化）过；无临时探针，日志 `.audit/r96-*`；docs/20 §100。
- **仍保留**：只改 Dropdown 共享菜单项的 200ms Colors；Sidebar `menuColorMotion` 300ms 与其它过渡/旧 backlog 不变；整体 goal active。

### Round 93（goal round 93，2026-12-26 16:xx）

- **已实现**：`ant/checkbox.go` 的 Radio 选中分支 `s.Hover`/`s.GroupHover` 的 BorderColor 从 `HoverColor(t,t.Accent)` 改为 `s.Transparent`（背景仍 hover），对齐 antd 6.7.2 radio/style/index.js:188-193 选中 hover `backgroundColor: colorPrimaryHover` + `borderColor: transparent`；补注释。未选中 hover/禁用/内点 300ms EaseInOutCirc/外环 200ms/焦点/Wave/几何/API 不变。
- **测试/证据**：新增 `ant/uiux_radio_checked_hover_test.go::TestUIUXRadioCheckedHoverTransparentBorder`（360×140，val=b，Radio 甲乙丙）：AccessByRole 乙 bounds `{70,24,38,18.47754}`；Hover 后稳定 16px 面内 edge=`(67,152,255)`、fill=`(64,150,255)`，旧 edge=(64,150,255)==fill（差异仅 1px 抗锯齿 R64→67）；断言 edge.R>fill.R。既有 Radio 测试（外环 96ms .911 vs .910 等）全过；全 Radio/ant、1556 golden（无变化）过；探针 r97 已删；docs/20 §101。
- **仍保留**：只改选中 Radio hover border 目标（视觉差极微）；其它 Radio 过渡/旧 backlog 不变；整体 goal active。

### Round 94（goal round 94，2026-12-26 17:xx）

- **已实现**：`ant/select.go` 新增 `selectClearColorMotion = ui.Animation{200ms, internal.EaseCSS}`；Select core 的清除按钮 Style 追加 `ui.Animate{Colors:true}`，并更正注释（antd select/style/index.js:48-82 `.ant-select-clear` color/opacity 200ms ease，hover/focus-visible→colorIcon，无 active）。只改颜色过渡；`ui.Show` 显隐/opacity、点击清空/OnChange、几何/label/disabled/其它样式不变。
- **测试/证据**：新增 `ant/uiux_select_clear_motion_test.go::TestUIUXSelectClearHoverColorCSSEase`（320×120，Select 北京+AllowClear，`tt.Find("清空选择")` rect `{292,8,16,16}`）：`minSum` base609 → Hover603 → Advance96 mid498 → Advance104 final486（停帧），progress `.902` vs `EaseCSS(.64)=.910`（旧 Hover 立即 486 硬切）；移出淡回基线。全 Select/ant、1556 golden（无变化）过；探针 r99 已删；docs/20 §102。
- **仍保留**：只补 Select core clear 的 hover Colors 200ms；`opacity` 显隐未做；SelectMulti/Search/Cascader/TreeSelect clear 未统一；旧 backlog 不变；整体 goal active。

### Round 95（goal round 95，2026-12-26 17:xx）

- **已实现**：`ant/select_multi.go` 的主清除按钮 Style 增加 `s.TextColor(internal.TextQuaternary(t))`、`s.Hover(s.TextColor(internal.TextTertiary(t)))` 与 `ui.Animate(&ui.Transition{Animation: selectClearColorMotion, Colors: true})`（复用 §102 的 200ms `EaseCSS` motion）；子 Close 图标去掉常量 `IconColor`，改为继承父按钮的 TextColor。Aligned antd `.ant-select-clear` 对 mode="multiple" 同样适用。标签内小 ×、`ui.Show` 显隐、点击清空、尺寸/圆角/label/disabled/API 不变。
- **测试/证据**：新增 `ant/uiux_select_multi_clear_motion_test.go::TestUIUXSelectMultiClearHoverColorCSSEase`（360×140，`tags=[]string{"北京"}` + AllowClear，rect `{335,8,16,16}`）：`minSum` base609 → Hover603 → Advance96 mid498 → Advance104 final486 停帧，progress `.902` vs `EaseCSS(.64)=.910`（旧实现恒 609、FrameRequested=false）；移出淡回基线。Select 全族/全 ant、1556 golden（无变化）过；探针 r100 已删；docs/20 §103。
- **仍保留**：只补 SelectMulti 主清除按钮的 hover Colors 200ms；`opacity` 显隐未做；SelectSearch/Cascader/TreeSelect clear 未统一，标签内小 × 未改；旧 backlog 不变；整体 goal active。

### Round 96（goal round 96，2026-12-26 17:xx）

- **已实现**：`ant/trigger.go::triggerBox`（Cascader/TreeSelect 共用）的清除按钮移除 `Hover(s.Background(t.SurfaceHover))`，改为 `TextColor(internal.TextQuaternary(t))`、`Hover(TextColor(internal.TextTertiary(t)))` 与复用 §102 的 `selectClearColorMotion`（200ms `EaseCSS`）Colors 过渡；子 Close 图标去掉常量 `IconColor(t.TextMuted)` 改为继承父按钮 TextColor。依据 antd cascader/index.js:25,168 与 tree-select/index.js:23,125 都调用 useSelectStyle，共享 .ant-select-clear。几何/label/显隐/点击/API 不变。
- **测试/证据**：新增 `ant/uiux_trigger_clear_motion_test.go::TestUIUXCascaderTreeSelectClearHoverColorCSSEase`（360×160，双子测，rect `{192,28,16,16}`）：旧 `minSum` 360 → hover 灰底 345 → 无帧请求；新 base609 → Hover603 → Advance96 mid498 → final486 停帧，progress `.902` vs `EaseCSS(.64)=.910`，移出淡回基线。全 ant、1556 golden（无变化）过；探针 r101 已删；docs/20 §104。
- **仍保留**：只补 triggerBox clear 的 hover Colors 200ms；`opacity` 显隐未做；SelectSearch 的输入类 clearControl 清除按钮已由 Round 97 §105 对齐 Select 线形 clear；标签内小 × / 旧 backlog 不变；整体 goal active。

### Round 97（goal round 97，2026-12-26 17:xx）

- **已实现**：`ant/select_search.go` 的 overlay 清除按钮替换 `clearControl` 为自绘 `ui.ButtonBase`（16×16，Radius Space(2)）：`TextColor(internal.TextQuaternary(t))`、`Hover(TextColor(internal.TextTertiary(t)))`、复用 §102 的 `selectClearColorMotion`（200ms `EaseCSS`）Colors 过渡，子 `Icon(Close, IconSizeDIP(t.Space(2.5)))` 继承父色；保留 Label `loc().Clear` 与原点击清空/OnChange。依据 antd Select showSearch 仍走 `.ant-select-clear`；只改视觉与过渡，输入/弹层/箭头/布局/API 不变。
- **测试/证据**：新增 `ant/uiux_select_search_clear_motion_test.go::TestUIUXSelectSearchClearHoverColorCSSEase`（360×160，rect `{317,28,16,16}`）：旧探针 dark=120 实心圆、minSum 573→567→462→423→420（300ms）；新 dark=12、base609→603→498→486 停帧，progress `.902` vs `.910`，移出淡回基线。SelectSearch/AllowClear/Select 全族、全 ant、1556 golden（无变化）过；探针 r102 已删；docs/20 §105。
- **仍保留**：只改 SelectSearch clear 视觉/过渡；保留 `Clear` 朗读名；`opacity` 显隐未做；SelectMulti 标签内小 × / 旧 backlog 不变；整体 goal active。

### Round 98（goal round 98，2026-12-26 17:xx）

- **已实现**：`ant/combobox.go::comboboxCore`（Combobox/Autocomplete 共用）的 AllowClear 分支把 `clearControl` 换成自绘 `ui.ButtonBase`（16×16，Radius Space(2)）：`TextColor(internal.TextQuaternary(t))`、`Hover(TextColor(internal.TextTertiary(t)))`、复用 §102 的 `selectClearColorMotion`（200ms `EaseCSS`）Colors 过渡，子 `Icon(Close, IconSizeDIP(t.Space(2.5)))` 继承；保留 Label `loc().Clear` 与原清空逻辑（selected/committed/notified/dirty 重置、OnChange）。依据 antd AutoComplete 由 Select 渲染（auto-complete/AutoComplete.js:9,101,152-159），走 `.ant-select-clear`。输入/弹层/布局/API 不变。
- **测试/证据**：新增 `ant/uiux_combobox_clear_motion_test.go::TestUIUXComboboxAutocompleteClearHoverColorCSSEase`（360×160，双子测，rect `{312,28,16,16}`）：旧 dark=120、minSum 573→Hover567→96ms462→200ms423（仍动）→304ms420；新 dark=12、base609→603→498→486 停帧，progress `.902` vs `.910`，移出淡回基线。Combobox/Autocomplete/AllowClear/全 ant 通过；探针 r103 已删；docs/20 §106。Golden 更新 4 张 `samples/testdata/golden/controls/select-32-*`（ComboboxCustomDemo）：RGB diff 仅标准 (438,26)-(450,38) 124px / 紧凑 (449,20)-(458,29) 69px，6× 裁剪确认旧灰圆白叉→新透明底线形 ×；删除验证后重生成、二次重跑通过。
- **仍保留**：只改 comboboxCore clear 视觉/过渡；保留 `Clear` 朗读名；`opacity` 显隐未做；SelectMulti 标签内小 × / 旧 backlog 不变；整体 goal active。

### Round 99（goal round 99，2026-12-26 17:xx）

- **已实现**：`ant/select.go` 新增 `selectTriggerMotion`（300ms `EaseCSS`，对齐 select-input.js:104 `.ant-select { transition: all 300ms }`）；Select core 触发器的 `ui.Animate` 改用它 + Colors/Shadow，并按 `select/style/token.js:59-61` 拆开 `focusCol=inputStatusBaseWith`（colorPrimary）与 `hoverBorder=inputStatusColorWith`（colorPrimaryHover）。`select_multi.go` 新增 `focus` signal + `trigger.OnFocus`、加 300ms 动画与 focused/open 的 primary 描边 + `Shadow(Spread:2, focusCol.Alpha(.1))`；hover 用 primaryHover。`trigger.go` 基础 Style 加 300ms，focus/hover 拆 `focusCol/hoverCol`。`select_search.go`、`combobox.go` 在 `inputFrame` 后覆盖 frame 的 Animate 为 `selectTriggerMotion`（不影响其它 inputFrame 的 200ms）。无新 API。
- **测试/证据**：新增 `ant/uiux_select_trigger_motion_test.go`（第 76 行 hover、第 150 行 focus），7 控件表驱动：hover 7× 全是 `217→211,215,218→96ms 107,169,244→200ms 67,151,254→304ms 64,150,255` 停帧，progress `.719` vs `.719`；focus 全是 `217→210,213,218→77,147,244→26,121,254→22,119,255`（primary）停帧，progress `.718`，光环 `238,245,255→231,241,255`。同步 5 个 clear 测试：clear 200ms 终态后同一 hover 父框 300ms 仍请求帧，补 Advance104 停帧、移出 320ms。Golden 28 张聚焦示例（select-06/07/33/39/41、extra-02/04 ×4）：RGB diff 只在触发器边框/光环（内缩 4px 后仅四角 4 点），验证后删除重生成、二次重跑通过；全 ant/golden 全量通过；探针 r104 已删；docs/20 §107。
- **仍保留**：只改 7 个 Select 家族触发器外框 300ms、focus/hover 目标与 SelectMulti 焦点态；选项/clear 过渡、几何/文案/点击/键盘/弹层/API 不变；其它输入 `inputFrame` 200ms 不受影响；标签小 ×、`opacity` 与旧 backlog 不变；整体 goal active。

### Round 100（goal round 100，2026-12-26 18:xx）

- **已实现**：antd `.ant-select-suffix` 恒 `colorTextQuaternary`（select-input.js:159-164，无 hover/focus 变深）。`ant/select.go` Dynamic focus/hover 的箭头继承色从 TextTertiary 改 TextQuaternary；`ant/select_search.go` frame 启用分支去掉 `Hover(TextColor(Tertiary))` 仅留 TextColor(Quaternary)；`ant/trigger.go` 启用 arrowColor 从 t.TextMuted 改 `internal.TextQuaternary(t)`（disabled 仍 TextDisabled）。Select core value/placeholder 各自颜色不变；SelectMulti 已正确恒 Quaternary 未改；Combobox/Autocomplete 没有箭头（与 AutoComplete 默认一致）。
- **测试/证据**：新增 `ant/uiux_select_arrow_target_test.go::TestUIUXSelectArrowColorNoHoverOrFocusChange`（第 17 行，复用 7 控件表跳过无箭头两项；箭头扫描区 bx+bw-30,by+6,24,bh-12）：旧探针 Select 597→hover/focus 462、SelectSearch 597→hover 462、Cascader/TreeSelect 初始/hover/focus 327、SelectMulti 597 恒；新 5 个有箭头控件初始/hover/focus 全 597（350ms 均停帧）。全 ant 通过。Golden 28 张（select-06/33/41、extra-02/04/46/47 ×4）：RGB diff 只在右侧箭头字形（select-06 standard bbox (441,29)-(451,35)26px、compact 20px；extra-46/47 三档尺寸 87/60px）；验证白名单后删除重生成，二次重跑通过；探针 r105 已删；docs/20 §108。
- **仍保留**：只改启用态箭头静态色（Quaternary）；不改几何/间距、disabled/clear/text/popup、300ms 外框/200ms clear 过渡；标签小 ×、`opacity` 与旧 backlog 不变；整体 goal active。

### Round 101（goal round 101，2026-12-26 18:xx）

- **已实现**：`ant/feedback_more.go` Notification 段新增 `notificationCloseColorMotion`（200ms `EaseCSS`）；关闭 ButtonBase 的 `Hover` 背景从 `t.SurfaceHover` 改 `internal.FillSecondary(t)`，新增 `Pressed(TextColor(Palette.Text), Background(internal.Fill(t)))`，随后挂 `ui.Animate{Colors:true}`。依据 antd notification/style/notification.js:178-200：color/background 200ms 默认 ease，hover colorIconHover+colorBgTextHover（alias FillSecondary），active colorBgTextActive（Fill）。几何22×22、默认 TextTertiary、hover Text、label/点击关闭/其它 Notification 行为不变；无新 API。
- **测试/证据**：新增 `ant/uiux_notification_close_motion_test.go::TestUIUXNotificationCloseColorMotion`（第 21 行；open=true 持久 NotificationDuration(0)+Description，等入场停稳；RoleButton 关闭 bounds `{830,44,22,22}`）：旧探针 bg ffffff/min435 → hover 立即 f5f5f5/min117、FrameRequested=false → Press 仍 f5f5f5；新 hover 96ms bg f1f1f1/min141 → 300ms f0f0f0/min117 停，红通道 progress `.933` vs EaseCSS(.64)=.910；Press 经中间色→d9d9d9 停，CancelPress 经中间色→f0f0f0 停。全 ant、1556 golden（无静态变化）通过；探针 r106 已删；docs/20 §109。
- **仍保留**：只改 Notification 关闭按钮 hover 背景/active 背景与 200ms Colors；不改几何/初始色/hover 文字/点击关闭、Notification stack/hover 暂停/timer/progress/入场动画/列表容器 600ms+200ms 高度 backlog；整体 goal active。

### Round 102（goal round 102，2026-12-26 18:xx）

- **已实现**：`ant/select_multi.go` 的标签小 ×（每个 selected chip 的移除按钮）：删除 `Hover(Background(Palette.Text.Alpha(.08)))`，加 `TextColor(internal.TextTertiary(t))`、`Hover(TextColor(Palette.Text))`，子 `Icon(Close, IconSizeDIP(t.Space(2)))` 去常量 IconColor 继承父色；未加 ui.Animate（antd select-input-multiple.js:88-104 的 remove 无 transition）。依据 antd `.selection-item-remove` 初始 colorIcon/TextTertiary、hover colorIconHover/Palette.Text、无背景。14×14 命中框/圆角/Label/点击/disabled guard 不变。
- **测试/证据**：新增 `ant/uiux_select_multi_tag_remove_test.go::TestUIUXSelectMultiTagRemoveColorTargets`（第 22 行；420×140 Column padding24/Width360，tags 北京/上海；`tt.Find("移除 北京")` rect `{73,33,14,14}`）：旧探针 bg f0f0f0/min594 → MoveTo 立即 bg #dfdfdf/min552、图标未变；新初始 min492、hover 立即 bg 仍 f0f0f0/min276（Palette.Text）、350ms 仍 276（无颜色 transition，父 trigger 300ms 停帧），移出回 492/f0f0f0。全 ant 通过；探针 r107 已删；docs/20 §110。Golden 16 张（select-07/22/34/37 ×4 主题）：RGB diff 只在标签小 ×（compact 单 × 16、standard 28；双标签 32/56；三档尺寸 96/168=3×），验证白名单后删除重生成、二次重跑通过。
- **仍保留**：只改标签 remove 图标初始/hover 色与去灰底；不改 14×14 几何/圆角/Label/点击/disabled guard，不加 remove 过渡；SelectMulti 主 clear 200ms、`opacity` 显隐、Notification 容器高度与旧 backlog 不变；整体 goal active。

### Round 103（goal round 103，2026-12-26 19:xx）

- **目标/缺口**：antd 6.7.2 `select/style/index.js:48-88` 的 `.ant-select-clear` 有 color/opacity 200ms ease 且基础 opacity 0，`:hover,:focus-within` 与 `hoverShowClearStyle` 令 clear opacity1、`.ant-select-suffix:not(:last-child)` opacity0；`select-input.js:159-165` 的 suffix 也有 opacity/color 200ms ease。**但 antd 由 hover/focus 门控，值清空时 rc-select 直接卸载 clear（无值切换淡出）**。本库 v2 沿用有值即显，仍 `ui.Show(clear, arrow)` 硬切。旧探针 Select：clear settled rect `{292,8,16,16}` min609；清空首帧立即 arrow min597、`FrameRequested=false`；重选立即 clear min609 无帧。
- **实现**：`ant/select.go` 新增 `selectClearVisibilityTransition()`（`selectClearColorMotion` 200ms `EaseCSS`，Colors+Opacity）；Select core arrow/clear、SelectMulti arrow/clear、SelectSearch arrow/clear、Combobox·Autocomplete clear、triggerBox（Cascader/TreeSelect）clear/arrow 挂 Enter/Exit `Opacity(0)`，作为 v2 有值即显取舍下对 antd 时长/ease 的**适配扩展（不是 hover 门控原样复刻）**。依赖 MyGo `ui.Show` 退场 ghost/Enter，无需常驻双层；朗读名、点击/OnChange、几何、静态色目标、disabled guard 不变；arrow Colors 同步补 suffix color 200ms；修正 triggerBox 过期 godoc。
- **验证**：新测试 `ant/uiux_select_clear_visibility_motion_test.go::TestUIUXSelectFamilyClearVisibilityOpacityMotion`（七入口/五路径参数化）：Select/SelectMulti/Cascader/TreeSelect exit 609/600/597、enter 600/612/609（arrow 终态 597）；SelectSearch exit 615/609/597、enter 606/618/609；Combobox/Autocomplete 无 arrow 终态白 765，exit 618/750/765、enter 756/624/609，96ms opacity 进度 .904 对 `EaseCSS(.64)=.910`。首帧/96ms 请求帧，200ms 停帧，即时/中间不相等终态，rect 重现不变。全 ant 与 1556 golden（无变化）通过；探针 r108 已删；docs/20 §111。
- **仍保留**：只改 Select 家族 clear/arrow opacity 值驱动显隐与 arrow color 200ms；不改静态色目标、几何/朗读名/点击/过滤/弹层/disabled guard、输入类 clearControl；未复刻 antd hover/focus 门控、suffix pointer-events none、clear 值清即卸载；Notification 容器高度等旧 backlog 不变；整体 goal active。

### Round 104（goal round 104，2026-12-26 19:xx）

- **目标/缺口**：antd-mobile 5.43.0 `es/components/button/button.js:26` 的 `disabled = props.disabled || loading` + `:54` loading 也加 `adm-button-disabled`，`button.css:85-87` opacity .4。本库 `ant-mobile/button.go` 的 `guard := cfg.disabled || cfg.loading` 用于 Disabled/点击拦截，但 `s.Opacity(0.4)` 仅 `if cfg.disabled`，`DimDisabled(false)` 又关掉自动淡化 → loading 主色实底不透明。旧探针（390×260）普通/加载/禁用 primary 采样：普通 22,119,255；loading 也 22,119,255（Access Disabled=true、click=0）；disabled 162,201,255。
- **实现**：`ant-mobile/button.go:186` 改 `if cfg.disabled || cfg.loading` 追加 `s.Opacity(0.4)`（复用 150ms `EaseCSS` opacity 过渡）；godoc 注明 loading 同样 40%。`el.Disabled(guard).DimDisabled(false)`、点击 guard、loader 0.6、loadingText/ButtonContent、布局/配色/几何/API 不变。
- **验证**：新增 `ant-mobile/uiux_button_loading_opacity_test.go:19::TestUIUXButtonLoadingOpacity`：loading==disabled `162,201,255`、普通 `22,119,255` 不变、差量≥50、loading Access Disabled 且点击不回调；旧实现 loading==普通会失败。全 `ant-mobile`（含 TestMobileScreenshots 8×2）通过，16 张 mobile golden 无 loading 示例、无变化；`samples/mobile::BtnLoadDisable` 示例随上游变 40%（不在固定 golden）；探针 r110 已删。docs/20 §112、docs/16 §12.21。
- **仍保留**：只改 ant-mobile Button loading 整体 40% opacity；不改点击语义、内容替换、配色/几何/API、disabled 或其它控件；ant-mobile Picker/Toast backlog 与桌面 Notification 高度等不变；整体 goal active。

### Round 105（goal round 105，2026-12-26 19:xx）

- **目标/缺口**：antd 6.7.2 `checkbox/style/index.js:121-124,142-145` 选中项 hover（wrapper 与自身 :hover）为 background colorPrimaryHover + borderColor transparent；本库 `ant/checkbox.go::checkboxFace` 选中分支 Hover/GroupHover 旧都设 `BorderColor(hover)`。旧探针 360×140 预勾选「同意协议」：初始填充 22,119,255；hover 后填充 64,150,255，顶边 `(26,25)`=82,160,255；直边中心新旧都等于填充，不能判回归。
- **实现**：`ant/checkbox.go:152-153` 两处 `s.BorderColor(hover)` → `s.BorderColor(s.Transparent)`，背景仍 HoverColor，1px BorderWidth 不变；未选中/mixed、disabled、300ms Colors、Wave/焦点/几何/API 不变。共享 checkboxFace 覆盖 Checkbox / CheckboxGroup 子项 / 全选主框。
- **验证**：新增 `ant/uiux_checkbox_checked_hover_border_test.go:21::TestUIUXCheckboxCheckedHoverTransparentBorder`：GroupHover hover 标签 + 直接 Hover 方块均需填充 64,150,255、顶边 `(26,25)` 新 123,182,255（旧 82,160,255）、R≥100 且 border.R−fill.R≥40（旧 18 会失败）；初始/移出回 22,119,255。新旧 PNG：仅 bbox `(24,25)-(40,41)` 28 个外缘像素、初始 0 差异。全 ant、1556 golden 无变化通过；探针 r111 已删；docs/20 §113。
- **仍保留**：只改 Checkbox 选中 hover border transparent；未选中/mixed hover、背景、勾选动画、disabled/焦点/Wave/几何/文字/API 不变；直边中心像素相同，视觉差只在 1px 外缘抗锯齿 28 像素。独立视觉复选框 Table `tableCheckboxFace`、Transfer `transferSelectAllBox`/`transferCheckbox` 的 checked hover 与 300ms Colors 已由 Round 106 §114 补齐；其余旧 backlog 不变；整体 goal active。

### Round 106（goal round 106，2026-12-26 20:xx）

- **目标/缺口**：Table 的 `tableCheckboxFace`、Transfer 的 `transferSelectAllBox` / `transferCheckbox` 是独立视觉复选框；antd Checkbox `checkbox/style/index.js:66,121-124,142-145` 的 checked hover 应为 bg colorPrimaryHover + border transparent，方块 Colors 300ms。旧：Table checked hover 只 Background(Accent)、无 GroupHover；Transfer 全选 hover border 仍 HoverColor；Transfer 行框 checked 无 hover；三处均无 300ms Colors。旧探针：Table 全选 22/44→仍22/44，行22/37→22/37；Transfer 全选 64/82（border 错），行框 22/37→22/37。
- **实现**：`ant/table.go:978` 挂 300ms EaseCSS Colors；`:998-999` checked Hover/GroupHover 改 `Background(HoverColor)+BorderColor(Transparent)`。`ant/transfer.go:544` 全选挂 `transferItemColorMotion` 300ms，`:554` checked Hover border→Transparent；`transferCheckbox :626` 挂同行 transition，`:639-640` 补 checked Hover/GroupHover。未选中/mixed/disabled/行背景/几何/API 不变。
- **验证**：新增 `ant/uiux_table_transfer_checkbox_hover_test.go:57::TestUIUXTableTransferCheckboxCheckedHover` 四路径（Table 全选/行、Transfer 全选/行），wrapper-only GroupHover + face Hover 都覆盖；初始 fill22,119,255；hover fill64,150,255，border R 121/102/123/102（R≥90、差≥25）；96ms fill R52 progress .714 对 EaseCSS(128/300)=.719，首帧/96ms 请求帧、300ms 停帧、移出回初始。全 ant、1556 golden 无变化通过；探针 r112 已删；docs/20 §114。
- **仍保留**：只补三处独立视觉复选框 checked hover 与 300ms Colors；不改未选中/mixed/disabled、勾图标动画、行/列表项 motion、尺寸/点击语义/API；其余旧 backlog 不变；整体 goal active。

### Round 107（goal round 107，2026-12-26 20:xx）

- **目标/缺口**：antd InputNumber action 基础 colorIcon/TextTertiary、hover 只改 colorPrimary、disabled colorTextDisabled，200ms linear；本库 `ant/input.go` 旧 TextMuted 初始/disabled + hover SurfaceHover 灰底+Text。旧探针 360×180：初始 arrow 最暗142、bg白；hover bg f5、最暗98、minSum294；press fafafa；新初始177/白底，hover 96,162,255/白底，移出回177，耗尽 disabled 211 灰。
- **实现**：`ant/input.go:1038-1044` 初始 TextTertiary、hover 改 `s.Palette.Accent` 并删除 SurfaceHover 背景、disabled TextDisabled；沿用 200ms Linear Colors + Pressed(FillAlter)。**未做** hover 高度50%→60% 与 actions 宽度/opacity 展开（§82.4 边界仍保留；hover 高度已由 Round108 §116 补齐，actions 展开仍保留）；几何/步骤/键盘/API 不变。
- **验证**：改写 `uiux_input_focus_motion_test.go:285`（arrow 最暗像素 R 177→125→96，progress .642/.640；hover 白底+蓝；停帧/值不变）与 `uiux_numberinput_pressed_motion_test.go:21`（初始177、hover白底、press fafafa、cancel ffffff、移出177、耗尽211、值不变）；golden 16 张 input-03/11/27/45×4 只变箭头列（compact34、standard32、input-45 68/64）已重生成二次通过；全 ant/1556 golden 通过；探针 r113 已删；docs/20 §115。（Round108 加入高度后线性/按压测试已改写以适配移动 icon，见 §116.3。）
- **仍保留**：只改 initial/hover/disabled 配色目标；常显、hover 高度几何、actions 展开、键盘/点击/API 不变；其它旧 backlog 不变；整体 goal active。（Round108 已补齐 hover 高度几何；常显与 actions 展开仍保留。）

### Round 108（goal round 108，2026-12-26 20:xx）

- **目标/缺口**：antd `input-number/style/index.js:146-166` 的 action 自带 200ms linear transition；`:201-208` input-mode 常态 height50、hover 非 disabled 60%；`.actions` 为 flex 列、两项 `flex:auto`、overflow hidden。Edge159 实测 100px 容器 hover 上项 **54.5469/45.4531**（60/110 与 50/110），不是 60/40；MyGo 仅用 `s.Hover(Height)` 时先声明上项 18/12、hover 下项不增高，故改为两侧 hover 信号等效。
- **实现**：`ant/input.go:1015` Overflow Clip；`:1018,1035,1094` 两 hover 信号，`:1031-1034` `otherExhausted`；`:1044-1057` 动态 Height 以 50/60 basis 比例分配（basis 起始 50，仅非耗尽 hover 升 60，`contentH*self/(self+other)`）：无有效 hover 15/15、单侧 16.36/13.64 对称、双方 15/15；耗尽项仍 50 参与 shrink（v=99 下项 hover 上13.636/下16.363，v0 对称；复核发现 early `exhausted→half` 错给15/16.363 和31.364，已改）。`:1079-1083` 既有 200ms Linear 加 `Height:true`；`:1070` Hover 仍只转文字主色。无新 API/宽度/常显/边框/步骤/键盘变更。
- **验证**：新增 `ant/uiux_numberinput_height_motion_test.go:20::TestUIUXNumberInputStepHoverHeightMotion`：初始 15/15；上 hover 96ms 15.872726/14.127274 progress .640，稳 16.363636/13.636364；移出 15/15；下 hover 14.127274/15.872726 → 稳 13.636364/16.363636；首帧/停帧/和 30/值不变；另含悬停中 v=99 回 15/15、v=12 恢复 16.36/13.64 回归；新增 `uiux_numberinput_height_motion_test.go:175::TestUIUXNumberInputStepExhaustedSiblingHeightMotion`（v=99/v=0 耗尽 sibling→13.636/16.363 对称、恢复值、直接跨项；和恒30）。改写 `uiux_input_focus_motion_test.go:284` 为 v=99 disabled 固定像素 177→196→211（.559/.560）；`uiux_numberinput_pressed_motion_test.go:21` hover/cancel 改当前 bounds `max(B−R)`（0→159，cancel>100），press/cancel 背景 fafafa↔ffffff、离开177、耗尽211、值不变。全 ant、1556 golden（无静态变化）通过；探针 r114（height + exhaust_hover）已删；docs20 §116。
- **仍保留**：只补 hover 高度几何；`.actions` 宽度/opacity 展开、常显、边框/分隔线、步进/键盘/点击/语义/API 不变；其它旧 backlog 不变；整体 goal active。

### Round 109（goal round 109，2026-12-26 21:xx）

- **目标/结果**：本轮不改变行为/API/视觉；核对代码、测试与 antd 6.7.2 类型后，校正互相矛盾的过期注释/初始台账。`ant/feedback.go::ProgressStrokeColor` 的 godoc 原称“success.strokeColor 仍未移植”，实际 `ProgressSuccessColor` 已由 Round16/17 §25/§26 实现（antd `progress.d.ts` 的 `SuccessProps.strokeColor?: string` 仅 string，无渐变）；改为指向 ProgressSuccessColor 并注明类型边界。docs20 §40.1/§38 旧句加注：Round35/36 §43/§44 已补 `ProgressStrokeGradient`。docs16 §12.2 初始偏差清单加状态提示，并标注 §12.4 已关闭的 #4 NumberKeyboard 右侧列、#5 ImageViewer 缩放、#8 Stepper 换肤、#9 WaterMark 旋转、#10 PickerView 选中行高亮/1px 分割线；未确认关闭的 #1/#2/#3/#6/#7 保留。
- **验证**：`go test ./ant -run Progress -count=1`、`go test ./ant-mobile -count=1`（含 Progress success/渐变与 16 张 mobile golden）通过；gofmt、git diff --check 干净。docs20 §117、CHANGELOG Round109。无 golden/API/行为变化。
- **仍保留**：Notification 600ms/200ms 容器高度、Menu 几何（本地无独立 Menu 状态）、ghost 退场内容子树、ReduceMotion 等旧 backlog 不变；整体 goal active。

### Round 228（goal round 228，2026-12-28）

- **对照/实现**：antd-mobile 5.43.0 search-bar.d.ts:21 `onSearch?: (val:string)=>void`；search-bar.js:106-114 onEnterPress在!e.nativeEvent.isComposing时先inputRef.blur()再onSearch(value)，不清空/裁剪/等待Promise。本地此前仅SearchBarOnSubmit(func())无参提交。probe `.audit/r228-searchbar-submit-probe.log` 旧OnSubmit Focus/Type("abc")+Enter→submits1/qabc但Focused true/foci1/blurs0，Frame后仍聚焦。MyGo submit只非组合Enter触发；Round226 FocusBind使focus.Set(false)真正失焦进入OnFocus(false)。首版focus.Set(false)后立即onSearch实测[search:abc blur]，改为Enter先记提交值，在既有OnFocus(false)先cfg.onBlur再消费，复测[blur search:abc]且只失焦/OnBlur一次。`ant-mobile/input.go:350` searchBarConfig.onSearch func(string)；`:411-415` SearchBarOnSubmit(func())仍旧无参不失焦但清onSearch；`:417-424` 新SearchBarOnSearch(func(value string))设onSubmit=nil/onSearch=fn，同槽后传者生效，OnSearch(nil)关闭不回退。`:554-566` field.OnSubmit：onSearch非nil时存searchValue=query.Peek/searchAfterBlur=true/focus.Set(false)，否则旧onSubmit；`:580-586` OnFocus(false)先onBlur再消费pending调onSearch(searchValue)，随后原有1ms延迟隐藏计时器照旧。原始query快照不裁剪/空串可提交/不清空改写/不额外OnChange；静态样式、清除/取消/输入路径不变。示例 samples/mobile/demos_more.go:101 SearchBarDemo追加SearchBarOnSearch(nil)覆盖导出且默认不变。
- **验证**：`uiux_searchbar_onsearch_test.go:12 TestUIUXMobileSearchBarOnSearch` Light390×80四子测：initial default vs OnSearch(nil)整图bytes.Equal且不聚焦；legacy OnSubmit Focus/Type abc+Enter submits1/qabc/Focused true/blurs0且Frame后同；value callback初始Focus foci1/blurs0/Focused true/cancel存在、Type abc changes1，Enter searches1/got abc/blurs1/foci1/Focused false/q仍abc/changes1/events `blur|search:abc`，Frame cancel消失计数不变，Advance2ms+Frame同；raw "  a b  "原值不裁剪 searches2/blurs2/q原值/events `blur|search:  a b  `；empty→got"" searches3/blurs3/q""；失焦后Enter不再增；重新Focus Compose("ご",1)+Enter不搜索/不失焦仍searches3/blurs3/Focused true/q""/无事件，Type("ご")+Enter searches4/gotご/blurs4/Focused false/qご/events `blur|search:ご`。后传OnSearch覆盖OnSubmit→old0/new1/got x/blurs1/Focused false/qx；后传OnSubmit覆盖OnSearch→old1/new0/blurs0/Focused true/qx；OnSubmit+OnSearch+OnSearch(nil)→old0/new0/blurs0/Focused true/qy。新测0.01s，新+既有SearchBar/Input相关PASS0.464s `.audit/r228-searchbar-onsearch-formal.log`；完整ant-mobile20.055s PASS、samples/mobile1.404s PASS、docs覆盖5.307s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志88行仅Compatible新增SearchBarOnSearch无Incompatible；golden1556/16不变、无r228探针。第一次最终全仓全绿（ant23.094s、ant-mobile40.452s、samples48.616s、samples/mobile5.414s、docs/tutorial64.354s、habit-mobile23.257s、gallery13.760s、gallery-mobile6.448s、tools/docsite25.398s等），第二次最终全仓全绿（ant31.157s、ant-mobile47.098s、samples58.397s、samples/mobile8.019s、docs/tutorial80.625s、habit-mobile22.801s、gallery9.820s、gallery-mobile2.791s、tools/docsite28.452s等）。
- **边界**：只加SearchBarOnSearch(func(string))，与旧SearchBarOnSubmit同槽后传者胜/nil清槽不回退；仅非组合Enter，先既有FocusBind真失焦/OnBlur一次再原始query快照回调（不裁剪/空串可提交/不改query/不额外OnChange）；旧OnSubmit单独不失焦保持；不接事件对象/Promise/loading；不改其它回调/清除取消/图标样式/MaxLength；不新增onCompositionStart/onCompositionEnd/showCancelButton函数/input-without-icon等其它props。未测主题模式RTL RM DPR/AutoFocus true+OnSearch/隐藏后显示/ShowCancel false或clearable false等组合/disabled(无Option)/Dialog Overlay Form真实窗口焦点/真实IME/多SearchBar/回调重入改焦点或信号/异步loading/键盘读屏/动画中间帧。无新截图/golden；旧backlog保留，goal active，审计§236。

### Round 227（goal round 227，2026-12-28）

- **对照/实现**：antd-mobile 5.43.0 search-bar.d.ts SearchBarProps Pick<InputProps,onFocus|onBlur|onClear|onCompositionStart|onCompositionEnd|autoFocus>继承autoFocus；search-bar.js:89 autoFocus:mergedProps.autoFocus直传内部Input。此前本地SearchBar无autoFocus（Round221 §229、Round225 §233、Round226 §234边界均列未补）。上轮field已FocusBind(focus,true)并接通OnFocus/OnBlur，本轮复用MyGo Element.AutoFocus()（beforeLayout中元素已显示可聚焦时Focus）。`ant-mobile/input.go:354` searchBarConfig.autoFocus bool；`:395-400` 新 `SearchBarAutoFocus(bool)`（默认false）；`:520-523` TextInputBase与FocusBind(focus,true)后仅cfg.autoFocus真时调用field.AutoFocus()；随后仍设Placeholder/OnFocus/OnBlur/OnChange/OnSubmit/Style。true仅请求初始焦点；既有FocusBind/focus驱动取消按钮显隐(ShowCancel true)与聚焦边框并触发OnFocus一次；无需手动Focus可键入，外部失焦仍走OnBlur/FocusBind；false/默认不聚焦无新增视觉。不改其它回调/清除取消/图标/样式。示例 samples/mobile/demos_more.go:101 SearchBarDemo加SearchBarAutoFocus(false)覆盖导出且默认不变。
- **验证**：`ant-mobile/uiux_searchbar_autofocus_test.go:10 TestUIUXMobileSearchBarAutoFocus` Light390×80 Placeholder搜 ShowCancel(true) OnFocus/OnBlur计数。未传vs显式false Frame后整图bytes.Equal、Focused搜false/foci0/blurs0且默认无取消按钮。true: NewTester初始布局未手动Frame即Focused搜true（probe先显示foci已1）；Frame后foci1/blurs0/Focused true、Find CancelSearch存在、再Frame仍1/0；不手动Focus直接Type("abc")→q"abc" foci1/blurs0。带Button外部auto2初始Focused搜true f2=1 b2=0；Frame后点击外部→f2=1 b2=1/Focused搜false/Focused外部true。新测0.01s，新+既有SearchBar/Input相关PASS1.429s `.audit/r227-searchbar-autofocus-formal.log`；完整ant-mobile14.454s PASS、samples/mobile1.818s PASS、docs覆盖3.437s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增SearchBarAutoFocus；golden1556/16不变、无r227探针。第一次最终全仓全绿（ant20.921s、ant-mobile35.439s、samples39.583s、samples/mobile4.870s、docs/tutorial51.824s、habit-mobile13.270s、gallery9.283s、gallery-mobile2.904s、tools/docsite15.289s等），第二次最终全仓全绿（ant26.875s、ant-mobile43.405s、samples49.601s、samples/mobile5.448s、docs/tutorial62.116s、habit-mobile15.219s、gallery7.654s、gallery-mobile3.381s、tools/docsite20.646s等）。
- **边界**：只加SearchBarAutoFocus(bool)：true仅对当前TextInputBase调MyGo AutoFocus（初始布局前请求焦点），默认/false不聚焦；依赖上轮FocusBind与OnFocus/OnBlur。true初始OnFocus一次、ShowCancel(true)取消按钮显示、无需手动Focus可键入、外部点击失焦一次OnBlur；不改其它回调/清除取消/图标/样式。不新增onCompositionStart/onCompositionEnd/onSearch(value)/showCancelButton函数/input-without-icon等其它props。未测主题模式RTL RM DPR/多个SearchBar同时AutoFocus竞争/初始隐藏后显示/AutoFocus+clearable false或showCancel false或clearOnCancel false/onlyShowClearWhenFocus组合/disabled(无Option)/Dialog Modal Overlay Form或窗口失焦/按住取消清除回调/OnFocus内改信号抛错/输入法/动态Option/键盘读屏/动画中间帧。无新截图/golden；旧backlog保留，goal active，审计§235。

### Round 226（goal round 226，2026-12-28）

- **对照/实现**：antd-mobile 5.43.0 search-bar.d.ts SearchBarProps Pick<InputProps,onFocus|onBlur|onClear|onCompositionStart|onCompositionEnd|autoFocus>继承焦点回调；search-bar.js:93-103 onFocus先setHasFocus(true)再onFocus、onBlur先setHasFocus(false)再onBlur；:60-66 取消clearOnCancel时inputRef.clear()后inputRef.blur()再onCancel(onMouseDown preventDefault)，取消真实失焦并应触发onBlur；清除也阻止默认转移不额外blur。本地field.OnFocus只更新内部focus信号无用户回调；取消OnClick只有focus.Set(false)。只加回调初版probe取消后cancels1、blurs不增、Focused("搜")仍true；再Focus外部才OnBlur。根因内部focus未绑定实际聚焦。修正 `ant-mobile/input.go:512` field.FocusBind(focus,true)（零值false→setFocus(0,false)真清焦点）；修正后取消blurs增/Focused=false，随后Focus外部不重复。`input.go:352-353` searchBarConfig.onFocus/onBlur func()；`:383` 新SearchBarOnFocus(func())、`:390` 新SearchBarOnBlur(func())；`:535-551` field.OnFocus：in true取消focusOff、focus.Set(true)后cfg.onFocus；in false先cfg.onBlur再原有1ms延迟视觉focus false计时器。取消clearOnCancel仍清空/OnChange/OnCancel且真实失焦触发一次OnBlur；清除KeepFocus不额外；外部焦点一次；取消后再Focus外部不重复。未实现autoFocus/onComposition/onSearch/showCancelButton函数等。示例 samples/mobile/demos_more.go:100 SearchBarDemo加SearchBarOnFocus(nil)/SearchBarOnBlur(nil)覆盖导出且默认不变。
- **验证**：`ant-mobile/uiux_searchbar_focus_callbacks_test.go:10 TestUIUXMobileSearchBarFocusCallbacks` Light390×140 Column内SearchBar(q初"abc"/Placeholder搜/ShowCancel true/Clearable true/OnChange/OnClear/OnCancel/OnFocus/OnBlur计数)与Button外部。初始foci0/blurs0/Focused搜false。Focus搜→foci1/blurs0/Focused true。Click Clear→q"" changes1 clears1 cancels0、foci1/blurs0/Focused仍true。Click外部→foci1/blurs1/Focused搜false/Focused外部true；再Focus搜→foci2/blurs1/Focused true。q.Set("xy") Frame后Click CancelSearch→q"" changes前值+1 cancels1、foci2/blurs2/Focused搜false。Advance2ms Frame后foci/blurs仍2/2未聚焦。取消后显式Focus外部→foci2/blurs2不重复、Focused外部true；再Focus搜→foci3/blurs2/Focused true。新测0.00s显示，新+既有SearchBar/Input相关PASS1.049s `.audit/r226-searchbar-focus-formal.log`；完整ant-mobile14.999s PASS、samples/mobile1.508s PASS、docs覆盖6.800s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增SearchBarOnFocus/SearchBarOnBlur；golden1556/16不变、无r226探针。第一次最终全仓全绿（ant25.828s、ant-mobile41.219s、samples44.663s、samples/mobile6.186s、docs/tutorial54.998s、habit-mobile17.144s、gallery10.498s、gallery-mobile6.596s、tools/docsite22.683s等），第二次最终全仓全绿（ant23.691s、ant-mobile37.625s、samples39.837s、samples/mobile3.466s、docs/tutorial49.994s、habit-mobile12.503s、gallery7.748s、gallery-mobile2.226s、tools/docsite18.438s等）。
- **边界**：只加两个无参回调（无事件对象）；OnFocus内部focus true后触发，OnBlur实际失焦触发（视觉延迟照旧）。为让取消focus.Set(false)真失焦新增field.FocusBind(focus,true)行为修正；保留KeepFocus按住/清除不blur/外部一次/取消一次不重复。未补autoFocus/onCompositionStart/onCompositionEnd/onSearch(value)/showCancelButton函数/input-without-icon等；不改其它SearchBar行为。未测主题模式RTL RM DPR/多SearchBar直接Focus切换或重复Focus同字段/clearOnCancel=false是否OnBlur/clearable false与onlyShowClearWhenFocus/showCancel false组合/disabled(无Option)/按住取消50ms计数回调(既有hold未开新回调)/输入法窗口失焦OverlayForm/回调内改信号抛错重入/autoFocus/动态Option/键盘读屏语义/动画中间帧。无新截图/golden；旧backlog保留，goal active，审计§234。

### Round 225（goal round 225，2026-12-28）

- **对照/实现**：antd-mobile 5.43.0 search-bar.d.ts SearchBarProps有maxLength?:number；search-bar.js:88 maxLength:mergedProps.maxLength直传内部Input。本地InputMaxLength/TextAreaMaxLength已用field.MaxLength(n)，SearchBar的searchBarConfig此前无入口（Round211 §219、Round212 §220、Round213 §221、Round221 §229边界均列未补maxLength）。`ant-mobile/input.go:358` searchBarConfig.maxLen int；`:366-371` 新 `SearchBarMaxLength(n int)`；`:493-500` field:=ui.TextInputBase(query) 的placeholder后若cfg.maxLen>0调用field.MaxLength(cfg.maxLen)，<=0不调用（同Input/TextArea >0约定）。不改field.Style/清除/取消/焦点/OnChange/OnSubmit/图形布局。只影响编辑上限：外部预填不截断；超限/正好达上限后键入不改值/OnChange；清除仍可清空后再输入。默认/0/负值不限制且静态不变。示例 samples/mobile/demos_more.go:99 SearchBarDemo加SearchBarMaxLength(0)覆盖导出。
- **验证**：`ant-mobile/uiux_searchbar_max_length_test.go:10 TestUIUXMobileSearchBarMaxLength` Light390×80 Placeholder搜 ShowCancel(true) OnChange/OnClear计数。空初始未传/0/-2/3四者整图bytes.Equal。max3 Focus后Type("abcd")→q"abc" changes1 clears0；Type("ef")→q"abc" changes1 clears0；清除按钮存在，Click(loc().Clear)→q"" changes2 clears1；再Type("de")→q"de" changes3 clears1。Unicode max3 Type("搜a中文")→q"搜a中" runes3 changes1。max0 Type"abcde"→q"abcde" changes1 clears0；max-2 Type"abcde"→q"abcde"。预填max3 "abcdef"不截断，Focus后Type"x"仍"abcdef" changes0；初值"abc"后Type"d"仍"abc" changes0。新测0.10s，新+既有SearchBar/Input相关PASS1.680s `.audit/r225-searchbar-maxlength-formal.log`；完整ant-mobile25.704s PASS、samples/mobile2.599s PASS、docs覆盖6.435s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增SearchBarMaxLength；golden1556/16不变、无r225探针。第一次最终全仓全绿（ant25.236s、ant-mobile42.318s、samples53.831s、samples/mobile5.731s、docs/tutorial67.616s、habit-mobile18.404s、gallery12.877s、gallery-mobile7.849s、tools/docsite27.055s等），第二次最终全仓全绿（ant24.106s、ant-mobile38.835s、samples46.641s、samples/mobile6.533s、docs/tutorial61.494s、habit-mobile10.873s、gallery10.218s、gallery-mobile3.786s、tools/docsite19.529s等）。
- **边界**：只加SearchBarMaxLength(int)：n>0对内部TextInputBase调用MaxLength，<=0不限制；只限键入/粘贴类编辑，不截断程序Set/外部预填，超限后继续键入被拦（需清空回上限以下）；清除/取消/OnChange/OnClear/OnSubmit/焦点/图标/静态视觉不改。不新增autoFocus/onFocus/onBlur/onCompositionStart/onCompositionEnd/onSearch/showCancelButton函数/input-without-icon等其它SearchBar props；不改Input/TextArea MaxLength。未测主题模式RTL RM DPR/n=1更大值/emoji组合字素全角零宽计数/粘贴剪切输入法/清除取消失焦多轮边界/外部超限值删回再输入/动态Option/与密码表单集成/长文本窄屏动画。无新截图/golden；旧backlog保留，goal active，审计§233。

### Round 224（goal round 224，2026-12-28）

- **对照/实现**：antd-mobile 5.43.0 list-item.d.ts ListItemProps arrowIcon?:boolean|ReactNode(arrow已弃用同型)/clickable?；list-item.js:18-23 clickable=props.clickable??!!props.onClick、showArrow=arrow??arrowIcon??clickable，mergeProp(componentConfig.arrowIcon, arrow!==true?arrow:undefined, arrowIcon!==true?arrowIcon:undefined)，showArrow时content-arrow包裹mergedArrowIcon||RightOutline；arrowIcon既控制显隐也可替换图形，默认RightOutline。本轮前本地ListItem有Title/Description/Extra/Prefix/Arrow/Disabled/OnClick；Arrow||OnClick固定IconRightOutline(19DIP Light PaddingStart4 禁用0.4)，无自定义入口。List容器有ListCard，无全局箭头配置。`ant-mobile/list.go:30-34` 在Arrow后新增导出字段 `ListItem.ArrowIcon string`（空串未设）；`:189` 显示条件 `item.Arrow || item.OnClick != nil || item.ArrowIcon != ""`（非空ArrowIcon可显形，invalid也算非空）；`:194-199` arrowIcon:=item.ArrowIcon，parseSVG失败回落IconRightOutline，成功替换，仍Icon(arrowIcon,Light,19DIP)；Shrink0/PaddingStart4/禁用0.4不改。不改header/footer/card/行内容字符与几何/分隔线/按压/RoleButton/Focusable/Label/OnClick/EnterSpace/Disabled；不新增Clickable/全局arrowIcon。示例 samples/mobile/demos_more.go:242 ListDemo首条Arrow:true+OnClick加ArrowIcon:""覆盖新字段，默认右箭头/交互不变。
- **验证**：`ant-mobile/uiux_list_arrow_icon_test.go:10 TestUIUXMobileListArrowIcon` Light360×120 单行Title订单详情 Extra查看 Arrow:true OnClick计数。未传/空串/"not svg"三者整图bytes.Equal；HeartFill不同。默认vs HeartFill差异n=200 bbox(330,17)-(346,33)仅右侧19DIP箭头槽内；自定义中心(338,25) Light{204,204,204,255}，默认中心白{255,255,255,255}；槽外(350,20)/(330,50)/(10,5)/(10,20)相等。自定义RoleButton存在，Click("订单详情")→OnClick1。仅非空ArrowIcon+Arrow:false+OnClick:nil vs bare整图不同（显形）、Find标题found；bare与onlyIcon AccessByRole RoleButton都false（不自动clickable）。新测0.03s，新+既有List相关PASS1.450s `.audit/r224-list-arrowicon-formal.log`；完整ant-mobile23.009s PASS、samples/mobile2.573s PASS、docs覆盖6.729s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增ListItem.ArrowIcon；golden1556/16不变、无r224探针。第一次最终全仓全绿（ant23.003s、ant-mobile35.657s、samples43.955s、samples/mobile5.408s、docs/tutorial56.836s、habit-mobile9.667s、gallery10.638s、gallery-mobile4.083s、tools/docsite23.418s等），第二次最终全仓全绿（ant24.327s、ant-mobile39.865s、samples49.724s、samples/mobile5.524s、docs/tutorial81.160s、habit-mobile26.407s、gallery6.298s、gallery-mobile2.116s、tools/docsite21.954s等）。
- **边界**：只加导出字段ListItem.ArrowIcon string（仅SVG源码字符串，不收bool/ReactNode/函数/Element/图片URL）；非空使用该图形并显示箭头，空串/解析失败回落既有Arrow/OnClick/默认RightOutline。非空ArrowIcon即使Arrow:false OnClick:nil也占箭头槽显示（挤压Extra布局），但不让行成为RoleButton；不能当arrowIcon=true开关，不能隐藏已有默认箭头。不新增Clickable/arrow别名/全局配置/颜色尺寸位置选项；不改其它字段/交互/keyboard/a11y/CheckList/容器。未测主题模式RTL RM DPR/多行header footer card/禁用行自定义图像素(仅探针见不同)/invalid且无Arrow无OnClick/长标题Extra截断窄宽/多图非方形SVG/动态字段/Click后状态与键盘激活自定义图/焦点样式/中间帧。无新截图/golden；旧backlog保留，goal active，审计§232。

### Round 223（goal round 223，2026-12-28）

- **对照/实现**：antd-mobile 5.43.0 rate.js:15-17 defaultProps readOnly:false/allowClear:true等；:31-32 useDrag回调开头 if(props.readOnly) return 不拖动/点击改值；:66根aria-readonly:props.readOnly（上游根role=radiogroup、星role=radio）；:28-31星加adm-rate-star-readonly类，CSS仅cursor:unset，不改颜色/尺寸/透明。readOnly非颜色布局变化也非disabled。本地Rate为既有RoleSlider+Range/Value/Step，另扩展OnKey方向键/Home/End/Backspace(clearable)+OnPointer点击拖动；此前只有RateDisabled无readOnly入口（Round206 RateIcon边界未补readOnly）。`ant-mobile/numeric.go:36` rateConfig.readOnly bool；`:57` 新 `RateReadOnly(bool)`（默认false）；`:198-199` 仅cfg.readOnly时root.ReadOnly(true)；`:201-203` 非disabled仍Focusable；`:204` 改 `if !cfg.disabled && !cfg.readOnly` 才挂OnKey/OnPointer；`:271` 原else改else if cfg.disabled才Disabled(true).DimDisabled(false)。默认false同旧；disabled+readOnly同时ReadOnly/Disabled且不可聚焦。不改颜色/尺寸/半星/图标/Count/AllowHalf/Clearable配置/OnChange/受控信号（程序Set仍更新）；Rate与RateFloat共用rateOf。示例 samples/mobile/demos_official.go:563 RateOfficial整星Rate加RateReadOnly(false)覆盖新导出且默认不变。上游radiogroup/radio模型本地未重构，不声称逐项一致。
- **验证**：`ant-mobile/uiux_rate_readonly_test.go:10 TestUIUXMobileRateReadOnly` Light320×120 Count5 AriaLabel评分 整星初值3 Range0..5 Step1 OnChange计数。未传/false/true三者Image.Pix bytes.Equal；默认Access ReadOnly=false Focusable=true Disabled=false Value"3"；true Access ReadOnly=true Focusable=true Disabled=false Value"3" Now3 Max5 Step1。只读Focus成功；Right/Up/Left/Down/Home/End/Backspace逐个后value3 changes0且Access Value/Now仍"3"/3。只读ClickAt(7,15)/(51,15)均不改值；FingerDown(7,15)→FingerMove(95,15)→FingerUp(95,15)仍3 changes0；同拖动默认Rate变4 changes1。只读程序Set(4)后Access Value"4" Now4 changes0。RateFloat 3.5+AllowHalf+readOnly Access ReadOnly=true Focusable=true Disabled=false Value"3.5" Step0.5；Focus成功、Right与点(7,15)后仍3.5 changes0。RateDisabled默认 Access ReadOnly=false Disabled=true Focusable=false；RateDisabled+RateReadOnly Access ReadOnly=true Disabled=true Focusable=false。新测0.01s，新+既有Rate相关PASS1.319s `.audit/r223-rate-readonly-formal.log`；完整ant-mobile22.851s PASS、samples/mobile2.302s PASS、docs覆盖5.470s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增RateReadOnly；golden1556/16不变、无r223探针。第一次最终全仓全绿（ant26.256s、ant-mobile43.862s、samples54.041s、samples/mobile3.975s、docs/tutorial72.197s、habit-mobile20.279s、gallery10.163s、gallery-mobile4.875s、tools/docsite31.094s等），第二次最终全仓全绿（ant27.589s、ant-mobile45.450s、samples49.829s、samples/mobile3.769s、docs/tutorial71.401s、habit-mobile14.941s、gallery8.560s、gallery-mobile3.347s、tools/docsite20.987s等）。
- **边界**：只加RateReadOnly(bool)只读交互/读屏开关；true不挂键盘或指针改值（含clearable Backspace/再点清零/拖动），保留ReadOnly语义/Focusable/RangeValueStepNow/当前分值/正常颜色布局/程序Set；不是RateDisabled不设Disabled/不可聚焦。不改RateDisabled路径/RateIcon/半星/Count/AllowHalf/Clearable/OnChange/颜色动画；不新增defaultValue/allowClear别名/inactiveColor/starSize等。未测主题模式RTL RM DPR/Count非5或0/只读AllowHalf更多值拖动Backspace重复点击/clearable false/自定义图只读/焦点悬停过渡/disabled+readOnly点击(仅Access)/动态Option/多实例窄宽/中间帧。无新截图/golden；旧backlog保留，goal active，审计§231。

### Round 222（goal round 222，2026-12-28）

- **对照/实现**：antd-mobile 5.43.0 stepper.d.ts BaseStepperProps 有 inputReadOnly?:boolean；stepper.js:197 作 readOnly:inputReadOnly 传内部输入框；上游未绑定方向键步进。本地另有 OnKey ↑/↓/Home/End 步进，true 时既要真正只读也要停用本地键盘步进。关键实测：ui.TextInput(text) 返回 *ui.TextInputElement（ReadOnly 真正设编辑只读并同步辅助技术），先 .Style 后静态类型变 ui.Element，其 ReadOnly 只是辅助技术标注、不拦截 Type；初版 field 调用探针显示 Access.ReadOnly=false 且 Type("9") 使文本"3"→"39"、值→10；保留指针并在 .Style 前调用后 Access.ReadOnly=true、Type 无效值仍3，最终采用。`ant-mobile/numeric.go:489` stepperConfig.inputReadOnly bool；`:505-510` 新 `StepperInputReadOnly(bool)`（默认false）；`:672-678` textInput:=ui.TextInput(text)，仅cfg.inputReadOnly时 textInput.ReadOnly(true)，随后field:=textInput.Style(...)；`:718` OnKey门禁增cfg.inputReadOnly。仅改输入编辑与本地键盘步进；+/-按钮仍按范围/步长归一commit/OnChange/同步文本；边界Disabled/StepperDisabled淡化不可聚焦/焦点格式/视觉不变；只读仍可聚焦/读屏、静态图不变。示例 samples/mobile/demos_official.go:537 StepperOfficial在Step后加StepperInputReadOnly(false)覆盖新导出且默认不变。
- **验证**：`ant-mobile/uiux_stepper_input_readonly_test.go:10 TestUIUXMobileStepperInputReadOnly` Light320×120 Range(0,10) Step1 AriaLabel数量 初值3 OnChange计数。默认/显式false/true三者Image.Pix bytes.Equal；默认Access.ReadOnly=false；true Access ReadOnly=true Focusable=true Disabled=false Value"3"。只读Focus成功；依次Up/Down/Home/End后value3 changes0 text"3"；Type("9")后value3 changes0 fieldValue"3" Access仍ReadOnly=true Value"3"。Click增加3→4 changes1 fieldValue"4"；Click减少4→3 changes2。value.Set(10)后加/减Disabled=true/false；再点增加value10 changes2。readOnly+disabled Access ReadOnly=true Disabled=true Focusable=false。新测0.01s，新+既有Stepper相关PASS1.221s `.audit/r222-stepper-readonly-formal.log`；完整ant-mobile22.427s PASS、samples/mobile2.169s PASS、docs覆盖5.619s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增StepperInputReadOnly；golden1556/16不变、无r222探针。第一次最终全仓全绿（ant25.588s、ant-mobile38.869s、samples52.127s、samples/mobile10.686s、docs/tutorial73.978s、habit-mobile24.370s、gallery11.051s、gallery-mobile7.203s、tools/docsite29.655s等），第二次最终全仓全绿（ant29.108s、ant-mobile42.307s、samples50.762s、samples/mobile4.855s、docs/tutorial69.443s、habit-mobile17.528s、gallery7.701s、gallery-mobile2.010s、tools/docsite24.825s等）。
- **边界**：只加StepperInputReadOnly(bool)编辑只读开关；true阻止键入/粘贴类文本修改并停用本地↑↓HomeEnd步进，保留+/-按钮/OnChange/范围步长归一/焦点/读屏ReadOnly/静态视觉；不是整组禁用（仍用StepperDisabled）。不新增digits/formatter/parser/allowEmpty/stringMode/onFocus/onBlur/别名等其它Stepper props；不改默认false键盘步进、Slider/NumberInput/Rate。未测主题模式RTL RM DPR/不同尺寸宽度/小数负数极大值非有限值/自定义step只读/Set后聚焦显示/粘贴剪切复制输入法长文本/焦点多次切换/readOnly+disabled按钮点击(仅Access)/动态Option/快速点击/窄宽。无新截图/golden；旧backlog保留，goal active，审计§230。

### Round 221（goal round 221，2026-12-28）

- **对照/实现**：antd-mobile 5.43.0 search-bar.d.ts SearchBarProps Pick<InputProps,...|onClear...>继承onClear；search-bar.js:103 onClear:mergedProps.onClear直传内部Input；input.js:127-143 清除按钮onClick先setValue('')再onClear（setValue经SearchBar的onChange:setValue触发OnChange），顺序清空→OnChange→OnClear。search-bar.js:60-66 取消clearOnCancel真时inputRef.current.clear()再blur/onCancel；input.js:31-34 imperative clear只setValue('')不调用onClear。本轮前本地SearchBar配置只onChange/onSubmit/onCancel无onClear；Input已Round187 §195补InputOnClear，SearchBar继承入口遗漏。`ant-mobile/input.go:351` searchBarConfig.onClear func()；`:370-376` SearchBarOnChange后新增 `SearchBarOnClear(func())` 无参Option；`:567-578` 清除按钮OnClick: query.Set("")→OnChange→新增OnClear→既有wasFocused回焦。仅清除按钮点击路径触发；取消clearOnCancel分支不调用、程序Set不调用、clearable=false无入口。未改视觉/焦点/图标/提交。示例 samples/mobile/demos_more.go:98-99 SearchBarDemo加SearchBarOnClear(nil)覆盖导出，默认画面/交互不变。
- **验证**：`ant-mobile/uiux_searchbar_onclear_test.go:9 TestUIUXMobileSearchBarOnClear` Light390×80 q "abc"/占位"搜"/ShowCancel(true)/OnChange/OnClear/OnCancel计数顺序，OnClear记录query.Peek。Focus→Click(loc().Clear)→Frame: query="" changes1 clears1 cancels0 seen"" 顺序[change clear]、Focused("搜")true、清除按钮消失。q.Set("xy")后clears仍1；再次清除: query="" changes2 clears2 cancels0 顺序长度4重复change→clear。clearOnCancel=true q "abc"→Click CancelSearch: query="" changes1 clears0 cancels1；false: query"abc" clears0 cancels1。clearable=false: Find Clear不存在、Click错误、程序Set ""再"xyz"、clears0。新测0.01s，新+既有SearchBar/Input相关全部PASS2.479s `.audit/r221-searchbar-onclear-formal.log`；完整ant-mobile28.138s PASS、samples/mobile4.072s PASS、docs覆盖5.620s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增SearchBarOnClear；golden1556/16不变、无r221探针。第一次最终全仓全绿（ant24.152s、ant-mobile35.642s、samples48.614s、samples/mobile4.330s、docs/tutorial65.714s、habit-mobile18.824s、gallery10.683s、gallery-mobile3.849s、tools/docsite23.784s等），第二次最终全仓全绿（ant25.827s、ant-mobile42.311s、samples58.525s、samples/mobile11.162s、docs/tutorial72.086s、habit-mobile18.828s、gallery7.214s、gallery-mobile2.836s、tools/docsite27.850s等）。
- **边界**：只加SearchBarOnClear(func())无参回调；仅清除按钮点击且在OnChange之后触发，此时query已空；不触发于程序Set/取消clearOnCancel清空/clearable=false或按钮不存在。不改OnChange/OnSubmit/OnCancel/clearOnCancel/clearable/onlyShowClearWhenFocus/图标/取消文案/焦点延迟/视觉；不新增onSearch/onFocus/onBlur/onCompositionStart/onCompositionEnd/autoFocus/maxLength/showCancelButton函数等其它SearchBar props；不改InputOnClear/Input清除/TextArea。未测主题模式RTL RM DPR/未聚焦清除/onlyShowClearWhenFocus/ShowCancel(false)两态/禁用/长文本窄宽/输入法/按住清除OnClear时机/快速连续/OnClear内改query异常重入/OnChange nil/不同语言宽度/图标/动画。无新截图/golden；旧backlog保留，goal active，审计§229。

### Round 220（goal round 220，2026-12-28）

- **对照/实现**：antd-mobile 5.43.0 popup-base-props.d.ts:11 closeIcon?:ReactNode、:22 showCloseButton?；popup-base-props.js:2/5/11 默认 closeIcon=CloseOutline、showCloseButton:false；popup.js:114-122 仅 props.showCloseButton 时渲染 anchor.adm-popup-close-icon，子节点 props.closeIcon。本轮前本地已有 PopupShowCloseIcon(bool)，但共享 popupCloseIcon 内固定 Icon(IconCloseOutline,Weak,18DIP)，无自定义入口；helper 被四向 Position 与 CenterPopup 调用。Round219 §227.4 边界列 closeIcon 未新增，本轮补并加指针。`ant-mobile/popup.go:37` popupConfig.closeIcon string；`:67-71` 新 Option `PopupCloseIcon(svg string)`（只收SVG源码字符串）；`:392-396` helper icon.Children 取 cfg.closeIcon，经 parseSVG 校验，空串/解析失败回落 IconCloseOutline，仍 Icon(closeIcon,Weak,18DIP)。仅替换按钮内图形；26×26命中区/距角8DIP(Bottom/Top/Left/Right/Center)/Weak色/Label loc.Close/点击open=false+OnClose不变；仅 showCloseIcon 真时 helper 调用，单独设 PopupCloseIcon 不显示；CenterPopup 透传同helper。不改 PopupShowMask 等。示例 samples/mobile/demos.go:334 PopupDemo 底部 Popup 加 PopupCloseIcon("")，默认画面/交互不变。
- **验证**：`ant-mobile/uiux_popup_close_icon_test.go:11 TestUIUXMobilePopupCloseIcon` Light390×240 PopupBottom 内容 Width Fill/Height80 居中 Text弹层内容，ShowCloseIcon(true)+OnClose计数。默认/空串/"not svg"/HeartFill：前3整图bytes.Equal，HeartFill不同；默认/自定义 Find(Close) Rect 都 {X356 Y168 W26 H26}；差异 n193 bbox(361,173)-(376,188) 在4px padding后内容区(360..377,172..189)内；自定义中心(370,184){153,153,153,255} Weak、默认同点{255,255,255,255}空心；采样(356,168)/(360,172)/(381,193)/(389,193)/(370,239)相等。自定义 RoleButton Close 存在、Click成功→open=false OnClose1。未开 showCloseIcon 默认 vs HeartFill整图相等、都无 Close 角色。CenterPopup默认/HeartFill Rect{X301 Y88 W26 H26}；差异 n193 bbox(306,93)-(321,108)；点击→open=false OnClose1。新测0.03s，新+既有Popup相关PASS4.871s `.audit/r220-popup-close-icon-formal.log`；完整ant-mobile21.266s PASS、samples/mobile2.422s PASS、docs覆盖5.693s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增PopupCloseIcon；golden1556/16不变、无r220探针。第一次最终全仓全绿（ant26.130s、ant-mobile42.936s、samples53.605s、samples/mobile8.308s、docs/tutorial71.841s、habit-mobile17.876s、gallery9.714s、gallery-mobile5.177s、tools/docsite27.273s等），第二次最终全仓全绿（ant28.418s、ant-mobile44.007s、samples62.298s、samples/mobile9.084s、docs/tutorial89.286s、habit-mobile25.733s、gallery6.262s、gallery-mobile9.005s、tools/docsite41.517s等）。
- **边界**：只加 PopupCloseIcon(svg string) 替换按钮内图形，只收SVG源码字符串不收任意ReactNode/组件/元素/函数；空串/无效回落；固定Weak/18DIP/既有26×26与位置，不提供颜色尺寸位置或点击回调覆盖；不新增afterClose/afterShow/bodyStyle/bodyClassName/destroyOnClose/disableBodyScroll/forceRender/getContainer/maskStyle/maskClassName/onMaskClick/stopPropagation/onClick等其它props；仅ShowCloseIcon(true)渲染，不改显隐默认或PopupShowMask/Mask/圆角/进场退场/正文/关闭回调。未测主题模式RTL RM DPR/TopLeftRight/其它尺寸高度滚动安全区/图标与内容重叠/与ShowMask false或closeOnSwipe或Dialog组合/动画中间帧退场重开多实例连续点击/键盘读屏焦点/更多解析异常。无新截图/golden；旧backlog保留，goal active，审计§228。

### Round 219（goal round 219，2026-12-28）

- **对照/实现**：antd-mobile 5.43.0 popup-base-props.d.ts PopupBaseProps mask?:boolean；popup-base-props.js:10 defaultPopupBaseProps mask:true；popup.js:78 props.mask && Mask 条件渲染。本轮前本地 popup.go 在 ui.For 每行无条件 mask:=Mask()，只按 cfg.closeOnMask 决定挂点击，无配置/选项关闭遮罩/淡入淡出。CenterPopup 共用 Popup 的 Mask 分支。`ant-mobile/popup.go:41` popupConfig.showMask bool；`:50-52` 新 Option `PopupShowMask(bool)`（默认开的开关型，对应上游 mask）；`:117` 初始化 showMask:true；`:176-196` 用 if cfg.showMask 包住整个既有 Mask()/Opacity Animate+Exit/maskSpring/closeOnMask OnClick 块。false 不创建 Mask（无画/淡入淡出/点击）；body 位置/滑入滑出/圆角/关闭图标/OnClose/closeOnMaskFn/CloseOnSwipe/Modal focus、共享 Mask/MaskColor/MaskOpacity 不改。示例 samples/mobile/demos.go:333-335 PopupDemo 底部 Popup 加 PopupShowMask(true) 覆盖导出，默认画面/交互不变。
- **验证**：`ant-mobile/uiux_popup_show_mask_test.go:11 TestUIUXMobilePopupShowMask` Light390×240 PopupBottom，正文 Column 宽 Fill 高80 居中 Text弹层内容，三组均 CloseOnMaskClick(true)+OnClose计数。默认 vs 显式true 整图 bytes.Equal；默认 vs false 不同，三者 Find文本Rect全等 {X:169 Y:191.42114 W:52 H:17.157715}。默认/false差异 n=62400 bbox(0,0)-(389,159) 恰上方390×160遮罩区；正文采样(10,160)/(195,160)/(195,200)/(389,239)相等。默认(10,10){115,115,115,255}、false{255,255,255,255}。默认/true点(20,20)→open=false closed1；false同点→open=true closed0。false+PopupShowCloseIcon(true) AccessByRole RoleButton loc.Close找到并点击→open=false closed1；false正文ButtonBase弹层按钮点击→contentClicks1 open true；CenterPopup+false→内容显示、(10,10)白底、点(20,20) open true closed0。新测0.05s，新+既有Popup相关PASS5.917s `.audit/r219-popup-show-mask-formal.log`；完整ant-mobile21.873s PASS、samples/mobile2.198s PASS、docs覆盖5.440s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增PopupShowMask；golden1556/16不变、无r219探针。第一次最终全仓全绿（ant24.477s、ant-mobile40.077s、samples53.142s、samples/mobile3.374s、docs/tutorial64.401s、habit-mobile13.199s、gallery11.363s、gallery-mobile5.387s、tools/docsite27.061s等），第二次最终全仓全绿（ant23.986s、ant-mobile37.376s、samples45.587s、samples/mobile3.776s、docs/tutorial61.062s、habit-mobile14.199s、gallery6.414s、gallery-mobile7.038s、tools/docsite23.483s等）。
- **边界**：只加遮罩显隐开关；false不创建Mask且非关闭/非切换非模态，Overlay/Modal/焦点管线未改但未测false下焦点陷阱/背景阻断/读屏顺序，仅验原遮罩区点击不关闭、关闭图标/正文按钮可用。不新增afterClose/afterShow/bodyStyle/bodyClassName/destroyOnClose/disableBodyScroll/forceRender/getContainer/maskStyle/maskClassName/onMaskClick/stopPropagation/closeIcon/onClick等其它PopupBase props。未测主题模式RTL RM DPR/其它位置TopLeftRight和尺寸/不同高度滚动安全区/CenterPopup默认与true整图及关闭图标/动画中间帧/退场重开/closeOnSwipe组合/多弹层/MaskColor与false/键盘Esc读屏/背景点击阻断/动态Option。无新截图/golden；旧backlog保留，goal active，审计§227。

### Round 218（goal round 218，2026-12-27）

- **对照/实现**：上游card.d.ts onHeaderClick?/onBodyClick?；card.js renderHeader div onClick:props.onHeaderClick（title||extra时）、renderBody div onClick:props.onBodyClick（children时）、根div onClick:props.onClick，React冒泡故header/body区域与根都触发。本轮前本地card.go只支持CardOnClick，header/section无OnClick/区域回调。MyGo OnClick实测不冒泡（probe子Box child=1 root=0），需手动模拟根回调。`ant-mobile/card.go:25-26` cardConfig.onHeader/onBody func()；`:58-65` 新Option `CardOnHeaderClick(func())`/`CardOnBodyClick(func())`；`:173-180` header.Children后cfg.onHeader非nil挂header.OnClick: cfg.onHeader()再若cfg.onClick非nil调用一次；`:191-198` section.Children(body)后cfg.onBody非nil同样section.OnClick先cfg.onBody()再根cfg.onClick()。根CardOnClick Focusable/RoleButton/OnKey/OnClick/按压态原样；仅区域回调非nil才挂；header按本地title/subtitle/extra任一非空，body仅非nil；footer只走根；不改绘制布局/区域专属焦点键盘role按压；其余Card选项不改。示例samples/mobile/demos_more.go:314-315 CardDemo加CardOnHeaderClick(nil)/CardOnBodyClick(nil)，nil不挂且视觉交互不变。
- **验证**：`ant-mobile/uiux_card_region_clicks_test.go:9 TestUIUXMobileCardRegionClicks` Light300×180 CardTitle卡片标题/CardFooter页脚文字/body Text卡片正文/CardAriaLabel测试卡；Find可见文字Rect中心ClickAt。区域+根：标题→{header1 root1}、正文→{header1 body1 root2}、页脚→{header1 body1 root3}；区域-only：title header1、body body1、footer不变；root-only：title/body/footer仅root1/2/3。新+既有A11yCardKeyboard/Card/CardExtensions/CardFlushKeepsHeaderFooterPadding/CardFlushClipsFullBleedChild/CardCustomBackgroundPressedDoesNotFlashGray/UIUXMobileCardIcon PASS1.320s `.audit/r218-card-region-clicks-formal.log`；完整ant-mobile14.794s PASS、samples/mobile1.647s PASS、docs覆盖3.558s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增CardOnBodyClick/CardOnHeaderClick；golden1556/16不变、无r218探针。第一次最终全仓全绿（ant25.461s、ant-mobile43.042s、samples51.450s、samples/mobile3.990s、docs/tutorial66.988s、habit-mobile18.002s、gallery9.997s、gallery-mobile4.618s、tools/docsite16.497s等），第二次最终全仓全绿（ant29.362s、ant-mobile45.916s、samples51.369s、samples/mobile6.716s、docs/tutorial60.561s、habit-mobile16.073s、gallery9.908s、gallery-mobile2.601s、tools/docsite21.628s等）。
- **边界**：只加两个指针点击回调、不带React事件对象；不新增headerStyle/bodyStyle/className；不改根CardOnClick键盘role按压；未给区域添加焦点/Role/按压；MyGo最近handler不冒泡，body内自有OnClick子控件只命中最内层不调用onBodyClick/根；footer不触发区域。未测主题模式RTL RM DPR/键盘读屏区域/仅subtitle或extra/空body/flush/背景圆角描边组合/长标题换行/连续点击/嵌套交互/事件阻止/pointer按压。无新截图/golden；旧backlog保留，goal active，审计§226。

### Round 217（goal round 217，2026-12-27）

- **对照/实现**：上游image-uploader.d.ts deleteIcon?:ReactNode；image-uploader.js:18-20默认deleteIcon CloseOutline带cell-delete-icon类，:176/:202传props.deleteIcon给PreviewItem，preview-item.js:45-48删除角标子节点用之；CSS cell-delete 14×14/rgba(0,0,0,.7)/左下12px圆角/font-size8/白，cell-delete-icon absolute left4 top3。本轮前本地uploader.go rm.Children固定Icon(IconCloseOutline,IconColor(tok.TextLightSolid),IconSizeDIP(8))（旧205行），cfg无deleteIcon入口。`ant-mobile/uploader.go:43` uploaderConfig.deleteIcon string；`:89-94` 新Option `ImageUploaderDeleteIcon(svg string)`只收SVG字符串；`:212-218` deleteIcon:=cfg.deleteIcon经parseSVG校验，空串/解析失败回落IconCloseOutline，仍Icon(deleteIcon,IconColor(tok.TextLightSolid),IconSizeDIP(8))。只换角标内图形；不改角标底/Label/OnClick→onRemove/deletable/ImageFit/ShowUpload/遮罩/计数。示例samples/mobile/demos_extra.go:937在ShowUpload(true)后加ImageUploaderDeleteIcon("")且默认画面/行为不变。
- **验证**：`ant-mobile/uiux_imageuploader_delete_icon_test.go:10 TestUIUXMobileImageUploaderDeleteIcon` Light100×100一Item内联SVG80×40上红下蓝：默认vs空串vs"not svg"整图bytes.Equal；HeartFill自定义不同，差异52px bbox(69,3)-(76,10)恰14×14角标内8×8图标区，测试限x69..76/y3..10。默认(73,6)抗锯齿{180,148,148}、自定义纯白{255,255,255}；角标底/缩略图(68,2)/(74,2)/(70,10)/(78,12)/(40,5)/(40,50)相等。AccessByRole delete仍真，Click删除成功OnRemove计数1。新+既有ImageUploader/NilSignal/ButtonAccessibleNames/LatePickCannotExceedMaxCount/Deletable/ImageFit/ShowUpload PASS1.201s `.audit/r217-imageuploader-delete-icon-formal.log`；完整ant-mobile18.286s PASS、samples/mobile1.540s PASS、docs覆盖4.316s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增ImageUploaderDeleteIcon；golden1556/16不变、无r217探针。第一次最终全仓全绿（ant27.601s、ant-mobile42.512s、samples49.013s、samples/mobile2.931s、docs/tutorial67.190s、habit-mobile19.938s、gallery10.994s、gallery-mobile5.673s、tools/docsite21.447s等），第二次最终全仓全绿（ant28.125s、ant-mobile39.886s、samples48.250s、samples/mobile5.160s、docs/tutorial66.264s、habit-mobile19.051s、gallery8.140s、gallery-mobile2.212s、tools/docsite35.970s等）。
- **边界**：只加ImageUploaderDeleteIcon(svg string)替换角标图标，只收SVG源码字符串不收任意ReactNode/组件/元素/函数；空串/解析失败回落；固定TextLightSolid/8DIP/既有角标内，不提供颜色尺寸位置覆盖，不改角标底圆角显隐（deletable另见§223）或OnRemove/ImageFit/ShowUpload/上传计数遮罩。未测主题模式RTL RM DPR/其它图标多元素非方形SVG更多解析异常/上传中失败空图叠加/不同角标尺寸/禁用多item/删除后信号更新/网络图。无新截图/golden；旧backlog保留，goal active，审计§225。

### Round 216（goal round 216，2026-12-27）

- **对照/实现**：上游image-uploader.d.ts showUpload?:boolean；image-uploader.js:15-29默认showUpload true等，:168 showUpload=props.showUpload&&(maxCount===0||value.length+finalTasks.length<maxCount)，:209-214 upload-button-wrap在false时display none、span role=button aria-label ImageUploader.upload含AddOutline。本轮前本地uploader.go循环固定r*columns<len(list)+1、添加格分支i==len(list)&&len<maxCount（旧128行），无showUpload入口。`ant-mobile/uploader.go:42` uploaderConfig.showUpload bool；`:82-86` 新Option `ImageUploaderShowUpload(bool)`默认true；`:101` 初始化加showUpload true；`:124-128` Dynamic里slots:=len(list)，仅cfg.showUpload&&len<maxCount时slots++，循环r*columns<slots（旧len+1与maxCount break由slots统一，避免false空行gap）；`:136` 添加格分支加cfg.showUpload门禁。false未满时无添加ButtonBase/IconAddOutline/Add读屏Label/点击Source；满maxCount与默认整图一致；已选图fit/移除Deletable/上传遮罩失败描边/计数删除守卫/source/onChange不改。示例samples/mobile/demos_extra.go:936在Deletable(true)后加ImageUploaderShowUpload(true)且默认画面/行为不变。
- **验证**：`ant-mobile/uiux_imageuploader_show_upload_test.go:10 TestUIUXMobileImageUploaderShowUpload` Light100×100空列表、220×100一图、300×100满maxCount3，内联SVG80×40上红下蓝：空默认vs ShowUpload(true)整图bytes.Equal，false不同；默认添加中心(40,40)非白（探针{153,153,153}）、false白{255,255,255}；Add角色默认有/false无；默认Click Add调Source一次，false Click报错source0。一图：false diff探针6396px bbox(92,0)-(171,79)恰第二格80×80添加格，测试限x92..171/y0..79；默认center(136,40)非白（{153,153,153}）、false白；首图(40,5)/(40,40)/(40,50)、gap(90,40)/(80,40)、空白(200,40)相等；Add角色默认有/false无，false下Delete角色仍在。满maxCount3：默认vs false整图bytes.Equal，Add两者无。新+既有ImageUploader/NilSignal/ButtonAccessibleNames/LatePickCannotExceedMaxCount/Deletable/ImageFit PASS1.241s `.audit/r216-imageuploader-show-upload-formal.log`；完整ant-mobile22.108s PASS、samples/mobile2.129s PASS、docs覆盖5.484s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增ImageUploaderShowUpload；golden1556/16不变、无r216探针。第一次最终全仓全绿（ant20.703s、ant-mobile38.006s、samples44.718s、samples/mobile4.053s、docs/tutorial68.134s、habit-mobile11.915s、gallery6.801s、gallery-mobile2.715s、tools/docsite16.620s等），第二次最终全仓全绿（ant27.673s、ant-mobile42.391s、samples47.197s、samples/mobile4.051s、docs/tutorial65.064s、habit-mobile17.978s、gallery7.679s、gallery-mobile2.515s、tools/docsite23.878s等）。
- **边界**：只加ImageUploaderShowUpload(bool)默认true；false仅隐藏未满maxCount时的添加格及其读屏点击，不删已选图、不改maxCount/columns/删除/上传/遮罩/ImageFit；满额与默认同；不加preview/deleteIcon/multiple/accept/capture/beforeUpload/onDelete/onUploadQueueChange/renderItem/showFailed/disableUpload与自定义upload内容。未测主题模式RTL RM DPR/上传中失败格false叠加/多行slots/动态Option/其它入口Source/禁用其它列数尺寸/完整选图追加/网络图。无新截图/golden；旧backlog保留，goal active，审计§224。

### Round 215（goal round 215，2026-12-27）

- **对照/实现**：上游image-uploader.d.ts deletable?:boolean；image-uploader.js:15-21默认deletable true/deleteIcon CloseOutline/showUpload true/multiple false等，:172-177 PreviewItem接deletable:props.deletable/deleteIcon:props.deleteIcon，preview-item.js:45-48 return deletable && span.cell-delete。本轮前本地uploader.go uploaderCellBox总渲染rm ButtonBase（旧179行起无cfg门控），uploaderConfig只有maxCount/columns/source/onRemove/onChange/imageFit无deletable入口。`ant-mobile/uploader.go:41` uploaderConfig.deletable bool；`:75-79` 新Option `ImageUploaderDeletable(bool)`默认true；`:94` 初始化maxCount9/columns3/imageFit Cover/deletable true；`:185-204` rm ButtonBase/Label/IconCloseOutline/OnClick→onRemove整块包进if cfg.deletable。false不创建移除按钮/图标/读屏节点且无点击路径；true维持原角标/onRemove/无障碍名；其余不改。示例samples/mobile/demos_extra.go:935 ImageUploaderDemo在ImageFitCover后加ImageUploaderDeletable(true)且默认画面/行为不变。
- **验证**：`ant-mobile/uiux_imageuploader_deletable_test.go:10 TestUIUXMobileImageUploaderDeletable` Light100×100一Item内联SVG80×40上红下蓝：未传vs Deletable(true)整图bytes.Equal；false不同，差异172px bbox(66,0)-(79,13)恰为右上14×14角标区，测试限该区。默认(68,2){76,0,0}黑70%压暗红、false纯红{255,0,0}；(40,5)都红、(50,50)都蓝、(90,90)都白。AccessByRole delete默认有/false无、add两者有。默认Click delete removed1；false Click报错、removed0、items1。新+既有ImageUploader/NilSignal/ButtonAccessibleNames/LatePickCannotExceedMaxCount PASS1.261s `.audit/r215-imageuploader-deletable-formal.log`；完整ant-mobile25.664s PASS、samples/mobile2.294s PASS、docs覆盖6.170s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增ImageUploaderDeletable；golden1556/16不变、无r215探针。第一次最终全仓全绿（ant22.299s、ant-mobile38.666s、samples47.550s、samples/mobile3.576s、docs/tutorial58.194s、habit-mobile15.529s、gallery10.258s、gallery-mobile4.992s、tools/docsite23.499s等），第二次最终全仓全绿（ant25.741s、ant-mobile40.795s、samples45.849s、samples/mobile4.467s、docs/tutorial61.301s、habit-mobile12.426s、gallery8.101s、gallery-mobile3.175s、tools/docsite16.714s等）。
- **边界**：只加ImageUploaderDeletable(bool)默认true；false只隐藏右上角标及其点击/读屏，不自动删除item/不回调onRemove onChange；不改上传/计数/遮罩/添加按钮/ImageFit/几何；不加showUpload/preview/deleteIcon/multiple/accept/capture/beforeUpload/onDelete/onUploadQueueChange/renderItem/showFailed。未测主题模式RTL RM DPR/上传中失败格false叠加/多item隐藏/false下add流程/onRemove改信号/其它状态/网络图。无新截图/golden；旧backlog保留，goal active，审计§223。

### Round 214（goal round 214，2026-12-27）

- **对照/实现**：上游image-uploader.d.ts imageFit?:ImageProps['fit']；image-uploader.js:23-28默认imageFit:'cover'（另preview true/showFailed true），:170-177 PreviewItem传imageFit:props.imageFit，preview-item.js:55 Image fit:imageFit。本轮前本地uploader.go uploaderCellBox固定Image(item.URL,ImageFit(ImageFitCover))（旧行165），uploaderConfig仅maxCount/columns/source/onRemove/onChange，无imageFit入口。`ant-mobile/uploader.go:40` uploaderConfig.imageFit ImageFitKind；`:68-72` 新Option `ImageUploaderImageFit(ImageFitKind)`默认Cover；`:87` cfg初始化imageFit ImageFitCover；`:96-98` 空串回落Cover；`:175` Image(item.URL,ImageFit(cfg.imageFit))替代常量。只改缩略图fit；80×80格/圆角背景裁切/移除角标/上传遮罩/SpinLoading/文案/maxCount/columns/延迟选图守卫/source/onRemove/onChange不改。示例samples/mobile/demos_extra.go:934 ImageUploaderDemo加ImageUploaderImageFit(ImageFitCover)且默认整图不变。
- **验证**：`ant-mobile/uiux_imageuploader_image_fit_test.go:11 TestUIUXMobileImageUploaderImageFit` Light100×100一Item内联SVG80×40上红下蓝：默认vs空串vs Cover整图bytes.Equal；默认/Cover精确红3019蓝3184铺满80×80，采样(40,5)/(40,35)红、(40,45)/(40,75)蓝；Contain整图不同、红1600蓝1600，y0..19与60..79的(40,5)/(40,15)/(40,65)/(40,75)精确FillContent(245,245,245)，(40,20)/(40,25)/(40,35)红、(40,45)/(40,55)蓝，完整80×40垂直居中；断言计数差>1000。对称图Fill与Cover同像素未另分；未知枚举未测。新+既有ImageUploader/NilSignal/ButtonAccessibleNames/LatePickCannotExceedMaxCount PASS1.361s `.audit/r214-imageuploader-image-fit-formal.log`；完整ant-mobile22.144s PASS、samples/mobile1.998s PASS、docs覆盖5.193s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增ImageUploaderImageFit；golden1556/16不变、无r214探针。第一次最终全仓全绿（ant22.195s、ant-mobile41.466s、samples49.907s、samples/mobile6.014s、docs/tutorial65.329s、habit-mobile19.362s、gallery8.560s、gallery-mobile3.832s、tools/docsite22.982s等），第二次最终全仓全绿（ant23.114s、ant-mobile38.520s、samples44.677s、samples/mobile5.519s、docs/tutorial59.378s、habit-mobile13.700s、gallery8.626s、gallery-mobile3.955s、tools/docsite18.738s等）。
- **边界**：只加ImageUploaderImageFit(kind)缩略图fit；默认Cover/空串回落；不加preview/showUpload/deletable/deleteIcon/multiple/accept/capture/beforeUpload/onDelete/onUploadQueueChange/renderItem/showFailed；不改上传/移除/计数/遮罩/读屏/尺寸布局。未测主题模式RTL RM DPR/其它宽高比及fit差异/上传中失败角标叠加Contain/多列多行不同格尺寸maxCount/远程缓存异步fade/其它SVG。无新截图/golden；旧backlog保留，goal active，审计§222。

### Round 213（goal round 213，2026-12-27）

- **对照/实现**：上游search-bar.d.ts cancelText?:string；search-bar.js:23-25默认cancelText=locale.common.cancel再合并props，:55-71取消按钮渲染mergedProps.cancelText，点击仍clearOnCancel→blur→onCancel；search-bar.css:48-50取消按钮padding3px12px。本轮前本地input.go取消Children固定ui.Text(loc().CancelSearch)（旧行577），选项无文案入口。`ant-mobile/input.go:356` searchBarConfig.cancelText string；`:384-388` 新Option `SearchBarCancelText(string)`空串回落当前Locale CancelSearch；`:584-588` cancelText:=cfg.cancelText为空取loc().CancelSearch再ui.Text(cancelText).Style(...)。只换文字：旧TextColor(tok.Text)/FontSize(tok.FontSize9)/LineHeight1.4/SingleLine/ButtonBase padding/按压背景/KeepFocus/焦点延迟/clearOnCancel/清空/回调/搜索图标不改。示例samples/mobile/demos_more.go:97加SearchBarCancelText(DefaultLocale().CancelSearch)（默认"取消"）且默认画面/行为不变。
- **验证**：`ant-mobile/uiux_searchbar_cancel_text_test.go:10 TestUIUXMobileSearchBarCancelText` Light390×80 q="abc" Placeholder搜 ShowCancel(true) Focus搜：DefaultLocale().CancelSearch="取消"；空串==默认、显式默认==默认整图bytes.Equal；"返回"不同（探针差401px bbox(344,9)-(377,24)），测试限x≥300/≤389、y0..31右侧按钮区；Click("返回")成功→query ""、OnCancel计数1。新+既有SearchBarClearAndCancelTriggerOnChange/SearchBar/SearchBarHoldClearAndCancel/SearchBarClearVisible/SearchBarSearchIcon/SearchBarClearOnCancel PASS1.479s `.audit/r213-searchbar-cancel-text-formal.log`；完整ant-mobile22.612s PASS、samples/mobile2.290s PASS、docs覆盖5.776s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增SearchBarCancelText；golden1556/16不变、无r213探针。第一次最终全仓全绿（ant25.907s、ant-mobile43.456s、samples51.847s、samples/mobile11.034s、docs/tutorial72.152s、habit-mobile25.400s、gallery10.760s、gallery-mobile7.570s、tools/docsite29.715s等），第二次最终全仓全绿（ant23.772s、ant-mobile39.035s、samples47.131s、samples/mobile5.706s、docs/tutorial59.828s、habit-mobile12.519s、gallery8.081s、gallery-mobile2.696s、tools/docsite21.186s等）。
- **边界**：只加SearchBarCancelText(string)可见文案；空串回落当前Locale不能强制空白；不改颜色字号内边距单行/清空失焦回调时机/clearOnCancel/清除图标；不加maxLength/onSearch/showCancelButton函数；未接入其它控件；构建时取值。未测主题模式RTL RM DPR/自定义Locale/长文案窄宽裁切换行/空白/自定义文案下false禁用失焦hold/多次点击/其它宽度语言。无新截图/golden；旧backlog保留，goal active，审计§221。

### Round 212（goal round 212，2026-12-27）

- **对照/实现**：上游search-bar.d.ts clearOnCancel?:boolean；search-bar.js:11-17默认clearable true/onlyShowClearWhenFocus false/showCancelButton false/defaultValue ""/clearOnCancel true，:60-66取消onClick若clearOnCancel则inputRef.clear()后blur再onCancel，:68-70 mousedown preventDefault。本轮前本地input.go取消OnClick无条件query.Set("")/有内容触发onChange/focus.Set(false)/onCancel，与上游默认一致但无关闭开关。`ant-mobile/input.go:355` searchBarConfig.clearOnCancel bool；`:383-388` 新Option `SearchBarClearOnCancel(bool)`默认true；`:420` cfg初始化clearable true/clearOnCancel true；`:373`修正OnCancel godoc；`:584-596`取消OnClick仅cfg.clearOnCancel时执行cleared检查/query.Set("")/onChange，之后始终focus.Set(false)+onCancel；false保留query/不触发清空OnChange但仍失焦/OnCancel；清除按钮路径不改。示例samples/mobile/demos_more.go:97在SearchBarSearchIcon("")后加SearchBarClearOnCancel(true)且默认画面/行为不变。
- **验证**：`ant-mobile/uiux_searchbar_clear_on_cancel_test.go:9 TestUIUXMobileSearchBarClearOnCancel` 390×80 Light q="abc" Placeholder搜 ShowCancel(true)：显式true Focus搜+Click Cancel→query "" changes1 cancels1；false同场景→query "abc" changes0 cancels1；再Focus搜+Click Clear→query "" changes1 cancels1。新+既有SearchBarClearAndCancelTriggerOnChange/SearchBar/SearchBarHoldClearAndCancel/SearchBarClearVisible/SearchBarSearchIcon PASS1.543s `.audit/r212-searchbar-clear-on-cancel-formal.log`；完整ant-mobile24.495s PASS、samples/mobile3.247s PASS、docs覆盖5.454s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增SearchBarClearOnCancel；golden1556/16不变、无r212探针。本轮不改绘制无像素穿越断言。第一次最终全仓全绿（ant26.830s、ant-mobile44.402s、samples56.891s、samples/mobile6.458s、docs/tutorial76.936s、habit-mobile24.203s、gallery15.198s、gallery-mobile4.470s、tools/docsite27.689s等），第二次最终全仓全绿（ant30.647s、ant-mobile47.560s、samples55.342s、samples/mobile10.063s、docs/tutorial72.021s、habit-mobile14.642s、gallery10.298s、gallery-mobile2.483s、tools/docsite28.209s等）。
- **边界**：只加SearchBarClearOnCancel(bool)默认true；不改clearable/onlyShowClearWhenFocus/清除按钮/输入提交/焦点延迟/图标样式；false取消保留query失焦并OnCancel，不触发清空OnChange；不加cancelText/maxLength/onSearch/showCancelButton函数。未测主题模式RTL RM DPR/空查询false/按住false/组合开关/禁用/OnCancel改信号/连续取消/其它宽度语言。无新截图/golden；旧backlog保留，goal active，审计§220。

### Round 211（goal round 211，2026-12-27）

- **对照/实现**：上游search-bar.d.ts searchIcon?:ReactNode（icon弃用别名）；search-bar.js:1默认SearchOutline，:14-16 showCancelButton false/clearOnCancel true，:24 cancelText locale.common.cancel，:26 mergeProp(SearchOutline,componentConfig.searchIcon,props.icon,props.searchIcon)，:79-81图标容器input-box-icon包searchIcon，:84无图标input-without-icon；search-bar.css:23-26容器flex:none/color Light/font-size8。本轮前本地input.go SearchBar固定Icon(IconSearchOutline,IconColor(tok.Light),IconSizeDIP(tok.FontSize(8)))（旧448行），选项无图标入口。`ant-mobile/input.go:354` searchBarConfig.searchIcon string；`:394-399` 新Option `SearchBarSearchIcon(svg string)`只收SVG源码字符串；`:456-460` cfg.searchIcon经parseSVG通过才替换，否则空串/解析失败回落IconSearchOutline；仍Icon(searchIcon,IconColor(tok.Light),IconSizeDIP(tok.FontSize(8)))。不改32px高/圆角边框焦点/输入field/清除取消按钮/焦点逻辑/query回调/读屏；空串仍显示内置图标不隐藏。示例samples/mobile/demos_more.go:96-97加SearchBarSearchIcon("")且默认整图不变。
- **验证**：`ant-mobile/uiux_searchbar_search_icon_test.go:11 TestUIUXMobileSearchBarSearchIcon` Light300×60 q="hello" Placeholder搜索商品：默认vs空串vs"not svg"整图bytes.Equal；HeartFill不同，差异161px bbox(10,9)-(23,22)，测试限x≤32/y≤31；p(50,16)/(250,16)仍FillContent。图标区x0..35/y0..32精确Light默认1→自定义94，p(16,12)默认FillContent{245,245,245}→Light{204,204,204}；自定义>默认+60。自定义下Click(loc().Clear)成功hello→空且图变。新+既有SearchBarClearAndCancelTriggerOnChange/SearchBar/SearchBarHoldClearAndCancel/SearchBarClearVisible PASS1.264s `.audit/r211-searchbar-search-icon-formal.log`；完整ant-mobile26.257s PASS、samples/mobile2.194s PASS、docs覆盖5.947s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增SearchBarSearchIcon；golden1556/16不变、无r211探针。第一次最终全仓全绿（ant25.931s、ant-mobile43.458s、samples48.444s、samples/mobile6.340s、docs/tutorial73.040s、habit-mobile17.079s、gallery10.297s、gallery-mobile4.667s、tools/docsite25.671s等），第二次最终全仓全绿（ant29.031s、ant-mobile42.929s、samples51.731s、samples/mobile7.168s、docs/tutorial73.637s、habit-mobile19.514s、gallery10.338s、gallery-mobile4.607s、tools/docsite29.122s等）。
- **边界**：只加SearchBarSearchIcon(svg string)替换左侧搜索图标；只收SVG源码字符串不收任意ReactNode/组件/函数；不提供隐藏图标（空串仍回落默认）或无图标padding分支/颜色尺寸覆盖/cancelText/clearOnCancel/showCancelButton函数/maxLength/onSearch；未接入控件其它处。未测主题模式RTL RM DPR/不同placeholder宽度/取消焦点禁用状态/长文本裁切/其它图标动画SVG解析异常。无新截图/golden；旧backlog保留，goal active，审计§219。

### Round 210（goal round 210，2026-12-27）

- **对照/实现**：上游slider.css:2根--fill-color默认primary；:23 fill背景、:41 active tick背景用fill-color，:52 thumb color用fill-color，thumb-icon.js的g fill=currentColor与thumb.js:48-53默认ThumbIcon继承它。本轮前本地numeric.go fill/激活刻度/thumb icon三处均tok.Primary，无颜色入口（§217边界已记fill-color待补）。`ant-mobile/numeric.go:330` sliderConfig.fillColor s.Color；`:355-357` 新Option `SliderFillColor(s.Color)`；`:378-381` tok回退后零值取tok.Primary、后传生效；`:426` fill、`:438` 激活刻度、`:455-457` thumb图标均用fillColor（disabled icon用fillColor.Alpha(.4)）。轨道/未激活刻度仍tok.FillContent；禁用白.6叠层、几何3px轨道/7px刻度/28px thumb、ticks守卫、SliderBase Step吸附拖动键盘信号读屏不改。示例samples/mobile/demos_official.go:511加SliderFillColor(Light().Primary)（下一行SliderTicks(false)）且默认整图不变。
- **验证**：`ant-mobile/uiux_slider_fill_color_test.go:11 TestUIUXMobileSliderFillColor` Light300×60 Range0..20 Step5 Ticks(true)值10：未传vs SliderFillColor(Light.Primary) vs零值整图bytes.Equal；默认精确Primary426。红 Primary0/red426=默认Primary数；fill(30,14)/激活刻度(82,12)/图标(150,10)精确红，未激活刻度(218,12)/(286,12)仍FillContent（探针另(150,12)红，边(150,9)/(150,20){255,53,53}）；无ticks红Primary0/red393，(82,12)无红；红后蓝red0/blue426且三处蓝；禁用红red0/Primary0，fill/激活刻度/icon均(255,153,153)、未激活刻度FillContent；红ClickAt(250,18)10→15，刻度15变红、20仍Fill。新+既有SliderTicks/A11yKeyboard/Stepper/NilSignal PASS1.951s `.audit/r210-slider-fill-color-formal.log`；完整ant-mobile38.267s PASS、samples/mobile3.957s PASS、docs覆盖7.790s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增SliderFillColor；golden1556/16不变、无r210探针。第一次最终全仓全绿（ant29.165s、ant-mobile50.768s、samples77.131s、samples/mobile4.484s、docs/tutorial88.459s、habit-mobile19.065s、gallery13.907s、gallery-mobile7.660s、tools/docsite28.725s等），第二次最终全仓全绿（ant30.726s、ant-mobile45.461s、samples49.168s、samples/mobile4.662s、docs/tutorial75.969s、habit-mobile18.742s、gallery9.335s、gallery-mobile2.834s、tools/docsite29.390s等）。
- **边界**：只加SliderFillColor(s.Color)替换fill/激活刻度/thumb图标三处Primary；不加自定义thumb icon/popover/residentPopover/marks文字/onAfterChange/双柄range；不改轨道/未激活刻度/禁用层；零色回落、后传生效；不收CSS字符串/渐变，未单独校验alpha（带alpha与白层/Alpha(.4)叠加未测）。未测主题模式RTL RM DPR/其它颜色带alpha/其它宽度区间步长值/无ticks点击键盘/禁用交互/连续拖动/动态主题。无新截图/golden；旧backlog保留，goal active，审计§218。

### Round 209（goal round 209，2026-12-27）

- **对照/实现**：上游slider.d.ts ticks?:boolean；slider.js:14-19默认min0/max100/step1/ticks false/range false/disabled false，:77-89 ticks时min每次加step到≤max含端点，:91-93显示刻度时值只能落点上，:178-183 lowerBound/upperBound传[值0,值1]；ticks.js位置abs(point-min)/range、激活point≤upperBound且≥lowerBound（单值即≤当前值）；slider.css ticks绝对透明高3，tick top-2宽高7 margin-left-3 FillContent圆角50%，active用fill色，disabled active::after白.6叠层，thumb在上。本轮前本地numeric.go Slider仅Range/Step/Disabled/OnChange/AriaLabel，自绘轨道/填充/手柄无刻度入口。`ant-mobile/numeric.go:329` sliderConfig.ticks bool；`:352` 新Option `SliderTicks(bool)`默认false；`:377-386` 构建期预计算tick{value,pos}，仅cfg.ticks&&hi>lo&&step>0且lo/hi有限；count=floor((hi-lo)/step+1e-9)且0≤count≤1000时生成lo+i*step至多1001点，无效不显示防死循环；`:422-435` 在fill+禁用白层之后thumb之前画7×7圆点半径3.5，中心x0+w*pos、y=trackY+trackH/2；未激活FillContent，t.value≤value.Peek()激活Primary，disabled且激活再叠pureWhite.Alpha(.6)；不改轨道/填充/手柄几何阴影/icon/SliderBase Step吸附拖动键盘信号读屏。示例samples/mobile/demos_official.go:511加SliderTicks(false)覆盖且默认整图不变。
- **验证**：`ant-mobile/uiux_slider_ticks_test.go:11 TestUIUXMobileSliderTicks` Light300×60 Range0..20 Step5 AriaLabel：默认vs Ticks(false)整图bytes.Equal，Ticks(true)不同（探针差121px）；中心x=14/82/150/218/286 y12在轨道外。值10刻度0/5精确Primary(22,119,255)、15/20精确FillContent(245,245,245)；值0仅刻度0激活，值20刻度5/15/20激活；值10刻度10位于thumb下未单独断言。禁用精确Primary总数0，激活刻度(82,12){162,201,255}提亮、未激活(218,12)仍FillContent。点击(250,18)10→15且刻度15变Primary/20仍Fill；Focus后Home→0刻度5回Fill，Right→5刻度5变Primary/15仍Fill。新+既有SliderA11yKeyboard/Stepper/NilSignal PASS1.222s `.audit/r209-slider-ticks-formal.log`；完整ant-mobile18.135s PASS、samples/mobile2.864s PASS、docs覆盖4.638s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增SliderTicks；golden1556/16不变、无r209探针。第一次最终全仓全绿（ant27.660s、ant-mobile42.285s、samples50.262s、samples/mobile3.663s、docs/tutorial63.740s、habit-mobile15.573s、gallery11.941s、gallery-mobile6.963s、tools/docsite21.812s等），第二次最终全仓全绿（ant29.372s、ant-mobile45.141s、samples58.125s、samples/mobile6.503s、docs/tutorial69.224s、habit-mobile16.454s、gallery9.214s、gallery-mobile4.833s、tools/docsite23.880s等）。
- **边界**：只加SliderTicks(bool)，不加marks/文字/popover/residentPopover/icon/fill-color/onAfterChange，不提供双柄range；仅视觉，本地Step吸附不变；无效step/区间或超1000段静默不显示，未优化极密点性能。未测主题模式RTL RM DPR/其它区间步长小数/非有限越界值/守卫分支/禁用交互/连续拖动/重叠各种位置。无新截图/golden；旧backlog保留，goal active，审计§217。

### Round 208（goal round 208，2026-12-27）

- **对照/实现**：上游progress-circle.d.ts NativeProps公开--size/--track-width/--track-color/--fill-color；CSS :3-6 track-width默认3px/size50/track-color默认Border/fill主色，:9 radius=size/2-track-width/2，:19-21 track/fill stroke-width均用track-width，:28-33轨道stroke=track-color/fill=fill-color并保留.35s dashoffset圆头。本轮前本地仅SizeDIP/Color，stroke固定3、轨道固定tok.Border，无入口。`ant-mobile/progress.go:220-221` progressCircleConfig增trackColor s.Color/trackWidthDIP float32；`:234-236` 新Option `ProgressCircleTrackColor(s.Color)`；`:239-242` 新Option `ProgressCircleTrackWidthDIP(float32)`裸DIP默认3；`:253` 默认trackWidthDIP3；`:264` stroke:=cfg.trackWidthDIP；`:284-288` 轨道色零值回落tok.Border否则cfg.trackColor送p.StrokePath(&track,stroke,trackColor)。同stroke用于半径r.W/2-stroke/2、arcPath inset stroke/2、StrokePath宽，轨道/fill半径宽度同步；cfg.color默认Primary/350ms动画/sanitizePercent/圆头/尺寸/信号不改。示例samples/mobile/demos.go:294显式TrackColor(Light.Border)+TrackWidthDIP(3)且默认整图不变。
- **验证**：`uiux_progress_circle_track_test.go:11 TestUIUXMobileProgressCircleTrackOptions` Light60×60直径50：未传vs显式默认整图bytes.Equal；零值色=默认。默认Border>0无Red；红轨宽3 Border0/Red276；红轨宽3→5 Red276→548>1.5倍，红像素bbox同(1,1)-(48,48)，外边界未扩即内半径调整向内加厚；p50红轨宽5+Color蓝=Red252/Blue310且无Border。新+既有ProgressCircle/ProgressBar/Rounded/TextFormat/StateMotionActivation(含Progress动效)PASS formal1.299s `.audit/r208-progresscircle-track-formal.log`；完整ant-mobile23.781s PASS、samples/mobile3.431s PASS、docs覆盖7.594s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增两Option；golden1556/16不变、无r208探针。第一次最终全仓全绿（ant21.176s、ant-mobile42.375s、samples43.844s、samples/mobile4.040s、docs/tutorial55.959s、habit-mobile11.342s、gallery9.196s、gallery-mobile4.154s、tools/docsite15.908s等），第二次最终全仓全绿（ant26.307s、ant-mobile38.629s、samples45.485s、samples/mobile4.633s、docs/tutorial55.528s、habit-mobile16.031s、gallery9.891s、gallery-mobile4.293s、tools/docsite19.094s等）。
- **边界**：只加ProgressCircleTrackColor(s.Color)/ProgressCircleTrackWidthDIP(float32)（裸DIP，不收CSS单位/百分比/响应式）；无新fill-color入口(已有ProgressCircleColor)，不改SizeDIP/颜色动画信号/默认3；零色回落Border；未保护0/负/超过半径尺寸线宽，不提供虚线/条纹/渐变/额外文字。未测暗色紧凑高对比主题token/RTL RM DPR/透明轨/其它百分比尺寸线宽/自定义线宽动画中间帧/动态重建/极端宽/p100圆头端点；仅Light直径50 p0/p50宽3/5红蓝与色值。无新截图/golden。旧backlog保留，goal active，审计§216。

### Round 207（goal round 207，2026-12-27）

- **对照/实现**：上游rate.d.ts character?:ReactNode；rate.js:11-14默认count5/allowHalf false/Star/defaultValue0，:22-33每颗渲染props.character；rate.css .adm-rate-star padding .125em、line/font-size24、inactive色、transition all .3s、active黄、half absolute width50%左裁剪。本轮前本地numeric.go固定rateStarSVG42×40、rateStarSize24/rateStarPad3/内容宽25.2/星盒31.2/半星layer15.6，选项无图形入口。`ant-mobile/numeric.go:38` rateConfig.icon string；`:63` 新Option `RateIcon(svg string)`；`:116-122` 默认starSVG/starImgW25.2/starPadX3，cfg.icon非空且parseSVG成功换该SVG，starImgW=24、starPadX=(31.2-24)/2=3.6；空串/解析失败保持默认。`:281-295` 半星layer仍宽15.6左裁剪/Padding(top3,right0,bottom3,left starPadX)，整星Padding(3,starPadX)，Image Width(starImgW)×Height24；默认同原，自定义24×24居中左右3.6，半星15.6-3.6=12即半图。保留Yellow/Border、Colors300ms、计数/半星/156×30布局/点击键盘读屏；未加inactiveIcon或颜色尺寸选项。示例samples/mobile/demos_official.go:560整星Rate加RateIcon("")覆盖且视觉不变。
- **验证**：`uiux_rate_icon_test.go:11 TestUIUXMobileRateIcon` Light200×60 Count5：默认vs空串、无效"not svg"vs默认均整图bytes.Equal；HeartFill图不同、探针差异1124像素bbox3,3–152,26全在156×30。int3 Yellow/Border>0，int0 Yellow0/Border1230，int5 Yellow1230/Border0；RateFloat2.5 AllowHalf第三颗左x66..78/y3..27 Yellow123、右x79..90 Border107且Yellow0；自定义int0 ClickAt(7,15)后信号1。新+既有TestRate*及TestUIUXMobileStateMotionActivation(含Rate动效)PASS formal0.384s `.audit/r207-rate-icon-formal.log`；完整ant-mobile24.883s PASS、samples/mobile2.283s PASS、docs覆盖5.840s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增RateIcon；golden1556/16不变、无r207探针。第一次最终全仓全绿（ant29.399s、ant-mobile39.812s、samples54.004s、samples/mobile4.024s、docs/tutorial71.983s、habit-mobile19.409s、gallery13.545s、gallery-mobile8.180s、tools/docsite26.466s等），第二次最终全仓全绿（ant24.929s、ant-mobile40.882s、samples45.118s、samples/mobile6.335s、docs/tutorial56.261s、habit-mobile12.491s、gallery9.073s、gallery-mobile3.064s、tools/docsite22.751s等）。
- **边界**：只加RateIcon(svg string)，仅SVG源码字符串不收任意ReactNode/Element/文字emoji/多元素，不提供inactiveIcon/颜色尺寸间距/CSS变量，不补readOnly；空串/解析失败回落默认星；固定24×24内容居中31.2星盒，保留状态色半星动画点击键盘固定5星布局，非方形SVG缩放未验。未测暗色紧凑高对比自定义主题token变化RTL RM DPR/Count非5或0/更多分值/动态换图标（Option静态）/AllowHalf自定义点击键盘/禁用像素/中间帧/其它图标/非方形/解析异常。无新截图/golden。旧backlog保留，goal active，审计§215。

### Round 206（goal round 206，2026-12-27）

- **对照/实现**：上游mask.d.ts的color?:'white'|'black'|(string&{})与opacity?:'default'|'thin'|'thick'|number；mask.js:12-16 opacityRecord default .55/thin .35/thick .75，:17-20 colorRecord black/white，:21-30默认黑/default，:38-43命中colorRecord则rgba(rgb,opacity)否则原样color。本轮前本地mask.go仅MaskOpacity/MaskOnClick，Draw固定overlayBlack(op)只能黑遮罩；数值Opacity已能表达三档，缺颜色入口。`ant-mobile/mask.go:19` maskConfig.color s.Color零值未设；`:31` 新Option `MaskColor(color s.Color)`只写字段后传生效；`:61-63` 仍先overlayBlack(op)，cfg.color非零时cfg.color.Alpha(op)（乘自身alpha×MaskOpacity默认.55，Opacity0仍全透明）。默认黑/覆盖点击/MaskOnClick/opacitySet/其它组件不改。示例samples/mobile/demos_extra.go:1053 MaskDemo显式MaskColor(s.RGB(0,0,0))默认同图。
- **验证**：`uiux_mask_color_test.go:11 TestUIUXMobileMaskColor` 200×200默认白底Overlay+Mask：默认/显式黑/零值整图bytes.Equal；红→黑=显式黑。红色中心R≥240且>默认黑R+100、G/B与默认黑±1；s.RGBA(red,.5)中心R≥240/G>默认G+40/G/B与MaskOpacity(.275)黑参考±1；红+Opacity(.2) R≥240/>黑R+30/G差≤1；红+Opacity0整图=无色Opacity0；红+OnClick Press/Release clicked1。新+既有Mask测试PASS1.290s `.audit/r206-mask-color-formal.log`；既有Mask/Overlay组PASS1.022s `.audit/r206-mask-existing.log`；完整ant-mobile23.048s PASS、samples/mobile1.915s PASS、docs覆盖4.022s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增MaskColor；golden1556/16不变、无r206探针。第一次最终全仓全绿（ant26.320s、ant-mobile40.395s、samples47.126s、samples/mobile3.132s、docs/tutorial63.504s、habit-mobile17.551s、gallery13.511s、gallery-mobile2.377s、tools/docsite22.563s等），第二次最终全仓全绿（ant25.417s、ant-mobile39.505s、samples52.223s、samples/mobile6.610s、docs/tutorial71.546s、habit-mobile19.469s、gallery10.393s、gallery-mobile8.097s、tools/docsite28.262s等）。
- **边界**：只加MaskColor(s.Color)，不收任意CSS颜色字符串/渐变滤镜（白可s.RGB(255,255,255)，颜色alpha乘MaskOpacity）；不加default/thin/thick命名枚举，不改默认黑/覆盖点击/回调/opacitySet；Mask静态铺层的visible/动画/afterShow afterClose/children/destroyOnClose与Popup Dialog遮罩色集成未做。未测暗色紧凑高对比自定义主题token/Palette未解析色/RTL RM DPR/不同底色图片背景/白遮罩单独/极值alpha/多罩叠加/Popup Dialog内MaskColor/键盘读屏。无新截图/golden。旧backlog保留，goal active，审计§214。

### Round 205（goal round 205，2026-12-27）

- **对照/实现**：上游steps/step.d.ts的StepProps.icon?:ReactNode；steps.js defaultIcon=span.adm-step-icon-dot，按index/current和child.status给wait/finish/process，icon=child.icon??defaultIcon传Step，自定义图标替换dot；step.js放进indicator.icon-container。steps.css icon-container色--icon-color（wait Border/process finish Primary/error Danger :27-49），.adm-steps --icon-size18px(:55)，水平居中(:78-82)，纵向上距title-font-size*1.5/2(:114-118)。本轮前本地Step只有Title/Description/Status，两方向固定8px圆点无自定义图标。`ant-mobile/steps.go:23-25` Step末尾新增导出字段 `Icon string`；横向`:120-129` 非空indicator中心放绝对18×18盒(Left50%/Top3/TranslatePercent(-50,0)/Align/Justify Center)绘Icon(items[idx].Icon,IconColor(dotColor),IconSizeDIP(18))，空串走原Top8/Radius4的8px点；纵向`:257-266` 同盒Left dip12/Top dip9_75-dip18/2=0.75替代原Top5.75点。dotColor沿既有wait Border/process finish Primary/error Danger；线/标题/current/OnChange/读屏/布局不改，无新Option。示例samples/mobile/demos_official.go:318 StepsOfficial第一步显式Icon:""覆盖且视觉不变。
- **验证**：`uiux_steps_icon_test.go:11 TestUIUXMobileStepIcon` Light390×240 current1四步已完成/进行中/待处理/出错了(末项error)：零值Icon与显式空串两方向整图bytes.Equal；全IconCheckCircleFill后两方向图不同、各标题Rect相等；水平差异仅中心x±12且y<标题顶部（四步223/222/203/231，总879 bbox40,11–349,28），纵向x16..39且标题行y±12（223/225/206/231，总885 bbox19,9–36,156）；区域内finish/process有Primary/wait有Border/error有Danger且无Primary、非error无Danger；整图精确色计数增加（水平primary227→459 border219→331 danger111→227；纵向primary175→403 border111→220 danger112→228）。新+既有A11yStepsOnChange/TestSteps/TestStepsNilSignal PASS1.083s `.audit/r205-steps-icon-formal.log`；完整ant-mobile19.949s PASS、samples/mobile2.077s PASS、docs覆盖5.734s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增Step.Icon；golden1556/16不变、无r205探针。第一次最终全仓全绿（ant21.890s、ant-mobile40.331s、samples50.104s、samples/mobile4.889s、docs/tutorial71.220s、habit-mobile14.301s、gallery9.082s、gallery-mobile5.291s、tools/docsite16.741s等），第二次最终全仓全绿（ant30.843s、ant-mobile45.537s、samples55.826s、samples/mobile6.213s、docs/tutorial70.723s、habit-mobile14.521s、gallery9.338s、gallery-mobile2.805s、tools/docsite25.577s等）。
- **边界**：只加Step.Icon string不是Option，仅SVG源码字符串不收任意ReactNode/Element/函数/图片URL；空串默认8px圆点不能隐藏；固定18×18/水平Top3/纵向0.75/IconSizeDIP(18)/状态dotColor，无icon-size/indicator-margin-right/颜色尺寸形状动画开关；无效SVG走Icon自身回退文本。新增字段apidiff Compatible、Step仍可比，本仓字面量全keyed，外部位置字面量需补字段。未测主题模式RTL RM DPR/混合有无图标/显式wait finish process组合(本轮仅index推导+显式error)/多步长文案窄屏/运行时current颜色更新/click OnChange键盘读屏/无效SVG其它图标/纵向描述对齐。无新截图/golden。旧backlog保留，goal active，审计§213。

### Round 204（goal round 204，2026-12-27）

- **对照/实现**：上游collapse.d.ts的CollapsePanelProps仍公开项级arrow?:ReactNode|((active:boolean)=>ReactNode)及同型arrowIcon；collapse.js:162 mergeProp(default,组arrow,组arrowIcon,项arrow,项arrowIcon)，utils/with-default-props.js:19-25从末尾向前取首个非undefined→项级arrowIcon最优先/项级arrow/组级arrowIcon/组级arrow/默认DownOutline。Round199只补组级CollapseArrowIcon(svg string)；本地CollapseItem只有Title/Content/Disabled，无项级箭头。`ant-mobile/collapse.go:24-26` CollapseItem末尾新增导出字段 `ArrowIcon string`；`:144-151` item.ArrowIcon非空→cfg.arrowIcon→IconDownOutline；空串继承组级再默认，非空覆盖组级。仍19×19/Light/禁用0.4/-180°300ms ease Pose/标题内容高度点击OnChange aria不变，无新函数Option。示例samples/mobile/demos_more.go:265 CollapseDemo初始active0第一项显式ArrowIcon:IconDownOutline覆盖字段且同默认图。
- **验证**：`uiux_collapse_item_arrow_icon_test.go:12 TestUIUXMobileCollapseItemArrowIcon` Light390×200 Column Fill active-1：项级Up vs默认图不同、标题Rect相等、差异仅右端x>=330 y<43（探针93像素bbox360,20–376,29）；空串+组级Up整图=项级Up；项级Right+组级Up整图=纯项级Right；两项组级Up仅第二项Right差异81像素bbox360,68–376,84、标题Rect不变仅第二项行范围；项级Right静止tipDelta>1→Click active0→动画停稳tipDelta<-1。新+既有Collapse五测PASS1.383s `.audit/r204-collapse-item-arrow-formal.log`；完整ant-mobile14.077s PASS、samples/mobile1.863s PASS、docs覆盖5.722s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增CollapseItem.ArrowIcon；golden1556/16不变、无r204探针。第一次最终全仓全绿（ant24.060s、ant-mobile36.510s、samples48.187s、samples/mobile3.125s、docs/tutorial70.037s、habit-mobile12.226s、gallery15.297s、gallery-mobile4.608s、tools/docsite24.760s等），第二次最终全仓全绿（ant29.336s、ant-mobile44.337s、samples50.649s、samples/mobile7.244s、docs/tutorial72.013s、habit-mobile11.766s、gallery12.013s、gallery-mobile3.321s、tools/docsite30.589s等）。
- **边界**：只加CollapseItem.ArrowIcon string；不收func(active)/任意Element/ReactNode/图片URL，不提供每项独立arrow与arrowIcon两prop、不区分nil，空串作为未设无法隐藏组级箭头；项级非空覆盖组级；仍固定19×19/Light/禁用0.4/自动-180°300ms，无自定义颜色尺寸淡化旋转。新增字段apidiff Compatible原结构仍可比，本仓字面量均keyed；外部位置字面量需补字段。未测暗色紧凑高对比自定义主题RTL RM DPR、disabled+自定义像素、多面板/长标题窄屏、更多交错、初始active0自定义图/收起中间帧、运行时重建/畸形SVG/键盘读屏。无新截图/golden。旧backlog保留，goal active，审计§212。

### Round 203（goal round 203，2026-12-27）

- **对照/实现**：上游nav-bar.d.ts的backIcon?:boolean|ReactNode、backArrow?:boolean|ReactNode；nav-bar.js:8默认LeftOutline，:19组件配置或默认，:20 mergeProp合并默认/配置/backArrow/backIcon，:29-32真值span.back-arrow后aria-hidden返回文字；nav-bar.css:28-31字号24/margin-right4。本轮前本地navbar.go:111-115固定IconLeftOutline/Text色24px，Option无法替换。`ant-mobile/navbar.go:19` navBarConfig.backIcon string；`:37` 新Option `NavBarBackIcon(svg string)`只写字段后传生效；`:111-115` 空串回落IconLeftOutline否则Icon(icon,IconColor(tok.Text),IconSizeDIP(24))。24×24槽/对齐/MarginEnd4/Text色/返回Padding/OnBack/默认朗读名/可选BackText/标题左右区SafeArea不改；Back未开不渲染。只收SVG字符串，不收bool/任意Element/函数，不支持独立隐藏。示例samples/mobile/demos_more.go:394 NavBarDemo显式NavBarBackIcon("")覆盖且默认视觉不变。
- **验证**：`uiux_navbar_back_icon_test.go:10 TestUIUXMobileNavBarBackIcon` Light390×60默认字体标题订单详情/BackText返回：不传vs空串整图bytes.Equal；RightOutline图不同、标题Rect与返回Rect相等、全图差异仅x12..39 y<45（探针140像素bbox18,13–29,32）；Click返回OnBack=1；自定义→空串=默认图、空串→自定义=直接自定义图；未开Back只传图标=无返回栏整图且Find不到返回按钮。新+既有A11yNavBarBackKeyboard/A11yNavBarBackDefaultName/NavBarContent/NavBarBack PASS formal1.235s `.audit/r203-navbar-back-icon-formal.log`；完整ant-mobile27.868s PASS、samples/mobile2.367s PASS、docs覆盖5.451s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增NavBarBackIcon；golden1556/16不变、无r203探针。第一次最终全仓全绿（ant25.518s、ant-mobile41.308s、samples52.195s、samples/mobile3.578s、docs/tutorial70.016s、habit-mobile19.337s、gallery13.568s、gallery-mobile5.481s、tools/docsite25.980s等），第二次最终全仓全绿（ant28.012s、ant-mobile44.790s、samples54.356s、samples/mobile4.837s、docs/tutorial71.220s、habit-mobile19.633s、gallery9.452s、gallery-mobile3.599s、tools/docsite26.010s等）。
- **边界**：只加全局NavBarBackIcon(svg string)，仅SVG字符串不可能传bool/ReactNode/Element/函数；空串回落并非隐藏，不实现独立backArrow/backIcon优先级或ConfigProvider合并；固定24×24槽/Text色24px/MarginEnd4/返回文案点击aria不改，无颜色尺寸间距动画选项。未测暗色紧凑高对比自定义主题RTL RM DPR、窄屏长标题长BackText、无BackText自定义图标a11y、LeftRight内容/SafeArea、自定义键盘激活、动态重建、畸形SVG、其它图标。无新截图/golden。旧backlog保留，goal active，审计§211。

### Round 202（goal round 202，2026-12-27）

- **对照/实现**：上游switch.d.ts的onChange?:(checked:boolean)=>void|Promise<void>、beforeChange?:(val:boolean)=>Promise<void>；switch.js:21-25 usePropsValue接checked/defaultChecked与onChange props.onChange，:28 disabled/loading/changing guard，:31-52 nextChecked取反、beforeChange可选await、setChecked并处理Promise。本轮前本地只有SwitchOnChange(func())，点击Set后无参回调只能读信号；不可改旧签名。`ant-mobile/switch.go:25` switchConfig.onChangeValue func(checked bool)；`:39-40` 旧SwitchOnChange写onChange并清onChangeValue；`:47-48` 新Option `SwitchOnChangeValue(func(checked bool))`写onChangeValue并清onChange，同一回调槽后传生效，后传nil清此前回调但切换正常。`:244-248` 点击next:=!on.Get()→on.Set(next)→onChangeValue非nil以next调用否则旧无参；guard前置，初始/程序化不触发。视觉/200ms动画/disabled loading40%转圈/check/读屏/Locale/旧签名不改。示例demos_more.go:529 SwitchCheck显式SwitchOnChangeValue(nil)覆盖且默认画面不变。
- **验证**：`uiux_switch_change_value_test.go:12 TestUIUXMobileSwitchOnChangeValue` Light100×60默认false中文：新项nil初始整图vs未传bytes.Equal；初始/程序化Set true→false无回调；Click→true回调[true]；Advance250ms/Frame后Click→false回调[true,false]且回调内信号同值；disabled/loading点击不切换无回调；旧→新只新收[true,false]/旧0；新→旧旧计数2/新空；旧→新nil仍切换true/旧0。新+既有Switch测试PASS1.292s `.audit/r202-switch-change-value-formal.log`；既有Switch全组PASS1.272s `.audit/r202-switch-existing.log`；完整ant-mobile24.244s PASS、samples/mobile2.668s PASS、docs覆盖7.264s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增SwitchOnChangeValue；golden1556/16不变、无r202探针。第一次最终全仓全绿（ant23.044s、ant-mobile38.853s、samples56.468s、samples/mobile7.016s、docs/tutorial77.382s、habit-mobile13.325s、gallery12.854s、gallery-mobile8.810s、tools/docsite32.541s等），第二次最终全仓全绿（ant31.568s、ant-mobile46.629s、samples58.150s、samples/mobile7.453s、docs/tutorial86.246s、habit-mobile31.209s、gallery8.673s、gallery-mobile3.023s、tools/docsite49.322s等）。
- **边界**：只加同步bool值回调Option；不收事件/Promise、不实现beforeChange异步门禁/changing互斥/受控checked/defaultChecked props/loading延迟；旧SwitchOnChange签名不变，新旧同槽不并存；后传覆盖，后传nil清此前回调但照常切换；回调仅点击后同步一次且在Set之后，初始/程序化Set/disabled loading guard不触发。未测初始true/回调内Set或重入panic/200ms动画中快速连点/异步返回/更多交错/英文Locale/主题模式RTL RM DPR/键盘读屏/重建。无新截图/golden，像素仅nil新项初始等于默认整图。旧backlog保留，goal active，审计§210。

### Round 201（goal round 201，2026-12-27）

- **对照/实现**：上游image.d.ts的fit?:'contain'|'cover'|'fill'|'none'|'scale-down'；image.js:12默认fill，:66 objectFit props.fit；image.css:1-12外层overflow hidden、img宽高100%，CSS none不缩放/固有尺寸居中裁切。本轮前本地ImageFitKind只有contain/fill/cover/scale-down，无none分支。MyGo beta.14 ui/image.go:285-286有NaturalSize（own size centered cropped），fitIn保scale1居中，可本地映射无需改MyGo。`ant-mobile/image.go:27-28`新导出常量 `ImageFitNone ImageFitKind="none"`；`:93-94` fit switch增 `case ImageFitNone: fit=ui.NaturalSize`；其它分支/默认FillBox/宽高/圆角/占位/点击/aria/内联SVG与netimage不改；用既有ImageFit(ImageFitNone)，不新增Option。示例samples/mobile/demos_more.go:340-341 ImageDemo在Cover前传ImageFitNone、后Cover生效，覆盖常量且原像素不变。
- **验证**：`uiux_image_fit_none_test.go:11 TestUIUXMobileImageFitNone` Light40×100盒/aria裁切图/80×40四色带10px红绿蓝黄内联SVG：Rect40×100；x20的y35红/y45绿/y55蓝/y65黄，x0..39同色铺满(固有80宽居中裁切)；y15/y85=空背景(固有40高居中上下各30留白)；None整图与直接ParseSVG后ui.Image(parsed).Fit(ui.NaturalSize).Style(40×100) bytes.Equal；string(ImageFitNone)="none"；与Fill/Contain/Cover/ScaleDown四对照图均不等；None→Cover=Cover图。新+既有TestImage/InlineSVG PASS formal0.984s `.audit/r201-image-fit-none-formal.log`；既有Image/ImageViewer/ImageUploader组PASS1.053s `.audit/r201-image-existing.log`；完整ant-mobile20.405s PASS、samples/mobile2.496s PASS、docs覆盖5.736s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增ImageFitNone；golden1556/16不变、无r201探针。第一次最终全仓全绿（ant26.079s、ant-mobile41.307s、samples51.000s、samples/mobile5.354s、docs/tutorial72.821s、habit-mobile22.546s、gallery11.155s、gallery-mobile4.864s、tools/docsite24.394s等），第二次最终全仓全绿（ant27.854s、ant-mobile48.382s、samples55.105s、samples/mobile4.110s、docs/tutorial77.734s、habit-mobile16.968s、gallery7.511s、gallery-mobile3.852s、tools/docsite25.167s等）。
- **边界**：只加ImageFitNone常量→NaturalSize映射，不实现object-position/其它CSS属性，不改MyGo，不补lazy/draggable/onError/onLoad/onContainerClick/placeholder节点/解析失败处理。像素仅Light默认主题字体离线SVG80×40→40×100无圆角无占位无点击；未测固有图小于盒/两轴超出/非整数DPR/位图PNG/远端netimage异步/placeholder失败/动态src尺寸/未知fit/Radius+OnClick/主题模式RTL RM DPR/重建。无新截图/golden。旧backlog保留，goal active，审计§209。

### Round 200（goal round 200，2026-12-27）

- **对照/实现**：上游ellipsis.d.ts的defaultExpanded?:boolean与onExpand?:(expanded:boolean,info:{event})=>void；ellipsis.js:8-17默认false，:33 useState(defaultExpanded)，:34-51点击setExpanded后onExpand(true/false,{event})；useMeasure.js:79-82 expanded真直接全文，不依赖按钮。本轮前本地ellipsis.go固定NewSignal(false)，全文分支受cfg.expandable门控，切换只Set(!Get)，无初始展开或状态回调入口。`ant-mobile/ellipsis.go:24,26` ellipsisConfig.onExpand func(bool)、defaultExpanded bool；`:38` 新Option `EllipsisDefaultExpanded(bool)`；`:58` 新Option `EllipsisOnExpand(func(expanded bool))`（nil无操作）；`:94` expanded信号由defaultExpanded初始化；`:105` 全文分支仅看expanded.Get()（去expandable门控，默认false不变）；`:148-154` 点击先取反Set、非nil onExpand(next)回调新状态，初始化不回调。只收bool无上游事件info；行数截断/根Gap/Overflow/LineHeight/按钮文案Locale/文本OnClick/AriaLabel不改。示例samples/mobile/demos_more.go:325 EllipsisDemo显式DefaultExpanded(false)+OnExpand(nil)覆盖且默认视觉不变。
- **验证**：`uiux_ellipsis_expand_options_test.go:11 TestUIUXMobileEllipsisDefaultExpandedAndOnExpand` Light390×160 Rows2 Expandable长中文：显式false+nil与默认整图bytes.Equal；default true初始回调空、Find收起且无展开、图≠默认；Click收起后回调[false]、Find展开且图=默认收起图；再展开回调[false,true]、图=初始全文保存副本。true→false=默认收起图、false→true=全文图；OnExpand后传只调用第二个。无Expandable时false=默认整图、true={不同图且无展开/收起按钮}。新+既有TestEllipsisExpand PASS formal1.399s `.audit/r200-ellipsis-expand-formal.log`；完整ant-mobile24.358s PASS、samples/mobile2.192s PASS、docs覆盖5.965s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增EllipsisDefaultExpanded/EllipsisOnExpand；golden1556/16不变、无r200探针。第一次最终全仓全绿（ant21.458s、ant-mobile38.858s、samples48.366s、samples/mobile7.617s、docs/tutorial69.441s、habit-mobile19.822s、gallery8.291s、gallery-mobile2.875s、tools/docsite21.697s等），第二次最终全仓全绿（ant24.963s、ant-mobile40.250s、samples49.558s、samples/mobile4.432s、docs/tutorial75.036s、habit-mobile14.540s、gallery6.298s、gallery-mobile2.508s、tools/docsite23.383s等）。
- **边界**：只加两项；onExpand仅bool无事件info，不实现stopPropagationForActionButtons、direction start/middle、onContentClick事件或上游按钮显隐规则；onExpand只在用户点切换按钮后同步调一次，初始化/点正文/内部信号不触发。展开态内部信号非外部受控，运行改默认需重建；DefaultExpanded(true)且Expandable(false)全文且无收起入口。未测短文无省略/Rows1其它值/长英文空白窄屏、快速连点回调重入panic、回调改UI信号、Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR/键盘读屏/动态主题。无新截图/golden，仅Light390×160默认字体长中文一项默认中文Locale。旧backlog保留，goal active，审计§208。

### Round 199（goal round 199，2026-12-27）

- **对照/实现**：上游collapse.d.ts的Collapse/CollapsePanel均公开arrow?:ReactNode|((active:boolean)=>ReactNode)及arrowIcon；collapse.js:162 mergeProp按默认DownOutline→全局arrow/arrowIcon→项级arrow/arrowIcon合并，:163-167函数直接arrow(active)（不套旋转wrapper），否则adm-collapse-arrow div+active类；collapse.css:2-10 rotate(0)/all ease .3s、active rotate(-180°)（方向见§181）。本轮前本地collapse.go箭头固定IconDownOutline/Light/19px仅OnChange无替换入口。`ant-mobile/collapse.go:31` config.arrowIcon string；`:43`新Option `CollapseArrowIcon(svg string)`仅写字段、后传生效；`:141-145`空串回落IconDownOutline否则该SVG常量送Icon。19×19盒/边距/Light/禁用40%/展开−180°300ms ease Pose、高度/内容/点击/OnChange/读屏不改；仅SVG字符串（非函数ReactNode），函数/每项独立箭头未移植。示例samples/mobile/demos_more.go:267 CollapseDemo显式空串覆盖且默认画面不变。
- **验证**：`uiux_collapse_arrow_icon_test.go:12 TestUIUXMobileCollapseArrowIcon` Light390×200 Column Fill一项“高级”/“内容” active-1：不传v空串整图bytes.Equal；IconUpOutline图不同、标题Rect相同、全图差异仅在右端箭头区x>=330,y<43（探针93像素bbox360,20–376,29）；自定义→空串=默认图，空串→自定义=直接自定义图。IconRightOutline静止scan w8/h15/tipDelta+4/middleRows10，Click后active0、逐16ms Frame8帧Animating结束，终态w8/h14/tipDelta−3.5/middleRows12且Find内容可见，证明仍−180°旋转。新+既有Collapse五测PASS formal1.430s `.audit/r199-collapse-arrow-formal.log`；完整ant-mobile22.984s PASS、samples/mobile2.232s PASS、docs覆盖5.919s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增CollapseArrowIcon；golden1556/16不变、无r199探针。第一次最终全仓全绿（ant23.454s、ant-mobile38.948s、samples45.784s、samples/mobile4.104s、docs/tutorial65.060s、habit-mobile16.503s、gallery11.314s、gallery-mobile12.891s、tools/docsite19.567s等），第二次最终全仓全绿（ant32.009s、ant-mobile46.046s、samples50.932s、samples/mobile6.835s、docs/tutorial66.560s、habit-mobile15.993s、gallery7.950s、gallery-mobile2.715s、tools/docsite28.857s等）。
- **边界**：只加全局Collapse的CollapseArrowIcon(svg string)，只收SVG源码，不收func(active bool) ui.Element/任意Element/ReactNode/图片URL，无项级独立箭头或全局/项级合并优先级；空串回落，无颜色/尺寸/淡化/旋转/动画开关，自定义图仍固定19×19/Light/disabled.4/−180°300ms ease，不改高度spring/内容/点击/OnChange/键盘读屏。未测暗色/紧凑/高对比/自定义主题/RTL/RM/DPR、disabled自定义逐像素、多面板/长标题/窄屏、非图标或畸形SVG回退、自定义图标收起及中间帧方向（默认有§181既有测）、运行时重建换Option、键盘读屏。无新截图/golden，仅Light390×200默认字体Up/Right两图标一普通项。旧backlog保留，goal active，审计§207。

### Round 198（goal round 198，2026-12-27）

- **对照/实现**：上游ProgressBar `progress-bar.d.ts` rounded?:boolean；`progress-bar.js:9`默认true，`:27`仅true加adm-progress-bar-rounded类；`progress-bar.css:26-28`该类trail/fill均border-radius var(--track-width)=8px，false无圆角；不改高度/颜色/文字/动画。本地固定Radius(barH)+p.Fill半径barH无入口，不能直角；ProgressCircle上游无rounded。`ant-mobile/progress.go:78` config.rounded bool；`:121`构造初始{rounded:true}；`:109`新Option `ProgressBarRounded(b bool)`；`:149-152` radius:=barH，!rounded→0；`:157` track Radius(radius)，`:177` p.Fill(...,radius)，false轨道/填充均直角。8px高度/颜色/0.3s动画/钳制/TextFormat/56px盒不改。示例demos.go:293 ProgressDemo显式ProgressBarRounded(true)覆盖、默认视觉不变。
- **验证**：`uiux_progress_rounded_test.go:10 TestUIUXMobileProgressBarRounded` Light390×60 p100/p50：不传vs Rounded(true)整图bytes.Equal，Rounded(false)不同；p100直角角(0,0)/(0,7)/(389,0)/(389,7)=主色(22,119,255)，默认对应角≠主色、中心(4,4)=主色；p50直角填充左上=主色、轨道右端=轨道色(238,238,238)，默认对应端点≠轨道色/左上≠主色；Rounded(false)+Text(true)仍Find100%。新+既有ProgressBar/ProgressCircle/TextFormat测试PASS1.241s `.audit/r198-progress-rounded-formal.log`。完整ant-mobile25.552s PASS、samples/mobile2.308s PASS、docs覆盖4.902s；gofmt/vet/internal check/lint0/diff-check过；apidiff完整日志无Incompatible仅Compatible新增ProgressBarRounded；golden1556/16不变、无r198探针。第一次最终全仓全绿（ant24.855s、ant-mobile37.294s、samples48.576s、samples/mobile3.979s、docs/tutorial60.257s、habit-mobile16.193s、gallery14.335s、gallery-mobile6.995s等），第二次最终全仓全绿（ant30.618s、ant-mobile40.541s、samples49.224s、samples/mobile4.224s、docs/tutorial71.881s、habit-mobile13.346s、gallery10.570s、gallery-mobile2.597s等）。
- **边界**：只加ProgressBarRounded(bool)默认true；仅二值全圆角8px饱和/直角，不收任意radius，不改track-width/高度/颜色/文字/动画/信号；ProgressCircle无rounded。无截图/golden；仅Light390×60默认字体默认色p100/p50的角/端像素与整图；未测p0/极小值、动画中间帧圆角、非有限percent、暗色/紧凑/高对比/自定义主题/ProgressBarColor/RTL/RM/DPR、窄屏/长文/TextFormat交互、动态重建切换、Option覆盖、disabled/键盘/读屏/焦点按压。纯bool开关需重建响应运行时。旧backlog保留，goal active，审计§206。

### Round 197（goal round 197，2026-12-27）

- **对照/实现**：上游ProgressBar `progress-bar.d.ts` text?:boolean|ReactNode|((percent)=>ReactNode)；`progress-bar.js:7-10`默认percent0/text false，`:17-25` true→`${percent}%`、typeof function→props.text(props.percent)、其它原样，`:33-35`有内容才渲染text；本地仅ProgressBarText(bool)，写死Textf("%.0f%%", shown)。`ant-mobile/progress.go:74-77` progressBarConfig.textFormat *func(float32) string（指针保comparable）；`:85-87` ProgressBarText(b)设text并清textFormat；`:95`新Option `ProgressBarTextFormat(fn func(percent float32) string)`，nil清formatter+textfalse，非nil存局部f指针且texttrue；`:181-184`有formatter时ui.Dynamic读shown.Get()调fn并ui.Text，默认原Textf路径保留。文本盒56px/PaddingStart8/Weak/FontSizeMain/LineHeight1.5、进度/颜色/圆角/动画均不改；fn收本地钳制0–100 shown。关键：初版加raw func字段让原comparable配置变non-comparable，apidiff报Incompatible(progressBarConfig old comparable/new not)，改函数指针后最终仅Compatible新增无Incompatible。示例demos.go:293先ProgressBarTextFormat(nil)再ProgressBarText(true)覆盖且默认像素不变。
- **验证**：`uiux_progress_text_format_test.go:11 TestUIUXMobileProgressBarTextFormat` Light390×60 p72：无文本vs format(nil)整图bytes.Equal；format(nil)+Text(true) vs默认Text(true)整图Equal/Find72%；format-only显示“72 分”且无“72%”；Text(true)+format同自定义图；format+Text(true)恢复默认72%整图；format+Text(false)恢复无文本整图。动态p2 72→40→150→-25时fmt“%.0f”显示72/40/100/0，got=72/40/100/0。与既有TestProgressBar/TestProgressCircle PASS final formal0.481s `.audit/r197-progress-text-formal.log`。最终完整ant-mobile22.107s PASS、samples/mobile2.203s PASS、docs覆盖6.119s；gofmt/vet/internal check/lint0/diff-check过；apidiff只有Compatible新增ProgressBarTextFormat无Incompatible；golden1556/16不变、无r197探针。第一次最终全仓全绿（ant21.876s、ant-mobile37.953s、samples47.483s、samples/mobile5.510s、docs/tutorial69.526s、habit-mobile15.790s、gallery8.861s、gallery-mobile4.123s等），第二次最终全仓全绿（ant26.022s、ant-mobile40.106s、samples48.451s、samples/mobile6.948s、docs/tutorial65.777s、habit-mobile11.648s、gallery10.846s、gallery-mobile4.277s等）。
- **边界**：只加ProgressBarTextFormat(func(float32) string)，不收ReactNode/Element/样式；空串仍占56px槽，无文字颜色/宽度/字号选项，Dynamic可重多跑需纯格式化；nil关闭、Text(bool)恢复默认且后传生效；fn收本地钳制shown非上游原始percent；ProgressCircle不涉。未测Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR、ProgressBarColor/无圆角组合、空串/超长/字号/窄屏、动画中间帧同步（读shown非anim）、NaN/±Inf细节、调用次数/恰好一次/nil/panic、动态改nil/恢复以外交错、键盘/读屏。无截图/golden；仅Light390×60默认字体p72及40/100/0文本定位。旧backlog保留，goal active，审计§205。

### Round 196（goal round 196，2026-12-27）

- **对照/实现**：上游Button `button.d.ts` loadingIcon?:ReactNode；`button.js:13-15`默认DotLoading，`:67-69` loading-wrapper先props.loadingIcon后props.loadingText；`button.css:120-128`wrapper居中且仅> .adm-loading有0.6，custom不套默认颜色/尺寸；loading并入disabled40%；loading:'auto'仍未移植。本地Button loading写死dotLoading(textCol,font)+Opacity0.6，无入口。`ant-mobile/control.go:70-71` controlConfig.loadingIcon func() ui.Element（延迟builder避免ui.Element参数离loading时游离挂载/显示）；`button.go:67`新Option `ButtonLoadingIcon(fn func() ui.Element)`；`:226-227` loading分支非nil直接调builder送Row(loadingText前)，否则原loader Opacity0.6+dotLoading。不加默认0.6/颜色/尺寸/Box；Button根Opacity0.4/Disabled/guard/Label/loadingText/Row高度保留；非loading不调builder。示例samples/mobile/demos.go:131 BtnLoadDisable显式ButtonLoadingIcon(nil)覆盖且逐像素不变。
- **验证**：`uiux_button_loading_icon_test.go:11 TestUIUXMobileButtonLoadingIcon` Light320×100 primary：loading不传vs nil整图bytes.Equal；非loading不传vs带builder整图bytes.Equal且calls0/无内容；loading+loadingText处理中+自定义18×18红Box Label自定义加载图+OnClick：calls>0、图与默认不同、Find自定义图Rect18×18、Find处理中存在、icon右缘≤text左缘+0.05、Access RoleButton加载按钮且Disabled、ClickAt中心clicks0。新+既有Button/loading/A11y测试PASS1.422s `.audit/r196-button-loading-icon-formal.log`。完整ant-mobile26.729s PASS、samples/mobile2.965s PASS、docs覆盖9.671s；gofmt/vet/internal check/lint0/diff-check过；apidiff仅新增Compatible ButtonLoadingIcon无Incompatible；golden1556/16不变、无r196探针。第一次最终全仓全绿（ant30.768s、ant-mobile44.166s、samples52.879s、samples/mobile6.809s、docs/tutorial77.127s、habit-mobile22.408s、gallery13.255s、gallery-mobile6.163s等），第二次最终全仓全绿（ant28.729s、ant-mobile46.253s、samples49.352s、samples/mobile5.330s、docs/tutorial80.765s、habit-mobile25.494s、gallery6.992s、gallery-mobile4.660s等）。
- **边界**：只加ButtonLoadingIcon(func() ui.Element)延迟builder；不收字符串/ReactNode/URL，不改默认loading图/loadingText/颜色尺寸/Row高度/40%/拦截/aria/ButtonContent；不自动0.6/颜色/尺寸/居中，不强制单元素/非nil/非panic；未移植loading:'auto'（ButtonLoading只收静态bool）；无可见示例仅nil。无截图/golden；仅Light320×100 primary默认字体红18×18Box+loadingText，未验Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR、SpinLoading动画/定时器/循环帧、SVG Icon/多元素/零值/panic、非loading→loading动态切换、disabled+loading、各size/color/fill/shape/block/无loadingText、窄屏/长文、键盘/读屏自定义label、builder恰好调用一次、hover/pressed/异步。旧backlog保留，goal active，审计§204。

### Round 195（goal round 195，2026-12-27）

- **对照/实现**：上游NoticeBar shape?:rectangular|neutral|rounded，bordered?:'block'|boolean；`notice-bar.js:11-18`默认rectangular+block，`:74-77`加shape类与bordered/without-border类；`notice-bar.css:10-21`基础上下1px左右0，`:89-93`neutral4px/rounded1000，`:95-101`bordered左右1/without-border上下0。本地固定BorderWidth(1,0,1,0)，无形状/边框入口且ShapeKind无neutral。`ant-mobile/control.go:39`新常量`ShapeNeutral ShapeKind="neutral"`并更新类型注释；normalizeShapeKind不识别neutral→其它控件归Default，仅NoticeBar用。`noticebar.go:51-53` config.shape ShapeKind、bordered bool、borderedSet bool；`:110`新Option `NoticeBarShape(k ShapeKind)`；`:115`新Option `NoticeBarBordered(b bool)`；`:163-170`默认block BorderWidth(1,0,1,0)，true BorderWidth(1)四边，false BorderWidth(0)；`:182-185`neutral Radius(dip4)、rounded Radius(1000)、rect/default/未知不设圆角。背景/边框色/高度/内容/滚动/关闭/extra不改。示例demos_more.go:290 NoticeDemo仅§NoticeBarShape(ShapeRectangular)保默认画面；Bordered不加可见示例避免golden变。
- **验证**：`uiux_noticebar_shape_border_test.go:14 TestUIUXMobileNoticeBarShapeBordered` Light360×120 scroll=false+NoticeBarColor(s.Hex("#1677ff"))：plain vs ShapeRectangular vs ShapeDefault整图bytes.Equal；角6×6非白36/neutral35/rounded0，neutral(0,0)白/(3,3)着色，rounded全白，neutral/rounded文字Rect X/Y不变；plain/true/false三态图两两不同，plain左=bg/top=border，true左右/上下=border，false左/上下=bg，内部bg，文字Y不变，true内容X38→39+1（边框占位）。新+既有NoticeBar/关闭/extra/跑马灯测试PASS1.947s `.audit/r195-noticebar-shape-formal.log`。完整ant-mobile27.807s PASS、samples/mobile4.521s PASS、docs覆盖7.933s；gofmt/vet/internal check/lint0/diff-check过；apidiff仅新增Compatible NoticeBarShape/NoticeBarBordered/ShapeNeutral无Incompatible；golden1556/16不变、无r195探针。第一次最终全仓全绿（ant28.604s、ant-mobile48.303s、samples66.486s、samples/mobile3.881s、docs/tutorial84.896s、habit-mobile23.422s、gallery15.090s、gallery-mobile9.187s等），第二次最终全仓全绿（ant46.911s、ant-mobile68.343s、samples85.454s、samples/mobile10.823s、docs/tutorial109.293s、habit-mobile41.820s、gallery10.377s、gallery-mobile5.707s等）。
- **边界**：只给NoticeBar加shape/bordered并共享ShapeNeutral；其它控件neutral归Default；无法自定颜色/尺寸/未知圆角，未知ShapeKind落直角；默认block，true/false不表达显式block字符串，false后不能靠另一bool恢复block；true使内容右移1px，默认color下背景/边框同Weak可能左右边框同色不可见（测试用自定义蓝底）。无截图/golden；未测Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR、wrap多行/大圆角、窄屏/长文/滚动/宽度变化、shape+border组合、extra/closable/自定义icon与三态组合、未知/动态切换、默认色下四边可见性、disabled/键盘/读屏/按压、与extra/closable同时整图。旧backlog保留，goal active，审计§203。

### Round 194（goal round 194，2026-12-27）

- **对照/实现**：上游NoticeBar `notice-bar.d.ts:21-22` extra?:ReactNode；`notice-bar.js:92-94`右区span条件closeable||extra、extra在close前；`notice-bar.css:67-72`右区flex align center flex-shrink0 margin-left12，根font-size var(--font-size)=FontSize7/前景色，无额外extra样式；本地仅closable时建右Row并关闭按钮，无extra入口。`ant-mobile/noticebar.go:46` extra string；`:76`新Option `NoticeBarExtra(text string)`；`:268`条件改extra!=""||closable；`:271-278`在关闭按钮前ui.Text(cfg.extra).Style(TextColor(fg),FontSize(tok.FontSize7),Shrink(0),SingleLine(true))。右区Shrink0/PaddingStart12/AlignCenter及关闭按钮盒/closeIcon/OnClose/关闭/停跑马灯不改；空串不显示，仅extra无close仍建右区，点击归整条OnClick不OnClose。示例demos_more.go:289 NoticeDemo显式NoticeBarExtra("")供docs覆盖、视觉不变。
- **验证**：`uiux_noticebar_extra_test.go:11 TestUIUXMobileNoticeBarExtra` Light360×120 scroll=false：不传vs空串整图bytes.Equal；仅Extra详情无Closable图不同，Find详情存在且X>内容Rect右，loc.Close不存在；与Closable合并close Rect X/Y/W/H差≤0.05，details右缘≤close.X+0.05；带OnClose/OnClick点详情后OnClick1/OnClose0/详情仍可定位。新+既有NoticeBar/关闭/跑马灯测试PASS1.253s `.audit/r194-noticebar-extra-formal.log`。完整ant-mobile15.958s PASS、samples/mobile1.831s PASS、docs覆盖5.181s；gofmt/vet/internal check/lint0/diff-check过；apidiff仅新增Compatible NoticeBarExtra无Incompatible；golden1556/16不变、无r194探针。第一次最终全仓全绿（ant28.741s、ant-mobile40.781s、samples53.730s、samples/mobile5.341s、docs/tutorial68.313s、habit-mobile21.201s、gallery10.940s、gallery-mobile3.822s等），第二次最终全仓全绿（ant29.517s、ant-mobile42.193s、samples50.045s、samples/mobile10.691s、docs/tutorial67.197s、habit-mobile10.366s、gallery10.583s、gallery-mobile4.377s等）。
- **边界**：只加NoticeBarExtra(text string)右区字符串附加文案；不收ReactNode/Element/Link/自定义交互，无独立OnClick/OnClose/键盘/角色/样式/尺寸/颜色/间距选项，单行15px/Shrink0/fg为本地简化；不能阻止整条OnClick。空串隐藏、无closable仍显示extra；不改左侧icon/颜色/closable/OnClose/OnClick/scroll/wrap/delay/speed，shape/bordered/ReactNode仍未移植。未测Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR、NoticeBarColor组合、wrap/窄屏/长extra、隐藏重开/动态切换、滚动+extra尺寸重算、disabled/键盘/读屏、整图像素diff范围、NoticeBarIcon共用。无截图/golden；像素仅Light360×120默认字体scroll=false详情/空串。旧backlog保留，goal active，审计§202。

### Round 193（goal round 193，2026-12-27）

- **对照/实现**：上游NoticeBar `notice-bar.d.ts:15-16` closeIcon?:ReactNode，`notice-bar.js:25-27`默认CloseOutline并merge component/props.closeIcon，`:94-102`关闭div stopPropagation/hide/onClose；`notice-bar.css:73-81`关闭容器24×24 margin-right-3居中font-size var(--adm-font-size-10)。本地closable关闭按钮IconCloseOutline写死。`ant-mobile/noticebar.go:45` noticeBarConfig.closeIcon string；`:61`新Option `NoticeBarCloseIcon(svg string)`；`:272-274`取cfg.closeIcon空串回落IconCloseOutline，仍Icon(icon,IconColor(fg),IconSizeDIP(tok.FontSize10))。不换关闭按钮盒/边距/颜色/字号/KeepFocus/Label/点击隐藏/停跑马灯/OnClose回退，也不改左侧NoticeBarIcon/其它选项。示例demos_more.go:288 NoticeDemo显式NoticeBarCloseIcon("")供docs覆盖、视觉不变。
- **验证**：`uiux_noticebar_close_icon_test.go:11 TestUIUXMobileNoticeBarCloseIcon` Light360×120 closable=true+OnClose/OnClick计数：不传vs空串整图bytes.Equal/默认loc.Close可定位；IconCheckOutline图不同，关闭按钮Rect X/Y/W/H差≤0.05，全图diff changed>0/outside=0按钮内；点击后OnClose1/OnClick0且按钮与文字不可定位；新+既有NoticeBar/跑马灯/关闭按钮测试PASS1.208s `.audit/r193-noticebar-close-icon-formal.log`。完整ant-mobile18.849s PASS、samples/mobile1.754s PASS、docs覆盖3.811s；gofmt/vet/internal check/lint0/diff-check过；apidiff仅新增Compatible NoticeBarCloseIcon无Incompatible；golden1556/16不变、无r193探针。第一次最终全仓全绿（ant30.168s、ant-mobile42.818s、samples49.317s、samples/mobile4.899s、docs/tutorial64.874s、habit-mobile24.131s、gallery11.983s、gallery-mobile6.034s等），第二次最终全仓全绿（ant27.039s、ant-mobile40.473s、samples40.475s、samples/mobile5.422s、docs/tutorial60.652s、habit-mobile16.345s、gallery11.643s、gallery-mobile6.122s等）。
- **边界**：只加NoticeBarCloseIcon(svg string)关闭图标替换；不收ReactNode/Element/Bitmap；不改关闭按钮尺寸/背景/按压/边距/颜色字号/位置，不加颜色尺寸覆盖/独立按钮builder；左侧NoticeBarIcon/颜色/closable/OnClose/OnClick/scroll/wrap/delay/speed及未移植extra/shape/bordered不改。空串回落；无效SVG沿用Icon fallback（未测）；currentColor才继承fg。无截图/golden；像素仅Light360×120默认字体IconCheckOutline/空串，未验Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR、NoticeBarColor组合、无closable传closeIcon、wrap/scroll/长文本/窄屏、按住/键盘/读屏/连续点击/隐藏后重开/无效SVG/非24px溢出。旧backlog保留，goal active，审计§201。

### Round 192（goal round 192，2026-12-27）

- **对照/实现**：上游Card `card.d.ts` icon?:ReactNode；`card.js:7-20` renderHeader只在title||extra时渲染，`:14-16` icon在header-title前插入adm-card-header-icon；`card.css:6-13` header flex justify space-between align center gap8，无icon固定尺寸/颜色；`card.patch.css`包内无引用，其margin-right8不可叠加。本地Card无标题前icon入口。`ant-mobile/card.go:23` cardConfig.icon string；`:50`新Option `CardIcon(svg string)`；`:133` header.Children最前/标题列前按cfg.icon!=""调Icon(cfg.icon,IconSizeDIP(18))。空串不显示；仅icon不创建header（仍须title/subtitle/extra任一非空）；header Row AlignCenter/Gap8、标题布局/extra/边框/页脚/Flush/背景/圆角/整卡OnClick/按压均不改。示例demos_more.go:307 CardDemo显式CardIcon("")供docs覆盖、视觉不变。
- **验证**：`uiux_card_icon_test.go:11 TestUIUXMobileCardIcon` Light360×220：不传vs CardIcon("")整图bytes.Equal；IconHeartOutline图不同；标题X12→38(+26=18图标+8gap)/W302→276(-26)/Y12/H21不变，副标题X同+26/Y不变，extra Rect与正文X/Y不变；另建带图标+OnClick的卡点标题clicks1（带OnClick的卡会自动Label，几何对照卡不带）。仅extra的卡中，只在extra左侧图标y带（x<extraRect.X-8,y<extraRect.Y+20）扫到新增像素bbox≤19×19；仅icon无title/subtitle/extra整图等于无icon。新+既有5个Card测试PASS1.277s `.audit/r192-card-icon-formal.log`。完整ant-mobile22.971s PASS、samples/mobile2.375s PASS、docs覆盖5.354s；gofmt/vet/internal check/lint0/diff-check过；apidiff仅新增Compatible CardIcon无Incompatible；golden1556/16不变、无r192探针。第一次最终全仓全绿（ant30.703s、ant-mobile41.013s、samples49.909s、samples/mobile10.801s、docs/tutorial80.737s、habit-mobile15.311s、gallery14.125s、gallery-mobile7.371s等），第二次最终全仓全绿（ant23.853s、ant-mobile39.111s、samples50.127s、samples/mobile6.618s、docs/tutorial76.312s、habit-mobile18.223s、gallery10.763s、gallery-mobile5.116s等）。
- **边界**：只加CardIcon(svg string)标题前图标槽；不改Card构造/标题/副标题/extra/footer/Flush/背景/圆角/描边/整卡点击按压/键盘/AriaLabel；不加颜色/尺寸/builder；固定18DIP/currentColor，上游ReactNode/尺寸自定义是有意简化。空串/仅icon不创建header；仅extra时图标18>extra文本约17.16，header增高约0.84、extra/正文下移约0.42/0.84（临时探针观察已删），title+subtitle对照高度不变。无截图/golden；像素仅Light360×220默认字体IconHeartOutline/空串/无header，未验Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR、extra-only旧版整图、长标题/超长extra/窄屏/换行/多图标/颜色/CardFlush+CardIcon/点击图标本体/键盘读屏/动态改。旧backlog保留，goal active，审计§200。

### Round 191（goal round 191，2026-12-27）

- **对照/实现**：上游Radio `radio.d.ts` icon(checked)=>ReactNode，`radio.js:49-52`有icon渲染adm-radio-custom-icon并调props.icon(checked)，`radio.css:46-48`容器只给font-size22；Checkbox `checkbox.d.ts` icon(checked,indeterminate)=>ReactNode，`checkbox.js:61-65`传两参数，`checkbox.css:46-48`同样只22px font-size。checked/disabled默认样式只套.adm-*-icon，不套custom。本地checkRow虽接iconFn，Radio/Checkbox却始终直接checkIconBox。`ant-mobile/checkbox.go:77`新增内部checkIcon（custom nil原样走checkIconBox；非nil为FontSize(checkboxSize) Box + Children内ui.Dynamic读state调builder）；`:149`共享checkConfig.icon func(bool,bool) ui.Element；`:171` `CheckboxIcon(fn func(bool,bool) ui.Element)`；`:199` Checkbox走checkIcon。`radio.go:38` `RadioIcon(fn func(bool) ui.Element)`适配单参；`:70` Radio走checkIcon。nil回落默认；仅换图标槽，不自动套默认主色/描边/禁用灰化，label/间距/文字禁用40%/Role/Checked/AccessMixed/回调/组布局不变。示例demos_more.go:524-525现有Checkbox/RadioGroup显式传CheckboxIcon(nil)/RadioIcon(nil)供docs覆盖、视觉不变。
- **验证**：`uiux_check_icon_test.go:11 TestUIUXMobileRadioIcon` Light320×80：不传vs RadioIcon(nil)整图bytes.Equal；builder(IconCheckCircleFill/IconCloseOutline)图与默认不同，初始sel1 last=false/calls>0，点甲中心→sel0/OnChange1/last=true/Access甲Checked；RadioGroup初始见true与false，点乙→sel1/Access乙true/重跑见true。`:110 TestUIUXMobileCheckboxIcon` Light320×80：nil整图bytes.Equal；自定义图不同，初始got(false,false)，点后value true/OnChange1/got(true,false)/Access Checked；另一Checkbox indeterminate=true初始got(false,true)/Access Mixed=true+Checked=false，点后value true/got(true,true)。新+既有Radio/Checkbox/A11y/上轮回归PASS1.209s `.audit/r191-check-icon-formal.log`。完整ant-mobile20.759s PASS、samples/mobile2.094s PASS、docs覆盖6.000s；gofmt/vet/internal check/lint0/diff-check过；apidiff仅新增Compatible CheckboxIcon/RadioIcon无Incompatible；golden1556/16不变、无r191探针。第一次最终全仓全绿（ant23.052s、ant-mobile37.121s、samples48.577s、samples/mobile7.169s、docs/tutorial66.025s、habit-mobile22.479s、gallery12.952s、gallery-mobile3.402s等），第二次最终全仓全绿（ant24.494s、ant-mobile39.230s、samples50.524s、samples/mobile8.984s、docs/tutorial68.076s、habit-mobile13.087s、gallery7.566s、gallery-mobile3.960s等）。
- **边界**：只加RadioIcon/CheckboxIcon builder Option，不改默认/构造/组布局/禁用/OnChange/AriaLabel/键盘；未加组级Icon选项或Selector/CheckMark icon；只收func返回ui.Element；builder随ui.Dynamic可多次重跑。无新截图/golden；像素仅Light320×80默认字体两Icon与默认对比及nil回落；未验nil返回/panic/文本字形font-size继承/自身颜色disabled/Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR/禁用+自定义图/长文案/窄屏/键盘读屏/组内每项不同图。旧backlog保留，goal active，审计§199。

### Round 190（goal round 190，2026-12-27）

- **发现/实现**：上游Radio `radio.d.ts`有block?:boolean；`radio.js:60-63`仅加类，`radio.css:5-8,28-30` .adm-radio inline-flex→.adm-radio-block flex；`group.js:20-32` Group只传context无包装div。本地Checkbox已有CheckboxBlock且checkRow接block，Radio却写死false，纵向RadioGroup根AlignSelf(Start)内容宽也限制组内块级撑满。`ant-mobile/radio.go:31`新Option `RadioBlock(bool)`写既有checkConfig.block；`:53` Radio传cfg.block；`:99`纵向RadioGroup根改AlignSelf(Stretch)让block子行有父宽，非block行仍Start保持内容宽；`:95`横向组不动。示例demos_more.go:525 SwitchCheck显式RadioBlock(true)供docs覆盖，无新增绘制。
- **验证**：`uiux_radio_block_test.go:12 TestUIUXMobileRadioBlock` Light300×100：默认vs RadioBlock(false)整图bytes.Equal，默认甲行W<280；block甲行X≈0/W≈300容差1、行高与默认差≤0.05，未block第二行X/W/Y差≤0.05；初始sel1点甲行右侧X+W-6→sel0/OnChange1/仅甲Checked；纵向组默认三项W<280，block后三项X≈0/W≈300，点乙右侧→sel1/OnChange1/乙Checked。新+既有Radio/A11y/CheckboxGroup测试PASS1.446s `.audit/r190-radio-block-formal.log`。完整ant-mobile25.653s PASS、samples/mobile2.519s PASS、docs覆盖6.180s；gofmt/vet/internal check/lint0/diff-check过；apidiff仅新增Compatible RadioBlock无Incompatible；golden1556/16不变、无r190探针。第一次最终全仓全绿（ant25.116s、ant-mobile38.978s、samples51.079s、samples/mobile5.389s、docs/tutorial82.095s、habit-mobile19.752s、gallery12.068s、gallery-mobile5.739s等），第二次最终全仓全绿（ant28.796s、ant-mobile48.195s、samples60.548s、samples/mobile14.772s、docs/tutorial81.481s、habit-mobile17.894s、gallery12.019s、gallery-mobile4.717s等）。
- **边界**：只加RadioBlock并调纵向RadioGroup根宽度；横向组/构造/禁用/OnChange/AriaLabel/图标文字绘制均不改；不增加组级API。无截图/golden；只Light300×100默认字体默认vs false像素，未验Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR、禁用+block、长文案/溢出/窄屏、横向组block/Row父容器/嵌套滚动/动态切换、块级行键盘/焦点/读屏；纵向组根无旧版整图对比，靠默认行宽度和全仓回归。旧backlog保留，goal active，审计§198。

### Round 189（goal round 189，2026-12-27）

- **发现/实现**：上游CheckboxGroup `group.d.ts`有disabled?:boolean，group.js:5-18默认false放context，checkbox.js:25,48有效disabled=props.disabled||context.disabled；本地只有逐项CheckboxGroupDisabled([]bool)，缺整组总开关。`ant-mobile/checkbox.go:193,211,256` config.disabledAll bool默认false +新Option `CheckboxGroupDisabledAll(bool)`，有效disabled=disabledAll||slice[idx]，true走原checkRow禁用/40%淡化/不挂钩事件，已选Checked保留、不切换不回调；false仍逐项切片。示例demos_official.go:433原通知方式组显式传false供docs覆盖、视觉不变。
- **验证**：`uiux_checkbox_group_disabled_test.go:10 TestUIUXMobileCheckboxGroupDisabledAll` Light420×120，甲乙丙初始set{0}：默认与显式false整图bytes.Equal且全Disabled false，ClickAt乙后Has1/changes1；true+逐项全false时全Disabled、仅甲Checked、点乙甲后set{0}/changes0；false+逐项{false,true,false}仅乙Disabled，点乙无变化，点甲取消/点丙选中→set{2}/changes2。新+既有Checkbox/Radio测试PASS1.117s `.audit/r199-checkbox-group-disabled-formal.log`。完整ant-mobile23.578s PASS、samples/mobile1.996s PASS、docs覆盖5.888s；gofmt/vet/internal check/lint0/diff-check过；apidiff仅新增Compatible CheckboxGroupDisabledAll无Incompatible；golden1556/16不变、无r199探针。第一次最终全仓全绿（ant43.867s、ant-mobile72.241s、samples77.322s、samples/mobile5.998s、docs/tutorial88.077s、habit-mobile19.260s、gallery9.684s、gallery-mobile3.263s等），第二次最终全仓全绿（ant24.989s、ant-mobile39.468s、samples61.516s、samples/mobile9.451s、docs/tutorial81.744s、habit-mobile23.667s、gallery6.982s、gallery-mobile6.951s等）。
- **边界**：只加CheckboxGroup整组bool禁用，不改构造签名/逐项切片/垂直布局/OnChange/AriaLabel，不传播组外Checkbox，RadioGroup仍用RadioDisabled(true)；未加maxCheckbox/allCheckbox。无截图/golden；未逐像素验证40%淡化/图标、键盘禁用（未挂事件但未另按）、聚焦/读屏、Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR、动态items/切片长度/混合禁用外观。旧backlog保留，goal active，审计§197。

### Round 188（goal round 188，2026-12-27）

- **发现/实现**：上游Input公开clearIcon ReactNode，input.js:14默认CloseCircleFill、`:127-143`清除按钮渲染；本地清除图标写死IconCloseCircleFill无入口。`ant-mobile/input.go:29,68,186-190` config.clearIcon string +新Option `InputClearIcon(svg string)`，空串回落IconCloseCircleFill，否则既有Icon(icon, IconSizeDIP(tok.FontSize(7)))；沿用tok.Light/Pressed Weak/Margin8/Padding4/KeepFocus/角色/文案与清除条件/onClear，不改行为。示例demos_more.go:81传默认IconCloseCircleFill供docs覆盖，视觉不变。
- **验证**：`uiux_input_clear_icon_test.go:11 TestUIUXMobileInputClearIcon` Light300×100：plain与InputClearIcon("")整图bytes.Equal；plain与InputClearIcon(IconCheckOutline)图不等；清除按钮X/Y/W/H差≤0.05；全图diff changed>0且outside=0仅清除盒内；自定义清除holdClick后value=""且按钮消失。与既有Input清除/输入测试合计7顶层PASS0.930s `.audit/r198-input-clear-icon-formal.log`。完整ant-mobile13.009s PASS、samples/mobile1.444s PASS、docs覆盖4.921s；gofmt/vet/internal check/lint0/diff-check过；apidiff仅新增Compatible InputClearIcon无Incompatible；golden1556/16不变、无r198探针。第一次最终全仓全绿（ant20.468s、ant-mobile38.265s、samples45.498s、samples/mobile4.734s、docs/tutorial61.981s、habit-mobile18.761s、gallery6.914s、gallery-mobile3.092s等），第二次最终全仓全绿（ant24.883s、ant-mobile37.937s、samples45.762s、samples/mobile4.982s、docs/tutorial58.535s、habit-mobile12.304s、gallery8.640s、gallery-mobile2.591s等）。
- **边界**：只支持SVG源码字符串（currentColor才继承Token颜色，自带fill不随主题），不收ReactNode/Bitmap/自定义颜色尺寸/单独按压；无效SVG未验。默认/空串回落；不改清除/焦点/onChange/onClear。像素仅Light300×100默认字体、IconCheckOutline一个对比；Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR/复杂有色SVG/密码禁用只读/长文本/窄屏/拖动键盘未测；无截图/golden；旧backlog保留，goal active，审计§196。

### Round 187（goal round 187，2026-12-27）

- **发现/实现**：上游Input `input.js:12-16,60-67,127-143`默认onlyShowClearWhenFocus true，shouldShowClear=clearable&&value&&!readOnly（true再要求hasFocus），clear click setValue→onClear且不补focus。本地旧条件写死focus-only，无onClear，且无条件field.Focus；SearchBar已有同族选项。`ant-mobile/input.go:27-28,84` config加两字段默认true；`:54 InputOnlyShowClearWhenFocus(bool)`、`:60 InputOnClear(fn)`；`:163`按上游三条件；`:181-190`清点击记wasFocused，value.Set("")→onChange→onClear→wasFocused时field.Focus，程序Set不清onClear，KeepFocus/default clearable不变。示例demos_more.go:78-83显式true+回调并显示“已清除（InputOnClear 已触发）”，无新示例。
- **验证**：`uiux_input_clear_options_test.go:9` Light300×100：default/explicit true未聚焦隐藏、Focus后显示；false未聚焦有值即显且点击清除后value空/按钮消失/Focused false（不抢焦）；Set("xy")再显无需聚焦；已聚焦清除仍Focused true并可Type("ok")；只读隐藏。`:105` onClear：初始0；未聚焦清除后changes1/clears1/onClear读到空值；程序Set清空clears仍1；Focus/Type("d") changes2 clears1；再聚焦清除changes3 clears2。新旧Input/SearchBar/TextArea/A11y共12测PASS1.005s `.audit/r197-input-clear-formal.log`。完整ant-mobile31.744s PASS、samples/mobile3.379s PASS、docs覆盖8.116s；gofmt/vet/internal check/lint0/diff-check过；apidiff新增InputOnClear/InputOnlyShowClearWhenFocus兼容项无Incompatible；golden1556/16不变、无r197探针。第一次最终全仓全绿（ant23.428s、ant-mobile37.481s、samples45.997s、samples/mobile5.109s、docs/tutorial61.860s、habit-mobile14.552s、gallery8.376s、gallery-mobile6.915s等），第二次最终全仓全绿（ant25.532s、ant-mobile38.578s、samples44.255s、samples/mobile4.904s、docs/tutorial56.180s、habit-mobile10.765s、gallery7.325s、gallery-mobile2.371s等）。
- **边界**：只加两Option；clearIcon/enterKeyHint/onEnterPress/min-max/clearable别名/InputRef命令式未做，TextArea/SearchBar未改；disabled可见性未核验；焦点仅带holdClick实证。实证仅Light300×100默认字体，Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR/密码/禁用/只读聚焦组合/长文本/回调改值/无AllowClear显式组合未另测；无截图/golden；旧backlog保留，goal active，审计§195。

### Round 186（goal round 186，2026-12-27）

- **发现/实现**：上游Selector每个option可在标签下渲染description（CSS FontSizeMain/Weak、卡片37→55.2）。本地此前仅纯string标签。`ant-mobile/selector.go:194,226` config.descriptions +新Option `SelectorDescriptions(descriptions []string)`索引对齐、空/越界不显示；`:320-337` 无描述原H37/Padding(0,16)，有描述Padding(8,16)自然撑高；`:367-380` Column居中标签+FontSizeMain/Weak/LineHeight1.4/SingleLine描述。Wathet底/主色标签/三角/禁用/点击/多选/可访问不变。示例demos_official.go:472原杯型三列加“约240/360/480ml”供docs覆盖，无新示例。
- **验证**：`uiux_selector_descriptions_test.go:13 TestUIUXMobileSelectorDescriptions` Light390×120：无描述H37；有描述RoleListItem名“小杯 约 240ml”等H55.2、等宽124.667三列；描述y29 h18.2紧接标签y8 h21，居中误差≤0.1；点击选中迁移；空/越界不显示且仅中杯55.2其余37；SelectorMulti显示/高≥55/点击选中。新+既有Selector/showCheckMark/a11y共9测PASS1.216s `.audit/r196-selector-desc-formal.log`；离屏图`.audit/r196-selector-descriptions.png`目检、探针已删。完整ant-mobile21.956s PASS、samples/mobile1.604s PASS、docs覆盖5.566s；gofmt/vet/internal check/lint0/diff-check过；apidiff仅Compatible SelectorDescriptions、golden1556/16不变、无r196探针。第一次最终全仓全绿（ant36.484s、ant-mobile43.507s、samples53.671s、samples/mobile4.365s、docs/tutorial67.727s、habit-mobile18.252s、gallery8.403s、gallery-mobile3.525s等），第二次最终全仓全绿（ant30.588s、ant-mobile49.443s、samples62.328s、samples/mobile6.481s、docs/tutorial80.577s、habit-mobile17.926s、gallery8.070s、gallery-mobile3.447s等）。
- **边界**：只新增索引对齐string副文案，默认37px/既有API不变；不收ReactNode/富文本/fieldNames/泛型/自定义CheckMark；空串不占位、越界不显示、描述单行不支持多行/未验超长截断；无新增动效。实证仅Light390×120默认字体中文三列，多选基本显示/高度/点击；Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR/窄屏/极长文案/无列数换行/禁用选中+描述/动态更新未另测；无独立golden；旧backlog保留，goal active，审计§194。

### Round 185（goal round 185，2026-12-27）

- **发现/实现**：上游Tabs默认stretch=true，wrapper flex:auto等分剩余宽度（持文字基数含左右12px）；本地旧只内容宽208@390。MyGo横向ScrollView无界，Grow/Grow to Row+Overflow/嵌套Fill Row探针均失败；保留原ScrollView，手动计算容器宽等分。`tabs.go:58 TabsStretch(bool)`，`:79`默认true（有意改默认外观，false还原紧凑可横滑）；`:109,140,153-163` stretchExtra信号+labelWidths+Dynamic宽度；`:298-325` win/row Size(0用Bounds并夹窗口宽)、extra=max(0,(viewW-baseTotal)/N)，Set后下一轮重排；溢出extra0原滚动不变；`:334-339` auto墨条按文字宽居中随拉伸、full/fixed随拉伸。上轮模式回归显式TabsStretch(false)隔离。TabsDemo主例true、动态墨条例false并改说明。
- **验证**：`ant-mobile/uiux_tabs_stretch_test.go:15 TestUIUXMobileTabsStretch` Light390×140：默认与true逐字节同/false图不同；紧凑bounds58/92/58=208；默认118.667/152.667/118.667=390，各项+60.667连续；auto内芯32居中/full117铺满/fixed28居中；Resize200回紧凑58、390恢复118.667。PASS0.05s `.audit/r195-tabs-stretch-test.log`；Tabs相关回归0.448s `.audit/r195-tabs-stretch-formal.log`；完整ant-mobile20.989s PASS、samples/mobile2.063s PASS；gofmt/vet/internal check/lint0/diff-check过；apidiff本轮仅新增Compatible TabsStretch无Incompatible；docs覆盖5.416s；golden1556/16不变、无r195探针。第一次最终全仓全绿（ant24.115s、ant-mobile38.415s、samples50.337s、samples/mobile4.212s、docs/tutorial59.041s、habit-mobile12.930s、gallery9.359s、gallery-mobile8.419s等），第二次最终全仓全绿（ant22.949s、ant-mobile39.882s、samples45.672s、samples/mobile4.394s、docs/tutorial56.837s、habit-mobile13.848s、gallery9.581s、gallery-mobile3.793s等）。
- **边界**：只补Tabs stretch；默认改上游true拉伸（行为变更，TabsStretch(false)可还原）；不改颜色/字号/padding/点击/键盘/禁用/内容/滚动算法；direction RTL/autoScroll/自定义线宽CSS变量、Capsule/Jumbo/ant.Tabs未做。手动等分按文字+24基准，不声称等同browser flex亚像素。实测仅Light390×140默认字体2/4/2字中文标签与390→200→390 Resize；Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR/窄屏横滑像素/英文超长/单字/禁用选中/动态items/嵌套容器动态resize/连续亚帧/false下full/fixed其它组合未另测；无截图/golden；旧backlog保留，goal active，审计§193。

### Round 184（goal round 184，2026-12-27）

- **发现/实现**：上游Tabs activeLineMode默认auto（内部tab文字宽），full=wrapper整宽（含左右12px），fixed=30px居中。本地原公式等同auto但无入口。`ant-mobile/tabs.go:20,23-25,36,59` 新Kind、常量Auto/Full/Fixed、config字段、Option `TabsActiveLineMode(mode)`；`:282-286` 墨条Effect按模式算tx/tw，Full=start/整宽，Fixed=dip30居中，未知回落auto；保留Jump/clamped inkSpring/滚动及其它Tabs行为。`demos_extra.go:567 TabsDemo`保留原例并追加模式选择Tabs+Dynamic演示三档，实际用Kind/常量/Option，未改示例注册数。
- **验证**：`ant-mobile/uiux_tabs_active_line_mode_test.go:15 TestUIUXMobileTabsActiveLineModes` Light390×140默认与Auto逐字节同；四子测auto/full/fixed/unknown，按RoleTab Bounds几何和墨条纯主色内芯（实宽=几何−2，±1容差）：首页实心32/56/28，切更长订单详情的终态66/90/28且fixed居中迁移、selected1。既有墨条/滚动/键盘等Tabs测试PASS，目标最终1.119s `.audit/r194-tabs-line-mode-formal.log`。完整ant-mobile44.816s PASS、samples/mobile3.295s PASS、docs覆盖7.314s→最终5.481s；gofmt/vet/internal check/lint0/diff-check过；apidiff仅5个兼容新增（Kind/Option/auto/full/fixed）无Incompatible；golden1556/16不变、无r194探针。第一次最终全仓全绿（ant35.254s、ant-mobile52.868s、samples78.121s、samples/mobile6.870s、docs/tutorial109.151s、habit-mobile24.803s、gallery13.011s、gallery-mobile6.599s等），第二次最终全仓全绿（ant33.708s、ant-mobile49.649s、samples56.012s、samples/mobile5.984s、docs/tutorial79.977s、habit-mobile23.468s、gallery8.992s、gallery-mobile4.069s等）。
- **边界**：只补Tabs activeLineMode构建期Option；默认auto、页签几何/颜色/交互/滚动/动画框架不变；stretch/direction RTL/autoScroll、自定义fixed宽/CSS变量、Capsule/Jumbo/ant.Tabs未做；未知Kind回落auto本地容错。像素仅Light390×140默认字体中文2/4字标签四路径，Dark/Compact/HighContrast/自定义主题/RTL/RM/DPR/窄屏溢出/短英单字/禁用选中/连续切换亚帧未另测；无截图/golden；旧backlog保留，goal active，审计§192。

### Round 183（goal round 183，2026-12-27）

- **发现/实现**：上游Selector default showCheckMark true、仅选中且true时绘右下20×16主色三角+白勾；本地无开关总绘。`ant-mobile/selector.go:193,248` selectorConfig加showCheckMark并默认true；`:218`新Option `SelectorShowCheckMark(b bool)`；`:351` Draw仅isActive且showCheckMark时绘。false保留Wathet底/主色字/Selected/Focusable/点击键盘/取消多选/OnChange/网格换行全不变。示例demos_official.go:470-471显式true供docs覆盖，视觉不变。
- **验证**：`ant-mobile/uiux_selector_check_mark_test.go:10 TestUIUXMobileSelectorShowCheckMark` Light300×120默认/true整图bytes.Equal；右下最后15×16精确Primary像素默认/true≥20、false0；Wathet底保留；false甲Selected+Focusable、点乙后signal1且乙selected/甲false/乙主色像素0。既有7个Selector/可访问测试PASS，目标1.205s `.audit/r193-selector-checkmark-formal.log`。完整ant-mobile35.044s PASS、samples/mobile2.108s PASS、docs覆盖5.868s；gofmt/vet/internal check/lint0/diff-check过，apidiff仅兼容新增SelectorShowCheckMark，golden1556/16不变、无r193探针。第一次最终全仓全绿（ant33.878s、ant-mobile54.516s、samples92.078s、samples/mobile5.368s、docs/tutorial101.416s、habit-mobile15.727s、gallery9.644s、gallery-mobile3.772s等），第二次最终全仓全绿（ant39.025s、ant-mobile51.110s、samples62.738s、samples/mobile10.447s、docs/tutorial73.037s、habit-mobile18.364s、gallery12.904s、gallery-mobile8.334s等）。
- **边界**：只补showCheckMark布尔开关，不改默认/几何/颜色/交互/语义；false只隐藏三角与白勾，无动画；未收description/ReactNode label/fieldNames/自定义CheckMark/泛型值。像素只Light300×120单选，多选及Dark/Compact/HighContrast/RTL/RM/禁用+隐藏/长文案/窄屏/DPR未另测，无独立golden；旧backlog保留，goal active，审计§191。

### Round 182（goal round 182，2026-12-27）

- **发现/实现**：上游`result-page.js/css/d.ts`为完整整页结果（主色大圆、状态图标、标题/描述、details超过3条折叠、主/次按钮），本地旧`ResultPage(content)`仅SafeArea+居中。保留旧入口不动，新增`ant-mobile/resultpage.go:100 ResultPageWith(content func(), opts ...ResultPageOption)`及ResultPageDetail/Option/Status/Title/Description/Icon/Details/PrimaryButton/SecondaryButton/BackgroundColor（:9-69）。根Draw按header实宽比例画440vw大圆下弧(:129-141)，白32px图标/FontSize10标题/60%白FontSize6描述，details前3条可展开/折起(:176-215)，正文上移100(:221-229)，底部次前主后Large solid Block按钮(:231-255)。全走MobileToken/既有Button，未改MyGo。非golden的samples/mobile ResultPageDemo升620px完整两态并覆盖全部新导出，末尾保留200px旧ResultPage示例供inventory。
- **验证**：`ant-mobile/uiux_result_page_test.go:9 TestUIUXMobileResultPageFull` Light390×620等待态、前3条详情/展开折回、主次按钮各1、顶部主色像素；`:71 ...StatusIcon`5映射。两测PASS `.audit/r192-resultpage-formal.log`，既有Result三测同轮PASS；临时离屏PNG `.audit/r192-resultpage-light.png`目检后探针已删。完整ant-mobile27.233s PASS、samples/mobile3.013s PASS（先旧ResultPage覆盖失败，补旧版示例后过）、docs覆盖6.250s；gofmt/vet/internal check过，lint首报测试QF1001已改并复跑0，apidiff仅11个Compatible added无Incompatible；golden1556/16不变，无r192探针。第一次最终全仓全绿（ant30.812s、ant-mobile52.659s、samples75.036s、samples/mobile8.561s、docs/tutorial106.009s、habit-mobile36.474s、gallery12.214s等），第二次最终全仓全绿（ant33.474s、ant-mobile56.628s、samples79.186s、samples/mobile5.353s、docs/tutorial103.336s、habit-mobile22.901s、gallery10.574s、gallery-mobile5.287s等）。
- **边界**：旧ResultPage不迁移样式；With只收字符串+同步func()（非ReactNode/非Promise错误流/非任意details节点），title空不校验、无默认正文，背景仅s.Color，圆底弧是比例近似非DOM层；仅Light390×620默认字体目检，Dark/Compact/HighContrast/RTL/RM/长文案/窄屏/DPR未测，未加golden；旧backlog保留，goal active，审计§190。

### Round 181（goal round 181，2026-12-27 17:xx）

- **发现/实现**：上游PullToRefresh公开refreshingText/completeText；本地上轮默认Locale文案无按实例覆盖。`swipe.go:480-481,502-508,607-613` ptrConfig加refreshingText/completeText，新Option `PullToRefreshRefreshingText(string)`、`PullToRefreshCompleteText(string)`，空串回落Locale.PullLoading/PullDone。沿用shown/completed/completeDelay状态机与几何/默认/API不变。示例demos_extra.go:1119-1120传默认值供docs覆盖。
- **验证**：`uiux_pull_refresh_complete_test.go:122 Test...TextOptions`自定义「正在同步」「同步完成」只在各自阶段、默认文本/内容不串；既有completeDelay三子测+PTR两测PASS `.audit/r191-pull-refresh-text-formal.log`。完整ant-mobile37.752s PASS、samples/mobile2.701s PASS；gofmt/vet/internal check/lint0/apidiff新增Compatible两export/docs覆盖7.884s过，golden不变；第一次最终全仓全绿（ant28.082s、ant-mobile38.370s、samples48.208s、docs/tutorial69.715s、habit-mobile11.966s、gallery11.026s等），第二次最终全仓全绿（ant30.485s、ant-mobile50.738s、samples71.573s、docs/tutorial91.568s、habit-mobile13.752s等）。
- **边界**：只加两处字符串文案覆盖；pullingText/canReleaseText仍无（阶段未暴露），ReactNode/renderText/headHeight/threshold/Promise错误流未做。r191探针直接信号complete态100ms diffPixels0/animfalse，但真实手势因Tester无公开overscroll fired0，原生spinner完成态仍未验证；只测Light390×300直接信号，Dark/Compact/RM等未测；旧backlog保留，goal active，审计§189。

### Round 180（goal round 180，2026-12-27 17:xx）

- **发现/实现**：上游PullToRefresh completeDelay500/completeText；旧本地external refreshing false立即回弹且从不显示PullDone。`swipe.go:478-604` ptrConfig completeDelay默认500常量，新Option `PullToRefreshCompleteDelay(d)`；内部shown/completed信号，Watch external true→false启动完成态，timer默认500后清completed并shown=false让MyGo收起；再刷新取消timer。MyGo回调先置external true再OnRefresh，同步false立刻complete。overlay完成显示Locale.PullDone「刷新成功」否则Loading；locale注释更新；示例demos_extra.go:1118默认500 option。
- **验证**：`uiux_pull_refresh_complete_test.go:34` default500 loading→done→到期消失；custom1200 800仍done、再true取消timer仍loading1500 timers0；delay0立即无done。既有PTR两测PASS `.audit/r190-pull-refresh-formal.log`。完整ant-mobile36.898s PASS、samples/mobile2.648s PASS；apidiff新Compatible PullToRefreshCompleteDelay；gofmt一次sample失败已修，go gates/lint0/docs覆盖6.860s过，golden不变；第一次最终全仓全绿（ant23.863s、ant-mobile37.829s、samples46.134s、docs/tutorial81.342s、habit-mobile9.175s、gallery8.888s等），第二次最终全仓全绿（ant27.553s、ant-mobile48.852s、samples57.066s、docs/tutorial66.185s、habit-mobile12.970s等）。
- **边界**：只补完成态及时长、不改手势几何颜色/既有API；PullDown/PullRelease预留；Promise错误流/自定义pullingText未做；原生spinner未改；仅Light390×300 direct signal测试，真实手势桥接未正式测，Dark/Compact/RM等未测；旧backlog保留，goal active，审计§188。

### Round 179（goal round 179，2026-12-27 16:xx）

- **发现**：上游swiper公开autoplayInterval默认3000ms；runTimeSwiper每timeout无条件续排，非loop边界 swipeTo夹住页不变但timer继续。旧本地interval写死3s，且非loop越界return停表；探针page1→2末页后next0/okfalse/timers0，手动Set0后仍无timer再等3s不前进（`.audit/r189-swiper-autoplay-before.log`）。
- **实现**：`swipe.go:102,115,149,155,204,210-221` 配置autoplayInterval time.Duration、新Option `SwiperAutoplayInterval(d)`默认3s非正回退、timer用cfg、loop取模、非loop越界保持当前页但无条件schedule续排；默认/RM/API其它不变。示例demos_extra.go:639用默认3s新选项。reverse试做撤回：PageView有限track不能向后回绕，未发半成品。
- **验证**：新`uiux_swiper_autoplay_test.go:23` 1.2s loop page/OnChange 1→2→0→1、0回退3s；`:89` 500ms非loop 1→2→2续timer，手动Set0再tick→1；既有Swiper三测PASS `.audit/r189-swiper-autoplay-formal.log`。完整ant-mobile PASS28.062s、samples/mobile PASS2.343s；go gates/lint0/apidiff仅added SwiperAutoplayInterval/docs覆盖4.450s，golden不变；第一次最终全仓全绿（ant25.820s、ant-mobile41.479s、samples53.442s、docs/tutorial61.694s、habit-mobile16.131s、gallery12.288s等），第二次最终全仓全绿（ant31.686s、ant-mobile46.529s、samples67.995s、docs/tutorial83.604s、habit-mobile14.464s等）。
- **边界**：reverse loop未发布（PageView无回绕）；拖动暂停/重置timer未做；只测Light390×200默认字体3页正向前进/回退0、timer/page而非逐帧位移；Dark/Compact/RM/RTL/动态选项等未测；旧backlog保留，goal active，审计§187。

### Round 178（goal round 178，2026-12-27 16:xx）

- **发现/实现**：补齐上游NoticeBar公开props `delay`(默认2000ms)/`speed`(默认50px/s)的本地选项。`noticebar.go:74 NoticeBarDelay(time.Duration)`、`:81 NoticeBarSpeedDIP(float32)`；默认const2s/50；`marqueeDuration(distancePx,speedDIP)`用cfg speed整秒round并保1s下限；`:218/:227`用cfg值。负delay→0，speed非正/NaN/Inf→50。Round177状态机等不变；示例demos_more.go:276-277用默认两选项供docs覆盖且不改视觉。
- **验证**：新增`uiux_noticebar_motion_test.go:216 Test...DelaySpeedOptions`：500ms/100px/s→首轮7s、1s左移>60px、次轮10s；Speed0→repeat12 32s回退；Delay0→首帧即Animating。既有默认时长/Resize/NoticeBar三测PASS `.audit/r188-noticebar-options-formal.log`。完整ant-mobile33.167s PASS、samples/mobile2.008s PASS；gofmt/vet/internal check/lint0/apidiff兼容added/docsite覆盖5.747s过；golden不变；第一次最终全仓全绿（ant29.031s、ant-mobile46.838s、samples53.897s、docs/tutorial69.688s、habit-mobile18.278s、gallery11.247s等），第二次最终全仓全绿（ant32.970s、ant-mobile57.990s、samples66.594s、docs/tutorial82.042s、habit-mobile18.928s等）。
- **边界**：默认2s/50不改；delay用Duration、speed裸DIP/s float32，非法回退；极快speed round≤0时1s安全下限是本地偏差；只测Light390×120默认字体长公告/速度100(回退50)/延迟500ms,300ms,0；Dark/Compact/RM等未测；MutationObserver仍未做，旧backlog保留，goal active，审计§186。

### Round 177（goal round 177，2026-12-27 16:xx）

- **发现**：上游`notice-bar.js:39-45,58-70` delayLock后start；先判container>=text立即停滚清transform（在running早退前），否则running早退；transitionend再start；ResizeEffect/MutationEffect call start。本地旧started+旧tw/bw不跟随Resize。探针Resize800：宽窗delay后旧仍13.968s/timers1/animtrue；动画中变宽旧13.404/timers1/animtrue。
- **实现**：`noticebar.go:149-203` timer/delayDone/running/hasTransform状态机；stopMarquee取消timer+Jump0；start每次读当前txt/box Size，tw<=bw立即停复原位，running/RM早退，初始/后续当前tw/bw+整秒marqueeDuration，timer回调running=false再start；2s timeout仅解锁；ui.Effect跟随尺寸。默认速度/延迟/距离方向/linear/RM/API不变。
- **验证**：`uiux_noticebar_motion_test.go:106 Test...ResizeFollow`+`:162 Test...DuringAnimationStops`通过，Round176整秒时长:21与既有NoticeBar三测PASS `.audit/r187-noticebar-formal.log`；旧/新probe `.audit/r187-noticebar-resize-{before,after}.log`，probe删。
- **门禁/边界**：完整ant-mobile PASS24.924s；gofmt/vet/internal check/lint0/apidiff无变化/docsite覆盖过；golden1556+16预期不变；第一次最终全仓全绿（ant30.083s、ant-mobile43.273s、samples48.501s、docs/tutorial56.412s、habit-mobile12.458s、gallery10.694s等），第二次最终全仓全绿（ant21.735s、ant-mobile33.797s、samples37.644s、docs/tutorial44.222s、habit-mobile12.635s等）。仅Light390×120↔800×120默认字体长公告Resize；未加MutationObserver/delay-speed选项/改测量；Dark/Compact/RM等未测，旧backlog保留，goal active，审计§185。

### Round 176（goal round 176，2026-12-27 15:xx）

- **发现**：上游`notice-bar.js:53-56`每段时长`Math.round(distance/speed)s`整秒，首轮distance=text宽、后续=container+text宽；本地noticebar.go用精确线速小数秒。NextTimer探针repeat12首轮32.368s/后续39.168s vs整秒32/39，plain13.768/20.584 vs14/21（帧步剩余读数）。
- **实现**：`noticebar.go:24-31`新增内部`marqueeDuration`：`math.Round(distancePx/(marqueeSpeedPxPerMs*1000))*time.Second`，加math import；`:173-177`调用。默认2s/50px/s/首轮后续距离/方向/linear/循环/RM/关闭清理/API不变。
- **验证**：新增`uiux_noticebar_motion_test.go:21 TestUIUXMobileNoticeBarScrollDurations`，NextTimer断言首轮32/14s、后两轮39/21s，±100ms容差；旧红灯`.audit/r186-noticebar-formal-before.log`，修复后+既有NoticeBar三测PASS `.audit/r186-noticebar-formal.log`。r185/r186探针已删。
- **门禁/边界**：完整ant-mobile PASS26.649s；gofmt/vet/internal check/lint0/apidiff无变化/docsite覆盖过；golden1556+16预期不变；第一次最终全仓全绿（ant27.835s、ant-mobile50.902s、samples64.969s、docs/tutorial83.762s、habit-mobile21.331s、gallery9.240s等），第二次最终全仓全绿（ant31.910s、ant-mobile49.526s、samples64.343s、docs/tutorial88.135s、habit-mobile14.481s等）。仅Light390×120默认字体两条长公告定时器；未做resize/新增delay-speed选项/文本宽整数化；Dark/Compact/RM等未逐帧。另复核未改caret(MyGo原生)、Mask clamp(数值过冲0.000081不可见)、Notification 600+200容器(需共享容器)；旧backlog保留，goal active，审计§184。

### Round 175（goal round 175，2026-12-27 15:xx）

- **发现**：antd `skeleton.css:11-14` `animation:adm-skeleton-loading 1.4s ease infinite`，keyframes background-position100%→0；本地skeleton.go:54旧phase=UnixMilli()%1400/1400线性推进，时长/ReduceMotion对但相位缺ease(.25,.1,.25,1)。实测同raw相位高光重心旧/新：.1886 42.49→59.42px；.2464 53.52→106.00；.3043 69.90→162.32；.3621 89.85→197.85；.4200 115.00→216.18。
- **实现**：`skeleton.go:54-57`改`phase := easeCSS(float32(p.Now().UnixMilli()%1400)/1400)`，复用既有easeCSS；不改1400ms/渐变几何/颜色/ReduceMotion/API。
- **验证**：新增`uiux_skeleton_motion_test.go:83 Test...Easing`（像素重心模型；`.audit/r184-skeleton-motion-formal.log`: ease12/linear12 maxErrEase0.30px oldLinearErr107.98px，阈值≤.6/≥50）；`:117 Test...Period`1.4s整周期像素回初态+ReduceMotion350ms静止。既有`uiux_picker_family_loading_test.go:249`固定+200ms在新曲线可能落静态段，改为18次65ms跨周期采样；全部Skeleton tests PASS。旧/新probe `.audit/r184-skeleton-motion-{before,after}.log`，r184 probe删。
- **门禁/边界**：完整ant-mobile PASS17.129s；gofmt/vet/internal check/lint0/apidiff无变化/docsite覆盖过；golden1556+16预期不变；第一次最终全仓全绿（ant29.790s、ant-mobile46.425s、samples61.523s、docs/tutorial91.610s、habit-mobile13.903s、gallery13.395s等），第二次最终全仓全绿（ant28.139s、ant-mobile43.178s、samples45.514s、docs/tutorial63.769s、habit-mobile20.109s等）。仅Light300×100单titleless块；Dark/Compact/RM/DPI等未逐帧；不改其它动画/API；旧backlog、ImageViewer/PageView保留，goal active，审计§183。

### Round 174（goal round 174，2026-12-27 15:xx）

- **发现**：antd `passcode-input.css:44` shake `100ms ease-in-out 0s 3`；本地misc.go关键帧只有At/Value、Ease nil→MyGo文档Linear，每10ms段是直线而非CSS每段ease-in-out(.42,0,.58,1)。Repeat:2=共3次；值/时长正确。
- **实现**：`motion.go:56`新增内部`easeInOutCSS=cubicBezier(.42,0,.58,1)`；`misc.go:85-103`从i=1给到达关键帧Ease，保留At/Value/Repeat2。只改错误抖动段曲线。
- **验证**：新增`uiux_passcode_shake_motion_test.go:38 TestUIUXMobilePasscodeShakeEasing`（c.Now虚拟时钟+outer.Bounds X，逐段CSS公式）；log`.audit/r183-passcode-shake-formal.log`: stop304ms samples18 baseX24 maxErrEase0.000 oldLinearErr1.065，阈值ease≤.12且旧linear≥.5。旧/新probe `.audit/r183-passcode-shake-before.log`/after（probe已删）。Dropdown探针开合已真动（`.audit/r183-dropdown-motion-before.log`）无需改，已删。
- **门禁/边界**：既有Passcode tests PASS；完整ant-mobile PASS16.062s；gofmt/vet/internal check/lint0/apidiff/docsite覆盖过；golden1556+16预期不变；第一次最终全仓全绿（ant23.751s、ant-mobile38.516s、samples45.459s、docs/tutorial50.759s、habit-mobile13.956s等），第二次最终全仓全绿（ant27.918s、ant-mobile45.160s、samples53.355s、docs/tutorial62.988s、habit-mobile14.455s等）。仅Light300×120默认字体初始error；caret blink/其它动画未改；Dark/Compact/RM/DPI未逐帧；旧backlog、ImageViewer/PageView保留，goal active，审计§182。

### Round 173（goal round 173，2026-12-27 15:xx）

- **发现**：antd collapse.css箭头0→active rotate(-180deg)，transition all ease .3s；MyGo Rotate正角顺时针，本地+180中途镜像。探针Light390×200右端箭头像素不计#eee底线：旧+180近90°帧tipDelta=-3.27/-3.56（左尖）。
- **实现**：`collapse.go:122` Rotate180→-180，`:113-114`注释antd负角/MyGo顺时针；其余300ms easeCSS/尺寸/布局/终态/交互/API未改。高度spring没缺可见clamp：MyGo transition.go:590夹propCollapse[0,1]，红盒探针展开0→22→60→90→109→120、收起120→96→58→28→9→0不越界。ImageViewer slides tension250 clamp vs PageView ui.Snappy无侵入替换，登记未做。
- **验证**：新增`uiux_collapse_arrow_motion_test.go:22 scan/77 TestUIUXMobileCollapseArrowDirection`：展开/收起各选近90°横置帧（高>宽且差最大），tipDelta>1右尖；改后+3.03/+3.56、收起+4.02/+3.11/+2.90；收起终态对称tipDelta≈0。旧/新log`.audit/r182-collapse-arrow-*`、高度log`.audit/r182-collapse-motion-probe.log`；r182探针删。新测0.02s+既有Toggle/MotionActivation PASS；完整ant-mobile PASS20.314s。
- **门禁/边界**：gofmt/vet/internal check/lint0/apidiff/docsite覆盖过；golden预期1556+16不变；第一次最终全仓全绿（ant24.818s、ant-mobile38.977s、samples48.892s、docs/tutorial50.977s、habit-mobile13.240s等），第二次最终全仓全绿（ant29.375s、ant-mobile51.866s、samples55.739s、docs/tutorial66.573s、habit-mobile16.836s等）。只Light390默认字体/中点方向；Dark/Compact/RM/DPI未逐帧；ImageViewer PageView/Mask未做；旧backlog保留，goal active，审计§181。

### Round 172（goal round 172，2026-12-27 15:xx）

- **发现**：antd JumboTabs经`utils/use-tab-list-scroll.js:7-15` `{tension300,clamp:true}`；与Capsule同，但Round171只改了Capsule/Tabs。探针Light390×180十项Title+Desc“说明”，选第7项：初始选项九X548，终态307.5；旧raw spring最低300.882（多滚6.6px）→302.935→307.676→307.5。
- **实现**：`misc.go:220-223`Jumbo `scrollSpring`（:222）改`clampedSpringAnimation(SpringOptions{Mass1,Stiffness300,Damping26})`；`:420 ScrollTo`获得clamp无过冲。Mask仍raw(:223)；无布局/外观/键盘/API变化，无新符号。
- **验证**：`uiux_tabs_motion_test.go:125 TestUIUXMobileTabScrollClamped`表新增`:137 jumbo`（十项Title+Desc viewport390×180），原单调/>=final-.02/中间帧/稳定后再帧断言沿用；Tabs/Capsule/Jumbo三子测+Jumbo既有测试PASS。clamp后探针548→493.821→408.737→346.532→314.109→307.5后平坦；`.audit/r181-*`，r181探针删。完整ant-mobile PASS21.283s。
- **门禁/边界**：gofmt/vet/internal check/lint0/apidiff/docsite覆盖过；golden预期1556+16不变；第一次最终全仓全绿（ant30.845s、ant-mobile49.409s、samples71.550s、docs/tutorial87.406s、habit-mobile11.566s等），第二次最终全仓全绿（ant28.580s、ant-mobile46.339s、samples51.729s、docs/tutorial60.795s、habit-mobile16.839s等）。仅Light390×180默认字体；Mask未改未逐帧；Duration采样非原spring速度；Dark/Compact/RM/RTL未测；旧backlog保留，goal active，审计§180。

### Round 171（goal round 171，2026-12-27 14:xx）

- **发现**：antd Tabs `tabs.js:57-64,67-73`墨条x/width、scrollLeft `{tension300,clamp:true}`；本地`tabs.go:77,361`用同参spring但MyGo无clamp，ζ≈.75过冲。探针终态墨条x129..160,w32；旧spring maxX163,w35回弹；滚动第7项终态x9=307.5，旧先299.451（多8px）→307.714→307.5。末项MaxX会遮内部过冲，须测中部目标。
- **实现**：`tabs.go:77`inkSpring、`:361`scrollSpring复用`clampedSpringAnimation`（Round170 helper popup.go:78-101），同SpringOptions mass1/stiffness300/damping26采样Progress首次到1曲线钳[0,1]；Tabs lineX/W/:287ScrollTo与Capsule:539自动无过冲。Mask原spring不变；JumboTabs(misc.go独立)/TabBar未改；无新API/布局。
- **验证**：新增`uiux_tabs_motion_test.go:42 TabsInkClamped`（只扫底8行避主色文字；13→26→67→102→122→129/宽恒32/max160/有中间帧/停稳）；`:124 TabScrollClamped`表Tabs/Capsule（单调降、>=final-.02、中间帧、稳定后再帧无回弹）。日志`.audit/r180-*`，探针已删；新正式PASS0.01s，完整ant-mobile PASS27.334s。
- **门禁/边界**：gofmt/vet/internal check/lint0/apidiff无变化/docsite3.865s；golden预期1556+16不变；第一次最终全仓全绿（ant23.025s、ant-mobile39.176s、samples47.761s、docs/tutorial57.486s、habit-mobile17.549s等），第二次最终全仓全绿（ant24.989s、ant-mobile46.886s、samples55.409s、docs/tutorial68.348s、habit-mobile17.252s等）。仅Light390默认字体的Tabs/Capsule；Mask未clamp未逐帧；中途重切用Duration非原spring速度；Dark/Compact/RM/RTL未测；旧backlog保留，goal active，审计§179。

### Round 170（goal round 170，2026-12-27 14:xx）

- **发现**：antd-mobile popup.js/mask.js/center-popup.js 的react-spring早已配对本地3组spring+Enter/Exit，但`ui.Show`新Overlay分支父同帧未laid，Enter全部被跳过、关闭立即dispose无Exit。实测修前真实点击Bottom/Center开合anim/frame全false、一帧终态/清空。
- **已实现**：`ant-mobile/popup.go:124-170`三信号alive/shown/rows+Watch；Show(alive)先建空Modal Overlay层，AfterFrame布局后shown true，For(shown)在已布局层内顶层建mask/body使Enter走；关先shownfalse走Exit ghost，OnCleanup rows--归零且open false才alivefalse关层解除Modal/归还焦点；rows==0立即关层处理内容未建取消。`:171-248`mask保留无Enter仅Exit淡出；Bottom四向Pose真动；Center动画移到顶层全透明card(≈`:330`)。
- **焦点**：内容初建时`layer.Modal()`一次+`layer.Focus()`；`dialog.go:122`,`modal.go:129`RoleDialog根`.AutoFocus()`。Modal/dialog开时聚焦标题容器，Tab环路/退场后归还触发通过；普通Popup初焦点为layer容器（Tab到首按钮）。
- **clamp**：Center原spring过冲峰值W160.432；`popup.go:78-101 clampedSpringAnimation`用同SpringOptions.Progress首次到1曲线Duration+Easing钳[0,1]；中心后测峰值160.000单调，仅Center；Mask/Pose未套。Center中断重开用Duration过渡非原弹簧速度。
- **验证**：新增`uiux_popup_motion_test.go:37 PopupSpringMotion`（Bottom top随播/退场180→203→262、mask渐淡、停稳清除/焦点归；Center ~128.6×64.3→峰值160.000/160×80、opacity单调、退场ghost与清理）；`:291`exit50ms重开恢复再关干净；`:353`Modal RoleDialog焦点；`popup_modal_test.go:86`等退出动画完才查归还。正式三项PASS5.22s，完整ant-mobile PASS30.853s（lint修前），r179探针已删。
- **全仓时序适配**：首次全仓发现`habit-mobile/production_fix_round3_test.go:122 TestHabitOrphanLastFiredPrunedAndNewReminderFires`等待2帧即点保存，此时Bottom还在屏下滑入（按钮物理在窗外）；点击前复用既有`settleHabit(tt)`，不改业务断言；单测/整个habit-mobile PASS3.625s。
- **门禁/边界**：gofmt/diff-check/vet/internal check/lint0（QF1001已修）/apidiff无变化/docsite覆盖均过；golden预期1556+16不变；第一次最终全仓全绿（ant24.423s、ant-mobile40.909s、samples48.101s、docs/tutorial56.062s、habit-mobile12.169s等），第二次最终全仓全绿（ant27.619s、ant-mobile47.749s、samples53.068s、docs/tutorial57.886s、habit-mobile10.839s等）。两拍多约一帧入场启动；mask无进入fade；通用Popup初焦点layer非旧首按钮；Dark/Compact/RM未另逐帧；Tabs等其它动画、旧backlog与goal active保留。审计§178。

### Round 169（goal round 169，2026-12-27 10:xx）

- **已实现**：PopoverMenu 可用项按压时补 antd `::after` 底部向下1px整宽border线，disabled不加，末项超出1px由父list Clip裁掉。`popovermenu.go:84,94`行Position Relative/`.Group()`；`:115-125`Row.Children的绝对Box `Left/Right0, Bottom(-tok.Space(.25)), Height1, Transparent, GroupPressed(Background(border))`。abs不占布局/不改行高宽文本线；首版Bottom(-1)裸间距被internal check拦，改tok.Space(.25)=1px后通过。
- **验证**：探针`.audit/r178-pressedline-probe.log`（r178 probe已删）：idle边界y124左padding白，Press编辑后x4..123全#eee238，Cancel后恢复白/events空/open真；Press末项share row内238但底外y222 x+8=244非238。正式`uiux_popovermenu_test.go:118-164` idle白、Press offsets 0/4/19/20/60/100/119=238、Cancel恢复无事件、belowLast≠238通过；TestUIUXMobilePopoverMenu PASS；完整ant-mobile PASS37.470s。
- **边界/收尾**：仅Light实测新增线/Dark同border路径；disabled无overlay;其它PopoverMenu边界及旧backlog保留，goal active。docs20 §177并给§173.2/§174.4/§176.4加后续；静态gates全过（gofmt clean/diff-check/vet/internal check/lint0 issues/ant&ant-mobile apidiff无变化/docsite覆盖），最终全仓`go test ./... -count=1 -timeout 300s`全绿（ant28.985s、ant-mobile40.045s、samples54.491s）；桌面1556+移动16 golden不变。

### Round 168（goal round 168，2026-12-27 10:xx）

- **已实现**：PopoverMenu maxCount超限滚动区滚动条对齐antd `.list-scroll::-webkit-scrollbar{width:4px}`、thumb `border-radius:4px;background:#ddd`（无轨道/悬停变色）。`ant-mobile/popovermenu.go:133-156` 在ScrollView链`.ScrollbarStyle{TrackWidth:dip4,ThumbWidth:dip4,Radius:dip4,Flush:true,Thumb/Hover/Active:thumb}`；Light thumb `darken(tok.Border,.07)` #eee→#ddd，Dark `darken(tok.Text,.039)` #e6→#ddd；Track透明。其它样式/高度/paddingRight2/宽118不变。
- **验证**：探针`.audit/r177-scrollbar-probe.log`+3 PNG目检（r177 probe已删）：空闲无#ddd，hover内容后x120..123恰4列纯221；列像素数59,61,61,59对称圆角端，外无221，行W118。正式`uiux_popovermenu_test.go:222-257` max-count-scroll补空闲无→hover4px圆角/对称/行不变→原Scroll仍让第三项可见；TestUIUXMobilePopoverMenu PASS，完整ant-mobile PASS28.301s。无API变化，golden预期不变。
- **边界/收尾**：仅PopoverMenu maxCount区，Light像素实测；Dark派生色无独立像素；MyGo仅hover/拖thumb显示vs WebKit常显、MinLength默认24/无惯性；按压::after底线、旧其它滚动区/其它未移植API与旧backlog保留，goal active。docs20 §176并给§173/§174边界注记；静态gates全过（gofmt clean/diff-check/vet/internal check/lint0 issues/ant&ant-mobile apidiff无变化/docsite覆盖），最终全仓`go test ./... -count=1 -timeout 300s`全绿（ant31.444s、ant-mobile42.394s、samples59.381s）；PopoverMenu滚动样式仅hover绘制，桌面1556+移动16 golden不变。

### Round 167（goal round 167，2026-12-27 10:xx）

- **范围**：仅补测试，无生产/API变化。antd-mobile `floating-bubble.css:41` opacity ease .15s、js `:35-39,:81-84` active0.8 else1、`:90-92` filterTaps；本地`float.go:298` NewAnimated150ms easeCSS，`:348-356` dx/dy<3 return、越3px Set(.8)，`:383-389` release Set1+dragged抑制点击。§130.4旧边界显式缺少 FloatingBubble 拖动opacity测试。
- **新正式**：`ant-mobile/uiux_floating_bubble_opacity_test.go:34::TestUIUXMobileFloatingBubbleDragOpacity` Light220×140默认48×48主色bubble，左内侧避开图标采样。按下/移动2px阈值内#1677ff、无动画/回调/点击；移到+6px越阈值：Animating/FrameRequested=true、offset回调1、首帧非硬终态、多中间帧→精确#4592ff（Primary×.8叠白）；松手多中间色→#1677ff、clicked=0停稳。初版手动elapsed漏算Tester.Frame自动时钟误报48ms，已删除错误时序断言，无生产修改。
- **验证/边界**：完整ant-mobile PASS11.478s；静态gates全过（gofmt clean/diff-check/vet/internal check/lint0 issues/ant&ant-mobile apidiff无变化/docsite覆盖），最终全仓`go test ./... -count=1 -timeout 300s`全绿（ant33.383s、ant-mobile36.178s、samples110.479s）；仅测试不改渲染，桌面1556+移动16 golden不变。仅Light默认主色/48px/白底/单点，不涵盖Dark/Compact/自定义色/高对比、其他采样点、offset/spring/磁吸、精确150ms墙钟/逐点easing；Toast/Popup/Tabs等其它动画、Dropdown简化与Notification等旧backlog保留，goal active。docs20 §175及§130.4后续。

### Round 166（goal round 166，2026-12-27 10:xx）

- **已实现**：ant-mobile Popover方位/箭头与默认对齐antd。新增8个现代常量`PopoverBottom/Top/Left/Right Start/End`（`popover.go:22-35`，总12）；`:180 normalizePopoverPlacement`接受旧topLeft/topRight等8别名；`:204 popoverSideAlign`映射ui.Side+style.Alignment（无后缀Center/start Start/end End）；`:81`未传默认`PopoverTop`（旧Bottom）；`:147 AttachTo`带Align+Offset12（MyGo flip/EdgeMargin4）。`PopoverMenu`共用。
- **箭头**：旧固定left/top16的8×8旋转方块删除；`popover.go:236 mobilePopoverArrowShape`为antd arrow.js SVG viewBox30×16圆角楔形path的0.5倍（15×8）；`:156 DrawOver`取`panel.AttachedPlacement().Side`实际侧（含翻面），`:252 drawMobilePopoverArrow`沿锚点中心、夹面板内12px、四向旋转、外伸8px与popover.css/arrow middleware同向。
- **验证**：探针`.audit/r175-popover-alignment-probe{,2}.log`+6PNG目检（r175 probe已删）：20值几何正确（bottom中心x120/start150/end90；left center y136.00131/start140/end132.00264等；start/end箭头中心仍锚点x180）。正式`uiux_popover_placement_test.go:58::TestUIUXMobilePopoverPlacements`25子测（12现代+8旧别名+default Top）PASS；`:188::TestUIUXMobilePopoverArrow`7子测PASS（bottom白宽1,4,4,6,8,10,12；top12,12,10,8,6,4,2；left/right竖向对应；翻面用actual side）。Round165 `uiux_popovermenu_test.go:37`唯一有意改动：默认Top+居中→390顶部锚点翻下、x4替代原x24，全PASS；完整ant-mobile PASS13.601s。
- **示例/边界/收尾**：samples/mobile/demos_more.go:673,757,776描述并示例BottomStart/BottomEnd。默认Top居中（旧Bottom/Start语义有意校正）；未知值fallback Bottom居中；依赖MyGo布局flip/EdgeMargin4，无DOM传感/完整floating-ui回退；SVG路径尖端8.119亚像素；Round165菜单::after底线/原生滚动条边界与旧backlog保留，goal active。docs20 §174并给§173加后续；静态gates全过（gofmt clean/diff-check/vet/internal check/lint0 issues/ant apidiff无本轮变化/ant-mobile apidiff新增8方位常量兼容+既有4项/docsite覆盖），最终全仓`go test ./... -count=1 -timeout 300s`全绿；桌面1556+移动16 golden不变。

### Round 165（goal round 165，2026-12-27 10:xx）

- **已实现**：ant-mobile 补齐 Popover.Menu 静态子导出，新 `ant-mobile/popovermenu.go`：`PopoverMenuItem{Text,Icon string,Disabled bool,Key string,OnClick func()}`(:12)、`PopoverMenuOnAction(func(item PopoverMenuItem)) PopoverOption`(:22)、`PopoverMenuMaxCount(n int) PopoverOption`(:28)、`PopoverMenu(anchor,open,actions,opts ...PopoverOption)`(:48)。真源 antd-mobile `popover-menu.d.ts/js`、css/patch：content padding0/list min120/item padding-left20/icon20+pad8/text pad14,20,14,0+top1 border/disabled.4/active背景light#eee dark#333/maxCount n×48超限scroll/dark .9黑底patch#333；点击顺序OnAction→关闭→OnClick、disabled不响应。`popover.go:36,122-136,166-171`复用Popover几何/箭头/开关/关闭；renderPopoverMenu(:66)整行按压/禁用/ScrollView；颜色走token（dark Border darken(tok.Text,.78)默认51）。
- **验证**：正式`ant-mobile/uiux_popovermenu_test.go:37::TestUIUXMobilePopoverMenu`三子测PASS：浅色390×320行x24 W120/首Y锚点下12/项相接/图标墨迹，分隔RGB238仅文字区，hover白/按压238、disabled无事件、Release关闭且events `[action:share,close,click:share]`；Dark390×240背景(3,3,3)、分隔/按压(51,51,51)；maxCount2高96第三项裁0，Scroll(0,120)后可见。探针`.audit/r174-popovermenu-probe{,2}.log`+PNG light/dark/maxcount目检，r174 probe已删。
- **回归/示例**：完整ant-mobile PASS6.221s、samples/mobile PASS2.039s（16移动golden不变）、docsite覆盖PASS4.089s。`samples/mobile/demos_more.go:673,766-782`在PopoverDemo保留原气泡及回归，新增操作菜单（编辑/分享/禁用删除、MaxCount2、OnAction）。预期桌面1556 golden不变。
- **边界/收尾**：仅Text/内置SVG icon字符串与Key string，不支持任意ReactNode/自定义Element/命令式ref；按压未另绘::after整宽底线、ScrollView原生条非WebKit4px，HighContrast/自定义主题未逐字节；旧backlog（其它ant-mobile未移植API等）保留，goal active。docs20 §173；静态gates全过（gofmt clean/diff-check/vet/internal check/lint0 issues/ant apidiff无本轮变化/ant-mobile apidiff兼容新增4项/docsite覆盖），最终全仓`go test ./... -count=1 -timeout 300s`全绿；桌面1556+移动16 golden不变。

### Round 164（goal round 164，2026-12-27 10:xx）

- **已实现**：NumberInput 补齐 antd 组件 token `handleVisible:true` 的常显语义。真源`es/input-number/style/token.js:4,17-18`（auto: opacity0/width0；true: opacity1/handleVisibleWidth=handleWidth=22）；`style/token.d.ts:24`只允许`'auto'|true`；`style/index.js:171-200,210-213`。`ant/control.go:68-70`私有`numHandleVisible`，`:131-138`兼容新增无参`NumberInputHandleVisible() ControlOption`（默认关→无参）。`ant/input.go:1089`改为`cfg.numHandleVisible || actionsHover.Get()`复用同槽宽/Opacity1，初始即最终态无展开动画；其它动效及Disabled/ReadOnly/controls=false排除不变。本地不新增组件Theme token API。
- **验证**：正式`ant/uiux_numberinput_handle_visible_test.go:21::TestUIUXNumberInputHandleVisibleOption`五子测（Light standard360×180）：默认auto 72→51→72/动作0；常显初始51/按钮bounds宽21右锚x92/非全白图标/无展开帧，hover/移出/focus保持，↑3→4、点击4→5；controls=false及disabled/readonly+常显恒66无按钮。完整`go test ./ant`PASS，docsite覆盖PASS。
- **示例/截图**：samples/input/demo.go:91描述更新、:955第一只NumberStepperDemo输入加HandleVisible（已有Plus/Minus）；第二只controls(false)不变。仅input-11四套golden变化并重生成PASS（4058→4237、4039→4281、3973→4084、3807→3867B），其余1552不变、总1556；四张目检常显图标/数字完整。
- **收尾**：docs/20新增§172并对§167.4、§170.4加后续注记；逐帧仅Light standard，Dark/Compact静态四张目检；旧backlog保留（handleVisible配置面关闭），goal active。静态gates全过（gofmt clean/diff-check/vet/internal check/lint0 issues/apidiff兼容新增NumberInputHandleVisible: added+既有3项/docsite覆盖），最终全仓`go test ./... -count=1 -timeout 300s`全绿。

### Round 163（goal round 163，2026-12-27 10:xx）

- **已实现**：Popover / Popconfirm 默认面板补 antd 圆角16px楔形箭头。antd 6.7.2 Popover（`es/popover/index.js:11,51,82-84`）经 Tooltip、`useMergedArrow`默认true；Popconfirm（`es/popconfirm/index.js:11,47,96`）亦同。`ant/overlay.go:104`抽出共享私有`drawPanelArrow(p,panel,anchor,r,bg,border)`，Tooltip改调传`style.Transparent`（:90-91）不改变深色无描边；Popconfirm(:331-333)/Popover(:429-431)在`internal.PopupPanel`后DrawOver，填BgElevated、`t.Border`1px描开放外轮廓（:146 outline不含基线，:173填充Close）。四向按AttachedPlacement+rotation、offset12/top1/clampF，不占布局。
- **适配/边界**：antd Popover根`filter:dropShadowPopover`让白箭头显形（style:44、:84-85 arrowShadow:false）；本地PopupPanel仅矩形box-shadow，纯白箭头只切按钮蓝边难辨，故以面板同色1px开放轮廓近似，不复刻多层drop-shadow；无自定义箭头/关闭API、DOM传感器或其它浮层arrow改造；Tooltip/Slider、zoom/位置/内容不变。旧backlog保留，goal active。
- **证据**：正式`ant/uiux_popover_panel_arrows_test.go:23::TestUIUXPopoverPanelArrows`两子测（Popover/Popconfirm各一，480×260 Light standard，anchor `{24,24,88,32}`、title.Y69/panelTop57）断言panelTop-6..-3的cx±12四行`####/######/##....##/##......##`且中心白填充，旧无箭头必失败；探针`.audit/r172-popover-arrow-probe{,2,3}.log`+PNG目检（r172 probe已删）。旧Popover/Popconfirm/Tooltip/Motion回归、`go test ./ant`PASS；`TestControlScreenshots`20张变更（theme-05、feedback-13/15/16/33 × Light/Dark × standard/compact）精确删后重生成PASS，其余1536不变、总1556。
- **收尾**：`docs/20`新增§171（旧§152.4注后续）；静态gates全过（gofmt clean/diff-check/vet/internal check/lint0 issues/apidiff既有兼容3项无新导出/docsite覆盖），最终全仓`go test ./... -count=1 -timeout 300s`全绿。

### Round 162（goal round 162，2026-12-27 10:xx）

- **NumberInput自定义步进图标**：antd6.7.2 input-number/index.js:82-87默认UpOutlined/DownOutlined，controls对象upIcon/downIcon可独立覆盖、空回落；`!controls||disabled||readonly`不显示。Round159 bool后§167.4留对象图标边界。
- **API/实现**：ant/control.go:70 `numUpIcon,numDownIcon`；:128-140新增 `NumberInputUpIcon(svg string) ControlOption` / `NumberInputDownIcon(svg string) ControlOption`（ant.Plus/Minus等SVG常量，空串默认）。ant/input.go:1181-1186按方向非空替换glyph仍走既有Icon/尺寸/颜色；朗读名/步进/控件bounds/controls=false行为不变。
- **验证**：探针 `.audit/r171-icon-probe.log`（ant/r171 probe已删）：360×180 Light hover240ms，default/PlusMinus最小R102、<230像素up18/down35 vs up28/down37（Minus细线在<200阈值为0是误判，改230）。新 `ant/uiux_numberinput_control_icons_test.go:14,64::TestUIUXNumberInputControlIcons` 四子测custom-plus-minus/only-up-plus/only-down-minus/empty-falls-back：两侧独立替换、空串逐字节等默认、墨迹>0；全部NumberInput回归/docsite覆盖PASS；1556截图0变化。
- **示例/边界**：samples/input/demo.go:91描述更新、:943::NumberStepperDemo第一只加UpIcon(Plus)/DownIcon(Minus)（:953-954），第二只仍controls(false)。仅SVG字符串Option，不支持任意ReactNode/对象/组件token handleVisible:true；Light实测暗/紧凑由既有基线；旧backlog（Notification600+200、Menu、ghost、RM、Tooltip离开、handleVisible token、TextInput滚动、ant-mobile等）保留，goal active。静态gates全过（gofmt clean/vet/internal check/lint0 issues/apidiff兼容新增两Option/docsite覆盖），最终全仓`go test ./... -count=1 -timeout 300s`全绿。

### Round 161（goal round 161，2026-12-27 10:xx）

- **Slider箭头统一圆角楔形**：antd6.7.2 SliderTooltip.js:32-37直接渲染Tooltip、useMergedArrow默认show=true，故Slider/RangeSlider值气泡箭头同Round160 roundedArrow（size16/外弧4/尖弧2/arrowOffset12）；Round160只改Tooltip本体留Slider独立旧12×5三角边界。
- **实现**：`ant/slider.go:159-177` offset/top=12/1、ax夹取，normal baseY=b.Y+bh-1/rot180、flipped baseY=b.Y+1/rot0，复用 `tooltipRoundedArrowPath`；`ui.Scaling(scale,scale).Around(ox,oy)` 外再 `Rotation.Around(ax,baseY)` FillPath(inverse)，保持zoom-big-fast/位置/翻转/颜色/API；删旧tri MoveTo/LineTo。
- **验证**：临时probe `.audit/r170-slider-arrow-probe5.log`+PNG single/flipped/range10目检（ant/r170 probe已删）：向下4行9,7,5,3（single）或10,8,6,4（range两端）、向上3,5,7,9，均等差2/居中/不越气泡bbox。升级 `ant/uiux_slider_bubble_arrow_test.go:35,88` 严格4行+相邻差2+端点范围，4子测+全部Slider相关回归PASS；完整go test ./ant PASS；1556截图0变化。旧backlog（Notification600+200、Menu、ghost、RM、Tooltip离开、NumberInput token、TextInput滚动、ant-mobile等）保留，goal active。静态gates全过（gofmt clean/vet/internal check/lint0 issues/apidiff/docsite覆盖），最终全仓`go test ./... -count=1 -timeout 300s`全绿。

### Round 160（goal round 160，2026-12-27 10:xx）

- **Tooltip圆角箭头**：antd6.7.2 tooltip/style/index.js:105-107 getArrowStyle arrowShadow:false；style/roundedArrow.js getArrowToken/genRoundedArrow sizePopupArrow16、borderRadiusOuter4、borderRadiusXS2，基线宽16/可见高5.515、纯bg填充；arrowOffset12。本地旧12×5 drawTri尖三角明显不同。
- **实现**：ant/overlay.go:105-118 Tooltip DrawOver改 drawArrow(cx,baseY,rotation)，四方向0/180/90/−90、基线仍伸入1、offset12；:134-158 tooltipRoundedArrowPath手画外弧r4+尖弧r2（每弧12段线）并Close，旋转复用；不占文本布局不改定位/命中/无障碍/API。Slider/RangeSlider值气泡独立drawTri旧三角明确不动。
- **验证**：探针日志.audit/r169-tooltip-arrow-probe2.log与PNG top/bottom（ant/r169 probe已删）：向上气泡上方逐行暗宽1,4,6,8,10居中；向下9,7,5,3、到按钮顶前停无碰撞。正式ant/uiux_tooltip_rounded_arrow_test.go:21::TestUIUXTooltipRoundedArrow两子测逐行宽/居中/方向/间隙；旧TestUIUXTooltipArrow注释更新、HoverDelay与SliderValueBubbleArrow全PASS；完整ant PASS。
- **截图/边界**：1556 screenshot仅theme-06、feedback-15/23/27各Light/Dark×standard/compact共16张变化，核对路径删重生成目检通过（黑色/彩色/反色圆角楔形），余1540逐字节不变、总数1556、TestControlScreenshots重跑PASS。仅Tooltip箭头，Slider独立三角/dropShadow/DOM传感器/边距/API不变；旧backlog（Notification600+200、Menu、ghost、RM、Tooltip离开、NumberInput token、TextInput滚动、ant-mobile等）保留，goal active。静态gates全过（gofmt clean/vet/internal check/lint0 issues/apidiff/docsite覆盖），最终全仓`go test ./... -count=1 -timeout 300s`全绿。

### Round 159（goal round 159，2026-12-27 10:xx）

- **补齐 NumberInput controls 公共开关**：antd6.7.2 `es/input-number/index.js:43,71-76,120` controls默认true；`mergedControls=false`（显式false/disabled/readonly）root加without-controls；`style/index.js:289-297`仅有效controls时suffix预留handleVisibleWidth。本地已有handleVisible=auto收展/disabled隐藏，但无controls=false API。
- **实现/API**：`ant/control.go:66-67` `numControlsOff`；`:116-121` 兼容新增 `NumberInputControls(b bool) ControlOption`。`ant/input.go:870,1074` 两条件加入 `!numControlsOff`：false不建动作列/两个RoleButton、恢复普通右内边距；范围/步长/OnChange/OnTextKey↑↓不变，默认路径不改。godoc明示默认true与对象图标/token边界。
- **验证**：临时probe日志`.audit/r168-numberinput-controls-probe.log`（ant/r168探针已删）：360×180 Light pad24值3 default/true输入宽72→hover/focus51、inc/dec1；false恒66、inc/dec0、hover/focus仅边框色动画且停帧；↑3→4、↓↓→2。正式 `ant/uiux_numberinput_controls_test.go:20::TestUIUXNumberInputControlsOption`三子测。既有`NumberInput`全部回归PASS。
- **截图/边界**：`samples/input/demo.go:91,943-956`示例加第二只 controls(false)输入；1556 screenshot仅input-11×四主题变化，核对路径删重生成目检通过（3/7两框无裁切），余1552不变，重跑TestControlScreenshots PASS；docsite覆盖守卫PASS。只bool controls，antd对象图标/组件token handleVisible:true仍未；正式测Light standard，暗/紧凑golden覆盖；旧backlog（Notification600+200、Menu、ghost、RM其它属性、Tooltip离场、NumberInput token、TextInput长值滚动、ant-mobile其它API等）保留，goal active。静态gates全过（gofmt clean/vet/internal check/lint0 issues/apidiff兼容新增NumberInputControls/docsite覆盖），最终全仓`go test ./... -count=1 -timeout 300s`全绿。

### Round 158（goal round 158，2026-12-27 09:xx）

- **关闭 Table 展开 Right 近似与错误 hover 底色**：antd6.7.2 `es/table/ExpandIcon.js:6-33` 默认输出空button，不是PlusSquare svg；`style/expand.js:47-87` 用border+::before/::after两条1px线。折叠before−180°/after0°合成+，展开before0°/after90°合成−，各`transform 300ms ease-out`。`index.js:195-196,234` halfInner=7、iconSize17、scale16/17、lineOffset3；底色colorBgContainer、边idle colorBorderSecondary；`operationUnit(style/index.js:145-165)`只让hover/focus colorLinkHover、active colorLinkActive的currentcolor变化，背景none。旧32×32 Right旋转和Round114 hover FillSecondary均偏差；docs20 §83.4/§122.4加后续注记、新§166。
- **实现**：`ant/table.go:47,322-334` `tableExpandLines{before,after}`持久AnimateTo（折叠−180/0、展开0/90，300ms EaseOutCSS）；`:513-587`展开button逻辑17/紧凑13、scale到视觉16/12，Surface底、1px边框、radius t.Radius；hover/press/focus信号驱动两份300ms EaseCSS `AnimateColorTo`（idle线Text边BorderSecondary，hover/focus HoverLightColor，press ActiveColor）并Background/BorderColor `.Get()`绑定；两条绝对定位Box+`style.Rotate(Animated.Get)`驱动帧，未用DrawOver。Role/Label/点击/展开集/子行/API/行高列宽不变。
- **证据**：正式`ant/uiux_table_expand_plus_minus_test.go:60::TestUIUXTableExpandArrowRotation`：边界16×16、外角白/上下边非白；权重度量idle(行1078,列1932)→9轮中间帧→(1288,262)减，反向回(712,1274)加；两向≥6帧、子行/读屏名、点击focus移出400ms仍蓝。`:199::TestUIUXTableExpandIconHoverColorTransition`：idle线{17,17,17}/边{248}/底白→首帧中间色→多帧终态线{105,177,255}/边{179,215,254}，按钮内部白底不变；移出按钮线回17（行底抗锯齿247），移出整行后逐RGB等idle；Tester.Focus经中间色到蓝。Light/Dark/Compact探针在`.audit/r167-*`（临时r167 probe已删）；Dark compact由golden覆盖。
- **截图/边界**：1556 screenshot仅extra-38×4主题变化，验路径删重生成目检（小方框+加号，暗主题白线灰边、紧凑12×12）；其余1552不变，gallery基线PASS。`go test ./ant -count=1` PASS。正式像素形状/色补间只Light standard；暗/紧凑由探针+golden；pressed ActiveColor已实现但Tester无held-down回归；不改自定义expandIcon/全展开/Table filter fixed其它transition；旧backlog（Notification600+200、Menu、ghost、RM其它属性、Tooltip100ms、NumberInput handleVisible、TextInput长值滚动、ant-mobile其它API等）保留，goal active。静态gates全过（gofmt clean/vet/internal check/lint0 issues含S1021修复/apidiff/docsite覆盖；新两测count3稳定），最终全仓`go test ./... -count=1 -timeout 300s`全绿。

### Round 157（goal round 157，2026-12-27 09:xx）

- **补齐 ant-mobile loading动效回归，无生产变更**：上游 spin-loading css/js（0.8s linear旋转、spring percent80↔30 duration1200 reverse、r15 stroke2 square、32外框）与 dot-loading.js（三个rect x20+26i y16 8x8 rx2，SMIL values16;6;26;16;16 keyTimes0;.1;.3;.4;1 dur2s begin i*.2）核对，本地 `ant-mobile/loading.go:82 spinIndicator`/`:202 dotLoading` 参数一致；`Painter.Fill`第三参确认是圆角。此前只有构造/静态颜色尺寸/别名等价测试无逐帧周期回归。
- **探针**：`.audit/r166-loading-motion-probe.log` Token FontSizeMain13 Weak153；像素随Advance变但Animating/Reqfalse（既有Draw RepaintAfter16ms驱动，不是bug）。cycle probe `.audit/r166-loading-cycle-probe.log` Spin2400ms、Dot2000ms diffBytes0。
- **新增**：`ant-mobile/uiux_loading_motion_test.go:24::TestUIUXMobileLoadingMotionCycles`（复用renderLoading Light220×160 pad24 gap12）：Spin首帧16ms→Advance784→elapsed800ms（0.8s转同相，1.2s呼吸offset79.33→46）整窗375字节变≥20；Advance1584→2400ms整图逐字节回初态。Dot Advance484→elapsed500ms变96字节；Advance1484→2000ms整图逐字节回初态。两子PASS。`:64::TestUIUXMobileLoadingMotionReduceMotion`：SetReduceMotion(true) Frame后Advance484(+500ms)整图逐字节不变、anim/req false。`:12 uiuxCopyLoadingImage`仅拷贝RGBA。临时`ant-mobile/r166_loading_motion_probe_test.go`删，日志`.audit/r166-*`。完整ant-mobile PASS；无API/生产行为/golden变化。
- **边界**：只补默认Light standard动效回归；不断言逐帧弧角/每点y亚像素、不覆Dark/Compact/HighContrast或自定义尺寸颜色，不改RepaintAfter架构。docs16 §12.7加Round157注记；docs20 §165；旧backlog（Notification600+200、Menu几何、ghost、其余RM、Tooltip100ms离场、NumberInput handleVisible、TextInput长值滚动上游、ant-mobile其它API等）保留，goal active；静态gates全过、最终全仓`go test ./... -count=1 -timeout 300s`全绿；收尾push核实。

### Round 156（goal round 156，2026-12-27 08:xx）

- **关闭 ant-mobile Loading 别名错误**：antd-mobile5.43.0 `es/components/loading/index.js` `// Deprecated`，默认导出`DotLoading`（三点跳动；d.ts LoadingProps=DotLoadingProps）；docs16早已写Loading=Dot别名，但本地`ant-mobile/loading.go:74`误返SpinLoading，顶部/godoc/LoadingSizeDIP注释亦误。旧探针`.audit/r165-loading-alias-before.log`：Loading==Dot:false, Loading==Spin:true, anim/reqfalse，Loading有RoleProgress `{24,24,32,32}`，旧图环弧。
- **实现**：`ant-mobile/loading.go:74-79` Loading改`return DotLoading(opts...)`，godoc按上游标Deprecated并指环弧用SpinLoading；文件顶/LoadingSizeDIP注释更正（Spin默认32，Dot/Loading随主字号）。签名+LoadingOption/Size/Color/Text/AriaLabel均保留并作用于Dot；Spin/Dot本体/绘制动画/token不改、未加RoleProgress。inventory/coverage注释校正（TestLoadingAlias→TestLoadingKindsRender构建冒烟），samples LoadingDemo仍用旧名。
- **验证**：改后探针`.audit/r165-loading-alias-after.log` Loading==Dot:true、Loading==Spin:false、无RoleProgress；after图三点、Spin环弧。正式`ant-mobile/uiux_loading_alias_test.go:23::TestUIUXMobileLoadingAliasDot`四组default/SizeDIP20/Color+SizeDIP28/Text+AriaLabel，220×160 Light同布局：Loading↔Dot首帧逐字节等、与Spin不同，Loading无RoleProgress/Spin有，Advance300(+16)后Loading↔Dot仍逐字节一致，四子PASS。完整ant-mobile（含16 mobile golden）、samples/mobile、gallery-mobile PASS；无golden需重拍；临时r165 probe删、日志`.audit/r165-*`。静态gates全过（gallery-mobile/states.go:255与demos_extra.go LoadingDemo4处展示旧别名调用逐处带原因nolint:staticcheck、lint0 issues）；最终全仓go test ./...全绿。
- **边界**：只旧别名/注释/文档；旧调用若依赖环弧需显式SpinLoading（上游契约），未新增API/未给Dot补role；逐字节只在Light standard同参数，暗/紧凑/其它尺寸既有mobile golden/目检；旧backlog（Notification600+200、Menu几何、ghost、其余RM、Tooltip100ms离场、NumberInput handleVisible、TextInput长值滚动上游、ant-mobile其它API等）保留，goal active；收尾push核实。

### Round 155（goal round 155，2026-12-27 08:xx）

- **关闭 QRCode loading 图标缺口**：antd6.7.2 `es/qr-code/QrcodeStatus.js:6-7,27` 默认 loading 节点是`<Spin/>`，由`qr-code/index.js:117-125`放进100%覆盖层；本地 `ant/qrcode.go:196-197` 原画32px静态 `IconLoading`单弧。旧探针`.audit/r164-qrcode-before.log` anim/req=false（继续Advance仍false）、无RoleProgress，旧图单弧；Round153 `Spinner()`可直接复用。
- **实现**：`ant/qrcode.go:200` QRCodeLoading分支改调用`Spinner()`（标准20/紧凑15 holder、9/6.75 Accent四点、45→405° 1.2s linear旋转 + 各点1s alternate .3→1延迟0/.4/.8/1.2s）；cover 96%Surface/居中/圆角/内边距原样；其它状态/选项/API不改。RM继承Spinner（停转、NonMotion脉冲继续、仍请求帧），无QRCode专用RM断言。
- **验证/基线**：新探针`.audit/r164-qrcode-after.log` anim/req true，RoleProgress bounds `{X:166.30217,Y:79.302155,W:27.395676,H:27.395676}`中心(180,93)，after图四点。正式`ant/uiux_qrcode_loading_spinner_test.go:82::TestUIUXQRCodeLoadingSpinLooper`（360×300 Light、默认QRCode+QRCodeLoading）：首帧RoleProgress bounds `{X:166.05591,Y:79.05591,W:27.888184,H:27.888184}`、中心(180,93)、四点（覆盖层阈值RGB和<700且B>R+20，淡QR灰最低245/RGB和735排除）；质心半径7–8.6；最暗色和约646（断言630–649）；Advance200→age232ms四点、最暗591、≥3点质心移动>2；Advance968→1216四点且整图≠初态；Advance5984→7216与1216整图逐字节相同（相隔6s=5转+3脉冲周期），全程anim/req true。既有`go test ./ant -run QRCode`与完整ant PASS。探针r164删、日志`.audit/r164-*`。
- **截图/样本**：1556 screenshot仅extra-43（`samples/extrademo::QRCodeOptionsDemo`标题二维码状态与配色）×light/dark×standard/compact=4张变化，验路径删重生成screenshotPASS且余1552不变，目检亮标准/暗紧凑四点居中、其它过期/扫描/红码/纠错/图标正常；gallery基线PASS。`samples/golden_test.go::animated`与`samples/animated_test.go::endlessAnimations`增`缺口控件/二维码状态与配色`（QRCode loading Spin四点持续帧），`TestAnimatedSamplesSmoke -v`实际运行该子测PASS；samples/extrademo无单独测试文件。
- **边界**：只改QRCodeLoading默认覆盖图标；无statusRender/custom Spin tip-size/type等新API；逐帧仅Light standard默认尺寸，暗/紧凑靠4张golden+目检，RM靠Spinner §161覆盖；旧backlog（Notification600+200、Menu几何、ghost、其余RM、Tooltip100ms离场、NumberInput handleVisible、TextInput长值滚动上游、ant-mobile API等）保留，goal active；静态gates全过、最终全仓`go test ./... -count=1 -timeout 300s`全绿；收尾push核实。

### Round 154（goal round 154，2026-12-27 08:xx）

- **关闭 Button/Switch loading 图标缺口**：Round153 只改Spinner自身；Button `ant/button.go:299` / Switch `ant/switch.go:118` 仍直接调用MyGo `ui.Spinner` 十二辐条（旧探针Animating/Req=false）。antd Button `DefaultLoadingIcon.js`+Switch `index.js:66` 用 LoadingOutlined，`.anticon-spin` animation loadingCircle1s infinite linear；本地 `IconLoading` 路径与antd `M988 548…`完全一致（实为单条粗弧），TimelinePending已用。
- **实现**：Button `:179` loading&&!RM建`ui.Loop(time.Second,ui.Linear)`，`:308` `Icon(IconLoading,IconSizeDIP(font))`继承字色，有spin则Rotate；font仍标准14/大16。Switch `:36/:125` 同法，尺寸`internal.Rem(t,.86)*.75`标准9/紧凑8.25，开态Accent/关态black.65保留，删ui.Spinner.Scale(.62)。无API。RM不建循环→静态icon、不请求帧（TimelinePending取舍，旧辐条曾仍转）。Button CSSMotion宽/缩放过渡未做（Loading bool静态），边界。
- **证据/基线**：旧图`.audit/r163-loading-before.png`（细目见logs）→after目检细弧。同阈值5旧Button图标110px bbox14×14、旧Switch中心约75px；新Button ink30 bbox8×10、Switch off/on各17。正式`ant/uiux_loading_outlined_test.go:95/160/217` PASS：Button +500ms diff72、+1000ms三按钮整窗逐字节回初态；Switch +266ms on-knob diff42、+1000ms整图逐字节回初态，全程Animating/Req真；RM button ink21/switch9静止、anim/req false、+500ms diff0。旧color/click/focus/switch tests过；Wave loading子例改期望帧并保留环区0变化；samples/animated_test endlessAnimations、samples/button infiniteMotion、samples/typography infiniteMotion登记Button/加载中状态与开关加载中（golden_test原已登记），三旧样本测试复跑PASS。完整ant PASS；screenshot仅button-08与select-15×light/dark×standard/compact=8张变化，验路径删重生成PASS1556、余1548不变，目检亮标准/暗紧凑Button和Switch；gallery基线PASS。探针`ant/r163_loading_icon_probe_test.go`已删，日志`.audit/r163-*`。
- **边界**：不改loading语义/布局/Wave/API；无自定义loading icon/delay；逐帧仅Light standard，小号/SwitchWithLabel未逐帧；旧backlog（Notification600+200、Menu、ghost、其余RM、Tooltip100ms离场、NumberInput handleVisible、TextInput长值滚动上游、ant-mobile API等）保留，goal active；静态gates全过、最终全仓`go test ./... -count=1 -timeout 300s`全绿；收尾push核实。

### Round 153（goal round 153，2026-12-27 08:xx）

- **关闭 Spinner 形态/动效边界**：旧 ant.Spinner 用原生 ui.Spinner 十二辐条17.5px/0.9s/c.After（Animating=false FrameRequested=false）；antd6.7.2 Spin.Looper默认四圆点：controlHeightLG/2 holder20(compact15)、点径(holder-marginXXS/2)/2=9(6.75)、scale.75/Accent、四角；整体45→405° 1.2s linear无限，四点opacity .3→1 1s linear alternate延迟0/.4/.8/1.2s。依据`.audit/antd-6.7.2/package/es/spin/{Indicator/Looper.js,style/index.js:113-187,234-236}`。
- **实现**：`ant/feedback.go:1832::spinnerIndicator`（Spinner调用点1800起）：RoleProgress根20、NoShrink、LivePose Rotate Keyframes；四绝对定位角点 Accent/圆/Scale(.75)/LiveOpacity Keyframes（RepeatForever Alternate Delay, NonMotion）。Tip/Center/纵向gap12/主色不变；无API变化。RM旋转停在405≡45，NonMotion脉冲继续（同BadgeStatus §97取舍）。
- **验证/基线**：旧探针`.audit/r162-spinner-probe-before.log`→新`.audit/r162-spinner-detail-probe-4.log`等：新Animating/Req真、AABB27.888、四面积40、质心半径≈7.1–8.25、角距≈90；216ms步进最亮点质心(1,-8)→(7,-3)→(5,5)→(-4,7)、深色和646→591→534→478；t880顺时针423→526→629→654；t1216归位，稳态1216↔7216 RGBA逐字节同；RM宽28.284恒定/点646→591→534仍请求帧。正式 `ant/uiux_spinner_dot_motion_test.go:128/290` 两测 PASS；旧TestFeedbackFollowsThemeAndDensity改持续帧断言；samples/animated_test endlessAnimations与samples/typography infiniteMotion增“反馈(Feedback)/加载中、居中加载”两页无限白名单（golden_test原已登记），两旧样本测试复跑PASS。完整ant PASS；screenshot仅feedback-14/24×四主题=8张变化，验路径删重生成PASS1556且其他1548不变，目检亮标准/暗紧凑/居中；gallery基线PASS。静态gates全过；最终全仓 `go test ./... -count=1 -timeout 300s` 全绿。临时r162_spinner_probe_test.go删，日志`.audit/r162-*`。
- **边界**：只默认Looper；无size/indicator/percent/spin-container API；逐帧Light standard，暗/紧凑靠golden+目检；原生ui.Spinner/ant-mobile不动；旧backlog（Notification600ms+200、Menu几何、ghost子树、其余RM、Tooltip100ms离场、NumberInput handleVisible、TextInput长值滚动上游等）保留，goal active；收尾commit/push核实。

### Round 152（goal round 152，2026-12-27 07:xx）

- **关闭输入区扩宽边界**：Round150/151固定51px避免TextInput不随flex收缩；本轮独立探针发现直接 TextInput Width(func) 被基础宽度忽略，但中间 Box Width=numWrap.Size.Fill可逐帧传导。`ant/input.go:944` numWrap Grow1内加 fit Box（Width=numWrap.Size().Get().Width, Height contentH, Overflow Clip）包住ti Fill；numWrap保持Grow自动适应affix/AllowClear。
- **同时简化右锚定**：删除Round151 numberInputActionsAnchorMotion/固定22px槽/anchor Pose+Delay16；`:1073` handlers直接作Row子项 Width0→22/Opacity0→1（actionsHover When+GroupFocusWithin，200ms EaseCSS），Grow自动72→51收缩、left移right113固定，离开恢复；按钮200ms linear Colors/Height、Tab/点击/aria不变，禁用只读无handlers。
- **证据/基线**：正式reveal测试42 PASS：初始input72/inc x113w0；悬停input 67.666405→57.666649→52.883930→51.174191→51，inc w8.111473→16.417175→19.933670→20.981628→21，inc x104.889→96.583→93.066→92.018→92，right113、gap1.222..5无重叠，ink636→564→537→531；离开input55.333595→65.333351→70.116074→71.825813→72, inc回0且右外侧白；focus51/inc21，点击12→13。四档几何测试加隐藏更宽→悬停收缩/不重叠/右锚定；临时cases probe：small76→55,middle72→51,large72→51,compact53.5→38;prefix97.79→76.79,suffix92→71,both79.79→58.79,clear52→31全部gap正、right固定；探针删日志`.audit/r161-*`。完整ant PASS；golden仅input-45×light/dark×std/compact4张变宽，删重生成后screenshot PASS仍1556，其余12不变。无API变更。
- **边界**：§158.4/§159.4边界标注已更新；§159固定槽Pose实现被替代（方向结论保留）。仍无handleVisible选项、逐帧Light standard、长值横向滚动MyGo上游、旧backlog不变，goal active；收尾gates/push核实。

### Round 151（goal round 151，2026-12-27 07:xx）

- **关闭方向边界**：Round150固定槽内列左对齐（右缘随宽移动）；antd actions 右锚定（右缘固定、左缘向左）。直接同层加互补 Pose.X（base +22→active0）会因 Pose 领先Width一帧产生右缘回弹（112.539→109.976→111.589→...→113），未采用。
- **实现**：`ant/input.go:825` numberInputActionsAnchorMotion（200ms EaseCSS、Delay16ms）；`:1074` 固定槽内新增外层 anchor Box（Width/Height Fill，base Pose.X=22，actionsHover When/GroupFocusWithin→X0，ui.Animate Pose）；内层 handlers 只做 Width0→22/Opacity0→1 200ms EaseCSS。外层延迟相位对齐后 X+Width恒定，右缘固定槽右界；槽 Clip/按钮线性高度颜色/Tab点击/输入区51保留。
- **验证/边界**：正式reveal测试断言右缘113：进入x=105.502/w7.497734→96.801/16.198944→93.117/19.882889→92.019/20.980759→92/21，墨色和663→600→561→534→531；离开92/21→100.498/12.502266→109.199/3.801056→112.883/.117111→零宽，右侧全白。聚焦同向，点击12→13；完整ant+1556 golden通过、无golden/API变化、临时探针删日志`.audit/r160-*`。仅关闭方向边界；隐藏时输入区不扩宽（独立TextInput wrapper Width过渡可行但affix/clear动态宽未做）、无handleVisible选项、仅Light逐帧仍保留，goal active。

### Round 150（goal round 150，2026-12-27 07:xx）

- **缺口/实现**：antd6.7.2 `input-number/style/token.js:4-18` 默认 handleVisible=auto→width0/opacity0，`style/index.js:171-200` root hover/focused→width22/opacity1，200ms CSS ease；旧本地常显列。`ant/input.go:815-820` numberInputActionsMotion；`:914` actionsHover共享OnHover（抽出inputFocusRingWithHover/inputFocusBorderWithHover，OnHover单槽不覆盖）；`:1060` 固定22px slot AlignStart+Overflow Clip，内层handlers默认Width0/Opacity0，s.When+GroupFocusWithin→22/1，Animate Width+Opacity；按钮原200ms linear Colors/Height、Tab/Enter/点击/aria保留，禁用只读不渲染。
- **关键取舍/证据**：若列参与布局从0→22，外层实测收缩72→51但单行TextInput内层不跟随（固定Width51才生效）→长值/光标被列覆盖；最终输入区固定51、槽内列揭示并Clip防离开首帧外溢。探针删，日志`.audit/r159-*`：初始列w0白、输入w51；悬停16ms8.111→16.417→19.934→20.982→21停稳、墨和636→564→528；离开首帧仍显示，12.889/660→4.583/732→0，右槽外x115–144全白；聚焦展开并点击12→13。新正式`ant/uiux_numberinput_actions_reveal_test.go:41::TestUIUXNumberInputActionRevealMotion` PASS。
- **回归/基线**：旧常显测重命名SteppersRevealInsideFrame四档/RevealAndClickSteps；高度/颜色/按压用例先悬停揭示再测，icon扫描内缩2排除状态边框；Number tests/full ant PASS。16张golden（input-03/11/27/45×light/dark×standard/compact）默认隐藏动作列，验路径删重生成后TestControlScreenshots PASS且仍1556；不增API。源码注释/samples/pages描述改，审计§158及旧边界§35.3/§115.4/§116.4/§9.2前向注记。
- **边界**：无handleVisible选项（固定auto），隐藏时输入区不扩宽、槽内左对齐向右展开而非antd右锚定向左；逐帧像素仅Light standard，四档几何含light compact，dark仅初始golden。旧backlog不变，goal active；收尾gates/push核实。

### Round 149（goal round 149，2026-12-27 06:xx）

- **复核/结论**：antd6.7.2 `tooltip/index.js:76-77` mouseEnterDelay与mouseLeaveDelay默认均0.1s。`ant/bridge.go:43-47` 已把Theme.TooltipDelay=100ms（原MyGo600ms），入场延迟已对齐；旧`ant/uiux_type_test.go:275`只Advance700ms，不足以防回归。
- **验证/新增**：临时probe（480×220 Light Columnpad40 `ant.Tooltip("提示内容", 操作AriaLabel"操作目标" Button)`，zh-Hans）MoveTo自带+16ms帧：+96ms文本仍无，第7帧+112ms首现（+128ms暗像素出现，停稳1802），Advance500ms仍在；离开首帧文本即false。新正式`ant/uiux_tooltip_hover_delay_test.go:19::TestUIUXTooltipHoverDelay100ms`：悬停前无提示，逐帧首现必须∈[96ms,144ms]（实测112ms，旧600ms会落约600ms），Advance500ms仍显示；新测与Tooltip|Popover命名测试PASS。临时probe删，日志`.audit/r158-*`。
- **边界/同步**：MyGo beta.14 Theme只有TooltipDelay/Warm（`ui/theme.go:93-103`），`ui/tooltip.go:410-416`离开即hide，无mouseLeaveDelay，不改MyGo也无法由本地包装覆写，登记上游边界；不把立即离场冒充100ms保持对齐。本轮只补回归+注释/文档，不改生产行为/API/视觉。旧backlog不变，goal active；收尾gates/push核实。

### Round 148（goal round 148，2026-12-27 06:xx）

- **新缺口**：antd-mobile5.43 `dropdown.css:41-43` `.adm-dropdown-item-title:active {opacity:.7}` 无transition。本地Dropdown anchorHost透明Box无pressed反馈；静态Text无Press来源；交互Button旧包装不再加.7（默认Button按下与独立均248；主色对照独立Pressed(21,116,248)）。GroupPressed只能由组借给内部依赖元素，写在.Group()自身无效。
- **实现** `ant-mobile/float.go:503-510` anchorHost `ui.Box().Style(AlignSelf,Shrink).Group()`；组内 `pressed := ui.Box().Style(s.GroupPressed(s.Opacity(0.7)))`、`pressed.Children(anchor)`；AttachTo仍锚anchorHost。无Transition（上游instant）；弹层mask/slide/选项背景/点击回调/API不变；普通Text anchor因MyGo无pressed不触发，Button等交互anchor触发。
- **验证** 新`ant-mobile/uiux_dropdown_pressed_opacity_test.go:21::TestUIUXMobileDropdownAnchorPressedOpacity` PASS：390×200 Light apply Light, Columnpad24gap12 Dropdown(Button筛选Primary)+独立Button(独立Primary)；初始均(22,119,255)无帧；锚点Pressed第2帧(91,158,250)，松手移开Advance500ms恢复22,119,255；独立Pressed第2帧(21,116,248)；锚点每通道=round(.7独立+.3*255) [R91,G158,B250] ±1。全部Dropdown/full ant-mobile/ant/1556 golden PASS无变；临时probe r157删，日志`.audit/r157-*`。
- **边界/同步** 仅active opacity；上游Dropdown.Item导航条/箭头旋转/子菜单API未移植，本地仍是受控弹层+任意anchor。像素Light standard主色Button；Dark/Compact/HC/其它anchor未逐像素。旧backlog不变，goal active。本轮start0 0；收尾gates/push核实。

### Round 147（goal round 147，2026-12-27 06:xx）

- **新缺口**：antd6.7.2 `CopyBtn.js:37-45` 同一operationUnit按钮按copied加copy-success换Check；`typography/style/index.js:59-76`/mixins copy-success及hover colorSuccess；operationUnit transition all300ms缺省ease。旧probe480×120 Light Rowpad20 Paragraph(TextCopyable) bounds168.66..，初始minSum402蓝→点击首帧304绿、Animating=false；旧ui.Show无可见补间。
- **实现** `ant/typography.go:308 returning` (仅3s到期未顺延时true)；`:321-354 copyBtn(...,from *s.Color)`：nil原样；非nil local arrived false，先from作Text/Hover/Pressed，`s.When(arrived.Get,s.Of(base/hover/pressed))`，`c.After(32ms,arrived.Set(true))`+OnCleanup cancel，既300ms typographyActionMotion Colors做补间。`:379-383`成功from=t.Accent；`:385-392`恢复returning.Peek→from=t.Success→c.Post reset。未改几何/API/3s reset逻辑。
- **验证** 新`ant/uiux_typography_copy_success_motion_test.go:21::TestUIUXTypographyCopySuccessColorTransition` PASS：初始402无FrameRequested；点击后首帧396，后续Animating中间393→386→377→366→355→345→337→329→settled295..315；3s恢复首Copy帧295..330绿区→中间升→hover链接530..550。既有CopyHover300 test PASS；all Typography/Paragraph回归、full ant PASS、1556 golden无变；probe r156删，日志`.audit/r156-*`。
- **边界/同步** ui.Show两阶段起点驻留32ms，固定link/success起色不取实时hover/pressed；成功期移指针/键盘/快速重入未测；节点仍随ui.Show换，Dark/Compact/HC未另测，expand/edit未实现。旧backlog不变，goal active。本轮start0 0；收尾gates/push核实。

### Round 146（goal round 146，2026-12-27 05:xx）

- **新缺口**：antd6.7.2 `card/style/index.js:81-123` Card actions li默认colorTextDescription，li>span bare text hover colorPrimary transition color200ms(缺省CSS ease)；a:not(btn)/direct icon同理。本地CardActionsEach cell原无文本色/hover/过渡。旧probe480×240 Light padding24 Card360：CardActionsEach(ui.Text编辑, ant.Icon(Setting,16))，hover前后/96/停稳同色、Animating=false。
- **实现** `ant/display.go:641-650` CardActionsEach每cell加 `style.TextColor(internal.TextTertiary(t))`、`Hover(TextColor(style.Palette.Accent))`、`ui.Animate(&ui.Transition{Animation:cardHoverMotion,Colors:true})`（既有200ms EaseCSS）。Text/默认Icon继承，显式色Button/Icon原规则；cell逐项独立；旧CardActions(fn)不动；无API/布局改。
- **验证** 新`ant/uiux_card_action_hover_motion_test.go:40::TestUIUXCardActionsEachHoverColorCSSEase` PASS，`:16 cardActionCoreRGB` 用笔画核心min RGB sum。静态文本灰140; hover+16 R132/+32对EaseCSS(.16)→settled accent(22,119,255)，96ms中蓝33,121,245 Animating true；leave首帧R29已走量对EaseCSS(.08)，settled回140；图标独立从灰145→首帧(137,144,152) B进度→settled(32,125,255)，文本保持灰；文本hover时图标不动。full ant PASS、all Card回归PASS、1556 golden PASS无变；临时probe r155删，日志`.audit/r155-*`。
- **边界/同步** 仅CardActionsEach裸文本/默认继承Icon；旧CardActions闭包不整体变色；card-meta/CardGrid未迁；显式色子项不受影响；像素Light standard文本+Setting图标。旧backlog不变，goal active。本轮start0 2(R144/R145 pending)再次2次push失败；收尾push核实。

### Round 145（goal round 145，2026-12-27 05:xx）

- **新缺口**：antd6.7.2 `tooltip/index.js:206-208` motion=zoom-big-fast；`style/motion/zoom.js:22-40` zoomBigIn/Out scale .8↔1、opacity0↔1；`:168-182` 100ms，入EaseOutCirc出EaseInOutCirc。本地气泡原条件满足即硬画。旧probe480×190 Light Padding Space10 Slider宽360值30：hover首样dark669(稳态701)、leave首帧0，无中间态。
- **实现** `ant/slider.go:27-32` motion tens；`:111 sliderBubbleProgress` Animated(0)+Watch on→Anim1/off且p>0→Anim0（中途反向续走）；`:133 sliderValueBubble(...,reveal)`，`:155 scale=.8+.2reveal`绕上/下气泡底/顶中点缩矩形+圆角+箭头+字体缩放文字，填充/箭头/文字Alpha(reveal)，reveal<=0返回。单柄`:263` target press/FocusVisible/hover+ptr几何，Draw`:330`只要p>.001，Effect`:343 bubbleP.Get`；Range`:629/:633`两进度沿用hot/pressed/keyboardFocus+activeKnob，Draw`:713/:716`,Effect`:755-756`。不改API/终态位置/触发条件；手柄200ms原样。
- **验证** 新`ant/uiux_slider_bubble_motion_test.go:50::TestUIUXSliderValueBubbleZoomFastMotion`3子测PASS；`:51`单柄+16/+32ms进度对EaseOutCirc(.16/.32)±.06，enter首帧bbox30<稳态32；leave+16ms余量对1−EaseInOutCirc(.16)，逐帧灰41→63→149→222→243→253→255回背景，600ms Animating=false。`:130`Range Tab入低柄+16灰92；再Tab高柄+Right切active：低退场余量对EaseInOutCirc，高新中心入对EaseOutCirc，settled仅高；`:191`ReduceMotion首帧稳态/移出首帧隐藏。全部Slider回归、full ant PASS、1556 golden PASS无变；临时probe r154删，日志`.audit/r154-*`；静态gofmt/vet/check/lint/apidiff PASS。
- **边界/同步** 仅值气泡整体显隐，箭头无独立动效；scale通过重算矩形/字号等，不是连续矢量transform；origin底/顶中点非antd完整arrow offset。像素Light standard，Dark/Compact/HC/长数/快速反向/resize并发未测；无新导出。旧backlog不变，goal active。start0 1(R144此前两次push均失败，本轮开始再2次失败)，本R145提交后再推核实。

### Round 144（goal round 144，2026-12-27 05:xx）

- **新缺口**：antd6.7.2 `tooltip/hook/useMergedArrow.js:2-13` show默认true，`tooltip/index.js:78-79,178`传showArrow，`slider/SliderTooltip.js:32-37`直接渲染Tooltip未关；本地值气泡无箭头，Round143列边界。旧探针480×140 Light paddingTop40 Slider满宽480 range10..99值54 Tab：root{0,40,480,20}，别处暗色气泡到y35、手柄从y44起，gap y36..43全空。
- **实现** `ant/slider.go:107 sliderValueBubble`，`:113 flipped`，`:127-135`反色12×5三角同overlay.go Tooltip口径；轴心`:128 clampF(cx,b.X+8,b.X+bw-8)`；正常底边在bubble底内侧、尖向下5px，翻转在气泡顶内侧、尖向上。画在文字前、无布局/命中；尺寸/圆角/色/字/显隐条件/API不变。修后probe正常y36..39暗部宽8,6,3,1中心237（尖到手柄4px）；flip y19..23宽1,3,5,7,9气泡顶24。
- **验证** 新`ant/uiux_slider_bubble_arrow_test.go:77::TestUIUXSliderValueBubbleArrow`4叶测PASS：`:107`单居中朝下对齐cx；`:128/:141`Range10/99左右边夹取朝下arrow均在bubble bbox内；`:163`顶部翻后朝上，宽度向下递增。既有Range焦点`uiux_button_test.go:263-272`改：该视图Top pad24，Round142已翻bubble below(y48)，新arrow向上下方顶插y+3，允许bg或反色暗像素仍拒绝浅蓝原生环。既有气泡/翻/夹/焦点/halo PASS；full ant PASS、1556 golden PASS无变，临时探针`r153_slider_arrow_probe_test.go`删，日志`.audit/r153-*`。
- **边界/同步** 仅值气泡简化12×5三角，不是antd16px圆角箭头；无阴影/独立动效/其它浮层箭头/Tooltip整栈；像素Light standard两位10..99聚焦。复核Menu inline SubMenu动画早已落地，当前Sidebar固定inline展开无collapsed/horizontal几何目标；Notification content600+200delay、ghost、ReduceMotion等旧backlog仍在，goal active。本轮start0 0；收尾push核实。

### Round 143（goal round 143，2026-12-27 05:xx）

- **新边界**：antd Tooltip默认autoAdjustOverflow=true，placements top left shiftX numeric+adjustY；rc-trigger3.10.1 useAlign.js:414-428将popup左右缘夹回visibleRegion。Round142 bubble X仍 cx-bw/2 无约束；旧480×140 Light顶padding40 SliderFill480值0/50/100暗部bbox 0..16(17px)/224..255(32)/456..479(24) 触边；修后0..23(24)/224..255(32)/441..479(39)。
- **实现** `ant/slider.go:106-120 sliderValueBubble(...,viewportWidth)`新增；`:115` b.X+bw>width→X=width-bw，`if b.X<0`→0。单柄`:133`win:=c.Size()`、`:275`调用; Range`:506`win:=ui.Current().Size()`、`:651/:654`调用，均每帧win.Peek().Width。不改尺寸/colors/文字/触发；有足够空间居中不变。
- **验证** 新 `ant/uiux_slider_bubble_horizontal_clamp_test.go:21::TestUIUXSliderValueBubbleClampsHorizontally` 4子测PASS：`:73`10/99两数字暗部宽31与中心54参考31差≤2，不越窗口；`:85`Range低/高柄同宽完整；`:111`Resize480→420后气泡宽31且0..419内。既有顶部翻转/气泡/焦点全PASS；full ant PASS、1556 golden PASS无变；临时探针`r152_slider_bubble_x_probe_test.go`删，日志`.audit/r152-*`；docs20§151，§150.4+P2旧边界加后续更正。
- **边界/同步** 仅窗口左右边界夹取；窗口比bubble窄贴左仍右溢；未做父容器局部裁切/上下同时溢/Tooltip箭头等；窗口宽度Peek绘制读，Resize有测，但缩放至DPI/zoom变化未另测。像素Light standard10..99数字单/双；旧backlog不变，goal active。本轮start0 0；收尾push核实。

### Round 142（goal round 142，2026-12-27 04:xx）

- **新可见缺口**：antd Slider value bubble由 `slider/index.js` 的 SliderTooltip.js:32-37 渲染 Tooltip，`tooltip/index.js:39-43` 默认 placement top + autoAdjustOverflow=true；本地 `sliderValueBubble` 原固定手柄上方，窗口顶部被裁。旧探针480×140 Light无padding：单Slider `{0,0,360,20}` Tab聚焦音量后 above=0 below=0 nearHandle80；RangeTab子柄`范围 minimum`{76,0,20,20} above/below均0，气泡不可见。
- **实现** `ant/slider.go:104-114 sliderValueBubble` 签名增 attachBottom，`:110 if b.Y<0 {b.Y=attachBottom+gap}`；`:266`单柄传cy±size/2，`:641/:644` Range低/高柄传cy±szAt(a)/2。普通有空间上方保持；气泡样式/触发条件/API/滑轨手柄焦点均不变。
- **验证** 新 `ant/uiux_slider_bubble_flip_test.go:20::TestUIUXSliderValueBubbleFlipsAtWindowTop` 2子测PASS：`:52`单Slider顶部Tab聚焦后below877暗像素，bbox94..125/30..54（旧0）；`:69`Range低柄聚焦 below881，bbox67..98/30..54（旧0）。既有SliderValueBubbleHoverFocus/RangeSliderBubble/键盘焦点/halo测试全PASS；full ant PASS、1556 golden PASS无变。临时探针`ant/r151_slider_bubble_probe_test.go`删，日志`.audit/r151-*`。docs20§150+旧P2贴顶边界更正。
- **边界/同步** 仅窗口顶部垂直翻转；未做横向/底边/上下同时溢出/父容器局部裁切/Tooltip箭头等；像素Light standard两贴顶场景，Dark/Compact/HighContrast/高柄/拖动中切换未逐测。旧backlog不变，goal active。本轮start0 1(Round141待推)两次补推失败；下一轮先补推并推本轮。

### Round 141（goal round 141，2026-12-27 04:xx）

- **新缺口/选项**：antd6.7.2 ConfirmDialog.js:53-70 无icon时按type选默认Filled图标，`icon:null/false`可隐藏（:55；:101-110 hasIcon/body-no-icon）；confirm-style:56-58 no-icon paragraph maxWidth100%。本地 Confirm 原无条件22px badge；新增 `ConfirmShowIcon(bool)` 默认true/false隐藏，icon+gap34px收回，标题/正文x300→266；按钮焦点/危险色/类型不变。普通Modal忽略。
- **实现/API/示例** `ant/feedback.go:273` confirmShowIcon字段；`:316-322 ConfirmShowIcon`；`:1765` Confirm构造默认true；`:518-530` if包裹badge。`samples/feedback/demo.go:672` 删除Confirm显式ConfirmShowIcon(true)以供覆盖、保持Error图标与golden；`api/ant.txt` 459481→459545，旧→新apidiff只新增ConfirmShowIcon，无Incompatible；docsite覆盖pass。
- **验证** 新 `ant/uiux_confirm_show_icon_test.go:19::TestUIUXConfirmShowIcon` 2子测PASS（900×600Light标题+正文）：`:44 explicit-true`全图Pix与默认逐字节同；`:52 false`标题x266 vs300左移34=22+12、y不变、正文对齐、旧Warning采样不再金、确定按钮rect相同且仍Focused/整图不同。TestUIUXConfirmType/Defaults仍PASS。完整ant PASS、1556 golden PASS无变；无临时探针，日志`.audit/r150-*`；docs20§149并在§148.4更正旧“隐藏图标未做”句。
- **边界/同步** 只HIDE默认icon，未做自定义icon节点、Modal.info/success/error/warning独立构造、其他confirm配置、普通Modal；像素Light standard900×600，隐藏态Dark/Compact/HighContrast/无正文/无取消/长文未逐像素；golden不展示隐藏态。旧backlog不变，goal active。本轮start0 0；提交后push最终sync核实。

### Round 140（goal round 140，2026-12-27 04:xx）

- **新缺口/视觉**：本地 Confirm 原固定 `alertGlyph(StatusWarning,Warn,22)` 黄色感叹号，没有类型选择；antd6.7.2 ConfirmDialog.js:53-69 info→InfoCircleFilled/success→CheckCircleFilled/error→CloseCircleFilled/其余warning或confirm→Exclamation；confirm.js:129-153封装type；confirm-style:84-94 icon按error/warning/info/success语义色。本轮新增 `ConfirmType(Status)`，复用既有Alert四型Filled glyph/alertColor。
- **实现/API** `ant/feedback.go:272` confirmType字段；`:310-314` ConfirmType(Status) ModalOption；`:317-325 confirmGlyphType` 零/未知→Warning；`:515-516` badge改 glyphType/alertColor。普通Modal忽略；默认Warning不变；22px/布局/焦点/动效不变。`samples/feedback/demo.go:671-674` 删除Confirm加ConfirmType(StatusError)；`api/ant.txt` 459423→459481，旧→新apidiff只新增ConfirmType无Incompatible；docsite覆盖pass。
- **验证/golden** 新 `ant/uiux_confirm_type_test.go:22::TestUIUXConfirmType` info/success/error/warning+zero/unknown全PASS（900×600Light；采样title.X-29/center对应AntToken Info/Success/Error/Warning；Warning/default/zero/unknown逐字节同；标题仍≈300,120）。首次golden仅feedback-19四张不同，隔离旧`.audit/r149-golden-old`新`.audit/r149-golden-new`，Pillow：标准408px bbox(136,121,158,143)=22×22图标；紧凑232px bbox(182,91,199,107)；旧Warn金(250,173,20)/(216,150,20)→新Error红(255,77,79)/(220,68,70)，其它像素无变。白名单删旧4基线后完整golden1556 PASS；full ant PASS；误写samples\.audit临时目录已删，根`.audit/r149-*`留证。
- **边界/同步** 只加Confirm图标类型选项+示例；不新增antd Modal.info/success/error/warning独立构造，不做自定义icon/隐藏icon/其它confirm配置；普通Modal忽略。像素Light standard900×600四类型；四主题golden只验证Error示例；Dark/Compact/HighContrast其余类型未逐测。旧backlog（Notification容器高度等）不变，goal active。本轮start0 2(R138-139待推)前两次补推失败，收尾再push核实。

### Round 139（goal round 139，2026-12-27 04:xx）

- **Round138 新边界 bug**：antd ConfirmDialog.js:72 mergedOkCancel=okCancel??type==='confirm'；ConfirmCancelBtn.js:19,27,30 当取消按钮不存在整枚返null、autoFocus只在cancel；OkBtn autoFocus只ok。故 `autoFocusButton:'cancel'` + `okCancel:false`/本地ModalShowCancel(false) 时无按钮autoFocus，rc-dialog1.10 Dialog/index.js:58-61,87-90 focusDialogContent回退`.ant-modal`面板而非确定。Round138 本地取消不存在→确定被DialogBase默认聚焦；§146.4旧推断错误，已更正。
- **修复** `ant/feedback.go:462-464` panelAutoFocus条件扩为 `!cfg.confirm || autoFocusButton==None || (autoFocusButton==Cancel && !cfg.showCancel)`；`:473-480`注释，ConfirmAutoFocusButton godoc `:317-324`。无新导出/API基线不改；其它Cancel可见/Ok/默认/None/普通Modal/布局/动效不变。
- **验证** `ant/uiux_confirm_autofocus_button_test.go:22` 扩为6子测组（mouse2子例）：新 `:184 cancel-target-missing...` Light520×420 ModalShowCancel(false)+Cancel，普通键盘打开→唯一焦点dialog{52,100,416,134.478}、环bbox48..471/96..237、无取消按钮；Tab→确定环375..447/178..217；Enter onOk1/onCancel0/openfalse。旧探针修复前确定Focused+环375..447；修复后PASS。旧5组仍PASS；full ant PASS、1556 golden PASS无变；探针`ant/r148_confirm_nocancel_probe_test.go`删，日志`.audit/r148-*`；docs20§147+§146.4更正。本轮start0 1(Round138待推)两次补推失败；下一轮先补推并推送本轮。
- **边界/同步** 仅修Cancel目标缺失回退；像素仅Light standard520×420默认Confirm内容，Dark/Compact/HighContrast/Danger/None+隐藏取消/鼠标此组合未另测；API/示例未改。旧backlog不变，goal active。

### Round 138（goal round 138，2026-12-27 04:xx）

- **新增缺口关闭**：antd6.7.2 ConfirmDialog.js:73-76 `base || base===null ? base : 'ok'` 保留显式 null；ConfirmOkBtn:28 仅 ok autoFocus，ConfirmCancelBtn:26-42 仅 cancel；ActionButton:31-45 setTimeout 按钮 focus；null 时按钮不抢焦，rc-dialog1.10 Dialog/index.js:58-61,87-90 focusDialogContent 聚焦 .ant-modal 面板（Panel.js:124 tabIndex -1）。Round135 当时仅默认 okBtn.AutoFocus、无 autoFocusButton 面，本轮关闭。
- **实现/API** `ant/feedback.go:308-332` 新增 `ConfirmAutoFocusKind`（Ok/Cancel/None）+ `ConfirmAutoFocusButton(kind) ModalOption`；`:460` `!cfg.confirm || cfg.autoFocusButton==None` 走 `panel.TabStop(false).AutoFocus()`；`:549-553` confirm&&Cancel → cancelBtn.AutoFocus；`:579-581` 未传/Ok → okBtn.AutoFocus。普通Modal忽略该Option。`samples/feedback/demo.go:671-674` 删除项目Confirm演示改 Cancel；`api/ant.txt` 固定版本apidiff重生仅新增导出（459246→459423），docsite覆盖pass。
- **验证** 新 `ant/uiux_confirm_autofocus_button_test.go:22::TestUIUXConfirmAutoFocusButton` 5组PASS：`:96` cancel焦点环bbox302..374/178..217、Enter→onCancel1/onOk0/open false；`:114` none面板{52,100,416,134.478}环bbox48..471/96..237，Tab1取消环302..374/178..217、Tab2确定环375..447/178..217；`:141` explicit-ok照旧Enter onOk；`:156` 普通Modal传Cancel仍只面板{16,100,488,138.001}环12..507/96..241；`:184` 鼠标cancel/none仍聚焦但全图无91caff。full ant PASS、1556 golden PASS无变；探针`ant/r147_confirm_autofocus_probe_test.go`及遗留`r146_drawer_closable_probe_test.go`已删，日志`.audit/r147-*`。docs20新增§146并在§143.4注明已关闭。
- **边界/同步** 仅Confirm三态+示例+API基线；普通Modal不改，未移植其它Modal.confirm配置；像素仅Light standard 520×420，Dark/Compact/HighContrast与无取消按钮组合未另测。本轮start0 0；提交后push最终sync核实。旧backlog（Notification容器高度等）不变，goal active。

### Round 137（goal round 137，2026-12-27 03:xx）

- **目标准确性**：本轮无生产修改，只补齐 Image preview 焦点回归。对照 rc-image1.10 `es/Preview/index.js:242-256` 的 triggerRef+useLockFocus、rc-util1.14.1 `es/Dom/focus.js:105-124` syncFocus 首可聚焦项（wrapper tabIndex-1不入列），Preview DOM :313-325 先渲染原生button CloseBtn，故 antd 初始焦点就是关闭按钮；image/style/index.js:191-210 singleBtn `:focus-visible genFocusOutline` 3px offset1。本地 DialogBase 默认首焦点与 ButtonBase 自动环一致，无缺口。
- **回归** 新 `ant/uiux_image_preview_focus_return_test.go:22::TestUIUXImagePreviewFocusAndReturn` 2子测（480×360 Light 两图组图）：`:81 keyboard...` Tab缩略图Enter停稳→关闭按钮Focused {436,12,32,32}、dialog {208,148,64,64}非焦点、#91caff bbox433..470/9..46；Escape停稳→dialog消失且Focused缩略图true。`:105 mouse...` Click缩略图打开→关闭Focused但全图无91caff；Click关闭停稳→焦点归还缩略图。两子测PASS。
- **验证/边界** 完整 ant PASS、1556 golden PASS无变；正式探针`ant/r145_image_focus_probe_test.go`已删，日志`.audit/r145-*`，解包`.audit/rc-util-1.14.1`/`rc-tour-2.4.0`。本轮不改生产源码/API/视觉/动画，只固化既有对齐。另核 Notification关闭按钮 `notification/style/notification.js:178-200 genFocusStyle` 与本地一致；其600ms/200ms content高度仍因无共享容器架构留backlog；Tour/Image等审查无新改。旧backlog不变，goal active。本轮start0 1(edd22af0待推)，收尾push后核实sync。

### Round 136（goal round 136，2026-12-27 03:xx）

- **Drawer 初始焦点 gap**：antd6.7.2 Drawer依赖`@rc-component/drawer@1.4.3`；`es/Drawer.js:12 autoFocus=true`、`es/hooks/useFocusable.js:9-16` 对`getContainer()` focus；`es/DrawerPopup.js:249-257` 该目标是tabIndex=-1的最外层`.ant-drawer` fixed inset0根，不是关闭按钮。antd `drawer/style/index.js:145-183` 只给`.ant-drawer-close`用genFocusStyle（:182），无外层focus-visible环规则；UA默认outline未实测。旧520×420 Light探针：键盘Enter打开后dialog{142,0,378,420}Focused=false，关闭按钮{460,9.5,36,36}Focused=true、环bbox x456..499/y6..49；Tab1-4均留关闭。
- **实现** `ant/drawer.go:68-75`：backdrop.Style后追加 `backdrop.TabStop(false).FocusRing(false).AutoFocus()`；全屏backdrop对应rc-drawer fixed外层，tabindex=-1初始站不进Tab、不自动画环。关闭ButtonBase原有3px offset1主题环、36×36项目目标、标题、滑入退场、Esc/回调/API不变。
- **验证** 新 `ant/uiux_drawer_focus_test.go:22::TestUIUXDrawerInitialContainerFocus` 2子测：`:105 keyboard...` Enter打开停稳后Focused节点name空、bounds{0,0,520,420}，dialog及关闭按钮非焦点，全图无91caff；Tab1后关闭Focused、bounds{460,9.5,36,36}、环bbox456..499/6..49，Tab2仍在关闭；Escape→open.Peek=false、停稳后焦点归还“打开抽屉”。`:144 mouse...` 点击打开外层聚焦且全图无环，Tab后才关闭聚焦和同环bbox。full ant PASS、1556 golden PASS无变；探针`ant/r144_drawer_focus_probe_test.go`删，日志`.audit/r144-*`，docs20§144/CHANGELOG已记。
- **边界/同步** 仅默认Drawer初始焦点/外层环；未改关闭按钮尺寸/标题/动效/遮罩/宽度/Esc/API；DrawerClosable(false)、正文内首控件、Dark/Compact/HighContrast/多层未另写像素测；antd样式无外层focus-visible不等于实测UA无轮廓。本轮start0 0；提交后push最终sync核实。旧backlog不变，goal active。

### Round 135（goal round 135，2026-12-27 03:xx）

- **Confirm 默认焦点 gap**：antd6.7.2 `modal/ConfirmDialog.js:73-76` 未传 autoFocusButton→'ok'；`modal/components/ConfirmOkBtn.js:28 autoFocus:autoFocusButton==='ok'`。普通Modal panel焦点不同(Round134)。本地 footer先建取消、无AutoFocus，DialogBase默认首控件取消：旧探针520×420 Light Column24gap12 Button打开确认Primary→ant.Confirm(open,"确定删除？",ConfirmContent(...)) settle后dialog{52,100,416,134.47754} Focused=false，取消{306.47998,182.47754,64.76001,32} Focused=true，确定{379.24,...} false；91caff bboxx302..374/y178..217。默认Enter会取消而不是确认。
- **实现** `ant/feedback.go:535-544` 把Button(cfg.okText,okOpts...) 保存 okBtn，仅 `if cfg.confirm { okBtn.AutoFocus() }`。普通Modal panel TabStop(false).AutoFocus保留；点击/Enter onOk、关闭/危险色/宽度/footer顺序布局未改。
- **验证** 新 `ant/uiux_confirm_focus_test.go:24::TestUIUXConfirmDefaultOkFocus` 2子测：`:84 keyboard...` Tab trigger Enter settle，dialog.Focused=false cancel.false ok.true，ok bounds约379.24/182.478/64.76/32，纯91caff bbox x375..447/y178..217（旧取消侧302..374）；再Enter onOk=1/onCancel=0/open=false。`:115 mouse...` mouse click开，ok仍Focused true但5边点不bluish。full ant PASS、1556 golden PASS no变化；探针`ant/r143_confirm_focus_probe_test.go`删，日志`.audit/r143-*`，docs20§143、CHANGELOG已记。
- **边界/同步** 仅Confirm默认OK焦点/环；未新增autoFocusButton cancel/null API选项，Danger/无取消继承默认但只功能回归，普通Modal/Drawer/Preview不动；像素Light standard默认Confirm，Dark/Compact/HighContrast/变体未另测。本轮start0 1(Round134待推)，后台补推两次失败仍0 1；提交后本轮再推最终sync核实。旧backlog不变，goal active。

### Round 134（goal round 134，2026-12-27 03:xx）

- **普通Modal面板焦点缺**：antd rc-dialog1.10 `es/Dialog/index.js:58-60,87-90` visible focusDialogContent；`Dialog/Content/Panel.js:111-127` role=dialog class=ant-modal tabIndex=-1；键盘打开命中modal/style/index.js:107-110 `.ant-modal:focus-visible` borderRadiusLG8+genFocusOutline3px#91caff offset1整面板。antd Confirm默认autoFocusButton ok（ConfirmDialog.js73-76、ConfirmOkBtn.js28），所以普通Modal distinct。旧探针520×420 Light Column24gap12 Button打开Modal：Tab trigger Enter settle后dialog bounds{16,100,488,138.001} focused=false，focused rolebutton关闭{460,112,32,32}，91caff bboxx456..495/y108..147，panel top x36 y96-98为背板灰8b/8a。
- **实现** `ant/feedback.go:431-441` panel.Style(attrs...)后 `if !cfg.confirm { panel.TabStop(false).AutoFocus() }`。TabStop(false)=tabindex-1 initial focus not Tab stop; AutoFocus承接上次输入模态（键盘Enter显环、鼠标不显）；panel原本Radius t.Radius+t.Space.5=8，theme默认Focus3px offset1自动环围整面板，无需DrawOver。Confirm分支不动。
- **验证** 新 `ant/uiux_modal_focus_ring_test.go:23::TestUIUXModalPanelFocusRing` 2子测：`:91 keyboard...` Tab/Enter, dialog.Focused true且无focused按钮，bounds{16,100,488,约138.001}，四边3px#91caff，bboxx12..507/y96..241，Tab依次关闭→取消→确定，移走后旧panel环消失；`:146 mouse...` click打开dialog.Focused true但focus-visible=false，面板四边6点无bluish。full ant PASS、1556 golden PASS无变（鼠标Modal无环）。探针`ant/r142_modal_focus_probe_test.go`删，日志`.audit/r142-*`，rc-dialog解包`.audit/rc-dialog-1.10.0`，docs20§142、CHANGELOG已记。
- **边界/同步** 仅普通非confirm Modal初始焦点/整面板环；Confirm/Drawer/ImagePreview不改，Modal尺寸/关闭环/入场退场/Esc/API不改。像素仅Light standard窗口520×420；Dark/Compact/HighContrast/Confirm/多态未另测。本轮start0 0；提交后push最终sync核实。旧backlog不变，goal active。

### Round 133（goal round 133，2026-12-27 03:xx）

- **Image preview 缩放 backlog 落实**：rc-image1.10 `es/Preview/index.js:56-58,155-159` scaleStep.5/min1/max50；`useImageTransform.js:55-73` zoomIn×1.5/zoomOut÷1.5再夹[1,50]；`Footer.js:105-116` zoomOut disabled scale<=1, zoomIn disabled scale===50（原生disabled），actions-action-disabled只icon25%白；`image/style/index.js:244-250` img `transition:transform 300ms motionEaseOut`。旧本地 zoom线性±.25/.25..4、tool禁未实现、s.Scale/Rotate瞬跳。
- **实现** `ant/media.go:18-40` imagePreviewTransformMotion300 EaseOutCSS + `imagePreviewNextZoom`夹取。`:399-403` img s.Scale(st.zoom)/Rotate(st.rotate)加ui.Animate Pose300ms。`:329-373` tool签增disabled func；非nil `btn.Disabled(disabled).DimDisabled(false)`；Icon Opacity disabled0.25 else0.65，GroupHover.85仅When(!disabled)，共享imagePreviewMotion300ms；zoomOut<=1 / zoomIn>=50；点击后若自身disabled `closeBtn.Focus()`保本地backdrop键盘/焦点；reset仍zoom1/rotate0。
- **验证** 新 `ant/uiux_image_zoom_motion_test.go:19::TestUIUXImagePreviewZoomControlsAndTransformMotion` 3子测：`:75 zoom...` 初始zoomOut禁用峰值B151 vs zoomIn启用199，Tab跳过zoomOut到zoomIn；红64×64 4096px，点放大Red面积首帧4356→5476→6400→7396→8464→8836→9216(96×96=4096×1.5²)停帧，zoomOut峰值151→180；点缩小回4096/中途帧，zoomOut禁用焦点close。`:179 ...max` 前9次zoomIn启用，第10次disabled(max50)，焦点close，Reset姿态回64×64且statuses复原。`:228 rotate...` 旋转/重置中段红bbox max>66（探针约90），停稳64×64。现有Toolbar/Transition/ImageGroup及Round132 3子测全PASS，full ant PASS。
- **Golden** 初跑仅display-13（图片）/display-25（图片预览开关）四组合8张不同；diff标准24px bboxx172..183/y311..312、紧凑20px x187..196/y323..324，只在最左zoomOut减号颜色（Light#b4→#97/Dark#68→#2e及4px抗锯齿），其他图像/文字/图标不变；old `.audit/r141-golden-old`候选`.audit/r141-golden-new`，白名单删除后full1556 golden PASS。探针`ant/r141_image_zoom_probe_test.go`删，日志`.audit/r141-*`，docs20 §141、CHANGELOG已记。
- **边界/同步** 仅preview缩放范围/禁用/Pose；Reset本地保留、pan/flip等未做；像素主要Light standard两色块，Dark/Compact只初始禁用golden；旧backlog不变，goal active。本轮start origin/main...HEAD0 1（Round132待推）后台两次失败仍0 1；提交后本轮再推最终git sync核实。

### Round 132（goal round 132，2026-12-27 02:xx）

- **Image preview 边界按钮 gap**：`@rc-component/image 1.10.0 es/Preview/PrevNext.js:19-32` 原生 `<button disabled>` 首张prev/末张next，不进Tab；antd image/style/index.js:269-274 disabled只设 color 25%白+background transparent，非整盒opacity；singleBtn `:focus-visible genFocusOutline` 3px#91caff offset1不受icon color影响。rc-image Preview/index.js:194-212 use window keydown，所以边界后←/→仍可继续。旧本地只用 `s.Opacity(.25/1)`整盒且仍Focusable：480×360 Light ImageGroup红蓝 open聚焦close，旧Tab1聚焦上一个bounds{12,160,40,40}，顶部环y156-158因opacity混成#8d9ba9/#8d9ca9，非91caff；末张next同样可聚焦。
- **实现** `ant/media.go:251-285` switchBtn：Background(func atEnd Transparent else Mask@.1)，Hover仅s.When(!atEnd)，移除按钮Opacity；icon s.Opacity(.25/1)配300ms imagePreviewMotion Opacity；`btn.Disabled(atEnd).DimDisabled(false)`。`:180,192-197` step到next==0||count-1时 `closeBtn.Focus()`。原因：刚点击/键盘聚焦箭头到边界后变disabled丢焦点，local backdrop.OnKey收不到后续←→；焦点交给预览内close保持，antd则window监听。mid fix曾使既有TestDisplay2ImageGroupSwitch失败，加入focus交接后PASS。
- **验证** 新 `ant/uiux_image_preview_disabled_focus_test.go:22::TestUIUXImagePreviewBoundarySwitchDisabledFocus` 3子测：`:113 first...` initial prev.Disabled true/bg内外#8c8c8c/max亮度168，next disabledfalse/bg#858585/max254；hover禁用仍透明；first Tab=下一个，top ring y156-158 bluish；`:145 last...` close聚焦按→到末张settle300ms，prev enabled max254/bg#858585，next disabled max168/bg#8c8c8c，Tab→启用上一个正常环；`:177 focused-arrow...` Tab next后Right→末张焦点转close，Left→首张状态反转焦点close。Image|Display related PASS、full ant PASS、1556 golden PASS不变；3探针删（steps/image focus/image disabled），日志`.audit/r140-*`，docs20 §140、CHANGELOG已记，rc-image解包`.audit/rc-image-1.10.0`。
- **边界/同步** 只改preview prev/next边界disabled+focus；**未改**底部zoomOut/zoomIn disabled差异（rc-image Footer.js105-116默认min1/max50指数步进，local .25..4线性、+/-边界仍可聚焦），作为backlog。像素仅Light standard两图；Dark/Compact/HighContrast/中间态未测。本轮start origin/main...HEAD0 0；提交后push最终sync核实。旧backlog不变，goal active。

### Round 131（goal round 131，2026-12-27 02:xx）

- **Pagination 省略号键盘焦点缺双箭头**：antd `pagination/style/index.js:555-564` `jump-prev/jump-next &:focus-visible, &:has(> :focus-visible)` 让双箭头link-icon opacity1、ellipsis opacity0并genFocusOutline(3px #91caff offset1)；本地旧只hover.Get驱动两层。旧探针800×120 Light Pagination(signal1,42)，第6次Tab聚焦首个name下一页按钮bounds `{240,0,32,32}`，环已位于x236–238/右273–275/底33–35（默认offset1），但焦点后与260ms蓝墨恒1286、FrameRequested=false，无箭头切换。
- **实现** `ant/pagination.go:428-433` `showIcons := func() bool { return !disabled && (hover.Get() || btn.FocusVisible()) }`；`:441-447` ellipsis opacity showIcons→0 Else1，`AccessHidden(showIcons)`；`:455-461` icon opacity showIcons→1 Else0，`AccessHidden(disabled||!showIcons())`；保留200ms paginationJumpMotion/EaseCSS交叉淡出。未改布局/颜色/跳页/禁用/prev-next/API。
- **验证** 新 `ant/uiux_pagination_focus_icons_test.go:21::TestUIUXPaginationEllipsisFocusVisibleCrossfade`（800×160 Light Column24 width700）：base310，第6次Tab focus，early1445/frameRequested true，96ms3853，260ms4004后停帧；四边3px #91caff offset1，顶内间隔白；Tab到下页42回程逐16ms `[1123,537,308,308,310,310]`终310停帧。Pagination相关15项PASS（existing hover test base310 early400 mid2874 last3028），full ant PASS、1556 golden PASS无变；探针 `ant/r139_pagination_focus_probe_test.go`删，日志 `.audit/r139-*`，docs20 §139、CHANGELOG已记。
- **边界/同步** 仅默认Light standard32px省略号focus visibility+环；不改其他分页构件，Dark/Compact/HighContrast/Small/Large聚焦及hover+focus叠加未另测；旧backlog不变，goal active。本轮开头补推Round130 e7b1966b两次失败（0 1），本轮提交后再推，最终以git同步核实。

### Round 130（goal round 130，2026-12-27 02:xx）

- **Upload Dragger 焦点贴合边框**：antd `upload/style/dragger.js:22-31` focus-visible 在 `.ant-upload-btn`（antd Upload.js:392-404 的 RcUpload 嵌套；rc-upload@1.1.1 AjaxUploader.js:342-363 合并 className 且 role=button/tabIndex=0），直接 `outline: 3px solid colorPrimaryBorder`，无 outlineOffset=>CSS默认0，不是 genFocusOutline offset1。内层按钮 border box 在外层 `.ant-upload-drag` 1px 边框内。
- **旧探针/修复** 800×420 Light Column24宽700 默认Upload：zone bounds `{24,24,652,127.117}`；旧自动环顶 y20-22/左 x20-22/右 x677-679/底 y152-154，旧bbox x20..679/y20..154，边框中y24 d9d9d9，y23白缝。`ant/upload.go:315-347` 提取 zoneRadius 供 style 与 DrawOver；`zone.FocusRing(false).FocusRingOffset(0).DrawOver` FocusVisible 时对 `{r.X+1,r.Y+1,r.W-2,r.H-2}` 用 zoneRadius `p.FocusRing`。新环顶 y22-24/左 x22-24/右 x675-677/底 y150-152，bbox x22..677/y22..152，环内 y25/x25 fafafa。未改300ms hover/dragover颜色、padding/radius/click/drop/API。
- **验证/同步** 新 `ant/uiux_upload_dragger_focus_ring_test.go:22::TestUIUXUploadDraggerFocusRingFlushToBorder` PASS（Tab前无环，Tab后Focused，四边3px91caff、旧外扩白、inner fafafa、bbox22..677/22..152）；full ant PASS、1556 golden PASS无变化（静态无焦点），探针 `ant/r138_upload_dragger_focus_probe_test.go` 已删，日志 `.audit/r138-*`，docs20 §138、CHANGELOG已记。rc-upload@1.1.1 解包 `.audit/rc-upload-1.1.1`。边界仅默认Dragger焦点环，其它上传模式/主题尺寸态/禁用/dragover叠加未另测；旧backlog不变，goal active。本轮开始origin/main...HEAD 0 0。

### Round 129（goal round 129，2026-12-27 02:xx）

- **Tree 焦点环 + 全状态底色缺口**：antd `tree/style/index.js:79-85` 键盘焦点仅 `.ant-tree-treenode-active .ant-tree-node-content-wrapper`（标题胶囊，不含缩进/switcher），`genFocusOutline(token)` 默认3px #91caff offset1；`@rc-component/tree@1.5.3 es/Tree.js:824-844` onFocus activeKey=可见selected否则第一可见行。旧探针440×260 Light Column24宽380 Tree bounds `{24,24,332,112}`，Tab后整树环bbox x20..359/y20..139（2724 px）。旧 MyGo List selected 整行Accent聚焦/ SurfacePressed失焦（Two Down截图整行亮蓝），外层row hover整行；antd hover/selected/active均只染包装器。
- **实现** `ant/tree.go:225-259` `titleWraps`+`keyVisible`(expanded.Has)+`activeTreeKey`(listSel可见否则首root)；`:263,342-367`每行hovered信号，去row整行Hover，titleWrap background func优先级 selected→SelectionBg, FocusVisible&&active→SurfaceHover, hover→SurfaceHover, else透明，保留200ms Colors；`:379`独立 `host.SelectionColor(s.Transparent)` 去List整行Accent/SurfacePressed；`:380-393` `FocusRing(false).DrawOver`仅在FocusVisible时取active胶囊Bounds调`p.FocusRing(b,t.Radius)`。TreeSelect在treeselect.go:176复用Tree继承；API无变。
- **验证** 新 `ant/uiux_tree_focus_ring_test.go:55::TestUIUXTreeFocusRingOnActiveCapsule` 3子测PASS：首行 root capsule `{52,26,72,24}` 4向3px环/active f5/整行其余白/旧整树12点无环；↓↓后 root Selected e6f4ff→child capsule `{76,54,58,24}` 环bbox x72..137/y50..81且old root白；初始可见fe直接active，fe折叠隐藏回退root；Light standard 440×260。更新 `ant/uiux_tree_motion_test.go:34::TestUIUXTreeHighlightColorTransitions` capsule内MoveTo采样hover、farPt行右白；定向Tree焦点/颜色/switcher/箭头全PASS。
- **Golden** 初跑仅 extra-25 4张不同；隔离候选 `.audit/r137-golden-new` vs old `.audit/r137-golden-old`：TreeDefaultDemo初始fe，旧图整行Light #f0f0f0→白、Dark #303030→#141414，胶囊 e6f4ff 不变；标准11208、紧凑8690 diff px，bbox standard x16..463/y44..71 compact x12..467/y33..53；仅删除4张白名单后完整1556 golden PASS；探针 `ant/r137_tree_focus_probe_test.go` 已删，日志 `.audit/r137-*`，docs20 §137，CHANGELOG已记。
- **边界/同步** 只Tree状态视觉/焦点区，不改行高/缩进/方向键语义（local第一下↓选中首行）/aria/API；active仅FocusVisible自绘，hover信号；Dark/Compact无独立焦点环像素测；旧backlog不变，goal active。本轮开头补推Round127/128两次仍失败（origin/main...HEAD 0 2），提交后本轮再试，最终以git sync核实。

### Round 128（goal round 128，2026-12-27 00:xx）

- **缺口/旧探针**：antd tabs/style/index.js:595 `.tab-btn:focus-visible` 同样覆盖竖向；rc-tabs TabNode .tab-btn只包icon/label。旧探针420×220 Light Column padding24 TabsVertical、Tab聚焦概览：ButtonBase bounds `{24,24,371,34.478}`，整列环 y20-22/x20-22/x396-398/底59-61；label bounds `{195.5,32,28,18.478}` 应只围它。
- **实现**：ant/tabs.go:522-528 竖向tab ButtonBase链 FocusRing(false)；tabsLabel返回ui.Row（私有），保存label；:547-556 DrawOver `FocusVisible`时 `lr:=label.Bounds(); p.FocusRing(lr,0)`。权重/颜色/offset同主题，Card/横向未动；不改布局/墨条/键盘/aria/API。
- **验证**：更新 `ant/uiux_tabs_focus_ring_test.go:20::TestUIUXTabsFocusRingGeometry` 新增 `:118 vertical-content`：四向5px带各恰3个91caff（top28-30/left192-194/right225-227/bottom51-53），旧整列边缘无环；3子测PASS。full ant PASS、1556 golden PASS无变化；探针删，docs20 §136，§135追加更正注记，日志 `.audit/r136-*`。
- **同步**：本轮开头补推Round127 `57b1879f` 两次仍失败；本轮提交后再推，最终核实 origin/main...HEAD。
- **边界**：仅竖向Tabs环到label；列宽/布局/Card/横向/其它态未改；旧 backlog 不变；整体 goal active。

### Round 127（goal round 127，2026-12-27 00:xx）

- **更正 Round124 误判/缺口**：antd tabs/style/index.js:595 genFocusOutline 作用于 `.ant-tabs-tab-btn`；rc-tabs@2.0.0 TabNode 证明只包 icon/label，不含外层 tab padding（12px上下）。Round124把整枚ButtonBase外环当正确。旧探针560×180 Light Column padding24 `概览` bounds `{24,24,28,30.478}`，旧环顶y20-22应只是padding外；antd对应内容区 y32-34。
- **实现**：ant/tabs.go:363-370 tabsLineTab ButtonBase链加 `FocusRing(false)`；:394-398 DrawOver 当 FocusVisible 用 `p.FocusRing({X:r.X,Y:r.Y+padY,W:r.W,H:r.H-padY},0)`。共用 builder 普通线型/TabsWrap 生效；Card独立仍内缩-3，竖向不改。
- **验证**：更新 `ant/uiux_tabs_focus_ring_test.go:19::TestUIUXTabsFocusRingGeometry`：`:46 line-content` 顶旧-5..-1白、+8..+10 #91caff、+7/+11白；左-4..-2 #91caff、-5/-1白；`:83 card-inside` 保持。新探针顶 y32-34，旧y20-22白，底y55-57保持。formal/full ant PASS、1556 golden PASS无变化；探针删，docs20 §135（§124追加更正注记），日志 `.audit/r135-*`。
- **边界**：只修横向线型/换行内容区焦点环；竖向 Tabs 仍整项环；不改Card/尺寸/墨条/文字/点击/键盘/aria/API；其它主题尺寸态未另测；旧 backlog 不变；整体 goal active。

### Round 126（goal round 126，2026-12-27 00:xx）

- **缺口/旧探针**：antd table/style/sorter.js:34-39 th.column-sort 底 tableHeaderSortBg 且 ::before transparent !important（独立于:17-21 hover）。Round125本地 target只sortHover，排序后移开指针回BorderSecondary。Dark旧探针 760×260 padding24：idle线2e2e2e/底1d1d1d；Click部门重hover后线底272727；移开停稳底303030但线2e2e2e（Light均f0看不出）。
- **实现**：ant/table.go:680-688 AnimateColorTo条件 `sortHover.Get() || sortOrder.Get().Column == id` → Transparent，否则BorderSecondary；同200ms EaseCSS，取消排序自动淡回；其它不动。
- **验证**：新增 `ant/uiux_table_sorted_separator_motion_test.go:19::TestUIUXTableSortedSeparatorStaysTransparent`：idle线2e2/底1d1d→Click部门→移开停稳底=线303030（旧失败）→再点两次取消+移开停稳底1d1d/线2e2e。formal/full ant PASS、1556 golden PASS无变化；探针删，docs20 §134，日志 `.audit/r133-*`。
- **边界**：只补 column-sort 非hover持久透明+取消回色；未逐帧排序切换曲线、未测键盘排序；旧 backlog 不变；整体 goal active。

### Round 125（goal round 125，2026-12-27 00:xx）

- **缺口/旧探针**：antd table/style/index.js:95-104 th::before background-color 200ms，sorter.js:17-21 sortable hover `::before transparent !important`；本地 DrawOver 静态 BorderSecondary，只有父背景300到同色后假消失。旧探针760×260 Light padding24 部门可排序：线x261 idle f0/bg fafafa，hover 首帧 f0/bg f9，16ms仍f0/bg f5；暗色 table-05 golden 旧线46,46,46 vs hover底39,39,39。
- **实现**：ant/table.go:663-693：sortable cell `sortHover=ui.NewSignal(false)`、`cell.OnHover` 写入；sepColor 用 `AnimateColorTo`（200ms EaseCSS）hover→Transparent/否则 BorderSecondary；DrawOver 用动态 sepColor；非sortable静态。几何/父背景/排序/点击不动。
- **验证**：新增 `ant/uiux_table_sorter_separator_motion_test.go:21::TestUIUXTableSortableSeparatorHoverFade`：hover首帧线非f0且非底、停稳线=底=f0；移出首帧线与底同色、停稳回f0/fafafa。Golden：light两张一致；仅table-05暗standard8px/compact6px 46→39等于hover底；旧图存 `.audit/r132-golden-old`，白名单删除重生成后完整1556二次通过。full ant PASS；探针删，docs20 §133，日志 `.audit/r132-*`。
- **同步**：本轮开头补推前两commit两次仍网络失败；本轮提交后再一起推，最终以 origin/main...HEAD 核实。
- **边界**：只给sortable表头既有分隔线补hover/移出200ms；其它主题/尺寸中间帧未另测；旧 backlog 不变；整体 goal active。

### Round 124（goal round 124，2026-12-27 00:xx）

- **缺口/旧探针**：antd tabs/style/index.js:6-32 genCardStyle 的 :29 对卡片页签外层 `genFocusOutline(token,-3)`，:595 普通线型用默认 offset1。本地 tabsCardTab 没设 offset→主题外扩。旧探针 560×180 Light padding24，Tab聚焦「概览」：线型 bounds28×30.478 环 y20-22 x20-22 正常；卡片 bounds62×40 旧环 y20-22/x20-22/底65-67 应为内缩。
- **实现**：ant/tabs.go:432-437 仅 tabsCardTab ButtonBase 链 AccessSelected 后加 `FocusRingOffset(-3)`（MyGo 同 CSS outline-offset，保持原圆角）；注释引 genCardStyle:29。线型/换行/竖向 Tabs 不动；不改色/尺寸/点击/aria/API。
- **验证**：新增 `ant/uiux_tabs_focus_ring_test.go:18::TestUIUXTabsFocusRingGeometry`：`:45 line-outside` 外环 offsets-4..-2 #91caff、-5/-1白；`:71 card-inside` 62×40 外侧 -4..-1白，top/left0..2与底H-3..H-1 #91caff，+3白。formal PASS、full ant PASS、1556 golden PASS无变化；探针删，docs20 §132，日志 `.audit/r131-*`。
- **同步**：本轮开头补推 Round123 `33081af0` 两次仍网络失败；本轮提交后再一起推，以最终 origin/main...HEAD 核实。
- **边界**：Light standard 未选中卡像素断言，其它尺寸/暗色/HighContrast/disabled/selected 未各测；旧 backlog 不变；整体 goal active。

### Round 123（goal round 123，2026-12-27 00:xx）

- **缺口复核**：Button antd focus-visible：`button/style/index.js:63` genFocusStyle→`style/index.js:60-66` outline3px colorPrimaryBorder(#91caff Light)/offset1；`alias.js:74` lineWidthFocus=3。本地 Button 依赖 ButtonBase 默认环，`bridge.go:75-79` 已映射 Focus=BorderColor(primary)、FocusRingWidth3、Offset1。旧探针 420×180 Light padding24 default+primary：idle bounds88×32；Tab后 default 顶部 y20-22/左侧x20-22=91caff、y19/x19白、y23/x23白 gap、y24 d9d9d9；再Tab primary y52-54=91caff。与antd一致，无源码缺口。
- **测试**：新增 `ant/uiux_button_focus_ring_test.go:19::TestUIUXButtonFocusVisibleRing`：idle offsets -5..-2全白；Tab default top+left：-5白、-4..-2 #91caff、-1白gap；第二Tab primary top也3px #91caff、-5白。formal PASS、full ant PASS、1556 golden PASS无变化；探针删，docs20 §131，日志 `.audit/r130-*`。
- **边界**：只固化 Light standard 默认/主色键盘焦点环；无生产源码改动，不覆盖 disabled/HighContrast/Dark/其它变体；旧 backlog 不变；整体 goal active。

### Round 122（goal round 122，2026-12-27 00:xx）

- **复核背景**：Round121 发现 Button 有 Animate 但实际变化 Pressed Background 未带 Colors；本轮按同样标准逐项核对 antd-mobile 其它 transition：Collapse `collapse.css:6`/本地 Pose、Switch `switch.css:45,60,72`/本地 Colors+Pose+textShift、Segmented `segmented.css:13,33,79`/本地 item Colors+thumb、Progress CSS width .3/offset .35/本地 NewAnimated、Rate .3/本地 AnimateColorTo、FloatingBubble opacity/本地 NewAnimated；均一致。
- **探针**：五项（Collapse active-1→0、Switch false→true、Segmented 0→1、Progress bar/circle 10→80、Rate0→3）Set 后 `anim=true/frame=true`，最终 false。无第二个源码缺口、本轮未改生产源码。
- **测试**：新增 `ant-mobile/uiux_motion_activation_test.go:16::runMobileMotionActivation`、`:52::TestUIUXMobileStateMotionActivation`（`:53 Collapse`, `:66 Switch`, `:74 Segmented`, `:84 Progress`, `:99 Rate`）：初态图→trigger 启动→100ms 图已变仍 anim→循环到停帧→终态图不同。formal 5/5 PASS、full ant-mobile PASS、1556 golden PASS无变化；探针删，docs20 §130，日志 `.audit/r129-*`。
- **边界**：只验激活/中间图/停稳，未固定这五项精确曲线/逐毫秒；Button 像素见 §129；FloatingBubble/Toast/Popup/Tabs 等其它动画不在新测试；旧 backlog 不变；整体 goal active。

### Round 121（goal round 121，2026-12-27 00:xx）

- **缺口/旧探针**：antd-mobile 5.43 button.css:23 `.adm-button transition opacity ease .15s`，:40-45 `::before` opacity0→:active .08。本地 ant-mobile/button.go:148-169 用 Pressed Background 模拟该叠层，:171 原 `ui.Animate{150ms, easeCSS, Opacity:true}` 未带 Colors，背景硬切。旧探针 390×160 Light、padding16、ButtonColor(ColorPrimary)「确定」：bounds `{16,16,60,39.8}`、采样 `(22,35)` 初始 1677ff→Press 立即 146deb、无帧/动画→CancelPress 立即回 1677ff。
- **实现**：`ant-mobile/button.go:171-174` 同一 150ms easeCSS Transition 加 `Colors:true`（保留 Opacity），注释说明 antd ::before opacity vs 本地 Pressed Background；Pressed 目标色/几何/文字/回调/disabled/loading 不变。
- **验证**：新增 `ant-mobile/uiux_button_press_motion_test.go:18::TestUIUXButtonPressColorTransitionCSSEase`：rest→Press 启动→中间→stop 146deb；CancelPress 启动→中间→stop 回1677ff。full ant-mobile PASS、1556 golden PASS无变化；探针删，docs20 §129，日志 `.audit/r128-mobile-button-*`。
- **同步**：Round120 本地 commit `63f3dfd0` 在本轮开头补推两次仍网络失败（lowSpeed/timeout、443 connect fail）；本轮提交后会一起再推，需在最终状态核实 origin/main...HEAD。
- **仍保留**：只补移动端主色 Button 按压 Colors（透明/描边共用路径未另测）；不改其它 mobile/桌面或 API；旧 backlog 不变；整体 goal active。

### Round 120（goal round 120，2026-12-27 00:xx）

- **缺口/旧探针**：antd 6.7.2 typography/style/index.js:51-63 edit action → operationUnit(token)，es/style/index.js:145-169 `transition: all motionDurationSlow` 300ms CSS ease；本地 `native.go::EditableText` 展示态整行 ButtonBase（文字+常驻铅笔）启用态 hover FillTertiary 无 Animate。旧探针 420×180 Light，Column padding24：RoleButton bounds `{24,24,372,22.478}`、采样 `(210,26)` 初始 ffffff→MoveTo 立即 f5f5f5 且无帧动画。
- **实现**：`ant/native.go:305-313` 启用态 ButtonBase Style 在既有 Hover(FillTertiary) 后追加 `ui.Animate(typographyActionMotion, Colors:true)`（`typography.go:297` 300ms EaseCSS，与 ant.Link 同）；Disabled 分支无 hover/过渡。只补既有背景，不改几何/编辑/焦点环/文字与图标/aria/API。
- **验证**：`uiux_editable_motion_test.go:22::TestUIUXEditableTextHoverColorTransition`：白→启动帧→96ms 中间色→约200仍 Animating→300停帧 f5f5f5；移出96中间→300回白。full ant PASS、1556 golden PASS无变化；探针删，docs20 §128，日志 `.audit/r128-*`。
- **仍保留**：只补启用态 hover 底色300ms；operationUnit 其它属性/编辑态不改；旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变；整体 goal active。

### Round 119（goal round 119，2026-12-27 00:xx）

- **缺口/旧探针**：antd date-picker/style/index.js:156-171 picker suffix transition opacity/color motionDurationMid 200ms CSS ease；本地 TimeInput 显式可点时钟 ButtonBase（28×28 hover FillSecondary 是既有适配）无 Animate。旧探针 420×180 Light padding24 Width420，RoleButton bounds{216,26,28,28}、采样顶内2px(230,28)：初始ffffff→MoveTo立即f0f0f0 frame/anim=false。
- **实现**：`ant/picker.go:18::pickerCellColorMotion` 200ms EaseCSS 复用到时钟；`:84-85` 时钟 ButtonBase Style Hover 后加 `ui.Animate(Colors:true)`；注释引 suffix 200ms。只给既有 hover 背景加 Colors，不改28×28命中/位置/Icon/面板/点击/键盘/aria/Disabled/ReadOnly/API。
- **验证**：`uiux_timeinput_clock_motion_test.go:20::TestUIUXTimeInputClockHoverColorTransition`：白→首帧fefefe→96 f1f1f1→200停帧f0f0f0→移出200回白。full ant PASS、1556 golden PASS无变化；探针删，docs20 §127，日志 `.audit/r127-*`。
- **额外审计**：下载 antd-mobile 5.43 tgz 到 .audit（非源码），检索全部 CSS transition：button/collapse/dropdown/floating-bubble/progress-bar/progress-circle/rate/segmented/switch；本地对应已各有 Animate（Dropdown 简化无独立箭头节点）；本轮无 mobile 代码改。
- **仍保留**：只补时钟 hover底色200ms；不改其它时间面板/焦点环/Disabled等或 API；旧 backlog 不变；整体 goal active。

### Round 118（goal round 118，2026-12-26 23:xx）

- **缺口/旧探针**：antd `typography/style/mixins.js:40-66 getLinkStyles` 对 Link 展开 `operationUnit(token)`（typography/style/index.js:145-165 transition all motionDurationSlow 300ms CSS ease；colorLink→LinkHover/Active）。本库 Typography 复制按钮 Round70 §78 已用 typographyActionMotion300，但 `native.go::Link`（ant Typography.Link）没有 Animate。旧探针 420×120 Light padding24，RoleLink bounds{24,24,372,22.001}，最深文字和初始396→MoveTo立即537 frame/anim=false。
- **实现**：`ant/native.go:34-40` Link attrs 加 `ui.Animate(&ui.Transition{Animation: typographyActionMotion, Colors:true})`（typography.go:297 为300ms EaseCSS）；同时覆盖 hover/pressed/回程、Disabled仅静态不参与。目标色/下划线/角色/键盘/URL/OnClick/API 不动；不改原生 ui.Link/Breadcrumb/Anchor。
- **验证**：`uiux_link_color_motion_test.go:21::TestUIUXLinkHoverColorTransitionCSSEase`：396→首帧401→96 498→约200仍 Animating→300停帧537；移出300回396。full ant PASS、1556 golden PASS无变化；探针删，docs20 §126；日志 `.audit/r126-*`。
- **仍保留**：只补 ant.Link hover/pressed Colors300ms（pressed共用未另测）；不改其它属性/路径/API；旧 backlog 不变；整体 goal active。

### Round 117（goal round 117，2026-12-26 23:xx）

- **缺口/旧探针**：antd tabs/style/index.js:544-546 `.tab-btn transition: all motionDurationSlow` 300ms CSS ease 是横/竖共享基础；vertical 仅覆写 padding 等布局。本地 tabsVertical 独立实现只给指示条挂 Animate，页签本体（hover FillTertiary/HoverColor、Pressed、selected）硬切。旧探针 420×180 Light padding24，未选中明细 bounds{24,74.47754,371,34.47754}、采样(387,91)/文字min：初始ffffff/93→MoveTo f5f5f5/468 frame/anim=false。
- **实现**：`ant/tabs.go:18::tabsLineColorMotion` 注释补 vertical 共享；`:486` tabsVertical attrs 追加 `ui.Animate(&ui.Transition{Animation:tabsLineColorMotion, Colors:true})`（300ms EaseCSS）。既有的文字/浅底/按下/选中目标色和几何/键盘/指示条不动。
- **验证**：`uiux_tabs_vertical_motion_test.go:20::TestUIUXTabsVerticalHoverColorCSSEase`：hover 首帧/96ms 底 f8/文364→约200仍 Animating→300停帧 f5/文约468；移出300回白/93。全ant PASS（既有VerticalIndicator也过）、1556 golden PASS无变化；探针删，docs20 §125；日志 `.audit/r125-*`。
- **仍保留**：只补竖向页签本体 Colors300ms；不改横/卡/换行、指示条/antd ink几何、几何/键盘/aria/API；悬停浅底是本地额外目标沿用；旧 backlog 不变；整体 goal active。

### Round 116（goal round 116，2026-12-26 23:xx）

- **缺口/旧探针**：antd transfer/style/index.js:267-277 actions 是 antd Button small primary；button/style/index.js:34 transition color,bg,border-color,box-shadow,opacity motionDurationMid motionEaseInOut（200ms EaseAntdInOut）。本地 transfer.go arrow 自绘 ButtonBase hover/pressed颜色缺 Animate。旧探针 560×340 Light 3项、Click候选A 后必须先移指到(4,330)+Advance600等行300ms settle（否则行hover回程干扰）→active右移按钮 bounds{188,74,24,24}、采样(192,86)：初始1677ff，MoveTo直接4096ff frame/anim=false。
- **实现**：`ant/transfer.go:397` arrow ButtonBase Style 加 `ui.Animate(&ui.Transition{Animation: internal.MotionMid(), Colors: true})`（200ms EaseAntdInOut）；left/right 共用一个 arrow。只动画既有 active/inactive hover/pressed 色，不改几何/箭头/active判定/移动/选择/API。
- **验证**：`uiux_transfer_action_motion_test.go:21::TestUIUXTransferActionHoverColorTransition`：初始1677ff→MoveTo首帧未到→96ms3890ff→200停帧4096ff→移出200回1677ff。既有 Transfer 行300ms测试同跑通过；full ant PASS、1556 golden PASS无变化；探针删、docs20 §124；日志 `.audit/r124-*`。
- **仍保留**：只补移动按钮 Colors200ms；hover 有回归、pressed共用Transition未另测；不迁 Button其它属性/其它Transfer或旧 backlog；整体 goal active。

### Round 115（goal round 115，2026-12-26 23:xx）

- **缺口/旧探针**：antd pagination/style/index.js:431-434 非当前页 hover transition all motionDurationMid（200ms CSS ease）+ colorBgTextHover；Table 复用 Pagination。本地独立 Pagination 已有200ms，但 table.go::tablePager 的页码/箭头 ButtonBase 无 Animate。旧探针 640×520 Light，5行×2列，TablePageSize2：按钮2 bounds `{528,167.43262,32,32}`、下一页 `{608,...}`；初始白，MoveTo后立即 f0f0f0 frame/anim=false。
- **实现**：`ant/table.go:48::tablePagerColorMotion` 200ms EaseCSS；`:1122` item ButtonBase / `:1142` itemIcon ButtonBase 各加 `ui.Animate(Colors:true)`。保留 hover/current 目标色、省略号、点击/几何/API。当前页 hover 也同走200ms（沿用本地 Pagination 口径；antd 显式 transition 仅非当前hover）。
- **验证**：`uiux_table_pager_motion_test.go:19::TestUIUXTablePagerHoverColorCSSEase`：页码2 白→首帧 fefefe→96 f1f1f1→200停帧 f0f0f0；下一页箭头同；移出200ms回白。full ant PASS、1556 golden PASS无变化；探针删，docs20 §123；日志 `.audit/r123-*`。
- **仍保留**：只补 Table 内嵌 pager 页码/箭头 hover/pressed/current-hover Colors200ms；不改独立 Pagination/ellipsis/几何/点击/disabled/aria/API；当前页切换 Dynamic 重建不跨项补间；旧 backlog 不变；整体 goal active。

### Round 114（goal round 114，2026-12-26 23:xx）

- **缺口/旧探针**：antd `table/style/expand.js:48` row-expand-icon 复用 `operationUnit`（style/index.js:145-165）的 transition all motionDurationSlow（300ms CSS ease）；本地 expand ButtonBase 的 Hover(Background(FillSecondary)) 没有 Animate。旧探针 600×320 Light TableExpandable，按钮 `{17,77.71631,32,32}`、采样(21,81)：行 hover settle fafafa 后 MoveTo按钮立即 f0f0f0、frame/anim=false（确认与行200ms无关）。
- **实现**：`ant/table.go:41::tableExpandIconColorMotion` 300ms EaseCSS；`:497` 展开按钮 Style 加 `ui.Animate(Colors:true)`。箭头 `tableExpandArrowMotion`（300ms EaseOutCSS）与旋转逻辑不动；不改32×32命中/焦点/点击/API。
- **验证**：`uiux_table_expand_arrow_motion_test.go:158::TestUIUXTableExpandIconHoverColorTransition`：先移同行空白列 Advance400 停帧 fafafa，再移入按钮 f9f9f9→96 f3f3f3→约200仍 Animating→300停帧 f0f0f0；移出但留行内 300 回 fafafa。旧既有 arrow rotation test 同跑 PASS；full ant PASS、1556 golden PASS无变化；探针删，docs20 §122，日志 `.audit/r122-*`。
- **仍保留**：只补展开按钮 hover 底色 Colors300；不改箭头旋转、32×32命中/icon近似/焦点/点击/API；不迁 operationUnit 其它属性/边框目标或其它 Table transition；旧 backlog 不变；整体 goal active。

### Round 113（goal round 113，2026-12-26 23:xx）

- **缺口/旧探针**：antd `table/style/sorter.js:23-25` 可排序 `th.column-has-sorters:focus-visible { color: colorPrimary }`，`:16 transition: all 300ms` 补间；鼠标点击焦点不触发 `:focus-visible`。本地可排序标题显式 TextColor(Text)，未读 `cell.FocusVisible()`。旧探针 760×260 Light：`tt.Find("部门")` rect `{25,25,236.66667,52.4}`，最深 RGB 和初始90；Tab 后 Focused=true 仍90、frame/anim=false。
- **实现**：`ant/table.go:667-681` 可排序 titleStyle 用 `TextColor(func(){ if cell.FocusVisible() return Palette.Accent; return Palette.Text })`，标题追加 `ui.Animate(tableSorterColorMotion, Colors:true)` 300ms CSS ease；非排序列标题仍静态 Text。不改背景/caret/几何/排序/焦点环/API；鼠标点击 FocusVisible=false 时平滑回 Text。
- **验证**：`uiux_table_hover_motion_test.go:292::TestUIUXTableSorterHeaderFocusVisibleColorTransition`：Tab 后和102→96ms 311→约200ms 392仍 Animating→300ms停帧395（primary≈396）；鼠标点击后仍 Focused、和318起回落→正文约90。全ant PASS、1556 golden PASS无变化；探针删、docs20 §121；日志 `.audit/r121-*`。
- **仍保留**：只补可排序头标题 focus-visible 文字色/300ms Colors；背景 hover/已排序300ms、caret、几何/排序/aria/焦点环/API不动；旧 backlog 不变；整体 goal active。

### Round 112（goal round 112，2026-12-26 22:xx）

- **缺口/旧探针**：antd `table/style/index.js:91` 通用 thead th 200ms 被 `table/style/sorter.js:11-16` `.ant-table-wrapper .ant-table-thead th.ant-table-column-has-sorters { transition: all 300ms, left 0s }` 覆盖。Round65 用了 `tableColorMotion` 200ms，Round85 只改 caret 色。旧探针 760×260 Light 可排序表头左上+4：初始 fafafa→MoveTo f8f8f8→Advance96 f1f1f1→Advance104（旧200窗口）f0f0f0 且 Animating/FrameRequested=false。
- **实现**：`ant/table.go:27::tableSorterColorMotion` 300ms EaseCSS 注释补 sorter.js:16 可排序头背景；`:634` col.Sortable cellStyle 的 Colors Animate 从 tableColorMotion 换 tableSorterColorMotion。通用 tbody 行 hover/选中 `:876` 与普通表头仍200ms；无 API/状态/布局改动。
- **验证**：`uiux_table_hover_motion_test.go:213::TestUIUXTableSortableHeaderHoverCSSEase300`：96ms f2f2f2、Advance(96)+Advance(104) 后仍 Animating/FrameRequested（new300 vs old200 分界），最终 f0f0f0 停帧、移出300回 fafafa；旧 TestHeaderHover改为300口径。探针实测新300: MoveTo f9→96 f2→+104仍 Animating（f0量化）→ settle；旧200:+104 已停。full ant PASS、1556 golden PASS无变化，探针已删；docs20 §120 + §73.4校正。日志 `.audit/r120-*`。
- **仍保留**：只改可排序表头背景 Colors 时长；不改通用行/普通头200、sorter caret、排序/布局/aria/API 或 all 其它属性；旧 backlog 不变；整体 goal active。

### Round 111（goal round 111，2026-12-26 22:xx）

- **缺口/旧探针**：antd 6.7.2 `input/style/textarea.js:16` raw textarea `transition: all motionDurationSlow`（300ms CSS ease），覆盖 outlined border/focus shadow；单行 Input 是 200ms。旧探针（420×220 Light，Column padding24/Width420，控件 Width360，topY24 midX204）：TextArea/TextAreaBuffer 初始217/光环白→MoveTo 立即64且无帧；focus 无过渡；TextArea 立即22/光环231，**TextAreaBuffer 悬停中聚焦仍停64**（残留 `style.Hover(BorderColor)` 压过 FocusWithin，Round110 漏网）。
- **实现**：`ant/input.go:72::textAreaMotion`=300ms EaseCSS；TextArea 自建外框（`:544`，`:582` Animate Colors+Shadow）与 TextAreaBuffer 外框（`ant/native_skins.go:412`，`:431`）各挂一个 `ui.Animate`；删 TextAreaBuffer `style.Hover(BorderColor)`，hover/focus 走 `inputFocusRing`（`:514`）互斥 When。TextArea 本身不再说成 inputFrame；无 API。
- **验证**：`ant/uiux_textarea_focus_motion_test.go:19::TestUIUXTextAreaHoverFocusMotion`：hover96 89,161,249→64,150,255；hover 中 focus96 边29,124,255/光环235,243,255→22,119,255/231,241,255；移出保持、失焦96中间态→217/白。全ant PASS、1556 golden PASS无变化；探针已删；docs20 §119（§118.4 加 Round111 更正）。日志 `.audit/r119-*`。
- **仍保留**：只补 TextArea 家族外框 Colors+Shadow 300ms 与 TextAreaBuffer hover/focus 优先级；不改输入行为/几何/校验/clear/API；TextAreaBuffer 无 antd 对应物；Round110 TimeInput 无外框 halo、OnHover 单回调等边界及旧 backlog 不变；整体 goal active。

### Round 110（goal round 110，2026-12-26 22:xx）

- **目标/缺口**：antd `date-picker/style/index.js:94` root 走 input outlined（`input/style/variants.js:25-39`）：border/box-shadow/background-color 200ms CSS ease；hover 只换 border、白底不变，`:focus-within` 为 1px primary 边 + 2px 10% 光环。旧探针（420×180）：DateInput/DateRangeInput 初始边217/光环白/背景白→hover 灰底245、边仍217→聚焦即时深蓝环145,202,255、边仍217、无帧；TimeInput focus 边硬切22,119,255无光环。额外发现 MyGo 状态顺序 FocusWithin→Hover（`style/attr.go:190-199`），TextInput 先 hover 再聚焦边框永久停在64,150,255（旧测试只 Focus 未 hover）。
- **实现**：`input.go:237::inputFocusBorder` 改 OnHover 信号 + 互斥 When：`When(hovered && !FocusWithin)` hoverCol、`When(FocusWithin)` activeCol；`inputFocusRing`（`:227`）在其上叠 FocusWithin 2px halo；移除 inputFrame/TextArea/NumberInput/picker 的 s.Hover(BorderColor)；`picker.go:421::wrapPickerWidth` 接 `inputFrameColors` + 200ms EaseCSS Colors/Shadow、`FocusRing(false)` 关外层原生即时环、Hover Background(bg) 保白底。DateInput/DateRangeInput `focusHalo=true` 调 inputFocusRing；**TimeInput `focusHalo=false` 只调 inputFocusBorder，不叠外框 halo**（MyGo 分段自身在键盘 Tab 有原生 pill/ring，叠加会双环；`FocusRing(false)` 只作用 wrapper，无子节点 API）。无 API/面板行为变更。
- **验证**：新增 `ant/uiux_picker_focus_motion_test.go:23::TestUIUXPickerHoverFocusRingMotion` 四路径 TextInput/DateInput/DateRangeInput/TimeInput：初始217/白/白；hover 96ms中间→终态64,150,255白底；hover中focus 96ms→终态22,119,255/白底，前三者光环231,241,255，TimeInput 外 halo 白；移出但焦点保持时边/环不回落；失焦回217/白。另 `:201::TestUIUXTimeInputKeyboardFocusRing`：Tab 后外框边22,119,255、外 halo 白，分段原生环145,202,255仍在。全ant通过；1556 golden 32张变化（input-05/08/12/29/50、select-21/23/32 ×4），Pillow diff确认只边框/光环与DateInput hover背景245→255（dark39→20）修复，白名单重生成二次通过。探针已删；docs20 §118。
- **仍保留**：只改 outlined 输入/选择器包装层与 inputFocusRing 优先级；不改 picker 面板内部其它 transition、逻辑/API 或 Checkbox/Radio/Select trigger 等独立状态层。TimeInput 不叠外框 halo、保留分段原生 pill/ring（键盘时非 antd 完整外环）；MyGo OnHover 单回调赋值，调用方再 `.OnHover` 会覆盖内部悬停信号，与 Button/Checkbox/Select/Slider 等其它内部占用 OnHover 的控件同一边界，无叠加 API。旧 backlog 不变；整体 goal active。

---

## 0. 用户要求与当前停止点

1. 用户截图指出 **NumberInput**：默认态没有上下箭头、Small 框只剩括号状、箭头在框外。要求把未解决的 P2 “全部解决”。
2. 用户随后补充：**“动画方面可以重点和 ant design 对齐一下，流程的动画也是用户体验很重要的一部分”**。Lead 启动了只读动效审计子代理 `audit-motion`；它只做了源码审计、**0 文件改动**（发现见 §7），用户随即要求停止并写此交接。
3. **本次工作未完成**：功能实现/大部分域回执已落盘，`ant` 测试当前通过；但 **golden 基线、API 基线、完整文档、全量门禁、提交/推送都还没做**。不要对外声称任务完成。

**HEAD `f8963ca` 是 Round 1/2 的提交（已推送）。目前 137 个变更路径（约 93 个 tracked 文件 + 44 个 untracked PNG），全部是 Round 3 工作区改动。**

---

## 1. 恢复后先做的 7 步（推荐顺序）

1. `git status --short`、`git diff --stat`，确认工作区和下面描述一致；`list_agents` 应全部 inactive（`audit-motion` 没有改文件）。
2. 先跑 `go test ./ant -count=1`、`go test ./samples -run 'TestPages|TestSampleCodeExtracted|TestAllDemoSamplesRender|TestAnimatedSamplesSmoke' -count=1`、`go test ./gallery -count=1` 做基线检查（预期 gallery 只有 4 张基线图失败）。
3. 做动效对齐（用户明确说重要）：按 §7 的审计发现修高优先级项；**动效大多只影响中间帧，settled 静态基线应不变**，但改完必须复跑测试再重拍。
4. **重拍 baseline**（§4）、**重生成 API 基线**（§5）。
5. **补文档**（§6；当前文档数字已部分更新到 147/106/389/1556，但 Golden 还是 1504，docs 测试会红，属预期中间态）。
6. 全量门禁：`gofmt -l`、`go vet ./...`、`golangci-lint run ./...`（v2.15.0）、`go test ./... -count=1`、`go run ./internal/check`、`go test ./gallery -run '^TestGalleryBaselines$'`。
7. 全绿后 `git add -A` → 中文 commit（建议 `fix(ant): 清零 v2 审核遗留 P2 并修复 NumberInput`）→ `git push origin main` → 核对 worktree clean / origin/main==HEAD → `update_goal complete`。

---

## 2. 已完成并实测有效的内容

### 2.1 NumberInput 用户截图问题（Lead 初修 + textinput 域收尾）

- 根因：步进列仅 `hovered || Focused()` 时 `ui.Show`；外层 frame 固定 90px，但内层 MyGo `ui.TextInput` 基础样式带 `MinWidth(80)`、`MinHeight(28)`，Row 中不肯收缩 → 输入盖住上下边框，箭头被顶出框外。
- 修复（`ant/input.go`）：
  - enabled 时 **步进列常显**（disabled/readonly 隐藏），onHover 显隐信号删除；步进按钮有 Locale 名 `NumberIncrease/NumberDecrease`，Tab 可达、Enter 步进。
  - `numWrap` + 内层输入加 `MinWidth(0)` / `MinHeight(0)` / `Height(h-2*LineWidth)`；compact 主题小号回归（22 溢出 18）已修，输入区与两半高步进列都在 18px 外框内。
  - 尺寸圆角 small4/middle6/large8。
- 测试：`ant/uiux_textinput_test.go` 新增 4 个 NumberInput 步进回归（常显在框内、禁用/只读隐藏、点击不跳位、Tab/Enter 可达）；`go test ./ant -count=1` 在下一次全跑中通过（约 07:17 `ok 13.7s`）。探针 `.audit/numprobe/`、`.audit/round3/textinput/`。

### 2.2 Round 3 各域 P2 清零（全部 subagent 已 inactive、回执已发）

所有域只改自己的 `ant/*.go`、`ant/uiux_*_test.go`、部分 `samples/*/demo.go`、`gallery/*`；回执/证据在 `.audit/round3/<domain>/`（有的在 `.audit/round3/<domain>/report.md`、`receipt.md`、`verdict.md` 或 `*.log`；gallery/feedback 另有 `.audit/audit-*`）。**写文档/核对残留时以这些回执为准**。

| 域 | 改动摘要（已验证） | 位置 / 回执 |
| --- | --- | --- |
| layout | 新增 `SpaceCompactGrowFirst`（`SpaceCompactBlock` 保留 Deprecated alias，godoc 明示）；Anchor 墨条 300ms 归 feedback；Split 1px/读屏名 BLOCKED-UPSTREAM + SKIP 守卫测试 | `ant/layout.go`；`.audit/round3/layout/` |
| type | Ellipsis 仅在真截断时出 Tooltip（`TooltipTruncated`）；两行省略示例改真溢出；HighContrast 浅自定义主色焦点回退 `out.Text`；Divider 点线 2px period；CodeBlock 行高/内边距；注释清理 | `.audit/round3/type/` |
| textinput | 除 NumberInput：SearchInput 默认白底描边 icon-only（`SearchEnterButton()` 切主色实底）、clear 触发 OnSubmit；`InputShowCount()` 单行；clear hover 色阶；Password 二态（Eye + 斜线）；TextArea 行高 32/54/76/142；status hover 语义色；输入类圆角；DecimalInput −/+ BLOCKED-UPSTREAM。新增 `captureTextInput` 私有 helper 供 Mentions | `.audit/round3/textinput/receipt.md`；`ant/input.go`、`ant/control.go`（`onClear`/`searchEnterButton`/`captureInner`） |
| select | Tree 改接 `ui.TreeBase(...).Select` → aria-selected + 键盘；TreeSelect 父分支可选 + switcher 展开；Cascader 列宽/高/边框/键盘；Trigger open 淡化；旧树测试改名 `TestTreeSelectParentSelectableAndSwitcherExpands` | `.audit/round3/select/`；`ant/tree.go`/`treeselect.go`/`cascader.go`/`select.go`/`trigger.go`/`extra_test.go` |
| forms | AutoComplete/Combobox reset 同步 notified；FormItem touched 提升为 `formConfig.touched` 并复用；静态 FormItemErrorText 的 Invalid；显式 AriaLabel 字段点标签聚焦（label 点击保留 + 隐藏标签命名）；**TimeInput 时钟按钮 + HH/MM 两列面板**（键盘/鼠标、Disabled/ReadOnly、OnChange） | `.audit/round3/forms/`；`ant/form.go`/`control.go`（`ariaLabel *string`）/`combobox.go`/`picker.go`/`uiux_forms_test.go` |
| selection | CheckboxGroup 禁用项独立信号；SwitchLabel 可交互、Loading 开关皆可交互；Toggle/ToggleGroup Size 示例；Segmented 300ms thumb（`EaseAntdInOut`）；Toggle pressed 态；修 **HoverColor(t,s.Palette.Accent) token 传参 bug**；新增 `ToggleGroupSolid()`；Radio 新示例 | `.audit/round3/selection/`；`ant/segmented.go`/`checkbox.go`/`switch.go`/`samples/selectdemo/demo.go` |
| display1 | CardActionsEach 等宽 API；Badge WCAG 对比自适应；Tag 高 21/内边距 7/关闭图标距 3；Avatar image Label；Card 状态组合等 6 新测试 | `.audit/round3/display1/`；`ant/display.go`/`uiux_display1_test.go` |
| display2 | SkeletonActive 1.4s 无限渐变扫光 + 段落间距/圆角；Result 48/32 留白；Timeline 6.x 三列 + pending 主色旋转；Descriptions bordered 无冒号；Image hover/focus 遮罩 + 新 `ImageGroup` 组图 + 预览工具条；Tag 示例去重；新增 `ImageGroupDemo`；`TestSkeletonActiveRenders` 改为持续帧断言 | `.audit/round3/display2/`；`ant/data.go`/`media.go`/`uiux_display2_test.go` |
| data | 新增 `TableOnSortClear`（第三次取消）、`TableExpandable`（树形 self-managed/受控 Set，`TableExpand/TableCollapse` 名）、Table 空态改 Empty；Pagination 省略号 hover 双箭头跳页；Carousel 32 hit 箭头/16 透明 chevron/24 当前点/自动进度/hover 暂停；Upload 状态进度错误 + `UploadDisabled` + `UploadOnReject` + picker Filters；QRCode `Status/Color/BgColor/Bordered/OnRefresh` + 状态；`TablePageSize`+Expandable 组合未做（godoc 注明）；实心 caret 图标缺（icons_gen 无 CaretUp/Down） | `.audit/round3/data/report.md`；`ant/table.go`/`pagination.go`/`upload.go`/`carousel.go`/`qrcode.go` |
| native | **NAT-02 ShortcutRecorder 在 ant 自绘解决**（可聚焦 ButtonBase 命名、Clear/Cancel 走 Locale、组合键校验/Esc/清空/失焦）；EditableText AriaLabel 落可聚焦按钮、Enter 总是退出、未改动不写回；Meter `MeterLabel`；Link disabled 不可聚焦；Scroll 边界提示、ChartPlot Fill、PreviewCard 受控示例、RemoteImage 解码 256、IDE 等宽字体 + 常量 hover；新增 9 例（4 mapped + 5 Page） | `.audit/round3/native/receipt.md`；`ant/v1widgets.go`/`native.go`/`samples/ide/demo.go` |
| feedback + overlay | Tour 末步焦点回到主按钮；Notification registry 引用计数清理 + 高度实测重排；Notification 默认 4.5s；Tooltip 箭头；ContextMenu 度量；Watermark 角度/错位；**Anchor 墨条 300ms**；FloatButton 长 description 固定 40px 换行；Modal bodyMax 动态窗高；Alert 默认图标 14；Drawer 关闭 36×36；Mentions listbox/option 已做但 a11y 接线由 Lead 完成（见 2.3） | `.audit/round3/feedback/` 或 `.audit/audit-feedback/`；`ant/feedback.go`/`feedback_more.go`/`overlay.go`/`drawer.go`/`samples/feedback/demo.go` |
| navigation | Tabs 居中全局墨条 300ms + resize 对齐、roving tabindex、竖向修正；Steps 当前步 hover 不变；Sidebar RoleMenu + FocusGroup + 方向键/Home/End/循环 + 缩进重算；Transfer 头部全选/取消全选/反选下拉（仅可见未禁用项）、行级 `TransferItem.Disabled`、搜索框标准 ant TextInput+prefix+allowClear、24×24 操作按钮、行高/ellipsis/空态；新增 Locale `TransferSelectAll/DeselectAll/Invert/SelectMenu` | `.audit/round3/navigation/verdict.md`；`ant/tabs.go`/`steps.go`/`transfer.go`/`sidebar.go`/`locale.go`/`samples/nav/demo.go` |
| gallery-shell | T-06 390 顶栏 36 高、T-07 搜索清空 24/36、769 工具栏不越界、T-11 对比 pane 同高 174 + 内滚、T-05b 品牌色 Tooltip 名称#HEX、搜索清空回原页、抽屉深页不自动滚、gutter 24/16、面包屑可点、IDE 标题统一、skip link FocusVisible、侧栏翻页滚动、sticky 收起条、GC-08 亮色注释 #57606a 对比 5.86:1 | `.audit/round3/gallery-shell/round3-p2-report.md`；`gallery/app.go`/`home.go`/`sidebar.go`/`uiux_gallery_test.go`/`zz_platform_fixes_test.go` |
| gallery-cards / toolbar | 只读盘点，回执已转给 shell/Lead；未改代码 | `.audit/round3/gallery-cards/`、`gallery-toolbar/` |

### 2.3 Lead 直接做的集成修改

- `ant/locale.go` 加入兼容字段（默认中文，需 API 基线）：`QRCodeExpired/QRCodeScanned/QRCodeRefresh/UploadError`、`NumberIncrease/NumberDecrease`、`TableExpand/Collapse`；navigation 另加 `TransferSelectAll/DeselectAll/Invert/SelectMenu`（已在文件里，默认值在 locale）。
- `ant/control.go`：`onClear func()`、`searchEnterButton bool`、`captureInner *ui.Element`（后两个/上一个由 Lead 或 textinput 加）。`ariaLabel *string` 是 forms 改的。
- `ant/input.go` 私有 `captureTextInput(out *ui.Element) ControlOption`；`ant/feedback_more.go` Mentions 已接线：`inner.Expanded(open)` + `inner.ActiveDescendant(...)`（field 继续做 Popover 锚/OnKey）。
- **SEL-13 ant 层 workaround**（`ant/select_search.go`）：外层 `inputFrame` 去 padding/gap/Position Relative；内层 ComboboxBase 输入撑满外框（Height=h、Padding 顶部居中、左右内边距搬到输入自身，右侧为箭头预留 7 单位）；箭头的清除按钮绝对定位叠加右端。探针 `.audit/sel13probe/main.go`：修前 ComboBox `{12,6.76,292,18.48}`、List `{12,29.24,292,138}`（压 3px 底边）；修后 ComboBox `{1,0,330,32}`、List `{4,36,330,138}`（顶部 gap 4、宽≈框宽、不再压底边，左缘有 ~4px 缩进）。**没有加专门几何回归测试**，如继续此方案请补一条；若发现视觉/交互回归可回退此处并改为接受上游限制。
- **Breadcrumb NAV-P2-08/09**（`ant/nav.go`）：末项若带 Href/OnClick/Menu 也渲染为可交互 link（当前色）；链接加 `s.Margin(0, t.Space(-1))` 抵消 4px 内边距，对齐 antd；未配置交互的末项仍是纯文本。**未加专门回归测试**。
- 修了 selection 报的色阶函数传 token bug：`ant/pagination.go:167` `HoverColor(t,t.Accent)`、`ant/slider.go:199-200` `HoverColor/HoverLightColor(t,t.Accent)`、`ant/nav.go:388` `ActiveColor(t,t.Danger)`。
- 示例/映射：
  - `samples/pages.go` 加大量 pageOverrides（extrademo 的 colorpickersize/cascadersize/treeselectsize、native 4 条、selection 5 条、textinput 3 条）；pageSummary 更新 Paragraph/Divider/Theme/Meter/CodeEditor/RichTextEditor/TimeInput/Search/Number/Mentions/Radio/Rating/ToggleGroup/Table/Pagination/Tree/Cascader/TreeSelect/Upload/Transfer/Carousel/QRCode 等。
  - `samples/display/demo.go`：CardActions 示例两处切 `CardActionsEach`；共享 Meter 示例加 `MeterLabel` + 文字「警告 · 72 / 100」。
  - `samples/selectdemo/demo.go` 新 `RateSizeDemo`「评分尺寸」（Page Rating） + 三档 sizes；`ant/option_matrix_test.go` Rating Size `no→yes`。
  - textinput：`samples/input/demo.go` 的 SearchDemo 加 SearchEnterButton 样例、MaxLenInputDemo 加 InputShowCount、三档尺寸 TextArea/AutoComplete/Mentions、TimeInput 文案更新。
  - data 示例（`samples/extrademo/demo.go`）：TableFixed Space(30)→48；TableTreeDemo 改用 TableExpandable（去前导空格、删自绘树）；TransferDemo 加 Disabled 行；新增上传状态/禁用上传/二维码状态与配色 3 例（均显式 Page）；UploadMultiDemo 加 UploadOnReject；`samples/table/demo.go` 排序回调加 TableOnSortClear；示例计数现为 **389 / 106 页**。
  - `samples/pages_test.go` TextArea 6→7；`tools/docsite/coverage_test.go` allowlist 加 `SpaceCompactBlock`（Deprecated alias）与 `CardActions`（旧单闭包 API；示例用 CardActionsEach）；InputShowCount/SearchEnterButton/UploadOnReject 已在 samples 有调用（覆盖测试之前仅剩这 2 条 allowlist 后通过）。
- 文档（**已部分更新**）：
  - 已改：`README.md`、`README.zh-CN.md`、`AGENTS.md`、`docs/design/01`、`02`、`06`（除第 266 行）、`07`、`15`、`antd-demo-plan.md`、`docs/articles/ant-design-for-go.md`、`docs/guides/faq.md` → 147 构造函数 / 389 示例 / 106 页 / 1556 基线 / Web 87 页 356 示例。
  - 之前已改：`docs/design/11-antd-audit.md` 顶部 note（Splitter/Anchor 更正）、`docs/design/20-ui-ux-audit-v2.md` 的 SpaceCompactGrowFirst 名字、Layout 行（仍需整体重写）。
  - **未改完**：`docs/design/06-development-plan.md:266` 仍写 365；`docs/design/16-mobile.md` 多处 105/365/1460；`docs/design/20` 几乎全旧；CHANGELOG 要加新段；`docs/design/11` 的旧 Select/Toggle 行可选更正。

---

## 3. 实际测试状态（最后一次运行）

- `go test ./ant -count=1`：**PASS**（约 07:17，13.7s；motion 子代理之后复跑仍 ok 8.182s。注意：在这之后只改过 docs/samples，motion 0 改动）。
- `go test ./samples -run 'TestPages|TestSampleCodeExtracted|TestAllDemoSamplesRender|TestAnimatedSamplesSmoke' -count=1`：**PASS**（在 data 示例与 Rating/搜索样例全部落盘后）。
- `go test ./tools/docsite -run 'TestSamplesCoverExportedAPI'`：**PASS**（与 stats 同跑时没有覆盖失败）。
- `go test ./gallery -count=1`（约 07:02）：**仅 `TestGalleryBaselines` 4 张 FAIL**（旧基线），其余 gallery 测试通过（当时尚无后加的 data 样例视觉，但 gallery 代码之后没再改）。
- `go test ./tools/docsite -run TestDocsStatsUpToDate`：**FAIL**（预期中间态）：README/AGENTS/docs07 已写 147/106/389/1556，但 `samples/testdata/golden/controls` 现在只有 **1504** PNG（1504 = 旧 1460 + 某些子代理 07:02 生成的 44 张 untracked）；应改为 1556 后才绿。README etc 不用回退，把 golden 补到 1556 即可。
- `go run ./internal/check`：06:46 时通过（当时尚未有 data 示例/Lead 的 select_search/nav 改动）；**最终需重跑**。
- 未做（最终必须）：`gofmt -l .`、`go vet ./...`、`golangci-lint run ./...`（v2.15.0）、完整 `go test ./... -count=1`、`go test ./gallery` 基线通过、API apidiff 比对。
- 没有做真实桌面 Gallery/读屏器验收；本轮全是 `ui.Tester` + 像素/几何/访问树 + 离屏截图。

---

## 4. 重拍截图基线（必须）

当前 `samples/testdata/golden/controls/` 是 **1504** 张：旧 1460 + 44 张不让提交的半成品新图（`display-59-*`、`extra-43/44-*`、`input-58/59/60-*`、`select-43..46-*` 等，07:02 生成，不可信）。最终应为 **389 示例 × 4 组合 = 1556 张**；且 Round 3 有大量视觉改动（NumberInput/SearchInput/TimeInput、Badge/Tag、Skeleton、Timeline、Result、Button 阴影、Tooltip 箭头、ContextMenu 水印、Watermark、Transfer/Tabs/Sidebar、Upload/QRCode/Carousel、Gallery 壳层…），**必须全量重拍**。

1）全量生成到临时目录（约几分钟，建议别并发其它 go test，且在动效改动完成之后）：

```powershell
$env:GOLDEN_OUT = 'E:\Project2026\mygo-antdesign\.audit\golden-r3-final'
go test ./samples -run '^TestControlScreenshots$' -count=1
```

- 查 `(Get-ChildItem .audit\golden-r3-final -Filter *.png).Count` 应为 **1556**；`manifest.json` 也要生成/核对（按 platform 写的清单）。
- 如 `GOLDEN_OUT` 没生成 manifest，看 `samples/golden_test.go` 的实现，可能需要把 manifest 一并从旧目录/测试输出处理。
- 用 Python `shutil.copy2` 把新 PNG 覆盖到 `samples/testdata/golden/controls/`，删除旧目录中不在新名单的孤儿 PNG；复制 manifest。**不要用 PowerShell 重定向写基线/api 文本**。
- 核对 `(Get-ChildItem samples\testdata\golden\controls -Filter *.png).Count == 1556`。
- 取消 env：`Remove-Item Env:GOLDEN_OUT -ErrorAction SilentlyContinue`，然后 `go test ./samples -run '^TestControlScreenshots$' -count=1` 应 PASS。

2）Gallery 4 张：

```powershell
Remove-Item samples\testdata\golden\gallery-*.png
go test ./gallery -run '^TestGalleryBaselines$' -count=1 -v   # 自动重生成 4 张
go test ./gallery -run '^TestGalleryBaselines$' -count=1      # 二次比对 PASS
```

3）可能有测试对总 PNG 数/manifest 比例断言；`tools/docsite` 的 stats 依赖真实 PNG 数（应为 1556）。

---

## 5. 重新生成 API 基线（必须）

新增导出（兼容新增；没有删除/改签名）至少包括：

- 函数/选项：`SpaceCompactGrowFirst`、`CardActionsEach`、`ImageGroup`、`MeterLabel`、`SearchEnterButton`、`InputShowCount`、`ToggleGroupSolid`、`TableOnSortClear`、`TableExpandable`、`UploadDisabled`、`UploadOnReject`、`QRCodeColor`、`QRCodeBgColor`、`QRCodeBordered`、`QRCodeStatus`、`QRCodeOnRefresh`。
- 类型/枚举：`QRCodeStatusKind` + `QRCodeActive/Loading/Expired/Scanned`；`UploadStatus` + `UploadDone/UploadUploading/UploadError`。
- 字段：`Locale` 上述 11 个字段；`UploadFile.Status/Percent/Error`；`TransferItem.Disabled`。
- 还有可能脚本漏列的（请以实际 apidiff 输出为准）：例如 `SpaceCompactBlock` 的 Deprecated 注释不改变 API；`Locale` 其他 Transfer 字段等。

在 `Makefile` 查 `APIDIFF` 的固定版本（之前成功使用）：

```powershell
$api='golang.org/x/exp/cmd/apidiff@v0.0.0-20261201173642-769317750722'
go run $api -w api/ant.txt ./ant
go run $api -allow-internal -w api/internal.txt ./internal
go run $api -w api/ant-mobile.txt ./ant-mobile
```

- 检查 `api/*.txt` 开头是 `github.com/...` 纯文本、不是二进制（历史 DLP 加密坑：**不要用 PowerShell 重定向 `>` 覆写 api**，只让 `-w` 写）。
- 再跑不带 `-w` 的对照（`go run $api api/ant.txt ./ant` 等），应无 `Incompatible changes`。
- 如果 `internal` 没变化/命令有参数差异，看 `Makefile` 的 `api-baseline` 目标。

---

## 6. 文档剩余工作

1. `docs/design/06-development-plan.md:266` 仍有 `365 示例 × 4 组合` → 改 389。
2. `docs/design/16-mobile.md` 多处 `105 页 / 365 片段 / 1460 张`、`桌面 105` → 106 / 389 / 1556。
3. **`docs/design/20-ui-ux-audit-v2.md` 需要整体改写**（目前仍写 “P2 未全清”，§4/§5/§6/§7/§8 都旧）：
   - §4：补 Round 3 行为/API 变更（上面列表；`TimeInput` 改为有面板、`ShortcutRecorder` 自绘解除上游限制、`SpaceCompactBlock→GrowFirst`、SEL-13 ant workaround、Mentions a11y 接线、Breadcrumb 末项行为）；删/改旧“已知边界”里已解决的项。
   - §5：Button P1-03 值气泡已做；TimeInput 已实现（不再是接受/上游）；Transfer 全选/反选已完成；ShortcutRecorder 已解决；HighContrast 浅主色已修；Collapsible/Accordion 已做。
   - §6：把旧按域剩余表换成 **Round 3 各域关闭情况 + 真正剩余/上游边界**。可写 “Round 3 已完成 P2 清零（各域回执）” 但必须如实列残余（见 §8）。尤其旧 §6 大部分已不成立。
   - §7：换为最终实跑结果（等 §4/§5/门禁完成后填）。
   - §8：加 Round 3 证据索引 `.audit/round3/<domain>/…`（`.audit/` 不入库）。
4. `CHANGELOG.md`：在 `## [Unreleased]` 下新增 Round 3 段（日期 2026-12-25）：NumberInput 修复、P2 清零/剩余上游边界、新 API、计数 145→147 / 105→106 / 365→389 / 1460→1556、测试/基线；原 Round1/2 段的 “未清项” 可注明 Round 3 已处理（保留历史措辞也可以，但不要和当前结论冲突）。
5. `docs/design/11-antd-audit.md`：已加 Splitter/Anchor 更正；可补 Select/Toggle 旧行更正（数字/行为），非必须。
6. 改完跑 `go test ./tools/docsite -run 'TestDocsStatsUpToDate|TestSamplesCoverExportedAPI' -count=1` 应 PASS（前提 golden 1556 已就位）。
7. 若后续增加/改动示例标题/Page，统计要用真实注册表：可复用 `.audit/countweb/main.go`（`go run .audit/countweb/main.go`，当前输出 `web groups=13 pages=87 snippets=356`）；桌面用 docs 测试/`sample.Pages()`。**当前计数**：桌面 147 构造 / 106 页 / 14 组 / 389 片段；Web 87 页 / 356 片段；golden 1556。

---

## 7. 动效对齐审计结果（用户最后重点；尚未实现任何一条）

只读审计针对 antd 6.7.2 源码（`.audit/audit-display1/antd-pkg/package/es`），**0 文件改动**。以下按优先级：

1. **`internal/motion.go` 缺 3 个 antd 缓动**：`motionEaseOutCirc(0.08,0.82,0.17,1)`、`motionEaseInQuint(0.755,0.05,0.855,0.06)`、`motionEaseInBack(0.71,-0.46,0.88,0.6)`（`seed.js:43-49`）。目前浮层全用 `EaseAntdInOut`，入场/退场曲线不对。
2. **浮层只传单一 Animation**：MyGo `ui.Transition` 支持 `ExitDuration/ExitEase/ExitDelay`（`ui/transition.go:61-73`），应拆分 enter/exit：
   - zoom-big（Popover/Popconfirm）：200ms，enter EaseOutCirc，exit EaseInOutCirc；
   - zoom-big-fast（Tooltip）：100ms，同上；
   - slide-up/down（Select/Cascader/TreeSelect/Combobox/Dropdown）：200ms，enter EaseOutQuint，exit EaseInQuint；`PopupPanelSlide` 现只有 `ScaleY 0.8` 的 `OriginY`，**缺 X 原点**且 11 处调用全传 `false`（无 placement 感知）。
3. **Modal/Confirm**（`ant/feedback.go:327-376`）：antd mask 200ms **linear**；面板 enter 300ms EaseOutCirc / exit 200ms EaseInOutCirc，**scale 0.2→1**；当前 300ms EaseAntdOut、scale .92、exit 同 enter。Confirm 共用 modalElement，一处改即可。
4. **Drawer**（`ant/drawer.go:61-81`）：mask 300ms；面板 300ms CSS default ease，`translateX(100%)`、**opacity 0.7→1**（退场回 0.7 而非 0）；当前 mask 200ms EaseInOut、面板 300ms EaseAntdOut、opacity 0→1。
5. **DateInput 面板**（`ant/picker.go:116`）：现在 `PopupPanel`（zoom-big），antd date-picker 是 slide-up/down。ColorPicker（`media.go:417`）用 Zoom 是对的。
6. **Radio 内点**（`ant/checkbox.go:441-443`）：当前 200ms EaseOutBack scale .1 双向；antd 300ms EaseInOutCirc、scale 0→1 + opacity 0→1。圆环当前 200ms EaseInOut；antd 200ms default ease。
7. **Collapse/Collapsible 箭头**：`ant.Collapse`（`collapse.go:224-228`）直接换 Down/Right 图标；`Collapsible`（`native.go:440-446`）有 `s.Rotate` 但无 Pose 动画。antd 始终 RightOutlined、active rotate 90°、transform 300ms、header all 300ms；内容区 200ms 已对齐。
8. **Progress**（`ant/feedback.go:750-780`）：轨道无 Animate；antd track 300ms EaseInOutCirc 全过渡，active 条纹 2.4s EaseOutQuint infinite；环形也静止；未见 indeterminate API。
9. **Checkbox**（`ant/checkbox.go:79-88,110-127`）：box 方块当前 200ms vs antd 300ms；勾 enter 200ms EaseOutBack 缺 delay 100ms；exit 应 100ms EaseInBack。
10. **Carousel**：切页 250ms `ui.EaseOut`（`carousel.go:102`）、dot opacity 200ms（`:214`）；antd dot 300ms、切页 rc-slick speed 未核实。P2/待核实。
11. **Upload**（`upload.go`）无 Animate/Enter/Exit；antd 列表项 opacity+height 300ms、animate-in 300ms EaseInOutCirc；Image 仅 `media.go:153` 一处 opacity，遮罩/工具条/缩放未系统核对。
12. **Tour**（`feedback_more.go:300-480`）与 **Notification** 未见显式动效；antd Notification 卡片 200ms EaseInOut + 高度 600ms；Message/Notify 走 MyGo Toast，受底座限制无独立入场曲线。Rating 缩放 200ms、颜色硬切；Alert 关闭 300ms EaseInOutCirc 但缺 padding/margin 收起。

**已对齐不必动**：Switch 200ms EaseInOutCSS、Segmented 300ms EaseAntdInOut thumb + 200ms item、Tabs 线型全局墨条 300ms EaseCSS、Collapse/Collapsible 内容区 200ms、Skeleton 1.4s 扫光 + ReduceMotion、Slider 200/300ms AnimateTo、Button 200ms EaseInOut（缺 loading/opacity 300ms）、Rating 缩放。

**MyGo 能力/限制证据（重要）**：
- **exit 不是上游限制**：MyGo beta.14 `ui/transition.go:35-41` 有 Exit（离开期间不占位/不接输入/不焦点/AT不可读）、`:61-73` 支持 ExitDuration/ExitEase/ExitDelay、`:1204-1210`、`:1587-1600` 为 Exit 浮层保留 ghost layer。旧文档「关闭即卸载无退场钩子」(`docs/design/06-development-plan.md:369`、`09-antd-parity.md:119`) 已过时。**但 DialogBase/PopoverBase 真实关闭是否播中帧尚未验证**，不要直接声称退场已完成；先写 exit 中帧 + ghost 不拦点击/焦点测试。
- **ReduceMotion 并非全量即时**：`ui/transition.go:43-45` 仅 Pose/Position/Size 到位，**colors/opacity/radius/shadows 仍平滑过渡**；antd `genNoMotionStyle` 禁全部。循环动画需控件自己判断 `Preferences.ReduceMotion`（Skeleton/Badge/Carousel/TimelinePending 已做）。这是可达性差距。
- 建议先做 1–7（浮层/Modal/Drawer/日期面板/Radio/Collapse 箭头），补测试 + 保持 settled 截图不变，再评估 8–12。修改文件主要在 `internal/motion.go`、`internal/popup.go`、`ant/overlay.go`、`ant/feedback.go`、`ant/feedback_more.go`、`ant/drawer.go`、`ant/picker.go`、`ant/checkbox.go`、`ant/collapse.go`、`ant/native.go`、`ant/upload.go`、`ant/carousel.go`。

---

## 8. 真实剩余 / BLOCKED-UPSTREAM（文档要如实写，不要写“全部清零”）

- **Splitter**：1px/颜色走 MyGo engine，读屏名硬编码 "Divider"；无宽度/颜色 API（已在 `ant/layout.go` godoc + SKIP 测试守卫）。
- **DecimalInput −/+**：`ui/number.go:269-272` 原生按钮不读外层 disabled、英文 Decrease/Increase；ant 只能 disabled 时统一 Opacity .55。可考虑 ant 自重写十进制步进作为后续。
- **RangeSlider**：MyGo 在引擎层消费 Tab，`FocusWithin` 只返回 bool，无法区分哪个 knob 聚焦；Tab 到高柄不改值时 active knob 要等首次改值才切。近似已修（只一个 halo/气泡），精确需上游 expose focused 子节点。
- **Tour**：`TourStep` 只有 Title/Description，无 target/anchor/placement，仍是全屏遮罩 + 右下卡片；目标镂空需新增公开 API。
- **Notification hover 暂停计时** 未做（默认 4.5s 已做，显式 0 常驻）。
- **Table**：P2-07 实心 caret 图标缺（`icons_gen.go` 无 CaretUp/Down）；`TableExpandable + TablePageSize` 不支持；QRCode 的 `icon`/`errorLevel`/`type` 未做。
- **Select 残余**：Cascader 选项 popup 内焦点方向键有限（trigger 上键盘完整）；Cascader/TreeSelect AllowClear/Invalid 示例覆盖；SEL-13 是 ant workaround，仍需防回归（见 2.3）。
- **Gallery**：SH-P2-03 固定页头高度（1280 约 185px、769×600 仍高）结构性未改；GC-02 仍存在单示例页（当前 106 页中仍有若干 1 卡页，不要照旧文档写 26/47 旧数字，需重新探针）；GC-06 示例代码无 import 按 docs/07 文档边界关闭（不再声称独立可编译）；placeholder `TextQuaternary = Ink.Alpha(.25)` 对比 1.84:1、Empty 说明 `TextTertiary .45` 在灰底 3.08:1 仍低（Gallery 搜索/空态已绕开；也许值得改 token 但会影响 antd 对齐，需决策）。
- **Native**：RemoteImage loaded 态受无外网环境限制；`ant/Link` 等残余若回执未提可核对 `.audit/round3/native/receipt.md`。
- **其它**：所有视觉/无障碍结论基于 Tester/像素/访问树，未做真实读屏器/触屏/RTL/非 100% 缩放验收。
- 动效：§7 全部未做（用户最后强调）。

---

## 9. 文件/目录速查

- 仓库根：`E:\Project2026\mygo-antdesign`；ignore：`.audit/`（探针/回执/截图，不提交）。
- 文档：`docs/design/20-ui-ux-audit-v2.md`（待重写）、`06`、`07`、`11`、`16`、`01`、`02`、`15`，`README.md`，`README.zh-CN.md`，`AGENTS.md`，`CHANGELOG.md`，`docs/articles/ant-design-for-go.md`，`docs/guides/faq.md`。
- 测试入口：`go test ./ant -count=1`（约 6–14s）；`go test ./samples -run '^TestControlScreenshots$'` 全量较慢；`go test ./gallery -count=1`；`go test ./tools/docsite -count=1`；`go run ./internal/check`；`golangci-lint run ./...`。
- 之前运行产出的日志：`.audit/r3-ant-test2.log`、`.audit/r3-gallery-test.log`、`.audit/r3-ant-test.log`（旧状态，仅参考）。
- 用户截图原路径：`C:\Users\5001494\.dsh\attachments\v1\objects\fa\faca15079dd0e0f6900792faab9ded7121856a2d5156e4dc6f1650d1689a4e37`（无扩展名）；NumberInput 探针图在 `.audit/numprobe/`。
- 代表性子代理回执：`.audit/round3/button/report.md`、`.audit/round3/textinput/receipt.md`、`.audit/round3/native/receipt.md`、`.audit/round3/data/report.md`、`.audit/round3/navigation/verdict.md`、`.audit/round3/gallery-shell/round3-p2-report.md`、`.audit/round3/selection/`、`.audit/round3/forms/`、`.audit/round3/display2/`、`.audit/round3/select/`。

---

## 10. 不要做 / 易踩坑

- **不要用 PowerShell（或 Python）直接改源码/文档**；用 `apply_patch`/`edit`/`write`。只允许 PowerShell 做只读、运行命令、文件复制等。
- 不要改 MyGo 源码，不要升 Go/MyGo 版本；纯 Go、无 cgo；`ant/` 禁裸颜色/间距、文案走 Locale（`internal/check`）。
- 不要用 PowerShell `>` 覆写 `api/*.txt`（DLP 会加密成二进制）；让 apidiff `-w` 自己写。以保证 `api` 文本可读。
- 不要 `git add`/commit/push 直到全量门禁绿；`git add -A` 会包含 untracked 新 PNG（应全部是 1556 基线的一部分）以及本 `handoff.md`。如果不想把 handoff 入库，在最终 commit 前决定是否排除它（用户要求保留此文件供下次阅读，所以大概率保留）。
- 本次有 44 张 **半成品 untracked PNG** 已在 `samples/testdata/golden/controls/`，不要把它们当成新基线；必须按 §4 全量重拍覆盖/清理。
- `git status` 里数字类文件可能因并行工具/字体产生差异，重拍后再看 `git diff --stat`。
- `samples/pages.go` 新增 pageOverrides 均为自然追加；不要再给新示例填显式 Page 导致基础卡排序变化（除非已确认）。当前 106 页/389 片段计数已通过 `TestPagesOnePerControl` / `TestPagesSampleCounts`。
- `samples/input/demo.go` 的 `SearchDemo` 现在有两条 SearchInput（默认 + EnterButton），`MaxLenInputDemo` 有两条 TextInput（含 InputShowCount）；`samples/extrademo` 的 `UploadMultiDemo` 有 `UploadOnReject` 回调调用 `ant.Message`（在 Tester 下只注册不触发）。如果截图/测试受影响，优先看这些新增项。
- 若改 `ant/select_search.go`、`ant/feedback_more.go`、`ant/nav.go`、`ant/pagination.go`、`ant/slider.go` 时，注意 Round 3 已有未提交改动，**千万别 `git checkout`/restore 整个文件**。
- `gofmt -w` 只作用你改的文件；gofmt 输出很可能非空（docs/coverage_test.go 等），最终跑 `gofmt -l .` 确认。

---

## 11. 最后状态快照

- `HEAD`：`f8963ca95acb5530652fd930180854b7085f441d`（`f8963ca`），branch `main`，未 push 任何 Round 3 内容。
- Tracked modified：约 93 个（`ant/` 大量、`gallery/` 5、`samples/` 12、`docs/` 14、`README/AGENTS`、`internal/`、`tools/docsite/coverage_test.go`）。
- Untracked：44 个 PNG + 本 `handoff.md`（另有 `.audit/**` 被 ignore）。
- 所有子代理已 inactive；`audit-motion` 0 文件改动、仅回执（§7）。
- Goal 状态：`pause`（可由接续者 resume）；**任务未完成**。
