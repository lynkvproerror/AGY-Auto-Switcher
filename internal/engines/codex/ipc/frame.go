// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/engines/codex/ipc/frame.go).
package ipc

import (
	"encoding/binary"
	"fmt"
	"io"
)

// Symbol: as-auto-switcher/internal/engines/codex/ipc.ReadFrame
// Source: internal/engines/codex/ipc/frame.go:22 (VA: 0x140644dc0, Size: 480 bytes)
func ReadFrame(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 22
	// line 24
	// line 23
	// line 24
	v1 := binary.Read(arg0, arg1, arg2, arg3, arg5)
	_ = v1
	if v1 != nil {
		goto L_0192
	}
	// line 27
	if 0 == nil {
		goto L_017d
	}
	// line 30
	if 0 <= 16777216 {
		goto L_0115
	}
	// line 31
	// line 26
	v2 := fmt.errorf("frame size %d exceeds maximum allowed %d", 40, 2, arg5)
	_ = v2
	if v2 != nil {
		goto L_0103
	}
	// line 31
	// line 65
	// line 31
L_0103:
	return
L_0115:
	// line 33
	// line 354
	v3 := io.ReadAtLeast(arg0, arg1)
	_ = v3
	// line 34
	// line 35
	return
	// line 37
	return
L_017d:
	// line 28
	return
L_0192:
	// line 25
	return
	// line 22
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.WriteFrame
// Source: internal/engines/codex/ipc/frame.go:41 (VA: 0x140644fa0, Size: 896 bytes)
func WriteFrame(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 41
	// line 43
	if arg3 <= 16777216 {
		goto L_00d5
	}
	// line 44
	// line 26
	v1 := fmt.errorf("payload size %d exceeds maximum allowed %d", 42, 2, arg5)
	_ = v1
	if v1 != nil {
		goto L_00cf
	}
	// line 31
	// line 65
	// line 44
L_00cf:
	return
L_00d5:
	// line 43
	// line 47
	v2 := new(struct{})
	_ = v2
	// line 48
	// line 98
	// line 159
	goto L_015c
L_015c:
	// line 388
	v3 := io.copyBuffer(16, 1, 40)
	_ = v3
	// line 50
	// line 51
	// line 26
	v4 := fmt.errorf("write length header: %w", 23, 1)
	_ = v4
	if v4 != nil {
		goto L_0206
	}
	// line 31
	// line 65
	// line 51
L_0206:
	return
	// line 53
	if 2 <= nil {
		goto L_0327
	}
	// line 159
	goto L_0270
L_0270:
	// line 388
	v5 := io.copyBuffer(16, 1, 40)
	_ = v5
	// line 54
	// line 55
	// line 26
	v6 := fmt.errorf("write payload: %w", 17, 1)
	_ = v6
	if v6 != nil {
		goto L_0321
	}
	// line 31
	// line 65
	// line 55
L_0321:
	return
L_0327:
	// line 58
	return
	// line 41
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.ReadFrameContext
// Source: internal/engines/codex/ipc/frame.go:62 (VA: 0x140645320, Size: 448 bytes)
func ReadFrameContext(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 62
	// line 77
	// line 67
	// line 68
	goto L_00ad
L_00ad:
	// line 74
	// line 77
	// line 73
	// line 74
	// line 77
	// line 73
	// line 77
	if arg1 != nil {
		goto L_014c
	}
	// line 78
	return
L_014c:
	// line 75
	// line 76
	return
	// line 62
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.ReadFrameContext.func1
// Source: internal/engines/codex/ipc/frame.go:68 (VA: 0x14064b3c0, Size: 192 bytes)
func _ReadFrameContext_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 68
	// line 69
	goto L_0073
L_003c:
	v1 := ReadFrame()
	_ = v1
	// line 70
	// line 71
	return
L_0073:
	// line 69
	// line 68
	// line 69
	goto L_003c
	goto L_003c
	// line 68
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.WriteFrameContext
// Source: internal/engines/codex/ipc/frame.go:83 (VA: 0x1406454e0, Size: 512 bytes)
func WriteFrameContext(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 83
	// line 96
	// line 87
	// line 88
	goto L_00c7
L_00c7:
	// line 93
	// line 96
	// line 92
	// line 93
	// line 96
	// line 92
	// line 96
	if arg1 != nil {
		goto L_0175
	}
	// line 97
	return
L_0175:
	// line 94
	// line 95
	return
	// line 83
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/engines/codex/ipc.WriteFrameContext.func1
// Source: internal/engines/codex/ipc/frame.go:88 (VA: 0x14064b480, Size: 224 bytes)
func _WriteFrameContext_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 88
	// line 89
	goto L_006c
L_0048:
	v1 := WriteFrame()
	_ = v1
	// line 90
	return
L_006c:
	// line 89
	// line 88
	// line 89
	goto L_0048
	goto L_0048
	// line 88
	goto L_0000
	return
}
