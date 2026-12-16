class Ferrolho < Formula
  desc "Local, encrypted, open-source vault for secrets and environment variables"
  homepage "https://lvdamaceno.github.io/ferrolho/"
  url "https://github.com/lvdamaceno/ferrolho/releases/download/v0.10.0/Ferrolho-macos.zip"
  sha256 "a78a3d4bc725c9315824550ca468ffbb12f6a0b1012d788ff634a299033ebe89"
  license "Apache-2.0"

  on_linux do
    on_arm do
      url "https://github.com/lvdamaceno/ferrolho/releases/download/v0.10.0/ferrolho-linux-arm64.tar.gz"
      sha256 "e55d579cd660b9e8199f406e27659434ccac4ac46237a4326de122ed675f68b6"
    end
    on_intel do
      url "https://github.com/lvdamaceno/ferrolho/releases/download/v0.10.0/ferrolho-linux-amd64.tar.gz"
      sha256 "785431ffd1a7bcd3d14c7e0ac68a29a7b88c708ea03a2b8ded9afe92e452a66e"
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
