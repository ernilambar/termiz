# Bundled themes

`themes.gen.json` holds the color theme corpus bundled with the app: each
theme's 16 ANSI colors plus its foreground, background, cursor and selection
colors.

It is generated from the Ghostty-format color schemes in
[mbadolato/iTerm2-Color-Schemes](https://github.com/mbadolato/iTerm2-Color-Schemes),
which are distributed under the MIT License, Copyright (c) 2011 to Present
Mark Badolato. Only the generated file is committed; upstream sources are not
vendored.

Regenerate with:

```sh
./scripts/themes.sh
```

The script checks out a pinned upstream commit, runs `internal/themes/gen`, and
runs the package tests. The pinned commit matches the one the previous app's
library bundled, so the name list stays at the same ~600 themes.
