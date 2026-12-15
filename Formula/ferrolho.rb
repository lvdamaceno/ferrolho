class Ferrolho < Formula
  desc "Local, encrypted, open-source vault for environment variables, keys and passwords"
  homepage "https://lvdamaceno.github.io/ferrolho/"
  version "0.8.1"
  license "Apache-2.0"

  on_macos do
    url "https://github.com/lvdamaceno/ferrolho/releases/download/v0.8.1/Ferrolho-macos.zip"
    sha256 "0bbb7e89f15832de3778c7356707607bfa7dd4f830f3c6bb9b66e1d1d0615049"
  end

  on_linux do
    on_arm do
      url "https://github.com/lvdamaceno/ferrolho/releases/download/v0.8.1/ferrolho-linux-arm64.tar.gz"
      sha256 "abc295f6ba49897b02bc83b6ecf9b2befd6ae862849982cd2530fab148fb90a1"
    end
    on_intel do
      url "https://github.com/lvdamaceno/ferrolho/releases/download/v0.8.1/ferrolho-linux-amd64.tar.gz"
      sha256 "89bf95702b42ec0a9f64c4fab20ad126b829704c76c016baa87330bd5ecf198d"
    end
  end

  def install
    if OS.mac?
      bin.install "ferrolho"
    else
      bin.install Dir["ferrolho-v*/ferrolho"].first => "ferrolho"
    end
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
