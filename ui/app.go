// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/ui/app.go).
package ui

import (
	"as-auto-switcher/internal/core/i18n"
	"as-auto-switcher/internal/core/preferences"
	"as-auto-switcher/internal/engines/antigravity/automation"
	"as-auto-switcher/internal/engines/antigravity/connector"
	"as-auto-switcher/internal/engines/antigravity/manager"
	"as-auto-switcher/internal/engines/antigravity/telemetry"
	automation_codex "as-auto-switcher/internal/engines/codex/automation"
	connector_codex "as-auto-switcher/internal/engines/codex/connector"
	"as-auto-switcher/internal/engines/codex/ipc"
	manager_codex "as-auto-switcher/internal/engines/codex/manager"
	"as-auto-switcher/internal/engines/codex/model"
	"as-auto-switcher/internal/engines/codex/reloader"
	"as-auto-switcher/internal/engines/codex/store"
	"as-auto-switcher/internal/engines/codex/switching"
	telemetry_codex "as-auto-switcher/internal/engines/codex/telemetry"
	"as-auto-switcher/internal/platform/window"
	"as-auto-switcher/ui/antigravity"
	"as-auto-switcher/ui/codex"
	"as-auto-switcher/ui/shared"
	"context"
	"fmt"
	fyne "fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/dialog"
	widget_internal "fyne.io/fyne/v2/internal/widget"
	"fyne.io/fyne/v2/widget"
	"log"
	"path/filepath"
	"runtime/debug"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Symbol: as-auto-switcher/ui.NewApp
// Source: ui/app.go:209 (VA: 0x140a6d4e0, Size: 320 bytes)
func NewApp(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 209
	// line 210
	if arg0 != nil {
		goto L_00a6
	}
	// line 212
	v1 := manager.NewAccountManager(arg2, arg3, arg4, arg5)
	_ = v1
	// line 213
	// line 214
	// line 26
	v2 := fmt.errorf("failed creating account manager: %w", 35, arg2, 1, arg5)
	_ = v2
	if v2 != nil {
		goto L_0098
	}
	// line 31
	// line 65
	// line 214
L_0098:
	return
L_00a6:
	// line 218
	v3 := app.NewWithID("com.antigravity.switcher", 24, 16, 1, arg5)
	_ = v3
	// line 219
	v4 := NewAppWithFyne(v3, 1, arg5)
	_ = v4
	// line 220
	v5 := v4.InitDefaultCodexEngine(1, arg5)
	_ = v5
	// line 221
	return
	// line 209
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.NewAppWithFyne
// Source: ui/app.go:225 (VA: 0x140a6d620, Size: 3872 bytes)
func NewAppWithFyne(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 225
	// line 239
	// line 226
	v1 := new(struct{})
	_ = v1
	// line 227
	// line 228
	// line 227
	goto L_0088
	// line 228
L_0088:
	// line 227
	// line 228
	// line 229
	// line 230
	// line 232
	// line 233
	// line 232
	// line 233
	// line 232
	// line 233
	// line 234
	// line 235
	// line 236
	// line 237
	// line 236
	// line 237
	// line 226
	// line 236
	// line 237
	// line 43
	// line 105
	v2 := reloader.NewWindowsChatGPTLifecycle(arg3, arg5)
	_ = v2
	// line 239
	if v2 == nil {
		goto L_0185
	}
	goto L_0e97
L_0185:
	// line 240
	goto L_0210
L_0210:
	// line 243
	if arg2 != nil {
		goto L_022c
	}
	goto L_0247
L_022c:
	v3 := arg2.Store()
	_ = v3
	// line 247
L_0247:
	// line 243
	if 0 != nil {
		goto L_0260
	}
	// line 233
	// line 243
	goto L_02ed
L_0260:
	v4 := arg2.Store(4, "logs")
	_ = v4
	// line 79
	// line 243
	// line 233
	// line 243
	goto L_02ed
	// line 244
	v5 := arg2.Store(4, "logs")
	_ = v5
	// line 84
	// line 244
	goto L_02ab
	// line 87
	// line 471
	v6 := filepath.Dir()
	_ = v6
	// line 244
L_02ab:
	// line 131
	v7 := filepath.join(v6, 2)
	_ = v7
	// line 246
L_02ed:
	// line 131
	v8 := filepath.join(v7, 2)
	_ = v8
	// line 247
	goto L_0381
L_0381:
	// line 248
	v9 := telemetry.GetTodayQuotaLogPath(v8, 1, v1, v7)
	_ = v9
	// line 249
	// line 131
	v10 := filepath.join(v9, 2, v1, v7)
	_ = v10
	// line 249
	// line 399
	v11 := strings.TrimSpace(v9, v1, v7)
	_ = v11
	// line 404
	// line 402
	// line 399
	// line 252
	// line 403
	// line 252
	// line 403
	// line 252
	// line 404
	// line 403
	goto L_04f6
	// line 252
	// line 403
	// line 404
	// line 252
L_04f6:
	// line 403
	// line 404
	// line 252
	// line 253
	var recv12 any
	v12 := recv12.LoadFromDisk(48, v11)
	_ = v12
	// line 256
	// line 399
	// line 256
	// line 257
	// line 258
	goto L_0591
	// line 260
L_0591:
	// line 256
	// line 260
	// line 261
	v13 := v1.IsAutoSwitchEnabled()
	_ = v13
	// line 262
	// line 263
	// line 265
	// line 266
	// line 268
	// line 269
	goto L_062e
	// line 272
L_062e:
	v14 := i18n.SetCurrentLocale(v1)
	_ = v14
	// line 243
	// line 275
	if arg2 != nil {
		goto L_064c
	}
	goto L_0660
L_064c:
	v15 := arg2.Store(v1)
	_ = v15
	// line 243
L_0660:
	// line 275
	if 0 != nil {
		goto L_0674
	}
	// line 243
	// line 299
	// line 275
	goto L_0a09
L_0674:
	// line 276
	// line 72
	// line 73
	// line 76
	// line 77
	// line 78
	// line 79
	// line 80
	goto L_0712
L_0712:
	// line 76
	// line 80
	// line 277
	// line 849
	// line 858
	// line 859
	// line 862
	v16 := new(struct{})
	_ = v16
	// line 863
	// line 865
	// line 863
	goto L_079c
	// line 865
L_079c:
	// line 862
	// line 863
	// line 864
	// line 865
	// line 866
	// line 867
	// line 278
	v17 := arg2.Store(56, v1)
	_ = v17
	// line 207
	// line 278
	goto L_08e0
	// line 73
	goto L_0848
L_0848:
	// line 210
	// line 211
	// line 212
	// line 213
	// line 211
	goto L_08be
	// line 212
	// line 213
L_08be:
	// line 211
	// line 212
	// line 213
	// line 299
L_08e0:
	// line 279
	if 0 == nil {
		goto L_08f5
	}
	// line 243
	// line 279
	goto L_0a09
L_08f5:
	// line 278
	// line 280
	v18 := arg2.HydrateTosStateFromStore(v1, 8)
	_ = v18
	// line 281
	goto L_0945
L_0945:
	// line 44
	if arg2 != nil {
		goto L_095c
	}
	// line 282
	goto L_09ae
L_095c:
	// line 50
	v19 := new(struct{})
	_ = v19
	// line 51
	goto L_0990
L_0990:
	// line 52
	// line 282
	// line 284
L_09ae:
	// line 283
	if 0 == nil {
		goto L_09c2
	}
	// line 243
	// line 283
	goto L_09fe
L_09c2:
	// line 284
	// line 243
	// line 284
	goto L_09f7
	// line 243
L_09f7:
	// line 284
L_09fe:
	// line 291
	// line 299
L_0a09:
	// line 290
	if arg2 == nil {
		goto L_0a92
	}
	// line 291
	v20 := automation.NewAutomationController(arg2, 60000000000, 8)
	_ = v20
	goto L_0a53
L_0a53:
	// line 292
	v21 := v1.wireControllerCallbacks(v20, 60000000000, 8)
	_ = v21
	// line 293
	// line 294
	var recv22 any
	v22 := recv22.SetEnabled(1, v1, 60000000000, 8)
	_ = v22
	// line 299
L_0a92:
	v23 := v1.Add(1, 60000000000, 8)
	_ = v23
	// line 300
	goto L_0afe
L_0afe:
	// line 310
	// line 311
	goto L_0bb2
L_0bb2:
	// line 312
	goto L_0c01
L_0c01:
	// line 313
	goto L_0c52
L_0c52:
	// line 314
	goto L_0ca1
L_0ca1:
	// line 315
	goto L_0cf2
L_0cf2:
	// line 316
	goto L_0d41
L_0d41:
	// line 317
	goto L_0d92
L_0d92:
	// line 318
	goto L_0de1
L_0de1:
	// line 309
	v24 := antigravity.NewAntigravityView(16)
	_ = v24
	goto L_0e84
L_0e84:
	// line 321
	return
L_0e97:
	// line 239
	// line 105
	// line 239
	goto L_0185
	goto L_0185
	// line 225
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.NewAppWithFyne.func1
// Source: ui/app.go:300 (VA: 0x140a91b60, Size: 288 bytes)
func _NewAppWithFyne_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 300
	// line 301
	// line 302
	// line 131
	v1 := filepath.join(arg0, 2, _NewAppWithFyne_func1_deferwrap1)
	_ = v1
	// line 303
	v2 := telemetry.PruneDailyQuotaLogs(v1, 7, _NewAppWithFyne_func1_deferwrap1)
	_ = v2
	// line 305
	// line 131
	v3 := filepath.join(v2, 2, _NewAppWithFyne_func1_deferwrap1)
	_ = v3
	// line 306
	v4 := manager.PruneDailySwitchTimelineLogs(v3, 7, _NewAppWithFyne_func1_deferwrap1)
	_ = v4
	// line 307
	return
	return
	// line 300
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.NewAppWithFyne.func1.deferwrap1
// Source: ui/app.go:301 (VA: 0x140a91c80, Size: 64 bytes)
func _NewAppWithFyne_func1_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 301
	// line 156
	var recv1 any
	v1 := recv1.Add(-1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 301
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.NewAppWithFyne.func2
// Source: ui/app.go:316 (VA: 0x140a91a60, Size: 192 bytes)
func _NewAppWithFyne_func2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 316
	goto L_0070
L_0070:
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.NewAppWithFyne.func2.gowrap1
// Source: ui/app.go:316 (VA: 0x140a91b20, Size: 64 bytes)
func _NewAppWithFyne_func2_gowrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 316
	v1 := arg3.ToggleAccountStatus(arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SetPreferencesPath
// Source: ui/app.go:325 (VA: 0x140a6e540, Size: 224 bytes)
func (r *App) SetPreferencesPath(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 325
	// line 329
	// line 325
	// line 326
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 327
	// line 328
	goto L_0088
L_0088:
	// line 329
	return
	return
	// line 325
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SetPreferencesPath.deferwrap1
// Source: ui/app.go:327 (VA: 0x140a91cc0, Size: 64 bytes)
func _App_SetPreferencesPath_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 327
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SetTelemetryPool
// Source: ui/app.go:332 (VA: 0x140a6e620, Size: 480 bytes)
func (r *App) SetTelemetryPool(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 332
	// line 335
	// line 332
	// line 333
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 334
	// line 335
	// line 336
	v2 := r.Stop(arg3, arg4, arg5)
	_ = v2
	// line 337
	goto L_008e
L_008e:
	// line 339
	goto L_00c4
L_00c4:
	// line 340
	if arg1 == nil {
		goto L_00fc
	}
	// line 242
	// line 340
	// line 341
L_00fc:
	// line 343
	// line 345
	// line 524
	// line 346
	goto L_011d
L_011d:
	// line 348
	v3 := automation.NewAutomationController()
	_ = v3
	goto L_015a
L_015a:
	// line 349
	v4 := r.wireControllerCallbacks(v3)
	_ = v4
	// line 350
	// line 351
	var recv5 any
	v5 := recv5.SetEnabled(1, r)
	_ = v5
	// line 354
	return
	return
	// line 332
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SetTelemetryPool.deferwrap1
// Source: ui/app.go:334 (VA: 0x140a91d00, Size: 64 bytes)
func _App_SetTelemetryPool_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 334
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SetQuotaCache
// Source: ui/app.go:357 (VA: 0x140a6e800, Size: 352 bytes)
func (r *App) SetQuotaCache(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 357
	// line 361
	// line 357
	// line 358
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 359
	// line 360
	goto L_007c
L_007c:
	// line 361
	// line 363
	// line 524
	// line 364
	goto L_00a0
L_00a0:
	// line 366
	v2 := automation.NewAutomationController(arg1)
	_ = v2
	goto L_00d7
L_00d7:
	// line 367
	v3 := r.wireControllerCallbacks(v2, arg1)
	_ = v3
	// line 368
	// line 369
	var recv4 any
	v4 := recv4.SetEnabled(1, r, arg1)
	_ = v4
	// line 372
	return
	return
	// line 357
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SetQuotaCache.deferwrap1
// Source: ui/app.go:359 (VA: 0x140a91d40, Size: 64 bytes)
func _App_SetQuotaCache_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 359
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).Controller
// Source: ui/app.go:375 (VA: 0x140a6e960, Size: 192 bytes)
func (r *App) Controller(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 375
	// line 376
	// line 94
	// line 72
	if 1 >= nil {
		goto L_004e
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, 1, arg5)
	_ = v1
	// line 377
L_004e:
	// line 378
	return
	return
	// line 375
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).Controller.deferwrap1
// Source: ui/app.go:377 (VA: 0x140a91d80, Size: 64 bytes)
func _App_Controller_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 377
	// line 120
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0029
	}
	// line 122
	var recv1 any
	v1 := recv1.rUnlockSlow(-1, arg2, arg3, arg4, arg5)
	_ = v1
L_0029:
	// line 377
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SetController
// Source: ui/app.go:382 (VA: 0x140a6ea20, Size: 224 bytes)
func (r *App) SetController(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 382
	// line 387
	// line 382
	// line 383
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 384
	// line 385
	goto L_007c
L_007c:
	// line 386
	v2 := r.wireControllerCallbacks(arg1, arg3, arg4, arg5)
	_ = v2
	// line 387
	return
	return
	// line 382
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SetController.deferwrap1
// Source: ui/app.go:384 (VA: 0x140a91dc0, Size: 64 bytes)
func _App_SetController_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 384
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).wireControllerCallbacks
// Source: ui/app.go:391 (VA: 0x140a6eb00, Size: 160 bytes)
func (r *App) wireControllerCallbacks(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 391
	// line 392
	if r == nil {
		goto L_0076
	}
	if arg1 == nil {
		goto L_0076
	}
	// line 395
	goto L_005f
L_005f:
	v1 := arg1.SetTosStateChangedHandler(16, r, arg3, arg4, arg5)
	_ = v1
	// line 433
	return
L_0076:
	// line 393
	return
	// line 391
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).wireControllerCallbacks.func1
// Source: ui/app.go:395 (VA: 0x140a91e00, Size: 224 bytes)
func _App_wireControllerCallbacks_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 395
	// line 396
	// line 19
	// line 396
	// line 395
	// line 396
	// line 399
	goto L_007f
L_007f:
	v1 := fyne.Do(32, arg1, arg3, arg5)
	_ = v1
	// line 432
	return
	// line 397
	return
	// line 395
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).wireControllerCallbacks.func1.1
// Source: ui/app.go:399 (VA: 0x140a91ee0, Size: 768 bytes)
func _App_wireControllerCallbacks_func1_1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 399
	// line 400
	// line 19
	// line 400
	// line 399
	// line 403
	// line 63
	if arg7 != nil {
		goto L_009a
	}
	// line 46
	// line 70
	// line 404
	// line 414
L_009a:
	// line 404
	// line 406
	// line 94
	// line 72
	if 1 >= nil {
		goto L_00fb
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR()
	_ = v1
	// line 407
	// line 414
L_00fb:
	// line 407
	// line 408
	// line 409
	// line 94
	// line 120
	if -1 >= nil {
		goto L_014f
	}
	// line 408
	// line 122
	var recv2 any
	v2 := recv2.rUnlockSlow(-1)
	_ = v2
	// line 411
L_014f:
	// line 413
	goto L_01ba
	// line 414
	var recv3 any
	v3 := recv3.Get()
	_ = v3
	// line 411
	// line 431
L_01ba:
	// line 417
	// line 418
	goto L_01f6
	// line 401
	return
L_01f3:
	// line 418
L_01f6:
	if 0 >= nil {
		goto L_02cb
	}
	// line 419
	goto L_026b
	// line 418
	// line 419
	v4 := strings.EqualFold()
	_ = v4
	// line 411
	// line 420
	// line 426
	// line 418
	// line 420
	// line 419
	// line 420
L_026b:
	// line 419
	if v4 == nil {
		goto L_01f3
	}
	// line 420
	v5 := v3.UpdateQuota()
	_ = v5
	// line 426
	var recv6 any
	v6 := recv6.refreshGridCardHeightLocked()
	_ = v6
	// line 427
	// line 428
	var recv7 any
	v7 := recv7.Refresh()
	_ = v7
L_02cb:
	// line 431
	return
	return
	// line 399
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).wireControllerCallbacks.func1.1.deferwrap1
// Source: ui/app.go:404 (VA: 0x140a921e0, Size: 64 bytes)
func _App_wireControllerCallbacks_func1_1_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 404
	// line 65
	// line 194
	// line 195
	// line 198
	// line 404
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).refreshGridCardHeightLocked
// Source: ui/app.go:456 (VA: 0x140a6eba0, Size: 128 bytes)
func (r *App) refreshGridCardHeightLocked(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 456
	// line 457
	if r == nil {
		goto L_0034
	}
	// line 460
	v1 := r.DiscoveredModels(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 439
	goto L_0040
L_0034:
	// line 458
	return
	// line 439
L_0040:
	if 0 >= nil {
		goto L_005e
	}
	// line 440
	// line 560
	// line 440
	// line 460
	goto L_0060
L_005e:
L_0060:
	v2 := r.UpdateCardHeightWithWarning(arg5)
	_ = v2
	// line 461
	return
	// line 456
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).refreshGridCardHeight
// Source: ui/app.go:463 (VA: 0x140a6ec20, Size: 192 bytes)
func (r *App) refreshGridCardHeight(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 463
	// line 464
	if r == nil {
		goto L_0090
	}
	// line 467
	// line 464
	// line 63
	if 1 != nil {
		goto L_004f
	}
	// line 464
	// line 46
	// line 70
	// line 468
L_004f:
	// line 469
	v1 := r.refreshGridCardHeightLocked(arg1, arg3, arg4, arg5)
	_ = v1
	// line 470
	return
L_0090:
	// line 465
	return
	return
	// line 463
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).refreshGridCardHeight.deferwrap1
// Source: ui/app.go:468 (VA: 0x140a92220, Size: 64 bytes)
func _App_refreshGridCardHeight_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 468
	// line 65
	// line 194
	// line 195
	// line 198
	// line 468
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).CodexController
// Source: ui/app.go:473 (VA: 0x140a6ece0, Size: 192 bytes)
func (r *App) CodexController(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 473
	// line 474
	// line 94
	// line 72
	if 1 >= nil {
		goto L_004e
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, 1, arg5)
	_ = v1
	// line 475
L_004e:
	// line 476
	return
	return
	// line 473
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).CodexController.deferwrap1
// Source: ui/app.go:475 (VA: 0x140a92260, Size: 64 bytes)
func _App_CodexController_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 475
	// line 120
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0029
	}
	// line 122
	var recv1 any
	v1 := recv1.rUnlockSlow(-1, arg2, arg3, arg4, arg5)
	_ = v1
L_0029:
	// line 475
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SetCodexController
// Source: ui/app.go:480 (VA: 0x140a6eda0, Size: 192 bytes)
func (r *App) SetCodexController(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 480
	// line 484
	// line 480
	// line 481
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 482
	// line 483
	goto L_0074
L_0074:
	// line 484
	return
	return
	// line 480
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SetCodexController.deferwrap1
// Source: ui/app.go:482 (VA: 0x140a922a0, Size: 64 bytes)
func _App_SetCodexController_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 482
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SetLivenessChecker
// Source: ui/app.go:487 (VA: 0x140a6ee60, Size: 192 bytes)
func (r *App) SetLivenessChecker(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 487
	// line 491
	// line 487
	// line 488
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 489
	// line 490
	goto L_0077
L_0077:
	// line 491
	return
	return
	// line 487
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SetLivenessChecker.deferwrap1
// Source: ui/app.go:489 (VA: 0x140a922e0, Size: 64 bytes)
func _App_SetLivenessChecker_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 489
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SetServerDiscoverer
// Source: ui/app.go:494 (VA: 0x140a6ef20, Size: 192 bytes)
func (r *App) SetServerDiscoverer(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 494
	// line 498
	// line 494
	// line 495
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 496
	// line 497
	goto L_0077
L_0077:
	// line 498
	return
	return
	// line 494
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SetServerDiscoverer.deferwrap1
// Source: ui/app.go:496 (VA: 0x140a92320, Size: 64 bytes)
func _App_SetServerDiscoverer_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 496
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SetLivenessInterval
// Source: ui/app.go:501 (VA: 0x140a6efe0, Size: 160 bytes)
func (r *App) SetLivenessInterval(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 501
	// line 505
	// line 501
	// line 502
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 503
	// line 504
	// line 505
	return
	return
	// line 501
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SetLivenessInterval.deferwrap1
// Source: ui/app.go:503 (VA: 0x140a92360, Size: 64 bytes)
func _App_SetLivenessInterval_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 503
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).CurrentTheme
// Source: ui/app.go:508 (VA: 0x140a6f080, Size: 224 bytes)
func (r *App) CurrentTheme(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 508
	// line 509
	// line 94
	// line 72
	if 1 >= nil {
		goto L_004b
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, 1, arg5)
	_ = v1
	// line 510
L_004b:
	// line 511
	return
	return
	// line 508
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).CurrentTheme.deferwrap1
// Source: ui/app.go:510 (VA: 0x140a923a0, Size: 64 bytes)
func _App_CurrentTheme_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 510
	// line 120
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0029
	}
	// line 122
	var recv1 any
	v1 := recv1.rUnlockSlow(-1, arg2, arg3, arg4, arg5)
	_ = v1
L_0029:
	// line 510
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).IsQuotaRefreshing
// Source: ui/app.go:516 (VA: 0x140a6f160, Size: 32 bytes)
func (r *App) IsQuotaRefreshing(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 516
	// line 19
	// line 516
	return
}

// Symbol: as-auto-switcher/ui.(*App).IsAnyAccountRefreshing
// Source: ui/app.go:520 (VA: 0x140a6f180, Size: 128 bytes)
func (r *App) IsAnyAccountRefreshing(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 520
	// line 521
	// line 522
	// line 114
	// line 526
	return
	// line 520
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).IsAnyAccountRefreshing.func1
// Source: ui/app.go:522 (VA: 0x140a923e0, Size: 32 bytes)
func _App_IsAnyAccountRefreshing_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 522
	// line 523
	// line 524
	return
}

// Symbol: as-auto-switcher/ui.(*App).SetTheme
// Source: ui/app.go:530 (VA: 0x140a6f200, Size: 2752 bytes)
func (r *App) SetTheme(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 530
	// line 570
	// line 531
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 532
	goto L_0081
L_0081:
	// line 541
	// line 533
	// line 534
	// line 535
	// line 536
	// line 537
	// line 536
	// line 537
	// line 538
	// line 539
	v2 := r.Unlock(1, arg1, arg5)
	_ = v2
	// line 541
	var recv3 any
	v3 := recv3.Add(1, arg1, arg5)
	_ = v3
	// line 542
	v4 := new(struct{})
	_ = v4
	goto L_01ea
L_01ea:
	// line 570
	// line 571
	// line 574
	// line 576
	// line 577
	// line 578
	// line 76
	v5 := canvas.Refresh(r)
	_ = v5
	// line 580
	// line 574
	// line 581
	// line 580
	// line 581
	// line 715
	// line 580
	// line 715
	// line 581
	// line 716
	// line 588
	// line 715
	// line 716
	var recv6 any
	v6 := recv6.updateVisuals()
	_ = v6
	// line 583
	// line 574
	// line 588
	// line 583
	// line 584
	// line 585
	// line 75
	v7 := canvas.Refresh(r)
	_ = v7
	// line 587
	// line 574
	// line 588
	// line 587
	// line 588
	// line 715
	// line 587
	// line 715
	// line 588
	// line 716
	// line 594
	// line 715
	// line 716
	var recv8 any
	v8 := recv8.updateVisuals()
	_ = v8
	// line 590
	// line 574
	// line 594
	// line 590
	// line 591
	var recv9 any
	v9 := recv9.Refresh()
	_ = v9
	// line 593
	// line 574
	// line 594
	// line 593
	// line 594
	// line 976
	// line 593
	// line 976
	// line 594
	// line 977
	// line 608
	// line 976
	// line 977
	var recv10 any
	v10 := recv10.updateVisuals()
	_ = v10
	// line 596
	// line 574
	// line 608
	// line 596
	// line 597
	// line 598
	// line 76
	v11 := canvas.Refresh(r)
	_ = v11
	// line 600
	// line 574
	// line 608
	// line 600
	// line 601
	// line 602
	// line 76
	v12 := canvas.Refresh(r)
	_ = v12
	// line 604
	// line 574
	// line 608
	// line 604
	// line 605
	// line 606
	// line 76
	v13 := canvas.Refresh(r)
	_ = v13
	// line 608
	// line 574
	// line 608
	v14 := r.syncUpdaterDividerColor()
	_ = v14
	// line 609
	// line 610
	var recv15 any
	v15 := recv15.ApplyTheme()
	_ = v15
	// line 612
	// line 107
	// line 613
	// line 107
	var recv16 any
	v16 := recv16.ApplyTheme()
	_ = v16
	// line 615
	// line 616
	v17 := arg1.SetTheme(arg2)
	_ = v17
	// line 618
	// line 619
	var recv18 any
	v18 := recv18.ApplyTheme()
	_ = v18
	// line 94
	// line 621
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0959
	}
	// line 74
	v19 := sync.runtime_SemacquireRWMutexR(r)
	_ = v19
	// line 622
L_0959:
	// line 623
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0988
	}
	// line 622
	// line 122
	v20 := r.rUnlockSlow(-1)
	_ = v20
	// line 94
	// line 624
L_0988:
	// line 625
	var recv21 any
	v21 := recv21.ApplyTheme()
	_ = v21
	// line 94
	// line 627
	// line 59
	if arg2 != 5 {
		goto L_09ed
	}
L_09ed:
	goto L_09fb
L_09fb:
	// line 129
	v22 := window.updateFramelessDarkModePlatform(1)
	_ = v22
	// line 629
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0a33
	}
	// line 74
	v23 := sync.runtime_SemacquireRWMutexR(r)
	_ = v23
	// line 630
L_0a33:
	// line 631
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0a67
	}
	// line 630
	// line 122
	v24 := r.rUnlockSlow(-1)
	_ = v24
	// line 634
	// line 633
L_0a67:
	// line 634
	v25 := r.forceRebuildCards(-1)
	_ = v25
	// line 636
	return
	// line 530
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SetTheme.func1
// Source: ui/app.go:542 (VA: 0x140a92400, Size: 832 bytes)
func _App_SetTheme_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 542
	// line 543
	// line 542
	// line 543
	// line 544
	// line 63
	if 1 != nil {
		goto L_00f7
	}
	// line 542
	// line 46
	// line 70
	// line 545
	// line 547
L_00f7:
	// line 545
	// line 547
	// line 548
	// line 558
	// line 560
	// line 561
	// line 562
	// line 558
	goto L_01ca
	// line 560
	// line 561
	// line 562
	// line 558
	// line 560
	// line 561
	// line 562
L_01ca:
	// line 558
	// line 559
	// line 560
	// line 561
	// line 562
	// line 563
	// line 564
	goto L_021e
L_021e:
	goto L_02d2
	// line 549
	// line 550
	// line 552
	// line 553
	// line 554
	// line 555
	// line 550
	goto L_02ad
	// line 552
	// line 553
	// line 554
	// line 555
L_02ad:
	// line 550
	// line 551
	// line 552
	// line 553
	// line 554
	// line 555
L_02d2:
	// line 567
	// line 568
	return
	return
	// line 542
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SetTheme.func1.deferwrap1
// Source: ui/app.go:543 (VA: 0x140a92780, Size: 64 bytes)
func _App_SetTheme_func1_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 543
	// line 156
	var recv1 any
	v1 := recv1.Add(-1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 543
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SetTheme.func1.deferwrap2
// Source: ui/app.go:545 (VA: 0x140a92740, Size: 64 bytes)
func _App_SetTheme_func1_deferwrap2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 545
	// line 65
	// line 194
	// line 195
	// line 198
	// line 545
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SetLanguage
// Source: ui/app.go:639 (VA: 0x140a6fcc0, Size: 960 bytes)
func (r *App) SetLanguage(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 639
	// line 640
	if arg2 != 2 {
		goto L_003f
	}
	if arg2 != 2 {
		goto L_003f
	}
L_003f:
	// line 644
	v1 := r.Lock(arg1, 2, arg3, arg4, arg5)
	_ = v1
	// line 645
	if 2 != nil {
		goto L_00b8
	}
	// line 649
L_00b8:
	goto L_00e7
L_00e7:
	// line 650
	// line 651
	// line 652
	// line 653
	// line 654
	// line 655
	// line 656
	v2 := r.Unlock(1, arg3, arg5)
	_ = v2
	// line 659
	v3 := i18n.SetCurrentLocale(arg1, 2, 1, arg3, arg5)
	_ = v3
	// line 660
	v4 := r.syncTrayLabels(1, arg3, arg5)
	_ = v4
	// line 661
	v5 := new(struct{})
	_ = v5
	v6 := i18n.Current(v5, 1, arg3, arg5)
	_ = v6
	// line 664
	goto L_0254
L_0254:
	v7 := fyne.Do(40, arg1, 2, v5, arg5)
	_ = v7
	// line 760
	v8 := r.Add(1, 2, v5, arg5)
	_ = v8
	// line 761
	v9 := new(struct{})
	_ = v9
	// line 653
	// line 654
	// line 761
	goto L_031a
L_031a:
	// line 782
	return
	// line 646
	v10 := r.Unlock(2)
	_ = v10
	// line 647
	return
	// line 639
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SetLanguage.func1
// Source: ui/app.go:664 (VA: 0x140a92ae0, Size: 2528 bytes)
func _App_SetLanguage_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 664
	// line 665
	// line 667
	v1 := new(struct{})
	_ = v1
	// line 668
	// line 667
	// line 668
	// line 670
	// line 671
	// line 666
	// line 667
	goto L_0103
L_0103:
	// line 666
	// line 675
	v2 := arg3.Refresh()
	_ = v2
	// line 677
	// line 739
	// line 678
	// line 739
	// line 677
	// line 678
	// line 679
	// line 75
	v3 := canvas.Refresh()
	_ = v3
	// line 681
	// line 739
	// line 699
	// line 739
	// line 681
	// line 682
	// line 111
	var recv4 any
	v4 := recv4.SetLanguage(306)
	_ = v4
	// line 683
	var recv5 any
	v5 := recv5.IsMaskAccounts(306)
	_ = v5
	if v5 == nil {
		goto L_0285
	}
	// line 684
	goto L_0989
L_0285:
	// line 690
	// line 94
	// line 72
	if 1 >= nil {
		goto L_02b3
	}
	// line 74
	v6 := sync.runtime_SemacquireRWMutexR()
	_ = v6
	// line 691
L_02b3:
	// line 692
	// line 94
	// line 120
	if -1 >= nil {
		goto L_02e9
	}
	// line 691
	// line 122
	var recv7 any
	v7 := recv7.rUnlockSlow(-1)
	_ = v7
	// line 693
L_02e9:
	var recv8 any
	v8 := recv8.renderCodexStatusLabel(-1)
	_ = v8
	// line 694
	// line 60
	v9 := fmt.Sprintf("Version: %s", 11, 1)
	_ = v9
	// line 695
	// line 60
	// line 695
	// line 60
	// line 695
	v10 := v9.SetText(1)
	_ = v10
	// line 698
	// line 739
	// line 699
	// line 739
	// line 698
	// line 699
	// line 195
	// line 197
	var recv11 any
	v11 := recv11.Refresh()
	_ = v11
	// line 701
	// line 739
	// line 702
	// line 739
	// line 701
	// line 702
	// line 195
	// line 197
	var recv12 any
	v12 := recv12.Refresh()
	_ = v12
	// line 704
	// line 739
	// line 705
	// line 739
	// line 704
	// line 705
	// line 195
	// line 197
	var recv13 any
	v13 := recv13.Refresh()
	_ = v13
	// line 710
	// line 739
	// line 708
	// line 739
	// line 707
	// line 708
	var recv14 any
	v14 := recv14.SetText()
	_ = v14
	// line 710
	var recv15 any
	v15 := recv15.refreshUpdaterHeaderLayout()
	_ = v15
	// line 711
	// line 712
	var recv16 any
	v16 := recv16.SetText()
	_ = v16
	// line 714
	var recv17 any
	v17 := recv17.refreshAntigravityToolbarLayout()
	_ = v17
	// line 715
	// line 716
	var recv18 any
	v18 := recv18.SetText()
	_ = v18
	// line 718
	// line 719
	var recv19 any
	v19 := recv19.Refresh()
	_ = v19
	// line 721
	// line 722
	var recv20 any
	v20 := recv20.RefreshToolbarLayout()
	_ = v20
	// line 724
	// line 725
	// line 94
	// line 72
	if 1 >= nil {
		goto L_05e1
	}
	// line 74
	v21 := sync.runtime_SemacquireRWMutexR()
	_ = v21
	// line 726
L_05e1:
	// line 727
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0615
	}
	// line 122
	var recv22 any
	v22 := recv22.rUnlockSlow(-1)
	_ = v22
	// line 733
	// line 728
L_0615:
	goto L_06f2
	// line 729
	v23 := fmt.Sprintf(2)
	_ = v23
	v24 := v23.SetText(2)
	_ = v24
	goto L_073a
	// line 728
L_06f2:
	// line 730
	if v23 == nil {
		goto L_0718
	}
	// line 731
	var recv25 any
	v25 := recv25.SetText(2)
	_ = v25
	goto L_073a
L_0718:
	// line 733
	var recv26 any
	v26 := recv26.SetText(2)
	_ = v26
L_073a:
	// line 736
	var recv27 any
	v27 := recv27.refreshFooterLayout(2)
	_ = v27
	// line 737
	// line 739
	goto L_0794
	// line 749
	// line 739
L_0794:
	// line 742
	// line 743
	// line 749
	// line 205
	// line 749
	// line 743
	// line 204
	goto L_08c2
L_07f5:
	// line 747
	var recv28 any
	v28 := recv28.refreshAccountCardsLanguage(2)
	_ = v28
	// line 748
	// line 749
	var recv29 any
	v29 := recv29.SetLanguage()
	_ = v29
	// line 94
	// line 751
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0854
	}
	// line 74
	v30 := sync.runtime_SemacquireRWMutexR()
	_ = v30
	// line 752
L_0854:
	// line 753
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0881
	}
	// line 752
	// line 122
	var recv31 any
	v31 := recv31.rUnlockSlow(-1)
	_ = v31
	// line 754
L_0881:
	// line 755
	var recv32 any
	v32 := recv32.SetLanguage(306)
	_ = v32
	// line 757
	return
	// line 747
	goto L_07f5
L_08bb:
	// line 204
L_08c2:
	// line 205
	// line 204
	// line 205
	// line 747
	// line 749
	// line 205
	// line 749
	// line 206
	// line 204
	// line 205
	goto L_08bb
	// line 206
	var recv33 any
	v33 := recv33.updateSelected(2)
	_ = v33
	// line 747
	// line 749
	// line 205
	// line 749
	// line 206
	// line 204
	// line 206
	goto L_08bb
L_0986:
	// line 684
L_0989:
	// line 685
	// line 684
	// line 686
	var recv34 any
	v34 := recv34.SetMasked(1, 2)
	_ = v34
	// line 94
	// line 684
	// line 686
	goto L_0986
	// line 664
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SetLanguage.func2
// Source: ui/app.go:761 (VA: 0x140a927c0, Size: 672 bytes)
func _App_SetLanguage_func2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 761
	// line 762
	// line 761
	// line 762
	// line 763
	// line 63
	if 1 != nil {
		goto L_00f5
	}
	// line 761
	// line 46
	// line 70
	// line 764
	// line 766
L_00f5:
	// line 764
	// line 766
	// line 767
	// line 777
	// line 778
	// line 777
	goto L_0182
	// line 778
	// line 777
	// line 778
L_0182:
	// line 777
	// line 778
	goto L_023f
	// line 768
	// line 769
	// line 771
	// line 772
	// line 773
	// line 774
	// line 769
	goto L_021a
	// line 771
	// line 772
	// line 773
	// line 774
L_021a:
	// line 769
	// line 770
	// line 771
	// line 772
	// line 773
	// line 774
L_023f:
	// line 780
	// line 781
	return
	return
	// line 761
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SetLanguage.func2.deferwrap1
// Source: ui/app.go:762 (VA: 0x140a92aa0, Size: 64 bytes)
func _App_SetLanguage_func2_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 762
	// line 156
	var recv1 any
	v1 := recv1.Add(-1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 762
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SetLanguage.func2.deferwrap2
// Source: ui/app.go:764 (VA: 0x140a92a60, Size: 64 bytes)
func _App_SetLanguage_func2_deferwrap2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 764
	// line 65
	// line 194
	// line 195
	// line 198
	// line 764
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).refreshAccountCardsLanguage
// Source: ui/app.go:784 (VA: 0x140a70080, Size: 608 bytes)
func (r *App) refreshAccountCardsLanguage(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 784
	// line 72
	// line 785
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0047
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v1
	// line 786
L_0047:
	goto L_0095
L_0095:
	// line 787
	// line 788
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0104
	}
	// line 787
	// line 122
	v2 := r.rUnlockSlow(-1)
	_ = v2
	// line 790
L_0104:
	// line 791
	goto L_0160
L_0155:
L_0160:
	if 0 >= nil {
		goto L_023d
	}
	// line 792
	// line 791
	// line 793
	var recv3 any
	v3 := recv3.UpdateLanguage()
	_ = v3
	// line 794
	// line 795
	goto L_01e0
L_01e0:
	// line 796
	goto L_01fd
L_01fd:
	// line 797
	// line 790
	// line 793
	// line 791
	goto L_0155
L_023d:
	// line 803
	return
	// line 784
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).CurrentLocale
// Source: ui/app.go:806 (VA: 0x140a702e0, Size: 224 bytes)
func (r *App) CurrentLocale(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 806
	// line 807
	// line 94
	// line 72
	if 1 >= nil {
		goto L_004b
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, 1, arg5)
	_ = v1
	// line 808
L_004b:
	// line 809
	return
	return
	// line 806
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).CurrentLocale.deferwrap1
// Source: ui/app.go:808 (VA: 0x140a934c0, Size: 64 bytes)
func _App_CurrentLocale_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 808
	// line 120
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0029
	}
	// line 122
	var recv1 any
	v1 := recv1.rUnlockSlow(-1, arg2, arg3, arg4, arg5)
	_ = v1
L_0029:
	// line 808
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SyncVisualScaleAndTextures
// Source: ui/app.go:816 (VA: 0x140a703c0, Size: 2144 bytes)
func (r *App) SyncVisualScaleAndTextures(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 816
	// line 72
	// line 817
	// line 94
	// line 72
	if 1 >= nil {
		goto L_004d
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, 1, arg5)
	_ = v1
	// line 818
L_004d:
	// line 819
	// line 820
	// line 94
	// line 120
	if -1 >= nil {
		goto L_00a5
	}
	// line 122
	v2 := r.rUnlockSlow(-1, arg5)
	_ = v2
	// line 823
	// line 827
	// line 882
L_00a5:
	// line 823
	// line 824
	// line 827
	// line 830
	// line 831
	// line 832
	// line 76
	v3 := canvas.Refresh(r, arg5)
	_ = v3
	// line 834
	// line 827
	// line 835
	// line 834
	// line 835
	// line 715
	// line 834
	// line 715
	// line 835
	// line 716
	// line 842
	// line 715
	// line 716
	v4 := arg5.updateVisuals()
	_ = v4
	// line 837
	// line 827
	// line 842
	// line 837
	// line 838
	// line 839
	// line 75
	v5 := canvas.Refresh(r, arg5)
	_ = v5
	// line 841
	// line 827
	// line 842
	// line 841
	// line 842
	// line 715
	// line 841
	// line 715
	// line 842
	// line 716
	// line 848
	// line 715
	// line 716
	v6 := arg5.updateVisuals()
	_ = v6
	// line 844
	// line 827
	// line 848
	// line 844
	// line 845
	v7 := arg5.Refresh()
	_ = v7
	// line 847
	// line 827
	// line 848
	// line 847
	// line 848
	// line 976
	// line 847
	// line 976
	// line 848
	// line 977
	// line 862
	// line 976
	// line 977
	v8 := arg5.updateVisuals()
	_ = v8
	// line 850
	// line 827
	// line 862
	// line 850
	// line 851
	// line 852
	// line 76
	v9 := canvas.Refresh(r, arg5)
	_ = v9
	// line 854
	// line 827
	// line 862
	// line 854
	// line 855
	// line 856
	// line 76
	v10 := canvas.Refresh(r, arg5)
	_ = v10
	// line 858
	// line 827
	// line 862
	// line 858
	// line 859
	// line 860
	// line 76
	v11 := canvas.Refresh(r, arg5)
	_ = v11
	// line 862
	// line 827
	// line 862
	v12 := r.syncUpdaterDividerColor(arg5)
	_ = v12
	// line 863
	// line 864
	v13 := arg5.ApplyTheme()
	_ = v13
	// line 866
	// line 867
	v14 := arg5.SetTheme()
	_ = v14
	// line 869
	// line 870
	v15 := arg5.ApplyTheme()
	_ = v15
	// line 94
	// line 872
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0760
	}
	// line 74
	v16 := sync.runtime_SemacquireRWMutexR(r, arg5)
	_ = v16
	// line 873
L_0760:
	// line 874
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0792
	}
	// line 873
	// line 122
	v17 := r.rUnlockSlow(-1, arg5)
	_ = v17
	// line 883
	// line 875
L_0792:
	// line 876
	v18 := arg5.ApplyTheme()
	_ = v18
	// line 883
	// line 878
	// line 59
	goto L_0801
L_0801:
	// line 129
	v19 := window.updateFramelessDarkModePlatform(1, arg5)
	_ = v19
	// line 882
	// line 883
	v20 := r.forceRebuildCards(1, arg5)
	_ = v20
	// line 885
	return
	// line 816
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).Init
// Source: ui/app.go:888 (VA: 0x140a70c20, Size: 1536 bytes)
func (r *App) Init(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 888
	// line 900
	// line 889
	// line 890
	// line 892
	v1 := newMainWindow(r, arg5)
	_ = v1
	// line 893
	// line 896
	// line 897
	// line 899
	v2 := r.setupLayout(arg5)
	_ = v2
	// line 900
	// line 901
	goto L_01b7
L_01b7:
	// line 906
	v3 := r.wireCodexCallbacks(16, arg5)
	_ = v3
	// line 907
	v4 := r.RefreshCodexCards(arg5)
	_ = v4
	// line 909
	// line 910
	v5 := i18n.Current(v4, r, arg5)
	_ = v5
	v6 := arg5.SetText()
	_ = v6
	// line 912
	// line 22
	// line 114
	v7 := window.setAlwaysOnTopPlatform("⚡ AS Auto Switcher", 20, arg5)
	_ = v7
	// line 915
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0281
	}
	// line 74
	v8 := sync.runtime_SemacquireRWMutexR(r, arg5)
	_ = v8
	// line 916
L_0281:
	// line 917
	// line 94
	// line 120
	if -1 >= nil {
		goto L_02c0
	}
	// line 122
	v9 := r.rUnlockSlow(-1, arg5)
	_ = v9
	// line 948
	// line 918
L_02c0:
	// line 919
	v10 := context.WithCancel(r, arg5)
	_ = v10
	// line 920
	v11 := r.Lock(arg5)
	_ = v11
	// line 921
	goto L_0345
L_0345:
	// line 922
	v12 := r.Unlock(arg5)
	_ = v12
	// line 924
	// line 925
	var recv13 any
	v13 := recv13.SetQuotaRefresh(16, 1, arg5)
	_ = v13
	// line 927
	v14 := v10.Start(arg5)
	_ = v14
	// line 929
	// line 659
	// line 930
	goto L_0468
L_0468:
	// line 948
	// line 949
	goto L_04d2
L_04d2:
	var recv15 any
	v15 := recv15.SetUpdateCallback(16, arg5)
	_ = v15
	// line 972
	v16 := r.Start(arg5)
	_ = v16
	// line 976
	v17 := context.WithCancel(v16, r, arg5)
	_ = v17
	// line 977
	v18 := r.Lock(arg5)
	_ = v18
	// line 978
	goto L_0585
L_0585:
	// line 979
	v19 := r.Unlock(arg5)
	_ = v19
	// line 980
	v20 := r.startLivenessWatcher(v17, arg5)
	_ = v20
	// line 982
	// line 21
	v21 := r.requestSessionSyncWithCapture(arg5)
	_ = v21
	// line 983
	return
	// line 888
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).Init.func1
// Source: ui/app.go:901 (VA: 0x140a93980, Size: 64 bytes)
func _App_Init_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 901
	// line 902
	v1 := arg1.RequestClose(arg2, arg3, arg4, arg5)
	_ = v1
	// line 903
	return
	// line 901
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).Init.func2
// Source: ui/app.go:930 (VA: 0x140a93720, Size: 512 bytes)
func _App_Init_func2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 930
	// line 931
	goto L_0096
L_0046:
	// line 939
	v1 := fyne.Do(arg3, arg4, arg5)
	_ = v1
	// line 933
L_0096:
	// line 935
	// line 932
	// line 933
	// line 935
	// line 932
	// line 935
	// line 932
	// line 936
	// line 939
	v2 := new(struct{})
	_ = v2
	goto L_0046
	// line 937
	return
	// line 934
	return
	// line 930
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).Init.func2.1
// Source: ui/app.go:939 (VA: 0x140a93920, Size: 96 bytes)
func _App_Init_func2_1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 939
	// line 940
	v1 := arg1.handleAutomationStatus(arg2, arg3, arg4, arg5)
	_ = v1
	// line 941
	return
	// line 939
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).Init.func3
// Source: ui/app.go:949 (VA: 0x140a93500, Size: 320 bytes)
func _App_Init_func3(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 949
	// line 72
	// line 949
	// line 951
	// line 94
	// line 72
	if 1 >= nil {
		goto L_005b
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(arg0, arg3, 1, arg5)
	_ = v1
	// line 955
	// line 952
	// line 955
L_005b:
	// line 952
	// line 953
	// line 94
	// line 120
	if -1 >= nil {
		goto L_00a0
	}
	// line 952
	// line 122
	var recv2 any
	v2 := recv2.rUnlockSlow(-1, arg2, arg3)
	_ = v2
	// line 955
	// line 959
	// line 955
	// line 954
L_00a0:
	// line 955
	v3 := arg0.OnTelemetryUpdate(arg1, arg2, -1)
	_ = v3
	// line 959
	goto L_00f3
L_00f3:
	v4 := fyne.Do(16, arg2, -1)
	_ = v4
	// line 971
	return
	// line 949
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).Init.func3.1
// Source: ui/app.go:959 (VA: 0x140a93640, Size: 224 bytes)
func _App_Init_func3_1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 959
	// line 960
	v1 := arg1.Lock(arg2, arg3, arg4, arg5)
	_ = v1
	// line 961
	v2 := time.Now(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 962
	v3 := arg2.Unlock(arg3, arg4, arg5)
	_ = v3
	// line 964
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0090
	}
	// line 74
	v4 := sync.runtime_SemacquireRWMutexR(arg3, arg4, arg5)
	_ = v4
	// line 965
L_0090:
	// line 966
	// line 94
	// line 120
	if -1 >= nil {
		goto L_00c0
	}
	// line 965
	// line 122
	var recv5 any
	v5 := recv5.rUnlockSlow(-1, arg3, arg4, arg5)
	_ = v5
	// line 968
	// line 967
L_00c0:
	// line 968
	var recv6 any
	v6 := recv6.updateUI(-1, arg3, arg4, arg5)
	_ = v6
	// line 970
	return
	// line 959
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).Close
// Source: ui/app.go:986 (VA: 0x140a71220, Size: 1504 bytes)
func (r *App) Close(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 986
	// line 987
	// line 29
	// line 987
	if 1 == nil {
		goto L_03c8
	}
	// line 990
	// line 55
	// line 124
	v1 := window.uninstallFramelessSubclassPlatform(arg1, r, arg3, arg4, arg5)
	_ = v1
	// line 991
	v2 := r.closeTray(arg3, arg4, arg5)
	_ = v2
	// line 1107
	// line 992
	// line 1107
	// line 1108
	v3 := arg3.HideFor(arg4, arg5)
	_ = v3
	// line 993
	// line 996
	// line 993
	goto L_00c1
	// line 994
	v4 := shared.UnbindTooltipLayer(arg3, arg4, arg5)
	_ = v4
	// line 996
L_00c1:
	// line 997
	v5 := arg3.Stop(arg4, arg5)
	_ = v5
	// line 999
	// line 1000
	v6 := arg3.SetEnabled(arg4, arg5)
	_ = v6
	// line 1002
	// line 1003
	// line 1005
	// line 1006
	v7 := arg3.Close(arg4, arg5)
	_ = v7
	// line 1008
	// line 1009
	v8 := arg3.Close(arg4, arg5)
	_ = v8
	// line 46
	// line 1011
	// line 46
	// line 987
	// line 63
	// line 70
	// line 198
	// line 1013
	// line 1012
	// line 1013
	// line 1014
	// line 1017
	// line 198
	// line 194
	// line 1016
	// line 65
	// line 194
	// line 195
	// line 198
	// line 1017
	// line 1020
	// line 1017
	// line 1018
	var recv9 any
	v9 := recv9.Stop(-1, arg3, arg5)
	_ = v9
	// line 1020
	v10 := v9.Wait(arg3, arg5)
	_ = v10
	// line 1021
	// line 1022
	// line 97
	// line 22
	// line 1024
	v11 := r.Lock(arg3, arg5)
	_ = v11
	// line 1025
	// line 1026
	// line 1028
	// line 1029
	// line 1030
	// line 1031
	// line 1032
	goto L_02bf
L_02bf:
	// line 1034
	// line 1035
	// line 1036
	goto L_0308
L_0308:
	// line 1038
	// line 1039
	// line 1040
	// line 1041
	// line 1042
	v12 := r.Unlock(arg3, arg5)
	_ = v12
	// line 1044
	// line 1045
	v13 := arg3.Stop(arg5)
	_ = v13
	// line 1047
	// line 1048
	v14 := arg3.Stop(arg5)
	_ = v14
	// line 1050
	// line 1051
	v15 := arg3.Stop(arg5)
	_ = v15
	// line 1053
	// line 1054
	// line 86
	// line 89
	v16 := time.stopTimer(arg3, arg5)
	_ = v16
	// line 1056
	v17 := r.stopUpdater(arg3, arg5)
	_ = v17
	// line 1059
	v18 := time.Now(v17, arg3, arg5)
	_ = v18
	v19 := v18.Add(500000000, arg5)
	_ = v19
	// line 1060
	goto L_03e0
L_03c8:
	// line 988
	return
	// line 1067
	v20 := time.Sleep(10000000, 500000000, arg5)
	_ = v20
L_03e0:
	// line 1060
	v21 := time.Now(v20, 500000000, arg5)
	_ = v21
	v22 := v21.Before(v19)
	_ = v22
	if v22 == nil {
		goto L_047c
	}
	// line 1061
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0432
	}
	// line 74
	v23 := sync.runtime_SemacquireRWMutexR(r, v19)
	_ = v23
	// line 1062
L_0432:
	goto L_0446
L_0446:
	// line 1063
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0472
	}
	// line 1062
	// line 122
	v24 := r.rUnlockSlow(-1, v19)
	_ = v24
	// line 1070
	// line 1062
L_0472:
	// line 1064
	goto L_0484
L_047c:
	// line 1070
L_0484:
	v25 := r.Wait(v19)
	_ = v25
	// line 1071
	// line 46
	// line 63
	// line 46
	// line 70
	// line 194
	// line 198
	// line 1072
	// line 65
	// line 194
	// line 195
	// line 198
	// line 94
	// line 1074
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0523
	}
	// line 74
	v26 := sync.runtime_SemacquireRWMutexR(1, v19, -1)
	_ = v26
	// line 1075
L_0523:
	// line 1076
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0566
	}
	// line 122
	v27 := r.rUnlockSlow(-1, v19)
	_ = v27
	// line 1081
	// line 1077
	// line 1080
L_0566:
	// line 1077
	// line 1078
	v28 := v19.Close(-1)
	_ = v28
	// line 1081
	// line 1080
	// line 1081
	// line 1083
	return
	// line 87
	// line 986
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).IsWindowMinimized
// Source: ui/app.go:1087 (VA: 0x140a71800, Size: 32 bytes)
func (r *App) IsWindowMinimized(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 1087
	if r == nil {
		goto L_0011
	}
	// line 19
	// line 1090
	return
L_0011:
	// line 1088
	return
}

// Symbol: as-auto-switcher/ui.(*App).MinimizeWindow
// Source: ui/app.go:1094 (VA: 0x140a71820, Size: 192 bytes)
func (r *App) MinimizeWindow(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1094
	// line 1095
	if r == nil {
		goto L_003f
	}
	// line 19
	// line 1095
	// line 1098
	// line 22
	// line 1099
	// line 1100
	// line 359
	goto L_006b
L_003f:
	// line 1096
	return
L_0045:
	// line 1107
	// line 1102
	// line 1107
	// line 1108
	v1 := arg3.HideFor(arg4, arg5)
	_ = v1
	// line 1103
	// line 64
	// line 134
	v2 := window.minimizePlatform(v1, arg3, arg4, arg5)
	_ = v2
	// line 1104
	return
L_006b:
	// line 360
	// line 147
	// line 363
	// line 367
	goto L_0096
	// line 1095
	// line 157
	// line 1107
L_0096:
	// line 367
	goto L_0045
	// line 1094
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).queryCaptionZone
// Source: ui/app.go:1112 (VA: 0x140a718e0, Size: 352 bytes)
func (r *App) queryCaptionZone(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1112
	// line 1113
	// line 1114
	if r == nil {
		goto L_010f
	}
	// line 58
	// line 1117
	// line 1118
	// line 1120
	goto L_008f
	// line 1114
	// line 1120
	// line 1113
	// line 1120
L_008f:
	// line 1121
	// line 1113
	// line 1121
	goto L_00d4
	// line 1113
L_00d4:
	// line 1123
	return
L_010f:
	// line 1115
	return
	// line 1112
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).handleWindowSizingChange
// Source: ui/app.go:1126 (VA: 0x140a71a40, Size: 256 bytes)
func (r *App) handleWindowSizingChange(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1126
	// line 1127
	if r == nil {
		goto L_0033
	}
	// line 19
	// line 1127
	// line 1130
	// line 1131
	// line 359
	goto L_008e
L_0033:
	// line 1128
	return
L_0039:
	// line 1127
	// line 1133
	if arg1 == nil {
		goto L_0088
	}
	// line 1127
	// line 1134
	goto L_007f
L_007f:
	v1 := fyne.Do(16, r, arg3, arg4, arg5)
	_ = v1
L_0088:
	// line 1140
	return
L_008e:
	// line 360
	// line 147
	// line 363
	// line 365
	// line 367
	// line 362
	goto L_00c6
	// line 1127
	// line 157
	// line 1134
L_00c6:
	// line 367
	goto L_0039
	// line 1126
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).handleWindowSizingChange.func1
// Source: ui/app.go:1134 (VA: 0x140a939c0, Size: 64 bytes)
func _App_handleWindowSizingChange_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1134
	// line 1135
	// line 19
	// line 1135
	// line 1107
	// line 1136
	// line 1107
	// line 1108
	v1 := arg3.HideFor(arg5)
	_ = v1
	// line 1138
	return
	// line 1134
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).handleWindowMinimizedChange
// Source: ui/app.go:1142 (VA: 0x140a71b40, Size: 256 bytes)
func (r *App) handleWindowMinimizedChange(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1142
	// line 1143
	if r == nil {
		goto L_003d
	}
	// line 19
	// line 1143
	// line 22
	// line 1146
	// line 22
	// line 1147
	// line 1148
	// line 359
	goto L_009c
L_003d:
	// line 1144
	return
L_0043:
	// line 1143
	// line 1150
	if arg1 == nil {
		goto L_0096
	}
	// line 1143
	// line 1151
	goto L_008d
L_008d:
	v1 := fyne.Do(16, r, arg3, arg4, arg5)
	_ = v1
L_0096:
	// line 1157
	return
L_009c:
	// line 360
	// line 147
	// line 363
	// line 365
	// line 367
	// line 362
	goto L_00d4
	// line 1143
	// line 157
	// line 1151
L_00d4:
	// line 367
	goto L_0043
	// line 1142
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).handleWindowMinimizedChange.func1
// Source: ui/app.go:1151 (VA: 0x140a93a00, Size: 64 bytes)
func _App_handleWindowMinimizedChange_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1151
	// line 1152
	// line 19
	// line 1152
	// line 1107
	// line 1153
	// line 1107
	// line 1108
	v1 := arg3.HideFor(arg5)
	_ = v1
	// line 1155
	return
	// line 1151
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).handleWindowFocusChange
// Source: ui/app.go:1159 (VA: 0x140a71c40, Size: 256 bytes)
func (r *App) handleWindowFocusChange(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1159
	// line 1160
	if r == nil {
		goto L_0033
	}
	// line 19
	// line 1160
	// line 1163
	// line 1164
	// line 359
	goto L_008e
L_0033:
	// line 1161
	return
L_0039:
	// line 1160
	// line 1166
	if arg1 != nil {
		goto L_0088
	}
	// line 1160
	// line 1167
	goto L_007f
L_007f:
	v1 := fyne.Do(16, r, arg3, arg4, arg5)
	_ = v1
L_0088:
	// line 1173
	return
L_008e:
	// line 360
	// line 147
	// line 363
	// line 365
	// line 367
	// line 362
	goto L_00c6
	// line 1160
	// line 157
	// line 1167
L_00c6:
	// line 367
	goto L_0039
	// line 1159
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).handleWindowFocusChange.func1
// Source: ui/app.go:1167 (VA: 0x140a93a40, Size: 64 bytes)
func _App_handleWindowFocusChange_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1167
	// line 1168
	// line 19
	// line 1168
	// line 1107
	// line 1169
	// line 1107
	// line 1108
	v1 := arg3.HideFor(arg5)
	_ = v1
	// line 1171
	return
	// line 1167
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).handleWindowMaximizeChange
// Source: ui/app.go:1175 (VA: 0x140a71d40, Size: 160 bytes)
func (r *App) handleWindowMaximizeChange(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1175
	// line 1176
	if r == nil {
		goto L_006e
	}
	// line 19
	// line 1176
	// line 1179
	goto L_005f
L_005f:
	v1 := fyne.Do(16, r, arg3, arg4, arg5)
	_ = v1
	// line 1187
	return
L_006e:
	// line 1177
	return
	// line 1175
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).handleWindowMaximizeChange.func1
// Source: ui/app.go:1179 (VA: 0x140a93a80, Size: 96 bytes)
func _App_handleWindowMaximizeChange_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1179
	// line 1180
	// line 19
	// line 1180
	// line 1183
	// line 1184
	v1 := arg1.Refresh(arg3, arg4, arg5)
	_ = v1
	// line 1186
	return
	// line 1181
	return
	// line 1179
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).handleWindowCaptureCancel
// Source: ui/app.go:1189 (VA: 0x140a71de0, Size: 160 bytes)
func (r *App) handleWindowCaptureCancel(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1189
	// line 1190
	if r == nil {
		goto L_006e
	}
	// line 19
	// line 1190
	// line 1193
	goto L_005f
L_005f:
	v1 := fyne.Do(16, r, arg3, arg4, arg5)
	_ = v1
	// line 1198
	return
L_006e:
	// line 1191
	return
	// line 1189
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).handleWindowCaptureCancel.func1
// Source: ui/app.go:1193 (VA: 0x140a93ae0, Size: 64 bytes)
func _App_handleWindowCaptureCancel_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1193
	// line 1194
	// line 19
	// line 1194
	// line 1107
	// line 1195
	// line 1107
	// line 1108
	v1 := arg3.HideFor(arg5)
	_ = v1
	// line 1197
	return
	// line 1193
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).QuitApp
// Source: ui/app.go:1201 (VA: 0x140a71e80, Size: 96 bytes)
func (r *App) QuitApp(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1201
	// line 1202
	if r == nil {
		goto L_003b
	}
	// line 1205
	v1 := r.Close(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 1206
	// line 1207
	// line 1209
	return
L_003b:
	// line 1203
	return
	// line 1201
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).startLivenessWatcher
// Source: ui/app.go:1211 (VA: 0x140a71ee0, Size: 288 bytes)
func (r *App) startLivenessWatcher(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1211
	// line 72
	// line 1212
	// line 94
	// line 72
	if 1 >= nil {
		goto L_004d
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v1
	// line 1213
	// line 1219
L_004d:
	// line 1213
	// line 1214
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0071
	}
	// line 122
	v2 := r.rUnlockSlow(-1, arg2, arg3, arg5)
	_ = v2
L_0071:
	// line 1219
	// line 1215
	// line 1219
	goto L_00da
L_00da:
	// line 1215
	return
	// line 1211
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).startLivenessWatcher.func1
// Source: ui/app.go:1219 (VA: 0x140a93b20, Size: 288 bytes)
func _App_startLivenessWatcher_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1219
	// line 1220
	v1 := time.NewTicker(arg1, arg3, arg4, arg5)
	_ = v1
	// line 1221
	// line 1223
	goto L_008c
	// line 1228
	v2 := _App_startLivenessWatcher_func1_deferwrap1.checkLivenessTick(arg3, arg4, arg5)
	_ = v2
L_008c:
	// line 1225
	// line 1227
	// line 1224
	// line 1225
	// line 1227
	// line 1224
	// line 1227
	// line 1226
	return
	return
	// line 1219
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).startLivenessWatcher.func1.deferwrap1
// Source: ui/app.go:1221 (VA: 0x140a93c40, Size: 64 bytes)
func _App_startLivenessWatcher_func1_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1221
	// line 54
	// line 60
	v1 := time.stopTimer(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 1221
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SetCodexLivenessChecker
// Source: ui/app.go:1235 (VA: 0x140a72000, Size: 224 bytes)
func (r *App) SetCodexLivenessChecker(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1235
	// line 1240
	// line 1235
	// line 1236
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 1237
	// line 1238
	goto L_0077
L_0077:
	// line 1239
	// line 1240
	return
	return
	// line 1235
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SetCodexLivenessChecker.deferwrap1
// Source: ui/app.go:1237 (VA: 0x140a93c80, Size: 64 bytes)
func _App_SetCodexLivenessChecker_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1237
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).defaultCodexLivenessCheck
// Source: ui/app.go:1242 (VA: 0x140a720e0, Size: 320 bytes)
func (r *App) defaultCodexLivenessCheck(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1242
	// line 1243
	// line 94
	// line 72
	if 1 >= nil {
		goto L_004a
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v1
	// line 1244
L_004a:
	// line 1245
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0082
	}
	// line 122
	v2 := r.rUnlockSlow(-1, arg3, arg5)
	_ = v2
	// line 1246
	// line 1251
L_0082:
	// line 1246
	// line 1249
	v3 := context.WithTimeout(v2, 1500000000, arg3, arg5)
	_ = v3
	// line 1250
	// line 1251
	// line 1252
	// line 1251
	// line 1252
	goto L_00d3
L_00d3:
	return
	// line 1247
	return
	return
	// line 1242
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).checkCodexLivenessTick
// Source: ui/app.go:1255 (VA: 0x140a72220, Size: 384 bytes)
func (r *App) checkCodexLivenessTick(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1255
	// line 1256
	if r == nil {
		goto L_015c
	}
	// line 19
	// line 1256
	// line 1259
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0051
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, 1, arg5)
	_ = v1
	// line 1260
L_0051:
	// line 1261
	// line 1263
	// line 1262
	// line 94
	// line 120
	if -1 >= nil {
		goto L_00a2
	}
	// line 1260
	// line 122
	v2 := r.rUnlockSlow(-1, arg3, arg5)
	_ = v2
	// line 1273
	// line 1269
	// line 1265
	// line 1262
L_00a2:
	// line 1265
	// line 1268
	// line 1262
	// line 1269
	// line 1270
	return
	// line 1273
	v3 := r.Lock(arg3, arg5)
	_ = v3
	// line 19
	// line 1274
	// line 1278
	// line 1279
	// line 1280
	v4 := r.Unlock(arg3, arg5)
	_ = v4
	// line 1282
	goto L_0139
L_0139:
	v5 := fyne.Do(16, r, arg3, arg5)
	_ = v5
	// line 1291
	return
	// line 1275
	v6 := v5.Unlock(r, arg3, arg5)
	_ = v6
	// line 1276
	return
	// line 1266
	return
L_015c:
	// line 1257
	return
	// line 1255
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).checkCodexLivenessTick.func1
// Source: ui/app.go:1282 (VA: 0x140a93cc0, Size: 160 bytes)
func _App_checkCodexLivenessTick_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1282
	// line 1283
	// line 19
	// line 1283
	// line 1282
	// line 1286
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0044
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(arg3, arg4, arg5)
	_ = v1
	// line 1287
L_0044:
	// line 1288
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0071
	}
	// line 1287
	// line 122
	var recv2 any
	v2 := recv2.rUnlockSlow(-1, arg3, arg4, arg5)
	_ = v2
	// line 1289
L_0071:
	var recv3 any
	v3 := recv3.renderCodexStatusLabel(-1, arg3, arg4, arg5)
	_ = v3
	// line 1290
	return
	// line 1284
	return
	// line 1282
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).renderCodexStatusLabel
// Source: ui/app.go:1293 (VA: 0x140a723a0, Size: 320 bytes)
func (r *App) renderCodexStatusLabel(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1293
	// line 1294
	if r == nil {
		goto L_010e
	}
	// line 1297
	v1 := i18n.Current(r, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 1294
	// line 1298
	if arg1 == nil {
		goto L_00a9
	}
	// line 1299
	// line 1300
	v2 := arg3.SetText(arg4, arg5)
	_ = v2
	goto L_00f8
	// line 1302
	var recv3 any
	v3 := recv3.SetText("Codex: Active", 13, arg3, arg4, arg5)
	_ = v3
	goto L_00f8
L_00a9:
	// line 1304
	// line 1305
	v4 := arg3.SetText(arg4, arg5)
	_ = v4
	goto L_00f8
	// line 1307
	v5 := arg3.SetText(arg4, arg5)
	_ = v5
L_00f8:
	// line 1309
	v6 := r.refreshFooterLayout(arg3, arg4, arg5)
	_ = v6
	// line 1310
	return
L_010e:
	// line 1295
	return
	// line 1293
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).checkCLILivenessTick
// Source: ui/app.go:1312 (VA: 0x140a724e0, Size: 608 bytes)
func (r *App) checkCLILivenessTick(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1312
	// line 1313
	if r == nil {
		goto L_023e
	}
	// line 19
	// line 1313
	// line 1316
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0051
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v1
	// line 1318
L_0051:
	// line 1319
	// line 1320
	// line 1317
	// line 94
	// line 120
	if -1 < nil {
		goto L_007b
	}
	// line 1317
	// line 120
	goto L_00a0
L_007b:
	// line 1318
	// line 1317
	// line 122
	v2 := r.rUnlockSlow(-1, arg3, arg5)
	_ = v2
	// line 1317
	// line 1330
	// line 1322
L_00a0:
	goto L_00c0
	// line 80
	// line 1298
	// line 1322
	goto L_00c0
L_00c0:
	if 1 != nil {
		goto L_00c9
	}
L_00c9:
	// line 1323
	return
	// line 1325
	var recv3 any
	v3 := recv3.HasRunningCLI(1, arg3, arg5)
	_ = v3
	// line 1326
	// line 1325
	// line 1330
	v4 := r.Lock(arg3, arg5)
	_ = v4
	// line 19
	// line 1331
	// line 1335
	v5 := new(struct{})
	_ = v5
	// line 1337
	// line 1335
	// line 1337
	// line 1335
	// line 1336
	// line 1337
	// line 1338
	v6 := r.Unlock(v5, arg3, arg5)
	_ = v6
	// line 1340
	// line 21
	v7 := r.requestSessionSyncWithCapture(arg5)
	_ = v7
	// line 1341
	return
	// line 1332
	v8 := v7.Unlock(arg5)
	_ = v8
	// line 1333
	return
	// line 1327
	return
L_023e:
	// line 1314
	return
	// line 1312
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).checkLivenessTick
// Source: ui/app.go:1343 (VA: 0x140a72740, Size: 1472 bytes)
func (r *App) checkLivenessTick(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1343
	// line 1344
	// line 19
	// line 1344
	// line 1347
	v1 := r.checkCLILivenessTick(arg1, arg3, arg4, arg5)
	_ = v1
	// line 1348
	v2 := r.checkCodexLivenessTick(arg3, arg4, arg5)
	_ = v2
	// line 1349
	// line 1350
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0094
	}
	// line 74
	v3 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v3
	// line 1351
L_0094:
	// line 1352
	goto L_00c9
L_00c9:
	// line 1354
	if 0 == nil {
		goto L_00d7
	}
	// line 1355
	goto L_00da
L_00d7:
L_00da:
	// line 1351
	// line 1352
	// line 1357
	// line 94
	// line 120
	if -1 < nil {
		goto L_00fe
	}
	// line 1351
	// line 120
	goto L_013b
L_00fe:
	// line 1351
	// line 122
	v4 := r.rUnlockSlow(-1)
	_ = v4
	// line 1351
	// line 1358
	// line 1394
	// line 1358
	// line 1352
	// line 1364
L_013b:
	// line 1358
	goto L_0172
	// line 80
	// line 1298
	// line 1358
	goto L_0172
	goto L_0172
	goto L_0172
L_0172:
	if 1 != nil {
		goto L_057a
	}
	// line 1352
	// line 1363
	if 0 == nil {
		goto L_01b1
	}
	// line 1364
	if 0 == nil {
		goto L_0192
	}
	goto L_01ac
L_0192:
	// line 1365
	v5 := connector.InvalidateDiscoveryCache()
	_ = v5
L_01ac:
	goto L_0203
L_01b1:
	// line 1369
	// line 1370
	goto L_01fb
	if 0 == nil {
		goto L_01f4
	}
	// line 1371
	goto L_01fb
	// line 1370
	goto L_01fb
	goto L_01fb
L_01f4:
L_01fb:
	// line 1374
L_0203:
	if 0 != 0 {
		goto L_02fa
	}
	// line 1375
	if 0 == nil {
		goto L_02e5
	}
	if 0 == nil {
		goto L_02e5
	}
	// line 1376
	v6 := r.Lock()
	_ = v6
	// line 1377
	goto L_025b
	// line 1378
L_025b:
	// line 1379
	// line 1380
	// line 1381
	// line 1382
	// line 1383
	// line 1385
	// line 1386
	v7 := r.Unlock()
	_ = v7
	// line 1385
	// line 1387
	// line 1388
	v8 := r.queryDiscoveredModelsAsync()
	_ = v8
L_02e5:
	// line 1391
	return
L_02fa:
	// line 1374
	// line 1393
	v9 := r.Lock()
	_ = v9
	// line 19
	// line 1394
	// line 1395
	v10 := r.Unlock()
	_ = v10
	// line 1396
	return
	// line 1398
	v11 := new(struct{})
	_ = v11
	// line 1352
	// line 1399
	// line 1400
	// line 1398
	// line 1400
	// line 1402
	// line 1403
	// line 1402
	goto L_044a
	// line 1403
	// line 1402
	// line 1403
L_044a:
	// line 1402
	// line 1403
	// line 1404
	// line 1405
	// line 1406
	// line 1407
	if 0 == nil {
		goto L_048b
	}
	// line 1408
L_048b:
	// line 1374
	// line 1410
	// line 1407
	// line 1410
	if 0 == nil {
		goto L_04a9
	}
L_04a9:
	// line 1411
	// line 1412
	// line 1414
	v12 := r.Unlock()
	_ = v12
	// line 1374
	// line 1415
	// line 1407
	// line 1415
	if 0 == nil {
		goto L_0505
	}
	// line 1416
	v13 := r.queryDiscoveredModelsAsync()
	_ = v13
L_0505:
	// line 1418
	goto L_0548
L_0548:
	v14 := fyne.Do(16, r)
	_ = v14
	// line 1429
	// line 21
	v15 := r.requestSessionSyncWithCapture()
	_ = v15
	// line 1430
	return
L_057a:
	// line 1359
	return
	// line 1345
	return
	return
	// line 1343
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).checkLivenessTick.deferwrap1
// Source: ui/app.go:1349 (VA: 0x140a93e20, Size: 64 bytes)
func _App_checkLivenessTick_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1349
	v1 := arg1.pollSessionIdentity(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).checkLivenessTick.func1
// Source: ui/app.go:1418 (VA: 0x140a93d60, Size: 192 bytes)
func _App_checkLivenessTick_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1418
	// line 1419
	// line 19
	// line 1419
	// line 1418
	// line 1422
	// line 94
	// line 72
	if 1 >= nil {
		goto L_004c
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(arg3, arg4, arg5)
	_ = v1
	// line 1423
L_004c:
	// line 1424
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0078
	}
	// line 1423
	// line 122
	var recv2 any
	v2 := recv2.rUnlockSlow(-1, arg3, arg4, arg5)
	_ = v2
	// line 1426
	// line 1425
L_0078:
	// line 1426
	v3 := arg3.renderServerStatusLabel(arg4, arg5)
	_ = v3
	// line 1428
	return
	// line 1420
	return
	// line 1418
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).renderServerStatusLabel
// Source: ui/app.go:1433 (VA: 0x140a72d00, Size: 800 bytes)
func (r *App) renderServerStatusLabel(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1433
	// line 1434
	goto L_0079
	// line 1435
	return
L_0056:
	// line 1439
	// line 1459
	// line 1450
	// line 1434
L_0079:
	// line 1439
	// line 1440
	// line 1264
	v1 := strings.Index(arg1, arg2, "footer_bar", 10, arg4, arg5)
	_ = v1
	// line 63
	// line 1441
	if v1 < nil {
		goto L_00cc
	}
	goto L_00f3
L_00cc:
	// line 1264
	v2 := strings.Index(arg1, arg2, "ui_test.go", 10, arg4, arg5)
	_ = v2
	// line 63
L_00f3:
	// line 1441
	if 1 == nil {
		goto L_0056
	}
	// line 1448
	v3 := i18n.Current(v2, "ui_test.go", 10, arg4, arg5)
	_ = v3
	// line 1457
	// line 1448
	// line 1434
	// line 1450
	if arg1 == nil {
		goto L_0252
	}
	if arg2 == nil {
		goto L_0252
	}
	// line 1439
	// line 1451
	// line 1452
	v4 := fmt.Sprintf("Antigravity: Hoạt động  | PID %d | Port %d", 47, 2, arg5)
	_ = v4
	goto L_025b
	// line 1454
	v5 := fmt.Sprintf(2, arg5)
	_ = v5
	goto L_025b
L_0252:
	// line 1459
L_025b:
	// line 1462
	v6 := v5.SetText(2, arg5)
	_ = v6
	// line 1463
	v7 := r.refreshFooterLayout(v5, 2, arg5)
	_ = v7
	// line 1464
	return
	// line 1460
	return
	// line 1433
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).refreshFooterLayout
// Source: ui/app.go:1468 (VA: 0x140a73020, Size: 160 bytes)
func (r *App) refreshFooterLayout(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1468
	// line 1469
	if r == nil {
		goto L_0070
	}
	// line 1472
	// line 201
	// line 1472
	// line 1473
	v1 := arg1.Refresh(arg3, arg4, arg5)
	_ = v1
	// line 1475
	// line 201
	// line 1475
	// line 1476
	v2 := arg3.Refresh(arg4, arg5)
	_ = v2
	// line 1478
	// line 1479
	v3 := arg3.Refresh(arg4, arg5)
	_ = v3
	// line 1481
	return
L_0070:
	// line 1470
	return
	// line 1468
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).refreshAntigravityToolbarLayout
// Source: ui/app.go:1485 (VA: 0x140a730c0, Size: 128 bytes)
func (r *App) refreshAntigravityToolbarLayout(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1485
	// line 1486
	if r == nil {
		goto L_0062
	}
	// line 1489
	// line 1490
	v1 := arg1.Refresh(arg3, arg4, arg5)
	_ = v1
	// line 1492
	// line 1493
	v2 := arg3.Refresh(arg4, arg5)
	_ = v2
	// line 1495
	// line 1496
	v3 := arg3.Refresh(arg4, arg5)
	_ = v3
	// line 1498
	return
L_0062:
	// line 1487
	return
	// line 1485
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).handleAutomationStatus
// Source: ui/app.go:1518 (VA: 0x140a73140, Size: 2080 bytes)
func (r *App) handleAutomationStatus(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1518
	// line 1519
	// line 19
	// line 1519
	// line 1520
	return
	// line 1519
	// line 1524
	v1 := r.IsMaskAccounts(5638862285159612759, arg3, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_00bf
	}
	// line 1528
	// line 1524
	goto L_00db
L_00bf:
	// line 1525
L_00db:
	// line 1528
	// line 1544
	// line 1570
	// line 1571
	v2 := r.StatusBarText(arg3, arg5)
	_ = v2
	// line 502
	// line 17
	// line 1571
	if 2346297271540292322 != nil {
		goto L_0154
	}
	// line 1572
	return
L_0154:
	// line 1574
	v3 := r.showStatusBar(arg3, arg5)
	_ = v3
	// line 1575
	v4 := r.autoHideStatusBar(-1294967296, arg3, arg5)
	_ = v4
	goto L_07f7
	// line 1563
	if 2346297271540292322 != 5 {
		goto L_0260
	}
	// line 1564
	v5 := r.StatusBarText(arg3, arg5)
	_ = v5
	// line 502
	// line 17
	// line 1564
	// line 1565
	return
	// line 1567
	v6 := fmt.Sprintf("❌ %s", 6, 1, arg5)
	_ = v6
	v7 := r.showStatusBar(v6, 1, arg5)
	_ = v7
	// line 1568
	v8 := r.autoHideStatusBar(5000000000, 1, arg5)
	_ = v8
	goto L_07f7
L_0260:
	// line 1528
	// line 1544
	if 2346297271540292322 != 8 {
		goto L_07cf
	}
	// line 1529
	// line 1530
	v9 := r.Lock(1, arg5)
	_ = v9
	// line 1531
	// line 1532
	// line 1533
	v10 := r.Unlock(1, arg5)
	_ = v10
	// line 1534
	v11 := fmt.Sprintf("⚡ %s", 6, 1, arg5)
	_ = v11
	v12 := r.showStatusBar(v11, 1, arg5)
	_ = v12
	// line 1535
	v13 := r.autoHideStatusBar(-294967296, 1, arg5)
	_ = v13
	// line 1536
	// line 21
	v14 := r.requestSessionSyncWithCapture(1, arg5)
	_ = v14
	// line 1537
	goto L_038b
L_038b:
	if 0 == nil {
		goto L_07f7
	}
	// line 1538
	v15 := r.RefreshSingleAccountQuota(1, arg5)
	_ = v15
	goto L_07f7
	// line 1545
	v16 := fmt.Sprintf("🔄 %s", 7, 1, arg5)
	_ = v16
	v17 := r.showStatusBar(v16, 1, arg5)
	_ = v17
	goto L_07f7
	// line 1528
	// line 1547
	if 0 > 10 {
		goto L_0534
	}
	// line 1541
	if 0 != 9 {
		goto L_04b4
	}
	// line 1542
	v18 := fmt.Sprintf("⏳ %s", 6, 1, arg5)
	_ = v18
	v19 := r.showStatusBar(v18, 1, arg5)
	_ = v19
	goto L_07f7
L_04b4:
	// line 1547
	// line 1548
	v20 := fmt.Sprintf("🔍 %s", 7, 1, arg5)
	_ = v20
	v21 := r.showStatusBar(v20, 1, arg5)
	_ = v21
	goto L_07f7
L_0534:
	// line 1560
	if 5283920097419810373 != 12 {
		goto L_056c
	}
	// line 1561
	v22 := r.stopAutoSwitchWithNoCandidate(1, arg5)
	_ = v22
	goto L_07f7
L_056c:
	// line 1550
	if 5279430705395224398 != 14 {
		goto L_07cf
	}
	// line 1551
	v23 := i18n.Current(v22, 1, arg5)
	_ = v23
	// line 1508
	// line 1552
	// line 1501
	// line 1552
	// line 1501
	goto L_0607
L_0607:
	if 0 == nil {
		goto L_06fb
	}
	// line 1502
	// line 1507
	goto L_06fb
	// line 1503
	// line 1509
	// line 1510
	// line 1552
	goto L_070b
	// line 1502
	// line 1503
	// line 1504
	// line 1552
	goto L_070b
	// line 1505
	// line 1506
	// line 1552
	goto L_070b
L_06fb:
L_070b:
	// line 1553
	v24 := fmt.Sprintf(1, arg5)
	_ = v24
	// line 1554
	v25 := r.IsMaskAccounts(1, arg5)
	_ = v25
	if v25 != nil {
		goto L_0787
	}
	// line 1557
	// line 1554
	goto L_07a3
L_0787:
	// line 1555
L_07a3:
	// line 1557
	v26 := r.showStatusBar(v24, 1, arg5)
	_ = v26
	// line 1558
	v27 := r.autoHideStatusBar(6000000000, 1, arg5)
	_ = v27
	goto L_07f7
L_07cf:
	// line 1578
	v28 := r.showStatusBar(v27, 1, arg5)
	_ = v28
	// line 1579
	v29 := r.autoHideStatusBar(-1294967296, 1, arg5)
	_ = v29
L_07f7:
	// line 1581
	return
	// line 1518
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).stopAutoSwitchWithNoCandidate
// Source: ui/app.go:1586 (VA: 0x140a73960, Size: 352 bytes)
func (r *App) stopAutoSwitchWithNoCandidate(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1586
	// line 1605
	// line 1587
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 1588
	// line 1589
	// line 1590
	// line 1591
	// line 1592
	v2 := r.Unlock(arg3, arg4, arg5)
	_ = v2
	// line 1594
	goto L_00ac
L_00ac:
	v3 := fyne.Do(32, r, arg3, arg4, arg5)
	_ = v3
	// line 1605
	// line 1606
	v4 := arg3.SetEnabled(arg4, arg5)
	_ = v4
	// line 1609
	v5 := r.Add(1, arg3, arg4, arg5)
	_ = v5
	// line 1610
	goto L_0122
L_0122:
	// line 1633
	return
	// line 1586
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).stopAutoSwitchWithNoCandidate.func1
// Source: ui/app.go:1594 (VA: 0x140a94180, Size: 192 bytes)
func _App_stopAutoSwitchWithNoCandidate_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1594
	// line 1595
	// line 1594
	// line 1596
	v1 := arg3.SetOn(arg4, arg5)
	_ = v1
	// line 1598
	// line 1601
	// line 1598
	// line 1599
	v2 := arg3.SetChecked(arg4, arg5)
	_ = v2
	// line 1601
	v3 := i18n.Current(v2, arg3, arg4, arg5)
	_ = v3
	v4 := arg3.showStatusBar(arg4, arg5)
	_ = v4
	// line 1602
	var recv5 any
	v5 := recv5.autoHideStatusBar(-294967296, arg3, arg4, arg5)
	_ = v5
	// line 1603
	return
	// line 1594
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).stopAutoSwitchWithNoCandidate.func2
// Source: ui/app.go:1610 (VA: 0x140a93e60, Size: 672 bytes)
func _App_stopAutoSwitchWithNoCandidate_func2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1610
	// line 1611
	// line 1612
	// line 63
	// line 46
	// line 70
	// line 1613
	// line 1615
	// line 94
	// line 72
	if 1 >= nil {
		goto L_00d7
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(_App_stopAutoSwitchWithNoCandidate_func2_deferwrap2, 1, arg5)
	_ = v1
	// line 1616
L_00d7:
	// line 1617
	// line 1618
	// line 1619
	// line 1620
	// line 1621
	// line 1622
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0165
	}
	// line 122
	var recv2 any
	v2 := recv2.rUnlockSlow(-1, 1, _App_stopAutoSwitchWithNoCandidate_func2_deferwrap2, arg5)
	_ = v2
L_0165:
	// line 1624
	// line 1620
	// line 1625
	// line 1628
	// line 1629
	// line 1628
	// line 1629
	// line 1628
	// line 1629
	goto L_0236
	// line 1626
	// line 1621
	// line 1626
	goto L_021e
L_021e:
L_0236:
	// line 1631
	// line 1632
	return
	return
	// line 1610
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).stopAutoSwitchWithNoCandidate.func2.deferwrap1
// Source: ui/app.go:1611 (VA: 0x140a94140, Size: 64 bytes)
func _App_stopAutoSwitchWithNoCandidate_func2_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1611
	// line 156
	var recv1 any
	v1 := recv1.Add(-1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 1611
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).stopAutoSwitchWithNoCandidate.func2.deferwrap2
// Source: ui/app.go:1613 (VA: 0x140a94100, Size: 64 bytes)
func _App_stopAutoSwitchWithNoCandidate_func2_deferwrap2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1613
	// line 65
	// line 194
	// line 195
	// line 198
	// line 1613
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).OnStatusChange
// Source: ui/app.go:1636 (VA: 0x140a73ac0, Size: 128 bytes)
func (r *App) OnStatusChange(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1636
	// line 1637
	v1 := r.handleAutomationStatus(arg1, arg3, arg4, arg5)
	_ = v1
	// line 1638
	return
	// line 1636
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SetAutoSwitchCheck
// Source: ui/app.go:1641 (VA: 0x140a73b40, Size: 192 bytes)
func (r *App) SetAutoSwitchCheck(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1641
	// line 1645
	// line 1641
	// line 1642
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 1643
	// line 1644
	goto L_0077
L_0077:
	// line 1645
	return
	return
	// line 1641
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SetAutoSwitchCheck.deferwrap1
// Source: ui/app.go:1643 (VA: 0x140a94240, Size: 64 bytes)
func _App_SetAutoSwitchCheck_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1643
	v1 := arg1.Unlock(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).AutoSwitchCheck
// Source: ui/app.go:1648 (VA: 0x140a73c00, Size: 192 bytes)
func (r *App) AutoSwitchCheck(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1648
	// line 1649
	// line 94
	// line 72
	if 1 >= nil {
		goto L_004e
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, 1, arg5)
	_ = v1
	// line 1650
L_004e:
	// line 1651
	return
	return
	// line 1648
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).AutoSwitchCheck.deferwrap1
// Source: ui/app.go:1650 (VA: 0x140a94280, Size: 64 bytes)
func _App_AutoSwitchCheck_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1650
	// line 120
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0029
	}
	// line 122
	var recv1 any
	v1 := recv1.rUnlockSlow(-1, arg2, arg3, arg4, arg5)
	_ = v1
L_0029:
	// line 1650
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).StatusBarText
// Source: ui/app.go:1655 (VA: 0x140a73cc0, Size: 256 bytes)
func (r *App) StatusBarText(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1655
	// line 1656
	// line 94
	// line 72
	if 1 >= nil {
		goto L_004b
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, 1, arg5)
	_ = v1
	// line 1657
L_004b:
	// line 1658
	// line 1661
	return
	// line 1659
	return
	return
	// line 1655
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).StatusBarText.deferwrap1
// Source: ui/app.go:1657 (VA: 0x140a942c0, Size: 64 bytes)
func _App_StatusBarText_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1657
	// line 120
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0029
	}
	// line 122
	var recv1 any
	v1 := recv1.rUnlockSlow(-1, arg2, arg3, arg4, arg5)
	_ = v1
L_0029:
	// line 1657
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).AccountCards
// Source: ui/app.go:1665 (VA: 0x140a73dc0, Size: 128 bytes)
func (r *App) AccountCards(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1665
	// line 1666
	if r == nil {
		goto L_0051
	}
	// line 1669
	if r == nil {
		goto L_0051
	}
	// line 1672
	return
	// line 1667
	v1 := arg3.Cards(arg4, arg5)
	_ = v1
	return
L_0051:
	// line 1670
	return
	// line 1665
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).AntiView
// Source: ui/app.go:1677 (VA: 0x140a73e40, Size: 32 bytes)
func (r *App) AntiView(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 1677
	if r == nil {
		goto L_000d
	}
	// line 1680
	return
L_000d:
	// line 1678
	return
}

// Symbol: as-auto-switcher/ui.(*App).DiscoveredModels
// Source: ui/app.go:1684 (VA: 0x140a73e60, Size: 416 bytes)
func (r *App) DiscoveredModels(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1684
	// line 1685
	if r == nil {
		goto L_0143
	}
	// line 1688
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0064
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, 1, arg5)
	_ = v1
	// line 1689
L_0064:
	// line 1690
	// line 1691
	return
	// line 1690
	// line 1693
	// line 1694
	// line 1695
	return
L_0143:
	// line 1686
	return
	return
	// line 1684
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).DiscoveredModels.deferwrap1
// Source: ui/app.go:1689 (VA: 0x140a94300, Size: 64 bytes)
func _App_DiscoveredModels_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1689
	// line 120
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0029
	}
	// line 122
	var recv1 any
	v1 := recv1.rUnlockSlow(-1, arg2, arg3, arg4, arg5)
	_ = v1
L_0029:
	// line 1689
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SetDiscoveredModels
// Source: ui/app.go:1700 (VA: 0x140a74000, Size: 800 bytes)
func (r *App) SetDiscoveredModels(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1700
	// line 1701
	if r == nil {
		goto L_00ae
	}
	// line 1704
	if arg2 > 2 {
		goto L_006c
	}
	goto L_009d
L_006c:
	// line 1705
	// line 1711
	// line 1705
	// line 1710
L_009d:
	// line 1705
	// line 1701
	// line 1705
	goto L_00f7
L_00ae:
	// line 1702
	return
L_00b7:
	// line 1705
	// line 1710
	// line 1711
	// line 1705
	// line 1711
	// line 1705
L_00f7:
	// line 1706
	v1 := strings.TrimSpace(arg3, arg1, arg2)
	_ = v1
	v2 := strings.ToLower(v1, arg3, arg1, arg2)
	_ = v2
	// line 1707
	if arg2 < arg2 {
		goto L_015b
	}
	goto L_01c6
L_015b:
	// line 1706
	// line 1707
	if arg2 > 2 {
		goto L_0198
	}
	// line 1705
	// line 1707
	if arg1 != nil {
		goto L_0198
	}
	goto L_01c6
L_0198:
L_01c6:
	goto L_00b7
	// line 1706
	goto L_00b7
	// line 1710
	v3 := v2.Lock(arg2, 1, arg1)
	_ = v3
	// line 1711
	goto L_0267
L_0267:
	// line 1712
	// line 1713
	// line 1714
	v4 := arg1.SetDiscoveredModels(arg2, arg3)
	_ = v4
	// line 1716
	// line 1717
	v5 := r.Unlock(arg3, arg1, arg2)
	_ = v5
	// line 1718
	// line 1719
	v6 := arg2.SetDiscoveredTokens(arg1)
	_ = v6
	// line 1721
	return
	// line 1700
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).queryDiscoveredModelsAsync
// Source: ui/app.go:1725 (VA: 0x140a74320, Size: 416 bytes)
func (r *App) queryDiscoveredModelsAsync(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1725
	// line 1726
	if arg1 == nil {
		goto L_016b
	}
	// line 19
	// line 1726
	// line 1729
	v1 := r.Lock(arg1, arg3, arg4, arg5)
	_ = v1
	// line 1730
	v2 := time.Since(arg3, arg4, arg5)
	_ = v2
	if v2 < 10000000000 {
		goto L_0157
	}
	// line 1734
	v3 := time.Now(v2, 10000000000, arg3, arg4, arg5)
	_ = v3
	// line 1735
	v4 := r.Unlock(10000000000, arg3, arg4, arg5)
	_ = v4
	// line 1737
	goto L_00ef
L_00ef:
	goto L_0144
L_0144:
	// line 1772
	return
L_0157:
	// line 1731
	v5 := r.Unlock(16, arg3, arg4, arg5)
	_ = v5
	// line 1732
	return
L_016b:
	// line 1727
	return
	// line 1725
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).queryDiscoveredModelsAsync.gowrap1
// Source: ui/app.go:1737 (VA: 0x140a94340, Size: 64 bytes)
func _App_queryDiscoveredModelsAsync_gowrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1737
	// line 1771
	return
	// line 1737
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).queryDiscoveredModelsAsync.func1
// Source: ui/app.go:1737 (VA: 0x140a94380, Size: 544 bytes)
func _App_queryDiscoveredModelsAsync_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1737
	// line 1743
	// line 1737
	// line 1738
	v1 := context.WithTimeout(arg0, arg1, 500000000, arg3, arg4, arg5)
	_ = v1
	// line 1739
	// line 1741
	// line 36
	v2 := new(struct{})
	_ = v2
	// line 37
	// line 38
	// line 39
	// line 41
	// line 42
	goto L_00d2
L_00d2:
	// line 43
	// line 46
	// line 47
	// line 1742
	var recv3 any
	v3 := recv3.GetCascadeModelConfig(48, v1, arg3, arg4, arg5)
	_ = v3
	// line 1743
	if v3 != nil {
		goto L_0124
	}
	// line 1744
	return
L_0124:
	// line 1747
	// line 1750
	v4 := arg5.Lock()
	_ = v4
	// line 1751
	// line 1752
	// line 1753
	v5 := arg5.Unlock()
	_ = v5
	// line 1755
	v6 := arg5.SetDiscoveredModels()
	_ = v6
	// line 1752
	// line 1757
	// line 1758
	goto L_01dc
L_01dc:
	v7 := fyne.Do(16, arg5)
	_ = v7
	// line 1771
	return
	return
	// line 1737
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).queryDiscoveredModelsAsync.func1.1
// Source: ui/app.go:1758 (VA: 0x140a945a0, Size: 192 bytes)
func _App_queryDiscoveredModelsAsync_func1_1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1758
	// line 1759
	// line 19
	// line 1759
	// line 1758
	// line 1762
	v1 := arg1.refreshGridCardHeight(arg3, arg4, arg5)
	_ = v1
	// line 1763
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0056
	}
	// line 74
	v2 := sync.runtime_SemacquireRWMutexR(arg3, arg4, arg5)
	_ = v2
	// line 1764
L_0056:
	// line 1765
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0081
	}
	// line 1764
	// line 122
	var recv3 any
	v3 := recv3.rUnlockSlow(-1, arg3, arg4, arg5)
	_ = v3
	// line 1767
	// line 1766
L_0081:
	// line 1767
	var recv4 any
	v4 := recv4.forceRebuildCards(-1, arg3, arg4, arg5)
	_ = v4
	// line 1769
	return
	// line 1760
	return
	// line 1758
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).ShowAndRun
// Source: ui/app.go:1775 (VA: 0x140a744c0, Size: 416 bytes)
func (r *App) ShowAndRun(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1775
	// line 1776
	// line 1775
	// line 1776
	// line 1777
	v1 := r.Init(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 1779
	// line 1782
	// line 1784
	v2 := r.startCodexQuota(arg3, arg4, arg5)
	_ = v2
	// line 1785
	goto L_00ad
L_00ad:
	// line 1788
	v3 := bindMainWindowHandle(r, arg3, arg4, arg5)
	_ = v3
	// line 1789
	v4 := installFramelessWindowHooks(r, arg3, arg4, arg5)
	_ = v4
	// line 1790
	v5 := r.CurrentTheme(arg3, arg4, arg5)
	_ = v5
	// line 59
	goto L_00fc
L_00fc:
	// line 129
	v6 := window.updateFramelessDarkModePlatform(1, r, arg3, arg4, arg5)
	_ = v6
	// line 1792
	// line 22
	// line 114
	v7 := window.setAlwaysOnTopPlatform("⚡ AS Auto Switcher", 20, arg3, arg4, arg5)
	_ = v7
	// line 1793
	v8 := r.startUpdater(arg3, arg4, arg5)
	_ = v8
	// line 1794
	// line 1795
	v9 := r.Start(arg3, arg4, arg5)
	_ = v9
	// line 1799
	// line 1805
	// line 1806
	return
	return
	// line 1775
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).ShowAndRun.deferwrap1
// Source: ui/app.go:1779 (VA: 0x140a946a0, Size: 64 bytes)
func _App_ShowAndRun_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1779
	v1 := arg1.Close(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).ShowAndRun.gowrap2
// Source: ui/app.go:1785 (VA: 0x140a94660, Size: 64 bytes)
func _App_ShowAndRun_gowrap2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1785
	v1 := arg1.checkCodexLivenessTick(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).ShowAndRun.func1
// Source: ui/app.go:1799 (VA: 0x140a9efc0, Size: 64 bytes)
func _App_ShowAndRun_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1799
	// line 1800
	v1 := time.Sleep(300000000, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 1801
	// line 102
	v2 := debug.freeOSMemory(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 1802
	return
	// line 1799
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).Window
// Source: ui/app.go:1809 (VA: 0x140a74660, Size: 224 bytes)
func (r *App) Window(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1809
	// line 1810
	// line 94
	// line 72
	if 1 >= nil {
		goto L_004b
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, 1, arg5)
	_ = v1
	// line 1811
L_004b:
	// line 1812
	return
	return
	// line 1809
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).Window.deferwrap1
// Source: ui/app.go:1811 (VA: 0x140a946e0, Size: 64 bytes)
func _App_Window_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1811
	// line 120
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0029
	}
	// line 122
	var recv1 any
	v1 := recv1.rUnlockSlow(-1, arg2, arg3, arg4, arg5)
	_ = v1
L_0029:
	// line 1811
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).Manager
// Source: ui/app.go:1816 (VA: 0x140a74740, Size: 192 bytes)
func (r *App) Manager(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1816
	// line 1817
	// line 94
	// line 72
	if 1 >= nil {
		goto L_004e
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, 1, arg5)
	_ = v1
	// line 1818
L_004e:
	// line 1819
	return
	return
	// line 1816
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).Manager.deferwrap1
// Source: ui/app.go:1818 (VA: 0x140a94720, Size: 64 bytes)
func _App_Manager_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1818
	// line 120
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0029
	}
	// line 122
	var recv1 any
	v1 := recv1.rUnlockSlow(-1, arg2, arg3, arg4, arg5)
	_ = v1
L_0029:
	// line 1818
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).RefreshAllQuota
// Source: ui/app.go:1823 (VA: 0x140a74800, Size: 320 bytes)
func (r *App) RefreshAllQuota(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1823
	// line 1824
	// line 29
	// line 1824
	if 1 == nil {
		goto L_0111
	}
	// line 1828
	// line 1829
	v1 := i18n.Current(arg1, r, arg3, arg4, arg5)
	_ = v1
	// line 195
	// line 197
	v2 := arg3.Refresh(arg4, arg5)
	_ = v2
	// line 1830
	v3 := r.Disable(arg3, arg4, arg5)
	_ = v3
	// line 1831
	v4 := r.refreshAntigravityToolbarLayout(arg3, arg4, arg5)
	_ = v4
	// line 1834
	goto L_00ff
L_00ff:
	// line 1891
	return
L_0111:
	// line 1825
	return
	// line 1823
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).RefreshAllQuota.func1
// Source: ui/app.go:1834 (VA: 0x140a94760, Size: 512 bytes)
func _App_RefreshAllQuota_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1834
	// line 1835
	// line 1836
	// line 1852
	// line 1834
	// line 1856
	v1 := context.WithTimeout(arg0, arg1, 60000000000, _App_RefreshAllQuota_func1_1, arg5)
	_ = v1
	// line 1857
	// line 1859
	v2 := v1.PollAll(_App_RefreshAllQuota_func1_1, arg5)
	_ = v2
	// line 1860
	v3 := _App_RefreshAllQuota_func1_1.Controller(arg5)
	_ = v3
	if v3 == nil {
		goto L_00ea
	}
	if arg5 != nil {
		goto L_00ea
	}
	// line 1861
	v4 := v3.OnTelemetryUpdate(v2, arg5)
	_ = v4
L_00ea:
	// line 1863
	// line 1864
	v5 := arg5.SaveToDisk()
	_ = v5
	// line 1867
	v6 := arg5.Lock()
	_ = v6
	// line 1868
	v7 := time.Now(v6, arg5)
	_ = v7
	// line 1869
	v8 := arg5.Unlock()
	_ = v8
	// line 1871
	// line 1872
	goto L_019d
L_019d:
	v9 := fyne.Do(16, arg5)
	_ = v9
	// line 1890
	return
	// line 1853
	return
	return
	// line 1834
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).RefreshAllQuota.func1.1
// Source: ui/app.go:1836 (VA: 0x140a94ac0, Size: 128 bytes)
func _App_RefreshAllQuota_func1_1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1836
	// line 1837
	// line 1836
	// line 1838
	goto L_005d
L_005d:
	v1 := fyne.Do(16, arg3, arg5)
	_ = v1
	// line 1850
	return
	// line 1836
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).RefreshAllQuota.func1.1.1
// Source: ui/app.go:1838 (VA: 0x140a94b40, Size: 256 bytes)
func _App_RefreshAllQuota_func1_1_1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1838
	// line 1839
	// line 19
	// line 1839
	// line 1842
	// line 1838
	// line 1843
	v1 := i18n.Current(arg1, arg3, arg4, arg5)
	_ = v1
	// line 195
	// line 197
	v2 := arg3.Refresh(arg4, arg5)
	_ = v2
	// line 1844
	v3 := arg3.Enable(arg4, arg5)
	_ = v3
	// line 1845
	v4 := arg3.refreshAntigravityToolbarLayout(arg4, arg5)
	_ = v4
	// line 22
	// line 1847
	// line 22
	// line 1848
	return
	// line 1840
	return
	// line 1838
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).RefreshAllQuota.func1.2
// Source: ui/app.go:1872 (VA: 0x140a94960, Size: 352 bytes)
func _App_RefreshAllQuota_func1_2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1872
	// line 1873
	// line 19
	// line 1873
	// line 1872
	// line 1876
	// line 94
	// line 72
	if 1 >= nil {
		goto L_005d
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(arg3, arg4, arg5)
	_ = v1
	// line 1877
L_005d:
	// line 1878
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0095
	}
	// line 1877
	// line 122
	var recv2 any
	v2 := recv2.rUnlockSlow(-1, arg3, arg4, arg5)
	_ = v2
	// line 1883
	// line 1879
L_0095:
	// line 1880
	var recv3 any
	v3 := recv3.updateUI(-1, arg3, arg4, arg5)
	_ = v3
	// line 1883
	// line 1884
	v4 := i18n.Current(-1, arg3, arg4, arg5)
	_ = v4
	// line 195
	// line 197
	v5 := arg3.Refresh(arg4, arg5)
	_ = v5
	// line 1885
	v6 := arg3.Enable(arg4, arg5)
	_ = v6
	// line 1886
	v7 := arg3.refreshAntigravityToolbarLayout(arg4, arg5)
	_ = v7
	// line 22
	// line 1888
	// line 22
	// line 1889
	return
	// line 1874
	return
	// line 1872
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).RefreshSingleAccountQuota
// Source: ui/app.go:1894 (VA: 0x140a74940, Size: 288 bytes)
func (r *App) RefreshSingleAccountQuota(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1894
	// line 1895
	if arg2 == nil {
		goto L_00e9
	}
	// line 1899
	// line 65
	// line 1899
	// line 1903
	goto L_00c7
L_00c7:
	// line 1990
	return
	// line 1900
	return
L_00e9:
	// line 1896
	return
	// line 1894
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).RefreshSingleAccountQuota.func1
// Source: ui/app.go:1903 (VA: 0x140a94c40, Size: 640 bytes)
func _App_RefreshSingleAccountQuota_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1903
	// line 1904
	// line 1903
	// line 1904
	// line 1906
	// line 1903
	// line 1910
	v1 := context.WithTimeout(arg0, arg1, 25000000000)
	_ = v1
	// line 1911
	// line 1913
	v2 := v1.PollAccount()
	_ = v2
	// line 1914
	var recv3 any
	v3 := recv3.Controller()
	_ = v3
	if v3 == nil {
		goto L_0182
	}
	// line 1921
	// line 1914
	goto L_0187
	if v2 == nil {
		goto L_0187
	}
	// line 1915
	goto L_0164
L_0164:
	v4 := v3.OnTelemetryUpdate(8, 1)
	_ = v4
	// line 1921
	// line 1915
	goto L_0187
L_0182:
	// line 1921
L_0187:
	// line 1917
	// line 1918
	var recv5 any
	v5 := recv5.SaveToDisk()
	_ = v5
	// line 1921
	goto L_01ff
L_01ff:
	v6 := fyne.Do(40, v2)
	_ = v6
	// line 1989
	return
	// line 1907
	return
	return
	// line 1903
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).RefreshSingleAccountQuota.func1.deferwrap1
// Source: ui/app.go:1904 (VA: 0x140a95a00, Size: 64 bytes)
func _App_RefreshSingleAccountQuota_func1_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1904
	// line 77
	// line 360
	// line 1904
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).RefreshSingleAccountQuota.func1.1
// Source: ui/app.go:1921 (VA: 0x140a94ec0, Size: 2560 bytes)
func _App_RefreshSingleAccountQuota_func1_1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1921
	// line 1922
	// line 19
	// line 1922
	// line 1921
	// line 1925
	// line 63
	if arg8 != nil {
		goto L_00b6
	}
	// line 46
	// line 70
	// line 1926
	// line 1940
	// line 1955
L_00b6:
	// line 1926
	// line 1928
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0125
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR()
	_ = v1
	// line 1929
	// line 1940
	// line 1955
L_0125:
	// line 1929
	// line 1930
	// line 1932
	// line 1931
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0195
	}
	// line 1930
	// line 122
	var recv2 any
	v2 := recv2.rUnlockSlow(-1)
	_ = v2
	// line 1934
L_0195:
	// line 1936
	// line 1938
	// line 1939
	goto L_0275
	// line 1923
	return
L_024c:
	// line 1988
	return
L_026b:
	// line 1939
L_0275:
	if 0 >= nil {
		goto L_03d7
	}
	// line 1940
	// line 1939
	// line 1940
	// line 1939
	// line 1940
	// line 1947
	// line 1940
	// line 1939
	// line 1938
	// line 1939
	// line 1940
	goto L_026b
	// line 1942
	// line 1947
	// line 1938
	// line 1947
	// line 1943
	goto L_03de
L_03d7:
L_03de:
	// line 1947
	if -1 < nil {
		goto L_0454
	}
	goto L_0456
	// line 1950
	// line 1947
	// line 1938
	// line 1947
	// line 1949
	// line 1947
	goto L_0456
	goto L_0456
	goto L_0456
L_0454:
L_0456:
	if 0 == nil {
		goto L_05e5
	}
	// line 1949
	goto L_049c
	// line 1950
	var recv3 any
	v3 := recv3.Get()
	_ = v3
	// line 1955
	// line 1938
	// line 1952
	// line 1955
L_049c:
	// line 1952
	// line 1955
	// line 1952
	if -1 >= nil {
		goto L_09ca
	}
	// line 1955
	var recv4 any
	v4 := recv4.UpdateState()
	_ = v4
	// line 1956
	if -1 >= nil {
		goto L_09c5
	}
	var recv5 any
	v5 := recv5.UpdateQuota()
	_ = v5
	// line 1957
	var recv6 any
	v6 := recv6.refreshGridCardHeightLocked()
	_ = v6
	goto L_09b4
L_05e5:
	// line 1947
	// line 1958
	// line 1960
	goto L_062d
	// line 1961
	var recv7 any
	v7 := recv7.Get()
	_ = v7
	// line 1966
	// line 1963
	// line 1970
L_062d:
	// line 1963
	// line 1970
	v8 := v7.DiscoveredModels()
	_ = v8
	// line 1971
	// line 1963
	// line 1966
	// line 1971
	goto L_06b4
L_06b4:
	// line 1972
	goto L_0703
L_0703:
	// line 1966
	// line 1973
	goto L_078d
L_078d:
	// line 1974
	goto L_07f8
L_07f8:
	// line 1966
	// line 1931
	// line 1976
	// line 1966
	// line 1977
	var recv9 any
	v9 := recv9.SetMasked(1, v7, 16)
	_ = v9
	// line 1982
	// line 1979
	// line 1980
	// line 1982
	if -1 >= nil {
		goto L_09bc
	}
	// line 1983
	var recv10 any
	v10 := recv10.Refresh(-1, 16)
	_ = v10
	// line 1984
	var recv11 any
	v11 := recv11.refreshGridCardHeightLocked(-1, 16)
	_ = v11
L_09b4:
	// line 1988
	goto L_024c
L_09bc:
	// line 1982
L_09c5:
	// line 1956
L_09ca:
	// line 1955
	return
	// line 1921
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).RefreshSingleAccountQuota.func1.1.deferwrap1
// Source: ui/app.go:1926 (VA: 0x140a959c0, Size: 64 bytes)
func _App_RefreshSingleAccountQuota_func1_1_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1926
	// line 65
	// line 194
	// line 195
	// line 198
	// line 1926
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).RefreshSingleAccountQuota.func1.1.1
// Source: ui/app.go:1973 (VA: 0x140a958c0, Size: 192 bytes)
func _App_RefreshSingleAccountQuota_func1_1_1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1973
	goto L_0070
L_0070:
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).RefreshSingleAccountQuota.func1.1.1.gowrap1
// Source: ui/app.go:1973 (VA: 0x140a95980, Size: 64 bytes)
func _App_RefreshSingleAccountQuota_func1_1_1_gowrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1973
	v1 := arg3.ToggleAccountStatus(arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).Refresh
// Source: ui/app.go:1993 (VA: 0x140a74a60, Size: 64 bytes)
func (r *App) Refresh(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1993
	// line 21
	v1 := r.requestSessionSyncWithCapture(1, arg4, arg5)
	_ = v1
	// line 1993
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SwitchAccount
// Source: ui/app.go:1997 (VA: 0x140a74aa0, Size: 480 bytes)
func (r *App) SwitchAccount(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 1997
	// line 1999
	// line 1998
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 1999
	// line 2003
	// line 2004
	// line 195
	// line 2005
	// line 2006
	// line 2008
	// line 2009
	// line 2010
	v2 := r.Unlock(arg3, arg4, arg5)
	_ = v2
	// line 2013
	v3 := r.IsMaskAccounts(arg3, arg4, arg5)
	_ = v3
	if v3 != nil {
		goto L_0095
	}
	// line 2017
	// line 2013
	goto L_00ab
L_0095:
	// line 2014
L_00ab:
	// line 2017
	goto L_0100
L_0100:
	v4 := fyne.Do(32, arg2, arg3, arg4, arg5)
	_ = v4
	// line 2021
	goto L_017d
L_017d:
	// line 2087
	return
	// line 2000
	var recv5 any
	v5 := recv5.Unlock(48, arg2, arg3, arg1, arg5)
	_ = v5
	// line 2001
	return
	// line 1997
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SwitchAccount.func1
// Source: ui/app.go:2017 (VA: 0x140a96140, Size: 256 bytes)
func _App_SwitchAccount_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2017
	// line 2018
	v1 := i18n.Current(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := fmt.Sprintf(1, arg5)
	_ = v2
	v3 := v2.showStatusBar(1, arg5)
	_ = v3
	// line 2019
	return
	// line 2017
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SwitchAccount.func2
// Source: ui/app.go:2021 (VA: 0x140a95a40, Size: 960 bytes)
func _App_SwitchAccount_func2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2021
	// line 2022
	// line 2029
	// line 2034
	// line 524
	// line 2035
	goto L_0081
L_0081:
	// line 2021
	// line 2038
	goto L_0100
	// line 2021
	// line 2038
	// line 2039
	v1 := arg1.BeginManualSwitch()
	_ = v1
	// line 2040
	// line 2042
	// line 2040
L_0100:
	// line 2042
	v2 := automation.ExecuteSwitchWithGate(v1)
	_ = v2
	// line 2044
	// line 2042
	// line 2045
	goto L_019c
L_019c:
	v3 := fyne.Do(32)
	_ = v3
	// line 2051
	if 3 == nil {
		goto L_01d3
	}
L_01d3:
	return
	// line 2042
	// line 2055
	var recv4 any
	v4 := recv4.Lock(1)
	_ = v4
	// line 2056
	// line 2057
	// line 2058
	var recv5 any
	v5 := recv5.Unlock()
	_ = v5
	// line 2034
	// line 2059
	// line 519
	// line 2059
	// line 2034
	// line 2059
	goto L_0290
	// line 2060
	var recv6 any
	v6 := recv6.Reset()
	_ = v6
	// line 519
	// line 2061
	var recv7 any
	v7 := recv7.SetCurrentEmail()
	_ = v7
	// line 2034
L_0290:
	// line 2063
	// line 2066
	// line 2063
	goto L_02c0
	// line 2064
	var recv8 any
	v8 := recv8.TriggerNow()
	_ = v8
	// line 2066
L_02c0:
	var recv9 any
	v9 := recv9.RefreshSingleAccountQuota()
	_ = v9
	// line 2070
	goto L_0338
L_0338:
	v10 := fyne.Do(40)
	_ = v10
	// line 2086
	if 3 == nil {
		goto L_036a
	}
L_036a:
	return
	// line 2030
	return
	return
	// line 2021
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SwitchAccount.func2.1
// Source: ui/app.go:2022 (VA: 0x140a960e0, Size: 96 bytes)
func _App_SwitchAccount_func2_1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2022
	// line 2023
	v1 := arg1.Lock(arg2, arg3, arg4, arg5)
	_ = v1
	// line 2024
	// line 2025
	v2 := arg2.Unlock(arg3, arg4, arg5)
	_ = v2
	// line 2026
	// line 21
	v3 := arg4.requestSessionSyncWithCapture(arg5)
	_ = v3
	// line 2027
	return
	// line 2022
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SwitchAccount.func2.deferwrap1
// Source: ui/app.go:2040 (VA: 0x140a960a0, Size: 64 bytes)
func _App_SwitchAccount_func2_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2040
	v1 := arg1.EndManualSwitch(arg2, arg3, arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SwitchAccount.func2.2
// Source: ui/app.go:2045 (VA: 0x140a96040, Size: 96 bytes)
func _App_SwitchAccount_func2_2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2045
	// line 2046
	// line 19
	// line 2046
	// line 2045
	// line 2047
	v1 := dialog.ShowError(arg5)
	_ = v1
	// line 2049
	v2 := arg5.clearStatusBar()
	_ = v2
	// line 2050
	return
	// line 2045
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SwitchAccount.func2.3
// Source: ui/app.go:2070 (VA: 0x140a95e00, Size: 576 bytes)
func _App_SwitchAccount_func2_3(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2070
	// line 2072
	v1 := arg1.IsMaskAccounts(arg3, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_0070
	}
	// line 2075
	// line 2072
	goto L_008c
L_0070:
	// line 2073
L_008c:
	// line 2075
	v2 := i18n.Current(arg3, arg4, arg5)
	_ = v2
	v3 := fmt.Sprintf(1, arg5)
	_ = v3
	// line 2076
	// line 2077
	var recv4 any
	v4 := recv4.IsMaskAccounts(1, arg5)
	_ = v4
	if v4 == nil {
		goto L_01ac
	}
	// line 2078
	v5 := fmt.Sprintf("✅ %s", 6, 1, arg5)
	_ = v5
	goto L_0205
L_01ac:
	// line 2080
	v6 := fmt.Sprintf("✅ %s", 6, 1, arg5)
	_ = v6
L_0205:
	// line 2083
	v7 := v6.showStatusBar(1, arg5)
	_ = v7
	// line 2084
	var recv8 any
	v8 := recv8.autoHideStatusBar(-1294967296, 1, arg5)
	_ = v8
	// line 2085
	return
	// line 2070
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).ToggleAccountStatus
// Source: ui/app.go:2092 (VA: 0x140a74c80, Size: 2816 bytes)
func (r *App) ToggleAccountStatus(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2092
	// line 2095
	// line 2092
	// line 2093
	// line 2094
	v1 := r.Lock(arg1, _App_ToggleAccountStatus_deferwrap1, arg3, arg4, arg5)
	_ = v1
	// line 2095
	// line 2100
	// line 2099
	// line 2101
	// line 2102
	// line 2103
	goto L_016d
L_016d:
	// line 2106
	// line 2113
	// line 2102
	// line 2106
	// line 2108
	if 0 == nil {
		goto L_021f
	}
	// line 2109
	goto L_0223
L_021f:
L_0223:
	// line 2111
	v2 := r.Unlock()
	_ = v2
	// line 2113
	// line 2119
	v3 := arg1.GetAccountStatus(arg2)
	_ = v3
	// line 2108
	// line 2120
	if 0 == nil {
		goto L_0297
	}
	// line 2119
	// line 2121
	goto L_096f
L_0297:
	// line 2120
	goto L_02e1
	// line 2114
	return
	// line 2096
	var recv4 any
	v4 := recv4.Unlock(-1)
	_ = v4
	// line 2097
	return
L_02e1:
	// line 2132
	// line 2133
	goto L_032f
	goto L_032f
	goto L_032f
L_032f:
	// line 2138
	v5 := arg1.SetAccountStatus(arg2, "off", 3)
	_ = v5
	if v5 != nil {
		goto L_06e8
	}
	// line 2147
	// line 1297
	// line 181
	// line 2108
	// line 2148
	if 0 == nil {
		goto L_03e6
	}
	// line 2149
	goto L_03e1
L_03e1:
L_03e6:
	// line 2151
	// line 2152
	v6 := new(struct{})
	_ = v6
	goto L_0491
L_0491:
	v7 := fyne.Do(v6, "off", arg1, arg2)
	_ = v7
	// line 2169
	if 0 != nil {
		goto L_057c
	}
	// line 2108
	// line 2169
	if 0 == nil {
		goto L_056f
	}
	// line 2170
	goto L_058f
L_056f:
	// line 2172
	// line 2169
	goto L_058f
L_057c:
	// line 2108
	// line 2172
L_058f:
	if 0 != nil {
		goto L_05be
	}
	// line 2173
	// line 1984
	v8 := arg2.resolveActiveIdentity()
	_ = v8
	// line 2108
	// line 2176
L_05be:
	if arg2 == nil {
		goto L_05cf
	}
	goto L_05ef
L_05cf:
	// line 2108
	// line 2186
L_05ef:
	// line 2176
	if arg1 == nil {
		goto L_0781
	}
	if 3 != 3 {
		goto L_0781
	}
	// line 2177
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0669
	}
	// line 74
	v9 := sync.runtime_SemacquireRWMutexR(r, 1, arg2)
	_ = v9
	// line 2179
	// line 2108
	// line 2186
L_0669:
	// line 2179
	// line 2180
	// line 2178
	// line 94
	// line 120
	if -1 < nil {
		goto L_0699
	}
	// line 2178
	// line 120
	goto L_06cc
L_0699:
	// line 2178
	// line 122
	v10 := r.rUnlockSlow(-1, arg2)
	_ = v10
	// line 2178
	// line 2195
	// line 2108
	// line 2200
	// line 2186
L_06cc:
	// line 2182
	// line 2108
	// line 2184
	if 0 == nil {
		goto L_079c
	}
	// line 2185
	goto L_07f4
L_06e8:
	// line 2138
	// line 2139
	goto L_074c
L_074c:
	v11 := fyne.Do(32, r, arg2)
	_ = v11
	// line 2142
	return
L_0781:
	// line 2207
	return
L_079c:
	// line 2195
	goto L_07df
L_07df:
	v12 := fyne.Do(16, r, arg2)
	_ = v12
	goto L_0781
	// line 2185
L_07f4:
	// line 2186
	// line 2185
	// line 2186
	if arg2 == nil {
		goto L_0870
	}
	goto L_08c0
L_0870:
	// line 2185
	// line 2186
	// line 2185
	// line 2200
	// line 2186
	// line 2185
	// line 2186
	// line 2195
L_08c0:
	// line 2186
	// line 2185
	// line 2193
	// line 2200
	// line 2201
	goto L_0955
L_0955:
	goto L_0781
L_0965:
	// line 2121
L_096f:
	// line 2122
	// line 2121
	// line 2122
	// line 2121
	// line 2122
	// line 2108
	// line 2121
	// line 2122
	goto L_0965
	// line 2124
	// line 2125
	goto L_0a81
	// line 2127
	// line 2124
	goto L_0a81
	// line 2127
L_0a81:
	// line 2138
	// line 2108
	// line 2127
	goto L_0aa2
L_0aa2:
	// line 2132
	goto L_02e1
	return
	// line 2092
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).ToggleAccountStatus.deferwrap1
// Source: ui/app.go:2093 (VA: 0x140a96760, Size: 64 bytes)
func _App_ToggleAccountStatus_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2093
	// line 21
	v1 := arg4.requestSessionSyncWithCapture(arg5)
	_ = v1
	// line 2093
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).ToggleAccountStatus.func1
// Source: ui/app.go:2139 (VA: 0x140a96680, Size: 224 bytes)
func _App_ToggleAccountStatus_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2139
	// line 2140
	v1 := i18n.Current(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := fmt.Sprintf(306, 1, arg5)
	_ = v2
	v3 := v2.showStatusBar(1, arg5)
	_ = v3
	// line 2141
	return
	// line 2139
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).ToggleAccountStatus.func2
// Source: ui/app.go:2152 (VA: 0x140a962e0, Size: 864 bytes)
func _App_ToggleAccountStatus_func2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2152
	// line 2153
	// line 19
	// line 2153
	goto L_006a
	// line 1298
L_006a:
	// line 2153
	// line 1297
	// line 2153
	// line 2152
	// line 2156
	// line 63
	// line 46
	// line 70
	// line 2152
	// line 2159
	// line 2157
	// line 2159
	// line 2160
	// line 2157
	// line 2158
	goto L_016a
	// line 2154
	return
L_0167:
	// line 2158
L_016a:
	if 0 >= nil {
		goto L_030d
	}
	// line 2159
	goto L_0200
	// line 2158
	// line 2159
	// line 2152
	// line 2160
	// line 2165
	// line 2158
	// line 2159
	// line 2158
	// line 2160
	// line 2158
	// line 2159
	// line 2160
	// line 2159
	goto L_0200
L_0200:
	if 0 == nil {
		goto L_0167
	}
	// line 2152
	// line 2160
	// line 2161
	var recv1 any
	v1 := recv1.UpdateState()
	_ = v1
	// line 2165
L_030d:
	var recv2 any
	v2 := recv2.refreshGridCardHeightLocked()
	_ = v2
	// line 2166
	return
	return
	// line 2152
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).ToggleAccountStatus.func2.deferwrap1
// Source: ui/app.go:2157 (VA: 0x140a96640, Size: 64 bytes)
func _App_ToggleAccountStatus_func2_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2157
	// line 65
	// line 194
	// line 195
	// line 198
	// line 2157
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).ToggleAccountStatus.func3
// Source: ui/app.go:2195 (VA: 0x140a962a0, Size: 64 bytes)
func _App_ToggleAccountStatus_func3(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2195
	// line 2196
	// line 19
	// line 2196
	// line 2197
	v1 := arg1.stopAutoSwitchWithNoCandidate(arg3, arg4, arg5)
	_ = v1
	// line 2199
	return
	// line 2195
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).ToggleAccountStatus.func4
// Source: ui/app.go:2201 (VA: 0x140a96240, Size: 96 bytes)
func _App_ToggleAccountStatus_func4(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2201
	// line 2202
	// line 1252
	v1 := arg1.triggerSwitch(arg2, "tài khoản active bị tắt", 30)
	_ = v1
	// line 2203
	return
	// line 2201
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).ConfirmAndDeleteAccount
// Source: ui/app.go:2210 (VA: 0x140a75780, Size: 1568 bytes)
func (r *App) ConfirmAndDeleteAccount(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2210
	// line 2212
	// line 2211
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 2212
	// line 2217
	// line 2218
	// line 2219
	// line 2216
	// line 2220
	v2 := r.Unlock(arg3, arg4, arg5)
	_ = v2
	// line 2216
	// line 2222
	// line 2226
	v3 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v3
	v4 := strings.ToLower(v3, arg3, arg4, arg5)
	_ = v4
	// line 2227
	// line 2226
	// line 2232
	v5 := strings.EqualFold(v4, arg5)
	_ = v5
	if v5 != nil {
		goto L_0162
	}
	// line 2243
	// line 2241
	// line 2242
	goto L_0500
	// line 2219
	// line 2241
	goto L_01d8
L_0162:
	// line 2233
	goto L_01a5
L_01a5:
	v6 := fyne.Do(16, r)
	_ = v6
	// line 2236
	return
	// line 2228
	return
	// line 2223
	return
	// line 2213
	v7 := v6.Unlock(r)
	_ = v7
	// line 2214
	return
L_01d8:
	// line 2250
	// line 2251
	// line 2252
	// line 2255
	v8 := i18n.Current(v7)
	_ = v8
	// line 2256
	// line 2255
	// line 2257
	v9 := fmt.Sprintf(1)
	_ = v9
	// line 2250
	// line 2258
	if r == nil {
		goto L_02f6
	}
	// line 2259
	v10 := fmt.Sprintf(1)
	_ = v10
L_02f6:
	// line 2262
	// line 49
	// line 64
	v11 := new(struct{})
	_ = v11
	// line 65
	goto L_0354
L_0354:
	// line 66
	// line 67
	// line 70
	// line 153
	// line 26
	// line 30
	// line 64
	// line 2263
	// line 2270
	goto L_042b
L_042b:
	// line 2267
	// line 2268
	// line 2265
	v12 := dialog.NewCustomConfirm()
	_ = v12
	// line 35
	// line 2278
	// line 35
	// line 2279
	var recv13 any
	v13 := recv13.Show()
	_ = v13
	// line 2280
	return
L_04ce:
	// line 2242
	// line 2243
L_0500:
	// line 2242
	// line 2243
	// line 2242
	// line 2243
	v14 := strings.EqualFold(v4)
	_ = v14
	if v14 == nil {
		goto L_04ce
	}
	// line 2244
	// line 2219
	// line 2255
	// line 2245
	goto L_01d8
	// line 2219
	// line 2242
	goto L_01d8
	// line 2210
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).ConfirmAndDeleteAccount.func1
// Source: ui/app.go:2233 (VA: 0x140a968e0, Size: 96 bytes)
func _App_ConfirmAndDeleteAccount_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2233
	// line 2234
	v1 := i18n.Current(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := arg3.showStatusBar(arg4, arg5)
	_ = v2
	// line 2235
	return
	// line 2233
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).ConfirmAndDeleteAccount.func2
// Source: ui/app.go:2270 (VA: 0x140a967a0, Size: 256 bytes)
func _App_ConfirmAndDeleteAccount_func2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2270
	// line 2271
	if arg0 == nil {
		goto L_00d1
	}
	// line 2270
	// line 2274
	goto L_00a8
L_00a8:
	// line 2275
	return
L_00d1:
	// line 2272
	return
	// line 2270
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).ConfirmAndDeleteAccount.func2.gowrap1
// Source: ui/app.go:2274 (VA: 0x140a968a0, Size: 64 bytes)
func _App_ConfirmAndDeleteAccount_func2_gowrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2274
	v1 := arg5.executeRemoveAccount()
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).executeRemoveAccount
// Source: ui/app.go:2282 (VA: 0x140a75da0, Size: 1088 bytes)
func (r *App) executeRemoveAccount(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2282
	// line 2285
	// line 2282
	// line 2283
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 2284
	// line 195
	// line 2285
	// line 2286
	// line 2288
	// line 2289
	// line 2290
	v2 := r.Unlock(arg3, arg4, arg5)
	_ = v2
	// line 2292
	// line 2300
	v3 := r.RemoveAccount(arg1, arg2, arg5)
	_ = v3
	if v3 != nil {
		goto L_01fa
	}
	// line 2308
	// line 2309
	v4 := arg1.Delete(arg2, arg5)
	_ = v4
	// line 2313
	// line 2012
	v5 := arg2.SyncAndGetAccountStates(arg5)
	_ = v5
	// line 2314
	if v5 == nil {
		goto L_01e5
	}
	// line 2012
	// line 2319
	goto L_01b4
L_01b4:
	v6 := fyne.Do(40, arg3, arg4, arg2, arg5)
	_ = v6
	// line 2327
	goto L_028e
L_01e5:
	// line 2315
	return
L_01fa:
	// line 2300
	// line 2301
	goto L_0259
L_0259:
	v7 := fyne.Do(32, arg2, arg5)
	_ = v7
	// line 2304
	return
L_0284:
	// line 2327
L_028e:
	// line 2328
	// line 2327
	// line 2328
	v8 := strings.TrimSpace(arg2, arg5)
	_ = v8
	v9 := strings.ToLower(v8, arg2, arg5)
	_ = v9
	// line 2329
	// line 2327
	// line 2329
	goto L_0284
	// line 2327
	// line 2328
	goto L_0284
	// line 2333
	// line 2334
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0339
	}
	// line 74
	v10 := sync.runtime_SemacquireRWMutexR(r, 1, arg5)
	_ = v10
	// line 2335
L_0339:
	// line 2336
	// line 2335
	// line 94
	// line 120
	if -1 < nil {
		goto L_0359
	}
	// line 2335
	// line 120
	goto L_0374
L_0359:
	// line 2335
	// line 122
	v11 := r.rUnlockSlow(-1, arg5)
	_ = v11
	// line 2335
	// line 2338
L_0374:
	// line 2337
	// line 2338
	goto L_03b9
L_03b9:
	v12 := fyne.Do(16, r, arg5)
	_ = v12
	// line 2345
	return
	return
	// line 2282
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).executeRemoveAccount.func1
// Source: ui/app.go:2292 (VA: 0x140a96b60, Size: 96 bytes)
func _App_executeRemoveAccount_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2292
	// line 2293
	v1 := arg1.Lock(arg2, arg3, arg4, arg5)
	_ = v1
	// line 2294
	// line 2295
	v2 := arg2.Unlock(arg3, arg4, arg5)
	_ = v2
	// line 2296
	// line 21
	v3 := arg4.requestSessionSyncWithCapture(arg5)
	_ = v3
	// line 2297
	return
	// line 2292
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).executeRemoveAccount.func2
// Source: ui/app.go:2301 (VA: 0x140a96a80, Size: 224 bytes)
func _App_executeRemoveAccount_func2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2301
	// line 2302
	v1 := i18n.Current(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := fmt.Sprintf(306, 1, arg5)
	_ = v2
	v3 := v2.showStatusBar(1, arg5)
	_ = v3
	// line 2303
	return
	// line 2301
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).executeRemoveAccount.func3
// Source: ui/app.go:2319 (VA: 0x140a96980, Size: 256 bytes)
func _App_executeRemoveAccount_func3(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2319
	// line 2320
	v1 := arg3.updateUI(arg4, arg5)
	_ = v1
	// line 2321
	v2 := i18n.Current(v1, arg3, arg4, arg5)
	_ = v2
	v3 := fmt.Sprintf(1, arg5)
	_ = v3
	v4 := v3.showStatusBar(1, arg5)
	_ = v4
	// line 2322
	return
	// line 2319
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).executeRemoveAccount.func4
// Source: ui/app.go:2338 (VA: 0x140a96940, Size: 64 bytes)
func _App_executeRemoveAccount_func4(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2338
	// line 2339
	// line 19
	// line 2339
	// line 2340
	v1 := arg1.stopAutoSwitchWithNoCandidate(arg3, arg4, arg5)
	_ = v1
	// line 2342
	return
	// line 2338
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).ToggleAlwaysOnTop
// Source: ui/app.go:2348 (VA: 0x140a761e0, Size: 480 bytes)
func (r *App) ToggleAlwaysOnTop(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2348
	// line 2385
	// line 2349
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 2350
	// line 2351
	// line 2355
	// line 2363
	// line 2352
	// line 2353
	// line 2354
	// line 2355
	// line 2356
	// line 2357
	v2 := r.Unlock(arg3, arg4, arg5)
	_ = v2
	// line 2359
	// line 2355
	// line 2356
	// line 22
	// line 114
	v3 := window.setAlwaysOnTopPlatform("⚡ AS Auto Switcher", 20, arg3, arg4, arg5)
	_ = v3
	// line 2360
	v4 := r.syncAlwaysOnTopBtn(3, arg3, arg4, arg5)
	_ = v4
	// line 2363
	var recv5 any
	v5 := recv5.Add(1, 3, arg3, arg4, arg5)
	_ = v5
	// line 2364
	goto L_0188
L_0188:
	// line 2385
	return
	// line 2348
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).ToggleAlwaysOnTop.func1
// Source: ui/app.go:2364 (VA: 0x140a96bc0, Size: 640 bytes)
func _App_ToggleAlwaysOnTop_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2364
	// line 2365
	// line 2364
	// line 2365
	// line 2366
	// line 63
	// line 2364
	// line 46
	// line 70
	// line 2367
	// line 2369
	// line 2367
	// line 2369
	// line 2370
	// line 2378
	// line 2380
	// line 2381
	// line 2379
	// line 2370
	goto L_01b9
	// line 2371
	// line 2372
	// line 2374
	// line 2375
	// line 2372
	goto L_01a4
	// line 2374
	// line 2375
L_01a4:
	// line 2372
	// line 2373
	// line 2374
	// line 2375
L_01b9:
	// line 2378
	// line 2382
	// line 2378
	goto L_0209
	// line 2380
	// line 2381
	// line 2382
	// line 2380
	// line 2378
	// line 2380
	// line 2381
	// line 2382
L_0209:
	// line 2378
	// line 2379
	// line 2380
	// line 2381
	// line 2382
	// line 2383
	// line 2384
	return
	return
	// line 2364
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).ToggleAlwaysOnTop.func1.deferwrap1
// Source: ui/app.go:2365 (VA: 0x140a96e80, Size: 64 bytes)
func _App_ToggleAlwaysOnTop_func1_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2365
	// line 156
	var recv1 any
	v1 := recv1.Add(-1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 2365
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).ToggleAlwaysOnTop.func1.deferwrap2
// Source: ui/app.go:2367 (VA: 0x140a96e40, Size: 64 bytes)
func _App_ToggleAlwaysOnTop_func1_deferwrap2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2367
	// line 65
	// line 194
	// line 195
	// line 198
	// line 2367
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).syncAlwaysOnTopBtn
// Source: ui/app.go:2388 (VA: 0x140a763c0, Size: 320 bytes)
func (r *App) syncAlwaysOnTopBtn(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2388
	// line 2390
	// line 2389
	// line 2390
	// line 2389
	// line 2390
	goto L_00a5
	// line 2391
	goto L_0091
L_0091:
	// line 2390
	// line 2393
	// line 2391
L_00a5:
	// line 2393
	goto L_00b6
L_00b3:
L_00b6:
	if 0 >= 2 {
		goto L_0102
	}
	// line 2394
	// line 2393
	// line 2390
	// line 2397
	if arg1 == nil {
		goto L_00d8
	}
	// line 2398
	goto L_00e0
L_00d8:
	// line 2400
L_00e0:
	// line 2402
	v1 := arg1.Refresh(1, arg5)
	_ = v1
	// line 2393
	// line 2390
	// line 2402
	goto L_00b3
L_0102:
	// line 2404
	return
	// line 2388
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SetAlwaysOnTop
// Source: ui/app.go:2407 (VA: 0x140a76500, Size: 576 bytes)
func (r *App) SetAlwaysOnTop(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2407
	// line 2409
	// line 2407
	v1 := new(bool)
	_ = v1
	// line 2408
	v2 := r.Lock(arg1, arg3, arg4, arg5)
	_ = v2
	// line 2409
	// line 2415
	// line 2427
	// line 2416
	// line 2417
	// line 2418
	// line 2419
	// line 2420
	// line 2421
	v3 := r.Unlock(1, arg3, arg5)
	_ = v3
	// line 2423
	// line 2420
	// line 22
	// line 114
	v4 := window.setAlwaysOnTopPlatform("⚡ AS Auto Switcher", 20, arg3, arg5)
	_ = v4
	// line 2424
	v5 := r.syncAlwaysOnTopBtn(arg3, arg5)
	_ = v5
	// line 2427
	var recv6 any
	v6 := recv6.Add(1, arg3, arg5)
	_ = v6
	// line 2428
	goto L_01a9
L_01a9:
	// line 2449
	return
	// line 2410
	var recv7 any
	v7 := recv7.Unlock(80, 2, v1)
	_ = v7
	// line 2411
	// line 22
	// line 114
	v8 := window.setAlwaysOnTopPlatform("⚡ AS Auto Switcher", 20, 2, v1)
	_ = v8
	// line 2412
	v9 := r.syncAlwaysOnTopBtn(v1, 2)
	_ = v9
	// line 2413
	return
	// line 2407
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SetAlwaysOnTop.func1
// Source: ui/app.go:2428 (VA: 0x140a96ec0, Size: 640 bytes)
func _App_SetAlwaysOnTop_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2428
	// line 2429
	// line 2428
	// line 2429
	// line 2430
	// line 63
	// line 2428
	// line 46
	// line 70
	// line 2431
	// line 2433
	// line 2431
	// line 2433
	// line 2434
	// line 2442
	// line 2444
	// line 2445
	// line 2443
	// line 2434
	goto L_01b9
	// line 2435
	// line 2436
	// line 2438
	// line 2439
	// line 2436
	goto L_01a4
	// line 2438
	// line 2439
L_01a4:
	// line 2436
	// line 2437
	// line 2438
	// line 2439
L_01b9:
	// line 2442
	// line 2446
	// line 2442
	goto L_0209
	// line 2444
	// line 2445
	// line 2446
	// line 2444
	// line 2442
	// line 2444
	// line 2445
	// line 2446
L_0209:
	// line 2442
	// line 2443
	// line 2444
	// line 2445
	// line 2446
	// line 2447
	// line 2448
	return
	return
	// line 2428
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SetAlwaysOnTop.func1.deferwrap1
// Source: ui/app.go:2429 (VA: 0x140a97180, Size: 64 bytes)
func _App_SetAlwaysOnTop_func1_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2429
	// line 156
	var recv1 any
	v1 := recv1.Add(-1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 2429
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SetAlwaysOnTop.func1.deferwrap2
// Source: ui/app.go:2431 (VA: 0x140a97140, Size: 64 bytes)
func _App_SetAlwaysOnTop_func1_deferwrap2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2431
	// line 65
	// line 194
	// line 195
	// line 198
	// line 2431
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).IsAlwaysOnTop
// Source: ui/app.go:2452 (VA: 0x140a76740, Size: 192 bytes)
func (r *App) IsAlwaysOnTop(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2452
	// line 2453
	// line 94
	// line 72
	if 1 >= nil {
		goto L_004a
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, 1, arg5)
	_ = v1
	// line 2454
L_004a:
	// line 2455
	return
	return
	// line 2452
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).IsAlwaysOnTop.deferwrap1
// Source: ui/app.go:2454 (VA: 0x140a971c0, Size: 64 bytes)
func _App_IsAlwaysOnTop_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2454
	// line 120
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0029
	}
	// line 122
	var recv1 any
	v1 := recv1.rUnlockSlow(-1, arg2, arg3, arg4, arg5)
	_ = v1
L_0029:
	// line 2454
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).IsAutoSwitchEnabled
// Source: ui/app.go:2459 (VA: 0x140a76800, Size: 192 bytes)
func (r *App) IsAutoSwitchEnabled(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2459
	// line 2460
	// line 94
	// line 72
	if 1 >= nil {
		goto L_004a
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, 1, arg5)
	_ = v1
	// line 2461
L_004a:
	// line 2462
	return
	return
	// line 2459
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).IsAutoSwitchEnabled.deferwrap1
// Source: ui/app.go:2461 (VA: 0x140a97200, Size: 64 bytes)
func _App_IsAutoSwitchEnabled_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2461
	// line 120
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0029
	}
	// line 122
	var recv1 any
	v1 := recv1.rUnlockSlow(-1, arg2, arg3, arg4, arg5)
	_ = v1
L_0029:
	// line 2461
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SetAutoSwitchEnabled
// Source: ui/app.go:2466 (VA: 0x140a768c0, Size: 384 bytes)
func (r *App) SetAutoSwitchEnabled(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2466
	// line 2468
	// line 2467
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 2468
	// line 2470
	// line 2469
	// line 2471
	v2 := r.Unlock(arg3, arg4, arg5)
	_ = v2
	// line 2472
	// line 700
	// line 2472
	// line 2473
	v3 := arg1.SetOn(arg3, arg4, arg5)
	_ = v3
	// line 2475
	// line 2473
	goto L_0079
	// line 2475
L_0079:
	// line 529
	// line 19
	// line 2475
	if arg1 == nil {
		goto L_0096
	}
	// line 2476
	v4 := arg1.SetEnabled(arg3, arg4, arg5)
	_ = v4
L_0096:
	// line 2478
	return
	// line 2480
	// line 2481
	// line 2482
	// line 2483
	v5 := v4.Unlock(arg3, arg4, arg5)
	_ = v5
	// line 2485
	// line 700
	// line 2485
	// line 2486
	v6 := arg1.SetOn(arg3, arg4, arg5)
	_ = v6
	// line 2489
	// line 2486
	goto L_00e4
	// line 2489
L_00e4:
	// line 2488
	// line 2489
	v7 := arg1.SetEnabled(arg3, arg4, arg5)
	_ = v7
	// line 2493
	v8 := r.Add(1, arg3, arg4, arg5)
	_ = v8
	// line 2494
	goto L_0145
L_0145:
	// line 2524
	return
	// line 2466
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SetAutoSwitchEnabled.func1
// Source: ui/app.go:2494 (VA: 0x140a97240, Size: 768 bytes)
func _App_SetAutoSwitchEnabled_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2494
	// line 2495
	// line 2496
	// line 63
	// line 46
	// line 70
	// line 2497
	// line 2499
	// line 94
	// line 72
	if 1 >= nil {
		goto L_00d7
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(_App_SetAutoSwitchEnabled_func1_deferwrap2, 1, arg5)
	_ = v1
	// line 2500
L_00d7:
	// line 2501
	// line 2502
	// line 2503
	// line 2504
	// line 2505
	// line 2506
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0165
	}
	// line 122
	var recv2 any
	v2 := recv2.rUnlockSlow(-1, 1, _App_SetAutoSwitchEnabled_func1_deferwrap2, arg5)
	_ = v2
L_0165:
	// line 2508
	// line 2504
	// line 2505
	// line 2509
	// line 2517
	// line 2521
	// line 2518
	// line 2520
	// line 2517
	// line 2509
	goto L_022a
	// line 2510
	// line 2511
	// line 2513
	// line 2514
	// line 2511
	goto L_0215
	// line 2513
	// line 2514
L_0215:
	// line 2511
	// line 2512
	// line 2513
	// line 2514
L_022a:
	// line 2517
	// line 2519
	// line 2517
	goto L_0279
	// line 2519
	// line 2520
	// line 2521
	// line 2519
	// line 2517
	// line 2519
	// line 2520
	// line 2521
L_0279:
	// line 2517
	// line 2518
	// line 2519
	// line 2520
	// line 2521
	// line 2522
	// line 2523
	return
	return
	// line 2494
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SetAutoSwitchEnabled.func1.deferwrap1
// Source: ui/app.go:2495 (VA: 0x140a97580, Size: 64 bytes)
func _App_SetAutoSwitchEnabled_func1_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2495
	// line 156
	var recv1 any
	v1 := recv1.Add(-1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 2495
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SetAutoSwitchEnabled.func1.deferwrap2
// Source: ui/app.go:2497 (VA: 0x140a97540, Size: 64 bytes)
func _App_SetAutoSwitchEnabled_func1_deferwrap2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2497
	// line 65
	// line 194
	// line 195
	// line 198
	// line 2497
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).IsCodexAutoSwitchEnabled
// Source: ui/app.go:2527 (VA: 0x140a76a40, Size: 192 bytes)
func (r *App) IsCodexAutoSwitchEnabled(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2527
	// line 2528
	// line 94
	// line 72
	if 1 >= nil {
		goto L_004a
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, 1, arg5)
	_ = v1
	// line 2529
L_004a:
	// line 2530
	return
	return
	// line 2527
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).IsCodexAutoSwitchEnabled.deferwrap1
// Source: ui/app.go:2529 (VA: 0x140a975c0, Size: 64 bytes)
func _App_IsCodexAutoSwitchEnabled_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2529
	// line 120
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0029
	}
	// line 122
	var recv1 any
	v1 := recv1.rUnlockSlow(-1, arg2, arg3, arg4, arg5)
	_ = v1
L_0029:
	// line 2529
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SetCodexAutoSwitchEnabled
// Source: ui/app.go:2534 (VA: 0x140a76b00, Size: 384 bytes)
func (r *App) SetCodexAutoSwitchEnabled(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2534
	// line 2536
	// line 2535
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 2536
	// line 2538
	// line 2537
	// line 2539
	v2 := r.Unlock(arg3, arg4, arg5)
	_ = v2
	// line 2540
	// line 700
	// line 2540
	// line 2541
	v3 := arg1.SetOn(arg3, arg4, arg5)
	_ = v3
	// line 2543
	// line 2541
	goto L_0076
	// line 2543
L_0076:
	// line 269
	// line 19
	// line 2543
	if arg1 == nil {
		goto L_0096
	}
	// line 2544
	v4 := arg1.SetEnabled(arg3, arg4, arg5)
	_ = v4
L_0096:
	// line 2546
	return
	// line 2548
	// line 2549
	// line 2550
	// line 2551
	v5 := v4.Unlock(arg3, arg4, arg5)
	_ = v5
	// line 2553
	// line 700
	// line 2553
	// line 2554
	v6 := arg1.SetOn(arg3, arg4, arg5)
	_ = v6
	// line 2557
	// line 2554
	goto L_00e1
	// line 2557
L_00e1:
	// line 2556
	// line 2557
	v7 := arg1.SetEnabled(arg3, arg4, arg5)
	_ = v7
	// line 2560
	v8 := r.Add(1, arg3, arg4, arg5)
	_ = v8
	// line 2561
	goto L_0142
L_0142:
	// line 2592
	return
	// line 2534
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SetCodexAutoSwitchEnabled.func1
// Source: ui/app.go:2561 (VA: 0x140a97600, Size: 768 bytes)
func _App_SetCodexAutoSwitchEnabled_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2561
	// line 2562
	// line 2563
	// line 63
	// line 46
	// line 70
	// line 2564
	// line 2566
	// line 94
	// line 72
	if 1 >= nil {
		goto L_00d7
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(_App_SetCodexAutoSwitchEnabled_func1_deferwrap2, 1, arg5)
	_ = v1
	// line 2567
L_00d7:
	// line 2568
	// line 2569
	// line 2570
	// line 2571
	// line 2572
	// line 2573
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0165
	}
	// line 122
	var recv2 any
	v2 := recv2.rUnlockSlow(-1, 1, _App_SetCodexAutoSwitchEnabled_func1_deferwrap2, arg5)
	_ = v2
L_0165:
	// line 2575
	// line 2571
	// line 2572
	// line 2576
	// line 2585
	// line 2588
	// line 2589
	// line 2586
	// line 2585
	// line 2587
	// line 2576
	goto L_0244
	// line 2577
	// line 2578
	// line 2580
	// line 2581
	// line 2582
	// line 2578
	goto L_022b
	// line 2580
	// line 2581
	// line 2582
L_022b:
	// line 2578
	// line 2579
	// line 2580
	// line 2581
	// line 2582
L_0244:
	// line 2585
	// line 2587
	// line 2588
	// line 2589
	// line 2585
	// line 2587
	// line 2588
	// line 2589
	// line 2585
	// line 2586
	// line 2587
	// line 2588
	// line 2589
	// line 2590
	// line 2591
	return
	return
	// line 2561
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SetCodexAutoSwitchEnabled.func1.deferwrap1
// Source: ui/app.go:2562 (VA: 0x140a97940, Size: 64 bytes)
func _App_SetCodexAutoSwitchEnabled_func1_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2562
	// line 156
	var recv1 any
	v1 := recv1.Add(-1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 2562
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SetCodexAutoSwitchEnabled.func1.deferwrap2
// Source: ui/app.go:2564 (VA: 0x140a97900, Size: 64 bytes)
func _App_SetCodexAutoSwitchEnabled_func1_deferwrap2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2564
	// line 65
	// line 194
	// line 195
	// line 198
	// line 2564
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).IsMaskAccounts
// Source: ui/app.go:2595 (VA: 0x140a76c80, Size: 192 bytes)
func (r *App) IsMaskAccounts(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2595
	// line 2596
	// line 94
	// line 72
	if 1 >= nil {
		goto L_004a
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, 1, arg5)
	_ = v1
	// line 2597
L_004a:
	// line 2598
	return
	return
	// line 2595
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).IsMaskAccounts.deferwrap1
// Source: ui/app.go:2597 (VA: 0x140a97980, Size: 64 bytes)
func _App_IsMaskAccounts_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2597
	// line 120
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0029
	}
	// line 122
	var recv1 any
	v1 := recv1.rUnlockSlow(-1, arg2, arg3, arg4, arg5)
	_ = v1
L_0029:
	// line 2597
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SetMaskAccounts
// Source: ui/app.go:2602 (VA: 0x140a76d40, Size: 1152 bytes)
func (r *App) SetMaskAccounts(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2602
	// line 2604
	// line 2603
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 2604
	// line 2612
	// line 2613
	// line 2614
	// line 2615
	// line 2616
	// line 2617
	// line 2618
	// line 2619
	v2 := r.Unlock(1, arg3, arg5)
	_ = v2
	// line 2621
	// line 961
	// line 2621
	// line 2622
	v3 := arg1.SetOn(1, arg3, arg5)
	_ = v3
	// line 2631
	// line 2622
	goto L_011c
	// line 2631
L_011c:
	// line 2626
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0155
	}
	// line 74
	v4 := sync.runtime_SemacquireRWMutexR(r, arg3, arg5)
	_ = v4
	// line 2627
	// line 2631
L_0155:
	// line 2627
	goto L_01a7
L_01a7:
	// line 2628
	// line 94
	// line 120
	if -1 >= nil {
		goto L_01f2
	}
	// line 122
	v5 := r.rUnlockSlow(-1, arg5)
	_ = v5
	// line 2636
L_01f2:
	// line 2629
	goto L_0245
	// line 2605
	// line 2606
	v6 := r.Unlock(arg5)
	_ = v6
	// line 2607
	// line 961
	// line 2607
	// line 2608
	v7 := arg1.SetOn(arg5)
	_ = v7
	// line 2610
	return
L_0242:
	// line 2629
L_0245:
	// line 2630
	// line 2629
	// line 2631
	v8 := arg1.SetMasked(arg5)
	_ = v8
	// line 2636
	// line 2629
	// line 2631
	goto L_0242
	// line 2636
	// line 2637
	goto L_0411
L_02c5:
	// line 2645
	v9 := r.Add(1, arg5)
	_ = v9
	// line 2646
	// line 2617
	// line 2618
	// line 2646
	goto L_035c
L_035c:
	// line 2604
	// line 2669
	if arg1 == nil {
		goto L_03cc
	}
	// line 2670
	v10 := i18n.Current(80, arg1)
	_ = v10
	v11 := r.showStatusBar()
	_ = v11
	goto L_03ee
L_03cc:
	// line 2672
	v12 := i18n.Current(v11)
	_ = v12
	v13 := r.showStatusBar()
	_ = v13
L_03ee:
	// line 2674
	v14 := r.autoHideStatusBar(2000000000)
	_ = v14
	// line 2675
	return
L_040e:
	// line 2637
L_0411:
	if 0 >= nil {
		goto L_02c5
	}
	// line 2638
	// line 2637
	// line 2639
	v15 := arg1.SetMasked()
	_ = v15
	// line 2645
	// line 2637
	// line 2639
	goto L_040e
	// line 2602
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SetMaskAccounts.func1
// Source: ui/app.go:2646 (VA: 0x140a979c0, Size: 640 bytes)
func _App_SetMaskAccounts_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2646
	// line 2647
	// line 2646
	// line 2647
	// line 2648
	// line 63
	// line 2646
	// line 46
	// line 70
	// line 2649
	// line 2651
	// line 2649
	// line 2651
	// line 2652
	// line 2660
	// line 2662
	// line 2663
	// line 2664
	// line 2652
	goto L_01be
	// line 2653
	// line 2654
	// line 2655
	// line 2656
	// line 2657
	// line 2654
	goto L_01af
	// line 2655
	// line 2656
	// line 2657
L_01af:
	// line 2654
	// line 2655
	// line 2656
	// line 2657
L_01be:
	// line 2660
	// line 2662
	// line 2663
	// line 2664
	// line 2662
	// line 2660
	// line 2662
	// line 2663
	// line 2664
	// line 2660
	// line 2661
	// line 2662
	// line 2663
	// line 2664
	// line 2665
	// line 2666
	return
	return
	// line 2646
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SetMaskAccounts.func1.deferwrap1
// Source: ui/app.go:2647 (VA: 0x140a97c80, Size: 64 bytes)
func _App_SetMaskAccounts_func1_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2647
	// line 156
	var recv1 any
	v1 := recv1.Add(-1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 2647
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SetMaskAccounts.func1.deferwrap2
// Source: ui/app.go:2649 (VA: 0x140a97c40, Size: 64 bytes)
func _App_SetMaskAccounts_func1_deferwrap2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2649
	// line 65
	// line 194
	// line 195
	// line 198
	// line 2649
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).ToggleMaskAccounts
// Source: ui/app.go:2678 (VA: 0x140a771c0, Size: 64 bytes)
func (r *App) ToggleMaskAccounts(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2678
	// line 2680
	// line 2679
	v1 := r.IsMaskAccounts(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := r.SetMaskAccounts(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 2680
	return
	// line 2678
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).updateUI
// Source: ui/app.go:2683 (VA: 0x140a77200, Size: 5056 bytes)
func (r *App) updateUI(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2683
	// line 2684
	if arg1 == nil {
		goto L_03b8
	}
	// line 19
	// line 2684
	// line 2687
	// line 2684
	// line 63
	if 1 != nil {
		goto L_0088
	}
	// line 46
	// line 70
	// line 2688
	// line 2690
L_0088:
	// line 2688
	// line 2690
	// line 80
	// line 1298
	// line 2690
	goto L_00f3
	// line 1297
	// line 2690
	goto L_00f3
	goto L_00f3
L_00f3:
	if 0 != nil {
		goto L_038b
	}
	// line 2694
	v1 := r.Lock(arg1, arg3, arg5)
	_ = v1
	// line 2695
	goto L_0142
L_0142:
	// line 2697
	// line 2696
	// line 2697
	// line 2699
	// line 2698
	// line 2699
	// line 2700
	// line 2701
	goto L_0190
	// line 2703
L_0190:
	// line 2696
	// line 2706
	// line 2707
	// line 2708
	// line 2710
	v2 := r.Unlock()
	_ = v2
	// line 2711
	// line 2712
	v3 := arg1.SetOverview()
	_ = v3
	// line 2715
	// line 2718
	// line 2719
	v4 := r.renderServerStatusLabel()
	_ = v4
	// line 2723
	// line 2715
	// line 2727
	// line 2723
	// line 2724
	goto L_02c9
L_02c9:
	// line 2726
	// line 2727
	// line 2728
	goto L_0f12
	// line 2726
	goto L_03e0
L_038b:
	// line 2691
	// line 21
	var recv5 any
	v5 := recv5.requestSessionSyncWithCapture()
	_ = v5
	// line 2692
	return
L_03b8:
	// line 2685
	return
L_03c1:
	// line 2797
	return
L_03e0:
	// line 2753
	// line 2755
	goto L_0d2f
	// line 2767
	// line 2772
	// line 2773
	// line 2774
	goto L_0740
	// line 2768
	// line 2769
	v6 := i18n.Current()
	_ = v6
	// line 64
	v7 := new(struct{})
	_ = v7
	// line 65
	goto L_0530
L_0530:
	// line 64
	// line 65
	// line 66
	// line 67
	// line 70
	// line 153
	// line 26
	// line 30
	// line 2770
	goto L_05d5
L_05d5:
	// line 103
	// line 12
	goto L_0641
L_0641:
	// line 2770
	goto L_0692
L_0692:
L_06d2:
	// line 2789
	v8 := r.Refresh()
	_ = v8
	// line 2790
	// line 2791
	var recv9 any
	v9 := recv9.Refresh()
	_ = v9
	// line 2794
L_0702:
	v10 := r.refreshGridCardHeightLocked()
	_ = v10
	// line 2797
	// line 2794
	goto L_03c1
L_070f:
	// line 2784
	// line 2774
L_0740:
	// line 2777
	// line 2774
	// line 2776
	goto L_0830
	// line 2777
	var recv11 any
	v11 := recv11.Get()
	_ = v11
	// line 2779
L_0830:
	v12 := r.DiscoveredModels()
	_ = v12
	goto L_08a0
L_08a0:
	goto L_08f2
L_08f2:
	goto L_097a
L_097a:
	goto L_09e0
L_09e0:
	// line 2780
	// line 2781
	v13 := v11.SetMasked(1, 16)
	_ = v13
	// line 2783
	// line 2776
	// line 2783
	// line 2784
	// line 2783
	goto L_0b4e
	// line 2776
	// line 2784
	// line 2783
L_0b4e:
	// line 2784
	if arg7 < 0 {
		goto L_0b97
	}
	goto L_0c04
L_0b97:
	// line 2774
	// line 2784
	// line 2776
	// line 2784
	// line 2774
L_0c04:
	// line 2784
	goto L_070f
	// line 2786
	// line 2787
	// line 2789
	// line 2787
	goto L_06d2
	// line 2761
	var recv14 any
	v14 := recv14.UpdateQuota()
	_ = v14
	// line 2755
	// line 2757
	// line 2715
	// line 2755
	// line 2753
L_0d2f:
	// line 2755
	// line 2758
	// line 2755
	// line 2757
	goto L_0e0e
	// line 2758
	var recv15 any
	v15 := recv15.Get()
	_ = v15
	// line 2715
	// line 2755
	// line 2760
	// line 2753
	// line 2755
	// line 2760
L_0e0e:
	var recv16 any
	v16 := recv16.UpdateState()
	_ = v16
	// line 2761
	goto L_0f05
	// line 2753
	// line 2763
	// line 2764
	v17 := r.Refresh()
	_ = v17
	// line 2794
	// line 2797
	// line 2764
	goto L_0702
L_0f05:
	// line 2761
	// line 2760
L_0f0f:
	// line 2728
L_0f12:
	// line 2729
	// line 2728
	// line 2730
	goto L_0f75
L_0f75:
	// line 2741
	// line 2728
	// line 2730
	goto L_0f0f
	// line 2733
	// line 2734
	// line 2735
	goto L_1075
L_102d:
	// line 2745
	// line 2735
	// line 2755
	// line 2735
L_1075:
	// line 2736
	// line 2737
	// line 2741
	// line 2744
	// line 2741
	// line 2744
	if 0 < 0 {
		goto L_1159
	}
	// line 2745
	// line 2744
	goto L_119e
L_1159:
	// line 2736
	// line 2744
	// line 2735
	// line 2745
	// line 2741
L_119e:
	// line 2744
	// line 2745
	if 0 < nil {
		goto L_11e6
	}
	goto L_1267
L_11e6:
	// line 2735
	// line 2745
	// line 2741
	// line 2735
L_1267:
	// line 2745
	// line 2735
	// line 2745
	goto L_102d
	// line 2749
	// line 2755
	// line 2735
	// line 2748
	// line 2749
	// line 2748
	// line 2749
	// line 2739
	goto L_12ee
L_12ee:
	// line 2747
	if 1 == nil {
		goto L_1362
	}
	// line 2735
	// line 2747
	// line 2748
	// line 2749
	goto L_136a
L_1362:
	// line 2757
L_136a:
	// line 2753
	// line 2715
	goto L_03e0
	// line 2741
	return
	// line 2683
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).updateUI.deferwrap1
// Source: ui/app.go:2688 (VA: 0x140a97dc0, Size: 64 bytes)
func _App_updateUI_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2688
	// line 65
	// line 194
	// line 195
	// line 198
	// line 2688
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).updateUI.func1
// Source: ui/app.go:2779 (VA: 0x140a97cc0, Size: 192 bytes)
func _App_updateUI_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2779
	goto L_0070
L_0070:
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).updateUI.func1.gowrap1
// Source: ui/app.go:2779 (VA: 0x140a97d80, Size: 64 bytes)
func _App_updateUI_func1_gowrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2779
	v1 := arg3.ToggleAccountStatus(arg4, arg5)
	_ = v1
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).showStatusBar
// Source: ui/app.go:2800 (VA: 0x140a785c0, Size: 320 bytes)
func (r *App) showStatusBar(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2800
	// line 2801
	// line 19
	// line 2801
	// line 2804
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 2805
	// line 2806
	// line 2810
	// line 2811
	// line 86
	// line 89
	v2 := time.stopTimer(arg2, arg3, arg4, arg5)
	_ = v2
	// line 2812
	goto L_009d
L_009d:
	goto L_00ad
	// line 2815
L_00ad:
	v3 := arg1.SetText(arg2, arg3, arg5)
	_ = v3
	// line 2816
	v4 := r.renderFooter(arg2, arg3, arg5)
	_ = v4
	// line 2817
	v5 := r.Unlock(arg2, arg3, arg5)
	_ = v5
	// line 2818
	return
	// line 2807
	v6 := v5.Unlock(arg2, arg3, arg5)
	_ = v6
	// line 2808
	return
	// line 2802
	return
	// line 87
	// line 2800
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).clearStatusBar
// Source: ui/app.go:2821 (VA: 0x140a78700, Size: 160 bytes)
func (r *App) clearStatusBar(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2821
	// line 2822
	// line 19
	// line 2822
	// line 2825
	v1 := r.Lock(arg1, arg3, arg4, arg5)
	_ = v1
	// line 2826
	// line 2827
	// line 2831
	v2 := arg3.SetText(arg4, arg5)
	_ = v2
	// line 2832
	v3 := r.renderFooter(arg3, arg4, arg5)
	_ = v3
	// line 2833
	v4 := r.Unlock(arg3, arg4, arg5)
	_ = v4
	// line 2834
	return
	// line 2828
	v5 := v4.Unlock(arg3, arg4, arg5)
	_ = v5
	// line 2829
	return
	// line 2823
	return
	// line 2821
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).autoHideStatusBar
// Source: ui/app.go:2837 (VA: 0x140a787a0, Size: 320 bytes)
func (r *App) autoHideStatusBar(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2837
	// line 2838
	// line 19
	// line 2838
	// line 2841
	v1 := r.Lock(arg1, arg3, arg4, arg5)
	_ = v1
	// line 2842
	// line 2843
	// line 86
	// line 89
	v2 := time.stopTimer(r, arg3, arg4, arg5)
	_ = v2
	// line 2845
	// line 2846
	goto L_00a6
L_00a6:
	v3 := time.AfterFunc(arg1, 24, arg3, arg4, arg5)
	_ = v3
	goto L_00ed
L_00ed:
	// line 2857
	v4 := r.Unlock(arg3, arg4, arg5)
	_ = v4
	// line 2858
	return
	// line 2839
	return
	// line 87
	// line 2837
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).autoHideStatusBar.func1
// Source: ui/app.go:2846 (VA: 0x140a97e00, Size: 128 bytes)
func _App_autoHideStatusBar_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2846
	// line 2847
	goto L_005d
L_005d:
	v1 := fyne.Do(24, arg3, arg5)
	_ = v1
	// line 2856
	return
	// line 2846
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).autoHideStatusBar.func1.1
// Source: ui/app.go:2847 (VA: 0x140a97e80, Size: 128 bytes)
func _App_autoHideStatusBar_func1_1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2847
	// line 2848
	// line 2847
	// line 2848
	v1 := arg1.Lock(arg3, arg4, arg5)
	_ = v1
	// line 19
	// line 2849
	goto L_004c
L_004c:
	// line 2850
	v2 := arg3.Unlock(arg4, arg5)
	_ = v2
	// line 2849
	// line 2851
	// line 2852
	return
	// line 2854
	v3 := arg3.clearStatusBar(arg4, arg5)
	_ = v3
	// line 2855
	return
	// line 2847
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).forceRebuildCards
// Source: ui/app.go:2862 (VA: 0x140a788e0, Size: 224 bytes)
func (r *App) forceRebuildCards(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2862
	// line 63
	// line 46
	// line 63
	// line 2863
	// line 63
	// line 46
	// line 70
	// line 198
	// line 2864
	// line 2866
	// line 2864
	// line 2865
	// line 65
	// line 194
	// line 195
	// line 198
	// line 2866
	v1 := r.updateUI(arg1, arg2, arg3, -1, arg5)
	_ = v1
	// line 2867
	return
	// line 2862
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).Logo
// Source: ui/app.go:2871 (VA: 0x140a789c0, Size: 32 bytes)
func (r *App) Logo(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 2871
	return
}

// Symbol: as-auto-switcher/ui.(*App).Sidebar
// Source: ui/app.go:2876 (VA: 0x140a789e0, Size: 32 bytes)
func (r *App) Sidebar(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 2876
	return
}

// Symbol: as-auto-switcher/ui.(*App).TitleLabel
// Source: ui/app.go:2881 (VA: 0x140a78a00, Size: 32 bytes)
func (r *App) TitleLabel(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 2881
	return
}

// Symbol: as-auto-switcher/ui.(*App).TopSection
// Source: ui/app.go:2886 (VA: 0x140a78a20, Size: 32 bytes)
func (r *App) TopSection(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 2886
	return
}

// Symbol: as-auto-switcher/ui.(*App).Toolbar
// Source: ui/app.go:2891 (VA: 0x140a78a40, Size: 32 bytes)
func (r *App) Toolbar(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 2891
	return
}

// Symbol: as-auto-switcher/ui.(*App).SetCodexServices
// Source: ui/app.go:2900 (VA: 0x140a78a60, Size: 352 bytes)
func (r *App) SetCodexServices(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2900
	// line 2908
	// line 2901
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 2902
	// line 2903
	// line 2904
	// line 2902
	goto L_00ab
	// line 2903
	// line 2904
	// line 2902
	// line 2903
	// line 2904
L_00ab:
	// line 2902
	// line 2903
	// line 2904
	// line 2905
	v2 := r.Unlock(arg3, arg5, arg2)
	_ = v2
	// line 2907
	v3 := r.wireCodexCallbacks(arg5, arg3, arg2)
	_ = v3
	// line 2908
	// line 2909
	v4 := r.RefreshCodexCards(arg5, arg3, arg2)
	_ = v4
	// line 2911
	return
	// line 2900
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).SetCodexServicesWithReloader
// Source: ui/app.go:2914 (VA: 0x140a78bc0, Size: 416 bytes)
func (r *App) SetCodexServicesWithReloader(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2914
	// line 2923
	// line 2915
	v1 := r.Lock(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 2916
	// line 2917
	// line 2918
	// line 2919
	// line 2916
	goto L_00cc
	// line 2917
	// line 2918
	// line 2919
	// line 2916
	// line 2917
	// line 2918
	// line 2919
L_00cc:
	// line 2916
	// line 2917
	// line 2918
	// line 2919
	// line 2920
	v2 := r.Unlock(arg8, arg7, arg2, arg3, arg5)
	_ = v2
	// line 2922
	v3 := r.wireCodexCallbacks(arg7, arg2, arg3, arg5)
	_ = v3
	// line 2923
	// line 2924
	v4 := r.RefreshCodexCards(arg7, arg2, arg3, arg5)
	_ = v4
	// line 2926
	return
	// line 2914
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).InitDefaultCodexEngine
// Source: ui/app.go:2930 (VA: 0x140a78d60, Size: 7392 bytes)
func (r *App) InitDefaultCodexEngine(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2930
	// line 2932
	// line 2930
	// line 2931
	v1 := store.NewAccountStore(arg2, arg3, arg4, arg5)
	_ = v1
	// line 2932
	if arg2 != nil {
		goto L_0227
	}
	// line 2931
	// line 2935
	v2 := connector_codex.ResolveDesktopPaths(arg2, arg3, arg4, arg5)
	_ = v2
	// line 2936
	// line 2939
	v3 := context.WithCancel(v2, arg2, arg3, arg4, arg5)
	_ = v3
	// line 2940
	v4 := ipc.NewClient(v3, arg3, arg4, arg5)
	_ = v4
	// line 2941
	// line 2942
	// line 2948
	v5 := automation_codex.NewSwitchGate(arg3, arg4, arg5)
	_ = v5
	// line 2949
	// line 43
	// line 105
	v6 := reloader.NewWindowsChatGPTLifecycle(arg3, arg4, arg5)
	_ = v6
	// line 2950
	v7 := r.Lock(arg3, arg4, arg5)
	_ = v7
	// line 2951
	if v6 == nil {
		goto L_01f4
	}
	goto L_1c65
L_01f4:
	// line 105
	// line 2951
	goto L_0273
	// line 2937
	// line 3078
	// line 2937
	// line 3078
	return
L_0227:
	// line 2933
	// line 3078
	// line 2933
	// line 3078
	return
	// line 2942
	// line 3078
	return
L_0273:
	// line 2951
	goto L_02b4
L_02b4:
	// line 2952
	v8 := r.Unlock(arg5)
	_ = v8
	// line 2953
	// line 23
	// line 36
	// line 28
	// line 24
	goto L_0310
L_0310:
	// line 2954
	v9 := manager_codex.NewOAuthManager(arg5)
	_ = v9
	// line 2957
	// line 2954
	// line 2960
	// line 2951
	// line 2960
	// line 2974
	// line 2960
	goto L_03e9
	// line 2972
	// line 2960
	// line 2972
	// line 2951
L_03e9:
	// line 2960
	// line 2972
	// line 2973
	// line 2974
	if v6 == nil {
		goto L_04a7
	}
	goto L_1c1e
	// line 2958
	// line 3078
	// line 2958
	// line 3078
	return
L_04a7:
	// line 2974
	// line 2973
	v10 := reloader.NewSessionReloader(v1, r)
	_ = v10
	// line 2976
	// line 2981
	// line 21
	// line 2981
	goto L_0657
L_0657:
	// line 27
	goto L_06b0
L_06b0:
	// line 2981
	if v10 == nil {
		goto L_07ad
	}
	goto L_1bc5
	// line 2976
	// line 2977
	// line 2978
	// line 3078
	// line 2978
	// line 3078
	return
L_07ad:
	// line 2981
	goto L_0855
L_0855:
	v11 := switching.NewService(r, 72, v5)
	_ = v11
	// line 2982
	// line 2981
	// line 2985
	// line 2991
	// line 2992
	// line 2981
	// line 2992
	if v10 == nil {
		goto L_09ca
	}
	goto L_1b78
	// line 2983
	// line 3078
	// line 2983
	// line 3078
	return
L_09ca:
	// line 2992
	// line 2991
	v12 := manager_codex.NewAccountManager(_App_InitDefaultCodexEngine_func3, v10)
	_ = v12
	// line 2994
	if _App_InitDefaultCodexEngine_func3 != nil {
		goto L_169f
	}
	// line 2991
	// line 2997
	// line 2998
	// line 2997
	// line 2998
	v13 := fmt.Sprintf("Codex session sync note: %v", 27, 1)
	_ = v13
	// line 2961
	goto L_0b6b
L_0b6b:
	v14 := fyne.Do(24, r, 1)
	_ = v14
	// line 3001
	// line 3002
	// line 3001
	goto L_0bd6
	// line 3002
	// line 3001
	// line 3002
L_0bd6:
	// line 3001
	// line 3002
	// line 3003
	// line 3004
	// line 3007
	// line 131
	v15 := filepath.join(v14, 2, 4)
	_ = v15
	// line 3007
	v16 := telemetry_codex.NewQuotaCacheWithDir(v15, 2, 4)
	_ = v16
	goto L_0c98
L_0c98:
	// line 3008
	// line 3004
	// line 3011
	v17 := time.Now(v16, 2, 4)
	_ = v17
	v18 := v1.LoadFromDisk(v17, 2)
	_ = v18
	if v18 == nil {
		goto L_0d75
	}
	// line 3012
	if v18 == nil {
		goto L_0cf8
	}
L_0cf8:
	// line 408
	var recv19 any
	v19 := recv19.output(2, v17)
	_ = v19
L_0d75:
	// line 3014
	v20 := time.Now(v19, 2, v17)
	_ = v20
	v21 := v20.PruneDailyLogs(2)
	_ = v21
	// line 3015
	// line 408
	var recv22 any
	v22 := recv22.output(2)
	_ = v22
	// line 3017
	// line 57
	// line 55
	v23 := connector_codex.NewTokenRefresherWithOptions(48, 35, "app_EMoamEEZ73f0CkXaXp7hrann", 28, 2)
	_ = v23
	// line 3017
	// line 40
	v24 := telemetry_codex.NewQuotaClientWithOptions("https://chatgpt.com/backend-api/wham/usage", 42, v1, v23)
	_ = v24
	// line 124
	if v24 != 15000000000 {
		goto L_1b65
	}
	// line 40
	// line 3018
	// line 471
	v25 := filepath.Dir(v1, v23)
	_ = v25
	// line 3018
	// line 131
	v26 := filepath.join(v25, 2, v1, v23)
	_ = v26
	// line 62
	if v1 == nil {
		goto L_1027
	}
	// line 3018
	// line 62
	// line 131
	// line 3018
	// line 65
	v27 := new(struct{})
	_ = v27
	goto L_0fee
L_0fee:
	// line 3018
	goto L_106c
L_1027:
	// line 63
	// line 65
	// line 62
	// line 45
	// line 3018
L_106c:
	goto L_109a
L_109a:
	// line 3019
	if 1 != nil {
		goto L_1643
	}
	// line 3022
	// line 3023
	// line 39
	// line 3023
	// line 39
	// line 62
	// line 39
	if v1 == nil {
		goto L_11b9
	}
	// line 3018
	// line 3023
	// line 45
	v28 := new(struct{})
	_ = v28
	goto L_1188
L_1188:
	// line 3023
	goto L_1200
L_11b9:
	// line 40
	// line 65
	// line 62
	// line 3045
	// line 3023
L_1200:
	// line 3024
	if 1 != nil {
		goto L_1615
	}
	// line 3023
	// line 3027
	// line 3028
	goto L_126a
L_126a:
	goto L_12b9
L_12b9:
	goto L_1308
L_1308:
	// line 105
	// line 106
	// line 108
	// line 109
	// line 111
	v29 := new(struct{})
	_ = v29
	// line 3027
	// line 111
	// line 3027
	// line 111
	// line 3027
	// line 3033
	// line 3036
	goto L_14c8
L_14c8:
	// line 3035
	// line 33
	// line 35
	goto L_1510
L_1510:
	// line 33
	// line 35
	// line 36
	// line 3043
	// line 3053
	// line 131
	v30 := filepath.join(32, 2)
	_ = v30
	// line 3055
	// line 62
	// line 3045
	if v1 == nil {
		goto L_1605
	}
	goto L_1aff
L_1605:
	// line 2981
	// line 3045
	goto L_16cd
L_1615:
	// line 3025
	// line 3078
	// line 3025
	// line 3078
	return
L_1643:
	// line 3020
	// line 3078
	// line 3020
	// line 3078
	return
	// line 3009
	// line 3078
	// line 3009
	// line 3078
	return
L_169f:
	// line 2995
	// line 3078
	// line 2995
	// line 3078
	return
L_16cd:
	// line 3045
	// line 3046
	if v10 == nil {
		goto L_16fd
	}
	goto L_1aac
L_16fd:
	// line 3047
	// line 3048
	// line 3049
	// line 3050
	// line 3051
	// line 3052
	// line 3053
	// line 3054
	goto L_1810
L_1810:
	// line 3055
	goto L_185f
L_185f:
	// line 3044
	v31 := automation_codex.NewAutomationController(r)
	_ = v31
	// line 3059
	v32 := r.Lock()
	_ = v32
	// line 3060
	goto L_1939
L_1939:
	// line 3061
	// line 3062
	v33 := r.Unlock()
	_ = v33
	// line 3061
	// line 3064
	// line 3065
	v34 := v31.SetEnabled(1)
	_ = v34
	goto L_197f
	// line 3067
	v35 := v31.SetEnabled()
	_ = v35
L_197f:
	// line 3069
	// line 3070
	// line 3071
	// line 3069
	goto L_19fb
	// line 3070
	// line 3071
	// line 3069
	// line 3070
	// line 3071
L_19fb:
	// line 3069
	// line 3070
	// line 3071
	// line 3072
	v36 := v31.Start(v3, arg2, v4)
	_ = v36
	// line 3073
	// line 3075
	v37 := r.wireCodexCallbacks(arg2, v4)
	_ = v37
	// line 3076
	v38 := r.SetCodexServices(v12, v9)
	_ = v38
	// line 3077
	// line 3078
	// line 3077
	// line 3078
	return
L_1aac:
	// line 3046
	// line 3053
	// line 3046
	// line 3053
	// line 3046
	goto L_16fd
	goto L_16fd
L_1aff:
	// line 3045
	// line 2981
	// line 3053
	// line 3045
	// line 3053
	// line 3045
	goto L_16cd
	// line 2981
	// line 3045
	goto L_16cd
L_1b65:
	// line 124
L_1b78:
	// line 2992
	// line 2991
	// line 2992
	goto L_09ca
	goto L_09ca
L_1bc5:
	// line 2981
	// line 27
	// line 2981
	goto L_07ad
	goto L_07ad
L_1c1e:
	// line 2974
	// line 2973
	// line 2974
	goto L_04a7
	goto L_04a7
L_1c65:
	// line 2951
	goto L_0273
	goto L_0273
	// line 2930
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).InitDefaultCodexEngine.func1
// Source: ui/app.go:2942 (VA: 0x140a98340, Size: 96 bytes)
func _App_InitDefaultCodexEngine_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2942
	// line 2943
	// line 2942
	// line 2944
	// line 2945
	v1 := arg1.Close(arg3, arg4, arg5)
	_ = v1
	// line 2947
	return
	// line 2942
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).InitDefaultCodexEngine.func2
// Source: ui/app.go:2960 (VA: 0x140a98180, Size: 256 bytes)
func _App_InitDefaultCodexEngine_func2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2960
	// line 2961
	goto L_00ba
L_00ba:
	v1 := fyne.Do(24, arg3, arg4, arg5)
	_ = v1
	// line 2971
	return
	// line 2960
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).InitDefaultCodexEngine.func2.func1
// Source: ui/app.go:2961 (VA: 0x140a98060, Size: 224 bytes)
func _App_InitDefaultCodexEngine_func2_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2961
	// line 2962
	// line 2961
	// line 2962
	v1 := arg1.Load(arg3, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_00b2
	}
	// line 2965
	v2 := arg3.IsMaskAccounts(arg4, arg5)
	_ = v2
	if v2 != nil {
		goto L_004b
	}
	// line 2968
	// line 2965
	goto L_0087
L_004b:
	// line 2966
L_0087:
	// line 2968
	v3 := arg3.showStatusBar(arg4, arg5)
	_ = v3
	// line 2969
	var recv4 any
	v4 := recv4.autoHideStatusBar(5000000000, arg3, arg4, arg5)
	_ = v4
	// line 2970
	return
L_00b2:
	// line 2963
	return
	// line 2961
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).InitDefaultCodexEngine.func2.1
// Source: ui/app.go:2961 (VA: 0x140a98280, Size: 192 bytes)
func _App_InitDefaultCodexEngine_func2_1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2961
	// line 2962
	// line 19
	// line 2962
	// line 2961
	// line 2965
	v1 := arg1.IsMaskAccounts(arg3, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_0042
	}
	// line 2968
	// line 2965
	goto L_007e
L_0042:
	// line 2966
L_007e:
	// line 2968
	v2 := arg3.showStatusBar(arg4, arg5)
	_ = v2
	// line 2969
	var recv3 any
	v3 := recv3.autoHideStatusBar(5000000000, arg3, arg4, arg5)
	_ = v3
	// line 2970
	return
	// line 2963
	return
	// line 2961
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).InitDefaultCodexEngine.func3
// Source: ui/app.go:2985 (VA: 0x140a98140, Size: 64 bytes)
func _App_InitDefaultCodexEngine_func3(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 2985
	// line 2986
	// line 2985
	// line 2987
	v1 := arg1.Close(arg3, arg4, arg5)
	_ = v1
	// line 2989
	return
	// line 2985
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).InitDefaultCodexEngine.func4
// Source: ui/app.go:3036 (VA: 0x140a97f40, Size: 192 bytes)
func _App_InitDefaultCodexEngine_func4(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 3036
	// line 3041
	// line 3036
	// line 3037
	goto L_0070
L_0070:
	v1 := fyne.Do(32, arg1, arg3, arg4, arg5)
	_ = v1
	// line 3041
	return
	// line 3036
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).InitDefaultCodexEngine.func4.1
// Source: ui/app.go:3037 (VA: 0x140a98000, Size: 96 bytes)
func _App_InitDefaultCodexEngine_func4_1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 3037
	// line 3038
	v1 := arg3.showStatusBar(arg4, arg5)
	_ = v1
	// line 3039
	var recv2 any
	v2 := recv2.autoHideStatusBar(-294967296, arg3, arg4, arg5)
	_ = v2
	// line 3040
	return
	// line 3037
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).InitDefaultCodexEngine.func5
// Source: ui/app.go:3055 (VA: 0x140a97f00, Size: 64 bytes)
func _App_InitDefaultCodexEngine_func5(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 3055
	// line 3056
	v1 := arg1.RefreshCodexCardsAsync(arg2, arg3, arg4, arg5)
	_ = v1
	// line 3057
	return
	// line 3055
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).wireCodexCallbacks
// Source: ui/app.go:3080 (VA: 0x140a7aa40, Size: 1152 bytes)
func (r *App) wireCodexCallbacks(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 3080
	// line 72
	// line 3081
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0047
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v1
	// line 3082
L_0047:
	// line 3083
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0076
	}
	// line 122
	v2 := r.rUnlockSlow(-1, arg3, arg4, arg5)
	_ = v2
	// line 3090
	// line 3085
L_0076:
	// line 3100
	// line 3090
	goto L_00e4
L_00e4:
	// line 3091
	goto L_0132
L_0132:
	// line 3092
	goto L_017e
L_017e:
	// line 3093
	goto L_01ca
L_01ca:
	// line 3094
	goto L_0219
L_0219:
	// line 3095
	goto L_0268
L_0268:
	// line 3096
	goto L_02b7
L_02b7:
	// line 3097
	goto L_0306
L_0306:
	// line 3098
	goto L_0355
L_0355:
	// line 3099
	goto L_03a4
L_03a4:
	// line 3100
	goto L_03f3
L_03f3:
	// line 119
	// line 3089
	// line 119
	// line 120
	v3 := arg3.SetCallbacks(arg4, arg5)
	_ = v3
	// line 3102
	return
	// line 3086
	return
	// line 3080
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).handleCodexQuotaComplete
// Source: ui/app.go:3104 (VA: 0x140a7aec0, Size: 384 bytes)
func (r *App) handleCodexQuotaComplete(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 3104
	// line 72
	// line 3105
	v1 := r.onCodexQuotaComplete(3, arg3, arg4, arg5)
	_ = v1
	// line 3106
	// line 94
	// line 72
	if 1 >= nil {
		goto L_00b9
	}
	// line 74
	v2 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v2
	// line 3107
L_00b9:
	// line 3109
	// line 3108
	// line 94
	// line 120
	if -1 < nil {
		goto L_00e9
	}
	// line 3108
	// line 120
	goto L_0108
L_00e9:
	// line 3108
	// line 122
	v3 := r.rUnlockSlow(-1, arg3, arg5)
	_ = v3
	// line 3108
	// line 3110
L_0108:
	// line 3111
	goto L_0152
L_0152:
	// line 3115
	return
	// line 3104
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).handleCodexQuotaComplete.func1
// Source: ui/app.go:3111 (VA: 0x140a983a0, Size: 64 bytes)
func _App_handleCodexQuotaComplete_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 3111
	// line 3112
	v1 := arg1.OnTelemetryUpdate(arg2, arg3, arg4, arg5)
	_ = v1
	// line 3113
	return
	// line 3111
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).handleCodexAutomationStatus
// Source: ui/app.go:3117 (VA: 0x140a7b040, Size: 384 bytes)
func (r *App) handleCodexAutomationStatus(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 3117
	// line 3118
	// line 19
	// line 3118
	// line 3119
	return
	// line 3118
	// line 3123
	v1 := r.IsMaskAccounts(4919417621986236243, arg3, arg4, arg5)
	_ = v1
	if v1 != nil {
		goto L_0075
	}
	// line 3127
	// line 3123
	goto L_008b
L_0075:
	// line 3124
L_008b:
	// line 3127
	v2 := new(struct{})
	_ = v2
	v3 := fyne.Do(v2, arg3, arg5)
	_ = v3
	// line 3174
	return
	// line 3117
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).handleCodexAutomationStatus.func1
// Source: ui/app.go:3127 (VA: 0x140a983e0, Size: 1728 bytes)
func _App_handleCodexAutomationStatus_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 3127
	// line 3128
	// line 19
	// line 3128
	// line 3127
	// line 3131
	// line 3148
	// line 3159
	// line 3160
	// line 3163
	// line 3127
	// line 3163
	// line 17
	goto L_00c7
	// line 3163
	// line 17
	// line 3166
	// line 502
	// line 3163
L_00c7:
	// line 502
	// line 3163
	goto L_010f
	// line 17
	goto L_010f
	// line 3163
	// line 17
	// line 3166
	// line 502
	// line 3163
L_010f:
	goto L_01a0
	// line 1264
	v1 := strings.Index("Gửi prompt thất bại", 25)
	_ = v1
	// line 63
	// line 3163
	if v1 < nil {
		goto L_015e
	}
	// line 3166
	// line 3163
	goto L_01a0
L_015e:
	// line 1264
	v2 := strings.Index("Vui lòng bấm gửi tiếp", 28)
	_ = v2
	// line 63
	// line 3166
L_01a0:
	// line 3163
	// line 3164
	return
	// line 3166
	v3 := fmt.Sprintf("[Codex] %s", 10, 1)
	_ = v3
	v4 := v3.showStatusBar(1)
	_ = v4
	// line 3167
	var recv5 any
	v5 := recv5.autoHideStatusBar(-1294967296, 1)
	_ = v5
	goto L_0685
	// line 3161
	return
	// line 3152
	// line 3153
	// line 17
	// line 3153
	// line 17
	goto L_026e
L_026e:
	// line 502
	// line 3153
	if 0 == nil {
		goto L_027b
	}
	// line 3154
	return
L_027b:
	// line 3156
	v6 := fmt.Sprintf("❌ [Codex] %s", 14, 1)
	_ = v6
	v7 := v6.showStatusBar(1)
	_ = v7
	// line 3157
	var recv8 any
	v8 := recv8.autoHideStatusBar(5000000000, 1)
	_ = v8
	goto L_0685
	// line 3131
	// line 3148
	// line 3149
	v9 := fmt.Sprintf("⚠️ [Codex] %s", 17, 1)
	_ = v9
	v10 := v9.showStatusBar(1)
	_ = v10
	// line 3150
	var recv11 any
	v11 := recv11.autoHideStatusBar(5000000000, 1)
	_ = v11
	goto L_0685
	// line 3131
	// line 3138
	// line 3132
	// line 3133
	goto L_045d
L_045d:
	// line 3134
	v12 := v11.presentCodexSwitchResult(1)
	_ = v12
	// line 3136
	var recv13 any
	v13 := recv13.RefreshCodexCardsAsync(1)
	_ = v13
	goto L_0685
	// line 3138
	// line 3139
	v14 := fmt.Sprintf("⏳ [Codex] %s", 14, 1)
	_ = v14
	v15 := v14.showStatusBar(1)
	_ = v15
	goto L_0685
	// line 3141
	// line 3142
	v16 := fmt.Sprintf("🔍 [Codex] %s", 15, 1)
	_ = v16
	v17 := v16.showStatusBar(1)
	_ = v17
	goto L_0685
	// line 3144
	// line 3145
	v18 := v17.showStatusBar("⚠️ Không có tài khoản để chuyển.", 46, 1)
	_ = v18
	// line 3146
	var recv19 any
	v19 := recv19.autoHideStatusBar(5000000000, 46, 1)
	_ = v19
	goto L_0685
	// line 3170
	v20 := fmt.Sprintf("[Codex] %s", 10, 1)
	_ = v20
	v21 := v20.showStatusBar(1)
	_ = v21
	// line 3171
	var recv22 any
	v22 := recv22.autoHideStatusBar(-1294967296, 1)
	_ = v22
L_0685:
	// line 3173
	return
	// line 3129
	return
	// line 3127
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).ShowCodexAddModal
// Source: ui/app.go:3186 (VA: 0x140a7b1c0, Size: 448 bytes)
func (r *App) ShowCodexAddModal(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 3186
	// line 3187
	if r == nil {
		goto L_019d
	}
	// line 3190
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0057
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v1
	// line 3191
L_0057:
	// line 3192
	// line 3193
	// line 94
	// line 120
	if -1 >= nil {
		goto L_00b6
	}
	// line 3192
	// line 3191
	// line 122
	v2 := r.rUnlockSlow(-1)
	_ = v2
	// line 3199
	// line 3195
	// line 3202
L_00b6:
	// line 3195
	// line 3199
	// line 415
	// line 19
	// line 3199
	// line 3200
	return
	// line 3202
	// line 3203
	goto L_012c
L_012c:
	// line 3202
	// line 3203
	// line 3204
	goto L_0176
L_0176:
	var recv3 any
	v3 := recv3.SetOnSuccess(16, r)
	_ = v3
	// line 3208
	v4 := r.Show()
	_ = v4
	// line 3209
	return
	// line 3196
	return
L_019d:
	// line 3188
	return
	// line 3186
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).ShowCodexAddModal.func1
// Source: ui/app.go:3204 (VA: 0x140a98aa0, Size: 96 bytes)
func _App_ShowCodexAddModal_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 3204
	// line 3205
	v1 := arg0.invalidateCodexQuota(arg1, arg3, arg4, arg5)
	_ = v1
	// line 3206
	v2 := arg1.RefreshCodexCardsAsync(arg3, arg4, arg5)
	_ = v2
	// line 3207
	return
	// line 3204
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).ShowCodexReauthModal
// Source: ui/app.go:3212 (VA: 0x140a7b380, Size: 768 bytes)
func (r *App) ShowCodexReauthModal(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 3212
	// line 3213
	if r == nil {
		goto L_02c3
	}
	// line 3216
	// line 94
	// line 72
	if 1 >= nil {
		goto L_008a
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v1
	// line 3217
	// line 3228
L_008a:
	// line 3217
	// line 3218
	// line 3219
	// line 3220
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0120
	}
	// line 3219
	// line 122
	v2 := r.rUnlockSlow(-1, arg2)
	_ = v2
	// line 3235
	// line 3228
	// line 3222
	// line 3238
	// line 3222
	// line 3227
	// line 3228
L_0120:
	// line 3222
	// line 3227
	goto L_01b8
	// line 3228
	if arg1 == nil {
		goto L_0154
	}
	goto L_0189
L_0154:
	goto L_0189
	// line 3229
	v3 := arg1.GetTokens(arg2)
	_ = v3
	goto L_0189
	if v3 == nil {
		goto L_0183
	}
	// line 3230
	goto L_0189
L_0183:
L_0189:
	// line 3235
	// line 3240
	// line 3238
	// line 3235
	// line 3238
L_01b8:
	// line 3235
	// line 415
	// line 19
	// line 3235
	// line 3236
	return
	// line 3238
	// line 3239
	goto L_022c
L_022c:
	// line 3238
	// line 3239
	// line 3240
	v4 := arg1.SetReauthTarget(arg2)
	_ = v4
	// line 3241
	goto L_029c
L_029c:
	var recv5 any
	v5 := recv5.SetOnSuccess(16, r)
	_ = v5
	// line 3245
	v6 := r.Show()
	_ = v6
	// line 3246
	return
	// line 3223
	return
L_02c3:
	// line 3214
	return
	// line 3212
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).ShowCodexReauthModal.func1
// Source: ui/app.go:3241 (VA: 0x140a98b00, Size: 96 bytes)
func _App_ShowCodexReauthModal_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 3241
	// line 3242
	v1 := arg0.invalidateCodexQuota(arg1, arg3, arg4, arg5)
	_ = v1
	// line 3243
	v2 := arg1.RefreshCodexCardsAsync(arg3, arg4, arg5)
	_ = v2
	// line 3244
	return
	// line 3241
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).RefreshCodexCardsAsync
// Source: ui/app.go:3250 (VA: 0x140a7b680, Size: 224 bytes)
func (r *App) RefreshCodexCardsAsync(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 3250
	// line 3251
	if r == nil {
		goto L_00b7
	}
	// line 19
	// line 3251
	// line 3254
	// line 22
	// line 3251
	// line 29
	// line 3255
	if 1 == nil {
		goto L_00b1
	}
	// line 3251
	// line 3258
	var recv1 any
	v1 := recv1.Add(1, r, arg3, arg4, arg5)
	_ = v1
	// line 3259
	goto L_00a2
L_00a2:
	// line 3279
	return
L_00b1:
	// line 3256
	return
L_00b7:
	// line 3252
	return
	// line 3250
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).RefreshCodexCardsAsync.func1
// Source: ui/app.go:3259 (VA: 0x140a98b60, Size: 320 bytes)
func _App_RefreshCodexCardsAsync_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 3259
	// line 3260
	// line 3261
	goto L_0055
L_0052:
	// line 22
L_0055:
	// line 3262
	// line 22
	// line 19
	// line 3263
	// line 3267
	v1 := _App_RefreshCodexCardsAsync_func1_deferwrap1.RefreshCodexCards(arg1, arg3, arg4, arg5)
	_ = v1
	// line 19
	// line 3268
	// line 22
	// line 3268
	goto L_0052
	// line 3269
	// line 22
	// line 19
	// line 3270
	// line 19
	// line 3270
	goto L_00ae
L_00ae:
	if 1 != nil {
		goto L_00e1
	}
	// line 3259
	// line 29
	// line 3273
	if 1 != nil {
		goto L_0052
	}
	// line 3274
	return
L_00e1:
	// line 3271
	return
	// line 3264
	// line 22
	// line 3265
	return
	return
	// line 3259
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).RefreshCodexCardsAsync.func1.deferwrap1
// Source: ui/app.go:3260 (VA: 0x140a98ca0, Size: 64 bytes)
func _App_RefreshCodexCardsAsync_func1_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 3260
	// line 156
	var recv1 any
	v1 := recv1.Add(-1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 3260
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).RefreshCodexCards
// Source: ui/app.go:3282 (VA: 0x140a7b760, Size: 928 bytes)
func (r *App) RefreshCodexCards(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 3282
	// line 72
	// line 3283
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0047
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v1
	// line 3284
L_0047:
	// line 3285
	// line 3286
	// line 3287
	// line 94
	// line 120
	if -1 >= nil {
		goto L_00c6
	}
	// line 3284
	// line 122
	v2 := r.rUnlockSlow(-1)
	_ = v2
	// line 3299
	// line 3289
	// line 3293
	// line 3289
	// line 3311
L_00c6:
	// line 3289
	// line 3293
	// line 3294
	// line 3293
	// line 3299
	// line 3300
	goto L_02f0
	// line 3295
	return
	// line 3290
	return
	// line 3307
	v3 := r.Lock()
	_ = v3
	// line 3308
	goto L_0178
L_0178:
	// line 3309
	v4 := r.Unlock()
	_ = v4
	// line 3311
	// line 3312
	v5 := new(struct{})
	_ = v5
	goto L_0219
L_0219:
	v6 := fyne.Do(v5)
	_ = v6
	// line 3325
	return
L_02ce:
	// line 3300
	// line 3308
	// line 3301
	// line 3300
L_02f0:
	// line 3301
	var recv7 any
	v7 := recv7.Get()
	_ = v7
	v8 := codexQuotaMatches(v7)
	_ = v8
	if v8 != nil {
		goto L_02ce
	}
	// line 3302
	v9 := v7.Delete()
	_ = v9
	goto L_02ce
	// line 3282
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).RefreshCodexCards.func1
// Source: ui/app.go:3312 (VA: 0x140a98ce0, Size: 320 bytes)
func _App_RefreshCodexCards_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 3312
	// line 3313
	// line 19
	// line 3313
	// line 3312
	// line 3316
	// line 135
	var recv1 any
	v1 := recv1.RenderCards()
	_ = v1
	// line 3317
	var recv2 any
	v2 := recv2.IsMaskAccounts()
	_ = v2
	if v2 == nil {
		goto L_00f6
	}
	// line 3318
	goto L_0102
	// line 3314
	return
L_00f6:
	// line 3324
	return
L_00ff:
	// line 3318
L_0102:
	if 0 >= nil {
		goto L_00f6
	}
	// line 3319
	// line 3318
	// line 3320
	var recv3 any
	v3 := recv3.SetMasked(1)
	_ = v3
	// line 3318
	// line 3320
	goto L_00ff
	// line 3312
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).handleCodexToggle
// Source: ui/app.go:3327 (VA: 0x140a7bb00, Size: 640 bytes)
func (r *App) handleCodexToggle(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 3327
	// line 3328
	if r == nil {
		goto L_0238
	}
	// line 19
	// line 3328
	// line 3331
	// line 94
	// line 72
	if 1 >= nil {
		goto L_007f
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, arg4, arg5)
	_ = v1
	// line 3332
	// line 3343
L_007f:
	// line 3332
	// line 3333
	// line 3334
	// line 3335
	// line 3336
	// line 3337
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0132
	}
	// line 122
	v2 := r.rUnlockSlow(-1, arg2)
	_ = v2
	// line 3344
	// line 3343
	// line 3339
	// line 3343
	// line 3345
L_0132:
	// line 3339
	// line 3343
	v3 := strings.TrimSpace(arg1, arg2)
	_ = v3
	v4 := strings.ToLower(v3, arg2)
	_ = v4
	// line 3344
	v5 := r.Add(1, arg2)
	_ = v5
	// line 3345
	v6 := new(struct{})
	_ = v6
	goto L_01e3
L_01e3:
	// line 3373
	return
	// line 3340
	return
L_0238:
	// line 3329
	return
	// line 3327
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).handleCodexToggle.func1
// Source: ui/app.go:3345 (VA: 0x140a98e20, Size: 768 bytes)
func _App_handleCodexToggle_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 3345
	// line 3346
	// line 3345
	// line 3346
	// line 19
	// line 3347
	// line 3345
	// line 3351
	goto L_012c
	// line 3352
	goto L_00f5
	// line 3353
	v1 := strings.TrimSpace()
	_ = v1
	v2 := strings.ToLower(v1)
	_ = v2
L_00f5:
	// line 3357
	// line 3368
	// line 19
	// line 3367
	// line 3359
	// line 3345
	// line 3357
	// line 3359
L_012c:
	// line 3357
	goto L_0159
	// line 3359
L_0159:
	// line 3360
	v3 := v2.invalidateCodexQuota()
	_ = v3
	// line 19
	// line 3362
	// line 3365
	v4 := v2.RefreshCodexCards()
	_ = v4
	// line 3359
	// line 3367
	// line 3345
	// line 3367
	// line 19
	// line 3367
	goto L_0205
	goto L_0205
	// line 3368
	// line 3367
	goto L_0205
	// line 458
	// line 3368
	// line 3367
	goto L_0205
	// line 458
	// line 3368
L_0205:
	// line 3367
	if 0 == nil {
		goto L_0286
	}
	// line 3368
	v5 := strings.TrimSpace()
	_ = v5
	v6 := strings.ToLower(v5)
	_ = v6
	// line 3369
	// line 458
	var recv7 any
	v7 := recv7.TriggerSwitchWithChats("user_toggled_active_off", 23)
	_ = v7
L_0286:
	// line 3372
	return
	// line 3363
	return
	// line 3348
	return
	return
	// line 3345
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).handleCodexToggle.func1.deferwrap1
// Source: ui/app.go:3346 (VA: 0x140a99120, Size: 64 bytes)
func _App_handleCodexToggle_func1_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 3346
	// line 156
	var recv1 any
	v1 := recv1.Add(-1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 3346
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).handleCodexDelete
// Source: ui/app.go:3375 (VA: 0x140a7bd80, Size: 736 bytes)
func (r *App) handleCodexDelete(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 3375
	// line 3376
	if r == nil {
		goto L_02ae
	}
	// line 19
	// line 3376
	// line 3379
	v1 := i18n.Current(r, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 3380
	// line 3379
	// line 3383
	v2 := r.IsMaskAccounts(306, arg3, arg5)
	_ = v2
	if v2 != nil {
		goto L_00c7
	}
	// line 3387
	// line 3383
	goto L_00e3
L_00c7:
	// line 3384
L_00e3:
	// line 3387
	v3 := fmt.Sprintf("Bạn có chắc chắn muốn xóa tài khoản Codex %s?", 58, 1, arg5)
	_ = v3
	// line 3388
	// line 3389
	v4 := fmt.Sprintf("Are you sure you want to delete Codex account %s?", 49, 1, arg5)
	_ = v4
	// line 3392
	// line 3395
	goto L_0212
L_0212:
	// line 3425
	// line 3392
	v5 := dialog.NewConfirm(v4, 32)
	_ = v5
	// line 3427
	var recv6 any
	v6 := recv6.SetDismissText(32)
	_ = v6
	// line 3428
	v7 := v5.SetConfirmText(32)
	_ = v7
	// line 3429
	var recv8 any
	v8 := recv8.Show(32)
	_ = v8
	// line 3430
	return
L_02ae:
	// line 3377
	return
	// line 3375
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).handleCodexDelete.func1
// Source: ui/app.go:3395 (VA: 0x140a99160, Size: 384 bytes)
func _App_handleCodexDelete_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 3395
	// line 3396
	if arg0 == nil {
		goto L_0161
	}
	// line 3395
	// line 3396
	// line 19
	// line 3396
	// line 3395
	// line 3399
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0076
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(arg5)
	_ = v1
	// line 3400
	// line 3406
L_0076:
	// line 3400
	// line 3401
	// line 94
	// line 120
	if -1 >= nil {
		goto L_00c0
	}
	// line 122
	var recv2 any
	v2 := recv2.rUnlockSlow(-1, arg5)
	_ = v2
	// line 3405
	// line 3402
	// line 3406
L_00c0:
	// line 3402
	// line 3405
	var recv3 any
	v3 := recv3.Add(1, arg5)
	_ = v3
	// line 3406
	goto L_0132
L_0132:
	// line 3424
	return
	// line 3403
	return
L_0161:
	// line 3397
	return
	// line 3395
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).handleCodexDelete.func1.1
// Source: ui/app.go:3406 (VA: 0x140a992e0, Size: 384 bytes)
func _App_handleCodexDelete_func1_1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 3406
	// line 3407
	// line 3406
	// line 3407
	// line 19
	// line 3408
	// line 3406
	// line 3411
	// line 3412
	goto L_00de
L_00de:
	v1 := fyne.Do(32)
	_ = v1
	// line 3417
	return
	// line 3419
	var recv2 any
	v2 := recv2.invalidateCodexQuota()
	_ = v2
	// line 19
	// line 3420
	// line 3421
	var recv3 any
	v3 := recv3.RefreshCodexCards()
	_ = v3
	// line 3423
	return
	// line 3409
	return
	return
	// line 3406
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).handleCodexDelete.func1.1.deferwrap1
// Source: ui/app.go:3407 (VA: 0x140a994c0, Size: 64 bytes)
func _App_handleCodexDelete_func1_1_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 3407
	// line 156
	var recv1 any
	v1 := recv1.Add(-1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 3407
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).handleCodexDelete.func1.1.1
// Source: ui/app.go:3412 (VA: 0x140a99460, Size: 96 bytes)
func _App_handleCodexDelete_func1_1_1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 3412
	// line 3413
	// line 19
	// line 3413
	// line 3414
	v1 := dialog.ShowError(arg5)
	_ = v1
	// line 3416
	return
	// line 3412
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).CodexView
// Source: ui/app.go:3434 (VA: 0x140a7c060, Size: 32 bytes)
func (r *App) CodexView(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
	// line 3434
	if r == nil {
		goto L_0015
	}
	// line 3437
	return
L_0015:
	// line 3435
	return
}

// Symbol: as-auto-switcher/ui.(*App).CodexAccountManager
// Source: ui/app.go:3441 (VA: 0x140a7c080, Size: 224 bytes)
func (r *App) CodexAccountManager(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 3441
	// line 3442
	// line 94
	// line 72
	if 1 >= nil {
		goto L_004b
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, 1, arg5)
	_ = v1
	// line 3443
L_004b:
	// line 3444
	return
	return
	// line 3441
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).CodexAccountManager.deferwrap1
// Source: ui/app.go:3443 (VA: 0x140a99500, Size: 64 bytes)
func _App_CodexAccountManager_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 3443
	// line 120
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0029
	}
	// line 122
	var recv1 any
	v1 := recv1.rUnlockSlow(-1, arg2, arg3, arg4, arg5)
	_ = v1
L_0029:
	// line 3443
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).CodexReloader
// Source: ui/app.go:3448 (VA: 0x140a7c160, Size: 224 bytes)
func (r *App) CodexReloader(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 3448
	// line 3449
	// line 94
	// line 72
	if 1 >= nil {
		goto L_004b
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, 1, arg5)
	_ = v1
	// line 3450
L_004b:
	// line 3451
	return
	return
	// line 3448
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).CodexReloader.deferwrap1
// Source: ui/app.go:3450 (VA: 0x140a99540, Size: 64 bytes)
func _App_CodexReloader_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 3450
	// line 120
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0029
	}
	// line 122
	var recv1 any
	v1 := recv1.rUnlockSlow(-1, arg2, arg3, arg4, arg5)
	_ = v1
L_0029:
	// line 3450
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).CodexStatusReporter
// Source: ui/app.go:3455 (VA: 0x140a7c240, Size: 192 bytes)
func (r *App) CodexStatusReporter(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 3455
	// line 3456
	// line 94
	// line 72
	if 1 >= nil {
		goto L_004e
	}
	// line 74
	v1 := sync.runtime_SemacquireRWMutexR(r, arg3, 1, arg5)
	_ = v1
	// line 3457
L_004e:
	// line 3458
	return
	return
	// line 3455
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).CodexStatusReporter.deferwrap1
// Source: ui/app.go:3457 (VA: 0x140a99580, Size: 64 bytes)
func _App_CodexStatusReporter_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 3457
	// line 120
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0029
	}
	// line 122
	var recv1 any
	v1 := recv1.rUnlockSlow(-1, arg2, arg3, arg4, arg5)
	_ = v1
L_0029:
	// line 3457
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).RefreshSingleCodexQuota
// Source: ui/app.go:3462 (VA: 0x140a7c300, Size: 1568 bytes)
func (r *App) RefreshSingleCodexQuota(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 3462
	// line 3464
	// line 3463
	v1 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 3464
	// line 3463
	// line 3467
	// line 48
	// line 3467
	// line 3470
	// line 46
	// line 63
	if arg5 != nil {
		goto L_00e7
	}
	// line 70
	// line 3471
	// line 198
L_00e7:
	// line 3471
	// line 3472
	// line 65
	// line 194
	// line 195
	if arg5 == nil {
		goto L_0131
	}
	// line 3471
	// line 198
	// line 3473
	// line 63
	// line 70
L_0131:
	// line 3473
	// line 3477
	// line 46
	// line 63
	// line 70
	// line 19
	// line 198
	// line 19
	// line 3478
	// line 3479
	// line 65
	// line 194
	// line 195
	// line 198
	// line 3480
	return
	// line 3482
	// line 65
	// line 3482
	// line 3483
	// line 65
	// line 194
	// line 195
	// line 198
	// line 3484
	return
	// line 3486
	// line 3487
	v3 := context.WithCancel(arg4, -1, r, v2, arg5)
	_ = v3
	// line 3489
	v4 := context.WithTimeout(10000000000, arg5)
	_ = v4
	// line 3490
	v5 := r.Add(1, 10000000000, arg5)
	_ = v5
	// line 3491
	// line 65
	// line 194
	// line 195
	// line 198
	// line 94
	// line 3492
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0322
	}
	// line 74
	v6 := sync.runtime_SemacquireRWMutexR(r, arg5)
	_ = v6
	// line 3493
L_0322:
	// line 3494
	// line 94
	// line 120
	if -1 >= nil {
		goto L_03a0
	}
	// line 122
	v7 := r.rUnlockSlow(-1)
	_ = v7
	// line 3499
	// line 3502
	// line 3496
	// line 3502
L_03a0:
	// line 3496
	goto L_03c9
	// line 3497
	v8 := v2.ReadEpoch()
	_ = v8
	// line 3499
L_03c9:
	v9 := r.codexQuotaVersion(v2)
	_ = v9
	// line 3500
	// line 181
	// line 3501
	v10 := new(struct{})
	_ = v10
	// line 3502
	v11 := new(struct{})
	_ = v11
	goto L_04d8
L_04d8:
	// line 3624
	return
	// line 3474
	v12 := v11.RequestSingle(v2, v10)
	_ = v12
	v13 := r.presentQuotaRejection(v12, v10)
	_ = v13
	// line 3475
	return
	// line 3468
	return
	// line 3465
	return
	// line 3462
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).RefreshSingleCodexQuota.func1
// Source: ui/app.go:3502 (VA: 0x140a995c0, Size: 1920 bytes)
func _App_RefreshSingleCodexQuota_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 3502
	// line 3503
	// line 3502
	// line 3503
	// line 3502
	// line 3503
	// line 3504
	// line 3505
	// line 3506
	// line 3511
	goto L_01cb
L_01cb:
	v1 := fyne.Do(40)
	_ = v1
	// line 3532
	// line 3533
	goto L_0222
	// line 3535
L_0222:
	// line 3537
	// line 3556
	// line 3543
	// line 3537
	goto L_034c
	// line 3538
	v2 := time.Now()
	_ = v2
	// line 69
	v3 := new(struct{})
	_ = v3
	goto L_0294
L_0294:
	// line 70
	goto L_0333
L_0333:
	// line 3539
L_034c:
	// line 58
	if v3 != nil {
		goto L_0358
	}
	// line 3543
	goto L_0447
L_0358:
	// line 61
	v4 := new(struct{})
	_ = v4
	// line 62
	v5 := v3.Clone(4)
	_ = v5
	goto L_0432
L_0432:
	// line 3556
	// line 3545
	// line 3556
L_0447:
	// line 3544
	// line 3545
	// line 3546
	// line 3548
	// line 3549
	// line 3550
	// line 3551
	// line 3556
	// line 3543
	// line 3556
	v6 := codexQuotaMatches(v4)
	_ = v6
	if v6 == nil {
		goto L_04f7
	}
	// line 3562
	// line 3556
	goto L_0620
L_04f7:
	// line 3557
	// line 3558
	var recv7 any
	v7 := recv7.CommitRead()
	_ = v7
	// line 3560
	v8 := time.Now(v7)
	_ = v8
	// line 69
	v9 := new(struct{})
	_ = v9
	goto L_0577
L_0577:
	// line 70
	goto L_0616
L_0616:
	// line 3562
L_0620:
	// line 3563
	// line 3564
	goto L_06d6
L_06d6:
	v10 := fyne.Do(80, v9)
	_ = v10
	// line 3623
	return
	return
	// line 3502
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).RefreshSingleCodexQuota.func1.deferwrap1
// Source: ui/app.go:3503 (VA: 0x140a9a9c0, Size: 64 bytes)
func _App_RefreshSingleCodexQuota_func1_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 3503
	// line 156
	var recv1 any
	v1 := recv1.Add(-1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 3503
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).RefreshSingleCodexQuota.func1.1
// Source: ui/app.go:3506 (VA: 0x140a9a960, Size: 96 bytes)
func _App_RefreshSingleCodexQuota_func1_1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 3506
	// line 3507
	// line 3506
	// line 3508
	// line 3506
	// line 3508
	// line 77
	// line 360
	// line 3510
	return
	// line 3506
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).RefreshSingleCodexQuota.func1.2
// Source: ui/app.go:3511 (VA: 0x140a9a6e0, Size: 640 bytes)
func _App_RefreshSingleCodexQuota_func1_2(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 3511
	// line 3512
	// line 19
	// line 3512
	// line 3511
	// line 3515
	// line 3516
	var recv1 any
	v1 := recv1.SetCardRefreshBusy(1)
	_ = v1
	// line 94
	// line 3525
	// line 184
	// line 3518
	// line 94
	// line 72
	if 1 >= nil {
		goto L_00e5
	}
	// line 74
	v2 := sync.runtime_SemacquireRWMutexR(1)
	_ = v2
	// line 3519
	// line 3525
	// line 184
L_00e5:
	// line 3520
	// line 3519
	// line 94
	// line 120
	if -1 < nil {
		goto L_010a
	}
	// line 3519
	// line 120
	goto L_0144
L_010a:
	// line 3519
	// line 122
	var recv3 any
	v3 := recv3.rUnlockSlow(-1)
	_ = v3
	// line 3519
	// line 3525
	// line 184
L_0144:
	// line 3522
	// line 3523
	// line 3525
	v4 := i18n.Current(-1)
	_ = v4
	v5 := fmt.Sprintf(1, -1)
	_ = v5
	v6 := v5.showStatusBar(1, -1)
	_ = v6
	// line 3526
	// line 94
	// line 72
	if 1 >= nil {
		goto L_0226
	}
	// line 74
	v7 := sync.runtime_SemacquireRWMutexR(1, -1)
	_ = v7
	// line 3527
L_0226:
	// line 184
	// line 3528
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0251
	}
	// line 122
	var recv8 any
	v8 := recv8.rUnlockSlow(-1, 1)
	_ = v8
L_0251:
	// line 3529
	return
	// line 3513
	return
	// line 3511
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).RefreshSingleCodexQuota.func1.3
// Source: ui/app.go:3564 (VA: 0x140a99d40, Size: 2400 bytes)
func _App_RefreshSingleCodexQuota_func1_3(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 3564
	// line 3565
	// line 3564
	// line 3565
	// line 19
	// line 3566
	// line 3564
	// line 3569
	// line 3564
	// line 3570
	v1 := arg5.SetCardRefreshBusy()
	_ = v1
	// line 94
	// line 3594
	// line 3599
	// line 3583
	// line 181
	// line 3572
	// line 181
	// line 3572
	// line 3575
	// line 94
	// line 72
	if 1 >= nil {
		goto L_01b7
	}
	// line 74
	v2 := sync.runtime_SemacquireRWMutexR(1, arg5)
	_ = v2
	// line 3576
	// line 181
L_01b7:
	// line 3576
	// line 3577
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0200
	}
	// line 181
	// line 3576
	// line 122
	var recv3 any
	v3 := recv3.rUnlockSlow(-1, arg5)
	_ = v3
	// line 3579
	// line 3576
L_0200:
	// line 3578
	// line 3579
	v4 := arg5.clearStatusBar()
	_ = v4
	// line 3581
	return
	// line 3583
	goto L_0276
	v5 := arg5.CurrentEpoch()
	_ = v5
	// line 3594
	// line 3599
	// line 3602
	// line 3583
	// line 181
	// line 3583
	// line 94
L_0276:
	// line 3583
	if v5 != nil {
		goto L_0906
	}
	// line 3586
	// line 94
	// line 72
	if 1 >= nil {
		goto L_02dd
	}
	// line 74
	v6 := sync.runtime_SemacquireRWMutexR(arg5)
	_ = v6
	// line 3587
	// line 3594
	// line 3599
	// line 3602
	// line 3583
	// line 181
L_02dd:
	// line 3587
	// line 3588
	// line 3587
	// line 94
	// line 120
	if -1 < nil {
		goto L_0322
	}
	// line 3587
	// line 120
	goto L_0384
L_0322:
	// line 3587
	// line 122
	var recv7 any
	v7 := recv7.rUnlockSlow(-1, arg5)
	_ = v7
	// line 3587
	// line 3594
	// line 3599
	// line 3602
	// line 3596
	// line 3583
	// line 181
	// line 3596
L_0384:
	// line 3590
	// line 3564
	// line 3590
	goto L_03f0
	// line 3591
	// line 3602
	// line 3599
	// line 3602
	// line 3596
	// line 3583
	// line 181
	// line 3596
	// line 3594
L_03f0:
	// line 3595
	// line 3596
	var recv8 any
	v8 := recv8.UpdateCardQuotaData()
	_ = v8
	// line 3615
	// line 3602
	// line 3615
	// line 3599
	// line 3602
	// line 3583
	// line 181
	// line 3598
	// line 94
	// line 3598
	if v8 == nil {
		goto L_0591
	}
	// line 3583
	// line 3598
	// line 3599
	// line 3600
	var recv9 any
	v9 := recv9.CommitRead()
	_ = v9
	goto L_0569
	// line 3602
	var recv10 any
	v10 := recv10.CommitRead()
	_ = v10
L_0569:
	// line 94
	// line 3615
	// line 3612
	// line 181
L_0591:
	// line 3605
	// line 94
	// line 72
	if 1 >= nil {
		goto L_05d9
	}
	// line 74
	v11 := sync.runtime_SemacquireRWMutexR(1)
	_ = v11
	// line 3606
	// line 3615
	// line 3612
	// line 181
L_05d9:
	// line 3606
	// line 3607
	// line 94
	// line 120
	if -1 >= nil {
		goto L_0640
	}
	// line 181
	// line 3606
	// line 122
	var recv12 any
	v12 := recv12.rUnlockSlow(-1)
	_ = v12
	// line 3619
	// line 3615
	// line 3612
	// line 3606
L_0640:
	// line 3608
	// line 3611
	v13 := i18n.Current()
	_ = v13
	// line 3612
	// line 3613
	// line 1375
	// line 218
	// line 221
	// line 227
	// line 218
	// line 229
	// line 183
	// line 228
	// line 229
	// line 222
	// line 3613
	var recv14 any
	v14 := recv14.Format("15:04:05", 8)
	_ = v14
	v15 := fmt.Sprintf(2)
	_ = v15
	v16 := v15.showStatusBar(2)
	_ = v16
	goto L_08b8
	// line 3615
	v17 := fmt.Sprintf(1)
	_ = v17
	// line 3616
	// line 3617
	s18 := v17 + " — " + 5 + 8171062853033555297
	_ = s18
	// line 3619
	v19 := s18.showStatusBar(v17, " — ", 5)
	_ = v19
L_08b8:
	// line 3621
	var recv20 any
	v20 := recv20.autoHideStatusBar(-1294967296, v17, " — ", 5)
	_ = v20
	// line 3622
	return
	// line 3609
	return
L_0906:
	// line 3584
	return
	// line 3567
	return
	return
	// line 3564
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).RefreshSingleCodexQuota.func1.3.deferwrap1
// Source: ui/app.go:3565 (VA: 0x140a9a6a0, Size: 64 bytes)
func _App_RefreshSingleCodexQuota_func1_3_deferwrap1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 3565
	// line 77
	// line 360
	// line 3565
	return
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).codexQuotaVersion
// Source: ui/app.go:3626 (VA: 0x140a7c920, Size: 256 bytes)
func (r *App) codexQuotaVersion(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 3626
	// line 3629
	// line 3627
	v1 := strings.TrimSpace(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	v2 := strings.ToLower(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 3628
	// line 65
	// line 3629
	if r != nil {
		goto L_00ae
	}
	return
L_00ae:
	// line 3626
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.(*App).invalidateCodexQuota
// Source: ui/app.go:3632 (VA: 0x140a7ca20, Size: 128 bytes)
func (r *App) invalidateCodexQuota(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 3632
	// line 3634
	// line 3633
	v1 := r.codexQuotaVersion(arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 195
	// line 3634
	// line 3635
	v2 := arg1.Delete(arg2, arg3, arg4, arg5)
	_ = v2
	// line 3637
	return
	// line 3632
	goto L_0000
	return
}

// Symbol: as-auto-switcher/ui.codexQuotaMatches
// Source: ui/app.go:3639 (VA: 0x140a7caa0, Size: 384 bytes)
func codexQuotaMatches(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 3639
	// line 3641
	// line 3640
	// line 3641
	if arg2 != nil {
		goto L_0069
	}
	if arg1 == nil {
		goto L_0069
	}
	// line 3640
	// line 3641
	v1 := strings.TrimSpace(arg3, arg4, arg5)
	_ = v1
	v2 := strings.EqualFold(v1, "off", 3, arg4, arg5)
	_ = v2
	if v2 == nil {
		goto L_0071
	}
L_0069:
	// line 3642
	return
L_0071:
	// line 3644
	v3 := arg1.GetTokens("off", 3, arg4, arg5)
	_ = v3
	// line 3645
	// line 3648
	goto L_00c1
	// line 3651
L_00c1:
	// line 3648
	// line 3649
	return
	// line 3651
	v4 := model.CredentialGeneration(3, arg5)
	_ = v4
	goto L_010e
L_010e:
	if 1 != nil {
		goto L_011d
	}
	// line 3654
	return
L_011d:
	// line 3652
	return
	// line 3646
	return
	// line 3639
	goto L_0000
	return
}
