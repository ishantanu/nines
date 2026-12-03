---
section: Dependencies
---
- Go dependencies: the MCP Go SDK 1.9.0, AWS SDK for Go v2 (S3 1.117.0), `golang.org/x/oauth2` 0.38.0 and `spf13/pflag` 1.1.0. MCP tool errors still carry their error code and recovery as structured content, which the SDK no longer copies from the typed output.
