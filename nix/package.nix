{ lib, buildGoModule, src, revision }:

buildGoModule {
  pname = "github-mcp-server";
  version = "2.3.0-admin";
  inherit src;

  # Bootstrap only: replace with the actual fixed-output hash from nix build.
  vendorHash = lib.fakeHash;

  subPackages = [ "cmd/github-mcp-server" ];
  env.CGO_ENABLED = 0;
  ldflags = [ "-s" "-w" "-X main.version=2.3.0-admin" "-X main.commit=${revision}" ];

  doCheck = true;
  # Include all packages, not just the main executable package.
  checkPhase = ''
    runHook preCheck
    go test ./...
    runHook postCheck
  '';

  meta = {
    description = "GitHub MCP server with opt-in administration tools";
    homepage = "https://github.com/jonoberg/github-mcp-server";
    license = lib.licenses.mit;
    mainProgram = "github-mcp-server";
    platforms = lib.platforms.linux ++ lib.platforms.darwin;
  };
}
