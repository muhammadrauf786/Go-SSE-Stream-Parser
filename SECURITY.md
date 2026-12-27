# Security Policy

Supported version: v0.1.0, the initial public release.

This parser reads an untrusted stream. Payloads are raw strings with no JSON validation or sanitisation, so validate before using them. A single data line over about 64 KB terminates parsing with an error, and there is no context cancellation, so an abandoned consumer leaks the parser goroutine and connection. Report security concerns privately through https://muhammadrauf.com/ai-solutions/ with a minimal synthetic stream reproduction.
