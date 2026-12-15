class Ferrolho < Formula
  desc "Local, encrypted, open-source vault for secrets and environment variables"
  homepage "https://lvdamaceno.github.io/ferrolho/"
  url "https://github.com/lvdamaceno/ferrolho/releases/download/v0.9.0/Ferrolho-macos.zip"
  sha256 "267b0d27d874d24926ecf3a86a319a6819968a5f72010ee690bd8de186f715d4"
  license "Apache-2.0"

  on_linux do
    on_arm do
      url "https://github.com/lvdamaceno/ferrolho/releases/download/v0.9.0/ferrolho-linux-arm64.tar.gz"
      sha256 "1bbd8a17a9002da247aed97da3a0191211c02c7896ef7dd52f26dd366bb3da32"
    end
    on_intel do
      url "https://github.com/lvdamaceno/ferrolho/releases/download/v0.9.0/ferrolho-linux-amd64.tar.gz"
      sha256 "96611471c652dcb29a7e99bf8fc1c50a0473eadb17716b89dd71519615a050fb"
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
