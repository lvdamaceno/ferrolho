class Ferrolho < Formula
  desc "Local, encrypted, open-source vault for secrets and environment variables"
  homepage "https://lvdamaceno.github.io/ferrolho/"
  url "https://github.com/lvdamaceno/ferrolho/releases/download/v0.14.0/Ferrolho-macos.zip"
  sha256 "1a915d026aa4015535fe66e79ba10165c3de4ae53b44f8091a24c86e7e43052a"
  license "Apache-2.0"

  on_linux do
    on_arm do
      url "https://github.com/lvdamaceno/ferrolho/releases/download/v0.14.0/ferrolho-linux-arm64.tar.gz"
      sha256 "75ef6b08cd16a0c9c0d29751a04e066b6c0f2dd1fe65e5e795bef958cf4a20ef"
    end
    on_intel do
      url "https://github.com/lvdamaceno/ferrolho/releases/download/v0.14.0/ferrolho-linux-amd64.tar.gz"
      sha256 "05242c6e65126b050c9d1da705609df5f32f2526e466bfe88eb61fa33f5d726d"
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
