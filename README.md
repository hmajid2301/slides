# Slides

Reveal.js and Slidev decks, grouped by topic and dated edition under `content/slides/`.
Talk descriptions and recordings: <https://haseebmajid.dev/talks/>.

```sh
nix develop
task lint
task build
task start_server
```

To preview one presentation, run `nix develop -c task dev` and pick a deck.
Pass `DECK=<topic>/<edition>` to skip the picker.

The full site preview is at <http://localhost:1313/>. PRs lint and build; `main`
deploys to Fly (`haseebmajid-slides`). See [AGENTS.md](AGENTS.md) for editing
and build details.
