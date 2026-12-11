package cli

import "io"

// KCCPkgDepsCommand routes `karkain pkg deps` through the self-hosted engine
// when the kcc engine is selected. The manifest parser and deterministic
// listing live in src/compiler/main.kark; this Go side only locates kcc and
// routes, with no second implementation of the package listing.
func KCCPkgDepsCommand(w io.Writer, projectDir string) CommandResult {
	return KCCPkgDepsCommandArgs(w, projectDir, nil)
}

// KCCPkgListCommand routes `karkain pkg list` through the self-hosted engine.
// The manifest and lockfile rendering live in src/compiler/main.kark.
func KCCPkgListCommand(w io.Writer, projectDir string) CommandResult {
	bin, err := kccBinaryPath(w)
	if err != nil {
		return CommandResult{ExitCode: ExitEnv, Message: err.Error()}
	}
	out, code := runKCC(bin, "pkg-list", projectDir)
	if code != 0 {
		return CommandResult{ExitCode: ExitFailure, Message: out}
	}
	return CommandResult{ExitCode: ExitSuccess, Message: out}
}

// KCCPkgTreeCommand routes `karkain tree` through the self-hosted engine.
// The recursive local-dependency expansion lives in src/compiler/main.kark.
func KCCPkgTreeCommand(w io.Writer, projectDir string) CommandResult {
	bin, err := kccBinaryPath(w)
	if err != nil {
		return CommandResult{ExitCode: ExitEnv, Message: err.Error()}
	}
	out, code := runKCC(bin, "pkg-tree", projectDir)
	if code != 0 {
		return CommandResult{ExitCode: ExitFailure, Message: out}
	}
	return CommandResult{ExitCode: ExitSuccess, Message: out}
}

// KCCPkgDepsCommandArgs is the flag-carrying form: v1.2.51 moves --tree and
// --outdated into the self-hosted engine, so the flags travel to kcc rather
// than being interpreted by a second Go implementation.
func KCCPkgDepsCommandArgs(w io.Writer, projectDir string, flags []string) CommandResult {
	bin, err := kccBinaryPath(w)
	if err != nil {
		return CommandResult{ExitCode: ExitEnv, Message: err.Error()}
	}
	args := append([]string{"pkg-deps", projectDir}, flags...)
	out, code := runKCC(bin, args...)
	if code != 0 {
		return CommandResult{ExitCode: ExitFailure, Message: out}
	}
	return CommandResult{ExitCode: ExitSuccess, Message: out}
}
