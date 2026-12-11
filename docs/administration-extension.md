# GitHub administration extension

Development branch: admin. Upstream main is unchanged. No deployment or release promotion until validation.

## Build and validate

Use the Go version specified by go.mod. From the repository root:

```sh
go test ./pkg/github -run 'TestAdministration'
go test ./...
go build -o ./bin/github-mcp-server ./cmd/github-mcp-server
```

The extension registers the non-default administration toolset. Select only that toolset when supplementing a separate GitHub connector. The all-toolsets mode also includes these tools. The official server's authentication, permissions, and read-only flags still apply. The extension does not implement GitHub App token minting or refresh; supply an installation token through the upstream supported credential mechanism, with a separate trusted token provider for long-lived deployments.

Use repository Administration read/write, Actions read/write, and Contents write as required by selected endpoints; organization Administration read/write is needed for organization operations. Install only on intended repositories. Never commit credentials. GitHub applies the effective token permissions.

The native sync_fork operation uses merge-upstream; it is not a strict fast-forward guarantee. Exact mirrors require an ancestry check and a non-force ref update.

Administrative writes can affect CI and organization policies; inspect current settings before modifying them. Workflow dispatch can execute existing workflow code. No arbitrary HTTP or shell tool is included.

## Release gates

Run unit and integration tests, inspect changes and dependencies, run govulncheck and OSV-Scanner, and validate the MCP inventory and authentication with disposable repositories before promoting a release. Nix packaging and automated upstream synchronization are pending.
