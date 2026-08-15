package version

// Version is the CLI release string. Overridden at build time with:
//
//	go build -ldflags "-X ask/internal/version.Version=1.0.0"
var Version = "dev"
