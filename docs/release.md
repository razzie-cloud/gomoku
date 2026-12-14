# Publication handoff

Gomoku is registered as a Git submodule on `master` with origin
`https://github.com/razzie-cloud/gomoku.git`. The GitHub repository exists, as
confirmed by the user on 14 December 2026. Component, Landing, infra and parent
work is committed locally; no commits or images were published and nothing was
deployed as part of registration.

With separate publication authorization:

1. Publish the local Gomoku, Landing and infra commits to their respective
   repositories before publishing the parent commit containing their pins.
2. Tag/build/publish Gomoku and the updated Landing image. Choose the published
   `GOMOKU_IMAGE_TAG` and `LANDING_IMAGE_TAG` in the operator's ignored infra env.
   `make latest-tags` can resolve Gomoku only after a real remote/tag exists.
3. Prepare `gomoku.<DOMAIN>` and `shared-gomoku.<DOMAIN>` DNS/TLS. The updated
   scoped broker policy provisions only `postgres/gomoku`; no new operator token
   or secret needs manual preparation. Deploy only when separately authorized.
4. Verify real Gateway SSO, sign-out, public guest/view routes, revocation and
   readiness on the actual hosts. Back up all Gomoku PostgreSQL tables.

This checkout builds with `make local-up`, but fresh parent clones can recover
the pinned component only after its commit is published.
No operator `.env`, initialized database volume or existing credentials were
changed by implementation.
