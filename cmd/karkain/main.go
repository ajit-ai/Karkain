package main

import (
	"encoding/json"
	"fmt"
	"karkain/pkg/cli"
	"karkain/pkg/codegen"
	"karkain/pkg/dap"
	"karkain/pkg/lsp"
	kpkg "karkain/pkg/pm"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

const versionString = "Karkain Compiler v1.2.0 (%s/%s, Stable Build)\n"

func printVersion() {
	fmt.Printf(versionString, runtime.GOOS, runtime.GOARCH)
}

func printHelp() {
	fmt.Println(`Karkain Programming Language Toolchain

Usage:
  kark [command] [options] <file.kark>

COMPILER COMMANDS:
  run <file.kark>          Compile and run (default)
  build <file.kark>        Compile to native executable
  transpile <file.kark>    Generate C or other backend output
  check <file.kark>        Validate syntax and semantics
  kir <file.kark>         Emit KIR v1 text (--verify checks structure, self-hosted)
  test <path>              Discover and run *_test.kark files
  test --compile [dir]     Run compile-pass/compile-fail corpus (diagnostics)
bench <path>             Time bench_-prefixed functions (single run each)
  prof <file.kark>        Compile, run and profile a program (see prof --help)
  dbg <file.kark>         Live gdb walk with Karkain-level backtrace
  lint <file.kark>        Full front-end analysis (incl. borrow checker)
  explain <code>           Explain a toolchain error code
  fmt <file.kark>          Canonicalize formatting (--check to verify only)
  clean [path] [--all]     Remove generated artifacts (sources never touched)
  target                   List supported --target values
  config                   Print effective toolchain configuration
  wit [--stubs] <file.wit> Parse WIT interfaces (--stubs emits Karkain types)
  lsp                      Start Language Server Protocol server (stdio)
  language-server          Alias for the LSP server command
  ide info                 Print machine-readable IDE/toolchain contract (JSON)

WORKSPACE COMMANDS:
  workspace list           List members in dependency order
  workspace build          Build all members (dependency order)
  workspace test           Test all members
  workspace check          Validate all members (no binaries produced)
  workspace run            Build and run all member entrypoints
  workspace clean [--all]  Clean generated artifacts from all members
  workspace lint           Full front-end analysis of all members
  workspace graph          Show member dependency graph
  workspace init           Initialize workspace root
  workspace add <path>     Add member package
  workspace remove <path>  Remove member package

PACKAGE MANAGEMENT (top-level):
  kark init [name]                Create new project (in current dir)
  kark new <name>                 Create a new project directory
  kark add <pkg> [version]        Add dependency
  kark remove <pkg>               Remove dependency
  kark fetch                      Fetch resolved dependencies (lockfile)
  kark update [pkg]               Re-resolve versions, write karkain.lock
  kark list                       List direct + transitive dependencies
  kark tree                       Show recursive dependency graph

PACKAGE MANAGEMENT (detailed):
  kark pkg init [name]                Create new project
  kark pkg add <pkg> [version]        Add dependency
  kark pkg add <pkg> --source git --url <url>
  kark pkg add <pkg> --source local --url <path>
  kark pkg remove <pkg>               Remove dependency
  kark pkg update [pkg]               Re-resolve versions
  kark pkg upgrade                    Update all to latest compatible
  kark pkg fetch                      Fetch resolved dependencies (lockfile)
  kark pkg deps                       List dependencies
  kark pkg deps --tree                Show dependency tree
  kark pkg deps --outdated            Check for newer versions
  kark pkg list                       List direct + transitive dependencies
  kark pkg tree                       Show recursive dependency graph
  kark pkg search <query>             Search package registry
  kark pkg info <pkg>                 Show package details
  kark pkg publish                    Publish to registry
  kark pkg publish --registry <dir>   Publish to a local registry (no login)
  kark pkg registry init <dir>        Create a local registry (local-only)
  kark pkg login                      Authenticate with registry
  kark pkg logout                     Clear auth token
  kark pkg whoami                     Show current user
  kark pkg audit                      Check for vulnerabilities
  kark pkg audit --licenses           License compatibility check
  kark pkg verify                     Verify checksums of all deps
  kark pkg cache list                 Show cached packages
  kark pkg cache clean                Remove all cached packages
  kark pkg cache clean --stale        Remove unused packages (>30 days)
  kark pkg cache path                 Show cache directory
  kark pkg workspace init             Initialize workspace root
  kark pkg workspace add <path>       Add member package
  kark pkg workspace remove <path>    Remove member package
  kark pkg workspace build            Build all packages
  kark pkg workspace test             Test all packages
  kark pkg workspace lint             Full front-end analysis of all packages
  kark pkg workspace graph            Show member dependency graph

OPTIONS:
  -o <path>               Output binary path (build)
  -c, --compile-only      Keep generated C source
  -g, --debug             Generate debug symbols + #line directives
  --target <target>       Target architecture (native, c23, wasm32-wasi, native-x86_64-linux)
  sbom                    Generate a deterministic SBOM for a release directory
  --profile <dev|release|size>  C23 build profile (default dev, historical -O0)
  --filter <pattern>      Run only matching tests (substring of test name)
  --verbose               Emit detailed pipeline logs
  -v, --version           Show version
  -h, --help              Show this help

EXIT CODES:
  0  success              1  program failure        2  CLI usage error
  3  compile/type/sema    4  test failure           5  package/dependency
  6  infrastructure (e.g. no usable C compiler)

Examples:
  kark run examples/01-fundamentals/01_hello_world.kark
  kark build examples/02-algorithms/06_fibonacci.kark -o app.exe
  kark clean --all
  kark pkg init my_project
  kark pkg add stdlib ^0.14.0
  kark pkg add utils --source git --url https://github.com/bob/utils.git
  kark pkg fetch
  kark pkg deps --tree
  kark pkg search quantum
  kark new my_app && cd my_app
  kark add ./deps/libs
  kark update
  kark list
  kark tree`)
}

// takeRegistryFlag extracts `--registry <dir>` from args, returning the flag
// value ("" when absent) and the remaining args. It is the single CLI surface
// for selecting the Phase-135 local registry; KARKAIN_REGISTRY (directory) is
// the fallback inside pkg/pm. A bare `--registry` with no usable value is a
// usage error, never a silent "no registry supplied".
func takeRegistryFlag(args []string) (string, []string, error) {
	flag := ""
	kept := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		if args[i] == "--registry" {
			if i+1 >= len(args) || strings.HasPrefix(args[i+1], "-") {
				return "", nil, fmt.Errorf("Error: --registry requires a directory argument\n  Usage: --registry <dir>")
			}
			flag = args[i+1]
			i++
			continue
		}
		kept = append(kept, args[i])
	}
	return flag, kept, nil
}

// setRegistryEnv applies an explicit --registry URL for the duration of one
// command and returns a restorer. An empty flag leaves the environment alone
// (the existing KARKAIN_REGISTRY fallback still applies inside pkg/pm).
func setRegistryEnv(reg string) func() {
	if reg == "" {
		return func() {}
	}
	prev, had := os.LookupEnv("KARKAIN_REGISTRY")
	_ = os.Setenv("KARKAIN_REGISTRY", reg)
	return func() {
		if had {
			_ = os.Setenv("KARKAIN_REGISTRY", prev)
		} else {
			_ = os.Unsetenv("KARKAIN_REGISTRY")
		}
	}
}

// handleRegistryCommand dispatches `kark pkg registry <subcommand>`.
// Phase 135 is local-only: init creates a directory registry; publish stores
// into one. There is no network registry yet.
func handleRegistryCommand(cwd string, args []string) int {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" {
		fmt.Println("Usage: kark pkg registry <command> [options]")
		fmt.Println("  kark pkg registry init <dir>              Create a local registry")
		fmt.Println("  kark pkg publish --registry <dir>         Publish the current project locally")
		return cli.ExitSuccess
	}
	switch args[0] {
	case "init":
		if len(args) < 2 || strings.HasPrefix(args[1], "-") {
			fmt.Fprintln(os.Stderr, "Error: registry directory required\n  Usage: kark pkg registry init <dir>")
			return cli.ExitUsage
		}
		if err := kpkg.InitLocalRegistry(args[1]); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return cli.ExitPackage
		}
		abs, _ := filepath.Abs(args[1])
		fmt.Printf("Local registry initialized at %s\n", abs)
		return cli.ExitSuccess
	default:
		fmt.Fprintf(os.Stderr, "Error: unknown registry command %q\n  Usage: kark pkg registry init <dir>\n", args[0])
		return cli.ExitUsage
	}
}

// handlePackageCommand dispatches all 'kark pkg' subcommands and returns the
// process exit code to use. Operational failures classify as ExitPackage(5),
// CLI usage errors within the package namespace as ExitUsage(2).
func handlePackageCommand(args []string) int {
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Printf("Error getting current directory: %v\n", err)
		return cli.ExitEnv
	}

	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" {
		fmt.Println("Usage: kark pkg <command> [options]")
		fmt.Println("Run 'kark --help' for full command list")
		return cli.ExitSuccess
	}

	subCmd := args[0]
	rest := args[1:]

	switch subCmd {

	// --- LOCAL REGISTRY (Phase 135: local-only, no network registry) ---
	case "registry":
		return handleRegistryCommand(cwd, rest)

	// --- PROJECT INIT ---
	case "init":
		name := ""
		if len(rest) > 0 && !strings.HasPrefix(rest[0], "-") {
			name = rest[0]
		}
		if name == "" {
			name = filepath.Base(cwd)
		}
		projectDir := filepath.Join(cwd, name)
		result, err := kpkg.InitProject(projectDir, name)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return cli.ExitPackage
		}
		fmt.Printf("Project '%s' created in %s\n", name, result.ProjectDir)
		fmt.Println("Created:")
		for _, f := range result.Created {
			fmt.Printf("  %s\n", f)
		}
		fmt.Printf("\nNext steps:\n  cd %s\n  kark pkg add <dependency>\n  kark run\n", name)

	// --- NEW PROJECT (distinct from init: requires a name, creates a dir) ---
	case "new":
		if len(rest) < 1 || strings.HasPrefix(rest[0], "-") {
			fmt.Fprintln(os.Stderr, "Error: project name required\n  Usage: kark new <name>")
			return cli.ExitUsage
		}
		name := rest[0]
		// v1.3.0 GA Condition 4: kcc owns project scaffolding. The Go
		// NewProject body below remains the differential oracle.
		if cli.EngineFromEnv() == cli.EngineKCC {
			res := cli.KCCPkgNewCommand(cwd, name)
			if res.Message != "" {
				if res.ExitCode != cli.ExitSuccess {
					fmt.Fprint(os.Stderr, res.Message)
					if !strings.HasSuffix(res.Message, "\n") {
						fmt.Fprintln(os.Stderr)
					}
				} else {
					fmt.Print(res.Message)
				}
			}
			return res.ExitCode
		}
		result, err := kpkg.NewProject(cwd, name)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return cli.ExitPackage
		}
		fmt.Printf("Created new project '%s' in %s\n", name, result.ProjectDir)
		fmt.Println("Created:")
		for _, f := range result.Created {
			fmt.Printf("  %s\n", f)
		}
		fmt.Printf("\nNext steps:\n  cd %s\n  kark add <dependency>\n  kark run\n", name)

	// --- ADD DEPENDENCY ---
	case "add":
		regFlag, restArgs, regErr := takeRegistryFlag(rest)
		if regErr != nil {
			fmt.Fprintln(os.Stderr, regErr.Error())
			return cli.ExitUsage
		}
		rest = restArgs
		if len(rest) < 1 {
			fmt.Fprintln(os.Stderr, "Error: package name required\n  Usage: kark pkg add <pkg> [version]")
			return cli.ExitUsage
		}
		pkgName := rest[0]
		version := "*"
		source := "registry"
		url := ""
		sourceGiven := false
		urlGiven := false
		for i := 1; i < len(rest); i++ {
			switch rest[i] {
			case "--source":
				if i+1 < len(rest) {
					i++
					source = rest[i]
					sourceGiven = true
				}
			case "--url":
				if i+1 < len(rest) {
					i++
					url = rest[i]
					urlGiven = true
				}
			default:
				if !strings.HasPrefix(rest[i], "-") {
					version = rest[i]
				}
			}
		}
		// --registry <dir> pins a local directory registry as the dependency
		// source (recorded in the manifest so later fetch/update need no flag).
		// It conflicts with an explicit --source/--url: combining them is a
		// usage error, never last-option-wins.
		if regFlag != "" {
			if sourceGiven || urlGiven {
				fmt.Fprintln(os.Stderr, "Error: --registry cannot be combined with --source or --url (the registry directory is the source)\n  Usage: kark pkg add <pkg> [version] --registry <dir>")
				return cli.ExitUsage
			}
			source = "registry"
			url = regFlag
		}
		projectDir, err := kpkg.FindProjectRoot(cwd)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error: not in a Karkain project (no karkain.toml)")
			return cli.ExitPackage
		}
		err = kpkg.AddDependency(projectDir, pkgName, version, source, url)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return cli.ExitPackage
		}
		fmt.Printf("Added %s@%s (%s)\n", pkgName, version, source)
		dep := kpkg.Dependency{Name: pkgName, Version: version, Source: source, URL: url}
		if fetchErr := kpkg.FetchModule(projectDir, dep); fetchErr != nil {
			fmt.Fprintf(os.Stderr, "Warning: fetch failed: %v\n  Run 'kark pkg fetch' to retry\n", fetchErr)
		} else {
			fmt.Printf("Cached to .karkain/cache/\n")
		}

	// --- REMOVE DEPENDENCY ---
	case "remove", "rm":
		if len(rest) < 1 {
			fmt.Fprintln(os.Stderr, "Error: package name required\n  Usage: kark pkg remove <pkg>")
			return cli.ExitUsage
		}
		projectDir, err := kpkg.FindProjectRoot(cwd)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error: not in a Karkain project")
			return cli.ExitPackage
		}
		err = kpkg.RemoveDependency(projectDir, rest[0])
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return cli.ExitPackage
		}
		fmt.Printf("Removed %s\n", rest[0])

	// --- FETCH ---
	case "fetch":
		regFlag, _, regErr := takeRegistryFlag(rest)
		if regErr != nil {
			fmt.Fprintln(os.Stderr, regErr.Error())
			return cli.ExitUsage
		}
		projectDir, _ := kpkg.FindProjectRoot(cwd)
		if projectDir == "" {
			fmt.Fprintln(os.Stderr, "Error: not in a Karkain project")
			return cli.ExitPackage
		}
		fmt.Println("Fetching dependencies...")
		// fetch = restore the EXACT versions/sources already recorded in
		// karkain.lock. It must NOT re-resolve: re-resolution is `update`'s job.
		// Re-resolving here silently changed versions and broke reproducibility
		// (KPM-001).
		lf, rerr := kpkg.ReadLocked(projectDir)
		if rerr != nil {
			fmt.Fprintf(os.Stderr, "Error: cannot read lockfile: %v\n", rerr)
			return cli.ExitPackage
		}
		if lf == nil {
			fmt.Fprintln(os.Stderr, "Error: no karkain.lock found; run 'kark pkg update' first to resolve dependencies")
			return cli.ExitPackage
		}
		if _, ferr := kpkg.FetchLockedWithRegistry(projectDir, regFlag); ferr != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", ferr)
			return cli.ExitPackage
		}
		deps, _ := kpkg.ListDependencies(projectDir)
		if len(deps) == 0 {
			fmt.Println("No dependencies to fetch")
		} else {
			fmt.Printf("Fetched %d dependencies\n", len(deps))
			for _, d := range deps {
				fmt.Printf("  %s\n", d)
			}
		}

	// --- UPDATE ---
	case "update":
		regFlag, restArgs, regErr := takeRegistryFlag(rest)
		if regErr != nil {
			fmt.Fprintln(os.Stderr, regErr.Error())
			return cli.ExitUsage
		}
		rest = restArgs
		projectDir, err := kpkg.FindProjectRoot(cwd)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error: not in a Karkain project")
			return cli.ExitPackage
		}
		if len(rest) > 0 {
			manifest, pErr := kpkg.ParseManifest(filepath.Join(projectDir, kpkg.ManifestFile))
			if pErr != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", pErr)
				return cli.ExitPackage
			}
			dep, exists := manifest.Dependencies[rest[0]]
			if !exists {
				fmt.Fprintf(os.Stderr, "Error: %s is not a dependency\n", rest[0])
				return cli.ExitPackage
			}
			fmt.Printf("Re-fetching %s@%s...\n", rest[0], dep.Version)
			if fErr := kpkg.FetchModuleWithRegistry(projectDir, dep, regFlag); fErr != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", fErr)
				return cli.ExitPackage
			}
			fmt.Printf("Updated %s\n", rest[0])
		} else {
			// update = re-resolve versions within manifest constraints, then
			// rewrite karkain.lock. This is distinct from fetch (which only
			// retrieves already-resolved versions).
			fmt.Println("Resolving dependencies...")
			if _, err := kpkg.ResolveAndLock(projectDir); err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				return cli.ExitPackage
			}
			deps, _ := kpkg.ListDependencies(projectDir)
			fmt.Printf("Updated %d dependencies (karkain.lock written)\n", len(deps))
		}

	// --- UPGRADE ---
	case "upgrade":
		projectDir, err := kpkg.FindProjectRoot(cwd)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error: not in a Karkain project")
			return cli.ExitPackage
		}
		manifest, pErr := kpkg.ParseManifest(filepath.Join(projectDir, kpkg.ManifestFile))
		if pErr != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", pErr)
			return cli.ExitPackage
		}
		fmt.Println("Checking for updates...")
		updated := 0
		for name, dep := range manifest.Dependencies {
			if dep.Source != "registry" {
				continue
			}
			if fErr := kpkg.FetchModule(projectDir, dep); fErr != nil {
				fmt.Fprintf(os.Stderr, "Warning: failed to update %s: %v\n", name, fErr)
				continue
			}
			updated++
		}
		if updated == 0 {
			fmt.Println("All dependencies are up to date")
		} else {
			fmt.Printf("Updated %d packages\n", updated)
		}

	// --- DEPS ---
	case "deps":
		projectDir, err := kpkg.FindProjectRoot(cwd)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error: not in a Karkain project")
			return cli.ExitPackage
		}
		// v1.3.0 condition 4 slice 1: kcc owns dependency listing. The Go
		// implementation below stays the --engine go reference path.
		// v1.2.51: --tree and --outdated are lowered by kcc too, so the flags
		// are forwarded rather than interpreted here.
		if cli.EngineFromEnv() == cli.EngineKCC {
			result := cli.KCCPkgDepsCommandArgs(os.Stdout, projectDir, rest)
			if result.Message != "" {
				fmt.Print(result.Message)
			}
			os.Exit(result.ExitCode)
		}
		manifest, pErr := kpkg.ParseManifest(filepath.Join(projectDir, kpkg.ManifestFile))
		if pErr != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", pErr)
			return cli.ExitPackage
		}
		if len(manifest.Dependencies) == 0 {
			fmt.Println("No dependencies")
			return cli.ExitSuccess
		}
		treeMode := false
		outdatedMode := false
		for _, a := range rest {
			if a == "--tree" {
				treeMode = true
			}
			if a == "--outdated" {
				outdatedMode = true
			}
		}
		if treeMode {
			// v1.2.51: sorted and with real UTF-8 connectors. The previous
			// map-ordered loop was not byte-stable across runs and its
			// connectors were mojibake, so no engine could match it.
			fmt.Printf("%s@%s\n", manifest.Name, manifest.Version)
			treeNames := make([]string, 0, len(manifest.Dependencies))
			for name := range manifest.Dependencies {
				treeNames = append(treeNames, name)
			}
			sort.Strings(treeNames)
			for i, name := range treeNames {
				dep := manifest.Dependencies[name]
				connector := "├── "
				if i == len(treeNames)-1 {
					connector = "└── "
				}
				fmt.Printf("%s%s %s@%s (%s)\n", connector, name, name, dep.Version, dep.Source)
			}
			return cli.ExitSuccess
		}
		if outdatedMode {
			fmt.Println("Checking for newer versions...")
			outNames := make([]string, 0, len(manifest.Dependencies))
			for name := range manifest.Dependencies {
				outNames = append(outNames, name)
			}
			sort.Strings(outNames)
			for _, name := range outNames {
				dep := manifest.Dependencies[name]
				if dep.Source != "registry" {
					continue
				}
				latest, lErr := kpkg.LatestVersion(name)
				if lErr != nil {
					fmt.Printf("  %s %s -> (unable to check)\n", name, dep.Version)
					continue
				}
				if latest != dep.Version {
					fmt.Printf("  %s %s -> %s\n", name, dep.Version, latest)
				}
			}
			return cli.ExitSuccess
		}
		// v1.3.0 condition 4 slice 1: deterministic, engine-identical output.
		// The old map-ordered table was not byte-stable across runs.
		names := make([]string, 0, len(manifest.Dependencies))
		for name := range manifest.Dependencies {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			dep := manifest.Dependencies[name]
			fmt.Printf("%s %s %s\n", name, dep.Version, dep.Source)
		}

	// --- LIST (direct + transitive, resolved/versioned) ---
	case "list":
		projectDir, err := kpkg.FindProjectRoot(cwd)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error: not in a Karkain project")
			return cli.ExitPackage
		}
		// v1.2.51b: kcc owns the listing; the Go body below is the
		// --engine go reference path.
		if cli.EngineFromEnv() == cli.EngineKCC {
			result := cli.KCCPkgListCommand(os.Stdout, projectDir)
			if result.Message != "" {
				fmt.Print(result.Message)
			}
			os.Exit(result.ExitCode)
		}
		details, derr := kpkg.ResolvedDetails(projectDir)
		if derr != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", derr)
			return cli.ExitPackage
		}
		if len(details) == 0 {
			fmt.Println("Karkain Dependencies\n\n  (none)")
			return cli.ExitSuccess
		}
		fmt.Println("Karkain Dependencies")
		direct, transitive := 0, 0
		fmt.Println("\nDirect:")
		for _, d := range details {
			if d.Direct {
				direct++
				label := d.Resolved
				if label == "" {
					label = d.Version
				}
				fmt.Printf("  %-20s %s\n", d.Name, label)
			}
		}
		fmt.Println("\nTransitive:")
		for _, d := range details {
			if !d.Direct {
				transitive++
				label := d.Resolved
				if label == "" {
					label = d.Version
				}
				fmt.Printf("  %-20s %s\n", d.Name, label)
			}
		}
		fmt.Printf("\n%d direct, %d transitive\n", direct, transitive)

	// --- TREE (recursive dependency graph) ---
	case "tree":
		projectDir, err := kpkg.FindProjectRoot(cwd)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error: not in a Karkain project")
			return cli.ExitPackage
		}
		// v1.2.51c: kcc owns the recursive tree; the Go body below is the
		// --engine go reference path.
		if cli.EngineFromEnv() == cli.EngineKCC {
			result := cli.KCCPkgTreeCommand(os.Stdout, projectDir)
			if result.Message != "" {
				fmt.Print(result.Message)
			}
			os.Exit(result.ExitCode)
		}
		lines, terr := kpkg.TreeLines(projectDir)
		if terr != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", terr)
			return cli.ExitPackage
		}
		for _, l := range lines {
			fmt.Println(l)
		}

	// --- SEARCH ---
	case "search":
		reg, kept, regErr := takeRegistryFlag(rest)
		if regErr != nil {
			fmt.Fprintln(os.Stderr, regErr)
			return cli.ExitUsage
		}
		if len(kept) < 1 {
			fmt.Fprintln(os.Stderr, "Error: search query required\n  Usage: kark pkg search <query>")
			return cli.ExitUsage
		}
		query := strings.Join(kept, " ")
		restore := setRegistryEnv(reg)
		defer restore()
		results, err := kpkg.SearchRegistry(query)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return cli.ExitPackage
		}
		if len(results) == 0 {
			fmt.Println("No packages found")
			return cli.ExitSuccess
		}
		fmt.Printf("Found %d packages:\n\n", len(results))
		for _, r := range results {
			fmt.Printf("  %-25s %-8s %s\n", r.Name, r.Version, r.Description)
		}

	// --- INFO ---
	case "info":
		reg, kept, regErr := takeRegistryFlag(rest)
		if regErr != nil {
			fmt.Fprintln(os.Stderr, regErr)
			return cli.ExitUsage
		}
		if len(kept) < 1 {
			fmt.Fprintln(os.Stderr, "Error: package name required\n  Usage: kark pkg info <pkg>")
			return cli.ExitUsage
		}
		restore := setRegistryEnv(reg)
		defer restore()
		info, err := kpkg.PackageInfo(kept[0])
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return cli.ExitPackage
		}
		fmt.Printf("Name:        %s\n", info.Name)
		fmt.Printf("Latest:      %s\n", info.Latest)
		fmt.Printf("Description: %s\n", info.Description)
		fmt.Printf("Author:      %s\n", info.Author)
		fmt.Printf("License:     %s\n", info.License)
		fmt.Printf("Repository:  %s\n", info.Repository)
		fmt.Printf("Keywords:    %s\n", strings.Join(info.Keywords, ", "))

	// --- PUBLISH ---
	case "publish":
		regFlag, _, regErr := takeRegistryFlag(rest)
		if regErr != nil {
			fmt.Fprintln(os.Stderr, regErr.Error())
			return cli.ExitUsage
		}
		projectDir, err := kpkg.FindProjectRoot(cwd)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error: not in a Karkain project")
			return cli.ExitPackage
		}
		manifest, pErr := kpkg.ParseManifest(filepath.Join(projectDir, kpkg.ManifestFile))
		if pErr != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", pErr)
			return cli.ExitPackage
		}
		// Local publish (Phase 135): --registry <dir> (or KARKAIN_REGISTRY
		// naming a directory) stores into a directory registry with no login.
		// Without a local registry the pre-135 remote flow applies.
		if regFlag != "" || kpkg.IsLocalRegistryDir(strings.TrimSpace(os.Getenv("KARKAIN_REGISTRY"))) {
			regDir := regFlag
			if regDir == "" {
				regDir = strings.TrimSpace(os.Getenv("KARKAIN_REGISTRY"))
			}
			fmt.Printf("Publishing %s@%s to local registry...\n", manifest.Name, manifest.Version)
			if err := kpkg.PublishLocal(regDir, projectDir, manifest); err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				return cli.ExitPackage
			}
			fmt.Printf("Published %s@%s\n", manifest.Name, manifest.Version)
			break
		}
		token, tErr := kpkg.LoadToken()
		if tErr != nil {
			fmt.Fprintln(os.Stderr, "Error: not logged in. Run 'kark pkg login' first")
			return cli.ExitPackage
		}
		fmt.Printf("Publishing %s@%s...\n", manifest.Name, manifest.Version)
		err = kpkg.PublishPackage(projectDir, manifest, token.Token)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return cli.ExitPackage
		}
		fmt.Printf("Published %s@%s\n", manifest.Name, manifest.Version)

	// --- LOGIN ---
	case "login":
		fmt.Print("Username: ")
		var user string
		fmt.Scanln(&user)
		fmt.Print("Password: ")
		var pass string
		fmt.Scanln(&pass)
		token, err := kpkg.Authenticate(user, pass)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return cli.ExitPackage
		}
		err = kpkg.SaveToken(token)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: could not save token: %v\n", err)
			return cli.ExitPackage
		}
		fmt.Printf("Logged in as %s\n", user)

	// --- LOGOUT ---
	case "logout":
		err := kpkg.ClearToken()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return cli.ExitPackage
		}
		fmt.Println("Logged out")

	// --- WHOAMI ---
	case "whoami":
		token, err := kpkg.LoadToken()
		if err != nil {
			fmt.Println("Not logged in")
			return cli.ExitSuccess
		}
		fmt.Printf("Logged in as %s\n", token.Username)

	// --- AUDIT ---
	case "audit":
		projectDir, err := kpkg.FindProjectRoot(cwd)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error: not in a Karkain project")
			return cli.ExitPackage
		}
		if containsFlag(rest, "--json") {
			if containsFlag(rest, "--licenses") {
				warnings := kpkg.CheckLicenses(projectDir)
				if warnings == nil {
					data, jerr := json.MarshalIndent(struct {
						Status   string   `json:"status"`
						Licenses []string `json:"license_warnings"`
					}{Status: "not_implemented", Licenses: []string{}}, "", "  ")
					if jerr != nil {
						fmt.Fprintln(os.Stderr, "Error: json encoding failed")
						return cli.ExitPackage
					}
					fmt.Println(string(data))
					return cli.ExitPackage
				}
				data, jerr := json.MarshalIndent(struct {
					Licenses []string `json:"license_warnings"`
				}{Licenses: warnings}, "", "  ")
				if jerr != nil {
					fmt.Fprintln(os.Stderr, "Error: json encoding failed")
					return cli.ExitPackage
				}
				fmt.Println(string(data))
				return cli.ExitSuccess
			}
			vulns := kpkg.AuditDependencies(projectDir)
			if vulns == nil {
				// No advisory database configured (KPM-005).
				data, jerr := json.MarshalIndent(struct {
					Status         string `json:"status"`
					Vulnerabilities []kpkg.VulnReport `json:"vulnerabilities"`
				}{Status: "not_implemented", Vulnerabilities: []kpkg.VulnReport{}}, "", "  ")
				if jerr != nil {
					fmt.Fprintln(os.Stderr, "Error: json encoding failed")
					return cli.ExitPackage
				}
				fmt.Println(string(data))
				return cli.ExitPackage
			}
			data, jerr := json.MarshalIndent(struct {
				Vulnerabilities []kpkg.VulnReport `json:"vulnerabilities"`
			}{Vulnerabilities: vulns}, "", "  ")
			if jerr != nil {
				fmt.Fprintln(os.Stderr, "Error: json encoding failed")
				return cli.ExitPackage
			}
			fmt.Println(string(data))
			return cli.ExitSuccess
		}
		if containsFlag(rest, "--licenses") {
			fmt.Println("Checking license compatibility...")
			warnings := kpkg.CheckLicenses(projectDir)
			if warnings == nil {
				fmt.Println("License compatibility checking is not implemented (no license database configured)")
				return cli.ExitPackage
			}
			if len(warnings) == 0 {
				fmt.Println("All licenses compatible")
			} else {
				for _, w := range warnings {
					fmt.Printf("  WARN  %s\n", w)
				}
			}
			return cli.ExitSuccess
		}
		fmt.Println("Scanning for vulnerabilities...")
		vulns := kpkg.AuditDependencies(projectDir)
		if vulns == nil {
			// No advisory database is configured, so an empty result is
			// NOT evidence of safety (KPM-005). Report as not implemented
			// rather than "no vulnerabilities".
			fmt.Println("Vulnerability scanning is not implemented (no advisory database configured)")
			return cli.ExitPackage
		}
		if len(vulns) == 0 {
			fmt.Println("No known vulnerabilities found")
		} else {
			for _, v := range vulns {
				fmt.Printf("  WARN  %s@%s: %s\n", v.Name, v.Version, v.Advisory)
				fmt.Printf("        -> %s\n", v.Fix)
			}
			fmt.Printf("\n%d issues found\n", len(vulns))
		}

	// --- VERIFY ---
	case "verify":
		projectDir, err := kpkg.FindProjectRoot(cwd)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error: not in a Karkain project")
			return cli.ExitPackage
		}
		if containsFlag(rest, "--json") {
			results := kpkg.VerifyIntegrity(projectDir)
			if results == nil {
				results = []kpkg.VerifyResult{}
			}
			allOk := true
			for _, r := range results {
				if !r.Valid {
					allOk = false
				}
			}
			data, jerr := json.MarshalIndent(struct {
				Ok       bool                `json:"ok"`
				Packages []kpkg.VerifyResult `json:"packages"`
			}{Ok: allOk, Packages: results}, "", "  ")
			if jerr != nil {
				fmt.Fprintln(os.Stderr, "Error: json encoding failed")
				return cli.ExitPackage
			}
			fmt.Println(string(data))
			if allOk {
				return cli.ExitSuccess
			}
			return cli.ExitPackage
		}
		if containsFlag(rest, "--signatures") {
			fmt.Println("Verifying package signatures... (signature verification not implemented)")
			return cli.ExitPackage
		}
		fmt.Println("Verifying package integrity...")
		results := kpkg.VerifyIntegrity(projectDir)
		allOk := true
		for _, r := range results {
			if r.Valid {
				fmt.Printf("  OK   %s@%s\n", r.Name, r.Version)
			} else {
				fmt.Printf("  FAIL %s@%s: %s\n", r.Name, r.Version, r.Error)
				allOk = false
			}
		}
		if allOk {
			fmt.Println("\nAll packages verified")
		} else {
			fmt.Println("\nIntegrity check failed")
			return cli.ExitPackage
		}

	// --- CACHE ---
	case "cache":
		if len(rest) == 0 {
			fmt.Println("Usage: kark pkg cache <list|clean|path>")
			return cli.ExitUsage
		}
		switch rest[0] {
		case "list":
			kpkg.ListCache()
		case "clean":
			staleOnly := containsFlag(rest[1:], "--stale")
			kpkg.CleanCache(staleOnly)
		case "path":
			pDir, _ := kpkg.FindProjectRoot(cwd)
			if pDir == "" {
				pDir = cwd
			}
			fmt.Println(filepath.Join(pDir, kpkg.CacheModules))
		default:
			fmt.Println("Usage: kark pkg cache <list|clean|path>")
		}

	// --- WORKSPACE ---
	case "workspace", "ws":
		wsArgs := rest
		if len(wsArgs) == 0 {
			fmt.Println("Usage: kark pkg workspace <init|add|remove|list|build|test|check|run|clean|lint|graph>")
			return cli.ExitUsage
		}
		wscfg := codegen.NewConfig()
		switch wsArgs[0] {
		case "init":
			if err := kpkg.InitWorkspace(cwd); err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				return cli.ExitPackage
			}
			fmt.Println("Initialized workspace")
		case "add":
			if len(wsArgs) < 2 {
				fmt.Fprintln(os.Stderr, "Error: path required")
				return cli.ExitUsage
			}
			if err := kpkg.AddWorkspaceMember(cwd, wsArgs[1]); err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				return cli.ExitPackage
			}
			fmt.Printf("Added %s to workspace\n", wsArgs[1])
		case "remove":
			if len(wsArgs) < 2 {
				fmt.Fprintln(os.Stderr, "Error: path required")
				return cli.ExitUsage
			}
			if err := cli.WorkspaceRemove(cwd, wsArgs[1]); err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				return cli.ExitPackage
			}
			fmt.Printf("Removed %s from workspace\n", wsArgs[1])
		case "graph":
			if err := cli.WorkspaceGraph(cwd); err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				return cli.ExitPackage
			}
		case "lint":
			if err := cli.WorkspaceLint(cwd, false); err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				return cli.ExitCompile
			}
		case "list", "ls":
			if err := cli.WorkspaceList(cwd); err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				return cli.ExitPackage
			}
		case "build":
			if err := cli.WorkspaceBuild(cwd, wscfg, false); err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				return cli.ExitPackage
			}
		case "test":
			if err := cli.WorkspaceTest(cwd, wscfg, false); err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				return cli.ExitPackage
			}
		case "check":
			if err := cli.WorkspaceCheck(cwd, false); err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				return cli.ExitPackage
			}
		case "run":
			if err := cli.WorkspaceRun(cwd, wscfg, false); err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				return cli.ExitPackage
			}
		case "clean":
			wsAll := false
			for _, a := range wsArgs[1:] {
				if a == "--all" {
					wsAll = true
				}
			}
			if err := cli.WorkspaceClean(cwd, wsAll); err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				return cli.ExitPackage
			}
		default:
			fmt.Fprintf(os.Stderr, "Unknown workspace command: %s\n", wsArgs[0])
			return cli.ExitUsage
		}

	default:
		fmt.Fprintf(os.Stderr, "Unknown pkg command: %s\n", subCmd)
		fmt.Println("Run 'kark --help' for available commands")
		return cli.ExitUsage
	}

	return cli.ExitSuccess
}

// handleWorkspaceCommand is the top-level `kark workspace` dispatcher. It
// shares the pkg/workspace implementation so both spellings behave identically.
func handleWorkspaceCommand(args []string, verbose bool) int {
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Printf("Error getting current directory: %v\n", err)
		return cli.ExitEnv
	}

	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" {
		fmt.Println("Usage: kark workspace <list|build|test|check|run|clean|lint|graph|init|add|remove>")
		return cli.ExitSuccess
	}

	cfg := codegen.NewConfig()
	wscfg := cfg

	sub := args[0]
	tail := args[1:]
	all := false
	for i := 0; i < len(tail); i++ {
		switch tail[i] {
		case "--all":
			all = true
		case "--verbose":
			verbose = true
		default:
			if strings.HasPrefix(tail[i], "-") {
				fmt.Printf("Error: Unknown flag '%s'\n", tail[i])
				return cli.ExitUsage
			}
		}
	}

	switch sub {
	case "list", "ls":
		if err := cli.WorkspaceList(cwd); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return cli.ExitPackage
		}
	case "build":
		if err := cli.WorkspaceBuild(cwd, wscfg, verbose); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return cli.ExitPackage
		}
	case "test":
		if err := cli.WorkspaceTest(cwd, wscfg, verbose); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return cli.ExitPackage
		}
	case "check":
		if err := cli.WorkspaceCheck(cwd, verbose); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return cli.ExitPackage
		}
	case "run":
		if err := cli.WorkspaceRun(cwd, wscfg, verbose); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return cli.ExitPackage
		}
	case "clean":
		if err := cli.WorkspaceClean(cwd, all); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return cli.ExitPackage
		}
	case "init":
		if err := kpkg.InitWorkspace(cwd); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return cli.ExitPackage
		}
		fmt.Println("Initialized workspace")
	case "graph":
		if err := cli.WorkspaceGraph(cwd); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return cli.ExitPackage
		}
	case "lint":
		if err := cli.WorkspaceLint(cwd, verbose); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return cli.ExitCompile
		}
	case "add":
		if len(tail) == 0 {
			fmt.Fprintln(os.Stderr, "Error: path required")
			return cli.ExitUsage
		}
		path := ""
		for i := 0; i < len(tail); i++ {
			if !strings.HasPrefix(tail[i], "-") && path == "" {
				path = tail[i]
			}
		}
		if path == "" {
			fmt.Fprintln(os.Stderr, "Error: path required")
			return cli.ExitUsage
		}
		if err := kpkg.AddWorkspaceMember(cwd, path); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return cli.ExitPackage
		}
		fmt.Printf("Added %s to workspace\n", path)
	case "remove":
		if len(tail) == 0 {
			fmt.Fprintln(os.Stderr, "Error: path required")
			return cli.ExitUsage
		}
		path := ""
		for i := 0; i < len(tail); i++ {
			if !strings.HasPrefix(tail[i], "-") && path == "" {
				path = tail[i]
			}
		}
		if path == "" {
			fmt.Fprintln(os.Stderr, "Error: path required")
			return cli.ExitUsage
		}
		if err := cli.WorkspaceRemove(cwd, path); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return cli.ExitPackage
		}
		fmt.Printf("Removed %s from workspace\n", path)
	default:
		fmt.Fprintf(os.Stderr, "Unknown workspace command: %s\n", sub)
		return cli.ExitUsage
	}
	return cli.ExitSuccess
}

// runProfCommand is the Phase 110 `kark prof` dispatcher. It parses the
// prof-specific flags (--format, --output, --engine, --target), validates the
// inputs, and hands off to cli.ProfCommand. Profiling defaults to the Go
// engine regardless of KARKAIN_ENGINE/--engine defaults because the profiling
// instrumentation lives in the Go compiler backend (kcc profiling is an
// explicitly deferred Phase 110 boundary).
func runProfCommand(args []string) int {
	format := "text"
	output := ""
	engine := "go"
	target := ""
	file := ""
	verbose := false

	for i := 0; i < len(args); i++ {
		arg := args[i]
		if strings.HasPrefix(arg, "--format=") {
			format = strings.TrimPrefix(arg, "--format=")
			continue
		}
		if strings.HasPrefix(arg, "--output=") {
			output = strings.TrimPrefix(arg, "--output=")
			continue
		}
		if strings.HasPrefix(arg, "--engine=") {
			engine = strings.TrimPrefix(arg, "--engine=")
			continue
		}
		if strings.HasPrefix(arg, "--target=") {
			target = strings.TrimPrefix(arg, "--target=")
			continue
		}
		switch arg {
		case "--format":
			if i+1 >= len(args) {
				fmt.Println("Error: --format flag requires a value (text|json|folded)")
				return cli.ExitUsage
			}
			i++
			format = args[i]
		case "--output":
			if i+1 >= len(args) {
				fmt.Println("Error: --output flag requires a file path")
				return cli.ExitUsage
			}
			i++
			output = args[i]
		case "--engine":
			if i+1 >= len(args) {
				fmt.Println("Error: --engine flag requires a value (go|kcc) (profiling: Go engine only)")
				return cli.ExitUsage
			}
			i++
			engine = args[i]
		case "--target":
			if i+1 >= len(args) {
				fmt.Println("Error: --target flag requires a value")
				return cli.ExitUsage
			}
			i++
			target = args[i]
		case "--json":
			format = "json"
		case "-o":
			if i+1 >= len(args) {
				fmt.Println("Error: -o flag requires an output file path")
				return cli.ExitUsage
			}
			i++
			output = args[i]
		case "--verbose":
			verbose = true
		case "-h", "--help":
			printProfHelp()
			return cli.ExitSuccess
		default:
			if strings.HasPrefix(arg, "-") {
				fmt.Printf("Error: Unknown flag '%s'\n", arg)
				printProfHelp()
				return cli.ExitUsage
			}
			if file == "" {
				file = arg
			} else {
				fmt.Printf("Error: unexpected argument '%s'\n", arg)
				return cli.ExitUsage
			}
		}
	}

	if file == "" {
		fmt.Println("Error: No input .kark file specified")
		printProfHelp()
		return cli.ExitUsage
	}

	result := cli.ProfCommand(file, format, output, engine, target, verbose)
	if result.Message != "" {
		fmt.Println(result.Message)
	}
	return result.ExitCode
}

// runCoverageCommand is the v1.2.27 dispatcher for `kark coverage`.
// Coverage instrumentation lives in the Go backend, so this command does not
// consult the default-engine setting (kcc coverage is a separate boundary).
func runCoverageCommand(args []string) int {
	file := ""
	verbose := false
	for _, arg := range args {
		switch {
		case arg == "--verbose":
			verbose = true
		case arg == "-h" || arg == "--help":
			fmt.Println("Usage: kark coverage <file.kark> [--verbose]")
			return cli.ExitSuccess
		case strings.HasPrefix(arg, "-"):
			fmt.Printf("Error: Unknown flag '%s'\n", arg)
			return cli.ExitUsage
		case file == "":
			file = arg
		default:
			fmt.Printf("Error: unexpected argument '%s'\n", arg)
			return cli.ExitUsage
		}
	}
	if file == "" {
		fmt.Println("Error: No input .kark file specified (usage: kark coverage <file.kark>)")
		return cli.ExitUsage
	}
	result := cli.CoverageCommand(file, verbose)
	if result.Message != "" {
		fmt.Println(result.Message)
	}
	return result.ExitCode
}

func printProfHelp() {
	fmt.Println(`Usage: kark prof [options] <file.kark>

Compile, run, and profile a Karkain program. The program executes once with
compiler-inserted instrumentation; the report contains per-function counts and
timing (inclusive/exclusive/min/max/avg), the caller->callee call graph,
folded (flame-graph) stacks, and allocation metrics.

Options:
  --format <text|json|folded>  Report format (default: text)
  --output <path>              Write the report to <path> instead of stdout
  --json                       Shorthand for --format json
  -o <path>                    Shorthand for --output <path>
  --engine <go|kcc>            Engine (profiling: Go engine only; kcc deferred)
  --target <native|c23>        Profiling target (default native; WASM deferred)
  --verbose                    Emit detailed pipeline logs
  -h, --help                   Show this help

Profiling is opt-in: ` + "`kark run`" + `/` + "`kark build`" + ` never instrument the
program. WASM and kcc profiling are explicit "unsupported/deferred" boundaries
with no silent native fallback.`)
}

func runDebugCommand(args []string) int {
	engine := ""
	file := ""
	verbose := false

	for i := 0; i < len(args); i++ {
		arg := args[i]
		if strings.HasPrefix(arg, "--engine=") {
			engine = strings.TrimPrefix(arg, "--engine=")
			continue
		}
		switch arg {
		case "--engine":
			if i+1 >= len(args) {
				fmt.Println("Error: --engine flag requires a value (go|kcc) (tracing: Go engine only)")
				return cli.ExitUsage
			}
			i++
			engine = args[i]
		case "--verbose":
			verbose = true
		case "-h", "--help":
			printDebugHelp()
			return cli.ExitSuccess
		default:
			if strings.HasPrefix(arg, "-") {
				fmt.Printf("Error: Unknown flag '%s'\n", arg)
				printDebugHelp()
				return cli.ExitUsage
			}
			if file == "" {
				file = arg
			} else {
				fmt.Printf("Error: unexpected argument '%s'\n", arg)
				return cli.ExitUsage
			}
		}
	}

	if file == "" {
		fmt.Println("Error: No input .kark file specified")
		printDebugHelp()
		return cli.ExitUsage
	}

	result := cli.DebugCommand(file, engine, verbose)
	if result.Message != "" {
		fmt.Println(result.Message)
	}
	return result.ExitCode
}

func printDebugHelp() {
	fmt.Println(`Usage: kark debug [options] <file.kark>

Compile and run a Karkain program with debug tracing enabled. Every function
enter/leave records a deterministic trace line on stderr while the program's
normal stdout passes through exactly as ` + "`kark run`" + ` would.

The trace format is ` + "`karkain:<file>:enter/leave <func>`" + ` for each function call
and return. Trace is opt-in — ` + "`kark run`" + `/` + "`kark build`" + ` never instrument
the program. WASM and kcc tracing are explicit "unsupported/deferred" boundaries
with no silent native fallback.

Options:
  --engine <go|kcc>            Engine (tracing: Go engine only; kcc deferred)
  --verbose                    Emit detailed pipeline logs
  -h, --help                   Show this help`)
}

func handleLSP() {
	// Phase 82: the `lsp` / `language-server` command now serves the real,
	// tested LSP engine in pkg/lsp (JSON-RPC 2.0 over stdio with correct
	// Content-Length framing) instead of the previous canned mock.
	srv := lsp.NewServer(os.Stdin, os.Stdout, os.Stdout)
	if err := srv.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Language server error: %v\n", err)
		os.Exit(cli.ExitFailure)
	}
}

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		printHelp()
		os.Exit(0)
	}

	// Package-management commands take their own flags (e.g. add --source
	// --url) that do not belong to the global/compiler flag parser. Dispatch
	// them to the package command handler unconditionally, before parsing.
	switch args[0] {
	case "init", "new", "add", "remove", "rm", "update", "list", "tree", "fetch":
		os.Exit(handlePackageCommand(args))
	case "prof":
		os.Exit(runProfCommand(args[1:]))
	case "coverage":
		os.Exit(runCoverageCommand(args[1:]))
	case "dap":
		// v1.2.27 DAP foundation: stdio adapter. Debuggee operations are
		// explicitly unimplemented in this slice, never silently faked.
		if err := dap.New(os.Stdin, os.Stdout).Serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(cli.ExitFailure)
		}
		os.Exit(cli.ExitSuccess)
	case "dbg":
		if len(args) < 2 {
			fmt.Println("Error: No input .kark file specified (usage: kark dbg <file.kark>)")
			os.Exit(cli.ExitUsage)
		}
		result := cli.DbgCommand(args[1], false)
		if result.Message != "" {
			fmt.Println(result.Message)
		}
		os.Exit(result.ExitCode)
	case "debug":
		os.Exit(runDebugCommand(args[1:]))
	}

	command := ""
	targetFile := ""
	outputPath := ""
	cfg := codegen.NewConfig()
	verbose := false
	extraArgs := []string{}
	testFilter := ""              // KTF-001: deterministic substring filter for `kark test`
	compileCorpus := false        // KTF-002: run the compile-pass/compile-fail corpus
	formatJSON := false           // Phase 82: machine-readable structured output (e.g. check --format=json)
	fmtCheck := false             // Phase 82: `kark fmt --check` verifies canonical formatting
	engine := cli.EngineFromEnv() // Phase 95: KARKAIN_ENGINE / --engine selects self-hosted kcc
	incrementalBuild := false     // Phase 105: `kark build --incremental` uses the content-addressed cache
	incrementalCache := ""        // Phase 105: optional cache directory override for --incremental
	kirVerify := false            // Phase 121: `kark kir --verify` runs the KIR structural verifier
	targetExplicit := false       // v1.2.35 slice 2: an explicit --target is never rewritten

	for i := 0; i < len(args); i++ {
		arg := args[i]

		// Handle flags with equals sign
		if strings.Contains(arg, "=") && strings.HasPrefix(arg, "--") {
			parts := strings.SplitN(arg, "=", 2)
			flagName := parts[0]
			flagValue := parts[1]

			switch flagName {
			case "--target":
				cfg.Target = flagValue
				targetExplicit = true
				norm, verr := cli.NormalizeTarget(cfg.Target)
				if verr != nil {
					fmt.Println(verr)
					os.Exit(cli.ExitUsage)
				}
				cfg.Target = norm
				continue
			case "--filter":
				testFilter = flagValue
				continue
			case "--format":
				if flagValue == "json" {
					formatJSON = true
					continue
				}
				fmt.Printf("Error: Unknown --format value '%s' (supported: json)\n", flagValue)
				os.Exit(cli.ExitUsage)
			case "--engine":
				e, err := cli.EngineFlag(flagValue)
				if err != nil {
					fmt.Println(err)
					os.Exit(cli.ExitUsage)
				}
				engine = e
				continue
			case "--profile":
				if flagValue != "dev" && flagValue != "release" && flagValue != "size" {
					fmt.Printf("Error: Unknown --profile '%s' (supported: dev, release, size)\n", flagValue)
					os.Exit(cli.ExitUsage)
				}
				cfg.Profile = flagValue
				continue
			}
		}

		switch arg {
		case "-v", "--version":
			printVersion()
			os.Exit(0)
		case "-h", "--help":
			printHelp()
			os.Exit(0)
		case "--verbose":
			verbose = true
		case "-c", "--compile-only":
			cfg.CompileOnly = true
		case "-g", "--debug":
			cfg.Debug = true
		case "--target":
			if i+1 < len(args) {
				cfg.Target = args[i+1]
				targetExplicit = true
				i++
			} else {
				fmt.Println("Error: --target flag requires a target architecture")
				os.Exit(cli.ExitUsage)
			}
			norm, verr := cli.NormalizeTarget(cfg.Target)
			if verr != nil {
				fmt.Println(verr)
				os.Exit(cli.ExitUsage)
			}
			cfg.Target = norm
		case "--profile":
			if i+1 >= len(args) {
				fmt.Println("Error: --profile flag requires a value (dev|release|size)")
				os.Exit(cli.ExitUsage)
			}
			i++
			p := args[i]
			if p != "dev" && p != "release" && p != "size" {
				fmt.Printf("Error: Unknown --profile '%s' (supported: dev, release, size)\n", p)
				os.Exit(cli.ExitUsage)
			}
			cfg.Profile = p
		case "-o":
			if i+1 < len(args) {
				outputPath = args[i+1]
				i++
			} else {
				fmt.Println("Error: -o flag requires an output file path")
				os.Exit(cli.ExitUsage)
			}
		case "--compile":
			compileCorpus = true
		case "--json":
			formatJSON = true
		case "--check":
			// `kark fmt --check <file>` verifies without rewriting.
			fmtCheck = true
		case "--format":
			if i+1 < len(args) {
				if args[i+1] == "json" {
					formatJSON = true
					i++
				} else {
					fmt.Printf("Error: Unknown --format value '%s' (supported: json)\n", args[i+1])
					os.Exit(cli.ExitUsage)
				}
			} else {
				fmt.Println("Error: --format flag requires a value")
				os.Exit(cli.ExitUsage)
			}
		case "--filter":
			if i+1 < len(args) {
				testFilter = args[i+1]
				i++
			} else {
				fmt.Println("Error: --filter flag requires a pattern")
				os.Exit(cli.ExitUsage)
			}
		case "--engine":
			if i+1 < len(args) {
				e, err := cli.EngineFlag(args[i+1])
				if err != nil {
					fmt.Println(err)
					os.Exit(cli.ExitUsage)
				}
				engine = e
				i++
			} else {
				fmt.Println("Error: --engine flag requires a value (go|kcc)")
				os.Exit(cli.ExitUsage)
			}
		case "--incremental":
			incrementalBuild = true
		case "--incremental-cache":
			if i+1 < len(args) {
				incrementalCache = args[i+1]
				i++
			} else {
				fmt.Println("Error: --incremental-cache flag requires a directory path")
				os.Exit(cli.ExitUsage)
			}
		case "--verify":
			// Phase 121: kir --verify <file> checks KIR v1 structure. Only valid
			// for the kir command; reject it when another command is set.
			if command != "" && command != "kir" {
				fmt.Println("Error: --verify is only valid with the kir command")
				os.Exit(cli.ExitUsage)
			}
			kirVerify = true
		case "build", "run", "check", "transpile", "test", "bench", "lint", "kir", "native-encode", "native-elf", "native-macho", "native-pe", "native-pe-prog", "native-link", "native-link-many", "native-ast", "native-value", "native-value-layout", "native-value-prims", "native-value-int", "native-value-cmp", "native-value-refuse", "native-value-loop", "native-value-loop-labels", "native-value-start", "native-value-win", "native-value-print", "native-value-float", "native-value-floatstmt", "native-value-call", "native-value-floatcall", "native-value-stringcall", "native-value-rodata", "lsp", "language-server", "fmt":
			command = arg
		case "ide":
			// ide info: machine-readable LanguageProvider contract for IDEs
			// (LiteIDE et al). No subcommand/none emits a usage note.
			if i+1 < len(args) && args[i+1] == "info" {
				result := cli.ToolchainInfoCommand()
				fmt.Println(result.Message)
				os.Exit(result.ExitCode)
			}
			fmt.Println("ide: known subcommands: info")
			os.Exit(cli.ExitUsage)
		case "explain":
			// explain <code> or explain --list
			if i+1 < len(args) && args[i+1] == "--list" {
				result := cli.ExplainListCommand()
				os.Exit(result.ExitCode)
			}
			code := ""
			for j := i + 1; j < len(args); j++ {
				if !strings.HasPrefix(args[j], "-") {
					code = args[j]
					break
				}
			}
			result := cli.ExplainCommand(code)
			os.Exit(result.ExitCode)
		case "workspace", "ws":
			// top-level workspace family: list|build|test|check|run|clean
			os.Exit(handleWorkspaceCommand(args[i+1:], verbose))
		case "sbom":
			// sbom --release-dir <dir> [--version vX.Y.Z] [--output <path>]
			releaseDir, sbomVersion, sbomOut := "", "", ""
			if data, err := os.ReadFile("VERSION"); err == nil {
				sbomVersion = "v" + strings.TrimSpace(string(data))
			}
			for j := i + 1; j < len(args); j++ {
				switch args[j] {
				case "--release-dir":
					if j+1 < len(args) {
						j++
						releaseDir = args[j]
					}
				case "--version":
					if j+1 < len(args) {
						j++
						sbomVersion = args[j]
					}
				case "--output":
					if j+1 < len(args) {
						j++
						sbomOut = args[j]
					}
				}
			}
			if releaseDir == "" {
				fmt.Println("Error: sbom requires --release-dir <dir>")
				os.Exit(cli.ExitUsage)
			}
			if err := cli.WriteSBOM(releaseDir, sbomVersion, sbomOut); err != nil {
				fmt.Printf("Error: %v\n", err)
				os.Exit(cli.ExitUsage)
			}
			os.Exit(cli.ExitSuccess)
		case "clean":
			// clean [path] [--all]: remove generated artifacts.
			cleanPath := "."
			cleanAll := false
			for j := i + 1; j < len(args); j++ {
				if args[j] == "--all" {
					cleanAll = true
					continue
				}
				if strings.HasPrefix(args[j], "-") {
					fmt.Printf("Error: Unknown flag '%s'\n", args[j])
					os.Exit(cli.ExitUsage)
				}
				if cleanPath == "." {
					cleanPath = args[j]
				}
			}
			i = len(args) - 1
			result := cli.CleanCommand(cleanPath, cleanAll)
			if result.Message != "" {
				fmt.Println(result.Message)
			}
			os.Exit(result.ExitCode)
		case "target":
			result := cli.TargetCommand(args[i+1:]...)
			os.Exit(result.ExitCode)
		case "wit":
			result := cli.WitCommand(args[i+1:]...)
			if result.Message != "" {
				fmt.Println(result.Message)
			}
			os.Exit(result.ExitCode)
		case "config":
			result := cli.ConfigCommand()
			os.Exit(result.ExitCode)
		case "pkg":
			// Collect all remaining args and hand off to package manager
			os.Exit(handlePackageCommand(args[i+1:]))
		default:
			if strings.HasPrefix(arg, "-") {
				fmt.Printf("Error: Unknown flag '%s'\n", arg)
				printHelp()
				os.Exit(cli.ExitUsage)
			}
			if targetFile == "" {
				targetFile = arg
			} else {
				extraArgs = append(extraArgs, arg)
			}
		}
	}

	if command == "lsp" || command == "language-server" {
		handleLSP()
		return
	}

	if command == "fmt" {
		if targetFile == "" {
			fmt.Println("Error: No input .kark file specified")
			printHelp()
			os.Exit(cli.ExitUsage)
		}
		result := cli.FormatCommand(targetFile, fmtCheck)
		if result.Message != "" {
			fmt.Println(result.Message)
		}
		os.Exit(result.ExitCode)
	}

	if command == "test" {
		if compileCorpus {
			dir := ""
			if targetFile != "" {
				dir = targetFile
			}
			if dir == "" {
				dir = cli.DefaultCompileCorpus
			}
			s := cli.RunCompileCorpus(dir, verbose, cfg)
			if s.Failed > 0 {
				os.Exit(cli.ExitTest)
			}
			os.Exit(cli.ExitSuccess)
		}
		testPath := targetFile
		if testPath == "" {
			testPath = "."
		}
		var result cli.CommandResult
		if engine == cli.EngineKCC {
			// Phase 96: the self-hosted engine owns the native test runner.
			result = cli.KCCTestCommand(nil, testPath, testFilter)
		} else {
			result = cli.TestCommandFiltered(testPath, cfg, verbose, testFilter)
		}
		fmt.Print(result.Message)
		os.Exit(result.ExitCode)
	}

	if command == "bench" {
		benchPath := targetFile
		if benchPath == "" {
			benchPath = "."
		}
		result := cli.BenchCommand(benchPath, cfg, verbose)
		if result.Message != "" {
			fmt.Println(result.Message)
		}
		os.Exit(result.ExitCode)
	}

	if command == "lint" {
		if targetFile == "" {
			fmt.Println("Error: No input .kark file specified")
			printHelp()
			os.Exit(cli.ExitUsage)
		}
		result := cli.LintCommand(targetFile, verbose)
		if result.Message != "" {
			fmt.Println(result.Message)
		}
		os.Exit(result.ExitCode)
	}

	if command == "kir" {
		if targetFile == "" {
			fmt.Println("Error: No input .kark file specified")
			printHelp()
			os.Exit(cli.ExitUsage)
		}
		if err := cli.ValidateKarFile(targetFile); err != nil {
			fmt.Println(err)
			os.Exit(cli.ExitUsage)
		}
		if _, statErr := os.Stat(targetFile); statErr != nil {
			if os.IsNotExist(statErr) {
				fmt.Printf("Error: cannot open '%s': file not found\n", targetFile)
				os.Exit(cli.ExitUsage)
			}
			fmt.Printf("Error: cannot access '%s': %v\n", targetFile, statErr)
			os.Exit(cli.ExitUsage)
		}
		// KIR text extraction is a compiler-owned component on the self-hosted
		// engine only (Phase 120). No Go-engine fallback: the flagrouting stays
		// honest rather than faking a KIR that no component produced.
		// Phase 121: --verify runs the self-hosted structural verifier instead of
		// dumping the text; both paths stay compiler-owned.
		if kirVerify {
			result := cli.KCCKirVerifyCommand(nil, targetFile, verbose)
			if result.Message != "" {
				fmt.Println(result.Message)
			}
			os.Exit(result.ExitCode)
		}
		result := cli.KCCKirCommand(nil, targetFile, verbose)
		if result.Message != "" {
			fmt.Println(result.Message)
		}
		os.Exit(result.ExitCode)
	}

	// Phase 151B: exercise the SELF-HOSTED machine-code encoder and print the
	// bytes it produces as hex, one line per reference sequence.
	//
	// This is the increment's measurement surface. It is a compiler-owned
	// component on kcc only, with NO Go fallback, so the byte differential it
	// feeds cannot pass by comparing the Go oracle against itself. It takes no
	// input file: the reference sequences are compiled into kcc, which is what
	// makes the comparison a comparison of two implementations rather than of
	// two invocations of one.
	if command == "native-encode" {
		result := cli.KCCNativeEncodeCommand(nil, verbose)
		if result.Message != "" {
			fmt.Println(result.Message)
		}
		os.Exit(result.ExitCode)
	}

	// Phase 151C: the SELF-HOSTED ELF64 container writer, same contract as
	// native-encode above -- a compiler-owned component on kcc only, with no
	// Go reimplementation, so the byte differential it feeds cannot pass by
	// comparing the Go oracle against itself.
	if command == "native-elf" {
		result := cli.KCCNativeELFCommand(nil, verbose)
		if result.Message != "" {
			fmt.Println(result.Message)
		}
		os.Exit(result.ExitCode)
	}

	// Phase 151A Step 1: the SELF-HOSTED native value/frame foundation, same
	// contract as native-encode and native-elf above. `native-value` prints the
	// machine code of the two reference programs, `native-value-layout` the
	// frame arithmetic as text, and `native-value-prims` each new encoder
	// opcode on its own. The byte differential these feed compares kcc against
	// the Go oracle rather than the oracle against itself.
	if command == "native-value" {
		result := cli.KCCNativeValueCommand(nil, verbose)
		if result.Message != "" {
			fmt.Println(result.Message)
		}
		os.Exit(result.ExitCode)
	}
	if command == "native-value-layout" {
		result := cli.KCCNativeValueLayoutCommand(nil, verbose)
		if result.Message != "" {
			fmt.Println(result.Message)
		}
		os.Exit(result.ExitCode)
	}
	if command == "native-value-int" {
		result := cli.KCCNativeValueIntCommand(nil, verbose)
		if result.Message != "" {
			fmt.Println(result.Message)
		}
		os.Exit(result.ExitCode)
	}
	if command == "native-value-cmp" {
		result := cli.KCCNativeValueCmpCommand(nil, verbose)
		if result.Message != "" {
			fmt.Println(result.Message)
		}
		os.Exit(result.ExitCode)
	}
	if command == "native-value-refuse" {
		result := cli.KCCNativeValueRefuseCommand(nil, verbose)
		if result.Message != "" {
			fmt.Println(result.Message)
		}
		os.Exit(result.ExitCode)
	}
	if command == "native-value-prims" {
		result := cli.KCCNativeValuePrimCommand(nil, verbose)
		if result.Message != "" {
			fmt.Println(result.Message)
		}
		os.Exit(result.ExitCode)
	}
	// Phase 151A Step 3: control flow, same measurement contract as the
	// steps above. The label names are reported as their own surface because
	// a rel32 carries only a displacement.
	if command == "native-value-loop" {
		result := cli.KCCNativeValueLoopCommand(nil, verbose)
		if result.Message != "" {
			fmt.Println(result.Message)
		}
		os.Exit(result.ExitCode)
	}
	if command == "native-value-loop-labels" {
		result := cli.KCCNativeValueLoopLabelsCommand(nil, verbose)
		if result.Message != "" {
			fmt.Println(result.Message)
		}
		os.Exit(result.ExitCode)
	}

	// Phase 151A: the `_start` entry stub and the Linux exit tail. Same
	// measurement contract as the encoder and container commands. This is a
	// STRUCTURAL slice: the emitted sequence has no `main` body, no `print`
	// and no arena, so the corpus is not a runnable program and no execution is
	// claimed for it.
	if command == "native-value-start" {
		result := cli.KCCNativeValueStartCommand(nil, verbose)
		if result.Message != "" {
			fmt.Println(result.Message)
		}
		os.Exit(result.ExitCode)
	}

	// Phase 151A Step 5: the Windows entry, the PEB bootstrap and the Win64 exit
	// tail, same STRUCTURAL contract as the Linux entry above. The emitted
	// sequences have no `main` body and no `print`, so the corpus is not a
	// runnable program; execution evidence for this sequence comes from the
	// gate, which executes a real PE image carrying the same bytes.
	if command == "native-value-win" {
		result := cli.KCCNativeValueWinCommand(nil, verbose)
		if result.Message != "" {
			fmt.Println(result.Message)
		}
		os.Exit(result.ExitCode)
	}

	// Phase 151A Step 7: int `print`, same STRUCTURAL contract as the arms
	// above. The helper carries two kinds of content the earlier arms do not:
	// a digit loop whose correctness depends on cqo/div agreeing, and an
	// UNRESOLVED absolute rodata placeholder, since a rodata address is only
	// known at link time. Arm 2 exists to pin that placeholder on its own.
	if command == "native-value-print" {
		result := cli.KCCNativeValuePrintCommand(nil, verbose)
		if result.Message != "" {
			fmt.Println(result.Message)
		}
		os.Exit(result.ExitCode)
	}

	// Phase 151A Step 8a: the SSE2 scalar-double primitives, same STRUCTURAL
	// contract as the arms above. These are instruction encodings rather than a
	// program, so there is nothing here to execute and no execution evidence is
	// claimed. The one subtlety the sequences exist to pin is prefix-before-REX
	// ordering.
	if command == "native-value-float" {
		result := cli.KCCNativeValueFloatCommand(nil, verbose)
		if result.Message != "" {
			fmt.Println(result.Message)
		}
		os.Exit(result.ExitCode)
	}

	// Phase 151A Step 8c: float statement lowering. Thirteen reference shapes,
	// same STRUCTURAL contract. Not a program -- no `main`, no entry stub -- so
	// there is nothing to execute and no execution evidence is claimed.
	if command == "native-value-floatstmt" {
		result := cli.KCCNativeValueFloatStmtCommand(nil, verbose)
		if result.Message != "" {
			fmt.Println(result.Message)
		}
		os.Exit(result.ExitCode)
	}

	// Phase 151A Step 8d: the call ABI, int first. Seven reference shapes, same
	// STRUCTURAL contract -- not a program, so nothing to execute and no
	// execution evidence is claimed. The frame is NOT touched: the per-arg spill
	// is addressed downward from the frame size and Step 1 already reserved it.
	if command == "native-value-call" {
		result := cli.KCCNativeValueCallCommand(nil, verbose)
		if result.Message != "" {
			fmt.Println(result.Message)
		}
		os.Exit(result.ExitCode)
	}

	// Phase 151A Step 8e: floats through the call ABI. Four shapes, same
	// STRUCTURAL contract. The slice exists to PROVE that a float argument,
	// parameter and return emit the byte-identical path an int uses, because
	// kindUnits(KindFloat) is 1 -- the gate compares these bytes against the
	// Step 8d int shapes directly, so the claim is measured, not asserted.
	if command == "native-value-floatcall" {
		result := cli.KCCNativeValueFloatCallCommand(nil, verbose)
		if result.Message != "" {
			fmt.Println(result.Message)
		}
		os.Exit(result.ExitCode)
	}

	// Phase 151A Step 8f: strings through the call ABI. Four shapes, same
	// STRUCTURAL contract. A string is the first two-unit kind, so this is where
	// stageUnit's high-half rule is exercised at all.
	if command == "native-value-stringcall" {
		result := cli.KCCNativeValueStringCallCommand(nil, verbose)
		if result.Message != "" {
			fmt.Println(result.Message)
		}
		os.Exit(result.ExitCode)
	}

	// Phase 151A Step 9a: rodata resolution. Four reference strings with one
	// deliberate duplicate, so interning is observable, and two recorded sites
	// resolved with the PE base and rodata RVA.
	if command == "native-value-rodata" {
		result := cli.KCCNativeValueRodataCommand(nil, verbose)
		if result.Message != "" {
			fmt.Println(result.Message)
		}
		os.Exit(result.ExitCode)
	}

	// Phase 151C2: the SELF-HOSTED Mach-O PIE container writer, same
	// contract again. Mach-O is the subtle one of the three containers: its
	// header is sized by its own load-command chain, and the rebase opcode
	// stream is what makes the image a real position-independent executable.
	if command == "native-macho" {
		result := cli.KCCNativeMachOCommand(nil, verbose)
		if result.Message != "" {
			fmt.Println(result.Message)
		}
		os.Exit(result.ExitCode)
	}

	// Phase 151C3: the SELF-HOSTED PE32+ container writer, same contract
	// again. PE is the one container a real Windows loader accepts, so it is
	// the one whose structural evidence is worth the most.
	if command == "native-pe" {
		result := cli.KCCNativePECommand(nil, verbose)
		if result.Message != "" {
			fmt.Println(result.Message)
		}
		os.Exit(result.ExitCode)
	}

	// Phase 151A Step 9b: the ONE-STATE PE program composition (_start +
	// karkain_main + print_int) with rodata resolved and IAT patches paired by
	// recorded index. Same no-fallback contract as native-pe.
	if command == "native-pe-prog" {
		result := cli.KCCNativePEProgramCommand(nil, verbose)
		if result.Message != "" {
			fmt.Println(result.Message)
		}
		os.Exit(result.ExitCode)
	}

	// v1.2.41 second slice: the KOBJ v1 static linker. Two positional HEX
	// arguments are the objects; the gate builds them so the linker is checked
	// against independently computed bytes rather than a fixed corpus.
	if command == "native-link" {
		if targetFile == "" || len(extraArgs) < 1 {
			fmt.Println("Usage: kark native-link <hex-object-a> <hex-object-b>")
			os.Exit(cli.ExitUsage)
		}
		result := cli.KCCNativeLinkCommand(targetFile, extraArgs[0])
		if result.Message != "" {
			fmt.Println(result.Message)
		}
		os.Exit(result.ExitCode)
	}

	// v1.2.41 third slice: N-object KOBJ link. Every positional argument after
	// the command is a hex-encoded object; the Karkain linker resolves symbols
	// across the whole list.
	if command == "native-link-many" {
		if targetFile == "" || len(extraArgs) < 1 {
			fmt.Println("Usage: kark native-link-many <hex-obj-1> <hex-obj-2> [more ...]")
			os.Exit(cli.ExitUsage)
		}
		result := cli.KCCNativeLinkManyCommand(append([]string{targetFile}, extraArgs...))
		if result.Message != "" {
			fmt.Println(result.Message)
		}
		os.Exit(result.ExitCode)
	}

	// Phase 151A Step 9c: the whole-program driver over a REAL .kark file. This is
	// the first native command that takes an input file -- it is what makes the
	// AST-to-emission connection testable, because the source is not compiled into
	// kcc.
	if command == "native-ast" {
		if targetFile == "" {
			fmt.Println("Usage: kark native-ast <file.kark>")
			os.Exit(cli.ExitUsage)
		}
		result := cli.KCCNativeASTCommand(targetFile, verbose)
		if result.Message != "" {
			fmt.Println(result.Message)
		}
		os.Exit(result.ExitCode)
	}

	if targetFile == "" {
		fmt.Println("Error: No input .kark file specified")
		printHelp()
		os.Exit(cli.ExitUsage)
	}

	if err := cli.ValidateKarFile(targetFile); err != nil {
		fmt.Println(err)
		os.Exit(cli.ExitUsage)
	}

	// Developer Preview UX: a missing input file is a usage error with a
	// clear message, not a raw os.File error surfaced as a program failure.
	if _, statErr := os.Stat(targetFile); statErr != nil {
		if os.IsNotExist(statErr) {
			fmt.Printf("Error: cannot open '%s': file not found\n", targetFile)
			os.Exit(cli.ExitUsage)
		}
		fmt.Printf("Error: cannot access '%s': %v\n", targetFile, statErr)
		os.Exit(cli.ExitUsage)
	}

	if command == "" {
		command = "run"
	}

	var result cli.CommandResult
	if engine == cli.EngineKCC {
		// Phase 95: the self-hosted compiler is the primary engine for the
		// core pipeline (lex + parse + C codegen). `run`/`build`/`check`
		// dispatch to kcc unless the Go engine was explicitly requested.
		switch command {
		case "run":
			// v1.2.35 slice 2: with NO explicit --target, ask the self-hosted
			// compiler (not a heuristic) whether this program can be lowered
			// natively. A refusal keeps the historical C23 path. An explicit
			// --target is never rewritten.
			implicitNative := false
			if !targetExplicit && (cfg.Target == "" || cfg.Target == "native" || cfg.Target == "c23") {
				if cli.KCCNativeSupported(targetFile) {
					cfg.Target = cli.NativeHostTarget()
					implicitNative = true
					if verbose {
						fmt.Fprintf(os.Stderr, "default target: %s (native support probe)\n", cfg.Target)
					}
				}
			}
			// Phase 111: kcc only runs same-machine (native/c23) targets. An
			// explicit triple (or wasm) must not silently run as a host binary:
			// route those through the Go engine, which enforces run restrictions.
			if cfg.Target == "" || cfg.Target == "native" || cfg.Target == "c23" {
				result = cli.KCCRunCommand(nil, targetFile, cfg, verbose)
			} else if cli.IsNativeTarget(cfg.Target) {
				// Phase 151: a C-free native target asked for under kcc. kcc has
				// no machine-code backend yet, so this is a LOUD refusal (K116).
				// It used to fall through to cli.RunCommand, which is the Go
				// backend: the user asked for kcc, got a Go image, and the
				// output carried no indication that the engine had been swapped.
				if implicitNative {
					// Preserve the existing implicit native-default path
					// (TASK 2E): Go staging resolves executable-adjacent
					// stdlib for installed/external projects.
					result = cli.KCCNativeRunCommand(targetFile, cfg, verbose)
				} else {
					// TASK 2D: explicit C-free native targets run through
					// `kcc kark-run --target <native-*>`, owned entirely by
					// the native .kark driver (no Go staging/bridge/hex/
					// image write).
					result = cli.KCCNativeRunOwnedCommand(targetFile, cfg, verbose)
				}
			} else {
				result = cli.RunCommand(targetFile, cfg, verbose)
			}
		case "build", "transpile":
			// kcc emits C23 and links native executables through gcc, so it
			// owns both native and c23 targets. Exotic targets (wasm, etc.)
			// still route through the Go backend.
			if incrementalBuild {
				cacheDir := incrementalCache
				if cacheDir == "" {
					cacheDir = cli.CacheDirFor(targetFile)
				}
				result = cli.BuildCommandIncrementalKCC(targetFile, outputPath, cfg, verbose, cacheDir)
			} else if cfg.Target == "native" || cfg.Target == "c23" {
				result = cli.KCCBuildCommand(nil, targetFile, outputPath, cfg, verbose)
			} else if cli.IsNativeTarget(cfg.Target) {
				// TASK 2D: explicit C-free native targets build through
				// `kcc kark-public-build`; the native .kark driver owns
				// lowering, emission and artifact writing (no Go staging,
				// bridge, hex decode or os.WriteFile of the image).
				result = cli.KCCBuildCommand(nil, targetFile, outputPath, cfg, verbose)
			} else {
				result = cli.BuildCommand(targetFile, outputPath, cfg, verbose)
			}
		case "check":
			result = cli.KCCCheckCommand(nil, targetFile, verbose)
		default:
			fmt.Printf("Error: Unknown command '%s'\n", command)
			printHelp()
			os.Exit(cli.ExitUsage)
		}
	} else {
		switch command {
		case "run":
			result = cli.RunCommand(targetFile, cfg, verbose)
		case "build":
			if incrementalBuild {
				cacheDir := incrementalCache
				if cacheDir == "" {
					cacheDir = cli.CacheDirFor(targetFile)
				}
				result = cli.BuildCommandIncremental(targetFile, outputPath, cfg, verbose, cacheDir)
			} else {
				result = cli.BuildCommand(targetFile, outputPath, cfg, verbose)
			}
		case "transpile":
			result = cli.BuildCommand(targetFile, outputPath, cfg, verbose)
		case "check":
			format := cli.CheckFormatHuman
			if formatJSON {
				format = cli.CheckFormatJSON
			}
			result = cli.CheckCommandFormatted(targetFile, verbose, format)
		default:
			fmt.Printf("Error: Unknown command '%s'\n", command)
			printHelp()
			os.Exit(cli.ExitUsage)
		}
	}

	// A Message that already ends in a newline is printed verbatim: the
	// program-output messages (kcc's run path in particular) carry the exact
	// bytes the compiled program wrote, and Println would append a second
	// terminator, making the default engine's stdout differ from the Go
	// engine's. Messages that do not end in a newline still get one, so every
	// diagnostic keeps its usual rendering.
	if result.Message != "" {
		if strings.HasSuffix(result.Message, "\n") {
			fmt.Print(result.Message)
		} else {
			fmt.Println(result.Message)
		}
	}
	os.Exit(result.ExitCode)
}

func lastDepKey(m map[string]kpkg.Dependency) string {
	last := ""
	for k := range m {
		last = k
	}
	return last
}

func containsFlag(args []string, flag string) bool {
	for _, a := range args {
		if a == flag {
			return true
		}
	}
	return false
}
