package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestClassify(t *testing.T) {
	home := "/home/kris"
	cases := []struct {
		path, name string
		ok         bool
	}{
		{home + "/src", "src", true},
		{home + "/src/machina/README.md", "src", true},
		{home + "/tmp/2026-08-14-x", "tmp", true},
		{home + "/research/notes/a.md", "research", true},
		{home + "/lab", "lab", true},
		{home + "/.config/model", "", false},
		{home, "", false},
		{"/etc/passwd", "", false},
	}
	for _, c := range cases {
		name, _, ok := classify(home, c.path)
		if ok != c.ok || name != c.name {
			t.Errorf("classify(%q) = %q, %v; want %q, %v", c.path, name, ok, c.name, c.ok)
		}
	}
}

func TestBannedName(t *testing.T) {
	if got := bannedName("/home/kris/Downloads"); got == "" {
		t.Fatal("Downloads should be banned")
	}
	if got := bannedName(filepath.Join("foo", "dev")); got == "" {
		t.Fatal("dev should be banned")
	}
	if got := bannedName("/home/kris/src"); got != "" {
		t.Fatalf("src should not be banned, got %q", got)
	}
}

func TestTilde(t *testing.T) {
	home := "/home/kris"
	if got := tilde(home, home); got != "~" {
		t.Fatalf("home itself: %q", got)
	}
	if got := tilde(home, home+"/src/machina"); got != "~/src/machina" {
		t.Fatalf("nested: %q", got)
	}
	if got := tilde(home, "/etc"); got != "/etc" {
		t.Fatalf("outside: %q", got)
	}
}

func TestUnescapeMount(t *testing.T) {
	got := unescapeMount(`/mnt/some\040dir`)
	if got != "/mnt/some dir" {
		t.Fatalf("got %q", got)
	}
}

func TestEmbedPaths(t *testing.T) {
	if _, err := readScaffold("TREE.md"); err != nil {
		t.Fatalf("TREE.md: %v", err)
	}
	if _, err := readScaffold("machine/README.md"); err != nil {
		t.Fatalf("machine/README.md: %v", err)
	}
	for _, d := range workDirs {
		if _, err := readScaffold(d.Embed); err != nil {
			t.Errorf("%s: %v", d.Embed, err)
		}
	}
	for _, name := range []string{"machina", "machina-install"} {
		if _, err := readSkill(name); err != nil {
			t.Errorf("skill %s: %v", name, err)
		}
	}
}

func TestFmtBytes(t *testing.T) {
	if got := fmtBytes(500); got != "500B" {
		t.Fatalf("500: %s", got)
	}
	if got := fmtBytes(1024); got != "1.0K" {
		t.Fatalf("1024: %s", got)
	}
	if got := fmtBytes(10 * 1024 * 1024); got != "10M" {
		t.Fatalf("10M: %s", got)
	}
}

func TestModelGitVersion(t *testing.T) {
	for _, tt := range []struct {
		version string
		want    bool
	}{
		{"git version 2.56.1\n", true},
		{"git version 2.56.1.windows.1", true},
		{"git version 2.57.0", true},
		{"git version 3.0.0", true},
		{"git version 2.56.0", false},
		{"git version 2.55.9", false},
		{"git version 1.99.0", false},
		{"git version unknown", false},
	} {
		if got := modelGitVersionOK(tt.version); got != tt.want {
			t.Errorf("version %q: got %v, want %v", tt.version, got, tt.want)
		}
	}
}

func TestModelClonePolicy(t *testing.T) {
	// Synthetic values only. Do not inspect the real process environment.
	env := []string{
		"GIT_SSL_NO_VERIFY=", "GIT_SSL_NO_VERIFY=false",
		"GIT_SSL_VERSION=", "GIT_SSL_VERSION=tlsv1.2",
		"GIT_ALLOW_PROTOCOL=http:https:ssh:file",
		"GIT_SSL_CAINFO=/synthetic/ca.pem", "GIT_SSL_CAPATH=/synthetic/ca",
		"GIT_SSL_CERT=/synthetic/client.pem", "GIT_SSL_KEY=/synthetic/client-key.pem",
		"GIT_ASKPASS=/synthetic/askpass", "GIT_CONFIG_COUNT=1",
		"GIT_CONFIG_KEY_0=credential.helper", "GIT_CONFIG_VALUE_0=synthetic-helper",
	}
	keys := "http.sslverify\x00http.https://github.com/krisyotam/model.git.sslverify\x00http.https://mirror.invalid/.sslverify\x00"
	args, childEnv := modelClonePolicy(env, keys)
	wantArgs := []string{"-c", "http.sslVerify=true", "-c", "http." + modelRepoURL + ".sslVerify=true", "-c", "http.sslverify=true", "-c", "http.https://github.com/krisyotam/model.git.sslverify=true", "-c", "http.https://mirror.invalid/.sslverify=true"}
	if !reflect.DeepEqual(args, wantArgs) {
		t.Fatalf("args: %q", args)
	}
	wantEnv := append(append([]string{}, env[5:]...), "GIT_SSL_VERSION=tlsv1.3", "GIT_ALLOW_PROTOCOL=https")
	if !reflect.DeepEqual(childEnv, wantEnv) {
		t.Fatalf("environment policy did not preserve trust/auth or remove overrides: %q", childEnv)
	}
}

func TestModelCloneCommand(t *testing.T) {
	// A script we own mocks Git before constructing a command. It cannot
	// discover credential profiles or make requests. No listener is needed.
	dir := t.TempDir()
	git := filepath.Join(dir, "mock-git")
	script := `#!/bin/sh
case "$1" in
version) echo "git version 2.56.1" ;;
config) printf 'http.https://github.com/krisyotam/model.git.sslverify\000' ;;
*) exit 99 ;;
esac
`
	if err := os.WriteFile(git, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	cmd, err := modelCloneCommand(git, []string{"GIT_SSL_NO_VERIFY=1"}, "/synthetic/cache with spaces")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{git, "-c", "http.sslVerify=true", "-c", "http." + modelRepoURL + ".sslVerify=true", "-c", "http.https://github.com/krisyotam/model.git.sslverify=true", "clone", "--depth", "1", modelRepoURL, "/synthetic/cache with spaces"}
	if !reflect.DeepEqual(cmd.Args, want) {
		t.Fatalf("clone wire/destination arguments: %q", cmd.Args)
	}
	if !reflect.DeepEqual(cmd.Env, []string{"GIT_SSL_VERSION=tlsv1.3", "GIT_ALLOW_PROTOCOL=https"}) {
		t.Fatalf("unexpected child environment: %q", cmd.Env)
	}
	// A broken config must fail before producing a clone command.
	script = strings.Replace(script, "printf 'http.https://github.com/krisyotam/model.git.sslverify\\000'", "exit 2", 1)
	if err := os.WriteFile(git, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := modelCloneCommand(git, []string{}, "/synthetic/cache"); err == nil {
		t.Fatal("unreadable policy must stop the clone")
	}
}
