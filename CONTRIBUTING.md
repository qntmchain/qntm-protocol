# Contributing to QNTM Protocol

Thank you for contributing to the first blockchain built on NIST-final post-quantum cryptography.

---

## Before You Start

Read the [Security Policy](SECURITY.md) before contributing to any cryptographic code.
If you believe you have found a security vulnerability, do not open a public issue.
Email security@qntmchain.ai directly.

---

## Ways to Contribute

- **Bug reports** — open a GitHub issue with reproduction steps and environment details
- **Security findings** — email security@qntmchain.ai (see SECURITY.md for the process)
- **Protocol improvements** — open an issue first to discuss before writing code
- **Documentation** — fixes and improvements are always welcome via PR
- **Testing** — additional test vectors, edge cases, and integration tests
- **Translations** — documentation translations for non-English speakers

---

## Developer Certificate of Origin (DCO)

This project uses the DCO instead of a CLA. By contributing, you certify that:

> By making a contribution to this project, I certify that:
>
> (a) The contribution was created in whole or in part by me and I have the right
>     to submit it under the open source license indicated in the file; or
>
> (b) The contribution is based upon previous work that, to the best of my knowledge,
>     is covered under an appropriate open source license and I have the right under
>     that license to submit that work with modifications, whether created in whole
>     or in part by me, under the same open source license; or
>
> (c) The contribution was provided directly to me by some other person who certified
>     (a), (b) or (c) and I have not modified it.
>
> (d) I understand and agree that this project and the contribution are public and
>     that a record of the contribution (including all personal information I submit
>     with it, including my sign-off) is maintained indefinitely and may be
>     redistributed consistent with this project or the open source license(s) involved.

Sign off every commit with `git commit -s`:

```
feat(wallet): add Falcon-512 key generation for Go SDK

- Generates Falcon-512 keypairs using oqs-go bindings
- Keys serialized in standard NIST format
- Test vectors from NIST FIPS 206 included

Signed-off-by: Your Name <your@email.com>
```

PRs containing commits without a `Signed-off-by` line will not be merged.

---

## Pull Request Process

1. **Open an issue first** for any change larger than a typo. Discuss before writing code.
   This prevents wasted effort on work that does not align with the protocol direction.

2. **Fork the repository** and create a branch named `type/short-description`:
   - `feat/ml-dsa-validator-keys`
   - `fix/falcon-signature-verification`
   - `docs/node-setup-guide`

3. **Write tests** for any new functionality. The test suite must pass before review.

4. **Sign your commits** (GPG) and include DCO sign-off (`git commit -s -S`).

5. **Open the PR** against the `main` branch with:
   - A clear description of what changes and why
   - Reference to the issue it addresses
   - Test results or evidence the change works

6. **Response times:**
   - Security issues (via email): 72 hours
   - Bug fixes and docs: 7 days
   - Protocol changes: 14 days (requires broader discussion)

---

## Cryptographic Contribution Rules

These apply to all code touching cryptographic primitives. No exceptions.

- Only NIST-final algorithms: FIPS 203 (ML-KEM), FIPS 204 (ML-DSA), FIPS 205 (SLH-DSA), FIPS 206 (FN-DSA)
- No pre-standard or experimental algorithms, regardless of perceived security
- All implementations must pass NIST-published test vectors
- Timing-sensitive code must include a note on constant-time properties
- No cryptographic code that calls `math/rand` — only `crypto/rand`
- Dependencies adding cryptographic primitives require a maintainer review of the dependency's source

---

## Code Standards

### Go
- `go vet ./...` must pass with zero warnings
- `staticcheck ./...` must pass with zero warnings
- `go test -race ./...` must pass
- No use of `unsafe` without explicit justification in the PR description
- Error handling: every error checked, no `_` discards on error returns from crypto operations

### TypeScript
- `tsc --strict --noEmit` must pass
- No `any` types
- No `@ts-ignore` without an explanation comment

### All languages
- No debug output (`fmt.Println`, `console.log`, `print`) in production paths
- No hardcoded values that should be configuration
- Files under 300 lines — split at logical boundaries when exceeded

---

## Commit Message Format

See `CLAUDE.md` for the full conventional commit standard required by this project.
The short version: present tense, under 72 characters, no vague descriptions.

---

## License

By contributing, you agree that your contributions will be licensed under:

- **Apache 2.0** for protocol node, consensus, crypto library wrappers, and wallet SDKs
- **MIT** for smart contract templates and developer tools

See [LICENSE](LICENSE) and [LICENSE-MIT](LICENSE-MIT).
