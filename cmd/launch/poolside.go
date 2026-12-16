package launch

import (
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"runtime"

	"github.com/ollama/ollama/envconfig"
)

// Poolside implements Runner for Poolside's CLI.
type Poolside struct{}

var poolsideGOOS = runtime.GOOS

// poolsideModelPattern allow-lists the characters accepted in a model
// identifier forwarded to the pool CLI. The model name originates from user
// input, so values containing shell metacharacters, embedded flags, spaces,
// or control characters are rejected instead of being placed into the
// command's argument vector.
var poolsideModelPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._/:~-]*$`)

// poolsideSafeArg reports whether a single command-line argument is safe to
// forward to the pool binary. Arguments are already passed as individual
// argv entries without a shell; this check closes the remaining
// argument-injection and terminal-escape vectors by rejecting empty values
// and control characters (including DEL).
func poolsideSafeArg(arg string) bool {
	if arg == "" {
		return false
	}
	for _, r := range arg {
		if r < 0x20 || r == 0x7f {
			return false
		}
	}
	return true
}

func (p *Poolside) String() string { return "Poolside" }

func poolsideUnsupportedError() error {
	return fmt.Errorf("Warning: Poolside is not currently supported on Windows")
}

func (p *Poolside) args(model string, extra []string) []string {
	var args []string
	if poolsideModelPattern.MatchString(model) {
		args = append(args, "-m", model)
	}
	for _, arg := range extra {
		if poolsideSafeArg(arg) {
			args = append(args, arg)
		}
	}
	return args
}

func (p *Poolside) Run(model string, _ []LaunchModel, args []string) error {
	if poolsideGOOS == "windows" {
		return poolsideUnsupportedError()
	}

	if model != "" && !poolsideModelPattern.MatchString(model) {
		return fmt.Errorf("invalid model name %q: contains characters that are not allowed", model)
	}
	for _, arg := range args {
		if !poolsideSafeArg(arg) {
			return fmt.Errorf("invalid argument %q: empty values and control characters are not allowed", arg)
		}
	}

	bin, err := exec.LookPath("pool")
	if err != nil {
		return fmt.Errorf("pool is not installed")
	}

	cmd := exec.Command(bin, p.args(model, args)...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = append(os.Environ(),
		"POOLSIDE_STANDALONE_BASE_URL="+envconfig.Host().String()+"/v1",
		"POOLSIDE_API_KEY=ollama",
	)
	return cmd.Run()
}
