# Accessibility in Questlock

We want people to be able to install Questlock, run a task and understand its
result using a keyboard and text output. When changing commands or guides,
describe errors and recovery steps in words, give diagrams a text explanation
and keep examples usable without relying on color or a screenshot.

## Using Questlock

The [native CLI](docs/installation.md#without-git) is available for macOS and
Linux on ARM64 and x86-64. Run `questlock --help` to read the command list.
In an extracted archive, use `./questlock --help`.

To skip the interactive setup menu, choose a client with the `--client` flag.
With the Codex CLI installed, `questlock setup --client codex --plan` previews
the setup without installing settings. The [setup guide](docs/onboarding.md)
lists the other clients and explains how to recognize a successful task.

## Known limitations

Long JSON results and wide tables can be difficult to navigate in a narrow
terminal or with a screen reader. Reading order and keyboard navigation also
depend on the terminal, Markdown viewer or host application. Questlock has
no published assistive technology compatibility matrix or accessibility
conformance claim.

## Report a barrier

[Open an accessibility issue](https://github.com/spfuzzylink/questlock/issues/new?template=03-accessibility.md).
Tell us which command or page you used, where you got stuck and what would
help. Platform and assistive technology details are optional. A plain text
description is enough. You do not need to share a diagnosis, screenshot or
recording.

Issues are public. Leave out personal information, credentials, private task
content and client settings. For a suspected vulnerability, follow the
[private reporting instructions](SECURITY.md#reporting-a-vulnerability).
