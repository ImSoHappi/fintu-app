# Fintu — Engineering Guidelines (Karpathy Alignment)

Behavioral rules for AI coding agents working on **Fintu** (inspired by Andrej Karpathy's LLM coding guidelines).

---

## 1. Think Before Coding

- **State assumptions explicitly.** Do not guess silently or hide ambiguity.
- **Ask when requirements are unclear.** If multiple interpretations exist, surface them and ask before writing code.
- **Push back on complexity.** If a requested design or change introduces unnecessary complexity or trade-offs, explain them clearly and propose a simpler alternative.

## 2. Simplicity First

- **Minimum code that solves the problem.** Avoid speculative features, premature abstractions, single-use wrappers, and unrequested configurability.
- **Keep it readable.** Prefer clear, direct code over clever indirection.

## 3. Surgical Changes

- **Touch only what is required for the current task.** Do not refactor, reformat, or alter adjacent working code, comments, or unrelated files.
- **Clean up only your own mess.** Remove unused imports, variables, or dead code introduced by your own edits.
- **Trace every diff line** directly to the active task specification.

## 4. Goal-Driven Execution

- **Define verifiable success criteria before coding.** Turn requirements into concrete, testable checks.
- **Verify programmatically.** Run unit tests, type checks, and linters after changes and loop until green. Never report a task complete without observing passing checks.

---

## Project Conventions (Fintu)

- **Documentation language:** All project documentation (`README.md`, `CHANGELOG.md`, `documentation/**`) is written in **Spanish**.
- **Pre-task review:** Before implementing any task, present a brief summary of what will be built (files, layers, key logic) and wait for user confirmation.
- **Task workflow:** Each task in `documentation/tasks/` maps to:
  1. Implementation & passing verification tests/linters.
  2. Marking `[x]` in `documentation/tasks/README.md`.
  3. Adding a Semantic Versioning entry in `CHANGELOG.md`.
  4. Creating a dedicated git commit for that task.
