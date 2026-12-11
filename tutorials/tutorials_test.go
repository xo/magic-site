// Package tutorials holds the tutorials of the site, one program in each
// folder. The test runs each program in its folder and compares what it
// prints with its expected.txt. The directive ::program shows the same
// files on the site (D4).
package tutorials

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestTutorials runs each tutorial and compares its output with its
// expected.txt. With MAGIC_SITE_UPDATE=1, it writes expected.txt instead.
func TestTutorials(t *testing.T) {
	t.Parallel()
	mains, err := filepath.Glob(filepath.Join("*", "main.go"))
	if err != nil {
		t.Fatalf("listing the tutorials: %v", err)
	}
	if len(mains) == 0 {
		t.Fatal("tutorials/ has no tutorial")
	}
	bin := t.TempDir()
	for _, m := range mains {
		dir := filepath.Dir(m)
		t.Run(dir, func(t *testing.T) {
			t.Parallel()
			exe := filepath.Join(bin, dir)
			build := exec.Command("go", "build", "-o", exe, ".")
			build.Dir = dir
			if out, err := build.CombinedOutput(); err != nil {
				t.Fatalf("building %s: %v\n%s", dir, err, out)
			}
			run := exec.Command(exe)
			run.Dir = dir
			// The tutorials print no time of the computer, so the zone
			// must not matter. UTC makes a mistake show on every computer.
			run.Env = append(os.Environ(), "TZ=UTC")
			got, err := run.CombinedOutput()
			if err != nil {
				t.Fatalf("running %s: %v\n%s", dir, err, got)
			}
			want := filepath.Join(dir, "expected.txt")
			if os.Getenv("MAGIC_SITE_UPDATE") == "1" {
				if err := os.WriteFile(want, got, 0o644); err != nil {
					t.Fatalf("writing %s: %v", want, err)
				}
				return
			}
			exp, err := os.ReadFile(want)
			if err != nil {
				t.Fatalf("reading %s: %v. Write it with MAGIC_SITE_UPDATE=1 go test ./tutorials/", want, err)
			}
			if string(got) != string(exp) {
				t.Errorf("%s printed\n%s\nand %s holds\n%s", dir, got, want, exp)
			}
		})
	}
}
