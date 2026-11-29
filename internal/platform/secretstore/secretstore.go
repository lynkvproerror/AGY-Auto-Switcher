// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/internal/platform/secretstore/secretstore.go).
package secretstore

import (
	"encoding/base64"
	"strings"
)

// CREDENTIALW size=80 bytes
type CREDENTIALW struct {
	Flags              uint32           // +0x0
	Type               uint32           // +0x4
	TargetName         *uint16          // +0x8
	Comment            *uint16          // +0x10
	LastWritten        windows.Filetime // +0x18
	CredentialBlobSize uint32           // +0x20
	CredentialBlob     *uint8           // +0x28
	Persist            uint32           // +0x30
	AttributeCount     uint32           // +0x34
	Attributes         uintptr          // +0x38
	TargetAlias        *uint16          // +0x40
	UserName           *uint16          // +0x48
}

// Symbol: as-auto-switcher/internal/platform/secretstore.unwrapSecretPayload
// Source: internal/platform/secretstore/secretstore.go:38 (VA: 0x1405f84e0, Size: 480 bytes)
func unwrapSecretPayload(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 38
	// line 39
	if arg1 == nil {
		goto L_019d
	}
	// line 42
	v1 := strings.Trim(arg0, arg1, 5, arg4, arg5)
	_ = v1
	// line 502
	// line 17
	// line 42
	// line 17
	// line 43
	if v1 != nil {
		goto L_00a5
	}
	// line 44
	return
L_00a5:
	// line 46
	v2 := strings.TrimRight(arg0, arg2, 5, v1, arg5)
	_ = v2
	// line 47
	// line 46
	// line 50
	v3 := v2.DecodeString(5, v1, arg5)
	_ = v3
	// line 51
	if 5 == nil {
		goto L_0140
	}
	// line 52
	v4 := strings.TrimRight(v2, "=", 1, v1, arg5)
	_ = v4
	v5 := v4.DecodeString(1, v1, arg5)
	_ = v5
	// line 53
	if 1 != nil {
		goto L_0169
	}
L_0140:
	// line 57
	// line 58
	return
	// line 60
	return
L_0169:
	// line 54
	return
	// line 48
	return
L_019d:
	// line 40
	return
	// line 38
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/secretstore.ReadRaw
// Source: internal/platform/secretstore/secretstore.go:64 (VA: 0x1405f86c0, Size: 128 bytes)
func ReadRaw(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 64
	// line 65
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 66
	// line 69
	v2 := readRawPlatform(v1, arg2, arg3, arg4, arg5)
	_ = v2
	// line 70
	if arg3 == nil {
		goto L_0036
	}
	// line 71
	return
L_0036:
	// line 73
	v3 := unwrapSecretPayload(arg3, arg4, arg5)
	_ = v3
	return
	// line 67
	return
	// line 64
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/secretstore.WriteRaw
// Source: internal/platform/secretstore/secretstore.go:77 (VA: 0x1405f8740, Size: 288 bytes)
func WriteRaw(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 77
	// line 79
	// line 78
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 79
	// line 82
	if arg5 != nil {
		goto L_0066
	}
	// line 83
	return
L_0066:
	// line 78
	// line 85
	v2 := strings.TrimSpace(arg2, arg3, arg5, arg4)
	_ = v2
	v3 := writeRawPlatform(v2, arg4, arg5)
	_ = v3
	return
	// line 80
	return
	// line 77
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/secretstore.DeleteRaw
// Source: internal/platform/secretstore/secretstore.go:90 (VA: 0x1405f8860, Size: 96 bytes)
func DeleteRaw(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 90
	// line 91
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 92
	// line 93
	return
	// line 95
	v2 := deleteRawPlatform(arg2, arg3, arg4, arg5)
	_ = v2
	return
	// line 90
	goto L_0000
	return
}

// Symbol: as-auto-switcher/internal/platform/secretstore.IsDefaultAntigravityTarget
// Source: internal/platform/secretstore/secretstore.go:105 (VA: 0x1405f88c0, Size: 128 bytes)
func IsDefaultAntigravityTarget(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 105
	// line 106
	v1 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 107
	v2 := strings.EqualFold(v1, "LegacyGeneric:target=gemini:antigravity", 39, arg4, arg5)
	_ = v2
	if v2 == nil {
		goto L_003e
	}
	goto L_0059
L_003e:
	// line 108
	v3 := strings.EqualFold(v1, "gemini:antigravity", 18, arg4, arg5)
	_ = v3
L_0059:
	// line 107
	return
	// line 105
	goto L_0000
	return
}
