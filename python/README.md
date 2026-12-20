# cyberpunk-shared

Python code that more than one app's local service uses. MIT, like the rest of `sharable_assets`.

| Module | What |
|---|---|
| `cyberpunk_shared.phrases` | Topic groups: noun phrases (TextBlob), a co-occurrence graph with PMI weights, pruning, hierarchical Leiden (graspologic-native) with a fixed seed, and matching new groups to old ones. |
| `cyberpunk_shared.kernels` | Jupyter kernel runs and sessions: `Run` (outputs in the nbformat shape, long streams cut), `Session` (one kernel, a reader thread for iopub), `find_uv`, `venv_python`. Each app keeps its own pool. |

## Using it

- **An app installed from source** (the Zettelkasten): a git dependency pinned to a commit, so
  a clone of the app alone installs.
  ```toml
  [tool.uv.sources]
  cyberpunk-shared = { git = "https://github.com/arkane-dev/neondeck", subdirectory = "python", rev = "<commit>" }
  ```
  Its `make setup` then installs this folder over it, editable, when `sharable_assets` is
  checked out next to the app. Changes here show up there at once. Move `rev` forward when
  they're pushed.
- **An app that embeds its service** (Construct Lab): `go:embed` can't reach outside the app's
  folder, so `make shared` copies `src/cyberpunk_shared` into the service's `src/` before each
  build. The copy is in `.gitignore`, and a test fails when it's stale. Change the code here,
  never in the copy.

## Tests

```sh
uv run --group dev pytest
```
