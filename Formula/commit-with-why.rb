class CommitWithWhy < Formula
  desc "Interactive Git CLI that asks why before committing"
  homepage "https://github.com/bootjp/commit-with-why"
  version "0.1.1"
  license "MIT"

  depends_on :macos

  on_arm do
    url "https://github.com/bootjp/commit-with-why/releases/download/v0.1.1/commit-with-why-macos-arm64.tar.gz"
    sha256 "0b4dc7bf0eba677fb3c5a098bd7c463892787de4fe4a21d450009d1e3a21827c"
  end

  on_intel do
    url "https://github.com/bootjp/commit-with-why/releases/download/v0.1.1/commit-with-why-macos-amd64.tar.gz"
    sha256 "d0b335acc74cf86f0bd6159cc03e7c7ad9ec904421b07169bf92a0a1dd1483bf"
  end

  def install
    bin.install "git-commit-with-why"
  end

  test do
    assert_match "-dry-run", shell_output("#{bin}/git-commit-with-why -h 2>&1")
  end
end
