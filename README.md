# GoGet-ChildItem

Linux clone of Powershell Get-ChildItem commandlet.

## Design

It is designed to work on Linux, and produce similar output as Get-ChildItem.
Because Windows and Linux are not entirely compatible, it supports only those
features that can be supported by linux. With few extra things like some of the
Attributes, that exists and can be derived from item stats. For example,
"Hidden" attribute can be supported because on Unix it means that item name
starts from dot.

## Requirements

- Linux operating system
- x86 architecture

> **Why no Windows?**
>
> Because Windows already has the original Get-ChildItem in the Powershell.
> Its implementation is far superior the this one, mostly because it uses
> native system libraries, and has entire Powershell ecosystem that backs it up.
> Therefore I do not see absolutely a reason why anyone on Windows would like
> to use the clone that does not support Powershell features and not the
> original Get-ChildItem.

### Option 1: Using Go

Requires Go 1.22 or newer.

```bash
go install github.com/ajwalkiewicz/ggci/cmd/ggci@latest
```

Make sure your Go binary directory is in your PATH:

```bash
export PATH="$PATH:$(go env GOPATH)/bin"
```

Verify:
```bash
ggci -Version
```

### Option 2: Download binary

Download the latest binary from the Releases page:

https://github.com/ajwalkiewicz/ggci/releases/latest/

Or by using command line.
```bash
curl -L -o ggci https://github.com/OWNER/REPO/releases/latest/download/ggci-linux-amd64
chmod +x ggci
sudo mv ggci /usr/local/bin/
```

Verify:
```bash
ggci -Version
```

## Usage

TODO: Write example of usages

## Legacy

### Modes

Legacy Mode emulates selected Windows Mode flags on Linux.
The System flag is currently not mapped because Linux has no direct equivalent.

- d = directory
- a = not directory
- r = no write bits for owner/group/others
- h = basename starts with "."
- s = unsupported, always false
- l = symlink

### Path

There is incompatibility almost impossible to overcome on Linux. Namely, a PowerShell user can use commas `','` as the separator between paths. The problem is that on Linux a comma is a valid character in the file name.
Powershell user can use commas `','` as the separator between paths. The
problem is that on Linux comma is a valid character in the file name.

To work around that, wrap a comma-containing path in quotes inside the `-Path`
value. The outer double quotes below are processed by the shell. The inner
single quotes are passed to `ggci`, where they mark the comma as part of the
file name.

For example:

```bash
ggci -Path "/bin,',test'"
```

For a single comma-containing path, positional syntax is simpler:

```bash
ggci ',test'
```

## Architecture

TODO: Show simple schemes of architecture
