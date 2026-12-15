# Contributing to Gregal

Bug reports, translations, documentation and tests are welcome. Use the [issue forms](https://github.com/alsolanes/gregal/issues/new/choose) to describe a problem or discuss a larger design before building it. Follow the [security policy](SECURITY.md) for private reports.

## Find the right directory

| Area | Start here |
| --- | --- |
| Agent loop and tools | `internal/agent`, `internal/tools` |
| Providers, streaming and model profiles | `internal/llm` |
| Web server, Code and Vents | `internal/web`, `internal/web/app` |
| Terminal and desktop | `internal/tui`, `desktop` |
| Android and Telegram | `android`, `internal/telegram` |
| Integration clients | `client`, `harness`, `python`, `examples` |

### Follow a model turn

Start with [the shared loop](internal/agent/loop.go). For Code, [the conductor](internal/agent/conductor.go) prepares each model request. For Vents and Plan, [plan.go](internal/web/plan.go) wires the loop together.

| If you are changing… | Read first | Keep this behavior |
| --- | --- | --- |
| Model requests | [winds_loop_model.go](internal/web/winds_loop_model.go) | The final request offers no tools, with or without streaming. |
| Progress in chat | [winds_loop_events.go](internal/web/winds_loop_events.go) | Parallel tools share one event stream. Activity labels must keep arguments private. |
| Permissions | [winds_loop_permissions.go](internal/web/winds_loop_permissions.go) | Resolve permissions before the batch runs. Keep explicit denials in force and record actions skipped without a live user. |
| Tool execution | [winds_loop_tools.go](internal/web/winds_loop_tools.go) | Consume each browser handoff once and mask secrets in both results and errors. |
| Local Qwen | [qwen_effort.go](internal/agent/qwen_effort.go) and [grounding.go](internal/agent/grounding.go) | Use the original transcript to verify answers. Compact only the outgoing request. |

Run `go test ./internal/web ./internal/agent -run 'Test(WindLoop|Qwen|AdaptiveQwen)'` for a quick check before the full suite.

## Develop locally

Fork the project, clone your fork and create a topic branch from `main`. Use the version of Go in [go.mod](go.mod). CI also uses Node.js 24 and Python 3.10. Use a virtual environment for Python. The standard tests use fixtures. Live model tests can send prompts to providers and incur charges, so run them only with a test configuration you control.

```sh
go test ./...
go vet ./...
npm ci --prefix desktop
node --experimental-vm-modules --test internal/web/*.test.js internal/web/app/*.test.cjs desktop/*.test.js scripts/*.test.cjs
node scripts/verify-vendor.cjs
python -m pip install -e ./python
python -m unittest discover -s python/tests
```

For an end-to-end pass, build the backend and make Playwright available to Node. The browser scripts default to Microsoft Edge. Use `BENCH_BROWSER=chrome` to select installed Chrome. Each check starts with a temporary profile. The suite uses local model fixtures. Add `--electron` to exercise the desktop shell after installing the dependencies in `desktop`. Add `--news` to include a live public RSS search for Girona.

```sh
go build -o gregal .
node scripts/check-workspace.cjs ./gregal
node scripts/check-workspace.cjs ./gregal --only=docs-suggestions,docs-sync
```

On Windows, use `gregal.exe` as the build output and pass `.\gregal.exe` to the script. Keep the individual browser checks that accept a port pointed at a disposable test instance. The suite creates and edits synthetic files and changes test preferences.

For Android use JDK 21, the Android SDK and the wrapper in `android/`. Run `./gradlew testDebugUnitTest assembleDebug -Pgregal.plotsPreview` or use `gradlew.bat` on Windows.

## Submit a pull request

1. Keep each change focused. Use `gofmt` on Go files and add a regression test for bug fixes.
2. Keep English and Catalan UI strings consistent. Document any change that affects setup, configuration, updates or data handling.
3. Use synthetic examples. Keep credentials, local configuration, private screenshots and session data out of commits. Review `git diff --cached` before committing.
4. Describe the affected clients and the checks you ran. State any checks you could not run. Maintainers review changes against the [CI workflows](.github/workflows).

By contributing you agree to distribute your changes under the [MIT License](LICENSE). Keep third-party licenses and attribution with the corresponding files.
