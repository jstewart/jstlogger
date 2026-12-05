---
title: Editing a QSO
weight: 7
---

To fix a mistake in a QSO, select it in the index (or open it in the
pager) and press `e`. It opens in the same form as a
[new QSO]({{< relref "/docs/using/new-qso.md" >}}), with every field filled
in.

Make your changes and press `ctrl+s` to save. The QSO is updated in place,
and the distance is worked out again from the new grid.

Press `esc` to close without saving. If you've changed anything, jstlogger
asks first.

## Good to know

- **Nothing you can't see is lost.** Fields the form doesn't show, such as
  QSL received dates, are kept as they were.
- **Your rig is left alone.** An edited QSO always opens in post mode, so
  the rig never changes its frequency or mode.
- **The station details stay as logged,** even if your station profile has
  changed since. Pick a profile on the Station tab to replace them.
- **The country stays as it was** unless you change the DXCC entity, so a
  country brought in by an ADIF import isn't overwritten.
- **The worked-before panel ignores the QSO you're editing,** so the call
  doesn't show as worked because of itself.
