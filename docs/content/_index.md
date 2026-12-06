---
title: jstlogger
layout: hextra-home
---

<div style="margin-top: 1.5rem; margin-bottom: 1.5rem">
{{< hextra/hero-headline >}}
  A logbook for your terminal
{{< /hextra/hero-headline >}}
</div>

<div style="margin-bottom: 3rem">
{{< hextra/hero-subtitle >}}
  jstlogger records amateur radio QSOs in a fast, keyboard-driven,
  mutt-style interface.
{{< /hextra/hero-subtitle >}}
</div>

<div style="margin-bottom: 3rem">
{{< hextra/hero-button text="Get started" link="docs" >}}
</div>

<div style="margin-bottom: 4rem">

![The jstlogger QSO index, listing FT8 QSOs with their date, call, reports, band, distance, country and tags](/images/screenshot.png)

</div>

{{< hextra/feature-grid >}}
  {{< hextra/feature-card
    title="Mutt-style QSO index"
    subtitle="Sort, limit and mark QSOs with mutt's patterns, and read each one in a NeoMutt-style pager."
    link="docs/using/qso-index/"
  >}}
  {{< hextra/feature-card
    title="Rig control"
    subtitle="Follow and set your radio's frequency and mode through Hamlib's rigctld."
    link="docs/integrations/rig-control/"
  >}}
  {{< hextra/feature-card
    title="Logging from WSJT-X"
    subtitle="Log QSOs from WSJT-X, JTDX and MSHV as they happen, and highlight worked-before calls."
    link="docs/integrations/wsjtx/"
  >}}
  {{< hextra/feature-card
    title="Callbook lookup"
    subtitle="Fill in names, grids and locations from QRZ.com or HamQTH as you type the call."
    link="docs/integrations/callbook/"
  >}}
  {{< hextra/feature-card
    title="LoTW and eQSL"
    subtitle="Upload to Logbook of The World and download confirmations, without TQSL."
    link="docs/integrations/lotw-eqsl/"
  >}}
  {{< hextra/feature-card
    title="ADIF import and export"
    subtitle="Bring in logs from other programs and hand yours back, with nothing lost on a round trip."
    link="docs/integrations/adif/"
  >}}
{{< /hextra/feature-grid >}}
