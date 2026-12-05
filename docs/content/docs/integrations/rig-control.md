---
title: Rig control
weight: 1
---

jstlogger talks to your radio through Hamlib's `rigctld`. It shows the
rig's frequency, mode, name and connection status in the header, and keeps
retrying if rigctld goes away. Pick a rig profile in the config file (run
`jstlogger --print-default-config` for a commented example), or choose one
with `--rig <profile>`. Use `--no-rig` to turn rig control off for a session.

A dot in front of the rig's name shows the connection: a green `●` when
connected, a grey `◌` while connecting and a red `○` when disconnected.
Unless the rig is connected, the frequency and mode are greyed out, as
they may be out of date. The rig window (`r`) shows why the rig is
disconnected.

The header names the rig by its profile, such as `ic7300`. Set `name` in
the profile to show something else:

```toml
[rig.profiles.ic7300]
name    = "IC-7300"
backend = "rigctld"
```

If the profile has a `spawn` table, jstlogger starts rigctld itself and
stops it on exit. Otherwise it connects to a rigctld that is already
running.

`r` opens the rig window, focused on the frequency. It starts with the
rig's current settings filled in and shows the connection
status; when the rig is disconnected, it also shows why. Press `tab` or
`shift+tab` to move between fields, `enter` to apply, or `esc` to close the
window without changing anything. Only the fields you changed are sent to
the rig. If the rig reports an error, the window stays open and shows it.

- **Frequency:** type it in MHz (`14.074` or `14.074.000`), kHz (`14074`)
  or Hz (`14074000`), or add a unit (`7074 khz`). `↑` and `↓` recall
  frequencies you set earlier in the session; the history isn't saved.
- **Mode:** type to filter the Hamlib modes, then pick one with `↑` and `↓`.
  Modes you used earlier in the session are listed first.
- **Passband:** optional, in Hz. Leave it blank to use the rig's normal
  passband. When you change the mode without touching the passband, the
  new mode gets its normal passband.

**Using WSJT-X at the same time:** only one program can own the radio's
serial port. Let rigctld own it, and point both jstlogger and WSJT-X at the
same rigctld. In WSJT-X, choose the "Hamlib NET rigctl" rig with the
rigctld address (for example `localhost:4532`).
