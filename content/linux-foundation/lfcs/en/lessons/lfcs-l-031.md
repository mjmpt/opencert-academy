---
id: lfcs-l-031
exam: lfcs
objective_ids:
- lfcs-users-and-groups-2
lang: en
title: Predicting and controlling a user's shell environment
summary: Trace login and interactive startup files, then apply environment settings at the layer that owns them.
origin: ai-draft
sources:
- url: https://manpages.ubuntu.com/manpages/noble/man1/bash.1.html#invocation
  title: "Ubuntu 24.04 LTS Bash invocation manual"
  checked: '2026-12-23'
  expect:
  - "the first one that exists and is readable"
  - "if that file exists"
- url: https://man7.org/linux/man-pages/man1/bash.1.html#INVOCATION
  title: "GNU Bash noninteractive startup"
  checked: '2026-12-23'
  expect:
  - "looks for the variable BASH_ENV"
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: No version identifier published on the current official pages checked
---

:::brief A maintenance shell cannot find OPS_BIN
A regional support team reports that `OPS_BIN` is available after a console login but missing in commands run from a scheduled maintenance shell. The workstation image uses Bash, while a few service accounts use `/bin/sh`. The administrator needs to identify the shell startup path and place each setting where its intended sessions will read it.
:::

## Login startup, environment inheritance and exports

### Environment and profiles

An environment is the collection of name and value pairs a process receives when it starts. A shell inherits its initial environment from its parent, may add shell variables, and passes only exported variables to child processes. For example, `OPS_BIN=/opt/ops/bin` creates a shell variable, while `export OPS_BIN` makes it part of the environment for commands launched by that shell. A setting in a profile does not automatically alter already-running processes. A user must start a new shell or explicitly source the file for the change to enter that shell.

“Profile” is often used informally for shell startup files. It is important to distinguish a login profile from an interactive shell resource file. On Bash, an interactive login shell reads `/etc/profile` and then the first readable user file it finds among `~/.bash_profile`, `~/.bash_login`, and `~/.profile`. It does not read all three user files. An interactive non-login Bash shell reads `~/.bashrc`. A terminal emulator often starts a non-login interactive shell, while an SSH session commonly starts a login shell. Actual configuration can vary, so inspect the invocation and files instead of assuming a terminal’s behavior.

### System-wide and user-specific configuration

System administrators can place broadly applicable login settings in `/etc/profile` or in distribution-provided profile fragments, where supported. User-specific login settings belong in the user’s selected login profile. Aliases, interactive prompts, completion setup, and shell functions normally belong in `~/.bashrc`, because they have no useful effect in many non-interactive commands. A login profile can source `.bashrc` so the interactive setup is also available in login shells. That relationship is a convention, not a guarantee: a custom `~/.bash_profile` can omit it.

Environment variables needed by a graphical desktop session, a service manager, cron, or a program launched through another shell may not come from Bash files at all. For example, a systemd system service receives its environment from its unit and manager configuration, not from a human operator’s `.bashrc`. Cron jobs typically run with a restricted environment. Put a setting at the layer that launches the process, and avoid using interactive startup files as a general configuration database.

### Login shell identity and safe checks

The account’s configured login shell is recorded in the account database, commonly visible through `getent passwd username`. A shell can also be started in login or non-login mode independently of the account’s default. Bash identifies a login invocation by a leading hyphen in its invocation name or the `--login` option. Test behavior with a new session and inspect the process environment with `env` or `printenv`; do not infer success merely because a value appears in the source file.

`/etc/profile` and user startup files execute commands. An accidental syntax error can break logins, and an unsafe `PATH` entry can cause a privileged script to run the wrong executable. Keep system-wide changes narrow, preserve existing values, and use absolute paths for administrative commands. A user’s home directory and startup file permissions also matter: another account should not be able to modify a file that a privileged process later sources.

### Shell differences

Bash startup rules are not universal shell rules. A user whose login shell is `dash`, `ksh`, or another implementation may read different files. When Bash is invoked as `sh`, it changes its startup behavior to resemble historical and POSIX shell behavior. Non-interactive Bash scripts use `BASH_ENV` when it is set; they do not automatically read `~/.bashrc`. Scripts should set required variables explicitly or receive them from a known caller rather than relying on a human profile.

| Need | Typical Bash location | Scope and caveat |
|---|---|---|
| Login environment variable | `~/.bash_profile` or selected login file | Login shells; only the first readable user login file is read |
| Interactive prompt or alias | `~/.bashrc` | Interactive non-login shells; login profile may source it |
| System-wide login defaults | `/etc/profile` or supported fragments | Applies to login shells, subject to distribution conventions |
| Service environment | Unit `Environment=` or an environment file | Applies to that service, independent of an administrator's shell |
| Script requirement | Script assignment or caller environment | Explicit and repeatable; avoids profile assumptions |

## Reproduce the two launch environments

The support team confirms that the interactive terminal runs Bash. The administrator checks the account and tests both shell modes as the affected user:

```bash
getent passwd helpdesk
bash --login -c 'printf "%s\\n" "${OPS_BIN-unset}"'
bash -c 'printf "%s\\n" "${OPS_BIN-unset}"'
```

The first command reports the configured shell and home directory. The two Bash invocations are non-interactive, so they are not a complete simulation of every interactive startup path. For a direct interactive test, open a fresh terminal or SSH session, then run `printf '%s\n' "$OPS_BIN"` and `env | grep '^OPS_BIN='`. If a login profile exports the value but a terminal does not show it, inspect whether the terminal starts a login shell and whether the selected login file sources `.bashrc`.

The user wants the setting for Bash login sessions and interactive terminals. A minimal login profile can set the shared value and source the interactive file:

```bash
# ~/.bash_profile
export OPS_BIN="/opt/ops/bin"
export PATH="$OPS_BIN:$PATH"
if [ -r "$HOME/.bashrc" ]; then
    . "$HOME/.bashrc"
fi
```

This example deliberately keeps `OPS_BIN` as a named variable while also placing the directory on `PATH`. If the team only wants the variable and not command lookup changes, remove the `PATH` assignment. Avoid appending the same path repeatedly from both files. The `.bashrc` can contain prompt and alias configuration and should avoid printing output during non-interactive use.

For a service, put the setting in that service’s configuration instead. An administrator can create a systemd drop-in with `systemctl edit report-worker.service`, add an `[Service]` section and `Environment=OPS_BIN=/opt/ops/bin`, then run `systemctl daemon-reload` and restart the service in an approved window. Verify the service’s effective properties with `systemctl show report-worker.service --property=Environment`. A shell profile edit alone will not change the service manager’s environment.

When a value appears in one session but not another, compare the process type, shell, login status, parent process, and environment. Check whether a setting is exported, whether a later file overwrites it, and whether the session was started after the edit. For a scheduled task, inspect its own configuration and command rather than adding interactive setup to every user profile. This narrows the fix to the component that owns the environment.

The GNU Bash manual documents how a noninteractive shell looks for `BASH_ENV` in its inherited environment and can read the identified file. The diagnostic below removes the inherited `OPS_BIN` and `BASH_ENV` for one command, keeping the rest of the environment. Compare that baseline with the scheduled job's approved invocation. Do not copy interactive login setup into a job simply to make the two environments look similar. Put the required variable in the job's controlled configuration or wrapper.

```console
$ env -u OPS_BIN -u BASH_ENV bash -c 'printf "%s\n" "${OPS_BIN-unset}"'
unset
```

## Files that apply to other shell modes

- **Editing `.bash_profile` and expecting every terminal to read it.** Many terminal emulators start interactive non-login shells, which read `.bashrc`. Check the shell mode and connect the files intentionally if needed.
- **Assuming all three Bash login files are cumulative.** Bash uses the first readable file in the documented order. Consolidate or deliberately source settings rather than scattering duplicate definitions.
- **Setting a shell variable without exporting it.** The current shell sees it, but child programs may not. Use `export` when a child process needs the value.
- **Using `.bashrc` to configure a daemon.** The service manager starts the daemon outside the user's interactive shell. Put service values in a unit or its supported environment file.
- **Expecting a running shell to reload automatically.** Startup files are read when a shell starts. Open a new session or source the appropriate file, then verify.
- **Treating Bash rules as rules for every shell.** Inspect the account shell and program invocation before selecting a startup file.

:::exam-lens Select the intended startup context
- Distinguish a login shell from an interactive non-login shell and identify the Bash files each reads.
- Explain why exporting a variable matters when a child process needs it.
- Choose between user profiles, system-wide login configuration, service configuration, and explicit script settings.
- Verify a change in a newly launched process rather than relying on the file contents alone.
:::

## Verify a new process sees the value

- Bash startup behavior depends on whether the shell is a login shell, interactive, or invoked as `sh`.
- A login Bash reads `/etc/profile` and then the first readable user login file in its search order.
- An interactive non-login Bash reads `~/.bashrc`; a login profile may source that file by convention.
- Export a variable when child processes need it, and start a fresh process to test a profile change.
- Services and scheduled tasks need configuration at their own launch layer, not assumptions about a user's shell.
