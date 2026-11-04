# Source and public copy

The configured Gitea repository owns implementation history. GitHub is a public distribution copy. Both must contain the same reviewed branch and immutable tag identities. Submit implementation changes on the source forge; do not introduce independent commits on the public copy.

The source Actions workflow copies explicit branches and tags with a dedicated GitHub repository deploy key. Configure its private key as GH_MIRROR_SSH_KEY and, when the runner requires an additional trusted source CA, configure SOURCE_CA_PEM. Credentials are never committed. The SSH host key is pinned to the published GitHub key and strict host checking remains enabled.

Copying is additive: no force update and no deletion. Existing different tags or divergent branches fail the atomic push. Resolve conflicts deliberately after inspecting both histories; never move a published tag to clear a failed copy. Release pages are created separately on each forge.

Verify Actions success, matching refs and fresh module consumption before declaring a release delivered. Local validation alone does not prove publication.
