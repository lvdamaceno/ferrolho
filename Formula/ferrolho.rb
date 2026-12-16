class Ferrolho < Formula
  desc "Local, encrypted, open-source vault for secrets and environment variables"
  homepage "https://lvdamaceno.github.io/ferrolho/"
  url "https://github.com/lvdamaceno/ferrolho/releases/download/v0.12.0/Ferrolho-macos.zip"
  sha256 "1b50ebb3d3c42694c77f43105cce4c8b1c1a07bd68738ce54ca590048566b194"
  license "Apache-2.0"

  on_linux do
    on_arm do
      url "https://github.com/lvdamaceno/ferrolho/releases/download/v0.12.0/ferrolho-linux-arm64.tar.gz"
      sha256 "dc335d60a741bdfde2519561c1b0cfe83ea63ba7405becf9996e3c862a6e7e6a"
    end
    on_intel do
      url "https://github.com/lvdamaceno/ferrolho/releases/download/v0.12.0/ferrolho-linux-amd64.tar.gz"
      sha256 "6edc8fc0d560a85494d3a8ec82ea9361196be3c157f560ce70078e2ac1dfe711"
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
