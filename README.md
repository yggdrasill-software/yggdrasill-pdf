# Yggdrasill PDF

A simple, completely free PDF tool for Windows.
No ads, no sign-in, no subscription, no trial and no watermarks.
Everything happens on your own PC. Nothing is uploaded to the internet.

One file, no installation: `YggdrasillPDF.exe`.

<p align="center">
  <img src="screenshots/main-light.png" width="49%" alt="Yggdrasill PDF main window, light mode">
  <img src="screenshots/main-dark.png" width="49%" alt="Yggdrasill PDF main window, dark mode">
</p>
<p align="center">
  <img src="screenshots/reader-light.png" width="49%" alt="Yggdrasill PDF reader with table of contents, light mode">
  <img src="screenshots/reader-dark.png" width="49%" alt="Yggdrasill PDF reader with bookmarks, dark mode">
</p>
<p align="center">
  <img src="screenshots/reader-search.png" width="70%" alt="Searching the text in the Yggdrasill PDF reader, matches highlighted in yellow">
</p>

## Features

- **Merge** PDFs (and images) into one PDF, in the order you choose
- **Images to PDF**: JPG and PNG to PDF, one image per A4 page, phone photos turned the right way
- **Compress** PDFs by shrinking large images (text stays as it is)
- **Split** a PDF into one file per page
- **Extract**, **delete** or **rotate** pages (for example `1-3, 5, 8-`)
- **Built-in PDF reader** with zoom and page browsing (can be set as your PDF viewer in Windows)
  - side panel with the **chapters** (from the PDF's table of contents, or found in the text when the PDF has none) and **page thumbnails**
  - **go to page** by typing the page number
  - **search the text** (Ctrl+F): jump between matches, highlighted in yellow
  - **bookmarks**, and every PDF opens where you left off
  - **print** with Windows' normal print window, and **share** (Windows' share window for email, Teams and more, or copy the file)
  - your own **PDF libraries** (for example Accounts, Books, Work) to find your PDFs again quickly
- **Zip file**: compress a PDF and pack it to zip with the sister program [Yggdrasill Zip](https://github.com/yggdrasill-software/yggdrasill-zip)
- **Share** a file straight from the main window: Windows' share window (email, Teams and more), copy the file, or show it in Explorer
- Drag and drop files, folders or images straight into the window
- The original file is never changed
- A welcome window the first time: language, dark mode, make it your default PDF program, Start menu and desktop shortcuts
- **What's new** shows the whole change log, and you can **go back to an earlier version** from the update window if a new one causes problems
- 18 languages and light/dark mode

## Download

Get the latest version here:
**[Download Yggdrasill PDF](https://github.com/yggdrasill-software/yggdrasill-pdf/releases/latest)**

Download the file **`YggdrasillPDF.exe`** under *Assets*.

## How to run

1. Save `YggdrasillPDF.exe` anywhere you like (for example your Desktop or Documents folder).
2. Double-click it. There is nothing to install.

The program is not digitally signed, so Windows SmartScreen may say
"Windows protected your PC". Click **More info**, then **Run anyway**. This only happens the first time.

## Languages and appearance

English, Norwegian, Swedish, Danish, Finnish, German, French, Spanish, Portuguese (Brazil),
Italian, Dutch, Polish, Ukrainian, Chinese (Simplified), Turkish, Russian, Japanese and Korean.
The program starts in English. Pick your language from the list at the top of the window
(each language has its own flag). Switch between light and dark mode with one click.
Your choices are remembered.

## Updates

Click **⟳ Check for updates** at the bottom right. If there is a new version, you see what is new
and can update with one click. The program replaces itself safely and restarts.
The welcome window recommends checking automatically at startup (you can turn it off). The check only asks GitHub whether there is a new version; nothing is downloaded until you press the button, and without internet it is simply skipped.
If a new version causes problems, **Go back to an earlier version…** in the update window installs an earlier release (checked with SHA-256).

## Feedback

Questions, bugs or wishes? Click **✉ Feedback** in the program, write your message and click
**Send**. No email program needed. You can also write to yggdrasillsoftware@gmail.com.

## Privacy

Yggdrasill PDF collects nothing about you: no account, no ads, no tracking and no statistics. This is also explained in the About window.
It only goes online in these cases:

- when you click **Send** in the feedback window (your message, plus program version,
  Windows version and language, shown before you send), and
- when it checks for updates (at startup if you keep that on, or when you click the button). It only asks GitHub whether a new version exists, and sends nothing about you.

No files or PDFs ever leave your PC.

Technical info about the PC is only included in feedback if you tick the box for it (you can see exactly what is sent first).
If the program crashes, an error report is saved on your PC only, and you are asked next time whether to send it.

## Known issues and limitations

We prefer to be open about what the program can't do (yet):

- **Windows SmartScreen warning.** The program is not digitally signed, so Windows may say
  "Windows protected your PC" the first time. Click **More info → Run anyway**.
  We are looking into code signing, which would remove the warning.
- **The reader can't fill in forms.** It uses the PDF engine built into Windows, which doesn't support this.
- **Scanned pages can't be searched.** Text search only finds real text; a scanned page is just a picture.
- **No print preview.** Windows' classic print window doesn't offer one for desktop programs.
  Pages are printed as they look in the reader.
- **Only JPG and PNG** can be turned into PDF.

Found a bug? Use **✉ Feedback** in the program or open an issue here. Small fixes are released as
patches (for example 1.9.1), and you can update from inside the program.

- **Very large password-protected PDFs** (hundreds of MB) need a lot of memory in the tools (merge, split …), because they are decrypted in memory, never on disk. The reader opens them without that.

## Plans

Yggdrasill PDF is made by one independent developer, so we keep the plans modest and don't promise
dates. Things we are considering:

- Fixing bugs reported by users (always first).
- More image formats (such as HEIC from iPhone).
- Code signing, so Windows stops warning.
- Possibly EPUB books in the reader.

What actually gets done depends on feedback and on what can be done well while keeping the program
small, simple and private.

## Source code and license

The source code is in the [`source`](source) folder. It is written in Go and talks directly to
the Windows API (no GUI libraries). PDF work is done with [pdfcpu](https://github.com/pdfcpu/pdfcpu)
(Apache 2.0), and pages in the reader are drawn by the PDF engine built into Windows.

To build it yourself, install [Go](https://go.dev/dl/) 1.27 or newer and run this in the `source` folder:

```
go test .
go build -trimpath -ldflags "-H windowsgui -s -w" -o YggdrasillPDF.exe .
```

Yggdrasill PDF is released under the [MIT License](LICENSE).

## Sister program

**[Yggdrasill Zip](https://github.com/yggdrasill-software/yggdrasill-zip)**: zip and unzip files,
including 7z, rar and tar, with passwords and splitting into parts. Works together with Yggdrasill PDF.

## About

Yggdrasill is a small family of simple programs for Windows. No ads, no sign-in, no subscription
and no watermarks. Everything happens on your own PC.

The name comes from Yggdrasill, the world tree in Norse mythology, which stretches its branches over
the whole earth and gives life and health. The Bible has a similar picture: the tree of life, with
leaves "for the healing of the nations", and the tree where the birds of the air make their nests.
That is how I want these programs to be: something useful that everyone can use.

Today a lot of software is about subscriptions, ads and collecting data. I want to offer a cleaner
and less greedy alternative to the tools most people use every day. Most Yggdrasill programs are
free. If a program is ever going to cost something, it will be very affordable: you pay once and
own the program forever, with all updates.

Made by Yggdrasill Software, Norway (independent developer), with help from AI (Claude).
