package antmobile

import (
	"reflect"
	"testing"

	"github.com/egoist/mygo/ui"
)

// uiux_uploader_late_config_test.go 锁定 ImageUploader 的构建期快照边界
// （R11-03）：ImageUploaderOption 只属于本次 ImageUploader 调用构建的配置
// 快照。应用经 ui.Dynamic 重建（DisableUpload(true)、更小 MaxCount、新
// BeforeAdd）后，重建前旧构建已发起但尚未返回的 source 回调仍按旧快照规则
// 判定：旧 BeforeAdd / 旧 maxCount / 旧 OnChange / 旧 OnCountExceed，可能
// 继续追加并调用旧 OnChange；新构建的配置不会追溯作用于在途结果，新添加格
// 与新发起的 source 只按新构建的配置工作。与 uploader.go 的“构建期快照边界”
// godoc 一致。

// uploaderLateConfigTT 在 ui.DynamicOn 中按 stage 重建 ImageUploader，用于
// 验证重建前后在途 source 的归属。
func uploaderLateConfigTT(t *testing.T, items *ui.Signal[[]ImageUploadItem], stage *ui.Signal[int], build func(int) []ImageUploaderOption, width, height float32) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(func() {
		Apply(Light())
		ui.DynamicOn(stage.Get, func(v int) {
			ImageUploader(items, build(v)...)
		})
	}, width, height)
	t.Cleanup(tt.Close)
	tt.Frame()
	tt.Frame()
	return tt
}

// TestUIUXMobileImageUploaderLateSourceBuildBoundary 重建（Dynamic 切换）
// 前已发起但未返回的旧 source 按旧构建配置处理；新构建的禁用/较小上限/新
// BeforeAdd 不误判在途结果，只约束新构建自己之后产生的新结果。
func TestUIUXMobileImageUploaderLateSourceBuildBoundary(t *testing.T) {
	t.Run("rebuild disable upload true does not discard in-flight old source", func(t *testing.T) {
		items := uploaderActionsSignal()
		stage := ui.NewSignal(0)
		var oldPicks, newPicks []func(string)
		var oldBefore, newBefore []string
		oldChanges, newChanges := 0, 0
		oldExceeds, newExceeds := 0, 0
		var oldLast, newLast []ImageUploadItem

		build := func(v int) []ImageUploaderOption {
			if v == 0 {
				return []ImageUploaderOption{
					ImageUploaderSource(func(pick func(string)) { oldPicks = append(oldPicks, pick) }),
					ImageUploaderBeforeAdd(func(item ImageUploadItem) bool {
						oldBefore = append(oldBefore, item.ID)
						return true
					}),
					ImageUploaderOnChange(func(list []ImageUploadItem) {
						oldChanges++
						oldLast = list
					}),
					ImageUploaderOnCountExceed(func(int) { oldExceeds++ }),
				}
			}
			// 新构建：禁用添加格、不限张数、BeforeAdd 一律拒绝；若新配置被误用于
			// 旧在途结果，它会被拒绝且新回调会被调用。
			return []ImageUploaderOption{
				ImageUploaderDisableUpload(true),
				ImageUploaderMaxCount(0),
				ImageUploaderSource(func(pick func(string)) { newPicks = append(newPicks, pick) }),
				ImageUploaderBeforeAdd(func(item ImageUploadItem) bool {
					newBefore = append(newBefore, item.ID)
					return false
				}),
				ImageUploaderOnChange(func(list []ImageUploadItem) {
					newChanges++
					newLast = list
				}),
				ImageUploaderOnCountExceed(func(int) { newExceeds++ }),
			}
		}

		tt := uploaderLateConfigTT(t, items, stage, build, 300, 100)

		// 旧构建：添加格可用；点击后 source 已发起，pick 尚未返回。
		addInfo, ok := tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd)
		if !ok || addInfo.Disabled || !addInfo.Focusable {
			t.Fatalf("旧构建添加格应可用且可聚焦：%+v ok=%v", addInfo, ok)
		}
		if err := tt.Click(DefaultLocale().ImageUploaderAdd); err != nil {
			t.Fatalf("旧构建 click add: %v", err)
		}
		if len(oldPicks) != 1 {
			t.Fatalf("旧构建点击应发起 1 个 source 回调，got=%d", len(oldPicks))
		}
		if len(items.Get()) != 0 || oldChanges != 0 || oldExceeds != 0 {
			t.Fatalf("pick 尚未返回时不应改动 items 或回调：items=%d changes=%d exceeds=%d",
				len(items.Get()), oldChanges, oldExceeds)
		}

		// 重建：DisableUpload(true)，新 BeforeAdd 拒绝、新 OnChange / OnCountExceed。
		stage.Set(1)
		tt.Frame()
		tt.Frame()
		tt.Frame()
		addInfo, ok = tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd)
		if !ok || !addInfo.Disabled || addInfo.Focusable {
			t.Fatalf("重建后添加格应可见、Disabled 且不可聚焦：%+v ok=%v", addInfo, ok)
		}
		// 新构建不再产生新 source：坐标点击与读屏名点击都不触发 Source。
		tt.ClickAt(ui.Point{X: 40, Y: 40})
		_ = tt.Click(DefaultLocale().ImageUploaderAdd)
		tt.Frame()
		if len(newPicks) != 0 || len(oldPicks) != 1 {
			t.Fatalf("DisableUpload(true) 重建后点击不应产生新 source：new=%d old=%d", len(newPicks), len(oldPicks))
		}

		// 旧 pick 迟到：仍按旧构建快照处理——旧 BeforeAdd 放行、追加、
		// 调用旧 OnChange；新构建的 DisableUpload(true) / 拒绝型 BeforeAdd /
		// MaxCount(0) / 回调都不参与。
		oldPicks[0]("late.jpg")
		tt.Frame()
		got := items.Get()
		if len(got) != 1 || got[0] != (ImageUploadItem{ID: "late.jpg", URL: "late.jpg"}) {
			t.Fatalf("旧在途结果应按旧快照追加 late.jpg，got=%+v", got)
		}
		if !reflect.DeepEqual(oldBefore, []string{"late.jpg"}) {
			t.Fatalf("旧 BeforeAdd 应收到候选 late.jpg，got=%v", oldBefore)
		}
		if oldChanges != 1 || len(oldLast) != 1 || oldLast[0].ID != "late.jpg" || oldExceeds != 0 {
			t.Fatalf("旧快照回调应执行一次：oldChanges=%d oldLast=%+v oldExceeds=%d", oldChanges, oldLast, oldExceeds)
		}
		if len(newBefore) != 0 || newChanges != 0 || newExceeds != 0 || newLast != nil {
			t.Fatalf("新构建配置不应误判旧在途结果：newBefore=%v newChanges=%d newExceeds=%d newLast=%+v",
				newBefore, newChanges, newExceeds, newLast)
		}

		// 同一旧闭包再次迟到：仍由旧快照（默认 MaxCount=9）继续追加并调旧
		// OnChange；新构建的回调仍不被调用。
		oldPicks[0]("late-2.jpg")
		tt.Frame()
		got = items.Get()
		if len(got) != 2 || got[1] != (ImageUploadItem{ID: "late-2.jpg", URL: "late-2.jpg"}) {
			t.Fatalf("旧闭包第二次迟到仍应按旧快照追加，got=%+v", got)
		}
		if !reflect.DeepEqual(oldBefore, []string{"late.jpg", "late-2.jpg"}) || oldChanges != 2 || oldExceeds != 0 {
			t.Fatalf("旧闭包第二次迟到应再次走旧 BeforeAdd/OnChange：before=%v changes=%d exceeds=%d",
				oldBefore, oldChanges, oldExceeds)
		}
		if len(newBefore) != 0 || newChanges != 0 || newExceeds != 0 || newLast != nil {
			t.Fatalf("新构建配置仍不应参与旧闭包：newBefore=%v newChanges=%d newExceeds=%d newLast=%+v",
				newBefore, newChanges, newExceeds, newLast)
		}

		// 随后新构建行为正确：MaxCount(0) 不限且 DisableUpload(true)，2 张后
		// 添加格仍可见但禁用；再点击仍不产生新 source、不改 items/新回调。
		addInfo, ok = tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd)
		if !ok || !addInfo.Disabled || addInfo.Focusable || addInfo.Bounds != (ui.Rect{X: 184, Y: 0, W: 80, H: 80}) {
			t.Fatalf("2 张后新构建禁用添加格应在 {184 0 80 80}：%+v ok=%v", addInfo, ok)
		}
		tt.ClickAt(ui.Point{X: 224, Y: 40})
		_ = tt.Click(DefaultLocale().ImageUploaderAdd)
		tt.Frame()
		if len(newPicks) != 0 || newChanges != 0 || newExceeds != 0 || len(items.Get()) != 2 {
			t.Fatalf("新构建禁用添加格点击不应产生 source/OnChange：newPicks=%d newChanges=%d newExceeds=%d items=%d",
				len(newPicks), newChanges, newExceeds, len(items.Get()))
		}
	})

	t.Run("rebuild smaller max count keeps old in-flight limit and new limit applies later", func(t *testing.T) {
		items := uploaderActionsSignal()
		stage := ui.NewSignal(0)
		var oldPicks, newPicks []func(string)
		var oldBefore, newBefore []string
		oldChanges, newChanges := 0, 0
		oldExceeds, newExceeds := 0, 0
		var oldExceedVals, newExceedVals []int

		build := func(v int) []ImageUploaderOption {
			if v == 0 {
				return []ImageUploaderOption{
					ImageUploaderMaxCount(4),
					ImageUploaderSource(func(pick func(string)) { oldPicks = append(oldPicks, pick) }),
					ImageUploaderBeforeAdd(func(item ImageUploadItem) bool {
						oldBefore = append(oldBefore, item.ID)
						return true
					}),
					ImageUploaderOnChange(func([]ImageUploadItem) { oldChanges++ }),
					ImageUploaderOnCountExceed(func(n int) {
						oldExceeds++
						oldExceedVals = append(oldExceedVals, n)
					}),
				}
			}
			return []ImageUploaderOption{
				ImageUploaderMaxCount(2),
				ImageUploaderSource(func(pick func(string)) { newPicks = append(newPicks, pick) }),
				ImageUploaderBeforeAdd(func(item ImageUploadItem) bool {
					newBefore = append(newBefore, item.ID)
					return true
				}),
				ImageUploaderOnChange(func([]ImageUploadItem) { newChanges++ }),
				ImageUploaderOnCountExceed(func(n int) {
					newExceeds++
					newExceedVals = append(newExceedVals, n)
				}),
			}
		}

		tt := uploaderLateConfigTT(t, items, stage, build, 300, 100)
		// 旧构建 MaxCount(4)：空列表下连续点击 4 次，捕获 4 个在途 source 回调。
		for i := 0; i < 4; i++ {
			if err := tt.Click(DefaultLocale().ImageUploaderAdd); err != nil {
				t.Fatalf("旧构建 click add %d: %v", i+1, err)
			}
		}
		if len(oldPicks) != 4 {
			t.Fatalf("旧构建应捕获 4 个 source 回调，got=%d", len(oldPicks))
		}

		// 重建为更小的 MaxCount(2)；新构建有自己的 BeforeAdd / OnChange /
		// OnCountExceed 回调。
		stage.Set(1)
		tt.Frame()
		tt.Frame()
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd); !ok {
			t.Fatal("重建后空列表应显示新构建的添加格")
		}

		// 旧在途结果逐张迟到：旧上限 4 允许全部追加（即使已超过新上限 2），
		// 新 BeforeAdd / 新 OnChange / 新 OnCountExceed 均不得参与。
		lateURLs := []string{"old-a.jpg", "old-b.jpg", "old-c.jpg", "old-d.jpg"}
		for i, u := range lateURLs {
			oldPicks[i](u)
			tt.Frame()
			got := items.Get()
			if len(got) != i+1 || got[i] != (ImageUploadItem{ID: u, URL: u}) {
				t.Fatalf("旧在途第 %d 张 %s 应按旧上限追加，got=%+v", i+1, u, got)
			}
			if oldChanges != i+1 || oldExceeds != 0 || len(oldBefore) != i+1 {
				t.Fatalf("旧在途第 %d 张应走旧快照：oldChanges=%d oldExceeds=%d oldBefore=%v",
					i+1, oldChanges, oldExceeds, oldBefore)
			}
			if newChanges != 0 || newExceeds != 0 || len(newBefore) != 0 {
				t.Fatalf("旧在途第 %d 张不应触发新构建回调：newChanges=%d newExceeds=%d newBefore=%v",
					i+1, newChanges, newExceeds, newBefore)
			}
		}
		// 新构建 MaxCount(2) 在 items 已 4 张时隐藏添加格（新上限只影响新构建
		// 自身的可见性/新结果判定）。
		if _, ok := tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd); ok {
			t.Fatal("新构建 MaxCount(2) 在旧结果把 items 加到 4 张后不应显示添加格")
		}

		// 旧上限 4：第 5 张迟到（复用同一旧闭包）才由旧 OnCountExceed(1) 丢弃，
		// 不追加、不调旧 OnChange；新回调仍不参与。
		oldPicks[3]("old-e.jpg")
		tt.Frame()
		got := items.Get()
		if len(got) != 4 || got[3] != (ImageUploadItem{ID: "old-d.jpg", URL: "old-d.jpg"}) {
			t.Fatalf("旧上限 4 的第 5 张应被旧规则丢弃，got=%+v", got)
		}
		if oldChanges != 4 || oldExceeds != 1 || !reflect.DeepEqual(oldExceedVals, []int{1}) {
			t.Fatalf("旧第 5 张应调用旧 OnCountExceed(1)：oldChanges=%d oldExceeds=%d vals=%v",
				oldChanges, oldExceeds, oldExceedVals)
		}
		if len(oldBefore) != 5 || oldBefore[4] != "old-e.jpg" {
			t.Fatalf("旧 BeforeAdd 应在上限检查前收到 old-e.jpg：%v", oldBefore)
		}
		if newChanges != 0 || newExceeds != 0 || len(newBefore) != 0 {
			t.Fatalf("旧超限不应触发新构建回调：newChanges=%d newExceeds=%d newBefore=%v",
				newChanges, newExceeds, newBefore)
		}

		// 随后新构建行为正确：清空 items 后新添加格出现，点击只调用新 Source；
		// 新 MaxCount(2) 放行 new-a / new-b，第 3 张才由新 OnCountExceed(1) 丢弃。
		items.Set(nil)
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd); !ok {
			t.Fatal("清空 items 后新构建添加格应重新出现")
		}
		if err := tt.Click(DefaultLocale().ImageUploaderAdd); err != nil {
			t.Fatalf("新构建 click add #1: %v", err)
		}
		if len(newPicks) != 1 {
			t.Fatalf("新构建第 1 次点击应发起新 source，got=%d", len(newPicks))
		}
		newPicks[0]("new-a.jpg")
		tt.Frame()
		got = items.Get()
		if len(got) != 1 || got[0] != (ImageUploadItem{ID: "new-a.jpg", URL: "new-a.jpg"}) {
			t.Fatalf("新构建第 1 张应正常追加，got=%+v", got)
		}
		if newChanges != 1 || newExceeds != 0 || !reflect.DeepEqual(newBefore, []string{"new-a.jpg"}) {
			t.Fatalf("新构建第 1 张：newChanges=%d newExceeds=%d newBefore=%v", newChanges, newExceeds, newBefore)
		}
		// 新构建第 2 张（items 1 张 < MaxCount 2，添加格在 index1）。
		if err := tt.Click(DefaultLocale().ImageUploaderAdd); err != nil {
			t.Fatalf("新构建 click add #2: %v", err)
		}
		if len(newPicks) != 2 {
			t.Fatalf("新构建第 2 次点击应发起新 source，got=%d", len(newPicks))
		}
		newPicks[1]("new-b.jpg")
		tt.Frame()
		got = items.Get()
		if len(got) != 2 || got[1] != (ImageUploadItem{ID: "new-b.jpg", URL: "new-b.jpg"}) {
			t.Fatalf("新构建第 2 张应正常追加，got=%+v", got)
		}
		if newChanges != 2 || newExceeds != 0 || !reflect.DeepEqual(newBefore, []string{"new-a.jpg", "new-b.jpg"}) {
			t.Fatalf("新构建第 2 张：newChanges=%d newExceeds=%d newBefore=%v", newChanges, newExceeds, newBefore)
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd); ok {
			t.Fatal("新构建达到 MaxCount(2) 后应隐藏添加格")
		}
		// 新上限的第 3 张迟到：新 OnCountExceed(1)、不追加、不调新 OnChange。
		newPicks[1]("new-c.jpg")
		tt.Frame()
		got = items.Get()
		if len(got) != 2 || got[1] != (ImageUploadItem{ID: "new-b.jpg", URL: "new-b.jpg"}) {
			t.Fatalf("新上限第 3 张不应追加，got=%+v", got)
		}
		if newChanges != 2 || newExceeds != 1 || !reflect.DeepEqual(newExceedVals, []int{1}) {
			t.Fatalf("新上限第 3 张应调用新 OnCountExceed(1)：newChanges=%d newExceeds=%d vals=%v",
				newChanges, newExceeds, newExceedVals)
		}
		// 旧回调计数不受新构建后续结果影响。
		if oldChanges != 4 || oldExceeds != 1 || len(oldBefore) != 5 {
			t.Fatalf("新构建结果不应触发旧回调：oldChanges=%d oldExceeds=%d oldBefore=%v",
				oldChanges, oldExceeds, oldBefore)
		}
	})

	t.Run("rebuild new before add only applies to new build sources", func(t *testing.T) {
		items := uploaderActionsSignal()
		stage := ui.NewSignal(0)
		var oldPicks, newPicks []func(string)
		var oldSeen, newSeen []string
		newAllow := false
		oldChanges, newChanges := 0, 0
		oldExceeds, newExceeds := 0, 0

		build := func(v int) []ImageUploaderOption {
			if v == 0 {
				return []ImageUploaderOption{
					ImageUploaderSource(func(pick func(string)) { oldPicks = append(oldPicks, pick) }),
					ImageUploaderBeforeAdd(func(item ImageUploadItem) bool {
						oldSeen = append(oldSeen, item.ID)
						return true
					}),
					ImageUploaderOnChange(func([]ImageUploadItem) { oldChanges++ }),
					ImageUploaderOnCountExceed(func(int) { oldExceeds++ }),
				}
			}
			return []ImageUploaderOption{
				ImageUploaderBeforeAdd(func(item ImageUploadItem) bool {
					newSeen = append(newSeen, item.ID)
					return newAllow
				}),
				ImageUploaderSource(func(pick func(string)) { newPicks = append(newPicks, pick) }),
				ImageUploaderOnChange(func([]ImageUploadItem) { newChanges++ }),
				ImageUploaderOnCountExceed(func(int) { newExceeds++ }),
			}
		}

		tt := uploaderLateConfigTT(t, items, stage, build, 300, 100)
		if err := tt.Click(DefaultLocale().ImageUploaderAdd); err != nil {
			t.Fatalf("旧构建 click add: %v", err)
		}
		if len(oldPicks) != 1 {
			t.Fatalf("旧构建点击应捕获 1 个 source 回调，got=%d", len(oldPicks))
		}

		// 重建：新 BeforeAdd 初始拒绝。
		stage.Set(1)
		tt.Frame()
		tt.Frame()
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd); !ok {
			t.Fatal("重建后空列表应显示新构建的添加格")
		}

		// 旧 pick 迟到：旧 BeforeAdd 放行并追加；新 BeforeAdd（会拒绝）不得被调用。
		oldPicks[0]("old.jpg")
		tt.Frame()
		got := items.Get()
		if len(got) != 1 || got[0] != (ImageUploadItem{ID: "old.jpg", URL: "old.jpg"}) {
			t.Fatalf("旧在途结果应按旧 BeforeAdd 放行并追加，got=%+v", got)
		}
		if !reflect.DeepEqual(oldSeen, []string{"old.jpg"}) || oldChanges != 1 || oldExceeds != 0 {
			t.Fatalf("旧在途结果应只走旧回调：oldSeen=%v oldChanges=%d oldExceeds=%d", oldSeen, oldChanges, oldExceeds)
		}
		if len(newSeen) != 0 || newChanges != 0 || newExceeds != 0 {
			t.Fatalf("旧在途结果不应调用新 BeforeAdd/回调：newSeen=%v newChanges=%d newExceeds=%d",
				newSeen, newChanges, newExceeds)
		}

		// 新构建行为：新 source 结果由新 BeforeAdd 拒绝（不加入、不调新 OnChange）。
		if err := tt.Click(DefaultLocale().ImageUploaderAdd); err != nil {
			t.Fatalf("新构建 click add (reject): %v", err)
		}
		if len(newPicks) != 1 {
			t.Fatalf("新构建点击应发起新 source，got=%d", len(newPicks))
		}
		newPicks[0]("reject.jpg")
		tt.Frame()
		got = items.Get()
		if len(got) != 1 || got[0].ID != "old.jpg" {
			t.Fatalf("新 BeforeAdd 拒绝的结果不应加入，got=%+v", got)
		}
		if !reflect.DeepEqual(newSeen, []string{"reject.jpg"}) || newChanges != 0 || newExceeds != 0 {
			t.Fatalf("新 BeforeAdd 应仅被新结果调用一次并拒绝：newSeen=%v newChanges=%d newExceeds=%d",
				newSeen, newChanges, newExceeds)
		}
		if oldChanges != 1 || oldExceeds != 0 || len(oldSeen) != 1 {
			t.Fatalf("新结果不应调用旧回调：oldChanges=%d oldExceeds=%d oldSeen=%v", oldChanges, oldExceeds, oldSeen)
		}

		// 新 BeforeAdd 放行后：新结果按新配置加入并调新 OnChange。
		newAllow = true
		if err := tt.Click(DefaultLocale().ImageUploaderAdd); err != nil {
			t.Fatalf("新构建 click add (allow): %v", err)
		}
		if len(newPicks) != 2 {
			t.Fatalf("新构建第二次点击应发起新 source，got=%d", len(newPicks))
		}
		newPicks[1]("allow.jpg")
		tt.Frame()
		got = items.Get()
		if len(got) != 2 || got[0].ID != "old.jpg" || got[1] != (ImageUploadItem{ID: "allow.jpg", URL: "allow.jpg"}) {
			t.Fatalf("新 BeforeAdd 放行后应追加 allow.jpg，got=%+v", got)
		}
		if !reflect.DeepEqual(newSeen, []string{"reject.jpg", "allow.jpg"}) || newChanges != 1 || newExceeds != 0 {
			t.Fatalf("新 BeforeAdd 应依次收到 reject.jpg/allow.jpg：newSeen=%v newChanges=%d newExceeds=%d",
				newSeen, newChanges, newExceeds)
		}
		if oldChanges != 1 || oldExceeds != 0 || len(oldSeen) != 1 {
			t.Fatalf("新放行结果不应调用旧回调：oldChanges=%d oldExceeds=%d oldSeen=%v", oldChanges, oldExceeds, oldSeen)
		}
	})
}
