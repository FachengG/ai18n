class Ai18n < Formula
  desc "Human-readable, centrally managed message catalog for the AI era"
  homepage "https://github.com/FachengG/ai18n"
  url "https://github.com/FachengG/ai18n.git", tag: "v1.0.1"
  license "MIT"
  head "https://github.com/FachengG/ai18n.git", branch: "main"

  depends_on "go" => :build

  def install
    ldflags = "-s -w -X main.Version=v#{version}"
    system "go", "build", *std_go_args(ldflags: ldflags), "./cmd/ai18n"
  end

  test do
    assert_match "ai18n v#{version}", shell_output("#{bin}/ai18n version")
    system bin/"ai18n", "help"
  end
end
