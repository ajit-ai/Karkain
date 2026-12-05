package cli

import "io"

// KCCPkgDepsCommand routes `karkain pkg deps` through the self-hosted engine
// when the kcc engine is selected. The manifest parser and deterministic
// listing live in src/compiler/main.kark; this Go side only locates kcc and
// routes, with no second implementation of the package listing.
func KCCPkgDepsCommand(w io.Writer, projectDir string) CommandResult {
	bin, err := kccBinaryPath(w)
	if err != nil {
		return CommandResult{ExitCode: ExitEnv, Message: err.Error()}
	}
	out, code := runKCC(bin, "pkg-deps", projectDir)
	if code != 0 {
		return CommandResult{ExitCode: ExitFailure, Message: out}
	}
	return CommandResult{ExitCode: ExitSuccess, Message: out}
}
