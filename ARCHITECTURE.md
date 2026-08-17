# ProjectBrocolli architecture

ProjectBrocolli is a cross-platform local development bootstrapper. It turns a
project specification into a verified runtime environment, installed project
dependencies, and stable project commands.

## Goals

- Provide the same project-facing commands on Windows, macOS, and Linux.
- Keep normal setup reproducible by resolving versions once and using a lockfile.
- Automate machine changes only after an explicit confirmation (or `--yes`).
- Orchestrate existing ecosystem tools rather than replacing them.
- Run independent work concurrently while preserving declared dependencies.

## Command model

The initial command surface is deliberately small:

```text
brocolli init       Create a product-spec.json interactively or from defaults
brocolli doctor     Report runtime availability and version compatibility
brocolli setup      Verify runtimes and run declared project setup commands
brocolli run <name> Run a command from product-spec.json
brocolli new <name> Create a project from a bundled template
```

`brocolli dev`, `brocolli build`, and similar command aliases can be added once
the core runner is stable. Until then, `brocolli run dev` is unambiguous and
avoids reserving arbitrary command names.

## Configuration and locking

`product-spec.json` is committed to source control. It expresses intent:

```json
{
  "name": "example-api",
  "runtimes": {
    "python": { "version": "3.12", "strategy": "latest-patch" },
    "node": { "version": "22", "strategy": "latest-lts" }
  },
  "setup": [
    { "id": "python-deps", "run": "uv sync", "dependsOn": ["python"] }
  ],
  "commands": {
    "dev": { "run": "uv run fastapi dev main.py" },
    "test": { "run": "uv run pytest" }
  }
}
```

`brocolli.lock.json` is also committed. It records exact resolved versions,
their source, and checksums. `brocolli setup` uses the lockfile and never
silently upgrades versions. An explicit `brocolli update` command will resolve
new releases within a manifest policy in a later milestone.

The repository ships [a JSON schema](schemas/product-spec.schema.json) for
editor validation and autocomplete.

## Layers

```text
cmd/brocolli              Thin executable entrypoint
internal/app              Command use cases (setup, doctor, run, new)
internal/config           Manifest and lockfile types, loading, validation
internal/runtime          Process execution, cancellation, output streaming
internal/scheduler        Dependency graph and bounded parallel execution
internal/installers       Tool detection and installation-provider interfaces
internal/platform         OS/architecture discovery and OS-only behavior
internal/templates        Bundled and remote template discovery/rendering
internal/state            Cache, installation state, and resolved metadata
internal/ui               Prompts, progress events, human/JSON rendering
templates                 Embedded starter projects
```

The `app` layer owns user-facing workflows. It depends on interfaces exposed by
the lower layers, not on a particular package manager. This makes command
behavior testable with fake installers and runners.

## Terminal experience

The interactive terminal experience uses Bubble Tea. `brocolli doctor` renders
a live, colour-coded runtime dashboard while checks complete concurrently. The
same event model will power the `setup` task timeline, confirmation screens, and
eventual interactive `init` flow. Non-interactive output remains plain text for
CI pipelines and redirected logs.

## Runtime installation

An installer provider is selected by platform and availability:

```text
existing compatible version
  -> configured version manager (mise / uv / fnm)
  -> native package manager (winget / brew / apt / dnf / pacman)
  -> verified official release archive
  -> actionable manual-install guidance
```

Machine-wide changes require confirmation. `--check-only` only reports the
plan; `--yes` permits non-interactive execution for CI and onboarding.

The current implementation provides native-package-manager plans for Windows
(`winget`), macOS (`brew`), and Linux (`apt-get`, `dnf`, or `pacman`). A plan is
always displayed before execution. Installation requires `--install-missing`
and an interactive confirmation, or the explicit CI-oriented `--yes` flag.

## Scheduling and concurrency

Every setup step becomes a node in a dependency graph. The scheduler runs
ready, independent nodes concurrently, subject to a configurable worker limit.
It must:

- wait for dependency completion before launching a node;
- stop launching work after a failure;
- cancel active subprocesses on Ctrl+C;
- stream output with a step prefix;
- return a deterministic summary of success and failure.

Examples: Python, Node, and Go checks can run together; `uv sync` waits for
Python and `npm ci` waits for Node.

## Cross-platform boundaries

Core code does not branch on operating system. OS-specific behavior belongs in
the `platform` and `installers` packages. Go's `runtime.GOOS` and
`runtime.GOARCH` select behavior, while build tags are reserved for operations
that genuinely need platform-specific APIs (for example, Windows PATH updates).

## Security and safety

- Treat `product-spec.json` as executable project configuration; clearly show
  commands before first execution when interactive.
- Do not elevate privileges automatically.
- Verify hashes/signatures for direct downloads before extraction.
- Keep downloaded artifacts in a cache outside the project directory.
- Never modify a global PATH without confirmation and a reversible record.

## Bundled templates

The binary embeds these offline-capable starter projects:

- `python-server`: a minimal Python application managed by `uv`;
- `python-mcp-server`: a FastMCP stdio server;
- `node-mcp-server`: a JavaScript MCP stdio server;
- `node-ts-server`: a Fastify TypeScript HTTP server;
- `nextjs-app`: a TypeScript Next.js App Router application;
- `go-server`: a standard-library Go HTTP server.

Every template contains its own `product-spec.json`, so its `dev`, `build`, and
`test` commands are immediately available through Brocolli.

## Implemented foundation

1. Parse and validate `product-spec.json`, including setup dependency cycles.
2. Verify Python, Node, Go, and `uv` concurrently, including requested-version
   compatibility.
3. Run project commands through `brocolli run <name>` or direct aliases such as
   `brocolli dev`.
4. Scaffold each bundled template from the embedded binary.
5. Execute independent setup steps with a dependency-aware bounded scheduler.
6. Write exact detected versions to `brocolli.lock.json` after successful setup.

Future work: verified direct-release downloads, remote template registries,
checksum recording, a full setup event timeline, and a plugin API.
