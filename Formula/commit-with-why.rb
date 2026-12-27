class CommitWithWhy < Formula
  desc "Interactive Git CLI that asks why before committing"
  homepage "https://github.com/bootjp/commit-with-why"
  version "0.1.0"
  license "MIT"

  depends_on :macos

  on_arm do
    url "https://github.com/bootjp/commit-with-why/releases/download/v0.1.0/commit-with-why-macos-arm64.tar.gz"
    sha256 "9a62a82298676e4b028b2fb951e93577821176cee04ace362547a85d2c792ce1"
  end

  on_intel do
    url "https://github.com/bootjp/commit-with-why/releases/download/v0.1.0/commit-with-why-macos-amd64.tar.gz"
    sha256 "26faf4a0641411b997185378c8e9486cd7aea47b113552d07734aa3cb5945a60"
  end

  def install
    bin.install "git-commit-with-why"
  end

  test do
    assert_match "-dry-run", shell_output("#{bin}/git-commit-with-why -h 2>&1")
  end
end
