# Model

machina installs the [model](https://github.com/krisyotam/model)
standard. It does not replace it and it does not copy the templates
into this repo.

model is how every agent CLI on a machine shares the same facts:
hosts, how to invoke the other CLIs, a slug index, a private env file,
and a session log. The contract is one line in each agent's instruction
file. The rest is Markdown in `$XDG_CONFIG_HOME/model/`.

## What install does

1. Find a checkout of `github.com/krisyotam/model`.
   - `$MACHINA_MODEL_REPO` if set
   - `$HOME/src/model` if that directory looks like the repo
   - otherwise clone into `$XDG_CACHE_HOME/machina/model`
2. Create `$XDG_CONFIG_HOME/model/` and `$XDG_STATE_HOME/model/`.
3. Copy from `template/` any file that is not already there.
   `models.env.example` becomes `models.env` at mode `0600`.
4. Copy `template/log.csv` into state if `log.csv` is missing.
5. Append the model one-liner to each agent instruction file that
   does not already mention the config path:

   ```
   Shared primitives (hosts/SSH, subagent CLIs, models.env) live in `~/.config/model/`. Read `~/.config/model/README.md` on launch and append a row to `~/.local/state/model/log.csv` when the session ends.
   ```

The paths in that line are the resolved ones (`~/.config/model` or
whatever `$XDG_CONFIG_HOME` expanded to). Agents do not expand
`$XDG_*` themselves.

## What install will not do

- Overwrite `hosts.md` or `models.env`. Those are local facts and
  secrets.
- Overwrite any other model file that already exists.
- Fill in `hosts.md` or `models.env`. A human does that.
- Commit `models.env` anywhere.

The cold-cache clone requires Git 2.56.1 or newer with a TLS 1.3-capable
libcurl/backend. The child process requires TLS 1.3, enables certificate
and hostname verification even when URL-scoped configuration disables
it, and permits only HTTPS after URL rewrites and redirects. It removes
`GIT_SSL_NO_VERIFY` and replaces `GIT_SSL_VERSION` and
`GIT_ALLOW_PROTOCOL` only for that child. CA paths, client certificates,
credential helpers and proxy selection retain their existing semantics.
Unsupported clients fail with an upgrade error; there is no weaker retry.
Local checkouts, cached templates and dry runs retain their existing behavior.

This is protocol hardening, not a complete PQ migration. Git 2.56.1 has
no native groups option: its OpenSSL transport cannot call libcurl's
`CURLOPT_SSL_EC_CURVES`. OpenSSL supports `X25519MLKEM768`, but replacing
`OPENSSL_CONF` would need to preserve arbitrary provider/engine and
client-key initialization. No safe generic overlay is qualified here.
GnuTLS priorities can require only `GROUP-X25519-MLKEM768` via recent
libcurl's cipher-list API, but the inspected Git/libcurl build exposes
only OpenSSL. Switching backends also requires qualifying existing
client-key/provider and trust-store behavior. No backend, system crypto
policy, or credentials are changed by this proposal.

Kris and the Git/libcurl runtime maintainers must qualify a scoped
OpenSSL integration or a compatible GnuTLS runtime, then verify the
actual Git exchange and rejection of a classical-only peer. Until then,
the clone may negotiate classical KEX, exposing captured traffic to
future decryption. Reviewed provenance of existing local templates and
negotiated-group monitoring on future approved transfers are proposed
containment and detection, not implemented mitigations. Revisit on a
native Git groups API or a qualified runtime integration.

GitHub owns the server certificate and its issuing CA; the client trust
store belongs to Kris. A credential-free direct probe on 2026-12-06
observed TLS 1.3 with standalone X25519, and the hybrid-only probe failed.
The served chain identified Sectigo, with P-256 leaf/intermediate keys
and a P-384 cross-signed root. This is one observed edge, not every
Git path or the local trust-anchor inventory. Hybrid KEX would not make
certificate signatures PQ. Plan provider reissuance using
ML-DSA/SLH-DSA when interoperable, or RSA-3072+/P-384 as an interim
classical choice. Inventory any externally signed releases before
planning re-signing. No certificate, root or signing operation is run.
The plaintext `models.env` contract and mode `0600` are unchanged;
Kris must separately verify disk, backup and secret-manager encryption
before adding long-lived secrets and on storage/provider changes.

Sources: [Git configuration](https://git-scm.com/docs/git-config),
[Git 2.56.1 HTTP implementation](https://raw.githubusercontent.com/git/git/v2.56.1/http.c),
[Git build requirements](https://raw.githubusercontent.com/git/git/v2.56.1/INSTALL),
[libcurl TLS version policy](https://curl.se/libcurl/c/CURLOPT_SSLVERSION.html),
[libcurl groups API](https://curl.se/libcurl/c/CURLOPT_SSL_EC_CURVES.html),
[OpenSSL configuration](https://docs.openssl.org/3.5/man5/config/),
[libcurl GnuTLS priorities](https://curl.se/docs/ssl-ciphers.html#ciphers-the-gnutls-way).

If the clone fails, `machina install model` prints the git URL and
stops. The rest of `machina install` can still run (`dirs`, `bin`).

## After install

Fill `$XDG_CONFIG_HOME/model/hosts.md` and `models.env`. The templates
in the model repo show the shape. Real values come from Infisical or
`pass`, never from this repo.

The session log is `$XDG_STATE_HOME/model/log.csv`. Every agent
appends one row when a session ends. That rule is model's, not
machina's; the one-liner is how the agent finds it.
