{
  description = "Local, encrypted, open-source vault for environment variables, keys and passwords";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";

  outputs = { self, nixpkgs }:
    let
      version = "0.13.0";
      sources = {
        x86_64-linux = { url = "https://github.com/lvdamaceno/ferrolho/releases/download/v0.13.0/ferrolho-linux-amd64.tar.gz"; hash = "sha256-9s8IkHvvnnGyaAhMc0KHi8Re9BFP+SLfDrHCXGMJNOw="; };
        aarch64-linux = { url = "https://github.com/lvdamaceno/ferrolho/releases/download/v0.13.0/ferrolho-linux-arm64.tar.gz"; hash = "sha256-q1EU30KiIF2ZL5YS8Kb3a7tBIu5d4dPrLTla0DsYquI="; };
        aarch64-darwin = { url = "https://github.com/lvdamaceno/ferrolho/releases/download/v0.13.0/Ferrolho-macos.zip"; hash = "sha256-WNfqiCvA3cBvgyDqvW0j0BKnPeWfapZCO2oAUXONCLM="; };
        x86_64-darwin = { url = "https://github.com/lvdamaceno/ferrolho/releases/download/v0.13.0/Ferrolho-macos.zip"; hash = "sha256-WNfqiCvA3cBvgyDqvW0j0BKnPeWfapZCO2oAUXONCLM="; };
      };
      forAll = f: nixpkgs.lib.genAttrs (builtins.attrNames sources) (system: f nixpkgs.legacyPackages.${system} system);
    in {
      packages = forAll (pkgs: system: {
        default = pkgs.stdenvNoCC.mkDerivation {
          pname = "ferrolho";
          inherit version;
          src = pkgs.fetchurl sources.${system};
          nativeBuildInputs = pkgs.lib.optionals pkgs.stdenv.isDarwin [ pkgs.unzip ];
          sourceRoot = ".";
          installPhase = ''
            install -Dm755 ${if pkgs.stdenv.isDarwin then "ferrolho" else "ferrolho-v${version}/ferrolho"} $out/bin/ferrolho
          '';
          meta = {
            description = "Local, encrypted, open-source vault for environment variables, keys and passwords";
            homepage = "https://lvdamaceno.github.io/ferrolho/";
            license = pkgs.lib.licenses.asl20;
            mainProgram = "ferrolho";
            platforms = builtins.attrNames sources;
          };
        };
      });

      apps = forAll (pkgs: system: {
        default = { type = "app"; program = "${self.packages.${system}.default}/bin/ferrolho"; };
      });
    };
}
