---
title: Updates
description: Check for new versions of Locus and choose how they are installed.
group: App
order: 12
---

Locus checks for a new version once a day and tells you when there is one. Nothing is installed until you agree, unless you turn on automatic installation.

## Update now

1. Open **Settings → About** and choose **Check for updates**.
2. If there is a new version, read its release notes and choose **Download and install**.
3. Choose **Restart to update**. If you do not, the update is installed when you quit Locus.

**Release history** opens the list of all versions.

## Choose what happens automatically

| Setting in **Settings → About** | Default | What it does |
| --- | --- | --- |
| **Check for updates automatically** | On | Checks once a day and tells you about a new version |
| **Download and install updates automatically** | Off | Installs new versions without asking; they run the next time you open Locus |

## How your copy updates

| Copy | Update |
| --- | --- |
| macOS app or Windows setup | Locus installs it |
| AppImage in a folder you can write to | Locus replaces the file |
| `.deb` or `.pkg.tar.gz` from GitHub Releases | Locus installs the new package after you enter an administrator password |
| Package from another source | Use the package manager that installed it |

If Locus cannot replace your copy, **Details** opens the download page instead.

:::caution[Updating from 0.2026.1 on Linux]
Version 0.2026.1 cannot update itself on Linux. [Install the new version](installing.md#linux) by hand once; later updates work as described here.
:::
