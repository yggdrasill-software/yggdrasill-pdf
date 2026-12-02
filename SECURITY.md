# Security

## Reporting a problem

If you find a security problem in Yggdrasill PDF, please tell us privately first:

- **Preferred:** use GitHub's private reporting:
  [Report a vulnerability](https://github.com/yggdrasill-software/yggdrasill-pdf/security/advisories/new)
- Or email **yggdrasillsoftware@gmail.com** with "Security" in the subject.

Please include the version (shown in the About window), what happens, and if possible a file
or steps that show it. Don't post the details publicly before a fix is out.

We are one independent developer, so we can't promise a time, but security problems are fixed
before anything else, released as a patch and mentioned in the release notes.

## Supported versions

Only the latest release gets fixes. The program can update itself from **⟳ Check for updates**.

## What the program does to keep you safe

- **Everything stays on your PC.** PDFs are never uploaded. The program only goes online when you
  send feedback, or to ask GitHub whether there is a new version.
- **Safe updates.** Updates are only downloaded over HTTPS from this repository's releases, and the
  file is checked against the SHA-256 that GitHub publishes for it before it is used.
- **Damaged or hostile files** give an error message instead of a crash or a hang, and very large
  images are refused instead of using up all memory.
- **Passwords** for PDFs are kept in memory only, unless you tick "Remember the password". Then they
  are encrypted by Windows (DPAPI) for your user account. A PDF you protect gets AES-256 encryption
  in the modern PDF 2.0 variant.
- **Windows system files** are only loaded from the Windows system folder, never from the
  program's own folder.
- **Reproducible build.** The published `YggdrasillPDF.exe` can be rebuilt bit for bit from the
  source code (see the README), so anyone can check that it matches.

## Verify a download

In PowerShell, in the folder where you saved the file:

```
certutil -hashfile YggdrasillPDF.exe SHA256
```

The result must be the same as the SHA-256 in the release notes for that version.
