package pe

import (
	"bytes"
	"encoding/binary"
	"testing"
)

// PE32 Optional Header layout:
//   [0..27]   Standard fields (28 bytes, includes BaseOfData)
//   [28..95]  Windows-specific fields (68 bytes)
//     offset 68: Subsystem (2 bytes)
//     offset 92: NumberOfRvaAndSizes (4 bytes)
//   [96..]    Data directories (8 bytes each)
//   Total with 16 data dirs: 96 + 128 = 224
//
// PE32+ Optional Header layout:
//   [0..23]   Standard fields (24 bytes, no BaseOfData)
//   [24..111] Windows-specific fields (88 bytes, ImageBase is 8 bytes)
//     offset 68: Subsystem (2 bytes)
//     offset 108: NumberOfRvaAndSizes (4 bytes)
//   [112..]   Data directories (8 bytes each)
//   Total with 16 data dirs: 112 + 128 = 240

func buildMinimalPE(t *testing.T, machine uint16, subsystem uint16, dllNames []string, addCLR bool) []byte {
	t.Helper()

	is64 := machine == 0x8664

	// DOS header (64 bytes)
	dosHeader := make([]byte, 64)
	binary.LittleEndian.PutUint16(dosHeader[0:], 0x5A4D)
	peSigOffset := uint32(64)
	binary.LittleEndian.PutUint32(dosHeader[60:], peSigOffset)

	peSig := []byte{'P', 'E', 0, 0}

	var optHeaderSize uint16
	var ddOffset int
	var numRvaOffset int
	if is64 {
		optHeaderSize = 240
		ddOffset = 112
		numRvaOffset = 108
	} else {
		optHeaderSize = 224
		ddOffset = 96
		numRvaOffset = 92
	}

	// COFF header (20 bytes)
	coffHeader := make([]byte, 20)
	binary.LittleEndian.PutUint16(coffHeader[0:], machine)
	binary.LittleEndian.PutUint16(coffHeader[2:], 1) // NumberOfSections
	binary.LittleEndian.PutUint16(coffHeader[16:], optHeaderSize)
	if is64 {
		binary.LittleEndian.PutUint16(coffHeader[18:], 0x0022)
	} else {
		binary.LittleEndian.PutUint16(coffHeader[18:], 0x0102)
	}

	optHeader := make([]byte, optHeaderSize)

	if is64 {
		binary.LittleEndian.PutUint16(optHeader[0:], 0x20b) // PE32+ magic
	} else {
		binary.LittleEndian.PutUint16(optHeader[0:], 0x10b) // PE32 magic
	}

	// Subsystem at offset 68 for both PE32 and PE32+
	binary.LittleEndian.PutUint16(optHeader[68:], subsystem)

	// NumberOfRvaAndSizes
	binary.LittleEndian.PutUint32(optHeader[numRvaOffset:], 16)

	// Layout: headers then section data
	sectionHeaderSize := 40
	headersEnd := int(peSigOffset) + 4 + 20 + int(optHeaderSize) + sectionHeaderSize
	sectionDataOffset := ((headersEnd + 511) / 512) * 512
	sectionDataSize := 512

	var importData []byte
	if len(dllNames) > 0 {
		importData = buildImportData(dllNames, uint32(sectionDataOffset))
		if len(importData) > sectionDataSize {
			sectionDataSize = ((len(importData) + 511) / 512) * 512
		}

		// Import directory = data directory index 1
		iddOffset := ddOffset + 1*8
		binary.LittleEndian.PutUint32(optHeader[iddOffset:], uint32(sectionDataOffset))
		binary.LittleEndian.PutUint32(optHeader[iddOffset+4:], uint32(len(importData)))
	}

	if addCLR {
		clrOffset := ddOffset + 14*8
		binary.LittleEndian.PutUint32(optHeader[clrOffset:], 0x2000)
		binary.LittleEndian.PutUint32(optHeader[clrOffset+4:], 72)
	}

	// Section header
	sectionHeader := make([]byte, 40)
	copy(sectionHeader[0:], []byte(".text"))
	binary.LittleEndian.PutUint32(sectionHeader[8:], uint32(sectionDataSize))
	binary.LittleEndian.PutUint32(sectionHeader[12:], uint32(sectionDataOffset))
	binary.LittleEndian.PutUint32(sectionHeader[16:], uint32(sectionDataSize))
	binary.LittleEndian.PutUint32(sectionHeader[20:], uint32(sectionDataOffset))
	binary.LittleEndian.PutUint32(sectionHeader[36:], 0x60000020)

	var buf bytes.Buffer
	buf.Write(dosHeader)
	buf.Write(peSig)
	buf.Write(coffHeader)
	buf.Write(optHeader)
	buf.Write(sectionHeader)

	for buf.Len() < sectionDataOffset {
		buf.WriteByte(0)
	}

	if len(importData) > 0 {
		buf.Write(importData)
	}
	for buf.Len() < sectionDataOffset+sectionDataSize {
		buf.WriteByte(0)
	}

	return buf.Bytes()
}

func buildImportData(dllNames []string, sectionRVA uint32) []byte {
	descCount := len(dllNames) + 1
	descSize := descCount * 20

	type nameEntry struct {
		offset int
		name   string
	}
	var names []nameEntry
	nameOffset := descSize
	for _, name := range dllNames {
		names = append(names, nameEntry{offset: nameOffset, name: name})
		nameOffset += len(name) + 1
	}

	data := make([]byte, nameOffset)

	for i, ne := range names {
		desc := data[i*20 : (i+1)*20]
		// Name field is an RVA: section base RVA + offset within section
		binary.LittleEndian.PutUint32(desc[12:], sectionRVA+uint32(ne.offset))
	}

	for _, ne := range names {
		copy(data[ne.offset:], ne.name)
		data[ne.offset+len(ne.name)] = 0
	}

	return data
}

func TestInspectReaderAt_Amd64GUI(t *testing.T) {
	peBytes := buildMinimalPE(t, 0x8664, 2, []string{"KERNEL32.dll", "USER32.dll", "kernel32.dll"}, false)

	info, err := InspectReaderAt(bytes.NewReader(peBytes), int64(len(peBytes)))
	if err != nil {
		t.Fatalf("InspectReaderAt failed: %v", err)
	}

	if info.Architecture != ArchAmd64 {
		t.Errorf("expected architecture amd64, got %s", info.Architecture)
	}
	if info.Subsystem != SubsystemGUI {
		t.Errorf("expected subsystem GUI, got %s", info.Subsystem)
	}
	if info.IsDotNet {
		t.Error("expected IsDotNet=false")
	}

	expectedDLLs := []string{"kernel32.dll", "user32.dll"}
	if len(info.DLLs) != len(expectedDLLs) {
		t.Fatalf("expected %d DLLs, got %d: %v", len(expectedDLLs), len(info.DLLs), info.DLLs)
	}
	for i, dll := range expectedDLLs {
		if info.DLLs[i] != dll {
			t.Errorf("DLL[%d]: expected %q, got %q", i, dll, info.DLLs[i])
		}
	}
}

func TestInspectReaderAt_Win32CUI(t *testing.T) {
	peBytes := buildMinimalPE(t, 0x14c, 3, []string{"msvcrt.dll"}, false)

	info, err := InspectReaderAt(bytes.NewReader(peBytes), int64(len(peBytes)))
	if err != nil {
		t.Fatalf("InspectReaderAt failed: %v", err)
	}

	if info.Architecture != ArchWin32 {
		t.Errorf("expected architecture win32, got %s", info.Architecture)
	}
	if info.Subsystem != SubsystemCUI {
		t.Errorf("expected subsystem CUI, got %s", info.Subsystem)
	}
	if info.IsDotNet {
		t.Error("expected IsDotNet=false")
	}
	if len(info.DLLs) != 1 || info.DLLs[0] != "msvcrt.dll" {
		t.Errorf("expected [msvcrt.dll], got %v", info.DLLs)
	}
}

func TestInspectReaderAt_CLRHeader(t *testing.T) {
	peBytes := buildMinimalPE(t, 0x14c, 2, []string{"mscoree.dll"}, true)

	info, err := InspectReaderAt(bytes.NewReader(peBytes), int64(len(peBytes)))
	if err != nil {
		t.Fatalf("InspectReaderAt failed: %v", err)
	}

	if !info.IsDotNet {
		t.Error("expected IsDotNet=true when CLR header is present")
	}
}

func TestInspectReaderAt_NoImports(t *testing.T) {
	peBytes := buildMinimalPE(t, 0x8664, 2, nil, false)

	info, err := InspectReaderAt(bytes.NewReader(peBytes), int64(len(peBytes)))
	if err != nil {
		t.Fatalf("InspectReaderAt failed: %v", err)
	}

	if len(info.DLLs) != 0 {
		t.Errorf("expected no DLLs, got %v", info.DLLs)
	}
}

func TestInspectReaderAt_UnknownSubsystem(t *testing.T) {
	peBytes := buildMinimalPE(t, 0x14c, 99, nil, false)

	info, err := InspectReaderAt(bytes.NewReader(peBytes), int64(len(peBytes)))
	if err != nil {
		t.Fatalf("InspectReaderAt failed: %v", err)
	}

	if info.Subsystem != SubsystemUnknown {
		t.Errorf("expected subsystem unknown, got %s", info.Subsystem)
	}
}

func TestInspectReaderAt_InvalidPE(t *testing.T) {
	data := []byte("not a PE file")
	_, err := InspectReaderAt(bytes.NewReader(data), int64(len(data)))
	if err == nil {
		t.Error("expected error for invalid PE, got nil")
	}
}

func TestImportedDLLs_DedupAndSort(t *testing.T) {
	peBytes := buildMinimalPE(t, 0x14c, 2,
		[]string{"Zlib.dll", "abc.dll", "ABC.dll", "zlib.dll", "MIDDLE.dll"}, false)

	info, err := InspectReaderAt(bytes.NewReader(peBytes), int64(len(peBytes)))
	if err != nil {
		t.Fatalf("InspectReaderAt failed: %v", err)
	}

	expected := []string{"abc.dll", "middle.dll", "zlib.dll"}
	if len(info.DLLs) != len(expected) {
		t.Fatalf("expected %d DLLs, got %d: %v", len(expected), len(info.DLLs), info.DLLs)
	}
	for i, dll := range expected {
		if info.DLLs[i] != dll {
			t.Errorf("DLL[%d]: expected %q, got %q", i, dll, info.DLLs[i])
		}
	}
}

func TestArchFromMachine(t *testing.T) {
	tests := []struct {
		machine uint16
		want    Architecture
	}{
		{0x14c, ArchWin32},
		{0x8664, ArchAmd64},
		{0x9999, ArchUnknown},
		{0, ArchUnknown},
	}
	for _, tt := range tests {
		got := archFromMachine(tt.machine)
		if got != tt.want {
			t.Errorf("archFromMachine(0x%x) = %s, want %s", tt.machine, got, tt.want)
		}
	}
}

func TestMapSubsystem(t *testing.T) {
	tests := []struct {
		sub  uint16
		want Subsystem
	}{
		{2, SubsystemGUI},
		{3, SubsystemCUI},
		{0, SubsystemUnknown},
		{99, SubsystemUnknown},
	}
	for _, tt := range tests {
		got := mapSubsystem(tt.sub)
		if got != tt.want {
			t.Errorf("mapSubsystem(%d) = %s, want %s", tt.sub, got, tt.want)
		}
	}
}
