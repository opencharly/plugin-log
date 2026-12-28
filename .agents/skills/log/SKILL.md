---
name: log
description: |-
  Read the log output of a deployment with `charly log <deployment>`, and follow it with `--follow`.
---

# Read the log of a deployment

`charly log <deployment>` prints the log output of the deployment. What the deployment wrote to stderr
goes to stderr. With `--follow` the command keeps printing until you end it with Ctrl-C, and at most for 24 hours.
It changes nothing and takes no lock.

| Result | When |
|---|---|
| exit 0 | the log was printed |
| exit 1 | the reason is printed on stderr, among what the deployment wrote there: the deployment could not be looked up, or its driver gives no log or fails while it sends it |
