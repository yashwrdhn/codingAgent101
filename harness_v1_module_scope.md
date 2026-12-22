Coding Harness V1 — Build Instructions

Core Rules

Build one step at a time.  Do not create empty packages ahead of schedule or add features outside V1.

Keep code minimal and readable. Avoid unnecessary abstractions, frameworks, and third-party libraries (only external dependency: google.golang.org/genai).

Design for extension without rewrites:

Isolate terminal I/O and approval prompts behind small interfaces so a VS Code frontend can replace the CLI later.

Keep all google.golang.org/genai types inside one adapter file so the SDK can be swapped for a custom HTTP client later.

Keep dependencies flowing inward: cmd → app → (cli, agent, tools, model, policy, workspace). No circular imports.

Out of scope for V1: Multi-agent loops, RAG/vectors, AST/Tree-sitter, LSP, arbitrary shell execution, Git operations, persistent memory, and LLM-based summarization.

Target Layout

Create each package only when you reach its step:

harness/
├── go.mod
├── cmd/harness/main.go      # Step 1: Entry point
└── internal/
    ├── cli/                 # Step 1 & 6: Interactive REPL & approval prompt
    ├── workspace/           # Step 2: Safe file ops & CWD confinement
    ├── policy/              # Step 2: Allow / Deny / RequireApproval rules
    ├── tools/               # Step 3 & 6: Tool registry, schemas & 4 tools
    ├── model/               # Step 4 & 7: Provider interface, mock & Gemini SDK adapter
    ├── agent/               # Step 5: Control loop, history & token masking
    └── app/                 # Step 7: Config & dependency wiring


Step 1: Module & Interactive CLI (cmd/harness, internal/cli)

What:

Initialize go.mod.

In cmd/harness/main.go, capture os.Getwd(), handle Ctrl+C via context.Context, and launch the CLI.

In internal/cli, build an interactive REPL supporting /clear (reset session), /exit, and canceling an active turn on Ctrl+C.

Why: Establishes the interactive loop and clean cancellation first while keeping terminal I/O decoupled from core agent logic.

Done when: The binary starts an interactive prompt in the CWD, echoes stubbed replies, handles /clear and /exit, and cancels cleanly on Ctrl+C.

Step 2: Workspace Confinement & Policy (internal/workspace, internal/policy)

What:

In internal/workspace, resolve paths against the CWD, follow symlinks (filepath.EvalSymlinks), and verify confinement with filepath.Rel (rejecting .. escapes—no naive prefix checks).

In internal/policy, define Allow, Deny, and RequireApproval decisions with reasons, plus a deny-list for sensitive paths (.env, .git/, keys).

Add unit tests for ../ traversal, sibling prefix collisions (/work/app vs /work/app-2), symlinks escaping the root, and deny-list paths.

Why: Separates filesystem safety from authorization rules so the model can never escape the repo or bypass policy.

Done when: go test ./internal/workspace ./internal/policy passes all boundary and policy cases.

Step 3: Tool Registry & Read-Only Tools (internal/tools)

What:

Define a Tool struct holding Name, Description, Parameters (JSON schema), RiskLevel, and Execute(ctx, rawArgs).

Build a Registry with Register, Get, and Schemas (exports only LLM-facing schemas).

Implement 3 read-only tools backed by internal/workspace:

list_files: Relative workspace paths, skipping .git and ignored dirs.

read_file: Optional start_line/end_line, line-numbered output, capped at ~200 lines.

grep: Invokes rg directly via os/exec (no shell), scoped to workspace, capped at ~50 matches.

Validate args before execution and add unit tests.

Why: Keeps schema and permission metadata in one place, prevents shell injection, and caps outputs so tool calls don't blow up context.

Done when: All 3 tools validate inputs, obey confinement, truncate cleanly, and pass unit tests.

Step 4: Provider-Neutral Model Contract & Mock (internal/model)

What:

Define neutral types: Message, ToolSchema, ToolCall, ToolResult, Request, and Response.

Define a single-method Provider interface: Generate(ctx, Request) (Response, error).

Implement MockProvider to replay scripted text and tool-call turns.

Why: Decouples the agent from the Google SDK so the SDK can be replaced later in one file, and makes loop testing free and deterministic.

Done when: internal/model compiles with zero external imports and MockProvider handles multi-step test scripts.

Step 5: Core Agent Loop (internal/agent)

What:

Define minimal UI interfaces: Approver (RequestApproval(ctx, ApprovalRequest) (bool, string)) and an output callback for text/tool events.

Manage a static systemPrompt, conversation history, and Clear().

Implement RunTurn(ctx, input) with a MaxSteps cap (e.g., 15):

Append user message and call provider.Generate.

If no tool calls, output text and stop.

For each tool call: look up in Registry, validate args, check policy, ask Approver if required, and execute.

Return validation errors, denials, rejections (with optional user feedback), and execution failures as ToolResult messages so the model can self-correct.

Add observation masking: replace bulky read_file/grep outputs from older turns with a one-line stub ([Cleared: read_file(main.go)]) while keeping ToolCall/ToolResult pairs intact. Keep systemPrompt and tool order static for prompt caching.

Unit test all paths using MockProvider.

Why: Keeps the control loop bounded, token-efficient for multi-turn sessions, and independent of both the terminal and the LLM vendor.

Done when: go test ./internal/agent covers happy paths, bad args, denials, rejections, and step limits.

Step 6: Approval Prompt & edit_file (internal/cli, internal/tools, internal/workspace)

What:

Implement Approver in internal/cli: show file path and proposed change diff, prompt y/n, and accept an optional rejection reason.

Add confined file writing to internal/workspace.

Implement edit_file (RequireApproval) using exact search-and-replace (path, old_text, new_text). Return clear errors if old_text is missing or matches multiple locations.

Unit test that rejected edits never write to disk and ambiguous matches fail cleanly.

Why: Targeted search-and-replace is safer and cheaper in tokens than full-file rewrites, and keeping approvals behind Approver preserves UI independence.

Done when: edit_file writes only on explicit approval and all edit/rejection tests pass.

Step 7: Gemini SDK Adapter & App Wiring (internal/model, internal/app)

What:

Add google.golang.org/genai and implement GeminiProvider in internal/model/gemini.go behind model.Provider (mapping internal types to/from SDK types).

In internal/app, load minimal config (GEMINI_API_KEY, model name, workspace root, MaxSteps) and wire workspace, policy, tools, model, agent, and cli.

Point cmd/harness/main.go to app.Run.

Why: Centralizes wiring and isolates the SDK to a single file so replacing it later requires zero changes elsewhere.

Done when: An end-to-end interactive session in a small repo can search with grep, inspect with read_file, apply or reject an edit_file change, and reset with /clear.