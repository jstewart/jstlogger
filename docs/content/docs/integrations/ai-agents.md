---
title: AI agents
weight: 6
---

You can let an AI agent such as Claude answer questions from your log:
"What do I still need for DXCC on 20m?" or "Have I worked G4ABC before?"
jstlogger does this with the
[Model Context Protocol](https://modelcontextprotocol.io) (MCP), which many
AI apps support.

It's off unless you set it up. At first the agent can only read. If you
want, you can also [let it log, edit and tag QSOs](#letting-the-agent-change-your-log),
for example "log W1AW on 20m CW, 599 both ways". It can never delete or
upload anything.

## What gets sent

{{< callout type="warning" >}}
Your log has other people's names and locations in it. Whatever the agent
reads goes to the company that runs it, such as Anthropic for Claude.
{{< /callout >}}

jstlogger sends nothing by itself. When you ask a question, the agent picks
what to look up, and the answer goes to its provider along with your
question. That can include:

- Calls, dates, bands, modes and signal reports
- Names, towns, grid squares, states and countries
- Your own callsigns, and your tags
- Confirmations and award counts

If the agent opens a single QSO, it sees everything logged for it, including
your comment and any email address. Lists of QSOs leave comments and email
addresses out.

Your config file, passwords and LoTW certificates are never shared.

## Setting it up

Start jstlogger normally at least once first, so your logbook exists.

### Claude Code

Install the jstlogger plugin. It connects Claude Code to jstlogger and
adds [skills](#skills) that help Claude with awards, QSLs and checking
your log. In Claude Code, type:

```text
/plugin marketplace add jstewart/jstlogger
/plugin install jstlogger@jstlogger
```

Then restart Claude Code and type `/mcp` to check that jstlogger is
connected.

The plugin runs `jstlogger --mcp`, so jstlogger must be on your `PATH`, and
your config file must be in the usual place. If either isn't so, skip the
plugin and add jstlogger yourself, with the full path and `-c` if needed:

```sh
claude mcp add --scope user jstlogger -- jstlogger --mcp
```

Use one or the other, not both.

The plugin matches your jstlogger release. When you upgrade jstlogger,
update the plugin too:

```sh
claude plugin marketplace update jstlogger
claude plugin update jstlogger@jstlogger
```

### Claude Desktop

Open **Settings → Developer → Edit Config** and add jstlogger:

```json
{
  "mcpServers": {
    "jstlogger": {
      "command": "/usr/local/bin/jstlogger",
      "args": ["--mcp"]
    }
  }
}
```

Use the full path to your copy of jstlogger, which `which jstlogger` prints.
Then restart Claude Desktop.

### Other apps

Any app that runs MCP servers over standard input and output will work. The
command is `jstlogger --mcp`. If your config file isn't in the usual place,
add `-c` and its path.

The app starts and stops jstlogger by itself, so don't run `--mcp` by hand.
You can keep logging in jstlogger at the same time, and the agent sees new
QSOs right away.

## Letting the agent change your log

You can let the agent log new QSOs, fix the ones you have, and tag them.
This is off unless you turn it on, by adding `--mcp-write` after `--mcp`.

{{< callout type="warning" >}}
Back up your logbook first with
[`jstlogger --backup`]({{< relref "/docs/using/logbook.md#backing-up-your-logbook" >}}).
Your log is a permanent record, and agents make mistakes.
{{< /callout >}}

### Turning it on

In Claude Code, add a second server next to the plugin's:

```sh
claude mcp add --scope user jstlogger-write -- jstlogger --mcp --mcp-write
```

In Claude Desktop and other apps, add `"--mcp-write"` to the arguments:

```json
"args": ["--mcp", "--mcp-write"]
```

To turn it off again, remove the server or the argument.

### What it can do

- **Log a QSO.** It's checked the same way as on the
  [New QSO screen]({{< relref "/docs/using/new-qso.md" >}}), and gets the
  same defaults: now as the time, the usual signal reports, the DXCC entity
  and zones of the call, and your default station. Name another station to
  log from it.
- **Edit a QSO.** It changes only the fields it names, and tells you each
  one before and after, so a change can be put back.
- **Tag and untag QSOs**, up to 100 at a time.

It can't delete QSOs, upload to LoTW or eQSL, or control your radio.

### Checking what it did

Every QSO the agent logs or edits gets the tag `agent`. To see them, limit
the index with `~y agent`. Fix or delete anything wrong as usual. Once
you're happy, mark the QSOs and take the tag off with `;Y`. The agent
can't take that tag off itself.

If jstlogger is open while the agent works, the changes show up within a
couple of seconds.

### Safety checks

- **Your app asks first.** jstlogger tells your AI app which tools change
  the log. Most apps ask you before running one, and show what the agent
  wants to do. Read it before you say yes.
- **Likely duplicates are refused.** If you already logged the same call on
  the same band and mode within 15 minutes, the agent has to check with you
  before logging it again.
- **Text in your log isn't trusted.** Comments and names come from other
  people, callbooks and imported files, and could try to give the agent
  orders. The agent is told to ignore them. The limits above are built
  into jstlogger, so they hold even if it doesn't.

## Things to ask

- How close am I to Worked All States, and which states are missing?
- Which DXCC entities have I worked but not confirmed?
- What zones do I still need on 40m CW?
- Which continents do I still need confirmed on 15m?
- Have I worked JA1XYZ? Would 15m be a new band?
- How many QSOs did I make each month this year?
- Which of my unconfirmed QSOs are with stations that use LoTW?
- Show me last weekend's POTA contacts.
- Which of my US QSOs have no state, so they don't count for WAS?
- Check my last import for duplicates, or bands that don't match the
  frequency.

With [`--mcp-write`](#letting-the-agent-change-your-log) on, you can also
say things like:

- Log K1ABC on 40m SSB just now, 59 both ways, name Bob.
- Tag Saturday's QSOs `field-day`.
- Fix the grid on my last QSO: it should be FN31pr.

## Skills

The Claude Code plugin comes with skills: short instructions Claude reads
when a question matches, so it uses jstlogger the right way. You don't need
to call them by name. Just ask.

### Award progress

For DXCC, Worked All States (WAS) and Worked All Zones (WAZ). Claude gets
the counts from jstlogger, never by counting QSOs itself. It tells you what
you have confirmed, what you've worked but not confirmed, and what to do
next: whose QSL to chase first, and which bands to try for the rest.

Try asking:

- How close am I to DXCC?
- Which states do I still need on 40m?
- Who should I ask for a QSL card to finish WAS?
- What CQ zones am I missing on CW?

You can also name the skill: `/jstlogger:award-progress WAS on 20m`.

### QSL chaser

For QSOs that aren't confirmed yet, whether or not you're after an award.
Claude counts them first, then sorts them by what to do: upload to LoTW,
wait for the other station's upload, check for a logging mistake, send an
email, or send a card. QSOs that would give you a new entity, state, zone or
continent come first. You get a few calls for each and a count of the rest,
not a long list.

It checks up to ten calls against the
[LoTW and eQSL user lists]({{< relref "/docs/integrations/lotw-eqsl.md#lotw-and-eqsl-user-lists" >}}),
so download those first for the best answers.

Try asking:

- Which of my QSOs from last month still aren't confirmed?
- Who should I send cards to?
- Which unconfirmed QSOs are with stations that use LoTW?

You can also name the skill: `/jstlogger:qsl-chaser 20m this year`.

### Log review

For finding QSOs that need fixing. Claude starts with what costs you award
credit: US QSOs with no state, and QSOs with no entity, zone or continent.
Then it checks for likely duplicates, and bands that don't match the
frequency. You get a list of what to fix, most useful first, with the call,
date and band of each so you can find it in jstlogger.

Claude only reports what jstlogger finds. It doesn't change your log or
guess a missing state for you.

Try asking:

- Why don't all my US QSOs count for WAS?
- Check my last import for problems.
- Which QSOs have no state or zone?

You can also name the skill: `/jstlogger:log-review last month`.

## What to know about the answers

- **Award counts are estimates.** They come from your log, following the
  ARRL's rules for DXCC and WAS, CQ's for WAZ and the IARU's for Worked All
  Continents. They don't know which
  credits you've already been granted. The sponsor keeps the official count.
- **eQSL doesn't count for Worked All Continents here.** The award takes
  eQSLs only from Authenticity Guaranteed members, and your log doesn't say
  which ones those are.
- **Missing details are left out.** A US QSO with no state logged can't count
  toward WAS. The agent is told which QSOs were skipped and why, so it can
  tell you which ones to fix.
- **The agent can check your log.** It finds QSOs whose band doesn't match
  the frequency, frequencies outside the amateur bands, and the same QSO
  logged twice within 15 minutes. It only reports them: fix them in
  jstlogger.
- **LoTW and eQSL status** comes from the
  [user lists]({{< relref "/docs/integrations/lotw-eqsl.md#lotw-and-eqsl-user-lists" >}})
  jstlogger has downloaded, not from a live lookup.
- **Agents make mistakes.** Check anything important in jstlogger.

## If it doesn't work

| Message                       | What to do                                      |
| ----------------------------- | ----------------------------------------------- |
| There is no logbook yet       | Start jstlogger once to create it               |
| The logbook needs upgrading   | Start jstlogger once. It [backs up your log]({{< relref "/docs/using/logbook.md" >}}) first |
| Invalid config file           | Run `jstlogger --check-config` and fix what it lists |
| Command not found             | Use the full path to jstlogger                  |

Your AI app's MCP log shows these messages.
