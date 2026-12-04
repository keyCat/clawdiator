# Changelog

This file lists the changes of each version of clawdiator. The newest version is first.
The text of each version is also on its release page on GitHub: https://github.com/keyCat/clawdiator/releases

## v0.3.2 - 2026-12-04

### Fixed

- On macOS, the notice agent groups messages from the same state update into one banner and waits at least three seconds before sending another. If `osascript` stalls, the agent stops it after five seconds and continues checking for changes.
- When one country check restores access and ends a temporary block, the agent now announces the available providers once.

## v0.3.1 - 2026-11-27

### Fixed

- The macOS and Linux firewalls now include Anthropic’s inbound IPv4 range `153.61.224.0/22` when a block is active.

## v0.3.0 - 2026-11-27

### Changed

- The tray icon is now a cat paw. The green paw shows its claws when access is open. All other states use the same paw with its claws retracted. A white exclamation mark indicates that the service is down, and a blue dot marks an available update.

### Fixed

- The removal of the block gives the exact original hosts file also when the file ends with a lone carriage return. Before, the removal deleted this character. A fuzz test found this error.

## v0.2.1 - 2026-11-04

To install this version from v0.2.0, select "Install v0.2.1…" in the tray menu, or run `sudo clawdiator update`.
The consent text did not change, so the installation does not ask for the consent again.

### Added

- The install with 1 command on macOS and Linux: `curl -fsSL https://github.com/keyCat/clawdiator/releases/latest/download/install.sh | sh`.
  The script finds the correct archive, compares its checksum with `SHA256SUMS` and runs `sudo clawdiator install`. Read the section "Install" of the README.

### Fixed

- `clawdiator status` at once after `pause` or `resume` sometimes showed the old state. Now the service saves the state before it answers a command.

## v0.2.0 - 2026-10-31

To install this version from v0.1.2, select "Install v0.2.0…" in the tray menu, or run `sudo clawdiator update`.
The consent text did not change, so the installation does not ask for the consent again.
The installed version runs the download of an update. So the update from v0.1.2 to this version still shows no progress.
The progress, the log of the steps, the new limit of the download and the fix of the Terminal windows work from the next update.
On Linux, do the steps of the section "Linux" of the README.

### Added

- Linux with systemd, on amd64 and arm64. It has the service, the notices over D-Bus, the tray icon, the menu and the updates.
  The firewall rules for Anthropic are in the table `inet clawdiator` of nftables. They also cover the containers and the virtual machines that use NAT.
  The Linux version is tested only in a virtual machine without a desktop. Read the section "Linux" of the README.
- `sudo clawdiator update` shows each step. During the download, a line shows the size, the speed and the time to the end.
- `sudo clawdiator update` writes its steps with the time to `update.log`, the same file as the automatic update.
- `install` tells about the start of the service, because the start can wait some seconds for the end of the old service.

### Changed

- A download of a new version stops only if no data comes for 60 seconds. A slow download continues for up to 30 minutes.
  Before, the check and the download together had a limit of 5 minutes, so a slow connection could stop the update.

### Fixed

- "Install vX…" and "Settings…" of the tray menu opened 2 Terminal windows when Terminal was closed. Now they open 1 window.

## v0.1.2 - 2026-10-31

To install this version from v0.1.1, select "Install v0.1.2…" in the tray menu, or run `sudo clawdiator update`.
The consent text did not change, so the installation does not ask for the consent again.

### Added

- The menu: run `clawdiator` without a command in a terminal. It has the items "Configuration", "Notices", "Pause…" or "Resume", "Uninstall" and "Exit".
  The configuration screen shows the country and the result for the values on the screen.
- The item "Settings…" of the tray menu opens the menu in Terminal.
- The option `install --auto-update on|off`.

### Changed

- With `install --yes`, the tool shows the consent text without the question.

## v0.1.1 - 2026-10-29

Before you install this version, read these 2 notes:

- v0.1.0 has no update command. To install v0.1.1, do the steps of the section "Install" in the README again. The settings stay.
- The consent text has a new item about the check for a new version. So the installation shows the consent text again. Type `yes` to agree.

### Fixed

- After a VPN started again, the checks still used old connections without the VPN, so the block stayed.
  Now each request to a location service opens a new connection.

### Added

- The service checks GitHub for a new version every 6 hours. It does not install a new version without your permission.
- When a new version is available, the tray icon shows a blue dot. A notice comes at once, at each login and every 24 hours.
- The tray menu has 3 new items:
  - "Install vX…" opens Terminal with `sudo clawdiator update`.
  - "Open the website…" opens https://ilya.zone/clawdiator/.
  - "Check for updates" asks the service to check now.
- The command `sudo clawdiator update` installs the newest version. The command `clawdiator update --check` asks the service to check now.
- Automatic updates are off by default. To turn them on, select "Install updates automatically" in the tray menu.
  The service never installs a version with a new consent text automatically.
- The tray menu shows the version. The logs `clawdiator.log` and `agent.log` show the version at each start.

### Changed

- The checks are faster:
  - During a pre-block, each request of a check has a time limit of 1.5 seconds, not 3 seconds. The probe has the same limit.
  - During a pre-block, a failed check gives new checks after 1, 2 and 5 seconds. Then the checks come every 10 seconds.
  - After about 3 minutes of failed checks during a pre-block, the checks come every 5 minutes.
  - Without a pre-block, a failed check gives a new check after 10 seconds, not 30 seconds.
  - The service accepts 1 command `clawdiator check` in 5 seconds, not in 30 seconds.
- The tray menu has the submenu "Log" with "Show the log" and "Show the verbose log".

### Removed

- The item "Open settings…" of the tray menu.

## v0.1.0 - 2026-10-20

The first release for macOS 12 Monterey and later.

### Added

- A service that finds the country of the public IP address. It asks Cloudflare, ipwho.is and geojs.io. It also reads a local database of DB-IP.
- A block of Anthropic and OpenAI in an unsupported country. The block uses the hosts file, and the firewall rules of pf for Anthropic.
- A pre-block at the start, at each change of the network and before each sleep.
- Notices about each block and each unblock, and an icon in the menu bar.
- The commands `install`, `uninstall`, `status`, `check`, `pause`, `resume`, `hosts` and `version`.
