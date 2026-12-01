# Security

## Reporting a vulnerability

Report it privately through GitHub's
[private vulnerability reporting](https://github.com/omacom/omarchy-boot-secure/security/advisories/new),
not in a public issue. Fixes ship as a new release.

## Trust model

`omarchy-boot-secure` verifies both the DER and PEM Omarchy Secure Boot Root
CA files against its pinned SHA-256 fingerprint before reading or writing
UEFI Secure Boot state. It never accepts an unpinned Root CA unless
`OMARCHY_BOOT_CA_SHA256` is explicitly set for lab testing.

Before enrolling keys, it stages and verifies signed `systemd-boot` Type 1
entries, backs up existing Secure Boot efivars with sequential reads, and
refuses to overwrite an existing `/etc/initcpio/post/sbctl` hook that lacks
the managed marker.

## Releases

Every release is built reproducibly by this repository's release workflow on
GitHub's hosted runners, with build provenance and SBOM attestations and a
keyless cosign signature over `checksums.txt`.
