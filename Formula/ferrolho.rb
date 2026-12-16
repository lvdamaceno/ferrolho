class Ferrolho < Formula
  desc "Local, encrypted, open-source vault for secrets and environment variables"
  homepage "https://lvdamaceno.github.io/ferrolho/"
  url "https://github.com/lvdamaceno/ferrolho/releases/download/v0.11.0/Ferrolho-macos.zip"
  sha256 "69693396419d0d12119d0b6a5b57298eb0adad51f043a53644459af11f9971d6"
  license "Apache-2.0"

  on_linux do
    on_arm do
      url "https://github.com/lvdamaceno/ferrolho/releases/download/v0.11.0/ferrolho-linux-arm64.tar.gz"
      sha256 "988db21d6c85069d89c451daeea7f893224759c2e1b33151a9faa65a7e910c16"
    end
    on_intel do
      url "https://github.com/lvdamaceno/ferrolho/releases/download/v0.11.0/ferrolho-linux-amd64.tar.gz"
      sha256 "ee27d852e52673aa4827bd7cabdea3791b72fdda1566ae5bde9e1568142cfd46"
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
