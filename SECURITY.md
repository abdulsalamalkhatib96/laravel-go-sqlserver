# Security

Report privately through GitHub private vulnerability reporting if enabled, otherwise contact the maintainer privately before disclosure. Include versions, affected behavior and a minimal sanitized reproduction. Do not include database URLs, credentials, query arguments or real application data.

Use a least-privilege runtime SQL login and a separate deploy identity. Rotate secrets by replacing pools and draining old requests. Restrict connectivity, trust only approved CAs and monitor failed logins and timeouts. Never enable the unsafe certificate override outside isolated development. Use parameterized statements and allowlisted identifiers. Audit transitive modules in both Go modules before releases. No production support commitment exists for untagged revisions.
