# Trogon Characters

Assemble modular characters and sample facial animation at the audio cursor. The [dialogue example](examples/dialogue/main.go) uses synthetic parts and runs without graphics or audio hardware.

```sh
go run ./examples/dialogue
go test ./...
```

Use Go 1.27.1. Call `characters.Assemble(rig, catalog, preset)` with one compatible part per required slot. Supply stable IDs, bind poses, sources and rights. Load `actor.Parts()` and save `actor.Preset()` as JSON.

Import parts from self-contained glTF or GLB with `characters.ImportGLTF(data, opts)`. Each mesh node becomes a part with ID `<source>#<node name>` in the slot named by its `slot` extra. Morph names come from the mesh's `targetNames` extra. The rig adopts the file's bind pose on first import; later imports with a different bind pose fail. A slot's `attach` joint must skin or parent its parts. Pass the previous parts as `opts.Previous` to reject reimports that drop a part or morph.

Compile timed morph tracks with `actor.Compile(tracks)`. Use weights from 0 to 1 and absolute clip times. Call `pose = clip.Sample(cursor, pose)` on playback or seek. Start with a nil slice and reuse it per reader.

## Releases

This module has its own [version](VERSION). A release tag must match that file. The [SDK](https://github.com/TrogonEngine/trogon) tests compatible updates before adopting them.

[Changelog](CHANGELOG.md) · [Release policy](https://github.com/TrogonEngine/trogon/blob/main/docs/versions.md)
