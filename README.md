# meshbudget-go

Zero-dependency Go package to inspect binary **GLB (glTF 2.0)** and **binary STL** headers and estimate **WebGL / GPU VRAM** texture budgets.

Maintained by [3D GPT](https://3dgpt.net/) — an online AI image-to-3D and text-to-3D model generator exporting PBR-textured GLB, OBJ, and binary STL meshes.

## Installation

```bash
go get github.com/Threedgpt/meshbudget-go@v0.1.0
```

## Quick Start

```go
package main

import (
	"fmt"
	"os"

	meshbudget "github.com/Threedgpt/meshbudget-go"
)

func main() {
	data, _ := os.ReadFile("model.glb")
	info, err := meshbudget.InspectGLB(data)
	if err != nil {
		panic(err)
	}
	fmt.Printf("GLB v%d: %d meshes, %d textures\n", info.Version, info.Meshes, info.Textures)

	vram, _ := meshbudget.EstimateVRAMMB(2048, 3, 4, true)
	fmt.Printf("Estimated PBR VRAM: %.2f MB\n", vram)
}
```

## Links

- Official Web App: [https://3dgpt.net/](https://3dgpt.net/)
- Asset Pipeline Docs: [https://3d-gpt.readthedocs.io/en/latest/](https://3d-gpt.readthedocs.io/en/latest/)

## License

MIT
