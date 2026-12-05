---
title: Changing the operator
weight: 2
---

The **station callsign** is the call you're signing on the air. The
**operator** is the person at the radio. Usually they're the same, so
jstlogger uses the station's callsign as the operator unless you say
otherwise.

They differ when:

- you operate a **club station** or someone else's station under its call,
  or
- a **guest operator** uses your station.

## Log a session with a different operator

Start jstlogger with `--operator`:

```sh
jstlogger --station club --operator K8JST
```

Every QSO you log this session records `K8JST` as the operator, while the
station callsign stays the club's. This applies to every station you pick
on the New QSO screen during the session.

When the session's over, quit and start jstlogger normally. The next
session goes back to the station's own callsign.

## Change the operator for one QSO

On the New QSO screen, open the **Station** tab and type a different call
in **Operator**.

## Find a guest operator's QSOs

The operator is saved in each QSO's ADIF `OPERATOR` field. To see it in the
index, add the `%o` column to your
[index format]({{< relref "/docs/using/index-format.md" >}}):

```toml
[index]
format = "%Z %-10{%Y-%m-%d} %-5{%H:%M} %-10c %-10o %-6m %-5b %-*C %-10S"
```

The pager's **Station** tab also shows the operator for each QSO.

{{< callout type="info" >}}
LoTW signs uploads with the certificate for the **station callsign**, not
the operator. When you operate a club station, the club's certificate is
the one jstlogger needs.
{{< /callout >}}
