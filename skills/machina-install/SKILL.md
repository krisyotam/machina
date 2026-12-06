---
name: machina-install
description: >
  Install or repair the machina layout on a home directory. Applies
  the model standard, work dirs with AGENTS.md, check-tool links,
  and the operator skill. Use when bootstrapping a new machine,
  machina status shows missing pieces, disk/mem/home-map is not
  on PATH, or the user says install machina, scaffold, or
  bootstrap the agent home.
---

# Install the layout

Source is `github.com/krisyotam/machina`. The procedure is
`docs/install.md` in that repo. This skill is the commands.

## When to use

- A new box with no `~/.config/machina/README.md`
- `machina status` reports missing dirs, model, or bin
- `disk` / `mem` / `home-map` are not on PATH
- The human asked to install or repair machina

Do not run this because a single file is in the wrong place.
Move the file. Install is for the layout itself.

## Procedure

1. If `~/src/machina` is missing, clone it there. Creating `~/src`
   by hand is allowed; it is one of the layout names.

   ```
   python3 - <<'PYCLONE'
   import os, re, subprocess
   version = subprocess.check_output(["git", "version"], text=True)
   match = re.match(r"git version (\d+)\.(\d+)\.(\d+)", version)
   if not match or tuple(map(int, match.groups())) < (2, 56, 1):
       raise SystemExit("Upgrade to Git 2.56.1+ with TLS 1.3-capable libcurl/backend")
   policy = subprocess.run(["git", "config", "--null", "--name-only",
                            "--get-regexp", r"^http(\..*)?\.sslverify$"],
                           stdout=subprocess.PIPE, stderr=subprocess.DEVNULL)
   if policy.returncode not in (0, 1):
       raise SystemExit("Cannot read Git verification policy; clone stopped")
   args = ["git", "-c", "http.sslVerify=true", "-c",
           "http.https://github.com/krisyotam/machina.git.sslVerify=true"]
   for key in policy.stdout.split(b"\0"):
       if key:
           args += ["-c", os.fsdecode(key) + "=true"]
   env = dict(os.environ)
   env.pop("GIT_SSL_NO_VERIFY", None)
   env.update(GIT_SSL_VERSION="tlsv1.3", GIT_ALLOW_PROTOCOL="https")
   subprocess.run(args + ["clone", "https://github.com/krisyotam/machina.git",
                           os.path.expanduser("~/src/machina")], env=env, check=True)
   PYCLONE
   cd ~/src/machina
   ```

   The bootstrap uses Python 3's standard library to apply the same
   TLS policy as the model installer. It retains Git authentication,
   CA paths and client certificates, requires TLS 1.3 and verification,
   and rejects non-HTTPS rewrites and redirects. Unsupported clients
   must be upgraded; do not retry with weaker settings. Hybrid-only
   KEX remains blocked on the current Git/OpenSSL path; see
   `docs/model.md`. TLS 1.3 alone does not establish PQ protection.

2. Read-only pass:

   ```
   go run ./cmd/machina status
   go run ./cmd/machina install -n
   ```

3. On a Kris machine, do not `make` or `go build` unless he said
   "build". `go run` is the install path.

   ```
   go run ./cmd/machina install
   ```

   Steps, also runnable alone: `model`, `dirs`, `bin`, `skills`.

4. Fill `~/.config/model/hosts.md` and `~/.config/model/models.env`
   yourself. Real values come from Infisical or `pass`. The
   program leaves both files alone if they already exist.

5. Confirm:

   ```
   machina status
   disk
   home-map
   ```

## Overwrite

`-n` writes nothing. `-f` replaces existing `AGENTS.md` templates.
`hosts.md` and `models.env` are never overwritten.

The machine index (`~/.config/machina/README.md`) and the skill
copies under each CLI's skill dir are ours; install rewrites them.

`-home PATH` aims at a disposable tree. Use that for a dry
rehearsal, not `$HOME`.

## Pitfalls

- `go run` cannot install the `machina` binary (the temp
  executable goes away). `install bin` will say so. Links still
  work if `machina` is already on PATH; otherwise build when
  asked and re-run `install bin`.
- `MACHINA_MODEL_REPO` overrides where the model templates come
  from. Default is `~/src/model`, then a clone into cache.
- Do not run install against production paths on stargate without
  being asked. See `~/.config/model/hosts.md`.

## Verification

`machina status` shows `model`, `log`, `index`, and every work
dir as `present`. `~/.claude/skills/machina/SKILL.md` (and the
grok/codex/hermes copies) exist. `disk` prints a table.
