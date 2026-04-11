module github.com/qntmchain/qntm-protocol/crypto

go 1.22

require github.com/open-quantum-safe/liboqs-go v0.0.0-20240612133027-e78f0e9e40e8

// liboqs-go wraps the liboqs C library via CGO.
// Build requirement: liboqs must be installed on the host.
//   Linux (CI): apt-get install liboqs-dev
//   macOS:      brew install liboqs
//   Windows:    build liboqs from source (cmake), set CGO_CFLAGS/CGO_LDFLAGS
//
// Pin policy: liboqs-go does not publish tagged releases. The commit SHA above
// was manually reviewed against the upstream changelog before pinning. Verify
// any SHA change with: git log <old>..<new> -- in the liboqs-go repo.
