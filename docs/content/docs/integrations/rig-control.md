---
title: Rig control
weight: 1
---

jstlogger can read your radio's frequency and mode, so you don't have to
type them, and can change them for you. It talks to the radio through
Hamlib's `rigctld`, which supports almost every modern rig.

## Setting up

Add a rig profile to your config. There are two ways to run `rigctld`:

{{< tabs >}}

{{< tab name="Let jstlogger start rigctld" >}}
jstlogger starts `rigctld` when it opens and stops it when you quit.
Include a `spawn` section with your radio's Hamlib model number (find it
with `rigctl -l`), its serial port and baud rate:

```toml
[rig]
profile = "ic7300"

[rig.profiles.ic7300]
name    = "IC-7300"
backend = "rigctld"
host    = "localhost"
port    = 4532

  [rig.profiles.ic7300.spawn]
  model  = 3073
  device = "/dev/cu.SLAB_USBtoUART"   # Linux: /dev/ttyUSB0
  baud   = 19200
```
{{< /tab >}}

{{< tab name="Use your own rigctld" >}}
If you already run `rigctld`, for example for WSJT-X, leave out `spawn`
and jstlogger connects to it:

```toml
[rig]
profile = "ic7300"

[rig.profiles.ic7300]
name    = "IC-7300"
backend = "rigctld"
host    = "localhost"
port    = 4532
```
{{< /tab >}}

{{< /tabs >}}

You can set up several profiles, such as one for home and one for
portable, and choose one when you start jstlogger:

```sh
jstlogger --rig portable   # use [rig.profiles.portable]
jstlogger --no-rig         # no rig control this session
```

A [station]({{< relref "/docs/configuration.md" >}}) can also name its own
`rig_profile`.

## The rig in the header

The header shows your rig's name, frequency and mode, with a dot for the
connection:

| Dot          | Means                                                          |
| ------------ | -------------------------------------------------------------- |
| Green `●`    | Connected                                                      |
| Grey `◌`     | Connecting                                                     |
| Red `○`      | Disconnected (the frequency and mode are greyed out, as they may be out of date) |

If the connection drops, jstlogger keeps trying to reconnect.

## Changing frequency and mode

Press `r` to open the rig window. It shows the rig's current settings and,
if it's disconnected, why.

| Field         | Type                                                                  |
| ------------- | --------------------------------------------------------------------- |
| **Frequency** | MHz (`14.074`), kHz (`14074`) or Hz (`14074000`), or add a unit (`7074 khz`). `↑`/`↓` recall frequencies you set earlier. |
| **Mode**      | Type to filter the list, then pick with `↑`/`↓`. Modes you've used come first. |
| **Passband**  | Optional, in Hz. Leave it blank for the rig's normal passband.        |

Press `tab` to move between fields, `enter` to send the changes to the
rig, or `esc` to close without changing anything. Only the fields you
changed are sent.

## Logging

When the rig is connected, the
[New QSO screen]({{< relref "/docs/using/new-qso.md" >}}) opens in live
mode, filling in the frequency, band and mode from the rig.

## Using WSJT-X at the same time

Only one program can control the radio's serial port. Let `rigctld` own
it, and point both jstlogger and WSJT-X at the same `rigctld`: in WSJT-X,
choose the **Hamlib NET rigctl** rig and enter the `rigctld` address, such
as `localhost:4532`.

If something isn't working, the [debug log]({{< relref "/docs/troubleshooting.md#debug-log" >}})
records every rig event.
