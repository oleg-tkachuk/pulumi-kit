# CI

In [ci.yaml](../.github/workflows/ci.yaml).

| Job | Checks |
|-----|--------|
| Changed paths | whether anything the jobs below read has changed |
| Build, vet and test | `gofmt`, `go vet`, `go fix -diff`, `go test -race`, and prints total coverage |
| Pulumi CLI | installs the CLI at `PULUMI_VERSION` and runs `internal/integration` against it |
| Lint | `golangci-lint` with the set in [.golangci.yaml](../.golangci.yaml), which includes `gosec` |
| Reachable vulnerabilities | `govulncheck`: an advisory only when a vulnerable symbol is actually called |
| Workflow syntax | `actionlint`: schema, expression syntax, `needs:` naming a job that exists, and shellcheck over every `run:` block |
| Workflow permissions | `zizmor`: unpinned actions, dangerous triggers, over-broad tokens — exceptions in [zizmor.yml](../.github/zizmor.yml) |
| Task library lock | installs Task at `TASK_VERSION` and runs `task tasklib:check`: [Taskfile.yaml](../Taskfile.yaml) loads from the lock in `.task/remote/`, and each locked module is what its checksum records |
| Dispatch release | on a push to `main` only, after the eight above — see [releases.md](releases.md) |

```mermaid
flowchart LR
    changes["Changed paths"]
    changes -->|relevant| test["Build, vet and test"]
    changes -->|relevant| integration["Pulumi CLI"]
    changes -->|relevant| lint["Lint"]
    changes -->|relevant| vuln["Reachable vulnerabilities"]
    changes -->|relevant| syntax["Workflow syntax"]
    changes -->|relevant| audit["Workflow permissions"]
    changes -->|relevant| tasklib["Task library lock"]
    test & integration & lint & vuln & syntax & audit & tasklib --> dispatch["Dispatch release<br/>push to main, no failure or cancel"]
    dispatch -.->|repository_dispatch| release["release.yml"]
```

The two workflow jobs are separate rather than two steps in one, because a job
name is a required check: an audit buried inside another job's name leaves
nothing on the pull request saying it ran.

`zizmor` runs through `uvx`, with uv pinned at `UV_VERSION`. It gets
`GH_TOKEN`, because without one it runs offline and skips the audits that need
the API. `--persona=regular` rather than `auditor`: the
auditor persona is documented as tolerating false positives, which is the wrong
contract for a blocking gate.

## Which of them a merge waits for

Seven are required by `main`'s protection: `Changed paths`, `Build, vet and
test`, `Pulumi CLI`, `Lint`, `Reachable vulnerabilities`, `Workflow syntax` and
`Workflow permissions`. `Dispatch release` is not — it never runs on a pull
request. `Task library lock` reports on every pull request and is not in the
protection's list.

A **skipped** required check does not block a merge, which is what makes the
gate below safe.

Renaming a job renames its check, and a required check that never reports again
blocks every open pull request — so a rename is a protection change in the same
breath.

## A documentation change runs nothing

`Changed paths` diffs the pull request and every other job is gated on its
answer, so editing a README reports seven skipped checks rather than building
and scanning the tree.

The filter is an **exclusion** list — documentation, the licence, `.gitignore`
and images — and the direction is the point. An inclusion list has to be
extended for each new kind of input, and forgetting is silent and green: a
change to `.golangci.yaml` that skipped the linter, or to a workflow that
skipped the workflow audits. Excluding documentation cannot fail that way,
because a file type nobody has thought about yet is relevant by default.

Both ways of getting the pattern wrong are quiet, and one of them is
dangerous: too broad, and a change to code is called documentation, every check
reports skipped, and the pull request is green having run nothing.
`internal/ci` reads the pattern out of the workflow and holds it to a table of
real paths — checked by adding `\.go$` to it and watching the gate fail.

A push is diffed too, against the branch's previous head. It used to be
exempt — "a push to main is always relevant" — and that exemption was the whole
gap: merging a README ran the full build on `main` anyway, which is what the
gate was asked to stop.

Three cases have no usable base and mean everything: a push that created the
branch reports all zeros, a force-push can name a commit the clone does not
have, and a pull request event carries no previous head.

`Dispatch release` runs under `always()`, because a documentation-only push
skips the seven checks and a plain `needs` would skip the dispatch with them —
no release would ever be cut for a push that only edits prose. It still refuses
to dispatch after a `failure` or a `cancelled`. Releasing from a push whose
checks were skipped is not a hole: the code is byte-identical to the commit
before it, which was checked. `internal/ci` pins both halves of that condition,
because each has its own way of being quietly wrong.

## Timeouts

Every job in `ci.yaml` allows five minutes. They finish in twenty to
forty-five seconds, so five is generous and the point is to fail fast: a
`setup-go` that hung held a job for the whole ten minutes the workflow used to
allow while its three neighbours had finished in under twenty-five seconds.

In `Build, vet and test` and `Pulumi CLI`, `setup-go` also has a two-minute
timeout of its own, so that failure names the step rather than reporting the
job as slow. The other three jobs that set up Go have no step timeout.

The release job keeps ten minutes. It installs npm dependencies, computes a
version from the whole history and fetches the module twice; cutting it to five
would risk aborting a release that was working.

## The pulumi CLI

The commands take whatever `pulumi` is on `PATH`, so nothing in the module
pins it. `PULUMI_VERSION` in `ci.yaml` is the version they are **proven
against**, and Renovate (`datasource=github-releases`) turns each release into
a pull request whose `Pulumi CLI` check says whether the kit still reads what
that release prints. The canary in `internal/integration` failing on such a
pull request is news rather than a regression: Pulumi has started refusing a
`--target` that matches nothing, and the documentation should say so.

The CLI comes from the GitHub release rather than get.pulumi.com's install
script, so the version that runs is the pin and nothing else, and its archive
is checked against the release's checksum file.

## Runners

Every job, in all three workflows, is pinned to `ubuntu-26.04` rather than
`ubuntu-latest`, which warned on every job that it would migrate to Ubuntu 26
from 19 October 2026. A floating label changes the OS under these jobs on a
date nobody here chose; pinned, that migration was a commit. Spelled per job
because `runs-on` reads neither `env` nor a workflow-level default.

[actionlint.yaml](../.github/actionlint.yaml) declares `ubuntu-26.04` because
actionlint's built-in label list is behind GitHub: it refuses a label whose
runner demonstrably exists, and v1.7.12 is still the newest release. Delete
that file once a release knows the label.

## Pins

Actions are pinned by commit SHA with the tag in a comment, and everything —
the module, the actions, npm, the six tool versions in `ci.yaml`'s `env` and
the task library's tag in `Taskfile.yaml` — is Renovate's, configured in
[renovate.json](../.github/renovate.json).

The task library is the one pin with a lock beside it. `Taskfile.yaml` names a
tag of [taskfiles](https://github.com/oleg-tkachuk/taskfiles), `.task/remote/`
holds what that tag served, and [.taskrc.yml](../.taskrc.yml) makes Task read
the lock rather than fetch. Renovate moves both: the library's own preset
finds the pin and runs `task --yes --offline=false --download tasklib:lock` on
the branch, which `renovate.yaml` allows and makes possible by mounting Task
into Renovate's container. By hand it is `task tasklib:bump VERSION=<tag>`. A
pull request that moved the pin alone fails `Task library lock`.

It replaced Dependabot rather than joining it. Dependabot handles gomod,
github-actions and npm natively but cannot see a version pinned inside a
workflow's `env`, which is the whole reason for the custom manager; and two
bots on the same ecosystems means two pull requests for one bump.

Renovate runs from [renovate.yaml](../.github/workflows/renovate.yaml) rather
than the hosted app, because installing the app needs account rights that were
not available. That costs a `RENOVATE_TOKEN` secret — `GITHUB_TOKEN` cannot
serve, because GitHub starts no workflow run from an event it caused, so the
checks on a Renovate pull request would never run and it could never merge. The
workflow refuses with the exact scopes to grant when the secret is missing.

The `go` line of `go.mod` is Renovate's too, by a rule of its own: by default it
leaves that line alone. Every job builds with the version it names, so a
standard library advisory fails `Reachable vulnerabilities` on every pull
request until the line moves.

The cron decides how often Renovate runs; `renovate.json`'s schedule decides
what it may do when it does. Regular updates wait for the whole of Monday so
they batch into one review; vulnerability alerts and the `go` line are exempt. A manual
`workflow_dispatch` ignores the schedule, which is how a first pass happens
without waiting.

A bump releases nothing, the `go` line apart: tool, action and npm updates are typed `ci` and the
module graph `chore`, neither of which semantic-release acts on. That is right
while the module graph is test-only — a dependency reaching the commands
themselves would need a type it does act on, and `renovate.json` says so. The
`go` line does reach them, being the oldest standard library a consumer can
build them with, so its bump is a `fix`.
