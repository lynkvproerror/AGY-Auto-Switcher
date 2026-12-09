//go:build ignore

// Command gen_rsrc generates rsrc_windows_amd64.syso containing the official multi-resolution AGY icon,
// VS_VERSION_INFO ("AGY Auto Switcher"), and a Per-Monitor V2 DPI + Common Controls v6 Win32 manifest.
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"unicode/utf16"
)

func alignTo(buf *bytes.Buffer, n int) {
	for buf.Len()%n != 0 {
		buf.WriteByte(0)
	}
}

func utf16Z(s string) []byte {
	u16 := utf16.Encode([]rune(s))
	u16 = append(u16, 0)
	out := make([]byte, len(u16)*2)
	for i, c := range u16 {
		binary.LittleEndian.PutUint16(out[i*2:], c)
	}
	return out
}

func buildVerNode(key string, value []byte, wType uint16, valLenOverride int, children ...[]byte) []byte {
	var buf bytes.Buffer
	vLen := uint16(len(value))
	if valLenOverride >= 0 {
		vLen = uint16(valLenOverride)
	}
	_ = binary.Write(&buf, binary.LittleEndian, [3]uint16{0, vLen, wType})
	buf.Write(utf16Z(key))
	alignTo(&buf, 4)
	if len(value) > 0 {
		buf.Write(value)
		alignTo(&buf, 4)
	}
	for _, ch := range children {
		buf.Write(ch)
		alignTo(&buf, 4)
	}
	raw := buf.Bytes()
	binary.LittleEndian.PutUint16(raw[0:2], uint16(len(raw)))
	return append([]byte(nil), raw...)
}

func verStr(k, v string) []byte {
	vU16 := utf16Z(v)
	return buildVerNode(k, vU16, 1, len(vU16)/2)
}

func main() {
	icoPath := filepath.Join("..", "..", "internal", "systray", "agy-logo.ico")
	icoBytes, err := os.ReadFile(icoPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read %s: %v\n", icoPath, err)
		os.Exit(1)
	}
	if len(icoBytes) < 6 || binary.LittleEndian.Uint16(icoBytes[2:4]) != 1 {
		fmt.Fprintln(os.Stderr, "invalid .ico header")
		os.Exit(1)
	}
	count := int(binary.LittleEndian.Uint16(icoBytes[4:6]))

	var grpIcon bytes.Buffer
	_ = binary.Write(&grpIcon, binary.LittleEndian, [3]uint16{0, 1, uint16(count)})

	type resLeaf struct {
		id   uint32
		data []byte
	}
	var iconFrames []resLeaf
	for i := 0; i < count; i++ {
		ent := icoBytes[6+i*16 : 6+(i+1)*16]
		sz := binary.LittleEndian.Uint32(ent[8:12])
		off := binary.LittleEndian.Uint32(ent[12:16])
		iconID := uint16(i + 1)
		grpIcon.Write(ent[:12])
		_ = binary.Write(&grpIcon, binary.LittleEndian, iconID)
		iconFrames = append(iconFrames, resLeaf{
			id:   uint32(iconID),
			data: icoBytes[off : off+sz],
		})
	}

	var fixed bytes.Buffer
	_ = binary.Write(&fixed, binary.LittleEndian, [13]uint32{
		0xFEEF04BD, 0x00010000,
		0x00020000, 0x00000000,
		0x00020000, 0x00000000,
		0x3F, 0,
		0x00040004, 0x00000001, 0,
		0, 0,
	})
	strTable := buildVerNode("040904B0", nil, 1, 0,
		verStr("CompanyName", "AGY Studio"),
		verStr("FileDescription", "AGY Auto Switcher"),
		verStr("FileVersion", "2.0.0.0"),
		verStr("InternalName", "AGY-OAuth-Booster"),
		verStr("OriginalFilename", "AGY-OAuth-Booster.exe"),
		verStr("ProductName", "AGY Auto Switcher"),
		verStr("ProductVersion", "2.0.0-purego"),
	)
	sfi := buildVerNode("StringFileInfo", nil, 1, 0, strTable)
	var trans [4]byte
	binary.LittleEndian.PutUint16(trans[0:2], 0x0409)
	binary.LittleEndian.PutUint16(trans[2:4], 0x04B0)
	vfi := buildVerNode("VarFileInfo", nil, 1, 0, buildVerNode("Translation", trans[:], 0, 4))
	verBlob := buildVerNode("VS_VERSION_INFO", fixed.Bytes(), 0, fixed.Len(), sfi, vfi)

	manifest := []byte(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<assembly xmlns="urn:schemas-microsoft-com:asm.v1" manifestVersion="1.0">
  <assemblyIdentity version="2.0.0.0" processorArchitecture="amd64" name="AGY.AutoSwitcher.Booster" type="win32"/>
  <description>AGY Auto Switcher</description>
  <dependency>
    <dependentAssembly>
      <assemblyIdentity type="win32" name="Microsoft.Windows.Common-Controls" version="6.0.0.0" processorArchitecture="*" publicKeyToken="6595b64144ccf1df" language="*"/>
    </dependentAssembly>
  </dependency>
  <trustInfo xmlns="urn:schemas-microsoft-com:asm.v3">
    <security><requestedPrivileges><requestedExecutionLevel level="asInvoker" uiAccess="false"/></requestedPrivileges></security>
  </trustInfo>
  <compatibility xmlns="urn:schemas-microsoft-com:compatibility.v1">
    <application>
      <supportedOS Id="{8e0f7a12-bfb3-4fe8-b9a5-48fd50a15a9a}"/>
    </application>
  </compatibility>
  <application xmlns="urn:schemas-microsoft-com:asm.v3">
    <windowsSettings>
      <dpiAware xmlns="http://schemas.microsoft.com/SMI/2005/WindowsSettings">true/pm</dpiAware>
      <dpiAwareness xmlns="http://schemas.microsoft.com/SMI/2016/WindowsSettings">PerMonitorV2</dpiAwareness>
    </windowsSettings>
  </application>
</assembly>
`)

	byType := map[uint32][]resLeaf{
		3:  iconFrames,
		14: {{id: 1, data: grpIcon.Bytes()}},
		16: {{id: 1, data: verBlob}},
		24: {{id: 1, data: manifest}},
	}
	var types []uint32
	totalLeaves := 0
	for t, items := range byType {
		types = append(types, t)
		totalLeaves += len(items)
	}
	sort.Slice(types, func(i, j int) bool { return types[i] < types[j] })

	cur := 16 + 8*len(types)
	typeDirOff := map[uint32]int{}
	for _, t := range types {
		typeDirOff[t] = cur
		cur += 16 + 8*len(byType[t])
	}
	type key2 struct{ t, id uint32 }
	nameDirOff := map[key2]int{}
	for _, t := range types {
		for _, it := range byType[t] {
			nameDirOff[key2{t, it.id}] = cur
			cur += 24
		}
	}
	dataEntOff := map[key2]int{}
	for _, t := range types {
		for _, it := range byType[t] {
			dataEntOff[key2{t, it.id}] = cur
			cur += 16
		}
	}

	var payload bytes.Buffer
	payloadOff := map[key2]int{}
	for _, t := range types {
		for _, it := range byType[t] {
			for (cur+payload.Len())%8 != 0 {
				payload.WriteByte(0)
			}
			payloadOff[key2{t, it.id}] = cur + payload.Len()
			payload.Write(it.data)
		}
	}
	for (cur+payload.Len())%8 != 0 {
		payload.WriteByte(0)
	}

	var rsrc bytes.Buffer
	writeDirHdr := func(nID uint16) {
		_ = binary.Write(&rsrc, binary.LittleEndian, [2]uint32{0, 0})
		_ = binary.Write(&rsrc, binary.LittleEndian, [4]uint16{0, 0, 0, nID})
	}
	writeDirHdr(uint16(len(types)))
	for _, t := range types {
		_ = binary.Write(&rsrc, binary.LittleEndian, [2]uint32{t, 0x80000000 | uint32(typeDirOff[t])})
	}
	for _, t := range types {
		items := byType[t]
		writeDirHdr(uint16(len(items)))
		for _, it := range items {
			_ = binary.Write(&rsrc, binary.LittleEndian, [2]uint32{it.id, 0x80000000 | uint32(nameDirOff[key2{t, it.id}])})
		}
	}
	for _, t := range types {
		for _, it := range byType[t] {
			writeDirHdr(1)
			_ = binary.Write(&rsrc, binary.LittleEndian, [2]uint32{0x0409, uint32(dataEntOff[key2{t, it.id}])})
		}
	}

	var relocs bytes.Buffer
	for _, t := range types {
		for _, it := range byType[t] {
			deOff := uint32(rsrc.Len())
			_ = binary.Write(&rsrc, binary.LittleEndian, [4]uint32{
				uint32(payloadOff[key2{t, it.id}]),
				uint32(len(it.data)),
				0, 0,
			})
			_ = binary.Write(&relocs, binary.LittleEndian, deOff)
			_ = binary.Write(&relocs, binary.LittleEndian, uint32(0))
			_ = binary.Write(&relocs, binary.LittleEndian, uint16(0x0003))
		}
	}
	rsrc.Write(payload.Bytes())

	rawPtr := uint32(20 + 40)
	relocPtr := rawPtr + uint32(rsrc.Len())
	symPtr := relocPtr + uint32(relocs.Len())

	var coff bytes.Buffer
	_ = binary.Write(&coff, binary.LittleEndian, uint16(0x8664))
	_ = binary.Write(&coff, binary.LittleEndian, uint16(1))
	_ = binary.Write(&coff, binary.LittleEndian, [3]uint32{0, symPtr, 1})
	_ = binary.Write(&coff, binary.LittleEndian, [2]uint16{0, 0})

	var sectName [8]byte
	copy(sectName[:], ".rsrc")
	coff.Write(sectName[:])
	_ = binary.Write(&coff, binary.LittleEndian, [6]uint32{0, 0, uint32(rsrc.Len()), rawPtr, relocPtr, 0})
	_ = binary.Write(&coff, binary.LittleEndian, [2]uint16{uint16(totalLeaves), 0})
	_ = binary.Write(&coff, binary.LittleEndian, uint32(0x40000040))

	coff.Write(rsrc.Bytes())
	coff.Write(relocs.Bytes())

	// 18-byte static section symbol ".rsrc"
	coff.Write(sectName[:])
	_ = binary.Write(&coff, binary.LittleEndian, uint32(0))
	_ = binary.Write(&coff, binary.LittleEndian, int16(1))
	_ = binary.Write(&coff, binary.LittleEndian, uint16(0))
	coff.Write([]byte{3, 0})
	_ = binary.Write(&coff, binary.LittleEndian, uint32(4))

	if err := os.WriteFile("rsrc_windows_amd64.syso", coff.Bytes(), 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "write syso: %v\n", err)
		os.Exit(1)
	}
}
