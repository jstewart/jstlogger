# Security policy

## Supported versions

jstlogger is in early development and has no releases yet. Only the latest
commit on `main` is supported; security fixes land there and are not
backported.

## Reporting a vulnerability

Please don't report security problems in a public issue, pull request or
discussion.

Report them privately through GitHub instead:

1. Go to the [Security tab](https://github.com/jstewart/jstlogger/security)
   of the repository.
2. Choose **Report a vulnerability**.
3. Describe the problem, how to reproduce it, and what an attacker could do
   with it.

Things worth reporting include anything that could leak service passwords
(QRZ.com, HamQTH, LoTW, eQSL) from the config file, the debug log or
command output, let another user on the machine read or change your
logbook, or let a network peer (for example a UDP sender or rigctld) crash
jstlogger or run code through it.

If your report includes a debug log or config file, remove passwords and
other credentials first.

## What to expect

jstlogger is maintained by one person in their spare time. You should get a
reply within a week. Once the problem is confirmed, it will be fixed on
`main` and a GitHub security advisory published, crediting you unless you'd
rather stay anonymous.
