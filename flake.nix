{
  description = "Local, encrypted, open-source vault for environment variables, keys and passwords";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";

  outputs = { self, nixpkgs }:
    let
      version = "0.9.0";
      sources = {
        x86_64-linux = { url = "https://github.com/lvdamaceno/ferrolho/releases/download/v0.9.0/ferrolho-linux-amd64.tar.gz"; hash = "sha256-lmEUccZS3LKafpm/j8HFCgRz6tsXcWuJ3XFRlhWgUPs="; };
        aarch64-linux = { url = "https://github.com/lvdamaceno/ferrolho/releases/download/v0.9.0/ferrolho-linux-arm64.tar.gz"; hash = "sha256-G72KF6kALaJHrtl9o6AZEhHALHiW733VLybdNmuz2jI="; };
        aarch64-darwin = { url = "https://github.com/lvdamaceno/ferrolho/releases/download/v0.9.0/Ferrolho-macos.zip"; hash = "sha256-JnsNJ9h00kkm7POoajGaaBmWil9yAQ7mkL2N4Yb3FdQ="; };
        x86_64-darwin = { url = "https://github.com/lvdamaceno/ferrolho/releases/download/v0.9.0/Ferrolho-macos.zip"; hash = "sha256-JnsNJ9h00kkm7POoajGaaBmWil9yAQ7mkL2N4Yb3FdQ="; };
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
