# ADR 0009: Phase 1 end-to-end compiler pipeline

- Status: Accepted for the initial runnable vertical slice
- Scope: NDL source file to execution of main

## Decision

The compiler facade coordinates lexing, parsing, semantic analysis, typed IR
lowering and verification, then bytecode lowering. It stops at the first phase
that reports errors and returns structured diagnostics with intermediate
artifacts produced so far.

The CLI exposes the command ndl run FILE. The runtime standard library injects
print as a host function; compiler frontend and bytecode packages do not import
runtime or framework packages.

The initial runner invokes main with no arguments. The first print host
function accepts one scalar Int, String, or Bool value and writes one line.

## Deliberately deferred

Command installation, package management, build artifacts, bytecode persistence,
source maps, richer diagnostics rendering, configurable entry points, command
flags, and framework integration remain outside this vertical slice.
