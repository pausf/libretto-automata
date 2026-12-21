# rebuild-stale-binary-on-update

Tracker: none

## The ask

> ¿Quieres que la siguiente PR haga que `libretto update` recompile cuando el binario está por detrás de `HEAD`?
> — "si"

## The reading

A bug in `libretto update`'s checkout route (`cmd/libretto/main.go` `updateCheckout`).
Observed on 2026-12-21: with `main` already pulled to v0.50.1 and `bin/libretto` built at
v0.46.1-67-g6f32786, `libretto update` printed "already up to date", relinked, and did not
rebuild — `libretto version` still said v0.46.1. Expected: it rebuilds, because Go source
moved between the binary's commit and HEAD. Cause: the rebuild decision diffs `before`
(HEAD before the pull) against HEAD, so it sees only what this pull brought, never what the
running binary lacks.
