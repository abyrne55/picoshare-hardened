# Contributing

Thanks for being interested in PicoShare!

This document is meant to help developers get up to speed on PicoShare so that they can start development with as little frustration as possible.

## Licensing

- Contributed content is licensed under the terms of the [Zero-Clause BSD license (0BSD)](https://opensource.org/license/0bsd).
- Contributors accept the terms of the [project license](LICENSE) at the time of contribution.

By making a contribution, you accept both the [current project license](LICENSE) terms, and that all contributions that you have made are provided under the terms of the 0BSD license.

### Zero-Clause BSD

```text
Permission to use, copy, modify, and/or distribute this software for
any purpose with or without fee is hereby granted.

THE SOFTWARE IS PROVIDED “AS IS” AND THE AUTHOR DISCLAIMS ALL
WARRANTIES WITH REGARD TO THIS SOFTWARE INCLUDING ALL IMPLIED WARRANTIES
OF MERCHANTABILITY AND FITNESS. IN NO EVENT SHALL THE AUTHOR BE LIABLE
FOR ANY SPECIAL, DIRECT, INDIRECT, OR CONSEQUENTIAL DAMAGES OR ANY
DAMAGES WHATSOEVER RESULTING FROM LOSS OF USE, DATA OR PROFITS, WHETHER IN
AN ACTION OF CONTRACT, NEGLIGENCE OR OTHER TORTIOUS ACTION, ARISING OUT
OF OR IN CONNECTION WITH THE USE OR PERFORMANCE OF THIS SOFTWARE.
```

## Setting up a development environment

This fork is a hard fork of upstream PicoShare. Only security fixes come from upstream.

To build the dev image and run formatting, vet, and tests, follow "Develop and test" in the [README](README.md). Read [AGENTS.md](AGENTS.md) for code style, testing, and commit conventions.

## Proposing changes

- If you're making a small change, submit a PR to show your proposal.
- If you're making a large change (over 100 LOC or three hours of dev time), file an issue first to talk through the proposed change. This prevents you from wasting time on a change that has a low chance of being accepted.

## How to get your PR merged quickly

- Read Michael Lynch's guide, ["How to Make Your Code Reviewer Fall in Love with You,"](https://mtlynch.io/code-review-love/) to understand how to contribute effectively to an open source project.
- Give a clear, one-line title to your PR.
  - Good: `Fix dropped keystrokes on Firefox`
  - Bad: `Fix issue`
- If your PR is not ready for review, mark it as "draft."
- Merge or [rebase](https://www.atlassian.com/git/tutorials/rewriting-history/git-rebase) your changes with the latest `main` commit so that there are no merge conflicts.
- Your PR must pass build checks in CI before it will be considered for merge.
  - You'll see a green checkmark or red X next to your PR depending on whether your build passed or failed.
  - You are responsible for fixing formatting and tests to ensure that your code passes build checks in CI.
