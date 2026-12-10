// Package pe provides utilities for inspecting Windows PE (Portable Executable) files.
package pe

import (
	"bytes"
	"debug/pe"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

// Architecture represents the target architecture of a PE file.
type Architecture string

const (
	ArchWin32   Architecture = "win32"
	ArchAmd64   Architecture = "amd64"
	ArchUnknown Architecture = "unknown"
)

// Subsystem represents the Windows subsystem of a PE file.
type Subsystem string

const (
	SubsystemGUI     Subsystem = "GUI"
	SubsystemCUI     Subsystem = "CUI"
	SubsystemUnknown Subsystem = "unknown"
)

// Info holds the inspected metadata of a PE file.
type Info struct {
	Architecture Architecture `json:"architecture"`
	Subsystem    Subsystem    `json:"subsystem"`
	DLLs         []string     `json:"dlls"`
	IsDotNet     bool         `json:"is_dotnet"`
}

// InspectReaderAt inspects a PE file from an io.ReaderAt with the given size.
func InspectReaderAt(r io.ReaderAt, size int64) (*Info, error) {
	f, err := pe.NewFile(r)
	if err != nil {
		return nil, fmt.Errorf("pe: failed to open PE file: %w", err)
	}
	defer f.Close()

	info := &Info{
		Architecture: archFromMachine(f.Machine),
		Subsystem:    subsystemFromOptionalHeader(f),
	}

	dlls, err := readImportedDLLs(f, r)
	if err != nil {
		// Gracefully handle packed/obfuscated PE files.
		info.DLLs = nil
	} else {
		info.DLLs = dlls
	}

	info.IsDotNet = hasCLRHeader(f)

	return info, nil
}

// InspectFile inspects a PE file at the given path.
func InspectFile(path string) (*Info, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("pe: failed to open %s: %w", path, err)
	}
	defer file.Close()

	stat, err := file.Stat()
	if err != nil {
		return nil, fmt.Errorf("pe: failed to stat %s: %w", path, err)
	}

	return InspectReaderAt(file, stat.Size())
}

func archFromMachine(machine uint16) Architecture {
	switch machine {
	case pe.IMAGE_FILE_MACHINE_I386:
		return ArchWin32
	case pe.IMAGE_FILE_MACHINE_AMD64:
		return ArchAmd64
	default:
		return ArchUnknown
	}
}

func subsystemFromOptionalHeader(f *pe.File) Subsystem {
	switch oh := f.OptionalHeader.(type) {
	case *pe.OptionalHeader32:
		return mapSubsystem(oh.Subsystem)
	case *pe.OptionalHeader64:
		return mapSubsystem(oh.Subsystem)
	default:
		return SubsystemUnknown
	}
}

func mapSubsystem(sub uint16) Subsystem {
	switch sub {
	case 2:
		return SubsystemGUI
	case 3:
		return SubsystemCUI
	default:
		return SubsystemUnknown
	}
}

// readImportedDLLs parses the PE import directory manually since
// debug/pe's ImportedLibraries() is unimplemented for Windows PE.
func readImportedDLLs(f *pe.File, r io.ReaderAt) ([]string, error) {
	var importVA, importSize uint32

	switch oh := f.OptionalHeader.(type) {
	case *pe.OptionalHeader32:
		if oh.NumberOfRvaAndSizes < 2 {
			return nil, nil
		}
		importVA = oh.DataDirectory[1].VirtualAddress
		importSize = oh.DataDirectory[1].Size
	case *pe.OptionalHeader64:
		if oh.NumberOfRvaAndSizes < 2 {
			return nil, nil
		}
		importVA = oh.DataDirectory[1].VirtualAddress
		importSize = oh.DataDirectory[1].Size
	default:
		return nil, nil
	}

	if importVA == 0 || importSize == 0 {
		return nil, nil
	}

	data, err := readRVA(f, r, importVA, importSize)
	if err != nil {
		return nil, fmt.Errorf("reading import directory: %w", err)
	}

	return parseImportDirectory(data, f, r)
}

// readRVA reads data at a given RVA by mapping it through section headers.
func readRVA(f *pe.File, r io.ReaderAt, rva, size uint32) ([]byte, error) {
	for _, s := range f.Sections {
		if rva >= s.VirtualAddress && rva < s.VirtualAddress+s.VirtualSize {
			offset := int64(rva-s.VirtualAddress) + int64(s.Offset)
			buf := make([]byte, size)
			n, err := r.ReadAt(buf, offset)
			if err != nil && err != io.EOF {
				return nil, err
			}
			return buf[:n], nil
		}
	}
	return nil, fmt.Errorf("RVA 0x%x not found in any section", rva)
}

// parseImportDirectory extracts DLL names from raw import directory bytes.
// Each IMAGE_IMPORT_DESCRIPTOR is 20 bytes; a null descriptor terminates the list.
func parseImportDirectory(data []byte, f *pe.File, r io.ReaderAt) ([]string, error) {
	const descSize = 20
	seen := make(map[string]struct{})
	var result []string

	for off := 0; off+descSize <= len(data); off += descSize {
		desc := data[off : off+descSize]

		// A null descriptor (all zeros) terminates the table.
		if isZero(desc) {
			break
		}

		// Name field is at offset 12 in the descriptor.
		nameRVA := binary.LittleEndian.Uint32(desc[12:])
		if nameRVA == 0 {
			continue
		}

		name, err := readNullTerminatedString(f, r, nameRVA)
		if err != nil {
			continue
		}

		lower := strings.ToLower(name)
		if _, ok := seen[lower]; ok {
			continue
		}
		seen[lower] = struct{}{}
		result = append(result, lower)
	}

	sort.Strings(result)
	return result, nil
}

func readNullTerminatedString(f *pe.File, r io.ReaderAt, rva uint32) (string, error) {
	for _, s := range f.Sections {
		if rva >= s.VirtualAddress && rva < s.VirtualAddress+s.VirtualSize {
			offset := int64(rva-s.VirtualAddress) + int64(s.Offset)
			buf := make([]byte, 256)
			n, err := r.ReadAt(buf, offset)
			if err != nil && err != io.EOF {
				return "", err
			}
			buf = buf[:n]
			if idx := bytes.IndexByte(buf, 0); idx >= 0 {
				return string(buf[:idx]), nil
			}
			return string(buf), nil
		}
	}
	return "", fmt.Errorf("RVA 0x%x not found in any section", rva)
}

func isZero(b []byte) bool {
	for _, v := range b {
		if v != 0 {
			return false
		}
	}
	return true
}

// hasCLRHeader checks whether the PE file has a CLR runtime header (.NET assembly).
func hasCLRHeader(f *pe.File) bool {
	var dd []pe.DataDirectory

	switch oh := f.OptionalHeader.(type) {
	case *pe.OptionalHeader32:
		if oh.NumberOfRvaAndSizes >= 15 {
			dd = oh.DataDirectory[0:15]
		}
	case *pe.OptionalHeader64:
		if oh.NumberOfRvaAndSizes >= 15 {
			dd = oh.DataDirectory[0:15]
		}
	default:
		return false
	}

	if len(dd) < 15 {
		return false
	}

	clr := dd[14]
	return clr.VirtualAddress != 0 && clr.Size != 0
}
