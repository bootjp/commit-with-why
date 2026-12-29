class CommitWithWhy < Formula
  desc "Interactive Git CLI that asks why before committing"
  homepage "https://github.com/bootjp/commit-with-why"
  version "0.1.1"
  license "MIT"

  depends_on :macos

  on_arm do
    url "https://github.com/bootjp/commit-with-why/archive/refs/tags/v0.1.2.tar.gz"
    sha256 "2e742f2075a8cdcfdcad39d99b6d8cef0754076aa63d878b28e735a8959d250e"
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
