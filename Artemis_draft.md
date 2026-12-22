# AGENT ARCHITECTURE SESSION STATE & HANDOFF CONTEXT

## 1. Project Vision & Identity
- **Project Name:** Kite (formerly the name of the workflow engine; now the core system ecosystem).
- **Core Goal:** Architect a production-grade, local, multi-agent autonomous coding agent and runtime built on top of an event-driven Go workflow engine.
- **Key Benchmarks/Inspirations:** Aider (Architect/Editor pattern, Git-plumbing), Claude Code, OpenHands, Google Anti-Gravity (Artifact/Dagger concepts), and Temporal/Inngest/Restate (durable execution patterns).

## 2. Core Architectural Pillars Established

### A. Environment & Windows Safety
- **OS Reality:** Native Windows CLI execution lacks implicit OS sandboxing; processes run with the host user's full permissions.
- **Security Strategy:** Software consent gates (approval prompts) + deterministic execution gating. Isolation is achieved via WSL 2 / Docker containers or Git Worktrees for concurrent agent sessions.

### B. Execution-Centric Gating (Security & Safety)
- **Deterministic Bouncers (No LLM-on-LLM filtering):**
  - **Path Traversal Check:** `Path.HasPrefix(TargetFile, WorkspaceRoot)` blocks out-of-workspace reads/writes.
  - **Binary Alllists:** Restricts shell tools to pre-approved executables (`go`, `npm`, `git`).
  - **Schema Enforcement:** Rigid type constraints on tool inputs.
  - **Prompt Injection Defense:** Wrap workspace data in semantic XML tags (`<untrusted_data_source>`) with system-level instruction hierarchy.

### C. Planner-Actor Architecture & Information Flow
- **Discovery Phase (Read-Only):** Planner executes RAG, AST, and symbol search tool calls to discover dependencies *before* freezing the plan.
- **Shared Memory Cache:** Search results and code chunks discovered by the Planner are saved in a shared session cache and passed via a "Context Envelope" to prevent redundant tool/RAG calls by the Actor.
- **Escalation Triggers:** Actor handles minor local patch discrepancies and syntax fixes autonomously. Hard escalation back to the Planner occurs only on structural failures (e.g., missing targets, 3+ consecutive test failures).

### D. Advanced Context Management & Semantic Compression
- **Three-Tier Memory System:**
  1. *Tier 1 (In-Context Working Memory):* Lossless verbatim context for active turns/files.
  2. *Tier 2 (Compressed Session Memory):* Triggered at ~75–80% window capacity using anchored incremental summarization (structured state: intents, touched files, constraints).
  3. *Tier 3 (External Persistent Memory):* Capped at 500–1000 tokens for user preferences, stack rules, and cross-session constraints.
- **Extractive Pruning:** Deterministically strip non-essential compiler bloat and test logs before feeding to LLM.

### E. State Checkpointing & Time Travel (Git Plumbing)
- **Tree-Hash Snapshots (`git write-tree`):** Intermediate steps use raw Git tree hashes directly from the index, avoiding `git log` history pollution and messy commits.
- **Cascading Failure Recovery:**
  - *Local Repair Loop:* Minor compilation or missing import errors bypass rollbacks and undergo micro-fixes in place.
  - *Hard Rollback:* Multi-test breakdown or structural failure triggers a restore (`git read-tree <hash> && git checkout-index -f -a`).
  - *Finalization:* Verified code is committed via `git commit-tree` upon task completion.
- **Session Isolation:** Multi-agent parallelism uses **Git Worktrees** (`git worktree add ...`) to give each agent an isolated working folder and index without collisions.

### F. Graph Engineering & Workflow Engine Foundation
- **Graph Topology:** Nodes represent specialized agents/functions (Planner, AST Discovery, Actor Patch, LSP Verifier); Edges handle conditional control flow.
- **Kite Engine Role:** Manages DAG execution, state persistence, step journaling, event streaming (`StepStarted`, `DiffGenerated`), and durable pause/resume interrupts for human-in-the-loop controls.
- **Model Routing Matrix:**
  - *Tier 1 (Planner/Reviewer):* Frontier/Reasoning models (Opus class / High-end MoE).
  - *Tier 2 (Actor/Implementer):* Mid-tier workhorse models (Sonnet class / 32B-70B coding models).
  - *Tier 3 (Navigator):* Lightweight, high-speed models (Haiku class / <10B models).

## 3. Immediate Next Steps / Open Directions
1. Translating these architectural specifications into Go code package structures (`internal/engine`, `internal/agent`, `internal/checkpoint`, `internal/sandbox`).
2. Defining the exact interfaces for the Kite Engine event loop, Git Worktree manager, and LSP diagnostic parser.