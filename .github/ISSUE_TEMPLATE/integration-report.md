---
name: Integration report
about: Share real-world testing results for an architecture you used with ai18n
title: "Integration report: <frontend> + <backend>"
labels: integration-report
assignees: ''
---

Thanks for testing ai18n on a real project! Reports from actual use make the
support matrix honest and help prioritize the gaps that matter. Please keep the
report factual and redact proprietary copy, customer data, credentials, and
other secrets — summaries, counts, and minimal synthetic examples are enough.

### Project shape

- Architecture (frontend + backend + frameworks, e.g. Vue 3 + Go/Gin):
- Approximate scale (messages, locales, call sites, number of files):
- ain version / commit:
- How ai18n was used (import/migration dry-run, full migration, codegen,
  scanner/doctor, CI gate, ...):

### What you ran

- Commands (redact paths if needed):

```bash
# paste commands
```

- Configuration summary (targets, metadata: key/context/namespace/scope,
  languages, source locale, seed is default `ai18n` or custom):

### Results

- What worked (counts, timings, generated targets, `ain check` / `ain doctor`
  outcome):
- Gaps, bugs, false positives, or missing features found:
- Errors or warnings (paste sanitized output; remove secrets/proprietary text):
- Did you modify your project for this test, or run only read-only / scratch
  copy checks?

### Follow-up

- [ ] I can share a sanitized reproduction or generated report (attach or
      describe where it can be produced).
- [ ] I consent to this report being summarized in the README support/validation
      table once reproduced (no personal or proprietary data included).
