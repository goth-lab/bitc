# BIT-C — Specialized Compiled Language for Edge AI & Bitwise Computing

> **Language / Язык:** English | [Русская документация](docs/ru/LANGUAGE_GUIDE.md)

**BIT-C** is a lightweight compiled programming language (transpiling to SIMD-aligned C99/C11 with OpenMP) designed as a fast, energy-efficient alternative to heavy AI frameworks, GPU compute, and floating-point arithmetic (`float`).

## Project Mission

The primary mission of the project is to engage the community in developing an AI language based on new principles, as well as creating specific implementations of this language for practical tasks. The author draws upon the experience gained from developing BIT-C to inform the foundational concepts for a new generation of operating systems.

## Core Principles

* **100% Integer & Bitwise (No Float, No GPU):** All math relies strictly on integer types (`int`, `i32`, `i16`, `i8`, `u8`), `Q16.16` fixed-point arithmetic, and arbitrary-width bit-vectors `bvec<N>` (`bvec<4>` up to `bvec<2048>+`).
* **Deterministic Memory (No `malloc`, No GC):** Static arenas (`ByteArena`), lock-free style ring buffers (`RingBuffer`), and zero-copy views (`TensorView`, `GrayImageView`) run reliably on both servers and bare-metal microcontrollers.
* **Built-In Testing & IDE Diagnostics:** Native `test "name" { ... }` blocks, batch suite execution (`./bitc test tests/`), and instant editor diagnostics (`./bitc check <file.bc>`).

## Performance Benchmarks (`examples/07_benchmark_hdc.bc`)

Measured on a single Apple Silicon M1 CPU core (`clang -O3 -mcpu=native`, zero floats, zero GPU):

| Benchmark Workload | Iterations | Total Time | Latency | Throughput |
| :--- | :---: | :---: | :---: | :---: |
| **256-bit XNOR + POPCNT** (`bvec<256>`) | 10,000,000 | 18 ms | **1.89 ns/op** | **526.70 M ops/sec** |
| **1024-bit XNOR + POPCNT** (`bvec<1024>`) | 10,000,000 | 47 ms | **4.75 ns/op** | **210.25 M ops/sec** |
| **2-Layer Binary Neural Net** (`256 -> 8 -> 4`) | 1,000,000 | 3 ms | **3.49 ns/op** | **286.45 M ops/sec** |

## Quick Start

```bash
# 1. Build the BIT-C compiler (requires Go and Clang)
go build -o bitc .

# 2. Run Go compiler tests and all 12 standard library unit test suites
go test ./...
./bitc test tests/

# 3. Check a single file without compiling (for editor / CI diagnostics)
./bitc check examples/04_edge_vision_guard.bc

# 4. Run Edge AI, Audio, Agent, and Benchmark examples
./bitc examples/04_edge_vision_guard.bc
./bitc examples/05_edge_audio_wakeword.bc
./bitc examples/06_hybrid_robot_agent.bc
./bitc examples/07_benchmark_hdc.bc
```

## Repository Map

* `main.go`, `lexer.go`, `ast.go`, `parser.go`, `sema.go`, `codegen.go` — BIT-C compiler written in pure Go (`compiler_test.go` holds compiler tests).
* `std/` — Standard library (16 integer-only, zero-allocation modules):
  * *Core:* `test.bc`, `sys.bc`, `mem.bc`, `tensor.bc`, `stream.bc`, `io.bc`
  * *Sensors & Inference:* `encode.bc`, `vision.bc`, `audio.bc`, `learn.bc`, `post.bc`
  * *Cognitive & Agents:* `flow.bc`, `schema.bc`, `context.bc`, `tools.bc`, `reasoning.bc`
* `tests/` — 12 unit test suites covering the entire standard library.
* `examples/` — 7 runnable showcases from dense memory to smart cameras, wake-word audio, autonomous robot agents, and benchmarks.
* `docs/` — Language guide & stdlib reference (English in `docs/`, Russian in `docs/ru/`).
* `specs/` — Architecture specifications (English in `specs/`, Russian in `specs/ru/`).
* `extra/vscode/` — VS Code syntax highlighting and snippets extension (`bitc-lang-1.0.0`).

## Editor Integration (VS Code)

Syntax highlighting, snippets, and semantic diagnostics are provided in [`extra/vscode/`](extra/vscode/). Copy the `bitc-lang-1.0.0` folder into your VS Code extensions directory (e.g., `~/.vscode/extensions/`). In your project root, create or extend `.vscode/tasks.json` to run `./bitc check` on the active file:
```json
{
  "version": "2.0.0",
  "tasks": [
    {
      "label": "BIT-C: Check Active File",
      "type": "shell",
      "command": "${workspaceFolder}/bitc check ${file}",
      "group": { "kind": "build", "isDefault": true },
      "presentation": { "reveal": "silent" },
      "problemMatcher": {
        "owner": "bitc",
        "fileLocation": ["autoDetect", "${workspaceFolder}"],
        "pattern": {
          "regexp": "^(.*):(\\d+):(\\d+):\\s+(error|warning):\\s+(.*)$",
          "file": 1,
          "line": 2,
          "column": 3,
          "severity": 4,
          "message": 5
        }
      }
    }
  ]
}
```

## License & Authors

Copyright (c) 2026 Vladimir Borisenko (Goth) & AI Gemini. Released under the **MIT License** (see `LICENSE`).

Compiler audit, specification alignment, and full test suite verification performed with AI assistance.
