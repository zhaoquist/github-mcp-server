{
  description = "GitHub MCP server with opt-in administration extensions";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/c25725ae846c9175eb9793e795db95ecf19f6503";

  outputs = { self, nixpkgs }:
    let
      systems = [ "aarch64-darwin" "x86_64-darwin" "aarch64-linux" "x86_64-linux" ];
      forAllSystems = nixpkgs.lib.genAttrs systems;
      package = pkgs: pkgs.callPackage ./nix/package.nix {
        buildGoModule = pkgs.buildGoModule.override { go = pkgs.go_1_27; };
        src = self;
        revision = self.rev or self.dirtyRev or "unknown";
      };
    in {
      packages = forAllSystems (system:
        let pkg = package (import nixpkgs { inherit system; });
        in { github-mcp-server = pkg; default = pkg; });
      checks = forAllSystems (system: {
        github-mcp-server = self.packages.${system}.default;
      });
      overlays.default = final: prev: {
        github-mcp-server = package (import nixpkgs { system = final.stdenv.hostPlatform.system; });
      };
    };
}
