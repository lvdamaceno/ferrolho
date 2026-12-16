cask "ferrolho-app" do
  version "0.11.0"
  sha256 "69693396419d0d12119d0b6a5b57298eb0adad51f043a53644459af11f9971d6"

  url "https://github.com/lvdamaceno/ferrolho/releases/download/v#{version}/Ferrolho-macos.zip"
  name "Ferrolho"
  desc "Local, encrypted, open-source vault for secrets and environment variables"
  homepage "https://lvdamaceno.github.io/ferrolho/"

  depends_on :macos

  app "Ferrolho.app"

  caveats <<~EOS
    O app ainda não é assinado pela Apple: na primeira vez, clique com o botão direito
    em Ferrolho.app > Abrir, ou rode:  xattr -dr com.apple.quarantine /Applications/Ferrolho.app
    The app is not Apple-signed yet: the first time, right-click Ferrolho.app > Open, or run the command above.
    Seu cofre fica em ~/.ferrolho e não é apagado ao desinstalar.
  EOS
end
