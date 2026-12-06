# Security policy

urlq sits between untrusted query strings and your database, so reports about
anything that lets a request change the SQL beyond its bound parameters, get
past a schema's allowlist or limits, or crash the parser are taken seriously.

## Supported versions

Fixes are made on the latest release of each module and npm package.

## Reporting a vulnerability

Please don't open a public issue. Report it privately through
[GitHub's security advisories](https://github.com/AdamShannag/urlq/security/advisories/new),
with the schema, the query string and what happened.

You'll get an answer within a week. Once a fix is released, the advisory is
published with credit to you unless you'd rather stay anonymous.
