package shader

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// Validator is glslangValidator's path, "" where it is not installed.
func Validator() string {
	g, err := exec.LookPath("glslangValidator")
	if err != nil {
		return ""
	}
	return g
}

// Check compiles each of p's passes with glslangValidator at validator,
// and gives the passes that do not compile as *CompileError in the file's
// lines. A GPU's own compiler can still differ on what it accepts.
func Check(p *Program, validator string) ([]error, error) {
	dir, err := os.MkdirTemp("", "chaosrack-shader")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir) //nolint:errcheck // a temporary directory
	var errs []error
	for i := range p.Passes {
		ps := &p.Passes[i]
		f := filepath.Join(dir, fmt.Sprintf("pass%d.frag", i))
		if err := os.WriteFile(f, []byte(ps.Fragment), 0o600); err != nil {
			return nil, err
		}
		out, err := exec.Command(validator, f).CombinedOutput() //nolint:gosec // our own file, the validator found on PATH
		if err != nil {
			errs = append(errs, &CompileError{Pass: ps.Name, Log: ps.ErrorLines(string(out))})
		}
	}
	return errs, nil
}

// SSFFolderMain is the file to read for the path p: the main.glsl of an
// SSF scene's folder, or p itself where it is not a folder.
func SSFFolderMain(p string) string {
	if fi, err := os.Stat(p); err == nil && fi.IsDir() {
		return filepath.Join(p, ssfMainFile)
	}
	return p
}
