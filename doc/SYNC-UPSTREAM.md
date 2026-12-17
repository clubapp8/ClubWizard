# Taking changes from the base project

ClubWizard started from the `core/` folder of an earlier GPL-3.0 project (see [NOTICE](../NOTICE) and
[UPSTREAM.md](../UPSTREAM.md) for its address, the base commit and the rename map). Since then every
name was changed, the desktop code was removed, and `cmd/fxcore` was added. A plain `git merge` or
`cherry-pick` therefore conflicts on almost every line. The method below renames the base project's
sources the same way first, then compares.

What stays here and is not taken: `internal/desktop`, `internal/tunservice`, `internal/tunstack`,
`internal/tunapi`, `internal/wfp`, `internal/portowner`, `cmd/` of the base, `scripts/`, `tools/winres`.
What is ours: `cmd/fxcore`, `internal/service/health.go`, `doc/API-ADDITIONS.md`, `-log-format`.

## One-time setup

```bash
git remote add base "$(grep -oE 'https://github\.com/[^ )]+' NOTICE | head -1)"
git fetch base
```

## Method A: compare two renamed snapshots (recommended)

```bash
OLD=$(grep -oE '[0-9a-f]{40}' UPSTREAM.md | head -1)   # the last commit taken
NEW=base/main                                           # a commit, tag or branch
W=/tmp/sync; rm -rf $W; mkdir -p $W
grep -E '^[^ ]+ => [^ ]+$' UPSTREAM.md | sed -E 's/^([^ ]+) => ([^ ]+)$/s#\1#\2#g/' > $W/rename.sed

snap() {   # snap COMMIT DIR: export core/, rename module path and names
  mkdir -p "$2"; git archive "$1" core | tar -x -C "$2" --strip-components=1
  mod=$(head -1 "$2/go.mod" | awk '{print $2}')
  grep -rlI . "$2" | xargs sed -i -e "s#$mod#github.com/clubapp8/ClubWizard#g" -f $W/rename.sed
}
snap "$OLD" $W/old
snap "$NEW" $W/new

# leftover check: must print nothing (add missing pairs to UPSTREAM.md and redo)
grep -rilE "$(sed -n 's/^\([^ ]*\) => .*/\1/p' UPSTREAM.md | paste -sd'|')" $W/new | head

(cd $W && diff -ruN -x desktop -x tunservice -x tunstack -x tunapi -x wfp -x portowner \
    old/internal new/internal; diff -ruN old/tools/sign new/tools/sign; diff -ruN old/mobile new/mobile) > $W/changes.patch
patch -p1 --dry-run < $W/changes.patch      # read the rejects before the real run
patch -p1 < $W/changes.patch
```

Conflicts show up as `.rej` files where our code differs (for example `internal/service`, where
`health.go` and the `failover` field were added). Resolve them by hand, delete the `.rej` and `.orig`
files, then:

```bash
gofmt -l . ; go vet ./... && go test ./...
```

Finally write the new commit hash into `UPSTREAM.md` (the line after "at commit") so the next sync starts there.

## Method B: one commit (cherry-pick style)

```bash
git format-patch -1 <sha> --relative=core --stdout > /tmp/one.patch   # run in the base clone
sed -i -f /tmp/sync/rename.sed /tmp/one.patch                          # also replace the old module path
git am --3way /tmp/one.patch       # or: git apply --3way /tmp/one.patch
```

Skip a commit that only touches the removed desktop packages.

## Review before accepting

- Do not accept changes to the TLS client hello (`internal/firefoxtls`, `proxy/upstream_tls.go`), request
  headers, the User-Agent or the Mozilla protocol without reading them: they define how the program looks
  to Mozilla.
- Keep the app interface: `libfxcore.so`, the flags of `cmd/fxcore`, `FXCORE_READY`, `local-api.token`,
  `X-Local-Token` and the `/api/*` paths. A base change that renames or removes one needs a matching
  change in `cmd/fxcore` and in the 8 VPN app.
- Names that must stay renamed: the relay header, the `CLUBWIZARD_*` variables and the module path.
- Keep `LICENSE`, `NOTICE` and `UPSTREAM.md` (GPL-3.0).
