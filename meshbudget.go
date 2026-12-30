// Package meshbudget provides zero-dependency offline inspection of binary GLB
// (glTF 2.0) and binary STL headers plus WebGL PBR texture GPU VRAM estimation.
//
// Maintained by 3D GPT (https://3dgpt.net/).
package meshbudget

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
)

// GLBInfo summarizes parsed container metadata from a binary glTF 2.0 (.glb) header.
type GLBInfo struct {
	Version       uint32
	DeclaredBytes uint32
	ActualBytes   int
	Meshes        int
	Materials     int
	Textures      int
	Images        int
}

// BinarySTLInfo summarizes parsed metadata from a binary STL buffer.
type BinarySTLInfo struct {
	HeaderText  string
	Triangles   uint32
	ActualBytes int
}

type gltfRoot struct {
	Meshes    []json.RawMessage `json:"meshes"`
	Materials []json.RawMessage `json:"materials"`
	Textures  []json.RawMessage `json:"textures"`
	Images    []json.RawMessage `json:"images"`
}

// InspectGLB parses a binary GLB (glTF 2.0) byte slice without decoding full mesh geometry.
func InspectGLB(data []byte) (GLBInfo, error) {
	if len(data) < 20 {
		return GLBInfo{}, errors.New("buffer too small to be a valid GLB file (need >= 20 bytes)")
	}
	magic := binary.LittleEndian.Uint32(data[0:4])
	if magic != 0x46546C67 {
		return GLBInfo{}, errors.New("invalid GLB magic header (expected 'glTF')")
	}
	version := binary.LittleEndian.Uint32(data[4:8])
	if version != 2 {
		return GLBInfo{}, fmt.Errorf("unsupported GLB version %d (expected 2)", version)
	}
	declared := binary.LittleEndian.Uint32(data[8:12])
	if int(declared) > len(data) {
		return GLBInfo{}, fmt.Errorf("truncated GLB: header declares %d bytes, got %d", declared, len(data))
	}
	chunkLen := binary.LittleEndian.Uint32(data[12:16])
	chunkType := binary.LittleEndian.Uint32(data[16:20])
	if chunkType != 0x4E4F534A || 20+int(chunkLen) > len(data) {
		return GLBInfo{}, errors.New("missing or truncated GLB JSON chunk")
	}
	var root gltfRoot
	if err := json.Unmarshal(data[20:20+int(chunkLen)], &root); err != nil {
		return GLBInfo{}, fmt.Errorf("invalid GLB JSON chunk: %w", err)
	}
	return GLBInfo{
		Version:       version,
		DeclaredBytes: declared,
		ActualBytes:   len(data),
		Meshes:        len(root.Meshes),
		Materials:     len(root.Materials),
		Textures:      len(root.Textures),
		Images:        len(root.Images),
	}, nil
}

// InspectBinarySTL validates an 80-byte header + triangle count + exact 84 + 50*N byte size.
func InspectBinarySTL(data []byte) (BinarySTLInfo, error) {
	if len(data) < 84 {
		return BinarySTLInfo{}, errors.New("buffer too small to be a binary STL (need >= 84 bytes)")
	}
	tris := binary.LittleEndian.Uint32(data[80:84])
	expected := 84 + int(tris)*50
	if len(data) != expected {
		return BinarySTLInfo{}, fmt.Errorf("invalid binary STL size: expected %d bytes for %d triangles, got %d", expected, tris, len(data))
	}
	header := strings.TrimSpace(strings.TrimRight(string(data[0:80]), "\x00"))
	return BinarySTLInfo{
		HeaderText:  header,
		Triangles:   tris,
		ActualBytes: len(data),
	}, nil
}

// EstimateVRAMMB calculates GPU VRAM in megabytes for a PBR texture set.
func EstimateVRAMMB(resolutionPx, mapCount int, bytesPerPixel float64, includeMipmaps bool) (float64, error) {
	if resolutionPx <= 0 || mapCount < 0 || bytesPerPixel <= 0 {
		return 0, errors.New("resolutionPx and bytesPerPixel must be > 0, mapCount >= 0")
	}
	mipFactor := 1.0
	if includeMipmaps {
		mipFactor = 4.0 / 3.0
	}
	totalBytes := float64(resolutionPx*resolutionPx) * bytesPerPixel * float64(mapCount) * mipFactor
	mb := totalBytes / (1024.0 * 1024.0)
	return math.Round(mb*100) / 100, nil
}
