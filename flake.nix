{
  description = "Local, encrypted, open-source vault for environment variables, keys and passwords";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";

  outputs = { self, nixpkgs }:
    let
      version = "0.12.0";
      sources = {
        x86_64-linux = { url = "https://github.com/lvdamaceno/ferrolho/releases/download/v0.12.0/ferrolho-linux-amd64.tar.gz"; hash = "sha256-btyPwNVgqFSU06jsguqTYRlr48FX9WDOcAeOKsHf5xE="; };
        aarch64-linux = { url = "https://github.com/lvdamaceno/ferrolho/releases/download/v0.12.0/ferrolho-linux-arm64.tar.gz"; hash = "sha256-3DNdYKdBvf3iUZVhwbDP6D6mO6dAW+z5mW48hipufmo="; };
        aarch64-darwin = { url = "https://github.com/lvdamaceno/ferrolho/releases/download/v0.12.0/Ferrolho-macos.zip"; hash = "sha256-G1Drs9PEJpTHf0MQXM5MixwaB71oc4zlTKWQBIVmsZQ="; };
        x86_64-darwin = { url = "https://github.com/lvdamaceno/ferrolho/releases/download/v0.12.0/Ferrolho-macos.zip"; hash = "sha256-G1Drs9PEJpTHf0MQXM5MixwaB71oc4zlTKWQBIVmsZQ="; };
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
