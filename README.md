# Ace of Spade
This is the proof of concept implementation for "Ace of SPADE: Selective and PArtial DEcryption with Post-Quantum Security".

## Requirements
The [Go programming language](https://go.dev/doc/install).

## Benchmarking Instruction
To compile the benchmarks you need to run the following command:

``` bash
go test -benchtime=1x -bench=BenchmarkAoSMc -benchmem -run=^$
```
