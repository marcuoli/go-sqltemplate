# Architecture

Implementation and focused tests live in responsibility directories. Root aliases preserve the published v0.1.0 source API; they do not retain a second implementation. New examples and consumers import functional packages. Shared libraries own mechanisms; caller policy and product presentation stay outside them.

Use cmd/<tool> only for an actual command, examples/<purpose> for runnable consumers, and internal/<purpose> for private helpers. Avoid empty directories and one-package-per-function splits. Follow CONTRIBUTING.md for useful public contracts and comments.
