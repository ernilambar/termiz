cask "termiz" do
  version "0.1.0"
  sha256 "0000000000000000000000000000000000000000000000000000000000000000"

  url "https://github.com/ernilambar/termiz/releases/download/v#{version}/termiz-macos-arm64.zip"
  name "Termiz"
  desc "Terminal emulator built with Go and xterm.js"
  homepage "https://github.com/ernilambar/termiz"

  depends_on arch: :arm64
  depends_on macos: ">= :sequoia"

  app "termiz.app"

  # The bundle is ad-hoc signed and not notarized, so Homebrew installs it
  # without the quarantine flag to avoid a misleading "damaged" prompt.
  postflight do
    system_command "/usr/bin/xattr",
                   args: ["-dr", "com.apple.quarantine", "#{appdir}/termiz.app"]
  end
end
