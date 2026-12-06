# Security policy

urlq sits between untrusted query strings and your database, so reports about
anything that lets a request change the SQL beyond its bound parameters, get
past a schema's allowlist or limits, or crash the parser are taken seriously.

## Supported versions

Security fixes are made on the latest minor release of each Go module and npm
package. Upgrade to the latest version before reporting.

## Reporting a vulnerability

Please don't report vulnerabilities in public issues, discussions or pull
requests. Report them privately through
[GitHub's private vulnerability reporting](https://github.com/AdamShannag/urlq/security/advisories/new).

Include the schema, the query string, what happened and what you expected. A
failing test or a minimal program is the most useful form.

## Disclosure process

- You'll get an acknowledgement within 3 days.
- Within 10 days you'll hear whether the report is confirmed, and the plan
  and expected timeline for a fix.
- Fixes for confirmed vulnerabilities are released within 90 days of the
  report, usually much sooner. You'll be kept up to date until then.
- Once a fixed release is out, a GitHub security advisory is published, with
  a CVE where one applies. You're credited unless you'd rather stay anonymous.

Please give us the chance to release a fix before disclosing the issue
publicly. If 90 days pass without a fix, you're free to disclose it.
