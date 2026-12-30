cask "ferrolho-app" do
  version "0.13.0"
  sha256 "58d7ea882bc0ddc06f8320eabd6d23d012a73de59f6a96423b6a0051738d08b3"

  url "https://github.com/lvdamaceno/ferrolho/releases/download/v#{version}/Ferrolho-macos.zip"
  name "Ferrolho"
  desc "Local, encrypted, open-source vault for secrets and environment variables"
  homepage "https://lvdamaceno.github.io/ferrolho/"

  # Um comando só: instalar o app traz também o `ferrolho` do terminal (a fórmula), sem disputar o mesmo arquivo.
  depends_on formula: "lvdamaceno/ferrolho/ferrolho"
  depends_on :macos

  app "Ferrolho.app"

  caveats <<~EOS
    O app ainda não é assinado pela Apple. Se o macOS bloquear a primeira abertura:
    Ajustes do Sistema > Privacidade e Segurança > "Abrir mesmo assim", ou rode:
      xattr -dr com.apple.quarantine /Applications/Ferrolho.app
    The app is not Apple-signed yet. If macOS blocks the first launch:
    System Settings > Privacy & Security > "Open Anyway", or run the command above.
    O comando `ferrolho` (terminal) vem junto, pela fórmula. / The `ferrolho` terminal command comes along, via the formula.
    Seu cofre fica em ~/.ferrolho e não é apagado ao desinstalar.
  EOS
end
