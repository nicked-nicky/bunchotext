// Package core contains the fundamental configuration and processing logic for bunchotext.
package core

// FilePatterns defines the mapping between preset names and their associated file extensions.
// These presets are used by the basic and auto modes to filter which files to include.
// Key: preset name (e.g., "go", "py"), Value: slice of file extensions to match.
var FilePatterns = map[string][]string{
	"go":   {".go", ".mod", ".sum"},                     // Go source files and module definitions
	"py":   {".py", ".pyw", ".ipynb"},                   // Python scripts and Jupyter notebooks
	"js":   {".js", ".jsx", ".mjs", ".cjs"},             // JavaScript/Node.js files (no JSON)
	"ts":   {".ts", ".tsx", ".d.ts"},                    // TypeScript source and declaration files (no JSON)
	"json": {".json", ".jsonc"},                         // JSON and JSONC files
}

// IgnoreDirs contains directory names that should be skipped during traversal by default.
// These are commonly used for dependencies, version control, IDE metadata, and build artifacts.
// The all mode can optionally bypass this list via the --no-ignore-dirs flag.
var IgnoreDirs = map[string]bool{
	".git":         true, // Git repository metadata
	"node_modules": true, // Node.js dependencies (often very large)
	"vendor":       true, // Go vendored dependencies
	"__pycache__":  true, // Python bytecode cache
	"dist":         true, // Build output directory
	".idea":        true, // JetBrains IDE configuration
	".vscode":      true, // VS Code workspace settings
	".obsidian":    true, // Obsidian editor settings
}

// IgnoreFiles contains file names that should be skipped during traversal by default.
// These are lock files and generated manifests that add noise without value.
// The all mode can optionally bypass this list via the --no-ignore-generated flag.
var IgnoreFiles = map[string]bool{
	"package-lock.json":  true, // npm dependency lock
	"npm-shrinkwrap.json": true, // npm pinned dependency manifest
	"yarn.lock":           true, // Yarn dependency lock
	"pnpm-lock.yaml":      true, // pnpm dependency lock
	"bun.lock":            true, // Bun dependency lock
	"bun.lockb":           true, // Bun dependency lock (binary)
	"composer.lock":       true, // PHP Composer dependency lock
	"Cargo.lock":          true, // Rust Cargo dependency lock
	"poetry.lock":         true, // Python Poetry dependency lock
	"Pipfile.lock":        true, // Python Pipenv dependency lock
	"go.sum":              true, // Go module checksums
	"Gemfile.lock":        true, // Ruby Bundler dependency lock
	"packages.lock.json":  true, // NuGet dependency lock
	"pubspec.lock":        true, // Dart/Flutter dependency lock
	"mix.lock":            true, // Elixir Mix dependency lock
	"Podfile.lock":        true, // CocoaPods dependency lock
	"gradle.lockfile":     true, // Gradle dependency lock
	"flake.lock":          true, // Nix flake lock
	"Package.resolved":    true, // Swift Package Manager dependency lock
	"Cartfile.resolved":   true, // Carthage dependency lock
}

// GeneratedSuffixes contains path suffixes that mark minified or generated files.
// Files matching any of these suffixes are skipped in the all mode by default.
var GeneratedSuffixes = []string{
	".min.js",      // Minified JavaScript
	".min.css",     // Minified CSS
	".map",         // Source map files (*.js.map, *.css.map, ...)
	".tsbuildinfo", // TypeScript incremental build info
}
