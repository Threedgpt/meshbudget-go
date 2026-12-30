package meshbudget

import (
	"encoding/binary"
	"testing"
)

func makeTestGLB(jsonBody string) []byte {
	raw := []byte(jsonBody)
	for len(raw)%4 != 0 {
		raw = append(raw, ' ')
	}
	total := 20 + len(raw)
	buf := make([]byte, total)
	binary.LittleEndian.PutUint32(buf[0:4], 0x46546C67)
	binary.LittleEndian.PutUint32(buf[4:8], 2)
	binary.LittleEndian.PutUint32(buf[8:12], uint32(total))
	binary.LittleEndian.PutUint32(buf[12:16], uint32(len(raw)))
	binary.LittleEndian.PutUint32(buf[16:20], 0x4E4F534A)
	copy(buf[20:], raw)
	return buf
}

func TestInspectGLB(t *testing.T) {
	glb := makeTestGLB(`{"asset":{"version":"2.0"},"meshes":[{}],"materials":[{}],"textures":[{},{}],"images":[{}]}`)
	info, err := InspectGLB(glb)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Version != 2 || info.Meshes != 1 || info.Textures != 2 {
		t.Fatalf("unexpected GLBInfo: %+v", info)
	}
}

func TestInspectBinarySTL(t *testing.T) {
	stl := make([]byte, 84+2*50)
	copy(stl[0:11], "3D GPT mesh")
	binary.LittleEndian.PutUint32(stl[80:84], 2)

	info, err := InspectBinarySTL(stl)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Triangles != 2 || info.HeaderText != "3D GPT mesh" {
		t.Fatalf("unexpected BinarySTLInfo: %+v", info)
	}
	if _, err := InspectBinarySTL(stl[:100]); err == nil {
		t.Fatal("expected error for truncated STL buffer")
	}
}

func TestEstimateVRAMMB(t *testing.T) {
	mb, err := EstimateVRAMMB(2048, 3, 4, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mb != 64.0 {
		t.Fatalf("expected 64.0 MB, got %v", mb)
	}
}
