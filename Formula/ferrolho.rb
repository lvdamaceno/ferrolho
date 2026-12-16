class Ferrolho < Formula
  desc "Local, encrypted, open-source vault for secrets and environment variables"
  homepage "https://lvdamaceno.github.io/ferrolho/"
  url "https://github.com/lvdamaceno/ferrolho/releases/download/v0.13.0/Ferrolho-macos.zip"
  sha256 "58d7ea882bc0ddc06f8320eabd6d23d012a73de59f6a96423b6a0051738d08b3"
  license "Apache-2.0"

  on_linux do
    on_arm do
      url "https://github.com/lvdamaceno/ferrolho/releases/download/v0.13.0/ferrolho-linux-arm64.tar.gz"
      sha256 "ab5114df42a2205d992f9612f0a6f76bbb4122ee5de1d3eb2d395ad03b18aae2"
    end
    on_intel do
      url "https://github.com/lvdamaceno/ferrolho/releases/download/v0.13.0/ferrolho-linux-amd64.tar.gz"
      sha256 "f6cf08907bef9e71b268084c7342878bc45ef4114ff922df0eb1c25c630934ec"
    end
  end

  def install
    # No macOS o zip traz o app e o binario na raiz; no Linux o Homebrew entra na pasta unica do tar.
    bin.install "ferrolho"
  end

  def caveats
    <<~EOS
      Abra a interface no navegador com:  ferrolho ui
      Open the web interface with:        ferrolho ui
    EOS
  end

  test do
    assert_match "ferrolho v#{version}", shell_output("#{bin}/ferrolho version")
  end
end
