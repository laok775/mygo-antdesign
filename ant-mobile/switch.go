package antmobile

import (
	"sync"
	"sync/atomic"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Switch（antd-mobile v5.43.0 Switch 换肤，docs/design/16 §6.5）。
//
// 视觉规格（switch.css）：轨道 51×31、圆角 31px（选中主色底，未选中 Border
// 灰）；内部 :before 白色圆角层 inset 2px（选中缩放为 0）；把手 27×27 白色
// 圆、三层阴影（选中右移 20px）；内部文字 15px、未选中 Weak / 选中白字、
// 左右 margin 随状态过渡；禁用/加载 40% 不透明度、把手内 14px 转圈；过渡
// 200ms（颜色、把手位置、before 缩放）。

// SwitchOption 定制开关。
type SwitchOption func(*switchConfig)

type switchConfig struct {
	disabled      bool
	loading       bool
	onChange      func()
	onChangeValue func(checked bool)
	onChangeAsync func(checked bool, done func(err error))
	beforeChange  func(next bool, done func(ok bool))
	label         string
	checkedText   string
	uncheckedText string
}

// SwitchDisabled 禁用（不响应点击，40% 不透明度）。
func SwitchDisabled(b bool) SwitchOption { return func(c *switchConfig) { c.disabled = b } }

// SwitchLoading 加载中（把手内转圈、点击拦截，40% 不透明度）。这是构建期静态
// 开关；与内部 changing（异步确认/异步回调）合流：任一为真都显示转圈并淡化，
// 点击拦截也覆盖两者，但不改变 Disabled 的无障碍语义。
func SwitchLoading(b bool) SwitchOption { return func(c *switchConfig) { c.loading = b } }

// SwitchOnChange 无参状态切换回调（切换后的新值由信号持有）。与
// SwitchOnChangeValue 同设时后传者生效；与 SwitchOnChangeAsync 可同时设置，
// 先调用本同步回调，再进入异步回调的 changing 阶段（见 SwitchOnChangeAsync）。
func SwitchOnChange(fn func()) SwitchOption {
	return func(c *switchConfig) { c.onChange, c.onChangeValue = fn, nil }
}

// SwitchOnChangeValue 状态切换回调（对应 antd-mobile onChange(checked)）。
// 仅在用户点击切换后、信号已更新时同步调用，参数为新 checked 值；初始状态、
// 程序化信号赋值及禁用/加载拦截不触发。与 SwitchOnChange 同设时后传者生效；
// 后传 nil 关闭此前同步回调（不影响 SwitchOnChangeAsync）但不改切换。与
// SwitchOnChangeAsync 可同时设置：先调用本同步回调，再调用异步回调（互不清除，
// 顺序固定）。不改变视觉、动画或禁用/加载语义（异步回调的 changing 阶段除外）。
func SwitchOnChangeValue(fn func(checked bool)) SwitchOption {
	return func(c *switchConfig) { c.onChange, c.onChangeValue = nil, fn }
}

// SwitchBeforeChange 切换前异步确认（对应 antd-mobile 已标记 deprecated 但仍
// 实现的 beforeChange）。点击后立即进入 changing：把手内转圈、整控件 40% 不
// 透明度并拦截重复点击/键盘切换，此时信号仍是旧值。应用调用 done(true) 才把
// 信号切到 next（点击时的反值）并运行 SwitchOnChangeValue/SwitchOnChange 与
// SwitchOnChangeAsync；done(false) 保持原值、不调用任何 onChange 并结束
// changing。两参数完成器完成本次点击即失效，重复调用（含 false 后 true）忽略。
//
// done 可在任意 goroutine 调用：内部经 Context.Post 回到 UI 线程更新信号与
// changing；组件销毁后迟来的调用直接忽略。未调用 done 时 changing 会一直保持。
// 传 nil 关闭确认；多次传本选项时后传者覆盖前者。
func SwitchBeforeChange(fn func(next bool, done func(ok bool))) SwitchOption {
	return func(c *switchConfig) { c.beforeChange = fn }
}

// SwitchOnChangeAsync 异步切换回调（对应 antd-mobile onChange(checked) 返回
// Promise 的自动 loading 语义）。用户点击后先更新信号并调用旧同步回调
// （SwitchOnChangeValue，否则 SwitchOnChange），再进入 changing（把手转圈、
// 整控件 40% 不透明度并拦截重复点击），最后调用 fn(checked, done)。
//
// done(nil) 结束 changing；done(err) 且 err != nil 也只结束 changing，不会自动
// 回滚信号——与上游 switch.js:43-51 一致（上游仅 rethrow）。需要回滚的应用请在
// 失败时自行设置信号。done 幂等（同一回调重复调用忽略），可在任意 goroutine
// 调用（内部经 Context.Post 回 UI 线程收尾）；组件销毁后迟来的调用直接忽略。
// fn 不调用 done 时 changing 会一直保持。使用本选项的异步阶段与旧同步回调共存，
// 调用顺序固定：信号更新 → 旧同步回调 → changing=true → 本回调；后传 nil 只关闭
// 异步回调，不影响旧同步回调或切换本身。
func SwitchOnChangeAsync(fn func(checked bool, done func(err error))) SwitchOption {
	return func(c *switchConfig) { c.onChangeAsync = fn }
}

// SwitchAriaLabel 无障碍朗读名。
func SwitchAriaLabel(label string) SwitchOption { return func(c *switchConfig) { c.label = label } }

// SwitchCheckedText 选中时轨道内文字。
func SwitchCheckedText(text string) SwitchOption {
	return func(c *switchConfig) { c.checkedText = text }
}

// SwitchUncheckedText 未选中时轨道内文字。
func SwitchUncheckedText(text string) SwitchOption {
	return func(c *switchConfig) { c.uncheckedText = text }
}

// Switch 受控开关（状态由信号绑定）：
//
//	on := ui.NewSignal(false)
//	antmobile.Switch(on, antmobile.SwitchOnChange(func() { ... }))
//
// 需要切换前确认或切换后异步保存时，用 SwitchBeforeChange /
// SwitchOnChangeAsync 表达完成器；等待期间内部 changing 会显示转圈、淡化整个
// 控件并拦截重复点击，失败结束 changing 但不会自动回滚 checked（对齐上游）。
func Switch(on *ui.Signal[bool], opts ...SwitchOption) ui.Element {
	if on == nil {
		panic("antmobile.Switch: on signal must not be nil")
	}
	cfg := switchConfig{}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	// changing 是异步确认/异步回调期间内部状态，只在 UI 线程经信号设置；done
	// 可以在任意 goroutine 调用，统一 Post 回 UI 线程后再写入。
	changing := ui.NewSignal(false)
	var disposed atomic.Bool
	ui.OnCleanup(func() { disposed.Store(true) })
	const (
		trW      = float32(51) // switch.css --width: 51px
		trH      = float32(31) // --height: 31px
		bw       = float32(2)  // --border-width: 2px
		handle   = trH - 2*bw  // 27px
		slideX   = trW - 2*bw - handle
		spinSize = float32(14) // .adm-switch-spin-icon 14×14
	)
	anim := ui.Animation{Duration: 200 * time.Millisecond, Ease: easeCSS}
	guard := cfg.disabled || cfg.loading
	// 轨道内文字随选中在左右 margin 间移动（antd-mobile: transition margin 200ms）：
	// 文字层占满轨道居中，用偏移量表达 margin 中心（未选中 +13 / 选中 -13）。
	textShift := ui.AnimateTo(func() float32 {
		shift := (handle + bw + 5 - 8) / 2
		if on.Get() {
			return -shift
		}
		return shift
	}, anim)

	el := ui.ButtonBase().Style(
		s.Width(trW), s.Height(trH),
		s.Shrink(0),
		s.AlignSelf(s.Center),
		s.Position(s.Relative),
		s.Radius(trH),
		s.Overflow(s.Clip),
	)
	// Switch 的可访问语义：角色 switch + 实时 checked；默认名随状态读作
	// 「已开启 / 已关闭」，显式 SwitchAriaLabel 时覆盖。ButtonBase 本身已可
	// 聚焦并支持 Enter / Space 触发 OnClick。
	el.Role(ui.RoleSwitch).Checked(func() bool { return on.Get() })
	// 上游 `.adm-switch-disabled` 覆盖 disabled/loading/changing，但
	// aria-disabled 只随 disabled/loading；所以 changing 只做外观淡化与点击拦截，
	// 不写入 el.Disabled（那会让无障碍状态也变成 disabled）。
	el.Style(s.Opacity(func() float32 {
		if guard || changing.Get() {
			return 0.4
		}
		return 1
	}))
	el.Children(func() {
		track := ui.Box().Style(
			s.Width(trW), s.Height(trH),
			s.Position(s.Relative),
			s.Radius(dip31),
			s.Overflow(s.Clip),
			s.Dynamic(func() s.Attr {
				if on.Get() {
					return s.Background(tok.Primary)
				}
				return s.Background(tok.Border)
			}),
			ui.Animate(&ui.Transition{Animation: anim, Colors: true}),
		)
		track.Children(func() {
			// 未选中时的白色内层（选中缩放到 0）。
			ui.Box().Style(
				s.Position(s.Absolute),
				s.Left(bw), s.Top(bw), s.Right(bw), s.Bottom(bw),
				s.Radius(handle),
				s.Background(tok.Background),
				s.Pose(func() s.Transform {
					if on.Get() {
						return s.Transform{Scale: 0}
					}
					return s.Transform{Scale: 1}
				}),
				ui.Animate(&ui.Transition{Animation: anim, Pose: true}),
			)
			// 轨道内文字。
			if cfg.checkedText != "" || cfg.uncheckedText != "" {
				inner := ui.Row().Style(
					s.Position(s.Absolute),
					s.Left(0), s.Top(0), s.Width(trW), s.Height(trH),
					s.Align(s.Center), s.Justify(s.Center),
					ui.LivePose(ui.AnimatedPose{X: textShift}),
				)
				inner.Children(func() {
					ui.Dynamic(func() {
						text := cfg.uncheckedText
						color := tok.Weak
						if on.Get() {
							text = cfg.checkedText
							color = tok.TextLightSolid
						}
						if text == "" {
							return
						}
						ui.Text(text).Style(
							s.TextColor(color),
							s.FontSize(tok.FontSize7),
							s.LineHeight(trH/tok.FontSize7),
							s.SingleLine(true),
						)
					})
				})
			}
			// 把手。
			knob := ui.Row().Style(
				s.Position(s.Absolute),
				s.Left(bw), s.Top(bw),
				s.Width(handle), s.Height(handle),
				s.Radius(handle),
				s.Background(tok.TextLightSolid),
				s.Align(s.Center), s.Justify(s.Center),
				s.Shadow(
					s.BoxShadow{Blur: 2, Color: overlayBlack(0.2)},
					s.BoxShadow{Y: 2, Blur: 11.5, Color: overlayBlack(0.08)},
					s.BoxShadow{X: -1, Y: 2, Blur: 2, Color: overlayBlack(0.1)},
				),
				s.Pose(func() s.Transform {
					if on.Get() {
						return s.Transform{X: slideX}
					}
					return s.Transform{}
				}),
				ui.Animate(&ui.Transition{Animation: anim, Pose: true, Shadow: true}),
			)
			knob.Children(func() {
				ui.Dynamic(func() {
					if !cfg.loading && !changing.Get() {
						return
					}
					spin := ui.Box().Style(s.Width(spinSize), s.Height(spinSize), s.Shrink(0))
					spin.Draw(func(p *ui.Painter, r ui.Rect) {
						// antd switch SpinIcon：14px 旋转弧 1s linear infinite。
						deg := float32(0)
						if !p.ReduceMotion() {
							deg = float32(p.Now().UnixMilli()%1000) / 1000 * 360
							p.RepaintAfter(16 * time.Millisecond)
						}
						// spin-icon.js：28×28 viewBox 的 1px 环弧，CSS 缩到 14px。
						cx, cy := r.X+r.W/2, r.Y+r.H/2
						rad := r.W * 6.27 / 14
						stroke := r.W * 0.97 / 14
						var arc ui.Path
						arc.Cap(ui.ButtCap)
						const steps = 28
						for i := 0; i <= steps; i++ {
							a := deg + 300*float32(i)/steps
							x := cx + rad*cosd(a)
							y := cy + rad*sind(a)
							if i == 0 {
								arc.MoveTo(x, y)
							} else {
								arc.LineTo(x, y)
							}
						}
						p.StrokePath(&arc, stroke, tok.Primary)
					})
				})
			})
		})
	})
	el.Disabled(guard).DimDisabled(false)
	if cfg.label != "" {
		el.Label(cfg.label)
	} else {
		el.Label(func() string {
			if on.Get() {
				return loc().SwitchOn
			}
			return loc().SwitchOff
		})
	}
	el.OnClick(func() {
		if guard || changing.Get() {
			return
		}
		next := !on.Get()

		// switchTo 更新信号并运行同步/异步 onChange。若等待 beforeChange 期间
		// 信号已被程序化改成 next，则与上游 usePropsValue 一致：不重复切换也不
		// 触发 onChange。
		switchTo := func() {
			if on.Get() == next {
				return
			}
			on.Set(next)
			if cfg.onChangeValue != nil {
				cfg.onChangeValue(next)
			} else if cfg.onChange != nil {
				cfg.onChange()
			}
			if cfg.onChangeAsync != nil {
				changing.Set(true)
				var once sync.Once
				cfg.onChangeAsync(next, func(_ error) {
					// 上游失败也仅结束 changing（不自动回滚），err 值不拦截收尾。
					once.Do(func() {
						if disposed.Load() {
							return
						}
						c.Post(func() {
							if disposed.Load() {
								return
							}
							changing.Set(false)
						})
					})
				})
			}
		}

		if cfg.beforeChange == nil {
			switchTo()
			return
		}
		changing.Set(true)
		var once sync.Once
		cfg.beforeChange(next, func(ok bool) {
			once.Do(func() {
				if disposed.Load() {
					return
				}
				c.Post(func() {
					if disposed.Load() {
						return
					}
					if !ok {
						changing.Set(false)
						return
					}
					// 上游在 beforeChange 成功后先 setChanging(false) 再 setChecked；
					// 若同步/异步 onChange 需要 spinning，由 switchTo 重新置 true。
					changing.Set(false)
					switchTo()
				})
			})
		})
	})
	return el
}
