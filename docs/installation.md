# Yoink installation

Run the Yoink v0.2.0 command-line tool on Linux, macOS or Windows.

## Introduction

If you want to try Yoink in one folder, download the executable and
keep it beside the files you want to combine. If you already use Go
and want to run the command in several projects, [install with Go](#install-with-go).
If your application will call Yoink directly, [add the Go library](cookbook.md#compose-a-file-in-go)
and skip the command-line installation.

### Prerequisites

You need an internet connection to download Yoink and a folder where
you can save files. Use a new folder so extraction cannot overwrite
anything you want to keep. To follow the Go installation route, you
also need Go 1.24.4 or newer.

## Open a terminal

In your file manager, open the desktop and use **New Folder** to create
a working folder. Name it `yoink-demo` for the Quickstart. For a cookbook
example, give it a new name such as `yoink-poem`. If you already made the
folder, open it now.

A terminal is a window for typing commands. Its current folder determines
where the commands look for the files you name.

- **Windows**. In File Explorer, open your folder. Click the address bar,
  type `powershell` in place of the path and press Enter.
- **macOS**. Press Command-Space, type `Terminal` and press Return. Type
  `cd` followed by a space. Drag your folder from Finder into
  Terminal to insert its path, then press Return.
- **Linux**. Open your folder in your file manager. Right-click an empty
  area and choose **Open in Terminal**. If your file manager lacks that option,
  open Terminal from the application menu. Type `cd` followed by a space,
  drag the folder into Terminal and press Enter.

Type `pwd` and press Enter. The last part of the path should be the
folder you opened. If it differs, reopen the terminal using the steps
above. Run `ls` to list the files in that folder.

If you opened this page from an example, return to that example once
your terminal is ready. To install the executable, continue below.

If you already installed Yoink, try `yoink -h`. If you see `Usage:`,
choose **Installed** in the [Quickstart](learn.md#1-create-the-example)
or [cookbook](cookbook.md#find-an-example). If the shell cannot find
the command, continue below.

## Choose a download

Start with [a terminal open in your working folder](#open-a-terminal).
Find your system in the list. The processor determines which of the two
files for your system will run.

- **Linux**. Run `uname -m`. Choose **x86-64** for `x86_64` or **ARM64** for `aarch64` or `arm64`.
- **macOS**. Open the Apple menu and choose **About This Mac**. Choose **ARM64** for an Apple chip or **x86-64** for an Intel processor.
- **Windows**. Open **Settings**, then **System**, then **About**. Under **System type**, choose **x86-64** for an x64-based processor or **ARM64** for an ARM-based processor on 64-bit Windows.

If none matches, these downloads don't cover your system. Check the
[release files](https://github.com/tedla-brandsema/yoink/releases/tag/v0.2.0)
before going further.

Download the archive in your row. Move it from Downloads into the folder
you opened above. Keep the original filename and leave it compressed.
If your browser extracts it automatically, use **Save Link As** to save
the archive. Run `ls` in the terminal and look for the exact filename.

| System | GitHub download | Command to check the file |
| --- | --- | --- |
| Linux x86-64 | [yoink_0.2.0_linux_amd64.tar.gz](https://github.com/tedla-brandsema/yoink/releases/download/v0.2.0/yoink_0.2.0_linux_amd64.tar.gz) | `sha256sum yoink_0.2.0_linux_amd64.tar.gz` |
| Linux ARM64 | [yoink_0.2.0_linux_arm64.tar.gz](https://github.com/tedla-brandsema/yoink/releases/download/v0.2.0/yoink_0.2.0_linux_arm64.tar.gz) | `sha256sum yoink_0.2.0_linux_arm64.tar.gz` |
| macOS x86-64 | [yoink_0.2.0_darwin_amd64.tar.gz](https://github.com/tedla-brandsema/yoink/releases/download/v0.2.0/yoink_0.2.0_darwin_amd64.tar.gz) | `shasum -a 256 yoink_0.2.0_darwin_amd64.tar.gz` |
| macOS ARM64 | [yoink_0.2.0_darwin_arm64.tar.gz](https://github.com/tedla-brandsema/yoink/releases/download/v0.2.0/yoink_0.2.0_darwin_arm64.tar.gz) | `shasum -a 256 yoink_0.2.0_darwin_arm64.tar.gz` |
| Windows x86-64 | [yoink_0.2.0_windows_amd64.zip](https://github.com/tedla-brandsema/yoink/releases/download/v0.2.0/yoink_0.2.0_windows_amd64.zip) | `Get-FileHash -Algorithm SHA256 yoink_0.2.0_windows_amd64.zip` |
| Windows ARM64 | [yoink_0.2.0_windows_arm64.zip](https://github.com/tedla-brandsema/yoink/releases/download/v0.2.0/yoink_0.2.0_windows_arm64.zip) | `Get-FileHash -Algorithm SHA256 yoink_0.2.0_windows_arm64.zip` |

## Check and extract the archive

1. Run the command in your row. It prints a SHA-256 checksum, a fingerprint of the downloaded file. In PowerShell, look under `Hash`.
2. Open [SHA256SUMS](https://github.com/tedla-brandsema/yoink/releases/download/v0.2.0/SHA256SUMS) in a text editor. Find the line ending with your archive's filename. Compare all 64 characters of the hash, ignoring letter case. If they differ, stop. Download the file again and repeat the check before extracting anything.
3. Extract the executable for your system.
   - **Linux or macOS**. With only the one verified archive in the folder, run `tar -xzf yoink_0.2.0_*.tar.gz yoink`. The star matches the system and processor in the filename. The last word selects just the executable.
   - **Windows**. Right-click the ZIP file, choose **Extract All**, open the extracted folder and move `yoink.exe` into your working folder.
4. Run `ls` again. You should see the executable alongside the archive. Run the help command for your download.

| Download | Help command |
| --- | --- |
| Linux or macOS | `./yoink -h` |
| Windows PowerShell | `.\yoink.exe -h` |

Look for `Usage:`. The prefix tells the shell to use the executable in
this folder. When trying another example in a new folder, copy the
executable there too. If the command is missing, check `pwd` and `ls`
before trying again. The release builds are unsigned. If your system
blocks the executable, leave its protections in place and use the Go
option if available.

Return to [Create the example](learn.md#1-create-the-example) or
[choose a cookbook example](cookbook.md#find-an-example).

## Install with Go

Run `go version` in [your terminal](#open-a-terminal). You need
[Go](https://go.dev/dl/) 1.24.4 or newer. The first command below builds and installs
the executable. Run the second only after the first succeeds.

```sh
go install github.com/tedla-brandsema/yoink/cmd/yoink@v0.2.0
yoink -h
```

If `yoink -h` prints `Usage:`, use **Installed** in the
[Quickstart](learn.md#1-create-the-example) or [cookbook](cookbook.md#find-an-example).

If the install succeeded but your shell cannot find `yoink`, the
installation directory may be missing from `PATH`, the list of folders
the shell searches for commands.

1. Run `go env GOBIN`. If it prints a path, open that folder in your file manager.
   If it prints nothing, run `go env GOPATH` and open the `bin` folder inside the directory it prints.
2. Copy `yoink` or `yoink.exe` into your working folder.
3. Run `./yoink -h` on Linux or macOS, or `.\yoink.exe -h` in PowerShell.
   Look for `Usage:`. Use the download row in the examples because
   you are running a local copy.

To call Yoink from a Go program, [add the library to a module](cookbook.md#compose-a-file-in-go).
That example needs no separate command-line installation.
