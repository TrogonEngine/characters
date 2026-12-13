# Trogon Characters

Assemble a character from modular parts, save a preset by ID and sample named facial controls at an audio playback position. This Go module runs without graphics, audio hardware or third-party packages.

## Try the dialogue example

From this directory, with Go 1.27.1, run

```sh
GOWORK=off CGO_ENABLED=0 go run ./examples/dialogue
```

The [example](examples/dialogue/main.go) uses synthetic metadata for a body and face. The smile stays at 0.25 while the mouth opens and closes. Seeking back to 50 ms reproduces the earlier weights.

```text
  0 ms  smile=0.25  viseme.aa=0.00
 50 ms  smile=0.25  viseme.aa=0.50
100 ms  smile=0.25  viseme.aa=1.00
200 ms  smile=0.25  viseme.aa=0.00
 50 ms  smile=0.25  viseme.aa=0.50
```

## Integration

1. Call `characters.Assemble(rig, catalog, preset)` with stable IDs. Each required slot must have one part. Selected parts must match the rig and its bind pose and declare their source and rights. The importer supplies the bind pose identity. A digest of canonical reference transforms works well.
2. Resolve each entry in `actor.Parts()` against your asset loader. The result follows rig slot order and omits empty optional slots. Morph names shared across parts address one control. Use distinct names for independent animation.
3. Persist `actor.Preset()` with `encoding/json`. Reload against the same rig and catalog. The preset contains part IDs and initial weights, so editing a preset requires no mesh copies.
4. Bind a set of timed tracks with `actor.Compile(tracks)`. A track controls a single morph with normalized weights in [0, 1]. Times are absolute offsets from clip start, serialized as integer nanoseconds. Each track holds its endpoint values before and after its keys. Untracked controls keep their preset values.
5. Sample at the audio cursor with `pose = clip.Sample(cursor, pose)`. Use a nil slice initially and reuse the returned slice to avoid per-frame allocations. Results are sorted by morph name. Concurrent readers can share a clip with separate output slices.

This first implementation consumes caller-provided part descriptions and timed expression or viseme keys. The host provides mesh import, asset rights review, speech analysis, body animation, rendering and authoring tools. No character assets are included.

## Verify

```sh
GOWORK=off CGO_ENABLED=0 go test -count=1 ./...
GOWORK=off CGO_ENABLED=0 go vet ./...
GOWORK=off CGO_ENABLED=1 go test -race -count=1 ./...
```

Tests exercise invalid attachments, duplicate IDs, malformed controls, preset round trips, source isolation, key boundaries, pause and seek behavior, and output buffer reuse.
