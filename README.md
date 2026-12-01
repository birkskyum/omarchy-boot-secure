# omarchy-boot-secure

Opt-in Secure Boot setup, teardown, and posture verification for Omarchy on x86_64.

## Usage

```sh
omarchy-boot-secure --check
sudo omarchy-boot-secure enable [--yes]
sudo omarchy-boot-secure disable [--yes] [--force]
sudo omarchy-boot-secure status
omarchy-boot-secure --version
```

- `--check` validates firmware, hardware, CA fingerprint, signed boot artifacts, and DKMS status without changing the system.
- `enable` stages signed systemd-boot Type 1 entries, backs up UEFI Secure Boot variables, enrolls the Omarchy Secure Boot Root CA, untracks Omarchy binaries from `sbctl`, guards `/etc/initcpio/post/sbctl`, and activates Secure Boot entries.
- `disable` verifies Secure Boot is turned off in firmware (unless `--force` is given), restores standard boot entries, and removes the managed `sbctl` initcpio hook.
- `status` checks 14 live firmware, kernel, and ESP conditions and exits 0 only when all pass.

## Requirements

- x86_64 UEFI machine running `systemd-boot` (`phase=active`)
- TPM 2.0 and hardware IOMMU (Intel VT-d or AMD-Vi)
- `sbctl`, `sbverify` (`sbsigntools`), `efibootmgr`, and `omarchy-boot-sync`
- Omarchy Secure Boot Root CA at `/usr/share/omarchy/default/boot/omarchy-secure-boot-ca.{der,pem}`

## Build and test

Standard library only; no external Go dependencies.

```sh
go test -race -shuffle=on ./...
go build -ldflags "-X main.version=0.1.0" -o omarchy-boot-secure .
```

## License

MIT. See [LICENSE](LICENSE).
